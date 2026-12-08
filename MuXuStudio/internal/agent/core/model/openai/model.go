// Package openai 通过官方 SDK 提供文本生成和函数工具调用适配。
package openai

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	sdk "github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"

	"jieyuc.cn/muxu/studio/internal/agent/core/model"
	"jieyuc.cn/muxu/studio/internal/agent/core/schema"
)

type Capabilities struct{ Streaming, Tools, StreamUsage bool }

type Config struct {
	BaseURL      string
	APIKey       string `json:"-"`
	Model        string
	Timeout      time.Duration
	Capabilities Capabilities
	// TokenLimitField 默认使用 max_completion_tokens，旧版兼容服务可配置为 max_tokens。
	TokenLimitField string
}
type Model struct {
	cfg    Config
	client sdk.Client
}

var _ model.Model = (*Model)(nil)

// New 根据配置创建模型适配器，保留可注入客户端并关闭 SDK 自动重试。
func New(cfg Config, client *http.Client) (*Model, error) {
	if cfg.BaseURL == "" {
		cfg.BaseURL = "https://api.openai.com/v1"
	}
	u, err := url.Parse(cfg.BaseURL)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return nil, ErrInvalidBaseURL
	}
	if strings.TrimSpace(cfg.Model) == "" {
		return nil, ErrModelRequired
	}
	if cfg.Timeout < 0 {
		return nil, ErrInvalidTimeout
	}
	if cfg.TokenLimitField == "" {
		cfg.TokenLimitField = "max_completion_tokens"
	}
	if cfg.TokenLimitField != "max_completion_tokens" && cfg.TokenLimitField != "max_tokens" {
		return nil, ErrInvalidTokenLimitField
	}
	if client == nil {
		client = &http.Client{}
	}
	opts := []option.RequestOption{option.WithBaseURL(strings.TrimRight(cfg.BaseURL, "/") + "/"),
		option.WithAPIKey(cfg.APIKey),
		option.WithOrganization(""),
		option.WithProject(""),
		option.WithHTTPClient(client),
		option.WithMaxRetries(0)}
	if cfg.APIKey == "" {
		opts = append(opts, option.WithHeaderDel("Authorization"))
	}
	return &Model{cfg: cfg, client: sdk.NewClient(opts...)}, nil
}

type functionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}
type toolCall struct {
	Index    int          `json:"index,omitempty"`
	ID       string       `json:"id,omitempty"`
	Type     string       `json:"type,omitempty"`
	Function functionCall `json:"function"`
}
type message struct {
	Role       string     `json:"role"`
	Content    string     `json:"content"`
	ToolCalls  []toolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
	Refusal    string     `json:"refusal,omitempty"`
}

// payload 校验请求及能力开关，构造兼容协议需要的字段。
func (m *Model) payload(req *model.Request, stream bool) ([]byte, error) {
	if req == nil || len(req.Messages) == 0 {
		return nil, ErrMessagesRequired
	}
	if stream && !m.cfg.Capabilities.Streaming {
		return nil, ErrStreamingDisabled
	}
	if (len(req.Tools) > 0 || req.ToolChoice != nil) && !m.cfg.Capabilities.Tools {
		return nil, ErrToolsDisabled
	}
	messages := make([]message, 0, len(req.Messages))
	for _, v := range req.Messages {
		if v == nil {
			return nil, ErrNilMessage
		}
		switch v.Role {
		case "system", "developer", "user", "assistant", "tool":
		default:
			return nil, ErrInvalidMessageRole
		}
		if v.Role == "tool" && v.ToolCallID == "" {
			return nil, ErrToolCallIDRequired
		}
		if len(v.ToolCalls) > 0 && !m.cfg.Capabilities.Tools {
			return nil, ErrToolsDisabled
		}
		w := message{
			Role:       v.Role,
			Content:    v.Content,
			ToolCallID: v.ToolCallID,
			Refusal:    v.Refusal,
		}
		for _, t := range v.ToolCalls {
			w.ToolCalls = append(w.ToolCalls, toolCall{ID: t.ID, Type: "function", Function: functionCall{Name: t.Name, Arguments: t.Arguments}})
		}
		messages = append(messages, w)
	}
	p := map[string]any{"model": m.cfg.Model, "messages": messages}
	if stream {
		p["stream"] = true
		if m.cfg.Capabilities.StreamUsage {
			p["stream_options"] = map[string]bool{"include_usage": true}
		}
	}
	if req.Temperature != nil {
		if *req.Temperature < 0 || *req.Temperature > 2 {
			return nil, ErrInvalidTemperature
		}
		p["temperature"] = *req.Temperature
	}
	if req.MaxOutputTokens != nil {
		if *req.MaxOutputTokens <= 0 {
			return nil, ErrInvalidTokenLimit
		}
		p[m.cfg.TokenLimitField] = *req.MaxOutputTokens
	}
	if len(req.Tools) > 0 {
		tools := make([]any, 0, len(req.Tools))
		for _, t := range req.Tools {
			if t.Name == "" || !json.Valid(t.Parameters) {
				return nil, ErrInvalidToolDefinition
			}
			tools = append(tools, map[string]any{"type": "function", "function": t})
		}
		p["tools"] = tools
	}
	if t := req.ToolChoice; t != nil {
		switch t.Mode {
		case "auto", "none", "required":
			p["tool_choice"] = t.Mode
		case "function":
			if t.Name == "" {
				return nil, ErrToolNameRequired
			}
			p["tool_choice"] = map[string]any{"type": "function", "function": map[string]string{"name": t.Name}}
		default:
			return nil, ErrInvalidToolChoice
		}
	}
	return json.Marshal(p)
}

// params 将校验后的通用请求转换为 SDK 参数。
func (m *Model) params(req *model.Request, stream bool) (sdk.ChatCompletionNewParams, error) {
	data, err := m.payload(req, stream)
	var params sdk.ChatCompletionNewParams
	if err != nil {
		return params, err
	}
	err = json.Unmarshal(data, &params)
	return params, err
}

// requestContext 为一次完整请求及流读取设置取消信号和可选总超时。
func (m *Model) requestContext(ctx context.Context) (context.Context, context.CancelFunc) {
	if m.cfg.Timeout > 0 {
		return context.WithTimeout(ctx, m.cfg.Timeout)
	}
	return context.WithCancel(ctx)
}

// normalizeError 将 SDK 的 API 错误包装为固定分类，保留原始错误链及服务端详情。
func normalizeError(err error) error {
	var api *sdk.Error
	if !errors.As(err, &api) {
		return err
	}
	code, _ := json.Marshal(api.Code)
	e := &Error{StatusCode: api.StatusCode, Code: code, Type: api.Type, Message: api.Message, Body: api.RawJSON(), cause: err}
	if api.Response != nil {
		e.RequestID = api.Response.Header.Get("x-request-id")
	}
	return e
}

// Generate 调用 SDK 获取完整响应，并转换为通用消息及用量。
func (m *Model) Generate(ctx context.Context, req *model.Request) (*model.Response, error) {
	params, err := m.params(req, false)
	if err != nil {
		return nil, err
	}
	ctx, cancel := m.requestContext(ctx)
	defer cancel()
	c, err := m.client.Chat.Completions.New(ctx, params)
	if err != nil {
		return nil, normalizeError(err)
	}
	if len(c.Choices) != 1 || c.Choices[0].Index != 0 || c.Choices[0].FinishReason == "" {
		return nil, ErrInvalidCompletionChoice
	}
	v := c.Choices[0]
	msg := &schema.Message{Role: string(v.Message.Role), Content: v.Message.Content, Refusal: v.Message.Refusal}
	for _, call := range v.Message.ToolCalls {
		if call.Type != "function" {
			return nil, ErrUnsupportedToolCall
		}
		msg.ToolCalls = append(msg.ToolCalls, schema.ToolCall{ID: call.ID, Name: call.Function.Name, Arguments: call.Function.Arguments})
	}
	out := &model.Response{ID: c.ID, Model: c.Model, Message: msg, FinishReason: v.FinishReason}
	if c.JSON.Usage.Valid() {
		out.Usage = convertUsage(c.Usage)
	}
	return out, nil
}

// convertUsage 将 SDK 的令牌用量转换为通用统计结构。
func convertUsage(u sdk.CompletionUsage) *model.Usage {
	return &model.Usage{InputTokens: int(u.PromptTokens), OutputTokens: int(u.CompletionTokens), TotalTokens: int(u.TotalTokens)}
}

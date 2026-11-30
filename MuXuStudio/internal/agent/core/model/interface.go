package model

import (
	"context"
	"iter"

	"jieyuc.cn/muxu/studio/internal/agent/core/schema"
)

type Model interface {
	Generate(context.Context, *Request) (*Response, error)
	// Stream 延迟到遍历时发起请求，通过 break 停止消费或取消 ctx 中断读取。
	Stream(context.Context, *Request) iter.Seq2[StreamEvent, error]
}

type Request struct {
	Messages        []*schema.Message
	Tools           []ToolDefinition
	ToolChoice      *ToolChoice
	Temperature     *float64
	MaxOutputTokens *int
}

// ToolDefinition 通过别名复用公共定义，兼容已有调用方。
type ToolDefinition = schema.ToolDefinition

// Mode 可选 auto、none、required 或 function；选择 function 时必须提供 Name。
type ToolChoice struct {
	Mode string
	Name string
}

type Response struct {
	ID           string
	Model        string
	Message      *schema.Message
	FinishReason string
	Usage        *Usage
}

type Usage struct {
	InputTokens  int `json:"prompt_tokens"`
	OutputTokens int `json:"completion_tokens"`
	TotalTokens  int `json:"total_tokens"`
}

type EventType string

const (
	EventTextDelta     EventType = "text_delta"
	EventToolCallDelta EventType = "tool_call_delta"
	EventRefusalDelta  EventType = "refusal_delta"
	EventCompleted     EventType = "completed"
)

type StreamEvent struct {
	Type          EventType
	TextDelta     string
	ToolCallDelta *ToolCallDelta
	Response      *Response
}

type ToolCallDelta struct {
	Index                    int
	ID, Name, ArgumentsDelta string
}

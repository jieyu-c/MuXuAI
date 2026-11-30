package openai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"jieyuc.cn/muxu/studio/internal/agent/core/model"
	"jieyuc.cn/muxu/studio/internal/agent/core/schema"
)

func request() *model.Request {
	return &model.Request{Messages: []*schema.Message{{Role: "user", Content: "hello"}}}
}
func setup(t *testing.T, h http.HandlerFunc) *Model {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		h(w, r)
	}))
	t.Cleanup(s.Close)
	m, err := New(Config{BaseURL: s.URL + "/v1/", APIKey: "test", Model: "custom", Capabilities: Capabilities{Streaming: true, Tools: true, StreamUsage: true}}, s.Client())
	if err != nil {
		t.Fatal(err)
	}
	return m
}
func TestGenerate(t *testing.T) {
	m := setup(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer test" {
			t.Error("wrong endpoint or authorization")
		}
		var body map[string]any
		json.NewDecoder(r.Body).Decode(&body)
		if body["temperature"] != float64(0) || body["max_completion_tokens"] != float64(20) || body["stream"] != nil {
			t.Error(body)
		}
		fmt.Fprint(w, `{"id":"a","model":"custom","choices":[{"index":0,"message":{"role":"assistant","content":null,"tool_calls":[{"id":"t","type":"function","function":{"name":"lookup","arguments":"{}"}}]},"finish_reason":"tool_calls"}],"usage":{"prompt_tokens":3,"completion_tokens":2,"total_tokens":5}}`)
	})
	req := request()
	zero := 0.0
	limit := 20
	req.Temperature = &zero
	req.MaxOutputTokens = &limit
	req.Tools = []model.ToolDefinition{{Name: "lookup", Parameters: json.RawMessage(`{"type":"object"}`)}}
	resp, err := m.Generate(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.Message.ToolCalls[0].Name != "lookup" || resp.Usage.TotalTokens != 5 {
		t.Fatal(resp)
	}
}
func TestStreamAggregate(t *testing.T) {
	m := setup(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, ": heartbeat\r\n\r\ndata: {\"id\":\"a\",\"choices\":[{\"index\":0,\"delta\":{\"content\":\"hi\",\"tool_calls\":[{\"index\":0,\"id\":\"t\",\"function\":{\"name\":\"lookup\",\"arguments\":\"{\"}}]}}]}\r\n\r\n")
		fmt.Fprint(w, `data: {"choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"function":{"arguments":"}"}}]},"finish_reason":"tool_calls"}]}`+"\n\n")
		fmt.Fprint(w, "data: {\"choices\":[],\"usage\":{\"total_tokens\":9}}\n\ndata: [DONE]\n\n")
	})
	var result *model.Response
	count := 0
	for e, err := range m.Stream(context.Background(), request()) {
		if err != nil {
			t.Fatal(err)
		}
		count++
		if e.Type == model.EventCompleted {
			result = e.Response
		}
	}
	if count != 4 || result == nil || result.Message.Content != "hi" || result.Message.ToolCalls[0].Arguments != "{}" || result.Usage.TotalTokens != 9 {
		t.Fatalf("count=%d result=%+v", count, result)
	}
}
func TestStreamFailures(t *testing.T) {
	for _, body := range []string{"data: invalid\n\n", "data: [DONE]\n\n", "data: {\"choices\":[{\"delta\":{\"content\":\"partial\"}}]}\n\n"} {
		t.Run(body, func(t *testing.T) {
			m := setup(t, func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, body) })
			failed := false
			for e, err := range m.Stream(context.Background(), request()) {
				if e.Type == model.EventCompleted {
					t.Error("false completion")
				}
				if err != nil {
					failed = true
				}
			}
			if !failed {
				t.Fatal("expected error")
			}
		})
	}
}
func TestBreakClosesConnection(t *testing.T) {
	closed := make(chan struct{})
	m := setup(t, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"hi\"}}]}\n\n")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
		close(closed)
	})
	for _, err := range m.Stream(context.Background(), request()) {
		if err != nil {
			t.Fatal(err)
		}
		break
	}
	select {
	case <-closed:
	case <-time.After(time.Second):
		t.Fatal("connection not closed")
	}
}
func TestErrorsAndCancellation(t *testing.T) {
	m := setup(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("x-request-id", "rid")
		w.WriteHeader(429)
		fmt.Fprint(w, `{"error":{"message":"limit","type":"rate_limit","code":"quota"}}`)
	})
	_, err := m.Generate(context.Background(), request())
	var api *Error
	if !errors.As(err, &api) || api.StatusCode != 429 || api.RequestID != "rid" {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = m.Generate(ctx, request())
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
func TestLazyAndUnexpectedEOF(t *testing.T) {
	calls := 0
	m := setup(t, func(w http.ResponseWriter, r *http.Request) { calls++ })
	seq := m.Stream(context.Background(), request())
	if calls != 0 {
		t.Fatal("not lazy")
	}
	for _, err := range seq {
		if !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Fatal(err)
		}
	}
}

func TestSDKToolHistoryAndLegacyLimit(t *testing.T) {
	m := setup(t, func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		if body["max_tokens"] != float64(12) || body["max_completion_tokens"] != nil {
			t.Error(body)
		}
		messages := body["messages"].([]any)
		call := messages[1].(map[string]any)["tool_calls"].([]any)[0].(map[string]any)
		if call["function"].(map[string]any)["name"] != "lookup" || messages[2].(map[string]any)["tool_call_id"] != "call1" {
			t.Error(messages)
		}
		fmt.Fprint(w, `{"choices":[{"index":0,"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}]}`)
	})
	m.cfg.TokenLimitField = "max_tokens"
	req := request()
	req.Messages = append(req.Messages, &schema.Message{Role: "assistant", ToolCalls: []schema.ToolCall{{ID: "call1", Name: "lookup", Arguments: "{}"}}}, &schema.Message{Role: "tool", ToolCallID: "call1", Content: "found"})
	limit := 12
	req.MaxOutputTokens = &limit
	resp, err := m.Generate(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.Usage != nil {
		t.Fatal("missing usage must remain nil")
	}
}

func TestSDKDoesNotRetry(t *testing.T) {
	calls := 0
	m := setup(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.WriteHeader(429)
		fmt.Fprint(w, `{"error":{"message":"limited","type":"rate_limit"}}`)
	})
	_, err := m.Generate(context.Background(), request())
	if err == nil || calls != 1 {
		t.Fatalf("err=%v calls=%d", err, calls)
	}
}

func TestFixedErrors(t *testing.T) {
	_, err := New(Config{BaseURL: ":bad", Model: "custom"}, nil)
	if !errors.Is(err, ErrInvalidBaseURL) {
		t.Fatal(err)
	}
	m, err := New(Config{Model: "custom"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = m.Generate(context.Background(), nil)
	if !errors.Is(err, ErrMessagesRequired) {
		t.Fatal(err)
	}
	for _, err := range m.Stream(context.Background(), request()) {
		if !errors.Is(err, ErrStreamingDisabled) {
			t.Fatal(err)
		}
	}
	cause := errors.New("underlying")
	wrapped := &Error{StatusCode: 429, cause: cause}
	if !errors.Is(wrapped, ErrAPI) || !errors.Is(wrapped, cause) {
		t.Fatal("error category or cause lost")
	}
}

func TestRealModel(t *testing.T) {
	m, err := New(Config{Model: "deepseek-v4-pro", BaseURL: "https://api.deepseek.com", APIKey: "sk-fa617fde3b9e4b72b6893b6763701959"}, nil)
	if err != nil {
		t.Fatal(err)
	}

	resp, err := m.Generate(context.Background(), request())
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println(resp.Message.Content)
}

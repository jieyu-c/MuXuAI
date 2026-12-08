package openai

import (
	"encoding/json"
	"errors"
	"fmt"
)

// 适配器的固定错误集中定义，调用方通过 errors.Is 判断。
var (
	ErrInvalidBaseURL          = errors.New("openai: invalid base URL")
	ErrModelRequired           = errors.New("openai: model is required")
	ErrInvalidTimeout          = errors.New("openai: negative timeout")
	ErrInvalidTokenLimitField  = errors.New("openai: invalid token limit field")
	ErrMessagesRequired        = errors.New("openai: messages are required")
	ErrStreamingDisabled       = errors.New("openai: streaming is disabled")
	ErrToolsDisabled           = errors.New("openai: tools are disabled")
	ErrNilMessage              = errors.New("openai: nil message")
	ErrInvalidMessageRole      = errors.New("openai: invalid message role")
	ErrToolCallIDRequired      = errors.New("openai: tool message requires call ID")
	ErrInvalidTemperature      = errors.New("openai: invalid temperature")
	ErrInvalidTokenLimit       = errors.New("openai: invalid token limit")
	ErrInvalidToolDefinition   = errors.New("openai: invalid tool definition")
	ErrToolNameRequired        = errors.New("openai: missing tool name")
	ErrInvalidToolChoice       = errors.New("openai: invalid tool choice")
	ErrInvalidCompletionChoice = errors.New("openai: missing or unexpected completion choice")
	ErrUnsupportedToolCall     = errors.New("openai: unsupported tool call")
	ErrUnexpectedChoiceIndex   = errors.New("openai: unexpected choice index")
	ErrAPI                     = errors.New("openai: API error")
)

// Error 保留服务端错误详情；Error() 不输出可能包含敏感输入的响应正文。
type Error struct {
	StatusCode    int
	RequestID     string
	Code          json.RawMessage
	Type, Message string
	Body          string
	cause         error
}

// Unwrap 返回底层 SDK 错误，供 errors.Is 和 errors.As 继续检查。
func (e *Error) Unwrap() error { return e.cause }

// Error 返回简要错误描述，不包含服务端正文。
func (e *Error) Error() string {
	return fmt.Sprintf("openai: API error (HTTP %d, type %s)", e.StatusCode, e.Type)
}

// Is 提供固定错误分类，Unwrap 保留原始 SDK 错误链。
func (e *Error) Is(target error) bool {
	return target == ErrAPI
}

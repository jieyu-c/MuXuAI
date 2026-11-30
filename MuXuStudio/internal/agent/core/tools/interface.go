package tools

import (
	"context"
	"encoding/json"
	"jieyuc.cn/muxu/studio/internal/agent/core/schema"
)

type Definition = schema.ToolDefinition

type Tool interface {
	Definition() Definition
	Execute(context.Context, json.RawMessage) (json.RawMessage, error)
}

// ExecuteFunc 使用强类型输入执行工具，并返回自定义类型的结果。
type ExecuteFunc[In Params, Out Params] func(context.Context, In) (Out, error)

// Params 标识显式定义的工具输入或输出参数。
type Params interface {
	ToolParams()
}

// BaseParams 提供参数标记；嵌入时使用 json:"-"，避免参与序列化和 Schema 生成。
type BaseParams struct{}

// ToolParams 为嵌入 BaseParams 的参数结构体提供公共标记。
func (BaseParams) ToolParams() {}

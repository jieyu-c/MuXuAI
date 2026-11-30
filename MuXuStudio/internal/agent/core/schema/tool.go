package schema

import "encoding/json"

// ToolDefinition 是模型适配器与可执行工具共用的工具描述。
type ToolDefinition struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	Parameters  json.RawMessage `json:"parameters"`
	Strict      *bool           `json:"strict,omitempty"`
}

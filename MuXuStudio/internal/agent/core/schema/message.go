package schema

const (
	// ROLE_SYSTEM 表示系统指令消息。
	ROLE_SYSTEM = "system"
	// ROLE_DEVELOPER 表示开发者指令消息。
	ROLE_DEVELOPER = "developer"
	// ROLE_USER 表示用户消息。
	ROLE_USER = "user"
	// ROLE_ASSISTANT 表示模型回复消息。
	ROLE_ASSISTANT = "assistant"
	// ROLE_TOOL 表示工具执行结果消息。
	ROLE_TOOL = "tool"
)

type Message struct {
	Role       string     `json:"role"`
	Content    string     `json:"content"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
	Refusal    string     `json:"refusal,omitempty"`
}

// UserMessage 创建用户消息。
func UserMessage(content string) *Message {
	return &Message{
		Role:    ROLE_USER,
		Content: content,
	}
}

type ToolCall struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

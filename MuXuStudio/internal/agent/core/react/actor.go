package react

import (
	"context"
	"encoding/json"
	"fmt"

	"jieyuc.cn/muxu/studio/internal/agent/core/schema"
	"jieyuc.cn/muxu/studio/internal/agent/core/tools"
)

// Observation 通过调用 ID 与工具调用关联。
type Observation struct {
	ToolCallID string
	Content    string
}

type Actor interface {
	Act(context.Context, []schema.ToolCall) ([]Observation, error)
}

type toolActor struct {
	tools []tools.Tool
}

// Act 并发执行工具，按输入顺序返回结果；未知工具或执行失败的错误写入对应的观察结果。
func (a *toolActor) Act(ctx context.Context, calls []schema.ToolCall) ([]Observation, error) {
	registered := make(map[string]tools.Tool, len(a.tools))
	for _, tool := range a.tools {
		name := tool.Definition().Name
		if _, exists := registered[name]; !exists {
			registered[name] = tool
		}
	}
	type result struct {
		index       int
		observation Observation
	}
	results := make(chan result, len(calls))
	for i, call := range calls {
		go func(index int, call schema.ToolCall) {
			var content []byte
			if tool, ok := registered[call.Name]; ok {
				var err error
				content, err = tool.Execute(ctx, json.RawMessage(call.Arguments))
				if err != nil {
					content = fmt.Appendf(nil, "execute tool %q: %v", call.Name, err)
				}
			} else {
				content = fmt.Appendf(nil, "unknown tool %q", call.Name)
			}
			results <- result{
				index: index,
				observation: Observation{
					ToolCallID: call.ID,
					Content:    string(content),
				},
			}
		}(i, call)
	}

	observations := make([]Observation, len(calls))
	for range calls {
		result := <-results
		observations[result.index] = result.observation
	}
	return observations, nil
}

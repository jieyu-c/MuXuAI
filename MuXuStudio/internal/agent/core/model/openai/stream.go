package openai

import (
	"context"
	"io"
	"iter"
	"sort"

	"jieyuc.cn/muxu/studio/internal/agent/core/model"
	"jieyuc.cn/muxu/studio/internal/agent/core/schema"
)

// Stream 在每次遍历时发起新请求，已返回事件不会被后续聚合修改。
func (m *Model) Stream(ctx context.Context, req *model.Request) iter.Seq2[model.StreamEvent, error] {
	return func(yield func(model.StreamEvent, error) bool) {
		fail := func(err error) { yield(model.StreamEvent{}, err) }
		params, err := m.params(req, true)
		if err != nil {
			fail(err)
			return
		}
		ctx, cancel := m.requestContext(ctx)
		defer cancel()
		stream := m.client.Chat.Completions.NewStreaming(ctx, params)
		defer stream.Close()
		result := &model.Response{Message: &schema.Message{Role: "assistant"}}
		calls := map[int]schema.ToolCall{}
		for stream.Next() {
			c := stream.Current()
			if c.ID != "" {
				result.ID = c.ID
			}
			if c.Model != "" {
				result.Model = c.Model
			}
			if c.JSON.Usage.Valid() {
				result.Usage = convertUsage(c.Usage)
			}
			for _, choice := range c.Choices {
				if choice.Index != 0 {
					fail(ErrUnexpectedChoiceIndex)
					return
				}
				d := choice.Delta
				if d.Role != "" {
					result.Message.Role = string(d.Role)
				}
				if d.Content != "" {
					result.Message.Content += d.Content
					if !yield(model.StreamEvent{Type: model.EventTextDelta, TextDelta: d.Content}, nil) {
						return
					}
				}
				if d.Refusal != "" {
					result.Message.Refusal += d.Refusal
					if !yield(model.StreamEvent{Type: model.EventRefusalDelta, TextDelta: d.Refusal}, nil) {
						return
					}
				}
				for _, t := range d.ToolCalls {
					if t.Index < 0 || (t.Type != "" && t.Type != "function") {
						fail(ErrUnsupportedToolCall)
						return
					}
					// 同一次工具调用的参数可能跨多个分片，必须按索引拼接。
					call := calls[int(t.Index)]
					call.ID += t.ID
					call.Name += t.Function.Name
					call.Arguments += t.Function.Arguments
					calls[int(t.Index)] = call
					delta := &model.ToolCallDelta{Index: int(t.Index), ID: t.ID, Name: t.Function.Name, ArgumentsDelta: t.Function.Arguments}
					if !yield(model.StreamEvent{Type: model.EventToolCallDelta, ToolCallDelta: delta}, nil) {
						return
					}
				}
				if choice.FinishReason != "" {
					result.FinishReason = choice.FinishReason
				}
			}
		}
		if err := stream.Err(); err != nil {
			fail(normalizeError(err))
			return
		}
		// SDK 不区分结束标记与正常 EOF，至少收到结束原因才视为完整响应。
		if result.FinishReason == "" {
			fail(io.ErrUnexpectedEOF)
			return
		}
		indices := make([]int, 0, len(calls))
		for i := range calls {
			indices = append(indices, i)
		}
		sort.Ints(indices)
		for _, i := range indices {
			result.Message.ToolCalls = append(result.Message.ToolCalls, calls[i])
		}
		yield(model.StreamEvent{Type: model.EventCompleted, Response: result}, nil)
	}
}

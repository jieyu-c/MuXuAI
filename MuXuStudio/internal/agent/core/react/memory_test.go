package react

import (
	"context"
	"errors"
	"testing"

	"jieyuc.cn/muxu/studio/internal/agent/core"
	"jieyuc.cn/muxu/studio/internal/agent/core/memory"
	"jieyuc.cn/muxu/studio/internal/agent/core/schema"
)

type memoryStub struct {
	snapshot           *memory.Snapshot
	request            *memory.CommitRequest
	loads              int
	loadErr, commitErr error
}

// Load 记录恢复次数并返回预设快照。
func (m *memoryStub) Load(context.Context, memory.Scope) (*memory.Snapshot, error) {
	m.loads++
	return m.snapshot, m.loadErr
}

// Commit 捕获本轮轨迹，模拟存储失败。
func (m *memoryStub) Commit(_ context.Context, req *memory.CommitRequest) error {
	m.request = req
	return m.commitErr
}

// Clear 满足记忆协议，本组测试不调用清空操作。
func (*memoryStub) Clear(context.Context, memory.Scope) error { return nil }

type reasonFunc func(context.Context, *ReasoningRequest) (*Decision, error)

// Reason 将推理请求转交给测试函数。
func (f reasonFunc) Reason(ctx context.Context, req *ReasoningRequest) (*Decision, error) {
	return f(ctx, req)
}

type actorStub struct{}

// Act 返回与工具调用匹配的观察结果。
func (actorStub) Act(_ context.Context, calls []schema.ToolCall) ([]Observation, error) {
	return []Observation{{ToolCallID: calls[0].ID, Content: "result"}}, nil
}

// TestRunMemoryTrace 验证历史恢复、完整工具轨迹及消息副本隔离。
func TestRunMemoryTrace(t *testing.T) {
	history := schema.UserMessage("old")
	input := schema.UserMessage("new")
	store := &memoryStub{snapshot: &memory.Snapshot{Revision: 7, Turns: []memory.Turn{{Messages: []*schema.Message{history}}}}}
	agent := NewReactAgent(&Config{Instructions: "instructions", Memory: store})
	agent.actor = actorStub{}
	calls := 0
	agent.reason = reasonFunc(func(_ context.Context, req *ReasoningRequest) (*Decision, error) {
		calls++
		if calls == 1 {
			if len(req.Messages) != 3 || req.Messages[0].Role != schema.ROLE_SYSTEM || req.Messages[1].Content != "old" || req.Messages[2].Content != "new" {
				t.Fatalf("unexpected context: %+v", req.Messages)
			}
			req.Messages[1].Content = "changed"
			return &Decision{Message: &schema.Message{Role: schema.ROLE_ASSISTANT, ToolCalls: []schema.ToolCall{{ID: "call", Name: "test"}}}}, nil
		}
		if len(req.Messages) != 5 || req.Messages[4].ToolCallID != "call" {
			t.Fatal("missing tool observation")
		}
		return &Decision{Message: &schema.Message{Role: schema.ROLE_ASSISTANT, Content: "done"}}, nil
	})
	scope := memory.Scope{OwnerID: "owner", AgentID: "agent", SessionID: "session"}
	reply, err := agent.Run(context.Background(), []*schema.Message{input}, &core.Runtime{Scope: &scope})
	if err != nil {
		t.Fatal(err)
	}
	req := store.request
	if req == nil || req.Scope != scope || req.ExpectedRevision != 7 || req.Turn.ID == "" {
		t.Fatalf("unexpected commit: %+v", req)
	}
	if len(req.Turn.Messages) != 4 || req.Turn.Messages[0].Content != "new" || req.Turn.Messages[1].ToolCalls[0].ID != "call" || req.Turn.Messages[2].ToolCallID != "call" || req.Turn.Messages[3].Content != "done" {
		t.Fatalf("incomplete trace: %+v", req.Turn.Messages)
	}
	reply.Content = "mutated"
	input.Content = "mutated"
	if history.Content != "old" || req.Turn.Messages[0].Content != "new" || req.Turn.Messages[3].Content != "done" {
		t.Fatal("messages share mutable state")
	}
}

// TestRunWithoutScope 验证两种空运行配置都不访问框架记忆。
func TestRunWithoutScope(t *testing.T) {
	for _, runtime := range []*core.Runtime{nil, {}} {
		store := &memoryStub{loadErr: errors.New("must not load")}
		agent := NewReactAgent(&Config{Memory: store})
		agent.reason = reasonFunc(func(_ context.Context, req *ReasoningRequest) (*Decision, error) {
			if len(req.Messages) != 1 || req.Messages[0].Content != "provided history" {
				t.Fatal("caller context changed")
			}
			return &Decision{Message: &schema.Message{Content: "done"}}, nil
		})
		if _, err := agent.Run(context.Background(), []*schema.Message{schema.UserMessage("provided history")}, runtime); err != nil {
			t.Fatal(err)
		}
		if store.loads != 0 || store.request != nil {
			t.Fatal("unexpected memory access")
		}
	}
}

// TestRunMemoryFailures 验证失败不提交、配置校验及提交错误保留最终回复。
func TestRunMemoryFailures(t *testing.T) {
	failure := errors.New("failure")
	scope := &memory.Scope{OwnerID: "owner", AgentID: "agent", SessionID: "session"}
	for _, stage := range []string{"missing", "invalid", "load", "nil snapshot", "reason", "cancel", "commit"} {
		t.Run(stage, func(t *testing.T) {
			store := &memoryStub{snapshot: &memory.Snapshot{}}
			agent := NewReactAgent(&Config{Memory: store})
			runtime := &core.Runtime{Scope: scope}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			agent.reason = reasonFunc(func(context.Context, *ReasoningRequest) (*Decision, error) {
				if stage == "reason" {
					return nil, failure
				}
				if stage == "cancel" {
					cancel()
				}
				return &Decision{Message: &schema.Message{Content: "done"}}, nil
			})
			switch stage {
			case "missing":
				agent.memory = nil
			case "invalid":
				runtime.Scope = &memory.Scope{}
			case "load":
				store.loadErr = failure
			case "nil snapshot":
				store.snapshot = nil
			case "commit":
				store.commitErr = failure
			}
			reply, err := agent.Run(ctx, nil, runtime)
			if err == nil {
				t.Fatal("expected error")
			}
			if stage == "commit" {
				if reply == nil || reply.Content != "done" || !errors.Is(err, failure) {
					t.Fatal("commit error lost result or cause")
				}
			} else if store.request != nil {
				t.Fatal("failed run committed memory")
			}
		})
	}
}

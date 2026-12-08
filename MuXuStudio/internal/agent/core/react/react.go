package react

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"jieyuc.cn/muxu/studio/internal/agent/core"
	"jieyuc.cn/muxu/studio/internal/agent/core/memory"
	"jieyuc.cn/muxu/studio/internal/agent/core/model"
	"jieyuc.cn/muxu/studio/internal/agent/core/schema"
	"jieyuc.cn/muxu/studio/internal/agent/core/tools"
)

type ReActAgent struct {
	core.Agent
	reason Reasoner
	actor  Actor
	memory memory.ShortTermMemory
}

// Config 定义智能体的基本信息、模型、可用工具和可选记忆组件。
type Config struct {
	Name         string
	Instructions string
	Model        model.Model
	Tools        []tools.Tool
	Memory       memory.ShortTermMemory
}

// NewReactAgent 根据配置创建智能体，并在内部组装推理器和工具执行器。
func NewReactAgent(cfg *Config) *ReActAgent {
	agent := &ReActAgent{Agent: core.Agent{
		Name:         cfg.Name,
		Instructions: cfg.Instructions,
		Model:        cfg.Model,
		Tools:        append([]tools.Tool(nil), cfg.Tools...),
	}}
	agent.memory = cfg.Memory
	agent.reason = NewModelReasoner(agent.Model)
	agent.actor = &toolActor{tools: agent.Tools}
	return agent
}

var _ core.Runner = (*ReActAgent)(nil)

// Run 交替执行推理和工具调用。Scope 为空时，msgs 是调用方维护的完整上下文；
// 否则 msgs 仅为本轮新增输入，成功后提交完整轨迹。提交失败时同时返回最终回复和错误。
func (r *ReActAgent) Run(ctx context.Context, msgs []*schema.Message, runtime *core.Runtime) (*schema.Message, error) {
	if r.reason == nil {
		return nil, fmt.Errorf("react: reasoner is not configured")
	}

	var scope memory.Scope
	var snapshot *memory.Snapshot
	if runtime != nil && runtime.Scope != nil {
		scope = *runtime.Scope
		if err := scope.Validate(); err != nil {
			return nil, err
		}
		if r.memory == nil {
			return nil, fmt.Errorf("react: memory is not configured")
		}
		var err error
		snapshot, err = r.memory.Load(ctx, scope)
		if err != nil {
			return nil, fmt.Errorf("react: load memory: %w", err)
		}
		if snapshot == nil {
			return nil, fmt.Errorf("react: memory returned a nil snapshot")
		}
	}

	// 深拷贝输入和历史，避免模型修改调用方或记忆组件持有的消息。
	messages := make([]*schema.Message, 0, len(msgs)+1)
	if r.Instructions != "" {
		messages = append(messages, &schema.Message{Role: schema.ROLE_SYSTEM, Content: r.Instructions})
	}
	if snapshot != nil {
		for _, turn := range snapshot.Turns {
			messages = append(messages, cloneMessages(turn.Messages)...)
		}
	}
	turnStart := len(messages)
	messages = append(messages, cloneMessages(msgs)...)
	turnID := ""
	if snapshot != nil {
		turnID = uuid.NewString()
	}
	definitions := make([]schema.ToolDefinition, 0, len(r.Tools))
	for _, tool := range r.Tools {
		definitions = append(definitions, tool.Definition())
	}

	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		decision, err := r.reason.Reason(ctx, &ReasoningRequest{Messages: messages, Tools: definitions})
		if err != nil {
			return nil, fmt.Errorf("react: reason: %w", err)
		}
		if decision == nil || decision.Message == nil {
			return nil, fmt.Errorf("react: reasoner returned an empty decision")
		}
		message := decision.Message
		if len(message.ToolCalls) == 0 {
			if snapshot != nil {
				if err := ctx.Err(); err != nil {
					return nil, err
				}
				trace := cloneMessages(messages[turnStart:])
				trace = append(trace, cloneMessages([]*schema.Message{message})...)
				err := r.memory.Commit(ctx, &memory.CommitRequest{
					Scope: scope, ExpectedRevision: snapshot.Revision,
					Turn: memory.Turn{ID: turnID, Messages: trace},
				})
				if err != nil {
					return message, fmt.Errorf("react: commit memory: %w", err)
				}
			}
			return message, nil
		}
		messages = append(messages, message)
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if r.actor == nil {
			return nil, fmt.Errorf("react: actor is not configured")
		}
		observations, err := r.actor.Act(ctx, message.ToolCalls)
		if err != nil {
			return nil, fmt.Errorf("react: act: %w", err)
		}
		for _, observation := range observations {
			messages = append(messages, &schema.Message{
				Role:       schema.ROLE_TOOL,
				Content:    observation.Content,
				ToolCallID: observation.ToolCallID,
			})
		}
	}
}

// cloneMessages 复制消息及工具调用切片，隔离运行期间的可变状态。
func cloneMessages(messages []*schema.Message) []*schema.Message {
	result := make([]*schema.Message, len(messages))
	for i, message := range messages {
		if message == nil {
			continue
		}
		copied := *message
		copied.ToolCalls = append([]schema.ToolCall(nil), message.ToolCalls...)
		result[i] = &copied
	}
	return result
}

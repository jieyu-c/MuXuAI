package react

import (
	"context"
	"fmt"

	"jieyuc.cn/muxu/studio/internal/agent/core/model"
	"jieyuc.cn/muxu/studio/internal/agent/core/schema"
)

type Reasoner interface {
	Reason(context.Context, *ReasoningRequest) (*Decision, error)
}

type ReasoningRequest struct {
	Messages []*schema.Message
	Tools    []schema.ToolDefinition
}

type Decision struct {
	Message *schema.Message
}

type ModelReasoner struct {
	model model.Model
}

var _ Reasoner = (*ModelReasoner)(nil)

// NewModelReasoner 使用配置的模型创建推理器。
func NewModelReasoner(model model.Model) *ModelReasoner {
	return &ModelReasoner{
		model: model,
	}
}

// Reason 将消息和工具定义交给模型，并将模型回复转换为推理决策。
func (m *ModelReasoner) Reason(ctx context.Context, req *ReasoningRequest) (*Decision, error) {
	if req == nil {
		return nil, fmt.Errorf("react: reasoning request is nil")
	}
	if m.model == nil {
		return nil, fmt.Errorf("react: model is not configured")
	}
	resp, err := m.model.Generate(ctx, &model.Request{
		Messages: req.Messages,
		Tools:    req.Tools,
	})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.Message == nil {
		return nil, fmt.Errorf("react: model returned an empty response")
	}
	return &Decision{Message: resp.Message}, nil
}

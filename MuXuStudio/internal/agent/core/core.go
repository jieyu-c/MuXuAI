package core

import (
	"context"

	"jieyuc.cn/muxu/studio/internal/agent/core/memory"
	"jieyuc.cn/muxu/studio/internal/agent/core/model"
	"jieyuc.cn/muxu/studio/internal/agent/core/schema"
	"jieyuc.cn/muxu/studio/internal/agent/core/tools"
)

type Agent struct {
	Name         string      `json:"name"`
	Instructions string      `json:"instructions"`
	Model        model.Model `json:"model"`
	Tools        []tools.Tool
}

// Runtime 保存单次运行配置；执行期间由框架只读使用。
// Scope 为空时，调用方自行维护历史，框架不访问记忆组件。
type Runtime struct {
	Scope *memory.Scope
}

type Runner interface {
	Run(context.Context, []*schema.Message, *Runtime) (*schema.Message, error)
}

// Package memory 定义智能体运行时的短期记忆协议，不依赖具体存储。
package memory

import (
	"context"
	"errors"

	"jieyuc.cn/muxu/studio/internal/agent/core/schema"
)

var (
	// ErrInvalidScope 表示作用域缺少必要的隔离标识。
	ErrInvalidScope = errors.New("memory: invalid scope")
	// ErrConflict 表示快照已失效或轮次 ID 对应的内容不一致。
	ErrConflict = errors.New("memory: revision or turn conflict")
)

// Scope 标识独立的会话；OwnerID 应由调用方从可信身份取得。
// AgentID 使用稳定标识，不应使用可变的展示名称。
type Scope struct {
	OwnerID   string
	AgentID   string
	SessionID string
}

// Validate 检查作用域是否包含完整的隔离标识。
func (s Scope) Validate() error {
	if s.OwnerID == "" || s.AgentID == "" || s.SessionID == "" {
		return ErrInvalidScope
	}
	return nil
}

// Turn 保存本轮新增输入、完整工具交互和最终回复，不包含历史与系统指令。
type Turn struct {
	ID       string
	Messages []*schema.Message
}

// Snapshot 保存按时间排序的完整轮次及用于并发检查的版本。
type Snapshot struct {
	Revision uint64
	Turns    []Turn
}

// CommitRequest 表示一次成功轮次的原子追加。
type CommitRequest struct {
	Scope            Scope
	ExpectedRevision uint64
	Turn             Turn
}

// ShortTermMemory 定义跨运行的记忆能力，实现必须支持并发访问。
// 读写消息须深拷贝，不能与调用方共享可变消息或工具调用切片。
type ShortTermMemory interface {
	// Load 返回一致性快照；不存在或过期时返回非 nil 的空快照。
	Load(context.Context, Scope) (*Snapshot, error)
	// Commit 原子追加完整轮次并检查版本。相同 ID 和内容重复提交须幂等成功，
	// 且幂等检查优先于版本检查；相同 ID 不同内容或版本失效返回 ErrConflict。
	Commit(context.Context, *CommitRequest) error
	// Clear 清空内容并使旧快照失效；过期也必须防止旧版本重新写入。
	Clear(context.Context, Scope) error
}

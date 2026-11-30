package middlewire

import (
	"context"
	"log/slog"

	"github.com/go-kratos/kratos/v3/middleware"
	"github.com/go-kratos/kratos/v3/middleware/recovery"
)

// Recovery 保留 Kratos 的异常恢复行为，同时从日志中移除请求体，避免泄露登录、注册凭证。
func Recovery() middleware.Middleware {
	logger := slog.New(withoutRequest{handler: slog.Default().Handler()})
	return recovery.Recovery(recovery.WithLogger(logger))
}

type withoutRequest struct{ handler slog.Handler }

// Enabled 沿用底层日志处理器的级别过滤规则。
func (h withoutRequest) Enabled(ctx context.Context, level slog.Level) bool {
	return h.handler.Enabled(ctx, level)
}

// Handle 复制日志记录并移除 request 属性后再输出。
func (h withoutRequest) Handle(ctx context.Context, record slog.Record) error {
	clean := slog.NewRecord(record.Time, record.Level, record.Message, record.PC)
	record.Attrs(func(attr slog.Attr) bool {
		if attr.Key != "request" {
			clean.AddAttrs(attr)
		}
		return true
	})
	return h.handler.Handle(ctx, clean)
}

// WithAttrs 过滤预绑定的 request 属性，避免请求凭证进入日志。
func (h withoutRequest) WithAttrs(attrs []slog.Attr) slog.Handler {
	filtered := make([]slog.Attr, 0, len(attrs))
	for _, attr := range attrs {
		if attr.Key != "request" {
			filtered = append(filtered, attr)
		}
	}
	return withoutRequest{handler: h.handler.WithAttrs(filtered)}
}

// WithGroup 保留请求过滤能力并创建指定日志分组。
func (h withoutRequest) WithGroup(name string) slog.Handler {
	return withoutRequest{handler: h.handler.WithGroup(name)}
}

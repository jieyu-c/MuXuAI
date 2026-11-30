// Package identity 通过请求上下文传递已认证的用户身份。
package identity

import "context"

type userIDKey struct{}

// withUserID 仅由包内认证成功后的逻辑调用，避免写入不可信身份。
func withUserID(ctx context.Context, id int) context.Context {
	return context.WithValue(ctx, userIDKey{}, id)
}

// UserID 从当前或派生上下文读取已认证用户 ID；缺失或非正数视为未认证。
func UserID(ctx context.Context) (int, bool) {
	id, ok := ctx.Value(userIDKey{}).(int)
	return id, ok && id > 0
}

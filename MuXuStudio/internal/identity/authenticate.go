package identity

import (
	"context"
	"strconv"
	"strings"

	"github.com/go-kratos/kratos/v3/errors"
	"github.com/go-kratos/kratos/v3/middleware"
	"github.com/go-kratos/kratos/v3/transport"
)

// TokenVerifier 必须验证令牌真实性和有效期，再返回十进制正整数用户 ID。
// 无效令牌必须返回错误。
type TokenVerifier interface {
	Verify(ctx context.Context, token string) (userID string, err error)
}

// Authenticate 验证 Bearer 令牌，并将可信用户 ID 写入请求上下文。
// 缺少传输信息、校验器或有效认证头，以及无效身份均拒绝访问。
func Authenticate(verifier TokenVerifier) middleware.Middleware {
	return func(next middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req any) (any, error) {
			unauthorized := func() (any, error) {
				return nil, errors.Unauthorized("UNAUTHORIZED", "Token 缺失、无效或已过期")
			}
			tr, ok := transport.FromServerContext(ctx)
			if !ok {
				return unauthorized()
			}
			headers := tr.RequestHeader()
			if headers == nil {
				return unauthorized()
			}
			values := headers.Values("Authorization")
			if len(values) != 1 {
				return unauthorized()
			}
			parts := strings.Fields(values[0])
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || verifier == nil {
				return unauthorized()
			}
			userID, err := verifier.Verify(ctx, parts[1])
			if err != nil || userID == "" {
				return unauthorized()
			}
			id, err := strconv.Atoi(userID)
			if err != nil || id <= 0 {
				return unauthorized()
			}
			return next(withUserID(ctx, id), req)
		}
	}
}

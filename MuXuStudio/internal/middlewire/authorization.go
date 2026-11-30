package middlewire

import (
	"context"

	"github.com/go-kratos/kratos/v3/middleware"
	khttp "github.com/go-kratos/kratos/v3/transport/http"
	"jieyuc.cn/muxu/studio/internal/identity"
)

// Route 通过 HTTP 方法和路径精确标识公开接口。
// 忽略查询参数，方法使用 POST 等大写形式。
type Route struct {
	Method string
	Path   string
}

// Authorization 放行显式配置的公开 HTTP 路由，其余请求交由身份认证处理。
// 非 HTTP 请求不会匹配公开路由。
func Authorization(verifier identity.TokenVerifier, publicRoutes ...Route) middleware.Middleware {
	public := make(map[Route]struct{}, len(publicRoutes))
	for _, route := range publicRoutes {
		public[route] = struct{}{}
	}
	authenticate := identity.Authenticate(verifier)
	return func(next middleware.Handler) middleware.Handler {
		protected := authenticate(next)
		return func(ctx context.Context, req any) (any, error) {
			if request, ok := khttp.RequestFromServerContext(ctx); ok && request != nil && request.URL != nil {
				if _, allowed := public[Route{Method: request.Method, Path: request.URL.Path}]; allowed {
					return next(ctx, req)
				}
			}
			return protected(ctx, req)
		}
	}
}

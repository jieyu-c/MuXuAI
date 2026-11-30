//go:build wireinject
// +build wireinject

// 构建标签确保此注入声明仅用于 Wire 生成，不参与正常构建。

package main

import (
	"log/slog"

	"github.com/go-kratos/kratos/v3"
	"github.com/google/wire"
	"jieyuc.cn/muxu/studio/internal/biz"
	"jieyuc.cn/muxu/studio/internal/conf"
	"jieyuc.cn/muxu/studio/internal/data"
	"jieyuc.cn/muxu/studio/internal/server"
	"jieyuc.cn/muxu/studio/internal/service"
)

// wireApp 声明 Kratos 应用的依赖注入关系。
func wireApp(*conf.Server, *conf.Data, *slog.Logger) (*kratos.App, func(), error) {
	panic(wire.Build(server.ProviderSet, data.ProviderSet, biz.ProviderSet, service.ProviderSet, newApp))
}

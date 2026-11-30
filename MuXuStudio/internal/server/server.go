package server

import (
	"github.com/google/wire"
)

// ProviderSet 声明服务端的依赖注入构造函数。
var ProviderSet = wire.NewSet(NewHTTPServer, NewTokenManager)

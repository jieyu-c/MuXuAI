package service

import "github.com/google/wire"

// ProviderSet 声明接口适配层的依赖注入构造函数。
var ProviderSet = wire.NewSet(NewPingService, NewUserService)

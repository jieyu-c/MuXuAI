package biz

import (
	"github.com/google/wire"
	"jieyuc.cn/muxu/studio/internal/biz/user"
)

// ProviderSet 声明业务层的依赖注入构造函数。
var ProviderSet = wire.NewSet(user.NewUserUsecase)

package backend

import (
	v1 "clomery/api/post/v1"

	"github.com/google/wire"
)

// ProviderSet Post 后台模块提供者集合。
// 仓储由 post.SharedProviderSet 单独提供。
var ProviderSet = wire.NewSet(
	NewAdminAPIService,
	NewModule,
)

// Module Post 后台模块：管理端 API 实现。
type Module struct {
	AdminAPIService v1.AdminAPIService
}

// NewModule 构造函数。
func NewModule(adminAPIService v1.AdminAPIService) *Module {
	return &Module{
		AdminAPIService: adminAPIService,
	}
}

package frontend

import (
	v1 "clomery/api/post/v1"

	"github.com/google/wire"
)

// ProviderSet Post 前台模块提供者集合。
// PostBus 目前仅前台发布/订阅，放在本集合内作为单例。
// 仓储由 post.SharedProviderSet 单独提供。
var ProviderSet = wire.NewSet(
	v1.NewPostBus,
	NewAPIService,
	NewModule,
)

// Module Post 前台模块：公开 API + 事件订阅。
type Module struct {
	APIService v1.APIService
}

// NewModule 构造函数。不做副作用。
func NewModule(apiService v1.APIService) *Module {
	return &Module{
		APIService: apiService,
	}
}

package internal

import (
	"clomery/internal/infra"
	"clomery/internal/middleware"
	"clomery/internal/modules/friend"
	friendbackend "clomery/internal/modules/friend/backend"
	friendfrontend "clomery/internal/modules/friend/frontend"
	"clomery/internal/modules/post"
	postbackend "clomery/internal/modules/post/backend"
	postfrontend "clomery/internal/modules/post/frontend"
	"clomery/internal/modules/sitecfg"
	sitecfgbackend "clomery/internal/modules/sitecfg/backend"
	"clomery/internal/modules/upload"
	"clomery/internal/modules/user"

	"github.com/google/wire"
)

// ProviderSet 内部模块提供者集合
var ProviderSet = wire.NewSet(
	infra.ProviderSet,
	middleware.ProviderSet,
	user.ProviderSet,
	upload.ProviderSet,
	// post 模块
	post.SharedProviderSet,
	postfrontend.ProviderSet,
	postbackend.ProviderSet,
	// friend 模块
	friend.ProviderSet,
	friendfrontend.ProviderSet,
	friendbackend.ProviderSet,
	// sitecfg 模块
	sitecfg.ProviderSet,
	sitecfgbackend.ProviderSet,
)

package post

import (
	"clomery/internal/modules/post/repository"

	"github.com/google/wire"
)

// SharedProviderSet Post 模块在前台/后台之间共享的提供者（仓储层）。
// frontend.ProviderSet / backend.ProviderSet 不再重复声明这些构造器，避免 wire 冲突。
var SharedProviderSet = wire.NewSet(
	repository.NewPostRepository,
	repository.NewCategoryRepository,
	repository.NewTagRepository,
)

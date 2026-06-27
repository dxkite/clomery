package friend

import (
	"clomery/internal/modules/friend/backend"
	"clomery/internal/modules/friend/frontend"
	"clomery/internal/modules/friend/repository"

	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(
	repository.NewFriendRepository,
	frontend.NewAPIService,
	backend.NewAdminAPIService,
)

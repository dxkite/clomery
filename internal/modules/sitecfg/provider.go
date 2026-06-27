package sitecfg

import (
	"clomery/internal/modules/sitecfg/backend"
	"clomery/internal/modules/sitecfg/repository"

	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(
	repository.NewSiteConfigRepository,
	backend.NewAdminAPIService,
)

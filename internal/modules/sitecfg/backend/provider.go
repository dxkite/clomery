package backend

import (
	v1 "clomery/api/sitecfg/v1"

	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(
	NewAdminAPIService,
	NewModule,
)

type Module struct {
	AdminAPIService v1.AdminAPIService
}

func NewModule(adminAPIService v1.AdminAPIService) *Module {
	return &Module{AdminAPIService: adminAPIService}
}

package frontend

import (
	v1 "clomery/api/friend/v1"

	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(
	NewAPIService,
	NewModule,
)

type Module struct {
	APIService v1.APIService
}

func NewModule(apiService v1.APIService) *Module {
	return &Module{APIService: apiService}
}

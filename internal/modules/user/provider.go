package user

import (
	v1 "clomery/api/user/v1"
	"clomery/internal/modules/user/repository"
	"clomery/internal/modules/user/service"

	"github.com/google/wire"
)

// ProviderSet 仓储提供者集合
var ProviderSet = wire.NewSet(
	repository.NewUserRepository,
	repository.NewTokenRepository,
	repository.NewRoleRepository,
	service.NewUserService,
	service.NewAuthService,
	service.NewRoleService,

	service.NewPermissionService,
	service.NewTokenValidator,

	service.NewAPIRoleService,
	service.NewAPIAuthService,

	NewModule,
)

type Module struct {
	UserService v1.UserService
	AuthService v1.AuthService
	RoleService v1.RoleService
}

func NewModule(
	userService v1.UserService,
	authService v1.AuthService,
	roleService v1.RoleService,
) *Module {
	return &Module{
		UserService: userService,
		AuthService: authService,
		RoleService: roleService,
	}
}

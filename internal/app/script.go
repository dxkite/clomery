package app

import (
	"context"
	v1 "clomery/api/user/v1"
	"clomery/config"
	"clomery/internal/infra"
	"clomery/internal/modules/user/service"
	"clomery/pkg/logx"
)

// AppScript 应用脚本（用户创建等）
type AppScript struct {
	roleService       *service.RoleService
	userService       v1.UserService
	permissionService *service.PermissionService
	authCfg           *config.AuthorizerConfig
	external          *infra.Persistence
}

// NewAppScript 创建应用脚本实例
func NewAppScript(
	permissionService *service.PermissionService,
	roleService *service.RoleService,
	userService v1.UserService,
	authCfg *config.AuthorizerConfig,
	external *infra.Persistence,
) *AppScript {
	return &AppScript{
		permissionService: permissionService,
		roleService:       roleService,
		userService:       userService,
		authCfg:           authCfg,
		external:          external,
	}
}

// Run 等同于 CreateRootUser，实现 Runner。
func (s *AppScript) Run(ctx context.Context) error {
	return s.CreateRootUser(ctx)
}

// CreateRootUser 创建 root 用户
func (s *AppScript) CreateRootUser(ctx context.Context) error {
	permissionMap := map[string]struct{}{}
	for _, permission := range s.authCfg.Auths {
		if permission == "" {
			continue
		}
		permissionMap[permission] = struct{}{}
	}

	permissions := []string{}
	permissionItems := []*v1.Permission{}
	for permission := range permissionMap {
		permissions = append(permissions, permission)
		perm := &v1.Permission{Name: permission, DisplayName: permission}
		permissionItems = append(permissionItems, perm)
	}

	err := s.permissionService.SavePermissions(ctx, permissionItems)
	if err != nil {
		logx.G(ctx).WithError(err).Error("创建权限失败")
		return err
	}

	role, err := s.roleService.SaveSystemRole(ctx, &service.SaveRoleReq{
		DisplayName: "Root",
		Name:        "root",
		Permissions: permissions,
	})

	if err != nil {
		logx.G(ctx).WithError(err).Error("创建角色失败")
		return err
	}

	status := v1.UserStatusActive

	_, err = s.userService.CreateUser(ctx, &v1.CreateUserReq{
		Email:    "admin@example.com",
		Nickname: "admin",
		Password: "admin",
		RoleID:   role.ID,
		Status:   &status,
		Username: "admin",
	})

	if err != nil {
		logx.G(ctx).WithError(err).Error("创建用户失败")
		return err
	}

	return nil
}

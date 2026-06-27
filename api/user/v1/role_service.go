package v1

import "context"

// RoleService 角色服务接口
type RoleService interface {
	CreateRole(ctx context.Context, req *CreateRoleReq) (*Role, error)
	GetRole(ctx context.Context, req *GetRoleReq) (*Role, error)
	UpdateRole(ctx context.Context, req *UpdateRoleReq) (*Role, error)
	DeleteRole(ctx context.Context, req *DeleteRoleReq) error
	ListRoles(ctx context.Context, req *ListRolesReq) (*ListRolesResp, error)
	ListPermissions(ctx context.Context) ([]*Permission, error)
}

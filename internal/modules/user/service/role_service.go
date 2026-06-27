package service

import (
	"context"
	v1 "clomery/api/user/v1"
	usererrors "clomery/internal/modules/user/errors"
	"clomery/internal/modules/user/model"
	"clomery/internal/modules/user/repository"
	"clomery/pkg/errorx"
	"clomery/pkg/logx"
	"clomery/pkg/xid"
)

// RoleService 角色服务实现
type RoleService struct {
	roleRepo repository.RoleRepository
	ps       *PermissionService
}

// NewAPIRoleService 创建角色服务
func NewAPIRoleService(svr *RoleService) v1.RoleService {
	return svr
}

func NewRoleService(
	roleRepo repository.RoleRepository,
	permissionService *PermissionService,
) *RoleService {
	return &RoleService{
		roleRepo: roleRepo,
		ps:       permissionService,
	}
}

// CreateRole 创建角色
func (s *RoleService) CreateRole(ctx context.Context, req *v1.CreateRoleReq) (*v1.Role, error) {
	logx.G(ctx).WithField("req", req).Info("CreateRole")

	// 检查角色名称是否已存在
	existing, err := s.roleRepo.GetByName(ctx, req.Name)
	if err != nil && !errorx.IsNotFound(err) {
		return nil, err
	}
	if existing != nil {
		return nil, usererrors.ErrRoleAlreadyExists
	}

	// 创建角色
	role := &model.Role{
		Name:        req.Name,
		DisplayName: req.DisplayName,
		Description: req.Description,
		Status:      "active", // 默认状态为启用
		Permissions: make([]string, 0),
		Type:        "user",
	}
	role.ID = xid.NewInt64()
	// 如果有权限，直接使用
	if len(req.Permissions) > 0 {
		role.Permissions = req.Permissions
	}

	permissions, err := s.ps.ListPermissionByName(ctx, req.Permissions)
	if err != nil {
		return nil, err
	}

	if err := s.roleRepo.Create(ctx, role); err != nil {
		return nil, err
	}

	return &v1.Role{
		ID:          xid.FormatID(role.ID),
		Name:        role.Name,
		DisplayName: role.DisplayName,
		Description: role.Description,
		Status:      role.Status,
		Permissions: convertPermissionsToVo(permissions),
	}, nil
}

type SaveRoleReq struct {
	Name        string   `json:"name" binding:"required,min=3,max=50"`
	DisplayName string   `json:"display_name" binding:"required,min=1,max=100"`
	Description string   `json:"description,omitempty" validate:"omitempty,max=255"`
	Permissions []string `json:"permissions,omitempty"`
}

func (s *RoleService) SaveSystemRole(ctx context.Context, req *SaveRoleReq) (*v1.Role, error) {
	logx.G(ctx).WithField("req", req).Info("CreateRole")

	permissions, err := s.ps.ListPermissionByName(ctx, req.Permissions)
	if err != nil {
		return nil, err
	}

	// 检查角色名称是否已存在
	role, err := s.roleRepo.GetByName(ctx, req.Name)
	if err != nil && !errorx.IsNotFound(err) {
		return nil, err
	}

	if role != nil {

		if req.Name != "" {
			role.Name = req.Name
		}
		if req.DisplayName != "" {
			role.DisplayName = req.DisplayName
		}
		if req.Description != "" {
			role.Description = req.Description
		}
		if req.Permissions != nil {
			role.Permissions = req.Permissions
		}
		// 保存更新
		if err := s.roleRepo.Update(ctx, role); err != nil {
			return nil, err
		}

		return s.get(ctx, role.ID)
	}

	// 创建角色
	role = &model.Role{
		Name:        req.Name,
		DisplayName: req.DisplayName,
		Description: req.Description,
		Status:      "active", // 默认状态为启用
		Permissions: req.Permissions,
		Type:        model.RoleTypeUser,
	}

	if err := s.roleRepo.Create(ctx, role); err != nil {
		return nil, err
	}

	return &v1.Role{
		ID:          xid.FormatID(role.ID),
		Name:        role.Name,
		DisplayName: role.DisplayName,
		Description: role.Description,
		Status:      role.Status,
		Permissions: convertPermissionsToVo(permissions),
	}, nil
}

// GetRole 根据ID获取角色
func (s *RoleService) GetRole(ctx context.Context, req *v1.GetRoleReq) (*v1.Role, error) {
	roleID, err := xid.ParseID(req.ID)
	if err != nil {
		return nil, usererrors.ErrInvalidRoleID
	}

	return s.get(ctx, roleID)
}

// getById
func (s *RoleService) get(ctx context.Context, roleID int64) (*v1.Role, error) {
	role, err := s.roleRepo.GetByID(ctx, roleID)
	if err != nil {
		return nil, err
	}

	permissions, err := s.ps.ListPermissionByName(ctx, role.Permissions)
	if err != nil {
		return nil, err
	}
	return &v1.Role{
		ID:          xid.FormatID(role.ID),
		Name:        role.Name,
		DisplayName: role.DisplayName,
		Description: role.Description,
		Status:      role.Status,
		Permissions: convertPermissionsToVo(permissions),
	}, nil
}

// UpdateRole 更新角色
func (s *RoleService) UpdateRole(ctx context.Context, req *v1.UpdateRoleReq) (*v1.Role, error) {
	// 获取角色ID
	roleID, err := xid.ParseID(req.Id)
	if err != nil {
		return nil, usererrors.ErrInvalidRoleID
	}

	// 获取角色
	role, err := s.roleRepo.GetByID(ctx, roleID)
	if err != nil {
		return nil, err
	}

	if role.Type == model.RoleTypeSystem {
		return nil, errorx.NewForbidden("系统角色不允许修改")
	}

	// 更新字段
	if req.Name != "" {
		role.Name = req.Name
	}
	if req.DisplayName != "" {
		role.DisplayName = req.DisplayName
	}
	if req.Description != "" {
		role.Description = req.Description
	}
	if req.Status != nil {
		role.Status = *req.Status
	}

	if req.Permissions != nil {
		_, err := s.ps.ListPermissionByName(ctx, req.Permissions)
		if err != nil {
			return nil, err
		}
		role.Permissions = req.Permissions
	}

	// 保存更新
	if err := s.roleRepo.Update(ctx, role); err != nil {
		return nil, err
	}

	return s.get(ctx, roleID)
}

// DeleteRole 删除角色
func (s *RoleService) DeleteRole(ctx context.Context, req *v1.DeleteRoleReq) error {
	roleID, err := xid.ParseID(req.ID)
	if err != nil {
		return usererrors.ErrInvalidRoleID
	}

	// 获取角色
	role, err := s.roleRepo.GetByID(ctx, roleID)
	if err != nil {
		return err
	}

	if role.Type == model.RoleTypeSystem {
		return errorx.NewForbidden("系统角色不允许修改")
	}

	return s.roleRepo.Delete(ctx, roleID)
}

// ListRoles 获取角色列表
func (s *RoleService) ListRoles(ctx context.Context, req *v1.ListRolesReq) (*v1.ListRolesResp, error) {
	// 计算偏移量
	offset := (req.Page - 1) * req.PageSize
	if offset < 0 {
		offset = 0
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}

	roles, total, err := s.roleRepo.List(ctx, offset, req.PageSize)
	if err != nil {
		return nil, err
	}

	// 转换为响应格式
	resp := make([]*v1.Role, len(roles))
	for i, role := range roles {
		permissions, err := s.ps.ListPermissionByName(ctx, role.Permissions)
		if err != nil {
			return nil, err
		}
		resp[i] = &v1.Role{
			ID:          xid.FormatID(role.ID),
			Name:        role.Name,
			DisplayName: role.DisplayName,
			Description: role.Description,
			Status:      role.Status,
			Permissions: convertPermissionsToVo(permissions),
		}
	}

	return &v1.ListRolesResp{
		Total: total,
		Items: resp,
	}, nil
}

// ListPermissions
func (s *RoleService) ListPermissions(ctx context.Context) ([]*v1.Permission, error) {
	permissions, err := s.ps.ListPermissions(ctx)
	if err != nil {
		return nil, err
	}
	return convertPermissionsToVo(permissions), nil
}

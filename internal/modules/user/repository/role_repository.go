package repository

import (
	"context"
	"clomery/internal/infra"
	"clomery/internal/modules/user/errors"
	"clomery/internal/modules/user/model"
	"clomery/pkg/errorx"

	"gorm.io/gorm"
)

// RoleRepository 角色仓储接口
type RoleRepository interface {
	Create(ctx context.Context, role *model.Role) error
	GetByID(ctx context.Context, roleID int64) (*model.Role, error)
	GetByName(ctx context.Context, name string) (*model.Role, error)
	Update(ctx context.Context, role *model.Role) error
	Delete(ctx context.Context, roleID int64) error
	List(ctx context.Context, offset, limit int) ([]*model.Role, int64, error)
	ListPermissions(ctx context.Context) ([]*model.Permission, error)
	SavePermission(ctx context.Context, permission []*model.Permission) error
}

// roleRepository 角色仓储实现
type roleRepository struct {
	db *gorm.DB
}

// NewRoleRepository 创建角色仓储
func NewRoleRepository(ext *infra.Persistence) RoleRepository {
	return &roleRepository{db: ext.DB}
}

// Create 创建角色
func (r *roleRepository) Create(ctx context.Context, role *model.Role) error {
	if err := r.db.WithContext(ctx).Model(model.Role{}).Create(role).Error; err != nil {
		return errorx.System(err)
	}
	return nil
}

// GetByID 根据ID获取角色
func (r *roleRepository) GetByID(ctx context.Context, roleID int64) (*model.Role, error) {
	var role model.Role
	if err := r.db.WithContext(ctx).Where("id = ?", roleID).First(&role).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrRoleNotFound
		}
		return nil, errorx.System(err)
	}
	return &role, nil
}

// GetByName 根据名称获取角色
func (r *roleRepository) GetByName(ctx context.Context, name string) (*model.Role, error) {
	var role model.Role
	if err := r.db.WithContext(ctx).Model(&role).Where("name = ?", name).First(&role).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrRoleNotFound
		}
		return nil, errorx.System(err)
	}
	return &role, nil
}

// Update 更新角色
func (r *roleRepository) Update(ctx context.Context, role *model.Role) error {
	if err := r.db.WithContext(ctx).Save(role).Error; err != nil {
		return errorx.System(err)
	}
	return nil
}

// Delete 删除角色
func (r *roleRepository) Delete(ctx context.Context, roleID int64) error {
	if err := r.db.WithContext(ctx).Delete(&model.Role{}, roleID).Error; err != nil {
		return errorx.System(err)
	}
	return nil
}

// List 获取角色列表
func (r *roleRepository) List(ctx context.Context, offset, limit int) ([]*model.Role, int64, error) {
	var roles []*model.Role
	var total int64

	if err := r.db.WithContext(ctx).Model(&model.Role{}).Count(&total).Error; err != nil {
		return nil, 0, errorx.System(err)
	}

	if err := r.db.WithContext(ctx).Offset(offset).Limit(limit).Find(&roles).Error; err != nil {
		return nil, 0, errorx.System(err)
	}

	return roles, total, nil
}

func (r roleRepository) ListPermissions(ctx context.Context) ([]*model.Permission, error) {
	var permissions []*model.Permission
	if err := r.db.WithContext(ctx).Model(model.Permission{}).Find(&permissions).Error; err != nil {
		return nil, errorx.System(err)
	}
	return permissions, nil
}

func (r *roleRepository) SavePermission(ctx context.Context, permission []*model.Permission) error {
	if err := r.db.WithContext(ctx).Model(model.Permission{}).Save(permission).Error; err != nil {
		return errorx.System(err)
	}
	return nil
}

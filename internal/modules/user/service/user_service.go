package service

import (
	"context"
	v1 "clomery/api/user/v1"
	"clomery/internal/middleware"
	usererrors "clomery/internal/modules/user/errors"
	"clomery/internal/modules/user/model"
	"clomery/internal/modules/user/repository"
	"clomery/pkg/errorx"
	"clomery/pkg/xid"

	"github.com/samber/lo"
)

// userService 用户服务实现
type userService struct {
	userRepo repository.UserRepository
	roleRepo repository.RoleRepository
}

// NewUserService 创建用户服务
func NewUserService(userRepo repository.UserRepository, roleRepo repository.RoleRepository) v1.UserService {
	return &userService{userRepo: userRepo, roleRepo: roleRepo}
}

// CreateUser 创建用户
func (s *userService) CreateUser(ctx context.Context, req *v1.CreateUserReq) (*v1.User, error) {
	// 检查用户名是否已存在
	_, err := s.userRepo.GetByUsername(ctx, req.Username)
	if err == nil {
		return nil, usererrors.ErrUsernameExists
	}

	// 检查邮箱是否已存在
	_, err = s.userRepo.GetByEmail(ctx, req.Email)
	if err == nil {
		return nil, usererrors.ErrEmailExists
	}

	roleId, _ := xid.ParseID(req.RoleID)

	if roleId > 0 {
		_, err := s.roleRepo.GetByID(ctx, roleId)
		if err != nil {
			return nil, usererrors.ErrInvalidRoleID
		}
	}

	password, err := HashPassword(req.Password)
	if err != nil {
		return nil, errorx.System(err)
	}

	// 创建用户
	user := &model.User{
		Username: req.Username,
		Email:    req.Email,
		Password: password,
		Nickname: req.Nickname,
		Status:   v1.UserStatusActive,
		RoleID:   roleId,
	}

	user.ID = xid.NewInt64()

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	return &v1.User{
		ID:       xid.FormatID(user.ID),
		Username: user.Username,
		Email:    user.Email,
		Nickname: user.Nickname,
		Avatar:   user.Avatar,
		Status:   user.Status,
	}, nil
}

// GetUser 根据 ID 获取用户
func (s *userService) GetUser(ctx context.Context, req *v1.GetUserReq) (*v1.User, error) {
	userID, err := xid.ParseID(req.ID)
	if err != nil {
		return nil, usererrors.ErrInvalidUserID
	}

	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &v1.User{
		ID:       xid.FormatID(user.ID),
		Username: user.Username,
		Email:    user.Email,
		Nickname: user.Nickname,
		Avatar:   user.Avatar,
		Status:   user.Status,
	}, nil
}

// UpdateUser 更新用户
func (s *userService) UpdateUser(ctx context.Context, req *v1.UpdateUserReq) (*v1.User, error) {
	userID, err := xid.ParseID(req.ID)
	if err != nil {
		return nil, usererrors.ErrInvalidUserID
	}

	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if req.Nickname != "" {
		user.Nickname = req.Nickname
	}

	if req.Avatar != "" {
		user.Avatar = req.Avatar
	}

	if req.Status != nil {
		if !v1.IsValidUserStatus(*req.Status) {
			return nil, usererrors.ErrInvalidUserStatus
		}
		user.Status = *req.Status
	}

	if req.RoleID != "" {
		role, err := s.roleRepo.GetByID(ctx, user.RoleID)
		if err != nil {
			return nil, usererrors.ErrInvalidRoleID
		}

		roleID, err := xid.ParseID(req.RoleID)
		if err != nil {
			return nil, usererrors.ErrInvalidRoleID
		}

		if roleID != user.RoleID {
			currentUser, err := middleware.CurrentUser(ctx)
			if err != nil {
				return nil, errorx.NewUnauthorized("用户未登录")
			}

			if currentUser.Role == nil {
				return nil, errorx.NewUnauthorized("权限不足")
			}

			// 检查系统角色
			// 保证至少有一个系统角色
			if role.Type == model.RoleTypeSystem {
				count, err := s.userRepo.CountByRoleId(ctx, role.ID)
				if err != nil {
					return nil, errorx.System(err)
				}
				if count <= 1 {
					return nil, usererrors.ErrCannotDeleteSystemRole
				}
			}

			// 获取下个权限
			nextRole, err := s.roleRepo.GetByID(ctx, user.RoleID)
			if err != nil {
				return nil, usererrors.ErrInvalidRoleID
			}

			// 比较权限
			if !PermissionGreatThen(lo.Map(currentUser.Role.Permissions, func(item *v1.Permission, _ int) string {
				return item.Name
			}), nextRole.Permissions) {
				return nil, errorx.NewUnauthorized("权限不足")
			}

			user.RoleID = roleID
		}
	}

	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}

	return &v1.User{
		ID:       xid.FormatID(user.ID),
		Username: user.Username,
		Email:    user.Email,
		Nickname: user.Nickname,
		Avatar:   user.Avatar,
		Status:   user.Status,
	}, nil
}

// DeleteUser 删除用户
func (s *userService) DeleteUser(ctx context.Context, req *v1.DeleteUserReq) error {
	userID, err := xid.ParseID(req.ID)
	if err != nil {
		return usererrors.ErrInvalidUserID
	}

	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return err
	}

	role, err := s.roleRepo.GetByID(ctx, user.RoleID)
	if err != nil {
		return usererrors.ErrInvalidRoleID
	}

	// 检查系统角色
	// 保证至少有一个系统角色
	if role.Type == model.RoleTypeSystem {
		count, err := s.userRepo.CountByRoleId(ctx, role.ID)
		if err != nil {
			return errorx.System(err)
		}
		if count <= 1 {
			return usererrors.ErrCannotDeleteSystemRole
		}
	}

	return s.userRepo.Delete(ctx, userID)
}

// ListUsers 获取用户列表
func (s *userService) ListUsers(ctx context.Context, req *v1.ListUsersReq) (*v1.ListUsersResp, error) {
	// 设置默认值
	page := req.Page
	if page < 1 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize
	users, total, err := s.userRepo.List(ctx, offset, pageSize)
	if err != nil {
		return nil, err
	}

	resp := make([]*v1.User, 0, len(users))
	for _, user := range users {
		resp = append(resp, &v1.User{
			ID:       xid.FormatID(user.ID),
			Username: user.Username,
			Email:    user.Email,
			Nickname: user.Nickname,
			Avatar:   user.Avatar,
			Status:   user.Status,
		})
	}

	return &v1.ListUsersResp{
		Total: total,
		Items: resp,
	}, nil
}

package service

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"time"

	v1 "clomery/api/user/v1"
	"clomery/internal/middleware"
	usererrors "clomery/internal/modules/user/errors"
	"clomery/internal/modules/user/model"
	"clomery/internal/modules/user/repository"
	"clomery/pkg/errorx"
	"clomery/pkg/xid"
)

// AuthService 认证服务实现
type AuthService struct {
	userRepo  repository.UserRepository
	tokenRepo repository.TokenRepository
	roleRepo  repository.RoleRepository
	ps        *PermissionService
}

// NewAuthService 创建认证服务
func NewAuthService(
	userRepo repository.UserRepository,
	tokenRepo repository.TokenRepository,
	roleRepo repository.RoleRepository,
	ps *PermissionService,
) *AuthService {
	return &AuthService{
		userRepo:  userRepo,
		tokenRepo: tokenRepo,
		roleRepo:  roleRepo,
		ps:        ps,
	}
}

// Register 用户注册
func (s *AuthService) Register(ctx context.Context, req *v1.RegisterReq) (*v1.RegisterResp, error) {
	// 检查用户名是否已存在
	if _, err := s.userRepo.GetByUsername(ctx, req.Username); err == nil {
		return nil, usererrors.ErrUsernameExists
	} else if !errorx.IsNotFound(err) {
		return nil, err
	}

	// 检查邮箱是否已存在
	if _, err := s.userRepo.GetByEmail(ctx, req.Email); err == nil {
		return nil, usererrors.ErrEmailExists
	} else if !errorx.IsNotFound(err) {
		return nil, err
	}

	// 密码加密
	hashedPassword, err := HashPassword(req.Password)
	if err != nil {
		return nil, errorx.System(err)
	}

	// 创建用户
	user := &model.User{
		Username: req.Username,
		Email:    req.Email,
		Password: string(hashedPassword),
		Nickname: req.Nickname,
		Status:   "active",
	}
	user.ID = xid.NewInt64()

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	return &v1.RegisterResp{
		User: convertUserToVo(user),
	}, nil
}

// Login 用户登录
func (s *AuthService) Login(ctx context.Context, req *v1.LoginReq) (*v1.LoginResp, error) {
	// 查找用户
	user, err := s.userRepo.GetByUsername(ctx, req.Username)
	if err != nil {
		if errorx.IsNotFound(err) {
			return nil, usererrors.ErrInvalidPassword
		}
		return nil, err
	}

	// 检查用户状态
	if user.Status != "active" {
		return nil, errorx.NewForbidden("用户已被禁用")
	}

	// 验证密码
	if err := ComparePassword(user.Password, req.Password); err != nil {
		return nil, usererrors.ErrInvalidPassword
	}

	// 生成 token
	tokenStr, err := generateToken()
	if err != nil {
		return nil, errorx.System(err)
	}

	// 保存 token（有效期 7 天）
	token := &model.Token{
		UserID:    user.ID,
		Token:     tokenStr,
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
	}

	if err := s.tokenRepo.Create(ctx, token); err != nil {
		return nil, err
	}

	return &v1.LoginResp{
		User:  convertUserToVo(user),
		Token: tokenStr,
	}, nil
}

// Logout 用户登出
func (s *AuthService) Logout(ctx context.Context) error {
	// 从 middleware 获取当前用户
	user, err := middleware.CurrentUser(ctx)
	if err != nil {
		return err
	}

	// 使用用户的 Session 中的 token 进行登出
	if user.Session == nil || user.Session.Token == "" {
		return errorx.NewUnauthorized("用户未登录或会话信息不完整")
	}

	return s.tokenRepo.DeleteByToken(ctx, user.Session.Token)
}

// CurrentUser 获取当前用户信息
func (s *AuthService) CurrentUser(ctx context.Context) (*v1.User, error) {
	// 从 middleware 获取当前用户
	user, err := middleware.CurrentUser(ctx)
	if err != nil {
		return nil, err
	}

	// 构建权限列表
	var permissions []*v1.Permission
	if user.Role != nil {
		permissions = user.Role.Permissions
	}

	// 转换为 API 响应格式
	permissionResp := make([]*v1.Permission, 0, len(permissions))
	for _, p := range permissions {
		permissionResp = append(permissionResp, &v1.Permission{
			Name:        p.Name,
			DisplayName: p.DisplayName,
		})
	}

	// 构建 Session 信息
	var sessionResp *v1.Session
	if user.Session != nil {
		sessionResp = &v1.Session{
			Token:     user.Session.Token,
			ExpiresAt: user.Session.ExpiresAt.Format(time.RFC3339),
		}
	}

	return &v1.User{
		ID:          user.ID,
		Username:    user.Username,
		Email:       user.Email,
		Nickname:    user.Nickname,
		Avatar:      user.Avatar,
		Status:      user.Status,
		Permissions: permissionResp,
		Session:     sessionResp,
	}, nil
}

// ValidateToken 验证 token 并返回用户信息
func (s *AuthService) ValidateToken(ctx context.Context, tok string, permission string) (*v1.Identity, error) {
	// 查找 token
	token, err := s.tokenRepo.GetByToken(ctx, tok)
	if err != nil {
		if errorx.IsNotFound(err) {
			return nil, usererrors.ErrTokenInvalid
		}
		return nil, err
	}

	// 检查 token 是否过期
	if token.ExpiresAt.Before(time.Now()) {
		// 删除过期的 token
		_ = s.tokenRepo.DeleteByToken(ctx, token.Token)
		return nil, usererrors.ErrTokenExpired
	}

	// 查找用户
	user, err := s.userRepo.GetByID(ctx, token.UserID)
	if err != nil {
		return nil, err
	}

	// 检查用户状态
	if user.Status != "active" {
		return nil, errorx.NewForbidden("用户已被禁用")
	}

	if user.RoleID == 0 {
		return &v1.Identity{
			ID:       xid.FormatID(user.ID),
			Username: user.Username,
			Email:    user.Email,
			Nickname: user.Nickname,
			Avatar:   user.Avatar,
			Status:   user.Status,
			Session: &v1.IdentitySession{
				Token:     token.Token,
				ExpiresAt: token.ExpiresAt,
			},
		}, nil
	}

	role, err := s.roleRepo.GetByID(ctx, user.RoleID)
	if err != nil {
		return nil, err
	}

	// 检查权限
	if permission != "" {
		if !role.HasPermission(permission) {
			return nil, errorx.NewForbidden("权限不足")
		}
	}

	permissions, err := s.ps.ListPermissionByName(ctx, role.Permissions)
	if err != nil {
		return nil, err
	}

	return &v1.Identity{
		ID:       xid.FormatID(user.ID),
		Username: user.Username,
		Email:    user.Email,
		Nickname: user.Nickname,
		Avatar:   user.Avatar,
		Status:   user.Status,
		Role: &v1.IdentityRole{
			ID:          xid.FormatID(role.ID),
			Name:        role.Name,
			DisplayName: role.DisplayName,
			Permissions: permissions,
		},
		Session: &v1.IdentitySession{
			Token:     token.Token,
			ExpiresAt: token.ExpiresAt,
		},
	}, nil
}

// generateToken 生成随机 token
func generateToken() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return "token_" + base64.RawURLEncoding.EncodeToString(bytes), nil
}

func NewTokenValidator(
	svr *AuthService,
) middleware.TokenValidator {
	return svr
}

func NewAPIAuthService(
	svr *AuthService,
) v1.AuthService {
	return svr
}

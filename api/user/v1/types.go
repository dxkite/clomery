package v1

import "time"

// =============================================================================
// Auth DTOs
// =============================================================================

// RegisterReq 注册请求
type RegisterReq struct {
	Username string `json:"username" validate:"required,min=3,max=50"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
	Nickname string `json:"nickname,omitempty" validate:"omitempty,max=50"`
}

type RegisterResp struct {
	User *User `json:"user,omitempty"`
}

// LoginReq 登录请求
type LoginReq struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required"`
}

// LoginResp 登录响应
type LoginResp struct {
	User  *User  `json:"user,omitempty"`
	Token string `json:"token,omitempty"`
}

// ValidateTokenReq 验证token请求
type ValidateTokenReq struct {
	Token string `json:"token" validate:"required"`
}

// AuthUserResp 认证用户响应
type AuthUserResp struct {
	User *User `json:"user,omitempty"`
}

// =============================================================================
// User DTOs
// =============================================================================

// CreateUserReq 创建用户请求
type CreateUserReq struct {
	Username string  `json:"username" validate:"required,min=3,max=50"`
	Email    string  `json:"email" validate:"required,email"`
	Password string  `json:"password" validate:"required,min=6"`
	Nickname string  `json:"nickname,omitempty" validate:"omitempty,max=50"`
	RoleID   string  `json:"role_id,omitempty"`
	Status   *string `json:"status,omitempty" validate:"omitempty,oneof=active disabled"`
}

// UpdateUserReq 更新用户请求
type UpdateUserReq struct {
	ID       string  `json:"id,omitempty"`
	Nickname string  `json:"nickname,omitempty" validate:"omitempty,max=50"`
	Avatar   string  `json:"avatar,omitempty" validate:"omitempty,url"`
	Status   *string `json:"status,omitempty" validate:"omitempty,oneof=active disabled"`
	RoleID   string  `json:"role_id,omitempty"`
}

// ListUsersReq 获取用户列表请求
type ListUsersReq struct {
	Page     int    `form:"page" validate:"omitempty,min=1"`
	PageSize int    `form:"page_size" validate:"omitempty,min=1,max=100"`
	Username string `form:"username,omitempty" validate:"omitempty,max=50"`
	Email    string `form:"email,omitempty" validate:"omitempty,email"`
	Nickname string `form:"nickname,omitempty" validate:"omitempty,max=50"`
	Status   string `form:"status,omitempty" validate:"omitempty,oneof=active disabled"`
}

// GetUserReq 获取用户请求
type GetUserReq struct {
	ID string `json:"id" validate:"required"`
}

// DeleteUserReq 删除用户请求
type DeleteUserReq struct {
	ID string `json:"id" validate:"required"`
}

// ListUsersResp 用户列表响应
type ListUsersResp struct {
	Total int64   `json:"total,omitempty"`
	Items []*User `json:"items,omitempty"`
}

// User 用户响应
type User struct {
	ID          string        `json:"id,omitempty"`
	Username    string        `json:"username,omitempty"`
	Email       string        `json:"email,omitempty"`
	Nickname    string        `json:"nickname,omitempty"`
	Avatar      string        `json:"avatar,omitempty"`
	Status      string        `json:"status,omitempty"`
	Permissions []*Permission `json:"permissions,omitempty"`
	Session     *Session      `json:"session,omitempty"`
}

// Session 会话信息（API 响应用）
type Session struct {
	Token     string `json:"token,omitempty"`
	ExpiresAt string `json:"expires_at,omitempty"`
}

// Identity 认证身份信息（用于中间件和内部服务间传递当前用户上下文）
type Identity struct {
	ID       string           `json:"id,omitempty"`
	Username string           `json:"username,omitempty"`
	Email    string           `json:"email,omitempty"`
	Nickname string           `json:"nickname,omitempty"`
	Avatar   string           `json:"avatar,omitempty"`
	Status   string           `json:"status,omitempty"`
	Role     *IdentityRole    `json:"role,omitempty"`
	Session  *IdentitySession `json:"session,omitempty"`
}

// IdentityRole 身份角色信息
type IdentityRole struct {
	ID          string        `json:"id,omitempty"`
	Name        string        `json:"name"`
	DisplayName string        `json:"display_name"`
	Permissions []*Permission `json:"permissions,omitempty"`
}

// IdentitySession 身份会话信息
type IdentitySession struct {
	Token     string    `json:"token,omitempty"`
	ExpiresAt time.Time `json:"expires_at,omitempty"`
}

// 用户状态枚举
const (
	UserStatusActive   = "active"   // 正常
	UserStatusDisabled = "disabled" // 禁用
)

// IsValidUserStatus 验证用户状态是否有效
func IsValidUserStatus(status string) bool {
	switch status {
	case UserStatusActive, UserStatusDisabled:
	}
	return false
}

// =============================================================================
// Role DTOs
// =============================================================================

// CreateRoleReq 创建角色请求
type CreateRoleReq struct {
	Name        string   `json:"name" validate:"required,min=3,max=50"`
	DisplayName string   `json:"display_name" validate:"required,min=1,max=100"`
	Description string   `json:"description,omitempty" validate:"omitempty,max=255"`
	Permissions []string `json:"permissions,omitempty"`
}

type GetRoleReq struct {
	ID string `json:"id" validate:"required"`
}

type DeleteRoleReq struct {
	ID string `json:"id" validate:"required"`
}

// UpdateRoleReq 更新角色请求
type UpdateRoleReq struct {
	Id          string   `json:"id,omitempty"`
	Name        string   `json:"name,omitempty" validate:"omitempty,min=3,max=50"`
	DisplayName string   `json:"display_name,omitempty" validate:"omitempty,min=1,max=100"`
	Description string   `json:"description,omitempty" validate:"omitempty,max=255"`
	Permissions []string `json:"permissions,omitempty"`
	Status      *string  `json:"status,omitempty" validate:"omitempty,oneof=active disabled"`
}

// ListRolesReq 获取角色列表请求
type ListRolesReq struct {
	Page        int    `form:"page" validate:"omitempty,min=1"`
	PageSize    int    `form:"page_size" validate:"omitempty,min=1,max=100"`
	Name        string `form:"name,omitempty" validate:"omitempty,max=50"`
	DisplayName string `form:"display_name,omitempty" validate:"omitempty,max=100"`
	Status      string `form:"status,omitempty" validate:"omitempty,oneof=active disabled"`
}

type ListRolesResp struct {
	Total int64   `json:"total,omitempty"`
	Items []*Role `json:"items,omitempty"`
}

// Role 角色响应
type Role struct {
	ID          string        `json:"id,omitempty"`
	Name        string        `json:"name,omitempty"`
	DisplayName string        `json:"display_name,omitempty"`
	Description string        `json:"description,omitempty"`
	Status      string        `json:"status,omitempty"`
	Permissions []*Permission `json:"permissions,omitempty"`
}

type Permission struct {
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
}

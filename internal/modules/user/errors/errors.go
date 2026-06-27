package errors

import "clomery/pkg/errorx"

// User 模块错误定义

// 用户相关错误
var (
	ErrUserNotFound           = errorx.NewNotFound("用户不存在").WithCode("user_not_found")
	ErrUserAlreadyExists      = errorx.NewConflict("用户已存在").WithCode("user_already_exists")
	ErrUsernameExists         = errorx.NewConflict("用户名已存在").WithCode("username_exists")
	ErrEmailExists            = errorx.NewConflict("邮箱已存在").WithCode("email_exists")
	ErrInvalidUserID          = errorx.NewInvalidParameter("无效的用户ID").WithCode("invalid_user_id")
	ErrInvalidPassword        = errorx.NewInvalidParameter("密码错误").WithCode("invalid_password")
	ErrInvalidUserStatus      = errorx.NewInvalidParameter("无效的状态值").WithCode("invalid_user_status")
	ErrCannotDeleteSystemRole = errorx.NewInvalidParameter("系统角色不能删除").WithCode("cannot_delete_system_role")
)

// 角色相关错误
var (
	ErrRoleNotFound      = errorx.NewNotFound("角色不存在").WithCode("role_not_found")
	ErrRoleAlreadyExists = errorx.NewConflict("角色名称已存在").WithCode("role_already_exists")
	ErrInvalidRoleID     = errorx.NewInvalidParameter("无效的角色ID").WithCode("invalid_role_id")
)

// 权限相关错误
var (
	ErrPermissionNotFound = errorx.NewNotFound("权限不存在").WithCode("permission_not_found")
)

// Token 相关错误
var (
	ErrTokenNotFound = errorx.NewNotFound("Token 不存在").WithCode("token_not_found")
	ErrTokenExpired  = errorx.NewUnauthorized("Token 已过期").WithCode("token_expired")
	ErrTokenInvalid  = errorx.NewUnauthorized("Token 无效").WithCode("token_invalid")
)

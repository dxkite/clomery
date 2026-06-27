package v1

import "context"

// AuthService 认证服务接口
type AuthService interface {
	Register(ctx context.Context, req *RegisterReq) (*RegisterResp, error)
	Login(ctx context.Context, req *LoginReq) (*LoginResp, error)
	Logout(ctx context.Context) error
	CurrentUser(ctx context.Context) (*User, error)
}

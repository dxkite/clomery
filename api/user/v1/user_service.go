package v1

import "context"

// UserService 用户服务接口
type UserService interface {
	CreateUser(ctx context.Context, req *CreateUserReq) (*User, error)
	GetUser(ctx context.Context, req *GetUserReq) (*User, error)
	UpdateUser(ctx context.Context, req *UpdateUserReq) (*User, error)
	DeleteUser(ctx context.Context, req *DeleteUserReq) error
	ListUsers(ctx context.Context, req *ListUsersReq) (*ListUsersResp, error)
}

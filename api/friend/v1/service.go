package v1

import "context"

// APIService 前台友链服务接口
type APIService interface {
	GetFriendList(ctx context.Context) (*FriendLinkList, error)
}

// AdminAPIService 管理后台友链服务接口
type AdminAPIService interface {
	ListFriendLinks(ctx context.Context) (*FriendLinkList, error)
	CreateFriendLink(ctx context.Context, req *CreateFriendLinkReq) (*FriendLink, error)
	UpdateFriendLink(ctx context.Context, req *UpdateFriendLinkReq) (*FriendLink, error)
	DeleteFriendLink(ctx context.Context, req *DeleteFriendLinkReq) error
}

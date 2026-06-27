package v1

import "context"

// APIService 前台配置服务接口（只读）
type APIService interface {
	GetConfig(ctx context.Context, key string) (*ConfigEntry, error)
	GetAllConfig(ctx context.Context) (*ConfigMap, error)
}

// AdminAPIService 管理后台配置服务接口
type AdminAPIService interface {
	GetConfig(ctx context.Context, key string) (*ConfigEntry, error)
	GetAllConfig(ctx context.Context) (*ConfigMap, error)
	SetConfig(ctx context.Context, req *SetConfigReq) (*ConfigEntry, error)
}

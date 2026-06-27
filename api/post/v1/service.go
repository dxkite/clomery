package v1

import "context"

// APIService 前台展示服务接口
type APIService interface {
	GetPostList(ctx context.Context, req *GetPostListReq) (*PostList, error)
	GetPostMeta(ctx context.Context) ([]*PostMeta, error)
	GetPostDetail(ctx context.Context, req *GetPostDetailReq) (*GetPostDetailResp, error)
	GetPostBySlug(ctx context.Context, req *GetPostBySlugReq) (*GetPostDetailResp, error)
	GetCategoryList(ctx context.Context) (*CategoryList, error)
	GetTagList(ctx context.Context) (*TagList, error)
	GetArchiveList(ctx context.Context) (*ArchiveList, error)
	GetPostNeighbors(ctx context.Context, slug string) (*GetPostNeighborsResp, error)
	GetPostRelated(ctx context.Context, slug string) (*GetPostRelatedResp, error)
}

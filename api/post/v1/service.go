package v1

import "context"

// APIService 前台展示服务接口
type APIService interface {
	GetPostList(ctx context.Context, req *GetPostListReq) (*PostList, error)
	GetCalendarData(ctx context.Context) (*CalendarData, error)
	GetRandomPosts(ctx context.Context, excludeIDs []string, count int) (*GetRandomPostsResp, error)
	GetPostDetail(ctx context.Context, req *GetPostDetailReq) (*GetPostDetailResp, error)
	GetCategoryList(ctx context.Context) (*CategoryList, error)
	GetTagList(ctx context.Context) (*TagList, error)
	GetArchiveList(ctx context.Context) (*ArchiveList, error)
	GetPostNeighbors(ctx context.Context, id string) (*GetPostNeighborsResp, error)
	GetPostRelated(ctx context.Context, id string) (*GetPostRelatedResp, error)
	GetPostBySlug(ctx context.Context, req *GetPostBySlugReq) (*GetPostDetailResp, error)
	GetPostNeighborsBySlug(ctx context.Context, req *GetPostBySlugReq) (*GetPostNeighborsResp, error)
	GetPostRelatedBySlug(ctx context.Context, req *GetPostBySlugReq) (*GetPostRelatedResp, error)
	// GetPostsForLlms 返回全量已发布文章摘要（含分类名和标签），供 llms.txt 生成
	GetPostsForLlms(ctx context.Context) ([]*Post, error)
}

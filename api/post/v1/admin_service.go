package v1

import "context"

// AdminAPIService 管理后台服务接口
// 注意：不包含 Login/Logout/Session/Upload 方法（这些由 auth 和 upload 模块提供）
type AdminAPIService interface {
	// 文章管理
	ListPosts(ctx context.Context, req *ListPostsReq) (*AdminPostList, error)
	GetPost(ctx context.Context, req *GetPostReq) (*AdminPost, error)
	CreatePost(ctx context.Context, req *CreatePostReq) (*AdminPost, error)
	UpdatePost(ctx context.Context, req *UpdatePostReq) (*AdminPost, error)
	DeletePost(ctx context.Context, req *DeletePostReq) error
	PublishPost(ctx context.Context, req *PublishPostReq) (*AdminPost, error)

	// 分类管理
	ListCategories(ctx context.Context) (*AdminCategoryList, error)
	CreateCategory(ctx context.Context, req *CreateCategoryReq) (*AdminCategory, error)
	UpdateCategory(ctx context.Context, req *UpdateCategoryReq) (*AdminCategory, error)
	DeleteCategory(ctx context.Context, req *DeleteCategoryReq) error

	// 标签管理
	ListTags(ctx context.Context) (*AdminTagList, error)
	CreateTag(ctx context.Context, req *CreateTagReq) (*AdminTag, error)
	UpdateTag(ctx context.Context, req *UpdateTagReq) (*AdminTag, error)
	DeleteTag(ctx context.Context, req *DeleteTagReq) error

	// 配置管理
	GetSite(ctx context.Context) (*SiteSettings, error)
	UpdateSite(ctx context.Context, req *SiteSettings) (*SiteSettings, error)
	GetProfile(ctx context.Context) (*ProfileSettings, error)
	UpdateProfile(ctx context.Context, req *ProfileSettings) (*ProfileSettings, error)
}

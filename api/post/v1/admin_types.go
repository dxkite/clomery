package v1

// 状态枚举
const (
	PostStatusDraft     = "draft"
	PostStatusPublished = "published"
)

// ==================== 文章相关 DTO ====================

// ListPostsReq 文章列表请求
type ListPostsReq struct {
	Page       int    `form:"page" validate:"omitempty,min=1"`
	PageSize   int    `form:"page_size" validate:"omitempty,min=1,max=100"`
	Status     string `form:"status" validate:"omitempty,oneof=draft published"`
	Search     string `form:"search" validate:"omitempty,max=200"`
	CategoryID string `form:"category_id" validate:"omitempty"`
	TagIDs     string `form:"tag_ids" validate:"omitempty"` // 逗号分隔的标签ID
	Sort       string `form:"sort" validate:"omitempty,oneof=created_at updated_at published_at view_count"`
	Order      string `form:"order" validate:"omitempty,oneof=asc desc"`
}

// GetPostReq 获取文章请求
type GetPostReq struct {
	ID string `json:"id" validate:"required"`
}

// CreatePostReq 创建文章请求
type CreatePostReq struct {
	Title      string   `json:"title" validate:"required,max=200"`
	Slug       string   `json:"slug,omitempty" validate:"omitempty,max=100"`
	Content    string   `json:"content"`
	Summary    string   `json:"summary,omitempty" validate:"omitempty,max=1000"`
	Image      string   `json:"image,omitempty" validate:"omitempty,url"`
	Author     string   `json:"author,omitempty" validate:"omitempty,max=100"`
	Status     string   `json:"status" validate:"required,oneof=draft published"`
	CategoryID string   `json:"categoryId,omitempty" validate:"omitempty"`
	TagIDs     []string `json:"tagIds,omitempty" validate:"omitempty"`
}

// UpdatePostReq 更新文章请求
type UpdatePostReq struct {
	ID         string   `json:"id,omitempty"`
	Title      string   `json:"title,omitempty" validate:"omitempty,max=200"`
	Slug       *string  `json:"slug,omitempty" validate:"omitempty,max=100"`
	Content    string   `json:"content,omitempty"`
	Summary    string   `json:"summary,omitempty" validate:"omitempty,max=1000"`
	Image      string   `json:"image,omitempty" validate:"omitempty,url"`
	Author     string   `json:"author,omitempty" validate:"omitempty,max=100"`
	Status     string   `json:"status,omitempty" validate:"omitempty,oneof=draft published"`
	CategoryID *string  `json:"categoryId,omitempty"`
	TagIDs     []string `json:"tagIds,omitempty"`
}

// DeletePostReq 删除文章请求
type DeletePostReq struct {
	ID string `json:"id" validate:"required"`
}

// PublishPostReq 发布文章请求
type PublishPostReq struct {
	ID string `json:"id" validate:"required"`
}

// AdminPost 文章响应（管理后台）
type AdminPost struct {
	ID          string         `json:"id,omitempty"`
	Title       string         `json:"title,omitempty"`
	Slug        string         `json:"slug,omitempty"`
	Content     string         `json:"content,omitempty"`
	Summary     string         `json:"summary,omitempty"`
	Image       string         `json:"image,omitempty"`
	Author      string         `json:"author,omitempty"`
	Status      string         `json:"status,omitempty"`
	ViewCount   int64          `json:"viewCount,omitempty"`
	CategoryID  string         `json:"categoryId,omitempty"`
	Category    *AdminCategory `json:"category,omitempty"`
	TagIDs      []string       `json:"tagIds,omitempty"`
	Tags        []*AdminTag    `json:"tags,omitempty"`
	PublishedAt string         `json:"publishedAt,omitempty"`
	CreatedAt   string         `json:"createdAt,omitempty"`
	UpdatedAt   string         `json:"updatedAt,omitempty"`
}

// AdminPostList 文章列表响应（管理后台）
type AdminPostList struct {
	Total int64           `json:"total,omitempty"`
	Items []*AdminPost `json:"items,omitempty"`
}

// ==================== 分类相关 DTO ====================

// CreateCategoryReq 创建分类请求
type CreateCategoryReq struct {
	Name        string `json:"name" validate:"required,max=100"`
	Slug        string `json:"slug,omitempty" validate:"omitempty,max=100"`
	Description string `json:"description,omitempty" validate:"omitempty,max=1000"`
	Sort        int    `json:"sort,omitempty" validate:"omitempty,min=0"`
}

// UpdateCategoryReq 更新分类请求
type UpdateCategoryReq struct {
	ID          string  `json:"id,omitempty"`
	Name        string  `json:"name,omitempty" validate:"omitempty,max=100"`
	Slug        *string `json:"slug,omitempty" validate:"omitempty,max=100"`
	Description string  `json:"description,omitempty" validate:"omitempty,max=1000"`
	Sort        *int    `json:"sort,omitempty" validate:"omitempty,min=0"`
}

// DeleteCategoryReq 删除分类请求
type DeleteCategoryReq struct {
	ID string `json:"id" validate:"required"`
}

// AdminCategory 分类响应（管理后台）
type AdminCategory struct {
	ID          string `json:"id,omitempty"`
	Name        string `json:"name,omitempty"`
	Slug        string `json:"slug,omitempty"`
	Description string `json:"description,omitempty"`
	Sort        int    `json:"sort,omitempty"`
	CreatedAt   string `json:"createdAt,omitempty"`
	UpdatedAt   string `json:"updatedAt,omitempty"`
}

// AdminCategoryList 分类列表响应（管理后台）
type AdminCategoryList struct {
	Total int64            `json:"total,omitempty"`
	Items []*AdminCategory `json:"items,omitempty"`
}

// ==================== 标签相关 DTO ====================

// CreateTagReq 创建标签请求
type CreateTagReq struct {
	Name        string `json:"name" validate:"required,max=100"`
	Slug        string `json:"slug,omitempty" validate:"omitempty,max=100"`
	Description string `json:"description,omitempty" validate:"omitempty,max=1000"`
}

// UpdateTagReq 更新标签请求
type UpdateTagReq struct {
	ID          string  `json:"id,omitempty"`
	Name        string  `json:"name,omitempty" validate:"omitempty,max=100"`
	Slug        *string `json:"slug,omitempty" validate:"omitempty,max=100"`
	Description string  `json:"description,omitempty" validate:"omitempty,max=1000"`
}

// DeleteTagReq 删除标签请求
type DeleteTagReq struct {
	ID string `json:"id" validate:"required"`
}

// AdminTag 标签响应（管理后台）
type AdminTag struct {
	ID          string `json:"id,omitempty"`
	Name        string `json:"name,omitempty"`
	Slug        string `json:"slug,omitempty"`
	Description string `json:"description,omitempty"`
	CreatedAt   string `json:"createdAt,omitempty"`
	UpdatedAt   string `json:"updatedAt,omitempty"`
}

// AdminTagList 标签列表响应（管理后台）
type AdminTagList struct {
	Total int64       `json:"total,omitempty"`
	Items []*AdminTag `json:"items,omitempty"`
}

// ==================== 配置相关 DTO ====================

// SiteSettings 站点配置
type SiteSettings struct {
	SiteName    string `json:"siteName,omitempty" validate:"omitempty,max=100"`
	SiteTitle   string `json:"siteTitle,omitempty" validate:"omitempty,max=200"`
	SiteLogo    string `json:"siteLogo,omitempty" validate:"omitempty,url"`
	Description string `json:"description,omitempty" validate:"omitempty,max=1000"`
	Keywords    string `json:"keywords,omitempty" validate:"omitempty,max=500"`
}

// ProfileSettings 个人配置
type ProfileSettings struct {
	Nickname string `json:"nickname,omitempty" validate:"omitempty,max=100"`
	Avatar   string `json:"avatar,omitempty" validate:"omitempty,url"`
	Bio      string `json:"bio,omitempty" validate:"omitempty,max=500"`
	Email    string `json:"email,omitempty" validate:"omitempty,email"`
}

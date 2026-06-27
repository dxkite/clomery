package v1

// ==================== 文章相关 DTO ====================

// GetPostListReq 文章列表请求
type GetPostListReq struct {
	Page       int    `form:"page" validate:"omitempty,min=1"`
	PageSize   int    `form:"page_size" validate:"omitempty,min=1,max=100"`
	Search     string `form:"search" validate:"omitempty,max=200"`
	CategoryID string `form:"category_id" validate:"omitempty"`
	TagID      string `form:"tag_id" validate:"omitempty"`
	Sort       string `form:"sort" validate:"omitempty,oneof=created_at published_at view_count"`
	Order      string `form:"order" validate:"omitempty,oneof=asc desc"`
}

// PostMeta 文章轻量元数据（供日历、随机推荐等客户端组件使用）
type PostMeta struct {
	Slug        string `json:"slug"`
	Title       string `json:"title"`
	Summary     string `json:"summary"`
	Published   int64  `json:"published"`   // Unix 毫秒时间戳
	Category    string `json:"category"`    // 分类名称
	HasPassword bool   `json:"hasPassword"`
}

// GetPostDetailReq 文章详情请求（按 xid）
type GetPostDetailReq struct {
	ID string `json:"id" validate:"required"`
}

// GetPostBySlugReq 文章详情请求（按 slug）
type GetPostBySlugReq struct {
	Slug string `json:"slug" validate:"required"`
}

type GetPostDetailResp struct {
	Post       *Post          `json:"post,omitempty"`
	Extensions map[string]any `json:"extensions,omitempty"`
}

// Post 文章响应（前台）
type Post struct {
	ID           string `json:"id,omitempty"`
	Title        string `json:"title,omitempty"`
	Slug         string `json:"slug,omitempty"`
	Content      string `json:"content,omitempty"`
	Summary      string `json:"summary,omitempty"`
	Image        string `json:"image,omitempty"`
	Author       string `json:"author,omitempty"`
	ViewCount    int64  `json:"viewCount,omitempty"`
	CategoryID   string `json:"categoryId,omitempty"`
	CategoryName string `json:"categoryName,omitempty"`
	Tags         []Tag  `json:"tags,omitempty"`
	PublishedAt  string `json:"publishedAt,omitempty"`
	Pinned       bool   `json:"pinned,omitempty"`
	Lang         string `json:"lang,omitempty"`
	HasPassword  bool   `json:"hasPassword,omitempty"`
	Password     string `json:"password,omitempty"`
	PasswordHint string `json:"passwordHint,omitempty"`
}

// PostList 文章列表响应
type PostList struct {
	Total int64      `json:"total,omitempty"`
	Items []*Post `json:"items,omitempty"`
}

// ==================== 分类相关 DTO ====================

// Category 分类响应（前台）
type Category struct {
	ID           string `json:"id,omitempty"`
	Name         string `json:"name,omitempty"`
	Slug         string `json:"slug,omitempty"`
	Description  string `json:"description,omitempty"`
	ArticleCount int64  `json:"articleCount,omitempty"` // 文章数量统计
}

// CategoryList 分类列表响应
type CategoryList struct {
	Total int64       `json:"total,omitempty"`
	Items []*Category `json:"items,omitempty"`
}

// ==================== 标签相关 DTO ====================

// Tag 标签响应（前台）
type Tag struct {
	ID           string `json:"id,omitempty"`
	Name         string `json:"name,omitempty"`
	Slug         string `json:"slug,omitempty"`
	Description  string `json:"description,omitempty"`
	ArticleCount int64  `json:"articleCount,omitempty"` // 文章数量统计
}

// TagList 标签列表响应
type TagList struct {
	Total int64  `json:"total,omitempty"`
	Items []*Tag `json:"items,omitempty"`
}

// ==================== 上下篇 / 相关文章 DTO ====================

// PostNeighborItem 上/下一篇摘要
type PostNeighborItem struct {
	ID          string `json:"id,omitempty"`
	Title       string `json:"title,omitempty"`
	Slug        string `json:"slug,omitempty"`
	PublishedAt string `json:"publishedAt,omitempty"`
}

// GetPostNeighborsResp 上下篇响应
// Next = 更新的文章（左箭头），Prev = 更早的文章（右箭头）
type GetPostNeighborsResp struct {
	Prev *PostNeighborItem `json:"prev,omitempty"`
	Next *PostNeighborItem `json:"next,omitempty"`
}

// GetPostRelatedResp 相关文章响应
type GetPostRelatedResp struct {
	Items []*Post `json:"items,omitempty"`
}

// ==================== 归档相关 DTO ====================

// ArchiveList 归档列表响应
type ArchiveList struct {
	Items []*Archive `json:"items,omitempty"`
}

// Archive 归档项
type Archive struct {
	Year     int               `json:"year,omitempty"`
	Month    int               `json:"month,omitempty"`
	Count    int64             `json:"count,omitempty"`
	Articles []*ArchiveArticle `json:"posts,omitempty"`
}

// ArchiveArticle 归档文章
type ArchiveArticle struct {
	ID          string `json:"id,omitempty"`
	Title       string `json:"title,omitempty"`
	Slug        string `json:"slug,omitempty"`
	PublishedAt string `json:"publishedAt,omitempty"`
}

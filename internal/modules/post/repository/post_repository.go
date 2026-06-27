package repository

import (
	"context"
	"time"

	"clomery/internal/infra"
	"clomery/internal/modules/post/errors"
	"clomery/internal/modules/post/model"
	"clomery/pkg/errorx"

	"gorm.io/gorm"
)

type PostRepository interface {
	Create(ctx context.Context, post *model.Post) error
	GetByID(ctx context.Context, id int64) (*model.Post, error)
	GetBySlug(ctx context.Context, slug string) (*model.Post, error)
	Update(ctx context.Context, post *model.Post) error
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, filter *PostFilter) ([]*model.Post, int64, error)

	AddTags(ctx context.Context, postID int64, tagIDs []int64) error
	RemoveTags(ctx context.Context, postID int64) error
	GetTagsByPostID(ctx context.Context, postID int64) ([]*model.Tag, error)
	GetPostIDsByTagID(ctx context.Context, tagID int64) ([]int64, error)

	// GetNeighbors 按 (pinned DESC, published_at DESC) 排序后，返回当前文章的前后篇。
	// prev = 更早（右箭头），next = 更新（左箭头）。
	GetNeighbors(ctx context.Context, postID int64) (prev *model.Post, next *model.Post, err error)

	// GetRelatedCandidates 返回最近 limit 篇已发布文章（不含当前文章、不含密码保护），用于相关文章评分。
	GetRelatedCandidates(ctx context.Context, postID int64, limit int) ([]*model.Post, error)

	// GetTagIDsByPostIDs 批量获取文章的标签 ID 映射，避免 N+1 查询。
	GetTagIDsByPostIDs(ctx context.Context, postIDs []int64) (map[int64][]int64, error)
}

type PostFilter struct {
	Status     string
	Search     string
	CategoryID int64
	TagIDs     []int64
	Pinned     *bool
	Lang       string
	Offset     int
	Limit      int
	Sort       string // created_at, updated_at, published_at, view_count
	Order      string // asc, desc
}

type postRepository struct {
	db *gorm.DB
}

func NewPostRepository(persistence *infra.Persistence) PostRepository {
	return &postRepository{db: persistence.DB}
}

func (r *postRepository) Create(ctx context.Context, post *model.Post) error {
	if err := r.db.WithContext(ctx).Create(post).Error; err != nil {
		return errorx.System(err)
	}
	return nil
}

func (r *postRepository) GetByID(ctx context.Context, id int64) (*model.Post, error) {
	var post model.Post
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&post).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrPostNotFound
		}
		return nil, errorx.System(err)
	}
	return &post, nil
}

func (r *postRepository) GetBySlug(ctx context.Context, slug string) (*model.Post, error) {
	var post model.Post
	if err := r.db.WithContext(ctx).Where("slug = ?", slug).First(&post).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrPostNotFound
		}
		return nil, errorx.System(err)
	}
	return &post, nil
}

func (r *postRepository) Update(ctx context.Context, post *model.Post) error {
	if err := r.db.WithContext(ctx).Save(post).Error; err != nil {
		return errorx.System(err)
	}
	return nil
}

func (r *postRepository) Delete(ctx context.Context, id int64) error {
	if err := r.db.WithContext(ctx).Delete(&model.Post{}, id).Error; err != nil {
		return errorx.System(err)
	}
	return nil
}

func (r *postRepository) List(ctx context.Context, filter *PostFilter) ([]*model.Post, int64, error) {
	var posts []*model.Post
	var total int64

	query := r.db.WithContext(ctx).Model(&model.Post{})

	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.Search != "" {
		query = query.Where("title LIKE ? OR content LIKE ?", "%"+filter.Search+"%", "%"+filter.Search+"%")
	}
	if filter.CategoryID > 0 {
		query = query.Where("category_id = ?", filter.CategoryID)
	}
	if filter.Pinned != nil {
		query = query.Where("pinned = ?", *filter.Pinned)
	}
	if filter.Lang != "" {
		query = query.Where("lang = ?", filter.Lang)
	}
	if len(filter.TagIDs) > 0 {
		query = query.Where("id IN (?)", r.db.
			Table("post_tags").
			Select("post_id").
			Where("tag_id IN ?", filter.TagIDs))
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, errorx.System(err)
	}

	sortField := "created_at"
	if filter.Sort != "" {
		sortField = filter.Sort
	}
	order := "DESC"
	if filter.Order == "asc" {
		order = "ASC"
	}
	query = query.Order(sortField + " " + order)

	if filter.Offset > 0 {
		query = query.Offset(filter.Offset)
	}
	if filter.Limit > 0 {
		query = query.Limit(filter.Limit)
	}

	if err := query.Find(&posts).Error; err != nil {
		return nil, 0, errorx.System(err)
	}

	return posts, total, nil
}

func (r *postRepository) AddTags(ctx context.Context, postID int64, tagIDs []int64) error {
	if len(tagIDs) == 0 {
		return nil
	}

	var postTags []model.PostTag
	for _, tagID := range tagIDs {
		postTags = append(postTags, model.PostTag{
			PostID: postID,
			TagID:  tagID,
		})
	}

	if err := r.db.WithContext(ctx).Create(&postTags).Error; err != nil {
		return errorx.System(err)
	}
	return nil
}

func (r *postRepository) RemoveTags(ctx context.Context, postID int64) error {
	if err := r.db.WithContext(ctx).
		Where("post_id = ?", postID).
		Delete(&model.PostTag{}).Error; err != nil {
		return errorx.System(err)
	}
	return nil
}

func (r *postRepository) GetTagsByPostID(ctx context.Context, postID int64) ([]*model.Tag, error) {
	var tags []*model.Tag
	err := r.db.WithContext(ctx).
		Table("tags").
		Joins("JOIN post_tags ON tags.id = post_tags.tag_id").
		Where("post_tags.post_id = ?", postID).
		Find(&tags).Error
	if err != nil {
		return nil, errorx.System(err)
	}
	return tags, nil
}

func (r *postRepository) GetPostIDsByTagID(ctx context.Context, tagID int64) ([]int64, error) {
	var postIDs []int64
	err := r.db.WithContext(ctx).
		Table("post_tags").
		Select("post_id").
		Where("tag_id = ?", tagID).
		Pluck("post_id", &postIDs).Error
	if err != nil {
		return nil, errorx.System(err)
	}
	return postIDs, nil
}

func (r *postRepository) GetNeighbors(ctx context.Context, postID int64) (prev *model.Post, next *model.Post, err error) {
	type neighborRow struct {
		ID          int64      `gorm:"column:id"`
		Title       string     `gorm:"column:title"`
		Slug        string     `gorm:"column:slug"`
		PublishedAt *time.Time `gorm:"column:published_at"`
		Direction   string     `gorm:"column:direction"`
	}
	var rows []neighborRow
	rawSQL := `
		WITH ranked AS (
			SELECT id, title, slug, published_at,
			       ROW_NUMBER() OVER (ORDER BY pinned DESC, published_at DESC) AS rn
			FROM posts
			WHERE status = 'published' AND deleted_at IS NULL
		),
		cur AS (SELECT rn FROM ranked WHERE id = ?)
		SELECT r.id, r.title, r.slug, r.published_at,
		       CASE WHEN r.rn < cur.rn THEN 'next' ELSE 'prev' END AS direction
		FROM ranked r
		JOIN cur ON (r.rn = cur.rn - 1 OR r.rn = cur.rn + 1)`
	if err = r.db.WithContext(ctx).Raw(rawSQL, postID).Scan(&rows).Error; err != nil {
		return nil, nil, errorx.System(err)
	}
	for _, row := range rows {
		p := &model.Post{ID: row.ID, Title: row.Title, Slug: row.Slug, PublishedAt: row.PublishedAt}
		if row.Direction == "next" {
			next = p
		} else {
			prev = p
		}
	}
	return prev, next, nil
}

func (r *postRepository) GetRelatedCandidates(ctx context.Context, postID int64, limit int) ([]*model.Post, error) {
	var posts []*model.Post
	if err := r.db.WithContext(ctx).
		Where("status = ? AND id != ? AND password = '' AND deleted_at IS NULL", "published", postID).
		Order("published_at DESC").
		Limit(limit).
		Find(&posts).Error; err != nil {
		return nil, errorx.System(err)
	}
	return posts, nil
}

func (r *postRepository) GetTagIDsByPostIDs(ctx context.Context, postIDs []int64) (map[int64][]int64, error) {
	if len(postIDs) == 0 {
		return map[int64][]int64{}, nil
	}
	type ptRow struct {
		PostID int64 `gorm:"column:post_id"`
		TagID  int64 `gorm:"column:tag_id"`
	}
	var ptRows []ptRow
	if err := r.db.WithContext(ctx).
		Table("post_tags").
		Select("post_id, tag_id").
		Where("post_id IN ?", postIDs).
		Scan(&ptRows).Error; err != nil {
		return nil, errorx.System(err)
	}
	result := make(map[int64][]int64)
	for _, row := range ptRows {
		result[row.PostID] = append(result[row.PostID], row.TagID)
	}
	return result, nil
}

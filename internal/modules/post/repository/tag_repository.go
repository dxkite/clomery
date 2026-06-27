package repository

import (
	"context"
	"clomery/internal/infra"
	"clomery/internal/modules/post/errors"
	"clomery/internal/modules/post/model"
	"clomery/pkg/errorx"

	"gorm.io/gorm"
)

// TagRepository 标签仓储接口
type TagRepository interface {
	Create(ctx context.Context, tag *model.Tag) error
	GetByID(ctx context.Context, id int64) (*model.Tag, error)
	GetByName(ctx context.Context, name string) (*model.Tag, error)
	GetBySlug(ctx context.Context, slug string) (*model.Tag, error)
	Update(ctx context.Context, tag *model.Tag) error
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context) ([]*model.Tag, error)
	CountArticlesByTag(ctx context.Context, tagID int64) (int64, error)
}

// tagRepository 标签仓储实现
type tagRepository struct {
	db *gorm.DB
}

// NewTagRepository 创建标签仓储
func NewTagRepository(persistence *infra.Persistence) TagRepository {
	return &tagRepository{db: persistence.DB}
}

// Create 创建标签
func (r *tagRepository) Create(ctx context.Context, tag *model.Tag) error {
	if err := r.db.WithContext(ctx).Create(tag).Error; err != nil {
		return errorx.System(err)
	}
	return nil
}

// GetByID 根据ID获取标签
func (r *tagRepository) GetByID(ctx context.Context, id int64) (*model.Tag, error) {
	var tag model.Tag
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&tag).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrTagNotFound
		}
		return nil, errorx.System(err)
	}
	return &tag, nil
}

// GetByName 根据名称获取标签
func (r *tagRepository) GetByName(ctx context.Context, name string) (*model.Tag, error) {
	var tag model.Tag
	if err := r.db.WithContext(ctx).Where("name = ?", name).First(&tag).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrTagNotFound
		}
		return nil, errorx.System(err)
	}
	return &tag, nil
}

// GetBySlug 根据Slug获取标签
func (r *tagRepository) GetBySlug(ctx context.Context, slug string) (*model.Tag, error) {
	var tag model.Tag
	if err := r.db.WithContext(ctx).Where("slug = ?", slug).First(&tag).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrTagNotFound
		}
		return nil, errorx.System(err)
	}
	return &tag, nil
}

// Update 更新标签
func (r *tagRepository) Update(ctx context.Context, tag *model.Tag) error {
	if err := r.db.WithContext(ctx).Save(tag).Error; err != nil {
		return errorx.System(err)
	}
	return nil
}

// Delete 删除标签（软删除）
func (r *tagRepository) Delete(ctx context.Context, id int64) error {
	if err := r.db.WithContext(ctx).Delete(&model.Tag{}, id).Error; err != nil {
		return errorx.System(err)
	}
	return nil
}

// List 获取标签列表
func (r *tagRepository) List(ctx context.Context) ([]*model.Tag, error) {
	var tags []*model.Tag
	if err := r.db.WithContext(ctx).Order("created_at DESC").Find(&tags).Error; err != nil {
		return nil, errorx.System(err)
	}
	return tags, nil
}

// CountArticlesByTag 统计标签下的文章数量（手动统计）
func (r *tagRepository) CountArticlesByTag(ctx context.Context, tagID int64) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).
		Table("article_tags").
		Joins("JOIN articles ON article_tags.article_id = articles.id").
		Where("article_tags.tag_id = ? AND articles.status = ? AND articles.deleted_at IS NULL", tagID, "published").
		Count(&count).Error; err != nil {
		return 0, errorx.System(err)
	}
	return count, nil
}

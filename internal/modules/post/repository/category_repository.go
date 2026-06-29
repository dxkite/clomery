package repository

import (
	"context"
	"clomery/internal/infra"
	"clomery/internal/modules/post/errors"
	"clomery/internal/modules/post/model"
	"clomery/pkg/errorx"

	"gorm.io/gorm"
)

// CategoryRepository 分类仓储接口
type CategoryRepository interface {
	Create(ctx context.Context, category *model.Category) error
	GetByID(ctx context.Context, id int64) (*model.Category, error)
	GetByName(ctx context.Context, name string) (*model.Category, error)
	GetBySlug(ctx context.Context, slug string) (*model.Category, error)
	Update(ctx context.Context, category *model.Category) error
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context) ([]*model.Category, error)
	CountArticlesByCategory(ctx context.Context, categoryID int64) (int64, error)
	CountAllArticlesByCategory(ctx context.Context) (map[int64]int64, error)
}

// categoryRepository 分类仓储实现
type categoryRepository struct {
	db *gorm.DB
}

// NewCategoryRepository 创建分类仓储
func NewCategoryRepository(persistence *infra.Persistence) CategoryRepository {
	return &categoryRepository{db: persistence.DB}
}

// Create 创建分类
func (r *categoryRepository) Create(ctx context.Context, category *model.Category) error {
	if err := r.db.WithContext(ctx).Create(category).Error; err != nil {
		return errorx.System(err)
	}
	return nil
}

// GetByID 根据ID获取分类
func (r *categoryRepository) GetByID(ctx context.Context, id int64) (*model.Category, error) {
	var category model.Category
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&category).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrCategoryNotFound
		}
		return nil, errorx.System(err)
	}
	return &category, nil
}

// GetByName 根据名称获取分类
func (r *categoryRepository) GetByName(ctx context.Context, name string) (*model.Category, error) {
	var category model.Category
	if err := r.db.WithContext(ctx).Where("name = ?", name).First(&category).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrCategoryNotFound
		}
		return nil, errorx.System(err)
	}
	return &category, nil
}

// GetBySlug 根据Slug获取分类
func (r *categoryRepository) GetBySlug(ctx context.Context, slug string) (*model.Category, error) {
	var category model.Category
	if err := r.db.WithContext(ctx).Where("slug = ?", slug).First(&category).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrCategoryNotFound
		}
		return nil, errorx.System(err)
	}
	return &category, nil
}

// Update 更新分类
func (r *categoryRepository) Update(ctx context.Context, category *model.Category) error {
	if err := r.db.WithContext(ctx).Save(category).Error; err != nil {
		return errorx.System(err)
	}
	return nil
}

// Delete 删除分类（软删除）
func (r *categoryRepository) Delete(ctx context.Context, id int64) error {
	if err := r.db.WithContext(ctx).Delete(&model.Category{}, id).Error; err != nil {
		return errorx.System(err)
	}
	return nil
}

// List 获取分类列表
func (r *categoryRepository) List(ctx context.Context) ([]*model.Category, error) {
	var categories []*model.Category
	if err := r.db.WithContext(ctx).Order("sort ASC, created_at DESC").Find(&categories).Error; err != nil {
		return nil, errorx.System(err)
	}
	return categories, nil
}

// CountArticlesByCategory 统计分类下的文章数量
func (r *categoryRepository) CountArticlesByCategory(ctx context.Context, categoryID int64) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).
		Model(&model.Post{}).
		Where("category_id = ? AND status = ?", categoryID, "published").
		Count(&count).Error; err != nil {
		return 0, errorx.System(err)
	}
	return count, nil
}

// CountAllArticlesByCategory 一次性聚合查询所有分类的文章数量
func (r *categoryRepository) CountAllArticlesByCategory(ctx context.Context) (map[int64]int64, error) {
	type row struct {
		CategoryID int64 `gorm:"column:category_id"`
		Count      int64 `gorm:"column:count"`
	}
	var rows []row
	if err := r.db.WithContext(ctx).
		Model(&model.Post{}).
		Select("category_id, COUNT(*) AS count").
		Where("status = ? AND deleted_at IS NULL", "published").
		Group("category_id").
		Scan(&rows).Error; err != nil {
		return nil, errorx.System(err)
	}
	result := make(map[int64]int64, len(rows))
	for _, r := range rows {
		result[r.CategoryID] = r.Count
	}
	return result, nil
}

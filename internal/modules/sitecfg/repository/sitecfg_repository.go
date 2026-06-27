package repository

import (
	"context"
	"clomery/internal/infra"
	"clomery/internal/modules/sitecfg/errors"
	"clomery/internal/modules/sitecfg/model"
	"clomery/pkg/errorx"

	"gorm.io/gorm"
)

type SiteConfigRepository interface {
	Get(ctx context.Context, key string) (*model.SiteConfig, error)
	Set(ctx context.Context, key, value string) error
	List(ctx context.Context) ([]*model.SiteConfig, error)
}

type siteConfigRepository struct {
	db *gorm.DB
}

func NewSiteConfigRepository(persistence *infra.Persistence) SiteConfigRepository {
	return &siteConfigRepository{db: persistence.DB}
}

func (r *siteConfigRepository) Get(ctx context.Context, key string) (*model.SiteConfig, error) {
	var cfg model.SiteConfig
	if err := r.db.WithContext(ctx).Where("`key` = ?", key).First(&cfg).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrConfigNotFound
		}
		return nil, errorx.System(err)
	}
	return &cfg, nil
}

func (r *siteConfigRepository) Set(ctx context.Context, key, value string) error {
	result := r.db.WithContext(ctx).
		Where("`key` = ?", key).
		Assign(model.SiteConfig{Key: key, Value: value}).
		FirstOrCreate(&model.SiteConfig{})
	if result.Error != nil {
		return errorx.System(result.Error)
	}
	// If record already existed, update its value
	if result.RowsAffected == 0 {
		if err := r.db.WithContext(ctx).
			Model(&model.SiteConfig{}).
			Where("`key` = ?", key).
			Update("value", value).Error; err != nil {
			return errorx.System(err)
		}
	}
	return nil
}

func (r *siteConfigRepository) List(ctx context.Context) ([]*model.SiteConfig, error) {
	var cfgs []*model.SiteConfig
	if err := r.db.WithContext(ctx).Find(&cfgs).Error; err != nil {
		return nil, errorx.System(err)
	}
	return cfgs, nil
}

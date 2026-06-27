package repository

import (
	"context"
	"clomery/internal/infra"
	"clomery/internal/modules/friend/errors"
	"clomery/internal/modules/friend/model"
	"clomery/pkg/errorx"

	"gorm.io/gorm"
)

type FriendRepository interface {
	Create(ctx context.Context, link *model.FriendLink) error
	GetByID(ctx context.Context, id int64) (*model.FriendLink, error)
	Update(ctx context.Context, link *model.FriendLink) error
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, enabledOnly bool) ([]*model.FriendLink, error)
}

type friendRepository struct {
	db *gorm.DB
}

func NewFriendRepository(persistence *infra.Persistence) FriendRepository {
	return &friendRepository{db: persistence.DB}
}

func (r *friendRepository) Create(ctx context.Context, link *model.FriendLink) error {
	if err := r.db.WithContext(ctx).Create(link).Error; err != nil {
		return errorx.System(err)
	}
	return nil
}

func (r *friendRepository) GetByID(ctx context.Context, id int64) (*model.FriendLink, error) {
	var link model.FriendLink
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&link).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrFriendLinkNotFound
		}
		return nil, errorx.System(err)
	}
	return &link, nil
}

func (r *friendRepository) Update(ctx context.Context, link *model.FriendLink) error {
	if err := r.db.WithContext(ctx).Save(link).Error; err != nil {
		return errorx.System(err)
	}
	return nil
}

func (r *friendRepository) Delete(ctx context.Context, id int64) error {
	if err := r.db.WithContext(ctx).Delete(&model.FriendLink{}, id).Error; err != nil {
		return errorx.System(err)
	}
	return nil
}

func (r *friendRepository) List(ctx context.Context, enabledOnly bool) ([]*model.FriendLink, error) {
	var links []*model.FriendLink
	query := r.db.WithContext(ctx).Order("weight DESC, created_at DESC")
	if enabledOnly {
		query = query.Where("enabled = ?", true)
	}
	if err := query.Find(&links).Error; err != nil {
		return nil, errorx.System(err)
	}
	return links, nil
}

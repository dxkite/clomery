package repository

import (
	"context"
	"time"

	"clomery/internal/infra"
	usererrors "clomery/internal/modules/user/errors"
	"clomery/internal/modules/user/model"
	"clomery/pkg/errorx"

	"gorm.io/gorm"
)

// TokenRepository Token仓储接口
type TokenRepository interface {
	Create(ctx context.Context, token *model.Token) error
	GetByToken(ctx context.Context, tokenStr string) (*model.Token, error)
	GetByUserID(ctx context.Context, userID int64) ([]*model.Token, error)
	DeleteByToken(ctx context.Context, tokenStr string) error
	DeleteByUserID(ctx context.Context, userID int64) error
	DeleteExpiredTokens(ctx context.Context) error
}

// tokenRepository Token仓储实现
type tokenRepository struct {
	db *gorm.DB
}

// NewTokenRepository 创建Token仓储
func NewTokenRepository(ext *infra.Persistence) TokenRepository {
	return &tokenRepository{db: ext.DB}
}

// Create 创建Token
func (r *tokenRepository) Create(ctx context.Context, token *model.Token) error {
	if err := r.db.WithContext(ctx).Create(token).Error; err != nil {
		return errorx.System(err)
	}
	return nil
}

// GetByToken 根据Token字符串获取Token
func (r *tokenRepository) GetByToken(ctx context.Context, tokenStr string) (*model.Token, error) {
	var token model.Token
	if err := r.db.WithContext(ctx).Where("token = ?", tokenStr).First(&token).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, usererrors.ErrTokenNotFound
		}
		return nil, errorx.System(err)
	}
	return &token, nil
}

// GetByUserID 根据用户ID获取所有Token
func (r *tokenRepository) GetByUserID(ctx context.Context, userID int64) ([]*model.Token, error) {
	var tokens []*model.Token
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&tokens).Error; err != nil {
		return nil, errorx.System(err)
	}
	return tokens, nil
}

// DeleteByToken 根据Token字符串删除Token
func (r *tokenRepository) DeleteByToken(ctx context.Context, tokenStr string) error {
	if err := r.db.WithContext(ctx).Where("token = ?", tokenStr).Delete(&model.Token{}).Error; err != nil {
		return errorx.System(err)
	}
	return nil
}

// DeleteByUserID 根据用户ID删除所有Token（退出登录）
func (r *tokenRepository) DeleteByUserID(ctx context.Context, userID int64) error {
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).Delete(&model.Token{}).Error; err != nil {
		return errorx.System(err)
	}
	return nil
}

// DeleteExpiredTokens 删除过期的Token
func (r *tokenRepository) DeleteExpiredTokens(ctx context.Context) error {
	if err := r.db.WithContext(ctx).Where("expires_at < ?", time.Now()).Delete(&model.Token{}).Error; err != nil {
		return errorx.System(err)
	}
	return nil
}

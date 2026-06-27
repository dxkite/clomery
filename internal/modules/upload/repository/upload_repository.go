package repository

import (
	"context"
	"clomery/internal/infra"
	uploaderrors "clomery/internal/modules/upload/errors"
	"clomery/internal/modules/upload/model"
	"clomery/pkg/errorx"

	"gorm.io/gorm"
)

// UploadRepository 文件上传仓储接口
type UploadRepository interface {
	Create(ctx context.Context, upload *model.Upload) error
	GetByID(ctx context.Context, uploadID int64) (*model.Upload, error)
	GetByHash(ctx context.Context, hash string) (*model.Upload, error)
	Delete(ctx context.Context, uploadID int64) error
}

// uploadRepository 文件上传仓储实现
type uploadRepository struct {
	db *gorm.DB
}

// NewUploadRepository 创建文件上传仓储
func NewUploadRepository(persistence *infra.Persistence) UploadRepository {
	return &uploadRepository{db: persistence.DB}
}

// Create 创建上传记录
func (r *uploadRepository) Create(ctx context.Context, upload *model.Upload) error {
	if err := r.db.WithContext(ctx).Create(upload).Error; err != nil {
		return errorx.System(err)
	}
	return nil
}

// GetByID 根据ID获取上传记录
func (r *uploadRepository) GetByID(ctx context.Context, uploadID int64) (*model.Upload, error) {
	var upload model.Upload
	if err := r.db.WithContext(ctx).Where("id = ?", uploadID).First(&upload).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, uploaderrors.ErrFileNotFound
		}
		return nil, errorx.System(err)
	}
	return &upload, nil
}

// GetByHash 根据哈希获取上传记录（用于秒传检测）
func (r *uploadRepository) GetByHash(ctx context.Context, hash string) (*model.Upload, error) {
	var upload model.Upload
	if err := r.db.WithContext(ctx).
		Where("hash = ?", hash).
		Order("created_at DESC").
		First(&upload).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil // 没有找到不算错误
		}
		return nil, errorx.System(err)
	}
	return &upload, nil
}

// Delete 删除上传记录（软删除）
func (r *uploadRepository) Delete(ctx context.Context, uploadID int64) error {
	if err := r.db.WithContext(ctx).Delete(&model.Upload{}, uploadID).Error; err != nil {
		return errorx.System(err)
	}
	return nil
}

package repository

import (
	"context"
	"time"

	"clomery/internal/infra"
	uploaderrors "clomery/internal/modules/upload/errors"
	"clomery/internal/modules/upload/model"
	"clomery/pkg/errorx"

	"gorm.io/gorm"
)

// ChunkRepository 分片上传仓储接口
type ChunkRepository interface {
	// Session 相关操作
	CreateSession(ctx context.Context, session *model.ChunkUploadSession) error
	GetSession(ctx context.Context, sessionID int64) (*model.ChunkUploadSession, error)
	GetSessionByFileHash(ctx context.Context, fileHash string, userID int64) (*model.ChunkUploadSession, error)
	UpdateSessionProgress(ctx context.Context, sessionID int64, uploadedChunks int) error
	IncrementSessionProgress(ctx context.Context, sessionID int64) (newCount int, err error)
	UpdateSessionStatus(ctx context.Context, sessionID int64, status string) error
	UpdateSessionStatusCAS(ctx context.Context, sessionID int64, oldStatus, newStatus string) (bool, error)
	GetExpiredSessions(ctx context.Context, expireTime time.Time) ([]*model.ChunkUploadSession, error)
	DeleteSession(ctx context.Context, sessionID int64) error

	// Part 相关操作
	CreatePart(ctx context.Context, part *model.ChunkUploadPart) error
	GetPart(ctx context.Context, sessionID int64, partNumber int) (*model.ChunkUploadPart, error)
	GetPartsBySession(ctx context.Context, sessionID int64) ([]*model.ChunkUploadPart, error)
	DeletePartsBySession(ctx context.Context, sessionID int64) error
}

// chunkRepository 分片上传仓储实现
type chunkRepository struct {
	db *gorm.DB
}

// NewChunkRepository 创建分片上传仓储
func NewChunkRepository(persistence *infra.Persistence) ChunkRepository {
	return &chunkRepository{db: persistence.DB}
}

// CreateSession 创建上传会话
func (r *chunkRepository) CreateSession(ctx context.Context, session *model.ChunkUploadSession) error {
	if err := r.db.WithContext(ctx).Create(session).Error; err != nil {
		return errorx.System(err)
	}
	return nil
}

// GetSession 获取上传会话
func (r *chunkRepository) GetSession(ctx context.Context, sessionID int64) (*model.ChunkUploadSession, error) {
	var session model.ChunkUploadSession
	if err := r.db.WithContext(ctx).Where("id = ?", sessionID).First(&session).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, uploaderrors.ErrSessionNotFound
		}
		return nil, errorx.System(err)
	}
	return &session, nil
}

// GetSessionByFileHash 通过文件哈希查询会话（用于断点续传）
func (r *chunkRepository) GetSessionByFileHash(ctx context.Context, fileHash string, userID int64) (*model.ChunkUploadSession, error) {
	var session model.ChunkUploadSession
	query := r.db.WithContext(ctx).Where("file_hash = ?", fileHash)

	// 如果提供了 userID，则限定为当前用户的会话
	if userID > 0 {
		query = query.Where("user_id = ?", userID)
	}

	// 查询正在上传中或已完成（待合并）的会话，用于断点续传
	if err := query.Where("status IN ?", []string{
		model.SessionStatusUploading,
		model.SessionStatusCompleted,
	}).
		Order("created_at DESC").
		First(&session).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil // 没有找到不算错误
		}
		return nil, errorx.System(err)
	}
	return &session, nil
}

// UpdateSessionProgress 更新上传进度
func (r *chunkRepository) UpdateSessionProgress(ctx context.Context, sessionID int64, uploadedChunks int) error {
	if err := r.db.WithContext(ctx).
		Model(&model.ChunkUploadSession{}).
		Where("id = ?", sessionID).
		Updates(map[string]interface{}{
			"uploaded_chunks": uploadedChunks,
			"updated_at":      time.Now(),
		}).Error; err != nil {
		return errorx.System(err)
	}
	return nil
}

// IncrementSessionProgress 原子递增上传进度计数，返回递增后的新值
func (r *chunkRepository) IncrementSessionProgress(ctx context.Context, sessionID int64) (int, error) {
	// 使用原子操作递增 uploaded_chunks
	if err := r.db.WithContext(ctx).
		Model(&model.ChunkUploadSession{}).
		Where("id = ?", sessionID).
		Updates(map[string]interface{}{
			"uploaded_chunks": gorm.Expr("uploaded_chunks + 1"),
			"updated_at":      time.Now(),
		}).Error; err != nil {
		return 0, errorx.System(err)
	}

	// 查询更新后的值
	var session model.ChunkUploadSession
	if err := r.db.WithContext(ctx).
		Where("id = ?", sessionID).
		Select("uploaded_chunks").
		First(&session).Error; err != nil {
		return 0, errorx.System(err)
	}

	return session.UploadedChunks, nil
}

// UpdateSessionStatus 更新会话状态
func (r *chunkRepository) UpdateSessionStatus(ctx context.Context, sessionID int64, status string) error {
	if err := r.db.WithContext(ctx).
		Model(&model.ChunkUploadSession{}).
		Where("id = ?", sessionID).
		Updates(map[string]interface{}{
			"status":     status,
			"updated_at": time.Now(),
		}).Error; err != nil {
		return errorx.System(err)
	}
	return nil
}

// UpdateSessionStatusCAS 使用 CAS (Compare-And-Swap) 模式更新会话状态
// 只有当当前状态等于 oldStatus 时才更新为 newStatus
// 返回 (true, nil) 表示更新成功，(false, nil) 表示状态不匹配（已被其他请求更新）
func (r *chunkRepository) UpdateSessionStatusCAS(ctx context.Context, sessionID int64, oldStatus, newStatus string) (bool, error) {
	result := r.db.WithContext(ctx).
		Model(&model.ChunkUploadSession{}).
		Where("id = ? AND status = ?", sessionID, oldStatus).
		Updates(map[string]interface{}{
			"status":     newStatus,
			"updated_at": time.Now(),
		})

	if result.Error != nil {
		return false, errorx.System(result.Error)
	}

	// 检查是否有行被更新
	return result.RowsAffected > 0, nil
}

// GetExpiredSessions 获取过期的上传会话
func (r *chunkRepository) GetExpiredSessions(ctx context.Context, expireTime time.Time) ([]*model.ChunkUploadSession, error) {
	var sessions []*model.ChunkUploadSession
	if err := r.db.WithContext(ctx).
		Where("expires_at < ?", expireTime).
		Where("status IN ?", []string{model.SessionStatusUploading, model.SessionStatusCompleted}).
		Find(&sessions).Error; err != nil {
		return nil, errorx.System(err)
	}
	return sessions, nil
}

// DeleteSession 删除上传会话
func (r *chunkRepository) DeleteSession(ctx context.Context, sessionID int64) error {
	if err := r.db.WithContext(ctx).Delete(&model.ChunkUploadSession{}, sessionID).Error; err != nil {
		return errorx.System(err)
	}
	return nil
}

// CreatePart 创建分片记录
func (r *chunkRepository) CreatePart(ctx context.Context, part *model.ChunkUploadPart) error {
	if err := r.db.WithContext(ctx).Create(part).Error; err != nil {
		// 检查是否是唯一索引冲突（分片已存在）
		if errorx.IsConflict(err) {
			return uploaderrors.ErrChunkAlreadyUploaded
		}
		return errorx.System(err)
	}
	return nil
}

// GetPart 获取分片记录
func (r *chunkRepository) GetPart(ctx context.Context, sessionID int64, partNumber int) (*model.ChunkUploadPart, error) {
	var part model.ChunkUploadPart
	if err := r.db.WithContext(ctx).
		Where("session_id = ? AND part_number = ?", sessionID, partNumber).
		First(&part).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil // 没有找到不算错误
		}
		return nil, errorx.System(err)
	}
	return &part, nil
}

// GetPartsBySession 获取会话的所有分片
func (r *chunkRepository) GetPartsBySession(ctx context.Context, sessionID int64) ([]*model.ChunkUploadPart, error) {
	var parts []*model.ChunkUploadPart
	if err := r.db.WithContext(ctx).
		Where("session_id = ?", sessionID).
		Order("part_number ASC").
		Find(&parts).Error; err != nil {
		return nil, errorx.System(err)
	}
	return parts, nil
}

// DeletePartsBySession 删除会话的所有分片记录
func (r *chunkRepository) DeletePartsBySession(ctx context.Context, sessionID int64) error {
	if err := r.db.WithContext(ctx).
		Where("session_id = ?", sessionID).
		Delete(&model.ChunkUploadPart{}).Error; err != nil {
		return errorx.System(err)
	}
	return nil
}

package service

import (
	"context"
	"fmt"
	"io"
	"time"

	v1 "clomery/api/upload/v1"
	"clomery/config"
	"clomery/internal/infra/storage"
	"clomery/internal/middleware"
	uploaderrors "clomery/internal/modules/upload/errors"
	"clomery/internal/modules/upload/model"
	"clomery/internal/modules/upload/repository"
	"clomery/pkg/errorx"
	"clomery/pkg/logx"
	"clomery/pkg/xid"
)

const (
	defaultChunkMaxSize     = int64(10 << 20) // 10MB
	defaultChunkExpireHours = 24              // 24小时
)

// chunkUploadService 分片上传服务实现
type chunkUploadService struct {
	cfg       *config.UploadConfig
	repo      repository.UploadRepository
	chunkRepo repository.ChunkRepository
	driver    storage.StorageDriver
}

// NewChunkUploadService 创建分片上传服务
func NewChunkUploadService(
	cfg *config.UploadConfig,
	repo repository.UploadRepository,
	chunkRepo repository.ChunkRepository,
	drv storage.StorageDriver,
) v1.ChunkUploadService {
	// 设置默认值
	if cfg.ChunkMaxSize == 0 {
		cfg.ChunkMaxSize = defaultChunkMaxSize
	}
	if cfg.ChunkExpireHours == 0 {
		cfg.ChunkExpireHours = defaultChunkExpireHours
	}

	return &chunkUploadService{
		cfg:       cfg,
		repo:      repo,
		chunkRepo: chunkRepo,
		driver:    drv,
	}
}

// InitChunkUpload 初始化分片上传
func (s *chunkUploadService) InitChunkUpload(ctx context.Context, req *v1.InitChunkUploadReq) (*v1.InitChunkUploadResp, error) {
	// 获取当前用户ID
	var userID int64
	if user, err := middleware.CurrentUser(ctx); err == nil && user != nil {
		userID, _ = xid.ParseID(user.ID)
	}

	// 秒传检测：检查文件是否已存在
	existingUpload, err := s.repo.GetByHash(ctx, req.FileHash)
	if err == nil && existingUpload != nil {
		// 文件已存在，返回已有文件信息（秒传）
		return &v1.InitChunkUploadResp{
			Uploaded: true,
			UploadID: "",
			FileInfo: &v1.UploadFileResp{
				ID:       xid.FormatID(existingUpload.ID),
				Driver:   existingUpload.Driver,
				Name:     existingUpload.Name,
				MimeType: existingUpload.MimeType,
				URL:      existingUpload.URL,
				Size:     existingUpload.Size,
				UserID:   xid.FormatID(existingUpload.UserID),
			},
		}, nil
	}

	// 检查是否有未完成的上传会话
	existingSession, err := s.chunkRepo.GetSessionByFileHash(ctx, req.FileHash, userID)
	if err != nil {
		return nil, err
	}

	if existingSession != nil && existingSession.Status != model.SessionStatusCancelled {
		// 检查会话是否过期
		if time.Now().After(existingSession.ExpiresAt) {
			// 会话已过期，删除旧会话
			_ = s.cleanupSession(ctx, existingSession.ID, existingSession.UploadID)
		} else {
			// 返回已有会话信息（支持断点续传）
			parts, err := s.chunkRepo.GetPartsBySession(ctx, existingSession.ID)
			if err != nil {
				return nil, err
			}

			uploadedChunks := make([]int, 0, len(parts))
			for _, part := range parts {
				uploadedChunks = append(uploadedChunks, part.PartNumber)
			}

			return &v1.InitChunkUploadResp{
				Uploaded:       false,
				UploadID:       xid.FormatID(existingSession.ID),
				UploadedChunks: uploadedChunks,
			}, nil
		}
	}

	// 创建新的上传会话
	sessionID := xid.NewInt64()
	key := s.getSessionKey(sessionID, req.FileName)

	// 调用 driver.CreateMultipartUpload 创建上传会话
	opts := &storage.PutOptions{
		ContentType: req.MimeType,
	}

	multipartUpload, err := s.driver.CreateMultipartUpload(ctx, key, opts)
	if err != nil {
		return nil, fmt.Errorf("创建 Multipart Upload 失败: %w", err)
	}

	now := time.Now()
	expiresAt := now.Add(time.Duration(s.cfg.ChunkExpireHours) * time.Hour)

	session := &model.ChunkUploadSession{
		ID:             sessionID,
		FileHash:       req.FileHash,
		UploadID:       multipartUpload.UploadID, // 保存 S3 UploadID
		Driver:         s.cfg.Driver,
		FileName:       req.FileName,
		FileSize:       req.FileSize,
		MimeType:       req.MimeType,
		ChunkSize:      req.ChunkSize,
		TotalChunks:    req.TotalChunks,
		UploadedChunks: 0,
		Status:         model.SessionStatusUploading,
		UserID:         userID,
		CreatedAt:      now,
		UpdatedAt:      now,
		ExpiresAt:      expiresAt,
	}

	if err := s.chunkRepo.CreateSession(ctx, session); err != nil {
		// 如果数据库创建失败，取消 multipart upload
		_ = s.driver.AbortMultipartUpload(ctx, multipartUpload)
		return nil, err
	}

	return &v1.InitChunkUploadResp{
		Uploaded:       false,
		UploadID:       xid.FormatID(sessionID),
		UploadedChunks: []int{},
	}, nil
}

// UploadChunkPart 上传分片
func (s *chunkUploadService) UploadChunkPart(ctx context.Context, req *v1.UploadChunkPartReq, chunkData io.Reader) (*v1.UploadChunkPartResp, error) {
	// 解析会话ID
	sessionID, err := xid.ParseID(req.UploadID)
	if err != nil {
		return nil, uploaderrors.ErrInvalidSessionID
	}

	// 获取上传会话
	session, err := s.chunkRepo.GetSession(ctx, sessionID)
	if err != nil {
		return nil, err
	}

	// 检查会话状态
	if session.Status == model.SessionStatusCancelled {
		return nil, uploaderrors.ErrSessionNotFound
	}
	if session.Status == model.SessionStatusMerged {
		return nil, errorx.NewInvalidParameter("会话已完成")
	}
	if time.Now().After(session.ExpiresAt) {
		return nil, uploaderrors.ErrSessionExpired
	}

	// 检查分片索引
	if req.ChunkIndex < 1 || req.ChunkIndex > session.TotalChunks {
		return nil, uploaderrors.ErrChunkIndexInvalid
	}

	// 检查分片大小
	if req.ChunkSize > int(s.cfg.ChunkMaxSize) {
		return nil, uploaderrors.ErrChunkTooLarge
	}

	// ChunkIndex 直接作为 S3 PartNumber 使用（从 1 开始）
	partNumber := req.ChunkIndex

	// 检查分片是否已上传（通过 PartNumber 查找）
	existingPart, err := s.chunkRepo.GetPart(ctx, sessionID, partNumber)
	if err != nil {
		return nil, err
	}
	if existingPart != nil && existingPart.PartNumber > 0 {
		// 分片已上传，返回成功（幂等性）
		return &v1.UploadChunkPartResp{
			ChunkIndex:     req.ChunkIndex,
			Uploaded:       true,
			UploadedChunks: session.UploadedChunks,
			TotalChunks:    session.TotalChunks,
		}, nil
	}

	// 构建对象 key
	key := s.getSessionKey(sessionID, session.FileName)

	// 构建 MultipartUpload 对象
	multipartUpload := &storage.MultipartUpload{
		UploadID: session.UploadID,
		Key:      key,
	}

	// 调用 driver.UploadPart 上传分片
	uploadedPart, err := s.driver.UploadPart(ctx, multipartUpload, partNumber, chunkData, int64(req.ChunkSize))
	if err != nil {
		return nil, uploaderrors.ErrUploadFailed
	}

	// 创建分片记录
	now := time.Now()
	part := &model.ChunkUploadPart{
		SessionID:  sessionID,
		ChunkHash:  req.ChunkHash,
		ETag:       uploadedPart.ETag,       // S3 返回的 ETag
		PartNumber: uploadedPart.PartNumber, // S3 PartNumber
		ChunkSize:  req.ChunkSize,
		CreatedAt:  now,
	}

	if err := s.chunkRepo.CreatePart(ctx, part); err != nil {
		// 如果数据库保存失败，记录日志但不影响上传（因为分片已经上传到 S3）
		logx.G(ctx).WithError(err).Error("保存分片记录失败")
		return nil, err
	}

	// 原子递增上传进度，获取递增后的新值
	newUploadedChunks, err := s.chunkRepo.IncrementSessionProgress(ctx, sessionID)
	if err != nil {
		return nil, err
	}

	// 检查是否所有分片已上传
	if newUploadedChunks == session.TotalChunks {
		// 所有分片已上传，更新状态为 completed（待合并），但不自动合并
		_ = s.chunkRepo.UpdateSessionStatus(ctx, sessionID, model.SessionStatusCompleted)
	}

	return &v1.UploadChunkPartResp{
		ChunkIndex:     req.ChunkIndex,
		Uploaded:       true,
		UploadedChunks: newUploadedChunks,
		TotalChunks:    session.TotalChunks,
		Completed:      newUploadedChunks == session.TotalChunks,
	}, nil
}

// CompleteChunkUpload 完成分片上传（合并）
func (s *chunkUploadService) CompleteChunkUpload(ctx context.Context, req *v1.CompleteChunkUploadReq) (*v1.CompleteChunkUploadResp, error) {
	// 解析会话ID
	sessionID, err := xid.ParseID(req.UploadID)
	if err != nil {
		return nil, uploaderrors.ErrInvalidSessionID
	}

	// 获取上传会话
	session, err := s.chunkRepo.GetSession(ctx, sessionID)
	if err != nil {
		return nil, err
	}

	// 检查会话状态
	if session.Status == model.SessionStatusCancelled {
		return nil, uploaderrors.ErrSessionNotFound
	}
	if session.Status == model.SessionStatusMerged {
		// 已经合并过了，直接返回文件信息
		upload, err := s.repo.GetByID(ctx, sessionID)
		if err != nil {
			return nil, err
		}

		return &v1.CompleteChunkUploadResp{
			UploadID:  req.UploadID,
			Completed: true,
			FileInfo: &v1.UploadFileResp{
				ID:       xid.FormatID(upload.ID),
				Driver:   upload.Driver,
				Name:     upload.Name,
				MimeType: upload.MimeType,
				URL:      upload.URL,
				Size:     upload.Size,
				UserID:   xid.FormatID(upload.UserID),
			},
		}, nil
	}

	// 检查是否所有分片已上传
	if session.UploadedChunks != session.TotalChunks {
		return nil, errorx.NewInvalidParameter("分片未全部上传完成")
	}

	// 检查会话状态（必须是 completed 状态才能合并）
	if session.Status != model.SessionStatusCompleted {
		return nil, errorx.NewInvalidParameter("会话状态不正确，无法合并")
	}

	// 使用 CAS 更新状态从 completed 到 uploading（合并中），防止并发重复合并
	canMerge, err := s.chunkRepo.UpdateSessionStatusCAS(ctx, sessionID, model.SessionStatusCompleted, model.SessionStatusUploading)
	if err != nil {
		return nil, err
	}

	if !canMerge {
		// 其他请求正在合并，等待合并完成
		// 重新查询会话状态
		updatedSession, err := s.chunkRepo.GetSession(ctx, sessionID)
		if err != nil {
			return nil, err
		}

		if updatedSession.Status == model.SessionStatusMerged {
			// 合并已完成，查询文件信息
			upload, err := s.repo.GetByID(ctx, sessionID)
			if err != nil {
				return nil, err
			}

			return &v1.CompleteChunkUploadResp{
				UploadID:  req.UploadID,
				Completed: true,
				FileInfo: &v1.UploadFileResp{
					ID:       xid.FormatID(upload.ID),
					Driver:   upload.Driver,
					Name:     upload.Name,
					MimeType: upload.MimeType,
					URL:      upload.URL,
					Size:     upload.Size,
					UserID:   xid.FormatID(upload.UserID),
				},
			}, nil
		}

		// 合并可能正在进行中或失败
		return nil, errorx.NewInvalidParameter("合并正在进行中或已失败，请稍后重试")
	}

	// 当前请求获得合并权限，执行合并操作
	fileInfo, err := s.completeUpload(ctx, sessionID, session)
	if err != nil {
		// 合并失败，将状态回滚到 completed
		_ = s.chunkRepo.UpdateSessionStatus(ctx, sessionID, model.SessionStatusCompleted)
		return nil, err
	}

	return &v1.CompleteChunkUploadResp{
		UploadID:  req.UploadID,
		Completed: true,
		FileInfo:  fileInfo,
	}, nil
}

// completeUpload 完成上传（原 mergeChunksInternal）
// 注意：调用此方法前，会话状态应已通过 CAS 更新为 Completed
func (s *chunkUploadService) completeUpload(ctx context.Context, sessionID int64, session *model.ChunkUploadSession) (*v1.UploadFileResp, error) {
	// 获取所有分片
	parts, err := s.chunkRepo.GetPartsBySession(ctx, sessionID)
	if err != nil {
		return nil, err
	}

	// 检查分片完整性
	if len(parts) != session.TotalChunks {
		return nil, uploaderrors.ErrChunkMergeFailed
	}

	// 构建 UploadedPart 列表（按 PartNumber 排序）
	uploadedParts := make([]*storage.UploadedPart, session.TotalChunks)
	for _, part := range parts {
		if part.PartNumber < 1 || part.PartNumber > session.TotalChunks {
			return nil, uploaderrors.ErrChunkIndexInvalid
		}
		uploadedParts[part.PartNumber-1] = &storage.UploadedPart{
			PartNumber: part.PartNumber,
			ETag:       part.ETag,
			Size:       int64(part.ChunkSize),
		}
	}

	// 构建对象 key
	key := s.getSessionKey(sessionID, session.FileName)

	// 构建 MultipartUpload 对象
	multipartUpload := &storage.MultipartUpload{
		UploadID: session.UploadID,
		Key:      key,
	}

	// 调用 driver.CompleteMultipartUpload 完成上传
	result, err := s.driver.CompleteMultipartUpload(ctx, multipartUpload, uploadedParts)
	if err != nil {
		logx.G(ctx).WithError(err).Error("CompleteMultipartUpload 失败")
		return nil, uploaderrors.ErrChunkMergeFailed
	}

	logx.G(ctx).
		WithField("session_id", xid.FormatID(sessionID)).
		WithField("file_hash", session.FileHash).
		WithField("etag", result.ETag).
		Info("Multipart Upload 完成")

	// 创建文件上传记录
	now := time.Now()
	upload := &model.Upload{
		ID:        sessionID, // 使用 session ID 作为文件 ID
		Driver:    s.cfg.Driver,
		Name:      session.FileName,
		MimeType:  session.MimeType,
		Hash:      session.FileHash,
		Key:       result.Key,
		URI:       result.URI,
		URL:       result.URL,
		Size:      session.FileSize,
		UserID:    session.UserID,
		CreatedAt: now,
	}

	if err := s.repo.Create(ctx, upload); err != nil {
		// 如果数据库保存失败，删除上传的对象
		_ = s.driver.DeleteObject(ctx, result.Key)
		return nil, err
	}

	// 更新会话状态为已合并
	if err := s.chunkRepo.UpdateSessionStatus(ctx, sessionID, model.SessionStatusMerged); err != nil {
		return nil, err
	}

	// 清理分片记录（分片数据已由 driver 自动清理）
	_ = s.chunkRepo.DeletePartsBySession(ctx, sessionID)

	return &v1.UploadFileResp{
		ID:       xid.FormatID(upload.ID),
		Driver:   upload.Driver,
		Name:     upload.Name,
		MimeType: upload.MimeType,
		URL:      upload.URL,
		Size:     upload.Size,
		UserID:   xid.FormatID(upload.UserID),
	}, nil
}

// GetUploadProgress 获取上传进度
func (s *chunkUploadService) GetUploadProgress(ctx context.Context, req *v1.GetUploadProgressReq) (*v1.GetUploadProgressResp, error) {
	// 解析会话ID
	sessionID, err := xid.ParseID(req.UploadID)
	if err != nil {
		return nil, uploaderrors.ErrInvalidSessionID
	}

	// 获取上传会话
	session, err := s.chunkRepo.GetSession(ctx, sessionID)
	if err != nil {
		return nil, err
	}

	// 获取已上传的分片
	parts, err := s.chunkRepo.GetPartsBySession(ctx, sessionID)
	if err != nil {
		return nil, err
	}

	uploadedChunks := make([]int, 0, len(parts))
	for _, part := range parts {
		uploadedChunks = append(uploadedChunks, part.PartNumber)
	}

	return &v1.GetUploadProgressResp{
		UploadID:       req.UploadID,
		Status:         session.Status,
		TotalChunks:    session.TotalChunks,
		UploadedChunks: uploadedChunks,
		FileHash:       session.FileHash,
		FileName:       session.FileName,
		FileSize:       session.FileSize,
	}, nil
}

// CancelUpload 取消上传
func (s *chunkUploadService) CancelUpload(ctx context.Context, req *v1.CancelUploadReq) error {
	// 解析会话ID
	sessionID, err := xid.ParseID(req.UploadID)
	if err != nil {
		return uploaderrors.ErrInvalidSessionID
	}

	// 获取上传会话
	session, err := s.chunkRepo.GetSession(ctx, sessionID)
	if err != nil {
		return err
	}

	// 更新会话状态为取消
	if err := s.chunkRepo.UpdateSessionStatus(ctx, sessionID, model.SessionStatusCancelled); err != nil {
		return err
	}

	// 清理分片文件和记录
	return s.cleanupSession(ctx, sessionID, session.UploadID)
}

// CleanupExpiredSessions 清理过期会话（定时任务）
func (s *chunkUploadService) CleanupExpiredSessions(ctx context.Context) error {
	// 查询过期的会话
	expiredSessions, err := s.chunkRepo.GetExpiredSessions(ctx, time.Now())
	if err != nil {
		return err
	}

	// 清理每个过期会话
	for _, session := range expiredSessions {
		_ = s.cleanupSession(ctx, session.ID, session.UploadID)
	}

	return nil
}

// getSessionKey 获取会话 key
func (s *chunkUploadService) getSessionKey(sessionID int64, fileName string) string {
	return fmt.Sprintf("%s/%s", xid.FormatID(sessionID), fileName)
}

// cleanupSession 清理会话（内部方法）
func (s *chunkUploadService) cleanupSession(ctx context.Context, sessionID int64, uploadID string) error {
	// 获取会话信息（需要 key）
	session, err := s.chunkRepo.GetSession(ctx, sessionID)
	if err != nil {
		return err
	}

	// 构建对象 key
	key := s.getSessionKey(sessionID, session.FileName)

	// 取消 Multipart Upload（会自动清理分片）
	multipartUpload := &storage.MultipartUpload{
		UploadID: uploadID,
		Key:      key,
	}
	_ = s.driver.AbortMultipartUpload(ctx, multipartUpload)

	// 删除分片记录
	_ = s.chunkRepo.DeletePartsBySession(ctx, sessionID)

	// 删除会话记录
	return s.chunkRepo.DeleteSession(ctx, sessionID)
}

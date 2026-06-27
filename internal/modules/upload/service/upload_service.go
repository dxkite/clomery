package service

import (
	"context"
	"fmt"
	"mime/multipart"
	"time"

	v1 "clomery/api/upload/v1"
	"clomery/config"
	"clomery/internal/infra/storage"
	"clomery/internal/middleware"
	uploaderrors "clomery/internal/modules/upload/errors"
	"clomery/internal/modules/upload/model"
	"clomery/internal/modules/upload/repository"
	"clomery/pkg/errorx"
	"clomery/pkg/xid"
)

const (
	defaultUploadLimit = int64(5 << 20) // 5MB
)

// uploadService 上传服务实现
type uploadService struct {
	cfg    *config.UploadConfig
	repo   repository.UploadRepository
	driver storage.StorageDriver
}

// NewUploadService 创建上传服务
func NewUploadService(cfg *config.UploadConfig, repo repository.UploadRepository, drv storage.StorageDriver) (v1.UploadService, error) {
	return &uploadService{
		cfg:    cfg,
		repo:   repo,
		driver: drv,
	}, nil
}

// Upload 上传文件
func (s *uploadService) Upload(ctx context.Context, req *v1.UploadFileReq, header *multipart.FileHeader) (*v1.UploadFileResp, error) {
	// 检查文件大小
	if header.Size > s.cfg.LimitSize {
		return nil, uploaderrors.ErrFileTooLarge
	}

	// 获取当前用户ID
	var userID int64
	if user, err := middleware.CurrentUser(ctx); err == nil && user != nil {
		userID, _ = xid.ParseID(user.ID)
	}

	// 打开上传的文件
	file, err := header.Open()
	if err != nil {
		return nil, errorx.System(err)
	}
	defer file.Close()

	// 生成文件ID
	fileID := xid.NewInt64()

	key := fmt.Sprintf("%s/%s", xid.FormatID(fileID), header.Filename)

	// 使用 PutObject 上传
	opts := &storage.PutOptions{
		ContentType: header.Header.Get("Content-Type"),
	}

	result, err := s.driver.PutObject(ctx, key, file, header.Size, opts)
	if err != nil {
		return nil, uploaderrors.ErrUploadFailed
	}

	// 创建数据库记录
	now := time.Now()
	upload := &model.Upload{
		ID:        fileID,
		Driver:    s.cfg.Driver,
		Name:      header.Filename,
		MimeType:  header.Header.Get("Content-Type"),
		Hash:      result.ETag,
		Key:       key,
		URI:       result.URI,
		URL:       result.URL,
		Size:      header.Size,
		UserID:    userID,
		CreatedAt: now,
	}

	if err := s.repo.Create(ctx, upload); err != nil {
		// 如果数据库保存失败，尝试删除已保存的文件
		_ = s.driver.DeleteObject(ctx, result.Key)
		return nil, err
	}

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

// GetFile 获取文件
func (s *uploadService) GetFile(ctx context.Context, req *v1.GetFileReq) (*v1.GetFileResp, error) {
	// 解析文件ID
	fileID, err := xid.ParseID(req.ID)
	if err != nil {
		return nil, uploaderrors.ErrInvalidFileID
	}

	// 获取文件记录
	upload, err := s.repo.GetByID(ctx, fileID)
	if err != nil {
		return nil, err
	}

	return &v1.GetFileResp{
		ID:       xid.FormatID(upload.ID),
		Driver:   upload.Driver,
		Name:     upload.Name,
		MimeType: upload.MimeType,
		URI:      upload.URI,
		URL:      upload.URL,
		Size:     upload.Size,
	}, nil
}

// DeleteFile 删除文件
func (s *uploadService) DeleteFile(ctx context.Context, req *v1.DeleteFileReq) error {
	// 解析文件ID
	fileID, err := xid.ParseID(req.ID)
	if err != nil {
		return uploaderrors.ErrInvalidFileID
	}

	// 获取文件记录
	upload, err := s.repo.GetByID(ctx, fileID)
	if err != nil {
		return err
	}

	// 先删除数据库记录
	if err := s.repo.Delete(ctx, fileID); err != nil {
		return err
	}

	// 使用 DeleteObject 删除物理文件（LocalS3Driver 会处理引用计数）
	if err := s.driver.DeleteObject(ctx, upload.Key); err != nil {
		// 物理文件删除失败只记录日志，不影响业务
		// 因为可能还有其他引用
	}

	return nil
}

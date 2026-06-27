package v1

import (
	"context"
	"io"
	"mime/multipart"
)

// UploadService 文件上传服务接口
type UploadService interface {
	// Upload 上传文件
	Upload(ctx context.Context, req *UploadFileReq, header *multipart.FileHeader) (*UploadFileResp, error)
	// GetFile 获取文件（返回文件内容）
	GetFile(ctx context.Context, req *GetFileReq) (*GetFileResp, error)
	// DeleteFile 删除文件
	DeleteFile(ctx context.Context, req *DeleteFileReq) error
}

// ChunkUploadService 分片上传服务接口
type ChunkUploadService interface {
	// InitChunkUpload 初始化分片上传
	InitChunkUpload(ctx context.Context, req *InitChunkUploadReq) (*InitChunkUploadResp, error)
	// UploadChunkPart 上传分片
	UploadChunkPart(ctx context.Context, req *UploadChunkPartReq, chunkData io.Reader) (*UploadChunkPartResp, error)
	// CompleteChunkUpload 完成分片上传（合并）
	CompleteChunkUpload(ctx context.Context, req *CompleteChunkUploadReq) (*CompleteChunkUploadResp, error)
	// GetUploadProgress 获取上传进度
	GetUploadProgress(ctx context.Context, req *GetUploadProgressReq) (*GetUploadProgressResp, error)
	// CancelUpload 取消上传
	CancelUpload(ctx context.Context, req *CancelUploadReq) error
	// CleanupExpiredSessions 清理过期会话（定时任务）
	CleanupExpiredSessions(ctx context.Context) error
}

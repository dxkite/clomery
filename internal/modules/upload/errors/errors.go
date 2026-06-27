package errors

import "clomery/pkg/errorx"

// Upload 模块错误定义

var (
	ErrFileNotFound    = errorx.NewNotFound("文件不存在").WithCode("file_not_found")
	ErrInvalidFileID   = errorx.NewInvalidParameter("无效的文件ID").WithCode("invalid_file_id")
	ErrFileTooLarge    = errorx.NewInvalidParameter("文件大小超过限制").WithCode("file_too_large")
	ErrInvalidFileType = errorx.NewInvalidParameter("不支持的文件类型").WithCode("invalid_file_type")
	ErrUploadFailed    = errorx.NewSystem("上传失败").WithCode("upload_failed")
	ErrDriverNotFound  = errorx.NewInvalidParameter("存储驱动不存在").WithCode("driver_not_found")

	// 分片上传相关错误
	ErrChunkTooLarge        = errorx.NewInvalidParameter("分片过大").WithCode("chunk_too_large")
	ErrSessionNotFound      = errorx.NewNotFound("上传会话不存在").WithCode("session_not_found")
	ErrSessionExpired       = errorx.NewInvalidParameter("上传会话已过期").WithCode("session_expired")
	ErrChunkIndexInvalid    = errorx.NewInvalidParameter("分片索引无效").WithCode("chunk_index_invalid")
	ErrChunkAlreadyUploaded = errorx.NewInvalidParameter("分片已上传").WithCode("chunk_already_uploaded")
	ErrChunkMergeFailed     = errorx.NewSystem("分片合并失败").WithCode("chunk_merge_failed")
	ErrHashMismatch         = errorx.NewInvalidParameter("哈希校验失败").WithCode("hash_mismatch")
	ErrInvalidSessionID     = errorx.NewInvalidParameter("无效的会话ID").WithCode("invalid_session_id")
)

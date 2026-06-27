package model

import "time"

// ChunkUploadSession 分片上传会话模型（PO）
type ChunkUploadSession struct {
	ID             int64     `gorm:"column:id;primaryKey" json:"id"`
	FileHash       string    `gorm:"column:file_hash;type:varchar(64);not null;index:idx_file_hash" json:"file_hash"`
	UploadID       string    `gorm:"column:upload_id;type:varchar(255);default:''" json:"upload_id"` // S3 Multipart UploadID
	Driver         string    `gorm:"column:driver;type:varchar(50);default:'local'" json:"driver"`   // 存储驱动类型
	FileName       string    `gorm:"column:file_name;type:varchar(255);not null" json:"file_name"`
	FileSize       int64     `gorm:"column:file_size;not null" json:"file_size"`
	MimeType       string    `gorm:"column:mime_type;type:varchar(100)" json:"mime_type"`
	ChunkSize      int       `gorm:"column:chunk_size;not null" json:"chunk_size"`
	TotalChunks    int       `gorm:"column:total_chunks;not null" json:"total_chunks"`
	UploadedChunks int       `gorm:"column:uploaded_chunks;default:0" json:"uploaded_chunks"`
	Status         string    `gorm:"column:status;type:varchar(20);not null;index:idx_status" json:"status"` // uploading, completed, merged, cancelled
	UserID         int64     `gorm:"column:user_id;index:idx_user_id" json:"user_id"`
	CreatedAt      time.Time `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt      time.Time `gorm:"column:updated_at;not null" json:"updated_at"`
	ExpiresAt      time.Time `gorm:"column:expires_at;not null;index:idx_expires_at" json:"expires_at"`
}

// TableName 指定表名
func (ChunkUploadSession) TableName() string {
	return "chunk_upload_sessions"
}

// 会话状态常量
const (
	SessionStatusUploading = "uploading" // 上传中
	SessionStatusCompleted = "completed" // 所有分片上传完成
	SessionStatusMerged    = "merged"    // 已合并
	SessionStatusCancelled = "cancelled" // 已取消
)

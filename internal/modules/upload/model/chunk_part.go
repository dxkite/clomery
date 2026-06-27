package model

import "time"

// ChunkUploadPart 分片上传部分模型（PO）
type ChunkUploadPart struct {
	ID         int64     `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	SessionID  int64     `gorm:"column:session_id;not null;index:idx_session_id;uniqueIndex:uk_session_part" json:"session_id"`
	ChunkHash  string    `gorm:"column:chunk_hash;type:varchar(64)" json:"chunk_hash"`
	ETag       string    `gorm:"column:etag;type:varchar(255);default:''" json:"etag"` // S3 Part ETag
	PartNumber int       `gorm:"column:part_number;not null;uniqueIndex:uk_session_part" json:"part_number"` // S3 Part Number（从 1 开始）
	ChunkSize  int       `gorm:"column:chunk_size;not null" json:"chunk_size"`
	CreatedAt  time.Time `gorm:"column:created_at;not null" json:"created_at"`
}

// TableName 指定表名
func (ChunkUploadPart) TableName() string {
	return "chunk_upload_parts"
}

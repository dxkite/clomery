package model

import "time"

// Upload 文件上传模型（PO）
type Upload struct {
	ID        int64      `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Driver    string     `gorm:"column:driver;type:varchar(50);not null" json:"driver"`
	Name      string     `gorm:"column:name;type:varchar(255);not null" json:"name"`
	MimeType  string     `gorm:"column:mime_type;type:varchar(100);not null" json:"mime_type"`
	Hash      string     `gorm:"column:hash;type:varchar(64);not null" json:"hash"`
	Key       string     `gorm:"column:key;type:varchar(500);not null" json:"key"`
	URI       string     `gorm:"column:uri;type:varchar(500);not null" json:"uri"`
	URL       string     `gorm:"column:url;type:varchar(500);not null" json:"url"`
	Size      int64      `gorm:"column:size;not null" json:"size"`
	UserID    int64      `gorm:"column:user_id;index" json:"user_id"`
	CreatedAt time.Time  `gorm:"column:created_at;not null" json:"created_at"`
	DeletedAt *time.Time `gorm:"column:deleted_at;index" json:"deleted_at,omitempty"`
}

// TableName 指定表名
func (Upload) TableName() string {
	return "uploads"
}

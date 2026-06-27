package model

import "time"

// SiteConfig 站点配置键值存储
type SiteConfig struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	Key       string    `gorm:"type:varchar(100);uniqueIndex;not null" json:"key"` // 配置键，如 "site", "navbar"
	Value     string    `gorm:"type:longtext" json:"value"`                        // JSON 序列化配置对象
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (SiteConfig) TableName() string {
	return "site_configs"
}

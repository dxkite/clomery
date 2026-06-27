package model

import (
	"time"
)

// Token 用户令牌模型
type Token struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    int64     `gorm:"index;not null" json:"user_id"`
	Token     string    `gorm:"type:varchar(64);uniqueIndex;not null" json:"token"`
	ExpiresAt time.Time `gorm:"not null" json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName 指定表名
func (Token) TableName() string {
	return "tokens"
}

// IsExpired 判断 token 是否已过期
func (t *Token) IsExpired() bool {
	return time.Now().After(t.ExpiresAt)
}

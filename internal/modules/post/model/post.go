package model

import (
	"time"

	"gorm.io/gorm"
)

type Post struct {
	ID           int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	Title        string         `gorm:"type:varchar(200);not null" json:"title"`
	Slug         string         `gorm:"type:varchar(200);not null;uniqueIndex" json:"slug"`
	Content      string         `gorm:"type:longtext" json:"content"`
	Summary      string         `gorm:"type:text" json:"summary"`
	Image        string         `gorm:"type:varchar(500)" json:"image"`
	Author       string         `gorm:"type:varchar(100)" json:"author"`
	Status       string         `gorm:"type:varchar(20);default:'draft'" json:"status"` // draft/published
	Pinned       bool           `gorm:"default:false" json:"pinned"`
	Lang         string         `gorm:"type:varchar(10);default:'zh_CN'" json:"lang"`
	Password     string         `gorm:"type:varchar(255)" json:"password"`
	PasswordHint string         `gorm:"type:varchar(200)" json:"passwordHint"`
	ViewCount    int64          `gorm:"default:0" json:"viewCount"`
	CategoryID   *int64         `gorm:"index" json:"categoryId"`
	PublishedAt  *time.Time     `json:"publishedAt"`
	CreatedAt    time.Time      `json:"createdAt"`
	UpdatedAt    time.Time      `json:"updatedAt"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"deletedAt"`
}

func (Post) TableName() string {
	return "posts"
}

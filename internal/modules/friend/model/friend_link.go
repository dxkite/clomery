package model

import "time"

type FriendLink struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	Title     string    `gorm:"type:varchar(200);not null" json:"title"`
	ImgURL    string    `gorm:"type:varchar(500)" json:"imgUrl"`
	Desc      string    `gorm:"type:text" json:"desc"`
	SiteURL   string    `gorm:"type:varchar(500);not null" json:"siteUrl"`
	Tags      string    `gorm:"type:json" json:"tags"` // JSON []string
	Weight    int       `gorm:"default:0" json:"weight"`
	Enabled   bool      `gorm:"default:true" json:"enabled"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (FriendLink) TableName() string {
	return "friend_links"
}

package model

import "time"

type PostTag struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	PostID    int64     `gorm:"index:idx_post_tag,unique" json:"postId"`
	TagID     int64     `gorm:"index:idx_post_tag,unique" json:"tagId"`
	CreatedAt time.Time `json:"createdAt"`
}

func (PostTag) TableName() string {
	return "post_tags"
}

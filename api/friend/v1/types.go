package v1

// FriendLink 友链 DTO
type FriendLink struct {
	ID      string   `json:"id,omitempty"`
	Title   string   `json:"title,omitempty"`
	ImgURL  string   `json:"imgUrl,omitempty"`
	Desc    string   `json:"desc,omitempty"`
	SiteURL string   `json:"siteUrl,omitempty"`
	Tags    []string `json:"tags,omitempty"`
	Weight  int      `json:"weight,omitempty"`
	Enabled bool     `json:"enabled"`
}

// FriendLinkList 友链列表响应
type FriendLinkList struct {
	Total int64         `json:"total"`
	Items []*FriendLink `json:"items"`
}

// CreateFriendLinkReq 创建友链请求
type CreateFriendLinkReq struct {
	Title   string   `json:"title" validate:"required,max=200"`
	ImgURL  string   `json:"imgUrl" validate:"omitempty,max=500"`
	Desc    string   `json:"desc" validate:"omitempty"`
	SiteURL string   `json:"siteUrl" validate:"required,max=500"`
	Tags    []string `json:"tags" validate:"omitempty"`
	Weight  int      `json:"weight" validate:"omitempty,min=0"`
	Enabled *bool    `json:"enabled" validate:"omitempty"`
}

// UpdateFriendLinkReq 更新友链请求
type UpdateFriendLinkReq struct {
	ID      string    `json:"id" validate:"required"`
	Title   string    `json:"title" validate:"omitempty,max=200"`
	ImgURL  string    `json:"imgUrl" validate:"omitempty,max=500"`
	Desc    string    `json:"desc" validate:"omitempty"`
	SiteURL string    `json:"siteUrl" validate:"omitempty,max=500"`
	Tags    []string  `json:"tags" validate:"omitempty"`
	Weight  *int      `json:"weight" validate:"omitempty,min=0"`
	Enabled *bool     `json:"enabled" validate:"omitempty"`
}

// DeleteFriendLinkReq 删除友链请求
type DeleteFriendLinkReq struct {
	ID string `json:"id" validate:"required"`
}

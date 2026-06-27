package errors

import "clomery/pkg/errorx"

var (
	ErrFriendLinkNotFound  = errorx.NewNotFound("友链不存在").WithCode("friend_link_not_found")
	ErrFriendLinkExists    = errorx.NewConflict("友链已存在").WithCode("friend_link_exists")
	ErrInvalidFriendLinkID = errorx.NewInvalidParameter("无效的友链ID").WithCode("invalid_friend_link_id")
)

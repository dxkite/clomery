package errors

import "clomery/pkg/errorx"

// 文章相关错误
var (
	ErrPostNotFound  = errorx.NewNotFound("文章不存在").WithCode("post_not_found")
	ErrPostExists    = errorx.NewConflict("文章已存在").WithCode("post_exists")
	ErrInvalidPostID = errorx.NewInvalidParameter("无效的文章ID").WithCode("invalid_post_id")
	ErrInvalidStatus = errorx.NewInvalidParameter("无效的状态").WithCode("invalid_status")
	ErrPostLocked    = errorx.NewForbidden("文章需要密码访问").WithCode("post_locked")
)

// 分类相关错误
var (
	ErrCategoryNotFound  = errorx.NewNotFound("分类不存在").WithCode("category_not_found")
	ErrCategoryExists    = errorx.NewConflict("分类已存在").WithCode("category_exists")
	ErrInvalidCategoryID = errorx.NewInvalidParameter("无效的分类ID").WithCode("invalid_category_id")
)

// 标签相关错误
var (
	ErrTagNotFound  = errorx.NewNotFound("标签不存在").WithCode("tag_not_found")
	ErrTagExists    = errorx.NewConflict("标签已存在").WithCode("tag_exists")
	ErrInvalidTagID = errorx.NewInvalidParameter("无效的标签ID").WithCode("invalid_tag_id")
)

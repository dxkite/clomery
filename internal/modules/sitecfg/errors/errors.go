package errors

import "clomery/pkg/errorx"

var (
	ErrConfigNotFound = errorx.NewNotFound("配置不存在").WithCode("config_not_found")
)

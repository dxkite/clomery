package v1

import "clomery/pkg/bus"

// PostBus 文章切面总线（供外部模块注册过滤器/钩子/事件订阅）
type PostBus struct {
	GetPostDetailResp bus.Aspect[*GetPostDetailResp]
}

// NewPostBus 创建文章总线
func NewPostBus(d bus.EventDriver) *PostBus {
	return &PostBus{
		GetPostDetailResp: bus.NewAspect[*GetPostDetailResp](d),
	}
}

package bus

import (
	"context"
	"clomery/pkg/logx"
)

// Aspect 将 Filter、Hook、EventBus 聚合为单一切面。
// 注册时三类操作通过 AddFilter / AddHook / Subscribe 挂载到同一切面点；
// 执行时调用 Apply 按固定顺序运行：Filter → Hook → Event。
type Aspect[D any] interface {
	// AddFilter 注册同步变换函数，按注册顺序依次执行。
	AddFilter(f func(ctx context.Context, data D) (D, error))
	// AddHook 注册同步校验函数，首个非 nil error 短路返回。
	AddHook(h func(ctx context.Context, data D) error)
	// Subscribe 注册异步事件订阅者。
	Subscribe(h func(ctx context.Context, data D) error)

	// Apply 按 Filter → Hook → Event 顺序执行切面。
	// Hook 失败时立即返回 error，Event 不触发。
	Apply(ctx context.Context, data D) (D, error)
}

type aspectImpl[D any] struct {
	filter Filter[D]
	hook   Hook[D]
	event  EventBus[D]
}

// NewAspect 创建线程安全的 Aspect。
func NewAspect[D any](driver EventDriver) Aspect[D] {
	return &aspectImpl[D]{
		filter: NewFilter[D](),
		hook:   NewHook[D](),
		event:  NewEventBus[D](driver),
	}
}

func (a *aspectImpl[D]) AddFilter(f func(context.Context, D) (D, error)) {
	a.filter.Add(f)
}

func (a *aspectImpl[D]) AddHook(h func(context.Context, D) error) {
	a.hook.Register(h)
}

func (a *aspectImpl[D]) Subscribe(h func(context.Context, D) error) {
	a.event.Subscribe(h)
}

func (a *aspectImpl[D]) Apply(ctx context.Context, data D) (D, error) {
	data, err := a.filter.Process(ctx, data)
	if err != nil {
		return data, err
	}

	if err := a.hook.Run(ctx, data); err != nil {
		return data, err
	}

	if err := a.event.Publish(ctx, data); err != nil {
		logx.G(ctx).WithError(err).Warn("Event Publish 出错")
	}

	return data, nil
}

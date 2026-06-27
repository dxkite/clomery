package bus

import (
	"context"
	"sync"
)

// Hook 按类型 D 注册的同步钩子；Run 顺序执行，首个非 nil error 即短路返回。
type Hook[D any] interface {
	Register(h func(ctx context.Context, data D) error)
	Run(ctx context.Context, data D) error
}

type hookImpl[D any] struct {
	mu    sync.RWMutex
	hooks []func(context.Context, D) error
}

// NewHook 创建线程安全的 Hook。
func NewHook[D any]() Hook[D] {
	return &hookImpl[D]{}
}

func (h *hookImpl[D]) Register(fn func(context.Context, D) error) {
	if fn == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.hooks = append(h.hooks, fn)
}

func (h *hookImpl[D]) Run(ctx context.Context, d D) error {
	h.mu.RLock()
	snapshot := append([]func(context.Context, D) error(nil), h.hooks...)
	h.mu.RUnlock()
	for _, fn := range snapshot {
		if err := fn(ctx, d); err != nil {
			return err
		}
	}
	return nil
}

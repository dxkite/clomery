package bus

import (
	"context"
	"sync"
)

// Filter 按类型 D 的同步流水线；Process 按 Add 顺序依次执行。
type Filter[D any] interface {
	Add(f func(ctx context.Context, data D) (D, error))
	Process(ctx context.Context, data D) (D, error)
}

type filterImpl[D any] struct {
	mu    sync.RWMutex
	chain []func(context.Context, D) (D,error)
}

// NewFilter 创建线程安全的 Filter。
func NewFilter[D any]() Filter[D] {
	return &filterImpl[D]{}
}

func (f *filterImpl[D]) Add(fn func(context.Context, D)  (D,error)) {
	if fn == nil {
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.chain = append(f.chain, fn)
}

func (f *filterImpl[D]) Process(ctx context.Context, d D) (D, error) {
	f.mu.RLock()
	chain := append([]func(context.Context, D) (D,error)(nil), f.chain...)
	f.mu.RUnlock()
	var err error
	for _, fn := range chain {
		d, err = fn(ctx, d)
		if err != nil {
			return d, err
		}
	}
	return d, nil
}

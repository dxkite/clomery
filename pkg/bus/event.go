package bus

import (
	"context"
	"encoding/json"
	"reflect"
	"strconv"
)

type EventDriver interface {
	Subscribe(name string, id string, h func(ctx context.Context, data string) error) error
	Publish(name string, ctx context.Context, data string) error
	Unsubscribe(name string, id string) error

	Run(ctx context.Context) error
	Shutdown(ctx context.Context) error
}

type EventBus[D any] interface {
	Subscribe(h func(ctx context.Context, data D) error) error
	Publish(ctx context.Context, data D) error
	Unsubscribe(h func(ctx context.Context, data D) error) error
}

// eventBus 泛型包装层
type eventBus[D any] struct {
	driver EventDriver
	name   string // 内部用固定事件名
}

func NewEventBus[D any](driver EventDriver) EventBus[D] {
	var typ D
	name := reflect.TypeOf(typ).String()
	return &eventBus[D]{
		driver: driver,
		name:   name,
	}
}

func (b *eventBus[D]) Subscribe(h func(ctx context.Context, data D) error) error {
	ptr := reflect.ValueOf(h).Pointer()
	id := strconv.FormatUint(uint64(ptr), 10)
	return b.driver.Subscribe(b.name, id, func(ctx context.Context, data string) error {
		var d D
		err := json.Unmarshal([]byte(data), &d)
		if err != nil {
			return err
		}
		return h(ctx, d)
	})
}

func (b *eventBus[D]) Publish(ctx context.Context, data D) error {
	item, err := json.Marshal(data)
	if err != nil {
		return err
	}
	return b.driver.Publish(b.name, ctx, string(item))
}

func (b *eventBus[D]) Unsubscribe(h func(ctx context.Context, data D) error)  error{
	ptr := reflect.ValueOf(h).Pointer()
	id := strconv.FormatUint(uint64(ptr), 10)
	return b.driver.Unsubscribe(b.name, id)
}



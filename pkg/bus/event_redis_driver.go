package bus

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"clomery/pkg/logx"
	"sync"
	"time"

	"github.com/panjf2000/ants/v2"
	"github.com/redis/go-redis/v9"
)

const (
	defaultRetryTimes = 3
	defaultRetryDelay = 100 * time.Millisecond
)

// redisEvent 传输结构
type redisEvent struct {
	Ctx  map[string]string `json:"ctx"`
	Data string            `json:"data"`
}

// RedisDriver 协程池版本
type RedisDriver struct {
	client      redis.UniversalClient
	mu          sync.RWMutex
	subscribers map[string][]subscriber
	pubsub      *redis.PubSub
	ctxKeys     []string
	retryTimes  int
	retryDelay  time.Duration
	closed      bool
	closeChan   chan struct{}
	pool        *ants.Pool // 协程池
}

type subscriber struct {
	id string
	fn func(ctx context.Context, data string) error
}

// NewRedisDriver 正确构造
func NewRedisDriver(
	client redis.UniversalClient,
	ctxKeys []string,
	retryTimes int,
	poolSize int,
) (*RedisDriver, error) {
	if retryTimes <= 0 {
		retryTimes = defaultRetryTimes
	}
	if poolSize <= 0 {
		poolSize = 100
	}

	// 创建 ants 池
	pool, err := ants.NewPool(poolSize, ants.WithPanicHandler(func(p any) {
		fmt.Printf("event handler panic: %v\n", p)
	}))
	if err != nil {
		return nil, err
	}

	return &RedisDriver{
		client:      client,
		subscribers: make(map[string][]subscriber),
		ctxKeys:     deduplicateCtxKeys(ctxKeys),
		retryTimes:  retryTimes,
		retryDelay:  defaultRetryDelay,
		closeChan:   make(chan struct{}),
		pool:        pool,
	}, nil
}

func deduplicateCtxKeys(keys []string) []string {
	seen := make(map[string]struct{})
	res := make([]string, 0, len(keys))
	for _, k := range keys {
		if _, ok := seen[k]; !ok {
			seen[k] = struct{}{}
			res = append(res, k)
		}
	}
	return res
}

// Subscribe
func (r *RedisDriver) Subscribe(name string, id string, h func(ctx context.Context, data string) error) error {
	if name == "" || h == nil {
		return errors.New("invalid name or handler")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	for _, s := range r.subscribers[name] {
		if s.id == id {
			return nil
		}
	}

	r.subscribers[name] = append(r.subscribers[name], subscriber{id: id, fn: h})
	return nil
}

// Unsubscribe
func (r *RedisDriver) Unsubscribe(name string, id string) error {
	if name == "" {
		return nil
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	out := make([]subscriber, 0, len(r.subscribers[name]))
	for _, s := range r.subscribers[name] {
		if s.id != id {
			out = append(out, s)
		}
	}
	r.subscribers[name] = out
	return nil
}

// Publish
func (r *RedisDriver) Publish(name string, ctx context.Context, data string) error {
	if name == "" {
		return errors.New("name empty")
	}

	r.mu.RLock()
	closed := r.closed
	r.mu.RUnlock()
	if closed {
		return errors.New("driver closed")
	}

	vals := make(map[string]string, len(r.ctxKeys))
	for _, key := range r.ctxKeys {
		if val := ctx.Value(key); val != nil {
			if vv, ok := val.(string); ok {
				vals[key] = vv
			}
		}
	}

	event := redisEvent{
		Ctx:  vals,
		Data: data,
	}

	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}

	return r.client.Publish(ctx, name, payload).Err()
}

// Run
func (r *RedisDriver) Run(ctx context.Context) error {
	r.mu.Lock()
	if r.closed {
		r.mu.Unlock()
		return errors.New("driver closed")
	}

	channels := make([]string, 0, len(r.subscribers))
	for ch := range r.subscribers {
		channels = append(channels, ch)
	}
	r.pubsub = r.client.Subscribe(ctx, channels...)
	r.mu.Unlock()

	ch := r.pubsub.Channel()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-r.closeChan:
			return nil
		case msg, ok := <-ch:
			if !ok {
				return nil
			}

			logx.G(ctx).WithField("msg", msg).Info("Event Received")

			var event redisEvent
			if err := json.Unmarshal([]byte(msg.Payload), &event); err != nil {
				logx.G(ctx).WithError(err).Info("[redis] parse event failed")
				continue
			}

			r.dispatch(ctx, msg.Channel, event)
		}
	}
}

// 协程池执行
func (r *RedisDriver) dispatch(baseCtx context.Context, name string, event redisEvent) {
	r.mu.RLock()
	subs := r.subscribers[name]
	r.mu.RUnlock()

	newCtx := baseCtx
	for k, v := range event.Ctx {
		newCtx = context.WithValue(newCtx, k, v)
	}

	for _, s := range subs {
		fn := s.fn

		if err := r.pool.Submit(func() {
			var err error
			logx.G(newCtx).WithField("name", name).Debug("[redis] dispatching")

			for i := 0; i <= r.retryTimes; i++ {
				err = fn(newCtx, event.Data)
				if err == nil {
					return
				}

				logx.G(newCtx).WithError(err).WithField("name", name).WithField("retry", i).Debug("Dispatching failed, retrying")
				if i < r.retryTimes {
					time.Sleep(r.retryDelay)
				}
			}

			logx.G(newCtx).WithError(err).WithField("name", name).WithField("retry", r.retryTimes).Debug("Dispatching failed")
		}); err != nil {
			logx.G(newCtx).WithError(err).WithField("name", name).Debug("Dispatching failed")
		}
	}
}

// Shutdown
func (r *RedisDriver) Shutdown(ctx context.Context) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.closed {
		return nil
	}
	r.closed = true
	close(r.closeChan)

	if r.pubsub != nil {
		_ = r.pubsub.Close()
	}

	// 释放协程池
	r.pool.Release()

	return nil
}

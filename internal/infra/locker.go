package infra

import (
	"context"
	"errors"
	"fmt"
	"clomery/config"
	"clomery/pkg/errorx"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

var (
	ErrLockerAcquireFailed = errorx.NewInvalidParameter("reach concurrency limit").WithCode("reach_concurrency_limit")
	ErrLockerReleaseFailed = errors.New("locker release failed")
)

const (
	lockKeyPrefix = "lock:"

	// releaseScript 释放锁的 Lua 脚本
	// 返回值: 1=成功删除, 0=token 不匹配, -1=锁已不存在(过期)
	releaseScript = `
if redis.call("get", KEYS[1]) == ARGV[1] then
    return redis.call("del", KEYS[1])
elseif redis.call("exists", KEYS[1]) == 0 then
    return -1
else
    return 0
end
`
)

// Locker 分布式锁接口
type Locker interface {
	// Acquire 尝试获取锁
	// 返回的 release 函数用于释放锁，可直接配合 defer 使用
	// err 不为 nil 表示获取失败（锁已被占用或发生错误）
	Acquire(ctx context.Context, key string, expiration time.Duration) (release func() error, err error)

	// Release 释放锁（通常通过 Acquire 返回的 release 函数调用，也可单独使用）
	// 需要传入获取锁时返回的 token，确保只能释放自己持有的锁
	Release(ctx context.Context, key string, token string) error
}

// NewLocker 基于配置创建 Redis 分布式锁实例
func NewLocker(cfg *config.Config) (Locker, error) {
	rdb := redis.NewUniversalClient(&redis.UniversalOptions{
		Addrs:    []string{fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port)},
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	return NewRedisLock(rdb), nil
}

// NewRedisLock 基于已有的 Redis 客户端创建分布式锁实例（推荐，便于复用连接池）
func NewRedisLock(client redis.UniversalClient) Locker {
	return &redisLock{
		client: client,
	}
}

type redisLock struct {
	client redis.UniversalClient
}

func (l *redisLock) Acquire(ctx context.Context, key string, expiration time.Duration) (func() error, error) {
	token := uuid.New().String()
	lockKey := lockKeyPrefix + key

	acquired, err := l.client.SetNX(ctx, lockKey, token, expiration).Result()
	if err != nil {
		return nil, fmt.Errorf("acquire failed: %w", err)
	}
	if !acquired {
		return nil, ErrLockerAcquireFailed
	}

	// 使用独立的 context 释放锁，避免业务 ctx 取消/超时导致死锁
	release := func() error {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return l.Release(ctx, key, token)
	}

	return release, nil
}

func (l *redisLock) Release(ctx context.Context, key string, token string) error {
	lockKey := lockKeyPrefix + key

	result, err := l.client.Eval(ctx, releaseScript, []string{lockKey}, token).Int64()
	if err != nil {
		return fmt.Errorf("release failed: %w", err)
	}

	switch result {
	case 1:
		// 成功删除
		return nil
	case -1:
		// 锁已过期，视为释放成功（避免业务误报）
		return nil
	case 0:
		// token 不匹配，可能锁已被其他实例获取
		return ErrLockerReleaseFailed
	default:
		return fmt.Errorf("release failed: unexpected result %d", result)
	}
}

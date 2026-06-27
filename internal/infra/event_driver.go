package infra

import (
	"fmt"
	"clomery/config"
	"clomery/pkg/bus"

	"github.com/redis/go-redis/v9"
)

func NewEventDriver(cfg *config.Config) (bus.EventDriver, error) {
	rdb := redis.NewUniversalClient(&redis.UniversalOptions{
		Addrs:    []string{fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port)},
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	return bus.NewRedisDriver(rdb, []string{"request-id"}, 3, 32)
}

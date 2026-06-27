package infra

import (
	"github.com/google/wire"
)

// ProviderSet 基础设施提供者集合
var ProviderSet = wire.NewSet(
	NewPersistence,
	NewTransactionManager,
	NewSlugGenerator,
	NewStorage,     // 对象存储
	NewEventDriver, // 事件驱动
	NewLocker,      // 分布式锁
)

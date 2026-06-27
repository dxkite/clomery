//go:build wireinject
// +build wireinject

package app

import (
	"github.com/google/wire"

	"clomery/config"
	"clomery/internal"
	"clomery/pkg/database"
)

// ServerProviderSet 服务器提供者集合
var ServerProviderSet = wire.NewSet(
	// 日志
	database.NewLogger,
	// 配置
	config.ProviderSet,
	// 服务
	internal.ProviderSet,
	// App 实例
	NewFrontendApp,
	NewBackendApp,
)

// ScriptProviderSet 脚本提供者集合
var ScriptProviderSet = wire.NewSet(
	// 日志
	database.NewLogger,
	// 配置
	config.ProviderSet,
	// 服务
	internal.ProviderSet,
)

// InitializeServer 初始化服务器
func InitializeServer(cfg *config.Config) (*Server, error) {
	wire.Build(
		ServerProviderSet,
		NewServer,
	)
	return nil, nil
}

// InitializeAppScript 初始化应用脚本（用户创建等）
func InitializeAppScript(cfg *config.Config) (*AppScript, error) {
	wire.Build(
		ScriptProviderSet,
		NewAppScript,
	)
	return nil, nil
}

// InitializeMigrateApp 初始化数据库迁移脚本
func InitializeMigrateApp(cfg *config.Config) (*MigrateApp, error) {
	wire.Build(
		ScriptProviderSet,
		NewMigrateApp,
	)
	return nil, nil
}

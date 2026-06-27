package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"clomery/config"
	"clomery/internal/app"

	"github.com/spf13/cobra"
)

var createRootCmd = &cobra.Command{
	Use:   "create-root",
	Short: "创建 root 用户",
	Run: func(cmd *cobra.Command, args []string) {
		scriptApp := initAppScript(cmd)

		ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
		defer stop()

		if err := scriptApp.Run(ctx); err != nil {
			fmt.Printf("CreateRootUser 失败: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("✓ Root 用户创建成功")
	},
}

var autoMigrateCmd = &cobra.Command{
	Use:   "auto-migrate",
	Short: "自动迁移数据库表结构",
	Run: func(cmd *cobra.Command, args []string) {
		migrateApp := initMigrateApp(cmd)

		ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
		defer stop()

		if err := migrateApp.Run(ctx); err != nil {
			fmt.Printf("AutoMigrate 失败: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("✓ 数据库迁移成功")
	},
}

func init() {
	rootCmd.AddCommand(createRootCmd)
	rootCmd.AddCommand(autoMigrateCmd)
}

// initAppScript 初始化应用脚本（用户创建等）
func initAppScript(c *cobra.Command) *app.AppScript {
	cfg := loadConfig(c)
	initGlobalLogger(cfg)

	scriptApp, err := app.InitializeAppScript(cfg)
	if err != nil {
		fmt.Printf("初始化应用脚本失败: %v\n", err)
		os.Exit(1)
	}

	return scriptApp
}

// initMigrateApp 初始化数据库迁移脚本
func initMigrateApp(c *cobra.Command) *app.MigrateApp {
	cfg := loadConfig(c)
	initGlobalLogger(cfg)

	migrateApp, err := app.InitializeMigrateApp(cfg)
	if err != nil {
		fmt.Printf("初始化迁移脚本失败: %v\n", err)
		os.Exit(1)
	}

	return migrateApp
}

// loadConfig 加载配置
func loadConfig(c *cobra.Command) *config.Config {
	configPath := GetConfigPath(c)

	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		fmt.Printf("加载配置失败: %v\n", err)
		os.Exit(1)
	}

	return cfg
}

// initGlobalLogger 初始化全局日志
func initGlobalLogger(cfg *config.Config) {
	if err := app.InitializeGlobalLogger(cfg); err != nil {
		fmt.Printf("初始化全局日志失败: %v\n", err)
		os.Exit(1)
	}
}

package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"clomery/internal/app"

	"github.com/spf13/cobra"
)

var seedCmd = &cobra.Command{
	Use:   "seed",
	Short: "填充测试数据（25+ 文章、6 分类、15 标签）",
	Run: func(cmd *cobra.Command, args []string) {
		seedApp := initSeedApp(cmd)

		ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
		defer stop()

		if err := seedApp.Run(ctx); err != nil {
			fmt.Printf("seed 失败: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("✓ 测试数据填充成功")
	},
}

func init() {
	rootCmd.AddCommand(seedCmd)
}

func initSeedApp(c *cobra.Command) *app.SeedApp {
	cfg := loadConfig(c)
	initGlobalLogger(cfg)

	seedApp, err := app.InitializeSeedApp(cfg)
	if err != nil {
		fmt.Printf("初始化 seed 脚本失败: %v\n", err)
		os.Exit(1)
	}

	return seedApp
}

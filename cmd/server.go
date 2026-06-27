package cmd

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"clomery/config"
	"clomery/internal/app"

	"github.com/spf13/cobra"
)

var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "启动 HTTP 服务器",
	Long:  `启动 HTTP API 服务器`,
	Run:   runServer,
}

func init() {
	rootCmd.AddCommand(serverCmd)
}

func runServer(c *cobra.Command, args []string) {
	configPath := GetConfigPath(c)

	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		fmt.Printf("加载配置失败: %v\n", err)
		os.Exit(1)
	}

	if err := app.InitializeGlobalLogger(cfg); err != nil {
		fmt.Printf("初始化全局日志失败: %v\n", err)
		os.Exit(1)
	}

	srv, err := app.InitializeServer(cfg)
	if err != nil {
		fmt.Printf("初始化服务器失败: %v\n", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := srv.Run(ctx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		fmt.Printf("服务器运行失败: %v\n", err)
		os.Exit(1)
	}
}

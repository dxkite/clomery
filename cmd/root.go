package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "clomery",
	Short: "Go API 模板项目",
	Long:  `基于 Gin + GORM + Wire 的 Go 后端项目模板`,
}

// Execute 执行根命令
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	// 添加全局标志
	rootCmd.PersistentFlags().StringP("config", "c", "config/config.yaml", "配置文件路径")
}

// GetConfigPath 获取配置文件路径
func GetConfigPath(cmd *cobra.Command) string {
	configPath, err := cmd.Flags().GetString("config")
	if err != nil {
		fmt.Printf("获取配置路径失败: %v\n", err)
		os.Exit(1)
	}
	return configPath
}

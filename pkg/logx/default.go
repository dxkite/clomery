package logx

import (
	"context"
)

var Default Logger = NewLogger()

// Config 日志配置
type Config struct {
	Level      string // 日志级别：trace, debug, info, warn, error, fatal, panic
	Format     string // 日志格式：text, json
	OutputDir  string // 日志输出目录, 默认 ./runtime/logs
	EnableFile bool   // 是否输出到文件，默认 true
}

// InitGlobalLogger 初始化全局日志实例
func InitGlobalLogger(cfg *Config) error {
	logger, err := NewLoggerWithConfig(cfg)
	if err != nil {
		return err
	}
	Default = logger
	return nil
}

func GetLogger(ctx context.Context) Entry {
	return Default.WithContext(ctx)
}

var G = GetLogger

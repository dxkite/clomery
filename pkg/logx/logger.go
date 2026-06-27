package logx

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/sirupsen/logrus"
)

// NewLoggerWithConfig 创建日志实例
func NewLoggerWithConfig(cfg *Config) (Logger, error) {
	log := logrus.New()

	// 设置日志级别
	logLevel, err := logrus.ParseLevel(cfg.Level)
	if err != nil {
		logLevel = logrus.InfoLevel
	}
	log.SetLevel(logLevel)

	// 设置日志格式
	if cfg.Format == "json" {
		log.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: time.RFC3339Nano,
		})
	} else {
		log.SetFormatter(&logrus.TextFormatter{
			TimestampFormat: time.RFC3339Nano,
			FullTimestamp:   true,
		})
	}

	// 文件输出
	if cfg.EnableFile {
		logPath := defaultLogFilePath(cfg.OutputDir, cfg.Format)
		fw, err := NewFileWriter(logPath)
		if err != nil {
			return nil, fmt.Errorf("logx: init file writer: %w", err)
		}
		log.SetOutput(io.MultiWriter(os.Stdout, fw))
	}

	l := wrapLogger(log)
	return l, nil
}

// defaultLogFilePath 返回默认日志文件路径：<dir>/latest.{ext}
// dir 为空时使用 ./runtime/logs
func defaultLogFilePath(dir, format string) string {
	ext := "log"
	if format == "json" {
		ext = "jsonl"
	}
	if dir == "" {
		dir = filepath.Join(".", "runtime", "logs")
	}
	return filepath.Join(dir, fmt.Sprintf("latest.%s", ext))
}


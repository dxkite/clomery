package logx

import (
	"github.com/sirupsen/logrus"
)

// Level 日志级别类型
type Level uint32

const (
	// TraceLevel trace级别
	TraceLevel Level = Level(logrus.TraceLevel)
	// DebugLevel debug级别
	DebugLevel Level = Level(logrus.DebugLevel)
	// InfoLevel info级别
	InfoLevel Level = Level(logrus.InfoLevel)
	// WarnLevel warn级别
	WarnLevel Level = Level(logrus.WarnLevel)
	// ErrorLevel error级别
	ErrorLevel Level = Level(logrus.ErrorLevel)
	// FatalLevel fatal级别
	FatalLevel Level = Level(logrus.FatalLevel)
	// PanicLevel panic级别
	PanicLevel Level = Level(logrus.PanicLevel)
)

// NewLogger 创建默认日志实例
func NewLogger() Logger {
	return NewWithLogger(logrus.New())
}

// NewWithLogger 从 logrus.Logger 创建日志实例（内部使用）
func NewWithLogger(logger *logrus.Logger) Logger {
	return wrapLogger(logger)
}

package database

import (
	"context"
	"time"

	"clomery/pkg/logx"

	glogger "gorm.io/gorm/logger"
)

// NewGormLogger 将 logx.Logger 适配为 gorm.Logger.Interface
func NewGormLogger(log logx.Logger) glogger.Interface {
	return &gormLogger{log: log}
}

// NewLogger 使用全局日志创建 GORM 日志适配器
func NewLogger() glogger.Interface {
	return NewGormLogger(logx.Default)
}

type gormLogger struct {
	log logx.Logger
}

func (l *gormLogger) LogMode(level glogger.LogLevel) glogger.Interface {
	return l
}

func (l *gormLogger) Info(ctx context.Context, msg string, data ...interface{}) {
	l.log.WithContext(ctx).Infof(msg, data...)
}

func (l *gormLogger) Warn(ctx context.Context, msg string, data ...interface{}) {
	l.log.WithContext(ctx).Warnf(msg, data...)
}

func (l *gormLogger) Error(ctx context.Context, msg string, data ...interface{}) {
	l.log.WithContext(ctx).Errorf(msg, data...)
}

func (l *gormLogger) Trace(ctx context.Context, begin time.Time, fc func() (sql string, rowsAffected int64), err error) {
	sql, rowsAffected := fc()
	logger := l.log.WithContext(ctx).WithField("sql", sql).WithField("rowsAffected", rowsAffected)

	if err != nil {
		logger.WithError(err).Error("QueryError")
	} else {
		logger.Info("Query")
	}
}

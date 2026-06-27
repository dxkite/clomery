package logx

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/sirupsen/logrus"
)

// OutputFormat 日志输出格式
type OutputFormat string

const (
	// TextFormat 文本格式
	TextFormat OutputFormat = "text"
	// JSONFormat JSON格式
	JSONFormat OutputFormat = "json"
)

type Entry interface {
	Trace(args ...interface{})
	Debug(args ...interface{})
	Print(args ...interface{})
	Info(args ...interface{})
	Warn(args ...interface{})
	Warning(args ...interface{})
	Error(args ...interface{})
	Fatal(args ...interface{})
	Panic(args ...interface{})

	Tracef(format string, args ...interface{})
	Debugf(format string, args ...interface{})
	Infof(format string, args ...interface{})
	Printf(format string, args ...interface{})
	Warnf(format string, args ...interface{})
	Warningf(format string, args ...interface{})
	Errorf(format string, args ...interface{})
	Fatalf(format string, args ...interface{})
	Panicf(format string, args ...interface{})

	WithField(key string, value interface{}) Entry
	WithFields(fields map[string]any) Entry
	WithError(err error) Entry
	WithContext(ctx context.Context) Entry
}

type Logger interface {
	Entry
	SetLevel(level Level)
	GetLevel() Level
	SetFormat(format OutputFormat) error
	SetOutput(output io.Writer)
	GetOutput() io.Writer
}

type logger struct {
	*logrus.Logger
}

func (e *logger) WithField(key string, value interface{}) Entry {
	return wrapEntry(e.Logger.WithField(key, value))
}

func (e *logger) WithFields(fields map[string]any) Entry {
	return wrapEntry(e.Logger.WithFields(fields))
}

func (e *logger) WithError(err error) Entry {
	return wrapEntry(e.Logger.WithError(err))
}

func (e *logger) WithContext(ctx context.Context) Entry {
	return wrapEntry(e.Logger.WithContext(ctx))
}

func (e *logger) SetLevel(level Level) {
	e.Logger.SetLevel(logrus.Level(level))
}

func (e *logger) GetLevel() Level {
	return Level(e.Logger.GetLevel())
}

func (e *logger) SetOutput(output io.Writer) {
	e.Logger.SetOutput(output)
}

func (e *logger) GetOutput() io.Writer {
	return e.Logger.Out
}

func (e *logger) SetFormat(format OutputFormat) error {
	switch format {
	case TextFormat:
		e.Logger.SetFormatter(&logrus.TextFormatter{
			TimestampFormat: time.RFC3339Nano,
			FullTimestamp:   true,
		})
		return nil
	case JSONFormat:
		e.Logger.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: time.RFC3339Nano,
		})
		return nil
	default:
		return fmt.Errorf("unknown log format: %s", format)
	}
}

func wrapLogger(e *logrus.Logger) Logger {
	// 由于 *logger 没有实现 Logger 接口的 GetFormat 方法，需补充实现
	return &logger{Logger: e}
}

type entry struct {
	*logrus.Entry
}

func (e *entry) WithField(key string, value interface{}) Entry {
	return wrapEntry(e.Entry.WithField(key, value))
}

func (e *entry) WithFields(fields map[string]any) Entry {
	return wrapEntry(e.Entry.WithFields(fields))
}

func (e *entry) WithError(err error) Entry {
	return wrapEntry(e.Entry.WithError(err))
}

func (e *entry) WithContext(ctx context.Context) Entry {
	return wrapEntry(e.Entry.WithContext(ctx))
}

func (e *entry) WithAction(action *ActionEntry) Entry {
	return wrapEntry(e.Entry.WithField("action", action))
}

func wrapEntry(e *logrus.Entry) Entry {
	return &entry{Entry: e}
}

type ActionEntry struct {
	Source   string        `json:"source,omitempty"`
	Action   string        `json:"action,omitempty"`
	Status   string        `json:"status,omitempty"`
	Duration time.Duration `json:"duration,omitempty"`
}

package logger

import (
	"context"
	"sync/atomic"
)

var defaultLogger atomic.Pointer[Logger]

func getDefault() *Logger {
	l := defaultLogger.Load()
	if l != nil {
		return l
	}

	nl := New(Config{})
	if defaultLogger.CompareAndSwap(nil, nl) {
		return nl
	}
	return defaultLogger.Load()
}

func Init(cfg Config) {
	SetDefault(New(cfg))
}

func SetDefault(l *Logger) {
	if l == nil || l.c == nil {
		l = New(Config{})
	}
	defaultLogger.Store(l)
}

func Close(ctx context.Context) error {
	l := defaultLogger.Load()
	if l == nil {
		return nil
	}
	return l.Close(ctx)
}

func WithField(key string, val any) *Logger    { return getDefault().WithField(key, val) }
func WithFields(fields map[string]any) *Logger { return getDefault().WithFields(fields) }

func SetLevel(level Level) { getDefault().SetLevel(level) }
func GetLevel() Level      { return getDefault().GetLevel() }

func StartSpan(ctx context.Context, name string, fields ...SpanField) (context.Context, *Span) {
	return getDefault().StartSpan(ctx, name, fields...)
}

func Trace(msg string) { getDefault().Trace(msg) }
func Debug(msg string) { getDefault().Debug(msg) }
func Info(msg string)  { getDefault().Info(msg) }
func Warn(msg string)  { getDefault().Warn(msg) }
func Error(msg string) { getDefault().Error(msg) }
func Fatal(msg string) { getDefault().Fatal(msg) }

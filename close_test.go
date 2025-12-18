package logger

import (
	"context"
	"testing"
	"time"
)

func TestLoggerClose_NilSafe(t *testing.T) {
	var l *Logger
	if err := l.Close(context.Background()); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
}

func TestClose_Default_NoInit(t *testing.T) {
	prev := defaultLogger.Load()
	defaultLogger.Store(nil)
	defer defaultLogger.Store(prev)

	if err := Close(context.Background()); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if got := defaultLogger.Load(); got != nil {
		t.Fatalf("expected default logger to remain nil")
	}
}

func TestClose_Default_Idempotent_AndRespectsCancel(t *testing.T) {
	prev := defaultLogger.Load()
	defer defaultLogger.Store(prev)

	SetDefault(New(Config{}))

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	done := make(chan struct{})
	go func() {
		_ = Close(ctx)
		_ = Close(ctx)
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(1 * time.Second):
		t.Fatalf("Close blocked")
	}
}

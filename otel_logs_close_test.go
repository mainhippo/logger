package logger

import (
	"bytes"
	"context"
	"net"
	"testing"
	"time"

	logglobal "go.opentelemetry.io/otel/log/global"
	lognoop "go.opentelemetry.io/otel/log/noop"
)

func TestLoggerClose_OTelLogs_WithShortDeadline_DoesNotHang(t *testing.T) {
	oldInitTimeout := otelLogsInitTimeout
	oldHTTPClientTimeout := otelLogsHTTPClientTimeout
	oldBatchTimeout := otelLogsBatchTimeout
	oldBatchExportTimeout := otelLogsBatchExportTimeout
	t.Cleanup(func() {
		otelLogsInitTimeout = oldInitTimeout
		otelLogsHTTPClientTimeout = oldHTTPClientTimeout
		otelLogsBatchTimeout = oldBatchTimeout
		otelLogsBatchExportTimeout = oldBatchExportTimeout
		otelLogsInitState.Store(0)
		otelLogsRefCount.Store(0)
		otelLogsShutdownState.Store(0)
		otelLoggerProvider.Store(nil)
		logglobal.SetLoggerProvider(lognoop.NewLoggerProvider())
	})

	otelLogsInitTimeout = 50 * time.Millisecond
	otelLogsHTTPClientTimeout = 50 * time.Millisecond
	otelLogsBatchTimeout = 50 * time.Millisecond
	otelLogsBatchExportTimeout = 50 * time.Millisecond
	otelLogsInitState.Store(0)
	otelLogsRefCount.Store(0)
	otelLogsShutdownState.Store(0)
	otelLoggerProvider.Store(nil)
	logglobal.SetLoggerProvider(lognoop.NewLoggerProvider())

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { _ = ln.Close() })

	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			_ = c
			time.Sleep(5 * time.Second)
			_ = c.Close()
		}
	}()

	cfg := Config{OTel: OTelConfig{Enabled: true, ExportLogs: true, Endpoint: "http://" + ln.Addr().String(), ServiceName: "svc"}}
	l := New(cfg)
	if l == nil {
		t.Fatalf("expected logger")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	done := make(chan struct{})
	go func() {
		_ = l.Close(ctx)
		close(done)
	}()

	select {
	case <-done:
		// ok
	case <-time.After(250 * time.Millisecond):
		t.Fatalf("Close hung")
	}
}

func TestLoggerClose_StdoutOnly_ReturnsNil(t *testing.T) {
	oldInitTimeout := otelLogsInitTimeout
	oldHTTPClientTimeout := otelLogsHTTPClientTimeout
	oldBatchTimeout := otelLogsBatchTimeout
	oldBatchExportTimeout := otelLogsBatchExportTimeout
	t.Cleanup(func() {
		otelLogsInitTimeout = oldInitTimeout
		otelLogsHTTPClientTimeout = oldHTTPClientTimeout
		otelLogsBatchTimeout = oldBatchTimeout
		otelLogsBatchExportTimeout = oldBatchExportTimeout
		otelLogsInitState.Store(0)
		otelLogsRefCount.Store(0)
		otelLogsShutdownState.Store(0)
		otelLoggerProvider.Store(nil)
		logglobal.SetLoggerProvider(lognoop.NewLoggerProvider())
	})

	otelLogsInitState.Store(0)
	otelLogsRefCount.Store(0)
	otelLogsShutdownState.Store(0)
	otelLoggerProvider.Store(nil)
	logglobal.SetLoggerProvider(lognoop.NewLoggerProvider())

	var buf bytes.Buffer
	l := New(Config{Writer: &buf})
	if l == nil {
		t.Fatalf("expected logger")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	if err := l.Close(ctx); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
}

func TestLoggerClose_OTelLogs_Refcount_ShutdownOnLast(t *testing.T) {
	oldInitTimeout := otelLogsInitTimeout
	oldHTTPClientTimeout := otelLogsHTTPClientTimeout
	oldBatchTimeout := otelLogsBatchTimeout
	oldBatchExportTimeout := otelLogsBatchExportTimeout
	t.Cleanup(func() {
		otelLogsInitTimeout = oldInitTimeout
		otelLogsHTTPClientTimeout = oldHTTPClientTimeout
		otelLogsBatchTimeout = oldBatchTimeout
		otelLogsBatchExportTimeout = oldBatchExportTimeout
		otelLogsInitState.Store(0)
		otelLogsRefCount.Store(0)
		otelLogsShutdownState.Store(0)
		otelLoggerProvider.Store(nil)
		logglobal.SetLoggerProvider(lognoop.NewLoggerProvider())
	})

	otelLogsInitTimeout = 200 * time.Millisecond
	otelLogsHTTPClientTimeout = 200 * time.Millisecond
	otelLogsBatchTimeout = 200 * time.Millisecond
	otelLogsBatchExportTimeout = 200 * time.Millisecond
	otelLogsInitState.Store(0)
	otelLogsRefCount.Store(0)
	otelLogsShutdownState.Store(0)
	otelLoggerProvider.Store(nil)
	logglobal.SetLoggerProvider(lognoop.NewLoggerProvider())

	cfg := Config{OTel: OTelConfig{Enabled: true, ExportLogs: true, Endpoint: "http://localhost:4318", ServiceName: "svc"}}
	l1 := New(cfg)
	l2 := New(cfg)
	if l1 == nil || l2 == nil {
		t.Fatalf("expected loggers")
	}
	if got := otelLogsRefCount.Load(); got != 2 {
		t.Fatalf("expected otelLogsRefCount=2, got %d", got)
	}
	if got := otelLogsInitState.Load(); got != 2 {
		t.Fatalf("expected otelLogsInitState=2, got %d", got)
	}
	if lp := otelLoggerProvider.Load(); lp == nil {
		t.Fatalf("expected logger provider")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	_ = l1.Close(ctx)
	if got := otelLogsRefCount.Load(); got != 1 {
		t.Fatalf("expected otelLogsRefCount=1 after first Close, got %d", got)
	}
	if got := otelLogsInitState.Load(); got != 2 {
		t.Fatalf("expected otelLogsInitState=2 after first Close, got %d", got)
	}
	if lp := otelLoggerProvider.Load(); lp == nil {
		t.Fatalf("expected logger provider after first Close")
	}

	_ = l2.Close(ctx)
	if got := otelLogsRefCount.Load(); got != 0 {
		t.Fatalf("expected otelLogsRefCount=0 after last Close, got %d", got)
	}
	if got := otelLogsInitState.Load(); got != 0 {
		t.Fatalf("expected otelLogsInitState=0 after last Close, got %d", got)
	}
	if lp := otelLoggerProvider.Load(); lp != nil {
		t.Fatalf("expected logger provider to be cleared")
	}
}

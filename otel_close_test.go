package logger

import (
	"context"
	"net"
	"testing"
	"time"
)

func TestLoggerClose_OTel_WithShortDeadline_DoesNotHang(t *testing.T) {
	oldInitTimeout := otelInitTimeout
	oldHTTPClientTimeout := otelHTTPClientTimeout
	oldBatchTimeout := otelBatchTimeout
	oldBatchExportTimeout := otelBatchExportTimeout
	t.Cleanup(func() {
		otelInitTimeout = oldInitTimeout
		otelHTTPClientTimeout = oldHTTPClientTimeout
		otelBatchTimeout = oldBatchTimeout
		otelBatchExportTimeout = oldBatchExportTimeout
		otelInitState.Store(0)
		otelRefCount.Store(0)
		otelShutdownState.Store(0)
		otelTracerProvider.Store(nil)
	})

	otelInitTimeout = 50 * time.Millisecond
	otelHTTPClientTimeout = 50 * time.Millisecond
	otelBatchTimeout = 50 * time.Millisecond
	otelBatchExportTimeout = 50 * time.Millisecond
	otelInitState.Store(0)
	otelRefCount.Store(0)
	otelShutdownState.Store(0)
	otelTracerProvider.Store(nil)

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

	cfg := Config{OTel: OTelConfig{Enabled: true, ExportTraces: true, Endpoint: "http://" + ln.Addr().String(), ServiceName: "svc"}}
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

func TestLoggerClose_OTel_Disabled_NoOp(t *testing.T) {
	otelInitState.Store(0)
	otelRefCount.Store(0)
	otelShutdownState.Store(0)
	otelTracerProvider.Store(nil)

	l := New(Config{OTel: OTelConfig{Enabled: false}})
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	if err := l.Close(ctx); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
}

package logger

import (
	"context"
	"net"
	"testing"
	"time"
)

func TestNeverPanic_OTelInitAndExportErrors_DoNotHangAndStdoutStillWorks(t *testing.T) {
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
			time.Sleep(5 * time.Second)
			_ = c.Close()
		}
	}()

	w := &captureWriter{}
	cfg := Config{
		Writer: w,
		Format: FormatJSON,
		OTel: OTelConfig{
			Enabled:      true,
			ExportTraces: true,
			Endpoint:     "http://" + ln.Addr().String(),
			ServiceName:  "svc",
		},
	}

	var l *Logger
	done := make(chan struct{})
	go func() {
		l = New(cfg)
		close(done)
	}()

	select {
	case <-done:
		// ok
	case <-time.After(250 * time.Millisecond):
		t.Fatalf("New(cfg) hung")
	}
	if l == nil {
		t.Fatalf("expected logger")
	}

	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("StartSpan/InfoCtx panicked: %v", r)
			}
		}()
		ctx, span := l.StartSpan(context.Background(), "op")
		l.InfoCtx(ctx, "hello")
		span.End()
	}()

	lines := w.Lines()
	if len(lines) != 1 {
		t.Fatalf("expected 1 line, got %d", len(lines))
	}

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	closeDone := make(chan struct{})
	go func() {
		_ = l.Close(ctx)
		close(closeDone)
	}()

	select {
	case <-closeDone:
		// ok
	case <-time.After(250 * time.Millisecond):
		t.Fatalf("Close hung")
	}
}

package logger

import (
	"context"
	"testing"
	"time"
)

func TestOTelInit_RetryAfterFailure_AndReinitAfterClose(t *testing.T) {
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

	lFail := New(Config{OTel: OTelConfig{Enabled: true, ExportTraces: true, Endpoint: "http:///bad", ServiceName: "svc"}})
	if lFail == nil || lFail.c == nil {
		t.Fatalf("expected logger")
	}
	if lFail.c.otelAcquired {
		t.Fatalf("expected otelAcquired=false on init failure")
	}
	if got := otelInitState.Load(); got != 0 {
		t.Fatalf("expected otelInitState=0 after failure, got %d", got)
	}
	if got := otelRefCount.Load(); got != 0 {
		t.Fatalf("expected otelRefCount=0 after failure, got %d", got)
	}

	l1 := New(Config{OTel: OTelConfig{Enabled: true, ExportTraces: true, Endpoint: "http://localhost:4318", ServiceName: "svc"}})
	if l1 == nil || l1.c == nil {
		t.Fatalf("expected logger")
	}
	if !l1.c.otelAcquired {
		t.Fatalf("expected otelAcquired=true")
	}
	if got := otelInitState.Load(); got != 2 {
		t.Fatalf("expected otelInitState=2 after success, got %d", got)
	}
	if tp := otelTracerProvider.Load(); tp == nil {
		t.Fatalf("expected tracer provider")
	}
	if got := otelRefCount.Load(); got != 1 {
		t.Fatalf("expected otelRefCount=1 after first acquire, got %d", got)
	}

	l1b := l1.WithField("k", "v")
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if err := l1.Close(ctx); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := l1b.Close(ctx); err != nil {
		t.Fatalf("Close (clone): %v", err)
	}
	if got := otelRefCount.Load(); got != 0 {
		t.Fatalf("expected otelRefCount=0 after close, got %d", got)
	}
	if got := otelInitState.Load(); got != 0 {
		t.Fatalf("expected otelInitState=0 after close, got %d", got)
	}
	if tp := otelTracerProvider.Load(); tp != nil {
		t.Fatalf("expected tracer provider to be cleared")
	}

	l2 := New(Config{OTel: OTelConfig{Enabled: true, ExportTraces: true, Endpoint: "http://localhost:4318", ServiceName: "svc"}})
	if l2 == nil || l2.c == nil {
		t.Fatalf("expected logger")
	}
	if !l2.c.otelAcquired {
		t.Fatalf("expected otelAcquired=true after re-init")
	}
	if got := otelInitState.Load(); got != 2 {
		t.Fatalf("expected otelInitState=2 after re-init, got %d", got)
	}
}

func TestOTelInit_MultipleLoggers_CloseLastShutsDown(t *testing.T) {
	oldInitTimeout := otelInitTimeout
	oldHTTPClientTimeout := otelHTTPClientTimeout
	t.Cleanup(func() {
		otelInitTimeout = oldInitTimeout
		otelHTTPClientTimeout = oldHTTPClientTimeout
		otelInitState.Store(0)
		otelRefCount.Store(0)
		otelShutdownState.Store(0)
		otelTracerProvider.Store(nil)
	})

	otelInitTimeout = 50 * time.Millisecond
	otelHTTPClientTimeout = 50 * time.Millisecond
	otelInitState.Store(0)
	otelRefCount.Store(0)
	otelShutdownState.Store(0)
	otelTracerProvider.Store(nil)

	l1 := New(Config{OTel: OTelConfig{Enabled: true, ExportTraces: true, Endpoint: "http://localhost:4318", ServiceName: "svc"}})
	l2 := New(Config{OTel: OTelConfig{Enabled: true, ExportTraces: true, Endpoint: "http://localhost:4318", ServiceName: "svc"}})
	if l1 == nil || l2 == nil {
		t.Fatalf("expected loggers")
	}
	if got := otelRefCount.Load(); got != 2 {
		t.Fatalf("expected otelRefCount=2, got %d", got)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	if err := l1.Close(ctx); err != nil {
		t.Fatalf("Close l1: %v", err)
	}
	if got := otelRefCount.Load(); got != 1 {
		t.Fatalf("expected otelRefCount=1 after closing one, got %d", got)
	}
	if got := otelInitState.Load(); got != 2 {
		t.Fatalf("expected otelInitState=2 while still referenced, got %d", got)
	}
	if tp := otelTracerProvider.Load(); tp == nil {
		t.Fatalf("expected tracer provider while still referenced")
	}

	if err := l2.Close(ctx); err != nil {
		t.Fatalf("Close l2: %v", err)
	}
	if got := otelRefCount.Load(); got != 0 {
		t.Fatalf("expected otelRefCount=0 after closing last, got %d", got)
	}
	if got := otelInitState.Load(); got != 0 {
		t.Fatalf("expected otelInitState=0 after shutdown, got %d", got)
	}
	if tp := otelTracerProvider.Load(); tp != nil {
		t.Fatalf("expected tracer provider to be cleared")
	}
}

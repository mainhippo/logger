package logger

import (
	"context"
	"testing"
	"time"

	logglobal "go.opentelemetry.io/otel/log/global"
	lognoop "go.opentelemetry.io/otel/log/noop"
)

func TestOTelLogsInit_RetryAfterFailure_AndReinitAfterClose(t *testing.T) {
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

	lFail := New(Config{OTel: OTelConfig{Enabled: true, ExportLogs: true, Endpoint: "http:///bad", ServiceName: "svc"}})
	if lFail == nil || lFail.c == nil {
		t.Fatalf("expected logger")
	}
	if lFail.c.otelLogsAcquired {
		t.Fatalf("expected otelLogsAcquired=false on init failure")
	}
	if got := otelLogsInitState.Load(); got != 0 {
		t.Fatalf("expected otelLogsInitState=0 after failure, got %d", got)
	}
	if got := otelLogsRefCount.Load(); got != 0 {
		t.Fatalf("expected otelLogsRefCount=0 after failure, got %d", got)
	}

	l1 := New(Config{OTel: OTelConfig{Enabled: true, ExportLogs: true, Endpoint: "http://localhost:4318", ServiceName: "svc"}})
	if l1 == nil || l1.c == nil {
		t.Fatalf("expected logger")
	}
	if !l1.c.otelLogsAcquired {
		t.Fatalf("expected otelLogsAcquired=true")
	}
	if got := otelLogsInitState.Load(); got != 2 {
		t.Fatalf("expected otelLogsInitState=2 after success, got %d", got)
	}
	if lp := otelLoggerProvider.Load(); lp == nil {
		t.Fatalf("expected logger provider")
	}
	if got := otelLogsRefCount.Load(); got != 1 {
		t.Fatalf("expected otelLogsRefCount=1 after first acquire, got %d", got)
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
	if got := otelLogsRefCount.Load(); got != 0 {
		t.Fatalf("expected otelLogsRefCount=0 after close, got %d", got)
	}
	if got := otelLogsInitState.Load(); got != 0 {
		t.Fatalf("expected otelLogsInitState=0 after close, got %d", got)
	}
	if lp := otelLoggerProvider.Load(); lp != nil {
		t.Fatalf("expected logger provider to be cleared")
	}

	l2 := New(Config{OTel: OTelConfig{Enabled: true, ExportLogs: true, Endpoint: "http://localhost:4318", ServiceName: "svc"}})
	if l2 == nil || l2.c == nil {
		t.Fatalf("expected logger")
	}
	if !l2.c.otelLogsAcquired {
		t.Fatalf("expected otelLogsAcquired=true after re-init")
	}
	if got := otelLogsInitState.Load(); got != 2 {
		t.Fatalf("expected otelLogsInitState=2 after re-init, got %d", got)
	}
}

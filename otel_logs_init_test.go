package logger

import (
	"context"
	"net"
	"testing"
	"time"

	logglobal "go.opentelemetry.io/otel/log/global"
	lognoop "go.opentelemetry.io/otel/log/noop"
	sdklog "go.opentelemetry.io/otel/sdk/log"
)

func TestOTelLogsInit_UnreachableEndpoint_DoesNotHang(t *testing.T) {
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

	otelCfg := OTelConfig{Enabled: true, ExportLogs: true, Endpoint: "http://" + ln.Addr().String(), ServiceName: "svc"}

	done := make(chan struct{})
	var lp *sdklog.LoggerProvider
	go func() {
		lp, err = newOTelLoggerProvider(otelCfg)
		close(done)
	}()

	select {
	case <-done:
		// ok
	case <-time.After(250 * time.Millisecond):
		t.Fatalf("newOTelLoggerProvider hung")
	}

	if err != nil {
		// Safe degrade requirement: failure is ok, but must not hang.
		return
	}
	if lp == nil {
		return
	}

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()
		_ = lp.Shutdown(ctx)
	})

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	ch := make(chan error, 1)
	go func() { ch <- lp.ForceFlush(ctx) }()

	select {
	case <-ch:
		// ok
	case <-time.After(250 * time.Millisecond):
		t.Fatalf("ForceFlush hung")
	}
}

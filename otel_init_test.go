package logger

import (
	"context"
	"net"
	"testing"
	"time"

	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

func TestOTelInit_UnreachableEndpoint_DoesNotHang(t *testing.T) {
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

	otelCfg := OTelConfig{Enabled: true, ExportTraces: true, Endpoint: "http://" + ln.Addr().String(), ServiceName: "svc"}

	done := make(chan struct{})
	var tp *sdktrace.TracerProvider
	go func() {
		tp, err = newOTelTracerProvider(otelCfg)
		close(done)
	}()

	select {
	case <-done:
		// ok
	case <-time.After(250 * time.Millisecond):
		t.Fatalf("newOTelTracerProvider hung")
	}

	if err != nil {
		// Safe degrade requirement: failure is ok, but must not hang.
		return
	}
	if tp == nil {
		return
	}

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()
		_ = tp.Shutdown(ctx)
	})

	tr := tp.Tracer("test")
	ctx0 := context.Background()
	ctx1, span := tr.Start(ctx0, "op")
	_ = ctx1
	span.End()

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	ch := make(chan error, 1)
	go func() { ch <- tp.ForceFlush(ctx) }()

	select {
	case <-ch:
		// ok
	case <-time.After(250 * time.Millisecond):
		t.Fatalf("ForceFlush hung")
	}
}

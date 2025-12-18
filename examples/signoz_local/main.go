package main

import (
	"context"
	"time"

	"github.com/mainhippo/logger"
)

func main() {
	cfg := logger.Config{
		Level:    logger.LevelInfo,
		Format:   logger.FormatText,
		Producer: "examples/signoz_local",
		OTel: logger.OTelConfig{
			Enabled:      true,
			ExportTraces: true,
			ExportLogs:   true,
			Endpoint:     "http://localhost:4318",
			ServiceName:  "go-logger-examples",
			HostName:     "localhost",
		},
	}

	l := logger.New(cfg)
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		defer cancel()
		_ = l.Close(ctx)
	}()

	ctx := context.Background()
	ctx, span := l.StartSpan(ctx, "examples.signoz_local")
	defer span.End()

	l.InfoCtx(ctx, "hello from example")
	l.InfoCtx(ctx, "otel logs export is enabled (experimental)")

	ctx2, child := l.StartSpan(ctx, "nested")
	l.InfoCtx(ctx2, "nested span log")
	l.InfoCtx(ctx2, "nested span log (2)")
	child.End()

	time.Sleep(100 * time.Millisecond)
	l.InfoCtx(ctx, "done")
}

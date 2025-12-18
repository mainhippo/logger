package main

import (
	"context"
	"time"

	"github.com/mainhippo/logger"
)

func main() {
	cfg := logger.Config{
		Level:    logger.LevelInfo,
		Format:   logger.FormatJSON,
		Producer: "examples/spans_json",
		OTel: logger.OTelConfig{
			Enabled:      true,
			ExportTraces: true,
			Endpoint:     "http://localhost:4318",
			ServiceName:  "go-logger-examples",
			HostName:     "localhost",
		},
	}

	l := logger.New(cfg).WithFields(map[string]any{
		"app": "demo",
		"env": "local",
	})
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
		defer cancel()
		_ = l.Close(ctx)
	}()

	ctx, span := l.StartSpan(context.Background(), "job.run",
		logger.SpanField{Key: "job", Value: "reindex"},
		logger.SpanField{Key: "attempt", Value: 1},
	)
	defer span.End()

	l.InfoCtx(ctx, "job started")

	ctx2, child := l.StartSpan(ctx, "job.step", logger.SpanField{Key: "step", Value: "fetch"})
	l.InfoCtx(ctx2, "fetching data")
	child.End()

	l.InfoCtx(ctx, "job finished")
}

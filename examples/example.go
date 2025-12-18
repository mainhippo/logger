package main

import (
	"context"
	"time"

	"github.com/mainhippo/logger"
)

func main() {
	loc := time.FixedZone("UTC+03", 3*60*60)

	l := logger.New(logger.Config{
		Level:        logger.LevelDebug,
		Format:       logger.FormatJSON,
		TimeLocation: loc,
		Producer:     "go-logger-example",
		OTel: logger.OTelConfig{
			Enabled:      true,
			ExportTraces: true,
			Endpoint:     "http://localhost:4318",
			ServiceName:  "go-logger-example",
			HostName:     "localhost",
		},
	}).WithFields(map[string]any{
		"app": "demo",
		"env": "local",
	})
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
		defer cancel()
		_ = l.Close(ctx)
	}()

	ctx, span := l.StartSpan(context.Background(), "service.start")
	defer span.End()

	l.InfoCtx(ctx, "service started")

	reqLog := l.WithFields(map[string]any{
		"request_id": "req-123",
		"user_id":    42,
	})

	ctx2, span2 := l.StartSpan(ctx, "request")
	defer span2.End()
	reqLog.DebugCtx(ctx2, "handling request")

	logger.Init(logger.Config{
		Level:        logger.LevelInfo,
		Format:       logger.FormatText,
		TimeLocation: loc,
		Producer:     "go-logger-example",
	})
	logger.WithField("component", "global").Warn("using global default logger")
}

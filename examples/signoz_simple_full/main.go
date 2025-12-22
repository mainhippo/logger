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
		Producer: "examples/signoz_simple_full",
		OTel: logger.OTelConfig{
			Enabled:           true,
			ExportTraces:      true,
			ExportLogs:        true,
			Endpoint:          "http://localhost:4318",
			ServiceName:       "go-logger-examples",
			HostName:          "localhost",
			TracesProcessor:   logger.OTelTracesProcessorSimple,
			LogsProcessor:     logger.OTelLogsProcessorSimple,
			FatalFlushTimeout: 2 * time.Second,
		},
	}

	l := logger.New(cfg)
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = l.Close(ctx)
	}()

	ctx := context.Background()
	ctx, span := l.StartSpan(ctx, "simple-full")
	l.InfoCtx(ctx, "hello from simple traces")
	span.End()

	l.Info("hello from simple logs")
}

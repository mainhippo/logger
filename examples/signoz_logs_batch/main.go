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
		Producer: "examples/signoz_logs_batch",
		OTel: logger.OTelConfig{
			Enabled:                true,
			ExportLogs:             true,
			Endpoint:               "http://localhost:4318",
			ServiceName:            "go-logger-examples",
			HostName:               "localhost",
			LogsProcessor:          logger.OTelLogsProcessorBatch,
			LogsBatchTimeout:       1 * time.Second,
			LogsBatchExportTimeout: 3 * time.Second,
		},
	}

	l := logger.New(cfg)
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = l.Close(ctx)
	}()

	l.Info("hello from batch logs processor")
	l.Info("logs are exported on the batch interval")
	time.Sleep(1200 * time.Millisecond)
	l.Fatal("done fatal")
}

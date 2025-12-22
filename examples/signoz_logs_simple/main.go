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
		Producer: "examples/signoz_logs_simple",
		OTel: logger.OTelConfig{
			Enabled:       true,
			ExportLogs:    true,
			Endpoint:      "http://localhost:4318",
			ServiceName:   "go-logger-examples",
			HostName:      "localhost",
			LogsProcessor: logger.OTelLogsProcessorSimple,
		},
	}

	l := logger.New(cfg)
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = l.Close(ctx)
	}()

	l.Info("hello from simple logs processor")
	l.Info("this log is exported immediately after stdout")
	time.Sleep(100 * time.Millisecond)
	l.Fatal("fataldone")
}

package main

import (
	"time"

	"github.com/mainhippo/logger"
)

func main() {
	cfg := logger.Config{
		Level:    logger.LevelInfo,
		Format:   logger.FormatText,
		Producer: "examples/signoz_logs_fatal_flush",
		OTel: logger.OTelConfig{
			Enabled:           true,
			ExportLogs:        true,
			Endpoint:          "http://localhost:4318",
			ServiceName:       "go-logger-examples",
			HostName:          "localhost",
			LogsProcessor:     logger.OTelLogsProcessorBatch,
			LogsBatchTimeout:  10 * time.Second,
			FatalFlushTimeout: 2 * time.Second,
		},
	}

	l := logger.New(cfg)
	l.Info("about to exit with Fatal; batch flush is forced before os.Exit")
	l.Fatal("fatal with best-effort flush")
}

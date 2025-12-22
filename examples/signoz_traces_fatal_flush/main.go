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
		Producer: "examples/signoz_traces_fatal_flush",
		OTel: logger.OTelConfig{
			Enabled:                  true,
			ExportTraces:             true,
			Endpoint:                 "http://localhost:4318",
			ServiceName:              "go-logger-examples",
			HostName:                 "localhost",
			TracesProcessor:          logger.OTelTracesProcessorBatch,
			TracesBatchTimeout:       10 * time.Second,
			TracesBatchExportTimeout: 3 * time.Second,
			FatalFlushTimeout:        2 * time.Second,
		},
	}

	l := logger.New(cfg)
	ctx := context.Background()
	ctx, span := l.StartSpan(ctx, "fatal-flush-trace")
	l.InfoCtx(ctx, "trace ended before Fatal")
	// End span before Fatal; os.Exit skips defers.
	span.End()
	l.Fatal("fatal with best-effort trace flush")
}

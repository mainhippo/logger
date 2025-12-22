package main

import (
	"context"
	"errors"
	"math/rand"
	"time"

	"github.com/mainhippo/logger"
)

func main() {
	cfg := logger.Config{
		Level:    logger.LevelInfo,
		Format:   logger.FormatText,
		Producer: "examples/signoz_traces_simple",
		OTel: logger.OTelConfig{
			Enabled:         true,
			ExportTraces:    true,
			Endpoint:        "http://localhost:4318",
			ServiceName:     "go-logger-examples",
			HostName:        "localhost",
			TracesProcessor: logger.OTelTracesProcessorSimple,
			ExportLogs:      true,
			LogsProcessor:   logger.OTelLogsProcessorSimple,
		},
	}

	l := logger.New(cfg)
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = l.Close(ctx)
	}()

	ctx := context.Background()
	ctx, span := l.StartSpan(ctx, "simple-trace")
	l.InfoCtx(ctx, "hello from simple traces processor")
	span.End()
	for n := 0; n < 10; n++ {
		ctx, span = l.StartSpan(ctx, "simple-trace")
		l.InfoCtx(ctx, "generating random int")
		r := rand.Intn(100)
		if r < 50 {
			l.ErrorCtx(ctx, "int lower then 50")
			span.EndError(errors.New("int lower then 50"))
			continue
		}
		l.InfoCtx(ctx, "int greater then 50")
		span.End()
	}
}

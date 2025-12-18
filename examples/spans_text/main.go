package main

import (
	"context"
	"errors"
	"time"

	"github.com/mainhippo/logger"
)

func main() {
	cfg := logger.Config{
		Level:    logger.LevelDebug,
		Format:   logger.FormatText,
		Producer: "examples/spans_text",
		OTel: logger.OTelConfig{
			Enabled:      true,
			ExportTraces: true,
			Endpoint:     "http://localhost:4318",
			ServiceName:  "go-logger-examples",
			HostName:     "localhost",
		},
	}

	l := logger.New(cfg).WithField("component", "demo")
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
		defer cancel()
		_ = l.Close(ctx)
	}()

	ctx := context.Background()
	ctx, root := l.StartSpan(ctx, "request",
		logger.SpanField{Key: "route", Value: "/v1/items"},
		logger.SpanField{Key: "method", Value: "GET"},
	)
	defer root.End()

	l.InfoCtx(ctx, "request started")

	ctxDB, sDB := l.StartSpan(ctx, "db.query", logger.SpanField{Key: "db.system", Value: "postgres"})
	l.DebugCtx(ctxDB, "querying database")
	time.Sleep(15 * time.Millisecond)
	sDB.End()

	ctxHTTP, sHTTP := l.StartSpan(ctx, "http.call", logger.SpanField{Key: "peer.service", Value: "catalog"})
	l.InfoCtx(ctxHTTP, "calling downstream")
	time.Sleep(10 * time.Millisecond)
	sHTTP.EndError(errors.New("downstream returned 503"))

	l.WarnCtx(ctx, "request finished with warnings")
}

# logger

A lightweight Go logger focused on:

- stdout logging (JSON or text)
- structured fields (`WithField` / `WithFields`)
- optional OpenTelemetry export via OTLP/HTTP
  - traces: stable
  - logs: **experimental** (in OTel Go SDK) and implemented as **best-effort**

The package is designed to be safe by default:

- stdout logging works regardless of OTel availability
- OTel init/export/shutdown failures should not crash your application
- `Close(ctx)` respects context cancellation/deadlines

## Installation

```bash
go get github.com/mainhippo/logger@latest
```

```bash
go get github.com/mainhippo/logger@v0.3.0
```

## Quick start

```go
package main

import (
	"context"
	"time"

	"github.com/mainhippo/logger"
)

func main() {
	l := logger.New(logger.Config{
		Level:    logger.LevelInfo,
		Format:   logger.FormatJSON,
		Producer: "my-service",
	})
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
		defer cancel()
		_ = l.Close(ctx)
	}()

	l.Info("hello")
	l.WithField("request_id", "req-123").Warn("slow request")
}
```

## Structured fields

```go
l := logger.New(logger.Config{Format: logger.FormatText})

l.WithFields(map[string]any{
	"component": "worker",
	"shard":     3,
}).Info("started")
```

## Global default logger

If you prefer a global singleton:

```go
logger.Init(logger.Config{
	Level:    logger.LevelInfo,
	Format:   logger.FormatText,
	Producer: "my-service",
})

logger.WithField("component", "http").Info("listening")

defer func() {
	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel()
	_ = logger.Close(ctx)
}()
```

## OpenTelemetry (OTLP/HTTP)

### Configuration

`Endpoint` must be a **base URL** (without `/v1/traces` or `/v1/logs`).

```go
cfg := logger.Config{
	Level:    logger.LevelInfo,
	Format:   logger.FormatJSON,
	Producer: "my-service",
	OTel: logger.OTelConfig{
		Enabled:      true,
		ExportTraces: true,
		ExportLogs:   true, // experimental
		Endpoint:     "http://localhost:4318",
		ServiceName:  "my-service",
		HostName:     "localhost",
		// Headers: map[string]string{"signoz-ingestion-key": "..."}, // SigNoz Cloud
	},
}

l := logger.New(cfg)
```

Notes:

- OTel is enabled only when `OTel.Enabled=true` AND the corresponding export flag is true.
- If `Endpoint` or `ServiceName` is empty (after trimming), OTel is automatically disabled (safe degrade).

### Traces (spans)

```go
ctx := context.Background()
ctx, span := l.StartSpan(ctx, "request")
defer span.End()

l.InfoCtx(ctx, "request started")
```

Use `OTel.TracesProcessor` to switch between `BATCH` (default) and `SIMPLE` export.

### Logs export (experimental)

When `ExportLogs=true`, logs are exported best-effort via the OTel Logs SDK.

- stdout is written first
- OTel emit is performed after stdout write
- exporter errors/panics are handled best-effort (stdout should keep working)
- correlation logs↔traces is done via `context.Context` (TraceID/SpanID/TraceFlags)

## Shutdown / flushing (`Close(ctx)`)

Always call `Close(ctx)` on application shutdown to reduce loss of batched telemetry.
Use a short timeout.

```go
ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
defer cancel()

_ = l.Close(ctx)
```

If you use `Fatal` and need a best-effort flush before `os.Exit(1)`, set `OTel.FatalFlushTimeout` in `Config`.

## Examples

See `./examples`:

- `examples/spans_text`
- `examples/spans_json`
- `examples/signoz_local` (traces + logs)
- `examples/signoz_logs_simple` (logs, simple processor)
- `examples/signoz_logs_batch` (logs, batch processor)
- `examples/signoz_logs_fatal_flush` (logs, batch + fatal flush)
- `examples/signoz_simple_full` (logs + traces, simple processors)
- `examples/signoz_traces_simple` (traces, simple processor)
- `examples/signoz_traces_fatal_flush` (traces, batch + fatal flush)

## License

Licensed under the Apache License, Version 2.0. See [`LICENSE`](./LICENSE).

## What's new in v0.4.0

- OpenTelemetry **Logs** export via **OTLP/HTTP** (feature-flagged and experimental in the OTel Go SDK, implemented as best-effort).
- Logs are exported **after** a successful stdout write (stdout remains the primary and reliable sink).
- `OTel.ExportLogs` flag and logs processor settings (`OTel.LogsProcessor`, `OTel.LogsBatchTimeout`, `OTel.LogsBatchExportTimeout`).
- Trace correlation for exported logs via `context.Context` (TraceID/SpanID/TraceFlags when an active span is present).
- Anti-recursion guard to prevent re-entrant logging during export.
- `Close(ctx)` now shuts down both traces and logs providers (best-effort, respects ctx deadline/cancel), plus best-effort fatal flush via `OTel.FatalFlushTimeout`.
- New SigNoz examples for logs/traces and extended test coverage for never-panic/never-hang semantics.

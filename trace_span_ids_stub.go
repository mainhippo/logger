package logger

import (
	"context"

	oteltrace "go.opentelemetry.io/otel/trace"
)

func extractTraceSpanIDs(ctx context.Context) (traceID string, spanID string, ok bool) {
	if ctx == nil {
		return "", "", false
	}
	span := oteltrace.SpanFromContext(ctx)
	if span == nil {
		return "", "", false
	}
	sc := span.SpanContext()
	if !sc.IsValid() {
		return "", "", false
	}
	return sc.TraceID().String(), sc.SpanID().String(), true
}

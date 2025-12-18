package logger

import (
	"context"
	"strings"
	"testing"

	oteltrace "go.opentelemetry.io/otel/trace"
)

func TestExtractTraceSpanIDs_NoSpan(t *testing.T) {
	traceID, spanID, ok := extractTraceSpanIDs(context.Background())
	if ok {
		t.Fatalf("expected ok=false")
	}
	if traceID != "" {
		t.Fatalf("expected empty traceID, got %q", traceID)
	}
	if spanID != "" {
		t.Fatalf("expected empty spanID, got %q", spanID)
	}
}

func TestExtractTraceSpanIDs_NilCtx(t *testing.T) {
	var ctx context.Context
	traceID, spanID, ok := extractTraceSpanIDs(ctx)
	if ok {
		t.Fatalf("expected ok=false")
	}
	if traceID != "" || spanID != "" {
		t.Fatalf("expected empty ids")
	}
}

func TestExtractTraceSpanIDs_WithSpan(t *testing.T) {
	_, _ = withTestTracerProvider(t)

	l := New(Config{})
	ctx2, s := l.StartSpan(context.Background(), "op")
	t.Cleanup(func() { s.End() })

	traceID, spanID, ok := extractTraceSpanIDs(ctx2)
	if !ok {
		t.Fatalf("expected ok=true")
	}
	if len(traceID) != 32 || len(spanID) != 16 {
		t.Fatalf("unexpected id lengths: trace=%q span=%q", traceID, spanID)
	}
	if strings.ToLower(traceID) != traceID || strings.ToLower(spanID) != spanID {
		t.Fatalf("expected lowercase hex")
	}

	sc := oteltrace.SpanFromContext(ctx2).SpanContext()
	if sc.TraceID().String() != traceID {
		t.Fatalf("trace id mismatch")
	}
	if sc.SpanID().String() != spanID {
		t.Fatalf("span id mismatch")
	}
}

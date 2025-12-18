package logger

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestInfoCtx_WithActiveSpan_AddsTraceSpanIDs_JSON(t *testing.T) {
	_, _ = withTestTracerProvider(t)

	var buf bytes.Buffer
	l := New(Config{Writer: &buf, Format: FormatJSON})

	ctx, span := l.StartSpan(context.Background(), "op")
	defer span.End()

	l.InfoCtx(ctx, "hello")

	line := strings.TrimSpace(buf.String())
	if line == "" {
		t.Fatalf("expected output")
	}

	var m map[string]any
	if err := json.Unmarshal([]byte(line), &m); err != nil {
		t.Fatalf("unmarshal: %v\nline=%s", err, line)
	}

	traceID, ok := m["trace_id"].(string)
	if !ok || traceID == "" {
		t.Fatalf("expected trace_id")
	}
	spanID, ok := m["span_id"].(string)
	if !ok || spanID == "" {
		t.Fatalf("expected span_id")
	}
	if len(traceID) != 32 || len(spanID) != 16 {
		t.Fatalf("unexpected id lengths: trace=%q span=%q", traceID, spanID)
	}
}

func TestInfoCtx_NoSpan_DoesNotAddTraceSpanIDs_Text(t *testing.T) {
	var buf bytes.Buffer
	l := New(Config{Writer: &buf, Format: FormatText})

	l.InfoCtx(context.Background(), "hello")
	line := strings.TrimSpace(buf.String())
	if line == "" {
		t.Fatalf("expected output")
	}
	if strings.Contains(line, "trace_id=") || strings.Contains(line, "span_id=") {
		t.Fatalf("unexpected trace/span ids in line: %s", line)
	}
}

func TestInfoCtx_WithActiveSpan_AddsTraceSpanIDs_Text(t *testing.T) {
	_, _ = withTestTracerProvider(t)

	var buf bytes.Buffer
	l := New(Config{Writer: &buf, Format: FormatText})

	ctx, span := l.StartSpan(context.Background(), "op")
	defer span.End()

	l.InfoCtx(ctx, "hello")

	line := strings.TrimSpace(buf.String())
	if line == "" {
		t.Fatalf("expected output")
	}
	if !strings.Contains(line, "trace_id=") {
		t.Fatalf("expected trace_id in line: %s", line)
	}
	if !strings.Contains(line, "span_id=") {
		t.Fatalf("expected span_id in line: %s", line)
	}
}

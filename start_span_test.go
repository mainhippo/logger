package logger

import (
	"context"
	"testing"

	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	oteltrace "go.opentelemetry.io/otel/trace"
)

type panicStringer struct{}

func (panicStringer) String() string { panic("boom") }

type panicError struct{}

func (panicError) Error() string { panic("boom") }

func withTestTracerProvider(t *testing.T) (*sdktrace.TracerProvider, *tracetest.SpanRecorder) {
	sr := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(sr))
	prev := otel.GetTracerProvider()
	otel.SetTracerProvider(tp)

	t.Cleanup(func() {
		otel.SetTracerProvider(prev)
		_ = tp.Shutdown(context.Background())
	})

	return tp, sr
}

func TestStartSpan_NilCtx_IsSafe_AndReturnsValidSpan(t *testing.T) {
	_, sr := withTestTracerProvider(t)
	_ = sr

	l := New(Config{})

	var ctx context.Context
	ctx2, s := l.StartSpan(ctx, "op")
	if ctx2 == nil {
		t.Fatalf("expected non-nil ctx")
	}
	if s == nil {
		t.Fatalf("expected non-nil span")
	}
	if s.span == nil {
		t.Fatalf("expected underlying otel span")
	}

	s.End()
	ended := sr.Ended()
	if len(ended) != 1 {
		t.Fatalf("expected 1 ended span, got %d", len(ended))
	}
	if got := ended[0].Name(); got != "op" {
		t.Fatalf("unexpected span name: %q", got)
	}
}

func TestStartSpan_ParentChild_WiresParentFromCtx(t *testing.T) {
	_, sr := withTestTracerProvider(t)

	l := New(Config{})

	ctx1, s1 := l.StartSpan(context.Background(), "A")
	ctx2, s2 := l.StartSpan(ctx1, "A.B")

	s2.End()
	s1.End()

	ended := sr.Ended()
	if len(ended) != 2 {
		t.Fatalf("expected 2 ended spans, got %d", len(ended))
	}

	var parent, child sdktrace.ReadOnlySpan
	if ended[0].Name() == "A" {
		parent = ended[0]
		child = ended[1]
	} else {
		parent = ended[1]
		child = ended[0]
	}

	if parent.Name() != "A" || child.Name() != "A.B" {
		t.Fatalf("unexpected span names: %q and %q", parent.Name(), child.Name())
	}

	if child.Parent().SpanID() != parent.SpanContext().SpanID() {
		t.Fatalf("expected child parent span id to match")
	}
	if child.Parent().TraceID() != parent.SpanContext().TraceID() {
		t.Fatalf("expected child trace id to match")
	}
	if ctx2 == nil {
		t.Fatalf("expected non-nil ctx2")
	}
	_ = oteltrace.SpanFromContext(ctx2)
}

func TestStartSpan_AttributesMapping_SupportedTypes(t *testing.T) {
	_, sr := withTestTracerProvider(t)

	l := New(Config{})

	_, s := l.StartSpan(context.Background(), "op",
		SpanField{Key: "a", Value: "x"},
		SpanField{Key: "b", Value: int64(42)},
		SpanField{Key: "c", Value: true},
		SpanField{Key: "d", Value: []string{"x", "y"}},
		SpanField{Key: "e", Value: []int{1, 2}},
		SpanField{Key: "f", Value: uint64(18446744073709551615)},
	)
	s.End()

	ended := sr.Ended()
	if len(ended) != 1 {
		t.Fatalf("expected 1 ended span, got %d", len(ended))
	}
	attrs := ended[0].Attributes()

	m := make(map[string]any, len(attrs))
	for _, kv := range attrs {
		m[string(kv.Key)] = kv.Value.AsInterface()
	}

	if got, ok := m["a"].(string); !ok || got != "x" {
		t.Fatalf("attr a: %v", m["a"])
	}
	if got, ok := m["b"].(int64); !ok || got != 42 {
		t.Fatalf("attr b: %v", m["b"])
	}
	if got, ok := m["c"].(bool); !ok || got != true {
		t.Fatalf("attr c: %v", m["c"])
	}
	if got, ok := m["d"].([]string); !ok || len(got) != 2 || got[0] != "x" || got[1] != "y" {
		t.Fatalf("attr d: %v", m["d"])
	}
	if got, ok := m["e"].([]int64); !ok || len(got) != 2 || got[0] != 1 || got[1] != 2 {
		t.Fatalf("attr e: %v", m["e"])
	}
	if got, ok := m["f"].(string); !ok || got == "" {
		t.Fatalf("attr f (uint64->string): %v", m["f"])
	}
}

func TestStartSpan_AttributesMapping_UnsupportedTypes_AreDropped(t *testing.T) {
	_, sr := withTestTracerProvider(t)

	l := New(Config{})

	_, s := l.StartSpan(context.Background(), "op",
		SpanField{Key: "", Value: "x"},
		SpanField{Key: "ok", Value: "x"},
		SpanField{Key: "bad", Value: map[string]any{"x": 1}},
	)
	s.End()

	ended := sr.Ended()
	if len(ended) != 1 {
		t.Fatalf("expected 1 ended span, got %d", len(ended))
	}
	attrs := ended[0].Attributes()

	keys := make(map[string]bool)
	for _, kv := range attrs {
		keys[string(kv.Key)] = true
	}
	if !keys["ok"] {
		t.Fatalf("expected ok attr")
	}
	if keys["bad"] {
		t.Fatalf("expected bad attr to be dropped")
	}
	if keys[""] {
		t.Fatalf("expected empty key to be dropped")
	}
}

func TestStartSpan_StringerPanic_DoesNotPanic(t *testing.T) {
	_, sr := withTestTracerProvider(t)

	l := New(Config{})

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("StartSpan panicked: %v", r)
		}
	}()

	_, s := l.StartSpan(context.Background(), "op", SpanField{Key: "s", Value: panicStringer{}})
	s.End()

	ended := sr.Ended()
	if len(ended) != 1 {
		t.Fatalf("expected 1 ended span, got %d", len(ended))
	}
	for _, kv := range ended[0].Attributes() {
		if string(kv.Key) == "s" {
			t.Fatalf("expected panic stringer attr to be dropped")
		}
	}
}

func TestStartSpan_NilLogger_UsesGlobalTracerProvider(t *testing.T) {
	_, sr := withTestTracerProvider(t)

	var l *Logger
	ctx2, s := l.StartSpan(context.Background(), "op")
	if ctx2 == nil {
		t.Fatalf("expected non-nil ctx")
	}
	if s == nil || s.span == nil {
		t.Fatalf("expected span")
	}
	s.End()

	ended := sr.Ended()
	if len(ended) != 1 {
		t.Fatalf("expected 1 ended span, got %d", len(ended))
	}
}

func TestSpan_EndError_Nil_EqualsEnd(t *testing.T) {
	_, sr := withTestTracerProvider(t)

	l := New(Config{})
	_, s := l.StartSpan(context.Background(), "op")
	s.EndError(nil)

	ended := sr.Ended()
	if len(ended) != 1 {
		t.Fatalf("expected 1 ended span, got %d", len(ended))
	}
	st := ended[0].Status()
	if st.Code != 0 {
		t.Fatalf("expected unset status, got %v", st.Code)
	}
}

func TestSpan_EndError_NonNil_SetsErrorStatus(t *testing.T) {
	_, sr := withTestTracerProvider(t)

	l := New(Config{})
	_, s := l.StartSpan(context.Background(), "op")
	s.EndError(context.Canceled)

	ended := sr.Ended()
	if len(ended) != 1 {
		t.Fatalf("expected 1 ended span, got %d", len(ended))
	}
	st := ended[0].Status()
	if st.Code != 1 {
		t.Fatalf("expected error status code=1, got %v", st.Code)
	}
}

func TestSpan_End_DoubleCall_IsSafe(t *testing.T) {
	_, sr := withTestTracerProvider(t)

	l := New(Config{})
	_, s := l.StartSpan(context.Background(), "op")
	s.End()
	s.End()
	s.EndError(context.Canceled)

	ended := sr.Ended()
	if len(ended) != 1 {
		t.Fatalf("expected 1 ended span, got %d", len(ended))
	}
}

func TestSpan_EndError_ErrorPanic_DoesNotPanic(t *testing.T) {
	_, sr := withTestTracerProvider(t)

	l := New(Config{})
	_, s := l.StartSpan(context.Background(), "op")

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("EndError panicked: %v", r)
		}
	}()

	s.EndError(panicError{})

	ended := sr.Ended()
	if len(ended) != 1 {
		t.Fatalf("expected 1 ended span, got %d", len(ended))
	}
}

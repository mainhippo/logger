package logger

import (
	"context"
	"testing"
)

func TestStartSpan_GlobalAPI_NoPanic_AndEndSafe(t *testing.T) {
	prev := defaultLogger.Load()
	defaultLogger.Store(nil)
	t.Cleanup(func() { defaultLogger.Store(prev) })

	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("StartSpan panicked: %v", r)
			}
		}()

		ctx2, s := StartSpan(context.Background(), "op", SpanField{Key: "k", Value: "v"})
		if ctx2 == nil {
			t.Fatalf("expected ctx")
		}
		if s == nil {
			t.Fatalf("expected span")
		}
		s.End()
	}()
}

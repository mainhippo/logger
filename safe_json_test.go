package logger

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

type panicMarshaler struct{}

func (panicMarshaler) MarshalJSON() ([]byte, error) {
	panic("boom")
}

func TestSafeJSON_EncodeErrorAndSanitize(t *testing.T) {
	loc := time.FixedZone("UTC+03", 3*60*60)
	now := time.Date(2025, 12, 13, 18, 15, 0, 123000000, loc)
	setTimeNow(t, func() time.Time { return now })

	t.Run("unsupported type", func(t *testing.T) {
		w := &captureWriter{}
		l := New(Config{Writer: w, Format: FormatJSON, TimeLocation: loc}).
			WithField("producer", "p").
			WithField("bad", make(chan int)).
			WithField("encode_error", "user")
		l.Info("hello")

		lines := w.Lines()
		if len(lines) != 1 {
			t.Fatalf("expected 1 line")
		}

		var m map[string]any
		if err := json.Unmarshal(bytes.TrimSpace(lines[0]), &m); err != nil {
			t.Fatalf("json unmarshal: %v", err)
		}

		ee, ok := m["encode_error"].(string)
		if !ok || ee == "" {
			t.Fatalf("expected encode_error string, got %v", m["encode_error"])
		}
		if ee == "user" {
			t.Fatalf("expected encode_error to not be overridden by user")
		}
		if !strings.Contains(strings.ToLower(ee), "unsupported") {
			t.Fatalf("expected encode_error to mention unsupported type, got %q", ee)
		}

		if got, _ := m["bad"].(string); got != "chan int" {
			t.Fatalf("expected bad=\"chan int\", got %v", m["bad"])
		}
	})

	t.Run("func value", func(t *testing.T) {
		w := &captureWriter{}
		exampleFunc := func() {}
		l := New(Config{Writer: w, Format: FormatJSON, TimeLocation: loc}).
			WithField("producer", "p").
			WithField("bad", exampleFunc)
		l.Info("hello")

		lines := w.Lines()
		if len(lines) != 1 {
			t.Fatalf("expected 1 line")
		}

		var m map[string]any
		if err := json.Unmarshal(bytes.TrimSpace(lines[0]), &m); err != nil {
			t.Fatalf("json unmarshal: %v", err)
		}

		ee, ok := m["encode_error"].(string)
		if !ok || ee == "" {
			t.Fatalf("expected encode_error string, got %v", m["encode_error"])
		}
		if !strings.Contains(strings.ToLower(ee), "unsupported") {
			t.Fatalf("expected encode_error to mention unsupported type, got %q", ee)
		}

		expectedBad := typeString(exampleFunc)
		if got, _ := m["bad"].(string); got != expectedBad {
			t.Fatalf("expected bad=%q, got %v", expectedBad, m["bad"])
		}
	})

	t.Run("cycle", func(t *testing.T) {
		w := &captureWriter{}
		cyclic := map[string]any{}
		cyclic["self"] = cyclic
		l := New(Config{Writer: w, Format: FormatJSON, TimeLocation: loc}).
			WithField("producer", "p").
			WithField("bad", cyclic)
		l.Info("hello")

		lines := w.Lines()
		if len(lines) != 1 {
			t.Fatalf("expected 1 line")
		}

		var m map[string]any
		if err := json.Unmarshal(bytes.TrimSpace(lines[0]), &m); err != nil {
			t.Fatalf("json unmarshal: %v", err)
		}

		ee, ok := m["encode_error"].(string)
		if !ok || ee == "" {
			t.Fatalf("expected encode_error string, got %v", m["encode_error"])
		}
		if !strings.Contains(strings.ToLower(ee), "cycle") {
			t.Fatalf("expected encode_error to mention cycle, got %q", ee)
		}

		expectedBad := typeString(cyclic)
		if got, _ := m["bad"].(string); got != expectedBad {
			t.Fatalf("expected bad=%q, got %v", expectedBad, m["bad"])
		}
	})

	t.Run("panic in marshaler", func(t *testing.T) {
		w := &captureWriter{}
		l := New(Config{Writer: w, Format: FormatJSON, TimeLocation: loc}).
			WithField("producer", "p").
			WithField("bad", panicMarshaler{})
		l.Info("hello")

		lines := w.Lines()
		if len(lines) != 1 {
			t.Fatalf("expected 1 line")
		}

		var m map[string]any
		if err := json.Unmarshal(bytes.TrimSpace(lines[0]), &m); err != nil {
			t.Fatalf("json unmarshal: %v", err)
		}

		ee, ok := m["encode_error"].(string)
		if !ok || ee == "" {
			t.Fatalf("expected encode_error string, got %v", m["encode_error"])
		}
		if !strings.Contains(ee, "panic: boom") {
			t.Fatalf("expected encode_error to contain panic: boom, got %q", ee)
		}

		if got, _ := m["bad"].(string); !strings.Contains(got, "panicMarshaler") {
			t.Fatalf("expected bad to contain type name, got %v", m["bad"])
		}
	})
}

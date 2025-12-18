package logger

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"
)

func TestProducerFallback(t *testing.T) {
	loc := time.FixedZone("UTC+03", 3*60*60)
	now := time.Date(2025, 12, 13, 18, 15, 0, 123000000, loc)
	setTimeNow(t, func() time.Time { return now })

	t.Run("user field wins", func(t *testing.T) {
		w := &captureWriter{}
		l := New(Config{Writer: w, Format: FormatJSON, TimeLocation: loc, Producer: "cfg", OTel: OTelConfig{ServiceName: "otel"}}).
			WithField("producer", "user")
		l.Info("hello")

		lines := w.Lines()
		if len(lines) != 1 {
			t.Fatalf("expected 1 line")
		}

		var m map[string]any
		if err := json.Unmarshal(bytes.TrimSpace(lines[0]), &m); err != nil {
			t.Fatalf("json unmarshal: %v", err)
		}
		if got, _ := m["producer"].(string); got != "user" {
			t.Fatalf("expected producer user, got %v", m["producer"])
		}
	})

	t.Run("user field invalid -> default producer", func(t *testing.T) {
		w := &captureWriter{}
		l := New(Config{Writer: w, Format: FormatJSON, TimeLocation: loc, Producer: "cfg", OTel: OTelConfig{ServiceName: "otel"}}).
			WithField("producer", make(chan int))
		l.Info("hello")

		lines := w.Lines()
		if len(lines) != 1 {
			t.Fatalf("expected 1 line")
		}

		var m map[string]any
		if err := json.Unmarshal(bytes.TrimSpace(lines[0]), &m); err != nil {
			t.Fatalf("json unmarshal: %v", err)
		}
		if got, _ := m["producer"].(string); got != "default producer" {
			t.Fatalf("expected producer default producer, got %v", m["producer"])
		}
	})

	t.Run("config producer used", func(t *testing.T) {
		w := &captureWriter{}
		l := New(Config{Writer: w, Format: FormatJSON, TimeLocation: loc, Producer: "cfg", OTel: OTelConfig{ServiceName: "otel"}})
		l.Info("hello")

		lines := w.Lines()
		if len(lines) != 1 {
			t.Fatalf("expected 1 line")
		}

		var m map[string]any
		if err := json.Unmarshal(bytes.TrimSpace(lines[0]), &m); err != nil {
			t.Fatalf("json unmarshal: %v", err)
		}
		if got, _ := m["producer"].(string); got != "cfg" {
			t.Fatalf("expected producer cfg, got %v", m["producer"])
		}
	})

	t.Run("config producer invalid -> default producer", func(t *testing.T) {
		w := &captureWriter{}
		l := New(Config{Writer: w, Format: FormatJSON, TimeLocation: loc, Producer: make(chan int), OTel: OTelConfig{ServiceName: "otel"}})
		l.Info("hello")

		lines := w.Lines()
		if len(lines) != 1 {
			t.Fatalf("expected 1 line")
		}

		var m map[string]any
		if err := json.Unmarshal(bytes.TrimSpace(lines[0]), &m); err != nil {
			t.Fatalf("json unmarshal: %v", err)
		}
		if got, _ := m["producer"].(string); got != "default producer" {
			t.Fatalf("expected producer default producer, got %v", m["producer"])
		}
	})

	t.Run("otel service name used", func(t *testing.T) {
		w := &captureWriter{}
		l := New(Config{Writer: w, Format: FormatJSON, TimeLocation: loc, OTel: OTelConfig{ServiceName: "otel"}})
		l.Info("hello")

		lines := w.Lines()
		if len(lines) != 1 {
			t.Fatalf("expected 1 line")
		}

		var m map[string]any
		if err := json.Unmarshal(bytes.TrimSpace(lines[0]), &m); err != nil {
			t.Fatalf("json unmarshal: %v", err)
		}
		if got, _ := m["producer"].(string); got != "otel" {
			t.Fatalf("expected producer otel, got %v", m["producer"])
		}
	})

	t.Run("unknown when absent", func(t *testing.T) {
		w := &captureWriter{}
		l := New(Config{Writer: w, Format: FormatJSON, TimeLocation: loc})
		l.Info("hello")

		lines := w.Lines()
		if len(lines) != 1 {
			t.Fatalf("expected 1 line")
		}

		var m map[string]any
		if err := json.Unmarshal(bytes.TrimSpace(lines[0]), &m); err != nil {
			t.Fatalf("json unmarshal: %v", err)
		}
		if got, _ := m["producer"].(string); got != "unknown" {
			t.Fatalf("expected producer unknown, got %v", m["producer"])
		}
	})
}

package logger

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"
)

func TestReservedKeysAreIgnored(t *testing.T) {
	loc := time.FixedZone("UTC+03", 3*60*60)
	now := time.Date(2025, 12, 13, 18, 15, 0, 123000000, loc)
	setTimeNow(t, func() time.Time { return now })

	w := &captureWriter{}
	l := New(Config{Writer: w, Format: FormatJSON, TimeLocation: loc}).WithFields(map[string]any{
		"time":     int64(1),
		"timeh":    "bad",
		"level":    "HACK",
		"msg":      "bad",
		"trace_id": "t",
		"span_id":  "s",
		"producer": "user",
		"a":        1,
	})

	l = l.WithField("level", "NOPE")
	l.Info("hello")

	lines := w.Lines()
	if len(lines) != 1 {
		t.Fatalf("expected 1 line")
	}

	line := bytes.TrimSpace(lines[0])
	var m map[string]any
	if err := json.Unmarshal(line, &m); err != nil {
		t.Fatalf("json unmarshal: %v", err)
	}

	if got, _ := m["level"].(string); got != "INFO" {
		t.Fatalf("expected level INFO, got %v", m["level"])
	}
	if got, _ := m["msg"].(string); got != "hello" {
		t.Fatalf("expected msg hello, got %v", m["msg"])
	}
	if got, _ := m["producer"].(string); got != "user" {
		t.Fatalf("expected producer user, got %v", m["producer"])
	}

	expectedTime := float64(now.UTC().UnixMilli())
	if got, ok := m["time"].(float64); !ok || got != expectedTime {
		t.Fatalf("expected time %v, got %v", expectedTime, m["time"])
	}
	expectedTimeh := now.In(loc).Format("2006-01-02T15:04:05.000-07:00")
	if got, _ := m["timeh"].(string); got != expectedTimeh {
		t.Fatalf("expected timeh %q, got %v", expectedTimeh, m["timeh"])
	}

	if _, ok := m["trace_id"]; ok {
		t.Fatalf("expected trace_id to be absent")
	}
	if _, ok := m["span_id"]; ok {
		t.Fatalf("expected span_id to be absent")
	}
}

package logger

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
	"time"
)

func TestNormalizeConfig_OTelValidation(t *testing.T) {
	t.Run("disabled -> export flags forced off", func(t *testing.T) {
		cfg := Config{OTel: OTelConfig{Enabled: false, ExportTraces: true, ExportLogs: true}}
		got := normalizeConfig(cfg)
		if got.OTel.Enabled {
			t.Fatalf("expected OTel to be disabled")
		}
		if got.OTel.ExportTraces {
			t.Fatalf("expected ExportTraces to be disabled")
		}
		if got.OTel.ExportLogs {
			t.Fatalf("expected ExportLogs to be disabled")
		}
	})

	t.Run("enabled but missing endpoint -> disabled", func(t *testing.T) {
		cfg := Config{OTel: OTelConfig{Enabled: true, ServiceName: "svc", ExportTraces: true, ExportLogs: true}}
		got := normalizeConfig(cfg)
		if got.OTel.Enabled {
			t.Fatalf("expected OTel to be disabled")
		}
		if got.OTel.ExportTraces {
			t.Fatalf("expected ExportTraces to be disabled")
		}
		if got.OTel.ExportLogs {
			t.Fatalf("expected ExportLogs to be disabled")
		}
	})

	t.Run("enabled but missing service name -> disabled", func(t *testing.T) {
		cfg := Config{OTel: OTelConfig{Enabled: true, Endpoint: "http://signoz:4318", ExportTraces: true, ExportLogs: true}}
		got := normalizeConfig(cfg)
		if got.OTel.Enabled {
			t.Fatalf("expected OTel to be disabled")
		}
		if got.OTel.ExportTraces {
			t.Fatalf("expected ExportTraces to be disabled")
		}
		if got.OTel.ExportLogs {
			t.Fatalf("expected ExportLogs to be disabled")
		}
	})

	t.Run("enabled but whitespace endpoint/service -> disabled", func(t *testing.T) {
		cfg := Config{OTel: OTelConfig{Enabled: true, Endpoint: "   ", ServiceName: "  ", ExportTraces: true, ExportLogs: true}}
		got := normalizeConfig(cfg)
		if got.OTel.Enabled {
			t.Fatalf("expected OTel to be disabled")
		}
		if got.OTel.ExportTraces {
			t.Fatalf("expected ExportTraces to be disabled")
		}
		if got.OTel.ExportLogs {
			t.Fatalf("expected ExportLogs to be disabled")
		}
	})

	t.Run("enabled with endpoint and service -> stays enabled (trimmed)", func(t *testing.T) {
		cfg := Config{OTel: OTelConfig{Enabled: true, Endpoint: "  http://signoz:4318  ", ServiceName: "  svc  ", ExportTraces: true}}
		got := normalizeConfig(cfg)
		if !got.OTel.Enabled {
			t.Fatalf("expected OTel to stay enabled")
		}
		if got.OTel.Endpoint != "http://signoz:4318" {
			t.Fatalf("unexpected endpoint: %q", got.OTel.Endpoint)
		}
		if got.OTel.ServiceName != "svc" {
			t.Fatalf("unexpected service name: %q", got.OTel.ServiceName)
		}
		if !got.OTel.ExportTraces {
			t.Fatalf("expected ExportTraces to stay enabled")
		}
	})
}

func TestOTelSafeDegrade_InvalidConfig_StdoutStillWorks(t *testing.T) {
	loc := time.FixedZone("UTC+03", 3*60*60)
	now := time.Date(2025, 12, 15, 22, 33, 0, 123000000, loc)
	setTimeNow(t, func() time.Time { return now })

	w := &captureWriter{}
	l := New(Config{
		Writer:       w,
		Format:       FormatJSON,
		TimeLocation: loc,
		Producer:     "p",
		OTel: OTelConfig{
			Enabled:      true,
			ExportTraces: true,
			Endpoint:     "",
			ServiceName:  "svc",
		},
	})

	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("StartSpan panicked: %v", r)
			}
		}()
		ctx, span := l.StartSpan(context.Background(), "op")
		_ = span
		l.InfoCtx(ctx, "hello")
	}()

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
	if got, _ := m["producer"].(string); got != "p" {
		t.Fatalf("expected producer p, got %v", m["producer"])
	}
	if _, ok := m["trace_id"]; ok {
		t.Fatalf("expected trace_id to be absent")
	}
	if _, ok := m["span_id"]; ok {
		t.Fatalf("expected span_id to be absent")
	}
	if _, ok := m["time"]; !ok {
		t.Fatalf("expected time to be present")
	}
	if _, ok := m["timeh"]; !ok {
		t.Fatalf("expected timeh to be present")
	}
}

func TestOTelSafeDegrade_InvalidConfig_LoggingDoesNotPanicOnNilCtx(t *testing.T) {
	w := &captureWriter{}
	l := New(Config{Writer: w, OTel: OTelConfig{Enabled: true}})

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("InfoCtx panicked: %v", r)
		}
	}()
	l.InfoCtx(context.Background(), "hello")
}

func TestOTelSafeDegrade_InvalidConfig_StartSpanDoesNotPanicOnNilLogger(t *testing.T) {
	var l *Logger
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("StartSpan panicked: %v", r)
		}
	}()
	ctx, span := l.StartSpan(context.Background(), "op")
	_ = ctx
	_ = span
}

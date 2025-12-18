package logger

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
	"time"
)

func maybeNilContext() context.Context {
	if time.Now().UnixNano() > 0 {
		return nil
	}
	return context.Background()
}

func TestCtxMethods_NilContext_NoPanic_AndValidRecord(t *testing.T) {
	loc := time.FixedZone("UTC+03", 3*60*60)
	now := time.Date(2025, 12, 13, 18, 15, 0, 123000000, loc)
	setTimeNow(t, func() time.Time { return now })

	type testCase struct {
		name  string
		level string
		call  func(l *Logger, ctx context.Context)
	}

	cases := []testCase{
		{
			name:  "TraceCtx",
			level: "TRACE",
			call: func(l *Logger, ctx context.Context) {
				l.TraceCtx(ctx, "hello")
			},
		},
		{
			name:  "DebugCtx",
			level: "DEBUG",
			call: func(l *Logger, ctx context.Context) {
				l.DebugCtx(ctx, "hello")
			},
		},
		{
			name:  "InfoCtx",
			level: "INFO",
			call: func(l *Logger, ctx context.Context) {
				l.InfoCtx(ctx, "hello")
			},
		},
		{
			name:  "WarnCtx",
			level: "WARN",
			call: func(l *Logger, ctx context.Context) {
				l.WarnCtx(ctx, "hello")
			},
		},
		{
			name:  "ErrorCtx",
			level: "ERROR",
			call: func(l *Logger, ctx context.Context) {
				l.ErrorCtx(ctx, "hello")
			},
		},
		{
			name:  "FatalCtx",
			level: "FATAL",
			call: func(l *Logger, ctx context.Context) {
				l.FatalCtx(ctx, "hello")
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := &captureWriter{}
			l := New(Config{Writer: w, Format: FormatJSON, TimeLocation: loc, Level: LevelTrace}).WithField("producer", "p")

			exitCode := 0
			setExitFunc(t, func(code int) {
				exitCode = code
			})

			ctx := maybeNilContext()
			tc.call(l, ctx)

			if tc.name == "FatalCtx" {
				if exitCode != 1 {
					t.Fatalf("expected exit code 1, got %d", exitCode)
				}
			}

			lines := w.Lines()
			if len(lines) != 1 {
				t.Fatalf("expected 1 line")
			}

			line := bytes.TrimSpace(lines[0])
			var m map[string]any
			if err := json.Unmarshal(line, &m); err != nil {
				t.Fatalf("json unmarshal: %v", err)
			}

			if got, _ := m["level"].(string); got != tc.level {
				t.Fatalf("expected level %s, got %v", tc.level, m["level"])
			}
			if got, _ := m["msg"].(string); got != "hello" {
				t.Fatalf("expected msg hello, got %v", m["msg"])
			}
			if got, _ := m["producer"].(string); got != "p" {
				t.Fatalf("expected producer p, got %v", m["producer"])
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
		})
	}
}

func TestInfoCtx_NilContext_EquivalentToInfo(t *testing.T) {
	loc := time.FixedZone("UTC+03", 3*60*60)
	now := time.Date(2025, 12, 13, 18, 15, 0, 123000000, loc)
	setTimeNow(t, func() time.Time { return now })

	w1 := &captureWriter{}
	l1 := New(Config{Writer: w1, Format: FormatText, TimeLocation: loc, Level: LevelTrace}).WithField("producer", "p")
	l1.Info("hello")
	lines1 := w1.Lines()
	if len(lines1) != 1 {
		t.Fatalf("expected 1 line")
	}

	w2 := &captureWriter{}
	l2 := New(Config{Writer: w2, Format: FormatText, TimeLocation: loc, Level: LevelTrace}).WithField("producer", "p")
	l2.InfoCtx(maybeNilContext(), "hello")
	lines2 := w2.Lines()
	if len(lines2) != 1 {
		t.Fatalf("expected 1 line")
	}

	got1 := string(bytes.TrimSpace(lines1[0]))
	got2 := string(bytes.TrimSpace(lines2[0]))
	if got1 != got2 {
		t.Fatalf("expected Info and InfoCtx(nil) to match:\ninfo:   %s\ninfoCtx: %s", got1, got2)
	}
}

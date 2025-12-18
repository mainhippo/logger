package logger

import (
	"bytes"
	"fmt"
	"testing"
	"time"
)

func TestTextFormat_OrderAndEscaping(t *testing.T) {
	loc := time.FixedZone("UTC+03", 3*60*60)
	now := time.Date(2025, 12, 13, 18, 15, 0, 123000000, loc)
	setTimeNow(t, func() time.Time { return now })

	w := &captureWriter{}
	msg := "hello \"w\"\\\n\r\t"
	cVal := "c=\"\\\n\r\t"

	l := New(Config{Writer: w, Format: FormatText, TimeLocation: loc}).
		WithField("producer", "p").
		WithFields(map[string]any{
			"b": "with space",
			"a": "first",
			"c": cVal,
			"d": 1,
		})

	l.Info(msg)

	lines := w.Lines()
	if len(lines) != 1 {
		t.Fatalf("expected 1 line")
	}

	got := string(bytes.TrimSpace(lines[0]))

	expectedTime := now.UTC().UnixMilli()
	expectedTimeh := now.In(loc).Format("2006-01-02T15:04:05.000-07:00")

	expected := fmt.Sprintf(
		"timeh=\"%s\" time=%d level=\"INFO\" producer=\"p\" msg=\"%s\" a=\"%s\" b=\"%s\" c=\"%s\" d=1",
		expectedTimeh,
		expectedTime,
		escapeTextString(msg),
		escapeTextString("first"),
		escapeTextString("with space"),
		escapeTextString(cVal),
	)

	if got != expected {
		t.Fatalf("unexpected text line:\nexpected: %s\n     got: %s", expected, got)
	}
}

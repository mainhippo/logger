package logger

import (
	"errors"
	"testing"
	"time"
)

type alwaysErrorWriter struct {
	calls int
}

func (w *alwaysErrorWriter) Write(p []byte) (int, error) {
	w.calls++
	return 0, errors.New("write failed")
}

func TestWriterError_BestEffortNoPanic(t *testing.T) {
	loc := time.FixedZone("UTC+03", 3*60*60)
	now := time.Date(2025, 12, 13, 18, 15, 0, 123000000, loc)
	setTimeNow(t, func() time.Time { return now })

	w := &alwaysErrorWriter{}
	l := New(Config{Writer: w, Format: FormatText, TimeLocation: loc}).WithField("producer", "p")

	l.Info("hello")

	if w.calls != 1 {
		t.Fatalf("expected writer to be called once, got %d", w.calls)
	}
}

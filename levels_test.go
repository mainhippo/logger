package logger

import (
	"bytes"
	"testing"
	"time"
)

func TestThresholdMatrixAndFatalAlwaysPrints(t *testing.T) {
	loc := time.FixedZone("UTC+03", 3*60*60)
	now := time.Date(2025, 12, 13, 18, 15, 0, 123000000, loc)

	setTimeNow(t, func() time.Time { return now })

	tests := []struct {
		name             string
		threshold        Level
		expectedNonFatal int
	}{
		{name: "TRACE", threshold: LevelTrace, expectedNonFatal: 5},
		{name: "DEBUG", threshold: LevelDebug, expectedNonFatal: 4},
		{name: "INFO", threshold: LevelInfo, expectedNonFatal: 3},
		{name: "WARN", threshold: LevelWarn, expectedNonFatal: 2},
		{name: "ERROR", threshold: LevelError, expectedNonFatal: 1},
		{name: "FATAL", threshold: LevelFatal, expectedNonFatal: 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := &captureWriter{}
			l := New(Config{Writer: w, Format: FormatText, TimeLocation: loc, Level: tc.threshold}).WithField("producer", "p")

			l.Trace("t")
			l.Debug("d")
			l.Info("i")
			l.Warn("w")
			l.Error("e")

			if got := len(w.Lines()); got != tc.expectedNonFatal {
				t.Fatalf("expected %d non-fatal lines, got %d", tc.expectedNonFatal, got)
			}

			exitCode := 0
			setExitFunc(t, func(code int) { exitCode = code })

			l.Fatal("f")

			if exitCode != 1 {
				t.Fatalf("expected exit code 1, got %d", exitCode)
			}
			lines := w.Lines()
			if got := len(lines); got != tc.expectedNonFatal+1 {
				t.Fatalf("expected %d total lines, got %d", tc.expectedNonFatal+1, got)
			}
			if !bytes.Contains(lines[len(lines)-1], []byte("level=\"FATAL\"")) {
				t.Fatalf("expected last line to have level=\"FATAL\"")
			}
		})
	}
}

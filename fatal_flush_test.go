package logger

import (
	"testing"
	"time"
)

func TestFatal_FlushesWhenConfigured(t *testing.T) {
	w := &captureWriter{}
	l := New(Config{Writer: w, OTel: OTelConfig{FatalFlushTimeout: 10 * time.Millisecond}})

	exitCode := 0
	setExitFunc(t, func(code int) { exitCode = code })

	l.Fatal("boom")

	if exitCode != 1 {
		t.Fatalf("expected exit code 1, got %d", exitCode)
	}
	if !l.c.closed.Load() {
		t.Fatalf("expected logger to be closed after Fatal with FatalFlushTimeout")
	}
}

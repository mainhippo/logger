package logger

import (
	"os"
	"testing"
	"time"
)

func TestNew_Defaults(t *testing.T) {
	l := New(Config{})
	if l == nil || l.c == nil {
		t.Fatalf("expected non-nil logger")
	}
	if l.c.writer != os.Stdout {
		t.Fatalf("expected writer os.Stdout")
	}
	if l.c.format != FormatText {
		t.Fatalf("expected format %v, got %v", FormatText, l.c.format)
	}
	if got := l.GetLevel(); got != LevelInfo {
		t.Fatalf("expected level %v, got %v", LevelInfo, got)
	}
	if l.c.loc != time.Local {
		t.Fatalf("expected time location time.Local")
	}
}

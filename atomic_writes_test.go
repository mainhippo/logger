package logger

import (
	"bytes"
	"encoding/json"
	"fmt"
	"runtime"
	"sync"
	"testing"
	"time"
)

type byteByByteWriter struct {
	buf bytes.Buffer
}

func (w *byteByByteWriter) Write(p []byte) (int, error) {
	for i := 0; i < len(p); i++ {
		_ = w.buf.WriteByte(p[i])
		if i%3 == 0 {
			runtime.Gosched()
		}
	}
	return len(p), nil
}

func TestConcurrentWrites_AreAtomicLines(t *testing.T) {
	loc := time.FixedZone("UTC+03", 3*60*60)
	now := time.Date(2025, 12, 13, 18, 15, 0, 123000000, loc)
	setTimeNow(t, func() time.Time { return now })

	w := &byteByByteWriter{}
	l := New(Config{Writer: w, Format: FormatJSON, TimeLocation: loc, Level: LevelTrace}).WithField("producer", "p")

	const n = 100

	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		i := i
		go func() {
			defer wg.Done()
			l.Info(fmt.Sprintf("msg-%03d", i))
		}()
	}
	wg.Wait()

	out := w.buf.Bytes()
	out = bytes.TrimRight(out, "\n")
	lines := bytes.Split(out, []byte("\n"))
	if len(lines) != n {
		t.Fatalf("expected %d lines, got %d", n, len(lines))
	}

	seen := make(map[string]struct{}, n)
	for _, line := range lines {
		line = bytes.TrimSpace(line)
		if len(line) == 0 {
			t.Fatalf("unexpected empty line")
		}
		var m map[string]any
		if err := json.Unmarshal(line, &m); err != nil {
			t.Fatalf("json unmarshal failed: %v (line=%q)", err, string(line))
		}
		msg, _ := m["msg"].(string)
		if msg == "" {
			t.Fatalf("expected msg in record")
		}
		seen[msg] = struct{}{}
	}
	if len(seen) != n {
		t.Fatalf("expected %d unique msgs, got %d", n, len(seen))
	}
}

package logger

import (
	"bytes"
	"sync"
	"testing"
	"time"
)

type captureWriter struct {
	mu     sync.Mutex
	chunks [][]byte
}

func (w *captureWriter) Write(p []byte) (int, error) {
	cp := append([]byte(nil), p...)
	w.mu.Lock()
	w.chunks = append(w.chunks, cp)
	w.mu.Unlock()
	return len(p), nil
}

func (w *captureWriter) Joined() []byte {
	w.mu.Lock()
	defer w.mu.Unlock()
	return bytes.Join(w.chunks, nil)
}

func (w *captureWriter) Lines() [][]byte {
	w.mu.Lock()
	defer w.mu.Unlock()
	lines := make([][]byte, 0, len(w.chunks))
	for _, c := range w.chunks {
		lines = append(lines, append([]byte(nil), c...))
	}
	return lines
}

func setTimeNow(t *testing.T, fn func() time.Time) {
	old := timeNow
	timeNow = fn
	t.Cleanup(func() { timeNow = old })
}

func setExitFunc(t *testing.T, fn func(code int)) {
	old := exitFunc
	exitFunc = fn
	t.Cleanup(func() { exitFunc = old })
}

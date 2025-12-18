package logger

import (
	"bytes"
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	otellog "go.opentelemetry.io/otel/log"
	logglobal "go.opentelemetry.io/otel/log/global"
	lognoop "go.opentelemetry.io/otel/log/noop"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	oteltrace "go.opentelemetry.io/otel/trace"
)

type failingWriter struct {
	err error
}

func (w failingWriter) Write(p []byte) (int, error) {
	_ = p
	return 0, w.err
}

type captureExporter struct {
	mu      sync.Mutex
	records []sdklog.Record

	exportErr   error
	panicExport bool

	forceFlushErr error
	shutdownErr   error
}

func (e *captureExporter) Export(ctx context.Context, records []sdklog.Record) error {
	_ = ctx
	if e.panicExport {
		panic("boom")
	}
	if e.exportErr != nil {
		return e.exportErr
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, r := range records {
		e.records = append(e.records, r.Clone())
	}
	return nil
}

func (e *captureExporter) Shutdown(ctx context.Context) error {
	_ = ctx
	return e.shutdownErr
}

func (e *captureExporter) ForceFlush(ctx context.Context) error {
	_ = ctx
	return e.forceFlushErr
}

func (e *captureExporter) snapshot() []sdklog.Record {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := make([]sdklog.Record, len(e.records))
	copy(out, e.records)
	return out
}

type recursionExporter struct {
	mu     sync.Mutex
	logger *Logger
	calls  int
}

func (e *recursionExporter) Export(ctx context.Context, records []sdklog.Record) error {
	_ = records
	e.mu.Lock()
	e.calls++
	calls := e.calls
	l := e.logger
	e.mu.Unlock()

	if calls == 1 && l != nil {
		l.InfoCtx(ctx, "inner")
	}
	return nil
}

func (e *recursionExporter) Shutdown(ctx context.Context) error {
	_ = ctx
	return nil
}

func (e *recursionExporter) ForceFlush(ctx context.Context) error {
	_ = ctx
	return nil
}

func (e *recursionExporter) callsCount() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.calls
}

func withTestOTelLogProvider(t *testing.T, exporter sdklog.Exporter) {
	prev := logglobal.GetLoggerProvider()
	lp := sdklog.NewLoggerProvider(sdklog.WithProcessor(sdklog.NewSimpleProcessor(exporter)))
	logglobal.SetLoggerProvider(lp)

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
		defer cancel()
		_ = lp.Shutdown(ctx)
		logglobal.SetLoggerProvider(prev)
	})
}

func TestOTelLogsEmit_ExporterError_DoesNotAffectStdout(t *testing.T) {
	exporter := &captureExporter{exportErr: errors.New("export failed")}
	withTestOTelLogProvider(t, exporter)

	var buf bytes.Buffer
	l := New(Config{Writer: &buf, OTel: OTelConfig{ServiceName: "svc"}})
	if l == nil || l.c == nil {
		t.Fatalf("expected logger")
	}
	l.c.otelLogsAcquired = true

	l.Info("hello")
	if buf.Len() == 0 {
		t.Fatalf("expected stdout output")
	}
	if got := exporter.snapshot(); len(got) != 0 {
		// exporter returns error before recording
		t.Fatalf("expected 0 exported records, got %d", len(got))
	}
}

func TestOTelLogsEmit_Mapping_BodyTimestampAttrs(t *testing.T) {
	exporter := &captureExporter{}
	withTestOTelLogProvider(t, exporter)

	ts := time.Date(2025, 1, 2, 3, 4, 5, 6, time.UTC)
	record := map[string]any{
		"time":     int64(123),
		"timeh":    "2025-01-02T03:04:05.006Z",
		"level":    "INFO",
		"msg":      "hello",
		"trace_id": "deadbeef",
		"span_id":  "cafebabe",
		"producer": "p",
		"k":        "v",
		"n":        int64(42),
		"b":        true,
	}

	emitOTelLog(context.Background(), LevelInfo, record, ts, "svc")

	recs := exporter.snapshot()
	if len(recs) != 1 {
		t.Fatalf("expected 1 exported record, got %d", len(recs))
	}

	r := recs[0]
	if r.Timestamp() != ts {
		t.Fatalf("expected timestamp %v, got %v", ts, r.Timestamp())
	}
	if got := r.Body().AsString(); got != "hello" {
		t.Fatalf("expected body %q, got %q", "hello", got)
	}

	attrs := make(map[string]otellog.Value, r.AttributesLen())
	r.WalkAttributes(func(kv otellog.KeyValue) bool {
		attrs[kv.Key] = kv.Value
		return true
	})

	if got := attrs["producer"].AsString(); got != "p" {
		t.Fatalf("expected producer attr %q, got %q", "p", got)
	}
	if got := attrs["k"].AsString(); got != "v" {
		t.Fatalf("expected k attr %q, got %q", "v", got)
	}
	if got := attrs["n"].AsInt64(); got != 42 {
		t.Fatalf("expected n attr %d, got %d", 42, got)
	}
	if got := attrs["b"].AsBool(); got != true {
		t.Fatalf("expected b attr %v, got %v", true, got)
	}

	for _, k := range []string{"time", "timeh", "level", "msg", "trace_id", "span_id"} {
		if _, ok := attrs[k]; ok {
			t.Fatalf("did not expect %q in attrs", k)
		}
	}
}

func TestOTelLogsEmit_ExporterPanic_DoesNotAffectStdout(t *testing.T) {
	exporter := &captureExporter{panicExport: true}
	withTestOTelLogProvider(t, exporter)

	var buf bytes.Buffer
	l := New(Config{Writer: &buf, OTel: OTelConfig{ServiceName: "svc"}})
	if l == nil || l.c == nil {
		t.Fatalf("expected logger")
	}
	l.c.otelLogsAcquired = true

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("logger panicked: %v", r)
		}
	}()

	l.Info("hello")
	if buf.Len() == 0 {
		t.Fatalf("expected stdout output")
	}
}

func TestOTelSeverity_MappingTable(t *testing.T) {
	tt := []struct {
		level Level
		want  otellog.Severity
	}{
		{LevelTrace, otellog.SeverityTrace1},
		{LevelDebug, otellog.SeverityDebug1},
		{LevelInfo, otellog.SeverityInfo1},
		{LevelWarn, otellog.SeverityWarn1},
		{LevelError, otellog.SeverityError1},
		{LevelFatal, otellog.SeverityFatal1},
		{LevelUnset, otellog.SeverityUndefined},
	}

	for _, tc := range tt {
		if got := otelSeverity(tc.level); got != tc.want {
			t.Fatalf("level %v: expected %v, got %v", tc.level, tc.want, got)
		}
	}
}

func TestOTelLogsEmit_SetsSeverity_AndSeverityText(t *testing.T) {
	exporter := &captureExporter{}
	withTestOTelLogProvider(t, exporter)

	tt := []Level{LevelTrace, LevelDebug, LevelInfo, LevelWarn, LevelError, LevelFatal}
	for _, level := range tt {
		record := map[string]any{"msg": "hello"}
		emitOTelLog(context.Background(), level, record, time.Now(), "svc")
	}

	recs := exporter.snapshot()
	if len(recs) != len(tt) {
		t.Fatalf("expected %d exported records, got %d", len(tt), len(recs))
	}

	for i, level := range tt {
		wantSev := otelSeverity(level)
		if recs[i].Severity() != wantSev {
			t.Fatalf("level %v: expected severity %v, got %v", level, wantSev, recs[i].Severity())
		}
		if recs[i].SeverityText() != level.String() {
			t.Fatalf("level %v: expected severityText %q, got %q", level, level.String(), recs[i].SeverityText())
		}
	}
}

func TestOTelLogsEmit_WriterError_SkipsOTelEmit(t *testing.T) {
	exporter := &captureExporter{}
	withTestOTelLogProvider(t, exporter)

	l := New(Config{Writer: failingWriter{err: errors.New("write failed")}, OTel: OTelConfig{ServiceName: "svc"}})
	if l == nil || l.c == nil {
		t.Fatalf("expected logger")
	}
	l.c.otelLogsAcquired = true

	l.Info("hello")
	if got := exporter.snapshot(); len(got) != 0 {
		t.Fatalf("expected no OTel logs if stdout write fails, got %d", len(got))
	}
}

func TestOTelLogsEmit_AntiRecursionGuard_SuppressesReentry(t *testing.T) {
	exporter := &captureExporter{}
	withTestOTelLogProvider(t, exporter)

	var buf bytes.Buffer
	l := New(Config{Writer: &buf, OTel: OTelConfig{ServiceName: "svc"}})
	if l == nil || l.c == nil {
		t.Fatalf("expected logger")
	}
	l.c.otelLogsAcquired = true

	ctx := withIgnoreOTelLogs(context.Background())
	l.InfoCtx(ctx, "hello")
	if buf.Len() == 0 {
		t.Fatalf("expected stdout output")
	}

	if got := exporter.snapshot(); len(got) != 0 {
		t.Fatalf("expected recursion-guarded context to suppress OTel emit")
	}
}

func TestOTelLogsEmit_AntiRecursion_ExporterLogsInsideExport(t *testing.T) {
	exporter := &recursionExporter{}
	withTestOTelLogProvider(t, exporter)

	var buf bytes.Buffer
	l := New(Config{Writer: &buf, OTel: OTelConfig{ServiceName: "svc"}})
	if l == nil || l.c == nil {
		t.Fatalf("expected logger")
	}
	l.c.otelLogsAcquired = true

	exporter.mu.Lock()
	exporter.logger = l
	exporter.mu.Unlock()

	l.Info("outer")

	if got := exporter.callsCount(); got != 1 {
		t.Fatalf("expected exporter to be called once (no re-entry), got %d", got)
	}
	if buf.Len() == 0 {
		t.Fatalf("expected stdout output")
	}
}

func TestOTelLogsEmit_TraceCorrelation_UsesContextSpan(t *testing.T) {
	exporter := &captureExporter{}
	withTestOTelLogProvider(t, exporter)

	_, _ = withTestTracerProvider(t)

	var buf bytes.Buffer
	l := New(Config{Writer: &buf, OTel: OTelConfig{ServiceName: "svc"}})
	if l == nil || l.c == nil {
		t.Fatalf("expected logger")
	}
	l.c.otelLogsAcquired = true

	ctx, span := l.StartSpan(context.Background(), "op")
	defer span.End()

	l.InfoCtx(ctx, "hello")
	if buf.Len() == 0 {
		t.Fatalf("expected stdout output")
	}

	recs := exporter.snapshot()
	if len(recs) != 1 {
		t.Fatalf("expected 1 exported record, got %d", len(recs))
	}

	sc := oteltrace.SpanContextFromContext(ctx)
	if recs[0].TraceID() != sc.TraceID() {
		t.Fatalf("trace id mismatch")
	}
	if recs[0].SpanID() != sc.SpanID() {
		t.Fatalf("span id mismatch")
	}
	if recs[0].TraceFlags() != sc.TraceFlags() {
		t.Fatalf("trace flags mismatch")
	}
}

func TestOTelLogsEmit_ConcurrentLogging_NoPanic_AndExportsSome(t *testing.T) {
	exporter := &captureExporter{}
	withTestOTelLogProvider(t, exporter)

	var buf bytes.Buffer
	l := New(Config{Writer: &buf, Level: LevelTrace, OTel: OTelConfig{ServiceName: "svc"}})
	if l == nil || l.c == nil {
		t.Fatalf("expected logger")
	}
	l.c.otelLogsAcquired = true

	const n = 50
	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			l.Info("hello")
		}()
	}
	wg.Wait()

	if buf.Len() == 0 {
		t.Fatalf("expected stdout output")
	}
	recs := exporter.snapshot()
	if len(recs) == 0 {
		t.Fatalf("expected some exported records")
	}
}

func TestOTelLogsEmit_DefaultProvider_NoPanic(t *testing.T) {
	prev := logglobal.GetLoggerProvider()
	logglobal.SetLoggerProvider(lognoop.NewLoggerProvider())
	t.Cleanup(func() { logglobal.SetLoggerProvider(prev) })

	var buf bytes.Buffer
	l := New(Config{Writer: &buf})
	if l == nil || l.c == nil {
		t.Fatalf("expected logger")
	}
	l.c.otelLogsAcquired = true

	l.Info("hello")
	if buf.Len() == 0 {
		t.Fatalf("expected stdout output")
	}
}

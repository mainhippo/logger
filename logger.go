package logger

import (
	"context"
	"errors"
	"io"
	"sync"
	"sync/atomic"
	"time"
)

type Logger struct {
	c      *core
	fields map[string]any
}

type core struct {
	writer            io.Writer
	format            Format
	loc               *time.Location
	producer          any
	otelServiceName   string
	otelAcquired      bool
	otelLogsAcquired  bool
	fatalFlushTimeout time.Duration
	closed            atomic.Bool

	mu    sync.Mutex
	level atomic.Int32
}

func New(cfg Config) *Logger {
	cfg = normalizeConfig(cfg)
	acquired := initOTel(cfg.OTel)
	logsAcquired := initOTelLogs(cfg.OTel)

	c := &core{
		writer:            cfg.Writer,
		format:            cfg.Format,
		loc:               cfg.TimeLocation,
		producer:          cfg.Producer,
		otelServiceName:   cfg.OTel.ServiceName,
		otelAcquired:      acquired,
		otelLogsAcquired:  logsAcquired,
		fatalFlushTimeout: cfg.OTel.FatalFlushTimeout,
	}
	c.level.Store(int32(cfg.Level))

	return &Logger{c: c}
}

func (l *Logger) WithField(key string, val any) *Logger {
	if l == nil || l.c == nil {
		return New(Config{}).WithField(key, val)
	}
	if key == "" || isReservedKey(key) {
		return l
	}

	nf := make(map[string]any, len(l.fields)+1)
	for k, v := range l.fields {
		nf[k] = v
	}
	nf[key] = val

	return &Logger{c: l.c, fields: nf}
}

func (l *Logger) WithFields(fields map[string]any) *Logger {
	if l == nil || l.c == nil {
		return New(Config{}).WithFields(fields)
	}
	if len(fields) == 0 {
		return l
	}

	nf := make(map[string]any, len(l.fields)+len(fields))
	for k, v := range l.fields {
		nf[k] = v
	}
	for k, v := range fields {
		if k == "" || isReservedKey(k) {
			continue
		}
		nf[k] = v
	}

	return &Logger{c: l.c, fields: nf}
}

func (l *Logger) SetLevel(level Level) {
	if l == nil || l.c == nil {
		return
	}
	if !level.valid() {
		level = LevelInfo
	}
	l.c.level.Store(int32(level))
}

func (l *Logger) GetLevel() Level {
	if l == nil || l.c == nil {
		return LevelInfo
	}
	level := Level(l.c.level.Load())
	if !level.valid() {
		return LevelInfo
	}
	return level
}

func (l *Logger) Trace(msg string) { l.log(context.Background(), LevelTrace, msg, false) }
func (l *Logger) Debug(msg string) { l.log(context.Background(), LevelDebug, msg, false) }
func (l *Logger) Info(msg string)  { l.log(context.Background(), LevelInfo, msg, false) }
func (l *Logger) Warn(msg string)  { l.log(context.Background(), LevelWarn, msg, false) }
func (l *Logger) Error(msg string) { l.log(context.Background(), LevelError, msg, false) }
func (l *Logger) Fatal(msg string) {
	l.log(context.Background(), LevelFatal, msg, true)
	l.fatalFlush()
	exitFunc(1)
}

func (l *Logger) TraceCtx(ctx context.Context, msg string) { l.log(ctx, LevelTrace, msg, false) }
func (l *Logger) DebugCtx(ctx context.Context, msg string) { l.log(ctx, LevelDebug, msg, false) }
func (l *Logger) InfoCtx(ctx context.Context, msg string)  { l.log(ctx, LevelInfo, msg, false) }
func (l *Logger) WarnCtx(ctx context.Context, msg string)  { l.log(ctx, LevelWarn, msg, false) }
func (l *Logger) ErrorCtx(ctx context.Context, msg string) { l.log(ctx, LevelError, msg, false) }
func (l *Logger) FatalCtx(ctx context.Context, msg string) {
	l.log(ctx, LevelFatal, msg, true)
	l.fatalFlush()
	exitFunc(1)
}

func (l *Logger) Close(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if l == nil || l.c == nil {
		return nil
	}
	if !l.c.closed.CompareAndSwap(false, true) {
		return nil
	}
	var logsErr error
	if l.c.otelLogsAcquired {
		logsErr = shutdownOTelLogs(ctx)
	}
	var tracesErr error
	if l.c.otelAcquired {
		tracesErr = shutdownOTel(ctx)
	}
	return errors.Join(logsErr, tracesErr)
}

func (l *Logger) fatalFlush() {
	if l == nil || l.c == nil {
		return
	}
	timeout := l.c.fatalFlushTimeout
	if timeout <= 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	_ = l.Close(ctx)
}

func (l *Logger) log(ctx context.Context, level Level, msg string, force bool) {
	if ctx == nil {
		ctx = context.Background()
	}
	if l == nil || l.c == nil {
		return
	}
	if !force && !l.enabled(level) {
		return
	}

	record, now := l.buildRecord(ctx, level, msg)
	line := l.encode(record)
	err := l.writeLine(line)
	if err == nil && l.c.otelLogsAcquired && !ignoreOTelLogs(ctx) {
		emitOTelLog(ctx, level, record, now, l.c.otelServiceName)
	}
}

func (l *Logger) enabled(level Level) bool {
	if level == LevelFatal {
		return true
	}
	threshold := Level(l.c.level.Load())
	if !threshold.valid() {
		threshold = LevelInfo
	}
	return level >= threshold
}

func (l *Logger) encode(record map[string]any) []byte {
	if l.c.format == FormatJSON {
		return encodeJSON(record)
	}
	return encodeText(record)
}

func (l *Logger) writeLine(line []byte) error {
	if l == nil || l.c == nil {
		return nil
	}
	buf := make([]byte, 0, len(line)+1)
	buf = append(buf, line...)
	buf = append(buf, '\n')

	l.c.mu.Lock()
	_, err := l.c.writer.Write(buf)
	l.c.mu.Unlock()
	return err
}

func (l *Logger) buildRecord(ctx context.Context, level Level, msg string) (map[string]any, time.Time) {
	now := timeNow()

	record := make(map[string]any, len(l.fields)+7)
	for k, v := range l.fields {
		if isReservedKey(k) {
			continue
		}
		record[k] = v
	}

	record["time"] = now.UTC().UnixMilli()
	record["timeh"] = now.In(l.c.loc).Format("2006-01-02T15:04:05.000-07:00")
	record["level"] = level.String()
	record["msg"] = msg

	if pv, ok := record["producer"]; ok {
		record["producer"] = stringifyProducer(pv)
	} else {
		record["producer"] = l.fallbackProducer()
	}

	if traceID, spanID, ok := extractTraceSpanIDs(ctx); ok {
		record["trace_id"] = traceID
		record["span_id"] = spanID
	}

	return record, now
}

func (l *Logger) fallbackProducer() string {
	if l.c.producer != nil {
		return stringifyProducer(l.c.producer)
	}
	if l.c.otelServiceName != "" {
		return l.c.otelServiceName
	}
	return "unknown"
}

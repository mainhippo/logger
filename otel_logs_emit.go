package logger

import (
	"context"
	"fmt"
	"strings"
	"time"

	otellog "go.opentelemetry.io/otel/log"
	logglobal "go.opentelemetry.io/otel/log/global"
)

type otelLogsIgnoreKey struct{}

func ignoreOTelLogs(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	v := ctx.Value(otelLogsIgnoreKey{})
	b, _ := v.(bool)
	return b
}

func withIgnoreOTelLogs(ctx context.Context) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, otelLogsIgnoreKey{}, true)
}

func emitOTelLog(ctx context.Context, level Level, record map[string]any, ts time.Time, serviceName string) {
	defer func() { _ = recover() }()
	if ctx == nil {
		ctx = context.Background()
	}
	if record == nil {
		return
	}

	loggerName := strings.TrimSpace(serviceName)
	if loggerName == "" {
		loggerName = otelTracerNameFallback
	}

	sev := otelSeverity(level)
	l := logglobal.Logger(loggerName)
	if !l.Enabled(ctx, otellog.EnabledParameters{Severity: sev}) {
		return
	}

	var r otellog.Record
	r.SetTimestamp(ts)
	r.SetSeverity(sev)
	r.SetSeverityText(level.String())
	if msg, ok := record["msg"].(string); ok {
		r.SetBody(otellog.StringValue(msg))
	} else {
		r.SetBody(otellog.StringValue(""))
	}

	attrs := make([]otellog.KeyValue, 0, len(record))
	for k, v := range record {
		if k == "" {
			continue
		}
		switch k {
		case "time", "timeh", "level", "msg", "trace_id", "span_id":
			continue
		}
		if kv, ok := anyToOTelLogKeyValue(k, v); ok {
			attrs = append(attrs, kv)
		}
	}
	if len(attrs) != 0 {
		r.AddAttributes(attrs...)
	}

	l.Emit(withIgnoreOTelLogs(ctx), r)
}

func otelSeverity(level Level) otellog.Severity {
	switch level {
	case LevelTrace:
		return otellog.SeverityTrace1
	case LevelDebug:
		return otellog.SeverityDebug1
	case LevelInfo:
		return otellog.SeverityInfo1
	case LevelWarn:
		return otellog.SeverityWarn1
	case LevelError:
		return otellog.SeverityError1
	case LevelFatal:
		return otellog.SeverityFatal1
	default:
		return otellog.SeverityUndefined
	}
}

func anyToOTelLogKeyValue(key string, v any) (otellog.KeyValue, bool) {
	const maxInt64 = uint64(^uint64(0) >> 1)

	switch x := v.(type) {
	case string:
		return otellog.String(key, x), true
	case bool:
		return otellog.Bool(key, x), true
	case int:
		return otellog.Int64(key, int64(x)), true
	case int8:
		return otellog.Int64(key, int64(x)), true
	case int16:
		return otellog.Int64(key, int64(x)), true
	case int32:
		return otellog.Int64(key, int64(x)), true
	case int64:
		return otellog.Int64(key, x), true
	case uint:
		if uint64(x) > maxInt64 {
			return otellog.String(key, fmt.Sprintf("%d", x)), true
		}
		return otellog.Int64(key, int64(x)), true
	case uint8:
		return otellog.Int64(key, int64(x)), true
	case uint16:
		return otellog.Int64(key, int64(x)), true
	case uint32:
		return otellog.Int64(key, int64(x)), true
	case uint64:
		if x > maxInt64 {
			return otellog.String(key, fmt.Sprintf("%d", x)), true
		}
		return otellog.Int64(key, int64(x)), true
	case float32:
		return otellog.Float64(key, float64(x)), true
	case float64:
		return otellog.Float64(key, x), true
	case []byte:
		return otellog.Bytes(key, x), true
	case []string:
		vals := make([]otellog.Value, 0, len(x))
		for _, s := range x {
			vals = append(vals, otellog.StringValue(s))
		}
		return otellog.Slice(key, vals...), true
	case []bool:
		vals := make([]otellog.Value, 0, len(x))
		for _, b := range x {
			vals = append(vals, otellog.BoolValue(b))
		}
		return otellog.Slice(key, vals...), true
	case []int:
		vals := make([]otellog.Value, 0, len(x))
		for _, n := range x {
			vals = append(vals, otellog.Int64Value(int64(n)))
		}
		return otellog.Slice(key, vals...), true
	case []int64:
		vals := make([]otellog.Value, 0, len(x))
		for _, n := range x {
			vals = append(vals, otellog.Int64Value(n))
		}
		return otellog.Slice(key, vals...), true
	case []float64:
		vals := make([]otellog.Value, 0, len(x))
		for _, f := range x {
			vals = append(vals, otellog.Float64Value(f))
		}
		return otellog.Slice(key, vals...), true
	case error:
		return otellog.String(key, safeErrorString(x)), true
	case time.Time:
		return otellog.String(key, x.UTC().Format(time.RFC3339Nano)), true
	case fmt.Stringer:
		if s, ok := safeStringer(x); ok {
			return otellog.String(key, s), true
		}
		return otellog.KeyValue{}, false
	default:
		return otellog.String(key, typeString(v)), true
	}
}

package logger

import (
	"context"
	"fmt"
	"strings"
	"sync/atomic"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	oteltrace "go.opentelemetry.io/otel/trace"
)

const otelTracerNameFallback = "logger"

type SpanField struct {
	Key   string
	Value any
}

type Span struct {
	span  oteltrace.Span
	ended atomic.Bool
}

func (s *Span) End() {
	if s == nil || s.span == nil {
		return
	}
	if !s.ended.CompareAndSwap(false, true) {
		return
	}
	s.span.End()
}
func (s *Span) EndError(err error) {
	if s == nil || s.span == nil {
		return
	}
	if err == nil {
		s.End()
		return
	}
	if !s.ended.CompareAndSwap(false, true) {
		return
	}

	s.span.SetStatus(codes.Error, safeErrorString(err))
	safeRecordError(s.span, err)
	s.span.End()
}

func (l *Logger) StartSpan(ctx context.Context, name string, fields ...SpanField) (context.Context, *Span) {
	if ctx == nil {
		ctx = context.Background()
	}
	if l == nil || l.c == nil {
		ctx2, s := otel.Tracer(otelTracerNameFallback).Start(ctx, name)
		return ctx2, &Span{span: s}
	}

	tracerName := otelTracerNameFallback
	if n := strings.TrimSpace(l.c.otelServiceName); n != "" {
		tracerName = n
	}

	attrs := spanFieldsToAttributes(fields)
	if len(attrs) == 0 {
		ctx2, s := otel.Tracer(tracerName).Start(ctx, name)
		return ctx2, &Span{span: s}
	}

	ctx2, s := otel.Tracer(tracerName).Start(ctx, name, oteltrace.WithAttributes(attrs...))
	return ctx2, &Span{span: s}
}

func spanFieldsToAttributes(fields []SpanField) []attribute.KeyValue {
	if len(fields) == 0 {
		return nil
	}

	attrs := make([]attribute.KeyValue, 0, len(fields))
	for _, f := range fields {
		if f.Key == "" {
			continue
		}
		if kv, ok := spanFieldToAttribute(f); ok {
			attrs = append(attrs, kv)
		}
	}
	return attrs
}

func spanFieldToAttribute(f SpanField) (attribute.KeyValue, bool) {
	const maxInt64 = uint64(^uint64(0) >> 1)

	switch v := f.Value.(type) {
	case string:
		return attribute.String(f.Key, v), true
	case bool:
		return attribute.Bool(f.Key, v), true
	case int:
		return attribute.Int64(f.Key, int64(v)), true
	case int8:
		return attribute.Int64(f.Key, int64(v)), true
	case int16:
		return attribute.Int64(f.Key, int64(v)), true
	case int32:
		return attribute.Int64(f.Key, int64(v)), true
	case int64:
		return attribute.Int64(f.Key, v), true
	case uint:
		if uint64(v) > maxInt64 {
			return attribute.String(f.Key, fmt.Sprintf("%d", v)), true
		}
		return attribute.Int64(f.Key, int64(v)), true
	case uint8:
		return attribute.Int64(f.Key, int64(v)), true
	case uint16:
		return attribute.Int64(f.Key, int64(v)), true
	case uint32:
		return attribute.Int64(f.Key, int64(v)), true
	case uint64:
		if v > maxInt64 {
			return attribute.String(f.Key, fmt.Sprintf("%d", v)), true
		}
		return attribute.Int64(f.Key, int64(v)), true
	case float32:
		return attribute.Float64(f.Key, float64(v)), true
	case float64:
		return attribute.Float64(f.Key, v), true
	case []string:
		return attribute.StringSlice(f.Key, v), true
	case []bool:
		return attribute.BoolSlice(f.Key, v), true
	case []int:
		vv := make([]int64, 0, len(v))
		for _, x := range v {
			vv = append(vv, int64(x))
		}
		return attribute.Int64Slice(f.Key, vv), true
	case []int64:
		return attribute.Int64Slice(f.Key, v), true
	case []float64:
		return attribute.Float64Slice(f.Key, v), true
	case fmt.Stringer:
		if s, ok := safeStringer(v); ok {
			return attribute.String(f.Key, s), true
		}
		return attribute.KeyValue{}, false
	default:
		return attribute.KeyValue{}, false
	}
}

func safeStringer(s fmt.Stringer) (str string, ok bool) {
	defer func() {
		if recover() != nil {
			str = ""
			ok = false
		}
	}()
	return s.String(), true
}

func safeErrorString(err error) (str string) {
	if err == nil {
		return ""
	}
	defer func() {
		if recover() != nil {
			str = ""
		}
	}()
	return err.Error()
}

func safeRecordError(span oteltrace.Span, err error) {
	if span == nil || err == nil {
		return
	}
	defer func() { _ = recover() }()
	span.RecordError(err)
}

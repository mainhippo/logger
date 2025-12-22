package logger

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	sdkresource "go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
	"go.opentelemetry.io/otel/trace"
)

var (
	otelInitTimeout        = 3 * time.Second
	otelHTTPClientTimeout  = 3 * time.Second
	otelBatchTimeout       = 5 * time.Second
	otelBatchExportTimeout = 3 * time.Second
	otelMaxQueueSize       = 2048
	otelMaxExportBatchSize = 512
)

var otelInitState atomic.Int32

var otelRefCount atomic.Int32

var otelTracerProvider atomic.Pointer[sdktrace.TracerProvider]
var otelShutdownState atomic.Int32

func resolveTracesBatchTimeout(cfg OTelConfig) time.Duration {
	if cfg.TracesBatchTimeout > 0 {
		return cfg.TracesBatchTimeout
	}
	return otelBatchTimeout
}

func resolveTracesBatchExportTimeout(cfg OTelConfig) time.Duration {
	if cfg.TracesBatchExportTimeout > 0 {
		return cfg.TracesBatchExportTimeout
	}
	return otelBatchExportTimeout
}

func resolveTracesMaxQueueSize(cfg OTelConfig) int {
	if cfg.TracesMaxQueueSize > 0 {
		return cfg.TracesMaxQueueSize
	}
	return otelMaxQueueSize
}

func resolveTracesMaxExportBatchSize(cfg OTelConfig) int {
	if cfg.TracesMaxExportBatchSize > 0 {
		return cfg.TracesMaxExportBatchSize
	}
	return otelMaxExportBatchSize
}

func initOTel(cfg OTelConfig) (acquired bool) {
	if !cfg.Enabled || !cfg.ExportTraces {
		return false
	}

	for {
		if otelShutdownState.Load() == 1 {
			time.Sleep(1 * time.Millisecond)
			continue
		}

		st := otelInitState.Load()
		switch st {
		case 2:
			tp := otelTracerProvider.Load()
			if tp == nil {
				otelInitState.CompareAndSwap(2, 0)
				continue
			}
			otelRefCount.Add(1)
			return true
		case 1:
			time.Sleep(1 * time.Millisecond)
			continue
		case 0:
			if !otelInitState.CompareAndSwap(0, 1) {
				continue
			}

			tp, err := newOTelTracerProvider(cfg)
			if err != nil || tp == nil {
				otelTracerProvider.Store(nil)
				otelInitState.Store(0)
				return false
			}
			otel.SetTracerProvider(tp)
			otelTracerProvider.Store(tp)
			otelShutdownState.Store(0)
			otelInitState.Store(2)
			otelRefCount.Add(1)
			return true
		default:
			otelInitState.Store(0)
		}
	}
}

func shutdownOTel(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}

	if otelRefCount.Add(-1) > 0 {
		return nil
	}
	otelRefCount.Store(0)

	tp := otelTracerProvider.Load()
	if tp == nil {
		otelInitState.Store(0)
		otelShutdownState.Store(0)
		otel.SetTracerProvider(trace.NewNoopTracerProvider())
		return nil
	}
	if !otelShutdownState.CompareAndSwap(0, 1) {
		return nil
	}

	flushErr := tp.ForceFlush(ctx)
	shutdownErr := tp.Shutdown(ctx)
	err := errors.Join(flushErr, shutdownErr)
	otelTracerProvider.Store(nil)
	otel.SetTracerProvider(trace.NewNoopTracerProvider())
	otelShutdownState.Store(0)
	otelInitState.Store(0)
	return err
}

func newOTelTracerProvider(cfg OTelConfig) (*sdktrace.TracerProvider, error) {
	if !cfg.Enabled || !cfg.ExportTraces {
		return nil, nil
	}

	r := otelResource(cfg)

	exporter, err := newOTLPHTTPTraceExporter(cfg)
	if err != nil {
		return nil, err
	}

	processorType := cfg.TracesProcessor
	if !processorType.valid() {
		processorType = OTelTracesProcessorBatch
	}

	var processor sdktrace.SpanProcessor
	switch processorType {
	case OTelTracesProcessorSimple:
		processor = sdktrace.NewSimpleSpanProcessor(exporter)
	case OTelTracesProcessorBatch:
		fallthrough
	default:
		queueSize := resolveTracesMaxQueueSize(cfg)
		batchSize := resolveTracesMaxExportBatchSize(cfg)
		if batchSize > queueSize {
			batchSize = queueSize
		}
		processor = sdktrace.NewBatchSpanProcessor(
			exporter,
			sdktrace.WithBatchTimeout(resolveTracesBatchTimeout(cfg)),
			sdktrace.WithExportTimeout(resolveTracesBatchExportTimeout(cfg)),
			sdktrace.WithMaxQueueSize(queueSize),
			sdktrace.WithMaxExportBatchSize(batchSize),
		)
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithSpanProcessor(processor),
		sdktrace.WithResource(r),
	)

	return tp, nil
}

func otelResource(cfg OTelConfig) *sdkresource.Resource {
	attrs := make([]attribute.KeyValue, 0, 2)
	attrs = append(attrs, semconv.ServiceNameKey.String(cfg.ServiceName))
	if hn := strings.TrimSpace(cfg.HostName); hn != "" {
		attrs = append(attrs, semconv.HostNameKey.String(hn))
	}
	return sdkresource.NewSchemaless(attrs...)
}

func newOTLPHTTPTraceExporter(cfg OTelConfig) (sdktrace.SpanExporter, error) {
	opts, err := otlpHTTPOptions(cfg)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), otelInitTimeout)
	defer cancel()

	return otlptracehttp.New(ctx, opts...)
}

func otlpHTTPOptions(cfg OTelConfig) ([]otlptracehttp.Option, error) {
	endpoint := strings.TrimSpace(cfg.Endpoint)
	if endpoint == "" {
		return nil, errors.New("otel endpoint is empty")
	}

	opts := make([]otlptracehttp.Option, 0, 6)

	if len(cfg.Headers) != 0 {
		opts = append(opts, otlptracehttp.WithHeaders(cfg.Headers))
	}

	opts = append(opts,
		otlptracehttp.WithRetry(otlptracehttp.RetryConfig{Enabled: false}),
		otlptracehttp.WithHTTPClient(&http.Client{Timeout: otelHTTPClientTimeout}),
	)

	if strings.Contains(endpoint, "://") {
		u, err := url.Parse(endpoint)
		if err != nil {
			return nil, err
		}
		if u.Host == "" {
			return nil, errors.New("otel endpoint host is empty")
		}

		opts = append(opts, otlptracehttp.WithEndpoint(u.Host))
		if u.Scheme == "http" {
			opts = append(opts, otlptracehttp.WithInsecure())
		}

		if p := strings.TrimSpace(u.EscapedPath()); p != "" && p != "/" {
			opts = append(opts, otlptracehttp.WithURLPath(p))
		}

		return opts, nil
	}

	opts = append(opts, otlptracehttp.WithEndpoint(endpoint), otlptracehttp.WithInsecure())
	return opts, nil
}

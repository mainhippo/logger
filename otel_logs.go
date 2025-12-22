package logger

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"time"

	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp"
	"go.opentelemetry.io/otel/log/global"
	lognoop "go.opentelemetry.io/otel/log/noop"
	sdklog "go.opentelemetry.io/otel/sdk/log"
)

var (
	otelLogsInitTimeout        = 3 * time.Second
	otelLogsHTTPClientTimeout  = 3 * time.Second
	otelLogsBatchTimeout       = 5 * time.Second
	otelLogsBatchExportTimeout = 3 * time.Second

	otelLogsMaxQueueSize       = 2048
	otelLogsExportMaxBatchSize = 512
	otelLogsExportBufferSize   = 1
)

var otelLogsInitState atomic.Int32
var otelLogsRefCount atomic.Int32
var otelLogsShutdownState atomic.Int32

var otelLoggerProvider atomic.Pointer[sdklog.LoggerProvider]

func resolveLogsBatchTimeout(cfg OTelConfig) time.Duration {
	if cfg.LogsBatchTimeout > 0 {
		return cfg.LogsBatchTimeout
	}
	return otelLogsBatchTimeout
}

func resolveLogsBatchExportTimeout(cfg OTelConfig) time.Duration {
	if cfg.LogsBatchExportTimeout > 0 {
		return cfg.LogsBatchExportTimeout
	}
	return otelLogsBatchExportTimeout
}

func initOTelLogs(cfg OTelConfig) (acquired bool) {
	if !cfg.Enabled || !cfg.ExportLogs {
		return false
	}

	for {
		if otelLogsShutdownState.Load() == 1 {
			time.Sleep(1 * time.Millisecond)
			continue
		}

		st := otelLogsInitState.Load()
		switch st {
		case 2:
			lp := otelLoggerProvider.Load()
			if lp == nil {
				otelLogsInitState.CompareAndSwap(2, 0)
				continue
			}
			otelLogsRefCount.Add(1)
			return true
		case 1:
			time.Sleep(1 * time.Millisecond)
			continue
		case 0:
			if !otelLogsInitState.CompareAndSwap(0, 1) {
				continue
			}

			lp, err := newOTelLoggerProvider(cfg)
			if err != nil || lp == nil {
				otelLoggerProvider.Store(nil)
				otelLogsInitState.Store(0)
				return false
			}

			global.SetLoggerProvider(lp)
			otelLoggerProvider.Store(lp)
			otelLogsShutdownState.Store(0)
			otelLogsInitState.Store(2)
			otelLogsRefCount.Add(1)
			return true
		default:
			otelLogsInitState.Store(0)
		}
	}
}

func shutdownOTelLogs(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}

	if otelLogsRefCount.Add(-1) > 0 {
		return nil
	}
	otelLogsRefCount.Store(0)

	lp := otelLoggerProvider.Load()
	if lp == nil {
		otelLogsInitState.Store(0)
		otelLogsShutdownState.Store(0)
		global.SetLoggerProvider(lognoop.NewLoggerProvider())
		return nil
	}
	if !otelLogsShutdownState.CompareAndSwap(0, 1) {
		return nil
	}

	flushErr := lp.ForceFlush(ctx)
	shutdownErr := lp.Shutdown(ctx)
	err := errors.Join(flushErr, shutdownErr)
	otelLoggerProvider.Store(nil)
	global.SetLoggerProvider(lognoop.NewLoggerProvider())
	otelLogsShutdownState.Store(0)
	otelLogsInitState.Store(0)
	return err
}

func newOTelLoggerProvider(cfg OTelConfig) (*sdklog.LoggerProvider, error) {
	if !cfg.Enabled || !cfg.ExportLogs {
		return nil, nil
	}

	r := otelResource(cfg)

	exporter, err := newOTLPHTTPLogExporter(cfg)
	if err != nil {
		return nil, err
	}

	processorType := cfg.LogsProcessor
	if !processorType.valid() {
		processorType = OTelLogsProcessorBatch
	}

	var processor sdklog.Processor
	switch processorType {
	case OTelLogsProcessorSimple:
		processor = sdklog.NewSimpleProcessor(exporter)
	case OTelLogsProcessorBatch:
		fallthrough
	default:
		processor = sdklog.NewBatchProcessor(
			exporter,
			sdklog.WithExportInterval(resolveLogsBatchTimeout(cfg)),
			sdklog.WithExportTimeout(resolveLogsBatchExportTimeout(cfg)),
			sdklog.WithMaxQueueSize(otelLogsMaxQueueSize),
			sdklog.WithExportMaxBatchSize(otelLogsExportMaxBatchSize),
			sdklog.WithExportBufferSize(otelLogsExportBufferSize),
		)
	}

	lp := sdklog.NewLoggerProvider(
		sdklog.WithProcessor(processor),
		sdklog.WithResource(r),
	)

	return lp, nil
}

func newOTLPHTTPLogExporter(cfg OTelConfig) (*otlploghttp.Exporter, error) {
	opts, err := otlpHTTPLogOptions(cfg)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), otelLogsInitTimeout)
	defer cancel()

	return otlploghttp.New(ctx, opts...)
}

func otlpHTTPLogOptions(cfg OTelConfig) ([]otlploghttp.Option, error) {
	endpoint := strings.TrimSpace(cfg.Endpoint)
	if endpoint == "" {
		return nil, errors.New("otel endpoint is empty")
	}

	opts := make([]otlploghttp.Option, 0, 8)

	if len(cfg.Headers) != 0 {
		opts = append(opts, otlploghttp.WithHeaders(cfg.Headers))
	}

	opts = append(opts,
		otlploghttp.WithRetry(otlploghttp.RetryConfig{Enabled: false}),
		otlploghttp.WithHTTPClient(&http.Client{Timeout: otelLogsHTTPClientTimeout}),
	)

	if strings.Contains(endpoint, "://") {
		u, err := url.Parse(endpoint)
		if err != nil {
			return nil, err
		}
		if u.Host == "" {
			return nil, errors.New("otel endpoint host is empty")
		}

		opts = append(opts, otlploghttp.WithEndpoint(u.Host))
		if u.Scheme == "http" {
			opts = append(opts, otlploghttp.WithInsecure())
		}

		if p := strings.TrimSpace(u.EscapedPath()); p != "" && p != "/" {
			opts = append(opts, otlploghttp.WithURLPath(p))
		}

		return opts, nil
	}

	opts = append(opts, otlploghttp.WithEndpoint(endpoint), otlploghttp.WithInsecure())
	return opts, nil
}

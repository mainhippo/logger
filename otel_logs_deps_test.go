package logger

import (
	"testing"

	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp"
	logglobal "go.opentelemetry.io/otel/log/global"
	sdklog "go.opentelemetry.io/otel/sdk/log"
)

func TestOTelLogsDepsCompile(t *testing.T) {
	_ = otlploghttp.New
	_ = logglobal.SetLoggerProvider
	_ = sdklog.NewLoggerProvider
}

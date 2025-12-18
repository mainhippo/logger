package logger

import (
	"io"
	"os"
	"strings"
	"time"
)

type Config struct {
	Level        Level
	Format       Format
	Writer       io.Writer
	TimeLocation *time.Location
	Producer     any
	OTel         OTelConfig
}

type OTelConfig struct {
	Enabled      bool
	Endpoint     string
	Headers      map[string]string
	ServiceName  string
	HostName     string
	ExportTraces bool
	ExportLogs   bool
}

func normalizeConfig(cfg Config) Config {
	if cfg.Writer == nil {
		cfg.Writer = os.Stdout
	}
	if cfg.TimeLocation == nil {
		cfg.TimeLocation = time.Local
	}
	if !cfg.Level.valid() {
		cfg.Level = LevelInfo
	}
	if !cfg.Format.valid() {
		cfg.Format = FormatText
	}
	if cfg.OTel.Enabled {
		cfg.OTel.Endpoint = strings.TrimSpace(cfg.OTel.Endpoint)
		cfg.OTel.ServiceName = strings.TrimSpace(cfg.OTel.ServiceName)
		if cfg.OTel.Endpoint == "" || cfg.OTel.ServiceName == "" {
			cfg.OTel.Enabled = false
			cfg.OTel.ExportTraces = false
			cfg.OTel.ExportLogs = false
		}
	} else {
		cfg.OTel.ExportTraces = false
		cfg.OTel.ExportLogs = false
	}
	return cfg
}

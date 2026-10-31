// Package config resolves server configuration from the environment.
//
// Every knob is an environment variable so the single static binary works
// with zero flags; see docs/explanation/specs/09 (config-as-code comes later).
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/apiversion"
)

// Limits mirror spec 02 "Limits & hardening" (PoC lessons, normative).
type Limits struct {
	// MaxBodyBytes caps a single upload request body (TESTORAMA_MAX_BODY MB, default 100).
	MaxBodyBytes int64
	// MaxFileBytes caps one file inside an upload (default 50 MB).
	MaxFileBytes int64
	// MaxMultipartParts caps multipart part count (default 20000).
	MaxMultipartParts int64
	// ZipBombFactor caps total uncompressed zip content as a multiple of MaxBodyBytes (default 10).
	ZipBombFactor int64
}

// Config is the resolved runtime configuration.
type Config struct {
	// Addr is the HTTP listen address (TESTORAMA_ADDR, default ":8080").
	Addr string
	// DBURL selects the database: sqlite://path or postgres://dsn (TESTORAMA_DB).
	DBURL string
	// StorageURL selects the storage backend: fs://dir or s3://bucket/prefix (TESTORAMA_STORAGE).
	StorageURL string
	// DiskCapRatio triggers the disk alarm when disk usage exceeds it (TESTORAMA_DISK_CAP, default 0.9).
	DiskCapRatio float64
	// AutoCreateProjects creates a project on first ingest (default true).
	AutoCreateProjects bool
	// HeartbeatTimeout auto-finishes live launches after this inactivity
	// (TESTORAMA_HEARTBEAT_TIMEOUT, default 15m; spec 05 finish detection).
	HeartbeatTimeout time.Duration
	// SweepInterval is the finisher + outbox-prune interval
	// (TESTORAMA_SWEEP_INTERVAL, default 30s).
	SweepInterval time.Duration
	// SSEPollInterval is the outbox tail / progress poll interval
	// (TESTORAMA_SSE_POLL, default 200ms).
	SSEPollInterval time.Duration
	// EventWindow is the event_outbox retention size (TESTORAMA_EVENT_WINDOW,
	// default 4096; spec 05 resume window).
	EventWindow int
	// ExportCapRows caps synchronous CSV export; beyond it exports go async
	// (TESTORAMA_EXPORT_CAP, default 100000; spec 04).
	ExportCapRows int
	// ExportJobTTL is the lifetime of an async export job, from creation to
	// eviction (TESTORAMA_EXPORT_TTL, default 15m; spec 04 export lifecycle).
	ExportJobTTL time.Duration
	// MaxExportJobs bounds live (created, not yet downloaded/expired) export
	// jobs; beyond it export requests get 429 guidance
	// (TESTORAMA_MAX_EXPORT_JOBS, default 2).
	MaxExportJobs int
	// APIVersion is the project-default API version (TESTORAMA_API_VERSION,
	// default "" = serve latest; spec 10 resolution order: header > key pin
	// > project default > latest).
	APIVersion string
	Limits      Limits
}

const (
	defaultMaxBodyMB = 100
	defaultMaxFileMB = 50
	defaultMaxParts  = 20000
	defaultZipFactor = 10
)

// FromEnv resolves configuration from the process environment.
func FromEnv() (*Config, error) {
	maxBodyMB, err := envInt("TESTORAMA_MAX_BODY", defaultMaxBodyMB)
	if err != nil {
		return nil, err
	}
	maxFileMB, err := envInt("TESTORAMA_MAX_FILE", defaultMaxFileMB)
	if err != nil {
		return nil, err
	}
	maxParts, err := envInt("TESTORAMA_MAX_PARTS", defaultMaxParts)
	if err != nil {
		return nil, err
	}
	zipFactor, err := envInt("TESTORAMA_ZIP_FACTOR", defaultZipFactor)
	if err != nil {
		return nil, err
	}
	eventWindow, err := envInt("TESTORAMA_EVENT_WINDOW", 4096)
	if err != nil {
		return nil, err
	}
	exportCap, err := envInt("TESTORAMA_EXPORT_CAP", 100000)
	if err != nil {
		return nil, err
	}
	maxExportJobs, err := envInt("TESTORAMA_MAX_EXPORT_JOBS", 2)
	if err != nil {
		return nil, err
	}
	heartbeatTimeout, err := envDur("TESTORAMA_HEARTBEAT_TIMEOUT", 15*time.Minute)
	if err != nil {
		return nil, err
	}
	sweepInterval, err := envDur("TESTORAMA_SWEEP_INTERVAL", 30*time.Second)
	if err != nil {
		return nil, err
	}
	ssePoll, err := envDur("TESTORAMA_SSE_POLL", 200*time.Millisecond)
	if err != nil {
		return nil, err
	}
	exportTTL, err := envDur("TESTORAMA_EXPORT_TTL", 15*time.Minute)
	if err != nil {
		return nil, err
	}
	c := &Config{
		Addr:               envOr("TESTORAMA_ADDR", ":8080"),
		DBURL:              envOr("TESTORAMA_DB", "sqlite://data/testorama.db"),
		StorageURL:         envOr("TESTORAMA_STORAGE", "fs://data"),
		DiskCapRatio:       0.90,
		AutoCreateProjects: envBool("TESTORAMA_AUTO_CREATE_PROJECTS", true),
		HeartbeatTimeout:   heartbeatTimeout,
		SweepInterval:      sweepInterval,
		SSEPollInterval:    ssePoll,
		EventWindow:        eventWindow,
		ExportCapRows:      exportCap,
		ExportJobTTL:       exportTTL,
		MaxExportJobs:      maxExportJobs,
		APIVersion:         envOr("TESTORAMA_API_VERSION", ""),
		Limits: Limits{
			MaxBodyBytes:      int64(maxBodyMB) * 1024 * 1024,
			MaxFileBytes:      int64(maxFileMB) * 1024 * 1024,
			MaxMultipartParts: int64(maxParts),
			ZipBombFactor:     int64(zipFactor),
		},
	}
	if v := os.Getenv("TESTORAMA_DISK_CAP"); v != "" {
		r, perr := strconv.ParseFloat(v, 64)
		if perr != nil || r <= 0 || r > 1 {
			return nil, fmt.Errorf("config: TESTORAMA_DISK_CAP must be in (0,1], got %q", v)
		}
		c.DiskCapRatio = r
	}
	// Unknown default versions fail startup loudly (spec 10); a removed
	// version is accepted and floors at request time.
	if err := apiversion.Default().ValidateDefault(c.APIVersion); err != nil {
		return nil, fmt.Errorf("config: TESTORAMA_API_VERSION: %w", err)
	}
	if c.Limits.MaxBodyBytes <= 0 || c.Limits.MaxFileBytes <= 0 ||
		c.Limits.MaxMultipartParts <= 0 || c.Limits.ZipBombFactor <= 0 {
		return nil, fmt.Errorf("config: upload limits must be positive")
	}
	return c, nil
}

func envOr(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

// envDur reads a duration knob (e.g. "15m", "300ms") with a default;
// malformed or non-positive values fail loudly, like envInt.
func envDur(key string, def time.Duration) (time.Duration, error) {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return 0, fmt.Errorf("config: %s must be a duration, got %q", key, v)
	}
	if d <= 0 {
		return 0, fmt.Errorf("config: %s must be positive, got %q", key, v)
	}
	return d, nil
}

// envInt reads an integer knob; malformed values fail loudly (like
// TESTORAMA_DISK_CAP) instead of silently falling back to the default.
// Non-positive values flow through — downstream defaults handle them.
func envInt(key string, def int) (int, error) {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("config: %s must be an integer, got %q", key, v)
	}
	return n, nil
}

func envBool(key string, def bool) bool {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return def
		}
		return b
	}
	return def
}

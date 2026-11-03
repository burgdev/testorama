package metrics

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/burgdev/testorama/internal/db"
)

// DimClass classes one allowlisted dim: identity dims partition series;
// breakdown dims (and unknown keys) annotate points only.
type DimClass string

const (
	DimIdentity  DimClass = "identity"
	DimBreakdown DimClass = "breakdown"
)

// ValidDimClass reports whether raw is a legal class.
func ValidDimClass(raw string) bool {
	switch DimClass(raw) {
	case DimIdentity, DimBreakdown:
		return true
	}
	return false
}

// DimRule is one allowlist entry.
type DimRule struct {
	Key   string   `json:"key"`
	Class DimClass `json:"class"`
}

// BetterDir is a metric's `better` direction (allure performance-metrics
// config parity): "lower" when smaller values are better (durations,
// sizes), "higher" when larger are (throughput, scores). Drives delta
// highlighting on the run surface and the slice-2 gate delta rules.
type BetterDir string

const (
	BetterLower  BetterDir = "lower"
	BetterHigher BetterDir = "higher"
)

// ValidBetterDir reports whether raw is a legal direction.
func ValidBetterDir(raw string) bool {
	switch BetterDir(raw) {
	case BetterLower, BetterHigher:
		return true
	}
	return false
}

// Config is a project's metric settings (metrics_config row; absence =
// off with an empty allowlist). Better maps metric names to their
// better-direction (absent entry = unset).
type Config struct {
	Mode   Mode                 `json:"mode"`
	Dims   []DimRule            `json:"dims"`
	Better map[string]BetterDir `json:"better,omitempty"`
}

// IdentityKeys returns the allowlisted identity dim keys, sorted.
func (c Config) IdentityKeys() []string {
	var out []string
	for _, d := range c.Dims {
		if d.Class == DimIdentity {
			out = append(out, d.Key)
		}
	}
	sort.Strings(out)
	return out
}

// Validate checks a config intended for storage (the API layer surfaces
// the errors; extraction always works on validated rows).
func (c Config) Validate() error {
	switch c.Mode {
	case ModeOff, ModeAuto, ModeStrict:
	default:
		return fmt.Errorf("mode must be one of off|auto|strict, got %q", c.Mode)
	}
	seen := map[string]bool{}
	for _, d := range c.Dims {
		key := strings.TrimSpace(d.Key)
		if key == "" {
			return fmt.Errorf("dim key must not be empty")
		}
		if seen[key] {
			return fmt.Errorf("dim %q listed twice", key)
		}
		seen[key] = true
		if d.Class != DimIdentity && d.Class != DimBreakdown {
			return fmt.Errorf("dim %q: class must be identity|breakdown, got %q", key, d.Class)
		}
	}
	for name, dir := range c.Better {
		if strings.TrimSpace(name) == "" {
			return fmt.Errorf("better: metric name must not be empty")
		}
		if !ValidBetterDir(string(dir)) {
			return fmt.Errorf("better %q: direction must be lower|higher, got %q", name, dir)
		}
	}
	return nil
}

// loadConfig reads a project's settings; a missing row is the default
// (off, empty allowlist).
func loadConfig(ctx context.Context, d *db.DB, projectID string) (Config, error) {
	var mode, dimsJSON string
	var betterJSON string
	err := d.Read.QueryRowContext(ctx, d.Rebind(
		`SELECT mode, dims_json, better_json FROM metrics_config WHERE project_id = ?`), projectID).
		Scan(&mode, &dimsJSON, &betterJSON)
	if err == sql.ErrNoRows {
		return Config{Mode: ModeOff}, nil
	}
	if err != nil {
		return Config{}, err
	}
	cfg := Config{Mode: Mode(mode)}
	if dimsJSON != "" && dimsJSON != "[]" {
		if err := json.Unmarshal([]byte(dimsJSON), &cfg.Dims); err != nil {
			return Config{}, fmt.Errorf("metrics_config dims: %w", err)
		}
	}
	if betterJSON != "" && betterJSON != "{}" {
		if err := json.Unmarshal([]byte(betterJSON), &cfg.Better); err != nil {
			return Config{}, fmt.Errorf("metrics_config better: %w", err)
		}
	}
	return cfg, nil
}

// SaveConfig upserts a project's settings (validated by the caller).
func SaveConfig(ctx context.Context, d *db.DB, projectID string, cfg Config, now int64) error {
	if err := cfg.Validate(); err != nil {
		return err
	}
	dimsJSON := "[]"
	if len(cfg.Dims) > 0 {
		sort.Slice(cfg.Dims, func(i, j int) bool { return cfg.Dims[i].Key < cfg.Dims[j].Key })
		b, err := json.Marshal(cfg.Dims)
		if err != nil {
			return err
		}
		dimsJSON = string(b)
	}
	betterJSON := "{}"
	if len(cfg.Better) > 0 {
		b, err := json.Marshal(cfg.Better) // map marshal sorts keys — canonical
		if err != nil {
			return err
		}
		betterJSON = string(b)
	}
	_, err := d.Write.ExecContext(ctx, d.Rebind(`
		INSERT INTO metrics_config (project_id, mode, dims_json, better_json, updated_at)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT (project_id) DO UPDATE SET mode = excluded.mode,
			dims_json = excluded.dims_json, better_json = excluded.better_json,
			updated_at = excluded.updated_at`),
		projectID, string(cfg.Mode), dimsJSON, betterJSON, now)
	return err
}

// identityJSON projects a point's dims onto the allowlisted identity keys,
// canonically encoded (sorted keys) — the stored identity_json.
func identityJSON(dims map[string]string, identityKeys []string) string {
	if len(identityKeys) == 0 || len(dims) == 0 {
		return "{}"
	}
	m := make(map[string]string, len(identityKeys))
	for _, k := range identityKeys {
		if v, ok := dims[k]; ok {
			m[k] = v
		}
	}
	b, err := json.Marshal(m) // map marshal sorts keys — canonical
	if err != nil {
		return "{}"
	}
	return string(b)
}

func dimsJSONOf(dims map[string]string) string {
	if len(dims) == 0 {
		return "{}"
	}
	b, err := json.Marshal(dims)
	if err != nil {
		return "{}"
	}
	return string(b)
}

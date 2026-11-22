package triage

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

// Settings resolves the triage knobs (spec 12: fingerprint parameters and
// verify window live in design/config, not SHALLs). Precedence mirrors the
// global chain in spirit: defaults < config dir (triage.yaml) < env — the
// triage package reads its own file instead of growing the shared
// config-dir loader, so this change stays zero-touch on internal/config.
type Settings struct {
	Fingerprint FingerprintConfig
	// FingerprintCaseScopedExplicit / FingerprintAnchorExplicit mark that
	// triage.yaml or the environment CONFIGURED the case_scoped /
	// signature_anchor knobs (any value, default included). The boot seed
	// (SeedGlobalFingerprintFromConfig) maps an explicitly configured
	// value onto the global `triage.fingerprint` settings row ONCE so the
	// deployment's posture survives restarts and stays admin-editable at
	// runtime; an admin-set row always wins (the verify-window mapping
	// precedent, SeedGlobalResolutionFromConfig).
	FingerprintCaseScopedExplicit bool
	FingerprintAnchorExplicit     bool
	// VerifyWindow is how long a scope-only fixed defect must see no
	// scope-matching failure before auto-verified (default 7 d, spec 12).
	// With the layered resolution policies (add-resolution-policies) it
	// is the quietWindow mode's window D; the occurrence default no
	// longer uses it.
	VerifyWindow time.Duration
	// VerifyWindowExplicit marks that triage.yaml or the environment
	// CONFIGURED the verify window (any value, default included). The
	// boot mapping (SeedGlobalResolutionFromConfig) turns an explicitly
	// configured window into the global quietWindow policy so the
	// deployment's behavior survives the policy change; unconfigured
	// deployments answer the new default (occurrence, N=3).
	VerifyWindowExplicit bool
	// AutoMuteKnown auto-creates defect-driven mutes for explicitly linked
	// cases when a defect becomes known (default true; scope-matched cases
	// are NEVER auto-muted — silent suppression is not acceptable).
	AutoMuteKnown bool
	// PollInterval is the outbox-consumer tail interval (default 1 s).
	PollInterval time.Duration
	// SweepInterval is the mute-expiry / verify-sweep interval (default 15 s).
	SweepInterval time.Duration
	// SuggestionTraceBound caps the stored sample trace (queue payload size).
	SuggestionTraceBound int
}

// triageYAML is the config-dir file (validated strictly — unknown keys are
// loud, same posture as the shared config loader).
type triageYAML struct {
	Fingerprint struct {
		TraceLines      int      `yaml:"trace_lines"`
		MessageLines    int      `yaml:"message_lines"`
		CaseScoped      *bool    `yaml:"case_scoped"`
		SignatureAnchor string   `yaml:"signature_anchor"`
		Active          []string `yaml:"active"`
		Exclude         []string `yaml:"exclude"`
	} `yaml:"fingerprint"`
	VerifyWindowDays *float64 `yaml:"verify_window_days"`
	AutoMute         *bool    `yaml:"auto_mute_known"`
	PollMS           *int     `yaml:"poll_interval_ms"`
	SweepMS          *int     `yaml:"sweep_interval_ms"`
}

const (
	defaultVerifyWindow = 7 * 24 * time.Hour
	defaultPoll         = time.Second
	defaultSweep        = 15 * time.Second
	defaultTraceBound   = 8 << 10
)

// DefaultSettings returns the shipped, conservative defaults.
func DefaultSettings() Settings {
	return Settings{
		Fingerprint:          FingerprintConfig{TraceLines: defaultTraceLines, MessageLines: defaultMessageLines},
		VerifyWindow:         defaultVerifyWindow,
		AutoMuteKnown:        true,
		PollInterval:         defaultPoll,
		SweepInterval:        defaultSweep,
		SuggestionTraceBound: defaultTraceBound,
	}
}

// LoadSettings resolves settings for a deployment: defaults, overlaid by
// <configDir>/triage.yaml when present, overlaid by env vars. configDir
// may be empty (env-only, the test path).
func LoadSettings(configDir string) (Settings, error) {
	s := DefaultSettings()
	if configDir != "" {
		raw, err := os.ReadFile(filepath.Join(configDir, "triage.yaml"))
		if err == nil {
			var f triageYAML
			dec := yaml.NewDecoder(strings.NewReader(string(raw)))
			dec.KnownFields(true)
			if derr := dec.Decode(&f); derr != nil {
				return s, fmt.Errorf("triage: triage.yaml: %w", derr)
			}
			if aerr := s.applyFile(f); aerr != nil {
				return s, fmt.Errorf("triage: triage.yaml: %w", aerr)
			}
		} else if !os.IsNotExist(err) {
			return s, fmt.Errorf("triage: triage.yaml unreadable: %w", err)
		}
	}
	if err := s.applyEnv(); err != nil {
		return s, err
	}
	if err := s.validate(); err != nil {
		return s, err
	}
	return s, nil
}

func (s *Settings) applyFile(f triageYAML) error {
	if f.Fingerprint.TraceLines > 0 {
		s.Fingerprint.TraceLines = f.Fingerprint.TraceLines
	}
	if f.Fingerprint.MessageLines > 0 {
		s.Fingerprint.MessageLines = f.Fingerprint.MessageLines
	}
	if f.Fingerprint.CaseScoped != nil {
		s.Fingerprint.CaseScoped = *f.Fingerprint.CaseScoped
		s.FingerprintCaseScopedExplicit = true
	}
	if f.Fingerprint.SignatureAnchor != "" {
		if err := validAnchor(f.Fingerprint.SignatureAnchor); err != nil {
			return err
		}
		s.Fingerprint.SignatureAnchor = f.Fingerprint.SignatureAnchor
		s.FingerprintAnchorExplicit = true
	}
	// THE ACTIVE-SET RULING'S DEPLOY PLANE (the owner, 2026-11-21: "as
	// deploy config, or in the global/space/project config"): the
	// fingerprint.active list is the boot default of the ACTIVE SET —
	// the windows (default [top, bottom]) and, where a deployment wants
	// them fleet-wide, the async families. Split at load: windows land
	// in Fingerprint.ActiveTypes, async names in Fingerprint.PluginTypes
	// (the store gates read the same fields the planes' enabled[] feeds).
	if len(f.Fingerprint.Active) > 0 {
		if err := s.applyActiveTypes(f.Fingerprint.Active); err != nil {
			return err
		}
	}
	if len(f.Fingerprint.Exclude) > 0 {
		pats, err := compilePatterns(f.Fingerprint.Exclude)
		if err != nil {
			return err
		}
		s.Fingerprint.Exclude = pats
	}
	if f.VerifyWindowDays != nil && *f.VerifyWindowDays > 0 {
		s.VerifyWindow = time.Duration(*f.VerifyWindowDays * float64(24*time.Hour))
		s.VerifyWindowExplicit = true
	}
	if f.AutoMute != nil {
		s.AutoMuteKnown = *f.AutoMute
	}
	if f.PollMS != nil && *f.PollMS > 0 {
		s.PollInterval = time.Duration(*f.PollMS) * time.Millisecond
	}
	if f.SweepMS != nil && *f.SweepMS > 0 {
		s.SweepInterval = time.Duration(*f.SweepMS) * time.Millisecond
	}
	return nil
}

// applyEnv overlays env vars. Malformed values fail loudly, naming the
// variable (same posture as the shared config loader) — a typo'd knob
// must never silently run with defaults.
func (s *Settings) applyEnv() error {
	v, err := envInt("TESTORAMA_TRIAGE_FP_LINES")
	if err != nil {
		return err
	}
	if v > 0 {
		s.Fingerprint.TraceLines = v
	}
	v, err = envInt("TESTORAMA_TRIAGE_FP_MESSAGE_LINES")
	if err != nil {
		return err
	}
	if v > 0 {
		s.Fingerprint.MessageLines = v
	}
	b, err := envBool("TESTORAMA_TRIAGE_FP_CASE_SCOPED")
	if err != nil {
		return err
	}
	if rawCs := os.Getenv("TESTORAMA_TRIAGE_FP_CASE_SCOPED"); strings.TrimSpace(rawCs) != "" {
		s.Fingerprint.CaseScoped = b
		s.FingerprintCaseScopedExplicit = true
	}
	if rawA := strings.TrimSpace(os.Getenv("TESTORAMA_TRIAGE_FP_SIGNATURE_ANCHOR")); rawA != "" {
		if err := validAnchor(rawA); err != nil {
			return err
		}
		s.Fingerprint.SignatureAnchor = rawA
		s.FingerprintAnchorExplicit = true
	}
	if raw := os.Getenv("TESTORAMA_TRIAGE_FP_EXCLUDE"); raw != "" {
		pats := strings.Split(raw, ";")
		for i := range pats {
			pats[i] = strings.TrimSpace(pats[i])
		}
		re, cerr := compilePatterns(nonEmpty(pats))
		if cerr != nil {
			return cerr
		}
		s.Fingerprint.Exclude = re
	}
	// the active set's env spelling (comma-separated; the deploy plane
	// alongside the yaml fingerprint.active)
	if raw := strings.TrimSpace(os.Getenv("TESTORAMA_TRIAGE_FP_ACTIVE")); raw != "" {
		if err := s.applyActiveTypes(strings.Split(raw, ",")); err != nil {
			return err
		}
	}
	v, err = envInt("TESTORAMA_TRIAGE_VERIFY_DAYS")
	if err != nil {
		return err
	}
	if v > 0 {
		s.VerifyWindow = time.Duration(v) * 24 * time.Hour
		s.VerifyWindowExplicit = true
	}
	b, err = envBool("TESTORAMA_TRIAGE_AUTO_MUTE")
	if err != nil {
		return err
	}
	s.AutoMuteKnown = b
	v, err = envInt("TESTORAMA_TRIAGE_POLL_MS")
	if err != nil {
		return err
	}
	if v > 0 {
		s.PollInterval = time.Duration(v) * time.Millisecond
	}
	v, err = envInt("TESTORAMA_TRIAGE_SWEEP_MS")
	if err != nil {
		return err
	}
	if v > 0 {
		s.SweepInterval = time.Duration(v) * time.Millisecond
	}
	return nil
}

// applyActiveTypes validates and splits one ACTIVE SET spelling (the
// yaml fingerprint.active list or the env comma list): the windows
// land in ActiveTypes, the async names in PluginTypes, message is
// refused (the suggest backbone is always on, not a deploy knob) and
// duplicates are loud.
func (s *Settings) applyActiveTypes(entries []string) error {
	var windows, async []string
	seen := map[string]bool{}
	for i := range entries {
		t := strings.TrimSpace(entries[i])
		if t == "" {
			continue
		}
		if !isBuiltinWindow(t) && !IsAsyncTypeName(t) {
			return fmt.Errorf("triage: fingerprint.active entry %q must be top | bottom | case_top | case_bottom | plugin:<id> | js:<g|s|p>.<slug>", t)
		}
		if seen[t] {
			return fmt.Errorf("triage: fingerprint.active lists %q twice", t)
		}
		seen[t] = true
		if isBuiltinWindow(t) {
			windows = append(windows, t)
		} else {
			async = append(async, t)
		}
	}
	if len(entries) > 0 && len(windows) == 0 && len(async) == 0 {
		return fmt.Errorf("triage: fingerprint.active must list at least one type")
	}
	s.Fingerprint.ActiveTypes = windows
	s.Fingerprint.PluginTypes = async
	return nil
}

func (s *Settings) validate() error {
	if s.Fingerprint.TraceLines > 32 {
		return fmt.Errorf("triage: fingerprint.trace_lines must be <= 32, got %d", s.Fingerprint.TraceLines)
	}
	if s.Fingerprint.MessageLines > 32 {
		return fmt.Errorf("triage: fingerprint.message_lines must be <= 32, got %d", s.Fingerprint.MessageLines)
	}
	if err := validAnchor(s.Fingerprint.SignatureAnchor); err != nil {
		return err
	}
	for _, re := range s.Fingerprint.exclude() {
		if re == nil {
			return fmt.Errorf("triage: fingerprint exclude produced a nil pattern")
		}
	}
	if s.PollInterval <= 0 || s.SweepInterval <= 0 || s.VerifyWindow <= 0 {
		return fmt.Errorf("triage: intervals and verify window must be positive")
	}
	return nil
}

// validAnchor checks the signature_anchor vocabulary (the honest error
// names it; a typo'd knob must never silently run as top).
func validAnchor(v string) error {
	switch v {
	case "", AnchorTop, AnchorBottom, AnchorAuto:
		return nil
	}
	return fmt.Errorf("triage: fingerprint.signature_anchor must be top|bottom|auto, got %q", v)
}

// compilePatterns compiles exclusion patterns; an invalid pattern is an
// error naming it — silent drops change fingerprints and thereby defect
// identity (config-load posture, spec 09).
func compilePatterns(pats []string) ([]*regexp.Regexp, error) {
	out := make([]*regexp.Regexp, 0, len(pats))
	for _, p := range pats {
		re, err := regexp.Compile(p)
		if err != nil {
			return nil, fmt.Errorf("triage: fingerprint exclude pattern %q: %w", p, err)
		}
		out = append(out, re)
	}
	return out, nil
}

func nonEmpty(ss []string) []string {
	out := make([]string, 0, len(ss))
	for _, s := range ss {
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

// envInt reads an integer knob; empty is unset, malformed fails loudly
// naming the variable (config-loader posture).
func envInt(key string) (int, error) {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return 0, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("triage: %s must be an integer, got %q", key, v)
	}
	return n, nil
}

// envBool reads a boolean knob (unset = nil); malformed fails loudly.
func envBool(key string) (bool, error) {
	raw := os.Getenv(key)
	v := strings.ToLower(strings.TrimSpace(raw))
	if v == "" {
		return false, nil
	}
	switch v {
	case "1", "true", "yes", "on":
		return true, nil
	case "0", "false", "no", "off":
		return false, nil
	}
	return false, fmt.Errorf("triage: %s must be a boolean (1|true|yes|on|0|false|no|off), got %q", key, raw)
}

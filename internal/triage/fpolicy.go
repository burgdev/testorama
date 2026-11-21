package triage

// fpolicy.go — the fingerprint knob planes (openspec
// add-triage-fingerprint-scope, owner ruling 1 + 3): `case_scoped`
// and `signature_anchor` resolve per project at
//
//	project (project_settings key fingerprint_policy) > global (the
//	settings row triage.fingerprint) > the boot config (triage.yaml /
//	env, seeded onto the global row once) > defaults (case_scoped off,
//	anchor top)
//
// (project overrides global — the innermost plane wins, the code and
// matcher_knobs_test.go's law; fix round M-i corrected this header's
// earlier inverted "global > project" wording) — the settings-plane
// house pattern (policy.go's resolution-policy precedent). Stored
// objects are PARTIAL: absent fields inherit the next plane, so a
// project may pin the anchor without restating case_scoped. Corrupt
// rows log loudly (rate-limited — fpPlaneWarn) and fall back to the
// next plane (never a 500) — a bad row must not blind matching, and it
// must not silently read as "not set" either: the parse is strict on
// unknown keys (the config-loader posture).
//
// The flip law (the hard part): fingerprints are computed at ingest and
// stored on defects/suggestions, so a knob flip changes the formula for
// NEW results only — a stored v1/case-scoped fingerprint would never
// match new v2/unscoped results and the deployment would silently
// over-split. The law: a flip is COMPLETED by the admin recompute pass
// (BackfillFingerprints — `testorama admin fingerprint-recompute`),
// which re-derives every stored fingerprint from its seed result under
// the current effective config. Never version-cut: new-formula results
// must never quietly strand old-formula defects.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

// GlobalFingerprintSetting is the settings-table row carrying the
// global-plane fingerprint policy (admin surface; JSON value, never
// secret — writable through the admin settings API, readable here).
const GlobalFingerprintSetting = "triage.fingerprint"

// ProjectFingerprintKey is the project-settings KV key carrying the
// project-plane policy (shape-validated on write by the query plane,
// the resolution_policy precedent — the shape is stated there and here,
// each side referencing the other; the packages cannot import each
// other).
const ProjectFingerprintKey = "fingerprint_policy"

// FingerprintPolicy is one layer's policy statement. A STORED policy
// may be partial (pointer/empty semantics); a RESOLVED answer is the
// effective FingerprintConfig overlay (fpCfgFor).
type FingerprintPolicy struct {
	// CaseScoped restores the historical case-keyed hash (nil =
	// inherit; the default posture is OFF — the owner's ruling).
	CaseScoped *bool `json:"case_scoped,omitempty"`
	// SignatureAnchor moves the trace window: top (default, both
	// statuses) | bottom | auto (broken -> bottom, failed -> top).
	// "" = inherit.
	SignatureAnchor string `json:"signature_anchor,omitempty"`
	// MatchType (add-fingerprint-types) is the matching-type SELECTOR:
	// "" = inherit (the legacy case_scoped/signature_anchor derivation),
	// "auto" = the rule over stored types (broken -> bottom, failed ->
	// top), or a concrete type — top | bottom | case_top | case_bottom |
	// plugin:<id> (the plugin family needs the project's plugin_types
	// gate on AND the hook healthy; otherwise matching falls back to the
	// builtin rule, logged). The selector changes MATCHING only: all
	// builtin types are always stored at ingest.
	MatchType string `json:"match_type,omitempty"`
	// PluginTypes (add-fingerprint-types) is the plugin-type compute
	// gate: the plugin hook's typed facts of these types are stored per
	// failing result. Empty/nil = none (installing a plugin never forces
	// row growth — the millions bar stays opt-in). Values carry the
	// plugin: prefix.
	PluginTypes []string `json:"plugin_types,omitempty"`
}

func (p FingerprintPolicy) set() bool {
	return p.CaseScoped != nil || p.SignatureAnchor != "" || p.MatchType != "" || len(p.PluginTypes) > 0
}

// ValidFingerprintAnchors renders the anchor vocabulary for error
// messages (the honest 400 names it).
func ValidFingerprintAnchors() string {
	return "top | bottom | auto"
}

func validAnchorVocab(v string) bool {
	switch v {
	case AnchorTop, AnchorBottom, AnchorAuto:
		return true
	}
	return false
}

// ParseFingerprintPolicy decodes one stored layer's JSON. Strict on
// unknown keys (a typo'd field must never read as "not set"). Returns
// the partial policy and whether any field was present.
func ParseFingerprintPolicy(raw []byte) (FingerprintPolicy, bool, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return FingerprintPolicy{}, false, nil
	}
	var probe map[string]json.RawMessage
	if err := json.Unmarshal(raw, &probe); err != nil {
		return FingerprintPolicy{}, false, fmt.Errorf("not a JSON object: %v", err)
	}
	var unknown []string
	for k := range probe {
		if k != "case_scoped" && k != "signature_anchor" && k != "match_type" && k != "plugin_types" {
			unknown = append(unknown, k)
		}
	}
	if len(unknown) > 0 {
		sort.Strings(unknown)
		return FingerprintPolicy{}, false, fmt.Errorf("unknown fields %s (accepted: case_scoped, signature_anchor, match_type, plugin_types)",
			strings.Join(unknown, ", "))
	}
	var p FingerprintPolicy
	if err := json.Unmarshal(raw, &p); err != nil {
		return FingerprintPolicy{}, false, fmt.Errorf("malformed policy: %v", err)
	}
	if p.SignatureAnchor != "" && !validAnchorVocab(p.SignatureAnchor) {
		return FingerprintPolicy{}, false, fmt.Errorf("signature_anchor %q must be %s", p.SignatureAnchor, ValidFingerprintAnchors())
	}
	if p.MatchType != "" && !ValidFingerprintType(p.MatchType) {
		return FingerprintPolicy{}, false, fmt.Errorf("match_type %q must be %s", p.MatchType, ValidFingerprintTypes())
	}
	for _, pt := range p.PluginTypes {
		if !IsPluginFingerprintType(pt) {
			return FingerprintPolicy{}, false, fmt.Errorf("plugin_types entry %q must be a plugin: type (plugin:<id>)", pt)
		}
	}
	return p, p.set(), nil
}

// ValidFingerprintTypes renders the match_type vocabulary for error
// messages (the honest 400 names it).
func ValidFingerprintTypes() string {
	return "auto | top | bottom | case_top | case_bottom | plugin:<id>"
}

// ValidateFingerprintPolicy checks a policy write: PARTIAL policies are
// the storage shape; present fields must satisfy their bounds.
func ValidateFingerprintPolicy(p FingerprintPolicy) error {
	if p.SignatureAnchor != "" && !validAnchorVocab(p.SignatureAnchor) {
		return fmt.Errorf("signature_anchor %q must be %s", p.SignatureAnchor, ValidFingerprintAnchors())
	}
	if p.MatchType != "" && !ValidFingerprintType(p.MatchType) {
		return fmt.Errorf("match_type %q must be %s", p.MatchType, ValidFingerprintTypes())
	}
	for _, pt := range p.PluginTypes {
		if !IsPluginFingerprintType(pt) {
			return fmt.Errorf("plugin_types entry %q must be a plugin: type (plugin:<id>)", pt)
		}
	}
	return nil
}

// GlobalFingerprintPolicy reads the global plane's stored policy (raw;
// ok=false when no row exists or the row is corrupt — the caller logs).
func (s *Service) GlobalFingerprintPolicy(ctx context.Context) (FingerprintPolicy, bool, error) {
	var raw string
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT value FROM settings WHERE name = ?`), GlobalFingerprintSetting).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return FingerprintPolicy{}, false, nil
	}
	if err != nil {
		return FingerprintPolicy{}, false, err
	}
	p, set, perr := ParseFingerprintPolicy([]byte(raw))
	if perr != nil {
		return FingerprintPolicy{}, false, fmt.Errorf("global fingerprint policy row invalid: %w", perr)
	}
	return p, set, nil
}

// SetGlobalFingerprintPolicy validates and upserts the global plane's
// policy (admin surface; audited by the caller).
func (s *Service) SetGlobalFingerprintPolicy(ctx context.Context, actor string, p FingerprintPolicy) (FingerprintPolicy, error) {
	if err := ValidateFingerprintPolicy(p); err != nil {
		return p, badReq("fingerprint policy: %v", err)
	}
	raw, err := json.Marshal(p)
	if err != nil {
		return p, err
	}
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`INSERT INTO settings (name, value, secret, updated_at, updated_by) VALUES (?, ?, 0, ?, ?)
		 ON CONFLICT(name) DO UPDATE SET value = excluded.value,
			updated_at = excluded.updated_at, updated_by = excluded.updated_by`),
		GlobalFingerprintSetting, string(raw), nowMillis(), actor); err != nil {
		return p, err
	}
	return p, nil
}

// projectFingerprintPolicy reads the project plane's stored policy
// (through q — the match paths resolve inside their own transaction so
// the answer is consistent with the writes they observe).
func projectFingerprintPolicy(ctx context.Context, q fpQuerier, rebind func(string) string, project string) (FingerprintPolicy, bool, error) {
	var raw []byte
	err := q.QueryRowContext(ctx, rebind(
		`SELECT value FROM project_settings WHERE project_id = ? AND key = ?`),
		project, ProjectFingerprintKey).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return FingerprintPolicy{}, false, nil
	}
	if err != nil {
		return FingerprintPolicy{}, false, err
	}
	p, set, perr := ParseFingerprintPolicy(raw)
	if perr != nil {
		return FingerprintPolicy{}, false, fmt.Errorf("project fingerprint policy row invalid: %w", perr)
	}
	return p, set, nil
}

// globalFingerprintPolicyTx is the tx-side global read (the same shape
// as GlobalFingerprintPolicy, through the caller's transaction).
func globalFingerprintPolicyTx(ctx context.Context, q fpQuerier, rebind func(string) string) (FingerprintPolicy, bool, error) {
	var raw string
	err := q.QueryRowContext(ctx, rebind(
		`SELECT value FROM settings WHERE name = ?`), GlobalFingerprintSetting).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return FingerprintPolicy{}, false, nil
	}
	if err != nil {
		return FingerprintPolicy{}, false, err
	}
	p, set, perr := ParseFingerprintPolicy([]byte(raw))
	if perr != nil {
		return FingerprintPolicy{}, false, fmt.Errorf("global fingerprint policy row invalid: %w", perr)
	}
	return p, set, nil
}

// fpQuerier is the one-method settings-read seam: *sql.Tx (the match
// paths and the ingest stamp run inside the caller's transaction) and
// the service's own pools both satisfy it.
type fpQuerier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// fpCfgFor resolves the EFFECTIVE fingerprint config for one project:
// the boot config (M/N/exclude from triage.yaml — global-only knobs)
// overlaid with the case_scoped / signature_anchor planes (project >
// global row > the boot values themselves, which seed the row once at
// boot when explicitly configured). Corrupt rows are skipped with a
// rate-limited warn — matching never 500s on a bad row, and the next
// plane answers. The match paths call this ONCE per failure/event and
// thread the answer through their tiers (fix round M-g; the planes are
// two indexed point reads, and a corrupt row warns once per window,
// never per result).
func (s *Service) fpCfgFor(ctx context.Context, q fpQuerier, project string) FingerprintConfig {
	cfg := s.cfg.Fingerprint
	apply := func(p FingerprintPolicy) {
		if p.CaseScoped != nil {
			cfg.CaseScoped = *p.CaseScoped
		}
		if p.SignatureAnchor != "" {
			cfg.SignatureAnchor = p.SignatureAnchor
		}
		if p.MatchType != "" {
			cfg.MatchType = p.MatchType
		}
		if len(p.PluginTypes) > 0 {
			cfg.PluginTypes = p.PluginTypes
		}
	}
	if gp, set, err := globalFingerprintPolicyTx(ctx, q, s.db.Rebind); err != nil {
		s.fpPlaneWarn("global", "fingerprint policy: global row ignored", "err", err.Error())
	} else if set {
		apply(gp)
	}
	if pp, set, err := projectFingerprintPolicy(ctx, q, s.db.Rebind, project); err != nil {
		s.fpPlaneWarn("project:"+project, "fingerprint policy: project row ignored",
			"project", project, "err", err.Error())
	} else if set {
		apply(pp)
	}
	return cfg
}

// fpWarnEvery bounds corrupt-plane warn repeats (fix round M-g): the
// resolver runs on every failure's hot path, so a corrupt row logs one
// line per plane key per window — never a per-result log storm.
const fpWarnEvery = time.Minute

// fpPlaneWarn logs one corrupt-plane skip, rate-limited per key.
func (s *Service) fpPlaneWarn(key, msg string, attrs ...any) {
	s.fpWarnMu.Lock()
	defer s.fpWarnMu.Unlock()
	now := nowMillis()
	if s.fpWarnAt == nil {
		s.fpWarnAt = map[string]int64{}
	}
	if last, ok := s.fpWarnAt[key]; ok && now-last < fpWarnEvery.Milliseconds() {
		return
	}
	s.fpWarnAt[key] = now
	s.log.Warn(msg, attrs...)
}

// SeedGlobalFingerprintFromConfig applies the boot mapping: a
// deployment that CONFIGURED case_scoped or signature_anchor in
// triage.yaml / env keeps its posture as the global settings row
// (written once; an admin-set row always wins) — runtime admins edit
// the row, restarts do not flip the formula back and forth.
func (s *Service) SeedGlobalFingerprintFromConfig(ctx context.Context) error {
	if !s.cfg.FingerprintCaseScopedExplicit && !s.cfg.FingerprintAnchorExplicit {
		return nil
	}
	if _, set, err := s.GlobalFingerprintPolicy(ctx); err != nil || set {
		if err != nil {
			s.log.Warn("fingerprint policy: could not read global row for the triage.yaml mapping", "err", err.Error())
		}
		return nil
	}
	p := FingerprintPolicy{}
	if s.cfg.FingerprintCaseScopedExplicit {
		cs := s.cfg.Fingerprint.CaseScoped
		p.CaseScoped = &cs
	}
	if s.cfg.FingerprintAnchorExplicit {
		p.SignatureAnchor = s.cfg.Fingerprint.SignatureAnchor
	}
	if _, err := s.SetGlobalFingerprintPolicy(ctx, ActorSystem, p); err != nil {
		return err
	}
	s.log.Info("fingerprint policy: triage.yaml knobs mapped to the global triage.fingerprint row",
		"case_scoped", s.cfg.Fingerprint.CaseScoped, "signature_anchor", p.SignatureAnchor)
	return nil
}

// FingerprintFormulaSetting is the settings row marking the FORMULA
// GENERATION the stored fingerprints speak (fix round MUST-3, the
// upgrade-flip guard). The v2 generation is this change's formula
// (the unscoped default + the anchor knobs); pre-change databases
// carry v1-era rows and no marker.
const FingerprintFormulaSetting = "triage.fingerprint.formula"

// FingerprintFormulaV2 is the current formula generation tag.
const FingerprintFormulaV2 = "v2"

// StampFingerprintFormula is the flip law's boot half (fix round
// MUST-3): v2 ships as the DEFAULT formula, so an upgrading database's
// stored fingerprints all speak v1 while every NEW failure hashes v2 —
// nothing matches and every known failure reopens fresh (the forbidden
// silent over-split) until the admin completes the flip. The settings
// row `triage.fingerprint.formula` is the completion marker:
//
//   - a FRESH database (no defects yet) is stamped v2 at boot — new
//     installs never warn;
//   - a database WITH defects and no stamp warns on EVERY boot, naming
//     the completion command, until `testorama admin
//     fingerprint-recompute` runs (the pass stamps the row);
//   - a stamped database boots silent.
//
// Boot-log surface only (no UI). A read failure degrades to the
// caller's warn, never a failed boot.
func (s *Service) StampFingerprintFormula(ctx context.Context) error {
	var defects int64
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(`SELECT COUNT(*) FROM defects`)).Scan(&defects); err != nil {
		return fmt.Errorf("fingerprint formula stamp: count defects: %w", err)
	}
	var stamped int
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT 1 FROM settings WHERE name = ?`), FingerprintFormulaSetting).Scan(&stamped)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("fingerprint formula stamp: read marker: %w", err)
	}
	if stamped == 0 {
		if defects == 0 {
			if wrote, werr := s.stampFingerprintFormulaRow(ctx, ActorSystem); werr != nil {
				return fmt.Errorf("fingerprint formula stamp: %w", werr)
			} else if wrote {
				s.log.Info("fingerprint formula: fresh database stamped "+FingerprintFormulaV2+
					" — stored and new fingerprints speak the same generation", "setting", FingerprintFormulaSetting)
			}
			return nil
		}
		s.log.Warn("fingerprint formula: defects exist but no "+FingerprintFormulaV2+" recompute has completed — "+
			"stored fingerprints may predate the current formula while new failures hash it "+
			"(every match would silently over-split); complete the flip with `testorama admin fingerprint-recompute`",
			"defects", defects, "setting", FingerprintFormulaSetting)
	}
	return nil
}

// stampFingerprintFormulaRow upserts the formula-generation marker and
// reports whether it WROTE the row (an existing row is never rewritten
// — the stamp is once-per-generation; the value only ever moves when a
// new generation ships).
func (s *Service) stampFingerprintFormulaRow(ctx context.Context, actor string) (bool, error) {
	res, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`INSERT INTO settings (name, value, secret, updated_at, updated_by) VALUES (?, ?, 0, ?, ?)
		 ON CONFLICT(name) DO NOTHING`), FingerprintFormulaSetting, FingerprintFormulaV2, nowMillis(), actor)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

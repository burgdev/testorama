package triage

// Resolution policies (openspec add-resolution-policies): evidence-based
// defect verification as a LAYERED rule resolved at
//
//	global > space (future) > project > per-defect override
//
// (the settings-plane house pattern). The policy decides how a defect
// marked fixed reaches verified:
//
//   - manual      — never auto-verify; humans close (fixed → verified
//     needs an explicit action).
//   - occurrence  — the DEFAULT: N consecutive non-occurrences
//     auto-verify (explicitly linked cases: N runs whose latest attempt
//     of EVERY linked case is green after fixed_at; scope defects: N
//     scope-matching runs with no fingerprint/override match), bounded
//     by withinDays — when the bound passes without N the defect STAYS
//     fixed-unverified and surfaces in the triage queue for a human
//     decision (never silently flips).
//   - quietWindow — the legacy behavior (D days quiet), kept for
//     compatibility; VerifyWindow in triage.yaml maps here.
//
// Storage: global = settings row `triage.resolution` (JSON); project =
// project_settings key `resolution_policy` (JSON, shape-validated by the
// query plane); per-defect = defects.verify_override (JSON). Stored
// objects are PARTIAL (any subset of fields); absent fields inherit the
// next plane down, so a project may tighten N without restating the
// mode. The effective read states the source of every field
// (provenance), and the verify transition writes the policy snapshot
// (mode, N, source) into the triage action note.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
)

// Resolution modes (the policy's mode vocabulary).
const (
	ModeManual      = "manual"
	ModeOccurrence  = "occurrence"
	ModeQuietWindow = "quietWindow"
)

// GlobalResolutionSetting is the settings-table row name carrying the
// global-plane policy (admin surface; JSON value, never secret).
const GlobalResolutionSetting = "triage.resolution"

// ProjectResolutionKey is the project-settings KV key carrying the
// project-plane policy (shape-validated on write by the query plane).
const ProjectResolutionKey = "resolution_policy"

// Policy field bounds (validated on every write; the honest 400 names them).
const (
	resolutionNMin    = 1
	resolutionNMax    = 50
	resolutionDaysMax = 3650
)

// DefaultResolutionN is the shipped default N (the proposal's law).
const DefaultResolutionN = 3

// ResolutionPolicy is one layer's policy statement. A STORED policy may
// be partial (pointer semantics via the raw JSON); a RESOLVED policy is
// always complete. N = consecutive evidence runs (occurrence mode);
// WithinDays = the optional bound (0 = unbounded; quietWindow mode reads
// it as the quiet window D).
type ResolutionPolicy struct {
	Mode       string `json:"mode,omitempty"`
	N          *int   `json:"n,omitempty"`
	WithinDays *int   `json:"withinDays,omitempty"`
}

// set reports whether the policy carries any field.
func (p ResolutionPolicy) set() bool {
	return p.Mode != "" || p.N != nil || p.WithinDays != nil
}

// DefaultResolutionPolicy is the built-in default: occurrence, N=3,
// unbounded (absence of evidence is no longer a verdict).
func DefaultResolutionPolicy() ResolutionPolicy {
	n := DefaultResolutionN
	return ResolutionPolicy{Mode: ModeOccurrence, N: &n}
}

// ValidResolutionModes renders the mode vocabulary for error messages.
func ValidResolutionModes() string {
	return "manual | occurrence | quietWindow"
}

// validResolutionMode checks the mode vocabulary.
func validResolutionMode(m string) bool {
	switch m {
	case ModeManual, ModeOccurrence, ModeQuietWindow:
		return true
	}
	return false
}

// ParseResolutionPolicy decodes one stored layer's JSON. Strict on
// unknown keys (a typo'd field must never read as "not set" — the
// config-loader posture). Returns the partial policy and whether any
// field was present.
func ParseResolutionPolicy(raw []byte) (ResolutionPolicy, bool, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return ResolutionPolicy{}, false, nil
	}
	var probe map[string]json.RawMessage
	if err := json.Unmarshal(raw, &probe); err != nil {
		return ResolutionPolicy{}, false, fmt.Errorf("not a JSON object: %w", err)
	}
	var unknown []string
	for k := range probe {
		if k != "mode" && k != "n" && k != "withinDays" {
			unknown = append(unknown, k)
		}
	}
	if len(unknown) > 0 {
		sort.Strings(unknown)
		return ResolutionPolicy{}, false, fmt.Errorf("unknown fields %s (accepted: mode, n, withinDays)",
			strings.Join(unknown, ", "))
	}
	var p ResolutionPolicy
	if err := json.Unmarshal(raw, &p); err != nil {
		return ResolutionPolicy{}, false, fmt.Errorf("malformed policy: %w", err)
	}
	if p.Mode != "" && !validResolutionMode(p.Mode) {
		return ResolutionPolicy{}, false, fmt.Errorf("mode %q must be %s", p.Mode, ValidResolutionModes())
	}
	if p.N != nil && (*p.N < resolutionNMin || *p.N > resolutionNMax) {
		return ResolutionPolicy{}, false, fmt.Errorf("n must be %d-%d, got %d", resolutionNMin, resolutionNMax, *p.N)
	}
	if p.WithinDays != nil && (*p.WithinDays < 0 || *p.WithinDays > resolutionDaysMax) {
		return ResolutionPolicy{}, false, fmt.Errorf("withinDays must be 0-%d, got %d", resolutionDaysMax, *p.WithinDays)
	}
	return p, p.set(), nil
}

// ValidateResolutionPolicy checks a policy write: PARTIAL policies are
// the storage shape (any subset of fields; absent fields inherit the
// next plane down) — present fields must satisfy their bounds. A
// completely empty write is a no-op layer and stays legal (it
// contributes nothing; the honest editor sends fields).
func ValidateResolutionPolicy(p ResolutionPolicy) error {
	if p.Mode != "" && !validResolutionMode(p.Mode) {
		return fmt.Errorf("mode %q must be %s", p.Mode, ValidResolutionModes())
	}
	if p.N != nil && (*p.N < resolutionNMin || *p.N > resolutionNMax) {
		return fmt.Errorf("n must be %d-%d, got %d", resolutionNMin, resolutionNMax, *p.N)
	}
	if p.WithinDays != nil && (*p.WithinDays < 0 || *p.WithinDays > resolutionDaysMax) {
		return fmt.Errorf("withinDays must be 0-%d, got %d", resolutionDaysMax, *p.WithinDays)
	}
	return nil
}

// EffectiveResolution is the resolved answer: the complete policy, the
// source of every field, the headline source (the highest plane that
// contributed any field — the provenance badge), the raw per-defect
// override when one exists, and the human-reopen exemption flag.
type EffectiveResolution struct {
	Policy   ResolutionPolicy  `json:"policy"`
	Source   string            `json:"source"`             // override | project | global | default
	Fields   map[string]string `json:"fields"`             // mode|n|withinDays → source plane
	Override *ResolutionPolicy `json:"override,omitempty"` // raw per-defect layer, when set
	Exempt   bool              `json:"exempt,omitempty"`   // human re-opened: no auto-verify this lifetime
	// Layers lists each stored plane's raw partial policy for the
	// settings-surface chain preview (global, project; override rides
	// Override). Absent planes are omitted.
	Layers map[string]ResolutionPolicy `json:"layers,omitempty"`
}

// Resolution source planes (the resolution order, innermost first).
const (
	SourceOverride = "override"
	SourceProject  = "project"
	SourceGlobal   = "global"
	SourceDefault  = "default"
)

// resolutionLayers is the merge order, innermost first.
var resolutionLayers = []string{SourceOverride, SourceProject, SourceGlobal}

// GlobalResolutionPolicy reads the global plane's stored policy (raw;
// ok=false when no row exists).
func (s *Service) GlobalResolutionPolicy(ctx context.Context) (ResolutionPolicy, bool, error) {
	var raw string
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT value FROM settings WHERE name = ?`), GlobalResolutionSetting).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return ResolutionPolicy{}, false, nil
	}
	if err != nil {
		return ResolutionPolicy{}, false, err
	}
	p, set, perr := ParseResolutionPolicy([]byte(raw))
	if perr != nil {
		// A corrupt row never 500s the plane: answer unset + carry the
		// error so callers can log loudly (never silently default).
		return ResolutionPolicy{}, false, fmt.Errorf("global resolution policy row invalid: %w", perr)
	}
	return p, set, nil
}

// SetGlobalResolutionPolicy validates and upserts the global plane's
// policy (admin surface; audited by the route).
func (s *Service) SetGlobalResolutionPolicy(ctx context.Context, actor string, p ResolutionPolicy) (ResolutionPolicy, error) {
	if err := ValidateResolutionPolicy(p); err != nil {
		return p, badReq("resolution policy: %v", err)
	}
	raw, err := json.Marshal(p)
	if err != nil {
		return p, err
	}
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`INSERT INTO settings (name, value, secret, updated_at, updated_by) VALUES (?, ?, 0, ?, ?)
		 ON CONFLICT(name) DO UPDATE SET value = excluded.value,
			updated_at = excluded.updated_at, updated_by = excluded.updated_by`),
		GlobalResolutionSetting, string(raw), nowMillis(), actor); err != nil {
		return p, err
	}
	return p, nil
}

// projectResolutionPolicy reads the project plane's stored policy.
func (s *Service) projectResolutionPolicy(ctx context.Context, project string) (ResolutionPolicy, bool, error) {
	var raw []byte
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT value FROM project_settings WHERE project_id = ? AND key = ?`),
		project, ProjectResolutionKey).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return ResolutionPolicy{}, false, nil
	}
	if err != nil {
		return ResolutionPolicy{}, false, err
	}
	p, set, perr := ParseResolutionPolicy(raw)
	if perr != nil {
		return ResolutionPolicy{}, false, fmt.Errorf("project resolution policy row invalid: %w", perr)
	}
	return p, set, nil
}

// defectResolutionOverride reads one defect's stored override (raw).
func defectResolutionOverride(raw string) (ResolutionPolicy, bool, error) {
	if raw == "" {
		return ResolutionPolicy{}, false, nil
	}
	return ParseResolutionPolicy([]byte(raw))
}

// EffectiveResolutionPolicy resolves the policy for a project (or one
// defect, when defectID names a defect whose override joins the chain).
// Every field states its source; the headline Source is the highest
// contributing plane. Corrupt stored rows fall back to the next plane
// and are reported as unset (the caller logs; the sweep never 500s on
// a bad row).
func (s *Service) EffectiveResolutionPolicy(ctx context.Context, project, defectID string) (*EffectiveResolution, error) {
	layers := map[string]ResolutionPolicy{}
	raw := map[string]ResolutionPolicy{}
	gp, gset, gerr := s.GlobalResolutionPolicy(ctx)
	if gerr != nil {
		s.log.Warn("resolution policy: global row ignored", "err", gerr.Error())
	}
	if gset {
		layers[SourceGlobal], raw[SourceGlobal] = gp, gp
	}
	pp, pset, perr := s.projectResolutionPolicy(ctx, project)
	if perr != nil {
		s.log.Warn("resolution policy: project row ignored", "project", project, "err", perr.Error())
	}
	if pset {
		layers[SourceProject], raw[SourceProject] = pp, pp
	}
	eff := &EffectiveResolution{Fields: map[string]string{}, Layers: layers}
	if defectID != "" {
		var overrideRaw string
		var exempt int
		if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
			`SELECT COALESCE(verify_override,''), verify_exempt FROM defects WHERE id = ? AND project_id = ?`),
			defectID, project).Scan(&overrideRaw, &exempt); err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
		op, oset, oerr := defectResolutionOverride(overrideRaw)
		if oerr != nil {
			s.log.Warn("resolution policy: defect override ignored", "defect", defectID, "err", oerr.Error())
		}
		if oset {
			eff.Override = &op
			raw[SourceOverride] = op
		}
		eff.Exempt = exempt == 1
	}

	// Field-wise merge, innermost plane wins.
	def := DefaultResolutionPolicy()
	fields := []struct {
		name  string
		apply func(ResolutionPolicy) bool
	}{
		{"mode", func(p ResolutionPolicy) bool {
			if p.Mode != "" {
				eff.Policy.Mode = p.Mode
				return true
			}
			return false
		}},
		{"n", func(p ResolutionPolicy) bool {
			if p.N != nil {
				eff.Policy.N = p.N
				return true
			}
			return false
		}},
		{"withinDays", func(p ResolutionPolicy) bool {
			if p.WithinDays != nil {
				eff.Policy.WithinDays = p.WithinDays
				return true
			}
			return false
		}},
	}
	for _, f := range fields {
		applied := false
		for _, plane := range resolutionLayers {
			p, ok := raw[plane]
			if !ok {
				continue
			}
			if f.apply(p) {
				eff.Fields[f.name] = plane
				applied = true
				break
			}
		}
		if !applied {
			f.apply(def)
			eff.Fields[f.name] = SourceDefault
		}
	}
	// Headline source: highest contributing plane (override > project >
	// global > default).
	eff.Source = SourceDefault
	for _, plane := range resolutionLayers {
		if _, ok := raw[plane]; ok {
			eff.Source = plane
			break
		}
	}
	return eff, nil
}

// SetDefectResolutionPolicy validates and stores one defect's override
// (audited; the note rides the triage action log).
func (s *Service) SetDefectResolutionPolicy(ctx context.Context, actor, project, defectID string, p ResolutionPolicy, note string) (*Defect, error) {
	if err := ValidateResolutionPolicy(p); err != nil {
		return nil, badReq("resolution policy: %v", err)
	}
	raw, err := json.Marshal(p)
	if err != nil {
		return nil, err
	}
	return s.writeDefectResolution(ctx, actor, project, defectID, string(raw), note)
}

// ClearDefectResolutionPolicy drops the override (inherit resumes).
func (s *Service) ClearDefectResolutionPolicy(ctx context.Context, actor, project, defectID, note string) (*Defect, error) {
	return s.writeDefectResolution(ctx, actor, project, defectID, "", firstNonEmpty(note, "resolution override cleared (inherits the project policy)"))
}

func (s *Service) writeDefectResolution(ctx context.Context, actor, project, defectID, raw, note string) (*Defect, error) {
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := s.defectTx(ctx, tx, project, defectID); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, s.db.Rebind(`UPDATE defects SET verify_override = ?, updated_at = ? WHERE id = ? AND project_id = ?`),
		raw, nowMillis(), defectID, project); err != nil {
		return nil, fmt.Errorf("save resolution override: %w", err)
	}
	if err := triageRow(ctx, tx, s.db.Rebind, project, defectID, "", actor, firstNonEmpty(note, "resolution override set")); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	s.auditf(ctx, actor, "defect.resolution", "defect:"+defectID, nil, raw)
	d, _, _, _, _, err := s.GetDefect(ctx, project, defectID)
	if err != nil {
		return nil, err
	}
	return d, nil
}

// SeedGlobalResolutionFromConfig applies the legacy-rule migration: a
// deployment that CONFIGURED VerifyWindow (triage.yaml / env) keeps its
// behavior — the window maps to a global quietWindow policy (written
// once; an admin-set row always wins). Unconfigured deployments get no
// row and answer the new default (occurrence, N=3).
func (s *Service) SeedGlobalResolutionFromConfig(ctx context.Context) error {
	if !s.cfg.VerifyWindowExplicit {
		return nil
	}
	if _, set, err := s.GlobalResolutionPolicy(ctx); err != nil || set {
		if err != nil {
			s.log.Warn("resolution policy: could not read global row for the triage.yaml mapping", "err", err.Error())
		}
		return nil
	}
	days := int(s.cfg.VerifyWindow.Hours() / 24)
	if days < 1 {
		days = 1
	}
	if _, err := s.SetGlobalResolutionPolicy(ctx, ActorSystem, ResolutionPolicy{
		Mode: ModeQuietWindow, WithinDays: &days,
	}); err != nil {
		return err
	}
	s.log.Info("resolution policy: triage.yaml verify window mapped to the global quietWindow policy",
		"days", days)
	return nil
}

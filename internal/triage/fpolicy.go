package triage

// fpolicy.go — the fingerprint knob planes (openspec
// add-triage-fingerprint-scope, owner ruling 1 + 3; EXTENDED by
// add-detection-policy into the DETECTION POLICY planes): a stored
// policy layer resolves per project at
//
//	project (project_settings key fingerprint_policy)
//	  > space (space_settings key fingerprint_policy — the project's
//	    CURRENT space; an ungrouped project has no space plane)
//	  > org (org_settings key fingerprint_policy — the project's org)
//	  > instance (the settings row triage.fingerprint)
//	  > the boot config (triage.yaml / env, seeded onto the instance
//	    row once) > defaults
//
// (the innermost plane wins — add-detection-policy's chain, the
// umbrella review fix 6: project > space > org > instance > boot >
// default; fix round M-i corrected this header's earlier inverted
// "global > project" wording) — the settings-plane house pattern
// (policy.go's resolution-policy precedent). Stored objects are
// PARTIAL: absent fields inherit the next plane, so a project may pin
// the primary without restating the suggest list — EXCEPT the lists:
// an inner-plane list (suggest, enabled) or map (detectors) REPLACES
// the outer one, never unions (the list-replaces law — opt-in stays
// explicit at every plane). Corrupt rows log loudly (rate-limited —
// fpPlaneWarn) and fall back to the next plane (never a 500) — a bad
// row must not blind matching, and it must not silently read as "not
// set" either: the parse is strict on unknown keys (the config-loader
// posture).
//
// THE POLICY DIALECTS (add-detection-policy): a stored layer speaks
// EITHER the legacy dialect {case_scoped, signature_anchor,
// match_type, plugin_types} OR the detection dialect {primary,
// fallback, suggest, enabled, detectors} — mixing keys of the two
// dialects in ONE layer is the honest 400 (one statement, one
// spelling; a layer that spelled both would be answering the same
// question twice). The legacy spellings parse into the detection
// structure 1:1: match_type IS primary and plugin_types IS enabled
// (the resolved overlay maps them onto the same fields), while
// case_scoped and signature_anchor keep their historical roles — the
// DERIVED primary (the "" selector) and the signature-window knobs —
// spellings the detection dialect need not carry (per-project planes
// select among stored types; the formula knobs stay boot-global).
//
// The flip law (the hard part): fingerprints are computed at ingest and
// stored on defects/suggestions, so a knob flip changes the formula for
// NEW results only — a stored v1/case-scoped fingerprint would never
// match new v2/unscoped results and the deployment would silently
// over-split. The law: a flip is COMPLETED by the admin recompute pass
// (BackfillFingerprints — `testorama admin fingerprint-recompute`),
// which re-derives every stored fingerprint from its seed result under
// the current effective config. Never version-cut: new-formula results
// must never quietly strand old-formula defects. The detection-policy
// extension carries the same law to per-detector config: an
// x-identity-annotated knob change (detector_config.go) is a formula
// flip for that detector — the write bumps its generation marker and
// the bounded seed job re-derives under the new config (the recompute
// precedent).

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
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
	// --- the detection dialect (add-detection-policy) -------------------
	// Primary is the detection dialect's spelling of the primary
	// matching type — the same field MatchType spells legacy-side. "" =
	// inherit (the legacy derivation when no plane spells one). "auto"
	// stays a valid primary (the rule over stored types). A suggest-role
	// type (the message identity) can never be a primary — the role law
	// (the registry answers; ValidateDetectionPolicy enforces on writes,
	// fpCfgFor skips-with-warn on corrupt stored rows).
	Primary string `json:"primary,omitempty"`
	// Fallback is the DECLARED builtin fallback: the concrete builtin
	// type (top | bottom | case_top | case_bottom) matching falls to
	// while the primary is unavailable. "" = inherit (the legacy
	// derivation — today's law).
	Fallback string `json:"fallback,omitempty"`
	// Suggest is the ORDERED suggest list probed on a primary miss (the
	// first hit by list order sets defect_id + the type's declared
	// confidence; proposed_by records the proposer). nil/absent =
	// inherit; an explicitly EMPTY list is the opt-out (list-replaces).
	// NO omitempty: an empty list must survive a marshal round-trip
	// ("suggest": null reads back absent, "suggest": [] reads back
	// present-and-empty — the dialect classifier treats null as absent).
	Suggest []string `json:"suggest"`
	// Enabled is the detection dialect's ACTIVE SET — the field
	// PluginTypes spells legacy-side, EXTENDED by the owner's
	// active-set ruling: ONE list over the fingerprint windows (top |
	// bottom | case_top | case_bottom | assertion_strict — the default
	// being [top, bottom]; assertion_strict is opt-in, the fifth
	// window) and the async families (plugin: | js:) whose facts
	// store per failing result. nil/absent = inherit; an EMPTY list
	// is the DEFAULT active set with no async types ("empty means the
	// default, never all" — the opt-out of async only, list-replaces);
	// a spelled list REPLACES the outer plane's whole list. The
	// resolver splits it into the windows (cfg.ActiveTypes) and the
	// async names (cfg.PluginTypes).
	Enabled []string `json:"enabled"`
	// Detectors is the per-detector config map (detector id -> raw
	// config JSON), validated against each detector's ConfigSchema
	// (detector_config.go) and carried inline to its Detect calls. A
	// non-nil map REPLACES the outer plane's whole map; absent/null =
	// inherit.
	Detectors map[string]json.RawMessage `json:"detectors"`
}

func (p FingerprintPolicy) set() bool {
	return p.CaseScoped != nil || p.SignatureAnchor != "" || p.MatchType != "" || len(p.PluginTypes) > 0 ||
		p.Primary != "" || p.Fallback != "" || p.Suggest != nil || p.Enabled != nil || p.Detectors != nil
}

// The policy dialects' key sets (add-detection-policy): legacy is the
// add-triage-fingerprint-scope + add-fingerprint-types vocabulary;
// detection is this slice's {primary, fallback, suggest, enabled,
// detectors}. A stored layer speaks ONE of them (the mixed 400).
var legacyPolicyKeys = map[string]bool{
	"case_scoped": true, "signature_anchor": true, "match_type": true, "plugin_types": true,
}
var detectionPolicyKeys = map[string]bool{
	"primary": true, "fallback": true, "suggest": true, "enabled": true, "detectors": true,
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
// unknown keys (a typo'd field must never read as "not set"), and
// strict on the DIALECT: a layer speaks either the legacy or the
// detection spelling — mixing both in one layer refuses (the honest
// 400). A null-valued detection key reads as ABSENT (the canonical
// re-marshal emits "suggest":null for unset lists — round-trip safe).
// Returns the partial policy and whether any field was present.
func ParseFingerprintPolicy(raw []byte) (FingerprintPolicy, bool, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return FingerprintPolicy{}, false, nil
	}
	var probe map[string]json.RawMessage
	if err := json.Unmarshal(raw, &probe); err != nil {
		return FingerprintPolicy{}, false, fmt.Errorf("not a JSON object: %v", err)
	}
	var unknown, legacy, detection []string
	for k, v := range probe {
		switch {
		case legacyPolicyKeys[k]:
			if string(v) != "null" {
				legacy = append(legacy, k)
			}
		case detectionPolicyKeys[k]:
			if string(v) != "null" {
				detection = append(detection, k)
			}
		default:
			unknown = append(unknown, k)
		}
	}
	if len(unknown) > 0 {
		sort.Strings(unknown)
		return FingerprintPolicy{}, false, fmt.Errorf("unknown fields %s (accepted: case_scoped, signature_anchor, match_type, plugin_types | primary, fallback, suggest, enabled, detectors)",
			strings.Join(unknown, ", "))
	}
	if len(legacy) > 0 && len(detection) > 0 {
		sort.Strings(legacy)
		sort.Strings(detection)
		return FingerprintPolicy{}, false, fmt.Errorf("mixed dialects: legacy fields %s cannot combine with detection fields %s in one layer (spell the layer one way)",
			strings.Join(legacy, ", "), strings.Join(detection, ", "))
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
	if perr := validateDetectionFields(p); perr != nil {
		return FingerprintPolicy{}, false, perr
	}
	return p, p.set(), nil
}

// validateDetectionFields checks the detection dialect's field bounds
// (the registry-independent half; the role law and the ConfigSchema
// validation are registry-aware — ValidateDetectionPolicy).
//
// THE ACTIVE-SET RULING (the owner, 2026-11-21): enabled[] carries the
// ACTIVE SET — the fingerprint windows (top | bottom | case_top |
// case_bottom | assertion_strict, the default being [top, bottom]) and
// the async families (plugin: | js:) in ONE list. A layer spelling
// BOTH primary and enabled must keep them coherent (the primary's
// windows inside the list — an incoherent layer is the honest 400;
// across layers the resolver's coherence law extends storage instead,
// never a silent over-split).
func validateDetectionFields(p FingerprintPolicy) error {
	if p.Primary != "" && !ValidFingerprintType(p.Primary) {
		return fmt.Errorf("primary %q must be %s (a suggest-only type can never be a primary)", p.Primary, ValidFingerprintTypes())
	}
	if p.Fallback != "" && !validBuiltinFallback(p.Fallback) {
		return fmt.Errorf("fallback %q must be a concrete builtin type (%s)", p.Fallback, ValidBuiltinFallbacks())
	}
	for _, st := range p.Suggest {
		if st != FPTypeMessage && !IsAsyncTypeName(st) {
			return fmt.Errorf("suggest entry %q must be a suggest-role type (message or an async plugin:/js: name; the builtin windows — including assertion_strict — are primaries)", st)
		}
	}
	seenEnabled := map[string]bool{}
	for _, et := range p.Enabled {
		if !isBuiltinWindow(et) && !IsAsyncTypeName(et) {
			return fmt.Errorf("enabled entry %q must be an active type (top | bottom | case_top | case_bottom | assertion_strict | plugin:<id> | js:<g|s|p>.<slug>; the default is [top, bottom] and message is always on)", et)
		}
		if seenEnabled[et] {
			return fmt.Errorf("enabled entry %q listed twice (the active set is a set)", et)
		}
		seenEnabled[et] = true
	}
	if len(p.Enabled) > 16 {
		return fmt.Errorf("enabled lists %d entries, at most 16 (the active set is small by design)", len(p.Enabled))
	}
	// the same-layer coherence law: the primary's own windows must be
	// inside the spelled active set ("" needs none — the derivation's
	// windows resolve per status and the resolver extends storage).
	if len(p.Enabled) > 0 && p.Primary != "" {
		need := selectorWindows(p.Primary)
		for _, w := range need {
			if !seenEnabled[w] {
				return fmt.Errorf("primary %q needs %s active — add it to this layer's enabled list (or drop the enabled key and let the planes inherit)", p.Primary, w)
			}
		}
	}
	for id := range p.Detectors {
		if !validDetectorID(id) {
			return fmt.Errorf("detectors key %q must be a detector id ([a-z0-9-], max 64)", id)
		}
	}
	return nil
}

// isBuiltinWindow answers whether t is one of the primary-role builtin
// fingerprint windows (the owner's "all 4" — plus assertion_strict,
// the fifth window, add-assertion-strict: the active-set ruling's
// enabled[] family; its facts are opt-in, never default-computed).
func isBuiltinWindow(t string) bool {
	switch t {
	case FPTypeTop, FPTypeBottom, FPTypeCaseTop, FPTypeCaseBottom, FPTypeAssertionStrict:
		return true
	}
	return false
}

// selectorWindows answers the windows a PRIMARY SELECTOR needs active:
// auto reads both anchors; a concrete window needs itself; an async
// name gates itself through the enabled list; "" (the derivation)
// resolves per status and claims nothing here (the resolver's
// coherence law extends storage for it).
func selectorWindows(sel string) []string {
	switch sel {
	case FPTypeAuto:
		return []string{FPTypeTop, FPTypeBottom}
	case FPTypeTop, FPTypeBottom, FPTypeCaseTop, FPTypeCaseBottom, FPTypeAssertionStrict:
		return []string{sel}
	}
	return nil
}

// validBuiltinFallback: the fallback must be a CONCRETE builtin type —
// a stored fact family that always exists (the four windows). "auto"
// is a rule over types, not a type; an async name would inherit the
// primary's own availability problem; the message identity is
// suggest-only by law; and assertion_strict has HOLES (trace-less
// failures mint no fact — add-assertion-strict §6), so a fallback
// selection could strand exactly the failures that need it.
func validBuiltinFallback(t string) bool {
	switch t {
	case FPTypeTop, FPTypeBottom, FPTypeCaseTop, FPTypeCaseBottom:
		return true
	}
	return false
}

// ValidBuiltinFallbacks renders the fallback vocabulary for error
// messages (the honest 400 names it).
func ValidBuiltinFallbacks() string {
	return "top | bottom | case_top | case_bottom"
}

// detectorIDRe pins the detectors-map key shape (the registry keys —
// "fingerprint", "message", plugin ids as they register).
var detectorIDRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)

func validDetectorID(id string) bool { return detectorIDRe.MatchString(id) }

// ValidFingerprintTypes renders the match_type vocabulary for error
// messages (the honest 400 names it).
func ValidFingerprintTypes() string {
	return "auto | top | bottom | case_top | case_bottom | assertion_strict | plugin:<id>"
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
	if err := validateDetectionFields(p); err != nil {
		return err
	}
	return nil
}

// countAsyncEntries counts the async-family entries of one enabled
// list (the cap's unit — the builtin windows never count).
func countAsyncEntries(enabled []string) int {
	n := 0
	for _, et := range enabled {
		if IsAsyncTypeName(et) {
			n++
		}
	}
	return n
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
// policy (admin surface; audited by the caller). The validation is
// the FULL stack on this plane (add-detection-policy): the shape
// bounds (ValidateFingerprintPolicy) plus the registry-aware checks
// (ValidateDetectionPolicy — the role law and the detectors'
// ConfigSchemas; the project/space planes' KV CRUD carries the shape
// mirror only, the packages cannot import each other, and the
// resolver skips corrupt fields with the fpPlaneWarn posture).
func (s *Service) SetGlobalFingerprintPolicy(ctx context.Context, actor string, p FingerprintPolicy) (FingerprintPolicy, error) {
	if err := ValidateFingerprintPolicy(p); err != nil {
		return p, badReq("fingerprint policy: %v", err)
	}
	// THE PLANE GRAMMAR, instance half (add-js-detector-runtime): the
	// instance plane is an OPERATOR plane — it never names tenant-authored
	// executable content. Refused before anything else is consulted.
	if err := s.CheckJSPolicy(ctx, PolicyVantage{Plane: PolicyPlaneInstance}, p); err != nil {
		return p, err
	}
	// THE DETECTOR CAP, surface (a) — the policy WRITE (add-async-
	// detector-substrate): a layer whose enabled[] (or legacy
	// plugin_types) lists more ASYNC-FAMILY entries than
	// triage.detector_max_types is the honest 400, the message naming
	// the cap — stored async types per failure beyond the builtins stay
	// at most the cap (the enabled-list's own 16-entry bound stays the
	// outer limit). WRITE-ONLY BY DESIGN: the read-side parses stay
	// shape-only, so a stored row written under a higher knob never
	// breaks resolution when the knob is lowered — the STORE
	// (StorePluginFacts' truncate-with-log) enforces the actual bound.
	if async := countAsyncEntries(p.Enabled) + len(p.PluginTypes); async > s.cfg.DetectorMaxTypes {
		return p, badReq("fingerprint policy: the layer lists %d async-family entries, at most triage.detector_max_types=%d (the stored async types per failure beyond the builtins — raise the knob to go higher)", async, s.cfg.DetectorMaxTypes)
	}
	if err := s.ValidateDetectionPolicy(p); err != nil {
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

// projectScope is the project's tenancy read (one indexed point read):
// the org whose org_settings plane applies and the space whose
// space_settings plane applies ("" = ungrouped / no space plane — the
// chain then skips it by construction).
type projectScope struct {
	org   string
	space string
}

// projectScopeTx reads the project's org/space membership through the
// caller's querier (the same snapshot the match paths resolve in).
// An unknown project answers the zero scope, nil (no org/space planes
// — the writes' FK guards keep stored policies consistent; a policy
// for a nonexistent project never resolves); a REAL read error
// propagates (fix round: swallowing it silently read as "no tenant
// planes" and could mask an outage — the callers warn rate-limited
// and resolve without the tenant planes, never a 500).
func projectScopeTx(ctx context.Context, q fpQuerier, rebind func(string) string, project string) (projectScope, error) {
	var org, space sql.NullString
	err := q.QueryRowContext(ctx, rebind(
		`SELECT org_id, space_id FROM projects WHERE id = ?`), project).Scan(&org, &space)
	if errors.Is(err, sql.ErrNoRows) {
		return projectScope{}, nil
	}
	if err != nil {
		return projectScope{}, err
	}
	return projectScope{org: org.String, space: space.String}, nil
}

// orgFingerprintPolicyTx reads the ORG plane's stored policy (the
// project's org; org_settings carries the same fingerprint_policy key
// the project/space planes spell — the org-settings KV is the admin
// write surface, internal/orgs SetSetting).
func orgFingerprintPolicyTx(ctx context.Context, q fpQuerier, rebind func(string) string, org string) (FingerprintPolicy, bool, error) {
	if org == "" {
		return FingerprintPolicy{}, false, nil
	}
	var raw string
	err := q.QueryRowContext(ctx, rebind(
		`SELECT value FROM org_settings WHERE org_id = ? AND key = ?`),
		org, ProjectFingerprintKey).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return FingerprintPolicy{}, false, nil
	}
	if err != nil {
		return FingerprintPolicy{}, false, err
	}
	p, set, perr := ParseFingerprintPolicy([]byte(raw))
	if perr != nil {
		return FingerprintPolicy{}, false, fmt.Errorf("org fingerprint policy row invalid: %w", perr)
	}
	return p, set, nil
}

// spaceFingerprintPolicyTx reads the SPACE plane's stored policy (the
// project's CURRENT space — a moved/ungrouped project simply loses the
// plane, the space-lifecycle law; facts carry fp_type so a slug reuse
// never matches old facts).
func spaceFingerprintPolicyTx(ctx context.Context, q fpQuerier, rebind func(string) string, spaceID string) (FingerprintPolicy, bool, error) {
	if spaceID == "" {
		return FingerprintPolicy{}, false, nil
	}
	var raw string
	err := q.QueryRowContext(ctx, rebind(
		`SELECT value FROM space_settings WHERE space_id = ? AND key = ?`),
		spaceID, ProjectFingerprintKey).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return FingerprintPolicy{}, false, nil
	}
	if err != nil {
		return FingerprintPolicy{}, false, err
	}
	p, set, perr := ParseFingerprintPolicy([]byte(raw))
	if perr != nil {
		return FingerprintPolicy{}, false, fmt.Errorf("space fingerprint policy row invalid: %w", perr)
	}
	return p, set, nil
}

// fpCfgFor resolves the EFFECTIVE fingerprint config for one project:
// the boot config (M/N/exclude from triage.yaml — global-only knobs)
// overlaid with the policy planes, OUTER to INNER — instance (the
// triage.fingerprint settings row) > org > space > project — so the
// innermost plane wins (add-detection-policy's chain, the umbrella
// review fix 6). Corrupt rows are skipped with a rate-limited warn —
// matching never 500s on a bad row, and the next plane answers. The
// match paths call this ONCE per failure/event and thread the answer
// through their tiers (fix round M-g; the planes are indexed point
// reads — at most five per failure with both tenant planes populated
// — and a corrupt row warns once per window, never per result).
//
// THE OVERLAY LAWS: scalar fields inherit field-wise (absent = inherit
// the next plane); the lists (suggest, enabled) and the detectors map
// REPLACE the outer plane's whole value when present (never unions);
// the legacy and detection spellings of the same field (match_type /
// primary, plugin_types / enabled) are ONE field — a dialect-exclusive
// layer means at most one spelling is set, and both write the same
// resolved knob. THE ROLE LAW (the registry answers): a primary the
// registry knows as a suggest-role type is a corrupt field — skipped
// with a warn, the next plane's answer inherits (a stored row must
// never silently demote the attach tier to a routing hint).
func (s *Service) fpCfgFor(ctx context.Context, q fpQuerier, project string) FingerprintConfig {
	cfg := s.cfg.Fingerprint
	scope, scErr := projectScopeTx(ctx, q, s.db.Rebind, project)
	if scErr != nil {
		s.fpPlaneWarn("scope:"+project, "fingerprint policy: the project scope read failed — resolving without the org/space planes",
			"project", project, "err", scErr.Error())
	}
	apply := func(plane string, p FingerprintPolicy) {
		if p.CaseScoped != nil {
			cfg.CaseScoped = *p.CaseScoped
		}
		if p.SignatureAnchor != "" {
			cfg.SignatureAnchor = p.SignatureAnchor
		}
		if p.Primary != "" {
			if role := s.detectors.TypeRole(p.Primary); role == RoleSuggest {
				s.fpPlaneWarn(plane, "detection policy: primary names a suggest-role type — field ignored",
					"primary", p.Primary)
			} else {
				cfg.MatchType = p.Primary
			}
		} else if p.MatchType != "" {
			if role := s.detectors.TypeRole(p.MatchType); role == RoleSuggest {
				s.fpPlaneWarn(plane, "detection policy: match_type names a suggest-role type — field ignored",
					"match_type", p.MatchType)
			} else {
				cfg.MatchType = p.MatchType
			}
		}
		if p.Fallback != "" {
			cfg.Fallback = p.Fallback
		}
		if p.Suggest != nil {
			cfg.Suggest = p.Suggest
		}
		// THE ACTIVE-SET RULING: enabled[] is ONE list over the windows
		// and the async families — the windows land in ActiveTypes (the
		// facts-seeding set), the async names in PluginTypes (the hook
		// storage gate). An ABSENT list inherits; an EMPTY list is the
		// DEFAULT active set [top, bottom] with no async types ("empty
		// means the default, not all"); a spelled list REPLACES. A
		// windows-less spelling like ["plugin:x"] is NOT by itself the
		// storage-minimal posture: with the primary unset the derivation
		// re-enters its own windows through the coherence law (the
		// over-split guard) — the minimal set is spelled together with
		// the async primary that makes it minimal.
		if p.Enabled != nil {
			if len(p.Enabled) == 0 {
				cfg.ActiveTypes = []string{FPTypeTop, FPTypeBottom}
				cfg.PluginTypes = nil
			} else {
				var windows, async []string
				for _, t := range p.Enabled {
					if isBuiltinWindow(t) {
						windows = append(windows, t)
					} else {
						async = append(async, t)
					}
				}
				cfg.ActiveTypes = windows
				cfg.PluginTypes = async
			}
		} else if p.PluginTypes != nil {
			cfg.PluginTypes = p.PluginTypes
		}
		if p.Detectors != nil {
			// READ-TIME VALIDATION (fix round MUST-FIX 4): the project /
			// space / org KV planes validate shape only (the packages
			// cannot see the registry), so an unregistered id or a
			// schema-failing value can sit in a stored row — it drops
			// here, warned, and never reaches a detector's Detect inline.
			// A wholly-bad map answers nil and reads as ABSENT: the
			// corrupt row's whole statement is untrusted, so it never
			// clobbers the outer plane's already-resolved map (absent =
			// inherit, the partial-layer law — the fix round's cross-
			// plane edge the first cut missed).
			if sanitized := s.sanitizedDetectorConfigs(plane, p.Detectors); sanitized != nil {
				cfg.Detectors = sanitized
			}
		}
	}
	if gp, set, err := globalFingerprintPolicyTx(ctx, q, s.db.Rebind); err != nil {
		s.fpPlaneWarn("global", "fingerprint policy: global row ignored", "err", err.Error())
	} else if set {
		apply("global", gp)
	}
	if op, set, err := orgFingerprintPolicyTx(ctx, q, s.db.Rebind, scope.org); err != nil {
		s.fpPlaneWarn("org:"+scope.org, "fingerprint policy: org row ignored", "org", scope.org, "err", err.Error())
	} else if set {
		apply("org:"+scope.org, op)
	}
	if sp, set, err := spaceFingerprintPolicyTx(ctx, q, s.db.Rebind, scope.space); err != nil {
		s.fpPlaneWarn("space:"+scope.space, "fingerprint policy: space row ignored", "space", scope.space, "err", err.Error())
	} else if set {
		apply("space:"+scope.space, sp)
	}
	if pp, set, err := projectFingerprintPolicy(ctx, q, s.db.Rebind, project); err != nil {
		s.fpPlaneWarn("project:"+project, "fingerprint policy: project row ignored",
			"project", project, "err", err.Error())
	} else if set {
		apply("project:"+project, pp)
	}
	return cfg
}

// fpWarnEvery bounds corrupt-plane warn repeats (fix round M-g): the
// resolver runs on every failure's hot path, so a corrupt row logs one
// line per plane key per window — never a per-result log storm.
const fpWarnEvery = time.Minute

// activeSyncTypes answers the sync types whose FACTS seed for one
// project under the resolved cfg (the owner's active-set ruling): the
// ACTIVE windows (default [top, bottom]; case_* opt-in via enabled[])
// EXTENDED by the selector's own windows — the coherence law: a
// primary selection is the strongest opt-in, matching's needs never
// fall out of storage, and a knob flip can never silently over-split
// by seeding policy — plus the message identity (the suggest tier's
// always-on backbone; it is not one of the owner's "4").
func (s *Service) activeSyncTypes(cfg FingerprintConfig) []string {
	set := map[string]bool{}
	order := make([]string, 0, 5)
	add := func(t string) {
		if t != "" && !set[t] {
			set[t] = true
			order = append(order, t)
		}
	}
	if cfg.ActiveTypes == nil {
		add(FPTypeTop)
		add(FPTypeBottom)
	} else {
		for _, w := range cfg.ActiveTypes {
			add(w)
		}
	}
	// the coherence extension: the resolved selector's own windows —
	// and the DECLARED fallback's (fix round: a fallback outside the
	// active set would seed no facts and the fallback would be dead —
	// the declared window is as much a matching need as the primary's)
	if isBuiltinWindow(cfg.Fallback) {
		add(cfg.Fallback)
	}
	switch {
	case cfg.MatchType == "" || cfg.MatchType == FPTypeAuto:
		if cfg.CaseScoped {
			add(FPTypeCaseTop)
			add(FPTypeCaseBottom)
		} else {
			add(FPTypeTop)
			add(FPTypeBottom)
		}
	case isBuiltinWindow(cfg.MatchType):
		add(cfg.MatchType)
	}
	add(FPTypeMessage)
	return order
}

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

// --- the JS family's policy-save hook + plane grammar -------------------------
//
// (openspec add-js-detector-runtime, task 7) The fingerprint-policy save
// path resolves every js:* entry of primary/match_type, suggest and
// enabled/plugin_types against the DETECTORS TABLE in the SAVING plane's
// org before the write lands. The KV planes validate SHAPE only — the
// packages cannot see the registry or the table — so this hook is
// mounted at the SERVER's settings handlers (routes_settings.go), where
// the org is stamped and the table is reachable. The resolution is
// TABLE-BASED, never runtime-based: a switched-off runtime's saved
// policy still validates (the kill switch is never consulted here).
//
// THE TIER GRAMMAR: a tier's names are listable only at-or-inside the
// tier's owner plane. The instance and boot planes (the OPERATOR planes)
// reject js:* outright — tenant-authored executable content is never
// nameable there; the org plane lists js:g.* ONLY (a project-tier row is
// one project's — enabling it org-wide would silently no-op elsewhere or
// force cross-project execution nobody authored); the space plane js:g.*
// and js:s.*; the project plane js:g.*, js:s.* and its OWN js:p.*.

// PolicyPlane names the plane a fingerprint policy is saved on.
type PolicyPlane string

// The planes (the boot plane is not a saved plane — its grammar lives in
// settings.go's applyActiveTypes).
const (
	PolicyPlaneInstance PolicyPlane = "instance" // the triage.fingerprint settings row
	PolicyPlaneOrg      PolicyPlane = "org"      // org_settings
	PolicyPlaneSpace    PolicyPlane = "space"    // space_settings
	PolicyPlaneProject  PolicyPlane = "project"  // project_settings
)

// PolicyVantage is what the save-time hook knows about the SAVING plane:
// its org, and the entity the plane names (the space; the project and
// its CURRENT space).
type PolicyVantage struct {
	Plane   PolicyPlane
	Org     string // the saving plane's org (every tenant plane)
	Space   string // the space plane's space
	Project string // the project plane's project
}

// jsPlaneTiers lists the js tiers a plane may name (the grammar).
func jsPlaneTiers(plane PolicyPlane) []string {
	switch plane {
	case PolicyPlaneOrg:
		return []string{JSTierOrg}
	case PolicyPlaneSpace:
		return []string{JSTierOrg, JSTierSpace}
	case PolicyPlaneProject:
		return []string{JSTierOrg, JSTierSpace, JSTierProject}
	}
	return nil // the instance plane: no js tier at all
}

// jsTierAllowed answers whether tier is in the plane's grammar.
func jsTierAllowed(allowed []string, tier string) bool {
	for _, t := range allowed {
		if t == tier {
			return true
		}
	}
	return false
}

// jsPlaneVocabulary renders a plane's allowed js tiers for the honest
// 400 (the instance plane names its law instead).
func jsPlaneVocabulary(plane PolicyPlane) string {
	switch plane {
	case PolicyPlaneOrg:
		return "the org plane may name js:g.* only"
	case PolicyPlaneSpace:
		return "the space plane may name js:g.* and js:s.*"
	case PolicyPlaneProject:
		return "the project plane may name js:g.*, js:s.* and its own js:p.*"
	}
	return "the instance and boot planes are operator planes and never name tenant-authored executable content (no js:* entry); enable js detectors on the org, space and project planes"
}

// JSPolicyEntry is one js:* entry of a saved policy: the field it rode
// and the type name.
type JSPolicyEntry struct {
	Field string // primary | match_type | suggest | enabled | plugin_types
	Name  string
}

// JSPolicyEntries lists every js:* entry of one policy — the selectors
// (primary, and match_type — the legacy spelling of the same field), the
// suggest list and the active set (enabled, and plugin_types — its legacy
// spelling). Order is stable: selectors, suggest, enabled.
func JSPolicyEntries(p FingerprintPolicy) []JSPolicyEntry {
	var out []JSPolicyEntry
	for _, sel := range []struct{ field, val string }{
		{"primary", p.Primary}, {"match_type", p.MatchType},
	} {
		if isJSTypeName(sel.val) {
			out = append(out, JSPolicyEntry{Field: sel.field, Name: sel.val})
		}
	}
	for _, st := range p.Suggest {
		if isJSTypeName(st) {
			out = append(out, JSPolicyEntry{Field: "suggest", Name: st})
		}
	}
	for _, et := range p.Enabled {
		if isJSTypeName(et) {
			out = append(out, JSPolicyEntry{Field: "enabled", Name: et})
		}
	}
	for _, pt := range p.PluginTypes {
		if isJSTypeName(pt) {
			out = append(out, JSPolicyEntry{Field: "plugin_types", Name: pt})
		}
	}
	return out
}

// CheckJSPolicy is THE SAVE-TIME HOOK's core: every js:* entry of the
// policy must (1) sit inside the saving plane's tier grammar, (2) in a
// suggest list never be a primary-role type (the role law — every js
// detector is primary; the suggest role is deferred), and (3) resolve to
// a LIVE detectors row the saving plane's org owns at that tier — the
// org itself for js:g.*, the plane's space for js:s.* (the project's
// CURRENT space on the project plane), the plane's project for js:p.*.
// The first failing entry names the honest 400. A nil service (a
// hand-built server) and an empty vantage org answer nothing — the shape
// validation downstream still runs.
func (s *Service) CheckJSPolicy(ctx context.Context, v PolicyVantage, p FingerprintPolicy) error {
	entries := JSPolicyEntries(p)
	if s == nil || len(entries) == 0 {
		return nil
	}
	allowed := jsPlaneTiers(v.Plane)
	// THE SAVING PLANE'S ORG is a property of the plane's ENTITY: an
	// instance-scoped principal (an operator) carries no org stamp on the
	// space plane, and the project chain stamps project routes — either
	// way the org that owns the save is the space's / the project's.
	if v.Org == "" {
		switch v.Plane {
		case PolicyPlaneSpace:
			v.Org = s.orgOfTable(ctx, "spaces", v.Space)
		case PolicyPlaneProject:
			v.Org = s.orgOfTable(ctx, "projects", v.Project)
		}
	}
	for _, e := range entries {
		name, _ := parseJSType(e.Name)
		// (1) THE GRAMMAR
		if !jsTierAllowed(allowed, name.tier) {
			return badReq("fingerprint policy: %s entry %q is not nameable here — %s", e.Field, e.Name, jsPlaneVocabulary(v.Plane))
		}
		// (2) THE ROLE LAW (the registry answers: a js detector is primary)
		if e.Field == "suggest" && s.detectors.TypeRole(e.Name) == RolePrimary {
			return badReq("fingerprint policy: suggest entry %q names a primary-role (attach-eligible) type — the suggest list is routing hints only", e.Name)
		}
	}
	if v.Org == "" {
		return nil // no saving org stamped: the shape validation is the plane's own
	}
	// (3) THE RESOLUTION — the saving plane's chain, never the actor's org
	// and never a global namespace. On the project plane js:s.* resolves
	// against the project's CURRENT space (the chain's own read).
	if v.Plane == PolicyPlaneProject && v.Project != "" {
		if scope := scopeOf(ctx, s.db.Read, s.db.Rebind, v.Project); scope.org == v.Org {
			v.Space = scope.space
		}
	}
	owner := func(tier string) string {
		switch tier {
		case JSTierOrg:
			return v.Org
		case JSTierSpace:
			return v.Space
		case JSTierProject:
			return v.Project
		}
		return ""
	}
	for _, e := range entries {
		name, _ := parseJSType(e.Name)
		if !s.jsLiveRow(ctx, v.Org, name.tier, owner(name.tier), name.slug) {
			return badReq("fingerprint policy: %s entry %q resolves to no live JS detector this plane's organization owns at that tier — %s", e.Field, e.Name, jsPlaneVocabulary(v.Plane))
		}
	}
	return nil
}

// orgOfTable answers the org_id of one row ("" when it does not exist).
func (s *Service) orgOfTable(ctx context.Context, table, id string) string {
	if id == "" {
		return ""
	}
	var org string
	// table is one of two compile-time constants of this file (no input
	// reaches it); the id stays parameterized.
	// nosemgrep: go-sql-string-concat
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT org_id FROM `+table+` WHERE id = ?`), id).Scan(&org); err != nil {
		return ""
	}
	return org
}

// jsLiveRow answers whether (org, tier, owner, slug) names a LIVE
// detectors row — the four-part key under soft delete. One indexed point
// read; a read failure answers false (fail closed at save time).
func (s *Service) jsLiveRow(ctx context.Context, org, tier, owner, slug string) bool {
	if org == "" || owner == "" {
		return false
	}
	var one int
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT 1 FROM js_detectors WHERE org_id = ? AND tier = ? AND owner_id = ? AND slug = ? AND deleted_at IS NULL`),
		org, tier, owner, slug).Scan(&one)
	return err == nil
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

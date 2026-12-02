// Settings planes & project properties (openspec add-project-properties,
// backend slice): the per-project settings plane the requirements change
// started, generalized — a typed KV for project properties, the label-kind
// registry (defaults merged with stored rows; drafts discovered at ingest),
// filter groups, per-principal user prefs, and the effective-settings
// resolution (user > project > global > built-in, every value stating its
// source). Export/import: one schema-versioned JSON doc per plane, preview
// diff + apply, unknown shapes refused (alpha honesty — no cross-version
// ceremony, just honest refusal).
//
// The global plane's export/import is composed server-side (routes_settings)
// from the config package's settings + vars services; the doc/diff types
// live here so every plane shares one shape.
package query

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/metrics"
	"github.com/burgdev/testorama/internal/model"
)

// --- key/value planes -----------------------------------------------------------

// settingKeyRe is the identifier shape a project-settings or user-pref key
// must have (namespaced dots allowed: ui.theme, table.columns).
var settingKeyRe = regexp.MustCompile(`^[a-z][a-z0-9_.\-]{0,63}$`)

// SettingEntry is one KV row on the project or user plane.
type SettingEntry struct {
	Key       string          `json:"key"`
	Value     json.RawMessage `json:"value"`
	UpdatedAt int64           `json:"updatedAt"`
	UpdatedBy string          `json:"updatedBy,omitempty"`
}

// maxSettingValue bounds one KV value (JSON bytes).
const maxSettingValue = 4096

// validateSettingKey checks the key shape.
func validateSettingKey(key string) *ingest.APIError {
	if !settingKeyRe.MatchString(key) {
		return badReq("bad-settings-key",
			"key %q is not a settings key (want [a-z] then [a-z0-9_.-], max 64 chars)", key)
	}
	return nil
}

// overlappingKeys are the keys resolved across planes (user > project >
// global); their value shapes are validated on every plane's write so the
// effective read can trust them. report_tree_group rides LAST: appending
// keeps every existing consumer's entry order byte-stable (V3-E).
var overlappingKeys = []string{"theme", "density", "default_group_by", "table_columns", "default_project", "report_tree_group"}

// uiKeyPrefix is the KV tier's key namespace on the ORG plane (the
// "ui." prefix survives from the retired global tier — org_settings
// rows "ui.<key>" answer exactly the keys the instance settings rows
// used to).
const uiKeyPrefix = "ui."

var themeVocab = []string{"system", "light", "dark"}
var densityVocab = []string{"comfortable", "compact"}

// ReportTreeGroupKey is the report-tree group MODE setting (V3-E
// group-tests-by-defect): "none" (the classic group_by hierarchy; the
// built-in default — no behavior change without opt-in) or "defect"
// (results grouped under their confirmed defect). Resolved across every
// tier (user > project > space > org > default) by EffectiveSettings;
// the tree endpoint's explicit group= param wins over this default.
const ReportTreeGroupKey = "report_tree_group"

// reportTreeGroupVocab is the key's closed value set (the honest 400).
var reportTreeGroupVocab = []string{"none", "defect"}

// validateSettingValue checks known overlapping keys' shapes; unknown keys
// pass (the planes are open KVs — the registry refuses junk shapes only
// where a shape is defined).
func validateSettingValue(key string, raw json.RawMessage) *ingest.APIError {
	if len(raw) > maxSettingValue {
		return badReq("bad-settings-value", "value for %s exceeds %d bytes", key, maxSettingValue)
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return badReq("bad-settings-value", "value for %s is not valid JSON: %v", key, err)
	}
	strIn := func(vocab []string) *ingest.APIError {
		s, _ := v.(string)
		for _, want := range vocab {
			if s == want {
				return nil
			}
		}
		return badReq("bad-settings-value", "%s must be one of %s", key, strings.Join(vocab, "|"))
	}
	switch key {
	case "theme":
		return strIn(themeVocab)
	case "density":
		return strIn(densityVocab)
	case ReportTreeGroupKey:
		// The report-tree group mode (V3-E): OFF by default — the setting
		// only ever narrows to defect grouping, never widens anything else.
		return strIn(reportTreeGroupVocab)
	case "default_group_by":
		s, _ := v.(string)
		if s == "" || len(s) > 128 {
			return badReq("bad-settings-value", "default_group_by must be a group key (1-128 chars)")
		}
	case "default_project":
		s, _ := v.(string)
		if len(s) > 128 {
			return badReq("bad-settings-value", "default_project must be a project id (max 128 chars)")
		}
	case "table_columns":
		list, ok := v.([]any)
		if !ok {
			return badReq("bad-settings-value", "table_columns must be an array of column ids")
		}
		for _, c := range list {
			s, ok := c.(string)
			if !ok || s == "" || len(s) > 128 {
				return badReq("bad-settings-value", "table_columns entries must be column id strings")
			}
		}
	case "grouping_options":
		// The report/tree grouping tabs (add-grouping-settings, evolved by
		// add-report-refinements item 9 — the user's law, verbatim: "Flat
		// must be selectable; drop Files from the dropdown; the hierarchy
		// grouping is CONFIGURED IN SETTINGS: flat/package/behaviour/suites
		// are the default set, every entry hide-able (and hide-all), only
		// Flat + Suites visible by default"): an ORDERED array over the
		// plural tab vocabulary. Subset, duplicates refused, order verbatim;
		// an EMPTY array is the stored hide-all (only the web's always-
		// offered Flat list remains); the honest 400 names the accepted list.
		// report-v3 custom hierarchies extend the vocabulary: a
		// "custom:<id>" token references a custom_groupings definition —
		// shape-checked here (the id), existence-checked at READ (a token
		// whose definition is gone renders nothing, self-healing).
		list, ok := v.([]any)
		if !ok {
			return badReq("bad-settings-value",
				"grouping_options must be an ordered array of grouping tabs (accepted: %s | custom:<id>)", groupingTabVocab)
		}
		if len(list) > len(groupingTabs)+customGroupingMax {
			return badReq("bad-settings-value",
				"grouping_options lists %d tabs but at most %d exist (accepted: %s | custom:<id>)", len(list), len(groupingTabs)+customGroupingMax, groupingTabVocab)
		}
		seen := map[string]bool{}
		for _, e := range list {
			s, ok := e.(string)
			if !ok {
				return badReq("bad-settings-value",
					"grouping_options entries must be grouping tabs (accepted: %s | custom:<id>)", groupingTabVocab)
			}
			if _, custom := parseCustomGroupingToken(s); custom {
				// shape only: the definition lookup is the read side's job
				// (the editor writes both keys in one PUT; a stale token
				// self-heals by vanishing from the effective list)
			} else if groupingTabKeys[s] == "" {
				return badReq("bad-settings-value",
					"grouping_options entries must be grouping tabs (accepted: %s | custom:<id>)", groupingTabVocab)
			}
			if seen[s] {
				return badReq("bad-settings-value",
					"grouping_options lists %q twice (each tab once, order preserved; accepted: %s)", s, groupingTabVocab)
			}
			seen[s] = true
		}
	case CustomGroupingKey:
		// report-v3 custom label hierarchies: the DEFINITIONS the
		// grouping_options tokens reference (shape above; cross-key
		// consistency is the read side's self-heal).
		var list []CustomGrouping
		if err := json.Unmarshal(raw, &list); err != nil {
			return badReq("bad-settings-value", "custom_groupings must be an array of {id, name, icon?, levels}")
		}
		return validateCustomGroupings(list)
	case StaleKey:
		// The removed-tests window (add-deletion-hiding): a non-negative
		// integer of days; 0 disables the "not seen in N days" facet.
		n, ok := v.(float64)
		if !ok || n != float64(int(n)) || n < 0 || n > 3650 {
			return badReq("bad-settings-value", "%s must be a whole number of days (0-3650; 0 disables the stale facet)", StaleKey)
		}
	case ResolutionPolicyKey:
		// The project's defect-resolution policy (add-resolution-
		// policies): a PARTIAL {mode?, n?, withinDays?} object — absent
		// fields inherit the global plane, then the built-in default.
		// Shape only here (mirrors internal/triage's ParseResolutionPolicy
		// bounds; the semantics live in the triage package — the two
		// packages cannot import each other, so the shape is stated twice,
		// each side referencing the other in comments).
		obj, ok := v.(map[string]any)
		if !ok {
			return badReq("bad-settings-value", "%s must be an object with mode | n | withinDays (partial fields inherit global, then default)", ResolutionPolicyKey)
		}
		if len(obj) > 3 {
			return badReq("bad-settings-value", "%s accepts only mode | n | withinDays", ResolutionPolicyKey)
		}
		for k, fv := range obj {
			switch k {
			case "mode":
				m, _ := fv.(string)
				if m != "manual" && m != "occurrence" && m != "quietWindow" {
					return badReq("bad-settings-value", "%s.mode must be manual | occurrence | quietWindow, got %q", ResolutionPolicyKey, m)
				}
			case "n":
				n, ok := fv.(float64)
				if !ok || n != float64(int(n)) || n < 1 || n > 50 {
					return badReq("bad-settings-value", "%s.n must be a whole number 1-50 (consecutive green runs)", ResolutionPolicyKey)
				}
			case "withinDays":
				n, ok := fv.(float64)
				if !ok || n != float64(int(n)) || n < 0 || n > 3650 {
					return badReq("bad-settings-value", "%s.withinDays must be a whole number of days (0-3650; 0 = unbounded)", ResolutionPolicyKey)
				}
			default:
				return badReq("bad-settings-value", "%s accepts only mode | n | withinDays (unknown field %q)", ResolutionPolicyKey, k)
			}
		}
	case FingerprintPolicyKey:
		// The project's fingerprint policy (add-triage-fingerprint-scope,
		// EXTENDED additively by add-fingerprint-types and
		// add-detection-policy): a PARTIAL object in ONE of two dialects —
		// legacy {case_scoped?, signature_anchor?, match_type?,
		// plugin_types?} or detection {primary?, fallback?, suggest?,
		// enabled?, detectors?} — absent fields inherit the next plane
		// (space > org > the triage.fingerprint settings row), then the
		// defaults. MIXING the dialects in one layer is the 400 (one
		// statement, one spelling); an explicitly EMPTY suggest/enabled
		// list is meaningful (the opt-out — list-replaces, never unions).
		// Shape only here (mirrors internal/triage's
		// ParseFingerprintPolicy vocabulary; the semantics and the
		// registry-aware checks — the role law, the detectors'
		// ConfigSchemas — live in the triage package; the two packages
		// cannot import each other, so the shape is stated twice, each
		// side referencing the other in comments).
		obj, ok := v.(map[string]any)
		if !ok {
			return badReq("bad-settings-value", "%s must be an object with case_scoped | signature_anchor | match_type | plugin_types OR primary | fallback | suggest | enabled | detectors (partial fields inherit the planes, then default)", FingerprintPolicyKey)
		}
		var legacyN, detectionN, unknown []string
		for k, fv := range obj {
			switch k {
			case "case_scoped", "signature_anchor", "match_type", "plugin_types":
				legacyN = append(legacyN, k)
				if aerr := validateLegacyPolicyField(k, fv); aerr != nil {
					return aerr
				}
			case "primary", "fallback", "suggest", "enabled", "detectors":
				detectionN = append(detectionN, k)
				if aerr := validateDetectionPolicyField(k, fv); aerr != nil {
					return aerr
				}
			default:
				unknown = append(unknown, k)
			}
		}
		if len(unknown) > 0 {
			return badReq("bad-settings-value", "%s accepts only case_scoped | signature_anchor | match_type | plugin_types | primary | fallback | suggest | enabled | detectors (unknown field %q)", FingerprintPolicyKey, unknown[0])
		}
		if len(legacyN) > 0 && len(detectionN) > 0 {
			return badReq("bad-settings-value", "%s mixes the legacy fields (%s) with the detection fields (%s) — spell one layer one way", FingerprintPolicyKey, strings.Join(legacyN, ", "), strings.Join(detectionN, ", "))
		}
		// the same-layer coherence law (the active-set ruling): a primary
		// spelled beside the enabled list needs its own windows in it (the
		// mirror of the triage parse; across layers the resolver's
		// coherence law extends storage instead).
		if primary, ok := obj["primary"].(string); ok && primary != "" {
			if list, hasList := obj["enabled"].([]any); hasList && len(list) > 0 {
				inList := map[string]bool{}
				for _, e := range list {
					if s, ok := e.(string); ok {
						inList[s] = true
					}
				}
				for _, w := range querySelectorWindows(primary) {
					if !inList[w] {
						return badReq("bad-settings-value", "%s.primary %q needs %q active — add it to this layer's enabled list (or drop the enabled key and let the planes inherit)", FingerprintPolicyKey, primary, w)
					}
				}
			}
		}
	case model.CaseVersionLabelKey:
		// The revision version tag source (openspec add-case-descriptions-
		// versions): a QUALIFIED key label:<kind> | property:<key>, or ""
		// (off — revisions stay untagged). Resolves project > global
		// (the settings row of the same name); shape only here, the tag
		// capture semantics live in this package's casedesc.go. The value
		// must be a STRING — a number's failed type assertion would read
		// as "" and slip through the off state.
		s, ok := v.(string)
		if !ok {
			return badReq("bad-settings-value", "%s must be a string (\"\", label:<kind> or property:<key>)", model.CaseVersionLabelKey)
		}
		if _, perr := model.ParseCaseVersionKey(s); perr != nil {
			return badReq("bad-settings-value", "%s must be \"\", label:<kind> or property:<key> (%v)", model.CaseVersionLabelKey, perr)
		}
	case ImportCategoriesSetting:
		// The Allure categories import toggle (openspec
		// add-categories-import): a BOOLEAN on both planes — project >
		// global > default ON, never user-overridable (the key is not in
		// overlappingKeys). Shape only here; the seeder's OFF path (skip
		// the categories file entirely) lives in internal/triage.
		if _, ok := v.(bool); !ok {
			return badReq("bad-settings-value", "%s must be a boolean (true = seed defect-pattern suggestions from imported Allure categories, default true)", ImportCategoriesSetting)
		}
	}
	return nil
}

// detectorMaxTypesCapMirror mirrors internal/triage's
// triage.detector_max_types knob (add-async-detector-substrate): the
// same env var (TESTORAMA_TRIAGE_DETECTOR_MAX_TYPES), the same bounds
// (1…16), the same default (8) — one process, one cap; the yaml
// spelling resolves inside the triage package's loader and shares the
// env overlay's value there.
func detectorMaxTypesCapMirror() int {
	n := 8
	if raw := strings.TrimSpace(os.Getenv("TESTORAMA_TRIAGE_DETECTOR_MAX_TYPES")); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil {
			n = v
		}
	}
	if n < 1 {
		n = 1
	}
	if n > 16 {
		n = 16
	}
	return n
}

// isQueryBuiltinWindow mirrors internal/triage's window vocabulary
// (the fingerprint windows — the active-set ruling's "all 4" — plus
// assertion_strict, the fifth window, add-assertion-strict: opt-in
// via enabled[], never default-computed).
func isQueryBuiltinWindow(t string) bool {
	switch t {
	case "top", "bottom", "case_top", "case_bottom", "assertion_strict":
		return true
	}
	return false
}

// querySelectorWindows mirrors internal/triage's selectorWindows: the
// windows a primary selector needs inside the same layer's enabled
// list (the same-layer coherence law's mirror).
func querySelectorWindows(sel string) []string {
	switch sel {
	case "auto":
		return []string{"top", "bottom"}
	case "top", "bottom", "case_top", "case_bottom", "assertion_strict":
		return []string{sel}
	}
	return nil
}

// validateLegacyPolicyField checks one LEGACY-dialect field of the
// fingerprint policy (the add-triage-fingerprint-scope +
// add-fingerprint-types vocabulary — extracted from the
// FingerprintPolicyKey case so both dialects read symmetrically).
func validateLegacyPolicyField(k string, fv any) *ingest.APIError {
	switch k {
	case "case_scoped":
		if _, ok := fv.(bool); !ok {
			return badReq("bad-settings-value", "%s.case_scoped must be a boolean (true = one defect per case+signature, the historical shape)", FingerprintPolicyKey)
		}
	case "signature_anchor":
		a, _ := fv.(string)
		if a != "top" && a != "bottom" && a != "auto" {
			return badReq("bad-settings-value", "%s.signature_anchor must be top | bottom | auto, got %q", FingerprintPolicyKey, a)
		}
	case "match_type":
		// the matching-type selector (the typed world): auto | a
		// concrete builtin (the four windows + assertion_strict — the
		// fifth window, add-assertion-strict) | an async family name.
		// Shape only — the async family's liveness and the role law are
		// the triage package's call.
		m, _ := fv.(string)
		if m != "auto" && m != "top" && m != "bottom" && m != "case_top" && m != "case_bottom" && m != "assertion_strict" &&
			!strings.HasPrefix(m, "plugin:") && !strings.HasPrefix(m, "js:") {
			return badReq("bad-settings-value", "%s.match_type must be auto | top | bottom | case_top | case_bottom | assertion_strict | plugin:<id>, got %q", FingerprintPolicyKey, m)
		}
	case "plugin_types":
		// the plugin-type compute gate: an array of plugin:<id> type
		// names whose typed facts store per failing result.
		list, ok := fv.([]any)
		if !ok {
			return badReq("bad-settings-value", "%s.plugin_types must be an array of plugin:<id> type names", FingerprintPolicyKey)
		}
		for _, e := range list {
			s, ok := e.(string)
			if !ok || !strings.HasPrefix(s, "plugin:") || len(s) > 71 {
				return badReq("bad-settings-value", "%s.plugin_types entries must be plugin:<id> type names", FingerprintPolicyKey)
			}
		}
	}
	return nil
}

// validateDetectionPolicyField checks one DETECTION-dialect field of
// the fingerprint policy (add-detection-policy): the vocabulary
// mirror of internal/triage's validateDetectionFields — primary /
// fallback / suggest / enabled / detectors, shape only (the registry
// answers the role law and the ConfigSchemas on the triage side).
func validateDetectionPolicyField(k string, fv any) *ingest.APIError {
	switch k {
	case "primary":
		// the primary selector: auto (the rule over stored types) | a
		// concrete builtin (the four windows + assertion_strict) | an
		// async family name. "message" is deliberately absent — a
		// suggest-only type can never be a primary (the role law; the
		// triage-side parse rejects it too).
		m, _ := fv.(string)
		if m != "auto" && m != "top" && m != "bottom" && m != "case_top" && m != "case_bottom" && m != "assertion_strict" &&
			!strings.HasPrefix(m, "plugin:") && !strings.HasPrefix(m, "js:") {
			return badReq("bad-settings-value", "%s.primary must be auto | top | bottom | case_top | case_bottom | assertion_strict | plugin:<id>, got %q (a suggest-only type can never be a primary)", FingerprintPolicyKey, m)
		}
	case "fallback":
		// the DECLARED builtin fallback: a concrete builtin type — a
		// stored fact family that always exists. auto is a rule over
		// types, not a type; async names inherit the primary's own
		// availability problem; message is suggest-only by law; and
		// assertion_strict has HOLES (trace-less failures mint no fact
		// — add-assertion-strict §6), so a fallback selection could
		// strand exactly the failures that need it: NOT accepted here.
		m, _ := fv.(string)
		if m != "top" && m != "bottom" && m != "case_top" && m != "case_bottom" {
			return badReq("bad-settings-value", "%s.fallback must be top | bottom | case_top | case_bottom, got %q", FingerprintPolicyKey, m)
		}
	case "suggest":
		// the ORDERED suggest list: suggest-role types only — the
		// message identity or async family names (the builtin windows
		// are attach tiers). An EMPTY list is the explicit opt-out.
		list, ok := fv.([]any)
		if !ok {
			return badReq("bad-settings-value", "%s.suggest must be an array of suggest-role types (message | plugin:<id> | js:<g|s|p>.<slug>)", FingerprintPolicyKey)
		}
		for _, e := range list {
			s, ok := e.(string)
			if !ok || (s != "message" && !strings.HasPrefix(s, "plugin:") && !strings.HasPrefix(s, "js:")) {
				return badReq("bad-settings-value", "%s.suggest entries must be suggest-role types (message | plugin:<id> | js:<g|s|p>.<slug>); the builtin windows — including assertion_strict — are primaries", FingerprintPolicyKey)
			}
		}
	case "enabled":
		// the ACTIVE SET (the owner's ruling, 2026-11-21: "All 4 should
		// be available, but per default only top and bottom should be
		// active..."): ONE list over the fingerprint windows (top |
		// bottom | case_top | case_bottom | assertion_strict — the
		// fifth window, add-assertion-strict, opt-in; the default being
		// [top, bottom], which an EMPTY list also spells) and the async
		// families (plugin:/js: — the old plugin_types spelling's
		// detection-side name). A spelled list REPLACES the outer
		// plane's (never unions); message is refused (the suggest
		// backbone is always on, not a list entry). NOTE for surfaces
		// rendering this vocabulary: assertion_strict splits on line
		// numbers and literal values (identical messages at different
		// lines or with different values are different defects).
		list, ok := fv.([]any)
		if !ok {
			return badReq("bad-settings-value", "%s.enabled must be an array of active types (top | bottom | case_top | case_bottom | assertion_strict | plugin:<id> | js:<g|s|p>.<slug>; the default is [top, bottom])", FingerprintPolicyKey)
		}
		if len(list) > 16 {
			return badReq("bad-settings-value", "%s.enabled lists %d entries, at most 16 (the active set is small by design)", FingerprintPolicyKey, len(list))
		}
		// THE DETECTOR CAP's query-plane mirror (add-async-detector-
		// substrate, surface a): the async-family entries of enabled[]
		// stay at most triage.detector_max_types — the same knob
		// internal/triage's SetGlobalFingerprintPolicy enforces (the
		// packages cannot import each other, so the shape is stated
		// twice, cross-referenced; the VALUE rides the same env var the
		// triage knob reads, one process one cap).
		asyncN := 0
		for _, e := range list {
			if s, ok := e.(string); ok && (strings.HasPrefix(s, "plugin:") || strings.HasPrefix(s, "js:")) {
				asyncN++
			}
		}
		if asyncN > detectorMaxTypesCapMirror() {
			return badReq("bad-settings-value", "%s.enabled lists %d async-family entries, at most triage.detector_max_types=%d (the stored async types per failure beyond the builtins — raise the knob to go higher)", FingerprintPolicyKey, asyncN, detectorMaxTypesCapMirror())
		}
		seen := map[string]bool{}
		for _, e := range list {
			s, ok := e.(string)
			if !ok || (!isQueryBuiltinWindow(s) && !strings.HasPrefix(s, "plugin:") && !strings.HasPrefix(s, "js:")) || len(s) > 78 {
				return badReq("bad-settings-value", "%s.enabled entries must be active types (top | bottom | case_top | case_bottom | assertion_strict | plugin:<id> | js:<g|s|p>.<slug>); the default is [top, bottom] and message is always on", FingerprintPolicyKey)
			}
			if seen[s] {
				return badReq("bad-settings-value", "%s.enabled lists %q twice (the active set is a set)", FingerprintPolicyKey, s)
			}
			seen[s] = true
		}
	case "detectors":
		// the per-detector config map: detector id -> config object.
		// Shape only here — the ids' registration and the values'
		// ConfigSchema validation are the triage registry's answer
		// (the packages cannot import each other).
		m, ok := fv.(map[string]any)
		if !ok {
			return badReq("bad-settings-value", "%s.detectors must be an object of detector id -> config (null or {} for a detector's defaults)", FingerprintPolicyKey)
		}
		for id, cfgv := range m {
			if !settingKeyRe.MatchString(id) {
				return badReq("bad-settings-value", "%s.detectors keys must be detector ids ([a-z0-9-]), got %q", FingerprintPolicyKey, id)
			}
			if cfgv == nil {
				continue // the detector's defaults
			}
			if _, ok := cfgv.(map[string]any); !ok {
				return badReq("bad-settings-value", "%s.detectors.%s must be an object (or null for the detector's defaults)", FingerprintPolicyKey, id)
			}
		}
	}
	return nil
}

// validateKV validates a whole values map (key shape + value shape).
func validateKV(values map[string]json.RawMessage) *ingest.APIError {
	if len(values) > 128 {
		return badReq("bad-settings-body", "at most 128 keys per write")
	}
	for k, raw := range values {
		if aerr := validateSettingKey(k); aerr != nil {
			return aerr
		}
		if aerr := validateSettingValue(k, raw); aerr != nil {
			return aerr
		}
	}
	return nil
}

// projectExistsRow is the shared existence check (404s unknown projects —
// the settings surfaces are per-project, not existence oracles).
func (s *Service) projectExistsRow(ctx context.Context, org, project string) *ingest.APIError {
	var one int
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT 1 FROM projects WHERE id = ?`), project).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return notFound("project", project)
	}
	if err != nil {
		return s.internalQ(err)
	}
	return nil
}

// ListProjectSettings reads the project-plane KV (absent project 404s).
func (s *Service) ListProjectSettings(ctx context.Context, org, project string) ([]SettingEntry, *ingest.APIError) {
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return nil, aerr
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT key, value, updated_at, updated_by FROM project_settings WHERE project_id = ? ORDER BY key`), project)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()
	out := []SettingEntry{}
	for rows.Next() {
		var e SettingEntry
		var raw []byte // jsonv2 RawMessage is not sql-scannable; bridge via bytes
		if err := rows.Scan(&e.Key, &raw, &e.UpdatedAt, &e.UpdatedBy); err != nil {
			return nil, s.internalQ(err)
		}
		e.Value = json.RawMessage(raw)
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		return nil, s.internalQ(err)
	}
	return out, nil
}

// SetProjectSettings merges validated keys into the project KV (one
// transaction; keys absent from the body stay untouched — deletion is the
// DELETE route).
func (s *Service) SetProjectSettings(ctx context.Context, org, project, actor string,
	values map[string]json.RawMessage) *ingest.APIError {
	if aerr := validateKV(values); aerr != nil {
		return aerr
	}
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return aerr
	}
	return s.writeSettingsKV(ctx, "project_settings", "project_id", project, actor, values)
}

// DeleteProjectSetting removes one project KV row (404 when absent).
func (s *Service) DeleteProjectSetting(ctx context.Context, org, project, key string) *ingest.APIError {
	if aerr := validateSettingKey(key); aerr != nil {
		return aerr
	}
	res, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`DELETE FROM project_settings WHERE project_id = ? AND key = ?`), project, key)
	if err != nil {
		return s.internalQ(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return notFound("setting", key)
	}
	return nil
}

// --- space plane (add-spaces) -----------------------------------------------------

// spaceExistsRow is the shared existence check for the space KV plane
// (404s unknown spaces — same posture as the project surface). org
// (when non-empty) keys the check on (org, space) — a foreign-org
// space is the same 404 as an unknown one (add-audit-fixes-3 finding
// 1: the KV plane never answers outside the caller's tenant).
func (s *Service) spaceExistsRow(ctx context.Context, org, spaceID string) *ingest.APIError {
	var one int
	q, args := `SELECT 1 FROM spaces WHERE id = ?`, []any{spaceID}
	if org != "" {
		q += ` AND org_id = ?`
		args = append(args, org)
	}
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(q), args...).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return notFound("space", spaceID)
	}
	if err != nil {
		return s.internalQ(err)
	}
	return nil
}

// ListSpaceSettings reads the space-plane KV (absent space 404s).
func (s *Service) ListSpaceSettings(ctx context.Context, org, spaceID string) ([]SettingEntry, *ingest.APIError) {
	if aerr := s.spaceExistsRow(ctx, org, spaceID); aerr != nil {
		return nil, aerr
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT key, value, updated_at, updated_by FROM space_settings WHERE space_id = ? ORDER BY key`), spaceID)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()
	out := []SettingEntry{}
	for rows.Next() {
		var e SettingEntry
		var raw []byte
		if err := rows.Scan(&e.Key, &raw, &e.UpdatedAt, &e.UpdatedBy); err != nil {
			return nil, s.internalQ(err)
		}
		e.Value = json.RawMessage(raw)
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		return nil, s.internalQ(err)
	}
	return out, nil
}

// SetSpaceSettings merges validated keys into the space KV (the middle
// plane of the effective resolution — user > project > space > global).
// org keys the write on (org, space) like the read.
func (s *Service) SetSpaceSettings(ctx context.Context, org, spaceID, actor string,
	values map[string]json.RawMessage) *ingest.APIError {
	if aerr := validateKV(values); aerr != nil {
		return aerr
	}
	if aerr := s.spaceExistsRow(ctx, org, spaceID); aerr != nil {
		return aerr
	}
	return s.writeSettingsKV(ctx, "space_settings", "space_id", spaceID, actor, values)
}

// DeleteSpaceSetting removes one space KV row (404 when absent).
func (s *Service) DeleteSpaceSetting(ctx context.Context, org, spaceID, key string) *ingest.APIError {
	if aerr := validateSettingKey(key); aerr != nil {
		return aerr
	}
	if aerr := s.spaceExistsRow(ctx, org, spaceID); aerr != nil {
		return aerr
	}
	res, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`DELETE FROM space_settings WHERE space_id = ? AND key = ?`), spaceID, key)
	if err != nil {
		return s.internalQ(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return notFound("setting", key)
	}
	return nil
}

// writeSettingsKV is the shared upsert loop behind both KV planes.
func (s *Service) writeSettingsKV(ctx context.Context, table, idCol, id, actor string,
	values map[string]json.RawMessage) *ingest.APIError {
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return s.internalQ(err)
	}
	defer func() { _ = tx.Rollback() }()
	now := time.Now().UnixMilli()
	keys := make([]string, 0, len(values))
	for k := range values {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		raw, _ := json.Marshal(values[k]) // re-marshal: canonical storage
		if _, err := tx.ExecContext(ctx, s.db.Rebind(fmt.Sprintf(
			`INSERT INTO %s (%s, key, value, updated_at, updated_by) VALUES (?, ?, ?, ?, ?)
			 ON CONFLICT(%s, key) DO UPDATE SET value = excluded.value,
			 updated_at = excluded.updated_at, updated_by = excluded.updated_by`, table, idCol, idCol)),
			id, k, string(raw), now, actor); err != nil {
			return s.internalQ(err)
		}
	}
	if err := tx.Commit(); err != nil {
		return s.internalQ(err)
	}
	return nil
}

// ListUserPrefs reads one principal's user-plane KV.
func (s *Service) ListUserPrefs(ctx context.Context, principal string) ([]SettingEntry, *ingest.APIError) {
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT key, value, updated_at, updated_by FROM user_prefs WHERE principal = ? ORDER BY key`), principal)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()
	out := []SettingEntry{}
	for rows.Next() {
		var e SettingEntry
		var raw []byte
		if err := rows.Scan(&e.Key, &raw, &e.UpdatedAt, &e.UpdatedBy); err != nil {
			return nil, s.internalQ(err)
		}
		e.Value = json.RawMessage(raw)
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		return nil, s.internalQ(err)
	}
	return out, nil
}

// SetUserPrefs merges validated keys into the principal's prefs.
func (s *Service) SetUserPrefs(ctx context.Context, principal string,
	values map[string]json.RawMessage) *ingest.APIError {
	if aerr := validateKV(values); aerr != nil {
		return aerr
	}
	if principal == "" {
		return badReq("bad-principal", "no principal on the request")
	}
	return s.writeSettingsKV(ctx, "user_prefs", "principal", principal, "", values)
}

// DeleteUserPref removes one pref (404 when absent).
func (s *Service) DeleteUserPref(ctx context.Context, principal, key string) *ingest.APIError {
	if aerr := validateSettingKey(key); aerr != nil {
		return aerr
	}
	res, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`DELETE FROM user_prefs WHERE principal = ? AND key = ?`), principal, key)
	if err != nil {
		return s.internalQ(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return notFound("pref", key)
	}
	return nil
}

// ResetUserPrefs deletes EVERY pref of the principal — the total reset
// (add-settings-redesign §3.3): unregistered keys die too, so a reset
// also clears keys a newer UI left behind. No 404 when nothing matched
// (a reset of an empty row is a success).
func (s *Service) ResetUserPrefs(ctx context.Context, principal string) *ingest.APIError {
	if principal == "" {
		return badReq("bad-principal", "no principal on the request")
	}
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`DELETE FROM user_prefs WHERE principal = ?`), principal); err != nil {
		return s.internalQ(err)
	}
	return nil
}

// --- effective settings ---------------------------------------------------------

// EffectiveEntry is one resolved key: the value plus the plane it came
// from (user | project | space | org | default) — every read states its
// source (the config-exporter precedent).
type EffectiveEntry struct {
	Key    string          `json:"key"`
	Value  json.RawMessage `json:"value"`
	Source string          `json:"source"`
}

// EffectiveSettings resolves the overlapping keys for one principal in one
// project's context: user > project > space (add-spaces: the project's
// space fills the gap) > ORG (add-orgs-tenancy 3.2: today's global tier
// BECOMES the org tier — org_settings rows named "ui.<key>", per-org by
// construction; the instance `settings` table keeps instance-level config
// only, SMTP/storage/license plane) > built-in default.
// table_columns/default_project have no built-in default — an unset key
// answers value null, source "default".
func (s *Service) EffectiveSettings(ctx context.Context, org, principal, project string) ([]EffectiveEntry, *ingest.APIError) {
	user := map[string]json.RawMessage{}
	for _, e := range mustEntries(s.ListUserPrefs(ctx, principal)) {
		user[e.Key] = e.Value
	}
	// ListProjectSettings 404s an unknown project (and surfaces DB errors) —
	// propagate it so a nonexistent project 404s like every sibling surface
	// instead of answering 200 + defaults.
	projEntries, aerr := s.ListProjectSettings(ctx, org, project)
	if aerr != nil {
		return nil, aerr
	}
	proj := map[string]json.RawMessage{}
	for _, e := range projEntries {
		proj[e.Key] = e.Value
	}
	// The space plane (add-spaces): only when the project is a member of a
	// space — an ungrouped project skips straight to global. Space rows are
	// read WITHOUT a space existence re-check (the FK guarantees the row).
	space := map[string]json.RawMessage{}
	{
		// NULL-tolerant scan (an ungrouped project has no space) and real
		// DB errors propagate — only ErrNoRows/NULL skip the plane (review).
		var spaceID sql.NullString
		switch err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
			`SELECT space_id FROM projects WHERE id = ?`), project).Scan(&spaceID); {
		case err == nil && spaceID.Valid && spaceID.String != "":
			for _, e := range mustEntries(s.ListSpaceSettings(ctx, org, spaceID.String)) {
				space[e.Key] = e.Value
			}
		case err == nil, errors.Is(err, sql.ErrNoRows):
			// ungrouped project or NULL space — no space plane
		default:
			return nil, s.internalQ(err)
		}
	}
	// The ORG plane (add-orgs-tenancy 3.2): org_settings rows "ui.<key>"
	// replace the retired global tier — per-org by construction (the
	// table is keyed (org_id, key)), plain-string values marshaled like
	// the global rows always were. org is the middleware stamp and is
	// REQUIRED (compile-time tenancy): "" (cannot happen on this
	// project-bound route) resolves without the org tier, never by
	// defaulting to the default-org literal.
	orgPlane := map[string]json.RawMessage{}
	if org != "" {
		rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
			`SELECT key, value FROM org_settings WHERE org_id = ? AND key LIKE ?`), org, uiKeyPrefix+"%")
		if err != nil {
			return nil, s.internalQ(err)
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var name, val string
			if rows.Scan(&name, &val) == nil && strings.HasPrefix(name, uiKeyPrefix) {
				// Org settings store PLAIN strings; marshal to JSON so the
				// effective body stays valid (an unquoted 'dark' would
				// otherwise emit as raw bytes and corrupt the whole doc).
				marshaled, _ := json.Marshal(val)
				orgPlane[strings.TrimPrefix(name, uiKeyPrefix)] = json.RawMessage(marshaled)
			}
		}
		if err := rows.Err(); err != nil {
			return nil, s.internalQ(err)
		}
	}
	out := make([]EffectiveEntry, 0, len(overlappingKeys))
	for _, key := range overlappingKeys {
		e := EffectiveEntry{Key: key, Source: "default", Value: json.RawMessage("null")}
		switch {
		case user[key] != nil:
			e.Value, e.Source = user[key], "user"
		case proj[key] != nil:
			e.Value, e.Source = proj[key], "project"
		case space[key] != nil:
			e.Value, e.Source = space[key], "space"
		case orgPlane[key] != nil:
			e.Value, e.Source = orgPlane[key], "org"
		default:
			if v := builtinDefault(key); v != "" {
				e.Value = json.RawMessage(v)
			}
		}
		out = append(out, e)
	}
	return out, nil
}

// builtinDefault is the built-in value (pre-rendered JSON) for the
// overlapping keys; "" means null.
func builtinDefault(key string) string {
	switch key {
	case "theme":
		return `"system"`
	case "density":
		return `"comfortable"`
	case "default_group_by":
		return `"suite"`
	case ReportTreeGroupKey:
		return `"none"` // V3-E: the defect grouping is opt-in
	default:
		return ""
	}
}

func mustEntries(entries []SettingEntry, _ *ingest.APIError) []SettingEntry {
	return entries
}

// --- label-kind registry --------------------------------------------------------

// ListLabelKinds reads the effective registry: the code-level defaults
// (materialized rows with status 'default' win over the built-in values)
// plus stored draft/confirmed entries, ordered by (position, kind). Drafts
// sort at position 1000+ by default so they land below the fold.
func (s *Service) ListLabelKinds(ctx context.Context, org, project string) ([]model.LabelKind, *ingest.APIError) {
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return nil, aerr
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT kind, display_name, type, position, use_tree, use_metadata, use_facet, use_case, hidden, status, first_seen_at
		 FROM label_kinds WHERE project_id = ?`), project)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()
	stored := map[string]model.LabelKind{}
	for rows.Next() {
		var k model.LabelKind
		var tree, meta, facet, useCase, hidden int
		if err := rows.Scan(&k.Kind, &k.DisplayName, &k.Type, &k.Position, &tree, &meta, &facet,
			&useCase, &hidden, &k.Status, &k.FirstSeenAt); err != nil {
			return nil, s.internalQ(err)
		}
		k.UseTree, k.UseMetadata, k.UseFacet, k.UseCase, k.Hidden =
			tree == 1, meta == 1, facet == 1, useCase == 1, hidden == 1
		stored[k.Kind] = k
	}
	if err := rows.Err(); err != nil {
		return nil, s.internalQ(err)
	}
	merged := map[string]model.LabelKind{}
	for _, d := range model.DefaultLabelKinds() {
		merged[d.Kind] = d
	}
	for kind, row := range stored {
		merged[kind] = row // stored rows override defaults (status 'default' = an edited default)
	}
	out := make([]model.LabelKind, 0, len(merged))
	for _, k := range merged {
		out = append(out, k)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Position != out[j].Position {
			return out[i].Position < out[j].Position
		}
		return out[i].Kind < out[j].Kind
	})
	return out, nil
}

// UpsertLabelKind creates or updates one registry entry. A new kind
// defaults to status confirmed (operator-created); drafts keep draft until
// the body says otherwise; 'default' is never accepted by hand — it is
// what a materialized default kind carries.
func (s *Service) UpsertLabelKind(ctx context.Context, org, project, actor string, k model.LabelKind) (*model.LabelKind, *ingest.APIError) {
	kind := strings.TrimSpace(k.Kind)
	if !model.ValidLabelKind(kind) {
		return nil, badReq("bad-label-kind",
			"kind %q is not a label kind (identifier-ish, max 128 chars)", k.Kind)
	}
	if len(k.DisplayName) > 128 {
		return nil, badReq("bad-label-kind", "display_name longer than 128 chars")
	}
	if k.Position < 0 || k.Position > 100000 {
		return nil, badReq("bad-label-kind", "position must be 0..100000")
	}
	status := strings.TrimSpace(k.Status)
	switch status {
	case "":
		status = model.LabelKindConfirmed
	case model.LabelKindDraft, model.LabelKindConfirmed:
	case model.LabelKindDefault:
		return nil, badReq("bad-label-kind",
			"status 'default' is derived (a default kind materialized with edits), not settable")
	default:
		return nil, badReq("bad-label-kind", "status must be draft|confirmed")
	}
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return nil, aerr
	}
	// Type (add-analytics-foundations): '' = unset — keep the stored
	// type; a non-empty value must be the shared type enum. The type
	// override surface is SetLabelKindType; plain upserts preserve it.
	typ := strings.TrimSpace(k.Type)
	if typ == "" {
		typ = string(model.PropTypeText)
	}
	if !model.ValidPropType(typ) {
		return nil, badReq("bad-label-kind",
			"type %q is not one of text|int|float|semver|date|enum|commit", k.Type)
	}
	// An existing row keeps its status unless the body explicitly changes
	// it; a default-kind first materialization carries 'default'.
	var prevStatus, prevType string
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT status, COALESCE(type,'text') FROM label_kinds WHERE project_id = ? AND kind = ?`),
		project, kind).Scan(&prevStatus, &prevType)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		if model.DefaultLabelKindSet(kind) {
			status = model.LabelKindDefault
		}
	case err != nil:
		return nil, s.internalQ(err)
	default:
		if k.Status == "" && (prevStatus == model.LabelKindDefault || prevStatus == model.LabelKindDraft) {
			status = prevStatus
		}
		if k.Type == "" {
			typ = prevType
		}
	}
	if status == model.LabelKindDefault {
		// keep 'default' only for kinds that ARE defaults
		if !model.DefaultLabelKindSet(kind) {
			status = model.LabelKindConfirmed
		}
	}
	stored := model.LabelKind{Kind: kind, DisplayName: strings.TrimSpace(k.DisplayName), Type: typ,
		Position: k.Position, UseTree: k.UseTree, UseMetadata: k.UseMetadata, UseFacet: k.UseFacet,
		UseCase: k.UseCase, Hidden: k.Hidden, Status: status}
	now := time.Now().UnixMilli()
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(`
		INSERT INTO label_kinds (org_id, project_id, kind, display_name, type, position, use_tree, use_metadata,
			use_facet, use_case, hidden, status, first_seen_at, updated_at, updated_by)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(project_id, kind) DO UPDATE SET display_name = excluded.display_name,
			type = CASE WHEN label_kinds.type = 'text' THEN excluded.type ELSE label_kinds.type END,
			position = excluded.position, use_tree = excluded.use_tree,
			use_metadata = excluded.use_metadata, use_facet = excluded.use_facet,
			use_case = excluded.use_case,
			hidden = excluded.hidden, status = excluded.status,
			first_seen_at = CASE WHEN label_kinds.first_seen_at = 0 THEN excluded.first_seen_at
			                     ELSE label_kinds.first_seen_at END,
			updated_at = excluded.updated_at, updated_by = excluded.updated_by`),
		org, project, kind, stored.DisplayName, stored.Type, stored.Position, b2iSettings(stored.UseTree),
		b2iSettings(stored.UseMetadata), b2iSettings(stored.UseFacet), b2iSettings(stored.UseCase),
		b2iSettings(stored.Hidden),
		stored.Status, k.FirstSeenAt, now, actor); err != nil {
		return nil, s.internalQ(err)
	}
	return &stored, nil
}

// DeleteLabelKind removes one registry entry. Default kinds fall back to
// their built-in values (the code-level registry reappears); drafts and
// custom kinds disappear entirely.
func (s *Service) DeleteLabelKind(ctx context.Context, org, project, kind string) *ingest.APIError {
	res, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`DELETE FROM label_kinds WHERE project_id = ? AND kind = ?`), project, kind)
	if err != nil {
		return s.internalQ(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return notFound("label-kind", kind)
	}
	return nil
}

// --- group-by options -----------------------------------------------------------

// groupingTabs is the closed tab vocabulary for the grouping_options
// project setting (add-grouping-settings, evolved by add-report-
// refinements item 9): setting token (plural, the user's law) → the
// tree API's group_by key + the tab label the web renders. FILES is
// deliberately absent (the user dropped it from the dropdown); FLAT is
// deliberately absent too — it is the web's always-offered list MODE,
// not a grouping tab (the tree API has no flat group_by). Order here is
// the CANONICAL order; the setting's own order is preserved verbatim
// when read.
var groupingTabs = []struct{ Setting, Key, Label string }{
	{"suites", "suite", "Suites"},
	{"behaviors", "behaviors", "Behaviors"},
	{"packages", "package", "Packages"},
}

// groupingTabVocab renders the accepted setting values for error
// messages (the honest 400).
var groupingTabVocab = strings.Join([]string{"suites", "behaviors", "packages"}, " | ")

var groupingTabKeys = func() map[string]string {
	m := map[string]string{}
	for _, t := range groupingTabs {
		m[t.Setting] = t.Key
	}
	return m
}()

// --- custom label hierarchies (report-v3 scope addition) -----------------------

// CustomGroupingKey is the project-settings KV key carrying the custom
// hierarchy DEFINITIONS: [{id, name, icon?, levels: [label keys]}]. The
// grouping_options list then references a hierarchy by the token
// "custom:<id>" — the definition owns the name/icon/levels, the options
// list owns tab membership + order (the same split every builtin has:
// code registry vs the ordered setting).
const CustomGroupingKey = "custom_groupings"

// ResolutionPolicyKey is the project-settings KV key carrying the
// project-plane defect-resolution policy (add-resolution-policies); the
// value shape mirrors internal/triage.ParseResolutionPolicy (partial
// {mode?, n?, withinDays?}; absent fields inherit global, then default).
const ResolutionPolicyKey = "resolution_policy"

// FingerprintPolicyKey is the project-settings KV key carrying the
// project-plane fingerprint policy (add-triage-fingerprint-scope); the
// value shape mirrors internal/triage.ParseFingerprintPolicy (partial
// {case_scoped?, signature_anchor?}; absent fields inherit the global
// triage.fingerprint row, then the defaults: case_scoped off, top).
const FingerprintPolicyKey = "fingerprint_policy"

// ImportCategoriesSetting is the settings key toggling the Allure
// categories import (openspec add-categories-import), on BOTH planes
// under the SAME name (project row > global row > default ON — never
// user-overridable). It mirrors internal/triage.ImportCategoriesSetting
// (the two packages cannot import each other; keep the spellings in
// lockstep). Shape only here; the OFF semantics live in triage's
// seeder.
const ImportCategoriesSetting = "import.categories"

// customGroupingIDRe: the id shape embedded in grouping_options tokens
// (and matched by the tree's group_by resolver).
var customGroupingIDRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)

// customGroupingIconRe: the icon is OPTIONAL and the curated TorIcon
// vocabulary is client UX (unknown names simply render nothing
// client-side) — but the SERVER pins the shape: kebab-case [a-z0-9-],
// ≤32 chars, the exact shape of every TorIcon registry key, so spaces,
// uppercase and punctuation never reach storage or the group_by API.
var customGroupingIconRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,31}$`)

// CustomGroupingIDPrefix marks a group_by / grouping_options token as a
// custom-hierarchy reference.
const CustomGroupingIDPrefix = "custom:"

// CustomGrouping is one user-defined label hierarchy (the user's law:
// "label.platform > label.subplatform … plus a name, maybe an icon").
type CustomGrouping struct {
	ID     string   `json:"id"`
	Name   string   `json:"name"`
	Icon   string   `json:"icon,omitempty"`
	Levels []string `json:"levels"` // label KEYS, outer → inner
}

// customGroupingLevelMin/Max pin the multi-level law (2-5).
const (
	customGroupingLevelMin = 2
	customGroupingLevelMax = 5
	customGroupingMax      = 20 // per project — the dropdown stays honest
)

// validateCustomGroupings checks the whole custom_groupings value shape:
// 2-5 label-key levels each, unique ids, unique levels within one
// hierarchy (a repeated key nests nothing new), sane name length, and
// the icon, when present, a kebab-case TorIcon-name shape (≤32).
// Label keys are NOT checked against the registry here: a hierarchy may
// reference a key that exists only in OTHER runs' labels (the registry
// is the autocomplete SOURCE, not the vocabulary bound).
func validateCustomGroupings(list []CustomGrouping) *ingest.APIError {
	if len(list) > customGroupingMax {
		return badReq("bad-settings-value", "custom_groupings lists %d hierarchies (max %d)", len(list), customGroupingMax)
	}
	seenIDs := map[string]bool{}
	for _, g := range list {
		if !customGroupingIDRe.MatchString(g.ID) {
			return badReq("bad-settings-value", "custom_groupings id %q must be [a-z0-9-] (max 64 chars)", g.ID)
		}
		if seenIDs[g.ID] {
			return badReq("bad-settings-value", "custom_groupings lists id %q twice", g.ID)
		}
		seenIDs[g.ID] = true
		if strings.TrimSpace(g.Name) == "" || len(g.Name) > 64 {
			return badReq("bad-settings-value", "custom_groupings %q name must be 1-64 chars", g.ID)
		}
		if g.Icon != "" && !customGroupingIconRe.MatchString(g.Icon) {
			return badReq("bad-settings-value", "custom_groupings %q icon %q must be kebab-case [a-z0-9-] (max 32 chars)", g.ID, g.Icon)
		}
		if len(g.Levels) < customGroupingLevelMin || len(g.Levels) > customGroupingLevelMax {
			return badReq("bad-settings-value", "custom_groupings %q needs %d-%d levels (got %d)",
				g.ID, customGroupingLevelMin, customGroupingLevelMax, len(g.Levels))
		}
		seenLevels := map[string]bool{}
		for _, lv := range g.Levels {
			if len(lv) > 128 || strings.ContainsAny(lv, `"'\\`+"\x00") || lv == "" {
				return badReq("bad-settings-value", "custom_groupings %q level %q is not a label key", g.ID, lv)
			}
			if seenLevels[lv] {
				return badReq("bad-settings-value", "custom_groupings %q repeats level %q", g.ID, lv)
			}
			seenLevels[lv] = true
		}
	}
	return nil
}

// parseCustomGroupings decodes the stored custom_groupings value;
// malformed stored rows answer nil (shapes are validated at write — a
// corrupt row renders nothing rather than 500ing every report).
func parseCustomGroupings(raw json.RawMessage) []CustomGrouping {
	if len(raw) == 0 {
		return nil
	}
	var list []CustomGrouping
	if err := json.Unmarshal(raw, &list); err != nil {
		return nil
	}
	return list
}

// customGroupingToken builds the grouping_options/tree token for an id.
func customGroupingToken(id string) string { return CustomGroupingIDPrefix + id }

// parseCustomGroupingToken splits a "custom:<id>" token; ok=false on any
// other token.
func parseCustomGroupingToken(tok string) (id string, ok bool) {
	id, ok = strings.CutPrefix(tok, CustomGroupingIDPrefix)
	if !ok || !customGroupingIDRe.MatchString(id) {
		return "", false
	}
	return id, true
}

// GroupingTab is one settings-derived grouping tab the report/tree
// surfaces offer (key = the tree API's group_by token; icon rides the
// custom hierarchies — the editor's optional TorIcon name).
type GroupingTab struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Icon  string `json:"icon,omitempty"`
}

// ListCustomGroupings reads the project's custom hierarchy definitions
// (absent → nil; a malformed stored row renders nothing — shapes are
// validated at write, and self-healing beats a 500 on every report).
func (s *Service) ListCustomGroupings(ctx context.Context, org, project string) ([]CustomGrouping, *ingest.APIError) {
	entries, aerr := s.ListProjectSettings(ctx, org, project)
	if aerr != nil {
		return nil, aerr
	}
	for _, e := range entries {
		if e.Key == CustomGroupingKey {
			return parseCustomGroupings(e.Value), nil
		}
	}
	return nil, nil
}

// defaultGroupings is the answer when the setting is ABSENT — the
// user's explicit law: per default only Suites (plus the web's
// always-offered Flat list, which is not a tab).
var defaultGroupings = []GroupingTab{{Key: "suite", Label: "Suites"}}

// EffectiveGroupings resolves the project's grouping tabs from the
// settings KV (grouping_options, ordered subset verbatim). ABSENT →
// the default, Suites only. PRESENT BUT EMPTY → hide-all: no grouping
// tabs, the web offers only its always-on Flat list (add-report-
// refinements item 9: "every entry hide-able (and hide-all)"). The
// web derives its hierarchy tabs from THIS list — no hard-coded tab
// arrays client-side. VIRTUAL scopes compose the same way: they carry
// no settings rows (the settings surface refuses virtual ids), so they
// land on the default — the same resolution, one plane shorter.
func (s *Service) EffectiveGroupings(ctx context.Context, org, project string) ([]GroupingTab, *ingest.APIError) {
	if sc, aerr := s.resolveScope(ctx, org, project); aerr != nil {
		return nil, aerr
	} else if sc.virtual != nil {
		return defaultGroupings, nil
	}
	entries, aerr := s.ListProjectSettings(ctx, org, project)
	if aerr != nil {
		return nil, aerr
	}
	var raw json.RawMessage
	var rawCustom json.RawMessage
	for _, e := range entries {
		switch e.Key {
		case "grouping_options":
			raw = e.Value
		case CustomGroupingKey:
			rawCustom = e.Value
		}
	}
	if len(raw) == 0 {
		return defaultGroupings, nil // absent → Suites only
	}
	var setting []string
	if err := json.Unmarshal(raw, &setting); err != nil {
		return defaultGroupings, nil // stored shapes are validated at write
	}
	// custom:<id> tokens resolve against the definitions; a token whose
	// definition is gone (deleted hierarchy, stale token) VANISHES — the
	// self-heal (the editor rewrites both keys in one PUT, but a stale
	// row from an older client must never 500 a report)
	customs := parseCustomGroupings(rawCustom)
	customByID := make(map[string]CustomGrouping, len(customs))
	for _, c := range customs {
		customByID[c.ID] = c
	}
	out := make([]GroupingTab, 0, len(setting))
	for _, tok := range setting {
		if id, ok := parseCustomGroupingToken(tok); ok {
			if c, defined := customByID[id]; defined {
				out = append(out, GroupingTab{Key: customGroupingToken(c.ID), Label: c.Name, Icon: c.Icon})
			}
			continue
		}
		for _, t := range groupingTabs {
			if t.Setting == tok {
				out = append(out, GroupingTab{Key: t.Key, Label: t.Label})
				break
			}
		}
	}
	return out, nil // len 0 = the stored hide-all
}

// GroupByOption is one offered results-tree grouping: a named composite
// (builtin), a registry label kind (use_tree, not hidden, not draft —
// drafts stay out of the options until confirmed: noise control), or a
// CUSTOM hierarchy (report-v3: label-key chains defined in settings).
type GroupByOption struct {
	Key    string `json:"key"`
	Label  string `json:"label"`
	Source string `json:"source"` // builtin | label-kind | custom
	Icon   string `json:"icon,omitempty"`
}

// GroupByOptions lists the tree group_by options for a project.
func (s *Service) GroupByOptions(ctx context.Context, org, project string) ([]GroupByOption, *ingest.APIError) {
	// Custom label kinds are per-project settings rows: on a VIRTUAL
	// scope the builtin options serve and the members' kinds stay in
	// their real projects (the settings surface refuses virtual ids).
	if sc, aerr := s.resolveScope(ctx, org, project); aerr != nil {
		return nil, aerr
	} else if sc.virtual != nil {
		// Group-by-member (add-virtual-projects): the registry's `group`
		// key renders one node per member project — offered on VIRTUAL
		// scopes only (on a real project every row shares one project id:
		// a single useless node; real projects keep their registry-driven
		// set).
		return []GroupByOption{
			{Key: "suite", Label: "Suites (parentSuite / suite / subSuite)", Source: "builtin"},
			{Key: "behaviors", Label: "Behaviors (epic / feature / story)", Source: "builtin"},
			{Key: "package", Label: "Packages", Source: "builtin"},
			{Key: "file", Label: "Files", Source: "builtin"},
			{Key: "group", Label: "Member projects (the run's real project)", Source: "builtin"},
		}, nil
	}
	out := []GroupByOption{
		{Key: "suite", Label: "Suites (parentSuite / suite / subSuite)", Source: "builtin"},
		{Key: "behaviors", Label: "Behaviors (epic / feature / story)", Source: "builtin"},
		{Key: "package", Label: "Packages", Source: "builtin"},
		{Key: "file", Label: "Files", Source: "builtin"},
	}
	kinds, aerr := s.ListLabelKinds(ctx, org, project)
	if aerr != nil {
		return nil, aerr
	}
	// The composite options above already represent their member kinds —
	// parentSuite/suite/subSuite roll up into "suite", epic/feature/story
	// into "behaviors". Keep the members out of the standalone list so the
	// tree offers one grouping per concept, not the composite PLUS its parts.
	builtin := map[string]bool{
		"suite": true, "behaviors": true, "package": true, "file": true,
		"parentSuite": true, "subSuite": true, "epic": true, "feature": true, "story": true,
	}
	for _, k := range kinds {
		if !k.UseTree || k.Hidden || k.Status == model.LabelKindDraft || builtin[k.Kind] {
			continue
		}
		label := k.DisplayName
		if label == "" {
			label = k.Kind
		}
		out = append(out, GroupByOption{Key: k.Kind, Label: label, Source: "label-kind"})
	}
	// report-v3 custom hierarchies ride after the registry kinds: the
	// definitions live in the project KV (name/icon/levels); the tree
	// resolves the same "custom:<id>" token
	customs, aerr := s.ListCustomGroupings(ctx, org, project)
	if aerr != nil {
		return nil, aerr
	}
	for _, c := range customs {
		out = append(out, GroupByOption{Key: customGroupingToken(c.ID), Label: c.Name, Source: "custom", Icon: c.Icon})
	}
	return out, nil
}

// --- filter groups --------------------------------------------------------------

// FilterGroup is one persisted saved-filter group (the settings-surface
// half; the SavedFilter rows carry the group NAME).
type FilterGroup struct {
	ID        string `json:"id"`
	ProjectID string `json:"projectId"`
	Name      string `json:"name"`
	Position  int    `json:"position"`
	CreatedAt int64  `json:"createdAt"`
	UpdatedAt int64  `json:"updatedAt"`
}

// validateFilterGroupName checks the name shape.
func validateFilterGroupName(name string) *ingest.APIError {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 128 {
		return badReq("bad-filter-group", "group name must be 1-128 chars")
	}
	if strings.ContainsAny(name, "\x00\r\n") {
		return badReq("bad-filter-group", "group name must not contain control characters")
	}
	return nil
}

// ListFilterGroups lists a project's groups (position, name).
func (s *Service) ListFilterGroups(ctx context.Context, org, project string) ([]FilterGroup, *ingest.APIError) {
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return nil, aerr
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT id, project_id, name, position, created_at, updated_at
		 FROM filter_groups WHERE project_id = ? ORDER BY position, name`), project)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()
	out := []FilterGroup{}
	for rows.Next() {
		var g FilterGroup
		if err := rows.Scan(&g.ID, &g.ProjectID, &g.Name, &g.Position, &g.CreatedAt, &g.UpdatedAt); err != nil {
			return nil, s.internalQ(err)
		}
		out = append(out, g)
	}
	if err := rows.Err(); err != nil {
		return nil, s.internalQ(err)
	}
	return out, nil
}

// CreateFilterGroup persists one group.
func (s *Service) CreateFilterGroup(ctx context.Context, org, project, name string, position int) (*FilterGroup, *ingest.APIError) {
	if aerr := validateFilterGroupName(name); aerr != nil {
		return nil, aerr
	}
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return nil, aerr
	}
	now := time.Now().UnixMilli()
	g := &FilterGroup{ID: ids.New(), ProjectID: project, Name: strings.TrimSpace(name),
		Position: position, CreatedAt: now, UpdatedAt: now}
	_, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`INSERT INTO filter_groups (id, org_id, project_id, name, position, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`), g.ID, org, g.ProjectID, g.Name, g.Position, g.CreatedAt, g.UpdatedAt)
	if err != nil {
		if isUniqueViolationReq(err) {
			return nil, badReq("filter-group-exists", "group %q already exists", g.Name)
		}
		return nil, s.internalQ(err)
	}
	return g, nil
}

// UpdateFilterGroup merges changes into one group.
func (s *Service) UpdateFilterGroup(ctx context.Context, org, project, id string,
	name *string, position *int) (*FilterGroup, *ingest.APIError) {
	var g FilterGroup
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT id, project_id, name, position, created_at, updated_at
		 FROM filter_groups WHERE id = ? AND project_id = ?`), id, project).
		Scan(&g.ID, &g.ProjectID, &g.Name, &g.Position, &g.CreatedAt, &g.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, notFound("filter-group", id)
	}
	if err != nil {
		return nil, s.internalQ(err)
	}
	oldName := g.Name
	if name != nil {
		if aerr := validateFilterGroupName(*name); aerr != nil {
			return nil, aerr
		}
		g.Name = strings.TrimSpace(*name)
	}
	if position != nil {
		if *position < 0 || *position > 100000 {
			return nil, badReq("bad-filter-group", "position must be 0..100000")
		}
		g.Position = *position
	}
	g.UpdatedAt = time.Now().UnixMilli()
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, s.db.Rebind(
		`UPDATE filter_groups SET name = ?, position = ?, updated_at = ? WHERE id = ? AND project_id = ?`),
		g.Name, g.Position, g.UpdatedAt, g.ID, g.ProjectID); err != nil {
		if isUniqueViolationReq(err) {
			return nil, badReq("filter-group-exists", "group %q already exists", g.Name)
		}
		return nil, s.internalQ(err)
	}
	if g.Name != oldName {
		// Rename follows the saved filters carrying the old group name.
		if _, err := tx.ExecContext(ctx, s.db.Rebind(
			`UPDATE saved_filters SET group_name = ?, updated_at = ? WHERE project_id = ? AND group_name = ?`),
			g.Name, g.UpdatedAt, project, oldName); err != nil {
			return nil, s.internalQ(err)
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, s.internalQ(err)
	}
	return &g, nil
}

// DeleteFilterGroup removes one group and clears the assignment from the
// saved filters carrying its name (they keep existing, ungrouped).
func (s *Service) DeleteFilterGroup(ctx context.Context, org, project, id string) *ingest.APIError {
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return s.internalQ(err)
	}
	defer func() { _ = tx.Rollback() }()
	var name string
	err = tx.QueryRowContext(ctx, s.db.Rebind(
		`SELECT name FROM filter_groups WHERE id = ? AND project_id = ?`), id, project).Scan(&name)
	if errors.Is(err, sql.ErrNoRows) {
		return notFound("filter-group", id)
	}
	if err != nil {
		return s.internalQ(err)
	}
	if _, err := tx.ExecContext(ctx, s.db.Rebind(
		`DELETE FROM filter_groups WHERE id = ? AND project_id = ?`), id, project); err != nil {
		return s.internalQ(err)
	}
	if _, err := tx.ExecContext(ctx, s.db.Rebind(
		`UPDATE saved_filters SET group_name = '' WHERE project_id = ? AND group_name = ?`), project, name); err != nil {
		return s.internalQ(err)
	}
	if err := tx.Commit(); err != nil {
		return s.internalQ(err)
	}
	return nil
}

func b2iSettings(b bool) int {
	if b {
		return 1
	}
	return 0
}

// --- export / import -------------------------------------------------------------

// SettingsSchemaVersion is the one doc shape this build understands;
// imports refuse anything else (alpha honesty: no cross-version ceremony).
const SettingsSchemaVersion = 1

// VarExport is one template var in an export doc (both project and global
// scopes use the shape).
type VarExport struct {
	Name        string `json:"name"`
	Value       string `json:"value"`
	Description string `json:"description,omitempty"`
}

// RequirementSourceExport is one project-plane traceability source in the
// export doc — portable by NAME (the plane-unique identity), never by id;
// hidden globals export as names too, resolved against the target's
// global plane at import.
type RequirementSourceExport struct {
	Name        string `json:"name"`
	LabelName   string `json:"labelName"`
	LinkType    string `json:"linkType"`
	KeyPattern  string `json:"keyPattern"`
	URLTemplate string `json:"urlTemplate"`
	Enabled     bool   `json:"enabled"`
	Position    int    `json:"position"`
}

// SettingsExportDoc is the one schema-versioned JSON document per plane.
// Sections a plane does not carry stay absent (omitempty) — the import
// refuses unknown top-level keys, known-absent stays known-absent.
type SettingsExportDoc struct {
	SchemaVersion      int                        `json:"schema_version"`
	Plane              string                     `json:"plane"` // project | global | user
	Project            string                     `json:"project,omitempty"`
	Settings           map[string]json.RawMessage `json:"settings,omitempty"`
	LabelKinds         []model.LabelKind          `json:"label_kinds,omitempty"`
	FilterGroups       []FilterGroup              `json:"filter_groups,omitempty"`
	Vars               []VarExport                `json:"vars,omitempty"`
	RequirementSources []RequirementSourceExport  `json:"requirement_sources,omitempty"`
	// RequirementHidden lists GLOBAL source names this project hides
	// (add-settings-ux G3; names, not ids — the import resolves them
	// against the target deployment's global plane).
	RequirementHidden []string `json:"requirement_hidden,omitempty"`
	// RequirementsConfig is the LEGACY single-config section (pre-named-
	// sources exports). New exports carry requirement_sources instead;
	// imports still accept the legacy shape and map it to the project's
	// 'requirement' source — the 00025 migration's mapping, re-applied.
	RequirementsConfig *model.RequirementExtractionConfig `json:"requirements_config,omitempty"`
	MetricsSettings    *metrics.Config                    `json:"metrics_settings,omitempty"`
	// Gates is the project's quality-gate policy (add-quality-gates;
	// absent = no policy, matching the 404 of the policy endpoint).
	Gates *ingest.GatePolicyView `json:"gates,omitempty"`
}

// ImportChange is one previewed difference: what an import would change.
type ImportChange struct {
	Section string `json:"section"` // settings | label_kinds | filter_groups | vars | requirement_sources | requirement_hidden | requirements_config (legacy) | metrics_settings | gates
	Key     string `json:"key,omitempty"`
	Op      string `json:"op"` // add | update
	Before  any    `json:"before,omitempty"`
	After   any    `json:"after,omitempty"`
}

// ImportDiff is the preview (and, after apply, the receipt): the changes,
// per-section counts (kept included — "what stays"), and warnings for
// entries the import refuses (locked names, secret shapes).
type ImportDiff struct {
	Plane    string         `json:"plane"`
	Apply    bool           `json:"apply"`
	Changes  []ImportChange `json:"changes"`
	Counts   map[string]int `json:"counts"` // "<section>.add" | ".update" | ".keep"
	Warnings []string       `json:"warnings,omitempty"`
}

func (d *ImportDiff) count(section, op string) {
	if d.Counts == nil {
		d.Counts = map[string]int{}
	}
	d.Counts[section+"."+op]++
}

// ParseSettingsDoc decodes and strictly validates an import document:
// schema_version must match this build, the plane must match the endpoint,
// and unknown top-level keys are refused by name (alpha honesty).
func ParseSettingsDoc(raw []byte, wantPlane string) (*SettingsExportDoc, error) {
	if len(raw) > 1<<20 {
		return nil, fmt.Errorf("document exceeds 1 MiB")
	}
	var probe map[string]json.RawMessage
	if err := json.Unmarshal(raw, &probe); err != nil {
		return nil, fmt.Errorf("not a JSON document: %w", err)
	}
	known := map[string]bool{"schema_version": true, "plane": true, "project": true,
		"settings": true, "label_kinds": true, "filter_groups": true, "vars": true,
		"requirement_sources": true, "requirement_hidden": true, "requirements_config": true,
		"metrics_settings": true, "gates": true}
	var unknown []string
	for k := range probe {
		if !known[k] {
			unknown = append(unknown, k)
		}
	}
	if len(unknown) > 0 {
		sort.Strings(unknown)
		return nil, fmt.Errorf("unknown document keys %s (schema_version %d knows: %s)",
			strings.Join(unknown, ", "), SettingsSchemaVersion,
			"settings, label_kinds, filter_groups, vars, requirement_sources, requirement_hidden, requirements_config, metrics_settings, gates")
	}
	var doc SettingsExportDoc
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("malformed document: %w", err)
	}
	if doc.SchemaVersion != SettingsSchemaVersion {
		return nil, fmt.Errorf("schema_version %d not supported (this build understands %d only)",
			doc.SchemaVersion, SettingsSchemaVersion)
	}
	if doc.Plane != wantPlane {
		return nil, fmt.Errorf("plane %q does not match this endpoint (%s)", doc.Plane, wantPlane)
	}
	return &doc, nil
}

// equalJSON compares two JSON values structurally (whitespace-insensitive).
func equalJSON(a, b json.RawMessage) bool {
	var va, vb any
	if json.Unmarshal(a, &va) != nil || json.Unmarshal(b, &vb) != nil {
		return false
	}
	return jsonEqualValue(va, vb)
}

func jsonEqualValue(a, b any) bool {
	ab, _ := json.Marshal(a)
	bb, _ := json.Marshal(b)
	return string(ab) == string(bb)
}

// ExportProject builds the project-plane document: every section this
// build stores, current values, drafts included.
func (s *Service) ExportProject(ctx context.Context, org, project string) (*SettingsExportDoc, *ingest.APIError) {
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return nil, aerr
	}
	doc := &SettingsExportDoc{SchemaVersion: SettingsSchemaVersion, Plane: "project", Project: project}
	doc.Settings = map[string]json.RawMessage{}
	for _, e := range mustEntries(s.ListProjectSettings(ctx, org, project)) {
		doc.Settings[e.Key] = e.Value
	}
	if len(doc.Settings) == 0 {
		doc.Settings = nil
	}
	kinds, aerr := s.ListLabelKinds(ctx, org, project)
	if aerr != nil {
		return nil, aerr
	}
	// Only stored rows export (defaults are code-level, they reappear on
	// any install; drafts DO export — they are data).
	doc.LabelKinds = []model.LabelKind{}
	for _, k := range kinds {
		if k.Status != model.LabelKindDefault {
			doc.LabelKinds = append(doc.LabelKinds, k)
		}
	}
	if len(doc.LabelKinds) == 0 {
		doc.LabelKinds = nil
	}
	groups, aerr := s.ListFilterGroups(ctx, org, project)
	if aerr != nil {
		return nil, aerr
	}
	doc.FilterGroups = groups
	if len(doc.FilterGroups) == 0 {
		doc.FilterGroups = nil
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT name, value, COALESCE(description,'') FROM project_vars WHERE project_id = ? ORDER BY name`), project)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var v VarExport
		if err := rows.Scan(&v.Name, &v.Value, &v.Description); err != nil {
			return nil, s.internalQ(err)
		}
		doc.Vars = append(doc.Vars, v)
	}
	if err := rows.Err(); err != nil {
		return nil, s.internalQ(err)
	}
	// Traceability sources (project plane) + hidden global names — the
	// requirements section under the named-sources model. The legacy
	// single-config section exports only when neither new section has
	// content (old-build round-trip stays possible for pristine projects).
	{
		rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(`
			SELECT name, label_name, link_type, key_pattern, url_template, enabled, position
			FROM requirement_sources WHERE project_id = ?
			ORDER BY position, name, id`), project)
		if err != nil {
			return nil, s.internalQ(err)
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var src RequirementSourceExport
			var enabled int
			if err := rows.Scan(&src.Name, &src.LabelName, &src.LinkType, &src.KeyPattern,
				&src.URLTemplate, &enabled, &src.Position); err != nil {
				return nil, s.internalQ(err)
			}
			src.Enabled = enabled == 1
			doc.RequirementSources = append(doc.RequirementSources, src)
		}
		if err := rows.Err(); err != nil {
			return nil, s.internalQ(err)
		}
	}
	{
		rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(`
			SELECT g.name FROM requirement_source_hides h
			JOIN requirement_sources g ON g.id = h.source_id AND g.project_id = ''
			WHERE h.project_id = ? ORDER BY g.name`), project)
		if err != nil {
			return nil, s.internalQ(err)
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var name string
			if err := rows.Scan(&name); err != nil {
				return nil, s.internalQ(err)
			}
			doc.RequirementHidden = append(doc.RequirementHidden, name)
		}
		if err := rows.Err(); err != nil {
			return nil, s.internalQ(err)
		}
	}
	if mode, dims, ok, err := s.readMetricsConfig(ctx, org, project); err != nil {
		return nil, s.internalQ(err)
	} else if ok {
		doc.MetricsSettings = &metrics.Config{Mode: metrics.Mode(mode), Dims: dims}
	}
	if gates, ok, err := s.readGatePolicyRow(ctx, org, project); err != nil {
		return nil, s.internalQ(err)
	} else if ok {
		doc.Gates = gates
	}
	return doc, nil
}

// readGatePolicyRow reads a project's gate_policies row (present flag;
// absent = not in the doc — a project without a policy exports no
// gates section, exactly like an unset metrics config).
func (s *Service) readGatePolicyRow(ctx context.Context, org, project string) (*ingest.GatePolicyView, bool, error) {
	var raw, updatedBy string
	var updatedAt int64
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT policy_json, updated_at, updated_by FROM gate_policies WHERE project_id = ?`),
		project).Scan(&raw, &updatedAt, &updatedBy)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	var p ingest.GatePolicy
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		return nil, false, err
	}
	return &ingest.GatePolicyView{ProjectID: project, Rules: p.Rules,
		Downgrade: p.Downgrade, UpdatedAt: updatedAt, UpdatedBy: updatedBy}, true, nil
}

// readMetricsConfig reads a project's metrics_config row (present flag;
// absent = not in the doc).
func (s *Service) readMetricsConfig(ctx context.Context, org, project string) (mode string, dims []metrics.DimRule, ok bool, err error) {
	var dimsJSON string
	err = s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT mode, dims_json FROM metrics_config WHERE project_id = ?`), project).Scan(&mode, &dimsJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil, false, nil
	}
	if err != nil {
		return "", nil, false, err
	}
	if dimsJSON != "" && dimsJSON != "[]" {
		if err := json.Unmarshal([]byte(dimsJSON), &dims); err != nil {
			return "", nil, false, err
		}
	}
	return mode, dims, true, nil
}

// varNameRe matches the config package's variable-name grammar.
var varNameRe = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// ImportProject previews (apply=false) or applies (apply=true) a
// project-plane document. Import is UPSERT-BY-KEY per section: rows and
// keys absent from the doc are left untouched (no destructive deletes —
// alpha honesty); the preview states every add/update and the kept counts.
func (s *Service) ImportProject(ctx context.Context, org, project, actor string,
	doc *SettingsExportDoc, apply bool) (*ImportDiff, *ingest.APIError) {
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return nil, aerr
	}
	diff := &ImportDiff{Plane: "project", Apply: apply, Changes: []ImportChange{}, Counts: map[string]int{}}

	// --- validate everything BEFORE any write (all-or-nothing preview) ---
	if doc.Settings != nil {
		if aerr := validateKV(doc.Settings); aerr != nil {
			return nil, aerr
		}
	}
	// Normalize kind + status IN PLACE so the diff and the apply write the
	// same values. A blank status defaults to confirmed (operator-imported);
	// unknown junk is refused with 400 here instead of tripping the status
	// CHECK constraint at insert time (which would surface as a 500).
	for i := range doc.LabelKinds {
		kind := strings.TrimSpace(doc.LabelKinds[i].Kind)
		if !model.ValidLabelKind(kind) {
			return nil, badReq("bad-label-kind", "label_kinds: invalid kind %q", doc.LabelKinds[i].Kind)
		}
		doc.LabelKinds[i].Kind = kind
		switch strings.TrimSpace(doc.LabelKinds[i].Status) {
		case "":
			doc.LabelKinds[i].Status = model.LabelKindConfirmed
		case model.LabelKindDraft, model.LabelKindConfirmed:
			doc.LabelKinds[i].Status = strings.TrimSpace(doc.LabelKinds[i].Status)
		case model.LabelKindDefault:
			if !model.DefaultLabelKindSet(kind) {
				return nil, badReq("bad-label-kind", "label_kinds: %q is not a default kind", kind)
			}
			doc.LabelKinds[i].Status = model.LabelKindDefault
		default:
			return nil, badReq("bad-label-kind",
				"label_kinds: %q has status %q (want draft|confirmed)", kind, doc.LabelKinds[i].Status)
		}
	}
	for _, g := range doc.FilterGroups {
		if aerr := validateFilterGroupName(g.Name); aerr != nil {
			return nil, aerr
		}
	}
	seenGroup := map[string]bool{}
	for _, g := range doc.FilterGroups {
		if seenGroup[g.Name] {
			return nil, badReq("bad-import-doc", "filter_groups: %q listed twice", g.Name)
		}
		seenGroup[g.Name] = true
	}
	seenVar := map[string]bool{}
	for _, v := range doc.Vars {
		if !varNameRe.MatchString(v.Name) {
			return nil, badReq("bad-var-name", "vars: invalid name %q", v.Name)
		}
		if seenVar[v.Name] {
			return nil, badReq("bad-import-doc", "vars: %q listed twice", v.Name)
		}
		seenVar[v.Name] = true
	}
	if doc.RequirementsConfig != nil {
		if _, aerr := normalizeReqConfig(*doc.RequirementsConfig); aerr != nil {
			return nil, aerr
		}
	}
	seenSrc := map[string]bool{}
	for _, src := range doc.RequirementSources {
		if _, _, aerr := normalizeReqSource(RequirementSourceInput{
			Name: src.Name, LabelName: src.LabelName, LinkType: src.LinkType,
			KeyPattern: src.KeyPattern, URLTemplate: src.URLTemplate}); aerr != nil {
			return nil, aerr
		}
		name := strings.TrimSpace(src.Name)
		if seenSrc[name] {
			return nil, badReq("bad-import-doc", "requirement_sources: %q listed twice", name)
		}
		seenSrc[name] = true
	}
	seenHidden := map[string]bool{}
	for _, name := range doc.RequirementHidden {
		name = strings.TrimSpace(name)
		if name == "" || seenHidden[name] {
			return nil, badReq("bad-import-doc", "requirement_hidden: %q listed twice or empty", name)
		}
		seenHidden[name] = true
	}
	if doc.RequirementSources != nil && doc.RequirementsConfig != nil {
		diff.Warnings = append(diff.Warnings,
			"requirements_config ignored: requirement_sources supersedes it (both sections present)")
	}
	if doc.MetricsSettings != nil {
		if err := doc.MetricsSettings.Validate(); err != nil {
			return nil, badReq("bad-metrics-settings", "metrics_settings: %v", err)
		}
	}
	if doc.Gates != nil {
		// The import validates against the package default cap (a restore
		// surface, not a live policy edit — the API's [gates] max_rules
		// knob governs PUTs, not rehydrating an exported policy).
		policy := ingest.GatePolicy{Rules: doc.Gates.Rules, Downgrade: doc.Gates.Downgrade}
		if aerr := ingest.ValidateGatePolicy(&policy, ingest.DefaultGateMaxRules); aerr != nil {
			return nil, badReq("bad-gate-policy", "gates: %s", aerr.Message)
		}
	}

	// --- diff against current state ---
	current := map[string]json.RawMessage{}
	for _, e := range mustEntries(s.ListProjectSettings(ctx, org, project)) {
		current[e.Key] = e.Value
	}
	for k, v := range doc.Settings {
		switch cur, ok := current[k]; {
		case !ok:
			diff.Changes = append(diff.Changes, ImportChange{Section: "settings", Key: k, Op: "add", After: v})
			diff.count("settings", "add")
		case !equalJSON(cur, v):
			diff.Changes = append(diff.Changes, ImportChange{Section: "settings", Key: k, Op: "update", Before: cur, After: v})
			diff.count("settings", "update")
		default:
			diff.count("settings", "keep")
		}
	}
	currentKinds := map[string]model.LabelKind{}
	if kinds, aerr := s.ListLabelKinds(ctx, org, project); aerr == nil {
		for _, k := range kinds {
			if k.Status != model.LabelKindDefault {
				currentKinds[k.Kind] = k
			}
		}
	}
	for _, k := range doc.LabelKinds {
		kind := strings.TrimSpace(k.Kind)
		k.Kind = kind
		switch cur, ok := currentKinds[kind]; {
		case !ok:
			diff.Changes = append(diff.Changes, ImportChange{Section: "label_kinds", Key: kind, Op: "add", After: k})
			diff.count("label_kinds", "add")
		case !labelKindEqual(cur, k):
			diff.Changes = append(diff.Changes, ImportChange{Section: "label_kinds", Key: kind, Op: "update", Before: cur, After: k})
			diff.count("label_kinds", "update")
		default:
			diff.count("label_kinds", "keep")
		}
	}
	currentGroups := map[string]FilterGroup{}
	for _, g := range mustGroups(s.ListFilterGroups(ctx, org, project)) {
		currentGroups[g.Name] = g
	}
	for _, g := range doc.FilterGroups {
		name := strings.TrimSpace(g.Name)
		switch cur, ok := currentGroups[name]; {
		case !ok:
			diff.Changes = append(diff.Changes, ImportChange{Section: "filter_groups", Key: name, Op: "add", After: g})
			diff.count("filter_groups", "add")
		case cur.Position != g.Position:
			diff.Changes = append(diff.Changes, ImportChange{Section: "filter_groups", Key: name, Op: "update", Before: cur, After: g})
			diff.count("filter_groups", "update")
		default:
			diff.count("filter_groups", "keep")
		}
	}
	currentVars := map[string]VarExport{}
	{
		rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
			`SELECT name, value, COALESCE(description,'') FROM project_vars WHERE project_id = ?`), project)
		if err != nil {
			return nil, s.internalQ(err)
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var v VarExport
			if rows.Scan(&v.Name, &v.Value, &v.Description) == nil {
				currentVars[v.Name] = v
			}
		}
		// A partial current-vars map would diff existing vars as adds:
		// the read fails, the diff is never computed against a half read.
		if err := rows.Err(); err != nil {
			return nil, s.internalQ(err)
		}
	}
	for _, v := range doc.Vars {
		switch cur, ok := currentVars[v.Name]; {
		case !ok:
			diff.Changes = append(diff.Changes, ImportChange{Section: "vars", Key: v.Name, Op: "add", After: v})
			diff.count("vars", "add")
		case cur.Value != v.Value || cur.Description != v.Description:
			diff.Changes = append(diff.Changes, ImportChange{Section: "vars", Key: v.Name, Op: "update", Before: cur, After: v})
			diff.count("vars", "update")
		default:
			diff.count("vars", "keep")
		}
	}
	if cfg, aerr := s.GetRequirementConfig(ctx, org, project); aerr != nil {
		return nil, aerr
	} else if doc.RequirementsConfig != nil && doc.RequirementSources == nil && !reqConfigEqual(cfg, *doc.RequirementsConfig) {
		diff.Changes = append(diff.Changes, ImportChange{Section: "requirements_config", Op: "update",
			Before: cfg, After: doc.RequirementsConfig})
		diff.count("requirements_config", "update")
	} else if doc.RequirementsConfig != nil && doc.RequirementSources == nil {
		diff.count("requirements_config", "keep")
	}
	// Named sources: project-plane adds/updates by name; hidden globals
	// resolve by name against the target's global plane (unknown names
	// warn and skip — an export from another deployment is not an error).
	if len(doc.RequirementSources) > 0 {
		current := map[string]RequirementSourceExport{}
		for _, src := range mustReqSourcesForImport(s, ctx, org, project) {
			current[src.Name] = src
		}
		for _, src := range doc.RequirementSources {
			src.Name = strings.TrimSpace(src.Name)
			cur, ok := current[src.Name]
			switch {
			case !ok:
				diff.Changes = append(diff.Changes, ImportChange{Section: "requirement_sources", Key: src.Name, Op: "add", After: src})
				diff.count("requirement_sources", "add")
			case cur != src:
				diff.Changes = append(diff.Changes, ImportChange{Section: "requirement_sources", Key: src.Name, Op: "update", Before: cur, After: src})
				diff.count("requirement_sources", "update")
			default:
				diff.count("requirement_sources", "keep")
			}
		}
	}
	if len(doc.RequirementHidden) > 0 {
		hiddenNow := map[string]bool{}
		for _, name := range mustHiddenGlobalNames(s, ctx, org, project) {
			hiddenNow[name] = true
		}
		for _, name := range doc.RequirementHidden {
			name = strings.TrimSpace(name)
			if hiddenNow[name] {
				diff.count("requirement_hidden", "keep")
				continue
			}
			diff.Changes = append(diff.Changes, ImportChange{Section: "requirement_hidden", Key: name, Op: "add", After: name})
			diff.count("requirement_hidden", "add")
		}
	}
	if mode, dims, ok, err := s.readMetricsConfig(ctx, org, project); err != nil {
		return nil, s.internalQ(err)
	} else if doc.MetricsSettings != nil {
		cur := metrics.Config{Mode: metrics.Mode(mode), Dims: dims}
		if !ok {
			diff.Changes = append(diff.Changes, ImportChange{Section: "metrics_settings", Op: "add", After: doc.MetricsSettings})
			diff.count("metrics_settings", "add")
		} else if cur.Mode != doc.MetricsSettings.Mode || !dimsEqual(cur.Dims, doc.MetricsSettings.Dims) {
			diff.Changes = append(diff.Changes, ImportChange{Section: "metrics_settings", Op: "update",
				Before: cur, After: doc.MetricsSettings})
			diff.count("metrics_settings", "update")
		} else {
			diff.count("metrics_settings", "keep")
		}
	}
	if curGates, ok, err := s.readGatePolicyRow(ctx, org, project); err != nil {
		return nil, s.internalQ(err)
	} else if doc.Gates != nil {
		switch {
		case !ok:
			diff.Changes = append(diff.Changes, ImportChange{Section: "gates", Op: "add", After: doc.Gates})
			diff.count("gates", "add")
		case !gatePolicyEqual(curGates, doc.Gates):
			diff.Changes = append(diff.Changes, ImportChange{Section: "gates", Op: "update",
				Before: curGates, After: doc.Gates})
			diff.count("gates", "update")
		default:
			diff.count("gates", "keep")
		}
	}

	if !apply {
		return diff, nil
	}

	// --- apply: ONE transaction, sections in a fixed order ---
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = tx.Rollback() }()
	now := time.Now().UnixMilli()
	for k, v := range doc.Settings {
		raw, _ := json.Marshal(v)
		if _, err := tx.ExecContext(ctx, s.db.Rebind(
			`INSERT INTO project_settings (org_id, project_id, key, value, updated_at, updated_by)
				 VALUES ((SELECT org_id FROM projects WHERE id = ?), ?, ?, ?, ?, ?)
			 ON CONFLICT(project_id, key) DO UPDATE SET value = excluded.value,
			 updated_at = excluded.updated_at, updated_by = excluded.updated_by`),
			project, project, k, string(raw), now, actor); err != nil {
			return nil, s.internalQ(err)
		}
	}
	for _, k := range doc.LabelKinds {
		if _, err := tx.ExecContext(ctx, s.db.Rebind(`
			INSERT INTO label_kinds (org_id, project_id, kind, display_name, position, use_tree, use_metadata,
				use_facet, use_case, hidden, status, first_seen_at, updated_at, updated_by)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT(project_id, kind) DO UPDATE SET display_name = excluded.display_name,
				position = excluded.position, use_tree = excluded.use_tree,
				use_metadata = excluded.use_metadata, use_facet = excluded.use_facet,
				use_case = excluded.use_case,
				hidden = excluded.hidden, status = excluded.status,
				first_seen_at = CASE WHEN label_kinds.first_seen_at = 0 THEN excluded.first_seen_at
				                     ELSE label_kinds.first_seen_at END,
				updated_at = excluded.updated_at, updated_by = excluded.updated_by`),
			org, project, k.Kind, k.DisplayName, k.Position, b2iSettings(k.UseTree), b2iSettings(k.UseMetadata),
			b2iSettings(k.UseFacet), b2iSettings(k.UseCase), b2iSettings(k.Hidden), k.Status, k.FirstSeenAt, now, actor); err != nil {
			return nil, s.internalQ(err)
		}
	}
	for _, g := range doc.FilterGroups {
		name := strings.TrimSpace(g.Name)
		var id string
		err := tx.QueryRowContext(ctx, s.db.Rebind(
			`SELECT id FROM filter_groups WHERE project_id = ? AND name = ?`), project, name).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			id = ids.New()
			if _, err := tx.ExecContext(ctx, s.db.Rebind(
				`INSERT INTO filter_groups (id, org_id, project_id, name, position, created_at, updated_at)
				 VALUES (?, ?, ?, ?, ?, ?, ?)`), id, org, project, name, g.Position, now, now); err != nil {
				return nil, s.internalQ(err)
			}
			continue
		}
		if err != nil {
			return nil, s.internalQ(err)
		}
		if _, err := tx.ExecContext(ctx, s.db.Rebind(
			`UPDATE filter_groups SET position = ?, updated_at = ? WHERE id = ? AND project_id = ?`),
			g.Position, now, id, project); err != nil {
			return nil, s.internalQ(err)
		}
	}
	for _, v := range doc.Vars {
		if _, err := tx.ExecContext(ctx, s.db.Rebind(
			`INSERT INTO project_vars (org_id, project_id, name, value, description, updated_at, updated_by)
			 VALUES (?, ?, ?, ?, ?, ?, ?)
			 ON CONFLICT(project_id, name) DO UPDATE SET value = excluded.value,
			 description = excluded.description, updated_at = excluded.updated_at,
			 updated_by = excluded.updated_by`),
			org, project, v.Name, v.Value, v.Description, now, actor); err != nil {
			return nil, s.internalQ(err)
		}
	}
	if doc.RequirementsConfig != nil && doc.RequirementSources == nil {
		// Legacy section: the 00025 migration's mapping, re-applied —
		// one project source named 'requirement' + hide of the global
		// default (the old "an explicit row IS the extraction" contract).
		// (aerr can't fire here; the pre-write pass already normalized.)
		cfg, aerr := normalizeReqConfig(*doc.RequirementsConfig)
		if aerr != nil {
			return nil, aerr
		}
		if _, err := tx.ExecContext(ctx, s.db.Rebind(`
			INSERT INTO requirement_sources (id, org_id, project_id, name, label_name, link_type, key_pattern, url_template, enabled, position, created_at, updated_at, updated_by)
			VALUES (?, ?, ?, 'requirement', ?, ?, ?, ?, 1, 0, ?, ?, ?)
			ON CONFLICT (project_id, name) DO UPDATE SET label_name = excluded.label_name,
				link_type = excluded.link_type, key_pattern = excluded.key_pattern,
				url_template = excluded.url_template, updated_at = excluded.updated_at,
				updated_by = excluded.updated_by`),
			ids.New(), org, project, cfg.LabelName, cfg.LinkType, cfg.KeyPattern, cfg.URLTemplate, now, now, actor); err != nil {
			return nil, s.internalQ(err)
		}
		if _, err := tx.ExecContext(ctx, s.db.Rebind(`
			INSERT INTO requirement_source_hides (org_id, project_id, source_id, hidden_at, hidden_by)
			SELECT ?, ?, s.id, ?, ? FROM requirement_sources s
			WHERE s.project_id = '' AND s.name = 'requirement'
			ON CONFLICT (project_id, source_id) DO NOTHING`),
			org, project, now, actor); err != nil {
			return nil, s.internalQ(err)
		}
	}
	for _, src := range doc.RequirementSources {
		// (validated above; discard the trimmed returns' error path)
		name, cfg, _ := normalizeReqSource(RequirementSourceInput{
			Name: src.Name, LabelName: src.LabelName, LinkType: src.LinkType,
			KeyPattern: src.KeyPattern, URLTemplate: src.URLTemplate})
		enabled := 0
		if src.Enabled {
			enabled = 1
		}
		if _, err := tx.ExecContext(ctx, s.db.Rebind(`
			INSERT INTO requirement_sources (id, org_id, project_id, name, label_name, link_type, key_pattern, url_template, enabled, position, created_at, updated_at, updated_by)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT (project_id, name) DO UPDATE SET label_name = excluded.label_name,
				link_type = excluded.link_type, key_pattern = excluded.key_pattern,
				url_template = excluded.url_template, enabled = excluded.enabled,
				position = excluded.position, updated_at = excluded.updated_at,
				updated_by = excluded.updated_by`),
			ids.New(), org, project, name, cfg.LabelName, cfg.LinkType, cfg.KeyPattern,
			cfg.URLTemplate, enabled, src.Position, now, now, actor); err != nil {
			return nil, s.internalQ(err)
		}
	}
	for _, rawName := range doc.RequirementHidden {
		name := strings.TrimSpace(rawName)
		res, err := tx.ExecContext(ctx, s.db.Rebind(`
			INSERT INTO requirement_source_hides (org_id, project_id, source_id, hidden_at, hidden_by)
			SELECT ?, ?, s.id, ?, ? FROM requirement_sources s
			WHERE s.project_id = '' AND s.name = ?
			ON CONFLICT (project_id, source_id) DO NOTHING`),
			org, project, now, actor, name)
		if err != nil {
			return nil, s.internalQ(err)
		}
		if n, rerr := res.RowsAffected(); rerr == nil && n == 0 {
			diff.Warnings = append(diff.Warnings,
				fmt.Sprintf("requirement_hidden: no global source named %q on this deployment — skipped", name))
		}
	}
	if doc.MetricsSettings != nil {
		dimsJSON := "[]"
		if len(doc.MetricsSettings.Dims) > 0 {
			raw, _ := json.Marshal(doc.MetricsSettings.Dims)
			dimsJSON = string(raw)
		}
		if _, err := tx.ExecContext(ctx, s.db.Rebind(
			`INSERT INTO metrics_config (org_id, project_id, mode, dims_json, updated_at)
			 VALUES (?, ?, ?, ?, ?)
			 ON CONFLICT (project_id) DO UPDATE SET mode = excluded.mode,
				dims_json = excluded.dims_json, updated_at = excluded.updated_at`),
			org, project, string(doc.MetricsSettings.Mode), dimsJSON, now); err != nil {
			return nil, s.internalQ(err)
		}
	}
	if doc.Gates != nil {
		policy := ingest.GatePolicy{Rules: doc.Gates.Rules, Downgrade: doc.Gates.Downgrade}
		raw, _ := json.Marshal(policy)
		if _, err := tx.ExecContext(ctx, s.db.Rebind(`
			INSERT INTO gate_policies (org_id, project_id, policy_json, updated_at, updated_by)
			VALUES (?, ?, ?, ?, ?)
			ON CONFLICT(project_id) DO UPDATE SET policy_json = excluded.policy_json,
				updated_at = excluded.updated_at, updated_by = excluded.updated_by`),
			org, project, string(raw), now, actor); err != nil {
			return nil, s.internalQ(err)
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, s.internalQ(err)
	}
	return diff, nil
}

// ExportUser builds the user-plane document (own prefs only — self export).
func (s *Service) ExportUser(ctx context.Context, principal string) (*SettingsExportDoc, error) {
	doc := &SettingsExportDoc{SchemaVersion: SettingsSchemaVersion, Plane: "user", Settings: map[string]json.RawMessage{}}
	for _, e := range mustEntries(s.ListUserPrefs(ctx, principal)) {
		doc.Settings[e.Key] = e.Value
	}
	if len(doc.Settings) == 0 {
		doc.Settings = nil
	}
	return doc, nil
}

// ImportUser previews/applies a user-plane document onto the CALLER's own
// prefs (upsert-by-key, no deletes).
func (s *Service) ImportUser(ctx context.Context, principal string,
	doc *SettingsExportDoc, apply bool) (*ImportDiff, *ingest.APIError) {
	if doc.Settings != nil {
		if aerr := validateKV(doc.Settings); aerr != nil {
			return nil, aerr
		}
	}
	diff := &ImportDiff{Plane: "user", Apply: apply, Changes: []ImportChange{}, Counts: map[string]int{}}
	current := map[string]json.RawMessage{}
	for _, e := range mustEntries(s.ListUserPrefs(ctx, principal)) {
		current[e.Key] = e.Value
	}
	for k, v := range doc.Settings {
		switch cur, ok := current[k]; {
		case !ok:
			diff.Changes = append(diff.Changes, ImportChange{Section: "settings", Key: k, Op: "add", After: v})
			diff.count("settings", "add")
		case !equalJSON(cur, v):
			diff.Changes = append(diff.Changes, ImportChange{Section: "settings", Key: k, Op: "update", Before: cur, After: v})
			diff.count("settings", "update")
		default:
			diff.count("settings", "keep")
		}
	}
	if !apply {
		return diff, nil
	}
	if aerr := s.SetUserPrefs(ctx, principal, doc.Settings); aerr != nil {
		return nil, aerr
	}
	return diff, nil
}

// --- import helpers --------------------------------------------------------------

func labelKindEqual(a, b model.LabelKind) bool {
	return a.Kind == b.Kind && a.DisplayName == b.DisplayName && a.Position == b.Position &&
		a.UseTree == b.UseTree && a.UseMetadata == b.UseMetadata && a.UseFacet == b.UseFacet &&
		a.UseCase == b.UseCase && a.Hidden == b.Hidden && a.Status == b.Status
}

func reqConfigEqual(a, b model.RequirementExtractionConfig) bool {
	return a.LabelName == b.LabelName && a.LinkType == b.LinkType &&
		a.KeyPattern == b.KeyPattern && a.URLTemplate == b.URLTemplate
}

// mustReqSourcesForImport reads the project's own sources for the import
// diff (best-effort read: an empty list on error, matching the
// mustEntries/mustGroups posture — the apply pass still validates).
func mustReqSourcesForImport(s *Service, ctx context.Context, org, project string) []RequirementSourceExport {
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(`
		SELECT name, label_name, link_type, key_pattern, url_template, enabled, position
		FROM requirement_sources WHERE project_id = ?
		ORDER BY position, name, id`), project)
	if err != nil {
		return nil
	}
	defer func() { _ = rows.Close() }()
	var out []RequirementSourceExport
	for rows.Next() {
		var src RequirementSourceExport
		var enabled int
		if err := rows.Scan(&src.Name, &src.LabelName, &src.LinkType, &src.KeyPattern,
			&src.URLTemplate, &enabled, &src.Position); err != nil {
			return nil
		}
		src.Enabled = enabled == 1
		out = append(out, src)
	}
	if err := rows.Err(); err != nil {
		return nil // the empty list, as a failed query reads: never a half read
	}
	return out
}

// mustHiddenGlobalNames reads the global source names this project hides
// (best-effort read for the import diff).
func mustHiddenGlobalNames(s *Service, ctx context.Context, org, project string) []string {
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(`
		SELECT g.name FROM requirement_source_hides h
		JOIN requirement_sources g ON g.id = h.source_id AND g.project_id = ''
		WHERE h.project_id = ? ORDER BY g.name`), project)
	if err != nil {
		return nil
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil
		}
		out = append(out, name)
	}
	if err := rows.Err(); err != nil {
		return nil // the empty list, as a failed query reads: never a half read
	}
	return out
}

func dimsEqual(a, b []metrics.DimRule) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// gatePolicyEqual compares the policy SUBSTANCE (rules + downgrade);
// bookkeeping (updatedAt/By) never counts as a change.
func gatePolicyEqual(a, b *ingest.GatePolicyView) bool {
	if a.Downgrade != b.Downgrade || len(a.Rules) != len(b.Rules) {
		return false
	}
	for i := range a.Rules {
		if a.Rules[i] != b.Rules[i] {
			return false
		}
	}
	return true
}

func mustGroups(groups []FilterGroup, _ *ingest.APIError) []FilterGroup {
	return groups
}

package triage

// fpolicy_read.go — THE EFFECTIVE DETECTION POLICY READ (openspec
// add-policy-picker, design D6 + §3.1/§3.2): the settings editor's two
// server reads' second half. The editor edits the project's
// fingerprint_policy as a FORM and never resolves the planes on the
// client — the policy merges FIELD BY FIELD with lists REPLACING over
// five planes (fpolicy.go), so the whole-value effective-settings read
// would lie (fingerprint_policy is deliberately NOT an overlapping key)
// and a client walk would re-implement the triage resolver (the role-law
// skips, the detectors sanitize, the boot mapping).
//
// THE LAW OF THIS FILE: every VALUE the read answers is the RESOLVER'S
// OWN — `fpCfgFor`, unedited, run twice inside ONE read transaction:
//
//   - `effective`   = fpCfgFor(project)                      — what matches now;
//   - `inherited`    = fpCfgFor(project) with the project's own  — the Inherit
//                      policy row reading as ABSENT (through        preview of
//                      fpProjectLayerRemoved, the querier seam      every row;
//                      fpCfgFor already takes) — the resolver's
//                      walk, never a second implementation of it.
//
// What this file adds is the ATTRIBUTION — which plane answered each
// field — computed over the same snapshot's raw rows with the resolver's
// own decision rules (the role law through the registry, the detectors
// map through the resolver's own sanitize, the boot flags), plus the
// provenance the form renders: the stored project layer with its
// dialect, the applied planes' raw contributions, every corrupt plane
// the resolver ignored (never rendered as "not set"), the registry's
// type vocabulary and the bounds the form mirrors. Task 3's oracle
// (fpolicy_read_test.go) pins the attribution against fpCfgFor over the
// plane matrix, so the two never drift apart silently.
//
// THE REWRITE RECIPE (§3.1 `rewrite`): a stored layer speaks ONE dialect
// and the server refuses a "preserved legacy sub-object" beside
// detection fields — so a legacy project layer is read-only until it is
// rewritten whole. The recipe is computed HERE, where the resolver's
// coherence law lives (a client-side recipe could produce the very 400
// the form exists to prevent), and offered only when it passes the
// project plane's whole save path; a recipe that path would refuse is
// answered `blocked` with the server's own reason, never offered.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/burgdev/testorama/internal/ingest"
)

// The policy source planes on the wire (design §3.1): `source` is the
// innermost plane that answered the field. The instance plane is the
// triage.fingerprint settings row (fpolicy.go's warn keys spell it
// "global"; the web's shell spells it 'global' for display — the WIRE
// says instance). The boot plane is the triage.yaml / env config, which
// the boot mapping (SeedGlobalFingerprintFromConfig) seeds onto the
// instance row once; default is the built-in answer.
const (
	PolicySourceProject  = "project"
	PolicySourceSpace    = "space"
	PolicySourceOrg      = "org"
	PolicySourceInstance = "instance"
	PolicySourceBoot     = "boot"
	PolicySourceDefault  = "default"
)

// fpSourceOrder lists the source planes outermost first (the resolver's
// own apply order: instance > org > space > project, over boot, over the
// default) — "innermost" below means the LAST entry.
var fpSourceOrder = []string{PolicySourceDefault, PolicySourceBoot, PolicySourceInstance, PolicySourceOrg, PolicySourceSpace, PolicySourceProject}

// The stored dialects on the wire (design §3.1): detection | legacy |
// invalid. An empty-but-valid layer (a row that sets nothing) reads as
// detection — the current spelling an edit continues in.
const (
	PolicyDialectDetection = "detection"
	PolicyDialectLegacy    = "legacy"
	PolicyDialectInvalid   = "invalid"
)

// FingerprintPolicyEnabledMax mirrors the active set's 16-entry bound
// (validateDetectionFields, fpolicy.go; the query plane's settings.go
// mirror) — the form's guard reads it off the wire instead of a second
// client-side constant. Pinned against the validator by the read's test.
const FingerprintPolicyEnabledMax = 16

// FingerprintPolicyValueBytesMax mirrors the KV value cap the settings
// planes enforce (internal/query's maxSettingValue, 4096) — the form's
// body-size guard reads it off the wire.
const FingerprintPolicyValueBytesMax = 4096

// --- the wire shape ---------------------------------------------------------------

// PolicyField is one stored knob's provenance: the effective value and
// the plane that answered it, and the value and plane that would answer
// with the project's own layer REMOVED (the Inherit preview — the
// resolver's walk, never a client's).
type PolicyField struct {
	Effective       any    `json:"effective"`
	Source          string `json:"source"`
	Inherited       any    `json:"inherited"`
	InheritedSource string `json:"inheritedSource"`
}

// PolicyEnabledField is the active set's provenance. enabled[] is ONE
// list the resolver SPLITS into the windows (cfg.ActiveTypes) and the
// async names (cfg.PluginTypes) — and the legacy plugin_types spelling
// moves the async half ALONE (TestLegacyPluginTypesReplacesAsyncOnly),
// so one blended source would lie: each half states its own. The
// embedded whole-list source is the innermost plane that answered
// EITHER half; read windows/async when the two differ.
type PolicyEnabledField struct {
	PolicyField
	Windows PolicyField `json:"windows"`
	Async   PolicyField `json:"async"`
}

// PolicyFields covers the seven stored knobs. primary is ONE knob for
// both spellings (primary and the legacy match_type), enabled for
// enabled and the legacy plugin_types (fpCfgFor maps them onto the same
// fields). `effective` for primary and fallback is "" when the
// derivation answers (the legacy rule); suggest is ["message"] when no
// plane spells it; detectors is {} when none does.
type PolicyFields struct {
	CaseScoped      PolicyField        `json:"case_scoped"`
	SignatureAnchor PolicyField        `json:"signature_anchor"`
	Primary         PolicyField        `json:"primary"`
	Fallback        PolicyField        `json:"fallback"`
	Suggest         PolicyField        `json:"suggest"`
	Enabled         PolicyEnabledField `json:"enabled"`
	Detectors       PolicyField        `json:"detectors"`
}

// PolicyStoredLayer is the project's own stored layer: its dialect, its
// raw JSON, and — for an invalid row — the parse's own text.
type PolicyStoredLayer struct {
	Dialect string          `json:"dialect"`
	Layer   json.RawMessage `json:"layer"`
	Error   string          `json:"error,omitempty"`
}

// PolicyLayer is one applied plane's raw contribution (the chain the
// form renders under "all layers"): boot (present iff the deployment's
// own config spells a policy knob — design §10 item 8), then the stored
// planes outermost first.
type PolicyLayer struct {
	Plane   string          `json:"plane"`
	Dialect string          `json:"dialect"`
	Layer   json.RawMessage `json:"layer"`
}

// PolicyIgnoredPlane names one plane the resolver ignored — a whole
// corrupt row (Field empty) or one corrupt field the role law skipped
// (Field set) — with the resolver's reason. A bad row must never read as
// "not set".
type PolicyIgnoredPlane struct {
	Plane  string `json:"plane"`
	Field  string `json:"field,omitempty"`
	Reason string `json:"reason"`
}

// PolicyJSFamily is the js family's declared role and confidence (its
// adapter's FamilyType answer — a script detector is an attach tier).
type PolicyJSFamily struct {
	Role       string `json:"role"`
	Confidence string `json:"confidence"`
}

// PolicyVocabulary is the registry's own metadata: every registered
// type with its role, confidence, strictness and refinement edges (the
// assertion_strict entry carries the pinned warning verbatim — the form
// reads it once, from here), the fallback vocabulary (the four concrete
// windows), and the js family's declared role and confidence.
type PolicyVocabulary struct {
	Types     []DetectorType `json:"types"`
	Fallbacks []string       `json:"fallbacks"`
	JSFamily  PolicyJSFamily `json:"jsFamily"`
}

// PolicyLimits are the bounds the form mirrors before the save.
type PolicyLimits struct {
	EnabledMax    int `json:"enabledMax"`
	AsyncMax      int `json:"asyncMax"`
	ValueBytesMax int `json:"valueBytesMax"`
}

// PolicyRewriteDrop is one formula knob the rewrite drops from this
// project: what it sets today, and the value and plane answering after.
type PolicyRewriteDrop struct {
	Field       string `json:"field"`
	Before      any    `json:"before"`
	After       any    `json:"after"`
	AfterSource string `json:"afterSource"`
}

// PolicyRewritePin names one pin the rewrite forces (design §3.3 item
// 1): the field, the list the project INHERITS today (before), the list
// the recipe's layer WRITES (after) and the plane that answers before —
// both lists in the canonical order the save path's validator accepts.
// The confirmation reads it as "This project stops inheriting its active
// types."
type PolicyRewritePin struct {
	Field        string   `json:"field"`
	Before       []string `json:"before"`
	After        []string `json:"after"`
	BeforeSource string   `json:"beforeSource"`
}

// PolicyRewrite is the legacy → detection rewrite: either a Layer that
// PUTs as-is through PUT /settings (with the Drops it causes and the Pins
// it forces — both always arrays, empty when nothing applies), or Blocked
// with the save path's own reason (never offered as a layer).
type PolicyRewrite struct {
	Layer   map[string]any      `json:"layer,omitempty"`
	Drops   []PolicyRewriteDrop `json:"drops"`
	Pins    []PolicyRewritePin  `json:"pins"`
	Blocked string              `json:"blocked,omitempty"`
}

// fpBlocked answers a recipe the save path would refuse: the reason and
// empty drops and pins arrays (never an offered layer, never a null).
func fpBlocked(reason string) *PolicyRewrite {
	return &PolicyRewrite{Blocked: reason, Drops: []PolicyRewriteDrop{}, Pins: []PolicyRewritePin{}}
}

// EffectiveFingerprintPolicy is the effective detection policy read's
// answer (design §3.1).
type EffectiveFingerprintPolicy struct {
	Plane      string               `json:"plane"`
	Stored     *PolicyStoredLayer   `json:"stored,omitempty"`
	Fields     PolicyFields         `json:"fields"`
	Layers     []PolicyLayer        `json:"layers"`
	Ignored    []PolicyIgnoredPlane `json:"ignored"`
	Vocabulary PolicyVocabulary     `json:"vocabulary"`
	Limits     PolicyLimits         `json:"limits"`
	Rewrite    *PolicyRewrite       `json:"rewrite"`
}

// --- the resolver's own answer, twice ------------------------------------------------

// fpProjectLayerRemoved is the fpQuerier the INHERITED walk runs
// through: the SAME transaction, but the project plane's POLICY row reads
// as ABSENT — fpCfgFor's own walk with the project's own layer REMOVED
// (design D6: "the resolver's answer, not a client walk"). Every other
// read (the scope, the instance, org and space planes) passes through
// untouched. THE SEAM MATCHES THE KEY ARGUMENT (design §3.3 item 9):
// a statement is the project policy read when it names project_settings
// as its FROM table AND carries ProjectFingerprintKey among its
// arguments — never a substring of the SQL text. A second
// project_settings read inside fpCfgFor under ANOTHER key passes through
// unblanked: blanking it would silently read as "not set". The
// interception itself is pinned by the read's oracle (a resolver that
// stopped reading the project layer through its querier would answer
// inherited == effective for a project that stores a layer) and by the
// seam's own unit pin (both match arms).
type fpProjectLayerRemoved struct{ q fpQuerier }

// fpProjectPolicyProbe answers no row on either dialect, so the plane
// reads as unset (sql.ErrNoRows) — projectFingerprintPolicy's own
// not-found arm.
const fpProjectPolicyProbe = `SELECT value FROM project_settings WHERE 0 = 1`

func (q fpProjectLayerRemoved) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	if fpIsProjectPolicyRead(query, args) {
		return q.q.QueryRowContext(ctx, fpProjectPolicyProbe)
	}
	return q.q.QueryRowContext(ctx, query, args...)
}

// fpIsProjectPolicyRead answers whether one statement is the project
// plane's POLICY read: the project_settings table named as its FROM
// table, and the policy key among its arguments (the data, not the text).
func fpIsProjectPolicyRead(query string, args []any) bool {
	if !fpFromTable(query, "project_settings") {
		return false
	}
	for _, a := range args {
		if key, ok := a.(string); ok && key == ProjectFingerprintKey {
			return true
		}
	}
	return false
}

// fpFromTable answers whether a statement's FROM clause names table:
// the statement's own words, scanned for the word after FROM — robust
// to the dialect rebind (? → $1) and to any spacing, and never fooled by
// the table's name appearing inside a string literal or a column name.
func fpFromTable(query, table string) bool {
	words := strings.FieldsFunc(strings.ToLower(query), func(r rune) bool {
		// a separator: neither a lowercase letter nor an underscore
		return (r < 'a' || r > 'z') && r != '_'
	})
	for i := 0; i+1 < len(words); i++ {
		if words[i] == "from" && words[i+1] == table {
			return true
		}
	}
	return false
}

// fpReadSeam is the read's TEST seam — nil on the exported path (nothing
// in production passes one). wrap decorates the snapshot's querier (a
// recording querier: the pin that the read never touches another
// settings key, design §3.3 item 10); between runs between the two
// resolver runs (the snapshot pin, item 7: a writer that moves the
// project to another space between the runs must not split the answer).
type fpReadSeam struct {
	wrap    func(fpQuerier) fpQuerier
	between func(ctx context.Context)
}

// EffectiveFingerprintPolicy answers the project's effective detection
// policy with per-field provenance — the contract of design §3.1. Every
// value is fpCfgFor's own (run twice in one read transaction: with the
// project's layer, and through fpProjectLayerRemoved without it);
// the attribution, the stored layer, the applied planes, the ignored
// planes, the vocabulary, the limits and the rewrite recipe are this
// file's. An unknown project resolves like the resolver does (the zero
// scope: no tenant planes) — the handler answers the 404 before this.
func (s *Service) EffectiveFingerprintPolicy(ctx context.Context, project string) (*EffectiveFingerprintPolicy, error) {
	return s.fpReadEffective(ctx, project, nil)
}

// fpReadEffective is the read's body over ONE transaction. WHAT THE
// TRANSACTION GIVES, PER DRIVER (design §3.3 item 7 — said precisely,
// because the options ask for more than one driver delivers):
//
//   - Postgres: one REPEATABLE READ, read-only transaction — every
//     statement of all three passes sees the snapshot the first one took.
//   - SQLite (modernc.org/sqlite v1.61.1, tx.go newTx): a plain deferred
//     `begin` — the driver never reads Isolation, and ReadOnly only
//     skips the begin-mode suffix (none on the read pool anyway:
//     _txlock rides the write DSN alone, and the read pool has no
//     query_only). The consistency of the two runs and the attribution
//     pass therefore rests on SQLite's own WAL READ SNAPSHOT: a read
//     transaction sees the database as of its FIRST read statement until
//     it ends, while writers commit past it. That is the WAL snapshot
//     law, not an isolation level this transaction asked for; the
//     between-runs pin (fpolicy_read_test.go) holds the answer to it.
func (s *Service) fpReadEffective(ctx context.Context, project string, seam *fpReadSeam) (*EffectiveFingerprintPolicy, error) {
	tx, err := s.db.Read.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return nil, fmt.Errorf("detection policy read: begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var q fpQuerier = tx
	if seam != nil && seam.wrap != nil {
		q = seam.wrap(q)
	}
	// THE RESOLVER'S ANSWER, twice, on one snapshot.
	cfgEff := s.fpCfgFor(ctx, q, project)
	if seam != nil && seam.between != nil {
		seam.between(ctx)
	}
	cfgInh := s.fpCfgFor(ctx, fpProjectLayerRemoved{q: q}, project)

	// The attribution: the raw rows of every plane on the same snapshot.
	planes, err := s.fpPolicyPlanes(ctx, q, project)
	if err != nil {
		return nil, err
	}
	eff := s.fpAttribute(planes)
	inh := s.fpAttribute(planes.withoutProject())

	out := &EffectiveFingerprintPolicy{
		Plane:      PolicySourceProject,
		Layers:     []PolicyLayer{},
		Ignored:    []PolicyIgnoredPlane{},
		Vocabulary: s.fingerprintVocabulary(),
		Limits: PolicyLimits{
			EnabledMax:    FingerprintPolicyEnabledMax,
			AsyncMax:      s.cfg.DetectorMaxTypes,
			ValueBytesMax: FingerprintPolicyValueBytesMax,
		},
	}
	// THE BOOT PLANE (design §10 item 8): the deployment's own config
	// (triage.yaml / env) is the chain's outermost plane. It contributes
	// when — and only when — it spells a policy knob; the entry spells
	// exactly what the config spells, so a `source: boot` always has its
	// layer in the chain (outermost first, before the instance row).
	if boot := s.fpBootLayer(); boot != nil {
		out.Layers = append(out.Layers, *boot)
	}
	for _, pl := range planes.rows {
		switch {
		case !pl.exists:
			// no row: the plane is simply not in the chain
		case pl.parseErr != nil:
			out.Ignored = append(out.Ignored, PolicyIgnoredPlane{Plane: pl.plane, Reason: pl.parseErr.Error()})
		case !pl.set:
			// a valid row that sets nothing: the resolver applies nothing
		default:
			out.Layers = append(out.Layers, PolicyLayer{Plane: pl.plane, Dialect: pl.dialect, Layer: pl.raw})
		}
	}
	out.Ignored = append(out.Ignored, eff.ignored...)
	if pr := planes.project(); pr.exists {
		st := &PolicyStoredLayer{Dialect: pr.dialect, Layer: pr.raw}
		if pr.parseErr != nil {
			st.Error = pr.parseErr.Error()
		}
		out.Stored = st
	}

	out.Fields = PolicyFields{
		CaseScoped:      fpField(cfgEff.CaseScoped, cfgInh.CaseScoped, eff.src, inh.src, "case_scoped"),
		SignatureAnchor: fpField(fpAnchorWord(cfgEff.SignatureAnchor), fpAnchorWord(cfgInh.SignatureAnchor), eff.src, inh.src, "signature_anchor"),
		Primary:         fpField(cfgEff.MatchType, cfgInh.MatchType, eff.src, inh.src, "primary"),
		Fallback:        fpField(cfgEff.Fallback, cfgInh.Fallback, eff.src, inh.src, "fallback"),
		Suggest:         fpField(fpSuggestOf(cfgEff), fpSuggestOf(cfgInh), eff.src, inh.src, "suggest"),
		Detectors:       fpField(fpDetectorsOf(cfgEff), fpDetectorsOf(cfgInh), eff.src, inh.src, "detectors"),
	}
	windowsEff, asyncEff := fpSplitEnabled(cfgEff)
	windowsInh, asyncInh := fpSplitEnabled(cfgInh)
	out.Fields.Enabled = PolicyEnabledField{
		PolicyField: PolicyField{
			Effective:       append(append([]string{}, windowsEff...), asyncEff...),
			Source:          fpInnermostSource(eff.src),
			Inherited:       append(append([]string{}, windowsInh...), asyncInh...),
			InheritedSource: fpInnermostSource(inh.src),
		},
		Windows: fpField(windowsEff, windowsInh, eff.src, inh.src, "enabled.windows"),
		Async:   fpField(asyncEff, asyncInh, eff.src, inh.src, "enabled.async"),
	}
	out.Rewrite = s.fpRewriteRecipe(ctx, project, planes.scope, planes.project(), cfgEff, cfgInh, inh.src)
	return out, nil
}

// fpField renders one knob's provenance from the two resolver answers
// and the two attributions; a knob no plane answered is the default's.
func fpField(eff, inh any, srcEff, srcInh map[string]string, key string) PolicyField {
	return PolicyField{
		Effective:       eff,
		Source:          fpSourceOf(srcEff, key),
		Inherited:       inh,
		InheritedSource: fpSourceOf(srcInh, key),
	}
}

// fpSourceOf answers the plane that answered key (default when none).
func fpSourceOf(src map[string]string, key string) string {
	if p, ok := src[key]; ok {
		return p
	}
	return PolicySourceDefault
}

// fpInnermostSource answers the whole-list source of a split knob: the
// innermost plane that answered EITHER half (the enabled list's top-level
// source — the halves state their own).
func fpInnermostSource(src map[string]string) string {
	best := fpSourceOf(src, "enabled.windows")
	for _, k := range []string{"enabled.windows", "enabled.async"} {
		if p := fpSourceOf(src, k); fpSourceIndex(p) > fpSourceIndex(best) {
			best = p
		}
	}
	return best
}

// fpSourceIndex places a source plane on the chain (outermost = 0).
func fpSourceIndex(plane string) int {
	for i, p := range fpSourceOrder {
		if p == plane {
			return i
		}
	}
	return -1
}

// The value renderers: the resolver's nil readings are the defaults the
// engine applies (a nil suggest list is the [message] tier, empty
// ActiveTypes the default active set, a nil detectors map no config) —
// rendered as the values they MEAN, never as JSON null.
func fpAnchorWord(anchor string) string {
	if anchor == "" {
		return AnchorTop // FingerprintConfig: "" = top
	}
	return anchor
}

func fpSuggestOf(cfg FingerprintConfig) []string {
	if cfg.Suggest == nil {
		return []string{FPTypeMessage}
	}
	return cfg.Suggest
}

func fpDetectorsOf(cfg FingerprintConfig) map[string]json.RawMessage {
	if cfg.Detectors == nil {
		return map[string]json.RawMessage{}
	}
	return cfg.Detectors
}

// fpSplitEnabled splits the resolver's answer the way the resolver split
// the list: the windows (ActiveTypes; empty reads as the default active
// set [top, bottom]) and the async names (PluginTypes).
func fpSplitEnabled(cfg FingerprintConfig) (windows, async []string) {
	windows = cfg.ActiveTypes
	if len(windows) == 0 {
		windows = []string{FPTypeTop, FPTypeBottom}
	}
	if cfg.PluginTypes == nil {
		async = []string{}
	} else {
		async = cfg.PluginTypes
	}
	return windows, async
}

// --- the attribution: which plane answered each field -------------------------------

// fpPolicyRow is one plane's stored row as the read sees it.
type fpPolicyRow struct {
	plane    string // instance | org | space | project
	raw      json.RawMessage
	exists   bool
	policy   FingerprintPolicy
	set      bool
	dialect  string
	parseErr error
}

// fpPolicyPlanes is the chain on one snapshot: the rows outermost first
// (instance, org, space, project — fpCfgFor's own apply order) and the
// project's scope.
type fpPolicyPlanes struct {
	rows  []fpPolicyRow
	scope projectScope
}

// withoutProject answers the chain with the project's row removed (the
// Inherit preview's attribution).
func (p fpPolicyPlanes) withoutProject() fpPolicyPlanes {
	out := fpPolicyPlanes{scope: p.scope}
	for _, r := range p.rows {
		if r.plane != PolicySourceProject {
			out.rows = append(out.rows, r)
		}
	}
	return out
}

// project answers the project plane's row (zero when absent).
func (p fpPolicyPlanes) project() fpPolicyRow {
	for _, r := range p.rows {
		if r.plane == PolicySourceProject {
			return r
		}
	}
	return fpPolicyRow{plane: PolicySourceProject}
}

// fpPolicyPlanes reads every plane's raw row through the snapshot's
// querier and parses each with the resolver's own parse (the corrupt
// rows are kept, not dropped: the read names them). Only the policy key's
// own rows are read — one statement per plane, each bound to
// GlobalFingerprintSetting or ProjectFingerprintKey (design §3.3 item
// 10; the recording-querier pin holds the whole SQL footprint to these
// statements plus the scope read). The scope read failing resolves
// without the org/space planes, exactly as fpCfgFor does (its own warn
// covers the log side).
func (s *Service) fpPolicyPlanes(ctx context.Context, q fpQuerier, project string) (fpPolicyPlanes, error) {
	rebind := s.db.Rebind
	scope, scErr := projectScopeTx(ctx, q, rebind, project)
	out := fpPolicyPlanes{scope: scope}
	read := func(plane, query string, args ...any) (fpPolicyRow, error) {
		row := fpPolicyRow{plane: plane}
		var raw []byte
		err := q.QueryRowContext(ctx, rebind(query), args...).Scan(&raw)
		if errors.Is(err, sql.ErrNoRows) {
			return row, nil
		}
		if err != nil {
			return row, fmt.Errorf("detection policy read: %s row: %w", plane, err)
		}
		row.exists, row.raw = true, json.RawMessage(raw)
		row.policy, row.set, row.parseErr = ParseFingerprintPolicy(raw)
		row.dialect = fpDialectOf(row.policy, row.parseErr)
		return row, nil
	}
	instance, err := read(PolicySourceInstance, `SELECT value FROM settings WHERE name = ?`, GlobalFingerprintSetting)
	if err != nil {
		return out, err
	}
	out.rows = append(out.rows, instance)
	if scErr == nil && scope.org != "" {
		org, err := read(PolicySourceOrg, `SELECT value FROM org_settings WHERE org_id = ? AND key = ?`, scope.org, ProjectFingerprintKey)
		if err != nil {
			return out, err
		}
		out.rows = append(out.rows, org)
	}
	if scErr == nil && scope.space != "" {
		space, err := read(PolicySourceSpace, `SELECT value FROM space_settings WHERE space_id = ? AND key = ?`, scope.space, ProjectFingerprintKey)
		if err != nil {
			return out, err
		}
		out.rows = append(out.rows, space)
	}
	pr, err := read(PolicySourceProject, `SELECT value FROM project_settings WHERE project_id = ? AND key = ?`, project, ProjectFingerprintKey)
	if err != nil {
		return out, err
	}
	out.rows = append(out.rows, pr)
	return out, nil
}

// fpDialectOf names a parsed layer's spelling (invalid when the parse
// refused). A layer that spells no field of either dialect reads as the
// current spelling.
func fpDialectOf(p FingerprintPolicy, parseErr error) string {
	if parseErr != nil {
		return PolicyDialectInvalid
	}
	if p.CaseScoped != nil || p.SignatureAnchor != "" || p.MatchType != "" || p.PluginTypes != nil {
		return PolicyDialectLegacy
	}
	return PolicyDialectDetection
}

// fpBootLayer answers the chain's boot entry — the deployment's own
// config (triage.yaml / env) as a policy layer — or nil when the config
// spells no policy knob (the built-in default is then the chain's base
// and no boot entry appears: design §10 item 8's "if and only if"). The
// spelling mirrors fpAttribute's boot half exactly:
//
//   - the loader's EXPLICIT formula knobs in the legacy spelling (the
//     boot mapping's own — SeedGlobalFingerprintFromConfig writes the
//     same two onto the instance row once);
//   - the spelled active set as the ONE detection list when the config
//     spells windows (its async names ride the same list, the config's
//     own order — the raw contribution);
//   - the async names ALONE in the legacy plugin_types spelling when the
//     config spells no window: the detection enabled list would claim the
//     windows half too ("empty means the default", never "unset").
//
// dialect classifies the entry by the stored layers' own rule (legacy
// when a formula knob or plugin_types is spelled, else detection): a
// deployment spelling formula knobs AND a window list reads legacy —
// clients read each key by its name, never the dialect.
func (s *Service) fpBootLayer() *PolicyLayer {
	boot := s.cfg.Fingerprint
	layer := map[string]any{}
	class := FingerprintPolicy{}
	if s.cfg.FingerprintCaseScopedExplicit {
		cs := boot.CaseScoped
		layer["case_scoped"], class.CaseScoped = cs, &cs
	}
	if s.cfg.FingerprintAnchorExplicit {
		layer["signature_anchor"], class.SignatureAnchor = boot.SignatureAnchor, boot.SignatureAnchor
	}
	switch {
	case boot.ActiveTypes != nil:
		layer["enabled"] = append(append([]string{}, boot.ActiveTypes...), boot.PluginTypes...)
	case boot.PluginTypes != nil:
		layer["plugin_types"], class.PluginTypes = boot.PluginTypes, boot.PluginTypes
	}
	if len(layer) == 0 {
		return nil
	}
	raw, err := json.Marshal(layer)
	if err != nil {
		return nil // a map of bool/string/[]string never fails to marshal
	}
	return &PolicyLayer{Plane: PolicySourceBoot, Dialect: fpDialectOf(class, nil), Layer: raw}
}

// fpAttribution is the attribution pass's answer: the plane that
// answered each knob (keyed by the wire's field names; the enabled
// halves by enabled.windows / enabled.async), and the corrupt FIELDS the
// resolver skipped inside otherwise-applied planes.
type fpAttribution struct {
	src     map[string]string
	ignored []PolicyIgnoredPlane
}

// fpAttribute walks the planes OUTER to INNER (the resolver's order —
// the innermost plane that spells a knob wins by overwriting) with the
// resolver's own decision rules, then the boot plane. It answers WHO,
// never WHAT: the values are fpCfgFor's (EffectiveFingerprintPolicy).
//
//   - primary: the detection primary or the legacy match_type — the role
//     law through the registry: a suggest-role selector is a corrupt
//     FIELD (skipped, named under ignored), the next plane inherits;
//   - enabled: a spelled enabled[] answers BOTH halves (an empty list is
//     the default windows with no async); the legacy plugin_types moves
//     the async half alone;
//   - detectors: a map that sanitizes to nothing (unregistered ids,
//     schema-failing values — the resolver's own sanitize) reads as
//     absent, so the plane does not answer;
//   - boot: the triage.yaml knobs the loader marked explicit, and a
//     spelled fingerprint.active (its two halves).
func (s *Service) fpAttribute(planes fpPolicyPlanes) fpAttribution {
	a := fpAttribution{src: map[string]string{}}
	// the boot plane FIRST — it sits under every stored plane (the boot
	// mapping seeds its explicit knobs onto the instance row once; the
	// config stays the plane under it), so a plane below overwrites it
	boot := s.cfg.Fingerprint
	if s.cfg.FingerprintCaseScopedExplicit {
		a.src["case_scoped"] = PolicySourceBoot
	}
	if s.cfg.FingerprintAnchorExplicit {
		a.src["signature_anchor"] = PolicySourceBoot
	}
	if boot.ActiveTypes != nil {
		a.src["enabled.windows"] = PolicySourceBoot
	}
	if boot.PluginTypes != nil {
		a.src["enabled.async"] = PolicySourceBoot
	}
	for _, r := range planes.rows {
		if !r.set || r.parseErr != nil {
			continue
		}
		p := r.policy
		if p.CaseScoped != nil {
			a.src["case_scoped"] = r.plane
		}
		if p.SignatureAnchor != "" {
			a.src["signature_anchor"] = r.plane
		}
		switch {
		case p.Primary != "":
			if s.detectors.TypeRole(p.Primary) == RoleSuggest {
				a.ignored = append(a.ignored, PolicyIgnoredPlane{Plane: r.plane, Field: "primary",
					Reason: "detection policy: primary names a suggest-role type — field ignored"})
			} else {
				a.src["primary"] = r.plane
			}
		case p.MatchType != "":
			if s.detectors.TypeRole(p.MatchType) == RoleSuggest {
				a.ignored = append(a.ignored, PolicyIgnoredPlane{Plane: r.plane, Field: "match_type",
					Reason: "detection policy: match_type names a suggest-role type — field ignored"})
			} else {
				a.src["primary"] = r.plane
			}
		}
		if p.Fallback != "" {
			a.src["fallback"] = r.plane
		}
		if p.Suggest != nil {
			a.src["suggest"] = r.plane
		}
		if p.Enabled != nil {
			a.src["enabled.windows"] = r.plane
			a.src["enabled.async"] = r.plane
		} else if p.PluginTypes != nil {
			a.src["enabled.async"] = r.plane
		}
		if p.Detectors != nil && s.sanitizedDetectorConfigs(r.plane, p.Detectors) != nil {
			a.src["detectors"] = r.plane
		}
	}
	return a
}

// fingerprintVocabulary snapshots the registry's own metadata: every
// registered type in registration order (the settings list's order),
// the fallback vocabulary (the registry's concrete windows) and the js
// family's declared role and confidence.
func (s *Service) fingerprintVocabulary() PolicyVocabulary {
	out := PolicyVocabulary{Types: []DetectorType{}, Fallbacks: []string{}}
	for _, d := range s.detectors.Detectors() {
		for _, t := range d.Types() {
			out.Types = append(out.Types, t)
			if validBuiltinFallback(t.Name) {
				out.Fallbacks = append(out.Fallbacks, t.Name)
			}
		}
	}
	if fam := s.detectors.Family(JSTypePrefix); fam != nil {
		if t, ok := fam.FamilyType(JSTypePrefix + "p." + FPTypeTop); ok {
			out.JSFamily = PolicyJSFamily{Role: string(t.Role), Confidence: t.Confidence}
		}
	}
	return out
}

// --- the rewrite recipe (§3.1 `rewrite`) --------------------------------------------

// fpWindowOrder is the canonical order of the active windows (the
// enabled[] vocabulary's own order; the async names follow in their
// stored order).
var fpWindowOrder = []string{FPTypeTop, FPTypeBottom, FPTypeCaseTop, FPTypeCaseBottom, FPTypeAssertionStrict}

// fpRewriteRecipe composes the rewrite of the project's stored LEGACY
// layer into the detection spelling — THE MINIMAL REWRITE (design §3.1
// `rewrite`, ruled at the server code review: §3.3 item 1): the layer
// preserves today's BEHAVIOUR and the project's INHERITANCE STRUCTURE.
//
//   - primary is the legacy match_type when present (one knob, both
//     spellings);
//   - enabled is OMITTED unless it must be spelled (fpRewriteEnabled): the
//     legacy layer never touched the windows (plugin_types moves the async
//     half alone, fpCfgFor), so a recipe without enabled keeps every
//     inheritance the project has today — legacy {match_type: case_top}
//     becomes {primary: case_top} and the project keeps inheriting its
//     active types. In the detection dialect a spelled enabled replaces
//     BOTH halves, so when it must be spelled (a non-empty plugin_types, or
//     a dropped case_scoped that changes which windows store facts today)
//     it pins the resolved windows AND the async names — forced by the
//     one-list law, and NAMED in pins so the dialog can say it;
//   - fallback, suggest and detectors stay unset (they inherit as they did);
//   - drops names each formula knob the legacy layer spells: its value
//     today and the value and plane answering after.
//
// nil when the stored layer is not legacy or has no mappable field
// (nothing to rewrite — "Stop overriding" remains the way out; an EMPTY
// legacy plugin_types sets nothing the resolver applies and maps nothing
// either); Blocked when the composed layer would not pass the project
// plane's whole save path (the shape bounds and the coherence law, the JS
// save-time hook, the detector cap) — the server's own reason, never an
// offered layer.
func (s *Service) fpRewriteRecipe(ctx context.Context, project string, scope projectScope, stored fpPolicyRow,
	eff, inh FingerprintConfig, inhSrc map[string]string) *PolicyRewrite {
	if !stored.exists || stored.parseErr != nil || stored.dialect != PolicyDialectLegacy {
		return nil
	}
	legacy := stored.policy
	if legacy.MatchType == "" && len(legacy.PluginTypes) == 0 {
		return nil // only formula knobs (or a plugin_types that sets nothing): nothing maps
	}
	layer := map[string]any{}
	if legacy.MatchType != "" {
		layer["primary"] = legacy.MatchType
	}
	pins := []PolicyRewritePin{}
	enabled := s.fpRewriteEnabled(legacy, eff, inh)
	if enabled != nil {
		layer["enabled"] = enabled
		windows, async := fpSplitEnabled(inh)
		pins = append(pins, PolicyRewritePin{Field: "enabled", Before: fpCanonicalList(windows, async),
			After: enabled, BeforeSource: fpInnermostSource(inhSrc)})
	}
	drops := []PolicyRewriteDrop{}
	if legacy.CaseScoped != nil {
		drops = append(drops, PolicyRewriteDrop{Field: "case_scoped", Before: eff.CaseScoped, After: inh.CaseScoped,
			AfterSource: fpSourceOf(inhSrc, "case_scoped")})
	}
	if legacy.SignatureAnchor != "" {
		drops = append(drops, PolicyRewriteDrop{Field: "signature_anchor", Before: fpAnchorWord(eff.SignatureAnchor),
			After: fpAnchorWord(inh.SignatureAnchor), AfterSource: fpSourceOf(inhSrc, "signature_anchor")})
	}
	recipe := &PolicyRewrite{Layer: layer, Drops: drops, Pins: pins}

	// THE PROJECT PLANE'S WHOLE SAVE PATH — the recipe is offered only
	// when it would save.
	p := FingerprintPolicy{Primary: legacy.MatchType, Enabled: enabled} // Enabled nil = omitted
	if err := ValidateFingerprintPolicy(p); err != nil {
		return fpBlocked(err.Error())
	}
	if async := countAsyncEntries(p.Enabled); async > s.cfg.DetectorMaxTypes {
		return fpBlocked(fmt.Sprintf("the layer lists %d async-family entries, at most triage.detector_max_types=%d (the stored async types per failure beyond the builtins — raise the knob to go higher)",
			async, s.cfg.DetectorMaxTypes))
	}
	if err := s.CheckJSPolicy(ctx, PolicyVantage{Plane: PolicyPlaneProject, Org: scope.org, Project: project}, p); err != nil {
		return fpBlocked(fpReason(err))
	}
	return recipe
}

// fpRewriteEnabled answers the enabled list the minimal rewrite must
// spell, or nil when the recipe omits it (fpRewriteRecipe's law): the
// legacy layer never touched the windows, so an omitted list keeps every
// inheritance — the list is spelled ONLY when omitting it would change
// today's behaviour.
//
//   - a NON-EMPTY legacy plugin_types: today the project's own async names
//     REPLACE the outer planes' — a spelled enabled is the detection
//     spelling of that, and it replaces both halves (the one-list law), so
//     the resolved windows are pinned with them;
//   - a dropped case_scoped that feeds the coherence extension (the
//     derivation with match_type "" or auto seeds the case windows under
//     the knob, the raise-chain ones without it): the windows whose facts
//     store today and would not after the drop are pinned. Decided by the
//     resolver's own activeSyncTypes on the two configs — today's, and
//     the inherited one with the recipe's primary applied — never by a
//     second guess at the law.
//
// Spelled, the list is the RESOLVED windows (the windows half the project
// answers with today), the primary's own windows (the same-layer coherence
// law the save path enforces) and the windows the drop would lose, in the
// canonical order, then TODAY'S RESOLVED async names (cfg.PluginTypes —
// the facts that store; never the legacy list alone: an EMPTY legacy
// plugin_types parses as unset, so today's async names are then the outer
// planes').
func (s *Service) fpRewriteEnabled(legacy FingerprintPolicy, eff, inh FingerprintConfig) []string {
	// the recipe with enabled OMITTED over the inherited config: the
	// primary mapped (the role law applied as the resolver applies it),
	// the formula knobs dropped
	sim := inh
	if legacy.MatchType != "" && s.detectors.TypeRole(legacy.MatchType) != RoleSuggest {
		sim.MatchType = legacy.MatchType
	}
	var lost []string
	today, after := s.fpFactWindows(eff), s.fpFactWindows(sim)
	stored := map[string]bool{}
	for _, w := range after {
		stored[w] = true
	}
	for _, w := range today {
		if !stored[w] {
			lost = append(lost, w)
		}
	}
	if len(legacy.PluginTypes) == 0 && len(lost) == 0 {
		return nil // nothing needs pinning: the project keeps inheriting its active types
	}
	windows, _ := fpSplitEnabled(eff)
	windows = append(append([]string{}, windows...), selectorWindows(legacy.MatchType)...)
	windows = append(windows, lost...)
	inSet := map[string]bool{}
	enabled := fpCanonicalList(windows, nil)
	for _, t := range enabled {
		inSet[t] = true
	}
	for _, t := range eff.PluginTypes {
		if !inSet[t] {
			enabled = append(enabled, t)
			inSet[t] = true
		}
	}
	return enabled
}

// fpFactWindows answers the builtin windows whose facts seed under cfg —
// the resolver's own activeSyncTypes minus the suggest backbone.
func (s *Service) fpFactWindows(cfg FingerprintConfig) []string {
	var out []string
	for _, t := range s.activeSyncTypes(cfg) {
		if isBuiltinWindow(t) {
			out = append(out, t)
		}
	}
	return out
}

// fpCanonicalList renders one enabled list the way the recipe writes it
// and the pin states it: the windows in the canonical order (the
// enabled[] vocabulary's own; a window outside the canonical five keeps
// its stored order), then the async names in their stored order.
func fpCanonicalList(windows, async []string) []string {
	pending := map[string]bool{}
	for _, w := range windows {
		pending[w] = true
	}
	out := make([]string, 0, len(pending)+len(async))
	for _, w := range fpWindowOrder {
		if pending[w] {
			out = append(out, w)
			delete(pending, w)
		}
	}
	for _, w := range windows {
		if pending[w] {
			out = append(out, w)
			delete(pending, w)
		}
	}
	return append(out, async...)
}

// fpReason renders a refusal the way the save path states it to the
// client: an APIError's own message (never its "code: " prefix), any
// other error's text.
func fpReason(err error) string {
	var apiErr *ingest.APIError
	if errors.As(err, &apiErr) {
		return apiErr.Message
	}
	return err.Error()
}

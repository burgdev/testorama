package triage

// jsdetector.go — THE JS DETECTOR REGISTRY ADAPTER + THE PROJECT-AWARE
// RESOLVER + THE GENERATION TAG (openspec add-js-detector-runtime,
// Zone B). Three things the whole slice hangs on:
//
//   - THE ONE ADAPTER (jsRuntimeAdapter): every js:<g|s|p>.<slug> type
//     is hosted through ONE js-runtime adapter on the Detector registry,
//     owning the family through the PREFIX-OWNER SLOT (detector.go): no
//     exact owner exists for a script type, so the four registry readers
//     (DetectorOfType, IsSyncType, TypeRole, DeclaredConfidence) fall
//     through to it — primary role, high confidence, async placement —
//     with no project in hand. The adapter is METADATA-ONLY by
//     construction: it registers no Detect path and touches no engine.
//     Detector code runs through the CPU pool (jsrun.go) under the
//     identity the resolver answers, never through this type's Detect.
//
//   - THE PROJECT-AWARE RESOLVER (resolveJSTx): the result's project maps
//     to (org, space, project) and the name's tier picks the lookup plane
//     — js:g. the org, js:s. the project's CURRENT space, js:p. the
//     project itself — and (org, tier, owner, slug) answers the LIVE
//     detectors row plus its ACTIVE generation. RESOLUTION FOLLOWS THE
//     RESULT'S CHAIN ONLY: never the requesting actor's org, never a
//     global namespace. The ROW's id — never the adapter's — is the
//     detector_id threaded through the classifier's ownership arm, the
//     gen-aware fact read, parkResultTx, the facts store and the breaker
//     key (org, row id): one org's bad detector never trips another org's
//     circuit, and a same-slug detector in a second org hashes, parks and
//     breaks under its own row.
//
//   - THE GENERATION TAG (jsFactGen): every JS fact speaks the exact
//     composite fp_gen `c<codeGen>.e<engineVer>.g<marker>` — codeGen the
//     ACTIVE generation row's code hash, engineVer the engine's version,
//     marker the per-(project, row) x-identity generation marker. Existing
//     non-JS facts keep the plain integer marker (the legacy namespace);
//     the two are distinguishable by the leading `c` and the dotted shape.
//
// THE ENGINEVER RULING (recorded): engineVer is the goja module's pin as
// internal/script renders it (script.EngineVersion — the goja revision,
// the regexp2 pin and the runtime pipeline revision). The vendored .wasm's
// checksum is NOT the engine: wazero missed the spike's floor and the goja
// child is the engine that ships (design.md, THE SPIKE RECORD). An engine
// bump is a deliberate regrouping either way — the tag moves, every JS
// fact re-keys, nothing old matches.

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/burgdev/testorama/internal/script"
)

// The js family's vocabulary.
const (
	// JSTypePrefix opens every script-detector type name.
	JSTypePrefix = "js:"
	// JSAdapterID is the ONE js-runtime adapter's registry id. It names
	// the adapter alone — it must never appear as a stored detector_id or
	// a breaker key (the ROW's id is the identity everywhere).
	JSAdapterID = "js-runtime"
	// JSRowIDPrefix opens every detectors row's id (det_ + ULID,
	// migration 00059). A stored identity whose producer carries it is a
	// JS row and speaks the composite generation tag.
	JSRowIDPrefix = "det_"
	// JSEngineVersion is the generation tag's engineVer.
	JSEngineVersion = script.EngineVersion
)

// The tiers — the js_detectors.tier vocabulary AND the type-name tier
// letter (js:g. | js:s. | js:p.). The lookup plane each names: the org
// itself, the project's CURRENT space, the project itself.
const (
	JSTierOrg     = "org"     // js:g.<slug>
	JSTierSpace   = "space"   // js:s.<slug>
	JSTierProject = "project" // js:p.<slug>
)

// jsTierLetter maps a tier to its type-name letter.
func jsTierLetter(tier string) string {
	switch tier {
	case JSTierOrg:
		return "g"
	case JSTierSpace:
		return "s"
	case JSTierProject:
		return "p"
	}
	return ""
}

// jsTypeName is one parsed script type name.
type jsTypeName struct {
	tier string // org | space | project
	slug string
}

// parseJSType parses one WELL-FORMED js: type name (the vocabulary law's
// shape, jsTypeShapeRe); a malformed name is no type at all.
func parseJSType(t string) (jsTypeName, bool) {
	if !jsTypeShapeRe.MatchString(t) {
		return jsTypeName{}, false
	}
	// "js:" + the tier letter + "." + the slug
	return jsTypeName{tier: jsTierOfLetter(t[3]), slug: t[5:]}, true
}

// jsTierOfLetter maps a type-name tier letter to its tier ("" unknown).
func jsTierOfLetter(c byte) string {
	switch c {
	case 'g':
		return JSTierOrg
	case 's':
		return JSTierSpace
	case 'p':
		return JSTierProject
	}
	return ""
}

// JSTypeName renders a tier's type name for one slug.
func JSTypeName(tier, slug string) string {
	if jsTierLetter(tier) == "" {
		return ""
	}
	return JSTypePrefix + jsTierLetter(tier) + "." + slug
}

// --- the one adapter -----------------------------------------------------------

// errJSFamilyMetadataOnly is what the family adapter's Detect answers:
// the adapter is metadata; the CPU pool runs detectors (jsrun.go).
var errJSFamilyMetadataOnly = errors.New("the js-runtime adapter owns the js: family as metadata only — detector code runs through the CPU pool under the resolver's identity, never through Detect")

// jsRuntimeAdapter is the ONE registry adapter hosting every js: type.
// It is METADATA-ONLY whether the kill switch is on or off: the switch
// decides whether the service builds the CPU pool and whether the
// consumer runs jobs (jsrun.go) — never what this type registers. With
// the switch off this is "the metadata-only adapter" the spec names: js:*
// entries with live rows classify kill_switch_off through it, and no
// engine ever instantiates behind it.
type jsRuntimeAdapter struct{}

func (jsRuntimeAdapter) ID() string                   { return JSAdapterID }
func (jsRuntimeAdapter) Placement() DetectorPlacement { return PlacementAsync }

// Types is empty BY DESIGN: the family is open-ended (every well-formed
// js:<g|s|p>.<slug>). FamilyPrefix/FamilyType answer for it.
func (jsRuntimeAdapter) Types() []DetectorType { return nil }

func (jsRuntimeAdapter) Needs() []DetectorNeed {
	return []DetectorNeed{NeedStatus, NeedMessage, NeedTrace, NeedStableKey}
}

// ConfigSchema is nil: a script detector's configurable surface is its
// ROW's config_schema (the authoring surface's), and the detectors{}
// policy map cannot key one — the detector-id grammar refuses the ':' and
// '.' of a type name and the '_' of a row id. No config VALUE reaches
// key(result) in this slice (the engine passes the result alone).
func (jsRuntimeAdapter) ConfigSchema() json.RawMessage { return nil }

// Detect never runs: the adapter registers no execution path.
func (jsRuntimeAdapter) Detect(context.Context, []FingerprintRequest, json.RawMessage) ([]ResultTypedFingerprints, error) {
	return nil, errJSFamilyMetadataOnly
}

func (jsRuntimeAdapter) FamilyPrefix() string { return JSTypePrefix }

// FamilyType declares every well-formed family name a PRIMARY role at
// HIGH confidence: a script detector is an attach tier (the suggest-role
// is deferred — a js: entry in a suggest list is refused/skipped by the
// role law like any other primary). Strictness is a display label only
// (no refinement edges: a script's keying is its own).
func (jsRuntimeAdapter) FamilyType(name string) (DetectorType, bool) {
	if !jsTypeShapeRe.MatchString(name) {
		return DetectorType{}, false
	}
	return DetectorType{Name: name, Role: RolePrimary, Confidence: ConfidenceHigh, Strictness: StrictnessMessage}, true
}

// isFamilyAdapter answers whether d is a registry family adapter (the
// prefix-owner slot) rather than an exact owner.
func isFamilyAdapter(d Detector) bool {
	_, ok := d.(FamilyDetector)
	return ok
}

// --- the project-aware resolver ------------------------------------------------

// jsResolveStatus is the resolver's answer class.
type jsResolveStatus uint8

const (
	// jsStatusUnregistered: no LIVE detectors row on the result's chain at the
	// name's tier (never registered, soft-deleted, or another org's).
	jsStatusUnregistered jsResolveStatus = iota + 1
	// jsStatusNoActive: a live row whose generations are all draft or retired —
	// nothing is runnable, so no producer owns the name.
	jsStatusNoActive
	// jsStatusResolved: a live row with an ACTIVE generation.
	jsStatusResolved
)

// jsRow is one live detectors row.
type jsRow struct {
	id, org, tier, owner, slug string
}

// jsResolved is the resolver's full answer: the live row plus its ACTIVE
// generation (the only generation codeGen is ever learned from — never a
// draft).
type jsResolved struct {
	row      jsRow
	genID    string // the active generation row's id
	code     string // its code — what the CPU pool runs
	codeHash string // its code hash — the tag's codeGen
}

// typeName renders the resolved row's type name.
func (r jsResolved) typeName() string { return JSTypeName(r.row.tier, r.row.slug) }

// marker is the per-(project, row) x-identity generation marker the
// composite tag carries (0 until a bump exists).
func (r jsResolved) marker(s *Service, ctx context.Context, q fpQuerier, rebind func(string) string, project string) int64 {
	return s.readGenMarkerTx(ctx, q, rebind, project, r.row.id).Generation
}

// resolveJSTx resolves one js: type name for one result's chain: the
// tier picks the lookup plane (js:g. the org, js:s. the project's CURRENT
// space, js:p. the project) and (org, tier, owner, slug) answers the live
// row, then its active generation. Reads run through the CALLER's querier
// so the answer shares the match transaction's snapshot. An empty owner
// (an org-less or ungrouped chain has no plane at that tier) is
// unregistered by construction. A read failure propagates.
func (s *Service) resolveJSTx(ctx context.Context, q fpQuerier, rebind func(string) string, scope projectScope, project string, name jsTypeName) (jsResolved, jsResolveStatus, error) {
	owner := ""
	switch name.tier {
	case JSTierOrg:
		owner = scope.org
	case JSTierSpace:
		owner = scope.space
	case JSTierProject:
		owner = project
	default:
		return jsResolved{}, jsStatusUnregistered, nil
	}
	if owner == "" || scope.org == "" {
		return jsResolved{}, jsStatusUnregistered, nil
	}
	var row jsRow
	err := q.QueryRowContext(ctx, rebind(
		`SELECT id, org_id, tier, owner_id, slug FROM js_detectors
		 WHERE org_id = ? AND tier = ? AND owner_id = ? AND slug = ? AND deleted_at IS NULL`),
		scope.org, name.tier, owner, name.slug).Scan(&row.id, &row.org, &row.tier, &row.owner, &row.slug)
	if errors.Is(err, sql.ErrNoRows) {
		return jsResolved{}, jsStatusUnregistered, nil
	}
	if err != nil {
		return jsResolved{}, jsStatusUnregistered, err
	}
	var r jsResolved
	err = q.QueryRowContext(ctx, rebind(
		`SELECT id, code, code_hash FROM js_detector_generations
		 WHERE org_id = ? AND detector_id = ? AND state = 'active'`),
		row.org, row.id).Scan(&r.genID, &r.code, &r.codeHash)
	if errors.Is(err, sql.ErrNoRows) {
		return jsResolved{row: row}, jsStatusNoActive, nil
	}
	if err != nil {
		return jsResolved{row: row}, jsStatusNoActive, err
	}
	r.row = row
	return r, jsStatusResolved, nil
}

// scopeOf resolves one project's (org, space) through q — the chain the
// resolver follows (a read failure answers the zero scope: nothing
// resolves without an org, which classifies unregistered).
func scopeOf(ctx context.Context, q fpQuerier, rebind func(string) string, project string) projectScope {
	scope, err := projectScopeTx(ctx, q, rebind, project)
	if err != nil {
		return projectScope{}
	}
	return scope
}

// --- the generation tag --------------------------------------------------------

// jsFactGen renders THE COMPOSITE GENERATION TAG of every JS fact:
//
//	c<codeGen>.e<engineVer>.g<marker>
//
// codeGen is the ACTIVE generation's code hash (an activation re-keys
// with zero knob changes), engineVer the engine's version (an engine bump
// is a deliberate regrouping), marker the per-(project, row) x-identity
// generation marker (0 until a bump exists). The host-side domain tag
// embeds it whole (host_hash.go), so the same key bytes under another
// generation hash differently by construction.
func jsFactGen(codeHash string, marker int64) string {
	return "c" + codeHash + ".e" + JSEngineVersion + ".g" + strconv.FormatInt(marker, 10)
}

// jsFactGenParts is a parsed composite tag.
type jsFactGenParts struct {
	CodeHash      string
	EngineVersion string
	Marker        int64
}

// parseJSFactGen parses the composite tag. engineVer may itself carry
// dots (the goja/regexp2 pins) but never a trailing `.g<digits>` — the
// marker is cut from the RIGHT, the engine version between the first
// `.e` and that cut.
func parseJSFactGen(gen string) (jsFactGenParts, bool) {
	if len(gen) < 8 || gen[0] != 'c' {
		return jsFactGenParts{}, false
	}
	i := strings.Index(gen, ".e")
	j := strings.LastIndex(gen, ".g")
	if i < 2 || j < i+3 || j+2 >= len(gen) {
		return jsFactGenParts{}, false
	}
	marker, err := strconv.ParseInt(gen[j+2:], 10, 64)
	if err != nil || marker < 0 {
		return jsFactGenParts{}, false
	}
	return jsFactGenParts{CodeHash: gen[1:i], EngineVersion: gen[i+2 : j], Marker: marker}, true
}

// isJSFactGen answers whether a stored fp_gen speaks the composite JS
// shape (the leading `c` + the dotted grammar) — the legacy plain-integer
// marker answers false and READS AS GEN 0 wherever a marker is compared.
func isJSFactGen(gen string) bool {
	_, ok := parseJSFactGen(gen)
	return ok
}

// asyncIdentity is one async type's FULL stored identity for one
// project's chain: the producer id and the generation its facts speak.
// Every read and write of an async fact resolves this once — the same
// (type, producer, gen) triple is the primary key of result_fingerprints
// and the domain tag's input, so a read never sees another identity's row.
type asyncIdentity struct {
	producer string
	gen      string
}

// asyncIdentityFor resolves one async type's identity for one project:
// (1) an EXACT registered async owner — never the family adapter —
// carries its marker generation (the registered async detectors' law,
// unchanged); (2) an attached plugin hook likewise; (3) THE JS FAMILY:
// the table is the authority — the result's chain resolves the live row
// and its active generation, and the identity is (row id, composite tag).
// not owned answers false (the unregistered classification's store-side
// twin). A resolver read error logs rate-limited and answers false: a
// transient read failure must never fail a match — it degrades to the
// builtin rule, never to a 500.
func (s *Service) asyncIdentityFor(ctx context.Context, q fpQuerier, rebind func(string) string, project, fpType string) (asyncIdentity, bool) {
	if d, ok := s.detectors.exactOwner(fpType); ok && d.Placement() == PlacementAsync && !isFamilyAdapter(d) {
		return asyncIdentity{producer: d.ID(), gen: s.markerGen(ctx, q, rebind, project, d.ID())}, true
	}
	if name, ok := parseJSType(fpType); ok {
		// the table is the authority for the js family — an attached hook
		// never owns a script type (the vocabulary law reserves js:)
		scope := scopeOf(ctx, q, rebind, project)
		r, st, err := s.resolveJSTx(ctx, q, rebind, scope, project, name)
		if err != nil {
			s.fpPlaneWarn("js:"+fpType, "JS detector resolution failed — the type reads unregistered this result (matching falls back, never fails)",
				"project", project, "err", err.Error())
			return asyncIdentity{}, false
		}
		if st != jsStatusResolved {
			return asyncIdentity{}, false
		}
		return asyncIdentity{producer: r.row.id, gen: jsFactGen(r.codeHash, r.marker(s, ctx, q, rebind, project))}, true
	}
	if id, ok := s.asyncHookOwner(fpType); ok && id != "" {
		gen := s.markerGen(ctx, q, rebind, project, id)
		// THE ONE NAMED EXCEPTION (add-detector-plugin-protocol, design
		// section 10): a PLUGIN type's generation is its describe's
		// p<generation>.g<marker>, resolved by the bridge (plugindetector.go)
		// — the marker alone never finds a plugin fact. Every other
		// hook-owned type keeps the marker; the JS branch above is untouched.
		if s.pluginBridgeOwnerOf(fpType) != nil {
			if pid, ok := s.pluginIdentityFor(ctx, q, rebind, project, fpType); ok {
				gen = pid.gen
			}
		}
		return asyncIdentity{producer: id, gen: gen}, true
	}
	return asyncIdentity{}, false
}

// asyncProducerFor answers the producer id owning one async type FOR ONE
// result's chain: an exact registered async owner (never the family
// adapter), else — for a js: name — the detectors table (the live row's
// id, only with an active generation: a draft-only or retired detector
// has no runnable producer), else the attached hook. ("", false) is the
// unregistered classification.
func (s *Service) asyncProducerFor(ctx context.Context, q fpQuerier, rebind func(string) string, scope projectScope, project, fpType string) (string, bool) {
	if d, ok := s.detectors.exactOwner(fpType); ok && d.Placement() == PlacementAsync && !isFamilyAdapter(d) {
		return d.ID(), true
	}
	if name, ok := parseJSType(fpType); ok {
		r, st, err := s.resolveJSTx(ctx, q, rebind, scope, project, name)
		if err != nil || st != jsStatusResolved {
			return "", false
		}
		return r.row.id, true
	}
	if id, ok := s.asyncHookOwner(fpType); ok && id != "" {
		return id, true
	}
	return "", false
}

// markerGen answers one non-JS producer's marker generation as the
// stored fp_gen: the plain integer (the legacy namespace), "" until a
// bump exists (gen-0 / builtin — byte-identical to the historical shape).
func (s *Service) markerGen(ctx context.Context, q fpQuerier, rebind func(string) string, project, detectorID string) string {
	m := s.readGenMarkerTx(ctx, q, rebind, project, detectorID).Generation
	if m <= 0 {
		return ""
	}
	return strconv.FormatInt(m, 10)
}

// --- the input contract --------------------------------------------------------

// jsResultInput is the ONE string key(result) receives: the failure's raw
// text fields, as JSON (strings in, a key string out — the purity API).
type jsResultInput struct {
	Status    string `json:"status"`
	Message   string `json:"message,omitempty"`
	Trace     string `json:"trace,omitempty"`
	StableKey string `json:"stable_key,omitempty"`
	// Truncated is set when the adapter trimmed the texts to fit the
	// engine's input cap (see JSResultInput) — never silent.
	Truncated bool `json:"truncated,omitempty"`
}

// JSResultInput renders the one string a detector's key(result) receives
// for one failing result: status, message, trace and stable_key as
// compact JSON (no HTML escaping — a trace full of `&lt;` must not inflate
// toward the cap). THE INPUT WINDOW, a ruling (the spec was silent on
// oversize results): the engine refuses an input past its 16KB cap with a
// per-result script error — a fact that never lands — which would silently
// blind every detector to verbose failures (a 200-frame Java stack is
// common). The adapter instead TRIMS TO FIT: the trace's TRAILING frames
// go first (the failing frame is at the top), then the message's tail,
// each by halving, until the JSON fits — a pure function of the stored
// row (deterministic by construction), and the script is TOLD
// (truncated:true). Status and stable_key are never trimmed; a result
// whose bare envelope exceeds the cap is handed to the engine's own
// refusal.
func JSResultInput(r FingerprintRequest) string {
	cap := script.Limits{}.WithDefaults().MaxInputBytes
	in := jsResultInput{Status: r.Status, Message: r.Message, Trace: r.Trace, StableKey: r.StableKey}
	if b, ok := in.marshal(); ok && len(b) <= cap {
		return string(b)
	}
	in.Truncated = true
	for in.Trace != "" {
		in.Trace = cutRunes(in.Trace, len(in.Trace)/2)
		if b, ok := in.marshal(); ok && len(b) <= cap {
			return string(b)
		}
	}
	for in.Message != "" {
		in.Message = cutRunes(in.Message, len(in.Message)/2)
		if b, ok := in.marshal(); ok && len(b) <= cap {
			return string(b)
		}
	}
	b, _ := in.marshal()
	return string(b)
}

// marshal renders the input as compact JSON without HTML escaping.
func (in jsResultInput) marshal() ([]byte, bool) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(in); err != nil {
		return nil, false
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), true
}

// cutRunes answers s's first n bytes, backed off to a rune boundary.
func cutRunes(s string, n int) string {
	if n >= len(s) {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	if n <= 0 {
		return ""
	}
	return s[:n]
}

// --- the runner seam (the CPU pool) -------------------------------------------

// jsRunner is the seam the consumer's and the seed job's JS batches run
// through — the CPU pool in production (an in-process fake in tests).
// One job is one detector over one (project, generation) group.
type jsRunner interface {
	Run(ctx context.Context, job script.Job) (*script.Batch, error)
}

// errJSRuntimeUnavailable is the outcome of a job submitted while the
// runtime is enabled but its pool could not be built (it failed closed).
var errJSRuntimeUnavailable = errors.New("the JS detector runtime is enabled but its CPU pool is not running")

// jsRunnerGet answers the service's runner, building the CPU pool on
// first use behind the kill switch (the engine NEVER instantiates while
// off — this is not reachable then). Lazy by design: a CLI command or a
// hand-built service that enables the switch but never runs a detector
// pays nothing. A construction failure is memoized and logged once.
func (s *Service) jsRunnerGet() jsRunner {
	s.jsMu.Lock()
	defer s.jsMu.Unlock()
	if s.jsPool != nil {
		return s.jsPool
	}
	if s.jsPoolErr != nil {
		return nil
	}
	p, err := script.NewPool(script.Options{Workers: s.cfg.DetectorCPUSlots})
	if err != nil {
		s.jsPoolErr = err
		s.log.Error("JS detector runtime: the CPU pool could not be built — js detectors classify producer_down until the breaker opens",
			"knob", "triage.detector_cpu_slots", "slots", s.cfg.DetectorCPUSlots, "err", err.Error())
		return nil
	}
	s.jsPool = p
	s.log.Info("JS detector runtime: the CPU pool is up", "workers", p.Workers(), "engine", JSEngineVersion)
	return p
}

// closeJS ends the CPU pool, if one was ever built (Service.Close).
func (s *Service) closeJS() {
	s.jsMu.Lock()
	p := s.jsPool
	s.jsPool, s.jsPoolErr = nil, errJSClosed
	s.jsMu.Unlock()
	if p != nil {
		if c, ok := p.(interface{ Close() error }); ok {
			if err := c.Close(); err != nil {
				s.log.Warn("JS detector runtime: the CPU pool did not close cleanly", "err", err.Error())
			}
		}
	}
}

// errJSClosed memoizes a closed pool: no job restarts it.
var errJSClosed = errors.New("the JS detector runtime is closed")

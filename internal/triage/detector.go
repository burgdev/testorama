package triage

// detector.go — the Detector interface + the registry (openspec
// add-detector-interface, slice 1 of the detector platform — the
// umbrella's reviewed design in openspec/changes/add-detector-platform/
// carries the full model). ONE underlying system: every identity
// producer — Go builtin, out-of-process plugin, sandboxed script — is
// an adapter onto this interface; the engine sees only the interface.
//
// THE INTERFACE: ID (who), Placement (sync: the Go builtins running in
// the ingest transaction + the consumer; async: everything else, the
// consumer's batched pre-pass ONLY), Types (the named identity
// families the detector registers, each with its role — attach-eligible
// primary or suggest-only — its declared confidence and its strictness
// rank for the over-merge warning), Needs (the raw text fields the
// formulas read), ConfigSchema (the per-detector settings surface; nil
// until the detection policy lands) and Detect (batched, pure, never
// touching the database).
//
// THE TYPE VOCABULARY LAW (the spec review's fix 1): type names are
// bare builtins (top | bottom | case_top | case_bottom | message) |
// plugin:<slug> | js:g.<slug> | js:s.<slug> | js:p.<slug> (slugs
// [a-z0-9][a-z0-9-]{0,63}, no dots). PLACEMENT is answered by the
// registry (IsAsyncType), NEVER by the prefix: the engine branches on
// Placement only, and non-Go producers are forced async by the host —
// a plugin or script type never computes inside the ingest transaction,
// whatever it is named.
//
// THE DOMAIN-TAG LAW (fix 4): builtin gen-0's domain tag IS the legacy
// tag — the fingerprint detector's four hashes keep their exact v1/v2
// byte streams, the message detector's keeps its m1 tag; the host may
// later hash domainTag(TYPE, generation)+Key, but gen-0 must stay
// byte-identical (the equivalence oracle proves it).

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"
	"sync"
)

// DetectorPlacement answers WHERE a detector's types may compute: the
// sync placements (the Go builtins — the ingest transaction's fact
// seeding and the consumer's matching) or the async placement (the
// consumer's batched pre-pass ONLY — the ingest transaction never
// waits on a non-Go producer; the millions bar).
type DetectorPlacement string

const (
	PlacementSync  DetectorPlacement = "sync"
	PlacementAsync DetectorPlacement = "async"
)

// DetectorRole answers what a match under the type may DO. Primary
// types are attach-eligible (the full-confidence tiers); suggest types
// only ever propose (the message tier: medium confidence, a one-click
// merge question for a human, never an auto-attach).
type DetectorRole string

const (
	RolePrimary DetectorRole = "primary"
	RoleSuggest DetectorRole = "suggest"
)

// Declared type confidence (the policy surfaces render it; the engine
// maps ConfidenceHigh onto the rows' full-confidence "" spelling —
// the stored column's shape predates the interface and stays).
// ConfidenceMedium (matcher.go, the message tier's stored marker) is
// the shared word for the suggest role's declared confidence.
const ConfidenceHigh = "high"

// Strictness names the over-merge risk rank of a type's identity — a
// DISPLAY LABEL ONLY (add-assertion-strict's correction): the ordering
// vocabulary (message, the message lines alone; window, status +
// message + one trace window; case+window, the case stable key joins;
// assertion, literal-kept lines + the raw first frame) is a RENDERING
// HINT for surfaces, never correctness. CORRECTNESS IS THE EDGE SET:
// DetectorType.Refines carries the refinement edges
// (case_top→top, case_bottom→bottom, assertion_strict→top), and any
// over-merge warning logic branches on those edges — assertion_strict
// and case_top are INCOMPARABLE (neither's edge set reaches the other)
// and neither is "stricter" than the other in any warning surface.
const (
	StrictnessMessage   = "message"
	StrictnessWindow    = "window"
	StrictnessCase      = "case+window"
	StrictnessAssertion = "assertion"
)

// DetectorType is one named identity family a detector registers: the
// stored/selected type name (the vocabulary law's spellings), its
// role, its declared confidence, its strictness label, its refinement
// edges, and its enable-time warning.
type DetectorType struct {
	Name       string       `json:"name"`
	Role       DetectorRole `json:"role"`
	Confidence string       `json:"confidence"`
	Strictness string       `json:"strictness"`
	// Refines (add-assertion-strict) carries the REFINEMENT EDGES: the
	// stored builtin types whose groups this type's groups are subsets
	// of by construction (case_top refines top; case_bottom refines
	// bottom; assertion_strict refines top; top/bottom/message carry
	// none). STRICTNESS IS A REFINEMENT RELATION, never a linear rank:
	// over-merge warning logic branches on these edges, and
	// assertion_strict and case_top are incomparable — neither's edge
	// set reaches the other.
	Refines []string `json:"refines,omitempty"`
	// Warning (add-assertion-strict) carries the type's PINNED
	// enable-time warning — every future surface (validation help, the
	// policy picker, previews) renders these same words; empty = no
	// warning. The first policy editor that renders Refines edges MUST
	// render this string for the fifth type (the boundary recorded in
	// the spec, not dropped).
	Warning string `json:"warning,omitempty"`
}

// DetectorNeed names one raw text field a detector's formulas read
// (the wire surface — the batch requests carry exactly these).
type DetectorNeed string

const (
	NeedStatus    DetectorNeed = "status"
	NeedMessage   DetectorNeed = "message"
	NeedTrace     DetectorNeed = "trace"
	NeedStableKey DetectorNeed = "stable_key"
)

// The builtin detector ids (the registry keys; the settings list and
// the policy name detectors by these). assertion-strict is the fifth
// window's OWN detector (the kebab id — the detectorIDRe shape; NEVER
// the underscore spelling: ids and type names are different
// vocabularies).
const (
	DetectorIDFingerprint     = "fingerprint"
	DetectorIDMessage         = "message"
	DetectorIDAssertionStrict = "assertion-strict"
)

// AssertionStrictWarning is the pinned enable-time warning for
// assertion_strict — the words every surface reads once, from the
// registry metadata (the 400/help texts, the OpenAPI description, and
// the future policy picker's banner): line numbers and literal values
// split groups.
const AssertionStrictWarning = "Line numbers and literal values split groups: identical messages at different lines or with different values are different defects under assertion_strict."

// FPTypeMessage is the message detector's single registered type: the
// message-tier identity (status + the first M normalized message
// lines, the historical m1 tag). A bare builtin name per the
// vocabulary law — never a match_type selector (suggest-only types
// cannot be primaries; a selector spelling it falls back to the
// builtin rule, and slice 2's policy validation rejects it outright).
const FPTypeMessage = "message"

// Detector is the one underlying system's contract (the umbrella's
// law: plugins and scripts are both adapters onto it; the engine never
// learns about a producer kind). Implementations must be safe for
// concurrent calls; Detect is pure (no database, no clock —
// DETERMINISM IS A CORRECTNESS LAW: a nondeterministic key splits a
// defect every run).
type Detector interface {
	// ID names the detector (the registry key).
	ID() string
	// Placement answers where the detector's types may compute.
	Placement() DetectorPlacement
	// Types registers the identity families (unique names across the
	// whole registry — the vocabulary law's spellings).
	Types() []DetectorType
	// Needs names the raw fields the formulas read (the request shape).
	Needs() []DetectorNeed
	// ConfigSchema is the detector's per-project settings schema (JSON
	// Schema; nil = no configurable surface). The values arrive INLINE
	// per batch (stateless) once the detection policy lands (slice 2).
	ConfigSchema() json.RawMessage
	// Detect computes one batch's typed facts. A result with no fact
	// under a type simply carries no row for it (an empty hash must
	// never enter the registry).
	Detect(ctx context.Context, batch []FingerprintRequest, config json.RawMessage) ([]ResultTypedFingerprints, error)
}

// FamilyDetector is a detector that owns an OPEN-ENDED family of type
// names (add-js-detector-runtime, THE PREFIX-OWNER SLOT): no fixed
// Types() can enumerate js:<g|s|p>.<slug>, so the adapter declares a
// prefix instead. When NO exact owner holds a name under that prefix,
// the registry's four readers (DetectorOfType, IsSyncType, TypeRole,
// DeclaredConfidence) fall through to the family's answers — the
// placement authority stays the registry, never a prefix check in the
// engine: the family is the one that names its prefix, and it answers
// only for names its FamilyType accepts (a malformed name has no owner).
// An exact owner always wins (one owner per identity family).
type FamilyDetector interface {
	Detector
	// FamilyPrefix is the type-name prefix this adapter answers for
	// when no exact owner holds the name ("js:" for the script family).
	FamilyPrefix() string
	// FamilyType answers the declared type metadata for ONE well-formed
	// family name (ok=false for a name the family does not recognise).
	FamilyType(name string) (DetectorType, bool)
}

// --- the two builtin reference implementations ------------------------------
//
// Both are PlacementSync (Go, in-process: the ingest transaction seeds
// their facts with the result insert; the consumer matches on them).
// Their formulas are the historical functions, byte-identical — the
// migration changes WHO answers, never WHAT the hashes are (the
// equivalence oracle on the synthetic generator corpus is the gate).

// FingerprintDetector is the historical fingerprint formula as the
// reference Detector: the four typed windows of the signature
// (anchor × scope), TypedFingerprints verbatim.
type FingerprintDetector struct {
	// cfg is the BOOT config the fact seeding computes under (the
	// formula knobs M/N/exclude are boot-global by law — facts freeze
	// at first write; per-project planes select among stored types,
	// they never re-form them).
	cfg FingerprintConfig
}

// NewFingerprintDetector builds the fingerprint detector over the boot
// config.
func NewFingerprintDetector(cfg FingerprintConfig) *FingerprintDetector {
	return &FingerprintDetector{cfg: cfg}
}

func (d *FingerprintDetector) ID() string                   { return DetectorIDFingerprint }
func (d *FingerprintDetector) Placement() DetectorPlacement { return PlacementSync }

func (d *FingerprintDetector) Types() []DetectorType {
	return []DetectorType{
		{Name: FPTypeTop, Role: RolePrimary, Confidence: ConfidenceHigh, Strictness: StrictnessWindow},
		{Name: FPTypeBottom, Role: RolePrimary, Confidence: ConfidenceHigh, Strictness: StrictnessWindow},
		{Name: FPTypeCaseTop, Role: RolePrimary, Confidence: ConfidenceHigh, Strictness: StrictnessCase, Refines: []string{FPTypeTop}},
		{Name: FPTypeCaseBottom, Role: RolePrimary, Confidence: ConfidenceHigh, Strictness: StrictnessCase, Refines: []string{FPTypeBottom}},
	}
}

func (d *FingerprintDetector) Needs() []DetectorNeed {
	return []DetectorNeed{NeedStatus, NeedMessage, NeedTrace, NeedStableKey}
}

func (d *FingerprintDetector) ConfigSchema() json.RawMessage { return nil }

func (d *FingerprintDetector) Detect(_ context.Context, batch []FingerprintRequest, _ json.RawMessage) ([]ResultTypedFingerprints, error) {
	out := make([]ResultTypedFingerprints, 0, len(batch))
	for _, r := range batch {
		out = append(out, ResultTypedFingerprints{ResultID: r.ResultID,
			Facts: TypedFingerprints(d.cfg, r.StableKey, r.Status, r.Message, r.Trace)})
	}
	return out, nil
}

// MessageDetector is the message tier as the reference Detector: the
// normalized message identity (MessageKey verbatim — the m1 tag is
// gen-0's domain tag per the domain-tag law). SuggestOnly by law: the
// same failure message across cases is precisely the human merge the
// tier surfaces, never an auto-attach.
type MessageDetector struct {
	cfg FingerprintConfig // the boot config (MessageLines is boot-global)
}

// NewMessageDetector builds the message detector over the boot config.
func NewMessageDetector(cfg FingerprintConfig) *MessageDetector {
	return &MessageDetector{cfg: cfg}
}

func (d *MessageDetector) ID() string                   { return DetectorIDMessage }
func (d *MessageDetector) Placement() DetectorPlacement { return PlacementSync }

func (d *MessageDetector) Types() []DetectorType {
	return []DetectorType{{Name: FPTypeMessage, Role: RoleSuggest, Confidence: ConfidenceMedium, Strictness: StrictnessMessage}}
}

func (d *MessageDetector) Needs() []DetectorNeed { return []DetectorNeed{NeedStatus, NeedMessage} }

func (d *MessageDetector) ConfigSchema() json.RawMessage { return nil }

func (d *MessageDetector) Detect(_ context.Context, batch []FingerprintRequest, _ json.RawMessage) ([]ResultTypedFingerprints, error) {
	out := make([]ResultTypedFingerprints, 0, len(batch))
	for _, r := range batch {
		out = append(out, ResultTypedFingerprints{ResultID: r.ResultID,
			Facts: []TypedFingerprint{{Type: FPTypeMessage, Hash: MessageKey(d.cfg, r.Status, r.Message)}}})
	}
	return out, nil
}

// AssertionStrictDetector is the fifth window's OWN sync detector
// (add-assertion-strict): AssertionStrictKey per result — top's full
// input plus the extras, under the a1 tag. Registered third (after
// fingerprint and message — the settings list order) but COMPUTED ONLY
// WHERE ACTIVE: syncDetectorFacts skips a sync detector whose
// registered types are all outside the caller's ActiveSync filter, so
// stock projects (the default active set) never pay the fifth render.
// A trace-less failure contributes NO row (the Detector contract: a
// result with no fact under a type carries no row; an empty hash
// never enters the registry).
type AssertionStrictDetector struct {
	cfg FingerprintConfig // the boot config (M/N/exclude are boot-global — facts freeze at first write)
}

// NewAssertionStrictDetector builds the assertion-strict detector over
// the boot config.
func NewAssertionStrictDetector(cfg FingerprintConfig) *AssertionStrictDetector {
	return &AssertionStrictDetector{cfg: cfg}
}

func (d *AssertionStrictDetector) ID() string                   { return DetectorIDAssertionStrict }
func (d *AssertionStrictDetector) Placement() DetectorPlacement { return PlacementSync }

func (d *AssertionStrictDetector) Types() []DetectorType {
	return []DetectorType{{Name: FPTypeAssertionStrict, Role: RolePrimary, Confidence: ConfidenceHigh,
		Strictness: StrictnessAssertion, Refines: []string{FPTypeTop}, Warning: AssertionStrictWarning}}
}

func (d *AssertionStrictDetector) Needs() []DetectorNeed {
	return []DetectorNeed{NeedStatus, NeedMessage, NeedTrace} // NO stable_key — the strict key is unscoped
}

func (d *AssertionStrictDetector) ConfigSchema() json.RawMessage { return nil }

func (d *AssertionStrictDetector) Detect(_ context.Context, batch []FingerprintRequest, _ json.RawMessage) ([]ResultTypedFingerprints, error) {
	out := make([]ResultTypedFingerprints, 0, len(batch))
	for _, r := range batch {
		facts := []TypedFingerprint{}
		if k := AssertionStrictKey(d.cfg, r.Status, r.Message, r.Trace); k != "" {
			facts = append(facts, TypedFingerprint{Type: FPTypeAssertionStrict, Hash: k})
		}
		out = append(out, ResultTypedFingerprints{ResultID: r.ResultID, Facts: facts})
	}
	return out, nil
}

// --- the registry -------------------------------------------------------------

// DetectorRegistry answers every placement question (the vocabulary
// law's engine side): a type is SYNC iff a registered sync detector
// owns it; everything else — plugin: and js: names (host-forced
// async, registered or not) and unknown spellings (never trusted) —
// is async and never computes on the sync paths.
//
// THE PREFIX-OWNER SLOT (add-js-detector-runtime): a FamilyDetector
// registers no exact type names; it owns a PREFIX. The readers below
// resolve a name through ownerOf — the exact owner first, then the
// family whose prefix the name carries (and whose FamilyType accepts
// it) — so every js: name reads async / primary / high with no exact
// owner and no project in hand.
type DetectorRegistry struct {
	mu    sync.RWMutex
	order []Detector
	byID  map[string]Detector
	owner map[string]Detector
	// family maps each registered family's prefix to its adapter (one
	// family per prefix — Register refuses a second).
	family map[string]FamilyDetector
}

// NewDetectorRegistry builds the registry over the detectors, in
// registration order (the settings list's order). The shipped set is
// compile-time-fixed, so an id or type collision is a programmer
// error and panics loudly (the compileDefaults posture) — dynamic
// producers (the plugin protocol, scripts) register through Register
// and get the honest error.
func NewDetectorRegistry(detectors ...Detector) *DetectorRegistry {
	r := &DetectorRegistry{byID: map[string]Detector{}, owner: map[string]Detector{}, family: map[string]FamilyDetector{}}
	for _, d := range detectors {
		if err := r.Register(d); err != nil {
			// pi-lens-ignore: go-no-panic-in-lib
			panic("triage: detector registry: " + err.Error())
		}
	}
	return r
}

// Register adds one detector (dynamic producers: the plugin protocol
// adapter, the script runtime). An id or type-name collision with a
// registered detector is an error — one owner per identity family.
func (r *DetectorRegistry) Register(d Detector) error {
	if d == nil {
		return errString("nil detector")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, dup := r.byID[d.ID()]; dup {
		return errString("detector id " + d.ID() + " already registered")
	}
	for _, t := range d.Types() {
		if _, dup := r.owner[t.Name]; dup {
			return errString("type " + t.Name + " already registered (detector " + d.ID() + ")")
		}
	}
	// the prefix-owner slot: a family claims its prefix exactly once
	var fam FamilyDetector
	if f, ok := d.(FamilyDetector); ok {
		if prev, dup := r.family[f.FamilyPrefix()]; dup {
			return errString("type prefix " + f.FamilyPrefix() + "* already owned (detector " + prev.ID() + ")")
		}
		fam = f
	}
	r.order = append(r.order, d)
	r.byID[d.ID()] = d
	for _, t := range d.Types() {
		r.owner[t.Name] = d
	}
	if fam != nil {
		r.family[fam.FamilyPrefix()] = fam
	}
	return nil
}

// errString keeps Register's errors allocation-light and typed.
type registryError string

func (e registryError) Error() string { return string(e) }

func errString(s string) error { return registryError(s) }

// Detectors snapshots the registered detectors in registration order.
func (r *DetectorRegistry) Detectors() []Detector {
	if r == nil {
		return nil
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Detector, len(r.order))
	copy(out, r.order)
	return out
}

// Detector answers one detector by id.
func (r *DetectorRegistry) Detector(id string) (Detector, bool) {
	if r == nil {
		return nil, false
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	d, ok := r.byID[id]
	return d, ok
}

// exactOwner answers the detector whose Types() names fpType exactly
// ("", false when none — the family adapters never land here).
func (r *DetectorRegistry) exactOwner(fpType string) (Detector, bool) {
	if r == nil {
		return nil, false
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	d, ok := r.owner[fpType]
	return d, ok
}

// ownerOf answers the detector owning one type name: its EXACT owner
// when one exists, else the family adapter whose prefix the name
// carries and whose FamilyType accepts it (THE PREFIX-OWNER SLOT —
// a malformed family name has no owner and stays untrusted).
func (r *DetectorRegistry) ownerOf(fpType string) (Detector, bool) {
	if r == nil {
		return nil, false
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	if d, ok := r.owner[fpType]; ok {
		return d, true
	}
	for prefix, fam := range r.family {
		if strings.HasPrefix(fpType, prefix) {
			if _, ok := fam.FamilyType(fpType); ok {
				return fam, true
			}
		}
	}
	return nil, false
}

// declaredType answers one type's declared metadata: the exact
// owner's Types() entry, else the owning family's FamilyType answer.
func (r *DetectorRegistry) declaredType(fpType string) (DetectorType, bool) {
	d, ok := r.ownerOf(fpType)
	if !ok {
		return DetectorType{}, false
	}
	for _, t := range d.Types() {
		if t.Name == fpType {
			return t, true
		}
	}
	if fam, isFamily := d.(FamilyDetector); isFamily {
		return fam.FamilyType(fpType)
	}
	return DetectorType{}, false
}

// Family answers the family adapter owning one type-name prefix
// (nil when no family registered it).
func (r *DetectorRegistry) Family(prefix string) FamilyDetector {
	if r == nil {
		return nil
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.family[prefix]
}

// DetectorOfType answers the detector owning one type name — the
// exact owner, else the family adapter (the prefix-owner slot).
func (r *DetectorRegistry) DetectorOfType(fpType string) (Detector, bool) {
	return r.ownerOf(fpType)
}

// builtinSyncTypes is the compiled-in sync placement table: the
// shipped builtin detectors' types. It backs the nil-registry fallback
// (hand-built test services) and the pure helpers' default — the
// builtins are part of the binary, so their placement is knowable
// without an instance.
var builtinSyncTypes = map[string]bool{
	FPTypeTop: true, FPTypeBottom: true, FPTypeCaseTop: true, FPTypeCaseBottom: true,
	FPTypeMessage: true, FPTypeAssertionStrict: true,
}

// IsSyncType answers whether fpType names a SYNC placement type (a
// registered sync detector owns it — the only types that ever compute
// from text inside the ingest transaction). "" reads as the
// historical default (top). A nil registry answers from the
// compiled-in builtin table.
func (r *DetectorRegistry) IsSyncType(fpType string) bool {
	if fpType == "" {
		fpType = FPTypeTop
	}
	if r != nil {
		d, ok := r.ownerOf(fpType)
		return ok && d.Placement() == PlacementSync
	}
	return builtinSyncTypes[fpType]
}

// IsAsyncType is THE placement answer (the vocabulary law): sync iff a
// registered sync detector owns the name. plugin:/js: names are async
// by host construction whether or not a producer is attached, and an
// unknown spelling is never trusted onto the sync path — the callers'
// fallbacks (the builtin rule, the stored-facts-only reads) keep the
// world matching while anything else stays off it.
func (r *DetectorRegistry) IsAsyncType(fpType string) bool {
	return !r.IsSyncType(fpType)
}

// AsyncSelection answers whether a match_type SELECTOR resolves to an
// async-detector type: only a CONCRETE async spelling does (the
// registry's placement answer). "" and "auto" are builtin selector
// VALUES — rules over stored types, never type names — and a concrete
// builtin type is sync: none of them is an async selection. This is
// the selector-facing gate (the async-primary stamp law, the fallback
// warning); IsAsyncType stays the raw type-name placement answer.
func (r *DetectorRegistry) AsyncSelection(sel string) bool {
	switch sel {
	case "", FPTypeAuto:
		return false
	}
	return r.IsAsyncType(sel)
}

// TypeRole answers one type's declared role ("" when unknown). The
// claim writer branches on it: a PRIMARY claim is an ownership
// assertion (the latest member gain takes it over — X7's steal), a
// SUGGEST claim is a routing hint (first claimant wins; stealing
// would re-point the message tier at whichever defect happened to
// attach last, and the tier's stable candidate is the oldest defect
// of the message — the registry point read's contract).
func (r *DetectorRegistry) TypeRole(fpType string) DetectorRole {
	if r == nil {
		return ""
	}
	t, ok := r.declaredType(fpType)
	if !ok {
		return ""
	}
	return t.Role
}

// DeclaredConfidence answers one type's declared confidence ("" when
// unknown — the caller's tier default applies). The policy's suggest
// tier rides it: the first suggest type's hit carries ITS declared
// confidence on the suggestion row (the message identity declares
// medium, the suggest role's shared word).
func (r *DetectorRegistry) DeclaredConfidence(fpType string) string {
	if r == nil {
		return ""
	}
	t, ok := r.declaredType(fpType)
	if !ok {
		return ""
	}
	return t.Confidence
}

// SyncFactTypes lists the sync detectors' type names in registration
// order (the ingest seeding order — the fact-completeness probe's
// expected count, the millions bar's builtin floor).
func (r *DetectorRegistry) SyncFactTypes() []string {
	var out []string
	for _, d := range r.Detectors() {
		if d.Placement() != PlacementSync {
			continue
		}
		for _, t := range d.Types() {
			out = append(out, t.Name)
		}
	}
	return out
}

// SuggestTypes lists the registered SUGGEST-role type names (the
// routing-hint family — the message identity today): the claim
// surfaces filter them (the Signature tab never lists a routing hint)
// and the claim writer's role law branches on them. Answered from the
// registry — a future suggest detector joins by registering.
func (r *DetectorRegistry) SuggestTypes() []string {
	var out []string
	for _, d := range r.Detectors() {
		for _, t := range d.Types() {
			if t.Role == RoleSuggest {
				out = append(out, t.Name)
			}
		}
	}
	return out
}

// jsTypeShapeRe pins the script type spellings (the vocabulary law):
// js:<g|s|p>.<slug> — the org/space/project tiers. The same kebab slug
// shape as plugin types; no dots (a slug is one path-free segment).
var jsTypeShapeRe = regexp.MustCompile(`^js:[gsp]\.[a-z0-9][a-z0-9-]{0,63}$`)

// IsAsyncTypeName answers whether t is a WELL-FORMED async-family type
// name (plugin:<slug> | js:g|s|p.<slug>): a non-Go producer's type,
// placement host-forced async. This is the vocabulary's family shape
// — name validity, not a placement decision (the registry answers
// placement; it resolves every one of these names to async).
func IsAsyncTypeName(t string) bool {
	if strings.HasPrefix(t, FPTypePluginPrefix) {
		return pluginTypeShapeRe.MatchString(strings.TrimPrefix(t, FPTypePluginPrefix))
	}
	return jsTypeShapeRe.MatchString(t)
}

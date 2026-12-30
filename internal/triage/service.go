package triage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/plugin"
	"github.com/burgdev/testorama/internal/query"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

// pluginHostCell holds the wired plugin host behind an atomic pointer
// (plugindetector.go): AttachFingerprintHooks reads a bridge hook's
// spawn epoch WHILE holding fpHookMu, so the liveness reads must never
// take that mutex for the host pointer.
type pluginHostCell struct{ h PluginHost }

// Service owns the triage/defect/mute domain (spec 12 minus tracker
// sync): the queue (suggestions), the defect state machine with both
// verified paths, N:M + scope links, and mutes. All mutations run in one
// transaction each, emit registry events (defect.*), append triage action
// rows, and call the optional audit hook.
type Service struct {
	db  *db.DB
	cfg Settings
	log *slog.Logger
	// fpWarnMu + fpWarnAt throttle the fingerprint planes' corrupt-row
	// warns (fpolicy.go): fpCfgFor runs on every failure's hot path, and
	// a corrupt row must warn once per plane per window, not once per
	// result (fix round M-g).
	fpWarnMu sync.Mutex
	fpWarnAt map[string]int64
	// schemaMu + schemas cache the detectors' compiled ConfigSchemas
	// (detector_config.go): compile once per detector — the registry set
	// is fixed at boot, so the policy write path never recompiles. A
	// nil entry is the poison marker (the schema failed to compile:
	// non-empty configs are refused until the detector fixes it).
	schemaMu sync.Mutex
	schemas  map[string]*jsonschema.Schema
	// seedState is the bounded seed-facts job's sweep-driven state
	// (seed_job.go): the pending (project, async type) queue and the
	// policy planes' last-scanned hash (idle deployments re-probe four
	// indexed reads per sweep, nothing more). Lazy by design — hand-built
	// test services that never sweep never allocate it.
	seedState seedJob
	// Audit is the optional audit-log hook (server wires the shared
	// writer; nil in tests that do not assert audit rows).
	Audit func(ctx context.Context, actor, action, target string, before, after any)
	// Standing resolves the row-visibility boundary for reads
	// (add-user-management slice 3): the server wires the same resolver
	// the query plane uses; nil = no boundary (hand-built tests). Reads
	// fail closed when resolution errors.
	Standing func(ctx context.Context, project string) (*query.Visibility, error)
	// JSAuthorAccess resolves a prospective JS detector author's EFFECTIVE
	// ACCESS fresh from the store (add-js-detector-runtime, the authorship
	// ACL — jsacl.go): the server wires auth.UserStore.EffectiveAccess;
	// nil = not wired (the ACL answers loudly, never a silent refusal).
	JSAuthorAccess func(ctx context.Context, userID string) (*auth.EffectiveAccess, error)
	// MilestoneOfRun resolves a run's assigned milestone id ("" = none)
	// for the defect milestone stamps (introduced at the first-occurrence
	// create, fixed at the fixed transition — add-analytics-foundations).
	// The server wires query.Service.MilestoneOfRun (the single seam the
	// defect lifecycle reads through); nil = stamping disabled (unit tests
	// without the query plane; the columns stay NULL).
	MilestoneOfRun func(ctx context.Context, testRunID string) (string, error)
	// retriMu + retri hold the pattern re-triage passes' live state
	// (fix-defect-runs-parity): one in-memory run per defect, the
	// pattern editor's progress surface reads it through the defect
	// detail. Lazy map (hand-built test services never start a pass).
	// retriLanes (fix-suggestion-lifecycle S1) serializes one pass at a
	// time PER PROJECT: the confirm kick made concurrent passes common
	// and interleaved chunk transactions steal each other's moves.
	retriMu    sync.Mutex
	retri      map[string]*reTriageRun
	retriLanes map[string]*retriageLane
	// backfillMu + backfills hold the custom-pattern backfill jobs'
	// live state (add-custom-patterns task 8): one in-memory run per
	// pattern, cancelable, chunked. Lazy map (hand-built test services
	// never start a job).
	backfillMu sync.Mutex
	backfills  map[string]*patternBackfillRun
	// overrideLoadCount counts the tier-0 custom-pattern loads (the
	// per-batch cache's pinned contract: one per project per consumer
	// batch, never one per failure; tests read it, nothing else). The
	// name predates the override tier's retirement — the counter now
	// watches its successor, same law.
	overrideLoadCount atomic.Int64
	// The plugin fingerprint hook state (fingerprint_hook.go): the
	// attached hook snapshot, per-hook health (flipped by the consumer's
	// batch calls, carrying the failure KIND since
	// add-async-detector-substrate) and the type->hook ownership map.
	// Matching consults asyncTypeAvailable before an async-typed
	// selector participates — a down hook degrades its types to the
	// builtin rule, never to a silent over-split.
	fpHookMu     sync.RWMutex
	fpHooks      []FingerprintHook
	fpHookHealth map[string]fpOutcome
	fpHookOwner  map[string]string
	fpHookWarnAt map[string]int64
	// fpPluginHealth is the PLUGIN producers' health record, keyed per
	// (org, <pluginId>/<detectorId>) (design 5.5: org A's failing group
	// must never flip the health org B's results classify under), and
	// fpPluginEpoch the plugin producers the last attach carried, with
	// their spawn epochs at that time: the producer set's bookkeeping
	// (which producers a new set still carries), never a reset trigger
	// (a plugin producer's per-org records start over at a host change or
	// an operator's enable only, design 3). Both under fpHookMu; the JS
	// rows' map above stays producer-keyed (a JS row is single-org by
	// construction).
	fpPluginHealth map[pluginHealthKey]fpOutcome
	fpPluginEpoch  map[string]int64
	// The plugin detector bridge's state (plugindetector.go): the wired
	// host (nil = none), the last swapped describe snapshot (the family
	// adapter's read while no host is wired), and — under pluginMu — the
	// adapter's short snapshot memo, the per-plugin-process one-in-flight
	// locks, the rotating group cursors, the determinism probe's
	// bookkeeping, the per-(producer, org) retry set (skipped and waiting
	// results bounded per org; a waiting one by the restart window too), the
	// stop marks (a result whose WRITTEN call a deliberate stop abandoned
	// parks transiently at its first classification, whatever the plugin
	// reads by then) and the test knob mirroring a shorter host call
	// budget.
	pluginHostCell         atomic.Pointer[pluginHostCell]
	pluginSnap             *plugin.DetectorSnapshot
	pluginMu               sync.Mutex
	pluginSnapMemo         *plugin.DetectorSnapshot
	pluginSnapAt           time.Time
	pluginFlight           map[string]*sync.Mutex
	pluginCursor           map[string]int
	pluginProbeBook        map[pluginProbeKey]*pluginProbeState
	pluginRetry            map[pluginRetryKey]map[string]pluginRetryEntry
	pluginVerdicts         map[pluginVerdictKey]error
	pluginStopped          map[string]pluginStoppedMark
	pluginCallUnitOverride time.Duration
	// breakerMu + breakers are the detector breaker's live state
	// (breaker.go, add-async-detector-substrate): per (org, producer),
	// the consumer's memory (the single async driver), under the hook
	// mutex's sibling. Transitions write audit rows — the audit is the
	// persistent record; the map is machinery state, not settings.
	breakerMu sync.Mutex
	breakers  map[breakKey]*breakerState
	// parkState is the missing-facts sweep's lazy queue (park.go): the
	// due chunk discovered per drain, one unit resolved per sweep tick.
	parkState parkSweepState
	// jsDetectorsOn answers whether the JS detector runtime is enabled —
	// THE KILL SWITCH (add-js-detector-runtime: triage.js_detectors, the
	// boot key), wired at construction from Settings.JSDetectors (the
	// three-state pointer read; nil = the shipped default OFF). Tests may
	// override the func. OFF means the engine NEVER instantiates: the
	// metadata-only family adapter owns js: in the registry, a js: entry
	// with a LIVE row classifies kill_switch_off (an operator flipped a
	// switch), one with NO row falls through to unregistered (the slug
	// never existed) — two audit stories, kept apart.
	jsDetectorsOn func() bool
	// jsMu + jsPool + jsPoolErr hold the JS runtime's CPU pool (the
	// sandbox children that run detector code), built lazily behind the
	// switch on first use (jsdetector.go) and never while it is off. A
	// test may inject an in-process jsRunner directly.
	jsMu      sync.Mutex
	jsPool    jsRunner
	jsPoolErr error
	// jsPreviewMu + jsPreviewSlots are the authoring preview's per-org
	// concurrency cap (jsdetector_service.go): ONE preview per org runs at
	// a time — the whole two-pass preview holds its org's slot, so a
	// second request answers the 429 before anything executes (the pool's
	// own per-job reservation is the belt underneath).
	jsPreviewMu    sync.Mutex
	jsPreviewSlots map[string]bool

	// detectors is the Detector registry (add-detector-interface): the
	// ONE placement authority (the vocabulary law — IsAsyncType), the
	// sync fact seeding (every sync detector's Detect rides the ingest
	// stamp and the consumer's heal pass) and the type-role answers
	// (the claim writer's steal law). Built at construction over the
	// two builtin reference implementations.
	detectors *DetectorRegistry
}

// NewService builds the service with the builtin detector registry
// (the fingerprint, message and assertion-strict reference
// implementations — the detector platform's slice-1 migration plus
// the fifth window's own detector (add-assertion-strict, registered
// third: registration order = the settings list order); their
// formulas are the historical functions, byte-identical, the
// equivalence oracle's gate).
func NewService(d *db.DB, cfg Settings) *Service {
	s := &Service{
		db: d, cfg: cfg, log: slog.Default(),
		breakers: map[breakKey]*breakerState{},
		detectors: NewDetectorRegistry(
			NewFingerprintDetector(cfg.Fingerprint),
			NewMessageDetector(cfg.Fingerprint),
			NewAssertionStrictDetector(cfg.Fingerprint),
			// THE JS FAMILY (add-js-detector-runtime): the ONE metadata-only
			// adapter owns every js:<g|s|p>.<slug> through the prefix-owner
			// slot — registered whether the kill switch is on or off (the
			// switch decides whether the CPU pool is ever built, never what the
			// registry answers).
			jsRuntimeAdapter{},
		),
	}
	// THE PLUGIN FAMILY (add-detector-plugin-protocol): the ONE metadata
	// adapter owns every plugin:<slug> through the prefix-owner slot —
	// role, confidence and placement (always async) from the plugin
	// host's describe snapshot, no owner for a name no loaded plugin
	// holds (RULING R2: no per-type Register churn on reload, enable or
	// disable). Registered after construction (the adapter reads the
	// service's snapshot); the bridge's hooks are attached by the server
	// through AttachPluginDetectors at every host (re)load.
	if err := s.detectors.Register(&pluginFamilyAdapter{snapshot: s.pluginSnapshotMemo}); err != nil {
		panic("triage: detector registry: " + err.Error()) // the compileDefaults posture: a fixed, shipped registration
	}
	// THE KILL SWITCH, wired at construction: triage.js_detectors (nil /
	// false = OFF). Read only through jsRuntimeEnabled.
	s.jsDetectorsOn = func() bool { return cfg.JSDetectorsEnabled() }
	// THE RUNNER SEAM (jsdetector_service.go): an embedding application's
	// own runner (Settings.JSRunner) stands in for the lazily built pool.
	s.jsPreviewSlots = map[string]bool{}
	if cfg.JSRunner != nil {
		s.jsPool = cfg.JSRunner
	}
	return s
}

// jsRuntimeEnabled answers the JS runtime gate (the kill switch,
// triage.js_detectors): false = the runtime does not exist — no pool is
// built, no child is spawned, js: entries with live rows classify
// kill_switch_off.
func (s *Service) jsRuntimeEnabled() bool {
	return s.jsDetectorsOn != nil && s.jsDetectorsOn()
}

// RuntimeEnabled is the exported read of the JS detector runtime's kill
// switch (triage.js_detectors) — the seam the authoring routes gate on:
// create/draft/preview/activate answer 409 while it is false, reads and
// listings stay 200.
func (s *Service) RuntimeEnabled() bool { return s.jsRuntimeEnabled() }

// Close ends the service's runtime resources: the JS detector runtime's
// CPU pool, if the switch ever built one (refuses new jobs, ends the
// running ones, lets every warm child exit). Safe to call more than once.
func (s *Service) Close() { s.closeJS() }

func jsonMarshal(v any) ([]byte, error) { return json.Marshal(v) }

// confirmMintIsFallbackBorn answers whether a suggestion row's confirm
// mints a fallback-born defect: the project's CURRENT primary is an
// async selection and the row's stored type is a builtin window (or
// the derived "" — the legacy shapes) — i.e. the row carries the
// FALLBACK identity (the parked queue row, the deterministic
// fallback's miss row). Only 'override' abandons the computed shape;
// 'fallback' defects are computed-shaped for every identity rule.
// LIMIT (the S4a review's minor): the birth is inferred from the
// ROW'S OWN SHAPE — a suggestion minted under a SYNC primary before
// the project switched to an async primary, confirmed after, reads
// builtin-shaped and is born 'fallback'. That matches the row-shape
// ruling (the row is what the confirm consumes); a history-true
// birth would need the mint-time policy snapshotted per row.
func (s *Service) confirmMintIsFallbackBorn(cfg FingerprintConfig, sgFpType string) bool {
	if !s.detectors.AsyncSelection(cfg.MatchType) {
		return false
	}
	return sgFpType == "" || isBuiltinWindow(fpTypeOrTop(sgFpType))
}

// milestoneOfRun resolves a run's milestone through the hook ("" — nil
// hook, unknown run, or a read error — means no stamp). Best-effort by
// law: a stamp never fails the create or transition it rides (an
// optional column), so errors log and pass.
func (s *Service) milestoneOfRun(ctx context.Context, testRunID string) string {
	if s.MilestoneOfRun == nil || testRunID == "" {
		return ""
	}
	id, err := s.MilestoneOfRun(ctx, testRunID)
	if err != nil {
		s.log.Error("defect milestone stamp: resolve run milestone", "testrun", testRunID, "err", err.Error())
		return ""
	}
	return id
}

// nullableMilestone maps "" (no milestone / hook off) to SQL NULL.
func nullableMilestone(id string) any {
	if id == "" {
		return nil
	}
	return id
}

var nowFunc = time.Now

// --- domain types ------------------------------------------------------------

// Defect states (spec 01/12: new → known → fixed → verified, + invalid).
const (
	StateNew      = "new"
	StateKnown    = "known"
	StateFixed    = "fixed"
	StateVerified = "verified"
	StateInvalid  = "invalid"
)

// Categories (suite-wide vocabulary, spec 01).
const (
	CatProduct = "product"
	CatTest    = "test"
	CatEnv     = "env"
	CatKnown   = "known"
)

// Suggestion states.
const (
	SuggOpen      = "open"
	SuggConfirmed = "confirmed"
	SuggDismissed = "dismissed"
	// SuggAbsorbed (fix-suggestion-lifecycle): the TOMBSTONE. A recompute
	// fold or a pattern/recompute absorb ends a row without deleting it:
	// its id, deep links and triage.suggestion_id activity rows keep
	// pointing at a real row, absorbed_into redirects readers to the
	// survivor. Terminal: never reopens.
	SuggAbsorbed = "absorbed"
)

// Suggestion resolutions: HOW a terminal row ended (the ” on live
// rows). The distinction resolved_by never carried: a confirmed row may
// be a human confirm, a confirm-into merge, a message-tier merge, or a
// matcher-driven absorb; the history tab and the registry render it.
const (
	ResConfirm         = "confirm"
	ResConfirmInto     = "confirm-into"
	ResMergeCandidate  = "merge-candidate"
	ResPatternAbsorb   = "pattern-absorb"
	ResRecomputeAbsorb = "recompute-absorb"
	ResRecomputeFold   = "recompute-fold"
	ResRetriage        = "retriage"
	ResDismiss         = "dismiss"
)

// Defect is one triage entity.
type Defect struct {
	ID          string `json:"id"`
	ProjectID   string `json:"projectId"`
	Title       string `json:"title"`
	State       string `json:"state"`
	Category    string `json:"category"`
	Fingerprint string `json:"fingerprint,omitempty"`
	// FpType (add-fingerprint-types) names the TYPE the stored
	// fingerprint hash speaks (top | bottom | case_top | case_bottom |
	// plugin:<id>): tier 2 matches on the (fp_type, fingerprint) PAIR,
	// so defects minted under different types never collide. The API
	// renders it beside the hash; the full id grammar rides the tooltip
	// surface (the UI lane's parity concern).
	FpType           string `json:"fpType,omitempty"`
	Message          string `json:"message,omitempty"`
	CreatedBy        string `json:"createdBy"`
	CreatedAt        int64  `json:"createdAt"`
	UpdatedAt        int64  `json:"updatedAt"`
	FixedAt          *int64 `json:"fixedAt,omitempty"`
	VerifiedAt       *int64 `json:"verifiedAt,omitempty"`
	Occurrences      int64  `json:"occurrences"`
	LastOccurrenceAt *int64 `json:"lastOccurrenceAt,omitempty"`
	// Signature transparency (add-triage-signature-ux): the stored
	// normalized signature, its generated regex pair, and the editable
	// pattern view. MessageKey is a storage field (json:"-"); the API
	// renders PatternOverride + MatchSource. The pattern surface is
	// custom_patterns now (add-custom-patterns): PatternOverride is the
	// DEFECT-SCOPED projection of the top active replace custom
	// targeting this defect (populated on the detail reads; the full
	// list lives at /projects/{id}/custom-patterns).
	Signature        *SignatureInfo    `json:"signature,omitempty"`
	GeneratedPattern *SignaturePattern `json:"generatedPattern,omitempty"`
	MatchSource      string            `json:"matchSource"` // computed | override
	PatternOverride  *PatternOverride  `json:"patternOverride,omitempty"`
	MessageKey       string            `json:"-"`
	Tracker          string            `json:"-"` // projection fields (add-tracker-integrations)
	CaseCount        int64             `json:"caseCount,omitempty"`
	ScopeCount       int64             `json:"scopeCount,omitempty"`
	// Resolution policy (add-resolution-policies): the per-defect
	// override (nil = inherit the planes) and the human-reopen pin.
	ResolutionOverride *ResolutionPolicy `json:"resolutionOverride,omitempty"`
	VerifyExempt       bool              `json:"verifyExempt,omitempty"`
}

// Suggestion is one triage-queue entry.
type Suggestion struct {
	ID          string `json:"id"`
	ProjectID   string `json:"projectId"`
	Kind        string `json:"kind"` // fingerprint | scope | verify | category
	Fingerprint string `json:"fingerprint,omitempty"`
	// FpType names the fingerprint TYPE the stored hash speaks
	// (add-fingerprint-types): the live index and the confirm paths
	// key on the (fp_type, fingerprint) pair.
	FpType        string `json:"fpType,omitempty"`
	DefectID      string `json:"defectId,omitempty"` // scope suggestions + message-tier merge candidate
	CaseID        string `json:"caseId"`
	ResultID      string `json:"resultId"`
	Category      string `json:"category"`
	State         string `json:"state"`
	SampleStatus  string `json:"sampleStatus"`
	SampleMessage string `json:"sampleMessage"`
	SampleTrace   string `json:"sampleTrace,omitempty"`
	// Confidence marks the match tier: "medium" = message-only (same
	// normalized message, different surviving trace - a merge candidate,
	// never auto-attached); "" = plain fingerprint miss / scope link.
	Confidence string `json:"confidence,omitempty"`
	// ProposedBy (add-detection-policy) names the SUGGEST type whose
	// claim proposed the candidate defect on a primary miss (the ordered
	// suggest list, first hit by list order): "message" under the default
	// policy, a configured plugin:/js: suggest type otherwise. "" on
	// plain misses and every pre-policy row.
	ProposedBy  string         `json:"proposedBy,omitempty"`
	Signature   *SignatureInfo `json:"signature,omitempty"`
	Occurrences int64          `json:"occurrences"`
	FirstSeenAt int64          `json:"firstSeenAt"`
	LastSeenAt  int64          `json:"lastSeenAt"`
	ResolvedAt  *int64         `json:"resolvedAt,omitempty"`
	ResolvedBy  string         `json:"resolvedBy,omitempty"`
	// AnchorAt pins a kind 'verify' row to the fixed_at it surfaced
	// (add-resolution-policies): a dismissed row never re-mints on the
	// same anchor; a re-fix (new anchor) may surface again. 0 elsewhere.
	AnchorAt int64 `json:"anchorAt,omitempty"`
	// --- the lifecycle surface (fix-suggestion-lifecycle) ---
	// Resolution names how a terminal row ended (see the Res* constants;
	// "" on live rows).
	Resolution string `json:"resolution,omitempty"`
	// AbsorbedInto redirects a recompute-fold tombstone to the surviving
	// suggestion id ("" elsewhere): GET answers the row plus this
	// pointer, the UI redirects instead of 404ing old deep links.
	AbsorbedInto string `json:"absorbedInto,omitempty"`
	// Title is the editable pre-confirm title ("" = derived from the
	// sample message head at render; never a bare hash fallback).
	Title string `json:"title,omitempty"`
	// Note is the row's own annotation (the queue's "why I pinned this").
	Note string `json:"note,omitempty"`
	// Pinned sorts the row first in the queue (the PATCH verb).
	Pinned bool `json:"pinned,omitempty"`
	// DraftPattern is the persisted draft signature pair (retires the
	// client-only draft: shared, reviewable, picked up by any confirm);
	// draftMessageRe/draftTraceRe/DraftBy below are its storage shadows.
	DraftPattern *PatternOverride `json:"draftPattern,omitempty"`
	// DismissedUntil: NULL + dismissed = indefinite (until a human
	// reopens); a set date resurfaces the row on the failure that arrives
	// past it (the upsert's resurface rule).
	DismissedUntil *int64 `json:"dismissedUntil,omitempty"`
	// DismissedSeen counts occurrences while dismissed (the silent
	// bump): "N quiet failures since dismissal" stays visible.
	DismissedSeen int64 `json:"dismissedSeen,omitempty"`
	// DismissedRunID is the this-run hide: the row stays open, hidden
	// from exactly that run's scoped feed.
	DismissedRunID string `json:"dismissedRunId,omitempty"`
	// SplitFromDefect is the lineage pointer a pattern-narrowing mint
	// carries ("split from DFC-...": continuity without rewriting
	// history).
	SplitFromDefect string `json:"splitFromDefect,omitempty"`
	// storage shadows for DraftPattern; the API renders the pair through
	// DraftPattern only.
	draftMessageRe string `json:"-"`
	draftTraceRe   string `json:"-"`
	DraftBy        string `json:"-"`
	// RunOccurrences is the run-scoped listing's own count (?testrun=,
	// openspec fix-suggestions-surface): how many of THAT run's
	// failed/broken results ride this suggestion. 0 elsewhere (the
	// plain listing never sets it — omitempty keeps it off the wire).
	RunOccurrences int64 `json:"runOccurrences,omitempty"`
}

// Mute is one suppression row.
type Mute struct {
	ID        string `json:"id"`
	ProjectID string `json:"projectId"`
	CaseID    string `json:"caseId"`
	CaseName  string `json:"caseName,omitempty"`
	Scope     string `json:"scope,omitempty"`
	Reason    string `json:"reason"`
	Until     *int64 `json:"until,omitempty"`
	DefectID  string `json:"defectId,omitempty"`
	CreatedBy string `json:"createdBy"`
	CreatedAt int64  `json:"createdAt"`
}

// DefectScope is one scope rule of a defect.
type DefectScope struct {
	ID         string `json:"id"`
	DefectID   string `json:"defectId"`
	ScopeType  string `json:"type"`  // label | rsql | project
	ScopeValue string `json:"value"` // "name" or "name=value" | RSQL over props | project id
}

// Scope types.
const (
	ScopeLabel   = "label"
	ScopeRSQL    = "rsql"
	ScopeProject = "project"
)

// --- helpers -------------------------------------------------------------------

func badReq(format string, a ...any) *ingest.APIError {
	return &ingest.APIError{Status: 400, Code: "bad-request", Message: fmt.Sprintf(format, a...)}
}

func notFound(what, id string) *ingest.APIError {
	return &ingest.APIError{Status: 404, Code: what + "-not-found",
		Message: fmt.Sprintf("no such %s: %s", what, id)}
}

func conflict(format string, a ...any) *ingest.APIError {
	return &ingest.APIError{Status: 409, Code: "conflict", Message: fmt.Sprintf(format, a...)}
}

// allowedTransitions is the normative machine (spec 01/12). Manual
// override adds → verified and → invalid from any state (spec 12: "manual
// verify/void always allowed") - see Transition's manual flag.
var allowedTransitions = map[string]map[string]bool{
	StateNew:      {StateKnown: true, StateInvalid: true},
	StateKnown:    {StateFixed: true, StateInvalid: true},
	StateFixed:    {StateVerified: true, StateKnown: true, StateInvalid: true},
	StateVerified: {StateKnown: true, StateInvalid: true},
	StateInvalid:  {StateNew: true},
}

func validCategory(c string) bool {
	switch c {
	case CatProduct, CatTest, CatEnv, CatKnown:
		return true
	}
	return false
}

func validState(s string) bool {
	_, ok := allowedTransitions[s]
	return ok
}

// transitionAllowed reports whether from → to is legal; verified/invalid
// from any state are manual overrides (the machine plus overrides).
func transitionAllowed(from, to string) bool {
	if to == StateVerified || to == StateInvalid {
		return true // manual verify/void always allowed (spec 12)
	}
	return allowedTransitions[from][to]
}

func (s *Service) auditf(ctx context.Context, actor, action, target string, before, after any) {
	if s.Audit == nil {
		return
	}
	if actor == "" {
		actor = ActorSystem
	}
	s.Audit(ctx, actor, action, target, before, after)
}

// triageRow appends one action row to the shared triage log (the 00002
// table, rebuilt NULLabel in 00006: actor, defect, result, note), on the
// caller's context. Empty refs are written as NULL (never ”).
func triageRow(ctx context.Context, tx *sql.Tx, rebind func(string) string, projectID, defectID, resultID, actor, note string) error {
	return triageSubjectRow(ctx, tx, rebind, projectID, defectID, resultID, "", actor, note)
}

// triageSubjectRow is triageRow's subject-polymorphic core (migration
// 00037, V2-B3): a row may name a SUGGESTION it resolved in addition to
// its defect/result refs — the suggestion's Activity tab reads the same
// append-only log the defect's does. One event, every subject feed it
// belongs to; empty refs stay NULL (never ”).
func triageSubjectRow(ctx context.Context, tx *sql.Tx, rebind func(string) string, projectID, defectID, resultID, suggestionID, actor, note string) error {
	_, err := tx.ExecContext(ctx, rebind(
		`INSERT INTO triage (id, project_id, defect_id, result_id, suggestion_id, actor, note, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`),
		ids.New(), projectID, nilIfEmpty(defectID), nilIfEmpty(resultID), nilIfEmpty(suggestionID), actor, note, nowMillis())
	return err
}

func nilIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// --- standing-filter visibility (add-user-management slice 3) -------------------

// visFragment resolves the request's boundary and renders the AND-able
// fragment for the triage plane's read builders: a defect/suggestion is
// visible iff it ties to a run inside the caller's boundary (an
// occurrence in a visible run, or a linked case appearing in one). The
// tie expression names the row's own columns (defects.id /
// triage_suggestions.result_id) so the same shape serves list and detail
// reads. No boundary → ("", nil).
func (s *Service) visFragment(ctx context.Context, project, tie string) (string, []any, *ingest.APIError) {
	if s.Standing == nil {
		return "", nil, nil
	}
	v, err := s.Standing(ctx, project)
	if err != nil {
		return "", nil, &ingest.APIError{Status: 500, Code: "visibility-unavailable",
			Message:  "the visibility boundary could not be resolved: " + err.Error(),
			Guidance: "retry; if this persists, an operator must check the auth store"}
	}
	if !v.Active() {
		return "", nil, nil
	}
	sqlStr, args, cerr := v.RunWhere()
	if cerr != nil {
		return "", nil, &ingest.APIError{Status: 500, Code: "visibility-invalid",
			Message:  "the stored standing filter for this project does not compile: " + cerr.Error(),
			Guidance: "an admin must fix or clear the assignment's standing_filter"}
	}
	all := append([]any{project}, args...)
	frag := "EXISTS (SELECT 1 FROM testruns l WHERE l.project_id = ? AND (" + sqlStr + ") AND " + tie + ")"
	return frag, all, nil
}

// defectTie is the defects read surfaces' run-linkage expression.
const defectTie = `(l.id IN (SELECT o.testrun_id FROM defect_occurrences o WHERE o.defect_id = defects.id)
		 OR l.id IN (SELECT r.testrun_id FROM test_results r
					 WHERE r.case_id IN (SELECT dl.case_id FROM defect_links dl WHERE dl.defect_id = defects.id)))`

// caseTie is the mutes WRITE-plane's run-linkage expression (run-3
// fix): a case is inside the caller's boundary iff one of its results'
// runs is - the same tie shape the read plane composes for defect
// visibility, naming the outer test_cases row so it serves as an
// AND-able predicate on the case-exists check.
const caseTie = `(l.id IN (SELECT r.testrun_id FROM test_results r WHERE r.case_id = test_cases.id))`

// suggestionTie is the triage-queue read surfaces' run linkage: the
// triggering result's run - except kind 'verify' rows (no result; they
// surface a fixed defect's withinDays defection), which tie through
// their defect's occurrences/links instead (the defect tie's shape).
const suggestionTie = `(l.id IN (SELECT vr.testrun_id FROM test_results vr WHERE vr.id = triage_suggestions.result_id)
	 OR (triage_suggestions.kind = 'verify' AND l.id IN (
		SELECT o.testrun_id FROM defect_occurrences o WHERE o.defect_id = triage_suggestions.defect_id
		UNION SELECT r.testrun_id FROM test_results r
			WHERE r.case_id IN (SELECT dl.case_id FROM defect_links dl WHERE dl.defect_id = triage_suggestions.defect_id))))`

// hiddenSuggestionTie is the UNCONDITIONAL hidden-entity gate on the
// triage queue (openspec add-deletion-hiding): a suggestion whose
// triggering result is hidden - or whose run is hidden - never surfaces.
// Hidden results do not mint suggestions (the consumer skips them); this
// is the read-side half for suggestions minted BEFORE the flag flipped.
const hiddenSuggestionTie = `NOT EXISTS (
	SELECT 1 FROM test_results vr WHERE vr.id = triage_suggestions.result_id
	AND (vr.hidden = 1 OR EXISTS (SELECT 1 FROM testruns lh WHERE lh.id = vr.testrun_id AND lh.hidden = 1)))`

// suggestionCols is the suggestion read plane's shared column list
// (every lifecycle field COALESCEd to its zero shape so one scan serves
// every caller; ListSuggestions, GetSuggestion and the run-scoped
// listing all render through scanSuggestion).
const suggestionCols = `id, project_id, kind, COALESCE(fingerprint,''), COALESCE(fp_type,'top'), COALESCE(defect_id,''), COALESCE(case_id,''), COALESCE(result_id,''),
	category, state, sample_status, sample_message, sample_trace, COALESCE(confidence,''), COALESCE(proposed_by,''),
	COALESCE(signature,''), occurrences, first_seen_at, last_seen_at,
	resolved_at, COALESCE(resolved_by,''), COALESCE(anchor_at,0),
	COALESCE(title,''), COALESCE(note,''), pinned, COALESCE(resolution,''), COALESCE(absorbed_into,''),
	COALESCE(split_from_defect,''), COALESCE(dismissed_run_id,''), COALESCE(dismissed_seen,0),
	COALESCE(draft_message_re,''), COALESCE(draft_trace_re,''), COALESCE(draft_by,''), COALESCE(draft_at,0),
	dismissed_until`

// scanSuggestion reads one suggestion row (the suggestionCols order).
func scanSuggestion(sc interface{ Scan(...any) error }) (*Suggestion, error) {
	var sg Suggestion
	var resolved, dismissedUntil, draftAt sql.NullInt64
	var rawSignature string
	var anchor, dismissedSeen int64
	if err := sc.Scan(&sg.ID, &sg.ProjectID, &sg.Kind, &sg.Fingerprint, &sg.FpType, &sg.DefectID, &sg.CaseID,
		&sg.ResultID, &sg.Category, &sg.State, &sg.SampleStatus, &sg.SampleMessage, &sg.SampleTrace,
		&sg.Confidence, &sg.ProposedBy, &rawSignature, &sg.Occurrences, &sg.FirstSeenAt, &sg.LastSeenAt, &resolved, &sg.ResolvedBy,
		&anchor, &sg.Title, &sg.Note, &sg.Pinned, &sg.Resolution, &sg.AbsorbedInto,
		&sg.SplitFromDefect, &sg.DismissedRunID, &dismissedSeen,
		&sg.draftMessageRe, &sg.draftTraceRe, &sg.DraftBy, &draftAt, &dismissedUntil); err != nil {
		return nil, err
	}
	sg.Signature = signatureOf(rawSignature)
	sg.AnchorAt = anchor
	sg.DismissedSeen = dismissedSeen
	if resolved.Valid {
		v := resolved.Int64
		sg.ResolvedAt = &v
	}
	if dismissedUntil.Valid {
		v := dismissedUntil.Int64
		sg.DismissedUntil = &v
	}
	if sg.draftMessageRe != "" || sg.draftTraceRe != "" {
		dp := &PatternOverride{Message: sg.draftMessageRe, Trace: sg.draftTraceRe, UpdatedBy: sg.DraftBy}
		if draftAt.Valid {
			v := draftAt.Int64
			dp.UpdatedAt = v
		}
		sg.DraftPattern = dp
	}
	return &sg, nil
}

// --- suggestions: queue views ---------------------------------------------------

// ListSuggestions returns queue entries filtered by project, state, kind,
// category (state defaults to open - the morning queue).
func (s *Service) ListSuggestions(ctx context.Context, project, state, kind, category string, limit, offset int) ([]Suggestion, int64, error) {
	if state == "" {
		state = SuggOpen
	}
	where := []string{"project_id = ?", hiddenSuggestionTie}
	args := []any{project}
	if state != "all" {
		where = append(where, "state = ?")
		args = append(args, state)
	}
	if kind != "" {
		where = append(where, "kind = ?")
		args = append(args, kind)
	}
	if category != "" {
		where = append(where, "category = ?")
		args = append(args, category)
	}
	// Visibility boundary (slice 3): the queue shows only entries whose
	// run is inside the caller's boundary.
	frag, vargs, aerr := s.visFragment(ctx, project, suggestionTie)
	if aerr != nil {
		return nil, 0, aerr
	}
	if frag != "" {
		where = append(where, frag)
		args = append(args, vargs...)
	}
	w := strings.Join(where, " AND ")
	var total int64
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM triage_suggestions WHERE `+w), args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count suggestions: %w", err)
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	q := `SELECT ` + suggestionCols + `
		FROM triage_suggestions WHERE ` + w + `
		ORDER BY ` + suggestionOrder + ` LIMIT ? OFFSET ?`
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(q), append(args, limit, offset)...)
	if err != nil {
		return nil, 0, fmt.Errorf("list suggestions: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []Suggestion
	for rows.Next() {
		sg, err := scanSuggestion(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan suggestion: %w", err)
		}
		out = append(out, *sg)
	}
	return out, total, rows.Err()
}

// suggestionOrder is the queue's order: pinned first (the PATCH verb's
// pin surfaces a human's marked rows), newest last-seen after that.
const suggestionOrder = `pinned DESC, last_seen_at DESC, id`

// GetSuggestion loads one queue entry. An entry outside the caller's
// visibility boundary is a plain 404 - the boundary never leaks
// existence.
func (s *Service) GetSuggestion(ctx context.Context, project, id string) (*Suggestion, error) {
	q := `SELECT ` + suggestionCols + `
		FROM triage_suggestions WHERE project_id = ? AND id = ? AND ` + hiddenSuggestionTie
	args := []any{project, id}
	if frag, vargs, aerr := s.visFragment(ctx, project, suggestionTie); aerr != nil {
		return nil, aerr
	} else if frag != "" {
		q += " AND " + frag
		args = append(args, vargs...)
	}
	sg, err := scanSuggestion(s.db.Read.QueryRowContext(ctx, s.db.Rebind(q), args...))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, notFound("suggestion", id)
	}
	if err != nil {
		return nil, fmt.Errorf("get suggestion: %w", err)
	}
	return sg, nil
}

// ConfirmOutcome reports what a confirm did (bulk calls reuse it).
type ConfirmOutcome struct {
	SuggestionID string  `json:"suggestionId"`
	DefectID     string  `json:"defectId"`
	Attached     bool    `json:"attached"` // true = attached to an existing defect instead of creating
	Defect       *Defect `json:"defect,omitempty"`
	// Fingerprint (fix-suggestion-lifecycle): the confirmed shape, the
	// members pass's attach key (bulk collapses many rows into one
	// attach-only pass keyed by these). FpType names its type
	// (add-fingerprint-types) — the attach key is the pair.
	Fingerprint string `json:"fingerprint,omitempty"`
	FpType      string `json:"fpType,omitempty"`
	ResultID    string `json:"-"` // the seed result: the every-type enrichment's anchor
}

// ConfirmPattern is an edited signature pattern riding a confirm
// (openspec add-confirm-with-pattern: the draft editor's edit). The
// server creates the defect AND its pattern in ONE transaction — the
// defect is born match_source 'override' with the edited pair, so the
// computed fingerprint is unclaimed from the first moment (the
// ownership rule, the same law SavePatternOverride pins for edits on
// existing defects). A bad regex rejects with 400 and NOTHING created.
type ConfirmPattern struct {
	Message string `json:"message"`
	Trace   string `json:"trace"`
}

// validateConfirmPattern mirrors SavePatternOverride's law: at least
// one non-empty side, and both sides must compile under RE2. Pure —
// runs before any read or write so a rejection can leave nothing.
func validateConfirmPattern(p *ConfirmPattern) error {
	if p == nil {
		return nil
	}
	if p.Message == "" && p.Trace == "" {
		return badReq("a confirm pattern needs at least one non-empty regex (message or trace)")
	}
	for name, pat := range map[string]string{"message": p.Message, "trace": p.Trace} {
		if pat == "" {
			continue
		}
		if _, err := regexp.Compile(pat); err != nil {
			return badReq("confirm pattern %s regex does not compile: %v", name, err)
		}
	}
	return nil
}

// ConfirmSuggestion resolves a fingerprint suggestion by creating the
// defect (state known - a human just confirmed it), linking the case,
// attaching the triggering occurrence, and (policy) muting the case.
// Scope suggestions confirm by LINKING the case to the suggested defect -
// never by silent auto-attach at ingest, but a human confirm is explicit.
func (s *Service) ConfirmSuggestion(ctx context.Context, actor, project, id, category, title, note string) (*ConfirmOutcome, error) {
	return s.confirmSuggestion(ctx, actor, project, id, category, title, note, "", nil, true)
}

// ConfirmSuggestionWithPattern is the pattern-carrying confirm (the
// draft editor's seam): the created defect is born with the edited
// pair as its pattern override, atomically with the confirm itself.
// The pattern rides ONLY the create branch — every other confirm
// (merge into a target, verify, scope, message-tier merge, the
// idempotence attach onto a duplicate that appeared meanwhile)
// refuses it with an honest 400: those defects' matching is an
// explicit later edit on the defect, never a side effect of a merge.
func (s *Service) ConfirmSuggestionWithPattern(ctx context.Context, actor, project, id, category, title, note, messageRe, traceRe string) (*ConfirmOutcome, error) {
	if err := validateConfirmPattern(&ConfirmPattern{Message: messageRe, Trace: traceRe}); err != nil {
		return nil, err
	}
	return s.confirmSuggestion(ctx, actor, project, id, category, title, note, "", &ConfirmPattern{Message: messageRe, Trace: traceRe}, true)
}

// ConfirmSuggestionInto is the explicit merge variant (V2-B1, Q6): the
// human confirms a fingerprint suggestion INTO an arbitrary defect -
// the Signature tab's "Merge into this defect" verb. Same law as the
// message-tier candidate path (attach + link, never a new defect,
// never a fingerprint rewrite - broadening a match is an explicit
// pattern override), with the TARGET supplied instead of discovered.
// A scope suggestion's defect is its subject (the link IS the confirm)
// and a verify suggestion's confirm is a manual verify: both refuse a
// target with an honest 400.
func (s *Service) ConfirmSuggestionInto(ctx context.Context, actor, project, id, targetDefectID, note string) (*ConfirmOutcome, error) {
	if strings.TrimSpace(targetDefectID) == "" {
		return nil, badReq("targetDefectId must not be empty (use the plain confirm to create a defect)")
	}
	return s.confirmSuggestion(ctx, actor, project, id, "", "", note, targetDefectID, nil, true)
}

// confirmSuggestion is every confirm variant's core. kickRetriage: fire
// the post-commit re-triage pass (the single-confirm default); the BULK
// loop passes false and kicks ONE project-wide pass per bulk call
// afterwards (the design's risk-4 collapse: 500 confirms must not start
// 500 passes).
func (s *Service) confirmSuggestion(ctx context.Context, actor, project, id, category, title, note, target string, pattern *ConfirmPattern, kickRetriage bool) (*ConfirmOutcome, error) {
	if target != "" && pattern != nil {
		return nil, badReq("a confirm pattern rides only a confirm that creates a defect - the merge into %s never rewrites matching; edit the defect's signature after", target)
	}
	sg, err := s.GetSuggestion(ctx, project, id)
	if err != nil {
		return nil, err
	}
	if sg.State != SuggOpen {
		return nil, conflict("suggestion %s is %s, not open", id, sg.State)
	}
	if category != "" && !validCategory(category) {
		return nil, badReq("invalid category %q (product|test|env|known)", category)
	}
	if target != "" && sg.Kind != "fingerprint" {
		return nil, badReq("suggestion %s is kind %s - only fingerprint suggestions confirm into an arbitrary defect (scope confirms link their own defect; verify confirms verify it)", id, sg.Kind)
	}
	if pattern != nil && (target != "" || sg.Kind != "fingerprint" || sg.DefectID != "") {
		return nil, badReq("a confirm pattern rides only a confirm that creates a defect - suggestion %s resolves into an existing one; confirm without the pattern and edit that defect's signature after", id)
	}
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	seq := ids.NewEventSequencer()
	now := nowMillis()
	// resolution names how this confirm ended the row (the Res*
	// constants); the create/idempotence default is a plain confirm.
	resolution := ResConfirm

	out := &ConfirmOutcome{SuggestionID: id, Fingerprint: sg.Fingerprint, FpType: fpTypeOrTop(sg.FpType), ResultID: sg.ResultID}
	if target != "" {
		// Explicit merge into an arbitrary defect (V2-B1): identical
		// semantics to the merge-tier candidate branch below, with the
		// target named by the caller (usually a root-cause sibling from
		// the Signature tab). defectTxVis is the write-plane gate: the
		// target must exist AND sit inside the caller's standing
		// boundary - the honest 404, never an oracle.
		d, terr := s.defectTxVis(ctx, tx, project, target)
		if terr != nil {
			return nil, terr
		}
		if d.State == StateInvalid {
			return nil, conflict("defect %s is invalid - nothing can attach to a voided defect; re-open it first or dismiss this suggestion", d.ID)
		}
		if _, _, err := s.attachMatchTx(ctx, tx, seq, d, sg.ResultID, sg.CaseID, sg.ProjectID, testRunOfResult(ctx, tx, s.db.Rebind, sg.ResultID), resultCreatedAtTx(ctx, tx, s.db.Rebind, sg.ResultID), false, actor, attachPlan{evidence: true}); err != nil {
			return nil, err
		}
		if err := s.linkCaseTx(ctx, tx, seq, project, d.ID, sg.CaseID, actor); err != nil {
			return nil, err
		}
		out.Attached, out.DefectID, out.Defect = true, d.ID, d
		if note == "" {
			note = "merged into defect " + d.ID + " (explicit target): attached the triggering result, linked case " + sg.CaseID
		}
		if err := s.muteCaseForDefectTx(ctx, tx, project, out.DefectID, sg.CaseID, actor); err != nil {
			return nil, err
		}
		// The registry claims (fix-suggestion-lifecycle S5 +
		// add-fingerprint-types X7): the human said this SHAPE belongs to
		// the target. Future failures of the fingerprint attach through
		// tier 1b even though the target's own fingerprint and pattern never
		// change (the law keeps its letter: a merge never REWRITES a
		// fingerprint; a claim routes to it). The typed world claims EVERY
		// stored type's hash of the seed result — a later match_type flip
		// finds the claims already written — plus the row's own hash when
		// its seed predates the facts table (legacy rows).
		if err := s.claimFingerprintTx(ctx, tx, project, sg.FpType, sg.Fingerprint, d.ID, ClaimConfirmInto, actor, sg.ResultID); err != nil {
			return nil, err
		}
		if err := s.claimResultTypesTx(ctx, tx, project, sg.ResultID, d.ID, ClaimConfirmInto, actor, true); err != nil {
			return nil, err
		}
		resolution = ResConfirmInto
	} else if sg.Kind == "verify" {
		// The withinDays bound passed without N consecutive evidence
		// runs (add-resolution-policies): the defect stays fixed and the
		// human decides. Confirm = an explicit manual verify (the
		// machine's judgment ended at the bound); dismiss = keep waiting
		// (the row never re-mints on this anchor). The transition runs
		// INSIDE this transaction - the public Transition would begin a
		// second tx on the serialized write pool and self-deadlock.
		if note == "" {
			note = "verified by human decision: the withinDays bound passed without N consecutive green runs"
		}
		d, terr := s.defectTx(ctx, tx, project, sg.DefectID)
		if terr != nil {
			return nil, terr
		}
		if !transitionAllowed(d.State, StateVerified) {
			return nil, conflict("defect %s is %s - verify needs a defect in an open or fixed state", d.ID, d.State)
		}
		if terr := s.transitionTx(ctx, tx, seq, d, StateVerified, actor, note, false); terr != nil {
			return nil, terr
		}
		out.DefectID, out.Defect = sg.DefectID, d
	} else if sg.Kind == "scope" {
		// Human confirms the scope suggestion: link case → defect.
		if err := s.linkCaseTx(ctx, tx, seq, project, sg.DefectID, sg.CaseID, actor); err != nil {
			return nil, err
		}
		out.DefectID = sg.DefectID
		d, err := s.defectTx(ctx, tx, project, sg.DefectID)
		if err != nil {
			return nil, err
		}
		out.Defect = d
	} else if sg.DefectID != "" {
		// Message-tier suggestion (confidence medium): one-click MERGE into
		// the candidate defect - attach + link, never a new defect and
		// never a fingerprint rewrite (broadening the defect's match is an
		// explicit pattern override; this path only records the human's
		// same-failure call).
		d, err := s.defectTx(ctx, tx, project, sg.DefectID)
		if err != nil {
			return nil, err
		}
		// Candidate state re-check: the suggestion may have sat in the
		// queue while its candidate was voided - confirming onto an
		// invalid defect would attach an occurrence that never matches
		// again and mute the case for it. Fixed/verified candidates stay
		// eligible: attachTx reopens them (recurrence semantics).
		if d.State == StateInvalid {
			return nil, conflict("defect %s is invalid - the merge candidate is gone; dismiss this suggestion or re-open the defect", d.ID)
		}
		// THE MATCH-LINK GATE (review fixes 1+3): a foreign holder keeps
		// its primary — the human's word lands as a custom-kind evidence
		// link when the suggestion was the custom's confirm gate
		// (proposed_by 'custom'), never a match steal; unheld results take
		// the ordinary match link.
		if _, _, err := s.attachMatchTx(ctx, tx, seq, d, sg.ResultID, sg.CaseID, sg.ProjectID, testRunOfResult(ctx, tx, s.db.Rebind, sg.ResultID), resultCreatedAtTx(ctx, tx, s.db.Rebind, sg.ResultID), false, actor, attachPlan{evidence: sg.ProposedBy == "custom"}); err != nil {
			return nil, err
		}
		if err := s.linkCaseTx(ctx, tx, seq, project, d.ID, sg.CaseID, actor); err != nil {
			return nil, err
		}
		out.Attached, out.DefectID, out.Defect = true, d.ID, d
		if err := s.muteCaseForDefectTx(ctx, tx, project, out.DefectID, sg.CaseID, actor); err != nil {
			return nil, err
		}
		// A saved draft never rides a merge (the law: a merge never
		// rewrites matching) - but it must not vanish SILENTLY either:
		// the triage log names what was left on the row (the code
		// review's minor).
		if sg.DraftPattern != nil && (sg.DraftPattern.Message != "" || sg.DraftPattern.Trace != "") {
			if note == "" {
				note = "merged into the candidate defect; a saved draft pattern was left on the row (a merge never rewrites matching - edit the defect's signature if the shape should move)"
			}
		}
		// The registry claims (S5 + the typed X7), the message-tier variant:
		// the same human assertion with the candidate the matcher proposed.
		// Without it the next failure of this shape re-minted a fresh
		// suggestion (the design's P2: the system forgot the human's word on
		// the next run) — and without the EVERY-TYPE half a match_type flip
		// would over-split the shape the human just merged.
		if err := s.claimFingerprintTx(ctx, tx, project, sg.FpType, sg.Fingerprint, d.ID, ClaimMergeCandidate, actor, sg.ResultID); err != nil {
			return nil, err
		}
		if err := s.claimResultTypesTx(ctx, tx, project, sg.ResultID, d.ID, ClaimMergeCandidate, actor, true); err != nil {
			return nil, err
		}
		resolution = ResMergeCandidate
	} else {
		if category == "" {
			category = sg.Category
		}
		// Title precedence (fix-suggestion-lifecycle S4): the explicit
		// param, then the row's own editable title, then the message
		// head. Never a bare hash fallback.
		if title == "" {
			title = firstNonEmpty(sg.Title, defectTitle(sg))
		}
		// The persisted draft (S4) rides a create-only confirm exactly
		// like an explicitly sent pattern: the defect is BORN with the
		// edited pair (one transaction, no window where the computed
		// fingerprint claims). The client-only draft is retired: the row
		// carries it, any confirm picks it up, any reader sees it.
		effPattern := pattern
		if effPattern == nil && sg.DraftPattern != nil &&
			(sg.DraftPattern.Message != "" || sg.DraftPattern.Trace != "") {
			effPattern = &ConfirmPattern{Message: sg.DraftPattern.Message, Trace: sg.DraftPattern.Trace}
			if verr := validateConfirmPattern(effPattern); verr != nil {
				return nil, verr // defensive: PATCH validated it; a corrupt row must not poison the confirm
			}
		}
		// Idempotence guard: an active defect with this fingerprint may
		// have appeared since the suggestion opened - attach instead of
		// forking a second defect (over-split beats over-merge, but a
		// duplicate of the SAME fingerprint is never wanted).
		existing, err := s.activeDefectByFingerprintTx(ctx, tx, project, sg.FpType, sg.Fingerprint)
		if err != nil {
			return nil, err
		}
		if existing != nil {
			// A pattern never rides the idempotence attach: the duplicate
			// that appeared meanwhile is another human's defect — editing
			// its matching is an explicit later edit on THAT defect, never
			// a side effect of this confirm. The row's persisted draft is a
			// pattern (S4): the same law, the same refusal.
			if effPattern != nil {
				return nil, badReq("an active defect with this fingerprint appeared since the suggestion opened; confirm without the pattern (clear the draft if one is set), then edit that defect's signature")
			}
			if _, _, err := s.attachMatchTx(ctx, tx, seq, existing, sg.ResultID, sg.CaseID, sg.ProjectID, testRunOfResult(ctx, tx, s.db.Rebind, sg.ResultID), resultCreatedAtTx(ctx, tx, s.db.Rebind, sg.ResultID), false, actor, attachPlan{}); err != nil {
				return nil, err
			}
			if err := s.linkCaseTx(ctx, tx, seq, project, existing.ID, sg.CaseID, actor); err != nil {
				return nil, err
			}
			out.Attached, out.DefectID, out.Defect = true, existing.ID, existing
		} else {
			// Signature transparency: the defect stores the normalized
			// signature (recomputed from the sample under the project's
			// EFFECTIVE config — fpolicy.go resolves the planes) and the
			// message-tier key + root-cause key alongside the hash. The
			// hash speaks the suggestion's TYPE (add-fingerprint-types:
			// defects.fingerprint + defects.fp_type are the tier-2 pair) and
			// the signature window follows the type's anchor.
			cfg := s.fpCfgFor(ctx, tx, project)
			mintType := sg.FpType
			if mintType == "" {
				mintType = ResolveMatchType(cfg, cfg.MatchType, sg.SampleStatus, false)
			}
			sig := SignatureParts(cfgForType(cfg, mintType), sg.SampleStatus, sg.SampleMessage, sg.SampleTrace)
			sigJSON, serr := jsonMarshal(sig)
			if serr != nil {
				return nil, fmt.Errorf("marshal signature: %w", serr)
			}
			mk := MessageKey(cfg, sg.SampleStatus, sg.SampleMessage)
			// Milestone stamp (add-analytics-foundations): the defect's
			// INTRODUCED context — the first occurrence's run's assigned
			// milestone, resolved through the same seam the fixed transition
			// reads. NULL when the run is unassigned or the hook is unwired;
			// never fails the confirm over the optional column.
			runID := testRunOfResult(ctx, tx, s.db.Rebind, sg.ResultID)
			introduced := nullableMilestone(s.milestoneOfRun(ctx, runID))
			// The confirm-carried pattern (add-confirm-with-pattern,
			// add-custom-patterns world): the defect is BORN
			// match_source 'override' and its pattern lands as a TIER-0
			// custom row in the same transaction — no window where the
			// computed fingerprint claims. The abandoned fingerprint is
			// unclaimed from the first moment (the ownership rule).
			//
			// THE FALLBACK BIRTH (add-async-detector-substrate): a defect
			// minted by the fallback tier — a suggestion row minted under
			// the declared builtin fallback while the async primary was
			// deterministically unavailable or parked — is BORN
			// match_source 'fallback'. The signal is the row's own shape:
			// under an async primary, every builtin-shaped suggestion row
			// is a fallback-tier row (a fact-backed miss would carry the
			// async type itself); the confirm re-resolves the CURRENT
			// policy, so the birth follows the world the row lives in.
			matchSource := MatchComputed
			if effPattern != nil {
				matchSource = MatchOverride
			} else if s.confirmMintIsFallbackBorn(cfg, sg.FpType) {
				matchSource = MatchFallback
			}
			// ID grammar (the 4.2 finding class): defects.id is VARCHAR(30)
			// and takes the dfc_-prefixed 26-char ULID body — ids.New()'s
			// 32 hex chars overflow it on Postgres (SQLite ignores lengths).
			d := &Defect{ID: model.NewID(model.PrefixDefect), ProjectID: project, Title: title, State: StateKnown,
				Category: category, Fingerprint: sg.Fingerprint, FpType: mintType, Message: sg.SampleMessage,
				CreatedBy: actor, CreatedAt: now, UpdatedAt: now, Occurrences: 0,
				Signature: &sig, MatchSource: matchSource}
			if effPattern != nil {
				d.PatternOverride = &PatternOverride{Message: effPattern.Message, Trace: effPattern.Trace,
					UpdatedBy: actor, UpdatedAt: now}
			}
			if _, err := tx.ExecContext(ctx, s.db.Rebind(`INSERT INTO defects (id, project_id, title, state, category, fingerprint, fp_type, message, signature, message_key, root_cause_key, match_source, introduced_milestone_id, created_by, created_at, updated_at, occurrences)
				 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0)`),
				d.ID, d.ProjectID, d.Title, d.State, d.Category, d.Fingerprint, d.FpType, boundText(d.Message, 2000),
				sigJSON, mk, RootCauseKeyOf(sig), matchSource,
				introduced, d.CreatedBy, d.CreatedAt, d.UpdatedAt); err != nil {
				return nil, fmt.Errorf("create defect: %w", err)
			}
			if effPattern != nil {
				// The born pattern is a tier-0 custom (replace,
				// auto_merge on, priority 0) — the migration's shape for
				// every migrated override, the create path's shape for
				// every new one.
				if _, err := tx.ExecContext(ctx, s.db.Rebind(
					`INSERT INTO custom_patterns (id, project_id, message_re, trace_re, target_defect_id,
					     priority, mode, auto_merge, created_by, created_at, updated_at, active)
					 VALUES (?, ?, ?, ?, ?, 0, 'replace', 1, ?, ?, ?, 1)`),
					model.NewID(model.PrefixPattern), project, effPattern.Message, effPattern.Trace, d.ID,
					actor, now, now); err != nil {
					return nil, fmt.Errorf("create born custom pattern: %w", err)
				}
			}
			if err := emit(ctx, tx, s.db.Rebind, seq, EventDefectCreated, project, "", actor, map[string]any{
				"defectId": d.ID, "title": d.Title, "category": d.Category, "state": d.State,
			}); err != nil {
				return nil, err
			}
			if effPattern != nil {
				// The override's own event, the same shape applyOverrideTx
				// emits for edits on existing defects — the audit plane can
				// never tell a born-with pattern from a saved one apart by
				// anything but the ordering with the created event.
				if err := emit(ctx, tx, s.db.Rebind, seq, EventDefectUpdated, project, "", actor, map[string]any{
					"defectId": d.ID, "change": "pattern-override", "matchSource": MatchOverride,
				}); err != nil {
					return nil, err
				}
				if note == "" {
					if pattern != nil {
						note = "confirmed with an edited signature pattern (match_source override)"
					} else {
						note = "confirmed with the row's draft signature pattern (match_source override)"
					}
				}
			}
			if _, _, err := s.attachMatchTx(ctx, tx, seq, d, sg.ResultID, sg.CaseID, sg.ProjectID, runID, resultCreatedAtTx(ctx, tx, s.db.Rebind, sg.ResultID), false, actor, attachPlan{}); err != nil {
				return nil, err
			}
			if err := s.linkCaseTx(ctx, tx, seq, project, d.ID, sg.CaseID, actor); err != nil {
				return nil, err
			}
			out.DefectID, out.Defect = d.ID, d
		}
		if err := s.muteCaseForDefectTx(ctx, tx, project, out.DefectID, sg.CaseID, actor); err != nil {
			return nil, err
		}
	}

	// Resolve the suggestion (the resolution column carries how, S2).
	// The state guard widens by exactly the row THIS confirm's own
	// attachTx suppress just resolved (same tx, same defect): the
	// suppress marks it confirmed/retriage before this statement runs,
	// and the human's resolution must win over the system's stamp. A
	// row another flow confirmed stays untouchable (defect_id scoped).
	if _, err := tx.ExecContext(ctx, s.db.Rebind(`UPDATE triage_suggestions SET state = ?, resolution = ?, resolved_at = ?, resolved_by = ?, updated_at = ?
		 WHERE id = ? AND (state = 'open' OR (state = 'confirmed' AND defect_id = ?))`),
		SuggConfirmed, resolution, now, actor, now, id, nilIfEmpty(out.DefectID)); err != nil {
		return nil, fmt.Errorf("resolve suggestion: %w", err)
	}
	if note == "" {
		note = "confirmed"
	}
	if err := triageSubjectRow(ctx, tx, s.db.Rebind, project, out.DefectID, sg.ResultID, id, actor, note); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	s.auditf(ctx, actor, "suggestion.confirm", "triage.suggestion:"+id, sg.State, SuggConfirmed)
	// The members pass (fix-suggestion-lifecycle S1, the P3 fix): the
	// confirm attached only the seed result; the ATTACH-ONLY pass
	// replays the project's failures and attaches the N-1 historical
	// members of the confirmed shape that nobody owns (never a move:
	// over-split beats over-merge, and a confirm must not race a
	// concurrent pattern save's convergence pass). Off the hot path
	// (async, chunked, idempotent); bulk collapses the kicks into one
	// pass per call.
	if kickRetriage && out.DefectID != "" && sg.Kind == "fingerprint" && sg.Fingerprint != "" {
		if _, kerr := s.StartFingerprintReTriage(ctx, actor, project, out.DefectID, "confirm",
			s.confirmedShapes(ctx, project, sg.ResultID, sg.FpType, sg.Fingerprint, out.DefectID)); kerr != nil {
			s.log.Warn("confirm: the members pass kick failed (the defect exists; the historical members attach on the next pass)",
				"defect", out.DefectID, "err", kerr.Error())
		}
	}
	// A confirmed CATEGORY (openspec add-categories-import) is born an
	// OVERRIDE defect: the members law rides the PATTERN convergence
	// pass (retriage.go) instead of the fingerprint one — the run's other
	// matching failures attach through the born override exactly like a
	// saved pattern's replay. A human action kicked it, never an import
	// (the seeding itself never historical-scans).
	if kickRetriage && out.DefectID != "" && sg.Kind == "category" {
		if _, kerr := s.StartReTriage(ctx, actor, project, out.DefectID, "confirm-category"); kerr != nil {
			s.log.Warn("confirm: the category members pass kick failed (the defect exists; later failures attach through the override)",
				"defect", out.DefectID, "err", kerr.Error())
		}
	}
	return out, nil
}

// (DismissSuggestion lives in suggestions_lifecycle.go: the dismiss
// ask, the run-scoped hide, the sticky future-dismiss.)

// BulkSuggestions applies one action to many suggestions. The bulk
// confirm suppresses the per-row re-triage kick and starts ONE
// project-wide pass per call (the design's risk-4 collapse: 500
// confirms must not start 500 passes; the pass is project-scoped, so
// one covers every created defect). The bulk dismiss carries the same
// options as the single verb (mode + until).
func (s *Service) BulkSuggestions(ctx context.Context, actor, project, action, category, note string, ids []string, dopts DismissOptions) (confirmed, dismissed, failed int, err error) {
	if len(ids) == 0 {
		return 0, 0, 0, badReq("ids must not be empty")
	}
	if len(ids) > 500 {
		return 0, 0, 0, badReq("bulk cap is 500 ids per call")
	}
	switch action {
	case "confirm", "dismiss":
	default:
		return 0, 0, 0, badReq("action must be confirm or dismiss, got %q", action)
	}
	var firstConfirmedDefect string
	confirmedFps := map[fpShape]string{}
	for _, id := range ids {
		var aerr error
		if action == "confirm" {
			var out *ConfirmOutcome
			out, aerr = s.confirmSuggestion(ctx, actor, project, id, category, "", note, "", nil, false)
			if aerr == nil && out != nil && out.DefectID != "" {
				if firstConfirmedDefect == "" {
					firstConfirmedDefect = out.DefectID
				}
				if out.Fingerprint != "" {
					for sh, did := range s.confirmedShapes(ctx, project, out.ResultID, out.FpType, out.Fingerprint, out.DefectID) {
						confirmedFps[sh] = did
					}
				}
			}
		} else {
			aerr = s.DismissSuggestion(ctx, actor, project, id, note, dopts)
		}
		switch aerr {
		case nil:
			if action == "confirm" {
				confirmed++
			} else {
				dismissed++
			}
		default:
			failed++
			s.log.Warn("bulk suggestion action failed", "id", id, "err", aerr.Error())
		}
	}
	if action == "confirm" && firstConfirmedDefect != "" && len(confirmedFps) > 0 {
		if _, kerr := s.StartFingerprintReTriage(ctx, actor, project, firstConfirmedDefect, "bulk-confirm", confirmedFps); kerr != nil {
			s.log.Warn("bulk confirm: the members pass kick failed", "defect", firstConfirmedDefect, "err", kerr.Error())
		}
	}
	return confirmed, dismissed, failed, nil
}

func defectTitle(sg *Suggestion) string {
	base := sg.SampleMessage
	if i := strings.IndexByte(base, '\n'); i >= 0 {
		base = base[:i]
	}
	if base == "" {
		base = sg.SampleStatus + " result"
	}
	return boundText(base, 180)
}

// boundText truncates to at most n bytes on a rune boundary - the result
// is always valid UTF-8 (a split rune would poison every downstream
// compare/render, and SQLite/JSON round-trips of invalid UTF-8 are
// driver-dependent).
func boundText(s string, n int) string {
	if len(s) <= n {
		return s
	}
	cut := n
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + "…"
}

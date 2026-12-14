// Package jsdetector is THE HTTP CONTRACT of the JS detector authoring
// surface (openspec add-js-detector-runtime, task 9 — Zone D): the port
// the server's handlers consume and the detector domain implements. The
// types here ARE the wire shapes (handlers render them under {data});
// the error values map 1:1 onto statuses in routes_detectors.go.
//
// WHO IMPLEMENTS WHAT. The HTTP layer (internal/server/routes_detectors.go)
// owns the routes, these shapes, the error → status mapping, the DET-
// display law, the OpenAPI entries, the audit rows of the authoring
// actions and the TENANCY boundary — the vantage probe: an id outside
// the request project's tiers answers the same 404 as a nonexistent one.
// The domain (internal/triage — Zone B, the wiring lane's handoff)
// implements Service on *triage.Service or an adapter over it: the tier
// authorship ACL (the no-standing-filter law, re-run at activation),
// the kill switch, the immutable generations, the preview (the engine,
// the ordered + shuffled passes, the rate limit) and the activation
// (the outbox event EventGenerationActivated). cmd/testorama-srv/
// serve.go wires it with Server.SetJSDetectorService; until then the
// surface answers through the unwired fallback — a switched-off
// deployment's shape for writes, 503 for in-vantage reads, the probe's
// 404 everywhere else, so every route battery holds before the handoff.
//
// THE RULINGS THE SHAPES CARRY (design.md, Zone D):
//
//   - THE VANTAGE PROJECT: every route hangs off /projects/{project}.
//     The project resolves the org (the middleware's stamp) and is the
//     authorship FLOOR (project-settings:write — maintainer+; the org
//     admin is content-blind there); the tier narrows inside the
//     domain through Authorship. One surface lists every tier the
//     caller may author from that vantage (org + the project's space +
//     the project); a project-tier row is addressed through its OWN
//     project's URL.
//   - THE DISPLAY LAW: every Detector carries DisplayID = DET-<last7>
//     (DisplayID); {id} accepts the full det_ id or the DET- badge
//     (resolved by the suffix probe; an ambiguous badge answers 404 —
//     the chip never guesses).
//   - THE PREVIEW'S N: PreviewWindow (200) — the last N failing results
//     of the vantage project the author can read.
//   - THE 422: a preview whose two passes disagree answers
//     422 detector_preview_nondeterministic carrying the report.
//   - THE LISTING'S SWITCH: capabilities.runtime is the kill switch as
//     the listing saw it (the handler stamps it from the service's own
//     read) — a verb that is off names its reason before the first
//     write's 409 reveals it.
//   - THE ROW'S ACTIVE IDENTITY: activeCodeHash + engineVersion ride the
//     list rows and the detail alike (one batched read per page — never
//     a detail read per row).
//   - THE PREVIEW'S TALLY: every window result is keyed, declined or
//     errored — n = keyed + errorCount + declinedCount — and a draft
//     that does not compile says so, and where (compileError): never a
//     bare 200 with zero counts.
//   - THE LINK IDS: a sample member and the mismatch carry resultId +
//     testrunId + caseId (a result id alone is only citable; every
//     result route hangs off its testrun).
//   - THE ROW'S LAST UPDATE: updatedAt moves on every lifecycle write
//     of the row (meta, draft, activation, delete).
package jsdetector

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Tiers (the lookup plane of js:<g|s|p>.<slug>).
const (
	TierOrg     = "org"     // js:g.<slug> — the org plane (owner_id = the org)
	TierSpace   = "space"   // js:s.<slug> — a space's plane (owner_id = the space)
	TierProject = "project" // js:p.<slug> — one project's plane (owner_id = the project)
)

// Tiers lists the vocabulary in its plane order (outermost first).
var Tiers = []string{TierOrg, TierSpace, TierProject}

const (
	// TypePrefix names the family: ONE registry adapter owns every
	// js:<g|s|p>.<slug> type.
	TypePrefix = "js:"
	// IDPrefix / GenerationPrefix are the row id grammars (00059):
	// det_ + ULID for detectors, dgn_ + ULID for generations (internal —
	// DET- names detectors only).
	IDPrefix         = "det_"
	GenerationPrefix = "dgn_"
	// DisplayPrefix is the ULID display law's reader form: DET- + the
	// LAST 7 chars of the id (never a front cut).
	DisplayPrefix = "DET-"

	// PreviewWindow pins the preview's N (design.md: "The preview's N
	// pins at 200" — enough signal for merge/split counts, one pool
	// slot's worth of work, the author's readable window).
	PreviewWindow = 200
	// MaxCodeBytes is the byte-exact 64 KiB code cap of the authoring
	// API (00059's portable backstop counts characters; this is the
	// honest byte bound the handler enforces before the domain sees it).
	MaxCodeBytes = 64 << 10
	// MaxSlugLen is the slug's length cap (the type-name grammar: one
	// path-free kebab segment, no dots — a slug names exactly ONE type).
	MaxSlugLen = 64

	// KillSwitchKey is the operator boot key the 409s name (triage.
	// js_detectors; nil = unset = the shipped default OFF).
	KillSwitchKey = "triage.js_detectors"

	// EventGenerationActivated is the subscribable outbox event an
	// activation emits (notify.SubscribableEvents + plugin's twin carry
	// it): ORG-scoped (project "" — the re-seed spans every project the
	// tier reaches), default audience the org's admins (owner/admin
	// members + the instance plane — visibility.go's governance branch).
	// The payload is EventPayload's shape.
	EventGenerationActivated = "detector.generation.activated"
)

// Generation states (00059's CHECK).
const (
	StateDraft   = "draft"
	StateActive  = "active"
	StateRetired = "retired"
)

// --- grammar ----------------------------------------------------------------------

var (
	// idRe pins the det_ id at the API boundary (the model registry's
	// idRe does not list det_ yet — the GUI lane adds it; this mirror
	// keeps the surface strict today): prefix + 26-char Crockford body.
	idRe = regexp.MustCompile(`^det_[0-7][0-9A-HJKMNP-TVWXYZ]{25}$`)
	// slugRe mirrors triage's jsTypeShapeRe slug segment: a lowercase
	// kebab segment, alphanumeric head, ≤64 chars, no dots.
	slugRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)
	// badgeRe is the reader form: DET- + 7 tail chars (case-insensitive
	// prefix per the display law's badge form).
	badgeRe = regexp.MustCompile(`^(?i:DET)-([0-9A-Za-z]{7})$`)
)

// ValidID reports whether s is a grammar-conforming detector id.
func ValidID(s string) bool { return idRe.MatchString(s) }

// ValidSlug reports whether s is a lawful slug.
func ValidSlug(s string) bool { return slugRe.MatchString(s) }

// ValidTier reports whether t names a tier.
func ValidTier(t string) bool {
	return t == TierOrg || t == TierSpace || t == TierProject
}

// ParseBadge answers the 7-char tail of a DET- badge (ok=false when s is
// not the badge form).
func ParseBadge(s string) (string, bool) {
	m := badgeRe.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return "", false
	}
	return strings.ToUpper(m[1]), true
}

// TypeName renders the type name of a tier + slug: js:<g|s|p>.<slug>.
func TypeName(tier, slug string) string {
	return TypePrefix + TierLetter(tier) + "." + slug
}

// TierLetter is the type name's tier segment.
func TierLetter(tier string) string {
	switch tier {
	case TierOrg:
		return "g"
	case TierSpace:
		return "s"
	case TierProject:
		return "p"
	}
	return "?"
}

// DisplayID renders the ULID display law's reader form: DET- + the LAST
// 7 chars of the id. A short or malformed id renders as-is prefixed —
// never a front cut, never a panic.
func DisplayID(id string) string {
	if len(id) > 7 {
		return DisplayPrefix + strings.ToUpper(id[len(id)-7:])
	}
	return DisplayPrefix + strings.ToUpper(id)
}

// Requirement names the tier's authorship requirement (the 403 body's
// "the TIER's requirement" — the spec's blind-403 oracle).
func Requirement(tier string) string {
	switch tier {
	case TierOrg:
		return "the org tier is authored by the org owner only"
	case TierSpace:
		return "the space tier is authored by a space admin who bypasses standing filters on every member project"
	case TierProject:
		return "the project tier is authored by a project maintainer or admin"
	}
	return "unknown tier " + tier
}

// --- the vantage --------------------------------------------------------------------

// Vantage is the request's resolved scope: the stamped org (never "" on
// the project plane), the entry project and the acting principal. The
// domain evaluates Authorship from it (the org role on the principal,
// the effective per-project access through its own store).
type Vantage struct {
	OrgID         string // the middleware's stamp (the project chain)
	ProjectID     string // the entry project
	Actor         string // user:<id> | key:<id> | admin | anonymous (audit rows)
	UserID        string // the user id for a session/PAT principal ("" otherwise)
	OrgRole       string // the principal's org-membership role ("" = none)
	InstanceAdmin bool   // the operations plane
}

// Capabilities is which tiers the caller may author from the vantage —
// the no-standing-filter law's answer per tier. It rides the listing so
// the GUI shows exactly the tiers the caller may author.
type Capabilities struct {
	Org     bool `json:"org"`
	Space   bool `json:"space"`
	Project bool `json:"project"`
	// Runtime is the kill switch AS THE LISTING SAW IT (triage.
	// js_detectors; the handler stamps it from Service.RuntimeEnabled).
	// false = the runtime is OFF: create, draft, preview and activate
	// answer 409 js_detectors_off until an operator flips the switch. On
	// the listing it turns a verb that is disabled for no visible reason
	// into one disabled for a reason the reader can see — before the
	// first write's 409 reveals it. Authorship is never touched by the
	// switch: the three tiers above stay the law's answer either way.
	Runtime bool `json:"runtime"`
}

// Has reports whether the caller may author the tier.
func (c Capabilities) Has(tier string) bool {
	switch tier {
	case TierOrg:
		return c.Org
	case TierSpace:
		return c.Space
	case TierProject:
		return c.Project
	}
	return false
}

// None reports whether no tier is authorable (the blind 403's floor).
func (c Capabilities) None() bool { return !c.Org && !c.Space && !c.Project }

// --- the wire shapes -----------------------------------------------------------------

// Detector is one registry row (the list item AND the detail envelope;
// the detail adds Generations).
type Detector struct {
	ID        string `json:"id"`        // det_ + ULID (the full id — the title's)
	DisplayID string `json:"displayId"` // DET-<last7> — the ULID display law
	Tier      string `json:"tier"`      // org | space | project
	OwnerID   string `json:"ownerId"`   // the org itself | a space id | a project id
	Type      string `json:"type"`      // js:<g|s|p>.<slug>
	Slug      string `json:"slug"`
	Name      string `json:"name"`
	// Description and ConfigSchema are stored text (the schema is
	// authored as text, never parsed by the server).
	Description  string `json:"description"`
	ConfigSchema string `json:"configSchema"`
	// ActiveGenerationID / DraftGenerationID name the trail's live rows
	// ("" when none) — the editor's and the activate flow's handles.
	ActiveGenerationID string `json:"activeGenerationId,omitempty"`
	DraftGenerationID  string `json:"draftGenerationId,omitempty"`
	// ActiveCodeHash / EngineVersion name the ACTIVE generation's
	// identity — what production keys under right now: codeGen (the
	// sha256 hex of the active code — the composite fp_gen's c<codeGen>
	// segment) and the engine that computes it (its e<engineVer>
	// segment). Both ride the LIST rows and the detail alike (one batched
	// read for the page — the listing never needs a detail read per row
	// to show them); both are absent when no generation is active (a
	// draft-only row keys nothing).
	ActiveCodeHash string `json:"activeCodeHash,omitempty"`
	EngineVersion  string `json:"engineVersion,omitempty"`
	// Generations is the trail, oldest first (the detail read fills it).
	Generations []Generation `json:"generations,omitempty"`
	CreatedBy   string       `json:"createdBy"`
	CreatedAt   int64        `json:"createdAt"`
	// UpdatedBy is RESERVED: the registry row stores no updated_by
	// column (00059) — the domain leaves it empty until a migration
	// adds one. UpdatedAt moves on EVERY lifecycle write of the row (the
	// meta form, a draft, an activation, the delete), so a listing's
	// "last update" never lags what the row shows.
	UpdatedBy string `json:"updatedBy,omitempty"`
	UpdatedAt int64  `json:"updatedAt"`
}

// Generation is one immutable code generation row of the trail.
type Generation struct {
	ID       string `json:"id"` // dgn_ + ULID (internal — DET- names detectors only)
	CodeHash string `json:"codeHash"`
	// CodeHashPrefix is the codeGen's short form (the composite fp_gen's
	// first segment, c<codeGen>) for the trail's reading.
	CodeHashPrefix string `json:"codeHashPrefix"`
	State          string `json:"state"` // draft | active | retired
	CreatedBy      string `json:"createdBy"`
	CreatedAt      int64  `json:"createdAt"`
	ActivatedAt    int64  `json:"activatedAt,omitempty"`
	ActivatedBy    string `json:"activatedBy,omitempty"`
	RetiredAt      int64  `json:"retiredAt,omitempty"`
	RetiredBy      string `json:"retiredBy,omitempty"`
	// ACLRecheck is the activation's authorship re-check record (the
	// spec: the activation records the re-check); raw JSON.
	ACLRecheck json.RawMessage `json:"aclRecheck,omitempty"`
	// Code is the editor's read of the stored bytes ("" on list rows —
	// the detail read fills it; the GUI renders it as UNTRUSTED TEXT).
	Code      string `json:"code,omitempty"`
	CodeBytes int    `json:"codeBytes"`
}

// CreateInput is POST /detectors: the meta + the first draft's code.
type CreateInput struct {
	Tier         string `json:"tier"`
	Slug         string `json:"slug"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	ConfigSchema string `json:"configSchema"`
	Code         string `json:"code"`
	// OwnerID is optional: "" derives the owner from the vantage (the
	// org tier → the vantage's org; the space tier → the vantage
	// project's CURRENT space; the project tier → the vantage project).
	// An explicit owner must be the right kind inside the org (the
	// domain checks).
	OwnerID string `json:"ownerId,omitempty"`
}

// MetaInput is the PATCH body (nil fields keep the stored value).
type MetaInput struct {
	Name         *string `json:"name"`
	Description  *string `json:"description"`
	ConfigSchema *string `json:"configSchema"`
}

// DraftInput is POST {id}/drafts.
type DraftInput struct {
	Code string `json:"code"`
}

// PreviewInput is POST {id}/preview ("" generation = the current draft).
type PreviewInput struct {
	GenerationID string `json:"generationId"`
}

// ActivateInput is POST {id}/activate ("" generation = the current draft).
type ActivateInput struct {
	GenerationID string `json:"generationId"`
}

// Preview is the preview's answer: the window it ran over, the
// merge/split counts against the current active generation, sample
// groups of both passes and the shuffled-second-pass verdict.
type Preview struct {
	DetectorID   string `json:"detectorId"`
	DisplayID    string `json:"displayId"`
	GenerationID string `json:"generationId"`
	ProjectID    string `json:"projectId"` // the window's project (the vantage)
	// N is the count it ran over (≤ PreviewWindow); Window names it.
	N      int    `json:"n"`
	Window string `json:"window"`
	// Baseline names what the counts compare against: "active" (the
	// detector's active generation) or "none" (no active generation —
	// the counts compare against the baseline grouping).
	Baseline string `json:"baseline"`
	// MergeCount: results whose key JOINED a group the baseline kept
	// apart; SplitCount: results whose key PARTED from a group the
	// baseline kept together.
	MergeCount int `json:"mergeCount"`
	SplitCount int `json:"splitCount"`
	// Samples are the sample groups of both passes (bounded by the
	// domain), for the diff view.
	Samples []SampleGroup `json:"samples"`
	// Mismatch is nil when the two passes agree byte-for-byte.
	Mismatch *Mismatch `json:"mismatch,omitempty"`
	// Mismatched is the verdict (true → the handler answers 422 with
	// the report).
	Mismatched bool `json:"mismatched"`
	// THE THREE ZERO CAUSES READ APART. Every one of the n window results
	// ends exactly one of three ways in the ordered pass: it answers a
	// key, it is lawfully declined (key() returned nothing), or it
	// errors (the script threw, or breached its budget). A preview whose
	// merge/split counts are all 0 is therefore one of three different
	// drafts — one that does not COMPILE, one that THROWS on the results,
	// one that DECLINES everything — and the counts name which:
	//
	//	n = keyed + errorCount + declinedCount
	//
	// CompileError is set when the draft does not compile. Nothing ran
	// (the verdict is the code's, never a result's): every result of the
	// window errored, ErrorCount = n, the counts are 0 and the author's
	// pointer is the position. NEVER a bare 200 with zero counts — the
	// answer that made a broken draft read as a silent one.
	CompileError *CompileError `json:"compileError,omitempty"`
	// ErrorCount: the window results whose ordered-pass answer was an
	// error (the script threw, or breached its budget). The shuffled
	// pass is the determinism check, never the tally: a breach that
	// lands on a different result there (the chunk boundaries moved) is
	// the breaker's, not this count's.
	ErrorCount int `json:"errorCount"`
	// DeclinedCount: the window results key() lawfully declined.
	DeclinedCount int `json:"declinedCount"`
	// FirstError is the ordered pass's first error text — the throwing
	// script's exception, a breach's reason ("" when none errored): the
	// author's pointer when ErrorCount > 0. The same text the domain's
	// detector.preview.errors audit row records.
	FirstError string `json:"firstError,omitempty"`
}

// CompileError is a draft that does not compile: the parser's (or the
// AST pass's) message and WHERE, 1-based. Line and Column are never 0
// on the wire — an engine that reports no position defaults to the
// first character (1:1), so the editor's marker always lands somewhere
// real.
type CompileError struct {
	Message string `json:"message"`
	Line    int    `json:"line"`
	Column  int    `json:"column"`
}

// SampleGroup is one preview group: the host key (readable), its size
// and a few member results — each with the ids a reader links on.
type SampleGroup struct {
	Key   string       `json:"key"`
	Count int          `json:"count"`
	Pass  string       `json:"pass"` // ordered | shuffled
	Merge bool         `json:"merge,omitempty"`
	Split bool         `json:"split,omitempty"`
	Items []SampleItem `json:"items"`
}

// SampleItem is one member of a sample group. A result id alone is only
// CITABLE (copyable): every result route hangs off its testrun, so a
// chip that links needs the testrun too (and the case, to focus it in
// the tree). All three ride the window row — the same ids the author
// can already read.
type SampleItem struct {
	ResultID  string `json:"resultId"`  // the window result's id
	TestrunID string `json:"testrunId"` // its testrun (the result routes' parent)
	CaseID    string `json:"caseId"`    // its testcase
}

// Mismatch is the shuffled second pass's differing pair — the result
// named by the same three ids a sample item carries (the chip links).
type Mismatch struct {
	ResultID    string `json:"resultId"`
	TestrunID   string `json:"testrunId,omitempty"`
	CaseID      string `json:"caseId,omitempty"`
	OrderedKey  string `json:"orderedKey"`
	ShuffledKey string `json:"shuffledKey"`
	Detail      string `json:"detail,omitempty"`
}

// EventPayload is the detector.generation.activated outbox payload —
// flat top-level fields so notification predicates can filter it
// (tier, orgId, reseedProjects), carrying the detector, the tier and
// the generation (the spec) and the seed obligation (the N projects
// that re-seed — visible to the admins it notifies).
type EventPayload struct {
	OrgID          string `json:"orgId"`
	DetectorID     string `json:"detectorId"`
	DisplayID      string `json:"displayId"`
	Type           string `json:"type"`
	Tier           string `json:"tier"`
	Slug           string `json:"slug"`
	Name           string `json:"name"`
	GenerationID   string `json:"generationId"`
	CodeHashPrefix string `json:"codeHashPrefix"`
	ActivatedBy    string `json:"activatedBy"`
	// ReseedProjects is the count of projects under the org the
	// activation re-seeds (every project the tier reaches).
	ReseedProjects int    `json:"reseedProjects"`
	Message        string `json:"message"`
}

// PolicyCandidate is one live detectors row as the detection policy's
// CANDIDATES read lists it (openspec add-policy-picker, design D5): the
// List wire shape MINUS configSchema and generations — METADATA ONLY.
// This is the one detector read OUTSIDE the authorship filter: a project
// maintainer who is not a space admin sees the names of the space's and
// the org's detectors, because the project plane may NAME them (the
// candidates are what the PLANE may name, never what the CALLER may
// author); nothing here is the code or the config schema text. The two
// generation handles ride UNCONDITIONALLY (no omitempty): an empty
// activeGenerationId is the draft-only state the editor renders (the row
// passes the save-time hook — jsLiveRow checks deleted_at alone — but a
// draft-only row keys nothing until a version is activated).
type PolicyCandidate struct {
	ID                 string `json:"id"`        // det_ + ULID (the full id — the title's)
	DisplayID          string `json:"displayId"` // DET-<last7> — stamped by the handler (the display law)
	Type               string `json:"type"`      // js:<g|s|p>.<slug>
	Slug               string `json:"slug"`
	Name               string `json:"name"`
	Description        string `json:"description"`
	Tier               string `json:"tier"`    // org | space | project
	OwnerID            string `json:"ownerId"` // the org itself | a space id | a project id
	ActiveGenerationID string `json:"activeGenerationId"`
	DraftGenerationID  string `json:"draftGenerationId"`
	// Nameable is the plane grammar's answer AND vantage membership
	// (jsPlaneTiers + jsRowInVantage, the domain's two laws); Reason
	// carries the grammar's sentence when false ("" otherwise). At the
	// project plane every listed row is nameable — the flag is the
	// generic row law for the planes that follow.
	Nameable bool   `json:"nameable"`
	Reason   string `json:"reason"`
}

// Activation is the activate verb's domain answer beyond the row.
type Activation struct {
	Detector *Detector
	// ReseedProjects is the seed obligation the activation created (N
	// projects under the org re-seed) — the audit row and the event
	// carry it.
	ReseedProjects int
}

// --- the error classes (each maps to one status in routes_detectors.go) ----------

var (
	// ErrNotFound: no such live detector in the stamped org → 404.
	ErrNotFound = errors.New("jsdetector: detector not found")
	// ErrRuntimeOff: the kill switch is off → 409 naming KillSwitchKey.
	ErrRuntimeOff = errors.New("jsdetector: the JS detector runtime is off")
	// ErrUnavailable: the registry is not wired on this server → 503.
	ErrUnavailable = errors.New("jsdetector: the detector registry is not wired on this server")
)

// ForbiddenError is the authorship refusal: WHO was refused and the
// TIER's requirement — never whether the slug or row exists → 403.
type ForbiddenError struct {
	Actor       string
	Tier        string
	Requirement string
}

func (e *ForbiddenError) Error() string {
	return fmt.Sprintf("jsdetector: %s may not author %s-tier detectors: %s", e.Actor, e.Tier, e.Requirement)
}

// RateLimitedError is the preview's concurrency cap (one preview per
// org) overflowing → 429 detector_preview_rate_limited + Retry-After.
type RateLimitedError struct {
	RetryAfter time.Duration
}

func (e *RateLimitedError) Error() string {
	return "jsdetector: another preview for this org is running"
}

// InvalidError is a shape refusal the domain raises → 400.
type InvalidError struct {
	Field   string
	Message string
}

func (e *InvalidError) Error() string { return "jsdetector: " + e.Field + ": " + e.Message }

// ConflictError is a state/key collision → 409 (the duplicate four-part
// key, a generation that is not a draft, …).
type ConflictError struct {
	Code    string
	Message string
}

func (e *ConflictError) Error() string { return "jsdetector: " + e.Code + ": " + e.Message }

// --- the port -----------------------------------------------------------------------

// Service is the port the handlers consume (Zone B implements it).
// Every method takes the request's Vantage; the domain owns the tier
// ACL, the kill switch and the preview semantics.
type Service interface {
	// RuntimeEnabled answers the kill switch (triage.js_detectors; nil
	// = unset = OFF). OFF means create/draft/preview/activate refuse
	// with ErrRuntimeOff; reads and listings stay answerable.
	RuntimeEnabled() bool
	// Authorship answers which tiers the caller may author from the
	// vantage — the no-standing-filter law per tier (org: the owner
	// only; space: a space admin bypassing standing filters on EVERY
	// member project; project: the project maintainer/admin).
	Authorship(ctx context.Context, v Vantage) (Capabilities, error)
	// List answers the detectors the caller could author from the
	// vantage (every tier, or one when tier is non-empty).
	List(ctx context.Context, v Vantage, tier string) ([]Detector, error)
	// Candidates answers every LIVE row the PLANE may name from the
	// vantage — the detection policy's candidates read (openspec
	// add-policy-picker D5): the List query, its order and its batched
	// generation handles, WITHOUT the authorship filter (the vantage's
	// space is the vantage project's CURRENT space whatever the caller
	// may author). plane is a triage.PolicyPlane spelled as the wire
	// spells it; this change serves "project" only — any other plane is
	// the InvalidError on "plane" (never an empty list in place of a
	// refusal). Metadata only: no code, no schema text.
	Candidates(ctx context.Context, v Vantage, plane string) ([]PolicyCandidate, error)
	// Get answers one detector by id with its generations (the trail,
	// oldest first; Code on each generation — the editor's read). A row
	// outside the caller's authorship answers ErrNotFound (no oracle).
	Get(ctx context.Context, v Vantage, id string) (*Detector, error)
	// Create mints the row (meta) and its first draft generation.
	Create(ctx context.Context, v Vantage, in CreateInput) (*Detector, error)
	// UpdateMeta patches name/description/config schema.
	UpdateMeta(ctx context.Context, v Vantage, id string, in MetaInput) (*Detector, error)
	// Delete soft-deletes (the key frees; the generations survive).
	Delete(ctx context.Context, v Vantage, id string) error
	// Draft mints a new generation row (immutable code).
	Draft(ctx context.Context, v Vantage, id string, in DraftInput) (*Generation, error)
	// Preview runs the draft over the vantage project's last
	// PreviewWindow failing results the author can read: the ordered
	// pass and the SHUFFLED second pass.
	Preview(ctx context.Context, v Vantage, id string, in PreviewInput) (*Preview, error)
	// Activate flips a draft to active (the authorship RE-CHECK runs
	// and is recorded; the previous active retires; the audit trail and
	// the EventGenerationActivated outbox row land in the domain).
	Activate(ctx context.Context, v Vantage, id string, in ActivateInput) (*Activation, error)
}

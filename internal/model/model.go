// Package model defines the canonical, format-independent data model
// (spec 01) and its normative vocabulary:
//
//   - lifecycle — testRun phase: live | finished | closed
//   - verdict   — derived testRun outcome (never a bare "status" on testRuns)
//   - status    — a result's own outcome, including unknown
//   - state     — defect phase (spec 12; type reserved here)
package model

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"
	"strings"
)

// Status is a single result's outcome.
type Status string

// Result statuses (normative set; unknown arrives from allure2 adapters,
// the JUnit parser never emits it — spec 02).
const (
	StatusPassed  Status = "passed"
	StatusFailed  Status = "failed"
	StatusBroken  Status = "broken"
	StatusSkipped Status = "skipped"
	StatusUnknown Status = "unknown"
)

// ValidStatus reports whether s is in the normative set.
func ValidStatus(s string) bool {
	switch Status(s) {
	case StatusPassed, StatusFailed, StatusBroken, StatusSkipped, StatusUnknown:
		return true
	}
	return false
}

// NormalizeStatus maps an arbitrary adapter status to the canonical set,
// defaulting to unknown (PoC hardening: never fatal).
func NormalizeStatus(s string) Status {
	s = strings.ToLower(strings.TrimSpace(s))
	if ValidStatus(s) {
		return Status(s)
	}
	return StatusUnknown
}

// Lifecycle is a testRun phase.
type Lifecycle string

// TestRun lifecycles (normative).
const (
	LifecycleLive     Lifecycle = "live"
	LifecycleFinished Lifecycle = "finished"
	LifecycleClosed   Lifecycle = "closed"
)

// Verdict is the derived outcome of a testRun.
type Verdict string

// Presented testRun verdicts (add-run-verdict-known-fails): the API-facing
// vocabulary derived from a testRun's fails and their defect knowledge.
// failed, broken result statuses BOTH count as fails; skipped and
// unknown-status results never do.
const (
	VerdictFailed    Verdict = "failed"
	VerdictUnstable  Verdict = "unstable"
	VerdictPassed    Verdict = "passed"
	VerdictNoResults Verdict = "no-results"
)

// Coarse verdict values (the testruns.verdict column's CHECK-constrained
// set). The column cannot hold "unstable" (a portable CHECK widen is
// impossible without rebuilding an FK-parent table on both dialects), so
// it stores the coarse outcome and the presented verdict is derived at
// read time from the stored fail counters — a pure function of the
// finish-time snapshot, never rewritten (see PresentedVerdict).
const (
	VerdictBroken  Verdict = "broken"
	VerdictUnknown Verdict = "unknown"
	VerdictSkipped Verdict = "skipped"
)

// Counts is the de-duplicated counter set for one testRun: each case counts
// once, latest result wins; unknown is a first-class counter.
type Counts struct {
	Passed  int64 `json:"passed"`
	Failed  int64 `json:"failed"`
	Broken  int64 `json:"broken"`
	Skipped int64 `json:"skipped"`
	Unknown int64 `json:"unknown"`
	Total   int64 `json:"total"`
	Flaky   int64 `json:"flaky"` // cases whose retries disagreed within the testRun
	// Fail knowledge snapshot (add-run-verdict-known-fails): knownFails =
	// fails (failed|broken latest results) linked to an OPEN defect at the
	// computed moment; newFails = fails with no open-defect link.
	KnownFails int64 `json:"knownFails"`
	NewFails   int64 `json:"newFails"`
}

// Fails is the failing-result count (failed + broken; the derivation's
// only fail input — skipped and unknown-status results never count).
func (c Counts) Fails() int64 { return c.Failed + c.Broken }

// DeriveVerdict is THE derivation (single source of truth,
// add-run-verdict-known-fails):
//
//	passed   = zero failing results (failed or broken)
//	unstable = fails exist AND every fail links to an OPEN defect
//	failed   = at least one unknown fail (no link, or only closed links)
//
// broken counts as a fail; skipped never counts; an empty run finished
// honestly derives passed.
func DeriveVerdict(fails, knownFails int64) Verdict {
	switch {
	case fails <= 0:
		return VerdictPassed
	case knownFails >= fails:
		return VerdictUnstable
	default:
		return VerdictFailed
	}
}

// CoarseVerdict keeps the stored column's legacy priority order
// (failed > broken > unknown > passed > skipped) for the coarse verdict —
// the fine unstable/passed/failed mapping is PresentedVerdict's job.
func (c Counts) CoarseVerdict() Verdict {
	switch {
	case c.Failed > 0:
		return VerdictFailed
	case c.Broken > 0:
		return VerdictBroken
	case c.Unknown > 0:
		return VerdictUnknown
	case c.Passed > 0:
		return VerdictPassed
	default:
		return VerdictSkipped
	}
}

// PresentedVerdict maps the stored coarse verdict + fail counters to the
// presented vocabulary (passed | unstable | failed | no-results). It is
// a pure function of snapshot-stored values — history is never
// rewritten; the equivalent SQL CASE (query layer's RSQL `verdict`
// field) must agree with it.
//
// no-results (fix-honest-verdicts, audit C1): a finished run that
// uploaded NOTHING (counters.total == 0) never presents passed — a CI
// job that produced no results must not read green. The state is
// neutral (never a status hue on any surface). The branch sits AFTER
// the coarse failed/broken cases so the gate-downgrade and drift-guard
// rows (coarse failed, zero counters) still present failed.
//
// Legacy rows (coarse unknown/skipped with zero fails) present passed
// when they carry results, no-results when empty; a NULL/empty coarse
// verdict (live run, no results yet) presents "".
func PresentedVerdict(coarse string, newFails, knownFails, total int64) string {
	switch Verdict(coarse) {
	case VerdictFailed, VerdictBroken:
		if newFails > 0 {
			return string(VerdictFailed)
		}
		if knownFails > 0 {
			return string(VerdictUnstable)
		}
		return string(VerdictFailed) // fails existed but counters are zero (drift guard)
	case VerdictPassed, VerdictUnknown, VerdictSkipped:
		if total == 0 {
			return string(VerdictNoResults) // finished empty: nothing was uploaded
		}
		return string(VerdictPassed) // zero failing results
	default:
		return "" // no verdict derived yet (live, no results)
	}
}

// Label is a name/value pair on a result.
type Label struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// --- label-kind registry (add-project-properties) -----------------------------

// Label-kind registry statuses. 'default' rows materialize a code-level
// default kind with operator edits; 'draft' rows are ingest-discovered
// kinds (hidden from facets and group_by options until confirmed — noise
// control); 'confirmed' rows are operator-approved.
const (
	LabelKindDefault   = "default"
	LabelKindDraft     = "draft"
	LabelKindConfirmed = "confirmed"
)

// ReportSettings is the per-project report view configuration
// (add-report-settings): the default group_by driving the test-selection
// hierarchy in the run/report views (per-view override always wins).
type ReportSettings struct {
	ProjectID      string `json:"projectId"`
	DefaultGroupBy string `json:"defaultGroupBy"`
	UpdatedAt      int64  `json:"updatedAt"`
	UpdatedBy      string `json:"updatedBy"`
}

// LabelKind is one registry entry: how a label KIND surfaces in the UI —
// a tree group_by option, a metadata column, a filter facet — plus its
// display name and order. Toggles are independent; hidden covers all
// three surfaces at once (the kill switch).
type LabelKind struct {
	Kind        string `json:"kind"`
	DisplayName string `json:"displayName,omitempty"` // "" = the kind itself
	Type        string `json:"type,omitempty"`        // value type (add-analytics-foundations): ''/'text' = untyped, else the shared type enum
	Position    int    `json:"position"`
	UseTree     bool   `json:"useTree"`
	UseMetadata bool   `json:"useMetadata"`
	UseFacet    bool   `json:"useFacet"`
	// UseCase promotes the kind's values from the case's latest result
	// to case-level labels (openspec add-case-descriptions-versions):
	// the curated label chips. NO parallel settings list — this flag IS
	// the curation surface; the five stable Allure kinds default on in
	// the code registry, stored rows override.
	UseCase     bool   `json:"useCase"`
	Hidden      bool   `json:"hidden"`
	Status      string `json:"status"`                // default | draft | confirmed
	FirstSeenAt int64  `json:"firstSeenAt,omitempty"` // drafts: discovery time
}

// defaultLabelKinds is the canonical preseeded registry: the Allure
// behavior/suite/package vocabulary (tree-groupable) plus the common
// metadata kinds. Position is the list index — stable ordering without
// seeding rows.
var defaultLabelKinds = []LabelKind{
	{Kind: "parentSuite", UseTree: true, UseMetadata: true, UseFacet: true},
	{Kind: "suite", UseTree: true, UseMetadata: true, UseFacet: true},
	{Kind: "subSuite", UseTree: true, UseMetadata: true, UseFacet: true},
	{Kind: "epic", UseTree: true, UseMetadata: true, UseFacet: true, UseCase: true},
	{Kind: "feature", UseTree: true, UseMetadata: true, UseFacet: true, UseCase: true},
	{Kind: "story", UseTree: true, UseMetadata: true, UseFacet: true, UseCase: true},
	{Kind: "package", UseTree: true, UseMetadata: true, UseFacet: true},
	{Kind: "severity", UseMetadata: true, UseFacet: true, UseCase: true},
	{Kind: "owner", UseMetadata: true, UseFacet: true, UseCase: true},
	{Kind: "tag", UseMetadata: true, UseFacet: true},
	{Kind: "lead", UseMetadata: true, UseFacet: true},
	{Kind: "testType", UseMetadata: true, UseFacet: true},
	{Kind: "language", UseMetadata: true, UseFacet: false},
	{Kind: "framework", UseMetadata: true, UseFacet: false},
	{Kind: "host", UseMetadata: true, UseFacet: true},
	{Kind: "thread", UseMetadata: true, UseFacet: true},
	{Kind: "requirement", UseMetadata: true, UseFacet: true},
}

// DefaultLabelKinds returns the preseeded registry with positions set
// (the list order). Callers must not mutate the shared slice.
func DefaultLabelKinds() []LabelKind {
	out := make([]LabelKind, len(defaultLabelKinds))
	copy(out, defaultLabelKinds)
	for i := range out {
		out[i].Position = i
		out[i].Status = LabelKindDefault
	}
	return out
}

// DefaultLabelKindSet answers whether kind is in the preseeded registry.
func DefaultLabelKindSet(kind string) bool {
	for _, k := range defaultLabelKinds {
		if k.Kind == kind {
			return true
		}
	}
	return false
}

// ValidLabelKind guards the kind shape (same identifier rules the tree's
// flexible group_by already tolerates, plus a length bound).
func ValidLabelKind(kind string) bool {
	if kind == "" || len(kind) > 128 {
		return false
	}
	for _, c := range kind {
		if c != '-' && c != '_' && c != '.' && (c < 'a' || c > 'z') &&
			(c < 'A' || c > 'Z') && (c < '0' || c > '9') {
			return false
		}
	}
	return true
}

// Param is a parameterized-test input on a result.
type Param struct {
	Name     string `json:"name"`
	Value    string `json:"value"`
	Excluded bool   `json:"excluded,omitempty"`
}

// Link is an external link on a result (issue, tms, custom).
type Link struct {
	Name string `json:"name,omitempty"`
	URL  string `json:"url"`
	Type string `json:"type,omitempty"` // issue | tms | custom
}

// AttachmentInput references an attachment file within an upload batch.
type AttachmentInput struct {
	Name   string `json:"name"`
	Source string `json:"source"` // filename within the batch (allure2: uuid-attachment.ext)
	Type   string `json:"type"`   // declared mime
}

// Result is one occurrence of one test in one testRun, normalized.
type Result struct {
	UUID string `json:"uuid"`
	// SourceUUID is the result file's own `uuid` field as written (openspec
	// add-allure2-container-ingest, design §4): the key an Allure 2
	// container's `children` name, persisted on the result row. Empty for
	// a file without one and for every non-Allure-2 format; NEVER the
	// fallback id UUID takes when the file carries none (file:<name> names
	// a file, not an attempt).
	SourceUUID  string            `json:"-"`
	HistoryID   string            `json:"historyId"`
	TestCaseID  string            `json:"testCaseId"`
	Name        string            `json:"name"`
	FullName    string            `json:"fullName"`
	Status      Status            `json:"status"`
	Stage       string            `json:"stage"`
	Message     string            `json:"message"`
	Trace       string            `json:"trace"`
	StartMs     int64             `json:"startMs"`
	StopMs      int64             `json:"stopMs"`
	DurationMs  int64             `json:"durationMs"` // stop-start, or JUnit time attr
	Parameters  []Param           `json:"parameters,omitempty"`
	Labels      []Label           `json:"labels,omitempty"`
	Links       []Link            `json:"links,omitempty"`
	Steps       json.RawMessage   `json:"steps,omitempty"`
	Attachments []AttachmentInput `json:"attachments,omitempty"`
	// FlakyHint marks parser-level flakiness (e.g. surefire <flakyFailure>).
	FlakyHint bool   `json:"flakyHint,omitempty"`
	Source    string `json:"-"` // filename the result was parsed from
	// Description is the result's effective case-description source
	// (openspec add-case-descriptions-versions): the plain markdown
	// description, or descriptionHtml sanitized + converted server-side
	// (model.EffectiveResultDescription — the html form wins when
	// present, the report convention). Empty for the common result
	// without one; drives the case-level synced-until-edited description.
	Description string `json:"description,omitempty"`
	// Normalizer records format@version (e.g. "allure2@1"), recorded per result.
	Normalizer string `json:"normalizer"`
	// AIVerdict is the optional AI-verdict ingest contract (add-analytics-
	// foundations): the {verdict,nextAction} payload supplied by an
	// external runner/plugin (examples/plugins/ai-verdict). The value
	// rides as RAW JSON so BOTH wire forms carry without a parse error —
	// the OBJECT the format doc documents and the string-encoded
	// canonical form; model.ParseAIVerdictWire normalizes at the column
	// write. nil = none. Transform hooks may set it; raw bytes stay
	// unchanged.
	AIVerdict json.RawMessage `json:"aiVerdict,omitempty"`
}

// Stable-key kinds, in resolution-chain order (spec 01: first hit wins).
const (
	KeyTestCaseID   = "testcase-id"    // ALLURE_ID / testCaseId label (adapters)
	KeyHistoryID    = "history-id"     // historyId field
	KeyFullNameHash = "full-name-hash" // hash(fullName) fallback
)

// StableKey resolves the case identity chain: ALLURE_ID or testCaseId label,
// then testCaseId field, then historyId, then hash(fullName).
func (r *Result) StableKey() (key, kind string) {
	for _, l := range r.Labels {
		if l.Value == "" {
			continue
		}
		if l.Name == "ALLURE_ID" || l.Name == "testCaseId" {
			return "tc:" + l.Value, KeyTestCaseID
		}
	}
	if r.TestCaseID != "" {
		return "tc:" + r.TestCaseID, KeyTestCaseID
	}
	if r.HistoryID != "" {
		return "hi:" + r.HistoryID, KeyHistoryID
	}
	name := r.FullName
	if name == "" {
		name = r.Name
	}
	sum := sha256.Sum256([]byte(name))
	return "fn:" + hex.EncodeToString(sum[:16]), KeyFullNameHash
}

// Requirement statuses (add-requirements-traceability): the entity's
// lifecycle. draft|active|deprecated — only active requirements count in
// the untested list; coverage itself is computed over every status.
const (
	RequirementDraft      = "draft"
	RequirementActive     = "active"
	RequirementDeprecated = "deprecated"
)

// ValidRequirementStatus reports whether s is in the normative set.
func ValidRequirementStatus(s string) bool {
	return s == RequirementDraft || s == RequirementActive || s == RequirementDeprecated
}

// Requirement sources: the provenance of the ENTITY (who first minted
// it). Distinct from the link source below — a code-provisioned stub can
// be enriched manually forever (edits are preserved on re-provision).
const (
	RequirementSourceManual = "manual"
	RequirementSourceCode   = "code"
	RequirementSourceImport = "import"
)

// Requirement link sources: who CLAIMS the case↔requirement coverage.
// code links are owned by ingest reconciliation (created and removed to
// mirror the case's latest result); manual and import links are never
// touched by reconciliation.
const (
	ReqLinkCode   = "code"
	ReqLinkManual = "manual"
	ReqLinkImport = "import"
)

// ValidRequirementLinkSource reports whether s is in the normative set.
func ValidRequirementLinkSource(s string) bool {
	return s == ReqLinkCode || s == ReqLinkManual || s == ReqLinkImport
}

// Requirement is one requirement entity of one project.
type Requirement struct {
	ID          string `json:"id"`
	ProjectID   string `json:"projectId"`
	Key         string `json:"key"` // free-form: REQ-42 / S001 / PROJ-123
	Title       string `json:"title"`
	Description string `json:"description"` // markdown
	Status      string `json:"status"`      // draft | active | deprecated
	Source      string `json:"source"`      // manual | code | import
	ExternalURL string `json:"externalUrl"`
	CreatedAt   int64  `json:"createdAt"` // unix ms
	UpdatedAt   int64  `json:"updatedAt"`
	UpdatedBy   string `json:"updatedBy"`
}

// RequirementLink is one case↔requirement coverage claim.
type RequirementLink struct {
	RequirementID string `json:"requirementId"`
	CaseID        string `json:"caseId"`
	ProjectID     string `json:"projectId"`
	Source        string `json:"source"` // code | manual | import
	CreatedAt     int64  `json:"createdAt"`
	CreatedBy     string `json:"createdBy"`
}

// Requirement event types — names come from the canonical registry
// naming style (spec 01 "Events emitted": requirement.created|updated|
// deleted|linked|unlinked). Defined here, not in internal/events, to keep
// this change zero-touch on the shared registry file (same discipline as
// internal/triage's defect events).
const (
	EventRequirementCreated  = "requirement.created"
	EventRequirementUpdated  = "requirement.updated"
	EventRequirementDeleted  = "requirement.deleted"
	EventRequirementLinked   = "requirement.linked"
	EventRequirementUnlinked = "requirement.unlinked"
)

// RequirementExtractionConfig is the per-project extraction config
// (settings plane; absent row = the defaults). LabelName and LinkType
// are INDEPENDENT toggles: an empty value disables that source, and both
// may be on, off, or mixed. KeyPattern is a regex — with capture groups
// group 1 is the key, otherwise the whole match; values that do not
// match are ignored and recorded (never fatal). URLTemplate renders
// external_url for code-provisioned stubs; {g1}..{gN} map the capture
// groups (the link-template engine's group vars).
type RequirementExtractionConfig struct {
	LabelName   string `json:"label_name"`  // which result label kind is a requirement ("" = off)
	LinkType    string `json:"link_type"`   // which result link type is a requirement ("" = off)
	KeyPattern  string `json:"key_pattern"` // regex; g1 if groups else whole match ("" = whole value)
	URLTemplate string `json:"url_template"`
}

// ReportSettings is the per-project report view configuration (the
// settings plane's report domain): the default group_by driving the
// test-selection hierarchy everywhere (tree sidebar, nav column).

// DefaultRequirementExtractionConfig is the zero-config surface: the
// label kind and link type named "requirement" extract as requirements
// (the @allure.label("requirement", …) / @allure.link(…, type=
// "requirement") convention), whole value = key, no url template.
func DefaultRequirementExtractionConfig() RequirementExtractionConfig {
	return RequirementExtractionConfig{LabelName: "requirement", LinkType: "requirement"}
}

// Property is a key/value on a testRun with its provenance.
type Property struct {
	Key    string `json:"key"`
	Value  string `json:"value"`
	Source string `json:"source"` // file | executor | ci | api | transform:<id>
}

// SortProperties orders properties deterministically (key, then source).
func SortProperties(ps []Property) {
	sort.Slice(ps, func(i, j int) bool {
		if ps[i].Key != ps[j].Key {
			return ps[i].Key < ps[j].Key
		}
		return ps[i].Source < ps[j].Source
	})
}

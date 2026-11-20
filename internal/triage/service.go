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
	"time"
	"unicode/utf8"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/query"
)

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
	// Audit is the optional audit-log hook (server wires the shared
	// writer; nil in tests that do not assert audit rows).
	Audit func(ctx context.Context, actor, action, target string, before, after any)
	// Standing resolves the row-visibility boundary for reads
	// (add-user-management slice 3): the server wires the same resolver
	// the query plane uses; nil = no boundary (hand-built tests). Reads
	// fail closed when resolution errors.
	Standing func(ctx context.Context, project string) (*query.Visibility, error)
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
	retriMu sync.Mutex
	retri   map[string]*reTriageRun
}

// NewService builds the service.
func NewService(d *db.DB, cfg Settings) *Service {
	return &Service{db: d, cfg: cfg, log: slog.Default()}
}

func jsonMarshal(v any) ([]byte, error) { return json.Marshal(v) }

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
)

// Defect is one triage entity.
type Defect struct {
	ID               string `json:"id"`
	ProjectID        string `json:"projectId"`
	Title            string `json:"title"`
	State            string `json:"state"`
	Category         string `json:"category"`
	Fingerprint      string `json:"fingerprint,omitempty"`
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
	// override. MessageKey/Override*/Overridden* are storage fields
	// (json:"-"); the API renders PatternOverride + MatchSource.
	Signature        *SignatureInfo    `json:"signature,omitempty"`
	GeneratedPattern *SignaturePattern `json:"generatedPattern,omitempty"`
	MatchSource      string            `json:"matchSource"` // computed | override
	PatternOverride  *PatternOverride  `json:"patternOverride,omitempty"`
	MessageKey       string            `json:"-"`
	OverrideMessage  string            `json:"-"`
	OverrideTrace    string            `json:"-"`
	OverriddenBy     string            `json:"-"`
	OverriddenAt     *int64            `json:"-"`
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
	ID            string `json:"id"`
	ProjectID     string `json:"projectId"`
	Kind          string `json:"kind"` // fingerprint | scope
	Fingerprint   string `json:"fingerprint,omitempty"`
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
	Confidence  string         `json:"confidence,omitempty"`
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
// table, rebuilt NULLabel in 00006: actor, defect, result, note). Empty
// refs are written as NULL (never ”).
func triageRow(tx *sql.Tx, rebind func(string) string, projectID, defectID, resultID, actor, note string) error {
	return triageSubjectRow(context.Background(), tx, rebind, projectID, defectID, resultID, "", actor, note)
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
	q := `SELECT id, project_id, kind, COALESCE(fingerprint,''), COALESCE(defect_id,''), COALESCE(case_id,''), COALESCE(result_id,''),
		category, state, sample_status, sample_message, sample_trace, COALESCE(confidence,''),
		COALESCE(signature,''), occurrences, first_seen_at, last_seen_at,
		resolved_at, COALESCE(resolved_by,''), COALESCE(anchor_at,0)
		FROM triage_suggestions WHERE ` + w + `
		ORDER BY last_seen_at DESC, id LIMIT ? OFFSET ?`
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(q), append(args, limit, offset)...)
	if err != nil {
		return nil, 0, fmt.Errorf("list suggestions: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []Suggestion
	for rows.Next() {
		var sg Suggestion
		var resolved sql.NullInt64
		var rawSignature string
		var anchor int64
		if err := rows.Scan(&sg.ID, &sg.ProjectID, &sg.Kind, &sg.Fingerprint, &sg.DefectID, &sg.CaseID,
			&sg.ResultID, &sg.Category, &sg.State, &sg.SampleStatus, &sg.SampleMessage, &sg.SampleTrace,
			&sg.Confidence, &rawSignature, &sg.Occurrences, &sg.FirstSeenAt, &sg.LastSeenAt, &resolved, &sg.ResolvedBy, &anchor); err != nil {
			return nil, 0, fmt.Errorf("scan suggestion: %w", err)
		}
		sg.Signature = signatureOf(rawSignature)
		sg.AnchorAt = anchor
		if resolved.Valid {
			v := resolved.Int64
			sg.ResolvedAt = &v
		}
		out = append(out, sg)
	}
	return out, total, rows.Err()
}

// GetSuggestion loads one queue entry. An entry outside the caller's
// visibility boundary is a plain 404 - the boundary never leaks
// existence.
func (s *Service) GetSuggestion(ctx context.Context, project, id string) (*Suggestion, error) {
	var sg Suggestion
	var resolved sql.NullInt64
	var rawSignature string
	q := `SELECT id, project_id, kind, COALESCE(fingerprint,''), COALESCE(defect_id,''), COALESCE(case_id,''), COALESCE(result_id,''),
		category, state, sample_status, sample_message, sample_trace, COALESCE(confidence,''),
		COALESCE(signature,''), occurrences, first_seen_at, last_seen_at,
		resolved_at, COALESCE(resolved_by,''), COALESCE(anchor_at,0)
		FROM triage_suggestions WHERE project_id = ? AND id = ? AND ` + hiddenSuggestionTie
	args := []any{project, id}
	if frag, vargs, aerr := s.visFragment(ctx, project, suggestionTie); aerr != nil {
		return nil, aerr
	} else if frag != "" {
		q += " AND " + frag
		args = append(args, vargs...)
	}
	var anchor int64
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(q), args...).Scan(
		&sg.ID, &sg.ProjectID, &sg.Kind, &sg.Fingerprint, &sg.DefectID, &sg.CaseID, &sg.ResultID,
		&sg.Category, &sg.State, &sg.SampleStatus, &sg.SampleMessage, &sg.SampleTrace,
		&sg.Confidence, &rawSignature, &sg.Occurrences, &sg.FirstSeenAt, &sg.LastSeenAt, &resolved, &sg.ResolvedBy, &anchor)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, notFound("suggestion", id)
	}
	if err != nil {
		return nil, fmt.Errorf("get suggestion: %w", err)
	}
	sg.Signature = signatureOf(rawSignature)
	sg.AnchorAt = anchor
	if resolved.Valid {
		v := resolved.Int64
		sg.ResolvedAt = &v
	}
	return &sg, nil
}

// ConfirmOutcome reports what a confirm did (bulk calls reuse it).
type ConfirmOutcome struct {
	SuggestionID string  `json:"suggestionId"`
	DefectID     string  `json:"defectId"`
	Attached     bool    `json:"attached"` // true = attached to an existing defect instead of creating
	Defect       *Defect `json:"defect,omitempty"`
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
	return s.confirmSuggestion(ctx, actor, project, id, category, title, note, "", nil)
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
	return s.confirmSuggestion(ctx, actor, project, id, category, title, note, "", &ConfirmPattern{Message: messageRe, Trace: traceRe})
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
	return s.confirmSuggestion(ctx, actor, project, id, "", "", note, targetDefectID, nil)
}

func (s *Service) confirmSuggestion(ctx context.Context, actor, project, id, category, title, note, target string, pattern *ConfirmPattern) (*ConfirmOutcome, error) {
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

	out := &ConfirmOutcome{SuggestionID: id}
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
		if _, err := s.attachTx(ctx, tx, seq, d, sg.ResultID, sg.CaseID, sg.ProjectID, testRunOfResult(ctx, tx, s.db.Rebind, sg.ResultID), resultCreatedAtTx(ctx, tx, s.db.Rebind, sg.ResultID), false, actor); err != nil {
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
		if _, err := s.attachTx(ctx, tx, seq, d, sg.ResultID, sg.CaseID, sg.ProjectID, testRunOfResult(ctx, tx, s.db.Rebind, sg.ResultID), resultCreatedAtTx(ctx, tx, s.db.Rebind, sg.ResultID), false, actor); err != nil {
			return nil, err
		}
		if err := s.linkCaseTx(ctx, tx, seq, project, d.ID, sg.CaseID, actor); err != nil {
			return nil, err
		}
		out.Attached, out.DefectID, out.Defect = true, d.ID, d
		if err := s.muteCaseForDefectTx(ctx, tx, project, out.DefectID, sg.CaseID, actor); err != nil {
			return nil, err
		}
	} else {
		if category == "" {
			category = sg.Category
		}
		if title == "" {
			title = defectTitle(sg)
		}
		// Idempotence guard: an active defect with this fingerprint may
		// have appeared since the suggestion opened - attach instead of
		// forking a second defect (over-split beats over-merge, but a
		// duplicate of the SAME fingerprint is never wanted).
		existing, err := s.activeDefectByFingerprintTx(ctx, tx, project, sg.Fingerprint)
		if err != nil {
			return nil, err
		}
		if existing != nil {
			// A pattern never rides the idempotence attach: the duplicate
			// that appeared meanwhile is another human's defect — editing
			// its matching is an explicit later edit on THAT defect, never
			// a side effect of this confirm.
			if pattern != nil {
				return nil, badReq("an active defect with this fingerprint appeared since the suggestion opened; confirm without the pattern, then edit that defect's signature")
			}
			if _, err := s.attachTx(ctx, tx, seq, existing, sg.ResultID, sg.CaseID, sg.ProjectID, testRunOfResult(ctx, tx, s.db.Rebind, sg.ResultID), resultCreatedAtTx(ctx, tx, s.db.Rebind, sg.ResultID), false, actor); err != nil {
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
			// message-tier key + root-cause key alongside the hash.
			cfg := s.fpCfgFor(ctx, tx, project)
			sig := SignatureParts(cfg, sg.SampleStatus, sg.SampleMessage, sg.SampleTrace)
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
			// The confirm-carried pattern (add-confirm-with-pattern): the
			// defect is BORN match_source 'override' with the edited pair —
			// one INSERT, one transaction, no window where the computed
			// fingerprint claims. The abandoned fingerprint is unclaimed
			// from the first moment (the ownership rule).
			matchSource, overriddenBy := MatchComputed, ""
			// the override columns are NOT NULL: the computed path writes
			// the empty pair (their DEFAULT shape), never NULL
			var overrideMsg, overrideTrace any = "", ""
			var overriddenAt any
			if pattern != nil {
				matchSource, overriddenBy = MatchOverride, actor
				overrideMsg, overrideTrace, overriddenAt = pattern.Message, pattern.Trace, now
			}
			// ID grammar (the 4.2 finding class): defects.id is VARCHAR(30)
			// and takes the dfc_-prefixed 26-char ULID body — ids.New()'s
			// 32 hex chars overflow it on Postgres (SQLite ignores lengths).
			d := &Defect{ID: model.NewID(model.PrefixDefect), ProjectID: project, Title: title, State: StateKnown,
				Category: category, Fingerprint: sg.Fingerprint, Message: sg.SampleMessage,
				CreatedBy: actor, CreatedAt: now, UpdatedAt: now, Occurrences: 0,
				Signature: &sig, MatchSource: matchSource}
			if pattern != nil {
				d.OverrideMessage, d.OverrideTrace, d.OverriddenBy = pattern.Message, pattern.Trace, actor
				d.OverriddenAt = &now
				d.PatternOverride = &PatternOverride{Message: pattern.Message, Trace: pattern.Trace,
					UpdatedBy: actor, UpdatedAt: now}
			}
			if _, err := tx.ExecContext(ctx, s.db.Rebind(`INSERT INTO defects (id, project_id, title, state, category, fingerprint, message, signature, message_key, root_cause_key, match_source, override_message, override_trace, overridden_by, overridden_at, introduced_milestone_id, created_by, created_at, updated_at, occurrences)
				 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0)`),
				d.ID, d.ProjectID, d.Title, d.State, d.Category, d.Fingerprint, boundText(d.Message, 2000),
				sigJSON, mk, RootCauseKeyOf(sig), matchSource, overrideMsg, overrideTrace, overriddenBy, overriddenAt,
				introduced, d.CreatedBy, d.CreatedAt, d.UpdatedAt); err != nil {
				return nil, fmt.Errorf("create defect: %w", err)
			}
			if err := emit(tx, s.db.Rebind, seq, EventDefectCreated, project, "", actor, map[string]any{
				"defectId": d.ID, "title": d.Title, "category": d.Category, "state": d.State,
			}); err != nil {
				return nil, err
			}
			if pattern != nil {
				// The override's own event, the same shape applyOverrideTx
				// emits for edits on existing defects — the audit plane can
				// never tell a born-with pattern from a saved one apart by
				// anything but the ordering with the created event.
				if err := emit(tx, s.db.Rebind, seq, EventDefectUpdated, project, "", actor, map[string]any{
					"defectId": d.ID, "change": "pattern-override", "matchSource": MatchOverride,
				}); err != nil {
					return nil, err
				}
				if note == "" {
					note = "confirmed with an edited signature pattern (match_source override)"
				}
			}
			if _, err := s.attachTx(ctx, tx, seq, d, sg.ResultID, sg.CaseID, sg.ProjectID, runID, resultCreatedAtTx(ctx, tx, s.db.Rebind, sg.ResultID), false, actor); err != nil {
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

	// Resolve the suggestion.
	if _, err := tx.ExecContext(ctx, s.db.Rebind(`UPDATE triage_suggestions SET state = ?, resolved_at = ?, resolved_by = ?, updated_at = ?
		 WHERE id = ? AND state = 'open'`), SuggConfirmed, now, actor, now, id); err != nil {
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
	return out, nil
}

// DismissSuggestion closes a suggestion without action.
func (s *Service) DismissSuggestion(ctx context.Context, actor, project, id, note string) error {
	sg, err := s.GetSuggestion(ctx, project, id)
	if err != nil {
		return err
	}
	if sg.State != SuggOpen {
		return conflict("suggestion %s is %s, not open", id, sg.State)
	}
	now := nowMillis()
	res, err := s.db.Write.ExecContext(ctx, s.db.Rebind(`UPDATE triage_suggestions SET state = ?, resolved_at = ?, resolved_by = ?, updated_at = ?
		 WHERE id = ? AND project_id = ? AND state = 'open'`), SuggDismissed, now, actor, now, id, project)
	if err != nil {
		return fmt.Errorf("dismiss suggestion: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return conflict("suggestion %s is no longer open", id)
	}
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if note == "" {
		note = "dismissed"
	}
	if err := triageSubjectRow(ctx, tx, s.db.Rebind, project, sg.DefectID, sg.ResultID, id, actor, note); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	s.auditf(ctx, actor, "suggestion.dismiss", "triage.suggestion:"+id, SuggOpen, SuggDismissed)
	return nil
}

// BulkSuggestions applies one action to many suggestions.
func (s *Service) BulkSuggestions(ctx context.Context, actor, project, action, category, note string, ids []string) (confirmed, dismissed, failed int, err error) {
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
	for _, id := range ids {
		var aerr error
		if action == "confirm" {
			_, aerr = s.ConfirmSuggestion(ctx, actor, project, id, category, "", note)
		} else {
			aerr = s.DismissSuggestion(ctx, actor, project, id, note)
		}
		switch {
		case aerr == nil:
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

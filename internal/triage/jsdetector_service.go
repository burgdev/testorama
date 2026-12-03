package triage

// jsdetector_service.go — THE PORT'S IMPLEMENTATION (openspec
// add-js-detector-runtime, Zone B: the seam where the slice's two halves
// meet). internal/jsdetector names TEN Service verbs; jsacl.go answers
// two (Authorship — the law itself — and, through JSACLRecheckFor, the
// re-check) and service.go the switch (RuntimeEnabled); THIS file
// implements the other EIGHT on *triage.Service, so the server's
// authoring routes (internal/server/routes_detectors.go) consume the
// real domain instead of the unwired fallback:
//
//   - List / Get — the reads, scoped to what the caller could author
//     from the VANTAGE (the org tier, the vantage project's CURRENT
//     space, the vantage project). An unauthorable or out-of-vantage row
//     is simply NOT FOUND (reads never 403: existence is not leakable).
//   - Create — the meta row and its first draft in ONE transaction, the
//     four-part key (org, tier, owner, slug); a duplicate is the port's
//     ConflictError (detector-taken); the owner resolves from the
//     vantage's chain unless ownerId names one inside the org — and an
//     explicit owner is authorized for ITS tier check (the per-owner law).
//   - UpdateMeta / Delete — the soft delete frees the key (the partial
//     unique index reads deleted_at) and the trail survives whole; the
//     active generation retires with the row and its drafts abandon.
//   - Draft — a NEW immutable generation row (a changed script is never
//     an edit); the previous draft abandons (retired-from-draft).
//   - Preview — the window, the two passes and the verdict (below).
//   - Activate — the RE-CHECK (recorded on the generation row), the CAS
//     draft → active with the previous active retired in the same
//     transaction, and the detector.generation.activated outbox row
//     (ORG-stamped: project "", the re-seed obligation in its payload).
//
// THE LAWS EVERY VERB REPEATS (the handler runs them first; the domain
// is the belt, so a hand-built caller gets the same answers):
//
//	THE BLIND 403 — authorship precedes every lookup of a slug or row.
//	THE ORDER — ACL, then the row (404), then the switch (409): a
//	  non-author learns nothing from an OFF deployment.
//
// THE PREVIEW. The window is the vantage project's newest
// jsdetector.PreviewWindow failing results the author can read (the
// hidden seam: hidden results and hidden runs never surface — the
// author is unfiltered by the ACL itself). Each result's input is
// EXACTLY what the consumer hands a detector (JSResultInput), so the
// preview predicts production. The draft runs TWICE through the CPU
// pool's preview lane: the ordered pass, then a pass over the SAME
// results SHUFFLED (a fixed seed derived from the generation — the
// shuffled pass is reproducible) and RE-CHUNKED: every pass runs in
// jsPreviewChunk-sized jobs, but the second pass's chunk boundaries fall
// between different results. A RULING on the chunk SIZE (the spec was
// silent): the same size in both passes — the slot budget is per job, so
// a different size would give the same result a different budget in each
// pass, and a BUDGET difference is not a DETERMINISM difference. The
// shuffled membership alone moves every boundary.
//
// THE VERDICT compares only results that answered LAWFULLY in both
// passes (a key, or the lawful decline); a result that errored in either
// pass (a budget breach, a script error) cannot be compared and is
// skipped — never reported as a mismatch. A disagreement answers the
// Preview with Mismatched set (the two keys and the result id): the
// handler renders the 422. A pure script agrees byte-for-byte; the
// engine's purity layer makes an impure one THROW instead (a script
// error on every result — the author's pointer, recorded by the domain's
// audit row), so the verdict is the belt under the purity law.
//
// THE COUNTS compare the ordered pass against the BASELINE — the current
// active generation's keys on the same window (its code runs once more,
// ordered; "baseline": "active"), or, before any activation, each
// result's own singleton ("baseline": "none"). A result MERGES when its
// key group takes in a result the baseline kept apart, and SPLITS when
// its baseline group holds a result its key parted from.
//
// THE RATE LIMIT: ONE preview per org at a time. The whole two-pass
// preview holds the org's slot (jsPreviewEnter) — a second request
// answers the port's RateLimitedError BEFORE anything executes; the
// pool's per-job reservation underneath is the belt, mapped to the same
// error when it trips.
//
// THE BREAKER: a preview runs under THE DRAFT BREAKER KEY (org,
// `draft:<row id>`) — the landed ruling (jsrun.go), CORRECTED by the
// opus review: the spec's `draft:<slug>` rested on "no row id before the
// first activation", but Create MINTS the row, so the id exists for every
// preview — and two detectors sharing a slug (js:p.flaky in two
// projects, js:s.flaky beside them) break under their own circuits. An
// open circuit refuses the preview (409 detector_breaker_open). The
// outcome folds ONCE PER PREVIEW (a preview is one "batch"): a slot-budget
// breach or a sandbox failure counts, a pure SCRIPT error does not (the
// author's iteration loop — a throwing script costs microseconds and the
// rate limit bounds it). A RULING (the spec was silent): counting every
// script error would lock an iterating author out for the cooldown
// behind the same draft key.
//
// THE RESEED COUNT: the projects the ROW reaches — every project of the
// org whose EFFECTIVE enabled list names the detector's type (the org
// tier), the owner space's members alone (the space tier), the owner
// project alone (the project tier) — the planes resolved per candidate
// as the seed job will. The seed obligation the admins are told about.
// The seed marker itself needs no write here: the landed seed job already
// stales on the active generations' hash and on the marker's fp_gen leg.

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	dbqueries "github.com/burgdev/testorama/internal/db/queries"
	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/jsdetector"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/script"
)

// The port is implemented by the service (compile-time: the ten verbs
// exist on *triage.Service — two in jsacl.go, one in service.go, the
// rest here).
var _ jsdetector.Service = (*Service)(nil)

const (
	// jsPreviewChunk is one preview job's results (every pass, both
	// halves of the verdict): small enough that a lawful script gets
	// the slot's whole budget per result, large enough that a window is
	// a handful of jobs.
	jsPreviewChunk = 50
	// jsPreviewSampleCap / jsPreviewItemCap bound the diff view: the
	// groups per pass, and the member result ids a group shows.
	jsPreviewSampleCap = 25
	jsPreviewItemCap   = 5
	// jsCodeHashPrefixLen is the codeGen's short form (the trail's
	// reading; the composite fp_gen carries the whole hash).
	jsCodeHashPrefixLen = 8
	// jsMaxNameBytes caps the display name.
	jsMaxNameBytes = 200
	// jsPreviewWindowName is the Preview's window label.
	jsPreviewWindowName = "last-200-failing"
)

// --- the store surface --------------------------------------------------------------

// jsQueries answers the sqlc surface over the read pool.
func (s *Service) jsQueries() *dbqueries.Queries {
	return dbqueries.NewRebind(s.db.Read, s.db.Rebind)
}

// jsTxQ adapts a transaction to the sqlc surface with the dialect's
// rebind (the immutable trail's writes run only through the surface —
// never hand SQL naming a content column).
type jsTxQ struct {
	tx     *sql.Tx
	rebind func(string) string
}

func (t jsTxQ) ExecContext(ctx context.Context, q string, args ...any) (sql.Result, error) {
	return t.tx.ExecContext(ctx, t.rebind(q), args...)
}

func (t jsTxQ) PrepareContext(ctx context.Context, q string) (*sql.Stmt, error) {
	return t.tx.PrepareContext(ctx, t.rebind(q))
}

func (t jsTxQ) QueryContext(ctx context.Context, q string, args ...any) (*sql.Rows, error) {
	return t.tx.QueryContext(ctx, t.rebind(q), args...)
}

func (t jsTxQ) QueryRowContext(ctx context.Context, q string, args ...any) *sql.Row {
	return t.tx.QueryRowContext(ctx, t.rebind(q), args...)
}

// jsCodeHash is codeGen: hex(sha256(code)).
func jsCodeHash(code string) string {
	sum := sha256.Sum256([]byte(code))
	return hex.EncodeToString(sum[:])
}

// jsCodeHashPrefix is the codeGen's short form.
func jsCodeHashPrefix(hash string) string {
	if len(hash) > jsCodeHashPrefixLen {
		return hash[:jsCodeHashPrefixLen]
	}
	return hash
}

// jsIsUniqueViolation names the four-part key's collision on either
// dialect (a raced create).
func jsIsUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "UNIQUE constraint") || strings.Contains(msg, "duplicate key value")
}

// jsTouchRow moves a registry row's updated_at inside the caller's
// transaction. The lifecycle writes that name only GENERATION rows — a
// draft, an activation — still change what the ROW shows (its draft
// handle; the generation production keys under): without the touch the
// listing's "last update" stayed at the create time through every
// activation. The meta form and the delete stamp theirs in their own
// statements (the sqlc surface); this is the same stamp for the two
// transactions that hold no row write of their own. ONLY updated_at
// moves: the table stores no updated_by column (00059) — who acted is
// on the generation rows (created_by, activated_by).
func (s *Service) jsTouchRow(ctx context.Context, tx *sql.Tx, org, id string, now int64) error {
	if _, err := tx.ExecContext(ctx, s.db.Rebind(
		`UPDATE js_detectors SET updated_at = ? WHERE org_id = ? AND id = ? AND deleted_at IS NULL`), now, org, id); err != nil {
		return fmt.Errorf("JS detector touch %s: %w", id, err)
	}
	return nil
}

// --- the shared prelude: the row, the vantage, the tier ----------------------------

// jsLive answers one LIVE row of the org (ErrNotFound otherwise).
func (s *Service) jsLive(ctx context.Context, org, id string) (dbqueries.JsDetector, error) {
	row, err := s.jsQueries().GetJSDetector(ctx, org, id)
	if errors.Is(err, sql.ErrNoRows) {
		return dbqueries.JsDetector{}, jsdetector.ErrNotFound
	}
	if err != nil {
		return dbqueries.JsDetector{}, fmt.Errorf("JS detector read %s: %w", id, err)
	}
	return row, nil
}

// jsRefusal audits a tier refusal (who, tier — never the slug) and
// answers the port's blind 403.
func (s *Service) jsRefusal(ctx context.Context, v jsdetector.Vantage, tier, why string) *jsdetector.ForbiddenError {
	s.auditf(ctx, v.Actor, "detector.authorship.refused", "js-tier:"+tier, nil, map[string]any{
		"userId": v.UserID, "tier": tier, "requirement": jsdetector.Requirement(tier), "reason": why})
	return &jsdetector.ForbiddenError{Actor: v.Actor, Tier: tier, Requirement: jsdetector.Requirement(tier)}
}

// jsTierRefusal answers the TIER's 403 for a stored row the caller may
// not author at that tier (the handler ran the probe first; a hand-built
// caller gets the same refusal here).
func (s *Service) jsTierRefusal(ctx context.Context, v jsdetector.Vantage, row dbqueries.JsDetector) *jsdetector.ForbiddenError {
	return s.jsRefusal(ctx, v, row.Tier, "the no-standing-filter law")
}

// jsRowInVantage reports whether a row belongs to the vantage's tiers:
// the org tier (every project of the org), the space tier (the vantage
// project's CURRENT space), the project tier (the vantage project).
func jsRowInVantage(row dbqueries.JsDetector, v jsdetector.Vantage, space string) bool {
	switch row.Tier {
	case jsdetector.TierOrg:
		return row.OwnerID == v.OrgID
	case jsdetector.TierSpace:
		return space != "" && row.OwnerID == space
	case jsdetector.TierProject:
		return row.OwnerID == v.ProjectID
	}
	return false
}

// jsReadable is the reads' gate: the caller's authorship resolved, the
// row in the vantage AND authorable at its tier. An unauthorable or
// out-of-vantage row is simply not found (reads never 403).
func (s *Service) jsReadable(ctx context.Context, v jsdetector.Vantage, row dbqueries.JsDetector) (jsdetector.Capabilities, bool, error) {
	caps, err := s.Authorship(ctx, v)
	if err != nil {
		return jsdetector.Capabilities{}, false, err
	}
	if !caps.Has(row.Tier) {
		return caps, false, nil
	}
	var space string
	if caps.Space {
		space = s.spaceOfProject(ctx, v.OrgID, v.ProjectID)
	}
	return caps, jsRowInVantage(row, v, space), nil
}

// jsAuthorable is the writes' gate: the row in the vantage and the
// caller holding the tier. forbidden answers the TIER's 403 when the
// caller lacks it; ok=false with no refusal means the row is simply not
// this vantage's (a project-tier row of another project — addressed
// through its OWN project, the ruling): the caller answers ErrNotFound.
// A store failure of the law propagates (fail closed, never a 403).
func (s *Service) jsAuthorable(ctx context.Context, v jsdetector.Vantage, row dbqueries.JsDetector) (caps jsdetector.Capabilities, ok bool, forbidden *jsdetector.ForbiddenError, err error) {
	caps, err = s.Authorship(ctx, v)
	if err != nil {
		return caps, false, nil, err
	}
	if !caps.Has(row.Tier) {
		return caps, false, s.jsTierRefusal(ctx, v, row), nil
	}
	space := ""
	if caps.Space {
		space = s.spaceOfProject(ctx, v.OrgID, v.ProjectID)
	}
	return caps, jsRowInVantage(row, v, space), nil, nil
}

// jsWriteGate is the writes' shared prelude: the live row, then the
// vantage (an out-of-vantage row is not found), then the tier (the
// blind 403). The handler runs the same law first; this is the belt.
func (s *Service) jsWriteGate(ctx context.Context, v jsdetector.Vantage, id string) (dbqueries.JsDetector, error) {
	row, err := s.jsLive(ctx, v.OrgID, id)
	if err != nil {
		return row, err
	}
	_, ok, forbidden, err := s.jsAuthorable(ctx, v, row)
	switch {
	case err != nil:
		return row, err
	case forbidden != nil:
		return row, forbidden // the caller lacks the tier: the tier's 403
	case !ok:
		return row, jsdetector.ErrNotFound // this vantage's to address? no — its OWN project's
	}
	return row, nil
}

// jsHandles is one registry row's live generation handles — the listing's
// SECOND BATCHED READ (one query for the whole page; never a detail read
// per row). activeHash is the active generation's code hash (codeGen),
// "" when none is active.
type jsHandles struct {
	active, activeHash, draft string
}

// jsGenerationHandles answers the org's live handles: the active and
// the (newest) draft generation id per detector row, with the active
// generation's code hash — the row's ActiveCodeHash, what production
// keys under right now. Only lifecycle columns and the hash cross this
// read, never the code: the stored bytes are the detail's (the
// editor's read).
func (s *Service) jsGenerationHandles(ctx context.Context, org string) (map[string]jsHandles, error) {
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT detector_id, id, state, code_hash FROM js_detector_generations
		 WHERE org_id = ? AND state IN ('active', 'draft')
		 ORDER BY created_at, id`), org)
	if err != nil {
		return nil, fmt.Errorf("JS detector generation handles: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := map[string]jsHandles{}
	for rows.Next() {
		var det, id, state, hash string
		if err := rows.Scan(&det, &id, &state, &hash); err != nil {
			return nil, err
		}
		h := out[det]
		if state == jsdetector.StateActive {
			h.active, h.activeHash = id, hash
		} else {
			h.draft = id // the trail is oldest first: the last draft is the newest
		}
		out[det] = h
	}
	return out, rows.Err()
}

// jsStampActive names the ACTIVE generation on a row's wire shape: its
// code hash and the engine that keys under it — the composite fp_gen's
// two first segments (c<codeGen>.e<engineVer>). Both stay absent when
// nothing is active: a draft-only row keys nothing, so it claims no
// identity.
func jsStampActive(d *jsdetector.Detector, active, codeHash string) {
	if active == "" {
		return
	}
	d.ActiveCodeHash = codeHash
	d.EngineVersion = JSEngineVersion
}

// jsStampHandles pins a row's live handles and its active identity.
func jsStampHandles(d *jsdetector.Detector, h jsHandles) {
	d.ActiveGenerationID, d.DraftGenerationID = h.active, h.draft
	jsStampActive(d, h.active, h.activeHash)
}

// --- the wire shapes ----------------------------------------------------------------

// jsDetectorOf renders one registry row as the port's Detector.
func jsDetectorOf(r dbqueries.JsDetector, active, draft string) jsdetector.Detector {
	return jsdetector.Detector{
		ID: r.ID, Tier: r.Tier, OwnerID: r.OwnerID,
		Type: jsdetector.TypeName(r.Tier, r.Slug), Slug: r.Slug,
		Name: r.Name, Description: r.Description, ConfigSchema: r.ConfigSchema,
		ActiveGenerationID: active, DraftGenerationID: draft,
		CreatedBy: r.CreatedBy, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
	}
}

// jsGenerationOf renders one trail row as the port's Generation (the
// stored code as untrusted text — the editor's read).
func jsGenerationOf(g dbqueries.JsDetectorGeneration) jsdetector.Generation {
	out := jsdetector.Generation{
		ID: g.ID, CodeHash: g.CodeHash, CodeHashPrefix: jsCodeHashPrefix(g.CodeHash),
		State: g.State, CreatedBy: g.CreatedBy, CreatedAt: g.CreatedAt,
		ActivatedBy: g.ActivatedBy, RetiredBy: g.RetiredBy,
		Code: g.Code, CodeBytes: len(g.Code),
	}
	if g.ActivatedAt != nil {
		out.ActivatedAt = *g.ActivatedAt
	}
	if g.RetiredAt != nil {
		out.RetiredAt = *g.RetiredAt
	}
	if g.AclRecheckJson != "" && json.Valid([]byte(g.AclRecheckJson)) {
		out.ACLRecheck = json.RawMessage(g.AclRecheckJson)
	}
	return out
}

// --- List / Get ----------------------------------------------------------------------

// jsListRows is the listing pipeline List and Candidates share: the org's
// live rows (one query), the caller's keep filter, THE PLANE ORDER and
// the batched generation handles — one read per page, never a detail
// read per row.
func (s *Service) jsListRows(ctx context.Context, v jsdetector.Vantage, keep func(dbqueries.JsDetector) bool) ([]jsdetector.Detector, error) {
	rows, err := s.jsQueries().ListJSDetectors(ctx, v.OrgID)
	if err != nil {
		return nil, fmt.Errorf("JS detector list: %w", err)
	}
	out := []jsdetector.Detector{}
	for _, r := range rows {
		if keep(r) {
			out = append(out, jsDetectorOf(r, "", ""))
		}
	}
	if len(out) == 0 {
		return out, nil
	}
	// THE PLANE ORDER (outermost first — jsdetector.Tiers), then the slug:
	// the listing is the GUI's tier picker, not sqlc's alphabetical tier.
	sort.Slice(out, func(a, b int) bool {
		if out[a].Tier != out[b].Tier {
			return slices.Index(jsdetector.Tiers, out[a].Tier) < slices.Index(jsdetector.Tiers, out[b].Tier)
		}
		if out[a].OwnerID != out[b].OwnerID {
			return out[a].OwnerID < out[b].OwnerID
		}
		return out[a].Slug < out[b].Slug
	})
	handles, err := s.jsGenerationHandles(ctx, v.OrgID)
	if err != nil {
		return nil, err
	}
	for i := range out {
		jsStampHandles(&out[i], handles[out[i].ID])
	}
	return out, nil
}

// List answers the detectors the caller could author from the vantage:
// the org tier (js:g.), the vantage project's current space tier (js:s.)
// and the vantage project's own tier (js:p.) — one tier when tier is
// non-empty. Rows carry their active and draft generation handles.
func (s *Service) List(ctx context.Context, v jsdetector.Vantage, tier string) ([]jsdetector.Detector, error) {
	if tier != "" && !jsdetector.ValidTier(tier) {
		return nil, &jsdetector.InvalidError{Field: "tier", Message: "tier must be one of org, space, project"}
	}
	caps, err := s.Authorship(ctx, v)
	if err != nil {
		return nil, err
	}
	// the space resolves only when the caller holds the space tier —
	// once per listing, never per row
	space := ""
	if caps.Space {
		space = s.spaceOfProject(ctx, v.OrgID, v.ProjectID)
	}
	return s.jsListRows(ctx, v, func(r dbqueries.JsDetector) bool {
		return (tier == "" || r.Tier == tier) && caps.Has(r.Tier) && jsRowInVantage(r, v, space)
	})
}

// Candidates answers every LIVE detectors row the PLANE may name from
// the vantage — the detection policy editor's candidates read (openspec
// add-policy-picker, design D5): THE ONE DETECTOR READ OUTSIDE THE
// AUTHORSHIP FILTER. List answers the tiers the CALLER may author; this
// answers the tiers the PLANE may name — a project maintainer who holds
// neither the space nor the org tier receives the org's js:g.*, the
// vantage project's CURRENT space js:s.* and the project's own js:p.*,
// because the project plane's grammar names all three. METADATA ONLY
// (the PolicyCandidate shape: no code, no config schema text, no
// generations trail) — the save-time hook stays the existence oracle for
// every writer (CheckJSPolicy → jsLiveRow). The rows ride the List
// query, the List order and the same batched generation handles; the
// space is the vantage project's CURRENT space whatever the caller may
// author. nameable is the plane grammar's answer AND vantage membership
// (at the project plane every listed row is nameable — the flag is the
// generic row law for the planes that follow). This change serves the
// project plane only (the owner's loop: "add it to THIS project"): an
// absent plane reads as project, any other plane is the InvalidError on
// "plane" — the honest 400, never an empty list in place of a refusal.
func (s *Service) Candidates(ctx context.Context, v jsdetector.Vantage, plane string) ([]jsdetector.PolicyCandidate, error) {
	if plane == "" {
		plane = string(PolicyPlaneProject) // the only served plane
	}
	if PolicyPlane(plane) != PolicyPlaneProject {
		return nil, &jsdetector.InvalidError{Field: "plane", Message: fmt.Sprintf(
			"plane=%s is not served here: this read answers the project plane only (%s); the space and org planes get their editors in a later change",
			plane, jsPlaneVocabulary(PolicyPlaneProject))}
	}
	allowed := jsPlaneTiers(PolicyPlaneProject)
	space := s.spaceOfProject(ctx, v.OrgID, v.ProjectID)
	rows, err := s.jsListRows(ctx, v, func(r dbqueries.JsDetector) bool {
		return jsRowInVantage(r, v, space) // vantage membership — never the authorship
	})
	if err != nil {
		return nil, err
	}
	out := make([]jsdetector.PolicyCandidate, 0, len(rows))
	for _, d := range rows {
		c := jsdetector.PolicyCandidate{
			ID: d.ID, Type: d.Type, Slug: d.Slug, Name: d.Name, Description: d.Description,
			Tier: d.Tier, OwnerID: d.OwnerID,
			ActiveGenerationID: d.ActiveGenerationID, DraftGenerationID: d.DraftGenerationID,
		}
		// vantage membership is the listing's own filter above (a row outside
		// the vantage is ABSENT, never an unnameable row): what remains of
		// "grammar AND membership" is the grammar.
		c.Nameable = jsTierAllowed(allowed, d.Tier)
		if !c.Nameable {
			c.Reason = jsPlaneVocabulary(PolicyPlaneProject)
		}
		out = append(out, c)
	}
	return out, nil
}

// Get answers one detector with its generations trail (oldest first; the
// stored code rides each generation). A row outside the caller's
// authorship or the vantage answers ErrNotFound — no oracle.
func (s *Service) Get(ctx context.Context, v jsdetector.Vantage, id string) (*jsdetector.Detector, error) {
	row, err := s.jsLive(ctx, v.OrgID, id)
	if err != nil {
		return nil, err
	}
	if _, ok, err := s.jsReadable(ctx, v, row); err != nil || !ok {
		if err != nil {
			return nil, err
		}
		return nil, jsdetector.ErrNotFound
	}
	gens, err := s.jsQueries().ListJSDetectorGenerations(ctx, v.OrgID, id)
	if err != nil {
		return nil, fmt.Errorf("JS detector generations %s: %w", id, err)
	}
	return s.jsDetail(row, gens), nil
}

// jsDetail renders the row with its trail and the live handles.
func (s *Service) jsDetail(row dbqueries.JsDetector, gens []dbqueries.JsDetectorGeneration) *jsdetector.Detector {
	out := jsDetectorOf(row, "", "")
	out.Generations = make([]jsdetector.Generation, 0, len(gens))
	for _, g := range gens {
		out.Generations = append(out.Generations, jsGenerationOf(g))
		if g.DetectorID != row.ID {
			continue
		}
		switch g.State {
		case jsdetector.StateActive:
			out.ActiveGenerationID = g.ID
			jsStampActive(&out, g.ID, g.CodeHash)
		case jsdetector.StateDraft:
			out.DraftGenerationID = g.ID // the trail is oldest first: the last draft is the newest
		}
	}
	return &out
}

// --- Create -------------------------------------------------------------------------

// jsValidateCreate is the create body's shape law (the handler's own
// check, repeated: the domain never trusts a hand-built caller).
func jsValidateCreate(in *jsdetector.CreateInput) *jsdetector.InvalidError {
	in.Tier = strings.TrimSpace(in.Tier)
	in.Slug = strings.TrimSpace(in.Slug)
	in.Name = strings.TrimSpace(in.Name)
	in.OwnerID = strings.TrimSpace(in.OwnerID)
	if !jsdetector.ValidTier(in.Tier) {
		return &jsdetector.InvalidError{Field: "tier", Message: "tier must be one of org, space, project"}
	}
	if !jsdetector.ValidSlug(in.Slug) {
		return &jsdetector.InvalidError{Field: "slug", Message: fmt.Sprintf("slug must be a lowercase kebab segment (alphanumeric head, no dots, ≤%d chars)", jsdetector.MaxSlugLen)}
	}
	if in.Name == "" {
		in.Name = in.Slug
	}
	if len(in.Name) > jsMaxNameBytes {
		return &jsdetector.InvalidError{Field: "name", Message: fmt.Sprintf("name must be at most %d bytes", jsMaxNameBytes)}
	}
	if verr := jsValidateCode(in.Code); verr != nil {
		return verr
	}
	if in.ConfigSchema != "" && !json.Valid([]byte(in.ConfigSchema)) {
		return &jsdetector.InvalidError{Field: "configSchema", Message: "configSchema is stored text and must be empty or valid JSON"}
	}
	return nil
}

// jsValidateCode is the code cap: non-empty, ≤ MaxCodeBytes, UTF-8.
func jsValidateCode(code string) *jsdetector.InvalidError {
	if code == "" {
		return &jsdetector.InvalidError{Field: "code", Message: "code is required (the script the generation stores)"}
	}
	if len(code) > jsdetector.MaxCodeBytes {
		return &jsdetector.InvalidError{Field: "code", Message: fmt.Sprintf("code exceeds the %d-byte cap (%d bytes)", int64(jsdetector.MaxCodeBytes), len(code))}
	}
	if !utf8.ValidString(code) {
		return &jsdetector.InvalidError{Field: "code", Message: "code must be valid UTF-8"}
	}
	return nil
}

// jsResolveOwner answers the four-part key's owner for a create: the
// vantage's chain unless ownerId names one (the org tier's owner IS the
// org — an explicit other is a shape refusal). The per-owner authorship
// check follows (AuthorizeJSAuthor) — an unknown or foreign owner fails
// it closed, the same blind 403 as any non-author.
func (s *Service) jsResolveOwner(ctx context.Context, v jsdetector.Vantage, tier, explicit string) (string, *jsdetector.InvalidError) {
	switch tier {
	case jsdetector.TierOrg:
		if explicit != "" && explicit != v.OrgID {
			return "", &jsdetector.InvalidError{Field: "ownerId", Message: "the org tier's owner is the org itself"}
		}
		return v.OrgID, nil
	case jsdetector.TierSpace:
		if explicit != "" {
			return explicit, nil
		}
		return s.spaceOfProject(ctx, v.OrgID, v.ProjectID), nil
	case jsdetector.TierProject:
		if explicit != "" {
			return explicit, nil
		}
		return v.ProjectID, nil
	}
	return "", nil
}

// Create mints the row (meta) and its first draft generation in ONE
// transaction. Authorship precedes every lookup (the blind 403 answers
// the same for a nonexistent slug and a taken one); a taken four-part
// key is the port's ConflictError (detector-taken).
func (s *Service) Create(ctx context.Context, v jsdetector.Vantage, in jsdetector.CreateInput) (*jsdetector.Detector, error) {
	if verr := jsValidateCreate(&in); verr != nil {
		return nil, verr
	}
	caps, err := s.Authorship(ctx, v)
	if err != nil {
		return nil, err
	}
	if !caps.Has(in.Tier) {
		return nil, s.jsRefusal(ctx, v, in.Tier, "the tier is not authorable from this vantage")
	}
	owner, ierr := s.jsResolveOwner(ctx, v, in.Tier, in.OwnerID)
	if ierr != nil {
		return nil, ierr
	}
	if forbidden := s.AuthorizeJSAuthor(ctx, v, in.Tier, owner); forbidden != nil {
		return nil, forbidden
	}
	if !s.jsRuntimeEnabled() {
		return nil, jsdetector.ErrRuntimeOff
	}
	if s.jsKeyTaken(ctx, v.OrgID, in.Tier, owner, in.Slug) {
		return nil, &jsdetector.ConflictError{Code: "detector-taken", Message: "a detector with this slug already exists at that tier"}
	}
	now := nowMillis()
	id := model.NewID(jsdetector.IDPrefix)
	genID := model.NewID(jsdetector.GenerationPrefix)
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	q := dbqueries.New(jsTxQ{tx: tx, rebind: s.db.Rebind})
	if err := q.CreateJSDetector(ctx, dbqueries.CreateJSDetectorParams{
		ID: id, OrgID: v.OrgID, Tier: in.Tier, OwnerID: owner, Slug: in.Slug,
		Name: in.Name, Description: in.Description, ConfigSchema: in.ConfigSchema,
		CreatedBy: v.Actor, CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		if jsIsUniqueViolation(err) { // a raced create lost the key
			return nil, &jsdetector.ConflictError{Code: "detector-taken", Message: "a detector with this slug already exists at that tier"}
		}
		return nil, fmt.Errorf("JS detector create %s: %w", in.Slug, err)
	}
	if err := q.CreateJSDetectorGeneration(ctx, dbqueries.CreateJSDetectorGenerationParams{
		ID: genID, OrgID: v.OrgID, DetectorID: id, Code: in.Code, CodeHash: jsCodeHash(in.Code),
		CreatedBy: v.Actor, CreatedAt: now,
	}); err != nil {
		return nil, fmt.Errorf("JS detector first draft %s: %w", in.Slug, err)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	// No domain audit row here: the authoring actions' audit rows are the
	// HANDLER's (design.md — the domain may add its own only under a
	// different action name: detector.authorship.refused and
	// detector.preview.errors are the domain's).
	return &jsdetector.Detector{
		ID: id, Tier: in.Tier, OwnerID: owner,
		Type: jsdetector.TypeName(in.Tier, in.Slug), Slug: in.Slug,
		Name: in.Name, Description: in.Description, ConfigSchema: in.ConfigSchema,
		DraftGenerationID: genID, CreatedBy: v.Actor, CreatedAt: now, UpdatedAt: now,
	}, nil
}

// jsKeyTaken answers whether the four-part key names a live row.
func (s *Service) jsKeyTaken(ctx context.Context, org, tier, owner, slug string) bool {
	return s.jsLiveRow(ctx, org, tier, owner, slug)
}

// --- UpdateMeta / Delete -------------------------------------------------------------

// jsValidateMeta is the patch body's shape law.
func jsValidateMeta(in jsdetector.MetaInput) *jsdetector.InvalidError {
	if in.Name != nil {
		name := strings.TrimSpace(*in.Name)
		if name == "" {
			return &jsdetector.InvalidError{Field: "name", Message: "name must not be empty"}
		}
		if len(name) > jsMaxNameBytes {
			return &jsdetector.InvalidError{Field: "name", Message: fmt.Sprintf("name must be at most %d bytes", jsMaxNameBytes)}
		}
		*in.Name = name
	}
	if in.ConfigSchema != nil && *in.ConfigSchema != "" && !json.Valid([]byte(*in.ConfigSchema)) {
		return &jsdetector.InvalidError{Field: "configSchema", Message: "configSchema is stored text and must be empty or valid JSON"}
	}
	return nil
}

// UpdateMeta patches name / description / config schema (the slug and
// the tier/owner are the identity and never edit).
func (s *Service) UpdateMeta(ctx context.Context, v jsdetector.Vantage, id string, in jsdetector.MetaInput) (*jsdetector.Detector, error) {
	if verr := jsValidateMeta(in); verr != nil {
		return nil, verr
	}
	row, err := s.jsWriteGate(ctx, v, id)
	if err != nil {
		return nil, err
	}
	name, desc, schema := row.Name, row.Description, row.ConfigSchema
	if in.Name != nil {
		name = *in.Name
	}
	if in.Description != nil {
		desc = *in.Description
	}
	if in.ConfigSchema != nil {
		schema = *in.ConfigSchema
	}
	n, err := s.jsQueries().UpdateJSDetectorMeta(ctx, dbqueries.UpdateJSDetectorMetaParams{
		Name: name, Description: desc, ConfigSchema: schema, UpdatedAt: nowMillis(), OrgID: v.OrgID, ID: id})
	if err != nil {
		return nil, fmt.Errorf("JS detector meta update %s: %w", id, err)
	}
	if n == 0 {
		return nil, jsdetector.ErrNotFound // soft-deleted between the read and the write
	}
	return s.Get(ctx, v, id) // the handler's row is the authoring audit (no domain twin)
}

// Delete soft-deletes: the four-part key frees the moment deleted_at
// stamps, the trail survives whole, the active generation retires with
// the row and its drafts abandon (retired-from-draft — no live draft
// outlives its detector).
func (s *Service) Delete(ctx context.Context, v jsdetector.Vantage, id string) error {
	_, err := s.jsWriteGate(ctx, v, id)
	if err != nil {
		return err
	}
	now := nowMillis()
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	q := dbqueries.New(jsTxQ{tx: tx, rebind: s.db.Rebind})
	n, err := q.SoftDeleteJSDetector(ctx, &now, now, v.OrgID, id)
	if err != nil {
		return fmt.Errorf("JS detector delete %s: %w", id, err)
	}
	if n == 0 {
		return jsdetector.ErrNotFound
	}
	if _, err := q.RetireActiveJSDetectorGeneration(ctx, &now, v.Actor, v.OrgID, id); err != nil {
		return fmt.Errorf("JS detector retire-on-delete %s: %w", id, err)
	}
	if err := s.jsAbandonDrafts(ctx, q, tx, v.OrgID, id, now, v.Actor); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return nil // the handler's row is the authoring audit (no domain twin)
}

// jsAbandonDrafts retires every current draft of one detector (the
// abandon path: draft → retired with no activation stamp). The draft ids
// are read THROUGH THE TRANSACTION, so the at-most-one-live-draft
// invariant holds under a concurrent Draft, not just between requests.
func (s *Service) jsAbandonDrafts(ctx context.Context, q *dbqueries.Queries, tx *sql.Tx, org, id string, now int64, actor string) error {
	rows, err := tx.QueryContext(ctx, s.db.Rebind(
		`SELECT id FROM js_detector_generations WHERE org_id = ? AND detector_id = ? AND state = ? ORDER BY created_at, id`),
		org, id, jsdetector.StateDraft)
	if err != nil {
		return fmt.Errorf("JS detector drafts %s: %w", id, err)
	}
	defer func() { _ = rows.Close() }()
	var drafts []string
	for rows.Next() {
		var draft string
		if err := rows.Scan(&draft); err != nil {
			return err
		}
		drafts = append(drafts, draft)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, draft := range drafts {
		if _, err := q.AbandonJSDetectorDraft(ctx, &now, actor, org, draft); err != nil {
			return fmt.Errorf("JS detector abandon draft %s: %w", draft, err)
		}
	}
	return nil
}

// jsGenerationIDsOfState lists a detector's generation ids in one state.
func (s *Service) jsGenerationIDsOfState(ctx context.Context, org, id, state string) ([]string, error) {
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT id FROM js_detector_generations WHERE org_id = ? AND detector_id = ? AND state = ? ORDER BY created_at, id`),
		org, id, state)
	if err != nil {
		return nil, fmt.Errorf("JS detector generations %s: %w", id, err)
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var gid string
		if err := rows.Scan(&gid); err != nil {
			return nil, err
		}
		out = append(out, gid)
	}
	return out, rows.Err()
}

// --- Draft ---------------------------------------------------------------------------

// Draft mints a NEW generation row (immutable code); the previous draft
// abandons in the same transaction, so a row holds at most one live
// draft — the one Preview and Activate take by default.
func (s *Service) Draft(ctx context.Context, v jsdetector.Vantage, id string, in jsdetector.DraftInput) (*jsdetector.Generation, error) {
	if verr := jsValidateCode(in.Code); verr != nil {
		return nil, verr
	}
	_, err := s.jsWriteGate(ctx, v, id)
	if err != nil {
		return nil, err
	}
	if !s.jsRuntimeEnabled() {
		return nil, jsdetector.ErrRuntimeOff
	}
	now := nowMillis()
	genID := model.NewID(jsdetector.GenerationPrefix)
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	q := dbqueries.New(jsTxQ{tx: tx, rebind: s.db.Rebind})
	if err := s.jsAbandonDrafts(ctx, q, tx, v.OrgID, id, now, v.Actor); err != nil {
		return nil, err
	}
	g := dbqueries.JsDetectorGeneration{ID: genID, OrgID: v.OrgID, DetectorID: id, Code: in.Code,
		CodeHash: jsCodeHash(in.Code), State: jsdetector.StateDraft, CreatedBy: v.Actor, CreatedAt: now}
	if err := q.CreateJSDetectorGeneration(ctx, dbqueries.CreateJSDetectorGenerationParams{
		ID: genID, OrgID: v.OrgID, DetectorID: id, Code: in.Code, CodeHash: g.CodeHash, CreatedBy: v.Actor, CreatedAt: now}); err != nil {
		return nil, fmt.Errorf("JS detector draft %s: %w", id, err)
	}
	// the row's last update moves with its new draft (jsTouchRow)
	if err := s.jsTouchRow(ctx, tx, v.OrgID, id, now); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	out := jsGenerationOf(g)
	return &out, nil // the handler's row is the authoring audit (no domain twin)
}

// --- Preview ------------------------------------------------------------------------

// jsPreviewEnter takes the org's preview slot (false: another preview of
// the org is running).
func (s *Service) jsPreviewEnter(org string) bool {
	s.jsPreviewMu.Lock()
	defer s.jsPreviewMu.Unlock()
	if s.jsPreviewSlots == nil {
		s.jsPreviewSlots = map[string]bool{}
	}
	if s.jsPreviewSlots[org] {
		return false
	}
	s.jsPreviewSlots[org] = true
	return true
}

// jsPreviewLeave releases the org's preview slot.
func (s *Service) jsPreviewLeave(org string) {
	s.jsPreviewMu.Lock()
	delete(s.jsPreviewSlots, org)
	s.jsPreviewMu.Unlock()
}

// jsPreviewRetryAfter is the 429's Retry-After: one job's slot budget
// (the pool's own answer for a refused preview).
func jsPreviewRetryAfter() time.Duration {
	return script.Limits{}.WithDefaults().JobBudget
}

// jsPreviewResult is one row of the preview's window: EXACTLY the fields
// the consumer hands a detector (FingerprintRequest — so the preview
// predicts production) beside the ids a reader links on. A result id
// alone is only citable; every result route hangs off its testrun.
type jsPreviewResult struct {
	FingerprintRequest
	TestrunID string
	CaseID    string
}

// jsPreviewWindow reads the vantage project's newest failing results —
// exactly the text fields the consumer hands a detector, plus each
// one's testrun and case (the sample items' link ids).
func (s *Service) jsPreviewWindow(ctx context.Context, project string, limit int) ([]jsPreviewResult, error) {
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT r.id, r.status, r.message, r.trace, COALESCE(r.stable_key,''), r.testrun_id, r.case_id
		 FROM test_results r
		 JOIN testruns l ON l.id = r.testrun_id
		 WHERE r.project_id = ? AND r.status IN ('failed','broken') AND r.hidden = 0 AND l.hidden = 0
		 ORDER BY r.created_at DESC, r.id DESC
		 LIMIT ?`), project, limit)
	if err != nil {
		return nil, fmt.Errorf("JS detector preview window %s: %w", project, err)
	}
	defer func() { _ = rows.Close() }()
	var out []jsPreviewResult
	for rows.Next() {
		var r jsPreviewResult
		var run, testCase sql.NullString // NOT NULL by schema; a NULL still must not fail an author's preview
		if err := rows.Scan(&r.ResultID, &r.Status, &r.Message, &r.Trace, &r.StableKey, &run, &testCase); err != nil {
			return nil, err
		}
		r.ProjectID, r.TestrunID, r.CaseID = project, run.String, testCase.String
		out = append(out, r)
	}
	return out, rows.Err()
}

// jsPreviewPass is one pass's answers over the window: per window index
// the lawful answer (a key, "" = the lawful decline; absent = the
// result errored), the pass's tallies and its first error's text.
type jsPreviewPass struct {
	keys       map[int]string
	declined   int
	scriptErrs int
	breaches   int
	firstErr   string
	// compile is the DRAFT's verdict when it does not compile — set by
	// the first result that carries it, after which the pass stops: the
	// verdict is the code's, never a result's, so every result of every
	// chunk (and of every pass) answers the same.
	compile *jsdetector.CompileError
}

// jsRunPreviewPass runs one pass: the inputs in the given ORDER through
// the pool's preview lane in jsPreviewChunk-sized jobs. A job-level
// error that is not a budget breach ends the pass (the caller's cancel,
// an unusable sandbox, a rate limit — mapped to the port's error).
func (s *Service) jsRunPreviewPass(ctx context.Context, org, code string, inputs []string, order []int) (*jsPreviewPass, error) {
	run := s.jsRunnerGet() //nolint:contextcheck // the CPU pool is the service's own lifetime, built once here and ended by Service.Close (closeJS, Pool.Close's stop), never by a request; a job's context is Run's own argument, the request's (fix-lint-context, R-LC-4)
	if run == nil {
		return nil, errJSRuntimeUnavailable
	}
	p := &jsPreviewPass{keys: map[int]string{}}
	for base := 0; base < len(order); base += jsPreviewChunk {
		idx := order[base:min(base+jsPreviewChunk, len(order))]
		chunk := make([]string, len(idx))
		for k, i := range idx {
			chunk[k] = inputs[i]
		}
		batch, err := run.Run(ctx, script.Job{Code: code, Inputs: chunk, Class: script.ClassPreview, Org: org})
		if err != nil {
			var limited *script.RateLimitedError
			switch {
			case errors.As(err, &limited):
				return nil, &jsdetector.RateLimitedError{RetryAfter: limited.RetryAfter}
			case errors.Is(err, script.ErrCancelled):
				return nil, err
			case !script.IsBreach(err):
				return nil, err // the sandbox could not run — the caller answers the runtime failure
			}
			// a budget breach: the batch is still returned — the healthy results answered
		}
		if batch == nil {
			return nil, errJSRuntimeUnavailable
		}
		for k, i := range idx {
			if k >= len(batch.Results) {
				break
			}
			r := batch.Results[k]
			switch {
			case r.Err == nil:
				p.keys[i] = r.Key // "" = the lawful decline
				if r.Key == "" {
					p.declined++
				}
			case script.IsBreach(r.Err):
				p.breaches++
			default:
				p.scriptErrs++
				if p.compile == nil {
					p.compile = jsCompileFailure(r.Err)
				}
			}
			if r.Err != nil && p.firstErr == "" {
				p.firstErr = r.Err.Error()
			}
		}
		if p.compile != nil {
			// THE COMPILE VERDICT ends the preview's work: the draft never
			// ran, so no later chunk, no second pass and no baseline can
			// answer anything this one did not.
			return p, nil
		}
	}
	return p, nil
}

// jsCompilePrefix opens the engine's own compile verdict text
// ((*script.CompileError).Error()).
const jsCompilePrefix = "detector does not compile: "

// jsGojaPosition is goja's own position inside an exception text:
// " at <file>:<line>:<col>".
var jsGojaPosition = regexp.MustCompile(` at \S+:(\d+):(\d+)`)

// jsLineColSuffix is the parser's position as the engine's text ENDS
// with it — anchored to the whole tail, because a message may quote a
// position of its own ahead of the real one (a token that IS a
// parenthesis): only the last one, whole, counts.
var jsLineColSuffix = regexp.MustCompile(`^ \(line (\d+), column (\d+)\)$`)

// jsCompileFailure reads the compile verdict off a result's error, or
// answers nil for any other error.
//
// THE WIRE'S ONE FLATTENING. The sandbox reports a draft that does not
// compile as a compile_error whose TEXT is the engine's own
// (*script.CompileError).Error() — "detector does not compile: <message>
// (line L, column C)": the position rides the text, never a field
// (internal/script/protocol.go's result frame carries Kind and Msg
// alone). This is the one reader that unpacks it, and
// TestJSDetectorServiceCompileVerdictReadsTheEngineSpelling pins it to
// the engine's own spelling — a drift on either side fails there, never
// silently inside an author's preview.
//
// THE POSITION'S THREE SOURCES, in order:
//   - the parser's: the " (line L, column C)" suffix (always the last
//     one — a message may quote source);
//   - the compile step's own: goja's CompileAST rejections (a duplicate
//     strict parameter, a bad directive) come back UNPOSITIONED (0:0 —
//     the engine sets no Line/Col on that path) but END their message
//     with goja's " at detector:1:17" — read second;
//   - the first character (1:1): the editor's marker always lands
//     somewhere real, never at 0:0.
func jsCompileFailure(err error) *jsdetector.CompileError {
	var se *script.ScriptError
	if !errors.As(err, &se) || se.Kind != script.KindCompile {
		return nil
	}
	msg := strings.TrimSpace(se.Msg)
	if rest, ok := strings.CutPrefix(msg, jsCompilePrefix); ok {
		msg = strings.TrimSpace(rest)
	}
	line, col := 0, 0
	if i := strings.LastIndex(msg, " (line "); i > 0 {
		if m := jsLineColSuffix.FindStringSubmatch(msg[i:]); m != nil {
			line, col, msg = atoiOr0(m[1]), atoiOr0(m[2]), strings.TrimSpace(msg[:i])
		}
	}
	if line <= 0 || col <= 0 {
		if at := jsGojaPosition.FindAllStringSubmatch(msg, -1); len(at) > 0 {
			line, col = atoiOr0(at[len(at)-1][1]), atoiOr0(at[len(at)-1][2])
		}
	}
	if line <= 0 || col <= 0 {
		line, col = 1, 1
	}
	return &jsdetector.CompileError{Message: msg, Line: line, Column: col}
}

// atoiOr0 parses a decimal position the regexp already digit-checked
// (an overflow answers 0 — the caller's fallback applies).
func atoiOr0(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return n
}

// jsShuffledOrder answers 0..n-1 shuffled under a fixed seed.
func jsShuffledOrder(n int, seed uint64) []int {
	order := make([]int, n)
	for i := range order {
		order[i] = i
	}
	// a FIXED seed is the point: the shuffled pass must be reproducible per generation
	rand.New(rand.NewPCG(seed, seed^0x9E3779B97F4A7C15)).Shuffle(n, func(i, j int) { order[i], order[j] = order[j], order[i] }) //nolint:gosec // reproducible by design // nosemgrep: go.lang.security.audit.crypto.math_random.math-random-used
	return order
}

// jsOrderedOrder answers 0..n-1.
func jsOrderedOrder(n int) []int {
	order := make([]int, n)
	for i := range order {
		order[i] = i
	}
	return order
}

// jsPreviewGroup is one key group of a pass, flagged against the baseline.
type jsPreviewGroup struct {
	key          string
	items        []int // window indices, window order
	merge, split bool
}

// jsGroupKeys groups the lawful non-empty keys of one pass (a decline
// stores no fact and belongs to no group).
func jsGroupKeys(keys map[int]string) map[string][]int {
	groups := map[string][]int{}
	for i := range keys {
		if keys[i] == "" {
			continue
		}
		groups[keys[i]] = append(groups[keys[i]], i)
	}
	for key := range groups {
		slices.Sort(groups[key])
	}
	return groups
}

// jsFlagGroups compares one pass's groups against the baseline keys
// (per window index; absent = no comparable baseline answer — with
// baseline "none" every result is its own singleton). A result MERGES
// when its group takes in a result the baseline kept apart, and SPLITS
// when its baseline group holds a result its key parted from. Answers
// the flagged groups and the two counts.
func jsFlagGroups(keys, base map[int]string) ([]jsPreviewGroup, int, int) {
	byBase := jsGroupKeys(base)
	mergeOf, splitOf := map[int]bool{}, map[int]bool{}
	for _, items := range jsGroupKeys(keys) {
		for _, i := range items {
			bi, okI := base[i]
			if !okI {
				continue
			}
			for _, j := range items {
				if j == i {
					continue
				}
				if bj, okJ := base[j]; okJ && bj != bi {
					mergeOf[i] = true // joined a result the baseline kept apart
				}
			}
			for _, j := range byBase[bi] {
				if j != i {
					if kj, okJ := keys[j]; okJ && kj != keys[i] {
						splitOf[i] = true // a result the baseline kept together parted
					}
				}
			}
		}
	}
	var out []jsPreviewGroup
	mergeCount, splitCount := 0, 0
	for key, items := range jsGroupKeys(keys) {
		g := jsPreviewGroup{key: key, items: items}
		for _, i := range items {
			if mergeOf[i] {
				g.merge = true
				mergeCount++
			}
			if splitOf[i] {
				g.split = true
				splitCount++
			}
		}
		if len(items) > 1 || g.merge || g.split {
			out = append(out, g)
		}
	}
	sort.Slice(out, func(a, b int) bool {
		if len(out[a].items) != len(out[b].items) {
			return len(out[a].items) > len(out[b].items)
		}
		return out[a].key < out[b].key
	})
	return out, mergeCount, splitCount
}

// jsSamples renders a pass's flagged groups as the wire's sample groups:
// each member with the ids a reader links on.
func jsSamples(groups []jsPreviewGroup, pass string, win []jsPreviewResult) []jsdetector.SampleGroup {
	out := make([]jsdetector.SampleGroup, 0, min(len(groups), jsPreviewSampleCap))
	for _, g := range groups {
		if len(out) == jsPreviewSampleCap {
			break
		}
		items := make([]jsdetector.SampleItem, 0, min(len(g.items), jsPreviewItemCap))
		for _, i := range g.items {
			if len(items) == jsPreviewItemCap {
				break
			}
			items = append(items, jsdetector.SampleItem{ResultID: win[i].ResultID, TestrunID: win[i].TestrunID, CaseID: win[i].CaseID})
		}
		out = append(out, jsdetector.SampleGroup{Key: g.key, Count: len(g.items), Pass: pass, Merge: g.merge, Split: g.split, Items: items})
	}
	return out
}

// jsSingletonBaseline is the "none" baseline: every result its own group.
func jsSingletonBaseline(keys map[int]string) map[int]string {
	base := make(map[int]string, len(keys))
	for i := range keys {
		base[i] = fmt.Sprintf("#%d", i)
	}
	return base
}

// jsPreviewGeneration resolves the handle: the named generation (which
// must be this detector's and a draft) or the newest draft.
func (s *Service) jsPreviewGeneration(ctx context.Context, org, id, handle string) (dbqueries.JsDetectorGeneration, error) {
	q := s.jsQueries()
	if handle == "" {
		drafts, err := s.jsGenerationIDsOfState(ctx, org, id, jsdetector.StateDraft)
		if err != nil {
			return dbqueries.JsDetectorGeneration{}, err
		}
		if len(drafts) == 0 {
			return dbqueries.JsDetectorGeneration{}, &jsdetector.ConflictError{Code: "detector-has-no-draft", Message: "the detector has no draft generation — draft one first"}
		}
		handle = drafts[len(drafts)-1]
	}
	g, err := q.GetJSDetectorGeneration(ctx, org, handle)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && g.DetectorID != id) {
		return dbqueries.JsDetectorGeneration{}, &jsdetector.ConflictError{Code: "generation-not-found", Message: "no such generation of this detector"}
	}
	if err != nil {
		return dbqueries.JsDetectorGeneration{}, fmt.Errorf("JS detector generation %s: %w", handle, err)
	}
	if g.State != jsdetector.StateDraft {
		return dbqueries.JsDetectorGeneration{}, &jsdetector.ConflictError{Code: "generation-not-draft", Message: "the generation is not a draft"}
	}
	return g, nil
}

// jsRuntimeFailure is the preview's answer when the sandbox could not
// run at all (no pool, a dead worker, a broken wire): an honest 503.
func jsRuntimeFailure(err error) error {
	return &ingest.APIError{Status: 503, Code: "js_runtime_unavailable",
		Message:  "the JS detector runtime could not run the preview: " + err.Error(),
		Guidance: "the runtime's CPU pool starts sandbox workers on first use — check triage.detector_cpu_slots and the server log for the worker's own last words"}
}

// Preview runs the draft over the vantage project's newest
// jsdetector.PreviewWindow failing results: the ordered pass, the
// shuffled second pass, the counts against the baseline and the
// verdict (the file's header: the rulings). One preview per org runs at
// a time; a refused second one answers the port's RateLimitedError
// before anything executes.
func (s *Service) Preview(ctx context.Context, v jsdetector.Vantage, id string, in jsdetector.PreviewInput) (*jsdetector.Preview, error) {
	row, err := s.jsWriteGate(ctx, v, id)
	if err != nil {
		return nil, err
	}
	if !s.jsRuntimeEnabled() {
		return nil, jsdetector.ErrRuntimeOff
	}
	gen, err := s.jsPreviewGeneration(ctx, v.OrgID, id, in.GenerationID)
	if err != nil {
		return nil, err
	}
	win, err := s.jsPreviewWindow(ctx, v.ProjectID, jsdetector.PreviewWindow)
	if err != nil {
		return nil, err
	}
	pv := &jsdetector.Preview{DetectorID: id, GenerationID: gen.ID, ProjectID: v.ProjectID,
		N: len(win), Window: jsPreviewWindowName, Baseline: "none", Samples: []jsdetector.SampleGroup{}}
	if len(win) == 0 {
		return pv, nil // nothing to run against: the honest empty answer
	}
	// THE RATE LIMIT — before anything executes.
	if !s.jsPreviewEnter(v.OrgID) {
		return nil, &jsdetector.RateLimitedError{RetryAfter: jsPreviewRetryAfter()}
	}
	defer s.jsPreviewLeave(v.OrgID)
	// THE BREAKER: the draft key's circuit — the ROW's (Create minted it;
	// a shared slug is another row's circuit) — checked once per preview.
	producer := jsDraftBreakerKey(row.ID)
	if s.breakerBlocks(ctx, s.db.Read, v.OrgID, producer) {
		return nil, &jsdetector.ConflictError{Code: "detector_breaker_open",
			Message: fmt.Sprintf("the preview breaker for this detector is open (its last %d previews breached the CPU budget) — it re-enters after the cooldown or an operator's reset", s.cfg.DetectorBreakerThreshold)}
	}
	inputs := make([]string, len(win))
	for i := range win {
		inputs[i] = JSResultInput(win[i].FingerprintRequest)
	}
	sum := sha256.Sum256([]byte(gen.ID))
	seed := binary.BigEndian.Uint64(sum[:8])
	ordered, err := s.jsRunPreviewPass(ctx, v.OrgID, gen.Code, inputs, jsOrderedOrder(len(inputs)))
	if err != nil {
		return nil, s.jsPreviewFailure(ctx, v.OrgID, producer, err)
	}
	// THE TALLY IS THE ORDERED PASS'S (the pass the counts and the
	// samples read): every window result ended one of three ways — a
	// key, a lawful decline, an error — and the two the wire names are
	// what make a silent preview readable (n = keyed + ErrorCount +
	// DeclinedCount). The shuffled pass is the determinism check only.
	pv.ErrorCount, pv.DeclinedCount, pv.FirstError = ordered.scriptErrs+ordered.breaches, ordered.declined, ordered.firstErr
	if ce := ordered.compile; ce != nil {
		// THE DRAFT DOES NOT COMPILE. Nothing ran: the verdict is the code's,
		// never a result's, so every result of the window errored and no
		// second pass, baseline or count can say more — the answer says so
		// instead of a bare 200 with zero counts. A compile error is a
		// SCRIPT error, never the breaker's (the header's ruling: the
		// author's iteration loop); the author's pointer is still audited.
		pv.CompileError, pv.ErrorCount = ce, len(win)
		s.breakerRecord(ctx, []string{v.OrgID}, producer, fpOutcomeOK)
		s.auditf(ctx, v.Actor, "detector.preview.errors", "detector:"+id, nil, map[string]any{
			"generationId": gen.ID, "scriptErrors": len(win), "budgetBreaches": 0, "firstError": ordered.firstErr})
		return pv, nil
	}
	shuffled, err := s.jsRunPreviewPass(ctx, v.OrgID, gen.Code, inputs, jsShuffledOrder(len(inputs), seed))
	if err != nil {
		return nil, s.jsPreviewFailure(ctx, v.OrgID, producer, err)
	}
	// THE BASELINE: the active generation's keys on the same window.
	base := jsSingletonBaseline(ordered.keys)
	if active, aerr := s.jsQueries().GetActiveJSDetectorGeneration(ctx, v.OrgID, id); aerr == nil && active.ID != gen.ID {
		bp, berr := s.jsRunPreviewPass(ctx, v.OrgID, active.Code, inputs, jsOrderedOrder(len(inputs)))
		if berr != nil {
			return nil, s.jsPreviewFailure(ctx, v.OrgID, producer, berr)
		}
		base, pv.Baseline = bp.keys, "active"
	} else if aerr != nil && !errors.Is(aerr, sql.ErrNoRows) {
		return nil, fmt.Errorf("JS detector preview baseline %s: %w", id, aerr)
	}
	// THE VERDICT: lawful answers only; the first disagreement is the report.
	for i := range win {
		ko, okO := ordered.keys[i]
		ks, okS := shuffled.keys[i]
		if !okO || !okS {
			continue // errored in a pass: not comparable, never a mismatch
		}
		if ko != ks {
			pv.Mismatch = &jsdetector.Mismatch{ResultID: win[i].ResultID, TestrunID: win[i].TestrunID, CaseID: win[i].CaseID,
				OrderedKey: ko, ShuffledKey: ks,
				Detail: "the script's answer depends on the batch — key(result) must be a pure function of the result (no batch position, no accumulated state, no clock or randomness)"}
			pv.Mismatched = true
			break
		}
	}
	// THE COUNTS + THE SAMPLES of both passes, against the baseline.
	og, mergeCount, splitCount := jsFlagGroups(ordered.keys, base)
	pv.MergeCount, pv.SplitCount = mergeCount, splitCount
	sg, _, _ := jsFlagGroups(shuffled.keys, base)
	pv.Samples = append(jsSamples(og, "ordered", win), jsSamples(sg, "shuffled", win)...)
	// THE OUTCOME folds once per preview: a breach or a sandbox failure
	// counts, a script error does not (the header's ruling).
	switch {
	case ordered.breaches+shuffled.breaches > 0:
		s.breakerRecord(ctx, []string{v.OrgID}, producer, fpOutcomeBudget)
	default:
		s.breakerRecord(ctx, []string{v.OrgID}, producer, fpOutcomeOK)
	}
	if n := ordered.scriptErrs + shuffled.scriptErrs + ordered.breaches + shuffled.breaches; n > 0 {
		// the author's pointer: results missing from the report, and why
		s.auditf(ctx, v.Actor, "detector.preview.errors", "detector:"+id, nil, map[string]any{
			"generationId": gen.ID, "scriptErrors": ordered.scriptErrs + shuffled.scriptErrs,
			"budgetBreaches": ordered.breaches + shuffled.breaches, "firstError": ordered.firstErr})
	}
	return pv, nil
}

// jsPreviewFailure folds a preview that could not finish and answers the
// honest 503. The port's own errors pass through untouched (a rate limit
// the pool answered underneath, a refusal); a caller's withdraw is
// nobody's outcome; anything else (no pool, a dead worker, a broken
// wire) folds ONE error under the draft key (jsrun.go's jsDidNotRun is
// not this path's — a preview renders its own verdicts).
func (s *Service) jsPreviewFailure(ctx context.Context, org, producer string, err error) error {
	var limited *jsdetector.RateLimitedError
	if errors.As(err, &limited) {
		return err
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) || errors.Is(err, script.ErrCancelled) {
		return err // the caller went away: no outcome, no 503 to render
	}
	s.breakerRecord(ctx, []string{org}, producer, fpOutcomeError)
	return jsRuntimeFailure(err)
}

// --- Activate -----------------------------------------------------------------------

// jsReseedProjects counts the projects the ROW reaches — the seed
// obligation the activation tells the admins about: the org tier, every
// project of the org whose EFFECTIVE enabled list names the type; the
// space tier, the owner space's MEMBERS alone; the project tier, the
// owner project ALONE (the opus review's LOW: a sibling project spelling
// the same slug resolves it to its OWN row and an ungrouped one to none —
// the seed job re-derives under the activated row for the row's reach
// only). The candidates are the projects whose own, their space's, the
// org's or the instance plane mentions the name (one indexed LIKE each),
// narrowed to the row's reach in the same read; the planes are then
// resolved per candidate as the seed job will resolve them, so an org of
// a thousand untouched projects costs a handful of reads.
func (s *Service) jsReseedProjects(ctx context.Context, org, tier, owner, typeName string) (int, error) {
	pattern := `%"` + typeName + `"%`
	q := `SELECT DISTINCT p.id FROM projects p
	 WHERE p.org_id = ?
	   AND (EXISTS (SELECT 1 FROM project_settings ps WHERE ps.project_id = p.id AND ps.key = ? AND ps.value LIKE ?)
	     OR EXISTS (SELECT 1 FROM space_settings ss WHERE ss.space_id = p.space_id AND ss.key = ? AND ss.value LIKE ?)
	     OR EXISTS (SELECT 1 FROM org_settings os WHERE os.org_id = p.org_id AND os.key = ? AND os.value LIKE ?)
	     OR EXISTS (SELECT 1 FROM settings g WHERE g.name = ? AND g.value LIKE ?))`
	args := []any{org, ProjectFingerprintKey, pattern, ProjectFingerprintKey, pattern, ProjectFingerprintKey, pattern, GlobalFingerprintSetting, pattern}
	// THE ROW'S REACH: the project tier is one project's, the space tier
	// its members' (the org tier reaches every project — no narrowing)
	switch tier {
	case jsdetector.TierProject:
		q += ` AND p.id = ?`
		args = append(args, owner)
	case jsdetector.TierSpace:
		q += ` AND p.space_id = ?`
		args = append(args, owner)
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(q), args...)
	if err != nil {
		return 0, fmt.Errorf("JS detector reseed candidates: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var candidates []string
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return 0, err
		}
		candidates = append(candidates, p)
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	n := 0
	for _, p := range candidates {
		if slices.Contains(s.fpCfgFor(ctx, s.db.Read, p).PluginTypes, typeName) {
			n++
		}
	}
	return n, nil
}

// Activate flips a draft to active: the authorship RE-CHECK runs first
// and its record lands on the generation row (a failed re-check answers
// the same 403 as authoring and the draft stays a draft — the refusal is
// audited); then, in ONE transaction, whatever is active retires, the
// draft compares-and-sets to active (the partial unique index keeps one
// active), and the org-scoped detector.generation.activated outbox row
// lands — the org's admins are notified with the re-seed obligation.
func (s *Service) Activate(ctx context.Context, v jsdetector.Vantage, id string, in jsdetector.ActivateInput) (*jsdetector.Activation, error) {
	row, err := s.jsWriteGate(ctx, v, id)
	if err != nil {
		return nil, err
	}
	if !s.jsRuntimeEnabled() {
		return nil, jsdetector.ErrRuntimeOff
	}
	gen, err := s.jsPreviewGeneration(ctx, v.OrgID, id, in.GenerationID)
	if err != nil {
		return nil, err
	}
	// THE RE-CHECK: memberships, space composition and grants drift since
	// the draft — the law runs again for the row's tier and owner.
	rec, forbidden := s.JSACLRecheckFor(ctx, v, row.Tier, row.OwnerID)
	if forbidden != nil {
		s.auditf(ctx, v.Actor, "detector.authorship.refused", "js-tier:"+row.Tier, nil, map[string]any{
			"userId": v.UserID, "tier": row.Tier, "requirement": forbidden.Requirement, "granted": false, "at": "activation"})
		return nil, forbidden
	}
	recJSON, err := json.Marshal(rec)
	if err != nil {
		return nil, err
	}
	reseed, err := s.jsReseedProjects(ctx, v.OrgID, row.Tier, row.OwnerID, jsdetector.TypeName(row.Tier, row.Slug))
	if err != nil {
		return nil, err
	}
	display := jsdetector.DisplayID(id)
	payload := jsdetector.EventPayload{
		OrgID: v.OrgID, DetectorID: id, DisplayID: display,
		Type: jsdetector.TypeName(row.Tier, row.Slug), Tier: row.Tier, Slug: row.Slug, Name: row.Name,
		GenerationID: gen.ID, CodeHashPrefix: jsCodeHashPrefix(gen.CodeHash), ActivatedBy: v.Actor,
		ReseedProjects: reseed,
		Message:        fmt.Sprintf("JS detector %s activated — %d projects under this org re-seed", display, reseed),
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	now := nowMillis()
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	q := dbqueries.New(jsTxQ{tx: tx, rebind: s.db.Rebind})
	if _, err := q.RetireActiveJSDetectorGeneration(ctx, &now, v.Actor, v.OrgID, id); err != nil {
		return nil, fmt.Errorf("JS detector retire %s: %w", id, err)
	}
	n, err := q.ActivateJSDetectorGeneration(ctx, &now, v.Actor, string(recJSON), v.OrgID, gen.ID)
	if err != nil {
		return nil, fmt.Errorf("JS detector activate %s: %w", id, err)
	}
	if n == 0 { // the state moved on between the read and the CAS
		return nil, &jsdetector.ConflictError{Code: "generation-not-draft", Message: "the generation is not a draft"}
	}
	// THE ROW'S LAST UPDATE moves with the activation — in the SAME
	// transaction, so a listing never shows a pre-activation "last
	// update" beside a post-activation active handle (or the reverse).
	if err := s.jsTouchRow(ctx, tx, v.OrgID, id, now); err != nil {
		return nil, err
	}
	// THE EVENT: org-scoped (project "" — the re-seed spans every project
	// the tier reaches), the tenant stamp explicit (the notify tail reads
	// it for the governance audience).
	if _, err := tx.ExecContext(ctx, s.db.Rebind(
		`INSERT INTO event_outbox (id, org_id, event_type, project_id, testrun_id, actor, payload, created_at)
		 VALUES (?, ?, ?, '', '', ?, ?, ?)`),
		ids.NewEventSequencer().Next(), v.OrgID, jsdetector.EventGenerationActivated, v.Actor, raw, now); err != nil {
		return nil, fmt.Errorf("JS detector activation event %s: %w", id, err)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	s.log.Info("JS detector generation activated",
		"detector", display, "type", payload.Type, "tier", row.Tier, "generation", gen.ID, "reseedProjects", reseed, "by", v.Actor)
	det, err := s.Get(ctx, v, id)
	if err != nil {
		return nil, err
	}
	return &jsdetector.Activation{Detector: det, ReseedProjects: reseed}, nil
}

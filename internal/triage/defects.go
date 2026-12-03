package triage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
)

// Defect CRUD, the state machine (with both verified paths), N:M + scope
// links, mutes, and the attach primitive the consumer shares with
// confirm. See service.go for the domain overview.

// activeDefectStates: states eligible for fingerprint matching. A voided
// (invalid) defect never matches again - its failures re-enter the queue.
var activeDefectStates = "('" + StateNew + "','" + StateKnown + "','" + StateFixed + "','" + StateVerified + "')"

// defectsInactiveStates is the matching-eligible complement (the voided
// state): the suggest-role claim writer's self-healing gate — a
// routing-hint claim held by an inactive defect migrates to the next
// claimant of the message (the fix-round design call (b)).
const defectsInactiveStates = "('" + StateInvalid + "')"

const defectCols = `id, project_id, title, state, category, COALESCE(fingerprint,''), COALESCE(fp_type,'top'), COALESCE(message,''),
	COALESCE(created_by,''), created_at, updated_at, fixed_at, verified_at, occurrences, last_occurrence_at,
	COALESCE(signature,''), COALESCE(message_key,''), COALESCE(match_source,'computed'),
	COALESCE(verify_override,''), verify_exempt`

// applySignature decodes the stored signature column into the API view
// fields: the transparent signature and its generated regex pair. The
// pattern view (PatternOverride) sources from custom_patterns now
// (add-custom-patterns): the detail reads populate it via
// patternOverrideOfTx — the defect-scoped projection of the top active
// replace custom targeting the defect.
func (d *Defect) applySignature(rawSignature string) {
	d.Signature = signatureOf(rawSignature)
	if d.Signature != nil {
		p := GeneratePatterns(*d.Signature)
		d.GeneratedPattern = &p
	}
}

func scanDefect(sc interface{ Scan(...any) error }) (*Defect, error) {
	var d Defect
	var fixedAt, verifiedAt, lastOcc sql.NullInt64
	var rawSignature, verifyOverride string
	var verifyExempt int
	if err := sc.Scan(&d.ID, &d.ProjectID, &d.Title, &d.State, &d.Category, &d.Fingerprint, &d.FpType, &d.Message,
		&d.CreatedBy, &d.CreatedAt, &d.UpdatedAt, &fixedAt, &verifiedAt, &d.Occurrences, &lastOcc,
		&rawSignature, &d.MessageKey, &d.MatchSource, &verifyOverride, &verifyExempt); err != nil {
		return nil, err
	}
	if fixedAt.Valid {
		v := fixedAt.Int64
		d.FixedAt = &v
	}
	if verifiedAt.Valid {
		v := verifiedAt.Int64
		d.VerifiedAt = &v
	}
	if lastOcc.Valid {
		v := lastOcc.Int64
		d.LastOccurrenceAt = &v
	}
	d.VerifyExempt = verifyExempt == 1
	if p, set, err := defectResolutionOverride(verifyOverride); err == nil && set {
		d.ResolutionOverride = &p
	}
	d.applySignature(rawSignature)
	return &d, nil
}

// scanDefectCounts scans defect columns plus the trailing link/scope
// counts of the list SELECT (Scan is once-per-row).
func scanDefectCounts(sc interface{ Scan(...any) error }) (*Defect, error) {
	var d Defect
	var fixedAt, verifiedAt, lastOcc sql.NullInt64
	var rawSignature, verifyOverride string
	var verifyExempt int
	if err := sc.Scan(&d.ID, &d.ProjectID, &d.Title, &d.State, &d.Category, &d.Fingerprint, &d.FpType, &d.Message,
		&d.CreatedBy, &d.CreatedAt, &d.UpdatedAt, &fixedAt, &verifiedAt, &d.Occurrences, &lastOcc,
		&rawSignature, &d.MessageKey, &d.MatchSource, &verifyOverride, &verifyExempt,
		&d.CaseCount, &d.ScopeCount); err != nil {
		return nil, err
	}
	if fixedAt.Valid {
		v := fixedAt.Int64
		d.FixedAt = &v
	}
	if verifiedAt.Valid {
		v := verifiedAt.Int64
		d.VerifiedAt = &v
	}
	if lastOcc.Valid {
		v := lastOcc.Int64
		d.LastOccurrenceAt = &v
	}
	d.VerifyExempt = verifyExempt == 1
	if p, set, err := defectResolutionOverride(verifyOverride); err == nil && set {
		d.ResolutionOverride = &p
	}
	d.applySignature(rawSignature)
	return &d, nil
}

// ListDefects returns queue/list views by project, state, category, title
// substring, case (explicit links OR attached occurrences), and/or result
// (the occurrences' result id - the report's known-defect chip resolves
// the selected result's defect through it).
// state: "" (all), "all", "open" (new|known), "closed"
// (fixed|verified|invalid - the registry's Closed lane), or one exact
// state. "closed" is server-side so the Closed lane paginates honestly:
// a client-side all-minus-open derivation breaks past the first page
// (capped fetch) - badge and table must read the same server truth.
// ListDefects lists a project's defects by state, category, title
// substring, case or result. filterFrag/filterArgs carry the compiled
// RSQL ?filter= fragment (internal/query's defect registry; the server
// handler compiles — triage cannot import query without a cycle) —
// empty fragment = no clause. The fragment addresses this table by its
// own alias (defects.).
func (s *Service) ListDefects(ctx context.Context, project, state, category, q, caseID, resultID string, limit, offset int, filterFrag string, filterArgs []any) ([]Defect, int64, error) {
	where := []string{"project_id = ?"}
	args := []any{project}
	if filterFrag != "" {
		where = append(where, "("+filterFrag+")")
		args = append(args, filterArgs...)
	}
	switch state {
	case "open":
		where = append(where, "state IN ('new','known')")
	case "closed":
		where = append(where, "state IN ('fixed','verified','invalid')")
	default:
		if state != "" && state != "all" {
			if !validState(state) {
				return nil, 0, badReq("invalid state %q", state)
			}
			where = append(where, "state = ?")
			args = append(args, state)
		}
	}
	if category != "" {
		if !validCategory(category) {
			return nil, 0, badReq("invalid category %q", category)
		}
		where = append(where, "category = ?")
		args = append(args, category)
	}
	if q != "" {
		where = append(where, "title LIKE ?")
		args = append(args, "%"+q+"%")
	}
	if caseID != "" {
		where = append(where, `(id IN (SELECT defect_id FROM defect_links WHERE case_id = ?)
			OR id IN (SELECT defect_id FROM defect_occurrences WHERE case_id = ?))`)
		args = append(args, caseID, caseID)
	}
	if resultID != "" {
		// The known-defect chip filter: every defect claiming this result
		// as an occurrence (usually one; transiently two around merges -
		// the client picks, the API never guesses). A result id that
		// exists nowhere answers the honest empty list - a filter, never
		// an oracle.
		where = append(where, `id IN (SELECT defect_id FROM defect_occurrences WHERE result_id = ?)`)
		args = append(args, resultID)
	}
	// Visibility boundary (slice 3): a defect is visible iff it ties to a
	// run inside the caller's boundary (an occurrence in a visible run,
	// or a linked case appearing in one).
	if frag, vargs, aerr := s.visFragment(ctx, project, defectTie); aerr != nil {
		return nil, 0, aerr
	} else if frag != "" {
		where = append(where, frag)
		args = append(args, vargs...)
	}
	w := strings.Join(where, " AND ")
	var total int64
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM defects WHERE `+w), args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count defects: %w", err)
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT `+defectCols+`,
			(SELECT COUNT(*) FROM defect_links dl WHERE dl.defect_id = defects.id),
			(SELECT COUNT(*) FROM defect_scopes ds WHERE ds.defect_id = defects.id)
		FROM defects WHERE `+w+` ORDER BY updated_at DESC, id LIMIT ? OFFSET ?`), append(args, limit, offset)...)
	if err != nil {
		return nil, 0, fmt.Errorf("list defects: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []Defect
	for rows.Next() {
		d, err := scanDefectCounts(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan defect: %w", err)
		}
		out = append(out, *d)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	if out == nil {
		out = []Defect{}
	}
	return out, total, nil
}

// GetDefect loads one defect with links, scopes, mutes and recent
// occurrences.
func (s *Service) GetDefect(ctx context.Context, project, id string) (*Defect, []*DefectLinkView, []*DefectScope, []Occurrence, []*Mute, error) {
	q := `SELECT ` + defectCols + ` FROM defects WHERE project_id = ? AND id = ?`
	args := []any{project, id}
	// Invisible defects are a plain 404 - the boundary never leaks
	// existence (mirrors GetSuggestion).
	if frag, vargs, aerr := s.visFragment(ctx, project, defectTie); aerr != nil {
		return nil, nil, nil, nil, nil, aerr
	} else if frag != "" {
		q += " AND " + frag
		args = append(args, vargs...)
	}
	row := s.db.Read.QueryRowContext(ctx, s.db.Rebind(q), args...)
	d, serr := scanDefect(row)
	if errors.Is(serr, sql.ErrNoRows) {
		return nil, nil, nil, nil, nil, notFound("defect", id)
	}
	if serr != nil {
		return nil, nil, nil, nil, nil, fmt.Errorf("get defect: %w", serr)
	}
	links, err := s.listLinks(ctx, id)
	if err != nil {
		return nil, nil, nil, nil, nil, err
	}
	scopes, err := s.listScopes(ctx, id)
	if err != nil {
		return nil, nil, nil, nil, nil, err
	}
	occs, err := s.listOccurrences(ctx, id, 50)
	if err != nil {
		return nil, nil, nil, nil, nil, err
	}
	mutes, err := s.listDefectMutes(ctx, project, id)
	if err != nil {
		return nil, nil, nil, nil, nil, err
	}
	d.CaseCount = int64(len(links))
	d.ScopeCount = int64(len(scopes))
	// The defect-scoped pattern view (the retired override columns'
	// API shape): the top active replace custom targeting this defect.
	if po, perr := s.patternOverrideOf(ctx, s.db.Read, project, d.ID); perr == nil {
		d.PatternOverride = po
	}
	return d, links, scopes, occs, mutes, nil
}

// patternOverrideOf answers the defect's PATTERN OVERRIDE view — the
// top-priority active replace custom targeting it (the deprecated
// per-defect endpoints' projection; the full authoring surface is the
// project-level /custom-patterns list). nil = no pattern routes here.
func (s *Service) patternOverrideOf(ctx context.Context, q queryer, project, defectID string) (*PatternOverride, error) {
	var po PatternOverride
	var updated int64
	err := q.QueryRowContext(ctx, s.db.Rebind(
		`SELECT message_re, trace_re, COALESCE(created_by,''), updated_at
		 FROM custom_patterns
		 WHERE project_id = ? AND target_defect_id = ? AND mode = 'replace' AND active = 1
		 ORDER BY priority DESC, created_at, id
		 LIMIT 1`), project, defectID).Scan(&po.Message, &po.Trace, &po.UpdatedBy, &updated)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load pattern override view: %w", err)
	}
	po.UpdatedAt = updated
	return &po, nil
}

// DefectLinkView is one N:M case link with display fields.
type DefectLinkView struct {
	CaseID    string `json:"caseId"`
	FullName  string `json:"fullName"`
	Name      string `json:"name"`
	CreatedAt int64  `json:"createdAt"`
}

// Occurrence is one attached failed/broken result.
type Occurrence struct {
	ResultID  string `json:"resultId"`
	CaseID    string `json:"caseId"`
	TestRunID string `json:"testrunId"`
	Status    string `json:"status"`
	CreatedAt int64  `json:"createdAt"`
}

func (s *Service) listLinks(ctx context.Context, defectID string) ([]*DefectLinkView, error) {
	// fix-defect-list-ux (the owner's ask 5): the link carries the
	// case's own NAME beside the full name — a broken result's case
	// (name "ui/smoke", no dotted full name) used to render as its
	// bare 26-char id. fullName falls back to the name so an empty
	// full_name never empties the row again; `name` rides additively.
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT dl.case_id, COALESCE(NULLIF(c.full_name, ''), c.name, ''), COALESCE(c.name, ''), dl.created_at
		 FROM defect_links dl JOIN test_cases c ON c.id = dl.case_id
		 WHERE dl.defect_id = ? ORDER BY dl.created_at`), defectID)
	if err != nil {
		return nil, fmt.Errorf("list links: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []*DefectLinkView
	for rows.Next() {
		var v DefectLinkView
		if err := rows.Scan(&v.CaseID, &v.FullName, &v.Name, &v.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &v)
	}
	return out, rows.Err()
}

func (s *Service) listScopes(ctx context.Context, defectID string) ([]*DefectScope, error) {
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT id, defect_id, scope_type, scope_value FROM defect_scopes WHERE defect_id = ? ORDER BY id`), defectID)
	if err != nil {
		return nil, fmt.Errorf("list scopes: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []*DefectScope
	for rows.Next() {
		var v DefectScope
		if err := rows.Scan(&v.ID, &v.DefectID, &v.ScopeType, &v.ScopeValue); err != nil {
			return nil, err
		}
		out = append(out, &v)
	}
	return out, rows.Err()
}

func (s *Service) listOccurrences(ctx context.Context, defectID string, limit int) ([]Occurrence, error) {
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT o.result_id, o.case_id, o.testrun_id, COALESCE(r.status,''), o.created_at
		 FROM defect_occurrences o LEFT JOIN test_results r ON r.id = o.result_id
		 WHERE o.defect_id = ?
		   AND (r.id IS NULL OR r.hidden = 0)
		   AND NOT EXISTS (SELECT 1 FROM testruns lh WHERE lh.id = o.testrun_id AND lh.hidden = 1)
		 ORDER BY o.created_at DESC LIMIT ?`), defectID, limit)
	if err != nil {
		return nil, fmt.Errorf("list occurrences: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []Occurrence
	for rows.Next() {
		var o Occurrence
		if err := rows.Scan(&o.ResultID, &o.CaseID, &o.TestRunID, &o.Status, &o.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

func (s *Service) listDefectMutes(ctx context.Context, project, defectID string) ([]*Mute, error) {
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT m.id, m.project_id, m.case_id, COALESCE(c.full_name,''), COALESCE(m.scope,''), m.reason,
		 m.until, COALESCE(m.defect_id,''), COALESCE(m.created_by,''), m.created_at
		 FROM mutes m JOIN test_cases c ON c.id = m.case_id
		 WHERE m.project_id = ? AND m.defect_id = ? ORDER BY m.created_at`), project, defectID)
	if err != nil {
		return nil, fmt.Errorf("list defect mutes: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []*Mute
	for rows.Next() {
		m, err := scanMute(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// defectTx loads one defect inside a transaction.
func (s *Service) defectTx(ctx context.Context, tx *sql.Tx, project, id string) (*Defect, error) {
	// compile-time constant column list; values parameterized (?)
	// nosemgrep: go-sql-string-concat
	row := tx.QueryRowContext(ctx, s.db.Rebind(`SELECT `+defectCols+` FROM defects WHERE project_id = ? AND id = ?`), project, id)
	d, err := scanDefect(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, notFound("defect", id)
	}
	if err != nil {
		return nil, fmt.Errorf("load defect: %w", err)
	}
	return d, nil
}

// defectTxVis is the WRITE-plane row load: the defect must be inside the
// caller's standing boundary - resolved through the READ plane
// (GetDefect carries the visFragment tie) before the tx's own queries
// run, so an invisible defect answers the same honest 404 the read plane
// gives (run-3 fix: the write plane - transitions, links, scopes,
// pattern overrides - bypassed the boundary, turning writes into
// existence oracles and mutating out-of-boundary rows). The read pool
// carries the pre-check: visFragment reads must not join the serialized
// write tx.
func (s *Service) defectTxVis(ctx context.Context, tx *sql.Tx, project, id string) (*Defect, error) {
	if _, _, _, _, _, err := s.GetDefect(ctx, project, id); err != nil {
		return nil, err
	}
	return s.defectTx(ctx, tx, project, id)
}

// activeDefectByFingerprintTx finds the defect a failure signature should
// attach to (oldest active one wins; known preferred over fixed so a
// known defect keeps receiving while an older fixed one waits to verify).
// Overridden defects are excluded: their computed fingerprint is
// abandoned, not claimed - failures of that shape fall through to
// suggestions (the no-resurrection rule). A FALLBACK-born defect
// (add-async-detector-substrate) is a full candidate — the identity
// predicate matches computed and fallback alike (only 'override'
// abandons the computed shape).
func (s *Service) activeDefectByFingerprintTx(ctx context.Context, tx *sql.Tx, project, fpType, fingerprint string) (*Defect, error) {
	// compile-time constant column/state lists; values parameterized (?)
	// nosemgrep: go-sql-string-concat
	row := tx.QueryRowContext(ctx, s.db.Rebind(`SELECT `+defectCols+` FROM defects
		 WHERE project_id = ? AND fingerprint = ? AND fp_type = ? AND state IN `+activeDefectStates+`
		   AND match_source IN ('computed', 'fallback')
		 ORDER BY CASE state WHEN 'known' THEN 0 WHEN 'new' THEN 1 WHEN 'fixed' THEN 2 ELSE 3 END, created_at
		 LIMIT 1`), project, fingerprint, fpType)
	d, err := scanDefect(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("match defect: %w", err)
	}
	return d, nil
}

// testRunOfResult resolves the testRun of a result (best effort, "" on miss).
func testRunOfResult(ctx context.Context, tx *sql.Tx, rebind func(string) string, resultID string) string {
	var testRun string
	_ = tx.QueryRowContext(ctx, rebind(`SELECT testrun_id FROM test_results WHERE id = ?`), resultID).Scan(&testRun)
	return testRun
}

// resultCreatedAtTx resolves a result's created_at (0 on miss — the
// attach path falls back to now, like the pruned-result absorb path).
func resultCreatedAtTx(ctx context.Context, tx *sql.Tx, rebind func(string) string, resultID string) int64 {
	var at int64
	_ = tx.QueryRowContext(ctx, rebind(`SELECT created_at FROM test_results WHERE id = ?`), resultID).Scan(&at)
	return at
}

// attachTx records one result occurrence on a defect (idempotent by
// (defect_id, result_id)) and reports whether it WROTE a row — the
// absorb-attach path counts real additions, not attempts. The row's
// link_kind is 'match' (automatic matching's ONE primary per result,
// uq_occurrences_match): a pair that arrives as a custom/manual
// evidence link FLIPS to match here (RowsAffected stays the wrote-
// gate — the guarded DO UPDATE fires only on the flip, a replay of an
// already-match row writes nothing); manual and custom links to OTHER
// defects coexist untouched (add-custom-patterns fixes 3-4). The
// occurrence carries the RESULT's created_at (occurredAt; 0 falls back
// to now): first/last-seen and timelines must never bend to whenever a
// replay happened to run — a backfilled row keeps its result's time.
// Bumps the counter once. Recurrence effects — reopening a
// fixed/verified defect (the spec-12 recurrence rule) and the
// known-defect policy mute — fire ONLY on a FRESHLY WRITTEN occurrence
// (wrote): a no-op replay (the consumer re-running a result the ingest
// stamp already recorded, a backfill re-scan) is history, not a
// recurrence — the reopen-on-no-op regression pinned by the lifecycle
// e2e, where a stale regression result kept re-opening a fixed defect
// and blocked auto-verify forever. The one exception to the reopen is
// history mode (the backfill replay): an occurrence that PREDATES the
// defect's fixed/verified transition never regresses the state
// machine — it materializes as history. Live paths never set history:
// a fresh live occurrence always postdates the fix, and the human
// confirm paths keep their explicit judgment (confirm-on-fixed-
// candidate reopens regardless of the seed result's age).
func (s *Service) attachTx(ctx context.Context, tx *sql.Tx, seq *ids.EventSequencer,
	d *Defect, resultID, caseID, projectID, testRunID string, occurredAt int64, history bool, actor string) (bool, error) {
	now := nowMillis()
	if occurredAt <= 0 {
		occurredAt = now
	}
	res, err := tx.ExecContext(ctx, s.db.Rebind(`INSERT INTO defect_occurrences (defect_id, result_id, project_id, case_id, testrun_id, created_at, link_kind)
		 VALUES (?, ?, ?, ?, ?, ?, 'match')
		 ON CONFLICT (defect_id, result_id) DO UPDATE SET link_kind = 'match'
		   WHERE defect_occurrences.link_kind <> 'match'`),
		d.ID, resultID, projectID, caseID, testRunID, occurredAt)
	if err != nil {
		return false, fmt.Errorf("attach occurrence: %w", err)
	}
	wrote := false
	if added, _ := res.RowsAffected(); added > 0 {
		wrote = true
		// last_occurrence_at only ever moves FORWARD — a backfilled
		// occurrence predating the current last-seen must not drag it
		// back (portable CASE; no dialect MAX/GREATEST scalar).
		if _, err := tx.ExecContext(ctx, s.db.Rebind(`UPDATE defects SET occurrences = occurrences + 1,
			   last_occurrence_at = CASE WHEN last_occurrence_at IS NULL OR last_occurrence_at < ? THEN ? ELSE last_occurrence_at END,
			   updated_at = ?
			 WHERE id = ?`), occurredAt, occurredAt, now, d.ID); err != nil {
			return false, fmt.Errorf("bump occurrences: %w", err)
		}
		d.Occurrences++
		if d.LastOccurrenceAt == nil || *d.LastOccurrenceAt < occurredAt {
			v := occurredAt
			d.LastOccurrenceAt = &v
		}
	}
	// Known-defect stamp (add-defect-view-refactoring DATA BUG B1): the
	// result row carries its match-time defect snapshot. Stamp-once
	// semantics (the migration's frozen-snapshot law): an empty column is
	// filled, an existing stamp is never overwritten — merge keeps
	// first-match stamps, and a re-run of any attach path is a no-op.
	if _, err := tx.ExecContext(ctx, s.db.Rebind(`UPDATE test_results SET defect_id = ? WHERE id = ? AND defect_id = ''`),
		d.ID, resultID); err != nil {
		return false, fmt.Errorf("stamp result defect: %w", err)
	}
	// Recurrence effects, gated: only a FRESHLY WRITTEN occurrence counts
	// (wrote — a replay of an already-recorded row is history, never a
	// recurrence), and in history mode (the backfill replay) an
	// occurrence predating the fixed/verified transition reopens
	// nothing — the state never regresses from backfill.
	if wrote {
		if d.State == StateFixed || d.State == StateVerified {
			// in history mode an occurrence at or after the anchor reopens;
			// one predating it reopens nothing (never a regression from backfill)
			if !history || occurredAt >= d.recurrenceAnchor() {
				if err := s.transitionTx(ctx, tx, seq, d, StateKnown, ActorSystem,
					"reopened by a recurring occurrence after "+d.State, true); err != nil {
					return false, err
				}
			}
		}
		if d.State == StateKnown && s.cfg.AutoMuteKnown {
			if err := s.muteCaseForDefectTx(ctx, tx, projectID, d.ID, caseID, ActorSystem); err != nil {
				return false, err
			}
		}
	}
	// THE EVERY-TYPE CLAIMS (add-fingerprint-types, X7): the defect
	// just gained a member — one registry claim per EVERY stored type's
	// hash of that member, each seeded with the member itself, so a
	// later match_type flip finds the claims already written and the
	// shape keeps attaching to this defect. Only on a FRESHLY WRITTEN
	// occurrence (a replay gains nothing); facts frozen at ingest are
	// the source (plugin types included when the hook answered).
	if wrote {
		if err := s.claimResultTypesTx(ctx, tx, projectID, resultID, d.ID, ClaimAttach, actor, true); err != nil {
			return false, err
		}
	}
	// Suppress re-triage: resolve any open suggestion this occurrence
	// would re-create (the defect exists now). The resolution column
	// names the how (fix-suggestion-lifecycle S2): the matcher itself
	// ended the row's question. TYPED (add-fingerprint-types): the
	// member's stored hashes answer the shapes — a suggestion under ANY
	// type whose hash this member carries resolves — plus the defect's
	// own pair as the legacy fallback (rows whose seed predates the
	// facts table).
	if _, err := tx.ExecContext(ctx, s.db.Rebind(`UPDATE triage_suggestions SET state = 'confirmed', resolution = ?, defect_id = ?, resolved_at = ?, resolved_by = 'system', updated_at = ?
		 WHERE project_id = ? AND kind = 'fingerprint' AND state = 'open'
		   AND (proposed_by <> 'custom' OR defect_id IS NULL OR defect_id = ?)
		   AND (EXISTS (SELECT 1 FROM result_fingerprints f
				WHERE f.result_id = ? AND f.fp_type = triage_suggestions.fp_type AND f.hash = triage_suggestions.fingerprint)
			    OR (triage_suggestions.fingerprint = ? AND triage_suggestions.fp_type = ?))`),
		ResRetriage, d.ID, now, now, projectID, d.ID, resultID, d.Fingerprint, d.FpType); err != nil {
		return false, fmt.Errorf("suppress open suggestions: %w", err)
	}
	return wrote, nil
}

// attachPlan is the match-link gate's policy (attachMatchTx).
type attachPlan struct {
	// move: the re-triage pass and the custom backfill own the PRIMARY —
	// a foreign holder's row is deleted and the loser's counters
	// recompute (the delete-then-attach move). Every live path keeps
	// move=false: the existing primary STAYS (a first-match world is a
	// human's merge question — over-split beats over-merge).
	move bool
	// patternID: the tier-0 custom whose routing produced this attach.
	// Carries the observability (match_count bumps ONLY when this
	// pattern's link actually lands — review fix 8: the bump used to
	// precede the skip and counted results that never moved) and the
	// lost-race evidence: a live attach that finds a foreign holder
	// records a custom-KIND link so the routing stays visible.
	patternID string
	// evidence: write custom-kind evidence (never a match steal) when a
	// foreign holder wins the live race — the human confirm of a
	// custom-proposed suggestion (review fix 3: "confirming that
	// suggestion writes a custom/manual link, never match"). No bump:
	// the human is the actor, not the matcher.
	evidence bool
}

// attachMatchTx is THE MATCH-LINK GATE (opus review fix 1 — the
// consumer poison pill): the ONE place every 'match'-kind write
// consults the result's CURRENT holder before the row lands. attachTx
// alone inserts 'match' rows blind — under the partial unique
// (uq_occurrences_match) a FOREIGN holder turns that into a constraint
// error, and on the consumer's transient path that error is retried
// forever: ALL triage stops. The policy (attachPlan):
//
//   - holder none / this defect: the ordinary attach (attachTx's
//     upsert — the first row and the custom/manual→match flip both
//     land, exactly as before);
//   - foreign holder + move: the delete-then-attach move — the
//     holder's row goes first, the loser's counter steps down, then
//     the ordinary attach lands (the frozen first-match stamp never
//     moves: attachTx's stamp guard is the snapshot law);
//   - foreign holder, live path: the existing primary KEPT. A
//     tier-0-routed attach (patternID) or an evidence-flavored confirm
//     records a custom-KIND link instead (idempotent evidence, bump
//     only when the pattern's own link lands); every other live path
//     writes nothing.
//
// Returns (wrote, loser): wrote reports a freshly written match row
// (attachTx's wrote-gate); loser names the defect a move took the
// primary from ("" when no move) — the caller's recount set.
func (s *Service) attachMatchTx(ctx context.Context, tx *sql.Tx, seq *ids.EventSequencer,
	d *Defect, resultID, caseID, projectID, testRunID string, occurredAt int64, history bool, actor string, plan attachPlan) (bool, string, error) {
	holder, err := s.matchOwnerTx(ctx, tx, resultID)
	if err != nil {
		return false, "", err
	}
	loser := "" // the defect a move took the primary from ("" = no move)
	if holder != "" && holder != d.ID {
		if !plan.move {
			// Live path: KEEP the existing primary (fix 1). A tier-0
			// routing keeps its visibility as a custom-kind link — the
			// same evidence row a supplement custom writes — and a
			// human confirm of a custom-proposed suggestion does the
			// same without a bump. Everything else writes nothing.
			if plan.patternID != "" || plan.evidence {
				in := matchInput{project: projectID, testRunID: testRunID, resultID: resultID,
					caseID: caseID, status: "failed"}
				if _, werr := s.attachCustomLinkTx(ctx, tx, d, in, plan.patternID); werr != nil {
					return false, "", werr
				}
			}
			return false, "", nil
		}
		// MOVE: the holder's match row goes, the loser's counter steps
		// down (the fast path — the caller's portable recount stays the
		// one authority), then the ordinary attach lands below.
		res, derr := tx.ExecContext(ctx, s.db.Rebind(
			`DELETE FROM defect_occurrences WHERE result_id = ? AND defect_id = ? AND link_kind = 'match'`), resultID, holder)
		if derr != nil {
			return false, "", fmt.Errorf("move match off %s: %w", holder, derr)
		}
		if n, _ := res.RowsAffected(); n > 0 {
			if _, uerr := tx.ExecContext(ctx, s.db.Rebind(
				`UPDATE defects SET occurrences = CASE WHEN occurrences > 0 THEN occurrences - 1 ELSE 0 END, updated_at = ? WHERE id = ?`),
				nowMillis(), holder); uerr != nil {
				return false, "", fmt.Errorf("step down moved-from defect: %w", uerr)
			}
			loser = holder
		}
		// (a zero-row delete means the row vanished between probe and
		// delete: not a move, just the ordinary attach below)
	}
	wrote, aerr := s.attachTx(ctx, tx, seq, d, resultID, caseID, projectID, testRunID, occurredAt, history, actor)
	if aerr != nil {
		return false, "", aerr
	}
	if wrote && plan.patternID != "" {
		if berr := s.bumpPatternMatchTx(ctx, tx, plan.patternID); berr != nil {
			return false, "", berr
		}
	}
	return wrote, loser, nil
}

// linkCaseTx adds one N:M case link (idempotent).
func (s *Service) linkCaseTx(ctx context.Context, tx *sql.Tx, seq *ids.EventSequencer, project, defectID, caseID, actor string) error {
	res, err := tx.ExecContext(ctx, s.db.Rebind(`INSERT INTO defect_links (defect_id, case_id, created_at) VALUES (?, ?, ?)
		 ON CONFLICT (defect_id, case_id) DO NOTHING`), defectID, caseID, nowMillis())
	if err != nil {
		// FK violation surfaces as a driver error; give it a shape.
		if isForeignKeyErr(err) {
			return badReq("unknown case %s", caseID)
		}
		return fmt.Errorf("link case: %w", err)
	}
	if n, _ := res.RowsAffected(); n > 0 {
		if err := emit(ctx, tx, s.db.Rebind, seq, EventDefectUpdated, project, "", actor, map[string]any{
			"defectId": defectID, "change": "link", "caseId": caseID,
		}); err != nil {
			return err
		}
	}
	return nil
}

func isForeignKeyErr(err error) bool {
	if err == nil {
		return false
	}
	s := err.Error()
	return strings.Contains(s, "FOREIGN KEY") || strings.Contains(s, "foreign key") ||
		strings.Contains(s, "violates foreign key")
}

// --- create / transition / bulk ----------------------------------------------------

// CreateDefect is the manual-creation path (state new; tracker-free).
func (s *Service) CreateDefect(ctx context.Context, actor, project, title, category, fingerprint string,
	caseIDs, scopeSpecs []string, note string) (*Defect, error) {
	if strings.TrimSpace(title) == "" {
		return nil, badReq("title must not be empty")
	}
	if category == "" {
		category = CatProduct
	}
	if !validCategory(category) {
		return nil, badReq("invalid category %q (product|test|env|known)", category)
	}
	scopes, aerr := parseScopes(scopeSpecs)
	if aerr != nil {
		return nil, aerr
	}
	var projExists bool
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(`SELECT 1 FROM projects WHERE id = ?`), project).Scan(&projExists); err != nil {
		if err == sql.ErrNoRows {
			return nil, notFound("project", project)
		}
		return nil, fmt.Errorf("check project: %w", err)
	}
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	seq := ids.NewEventSequencer()
	now := nowMillis()
	d := &Defect{ID: model.NewID(model.PrefixDefect), ProjectID: project, Title: boundText(title, 300), State: StateNew,
		Category: category, Fingerprint: fingerprint, CreatedBy: actor, CreatedAt: now, UpdatedAt: now}
	// No introduced_milestone_id BY RULING (add-analytics-foundations):
	// the stamp is the FIRST OCCURRENCE's run context and ConfirmSuggestion
	// is its only minter — a manual create carries no occurrence to date
	// (pinned by TestManualCreateDefectHasNoIntroducedStamp).
	if _, err := tx.ExecContext(ctx, s.db.Rebind(`INSERT INTO defects (id, project_id, title, state, category, fingerprint, created_by, created_at, updated_at, occurrences)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 0)`),
		d.ID, d.ProjectID, d.Title, d.State, d.Category, d.Fingerprint, d.CreatedBy, d.CreatedAt, d.UpdatedAt); err != nil {
		return nil, fmt.Errorf("create defect: %w", err)
	}
	if err := emit(ctx, tx, s.db.Rebind, seq, EventDefectCreated, project, "", actor, map[string]any{
		"defectId": d.ID, "title": d.Title, "category": d.Category, "state": d.State,
	}); err != nil {
		return nil, err
	}
	for _, cs := range caseIDs {
		if err := s.linkCaseTx(ctx, tx, seq, project, d.ID, cs, actor); err != nil {
			return nil, err
		}
	}
	for _, sc := range scopes {
		if err := addScopeTx(ctx, tx, s.db.Rebind, d.ID, sc); err != nil {
			return nil, err
		}
	}
	if err := triageRow(ctx, tx, s.db.Rebind, project, d.ID, "", actor, firstNonEmpty(note, "created")); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	s.auditf(ctx, actor, "defect.create", "defect:"+d.ID, nil, d)
	return d, nil
}

// Transition moves a defect through the machine. Effects (spec 12):
//   - known: policy mutes for explicitly linked cases
//   - fixed: fixed_at set, defect-driven mutes lifted
//   - verified: verified_at set; defect-driven mutes lifted TOO - manual
//     verify is allowed from any state (known included, skipping fixed),
//     so the fixed-time lift cannot be assumed to have run
//   - invalid: defect-driven mutes lifted (a voided defect suppresses nothing)
func (s *Service) Transition(ctx context.Context, actor, project, id, to, note string) (*Defect, error) {
	if !validState(to) {
		return nil, badReq("invalid target state %q (new|known|fixed|verified|invalid)", to)
	}
	// The visibility pre-check reads the READ pool and must run BEFORE the
	// write tx opens: holding the write pool's BEGIN IMMEDIATE lock across
	// a read-pool query deadlocks the SQLite driver when a background pass
	// (the retriage lane) contends for the writer — the read burns the
	// whole busy timeout (the locked-517 discipline, add-fingerprint-types
	// round: the every-type claims widened the lane's write windows enough
	// to surface it).
	if _, _, _, _, _, err := s.GetDefect(ctx, project, id); err != nil {
		return nil, err
	}
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	seq := ids.NewEventSequencer()
	d, err := s.defectTx(ctx, tx, project, id)
	if err != nil {
		return nil, err
	}
	if !transitionAllowed(d.State, to) {
		return nil, conflict("transition %s → %s is not allowed (machine: new→known→fixed→verified, +invalid; reopen: fixed/verified→known)",
			d.State, to)
	}
	from := d.State // snapshot before transitionTx mutates d.State
	if err := s.transitionTx(ctx, tx, seq, d, to, actor, note, false); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	// Audit AFTER commit: the writer shares the serialized write pool, so an
	// in-tx audit would self-deadlock on the single connection.
	s.auditf(ctx, actor, "defect.transition", "defect:"+d.ID, from, to)
	return d, nil
}

// transitionTx applies one validated transition's writes + effects.
// systemActor marks consumer-driven transitions (reopen) for the log.
//
// The human-reopen law (add-resolution-policies): a reopen whose actor
// is human-in-origin (anything but `system` and `plugin:*`) pins
// verify_exempt - automation never auto-verifies this defect again
// until a human verifies or voids it. The system's own recurrence
// reopen never pins (it is automation, not judgment).
func (s *Service) transitionTx(ctx context.Context, tx *sql.Tx, seq *ids.EventSequencer,
	d *Defect, to, actor, note string, systemActor bool) error {
	from := d.State
	now := nowMillis()
	switch to {
	case StateFixed:
		if _, err := tx.ExecContext(ctx, s.db.Rebind(`UPDATE defects SET state = ?, fixed_at = ?, updated_at = ? WHERE id = ?`), to, now, now, d.ID); err != nil {
			return fmt.Errorf("transition: %w", err)
		}
		v := now
		d.FixedAt = &v
		// Milestone stamp (add-analytics-foundations): the FIXED context —
		// the run of the defect's LATEST occurrence (the fix verifiably
		// postdates that run; the honest upper bound a triage queue knows).
		// Written UNCONDITIONALLY — NULL when the run is unassigned or the
		// hook is unwired — so a re-fix after a regression CLEARS a stale
		// stamp instead of keeping the previous fix's (the LAST fix's
		// context is current truth, assigned or not). A stamp-write failure
		// logs and never fails the transition — the optional-column law.
		fixedMst := nullableMilestone(s.milestoneOfRun(ctx, lastOccurrenceRunTx(ctx, tx, s.db.Rebind, d.ID)))
		if _, serr := tx.ExecContext(ctx, s.db.Rebind(`UPDATE defects SET fixed_milestone_id = ? WHERE id = ?`), fixedMst, d.ID); serr != nil {
			s.log.Warn("defect fixed milestone stamp degraded to skip",
				"defect", d.ID, "err", serr.Error())
		}
		// Defect-driven mutes lift on fixed (spec: mutes it drove are
		// lifted and affected cases re-evaluate on the next run).
		if err := liftDefectMutesTx(ctx, tx, s.db.Rebind, d.ID, "defect-fixed"); err != nil {
			return err
		}
	case StateVerified:
		if _, err := tx.ExecContext(ctx, s.db.Rebind(`UPDATE defects SET state = ?, verified_at = ?, verify_exempt = 0, updated_at = ? WHERE id = ?`), to, now, now, d.ID); err != nil {
			return fmt.Errorf("transition: %w", err)
		}
		v := now
		d.VerifiedAt = &v
		d.VerifyExempt = false // a verify (human or machine) ends the exemption
		// Manual verify is allowed from ANY state - it can skip fixed, so
		// the fixed-time lift may never have run. Verified defects drive no
		// mutes either way; lift here like fixed/invalid do.
		if err := liftDefectMutesTx(ctx, tx, s.db.Rebind, d.ID, "defect-verified"); err != nil {
			return err
		}
	case StateKnown:
		if isReopen(from) && humanReopenActor(actor) {
			// THE LAW: automation never fights the human. The pin survives
			// the next fix - THAT verify belongs to a human, not the streak.
			if _, err := tx.ExecContext(ctx, s.db.Rebind(`UPDATE defects SET state = ?, verify_exempt = 1, updated_at = ? WHERE id = ?`), to, now, d.ID); err != nil {
				return fmt.Errorf("transition: %w", err)
			}
			d.VerifyExempt = true
			note = firstNonEmpty(note, from+" → "+to) + " - pinned exempt from auto-verify (human reopen)"
		} else {
			if _, err := tx.ExecContext(ctx, s.db.Rebind(`UPDATE defects SET state = ?, updated_at = ? WHERE id = ?`), to, now, d.ID); err != nil {
				return fmt.Errorf("transition: %w", err)
			}
		}
	default:
		if _, err := tx.ExecContext(ctx, s.db.Rebind(`UPDATE defects SET state = ?, updated_at = ? WHERE id = ?`), to, now, d.ID); err != nil {
			return fmt.Errorf("transition: %w", err)
		}
		if to == StateInvalid {
			// a void ends any exemption (invalid → new starts a fresh,
			// non-exempt lifetime - the human said the defect is a defect
			// again, not that automation must stay hands-off)
			if _, err := tx.ExecContext(ctx, s.db.Rebind(`UPDATE defects SET verify_exempt = 0 WHERE id = ?`), d.ID); err != nil {
				return fmt.Errorf("transition: %w", err)
			}
			d.VerifyExempt = false
			if err := liftDefectMutesTx(ctx, tx, s.db.Rebind, d.ID, "defect-invalid"); err != nil {
				return err
			}
		}
	}
	d.State = to
	d.UpdatedAt = now
	if err := emit(ctx, tx, s.db.Rebind, seq, EventDefectStateChanged, d.ProjectID, "", actor, map[string]any{
		"defectId": d.ID, "from": from, "to": to,
	}); err != nil {
		return err
	}
	if note == "" {
		note = from + " → " + to
	}
	if err := triageRow(ctx, tx, s.db.Rebind, d.ProjectID, d.ID, "", actor, note); err != nil {
		return err
	}
	_ = systemActor // reopen path logs through the triage row only
	return nil
}

// isReopen names the machine's reopen edge: fixed/verified → known.
func isReopen(from string) bool {
	return from == StateFixed || from == StateVerified
}

// recurrenceAnchor answers the transition time the backfill's history
// mode compares against: verified_at for verified (the later anchor —
// manual verify can skip fixed), fixed_at for fixed. Zero when the
// machine recorded none (legacy rows): the comparison then never
// suppresses a reopen — the write is the signal, and silencing it
// would resurrect the old silent-defect bug.
func (d *Defect) recurrenceAnchor() int64 {
	anchor := d.FixedAt
	if d.State == StateVerified {
		anchor = d.VerifiedAt
	}
	if anchor == nil {
		return 0
	}
	return *anchor
}

// lastOccurrenceRunTx answers the run of the defect's most recent
// occurrence ("" when none) — the fixed-stamp context (read inside the
// transition transaction; a read failure degrades to no stamp, never a
// failed transition). MATCH rows only (the re-review's spot 2): a
// custom/manual link's created_at is the WRITE time (a backfill on an
// old result), never the occurrence's truth.
func lastOccurrenceRunTx(ctx context.Context, tx *sql.Tx, rebind func(string) string, defectID string) string {
	var runID string
	err := tx.QueryRowContext(ctx, rebind(`SELECT testrun_id FROM defect_occurrences WHERE defect_id = ? AND link_kind = 'match'
		 ORDER BY created_at DESC, result_id DESC LIMIT 1`), defectID).Scan(&runID)
	if err != nil {
		return ""
	}
	return runID
}

// humanReopenActor answers whether an actor is a person (or something
// acting on one) rather than automation: `system` is the triage
// consumer's recurrence reopen; `plugin:*` is another automation;
// everything else - user:<id>, the bootstrap admin, a key, a tracker
// acting for the person who moved the issue - is human-in-origin, and
// the law exempts humans, generously: when in doubt, do not fight.
func humanReopenActor(actor string) bool {
	return actor != ActorSystem && !strings.HasPrefix(actor, "plugin:")
}

// BulkDefects applies transitions or category reassignment to many
// defects (the queue's bulk assign).
func (s *Service) BulkDefects(ctx context.Context, actor, project, action, to, category, note string, ids []string) (applied, failed int, err error) {
	if len(ids) == 0 {
		return 0, 0, badReq("ids must not be empty")
	}
	if len(ids) > 500 {
		return 0, 0, badReq("bulk cap is 500 ids per call")
	}
	switch action {
	case "transition":
		for _, id := range ids {
			if _, aerr := s.Transition(ctx, actor, project, id, to, note); aerr != nil {
				failed++
				s.log.Warn("bulk defect transition failed", "id", id, "err", aerr.Error())
				continue
			}
			applied++
		}
	case "category":
		if !validCategory(category) {
			return 0, 0, badReq("invalid category %q", category)
		}
		tx, terr := s.db.Write.BeginTx(ctx, nil)
		if terr != nil {
			return 0, 0, terr
		}
		defer func() { _ = tx.Rollback() }()
		for _, id := range ids {
			res, xerr := tx.ExecContext(ctx, s.db.Rebind(`UPDATE defects SET category = ?, updated_at = ? WHERE id = ? AND project_id = ?`),
				category, nowMillis(), id, project)
			if xerr != nil {
				return 0, 0, xerr
			}
			if n, _ := res.RowsAffected(); n > 0 {
				applied++
				if err := triageRow(ctx, tx, s.db.Rebind, project, id, "", actor, firstNonEmpty(note, "category → "+category)); err != nil {
					return 0, 0, err
				}
			}
		}
		if err := tx.Commit(); err != nil {
			return 0, 0, err
		}
		s.auditf(ctx, actor, "defect.bulk", "defects", nil, map[string]any{"action": action, "count": applied})
	default:
		return 0, 0, badReq("action must be transition or category, got %q", action)
	}
	return applied, failed, nil
}

// --- links & scopes -----------------------------------------------------------

// AddLink links one case (N:M).
func (s *Service) AddLink(ctx context.Context, actor, project, defectID, caseID string) error {
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	seq := ids.NewEventSequencer()
	if _, err := s.defectTxVis(ctx, tx, project, defectID); err != nil {
		return err
	}
	if err := s.linkCaseTx(ctx, tx, seq, project, defectID, caseID, actor); err != nil {
		return err
	}
	if err := triageRow(ctx, tx, s.db.Rebind, project, defectID, "", actor, "link case "+caseID); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	s.auditf(ctx, actor, "defect.link", "defect:"+defectID, nil, caseID)
	return nil
}

// RemoveLink drops one case link.
func (s *Service) RemoveLink(ctx context.Context, actor, project, defectID, caseID string) error {
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := s.defectTxVis(ctx, tx, project, defectID); err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx, s.db.Rebind(`DELETE FROM defect_links WHERE defect_id = ? AND case_id = ?`), defectID, caseID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return notFound("link", caseID)
	}
	seq := ids.NewEventSequencer()
	if err := emit(ctx, tx, s.db.Rebind, seq, EventDefectUpdated, project, "", actor, map[string]any{
		"defectId": defectID, "change": "unlink", "caseId": caseID,
	}); err != nil {
		return err
	}
	if err := triageRow(ctx, tx, s.db.Rebind, project, defectID, "", actor, "unlink case "+caseID); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	s.auditf(ctx, actor, "defect.unlink", "defect:"+defectID, caseID, nil)
	return nil
}

// parseScopes parses ["label:severity=blocker", "rsql:branch==main", "project:acme"].
func parseScopes(specs []string) ([]DefectScope, *ingest.APIError) {
	var out []DefectScope
	for _, sp := range specs {
		i := strings.IndexByte(sp, ':')
		if i <= 0 || i == len(sp)-1 {
			return nil, badReq("scope %q must be type:value (label:… | rsql:… | project:…)", sp)
		}
		typ, val := sp[:i], strings.TrimSpace(sp[i+1:])
		sc := DefectScope{ScopeType: typ, ScopeValue: val}
		switch typ {
		case ScopeLabel:
			if val == "" {
				return nil, badReq("label scope needs name or name=value")
			}
		case ScopeRSQL:
			if _, err := MatchProps(val, map[string]string{}); err != nil {
				return nil, badReq("rsql scope %q: %v", val, err)
			}
		case ScopeProject:
			if val == "" {
				return nil, badReq("project scope needs a project id")
			}
		default:
			return nil, badReq("scope type %q must be label|rsql|project", typ)
		}
		out = append(out, sc)
	}
	return out, nil
}

func addScopeTx(ctx context.Context, tx *sql.Tx, rebind func(string) string, defectID string, sc DefectScope) error {
	_, err := tx.ExecContext(ctx, rebind(`INSERT INTO defect_scopes (id, defect_id, scope_type, scope_value) VALUES (?, ?, ?, ?)`),
		ids.New(), defectID, sc.ScopeType, sc.ScopeValue)
	return err
}

// AddScope attaches one scope rule to a defect.
func (s *Service) AddScope(ctx context.Context, actor, project, defectID, typ, value string) error {
	scopes, aerr := parseScopes([]string{typ + ":" + value})
	if aerr != nil {
		return aerr
	}
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := s.defectTxVis(ctx, tx, project, defectID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, s.db.Rebind(`INSERT INTO defect_scopes (id, defect_id, scope_type, scope_value) VALUES (?, ?, ?, ?)`),
		ids.New(), defectID, scopes[0].ScopeType, scopes[0].ScopeValue); err != nil {
		return fmt.Errorf("add scope: %w", err)
	}
	seq := ids.NewEventSequencer()
	if err := emit(ctx, tx, s.db.Rebind, seq, EventDefectUpdated, project, "", actor, map[string]any{
		"defectId": defectID, "change": "scope", "scope": typ + ":" + value,
	}); err != nil {
		return err
	}
	if err := triageRow(ctx, tx, s.db.Rebind, project, defectID, "", actor, "add scope "+typ+":"+value); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	s.auditf(ctx, actor, "defect.scope", "defect:"+defectID, nil, typ+":"+value)
	return nil
}

// RemoveScope drops one scope rule.
func (s *Service) RemoveScope(ctx context.Context, actor, project, defectID, scopeID string) error {
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := s.defectTxVis(ctx, tx, project, defectID); err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx, s.db.Rebind(`DELETE FROM defect_scopes WHERE id = ? AND defect_id = ?`), scopeID, defectID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return notFound("scope", scopeID)
	}
	if err := triageRow(ctx, tx, s.db.Rebind, project, defectID, "", actor, "remove scope "+scopeID); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	s.auditf(ctx, actor, "defect.unscope", "defect:"+defectID, scopeID, nil)
	return nil
}

func firstNonEmpty(ss ...string) string {
	for _, s := range ss {
		if s != "" {
			return s
		}
	}
	return ""
}

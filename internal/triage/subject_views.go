package triage

// subject_views.go — the suggestion/mute read surfaces that back the
// detail v2 tabs (openspec add-defect-view-refactoring V2-B2 + V2-B3,
// owner ruling Q8 "always show activity"): the suggestion's own
// occurrence feed (Q7: a NEW per-suggestion endpoint, not the case
// history with marks — case_scoped off, a suggestion spans test cases),
// the subject-scoped activity feeds (suggestions and mutes read the
// SAME append-only triage log the defect tab reads, one lane extended
// with migration 00037's suggestion_id ref), the suggestion twin of the
// root-cause group (the Signature tab's "Merge into this defect" list),
// and the effective-anchor answer the Signature tab tags its windows
// with. Gates mirror the defect views: GetSuggestion/GetDefect carry
// project scope + standing boundary — an invisible subject is the same
// honest 404 everywhere, and rows add the hidden seam.

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

// --- suggestion occurrences (V2-B2, Q7) ------------------------------------------

// suggOccSelectSQL is the flat occurrence-row shape (OccurrenceView's
// columns) straight off test_results — a suggestion has no
// defect_occurrences rows of its own; its feed IS the set of results
// the suggestion aggregates. branchPropSQL's rule (the `branch`
// testRun property, last source wins) is re-keyed on the joined alias.
const suggBranchSQL = `COALESCE((SELECT p.value FROM testrun_properties p
	WHERE p.testrun_id = l.id AND p.key = 'branch'
	ORDER BY p.source DESC LIMIT 1), '')`

const suggOccSelectSQL = `SELECT r.id, r.case_id, COALESCE(c.full_name,''), r.testrun_id,
	COALESCE(l.title,''), ` + suggBranchSQL + `,
	COALESCE(r.status,''), COALESCE(r.duration_ms,0), COALESCE(r.message,''), r.created_at,
	COALESCE(l.cnt_total,0), r.stable_key, COALESCE(r.trace,'')
FROM test_results r
	JOIN test_cases c ON c.id = r.case_id
	JOIN testruns l ON l.id = r.testrun_id
	WHERE r.project_id = ? AND r.hidden = 0 AND l.hidden = 0`

// SuggestionOccurrenceStatuses bounds the scope-kind feed (and the
// fingerprint feed's honesty check): suggestions are minted from
// failed/broken results only.
const SuggestionOccurrenceStatuses = `('failed','broken')`

// messageKeyOfFirstLine hashes the stored signature's status + FIRST
// normalized message line in model.ResultMessageKey's exact form (the
// "m1" domain, one line, tokens as-is — normalization is idempotent, so
// re-hashing the stored line reproduces the key frozen on test_results
// at insert). This is the SQL prefilter for the fingerprint feed: a
// fingerprint-match implies the same status and first message line
// (fingerprint-match ⇒ signature-line equality ⇒ first-line equality),
// so the indexed message_key never drops a true match while keeping the
// candidate scan off the full failure history.
func messageKeyOfFirstLine(sig SignatureInfo) string {
	first := ""
	if len(sig.Message) > 0 {
		first = sig.Message[0]
	}
	h := sha256.New()
	h.Write([]byte("m1\n"))
	h.Write([]byte(strings.ToLower(strings.TrimSpace(sig.Status))))
	h.Write([]byte("\n"))
	h.Write([]byte(first))
	h.Write([]byte("\n"))
	return hex.EncodeToString(h.Sum(nil))
}

// ListSuggestionOccurrences pages the results a suggestion aggregates,
// newest-first by (created_at, result id) — order=asc flips. BodyDiffers
// is always false: a suggestion has no first-occurrence anchor to diff
// against (the sample is a shape, not a row); the differs mark is a
// defect-tab feature.
//
// scope "runs" (fix-defect-runs-parity) swaps the row set for the
// shared runs universe (listSuggestionRuns): the suggestion mounts the
// SAME Test runs surface a confirmed defect mounts, wire for wire —
// every other value keeps this flat occurrence walk.
//
//   - kind fingerprint: the project's failed/broken results whose
//     computed fingerprint equals the suggestion's stored hash — across
//     test cases when case_scoped is off (Q7's ruling). Candidates are
//     prefetched through the indexed message_key (messageKeyOfFirstLine
//     — a necessary condition of fingerprint equality), then each row's
//     fingerprint is recomputed under the project's EFFECTIVE config and
//     compared exactly. A knob flip that predates the recompute pass
//     under-reports (the flip law's answer is the recompute, never a
//     guess); total is the aggregator's own occurrence counter, so rows
//     can fall below it under retention pruning or hiding.
//   - kind scope: the case's failed/broken results (the human judges
//     the case's failures against the defect's scope); exact total.
//   - kind verify: no result set is its subject — an honest empty feed.
func (s *Service) ListSuggestionOccurrences(ctx context.Context, project, id, scope, order, cursor string, limit int) (*OccurrencePage, error) {
	sg, err := s.GetSuggestion(ctx, project, id)
	if err != nil {
		return nil, err
	}
	if scope == "runs" {
		return s.listSuggestionRuns(ctx, sg, cursor, limit)
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	asc := order == "asc"
	page := &OccurrencePage{Items: []OccurrenceView{}, Limit: limit, Total: 0}
	if sg.Kind == "verify" {
		return page, nil // no occurrence feed: the subject is a defect's green-evidence window
	}

	// The candidate set + exact-match filter per kind.
	where := []string{"r.project_id = ?", "r.hidden = 0", "l.hidden = 0"}
	args := []any{project}
	var total int64
	exact := func(view OccurrenceView, stableKey, message, trace string) bool { return true }
	if sg.Kind == "scope" {
		where = append(where, "r.case_id = ?", "r.status IN "+SuggestionOccurrenceStatuses)
		args = append(args, sg.CaseID)
		if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
			`SELECT COUNT(*) FROM test_results r JOIN testruns l ON l.id = r.testrun_id
			 WHERE `+strings.Join(where, " AND ")), args...).Scan(&total); err != nil {
			return nil, fmt.Errorf("count suggestion occurrences: %w", err)
		}
	} else {
		if sg.Fingerprint == "" {
			return page, nil // a patternless row (legacy/manual) claims no results
		}
		sig := SignatureInfo{Status: sg.SampleStatus, Message: []string{sg.SampleMessage}}
		if sg.Signature != nil {
			sig = *sg.Signature
		}
		where = append(where, "r.message_key = ?")
		args = append(args, messageKeyOfFirstLine(sig))
		total = sg.Occurrences // the aggregator's own count (hidden/retention rows hide from the list, not the counter)
		cfg := s.fpCfgFor(ctx, s.db.Read, project)
		want := fpShape{fpType: fpTypeOrTop(sg.FpType), hash: sg.Fingerprint}
		exact = func(view OccurrenceView, stableKey, message, trace string) bool {
			return FingerprintOfType(cfg, s.detectors, want.fpType, stableKey, view.Status, message, trace) == want.hash
		}
	}

	// Keyset walk over (created_at, r.id): resume AFTER the last row the
	// previous page returned (match or not — the cursor names the scan
	// position, so skipped non-matches never re-appear).
	fingerprint := "suggestion-occurrences/" + id + "/" + order
	if cursor != "" {
		vals, aerr := decodeCursorT(cursor, fingerprint)
		if aerr != nil {
			return nil, aerr
		}
		curAt := vals[0].(int64)
		curRID, _ := vals[1].(string)
		if asc {
			where = append(where, "(r.created_at > ? OR (r.created_at = ? AND r.id > ?))")
		} else {
			where = append(where, "(r.created_at < ? OR (r.created_at = ? AND r.id < ?))")
		}
		args = append(args, curAt, curAt, curRID)
	}
	dir := "DESC"
	if asc {
		dir = "ASC"
	}
	q := suggOccSelectSQL + ` AND ` + strings.Join(where[1:], " AND ") + // where[0] is the project arg, already bound above
		` ORDER BY r.created_at ` + dir + `, r.id ` + dir

	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(q), args...)
	if err != nil {
		return nil, fmt.Errorf("list suggestion occurrences: %w", err)
	}
	defer func() { _ = rows.Close() }()
	page.Total = total
	// The scan cap bounds one page's candidate walk (same-message-key
	// failures, hashed one by one): a pathological project cannot turn a
	// page into a full-table hash. Tripping the cap emits the cursor at
	// the last SCANNED row — the walk continues honestly on the next
	// page, never silently ends.
	const scanCap = 10000
	scanned := 0
	var lastReturned *OccurrenceView // last MATCH returned — the probe cursor resumes after it
	var lastScanned *OccurrenceView  // last row examined — the cap cursor resumes after it
	found := 0
	for rows.Next() {
		scanned++
		if scanned > scanCap {
			if lastScanned != nil && page.Cursor == "" {
				page.Cursor = encodeCursorT(fingerprint, strconvI64(lastScanned.CreatedAt), lastScanned.ResultID)
			}
			break
		}
		var v OccurrenceView
		var stableKey, message, trace string
		if err := rows.Scan(&v.ResultID, &v.CaseID, &v.CaseName, &v.TestRunID,
			&v.RunTitle, &v.Branch, &v.Status, &v.DurationMS, &message, &v.CreatedAt,
			&v.RunTotal, &stableKey, &trace); err != nil {
			return nil, fmt.Errorf("scan suggestion occurrence: %w", err)
		}
		sv := v
		lastScanned = &sv
		if !exact(v, stableKey, message, trace) {
			continue
		}
		v.MessageFirstLine = boundText(firstLine(message), 300)
		if found == limit {
			// the probe row: hasNext only — the cursor names the last
			// RETURNED match so the next page resumes before this row
			// (it is a match; it must appear on the next page).
			page.Cursor = encodeCursorT(fingerprint,
				strconvI64(lastReturned.CreatedAt), lastReturned.ResultID)
			break
		}
		page.Items = append(page.Items, v)
		sv2 := v
		lastReturned = &sv2
		found++
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return page, nil
}

// --- subject activity (V2-B3, Q8: always show) ------------------------------------

// SuggestionActivity pages a suggestion's action feed: the append-only
// triage log's suggestion-keyed rows (confirm/dismiss carry actor, note
// and result context since 00037) PLUS two honest synthesized events
// read off the suggestion row itself — "created" (the matcher's mint:
// machine-actor, first_seen) and, only when the resolution predates the
// keyed log (legacy rows), the resolved event. A suggestion-keyed row
// written at or after resolved_at suppresses the synthesis (the real
// row IS the resolution; confirm writes its triage row inside the same
// transaction, at created_at >= resolved_at — never both).
func (s *Service) SuggestionActivity(ctx context.Context, project, id string, limit, offset int) ([]ActivityEntry, int64, error) {
	sg, err := s.GetSuggestion(ctx, project, id)
	if err != nil {
		return nil, 0, err
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	var dbTotal int64
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM triage WHERE project_id = ? AND suggestion_id = ?`),
		project, id).Scan(&dbTotal); err != nil {
		return nil, 0, fmt.Errorf("count suggestion activity: %w", err)
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT id, COALESCE(actor,''), note, COALESCE(result_id,''), created_at
		 FROM triage WHERE project_id = ? AND suggestion_id = ?
		 ORDER BY created_at DESC, id LIMIT ?`),
		project, id, offset+limit)
	if err != nil {
		return nil, 0, fmt.Errorf("list suggestion activity: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var dbRows []ActivityEntry
	keyedResolution := false
	for rows.Next() {
		var a ActivityEntry
		if err := rows.Scan(&a.ID, &a.Actor, &a.Note, &a.ResultID, &a.CreatedAt); err != nil {
			return nil, 0, err
		}
		if sg.ResolvedAt != nil && a.CreatedAt >= *sg.ResolvedAt {
			keyedResolution = true
		}
		dbRows = append(dbRows, a)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	synth := []ActivityEntry{{
		ID: "", Actor: ActorSystem, ResultID: sg.ResultID, CreatedAt: sg.FirstSeenAt,
		Note: subjectOpenNote(sg),
	}}
	if sg.ResolvedAt != nil && !keyedResolution {
		synth = append(synth, ActivityEntry{
			ID: "", Actor: sg.ResolvedBy, ResultID: sg.ResultID, CreatedAt: *sg.ResolvedAt,
			Note: sg.State + " (resolution predates the keyed activity log)",
		})
	}
	total := dbTotal + int64(len(synth))
	all := append(append([]ActivityEntry(nil), dbRows...), synth...)
	sortActivityDesc(all)
	out := []ActivityEntry{}
	for i := offset; i < len(all) && len(out) < limit; i++ {
		out = append(out, all[i])
	}
	return out, total, nil
}

// subjectOpenNote is the synthesized mint event's copy per kind.
func subjectOpenNote(sg *Suggestion) string {
	switch sg.Kind {
	case "scope":
		return "opened by the matcher — the case's failure sits inside defect " + sg.DefectID + "'s scope"
	case "verify":
		return "opened by the resolution policy — defect " + sg.DefectID + " passed its withinDays bound without N green runs"
	default:
		if sg.Confidence == ConfidenceMedium && sg.DefectID != "" {
			return "opened by the matcher — no defect matched the signature; the message matches defect " + sg.DefectID + " (merge candidate)"
		}
		return "opened by the matcher — no defect matched this failure signature"
	}
}

// sortActivityDesc orders a merged feed newest-first (id ties, like the
// SQL's ORDER BY created_at DESC, id).
func sortActivityDesc(rows []ActivityEntry) {
	for i := 1; i < len(rows); i++ {
		for j := i; j > 0 && (rows[j].CreatedAt > rows[j-1].CreatedAt ||
			(rows[j].CreatedAt == rows[j-1].CreatedAt && rows[j].ID > rows[j-1].ID)); j-- {
			rows[j], rows[j-1] = rows[j-1], rows[j]
		}
	}
}

// MuteActivity pages a mute's action feed. While a mute lives, its row
// IS the record (created_by/created_at/reason), so the feed serves the
// synthesized created event — the Activity tab lights up the moment the
// subject exists (Q8's "always"), with zero write-path churn. A lifted
// or expired mute deletes its row (the subject is gone — its feed 404s
// with it); the lift itself lands on the DEFECT's feed for driven mutes
// (liftDefectMutesTx) and in the project log otherwise.
func (s *Service) MuteActivity(ctx context.Context, project, id string, limit, offset int) ([]ActivityEntry, int64, error) {
	m, err := s.getMute(ctx, project, id)
	if err != nil {
		return nil, 0, err
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	note := "muted case " + m.CaseID
	if m.CaseName != "" {
		note = "muted case " + m.CaseName
	}
	note += ": " + m.Reason
	if m.DefectID != "" {
		note += " (defect " + m.DefectID + " driven)"
	}
	feed := []ActivityEntry{{ID: "", Actor: m.CreatedBy, Note: note, CreatedAt: m.CreatedAt}}
	total := int64(len(feed))
	var out []ActivityEntry
	for i := offset; i < len(feed) && len(out) < limit; i++ {
		out = append(out, feed[i])
	}
	if out == nil {
		out = []ActivityEntry{}
	}
	return out, total, nil
}

// getMute loads one mute (project-scoped; the mutes plane carries no
// standing boundary — the same law ListMutes reads under).
func (s *Service) getMute(ctx context.Context, project, id string) (*Mute, error) {
	m, err := scanMute(s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT m.id, m.project_id, m.case_id, COALESCE(c.full_name,''), COALESCE(m.scope,''), m.reason,
		 m.until, COALESCE(m.defect_id,''), COALESCE(m.created_by,''), m.created_at
		 FROM mutes m JOIN test_cases c ON c.id = m.case_id
		 WHERE m.project_id = ? AND m.id = ?`), project, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, notFound("mute", id)
	}
	if err != nil {
		return nil, fmt.Errorf("get mute: %w", err)
	}
	return m, nil
}

// strconvI64 is the tiny local alias that keeps the cursor encode
// call sites readable (strconv lives in the callers' import budget).
func strconvI64(v int64) string {
	return fmt.Sprintf("%d", v)
}

// --- the suggestion twin of the root-cause group (V2-B1's feed) -------------------

// SuggestionRootCauseView is the suggestion's sibling list: the
// mergeable defects sharing its root-cause signature — each row the
// "Merge into this defect" verb confirms into (ConfirmSuggestionInto).
type SuggestionRootCauseView struct {
	Key         string            `json:"key"`
	Defects     []RootCauseMember `json:"defects"`
	DefectTotal int64             `json:"defectTotal"`
}

// rootCauseMembers scans the mergeable (new/known/fixed) defects of one
// project sharing a root-cause key, newest-occurrence-weighted, capped
// at 25 — the shared core of the defect group and the suggestion twin.
func (s *Service) rootCauseMembers(ctx context.Context, project, key, excludeDefectID string) ([]RootCauseMember, int64, error) {
	where := []string{"project_id = ?", "root_cause_key = ?",
		"state IN ('" + StateNew + "','" + StateKnown + "','" + StateFixed + "')"}
	args := []any{project, key}
	if excludeDefectID != "" {
		where = append(where, "id <> ?")
		args = append(args, excludeDefectID)
	}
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
		return nil, 0, fmt.Errorf("root-cause group count: %w", err)
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT id, title, state, occurrences,
			(SELECT COUNT(*) FROM defect_links dl WHERE dl.defect_id = defects.id)
		 FROM defects WHERE `+w+`
		 ORDER BY occurrences DESC, created_at LIMIT 25`), args...)
	if err != nil {
		return nil, 0, fmt.Errorf("root-cause group list: %w", err)
	}
	defer func() { _ = rows.Close() }()
	members := []RootCauseMember{}
	for rows.Next() {
		var m RootCauseMember
		if err := rows.Scan(&m.ID, &m.Title, &m.State, &m.Occurrences, &m.CaseCount); err != nil {
			return nil, 0, fmt.Errorf("root-cause group row: %w", err)
		}
		members = append(members, m)
	}
	return members, total, rows.Err()
}

// RootCauseGroupForSuggestion answers the Signature tab's section E
// when the subject is a suggestion: which mergeable defects share its
// root-cause window (each row's verb confirms INTO that defect). Key
// resolution mirrors the defect group: the stored root_cause_key, with
// the stored signature as the pre-recompute fallback.
func (s *Service) RootCauseGroupForSuggestion(ctx context.Context, project, id string) (*SuggestionRootCauseView, error) {
	sg, err := s.GetSuggestion(ctx, project, id)
	if err != nil {
		return nil, err
	}
	var colKey string
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COALESCE(root_cause_key,'') FROM triage_suggestions WHERE project_id = ? AND id = ?`),
		project, id).Scan(&colKey); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("suggestion root-cause key: %w", err)
	}
	key := colKey
	if key == "" && sg.Signature != nil {
		key = RootCauseKeyOf(*sg.Signature)
	}
	if key == "" {
		return &SuggestionRootCauseView{Key: "", Defects: []RootCauseMember{}, DefectTotal: 0}, nil
	}
	members, total, err := s.rootCauseMembers(ctx, project, key, "")
	if err != nil {
		return nil, err
	}
	return &SuggestionRootCauseView{Key: key, Defects: members, DefectTotal: total}, nil
}

// --- the effective anchor on the wire (v2 review ledgered minor) ------------------

// SignatureAnchorView answers "which window is the matching key": the
// configured knob word (top | bottom | auto), the anchor EFFECTIVE for
// this subject's status (auto resolves by fail type — broken → bottom,
// failed → top), and the plane that set it. The Signature tab tags its
// two windows [matching key] / [info only] from effectiveAnchor —
// never a hard-coded guess.
type SignatureAnchorView struct {
	Anchor          string `json:"anchor"`
	EffectiveAnchor string `json:"effectiveAnchor"`
	Plane           string `json:"plane"` // project | space | org | global | default
}

// SignatureAnchorFor resolves the anchor view for one subject status.
// The planes resolve through the detection-policy chain (instance >
// org > space > project — the innermost SignatureAnchor wins; corrupt
// planes skip with the rate-limited warn, matching never 500s on a
// bad row) and the answer names the plane it came from.
func (s *Service) SignatureAnchorFor(ctx context.Context, project, status string) SignatureAnchorView {
	anchor := s.cfg.Fingerprint.SignatureAnchor
	plane := "default"
	if gp, set, err := s.GlobalFingerprintPolicy(ctx); err != nil {
		s.fpPlaneWarn("global", "signature anchor: global row ignored", "err", err.Error())
	} else if set && gp.SignatureAnchor != "" {
		anchor, plane = gp.SignatureAnchor, "global"
	}
	scope, scErr := projectScopeTx(ctx, s.db.Read, s.db.Rebind, project)
	if scErr != nil {
		s.fpPlaneWarn("scope:"+project, "signature anchor: the project scope read failed — resolving without the org/space planes",
			"project", project, "err", scErr.Error())
	}
	if op, set, err := orgFingerprintPolicyTx(ctx, s.db.Read, s.db.Rebind, scope.org); err != nil {
		s.fpPlaneWarn("org:"+scope.org, "signature anchor: org row ignored", "org", scope.org, "err", err.Error())
	} else if set && op.SignatureAnchor != "" {
		anchor, plane = op.SignatureAnchor, "org"
	}
	if sp, set, err := spaceFingerprintPolicyTx(ctx, s.db.Read, s.db.Rebind, scope.space); err != nil {
		s.fpPlaneWarn("space:"+scope.space, "signature anchor: space row ignored", "space", scope.space, "err", err.Error())
	} else if set && sp.SignatureAnchor != "" {
		anchor, plane = sp.SignatureAnchor, "space"
	}
	if pp, set, err := projectFingerprintPolicy(ctx, s.db.Read, s.db.Rebind, project); err != nil {
		s.fpPlaneWarn("project:"+project, "signature anchor: project row ignored", "project", project, "err", err.Error())
	} else if set && pp.SignatureAnchor != "" {
		anchor, plane = pp.SignatureAnchor, "project"
	}
	if anchor == "" {
		anchor = AnchorTop
	}
	return SignatureAnchorView{
		Anchor:          anchor,
		EffectiveAnchor: FingerprintConfig{SignatureAnchor: anchor}.anchor(status),
		Plane:           plane,
	}
}

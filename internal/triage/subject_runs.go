package triage

// subject_runs.go — the ONE runs-universe walker (openspec
// fix-defect-runs-parity): the wire behind the Test runs tab's
// "Test runs | Tests" surface, shared by every subject kind. The defect
// walk (listDefectRuns, owner round 2026-11-10 items 1+3+5) and the
// suggestion's runs scope (this change: a suggestion is a defect that
// is not confirmed yet — the surfaces must not fork) are the SAME walk
// over different case sets and match classifiers:
//
//   - the case set: defect = linked ∪ affected; suggestion = the cases
//     its shape actually lives in (exact fingerprint matches for the
//     fingerprint kind, the one scoped case for the scope kind);
//   - the match classifier: defect = the defect_occurrences join;
//     suggestion = the fingerprint predicate itself (a suggestion has
//     no occurrence rows — its feed IS the set of results it
//     aggregates);
//   - everything else — the newest-run-first keyset paging, the
//     latest-attempt-per-pair row law, the retry-law attempt lists,
//     the run-properties fold, the honest ran/passed/skipped
//     derivations — is identical by construction (ONE walker, not a
//     family of copies).
//
// The mute subject mounts the SAME client component through the
// query-plane case history (the mute's universe IS its case's results;
// no triage wire is minted for it).

import (
	"context"
	"fmt"
)

// runsClassifyRow is one probed result's raw match inputs — everything
// a subject's classifier needs (the fingerprint predicate hashes the
// raw text; the defect's occurrence join ignores it).
type runsClassifyRow struct {
	rid, status, stableKey, message, trace, messageKey string
}

// runsClassifier answers which probed rids are the subject's matches.
// Non-matches derive ran/passed/skipped from status by the shared law
// (the walker owns that derivation — classifiers only answer "match").
type runsClassifier func(ctx context.Context, probes []runsClassifyRow) (map[string]bool, error)

// subjectRunsSpec is one subject's runs-universe definition.
type subjectRunsSpec struct {
	// cursorFingerprint names the walk (cursor validation)
	cursorFingerprint string
	// caseSetSQL is embedded by the walker as `IN (<caseSetSQL>)`: either
	// a comma-joined `?, ?, ?` IN-list, or an already-parenthesized
	// subquery expression (the defect's linked ∪ affected set — the extra
	// wrap is the same legal shape the defect walk always carried);
	// caseSetArgs binds the placeholders (used twice: count + walk)
	caseSetSQL  string
	caseSetArgs []any
	// classifyLatest answers the page's latest-attempt match map
	classifyLatest runsClassifier
	// classifyAttempts answers the attempt lists' match flags
	classifyAttempts runsClassifier
	// ref is the bodyDiffers reference digest (the defect's first
	// occurrence; nil = the differs mark stays false everywhere — the
	// suggestion law: a suggestion has no first-occurrence anchor)
	ref *occViewRow
}

// walkSubjectRuns walks one subject's exercise universe: every (case,
// run) pair its case set touched × the LATEST attempt per pair, newest
// run first, keyset-paged (the limit+1 probe keeps the final-page law).
// The row set, ordering, properties fold and attempt lists are byte for
// byte the defect runs scope's (they ARE this walk).
func (s *Service) walkSubjectRuns(ctx context.Context, spec subjectRunsSpec, cursor string, limit int) (*OccurrencePage, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	fingerprint := spec.cursorFingerprint
	var curAt int64
	var curRun, curCaseName, curCaseID string
	if cursor != "" {
		vals, aerr := decodeCursorRuns(cursor, fingerprint)
		if aerr != nil {
			return nil, aerr
		}
		at, perr := parseInt64Runs(vals[0])
		if perr != nil {
			return nil, badReqCursor("cursor payload is malformed (runAt is not a timestamp)")
		}
		curAt, curRun, curCaseName, curCaseID = at, vals[1], vals[2], vals[3]
	}

	var total int64
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM test_results r
			JOIN testruns l ON l.id = r.testrun_id
			WHERE r.is_latest = 1 AND r.hidden = 0 AND l.hidden = 0
				AND r.case_id IN (`+spec.caseSetSQL+`)`),
		spec.caseSetArgs...).Scan(&total); err != nil {
		return nil, fmt.Errorf("count run rows: %w", err)
	}

	q := `SELECT r.id, r.case_id, COALESCE(c.full_name,''), r.full_name,
		r.testrun_id, COALESCE(l.title,''), COALESCE((SELECT p.value FROM testrun_properties p
			WHERE p.testrun_id = r.testrun_id AND p.key = 'branch'
			ORDER BY p.source DESC LIMIT 1), ''),
		COALESCE(r.status,''), COALESCE(r.duration_ms,0), COALESCE(r.message,''), l.created_at,
		COALESCE(l.cnt_total,0),
		r.name, COALESCE(r.trace,''), COALESCE(r.parameters_json,''), COALESCE(r.steps_json,''),
		COALESCE(r.stable_key,''), COALESCE(r.message_key,'')
		FROM test_results r
		JOIN test_cases c ON c.id = r.case_id
		JOIN testruns l ON l.id = r.testrun_id
		WHERE r.is_latest = 1 AND r.hidden = 0 AND l.hidden = 0
			AND r.case_id IN (` + spec.caseSetSQL + `)`
	args := append([]any{}, spec.caseSetArgs...)
	if cursor != "" {
		q += ` AND (l.created_at < ? OR (l.created_at = ? AND (l.id < ? OR (l.id = ? AND
			(c.full_name > ? OR (c.full_name = ? AND c.id > ?))))))`
		args = append(args, curAt, curAt, curRun, curRun, curCaseName, curCaseName, curCaseID)
	}
	q += ` ORDER BY l.created_at DESC, l.id DESC, c.full_name ASC, c.id ASC LIMIT ?`
	args = append(args, limit+1) // the probe row: hasNext only, never listed

	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(q), args...)
	if err != nil {
		return nil, fmt.Errorf("list run rows: %w", err)
	}
	defer rows.Close()
	page := &OccurrencePage{Items: []OccurrenceView{}, Total: total, Limit: limit}
	var listed []runsRowT
	for rows.Next() {
		var row runsRowT
		var name, message, trace, params, steps, resultFullName string
		var stableKey, messageKey string
		if err := rows.Scan(&row.view.ResultID, &row.view.CaseID, &row.view.CaseName, &resultFullName,
			&row.view.TestRunID, &row.view.RunTitle, &row.view.Branch,
			&row.view.Status, &row.view.DurationMS, &message, &row.view.CreatedAt, &row.view.RunTotal,
			&name, &trace, &params, &steps, &stableKey, &messageKey); err != nil {
			return nil, fmt.Errorf("scan run row: %w", err)
		}
		if len(listed) == limit {
			page.Cursor = "probe" // the +1 row: hasNext only
			break
		}
		row.view.MessageFirstLine = boundText(firstLine(message), 300)
		row.view.CaseFullName = row.view.CaseName
		row.view.ResultFullName = boundText(resultFullName, 500)
		// The honest derivation (the review's should 3): ran claims a
		// FAILURE without a match: failed/broken only, exactly the pair
		// the timeline dot's ranNoMatch counts. A skipped or unknown
		// attempt is neither a pass nor a failure: the neutral state,
		// never a no-match claim.
		switch row.view.Status {
		case "passed":
			row.view.MatchState = MatchStatePassed
		case "failed", "broken":
			row.view.MatchState = MatchStateRan
		default:
			row.view.MatchState = MatchStateSkipped
		}
		row.dig = bodyDigest6(name, resultFullName, message, trace, params, steps)
		row.raw = runsClassifyRow{rid: row.view.ResultID, status: row.view.Status,
			stableKey: stableKey, message: message, trace: trace, messageKey: messageKey}
		listed = append(listed, row)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// the probe row's break leaves the rows un-exhausted: released here, before the reads below
	_ = rows.Close()

	if len(listed) == 0 {
		return page, nil
	}

	// The runs' public properties (owner round 3, item 8): one batched
	// read over the page's DISTINCT runs, folded with the run detail's
	// own law. Every row of a run shares the folded map.
	runProps, err := s.runsProperties(ctx, listed)
	if err != nil {
		return nil, err
	}

	// Which of the page's latest attempts are the subject's matches.
	probes := make([]runsClassifyRow, len(listed))
	for i, row := range listed {
		probes[i] = row.raw
	}
	matched, err := spec.classifyLatest(ctx, probes)
	if err != nil {
		return nil, err
	}

	// The attempt sets per pair (the retry law): every visible attempt of
	// each listed (case, run), ingest order — the row keeps the LAST, the
	// collapsible gets them all with their own match flags.
	attempts, err := s.pairAttemptsGen(ctx, spec.classifyAttempts, listed)
	if err != nil {
		return nil, err
	}

	last := listed[len(listed)-1]
	for i := range listed {
		row := &listed[i]
		key := row.view.CaseID + "\x00" + row.view.TestRunID
		row.view.RunProperties = runProps[row.view.TestRunID]
		if matched[row.view.ResultID] {
			row.view.MatchState = MatchStateMatched
			if spec.ref != nil {
				row.view.BodyDiffers = row.dig != spec.ref.dig
			}
		}
		if atts, ok := attempts[key]; ok {
			row.view.Attempts = atts
			row.view.Retries = len(atts) - 1
			if row.view.Retries < 0 {
				row.view.Retries = 0
			}
		}
		page.Items = append(page.Items, row.view)
	}
	if page.Cursor == "probe" {
		page.Cursor = encodeCursorT(fingerprint,
			int64String(last.view.CreatedAt), last.view.TestRunID,
			last.view.CaseFullName, last.view.CaseID)
	}
	return page, nil
}

// parseInt64Runs is the walker's tiny timestamp parse (strconv lives in
// the callers' import budget).
func parseInt64Runs(s string) (int64, error) {
	var v int64
	if s == "" {
		return 0, fmt.Errorf("empty")
	}
	neg := s[0] == '-'
	if neg {
		s = s[1:]
	}
	if s == "" {
		return 0, fmt.Errorf("empty")
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, fmt.Errorf("not a digit")
		}
		v = v*10 + int64(c-'0')
	}
	if neg {
		return -v, nil
	}
	return v, nil
}

// int64String renders a timestamp for the cursor payload.
func int64String(v int64) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var b [20]byte
	i := len(b)
	for v > 0 {
		i--
		b[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

// statusFailureClassifier answers "every failed/broken probe matches" —
// the scope-kind suggestion's and the mute's predicate (their feed IS
// the case's failures: a failure without a match cannot exist).
func statusFailureClassifier() runsClassifier {
	return func(ctx context.Context, probes []runsClassifyRow) (map[string]bool, error) {
		out := make(map[string]bool, len(probes))
		for _, p := range probes {
			if p.status == "failed" || p.status == "broken" {
				out[p.rid] = true
			}
		}
		return out, nil
	}
}

// fingerprintClassifier answers the fingerprint predicate: the probe's
// computed TYPED fingerprint equals the stored (type, hash) pair (the
// exact engine that minted the suggestion — the same cfg the flat feed
// resolves; the type is the ROW's, never the project selector's — the
// row speaks its own generation). The registry answers the type's
// placement (the vocabulary law): a sync type computes, an async type
// has no text formula and matches only its stored facts.
func fingerprintClassifier(cfg FingerprintConfig, reg *DetectorRegistry, want fpShape) runsClassifier {
	return func(ctx context.Context, probes []runsClassifyRow) (map[string]bool, error) {
		out := make(map[string]bool, len(probes))
		for _, p := range probes {
			if p.status != "failed" && p.status != "broken" {
				continue // only failures carry fingerprints
			}
			if FingerprintOfType(cfg, reg, want.fpType, p.stableKey, p.status, p.message, p.trace) == want.hash {
				out[p.rid] = true
			}
		}
		return out, nil
	}
}

// pairAttemptsGen is pairAttempts generalized over the subject: every
// visible attempt of the page's (case, run) pairs, ingest order, the
// match flags answered by the subject's classifier (the defect's is the
// occurrence join — the same contract).
func (s *Service) pairAttemptsGen(ctx context.Context, classify runsClassifier, listed []runsRowT) (map[string][]AttemptView, error) {
	// the distinct pairs (a case can carry several rows across runs, a
	// run several cases — the pair set is what the walk wants)
	type pair struct{ caseID, runID string }
	seen := map[pair]bool{}
	var pairs []pair
	for _, row := range listed {
		p := pair{row.view.CaseID, row.view.TestRunID}
		if !seen[p] {
			seen[p] = true
			pairs = append(pairs, p)
		}
	}
	// every attempt rid of the page (latest + superseded) feeds the
	// classifier once — one match answer serves row and attempts
	var probe []runsClassifyRow
	q := `SELECT r.id, r.case_id, r.testrun_id, r.status, COALESCE(r.duration_ms,0),
		r.start_ms, r.is_latest, COALESCE(r.stable_key,''), COALESCE(r.message,''), COALESCE(r.trace,''), COALESCE(r.message_key,'')
		FROM test_results r
		JOIN testruns l ON l.id = r.testrun_id
		WHERE r.hidden = 0 AND l.hidden = 0 AND (`
	args := make([]any, 0, len(pairs)*2)
	for i, p := range pairs {
		if i > 0 {
			q += ` OR `
		}
		q += `(r.case_id = ? AND r.testrun_id = ?)`
		args = append(args, p.caseID, p.runID)
	}
	q += `) ORDER BY r.case_id, r.testrun_id, r.seq, r.id`
	type attRow struct {
		runsClassifyRow
		caseID, runID, rid string
		dur, start         int64
		latest             bool
	}
	var raw []attRow
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(q), args...)
	if err != nil {
		return nil, fmt.Errorf("pair attempts: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var a attRow
		var latest int
		if err := rows.Scan(&a.rid, &a.caseID, &a.runID, &a.status, &a.dur, &a.start, &latest,
			&a.stableKey, &a.message, &a.trace, &a.messageKey); err != nil {
			return nil, err
		}
		a.latest = latest == 1
		a.runsClassifyRow.rid = a.rid
		probe = append(probe, a.runsClassifyRow)
		raw = append(raw, a)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(raw) == 0 {
		return map[string][]AttemptView{}, nil
	}
	matched, err := classify(ctx, probe)
	if err != nil {
		return nil, err
	}
	out := map[string][]AttemptView{}
	for _, a := range raw {
		key := a.caseID + "\x00" + a.runID
		n := len(out[key]) + 1
		out[key] = append(out[key], AttemptView{
			ResultID: a.rid, Status: a.status, Matched: matched[a.rid],
			DurationMS: a.dur, At: a.start, AttemptNo: n,
		})
	}
	return out, nil
}

// --- the suggestion's runs scope --------------------------------------------------

// suggRunsScanCap bounds the fingerprint kind's case-set scan (the flat
// feed's own discipline): candidates come through the indexed
// message_key, and each row is hashed — a pathological project must not
// turn a page into a full-table hash.
const suggRunsScanCap = 10000

// listSuggestionRuns answers the suggestion's runs universe on the
// defect runs scope's exact wire (ONE walker): rows carry matchState
// (matched = the result is one this suggestion aggregates), the retry
// law's attempt sets, the run-properties fold — everything the shared
// Test runs surface renders.
//
//   - kind fingerprint: the case set is the cases its shape lives in
//     (exact fingerprint matches, prefetched through the indexed
//     message_key then hashed per row); matches are the fingerprint
//     predicate. A knob flip that predates the recompute pass
//     under-reports (the flat feed's own law).
//   - kind scope: the one scoped case; every failure of it is a match
//     (its feed IS the case's failures), passes/skips derive honestly.
//   - kind verify: no result set is its subject — an honest empty feed.
func (s *Service) listSuggestionRuns(ctx context.Context, sg *Suggestion, cursor string, limit int) (*OccurrencePage, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	empty := &OccurrencePage{Items: []OccurrenceView{}, Total: 0, Limit: limit}
	if sg.Kind == "verify" {
		return empty, nil
	}
	if sg.Kind == "scope" {
		return s.walkSubjectRuns(ctx, subjectRunsSpec{
			cursorFingerprint: "suggestion-runs/" + sg.ID,
			caseSetSQL:        `?`,
			caseSetArgs:       []any{sg.CaseID},
			classifyLatest:    statusFailureClassifier(),
			classifyAttempts:  statusFailureClassifier(),
		}, cursor, limit)
	}
	// kind fingerprint: the exact case set through the message-key
	// prefilter (a fingerprint-match implies first-line equality), each
	// candidate hashed once under the project's effective config.
	if sg.Fingerprint == "" {
		return empty, nil // a patternless row (legacy/manual) claims no results
	}
	sig := SignatureInfo{Status: sg.SampleStatus, Message: []string{sg.SampleMessage}}
	if sg.Signature != nil {
		sig = *sg.Signature
	}
	cfg := s.fpCfgFor(ctx, s.db.Read, sg.ProjectID)
	want := fpShape{fpType: fpTypeOrTop(sg.FpType), hash: sg.Fingerprint}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT r.case_id, r.id, r.status, COALESCE(r.stable_key,''), r.message, COALESCE(r.trace,'')
		 FROM test_results r
		 JOIN testruns l ON l.id = r.testrun_id
		 WHERE r.project_id = ? AND r.status IN `+SuggestionOccurrenceStatuses+`
		   AND r.hidden = 0 AND l.hidden = 0 AND r.message_key = ?
		 ORDER BY r.created_at, r.id`), sg.ProjectID, messageKeyOfFirstLine(sig))
	if err != nil {
		return nil, fmt.Errorf("suggestion runs case scan: %w", err)
	}
	defer rows.Close()
	caseSet := map[string]bool{}
	scanned := 0
	for rows.Next() {
		scanned++
		if scanned > suggRunsScanCap {
			break // the honest bound: the universe walks the cases found so far
		}
		var caseID, rid, status, stableKey, message, trace string
		if err := rows.Scan(&caseID, &rid, &status, &stableKey, &message, &trace); err != nil {
			return nil, err
		}
		if FingerprintOfType(cfg, s.detectors, want.fpType, stableKey, status, message, trace) == want.hash {
			caseSet[caseID] = true
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// the scan cap's break leaves the rows un-exhausted: released here, before the runs read below
	_ = rows.Close()
	if len(caseSet) == 0 {
		return empty, nil
	}
	ids := make([]any, 0, len(caseSet))
	for id := range caseSet {
		ids = append(ids, id)
	}
	classifier := fingerprintClassifier(cfg, s.detectors, want)
	return s.walkSubjectRuns(ctx, subjectRunsSpec{
		cursorFingerprint: "suggestion-runs/" + sg.ID,
		caseSetSQL:        placeholders(len(ids)),
		caseSetArgs:       ids,
		classifyLatest:    classifier,
		classifyAttempts:  classifier,
	}, cursor, limit)
}

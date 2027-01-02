package triage

// The case-runs grouped view (openspec add-defect-view-refactoring
// DESIGN-REDESIGN B3, D0): GET /defects/{id}/case-runs answers the
// sketch's left rail — the defect's linked AND affected cases × their
// results in the last N runs that executed each case (latest attempt
// per run), with the match flag (a defect occurrence exists for that
// case+run) and, for matches only, the body-difference class vs the
// base occurrence (the compare plane's split digests, reused verbatim).
//
// Boundary posture (the gateCompareRun law, defect edition — the same
// as every defect view): the gate is GetDefect's project scope +
// standing boundary, a foreign or invisible defect id is the plain
// no-leak 404, hidden results and results of hidden runs never surface.
// Paging is by case, keyset on (caseName, caseId); the delta envelope
// counts over the WHOLE set, never the page.

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
)

// CaseRunRow is one run that executed the case: its latest attempt,
// whether that run carried THIS defect's failure, and (matches only)
// the body class vs the base.
type CaseRunRow struct {
	RID       string  `json:"rid"`
	TestRunID string  `json:"testrunId"`
	RunTitle  string  `json:"runTitle"`
	At        int64   `json:"at"`
	Status    string  `json:"status"`
	Match     bool    `json:"match"`
	Body      *string `json:"body"` // same | message | trace | other (matches only; null otherwise)
}

// CaseRunGroup is one case's rail group: its last N runs, newest first,
// plus the match count (the group header's "(n) = matches" pill).
type CaseRunGroup struct {
	CaseID   string       `json:"caseId"`
	CaseName string       `json:"caseName"`
	Matches  int64        `json:"matches"`
	Runs     []CaseRunRow `json:"runs"`
}

// CaseRunDelta is the envelope strip over the WHOLE set (the B1 chip
// header's counts — never just the page). Unknown rides along for
// honesty even though the chips only surface the four common statuses.
type CaseRunDelta struct {
	Matches int64 `json:"matches"`
	Failed  int64 `json:"failed"`
	Broken  int64 `json:"broken"`
	Passed  int64 `json:"passed"`
	Skipped int64 `json:"skipped"`
	Unknown int64 `json:"unknown"`
	Cases   int64 `json:"cases"`
	Runs    int64 `json:"runs"`
}

// CaseRunResult is the handler envelope's core.
type CaseRunResult struct {
	Items        []CaseRunGroup
	Delta        CaseRunDelta
	Total        int64 // cases in the whole set
	Limit        int
	NextCursor   string
	BaseRID      string
	BaseResolved string // "explicit" | "oldest"
	// The resolved base named in full, whether or not a row of the walk
	// is it: its testrun, the run's title and creation, the named
	// result's own status, and its case (named as a group is). All empty
	// with BaseRID "" (fix-false-claims-rest R7).
	BaseTestRunID string
	BaseRunTitle  string
	BaseAt        int64
	BaseStatus    string
	BaseCaseID    string
	BaseCaseName  string
}

// caseRunsDefault and caseRunsMax bound the per-case run window (?runs=,
// default 20 — the sketch's own default; the timeline's 100 cap keeps a
// fat finger from walking a case's whole history). An over-cap value
// CLAMPS to the cap (never silently back to the default) — 500 asks for
// 100 and gets 100.
const (
	caseRunsDefault = 20
	caseRunsMax     = 100
)

// occBodyRow folds one occurrence into display keys + the three part
// digests the body class needs (payload text streams through, the
// compare plane's memory discipline).
type occBodyRow struct {
	rid, testRunID, caseID     string
	status, runTitle           string
	at, runAt                  int64 // at: the occurrence's stamp; runAt: its testrun's creation
	msgDig, traceDig, otherDig [32]byte
}

// DefectCaseRuns answers the grouped case×run rail for one defect.
// runs bounds the per-case run window (default 20, over-cap values clamp
// to 100); base names the body-digest reference occurrence ("" = the
// defect's oldest, the compare plane's rule; an explicit base must be an
// occurrence of THIS defect — a foreign rid is the honest 400, never a
// silent fallback — and a base naming an EARLIER retried attempt of a
// (case, run) pair resolves to that pair's LATEST attempt, the row the
// rail actually shows); cursor pages by (caseName, caseId).
func (s *Service) DefectCaseRuns(ctx context.Context, project, defectID string, runs int, base, cursor string, limit int) (*CaseRunResult, error) {
	if _, _, _, _, _, err := s.GetDefect(ctx, project, defectID); err != nil {
		return nil, err
	}
	if runs <= 0 {
		runs = caseRunsDefault
	}
	if runs > caseRunsMax {
		runs = caseRunsMax // clamp to the documented cap, never silently the default
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}

	// The defect's occurrences with body digests: the match map (latest
	// occurrence per case+run wins — a retried case can carry several)
	// and the base's reference digests, from one hidden-seam-aware walk.
	// OCCURRENCES ARE MATCH LINKS ONLY (review fix 12): evidence rows
	// (manual/custom) are not occurrences on any surface.
	orows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT o.result_id, o.testrun_id, o.case_id, o.created_at,
		        r.status, COALESCE(l.title,''), l.created_at,
		        r.message, r.trace, r.name, r.full_name, COALESCE(r.parameters_json,''), COALESCE(r.steps_json,'')
		 FROM defect_occurrences o
		 JOIN test_results r ON r.id = o.result_id
		 JOIN testruns l ON l.id = o.testrun_id
		 WHERE o.defect_id = ? AND o.link_kind = 'match' AND r.hidden = 0 AND l.hidden = 0
		 ORDER BY o.created_at, o.result_id`), defectID)
	if err != nil {
		return nil, fmt.Errorf("case-runs occurrences: %w", err)
	}
	defer orows.Close()
	type matchBody struct {
		row occBodyRow
	}
	occByCaseRun := map[string]*matchBody{} // caseID + "\x00" + testRunID → LATEST attempt (retries overwrite)
	occByRID := map[string]occBodyRow{}     // every visible occurrence row (explicit-base lookup, retried attempts included)
	var oldest *occBodyRow
	for orows.Next() {
		var row occBodyRow
		var message, trace, name, fullName, params, steps string
		if err := orows.Scan(&row.rid, &row.testRunID, &row.caseID, &row.at,
			&row.status, &row.runTitle, &row.runAt,
			&message, &trace, &name, &fullName, &params, &steps); err != nil {
			return nil, err
		}
		row.msgDig, row.traceDig = digestFields(message), digestFields(trace)
		row.otherDig = digestFields(name, fullName, params, steps)
		if oldest == nil {
			oldest = &row
		}
		key := row.caseID + "\x00" + row.testRunID
		if mb, ok := occByCaseRun[key]; !ok || row.at >= mb.row.at {
			occByCaseRun[key] = &matchBody{row: row}
		}
		occByRID[row.rid] = row
	}
	if err := orows.Err(); err != nil {
		return nil, err
	}

	// Base resolution: explicit (must be this defect's occurrence) or
	// the oldest — the compare law, restated. An explicit rid naming an
	// EARLIER retried attempt resolves to that (case, run) pair's
	// LATEST attempt: the rid still names this defect's occurrence, and
	// the compare plane must read the attempt the rail shows (the match
	// map keeps only the latest attempt), not 400 over a superseded row.
	baseRow, resolved := oldest, "oldest"
	if base != "" {
		resolved = "explicit"
		baseRow = nil
		if row, ok := occByRID[base]; ok {
			if mb := occByCaseRun[row.caseID+"\x00"+row.testRunID]; mb != nil {
				b := mb.row
				baseRow = &b
			}
		}
		if baseRow == nil {
			return nil, badReq("base %s is not an occurrence of defect %s", base, defectID)
		}
	}

	// The case set: linked ∪ affected (any case with an occurrence).
	// Loaded unordered on purpose: the Go sort below is the ONE order —
	// a Postgres database collation (non-C locales order case-blind or
	// accent-aware) would disagree with the byte-wise keyset comparator
	// at the page boundary and skip/repeat cases on page 2.
	crows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT c.id, COALESCE(c.full_name,'')
		 FROM test_cases c
		 WHERE c.id IN (SELECT dl.case_id FROM defect_links dl WHERE dl.defect_id = ?)
		    OR c.id IN (SELECT oc.case_id FROM defect_occurrences oc WHERE oc.defect_id = ? AND oc.link_kind = 'match')`), defectID, defectID)
	if err != nil {
		return nil, fmt.Errorf("case-runs cases: %w", err)
	}
	defer crows.Close()
	type caseKey struct{ name, id string }
	var caseKeys []caseKey
	for crows.Next() {
		var k caseKey
		if err := crows.Scan(&k.id, &k.name); err != nil {
			return nil, err
		}
		caseKeys = append(caseKeys, k)
	}
	if err := crows.Err(); err != nil {
		return nil, err
	}
	// A case is named by its full name; one outside the set by its id.
	// The groups and the base read it here.
	nameOf := func(caseID string) string {
		for _, k := range caseKeys {
			if k.id == caseID {
				return k.name
			}
		}
		return caseID
	}
	// Byte-wise (name, id) — the SAME comparator the keyset walk pages
	// with, so SQL collation can never split the two sides.
	sort.Slice(caseKeys, func(i, j int) bool {
		if caseKeys[i].name != caseKeys[j].name {
			return caseKeys[i].name < caseKeys[j].name
		}
		return caseKeys[i].id < caseKeys[j].id
	})

	// The runs: each case's last N runs that executed it, latest attempt
	// per (case, run) — a window-function walk portable across the
	// SQLite/Postgres pair (raw portable SQL, the db rule).
	rrows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT rid, case_id, testrun_id, run_title, run_at, status FROM (
		   SELECT r.id AS rid, r.case_id AS case_id, r.testrun_id AS testrun_id,
		          COALESCE(l.title,'') AS run_title, l.created_at AS run_at, r.status AS status,
		          ROW_NUMBER() OVER (PARTITION BY r.case_id
		                             ORDER BY l.created_at DESC, l.id DESC, r.seq DESC) AS rn
		   FROM test_results r
		   JOIN testruns l ON l.id = r.testrun_id
		   WHERE r.is_latest = 1 AND r.hidden = 0 AND l.hidden = 0 AND r.case_id IN (
		     SELECT dl.case_id FROM defect_links dl WHERE dl.defect_id = ?
		     UNION
		     SELECT oc.case_id FROM defect_occurrences oc WHERE oc.defect_id = ? AND oc.link_kind = 'match')
		 ) WHERE rn <= ?
		 ORDER BY case_id, run_at DESC, testrun_id DESC`), defectID, defectID, runs)
	if err != nil {
		return nil, fmt.Errorf("case-runs rows: %w", err)
	}
	defer rrows.Close()
	groups := map[string]*CaseRunGroup{}
	delta := CaseRunDelta{}
	runSet := map[string]bool{}
	for rrows.Next() {
		var rid, caseID, testRunID, runTitle, status string
		var at int64
		if err := rrows.Scan(&rid, &caseID, &testRunID, &runTitle, &at, &status); err != nil {
			return nil, err
		}
		g := groups[caseID]
		if g == nil {
			g = &CaseRunGroup{CaseID: caseID, CaseName: nameOf(caseID), Runs: []CaseRunRow{}}
			groups[caseID] = g
		}
		row := CaseRunRow{RID: rid, TestRunID: testRunID, RunTitle: runTitle, At: at, Status: status}
		if mb, ok := occByCaseRun[caseID+"\x00"+testRunID]; ok {
			row.Match = true
			b := bodyClassDigests(mb.row.msgDig, mb.row.traceDig, mb.row.otherDig,
				baseRow.msgDig, baseRow.traceDig, baseRow.otherDig)
			row.Body = &b
			g.Matches++
			delta.Matches++
		}
		g.Runs = append(g.Runs, row)
		runSet[testRunID] = true
		switch status {
		case "failed":
			delta.Failed++
		case "broken":
			delta.Broken++
		case "passed":
			delta.Passed++
		case "skipped":
			delta.Skipped++
		default:
			delta.Unknown++
		}
	}
	if err := rrows.Err(); err != nil {
		return nil, err
	}
	delta.Cases, delta.Runs = int64(len(caseKeys)), int64(len(runSet))

	// Page by (caseName, caseId) keyset over the ordered case list. The
	// fingerprint rides the RESOLVED base rid (never the raw ?base=) —
	// the next link pins base=<rid> on page 2+, and a raw-param
	// fingerprint would refuse its own cursor (the compare law).
	fingerprint := "defect-case-runs/" + defectID + "/" + strconv.Itoa(runs) + "/" + baseRIDOf(baseRow)
	start := 0
	if cursor != "" {
		curName, curID, aerr := decodeCursorPair(cursor, fingerprint)
		if aerr != nil {
			return nil, aerr
		}
		for start < len(caseKeys) {
			k := caseKeys[start]
			if k.name > curName || (k.name == curName && k.id > curID) {
				break
			}
			start++
		}
	}
	end := start + limit
	if end > len(caseKeys) {
		end = len(caseKeys)
	}
	items := make([]CaseRunGroup, 0, end-start)
	for _, k := range caseKeys[start:end] {
		if g, ok := groups[k.id]; ok {
			items = append(items, *g)
		} else {
			// A linked case with no visible results in the window still
			// renders as an empty group (the link is the fact; the runs
			// list says "never ran recently").
			items = append(items, CaseRunGroup{CaseID: k.id, CaseName: k.name, Runs: []CaseRunRow{}})
		}
	}
	next := ""
	if end < len(caseKeys) {
		last := caseKeys[end-1]
		next = encodeCursorT(fingerprint, last.name, last.id)
	}
	out := &CaseRunResult{Items: items, Delta: delta, Total: int64(len(caseKeys)),
		Limit: limit, NextCursor: next, BaseRID: baseRIDOf(baseRow), BaseResolved: resolved}
	if baseRow != nil {
		out.BaseTestRunID, out.BaseRunTitle, out.BaseAt = baseRow.testRunID, baseRow.runTitle, baseRow.runAt
		out.BaseStatus, out.BaseCaseID, out.BaseCaseName = baseRow.status, baseRow.caseID, nameOf(baseRow.caseID)
	}
	return out, nil
}

// bodyClassDigests is bodyClass over precomputed part digests (the
// compare plane's classifier, keyed on the same three parts: message
// first, trace second, the rest last).
func bodyClassDigests(msgA, traceA, otherA, msgB, traceB, otherB [32]byte) string {
	switch {
	case msgA != msgB:
		return BodyMessage
	case traceA != traceB:
		return BodyTrace
	case otherA != otherB:
		return BodyOther
	}
	return BodySame
}

// baseRIDOf answers the resolved base's rid ("" when the defect has no
// visible occurrence — an honest empty rail, not an error).
func baseRIDOf(baseRow *occBodyRow) string {
	if baseRow == nil {
		return ""
	}
	return baseRow.rid
}

// decodeCursorPair validates a (name, id) string-pair cursor against
// its walk fingerprint (the occurrences cursor's law, string-keyed).
func decodeCursorPair(cursor, fingerprint string) (string, string, error) {
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return "", "", badReqCursor("cursor is not valid base64")
	}
	var p cursorPayloadT
	if err := json.Unmarshal(raw, &p); err != nil {
		return "", "", badReqCursor("cursor payload is malformed")
	}
	if p.F != fingerprint {
		return "", "", badReqCursor("cursor was built for a different walk (runs/base); drop ?cursor= and restart paging")
	}
	if len(p.V) != 2 {
		return "", "", badReqCursor("cursor payload is malformed (needs the (caseName, caseId) pair)")
	}
	return p.V[0], p.V[1], nil
}

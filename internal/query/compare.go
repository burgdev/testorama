// Run pairing for compare (openspec add-report-v3, specs/compare): the
// API behind /projects/{p}/testruns/{run}/compare. Two runs' FINAL
// attempts are paired 1:1 by caseId (stableKey fallback when a row
// carries none — defensive; ingest always links a case), same-key
// siblings dedupe to the final attempt (is_latest, MAX(seq) belt and
// braces) so retries and matrix siblings never duplicate rows, and each
// pair carries a transition class + changed flag. The default base
// (absent ?base=) is resolved by defaultBaseRun below — the SAME
// branch|baseline|all history policy the report synthesizer applies to
// its trend points (internal/reports synthesize.go:23 family), so the
// compare page and the trend agree on "the previous run".
//
// Boundary seams (same posture as ListResults): both runs pass the
// existence gate project-scoped (a foreign-project base id is a plain
// miss — the no-leak 404), the standing-filter boundary ANDs onto BOTH
// the run gates and the row loads (the boundary is testRun-grammar over
// the `l` alias; a run inside the boundary carries all its rows), and
// the hidden seam excludes hidden runs/results unless the handler's
// maintainer-gated showHidden rides in (routes_query.go showHidden —
// the service trusts only that gate).
package query

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"encoding/json"
	"errors"
	"sort"
	"strconv"
	"strings"

	"github.com/burgdev/testorama/internal/ingest"
)

// Compare transition classes (specs/compare). Failing = failed|broken —
// the same pair the verdict/defect planes treat as fails; skipped and
// unknown are not failing.
const (
	TransNewlyFailing   = "newly-failing"   // not failing → failing
	TransFixed          = "fixed"           // failing → not failing
	TransStillFailing   = "still-failing"   // failing → failing (content aside: the failure persists)
	TransContentChanged = "content-changed" // same/other status, body differs (or a non-fail status swap)
	TransUnchanged      = "unchanged"       // same status, same body
	TransAdded          = "added"           // case only in the current run
	TransRemoved        = "removed"         // case only in the base run
)

// transRank is the deterministic display order of the classes (the UI's
// change-list grouping: signal first, unchanged last) — also the
// keyset-cursor order.
var transRank = map[string]int{
	TransNewlyFailing: 0, TransFixed: 1, TransStillFailing: 2, TransContentChanged: 3,
	TransAdded: 4, TransRemoved: 5, TransUnchanged: 6,
}

// failingStatus reports whether a status is in the failing pair.
func failingStatus(s string) bool { return s == "failed" || s == "broken" }

// CompareOpts is the compare request surface.
type CompareOpts struct {
	Base       string // explicit base run id ("" = default-base resolution)
	Cursor     string // keyset cursor from a prior page
	Limit      int
	ShowHidden bool // maintainer view (handler-gated)
}

// CompareSide is one side of a pair: the case's FINAL attempt in that
// run (rid = that result's id).
type CompareSide struct {
	RID      string `json:"rid"`
	Status   string `json:"status"`
	Duration int64  `json:"duration"` // ms
}

// ComparePair is one paired case across the two runs.
type ComparePair struct {
	CaseID     string       `json:"caseId"`
	StableKey  string       `json:"stableKey"`
	Base       *CompareSide `json:"base,omitempty"`
	Current    *CompareSide `json:"current,omitempty"`
	Transition string       `json:"transition"`
	Changed    bool         `json:"changed"`
}

// CompareDelta counts every transition class over the WHOLE pairing
// (never just the page) — the envelope's delta strip.
type CompareDelta struct {
	NewlyFailing   int64 `json:"newlyFailing"`
	Fixed          int64 `json:"fixed"`
	StillFailing   int64 `json:"stillFailing"`
	ContentChanged int64 `json:"contentChanged"`
	Unchanged      int64 `json:"unchanged"`
	Added          int64 `json:"added"`
	Removed        int64 `json:"removed"`
}

// CompareResult is the compare payload the handler envelopes.
type CompareResult struct {
	Items        []ComparePair
	Delta        CompareDelta
	Total        int64
	Limit        int
	NextCursor   string
	BaseID       string
	BaseResolved string // "explicit" | "default"
	BasePolicy   string // branch | baseline | all (default resolution only)
}

// compareRow is one final-attempt result row loaded for pairing. The
// body (identity + error + structured content) rides as a FIXED-SIZE
// sha256 digest, never as text: 16k×16k-row compares hold 32 bytes per
// row instead of the full message/trace/parameters/steps payloads (the
// review's memory finding) — only the digest is ever compared, so the
// raw strings are scanned into locals and dropped immediately.
type compareRow struct {
	rid, caseID, stableKey, status string
	duration                       int64
	seq                            int64
	bodySum                        [sha256.Size]byte
}

// pairingKey is the 1:1 join key: caseId, with the stableKey fallback
// for rows that carry no case link (defensive — the core schema does
// not allow it today; the fallback keeps the pairing total if that ever
// changes). The "sk:" prefix keeps fallback keys from colliding with a
// literal case id.
func (r *compareRow) pairingKey() string {
	if r.caseID != "" {
		return r.caseID
	}
	return "sk:" + r.stableKey
}

// bodyDigest folds the pair's content fields into one fixed-size
// digest: identity (name/fullName — a rename within the same case is a
// change), error (message/trace) and the structured body
// (parameters/steps). Fields are length-prefixed so no concatenation
// of field values can collide with another field split. Duration is
// deliberately NOT content: it moves every run; the UI shows it as a
// delta, the API as per-side fields.
func bodyDigest(name, fullName, message, trace, params, steps string) [sha256.Size]byte {
	h := sha256.New()
	var lenBuf [8]byte
	for _, f := range [...]string{name, fullName, message, trace, params, steps} {
		binary.LittleEndian.PutUint64(lenBuf[:], uint64(len(f)))
		_, _ = h.Write(lenBuf[:])
		_, _ = h.Write([]byte(f))
	}
	var out [sha256.Size]byte
	copy(out[:], h.Sum(nil))
	return out
}

// contentEqual compares the pair's body via the digests — constant
// time in the body size, constant memory in the row count.
func (r *compareRow) contentEqual(o *compareRow) bool { return r.bodySum == o.bodySum }

// pairTransition classifies one pair. Order matters: still-failing is
// decided by the failing pair alone (a persistent failure stays
// still-failing whether or not its body moved), the failing↔non-failing
// flips next, and only status-stable non-flip pairs fall through to the
// content comparison.
func pairTransition(base, cur *compareRow) (trans string, changed bool) {
	switch {
	case base == nil:
		return TransAdded, true
	case cur == nil:
		return TransRemoved, true
	}
	bf, cf := failingStatus(base.status), failingStatus(cur.status)
	switch {
	case bf && cf:
		return TransStillFailing, true
	case cf:
		return TransNewlyFailing, true
	case bf:
		return TransFixed, true
	}
	if base.status != cur.status {
		// neither side failing, statuses differ (e.g. passed→skipped) —
		// a real change, just not a failure transition.
		return TransContentChanged, true
	}
	if !base.contentEqual(cur) {
		return TransContentChanged, true
	}
	return TransUnchanged, false
}

// CompareRuns pairs two runs' final attempts (specs/compare). current
// is the run in the path; base is explicit (opts.Base) or the previous
// finished run under the current run's history policy.
func (s *Service) CompareRuns(ctx context.Context, org, project, current string, o CompareOpts) (*CompareResult, *ingest.APIError) {
	if o.Limit <= 0 {
		o.Limit = DefaultLimit
	}
	if o.Limit > MaxLimit {
		o.Limit = MaxLimit
	}
	sc, aerr := s.resolveScope(ctx, org, project)
	if aerr != nil {
		return nil, aerr
	}
	if aerr := s.gateCompareRun(ctx, sc, project, current, o.ShowHidden); aerr != nil {
		return nil, aerr
	}

	baseID, resolved, policy := o.Base, "explicit", ""
	switch baseID {
	case "":
		baseID, policy, aerr = s.defaultBaseRun(ctx, sc, project, current, o.ShowHidden)
		if aerr != nil {
			return nil, aerr
		}
		resolved = "default"
	case current:
		return nil, &ingest.APIError{Status: 400, Code: "base-equals-current",
			Message:  "base and current are the same run: " + current,
			Guidance: "pick a different ?base= (or drop it — the default base is the previous finished run under the history policy)"}
	}
	if aerr := s.gateCompareRun(ctx, sc, project, baseID, o.ShowHidden); aerr != nil {
		// The "run purged" state (add-storage-analytics-retention A4):
		// a named base whose row is gone but whose id carries a purge
		// tombstone answers the explicit purged state — never the generic
		// miss that reads as "never existed", never an empty pairing.
		// Hidden-but-present bases still resolve via ?show=hidden above;
		// only the retention/GC-purged id lands here.
		if aerr.Status == 404 && s.runPurgeTombstoned(ctx, sc, baseID) {
			return nil, &ingest.APIError{Status: 404, Code: "run-purged",
				Message:  "base run " + baseID + " is purged — retention removed its rows (state: purged)",
				Guidance: "compare against another run with ?base=, or pin runs you need long-term (POST /api/v1/projects/{project}/testruns/{testRun}/pin) so the sweep spares them"}
		}
		return nil, aerr
	}

	baseRows, aerr := s.compareRows(ctx, sc, baseID, o.ShowHidden)
	if aerr != nil {
		return nil, aerr
	}
	curRows, aerr := s.compareRows(ctx, sc, current, o.ShowHidden)
	if aerr != nil {
		return nil, aerr
	}

	// Pair 1:1 over the union of keys (either side may be absent —
	// added/removed pairs). Map iteration order never leaks: pairs are
	// sorted to the (rank, key) total order below before paging.
	keys := make([]string, 0, len(baseRows)+len(curRows))
	seen := map[string]bool{}
	for k := range baseRows {
		if !seen[k] {
			seen[k] = true
			keys = append(keys, k)
		}
	}
	for k := range curRows {
		if !seen[k] {
			seen[k] = true
			keys = append(keys, k)
		}
	}

	// Rank the KEYS to the (rank, key) total order and count the delta
	// over every pair — never a full pair slice: the page materializes
	// from the ranked keys below, so per-request memory stays
	// proportional to the rows (fixed-size digests) plus the page, not
	// to pairs-of-structs (the review's memory finding).
	type rankedKey struct {
		key  string
		rank int
	}
	ranked := make([]rankedKey, 0, len(keys))
	delta := CompareDelta{}
	for _, k := range keys {
		trans, _ := pairTransition(baseRows[k], curRows[k])
		switch trans {
		case TransNewlyFailing:
			delta.NewlyFailing++
		case TransFixed:
			delta.Fixed++
		case TransStillFailing:
			delta.StillFailing++
		case TransContentChanged:
			delta.ContentChanged++
		case TransUnchanged:
			delta.Unchanged++
		case TransAdded:
			delta.Added++
		case TransRemoved:
			delta.Removed++
		}
		ranked = append(ranked, rankedKey{k, transRank[trans]})
	}
	sort.Slice(ranked, func(i, j int) bool {
		if ranked[i].rank != ranked[j].rank {
			return ranked[i].rank < ranked[j].rank
		}
		return ranked[i].key < ranked[j].key
	})

	// Keyset page over the (rank, key) total order. The fingerprint
	// binds the cursor to this run pair — a cursor from another compare
	// (or another base) refuses loudly instead of paging sideways.
	fp := "compare/" + baseID + "/" + current
	curRank, curKey := -1, ""
	if o.Cursor != "" {
		vals, aerr := decodeCursor(o.Cursor, fp, 2)
		if aerr != nil {
			return nil, aerr
		}
		if vals[0] == nil || vals[1] == nil {
			return nil, &ingest.APIError{Status: 400, Code: "bad-cursor",
				Message: "cursor payload is malformed"}
		}
		r, err := strconv.Atoi(*vals[0])
		if err != nil || r < 0 {
			return nil, &ingest.APIError{Status: 400, Code: "bad-cursor",
				Message: "cursor payload is malformed (rank is not a transition rank)"}
		}
		curRank, curKey = r, *vals[1]
	}
	start := sort.Search(len(ranked), func(i int) bool {
		if ranked[i].rank != curRank {
			return ranked[i].rank > curRank
		}
		return ranked[i].key > curKey
	})
	end := start + o.Limit
	if end > len(ranked) {
		end = len(ranked)
	}
	page := make([]ComparePair, 0, end-start)
	for _, rk := range ranked[start:end] {
		b, c := baseRows[rk.key], curRows[rk.key]
		trans, changed := pairTransition(b, c)
		p := ComparePair{Transition: trans, Changed: changed}
		if b != nil {
			p.CaseID, p.StableKey = b.caseID, b.stableKey
			p.Base = &CompareSide{RID: b.rid, Status: b.status, Duration: b.duration}
		}
		if c != nil {
			p.CaseID, p.StableKey = c.caseID, c.stableKey
			p.Current = &CompareSide{RID: c.rid, Status: c.status, Duration: c.duration}
		}
		page = append(page, p)
	}
	next := ""
	if end < len(ranked) && len(page) > 0 {
		last := ranked[end-1]
		next = encodeCursor(fp, []*string{ptrOfString(strconv.Itoa(last.rank)), ptrOfString(last.key)})
	}
	return &CompareResult{Items: page, Delta: delta, Total: int64(len(ranked)), Limit: o.Limit,
		NextCursor: next, BaseID: baseID, BaseResolved: resolved, BasePolicy: policy}, nil
}

func ptrOfString(v string) *string { return &v }

// gateCompareRun is the per-run entry gate, mirroring ListResults: a
// virtual scope resolves existence THROUGH RunVisible (member set +
// predicate + boundary in one query); a real scope checks the
// project-scoped row (hidden-aware — the maintainer's show-hidden view)
// and then the standing-filter boundary via RunVisible. A miss is the
// honest 404 — a foreign-project or invisible run is indistinguishable
// from a missing one.
func (s *Service) gateCompareRun(ctx context.Context, sc *pscope, project, run string, showHidden bool) *ingest.APIError {
	if sc.virtual != nil {
		ok, aerr := s.RunVisible(ctx, sc.org, project, run)
		if aerr != nil {
			return aerr
		}
		if !ok {
			return notFound("test run", run)
		}
		return nil
	}
	hid := map[bool]string{true: "", false: " AND hidden = 0"}[showHidden]
	var one int
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT 1 FROM testruns WHERE id = ? AND project_id = ?`+hid), run, project).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return notFound("test run", run)
	}
	if err != nil {
		return s.internalQ(err)
	}
	if vis, aerr := s.visibility(ctx, sc.org, project); aerr != nil {
		return aerr
	} else if vis.Active() {
		ok, rerr := s.RunVisible(ctx, sc.org, project, run)
		if rerr != nil {
			return rerr
		}
		if !ok {
			return notFound("test run", run)
		}
	}
	return nil
}

// runPurgeTombstoned answers whether a run id carries a purge
// tombstone (the "run purged" state, add-storage-analytics-retention):
// the row is gone but the id is KNOWN-gone — written by the sweep in
// the same transaction that hard-deletes the run. A virtual scope
// checks every member project's markers (tombstones carry the member's
// real project id); a miss is an honest "not purged" — the generic
// missing-run answer stands.
func (s *Service) runPurgeTombstoned(ctx context.Context, sc *pscope, run string) bool {
	for _, p := range sc.projectIDs() {
		var one int
		err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
			`SELECT 1 FROM run_purge_tombstones WHERE run_id = ? AND project_id = ?`), run, p).Scan(&one)
		if err == nil {
			return true
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return false // probe failure: never a false purged claim
		}
	}
	return false
}

// compareRows loads one run's pairing rows: the FINAL attempts, hidden
// seam ANDed (hidden results AND results of hidden runs are not
// statistics), project scope via the shared projectWhere, boundary
// fragment ANDed on the joined `l`. Which row is the final attempt is
// the view's (openspec fix-server-red-set-2, R7): the ordinary view
// pairs is_latest = 1 only — ingest keeps exactly one per case+run; the
// maintainer view (showHidden) drops that filter, because the hide
// demotes the row's is_latest by its own law (SetHidden: "latest is a
// property of the case's VISIBLE chain, never of a hidden row"), so a
// hidden FINAL attempt never carries the flag and the maintainer's
// pairing read it as removed. There the per-key NEWEST row is the final
// attempt — the MAX(seq) dedupe below is belt-and-braces: a hand-written
// row (or a future writer) that breaks the is_latest invariant still
// yields ONE row per key — a case whose newest row is hidden pairs that
// row, an older hidden attempt under a visible newest one changes
// nothing, and unhidden cases read as before.
func (s *Service) compareRows(ctx context.Context, sc *pscope, run string, showHidden bool) (map[string]*compareRow, *ingest.APIError) {
	pwhere, pargs := sc.projectWhere("r", "l")
	where := "r.testrun_id = ? AND " + pwhere
	if !showHidden {
		where += " AND r.is_latest = 1 AND r.hidden = 0 AND l.hidden = 0"
	}
	frag, vargs, aerr := s.scopeBoundary(ctx, sc)
	if aerr != nil {
		return nil, aerr
	}
	if frag != "" {
		where += " AND " + frag
		args := append([]any{run}, pargs...)
		args = append(args, vargs...)
		return s.scanCompareRows(ctx, where, args)
	}
	return s.scanCompareRows(ctx, where, append([]any{run}, pargs...))
}

func (s *Service) scanCompareRows(ctx context.Context, where string, args []any) (map[string]*compareRow, *ingest.APIError) {
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(`
		SELECT r.id, r.case_id, c.stable_key, r.status, r.duration_ms, r.seq,
		       r.name, r.full_name, r.message, r.trace, r.parameters_json, r.steps_json
		FROM test_results r
		JOIN testruns l ON l.id = r.testrun_id
		JOIN test_cases c ON c.id = r.case_id
		WHERE `+where+`
		ORDER BY r.seq`), args...)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()
	out := map[string]*compareRow{}
	for rows.Next() {
		var r compareRow
		// Body text is scanned into LOCALS and folded into the digest —
		// the maps retain a fixed 32 bytes per row no matter how large
		// the payloads are (the 16k×16k memory finding: bodies stream
		// through, they never accumulate).
		var name, fullName, message, trace, params, steps string
		if err := rows.Scan(&r.rid, &r.caseID, &r.stableKey, &r.status, &r.duration, &r.seq,
			&name, &fullName, &message, &trace, &params, &steps); err != nil {
			return nil, s.internalQ(err)
		}
		r.bodySum = bodyDigest(name, fullName, message, trace, params, steps)
		k := r.pairingKey()
		if prev, ok := out[k]; !ok || r.seq > prev.seq {
			out[k] = &r
		}
	}
	if err := rows.Err(); err != nil {
		return nil, s.internalQ(err)
	}
	return out, nil
}

// --- the default-base resolver --------------------------------------------------
//
// defaultBaseRun resolves "the previous finished run under the history
// policy" (specs/compare). The policy is the report synthesizer's
// branch | baseline | all (internal/reports/synthesize.go:23 — the same
// testRun properties `report.history` and `report.history.baselines`
// feed the trend), so the compare page's default base and the report's
// trend points share one notion of "the previous run":
//
//   - branch   (default): prior finished runs on the current run's branch
//   - baseline: branch + the configured baseline branches merged in
//   - all     : every prior finished run of the project (cross-branch)
//
// "Previous" is the newest prior by (created_at, id) — created strictly
// before the current run (viewing an old run compares it against ITS
// past, never a future run); "finished" = lifecycle != live; empty runs
// (cnt_total = 0) never qualify (mirrors the trend's priorTestRuns — an
// empty base would pair everything as added). Hidden priors are
// excluded unless the maintainer view rides in; the standing-filter
// boundary ANDs onto the candidate scan itself (one query, not N
// RunVisible probes). The scan is branch-filtered IN SQL (the branch
// property) and keyset-PAGED 64 candidates at a time until a hit or
// exhaustion — a PR-heavy project with ≥64 newer foreign-branch runs
// still finds its old same-branch prior instead of a false 404.
// compareBaseScanPage is the default-base candidate page: the scan
// walks 64-candidate pages (newest first) until one passes the history
// policy or the candidates are exhausted — never a fixed 64-row window
// that foreign-branch priors can starve.
const compareBaseScanPage = 64

func (s *Service) defaultBaseRun(ctx context.Context, sc *pscope, project, current string, showHidden bool) (string, string, *ingest.APIError) {
	meta, aerr := s.compareRunMeta(ctx, current)
	if aerr != nil {
		return "", "", aerr
	}
	policy, baselines := compareHistoryPolicy(meta.props)
	branch := meta.branch
	if branch == "" {
		branch = s.compareMajorityBranch(ctx, current)
	}
	allowed := []string{branch}
	if policy == "baseline" {
		allowed = append(allowed, baselines...)
	}
	allowedSet := map[string]bool{}
	for _, b := range allowed {
		allowedSet[b] = true
	}

	// The branch match rides IN SQL wherever it is decidable there:
	// the branch-property subselect must land in the allowed set, with
	// property-less candidates ('') still flowing through for the
	// Go-side majority-label fallback below. Review fix: the old scan
	// LIMITed to 64 rows and filtered branches in Go AFTERWARDS — a
	// project with ≥64 newer finished runs on other branches (PR
	// branches) starved the window and answered a false 404 even though
	// an older same-branch run existed.
	branchProp := `COALESCE((SELECT p.value FROM testrun_properties p
	                 WHERE p.testrun_id = l.id AND p.key = 'branch'
	                 ORDER BY p.source DESC LIMIT 1), '')`

	pwhere, pargs := sc.projectWhere("l", "l")
	// pwhere embeds the project scope on THIS alias (real: l.project_id =
	// ?; virtual: member set + predicate) — composed positionally, never
	// marker-replaced into the SQL text.
	frag, vargs, aerr := s.scopeBoundary(ctx, sc)
	if aerr != nil {
		return "", "", aerr
	}

	// Keyset-paged candidate scan (newest first). Page 1 is bounded by
	// the current run; every later page by the last row seen — the
	// second half of the review fix: even the residual starvation case
	// (≥64 consecutive property-less foreign-branch candidates, their
	// branch knowable only via result labels) WALKS ON instead of giving
	// up, so the no-eligible-base 404 only ever fires on true exhaustion.
	boundAt, boundID := meta.createdAt, current
	for {
		q := `SELECT l.id, l.created_at, ` + branchProp + `
		      FROM testruns l
		      WHERE ` + pwhere + ` AND l.id != ? AND l.lifecycle != 'live' AND l.cnt_total > 0
		        AND (l.created_at < ? OR (l.created_at = ? AND l.id < ?))`
		args := append([]any{}, pargs...)
		args = append(args, current, boundAt, boundAt, boundID)
		if policy != "all" {
			marks := make([]string, len(allowed))
			for i := range allowed {
				marks[i] = "?"
			}
			q += " AND (" + branchProp + " = '' OR " + branchProp + " IN (" + strings.Join(marks, ",") + "))"
			for _, b := range allowed {
				args = append(args, b)
			}
		}
		if !showHidden {
			q += " AND " + hiddenRunPred
		}
		if frag != "" {
			q += " AND " + frag
			args = append(args, vargs...)
		}
		q += " ORDER BY l.created_at DESC, l.id DESC LIMIT ?"
		args = append(args, compareBaseScanPage)

		rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(q), args...)
		if err != nil {
			return "", "", s.internalQ(err)
		}
		// Per-page cursors auto-close on exhaustion; the early-return
		// hit path closes here explicitly (a defer inside the page loop
		// would stack one close per page). Miss pages fully drain before
		// the next iteration, so at most ONE open cursor exists at a time.
		scanned := 0
		var lastAt int64
		var lastID string
		for rows.Next() {
			var id, candBranch string
			var at int64
			if err := rows.Scan(&id, &at, &candBranch); err != nil {
				_ = rows.Close() //nolint:sqlclosecheck // R-LR-1: closed inside the page loop: a defer would stack one close per page until the function returns
				return "", "", s.internalQ(err)
			}
			scanned++
			lastAt, lastID = at, id
			if candBranch == "" {
				// Branch-label fallback (same rule as the synthesizer's
				// testRunBranch): runs ingested without the property still
				// carry branch labels on their results. Resolved lazily —
				// only for prop-less candidates that reach the check.
				candBranch = s.compareMajorityBranch(ctx, id)
			}
			if policy != "all" && !allowedSet[candBranch] {
				continue
			}
			_ = rows.Close()
			return id, policy, nil
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return "", "", s.internalQ(err)
		}
		_ = rows.Close()
		if scanned < compareBaseScanPage {
			break // candidates exhausted — the honest 404 below
		}
		boundAt, boundID = lastAt, lastID
	}
	return "", "", &ingest.APIError{Status: 404, Code: "no-eligible-base",
		Message:  "no previous finished run under the history policy (" + policy + ") for run " + current,
		Guidance: "upload another run on this branch, widen the policy (report.history = baseline|all), or pass ?base=<runId> explicitly"}
}

// compareRunMeta is the resolver's input: the run row (created_at) plus
// its properties (last source wins, the same rule as the query plane's
// testRun detail) and the branch property when present.
func (s *Service) compareRunMeta(ctx context.Context, run string) (*compareMeta, *ingest.APIError) {
	m := &compareMeta{props: map[string]string{}}
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT created_at,
		        COALESCE((SELECT p.value FROM testrun_properties p
		                  WHERE p.testrun_id = testruns.id AND p.key = 'branch'
		                  ORDER BY p.source DESC LIMIT 1), '')
		 FROM testruns WHERE id = ?`), run).Scan(&m.createdAt, &m.branch)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, notFound("test run", run)
	}
	if err != nil {
		return nil, s.internalQ(err)
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT key, value FROM testrun_properties WHERE testrun_id = ? ORDER BY key, source`), run)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, s.internalQ(err)
		}
		m.props[k] = v
	}
	if err := rows.Err(); err != nil {
		return nil, s.internalQ(err)
	}
	return m, nil
}

type compareMeta struct {
	createdAt int64
	branch    string
	props     map[string]string
}

// compareHistoryPolicy reads `report.history` (branch|baseline|all,
// default branch) + `report.history.baselines` (JSON array) — the exact
// shape the synthesizer's historyPolicy reads (same defaults, same
// tolerance for junk values).
func compareHistoryPolicy(props map[string]string) (string, []string) {
	policy := props["report.history"]
	if policy != "branch" && policy != "baseline" && policy != "all" {
		policy = "branch" // absent or junk: the synthesizer's default
	}
	var baselines []string
	if raw := props["report.history.baselines"]; raw != "" {
		var list []string
		if json.Unmarshal([]byte(raw), &list) == nil {
			for _, b := range list {
				if b = strings.TrimSpace(b); b != "" {
					baselines = append(baselines, b)
				}
			}
		}
	}
	return policy, baselines
}

// compareMajorityBranch is the branch-label fallback (the synthesizer's
// testRunBranch rule): the majority `branch` label over the run's final
// attempts, ties broken by label value — deterministic on both engines.
// Storage v2: driven from the run's results → rid pairs → dictionary
// (the old plan searched name across every project's labels).
func (s *Service) compareMajorityBranch(ctx context.Context, run string) string {
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT lv.value, COUNT(*) AS n
		 FROM test_results r
		 JOIN result_labels rl ON rl.result_rid = r.rid
		 JOIN label_values lv ON lv.id = rl.label_id
		 WHERE r.testrun_id = ? AND r.is_latest = 1 AND lv.kind = 'branch' AND lv.value != ''
		 GROUP BY lv.value ORDER BY n DESC, lv.value ASC LIMIT 1`), run)
	if err != nil {
		return ""
	}
	defer func() { _ = rows.Close() }()
	var best string
	var n int64
	for rows.Next() {
		if err := rows.Scan(&best, &n); err != nil {
			return ""
		}
	}
	if err := rows.Err(); err != nil {
		return ""
	}
	return best
}

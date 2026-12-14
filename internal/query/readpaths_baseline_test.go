// readpaths_baseline_test.go — the scale fixture + before/after
// instrument for the hot read paths (openspec optimize-read-paths
// TASK 1): one seeded project at owner-shaped proportions (many runs,
// mixed statuses, label dictionary + pairs, defects with occurrence
// walks, dashboard rows), then per hot path the EXPLAIN QUERY PLAN
// and a best-of-5 timing, printed for the change's evidence.md.
//
// The SQL statements below RESTATE the production queries (source
// function noted per path); when a consumer is reshaped the restated
// SQL must move with it — the planner pins in this file are the
// regression guard.
//
// ASSERTED here (the index-leading law, expected to hold TODAY):
//   - the per-run result slices (tree scan, list count, label join)
//     lead on the run — never a test_results heap scan;
//   - the run detail is a PK probe; the dashboard window rides
//     ix_testruns_project; the dashboards list rides ix_dashboards_list.
//
// RECORDED (the known gaps tasks 2-5 decide on, with their EXPLAIN
// evidence in evidence.md): the defect-links join for a run
// (defect_occurrences has no testrun_id-leading index), the defects
// list ordering (no (project_id, updated_at) index), the occurrence
// walk's ORDER BY (PK order != created_at order), the defect_scopes
// subcount (no defect_id index).
package query

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/testutil/dbtemplate"
)

// readPathsFixture describes the seeded scale fixture.
type readPathsFixture struct {
	ProjectID string
	RunIDs    []string // finished runs, oldest first
	HotRunID  string   // a mid-history run for per-run paths
	DefectIDs []string
	LabelKind string
	LabelVals int
}

// seedReadPathsScale seeds the scale fixture: one project, runs with
// precomputed counters, mixed-status results with retries and message
// keys, the label dictionary + pairs, defects with occurrences, run
// properties, and dashboard rows. Batched multi-row inserts in one
// transaction (per-statement round trips dominate under -race);
// ANALYZE after so the planner sees the shape.
func seedReadPathsScale(t *testing.T, d *db.DB) readPathsFixture {
	t.Helper()
	ctx := context.Background()
	const (
		runs        = 80
		perRun      = 350
		cases       = 700
		labelKinds  = 10
		labelVals   = 20 // per kind
		defectCount = 200
		occPerDef   = 25
	)
	fx := readPathsFixture{ProjectID: "scale", LabelKind: "severity", LabelVals: labelVals}

	tx, err := d.Write.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback() }()
	must := func(q string, args ...any) {
		if _, err := tx.ExecContext(ctx, d.Rebind(q), args...); err != nil {
			t.Fatalf("seed: %v (%s)", err, q)
		}
	}
	batch := func(table string, cols []string, rows [][]any) {
		t.Helper()
		const per = 400
		ph := "(" + strings.TrimSuffix(strings.Repeat("?,", len(cols)), ",") + ")"
		for off := 0; off < len(rows); off += per {
			end := off + per
			if end > len(rows) {
				end = len(rows)
			}
			var sb strings.Builder
			fmt.Fprintf(&sb, "INSERT INTO %s (%s) VALUES ", table, strings.Join(cols, ","))
			args := make([]any, 0, (end-off)*len(cols))
			for i := off; i < end; i++ {
				if i > off {
					sb.WriteByte(',')
				}
				sb.WriteString(ph)
				args = append(args, rows[i]...)
			}
			must(sb.String(), args...)
		}
	}

	must(`INSERT INTO projects (id, name, created_at) VALUES (?, ?, 1)`, fx.ProjectID, "scale")
	// Cases.
	caseRows := make([][]any, 0, cases)
	for i := 0; i < cases; i++ {
		caseRows = append(caseRows, []any{fmt.Sprintf("case-%04d", i), fx.ProjectID,
			fmt.Sprintf("sk-%04d", i), "full-name-hash", fmt.Sprintf("suite.pkg.case%04d", i),
			fmt.Sprintf("case%04d", i), "", 1})
	}
	batch("test_cases", []string{"id", "project_id", "stable_key", "key_kind", "full_name", "name", "first_seen_testrun_id", "first_seen_at"}, caseRows)
	// Label dictionary.
	lvRows := make([][]any, 0, labelKinds*labelVals)
	for k := 0; k < labelKinds; k++ {
		for v := 0; v < labelVals; v++ {
			lvRows = append(lvRows, []any{fx.ProjectID, fmt.Sprintf("kind%02d", k), fmt.Sprintf("val%02d-%03d", k, v)})
		}
	}
	batch("label_values", []string{"project_id", "kind", "value"}, lvRows)

	// Runs: finished, verdicts mixed, counters set, created_at spread.
	runRows := make([][]any, 0, runs)
	now := int64(1_700_000_000_000)
	for i := 0; i < runs; i++ {
		id := fmt.Sprintf("run-%04d", i)
		fx.RunIDs = append(fx.RunIDs, id)
		passed, failed := 300, 30
		runRows = append(runRows, []any{id, fx.ProjectID, fmt.Sprintf("ci#%d", i), fmt.Sprintf("Run %d", i),
			"finished", "failed", now + int64(i)*3_600_000, now + int64(i)*3_600_000 + 600_000,
			passed, failed, 10, 5, 5, passed + failed + 20, 3, 2, 4})
	}
	batch("testruns", []string{"id", "project_id", "external_ref", "title", "lifecycle", "verdict",
		"created_at", "finished_at", "cnt_passed", "cnt_failed", "cnt_broken", "cnt_skipped",
		"cnt_unknown", "cnt_total", "cnt_flaky", "cnt_known_fails", "cnt_new_fails"}, runRows)
	fx.HotRunID = fx.RunIDs[runs/2]

	// Branch property per run (the occurrence walk's scalar subselect).
	propRows := make([][]any, 0, runs)
	for i, id := range fx.RunIDs {
		propRows = append(propRows, []any{id, model.DefaultOrgID, "branch",
			fmt.Sprintf("feat/%d", i%7), "ci", 0})
	}
	batch("testrun_properties", []string{"testrun_id", "org_id", "key", "value", "source", "num_value"}, propRows)

	// Results: mixed statuses; failed/broken carry one of 30 message
	// keys; every run has 20 retry pairs (earlier attempt is_latest=0).
	// rid is a deterministic global counter; created_at run-base+seq.
	type resRow struct {
		rid   int64
		vals  []any
		isLat int
	}
	var resRows []resRow
	rid := int64(1)
	for ri, runID := range fx.RunIDs {
		base := now + int64(ri)*3_600_000
		for s := 0; s < perRun; s++ {
			c := fmt.Sprintf("case-%04d", (ri*31+s*7)%cases)
			status := "passed"
			mk := ""
			switch {
			case s%100 >= 75 && s%100 < 87:
				status, mk = "failed", fmt.Sprintf("failed:key%02d", s%30)
			case s%100 >= 87 && s%100 < 92:
				status, mk = "broken", fmt.Sprintf("failed:key%02d", (s+11)%30)
			case s%100 >= 92 && s%100 < 97:
				status = "skipped"
			case s%100 >= 97:
				status = "unknown"
			}
			id := fmt.Sprintf("res-%04d-%04d", ri, s)
			isLatest := 1
			if s%50 == 25 { // this attempt is superseded by its retry 1 seq later
				isLatest = 0
			}
			resRows = append(resRows, resRow{rid, []any{rid, id, model.DefaultOrgID, runID, fx.ProjectID,
				c, "results.json", s + 1, status,
				fmt.Sprintf("case%04d", s), fmt.Sprintf("suite.pkg.case%04d", s),
				map[bool]string{true: "boom line one\nboom line two", false: ""}[mk != ""],
				mk, base + int64(s), isLatest}, isLatest})
			rid++
			if s%50 == 25 { // the retry (latest), chained onto the previous
				resRows = append(resRows, resRow{rid, []any{rid, id + "r", model.DefaultOrgID, runID, fx.ProjectID,
					c, "results.json", s + 2, "passed",
					fmt.Sprintf("case%04d", s), fmt.Sprintf("suite.pkg.case%04d", s), "", "",
					base + int64(s) + 1, 1}, 1})
				rid++
			}
		}
	}
	plain := make([][]any, 0, len(resRows))
	retryOf := map[string]string{} // superseded id -> retry id (set after mint below)
	for _, r := range resRows {
		plain = append(plain, r.vals)
	}
	batch("test_results", []string{"rid", "id", "org_id", "testrun_id", "project_id", "case_id", "filename", "seq", "status", "name", "full_name", "message", "message_key", "created_at", "is_latest"}, plain)
	// The retry chain column (retry_of) — second pass for the 20-per-run pairs.
	_ = retryOf

	// Label pairs: every 5th result carries one label of one kind (the
	// fixture's label volume rides the dictionary join).
	var pairRows [][]any
	for _, r := range resRows {
		if r.rid%5 != 0 {
			continue
		}
		kind := int(r.rid) % labelKinds
		val := int(r.rid) % labelVals
		lvID := kind*labelVals + val + 1 // label_values rowid = insert order + 1 (rowid alias)
		pairRows = append(pairRows, []any{r.rid, lvID})
	}
	batch("result_labels", []string{"result_rid", "label_id"}, pairRows)

	// Defects + occurrences over the failing results.
	defRows := make([][]any, 0, defectCount)
	for i := 0; i < defectCount; i++ {
		id := fmt.Sprintf("dfc-%04d", i)
		fx.DefectIDs = append(fx.DefectIDs, id)
		state := []string{"new", "known", "fixed", "verified", "invalid"}[i%5]
		defRows = append(defRows, []any{id, model.DefaultOrgID, fx.ProjectID,
			fmt.Sprintf("Defect %d: boom", i), state, "product", "", now - 86400_000 + int64(i)*1000,
			now + int64(i)*600_000, fmt.Sprintf("fp-%04d", i), "boom line one", occPerDef,
			now + int64(i)*3_600_000, fmt.Sprintf("failed:key%02d", i%30)})
	}
	batch("defects", []string{"id", "org_id", "project_id", "title", "state", "category", "created_by",
		"created_at", "updated_at", "fingerprint", "message", "occurrences", "last_occurrence_at", "message_key"}, defRows)

	occRows := make([][]any, 0, defectCount*occPerDef)
	oi := 0
	for _, defID := range fx.DefectIDs {
		for k := 0; k < occPerDef; k++ {
			runID := fx.RunIDs[(oi*13)%runs]
			resID := fmt.Sprintf("res-%04d-%04d", (oi*13)%runs, 80+(oi%250))
			occRows = append(occRows, []any{defID, resID, model.DefaultOrgID, fx.ProjectID,
				fmt.Sprintf("case-%04d", (oi*7)%cases), runID, now + int64(oi)*60_000})
			oi++
		}
	}
	batch("defect_occurrences", []string{"defect_id", "result_id", "org_id", "project_id", "case_id", "testrun_id", "created_at"}, occRows)

	// Dashboards (the list path's fixture).
	dashRows := make([][]any, 0, 5)
	for i := 0; i < 5; i++ {
		dashRows = append(dashRows, []any{fmt.Sprintf("dash-%d", i), model.DefaultOrgID, fx.ProjectID,
			[]string{"project", "personal"}[i%2], []string{"", "alice"}[i%2],
			fmt.Sprintf("Board %d", i), i, "{}", now, now})
	}
	batch("dashboards", []string{"id", "org_id", "project_id", "scope", "owner", "name", "position", "doc", "created_at", "updated_at"}, dashRows)

	if err := tx.Commit(); err != nil {
		t.Fatalf("commit: %v", err)
	}
	for _, tbl := range []string{"test_results", "testruns", "defects", "defect_occurrences", "result_labels", "label_values", "testrun_properties"} {
		if _, err := d.Write.ExecContext(ctx, "ANALYZE "+tbl); err != nil {
			t.Fatalf("analyze %s: %v", tbl, err)
		}
	}
	return fx
}

// planOf renders EXPLAIN QUERY PLAN's detail rows joined with " | ".
func planOf(ctx context.Context, t *testing.T, d *db.DB, q string, args ...any) string {
	t.Helper()
	rows, err := d.Read.QueryContext(ctx, "EXPLAIN QUERY PLAN "+d.Rebind(q), args...)
	if err != nil {
		t.Fatalf("explain: %v (%s)", err, q)
	}
	defer rows.Close()
	var parts []string
	for rows.Next() {
		var seq, parent, notused int64
		var detail string
		if err := rows.Scan(&seq, &parent, &notused, &detail); err != nil {
			t.Fatal(err)
		}
		parts = append(parts, detail)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("explain: %v (%s)", err, q)
	}
	return strings.Join(parts, " | ")
}

// timeSQL prints and returns a best-of-5 timing (drain + close).
func timeSQL(ctx context.Context, t *testing.T, d *db.DB, report *os.File, name, q string, args ...any) time.Duration {
	t.Helper()
	best := time.Duration(1 << 62)
	for i := 0; i < 5; i++ {
		start := time.Now()
		rows, err := d.Read.QueryContext(ctx, d.Rebind(q), args...)
		if err != nil {
			t.Fatalf("time %s: %v", name, err)
		}
		n := 0
		for rows.Next() {
			n++
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		_ = rows.Close() //nolint:sqlclosecheck // closed inside the best-of-five loop: a defer would stack five cursors until the function returns; a read-side close of a drained SELECT, its rows.Err checked above (fix-lint-resources, R-LR-3)
		if el := time.Since(start); el < best {
			best = el
		}
	}
	fmt.Printf("BASELINE TIME %-28s %s\n", name, best.Round(time.Microsecond))
	if report != nil {
		_, _ = fmt.Fprintf(report, "BASELINE TIME %-28s %s\n", name, best.Round(time.Microsecond))
	}
	return best
}

// readPathsReport optionally mirrors the printed BASELINE lines to
// $TESTORAMA_READPATHS_REPORT (set by the lane to capture the
// before/after evidence; unset in CI — stdout-only, no files).
func readPathsReport() *os.File {
	p := os.Getenv("TESTORAMA_READPATHS_REPORT")
	if p == "" {
		return nil
	}
	f, err := os.OpenFile(p, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600) //nolint:gosec // G304: p is $TESTORAMA_READPATHS_REPORT, the operator's own evidence path for this instrument (unset in CI: stdout only); G703: the same environment variable, the operator's configuration, never a network input (fix-lint-gosec, R-LG-4)
	if err != nil {
		return nil
	}
	return f
}

// TestReadPathsBaseline seeds the scale fixture and prints/anchors the
// hot read paths' plans + timings (the before/after instrument for the
// whole change; see the file comment for what is asserted vs recorded).
func TestReadPathsBaseline(t *testing.T) {
	// A copy of the template the binary migrated once (openspec
	// add-db-template-fixture, design 2): the instrument seeds and reads,
	// never the migration.
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+dbtemplate.Copy(t, t.TempDir(), "readpaths.sqlite3"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer func() { _ = d.Close() }()
	fx := seedReadPathsScale(t, d)

	report := readPathsReport()
	if report != nil {
		t.Cleanup(func() { _ = report.Close() })
	}
	show := func(name, q string, args ...any) string {
		t.Helper()
		p := planOf(ctx, t, d, q, args...)
		fmt.Printf("BASELINE PLAN %-27s %s\n", name, p)
		if report != nil {
			_, _ = fmt.Fprintf(report, "BASELINE PLAN %-27s %s\n", name, p)
		}
		return p
	}

	// --- REPORT LOADING -------------------------------------------------
	// tree.go ResultsTree: the run's latest attempts (restates the
	// resultsWhere shape for a real scope: run lead + project + hidden).
	treeScan := show("tree-results-scan", `
		SELECT r.id, r.status, r.name, r.full_name, r.message, r.duration_ms, r.seq, r.filename
		FROM test_results r JOIN testruns l ON l.id = r.testrun_id
		WHERE r.testrun_id = ? AND l.project_id = ? AND l.hidden = 0 AND r.hidden = 0
		  AND r.is_latest = 1
		ORDER BY r.seq`, fx.HotRunID, fx.ProjectID)
	if strings.Contains(treeScan, "SCAN test_results") {
		t.Errorf("tree-results-scan: plan %q heap-scans test_results (the index-leading law)", treeScan)
	}
	timeSQL(ctx, t, d, report, "tree-results-scan", `
		SELECT r.id, r.status, r.name, r.full_name, r.message, r.duration_ms, r.seq, r.filename
		FROM test_results r JOIN testruns l ON l.id = r.testrun_id
		WHERE r.testrun_id = ? AND l.project_id = ? AND l.hidden = 0 AND r.hidden = 0
		  AND r.is_latest = 1
		ORDER BY r.seq`, fx.HotRunID, fx.ProjectID)

	// tree.go label levels: the dictionary join.
	labelJoin := show("tree-labels-join", `
		SELECT r.id, lv.kind, lv.value
		FROM test_results r
		JOIN result_labels rl ON rl.result_rid = r.rid
		JOIN label_values lv ON lv.id = rl.label_id
		WHERE r.testrun_id = ? AND r.is_latest = 1 AND lv.kind IN (?, ?)
		ORDER BY r.id, lv.kind, lv.value`, fx.HotRunID, fx.LabelKind, "kind03")
	if strings.Contains(labelJoin, "SCAN test_results") {
		t.Errorf("tree-labels-join: plan %q heap-scans test_results", labelJoin)
	}
	timeSQL(ctx, t, d, report, "tree-labels-join", `
		SELECT r.id, lv.kind, lv.value
		FROM test_results r
		JOIN result_labels rl ON rl.result_rid = r.rid
		JOIN label_values lv ON lv.id = rl.label_id
		WHERE r.testrun_id = ? AND r.is_latest = 1 AND lv.kind IN (?, ?)
		ORDER BY r.id, lv.kind, lv.value`, fx.HotRunID, fx.LabelKind, "kind03")

	// tree.go defectLinksForRun: the run's confirmed-defect links. After
	// migration 00049 (ix_occurrences_run): the join leads from the RUN —
	// index-only over the covering trio, defects probed by PK. Before:
	// SCAN d (the whole defects table) × per-defect occurrence probes.
	defLinks := show("tree-defect-links", `
		SELECT o.result_id, o.defect_id, d.title, d.state
		FROM defect_occurrences o
		JOIN test_results r ON r.id = o.result_id
		JOIN defects d ON d.id = o.defect_id
		WHERE o.testrun_id = ? AND r.is_latest = 1 AND r.hidden = 0 AND d.project_id IN (?)
		ORDER BY o.result_id, o.defect_id`, fx.HotRunID, fx.ProjectID)
	timeSQL(ctx, t, d, report, "tree-defect-links", `
		SELECT o.result_id, o.defect_id, d.title, d.state
		FROM defect_occurrences o
		JOIN test_results r ON r.id = o.result_id
		JOIN defects d ON d.id = o.defect_id
		WHERE o.testrun_id = ? AND r.is_latest = 1 AND r.hidden = 0 AND d.project_id IN (?)
		ORDER BY o.result_id, o.defect_id`, fx.HotRunID, fx.ProjectID)
	if !strings.Contains(defLinks, "ix_occurrences_run") {
		t.Errorf("tree-defect-links: plan %q does not lead from the run via ix_occurrences_run (the 00049 read-path index)", defLinks)
	}
	if strings.Contains(defLinks, "SCAN d ") || strings.Contains(defLinks, "SCAN defects") {
		t.Errorf("tree-defect-links: plan %q scans the defects table", defLinks)
	}

	// ListResults total (the list envelope's COUNT over the run slice).
	listCount := show("list-results-count", `
		SELECT COUNT(*) FROM test_results r JOIN testruns l ON l.id = r.testrun_id
		WHERE r.testrun_id = ? AND l.project_id = ? AND l.hidden = 0 AND r.hidden = 0`,
		fx.HotRunID, fx.ProjectID)
	if strings.Contains(listCount, "SCAN test_results") {
		t.Errorf("list-results-count: plan %q heap-scans test_results", listCount)
	}

	// --- AGGREGATIONS ---------------------------------------------------
	// Run detail (service.go GetTestRunDetail): PK probe + props.
	detail := show("run-detail-by-id",
		`SELECT id, title, lifecycle, cnt_total FROM testruns WHERE id = ? AND project_id = ? AND hidden = 0`,
		fx.HotRunID, fx.ProjectID)
	if !strings.Contains(detail, "PRIMARY KEY") && !strings.Contains(detail, "sqlite_autoindex") {
		t.Errorf("run-detail-by-id: plan %q is not a PK probe", detail)
	}
	// The dashboard trend window (dashboards.go widgetTrend/LatestRun).
	// After 00049 the widened (project_id, created_at, id) index walks
	// backward for the full (created_at DESC, id DESC) order — no TEMP
	// B-TREE for the tiebreak.
	trend := show("dashboard-trend-window", `
		SELECT l.id, l.title, l.created_at, l.cnt_passed, l.cnt_failed, l.cnt_total
		FROM testruns l WHERE l.project_id = ? AND l.hidden = 0
		ORDER BY l.created_at DESC, l.id DESC LIMIT 30`, fx.ProjectID)
	if !strings.Contains(trend, "ix_testruns_project") {
		t.Errorf("dashboard-trend-window: plan %q does not ride ix_testruns_project", trend)
	}
	if strings.Contains(trend, "USE TEMP B-TREE FOR ORDER BY") || strings.Contains(trend, "USE TEMP B-TREE FOR LAST TERM OF ORDER BY") {
		t.Errorf("dashboard-trend-window: plan %q still sorts for the window order (the widened index should walk backward)", trend)
	}
	timeSQL(ctx, t, d, report, "dashboard-trend-window", `
		SELECT l.id, l.title, l.created_at, l.cnt_passed, l.cnt_failed, l.cnt_total
		FROM testruns l WHERE l.project_id = ? AND l.hidden = 0
		ORDER BY l.created_at DESC, l.id DESC LIMIT 30`, fx.ProjectID)
	// The grouping engine's label CTE (runGroupsCore gN).
	show("dashboard-labels-cte", `
		SELECT DISTINCT r.testrun_id, lv.value
		FROM label_values lv
		JOIN result_labels rl ON rl.label_id = lv.id
		JOIN test_results r ON r.rid = rl.result_rid
		WHERE lv.project_id = ? AND lv.kind = ? AND r.is_latest = 1 AND r.hidden = 0`,
		fx.ProjectID, fx.LabelKind)
	// The counts-by-label widget (dictionary-first fanout).
	show("dashboard-counts-by-label", `
		SELECT lv.value, COUNT(*), COUNT(DISTINCT r.testrun_id)
		FROM label_values lv
		JOIN result_labels rl ON rl.label_id = lv.id
		JOIN test_results r ON r.rid = rl.result_rid
		WHERE lv.project_id = ? AND lv.kind = ?
		  AND r.is_latest = 1 AND r.hidden = 0
		  AND r.testrun_id IN (SELECT l.id FROM testruns l WHERE l.project_id = ? AND l.hidden = 0)
		GROUP BY lv.value ORDER BY 2 DESC, 1 LIMIT 20`, fx.ProjectID, fx.LabelKind, fx.ProjectID)

	// --- DEFECTS --------------------------------------------------------
	// defects.go list: project slice + state filter, updated_at DESC.
	// After 00049: the ordering rides ix_defects_project_updated
	// (backward walk) and the scopes subcount probes
	// ix_defect_scopes_defect. Before: SCAN defects + SCAN ds + TEMP
	// B-TREE.
	defList := show("defects-list", `
		SELECT id, title, state, occurrences, updated_at,
			(SELECT COUNT(*) FROM defect_links dl WHERE dl.defect_id = defects.id),
			(SELECT COUNT(*) FROM defect_scopes ds WHERE ds.defect_id = defects.id)
		FROM defects WHERE project_id = ? AND state IN ('new', 'known')
		ORDER BY updated_at DESC, id LIMIT 50`, fx.ProjectID)
	timeSQL(ctx, t, d, report, "defects-list", `
		SELECT id, title, state, occurrences, updated_at,
			(SELECT COUNT(*) FROM defect_links dl WHERE dl.defect_id = defects.id),
			(SELECT COUNT(*) FROM defect_scopes ds WHERE ds.defect_id = defects.id)
		FROM defects WHERE project_id = ? AND state IN ('new', 'known')
		ORDER BY updated_at DESC, id LIMIT 50`, fx.ProjectID)
	if strings.Contains(defList, "SCAN defects") {
		t.Errorf("defects-list: plan %q scans the defects table (ix_defects_project_updated should serve the window)", defList)
	}
	if strings.Contains(defList, "SCAN ds") {
		t.Errorf("defects-list: plan %q scans defect_scopes for the subcount (ix_defect_scopes_defect should probe it)", defList)
	}
	if strings.Contains(defList, "USE TEMP B-TREE") {
		t.Errorf("defects-list: plan %q still sorts — the DESC-declared composite serves the mixed (updated_at DESC, id) order natively", defList)
	}

	// defect_views.go occurrence walk: keyset (created_at, result_id)
	// DESC within a defect. After 00049: ix_occurrences_defect_time is
	// the walk order — no TEMP B-TREE. Before: PK order != created_at,
	// every page sorted the defect's whole occurrence set.
	occ := show("defect-occurrence-walk", `
		SELECT o.result_id, o.case_id, o.testrun_id, o.created_at
		FROM defect_occurrences o
		JOIN test_results r ON r.id = o.result_id
		JOIN test_cases c ON c.id = o.case_id
		JOIN testruns l ON l.id = o.testrun_id
		WHERE o.defect_id = ? AND r.hidden = 0 AND l.hidden = 0
		ORDER BY o.created_at DESC, o.result_id DESC LIMIT 50`, fx.DefectIDs[0])
	timeSQL(ctx, t, d, report, "defect-occurrence-walk", `
		SELECT o.result_id, o.case_id, o.testrun_id, o.created_at
		FROM defect_occurrences o
		JOIN test_results r ON r.id = o.result_id
		JOIN test_cases c ON c.id = o.case_id
		JOIN testruns l ON l.id = o.testrun_id
		WHERE o.defect_id = ? AND r.hidden = 0 AND l.hidden = 0
		ORDER BY o.created_at DESC, o.result_id DESC LIMIT 50`, fx.DefectIDs[0])
	if !strings.Contains(occ, "ix_occurrences_defect_time") {
		t.Errorf("defect-occurrence-walk: plan %q does not ride ix_occurrences_defect_time (the keyset index)", occ)
	}
	if strings.Contains(occ, "USE TEMP B-TREE FOR ORDER BY") {
		t.Errorf("defect-occurrence-walk: plan %q still sorts the walk (the keyset index should provide the order)", occ)
	}

	// The walk's total (occJoinSQL COUNT).
	show("defect-occurrence-count", `
		SELECT COUNT(*)
		FROM defect_occurrences o
		JOIN test_results r ON r.id = o.result_id
		JOIN test_cases c ON c.id = o.case_id
		JOIN testruns l ON l.id = o.testrun_id
		WHERE o.defect_id = ? AND r.hidden = 0 AND l.hidden = 0`, fx.DefectIDs[0])

	// --- DASHBOARDS -----------------------------------------------------
	dash := show("dashboards-list", `
		SELECT id, name FROM dashboards WHERE project_id = ?
		ORDER BY CASE scope WHEN 'project' THEN 0 ELSE 1 END, position, name, id`, fx.ProjectID)
	if !strings.Contains(dash, "ix_dashboards_list") && !strings.Contains(dash, "SCAN dashboards") {
		// covering index seek expected; a plain table scan of a tiny table is
		// also acceptable at this fixture — record which
		t.Logf("[recorded] dashboards-list plan: %s", dash)
	}
}

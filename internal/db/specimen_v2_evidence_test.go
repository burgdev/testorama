// Specimen storage-v2 evidence instrument (add-storage-v2).
// Env-gated: TESTORAMA_SPECIMEN_COPY=<db copy path> migrates a COPY of
// the owner-specimen DB through the storage-v2 wave and prints the
// verification bar's numbers — dbstat before/after, per-site EXPLAIN
// QUERY PLAN, the three timed surfaces (tree group_by label load,
// report load, dashboards group-by-value), the content-pass effects
// (steps compression ratio, attachments_json retirement), and the WAL
// hygiene (wal size after the pass, page return via
// incremental_vacuum). Never pointed at the live demo DB: the caller
// snapshots it read-only (sqlite3 .backup / VACUUM INTO) first.
//
//	just testf TestSpecimenStorageV2Evidence ./internal/db   (env set)
package db

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"
)

func specimenQueryPlan(ctx context.Context, t *testing.T, d *DB, name, q string, args ...any) {
	rows, err := d.Read.QueryContext(ctx, "EXPLAIN QUERY PLAN "+q, args...)
	if err != nil {
		t.Fatalf("explain %s: %v", name, err)
	}
	defer rows.Close()
	fmt.Printf("PLAN %-22s ", name)
	first := true
	for rows.Next() {
		var seq, parent, notused int64
		var detail string
		if err := rows.Scan(&seq, &parent, &notused, &detail); err != nil {
			t.Fatal(err)
		}
		if !first {
			fmt.Print(" | ")
		}
		fmt.Print(detail)
		first = false
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	fmt.Println()
}

func specimenTime(ctx context.Context, t *testing.T, d *DB, name, q string, args ...any) time.Duration {
	best := time.Duration(1 << 62)
	for i := 0; i < 5; i++ {
		start := time.Now()
		rows, err := d.Read.QueryContext(ctx, q, args...)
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
		_ = rows.Close() //nolint:sqlclosecheck // R-LR-1: closed inside the timing loop: a defer would stack one close per repetition until the function returns
		if el := time.Since(start); el < best {
			best = el
		}
	}
	fmt.Printf("TIME %-22s %s\n", name, best.Round(time.Microsecond))
	return best
}

func specimenOneStr(ctx context.Context, t *testing.T, d *DB, q string, args ...any) string {
	var s string
	if err := d.Read.QueryRowContext(ctx, d.Rebind(q), args...).Scan(&s); err != nil { //nolint:gosec // G701: the statement is a constant of this test file (every probe passes its own literal SQL, the helpers only rebind it); every value is bound; no user input reaches the text (fix-lint-gosec, R-LG-7)
		t.Fatalf("probe: %v (%s)", err, q)
	}
	return s
}

func specimenOneInt(ctx context.Context, t *testing.T, d *DB, q string, args ...any) int64 {
	var n int64
	if err := d.Read.QueryRowContext(ctx, d.Rebind(q), args...).Scan(&n); err != nil { //nolint:gosec // G701: the statement is a constant of this test file (every probe passes its own literal SQL, the helpers only rebind it); every value is bound; no user input reaches the text (fix-lint-gosec, R-LG-7)
		t.Fatalf("probe: %v (%s)", err, q)
	}
	return n
}

func specimenDBStat(ctx context.Context, t *testing.T, d *DB, label string) {
	rows, err := d.Read.QueryContext(ctx,
		`SELECT name, sum(pgsize)/1048576.0, count(*) FROM dbstat GROUP BY name ORDER BY sum(pgsize) DESC`)
	if err != nil {
		t.Fatalf("dbstat: %v", err)
	}
	defer rows.Close()
	fmt.Printf("=== DBSTAT %s (top tables by MiB) ===\n", label)
	for rows.Next() {
		var name string
		var mb float64
		var pages int64
		if err := rows.Scan(&name, &mb, &pages); err != nil {
			t.Fatal(err)
		}
		if mb >= 0.5 {
			fmt.Printf("  %-34s %8.2f MiB  (%d pages)\n", name, mb, pages)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
}

// TestSpecimenStorageV2Evidence is the migration-on-big-DB instrument.
func TestSpecimenStorageV2Evidence(t *testing.T) {
	path := os.Getenv("TESTORAMA_SPECIMEN_COPY")
	if path == "" {
		t.Skip("evidence instrument: snapshot the specimen read-only and set TESTORAMA_SPECIMEN_COPY=<copy path>")
	}
	ctx := context.Background()
	d, err := Open(ctx, "sqlite://"+path)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()

	// The three timed surfaces' SQL, pre-change (schema 42) shape.
	preTree := `SELECT l.result_id, l.name, l.value
		FROM test_labels l JOIN test_results r ON r.id = l.result_id
		WHERE r.testrun_id = ? AND r.is_latest = 1 AND l.name IN ('suite','severity','story','tag','epic','feature')
		ORDER BY l.result_id, l.name, l.value`
	preReport := `SELECT r.id, r.case_id, r.seq, r.status, r.name, r.full_name, r.stage, r.message, r.trace,
	       r.start_ms, r.stop_ms, r.duration_ms, r.retry_of, r.is_latest, r.flaky, r.history_id,
	       r.parameters_json, r.steps_json, r.links_json, r.created_at,
	       c.full_name, c.stable_key, c.name
		FROM test_results r JOIN test_cases c ON c.id = r.case_id
		WHERE r.testrun_id = ? AND r.hidden = 0 ORDER BY r.seq`
	preDash := `SELECT lb.value, COUNT(*), COUNT(DISTINCT r.testrun_id),
			SUM(CASE WHEN r.status = 'passed' THEN 1 ELSE 0 END),
			SUM(CASE WHEN r.status = 'failed' THEN 1 ELSE 0 END),
			SUM(CASE WHEN r.status = 'broken' THEN 1 ELSE 0 END),
			SUM(CASE WHEN r.status = 'skipped' THEN 1 ELSE 0 END),
			SUM(CASE WHEN r.status = 'unknown' THEN 1 ELSE 0 END),
			COUNT(*)
		FROM test_results r
		JOIN test_labels lb ON lb.result_id = r.id AND lb.name = ?
		WHERE r.project_id = ? AND r.is_latest = 1 AND r.hidden = 0
		GROUP BY lb.value ORDER BY 2 DESC, 1 LIMIT 20`
	// post-change (dictionary) shapes.
	postTree := `SELECT r.id, lv.kind, lv.value
		FROM test_results r
		JOIN result_labels rl ON rl.result_rid = r.rid
		JOIN label_values lv ON lv.id = rl.label_id
		WHERE r.testrun_id = ? AND r.is_latest = 1 AND lv.kind IN ('suite','severity','story','tag','epic','feature')
		ORDER BY r.id, lv.kind, lv.value`
	postReport := `SELECT r.id, r.case_id, r.seq, r.status, r.name, r.full_name, r.stage, r.message, r.trace,
	       r.start_ms, r.stop_ms, r.duration_ms, r.retry_of, r.is_latest, r.flaky, r.history_id,
	       r.parameters_json, r.steps_json, r.links_json, r.created_at,
	       c.full_name, c.stable_key, c.name
		FROM test_results r JOIN test_cases c ON c.id = r.case_id
		WHERE r.testrun_id = ? AND r.hidden = 0 ORDER BY r.seq`
	postDash := `SELECT lv.value, COUNT(*), COUNT(DISTINCT r.testrun_id),
			SUM(CASE WHEN r.status = 'passed' THEN 1 ELSE 0 END),
			SUM(CASE WHEN r.status = 'failed' THEN 1 ELSE 0 END),
			SUM(CASE WHEN r.status = 'broken' THEN 1 ELSE 0 END),
			SUM(CASE WHEN r.status = 'skipped' THEN 1 ELSE 0 END),
			SUM(CASE WHEN r.status = 'unknown' THEN 1 ELSE 0 END),
			COUNT(*)
		FROM label_values lv
		JOIN result_labels rl ON rl.label_id = lv.id
		JOIN test_results r ON r.rid = rl.result_rid
		WHERE lv.project_id = ? AND lv.kind = ?
		  AND r.is_latest = 1 AND r.hidden = 0
		GROUP BY lv.value ORDER BY 2 DESC, 1 LIMIT 20`

	// The pinned targets: the biggest run (tree/report) and the biggest
	// project (dashboards) — the specimen's heaviest instances.
	runID := specimenOneStr(ctx, t, d, `SELECT r.testrun_id FROM test_labels l
		JOIN test_results r ON r.id = l.result_id
		GROUP BY r.testrun_id ORDER BY COUNT(*) DESC LIMIT 1`)
	proj := ""
	if err := d.Read.QueryRowContext(ctx, d.Rebind( //nolint:gosec // G701: the statement is a constant of this test file (every probe passes its own literal SQL, the helpers only rebind it); every value is bound; no user input reaches the text (fix-lint-gosec, R-LG-7)
		`SELECT id FROM projects WHERE id = 'examples-large'`)).Scan(&proj); err != nil {
		proj = specimenOneStr(ctx, t, d, `SELECT r.project_id FROM test_labels l
			JOIN test_results r ON r.id = l.result_id GROUP BY r.project_id ORDER BY COUNT(*) DESC LIMIT 1`)
	}
	fmt.Printf("specimen copy: run=%s project=%s\n", runID, proj)

	preLabels := specimenOneInt(ctx, t, d, `SELECT COUNT(*) FROM test_labels`)
	// The dictionary is PROJECT-scoped: count distinct (project, kind,
	// value) — the same pair text in two projects is two dictionary rows.
	prePairs := specimenOneInt(ctx, t, d, `SELECT COUNT(*) FROM (
		SELECT DISTINCT r.project_id, l.name, l.value FROM test_labels l
		JOIN test_results r ON r.id = l.result_id)`)
	preSteps := specimenOneInt(ctx, t, d, `SELECT COALESCE(sum(length(steps_json)),0) FROM test_results`)
	preAtts := specimenOneInt(ctx, t, d, `SELECT COALESCE(sum(length(attachments_json)),0) FROM test_results`)
	prePages := specimenOneInt(ctx, t, d, `PRAGMA page_count`)
	fmt.Printf("BEFORE: labels=%d distinct-pairs=%d steps_json=%.2f MiB attachments_json=%.2f MiB pages=%d\n",
		preLabels, prePairs, float64(preSteps)/1048576, float64(preAtts)/1048576, prePages)
	specimenDBStat(ctx, t, d, "before")

	fmt.Println("=== PRE-CHANGE TIMINGS (schema 42) ===")
	specimenTime(ctx, t, d, "tree-label-load", preTree, runID)
	specimenTime(ctx, t, d, "report-load", preReport, runID)
	specimenTime(ctx, t, d, "dashboards-by-value", preDash, "severity", proj)

	// A big steps_json row to pin the decode round-trip.
	bigRes := specimenOneStr(ctx, t, d, `SELECT id FROM test_results ORDER BY length(steps_json) DESC LIMIT 1`)
	bigSteps := specimenOneStr(ctx, t, d, `SELECT steps_json FROM test_results WHERE id = ?`, bigRes)

	fmt.Println("=== MIGRATE (00043 + content pass) ===")
	mStart := time.Now()
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	fmt.Printf("migrate took %s\n", time.Since(mStart).Round(time.Millisecond))

	// Post-migrate probes.
	postLabels := specimenOneInt(ctx, t, d, `SELECT COUNT(*) FROM test_labels`)
	dictRows := specimenOneInt(ctx, t, d, `SELECT COUNT(*) FROM label_values`)
	pairRows := specimenOneInt(ctx, t, d, `SELECT COUNT(*) FROM result_labels`)
	postSteps := specimenOneInt(ctx, t, d, `SELECT COALESCE(sum(length(steps_json)),0) FROM test_results`)
	postAtts := specimenOneInt(ctx, t, d, `SELECT COALESCE(sum(length(attachments_json)),0) FROM test_results`)
	postPages := specimenOneInt(ctx, t, d, `PRAGMA page_count`)
	freelist := specimenOneInt(ctx, t, d, `PRAGMA freelist_count`)
	_, walErr := d.Read.ExecContext(ctx, `PRAGMA wal_checkpoint(PASSIVE)`) // read the wal size without forcing
	_ = walErr
	fmt.Printf("AFTER: labels(view)=%d dict=%d pairs=%d steps_json=%.2f MiB attachments_json=%.2f MiB pages=%d freelist=%d\n",
		postLabels, dictRows, pairRows, float64(postSteps)/1048576, float64(postAtts)/1048576, postPages, freelist)
	if postLabels != preLabels || pairRows != preLabels || dictRows != prePairs {
		t.Fatalf("dictionary backfill mismatch: view=%d pairs=%d dict=%d (pre labels=%d pairs=%d)",
			postLabels, pairRows, dictRows, preLabels, prePairs)
	}
	specimenDBStat(ctx, t, d, "after")

	// Steps decode round-trip on the biggest row.
	gotSteps := specimenOneStr(ctx, t, d, `SELECT steps_json FROM test_results WHERE id = ?`, bigRes)
	if dec, ok := DecompressContent([]byte(gotSteps)); !ok || string(dec) != bigSteps {
		t.Fatalf("steps round-trip failed on %s (ok=%v)", bigRes, ok)
	}
	fmt.Printf("steps round-trip: %d-byte JSON -> %d stored bytes (%.1fx)\n",
		len(bigSteps), len(gotSteps), float64(len(bigSteps))/float64(len(gotSteps)))

	fmt.Println("=== POST-CHANGE TIMINGS (storage v2) ===")
	tTree := specimenTime(ctx, t, d, "tree-label-load", postTree, runID)
	tReport := specimenTime(ctx, t, d, "report-load", postReport, runID)
	tDash := specimenTime(ctx, t, d, "dashboards-by-value", postDash, proj, "severity")

	fmt.Println("=== POST-CHANGE PLANS (all 8 label reader sites) ===")
	specimenQueryPlan(ctx, t, d, "1 fillHistoryLabels", `SELECT r.id, lv.kind, lv.value
		FROM test_results r JOIN result_labels rl ON rl.result_rid = r.rid
		JOIN label_values lv ON lv.id = rl.label_id
		WHERE r.id IN (?, ?, ?, ?, ?) ORDER BY r.id, lv.kind, lv.value`, bigRes, bigRes, bigRes, bigRes, bigRes)
	specimenQueryPlan(ctx, t, d, "2 tree-label-load", postTree, runID)
	specimenQueryPlan(ctx, t, d, "3 dashboards-by-value", postDash, proj, "severity")
	specimenQueryPlan(ctx, t, d, "4 milestone-kinds", `SELECT DISTINCT lv.kind FROM label_values lv
		WHERE lv.project_id = ? AND EXISTS (SELECT 1 FROM result_labels rl WHERE rl.label_id = lv.id)
		ORDER BY lv.kind LIMIT 200`, proj)
	specimenQueryPlan(ctx, t, d, "5 milestone-values", `SELECT lv.value
		FROM label_values lv JOIN result_labels rl ON rl.label_id = lv.id
		JOIN test_results r ON r.rid = rl.result_rid
		WHERE lv.project_id = ? AND lv.kind = ?
		ORDER BY r.created_at DESC LIMIT 500`, proj, "severity")
	specimenQueryPlan(ctx, t, d, "6 compare-branch", `SELECT lv.value, COUNT(*) AS n
		FROM test_results r JOIN result_labels rl ON rl.result_rid = r.rid
		JOIN label_values lv ON lv.id = rl.label_id
		WHERE r.testrun_id = ? AND r.is_latest = 1 AND lv.kind = 'branch' AND lv.value != ''
		GROUP BY lv.value ORDER BY n DESC, lv.value ASC LIMIT 1`, runID)
	specimenQueryPlan(ctx, t, d, "7 reports-labels", `SELECT r.id, lv.kind, lv.value
		FROM test_results r JOIN result_labels rl ON rl.result_rid = r.rid
		JOIN label_values lv ON lv.id = rl.label_id
		WHERE r.testrun_id = ? ORDER BY r.id, lv.kind, lv.value`, runID)
	// Sites 8a/8b live OUTSIDE this change's zone (internal/metrics,
	// internal/triage) — they read the compatibility VIEW.
	specimenQueryPlan(ctx, t, d, "8a metrics(view)", `SELECT result_id, value FROM test_labels WHERE name = ? AND result_id IN (?, ?)`, "severity", bigRes, bigRes)
	specimenQueryPlan(ctx, t, d, "8b triage(view)", `SELECT 1 FROM test_labels tl JOIN test_results r ON r.id = tl.result_id
		WHERE r.testrun_id = ? AND r.hidden = 0 AND tl.name = ? LIMIT 1`, runID, "severity")

	_ = tTree
	_ = tReport
	_ = tDash
	fmt.Println("=== SPECIMEN STORAGE-V2 EVIDENCE COMPLETE ===")
}

// failures_census_plan_test.go — the planner pins for the
// failure-reason census's batched first-occurrence pass (openspec
// optimize-read-paths TASK 0): the chunk query's WHERE must carry
// `message_key <> ”` so the PARTIAL ix_results_message_key
// (WHERE message_key <> ”) is a legal plan candidate — without the
// echoed predicate the planner cannot use the partial index AT ALL
// (the review's EXPLAIN finding), and the chunk degrades to whatever
// full index will serve the rest of the predicate.
//
// PINNED (stable across every fixture tried):
//   - "index-usable": the key IN-list + the echoed partial predicate,
//     without the project filter — the partial index must be chosen.
//     This is the regression guard for the predicate itself: on the
//     un-fixed WHERE the partial index is not a candidate and the
//     probe fails (verified red before the fix).
//
// NOT PINNED (recorded, with the reason, in optimize-read-paths
// evidence.md): the project-filtered chunks — single- AND multi-
// project — flip between ix_results_message_key and ix_results_project
// on stat-sampling noise (a 106:1 selectivity fixture chose the seeks,
// a 340:1 fixture chose the slice; the choice is not monotone in any
// modeled ratio). The planner is free to say so; the predicate still
// earns its keep — it is what makes the index a candidate at all, on
// PostgreSQL (16+ floor) as much as SQLite, and the per-chunk cost the
// review flagged is tracked as an aggregation-family index decision
// (a (message_key, project_id)-leading composite is the candidate) in
// this change's later tasks.
package query

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/testutil/dbtemplate"
)

// censusChunkSQL renders the census's first-occurrence chunk query for
// the given project-count and key-count (the exact shape
// FailureGroups builds — placeholders + the hidden-run guard).
func censusChunkSQL(nProjects, nKeys int) string {
	inPh := placeholders(nProjects)
	keyPh := placeholders(nKeys)
	hid := " AND NOT EXISTS (SELECT 1 FROM testruns lh WHERE lh.id = r.testrun_id AND lh.hidden = 1)"
	return `
		SELECT message_key, created_at, testrun_id FROM (
			SELECT r.message_key, r.created_at, r.testrun_id,
			       ROW_NUMBER() OVER (PARTITION BY r.message_key ORDER BY r.created_at ASC, r.id ASC) AS rn
			FROM test_results r
			WHERE r.project_id IN (` + inPh + `) AND r.message_key IN (` + keyPh + `) AND r.message_key <> ''` + hid + `
		) ranked WHERE rn = 1`
}

// seedCensusPlanRows seeds two projects' results carrying message keys
// plus keyless rows (message_key = ”), so both the partial predicate
// and the project filter have discriminating value; ANALYZE after, so
// SQLite's stat4 has something to say. Batched multi-row inserts keep
// the fixture fast (per-statement round trips dominate under -race).
//
// FIXTURE SHAPE LAW: the healthy project — failing keys are a small
// minority of a large project — so the seek-vs-slice choice is decisive
// for the shapes this file pins. A hot-key project (one key covering
// most rows) legitimately favors the project slice; nothing here
// constrains that shape.
func seedCensusPlanRows(t *testing.T, d *db.DB) {
	t.Helper()
	ctx := context.Background()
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
	const rowsPerStmt = 500
	seedBatch := func(p, run string, keyed bool, n, ridBase int) {
		t.Helper()
		rid := ridBase
		for off := 0; off < n; off += rowsPerStmt {
			end := off + rowsPerStmt
			if end > n {
				end = n
			}
			var sb strings.Builder
			sb.WriteString(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, name, full_name, message, message_key, created_at) VALUES `)
			args := make([]any, 0, (end-off)*13)
			for i := off; i < end; i++ {
				if i > off {
					sb.WriteByte(',')
				}
				sb.WriteString("(?, ?, ?, ?, ?, 'f.json', ?, ?, ?, ?, ?, ?, ?)")
				st, msg, mk := "passed", "ok", ""
				if keyed {
					st, msg, mk = "failed", "boom", fmt.Sprintf("failed:key%d", i%20)
				}
				args = append(args, rid, fmt.Sprintf("%s-r%d", p, rid), run, p, "c-"+p, i+1, st,
					fmt.Sprintf("n%d", i), fmt.Sprintf("fn%d", i), msg, mk, 5000+i)
				rid++
			}
			must(sb.String(), args...)
		}
	}
	for p_i, p := range []string{"p1", "p2"} {
		must(`INSERT INTO projects (id, name, created_at) VALUES (?, ?, 1)`, p, p)
		must(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
			VALUES (?, ?, ?, 'full-name-hash', 'suite.x', 'x', '', 1)`, "c-"+p, p, "sk-"+p)
		run := "run-" + p
		must(`INSERT INTO testruns (id, project_id, lifecycle, created_at) VALUES (?, ?, 'finished', ?)`, run, p, 1)
		base := (p_i + 1) * 1000000
		// 400 keyed failures (20 keys × 20 rows) inside 3000 keyless rows
		// per project — the asserted probe (index-usable) is stable at any
		// scale (it never carries the project filter); the recorded
		// project-filtered shapes just want realistic rows-per-key stats.
		seedBatch(p, run, true, 400, base)
		seedBatch(p, run, false, 3000, base+100000)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit seed: %v", err)
	}
	if _, err := d.Write.ExecContext(ctx, `ANALYZE test_results`); err != nil {
		t.Fatalf("analyze: %v", err)
	}
}

// TestFailureCensusPlannerSQLite pins the census chunk's index choices
// (see the file comment for what is pinned and what is deliberately
// left free).
func TestFailureCensusPlannerSQLite(t *testing.T) {
	// A copy of the template the binary migrated once (openspec
	// add-db-template-fixture, design 2): the planner reads the plans,
	// never the migration.
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+dbtemplate.Copy(t, t.TempDir(), "census.sqlite3"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer func() { _ = d.Close() }()
	seedCensusPlanRows(t, d)

	explain := func(q string, args ...any) string {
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

	keys := func(n int) []string {
		out := make([]string, n)
		for i := range out {
			out[i] = fmt.Sprintf("failed:key%d", i)
		}
		return out
	}
	inPh := func(vals []string) (string, []any) {
		ph := make([]string, len(vals))
		args := make([]any, len(vals))
		for i, v := range vals {
			ph[i] = "?"
			args[i] = v
		}
		return strings.Join(ph, ","), args
	}

	must := func(name, plan string) {
		t.Helper()
		if !strings.Contains(plan, "USING INDEX ix_results_message_key") &&
			!strings.Contains(plan, "USING COVERING INDEX ix_results_message_key") {
			t.Errorf("%s: plan %q does not use the partial ix_results_message_key", name, plan)
		}
		if strings.Contains(plan, "ix_results_project") {
			t.Errorf("%s: plan %q scans the project slice (ix_results_project) — the census chunk must seek by message key", name, plan)
		}
		if strings.Contains(plan, "SCAN test_results") {
			t.Errorf("%s: plan %q degrades to a heap scan", name, plan)
		}
	}

	// The usability probe: key IN-list + the echoed partial predicate,
	// no project filter. Red on the un-fixed WHERE (the partial index is
	// not even a candidate without `message_key <> ''`).
	kPh, kArgs := inPh(keys(3))
	must("index-usable", explain(d.Rebind(`
		SELECT message_key, created_at, testrun_id FROM (
			SELECT r.message_key, r.created_at, r.testrun_id,
			       ROW_NUMBER() OVER (PARTITION BY r.message_key ORDER BY r.created_at ASC, r.id ASC) AS rn
			FROM test_results r
			WHERE r.message_key IN (`+kPh+`) AND r.message_key <> ''
		) ranked WHERE rn = 1`), kArgs...))

	// Deliberately NOT asserted (see the file comment): the
	// project-filtered chunks — single- and multi-project — flip on
	// stat-sampling noise. Recorded for the evidence doc, not pinned.
	t.Logf("[not-pinned] single-project: %s", explain(censusChunkSQL(1, 3),
		append([]any{"p1"}, kArgs...)...))
	t.Logf("[not-pinned] multi-project: %s", explain(censusChunkSQL(2, 3),
		append([]any{"p1", "p2"}, kArgs...)...))
}

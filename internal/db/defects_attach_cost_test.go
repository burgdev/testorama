// defects_attach_cost_test.go — the ingest-side write-cost measurement
// for optimize-read-paths' disputed index (the fix-round must-fix):
// ix_defects_project_updated carries updated_at, and attachTx bumps
// updated_at for EVERY newly written defect occurrence — so the index
// sits on the hot ingest path (a failing-result flood attaching to
// known defects rewrites it per result; on PG it also forfeits HOT
// updates for the defects row, churning every defects index per
// attach). This instrument measures the attach flood (occurrence
// INSERT + defects bump UPDATE) at three index states — v48 (no 00049),
// v49 full, v49 minus ONLY ix_defects_project_updated — plus the
// defects-list READ at a realistic 5000-defect project with/without
// the index, on SQLite always and Postgres when docker is up. Numbers
// land in $TESTORAMA_READPATHS_REPORT (same knob as the baseline
// instrument); assertions are shape-only, never timing.
package db_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/model"
)

// costReport mirrors measurement lines to the report file when set.
func costReport(t *testing.T) *os.File {
	t.Helper()
	p := os.Getenv("TESTORAMA_READPATHS_REPORT")
	if p == "" {
		return nil
	}
	f, err := os.OpenFile(p, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644) //nolint:gosec // G302: the cost report the measurement operator reads, a log appended to across runs: 0644 for the operator's own tools; G304: p is the operator's own TESTORAMA_READPATHS_REPORT, the file the measurement run was pointed at; G703: the taint source is that environment variable, the operator's own configuration, never a network input (fix-lint-gosec, R-LG-3, R-LG-4)
	if err != nil {
		return nil
	}
	t.Cleanup(func() { _ = f.Close() })
	return f
}

func costEmit(f *os.File, format string, a ...any) {
	fmt.Printf(format, a...)
	if f != nil {
		_, _ = fmt.Fprintf(f, format, a...)
	}
}

// seedAttachCostFixture seeds one project, one case/run, N fresh
// results for each of states flood rounds, and K known defects; plus
// (readState=true) extra quiet defects up to 5000 for the read-side
// measurement.
func seedAttachCostFixture(ctx context.Context, t *testing.T, d *db.DB, rounds, perRound, defects, readDefects int) {
	t.Helper()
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
	must(`INSERT INTO projects (id, name, created_at) VALUES ('cost', 'cost', 1)`)
	must(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
		VALUES ('c-cost', 'cost', 'sk-cost', 'full-name-hash', 'suite.x', 'x', '', 1)`)
	must(`INSERT INTO testruns (id, project_id, lifecycle, created_at) VALUES ('run-cost', 'cost', 'finished', 1)`)
	// Results: one per flood iteration per round (fresh ids so each
	// round's occurrence inserts are all writes).
	resRows := make([][]any, 0, rounds*perRound)
	for r := 0; r < rounds; r++ {
		for i := 0; i < perRound; i++ {
			rid := int64(r*10_000_000 + i + 1)
			resRows = append(resRows, []any{rid, fmt.Sprintf("res-cost-%d-%d", r, i), model.DefaultOrgID,
				"run-cost", "cost", "c-cost", "f.json", i + 1, "failed", "n", "fn", "boom",
				fmt.Sprintf("failed:cost%d", i%30), 5000 + rid})
		}
	}
	batch("test_results", []string{"rid", "id", "org_id", "testrun_id", "project_id", "case_id", "filename",
		"seq", "status", "name", "full_name", "message", "message_key", "created_at"}, resRows)
	// Defects: K hot (the flood attaches to these) + quiet ones up to
	// readDefects for the list measurement.
	total := readDefects
	if defects > total {
		total = defects
	}
	defRows := make([][]any, 0, total)
	now := int64(1_700_000_000_000)
	for i := 0; i < total; i++ {
		defRows = append(defRows, []any{fmt.Sprintf("dfc-cost-%05d", i), model.DefaultOrgID, "cost",
			fmt.Sprintf("Defect %d", i), "known", "product", "", now - 86400_000,
			now + int64(i)*1000, fmt.Sprintf("fp-%05d", i), "boom line", 0, nil,
			fmt.Sprintf("failed:cost%d", i%30)})
	}
	batch("defects", []string{"id", "org_id", "project_id", "title", "state", "category", "created_by",
		"created_at", "updated_at", "fingerprint", "message", "occurrences", "last_occurrence_at", "message_key"}, defRows)
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit: %v", err)
	}
}

// attachFlood runs perRound attachTx-shaped writes (occurrence INSERT +
// defects bump UPDATE) against the first hotDefects defects; returns
// the elapsed wall time.
func attachFlood(ctx context.Context, t *testing.T, d *db.DB, round, perRound, hotDefects int) time.Duration {
	t.Helper()
	tx, err := d.Write.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback() }()
	start := time.Now()
	for i := 0; i < perRound; i++ {
		resID := fmt.Sprintf("res-cost-%d-%d", round, i)
		defID := fmt.Sprintf("dfc-cost-%05d", i%hotDefects)
		occAt := int64(1_700_100_000_000) + int64(round)*int64(perRound) + int64(i)
		if _, err := tx.ExecContext(ctx, d.Rebind(`INSERT INTO defect_occurrences (defect_id, result_id, project_id, case_id, testrun_id, created_at)
			 VALUES (?, ?, ?, ?, ?, ?)
			 ON CONFLICT (defect_id, result_id) DO NOTHING`),
			defID, resID, "cost", "c-cost", "run-cost", occAt); err != nil {
			t.Fatalf("attach occurrence: %v", err)
		}
		if _, err := tx.ExecContext(ctx, d.Rebind(`UPDATE defects SET occurrences = occurrences + 1,
			   last_occurrence_at = CASE WHEN last_occurrence_at IS NULL OR last_occurrence_at < ? THEN ? ELSE last_occurrence_at END,
			   updated_at = ?
			 WHERE id = ?`), occAt, occAt, occAt, defID); err != nil {
			t.Fatalf("bump occurrences: %v", err)
		}
	}
	el := time.Since(start)
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit: %v", err)
	}
	return el
}

// pgDefectsHotStats returns (updates, hot_updates) for the defects table.
func pgDefectsHotStats(ctx context.Context, t *testing.T, d *db.DB) (upd, hot int64) {
	t.Helper()
	if err := d.Read.QueryRowContext(ctx,
		`SELECT n_tup_upd, n_tup_hot_upd FROM pg_stat_user_tables WHERE relname = 'defects'`).Scan(&upd, &hot); err != nil {
		t.Fatalf("pg stats: %v", err)
	}
	return upd, hot
}

// measureAttachCost runs the whole battery on one open, migrated DB.
func measureAttachCost(ctx context.Context, t *testing.T, d *db.DB, dialect string) {
	t.Helper()
	report := costReport(t)
	const (
		rounds   = 3 // v49-full, v49-minus-defects-idx, v48
		perRound = 2000
		hot      = 100  // the flood concentrates on 100 known defects
		readDef  = 5000 // the read-side project's defect count
	)
	seedAttachCostFixture(ctx, t, d, rounds, perRound, hot, readDef)

	costEmit(report, "=== attach-cost (%s) — %d attaches/round onto %d known defects ===\n", dialect, perRound, hot)
	if dialect == "postgres" {
		// reset stats for a clean read
		_, _ = d.Write.ExecContext(ctx, `SELECT pg_stat_reset()`)
	}
	// defectsIdxExists reports whether ix_defects_project_updated is
	// present (dialect-agnostic; post-split PG ships WITHOUT it).
	defectsIdxExists := func() bool {
		var one int
		if dialect == "postgres" {
			err := d.Read.QueryRowContext(ctx,
				`SELECT 1 FROM pg_indexes WHERE indexname = 'ix_defects_project_updated'`).Scan(&one)
			return err == nil
		}
		err := d.Read.QueryRowContext(ctx,
			`SELECT 1 FROM sqlite_master WHERE type = 'index' AND name = 'ix_defects_project_updated'`).Scan(&one)
		return err == nil
	}

	// State A: as migrated (SQLite: all five indexes; PG post-split:
	// no defects index — the divergence itself is part of the record).
	hadDefectsIdx := defectsIdxExists()
	elA := attachFlood(ctx, t, d, 0, perRound, hot)
	var hotA string
	if dialect == "postgres" {
		upd, h := pgDefectsHotStats(ctx, t, d)
		hotA = fmt.Sprintf(" (updates=%d, HOT=%d)", upd, h)
		_, _ = d.Write.ExecContext(ctx, `SELECT pg_stat_reset()`)
	}
	costEmit(report, "ATTACH TIME %-28s %s%s [defects-idx present: %v]\n", "A: as migrated", elA.Round(time.Microsecond), hotA, hadDefectsIdx)

	// State B: minus ONLY the defects-list index (created first on PG
	// post-split so the isolated cost stays measurable there too).
	if !hadDefectsIdx {
		if _, err := d.Write.ExecContext(ctx, `CREATE INDEX ix_defects_project_updated ON defects(project_id, updated_at DESC, id)`); err != nil {
			t.Fatalf("create defects idx (measurement-only): %v", err)
		}
	}
	if _, err := d.Write.ExecContext(ctx, `DROP INDEX ix_defects_project_updated`); err != nil {
		t.Fatalf("drop defects idx: %v", err)
	}
	elB := attachFlood(ctx, t, d, 1, perRound, hot)
	var hotB string
	if dialect == "postgres" {
		upd, h := pgDefectsHotStats(ctx, t, d)
		hotB = fmt.Sprintf(" (updates=%d, HOT=%d)", upd, h)
		_, _ = d.Write.ExecContext(ctx, `SELECT pg_stat_reset()`)
	}
	costEmit(report, "ATTACH TIME %-28s %s%s\n", "B: minus defects-idx", elB.Round(time.Microsecond), hotB)

	// State C: no 00049 at all (drop the remaining four; recreate after).
	for _, idx := range []string{"ix_occurrences_run", "ix_occurrences_defect_time", "ix_defect_scopes_defect"} {
		if _, err := d.Write.ExecContext(ctx, `DROP INDEX `+idx); err != nil {
			t.Fatalf("drop %s: %v", idx, err)
		}
	}
	if _, err := d.Write.ExecContext(ctx, `DROP INDEX ix_testruns_project`); err != nil {
		t.Fatalf("drop widened testruns idx: %v", err)
	}
	if _, err := d.Write.ExecContext(ctx, `CREATE INDEX ix_testruns_project ON testruns(project_id, created_at)`); err != nil {
		t.Fatalf("recreate testruns idx: %v", err)
	}
	elC := attachFlood(ctx, t, d, 2, perRound, hot)
	costEmit(report, "ATTACH TIME %-28s %s\n", "C: v48 (no 00049)", elC.Round(time.Microsecond))

	// The defects index's isolated write cost, stated (on PG post-split
	// A≡B — the delta there is run-to-run noise; the shipped shape
	// never carries the index).
	costEmit(report, "ATTACH DELTA defects-idx (A-B)  %s per %d attaches = %s/attach (SQLite-only meaning; PG ships without the index)\n",
		(elA - elB).Round(time.Microsecond), perRound, ((elA - elB) / perRound).Round(time.Microsecond))

	// --- READ SIDE: the defects list at 5000 defects, index vs not ----
	// Restore the defects index for the with-index read, then drop for
	// the without.
	if _, err := d.Write.ExecContext(ctx, `CREATE INDEX ix_defects_project_updated ON defects(project_id, updated_at DESC, id)`); err != nil {
		t.Fatalf("recreate defects idx: %v", err)
	}
	listQ := `SELECT id, title, state, occurrences, updated_at,
		(SELECT COUNT(*) FROM defect_links dl WHERE dl.defect_id = defects.id),
		(SELECT COUNT(*) FROM defect_scopes ds WHERE ds.defect_id = defects.id)
	FROM defects WHERE project_id = ? AND state IN ('new', 'known')
	ORDER BY updated_at DESC, id LIMIT 50`
	timeList := func() time.Duration {
		t.Helper()
		best := time.Duration(1 << 62)
		for i := 0; i < 5; i++ {
			start := time.Now()
			rows, err := d.Read.QueryContext(ctx, d.Rebind(listQ), "cost")
			if err != nil {
				t.Fatalf("list: %v", err)
			}
			for rows.Next() {
			}
			if err := rows.Err(); err != nil {
				t.Fatalf("list: %v", err)
			}
			_ = rows.Close() //nolint:sqlclosecheck // closed inside the best-of-five loop: a defer would hold the rows open until the closure returns; a read-side close of a probe's rows, no reader for its error (fix-lint-resources, R-LR-3; the discard's reason: fix-lint-gosec, R-LG-2)
			if el := time.Since(start); el < best {
				best = el
			}
		}
		return best
	}
	rWith := timeList()
	if _, err := d.Write.ExecContext(ctx, `DROP INDEX ix_defects_project_updated`); err != nil {
		t.Fatalf("drop defects idx (read): %v", err)
	}
	rWithout := timeList()
	planWith := ""
	if rows, err := d.Read.QueryContext(ctx, "EXPLAIN QUERY PLAN "+d.Rebind(listQ), "cost"); err == nil {
		defer rows.Close()
		var parts []string
		for rows.Next() {
			var seq, parent, notused int64
			var detail string
			_ = rows.Scan(&seq, &parent, &notused, &detail)
			parts = append(parts, detail)
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("explain query plan: %v", err)
		}
		planWith = strings.Join(parts, " | ")
	} else {
		planWith = "(pg: see report table)"
	}
	costEmit(report, "DEFECTS LIST read @%d defects: with-idx %s / without-idx %s (plan-without: %s)\n",
		readDef, rWith.Round(time.Microsecond), rWithout.Round(time.Microsecond), planWith)
}

// TestDefectsAttachCostSQLite runs the attach-cost battery on SQLite.
func TestDefectsAttachCostSQLite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "attachcost.sqlite3")
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer func() { _ = d.Close() }()
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	measureAttachCost(ctx, t, d, "sqlite")
}

// TestDefectsAttachCostPostgres runs the same battery on a disposable
// Postgres when docker is up (skips loudly otherwise; the HOT counters
// are the mechanism's direct evidence).
func TestDefectsAttachCostPostgres(t *testing.T) {
	ctx := context.Background()
	c, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("testorama"),
		postgres.WithUsername("testorama"),
		postgres.WithPassword("testorama"),
	)
	if err != nil {
		t.Skipf("docker/Postgres unavailable — Postgres attach-cost skipped (SQLite lane carries the measurement): %v", err)
	}
	t.Cleanup(func() {
		sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = c.Terminate(sctx)
	})
	dsn, err := c.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	d, err := db.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = d.Close() }()
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	measureAttachCost(ctx, t, d, "postgres")
}

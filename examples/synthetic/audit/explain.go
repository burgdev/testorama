package main

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// sqlDB is a thin read-only sqlite handle for the direct-SQL probes
// (EXPLAIN QUERY PLAN + execution timing on the scratch database,
// isolating query cost from HTTP).
type sqlDB struct {
	db *sql.DB
}

func openSQLite(dsn string) (*sqlDB, error) {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	return &sqlDB{db: db}, nil
}

func (s *sqlDB) close() { _ = s.db.Close() }

func (s *sqlDB) queryRowContext(ctx context.Context, q string, args ...any) *sql.Row {
	return s.db.QueryRowContext(ctx, q, args...)
}

// sqlRow is one measured statement: the EXPLAIN QUERY PLAN text
// (flattened), the row count and the execution wall time on the
// scratch data.
type sqlRow struct {
	Anchor  string // product source anchor (file:area)
	Surface string
	Plan    string
	Rows    int64
	Wall    time.Duration
	Verdict string // SEARCH (index) | SCAN — heuristic flags full scans
}

// explainSuite mirrors the hot surfaces' SQL (shapes copied from the
// product source, anchored in comments — column drift is accepted;
// WHERE/ORDER fidelity is what the planner verdicts ride on). Each
// statement runs EXPLAIN QUERY PLAN (plan text) then executes timed.
func (a *audit) explainSuite(ctx context.Context) error {
	if a.single == nil {
		return fmt.Errorf("no runs resolved")
	}
	db, err := a.h.openDB()
	if err != nil {
		return err
	}
	defer db.close()

	one := func(anchor, surface, q string, args ...any) error {
		row := sqlRow{Anchor: anchor, Surface: surface}
		planRows, err := db.db.QueryContext(ctx, "EXPLAIN QUERY PLAN "+q, args...)
		if err != nil {
			return fmt.Errorf("%s: EXPLAIN: %w", surface, err)
		}
		// The handle allows ONE connection: the rows are released by
		// Next at exhaustion (database/sql closes them there), so the
		// deferred close only ever acts on the error paths above.
		defer planRows.Close()
		var bits []string
		for planRows.Next() {
			var id, parent, notused int64
			var detail string
			if err := planRows.Scan(&id, &parent, &notused, &detail); err != nil {
				return err
			}
			bits = append(bits, detail)
		}
		if err := planRows.Err(); err != nil {
			return err
		}
		row.Plan = strings.Join(bits, " | ")

		start := time.Now()
		exec, err := db.db.QueryContext(ctx, q, args...)
		if err != nil {
			return fmt.Errorf("%s: exec: %w", surface, err)
		}
		defer exec.Close()
		var n int64
		for exec.Next() {
			n++
		}
		if err := exec.Err(); err != nil {
			return err
		}
		row.Rows, row.Wall = n, time.Since(start)
		row.Verdict = planVerdict(row.Plan)
		a.sql = append(a.sql, row)
		fmt.Printf("  %-42s %8d rows %7.1fms  %s\n", surface, n, float64(row.Wall.Microseconds())/1000, row.Verdict)
		return nil
	}

	run := a.single.ID
	// The census walk — internal/query/failures.go FailureGroups: one
	// ordered walk over the run's failing latest attempts.
	if err := one("query/failures.go:69", "census walk (run failures)",
		`SELECT message_key, status, message, COALESCE(defect_id,''), id, created_at
		 FROM test_results
		 WHERE testrun_id = ? AND is_latest = 1 AND hidden = 0
		   AND status IN ('failed','broken') AND message_key <> ''
		 ORDER BY message_key, created_at DESC, id DESC`, run); err != nil {
		return err
	}
	// The census first-occurrence chunk probe — query/failures.go:169
	// (ROW_NUMBER over a literal 200-key IN chunk, the batched arg-min —
	// keys fetched from the run, then the product's exact SQL shape).
	{
		keyRows, kerr := db.db.QueryContext(ctx, `SELECT DISTINCT message_key FROM test_results WHERE testrun_id = ? AND message_key <> '' LIMIT 200`, run)
		if kerr != nil {
			return kerr
		}
		defer keyRows.Close()
		var keys []string
		for keyRows.Next() {
			var k string
			if err := keyRows.Scan(&k); err != nil {
				return err
			}
			keys = append(keys, k)
		}
		// A failed step mid-walk is not a shorter key chunk: the probe
		// below measures the chunk it was handed, so the walk fails.
		if err := keyRows.Err(); err != nil {
			return err
		}
		if len(keys) > 0 {
			ph := strings.TrimSuffix(strings.Repeat("?,", len(keys)), ",")
			args := make([]any, 0, len(keys)+1)
			args = append(args, "synthetic")
			for _, k := range keys {
				args = append(args, k)
			}
			if err := one("query/failures.go:169", "census since-probe (200-key chunk)",
				`SELECT message_key, created_at, testrun_id FROM (
					SELECT r.message_key, r.created_at, r.testrun_id,
					       ROW_NUMBER() OVER (PARTITION BY r.message_key ORDER BY r.created_at ASC, r.id ASC) AS rn
					FROM test_results r
					WHERE r.project_id IN (?) AND r.message_key IN (`+ph+`) AND r.message_key <> ''
					  AND NOT EXISTS (SELECT 1 FROM testruns lh WHERE lh.id = r.testrun_id AND lh.hidden = 1)
				) ranked WHERE rn = 1`, args...); err != nil {
				return err
			}
		}
	}
	// The tree's results walk — internal/query/tree.go:759 (the WHERE
	// seam: run + latest + not hidden, ordered for grouping).
	if err := one("query/tree.go:759", "tree results walk",
		`SELECT r.id, r.status, r.name, r.full_name, r.duration_ms
		 FROM test_results r JOIN testruns l ON l.id = r.testrun_id
		 WHERE r.testrun_id = ? AND r.is_latest = 1 AND r.hidden = 0 AND l.hidden = 0
		 ORDER BY r.seq`, run); err != nil {
		return err
	}
	// The flat results page — internal/query/service.go ResultItem scan
	// (page 100, newest seq first).
	if err := one("query/service.go:1589", "results flat page (100)",
		`SELECT r.id, r.status, r.name, r.full_name, r.duration_ms, r.seq
		 FROM test_results r JOIN testruns l ON l.id = r.testrun_id
		 WHERE r.testrun_id = ? AND r.hidden = 0
		 ORDER BY r.seq DESC LIMIT 100`, run); err != nil {
		return err
	}
	// Runs list count — internal/query/service.go:355 (every page pays
	// the exact COUNT(*)).
	if err := one("query/service.go:355", "runs list COUNT(*)",
		`SELECT COUNT(*) FROM testruns WHERE project_id = 'synthetic' AND hidden = 0`); err != nil {
		return err
	}
	// Defects page + count — internal/triage/defects.go:191 (the tab's
	// two queries).
	if err := one("triage/defects.go:204", "defects page (open, 50)",
		`SELECT id, title, state, category FROM defects
		 WHERE project_id = 'synthetic' AND state IN ('new','known')
		 ORDER BY updated_at DESC LIMIT 50`); err != nil {
		return err
	}
	if err := one("triage/defects.go:191", "defects COUNT(*)",
		`SELECT COUNT(*) FROM defects WHERE project_id = 'synthetic' AND state IN ('new','known')`); err != nil {
		return err
	}
	// Defect occurrences keyset page — internal/triage/defect_views.go
	// (occSelectSQL walk, newest-first).
	if a.defectID != "" {
		if err := one("triage/defect_views.go:206", "defect occurrences page (50)",
			`SELECT o.result_id, o.case_id, o.testrun_id, o.created_at, r.status, r.message
			 FROM defect_occurrences o
			 LEFT JOIN test_results r ON r.id = o.result_id
			 WHERE o.defect_id = ?
			 ORDER BY o.created_at DESC, o.result_id DESC LIMIT 50`, a.defectID); err != nil {
			return err
		}
	}
	// Case history — internal/reports/store.go:425 (one IN-list over the
	// case's runs, the History tab's source).
	if a.defectCaseID != "" {
		if err := one("reports/store.go:425", "case history (IN-list)",
			`SELECT testrun_id, status, start_ms, duration_ms FROM test_results
			 WHERE case_id = ? AND is_latest = 1 ORDER BY start_ms DESC LIMIT 100`, a.defectCaseID); err != nil {
			return err
		}
	}
	// Storage dedup reality: attachments vs distinct blobs (the twin
	// fraction's effect) — informational summary rows, not probes.
	var atts, distinct, dedupAtts int64
	if err := db.queryRowContext(ctx, `SELECT COUNT(*), COUNT(DISTINCT hash) FROM attachments WHERE testrun_id = ?`, run).Scan(&atts, &distinct); err != nil {
		return err
	}
	if err := db.queryRowContext(ctx, `SELECT COUNT(*) FROM upload_files WHERE testrun_id = ? AND status = 'noop'`, run).Scan(&dedupAtts); err != nil {
		return err
	}
	a.summary = append(a.summary, summaryRow{Group: "INGEST", Name: "storage dedup (single-4000, in-run)",
		Value: fmt.Sprintf("%d attachment rows → %d distinct blobs (in-run noop registry rows: %d)", atts, distinct, dedupAtts), Pass: true})
	if a.dedupe != nil {
		var dupeRows, dupeDistinct, dupeShared int64
		if err := db.queryRowContext(ctx, `SELECT COUNT(*), COUNT(DISTINCT hash) FROM attachments WHERE testrun_id = ?`, a.dedupe.ID).Scan(&dupeRows, &dupeDistinct); err != nil {
			return err
		}
		// Content hits: distinct hashes this run references that the org
		// already had (refcount > 1 — the blob-plane dedup the re-upload
		// exercises; the registry's noop shadow rows are a WITHIN-batch
		// signal, not this one).
		if err := db.queryRowContext(ctx, `SELECT COUNT(DISTINCT a.hash) FROM attachments a JOIN blobs b ON b.hash = a.hash
			WHERE a.testrun_id = ? AND b.refcount > 1`, a.dedupe.ID).Scan(&dupeShared); err != nil {
			return err
		}
		a.summary = append(a.summary, summaryRow{Group: "INGEST", Name: "storage dedup (byte-identical re-upload)",
			Value: fmt.Sprintf("%d attachment rows over %d hashes; %d content hits (blob-plane reuse)", dupeRows, dupeDistinct, dupeShared),
			Pass:  dupeShared > 0})
	}
	// The org-level storage saving: logical attachment bytes vs stored
	// blob bytes (the dedup fraction the owner asked to see).
	{
		var blobCount int64
		var blobBytes, logical int64
		if err := db.queryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(size),0) FROM blobs WHERE refcount > 0`).Scan(&blobCount, &blobBytes); err != nil {
			return err
		}
		if err := db.queryRowContext(ctx, `SELECT COALESCE(SUM(a.size),0) FROM attachments a WHERE a.deleted_at IS NULL`).Scan(&logical); err != nil {
			return err
		}
		saved := 0.0
		if logical > 0 {
			saved = 100 * (1 - float64(blobBytes)/float64(logical))
		}
		a.summary = append(a.summary, summaryRow{Group: "INGEST", Name: "storage dedup (org-level)",
			Value: fmt.Sprintf("%.1f MiB logical → %.1f MiB stored (%d blobs, %.1f%% saved)", mib(logical), mib(blobBytes), blobCount, saved),
			Pass:  true})
	}
	// The recurring-defect world: defects, occurrences, cross-run spread,
	// retry chains — the numbers the defect surfaces were measured at.
	var defects, occs, maxRuns, chains int64
	_ = db.queryRowContext(ctx, `SELECT COUNT(*) FROM defects WHERE state IN ('new','known')`).Scan(&defects)
	_ = db.queryRowContext(ctx, `SELECT COUNT(*) FROM defect_occurrences`).Scan(&occs)
	_ = db.queryRowContext(ctx, `SELECT COALESCE(MAX(c), 0) FROM (SELECT COUNT(DISTINCT testrun_id) c FROM defect_occurrences GROUP BY defect_id)`).Scan(&maxRuns)
	if a.seriesLast != nil {
		_ = db.queryRowContext(ctx, `SELECT COUNT(*) FROM test_results WHERE retry_of <> ''`).Scan(&chains)
	}
	a.summary = append(a.summary, summaryRow{Group: "DEFECTS", Name: "the series world",
		Value: fmt.Sprintf("%d defects, %d occurrences, max cross-run spread %d runs, %d retry attempts", defects, occs, maxRuns, chains),
		Pass:  defects > 0 && maxRuns >= 2})
	return nil
}

// planVerdict flags the plan shape: any full SCAN of a wide table in
// ANY arm is a finding; SEARCH over an index (covering or not) holds.
func planVerdict(plan string) string {
	for _, seg := range strings.Split(plan, "|") {
		seg = strings.TrimSpace(seg)
		if strings.Contains(seg, "SCAN") && !strings.Contains(seg, "USING INDEX") && !strings.Contains(seg, "USING COVERING INDEX") {
			return "SCAN (table) — review"
		}
	}
	return "indexed"
}

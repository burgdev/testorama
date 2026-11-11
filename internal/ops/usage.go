// Usage analytics (openspec add-storage-analytics-retention): the
// read-side surface over the EXISTING usage machinery. This file adds NO
// second computation: blob usage stays the blobs-ledger queries in
// quota.go (GlobalUsage/ProjectUsageAll); what lives here is
//
//   - DB-bytes probes (A7): SQLite page_count*page_size for the whole DB,
//     Postgres SUM(pg_total_relation_size) per table; per-project DB
//     bytes are the row-proportional allocation ESTIMATE and every
//     consumer labels them as estimates.
//   - the usage_snapshots writer + reader (the ledger's daily time
//     series, written by the quota job — migration 00030).
//   - pinned-usage queries (A5: pinned bytes count toward quota; the
//     analytics surface shows how much of the bill is pin-protected).
//   - the next-sweep estimate (the gc window anchor).
//
// Zero storage-backend calls anywhere in this file.
package ops

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/model"
)

// DB-bytes method labels (A7): surfaces MUST show which probe produced a
// figure — whole-DB numbers are measured; per-project numbers are
// estimates and are labeled as such, never presented as truth.
const (
	DBBytesSQLite   = "page_count*page_size"      // whole DB, exact
	DBBytesPostgres = "pg_total_relation_size"    // SUM over tables, exact
	DBBytesEstimate = "row-proportional-estimate" // per-project allocation, ESTIMATE
)

// DBBytes returns the whole-database size in bytes plus the probe method
// label. SQLite: page_count * page_size (the main DB file, WAL aside).
// Postgres: the sum of pg_total_relation_size over all relations (tables
// + indexes + toast — the disk the DB actually occupies).
func DBBytes(ctx context.Context, d *db.DB) (int64, string, error) {
	switch d.Dialect {
	case db.DialectPostgres:
		var n int64
		// pg_total_relation_size needs a relation OID; the class join
		// walks ordinary + partitioned tables (relkind r/p).
		err := d.Read.QueryRowContext(ctx, `
			SELECT COALESCE(SUM(pg_total_relation_size(c.oid)), 0)
			FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
			WHERE c.relkind IN ('r', 'p') AND n.nspname NOT IN ('pg_catalog', 'information_schema')`).
			Scan(&n)
		if err != nil {
			return 0, "", fmt.Errorf("usage: postgres db bytes: %w", err)
		}
		return n, DBBytesPostgres, nil
	default: // sqlite
		var pages, pageSize int64
		if err := d.Read.QueryRowContext(ctx, `PRAGMA page_count`).Scan(&pages); err != nil {
			return 0, "", fmt.Errorf("usage: sqlite page_count: %w", err)
		}
		if err := d.Read.QueryRowContext(ctx, `PRAGMA page_size`).Scan(&pageSize); err != nil {
			return 0, "", fmt.Errorf("usage: sqlite page_size: %w", err)
		}
		return pages * pageSize, DBBytesSQLite, nil
	}
}

// dbAllocTables is the table set the row-proportional per-project
// estimate allocates over (the data tables projects own rows in).
var dbAllocTables = []string{"testruns", "test_results", "attachments", "test_cases", "upload_files"}

// ProjectDBBytes allocates whole-DB bytes across projects proportionally
// to each project's share of the counted rows (testruns, results,
// attachments, cases, upload files) — an ESTIMATE by construction (pages
// are shared: indexes, free space and skew are not attributable), always
// labeled db_bytes_estimate=true by consumers. Projects with no counted
// rows get 0.
func ProjectDBBytes(ctx context.Context, d *db.DB) (map[string]int64, error) {
	totalBytes, _, err := DBBytes(ctx, d)
	if err != nil {
		return nil, err
	}
	rowShare := map[string]int64{}
	var totalRows int64
	for _, table := range dbAllocTables {
		q := fmt.Sprintf(`SELECT project_id, COUNT(*) FROM %s GROUP BY project_id`, table)
		rows, qerr := d.Read.QueryContext(ctx, q)
		if qerr != nil {
			return nil, fmt.Errorf("usage: %s row count: %w", table, qerr)
		}
		for rows.Next() {
			var p string
			var n int64
			if serr := rows.Scan(&p, &n); serr != nil {
				rows.Close()
				return nil, serr
			}
			rowShare[p] += n
			totalRows += n
		}
		if rerr := rows.Err(); rerr != nil {
			rows.Close()
			return nil, rerr
		}
		rows.Close()
	}
	out := make(map[string]int64, len(rowShare))
	if totalRows <= 0 {
		return out, nil
	}
	for p, n := range rowShare {
		out[p] = totalBytes * n / totalRows
	}
	return out, nil
}

// --- pinned usage (A5) ----------------------------------------------------------

// PinnedUsageAll returns, per project, the ledger bytes held by hashes
// with at least one LIVE ref on a pinned testrun (and the global union in
// the "" key). Pinned bytes count toward quota and toward every usage
// figure above; this query exists so the analytics surface can label how
// much of the bill is pin-protected. Dedupe-aware: a hash counts once per
// scope however many pinned runs reference it.
//
// Ref-heavy shapes (owner evidence: ~300k live refs) made the two
// distinct scans the storage view's second-slowest read even with ZERO
// pinned runs — the attachments scan cannot be skipped by the planner
// (pinned-ness lives on testruns). The pinned-set EXISTS gate runs first
// (ix_testruns_pinned, one probe): no pinned runs anywhere answers both
// queries as all-zeros without touching attachments at all — the 99%
// shape — and a pinned instance pays the honest scan it always did.
func PinnedUsageAll(ctx context.Context, d *db.DB) (map[string]int64, error) {
	var anyPinned bool
	if err := d.Read.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM testruns WHERE pinned = 1)`).
		Scan(&anyPinned); err != nil {
		return nil, fmt.Errorf("usage: pinned gate: %w", err)
	}
	if !anyPinned {
		return map[string]int64{"": 0}, nil
	}
	// Per-project: distinct hashes under the project's pinned-run refs.
	per := map[string]int64{}
	rows, err := d.Read.QueryContext(ctx, `
		SELECT a.project_id, COALESCE(SUM(b.size), 0)
		FROM (SELECT DISTINCT project_id, hash FROM attachments
		      WHERE deleted_at IS NULL AND testrun_id IN (SELECT id FROM testruns WHERE pinned = 1)) a
		JOIN blobs b ON b.hash = a.hash
		GROUP BY a.project_id`)
	if err != nil {
		return nil, fmt.Errorf("usage: pinned per-project: %w", err)
	}
	for rows.Next() {
		var p string
		var n int64
		if serr := rows.Scan(&p, &n); serr != nil {
			rows.Close()
			return nil, serr
		}
		per[p] = n
	}
	if rerr := rows.Err(); rerr != nil {
		rows.Close()
		return nil, rerr
	}
	rows.Close()
	// Global: union over every project's pinned hashes (dedupe across
	// projects — the same law as GlobalUsage).
	var global int64
	if err := d.Read.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(b.size), 0)
		FROM (SELECT DISTINCT hash FROM attachments
		      WHERE deleted_at IS NULL AND testrun_id IN (SELECT id FROM testruns WHERE pinned = 1)) p
		JOIN blobs b ON b.hash = p.hash`).Scan(&global); err != nil {
		return nil, fmt.Errorf("usage: pinned global: %w", err)
	}
	per[""] = global
	return per, nil
}

// --- usage_snapshots (migration 00030) ------------------------------------------

// bucketDay renders now as the UTC YYYY-MM-DD bucket key.
func bucketDay(now time.Time) string {
	return now.UTC().Format("2006-01-02")
}

// WriteUsageSnapshots upserts today's per-project rows and the org-total
// row (project_id sentinel ”) from the LEDGER usage the caller already
// computed — per comes from ProjectUsageAll, global from GlobalUsage; no
// usage math happens here (A2: snapshots snapshot the ledger). Context
// counts (result rows, live attachments, pinned bytes) and the DB-bytes
// probes complete the row; a probe failure fails the write (the caller
// treats snapshots best-effort).
func WriteUsageSnapshots(ctx context.Context, d *db.DB, now time.Time, per map[string]int64, global int64) error {
	day := bucketDay(now)
	projects, err := listProjects(ctx, d)
	if err != nil {
		return err
	}
	resultRows := map[string]int64{}
	if rows, qerr := d.Read.QueryContext(ctx,
		`SELECT project_id, COUNT(*) FROM test_results GROUP BY project_id`); qerr == nil {
		for rows.Next() {
			var p string
			var n int64
			if serr := rows.Scan(&p, &n); serr == nil {
				resultRows[p] = n
			}
		}
		rows.Close()
	}
	attCount := map[string]int64{}
	if rows, qerr := d.Read.QueryContext(ctx,
		`SELECT project_id, COUNT(*) FROM attachments WHERE deleted_at IS NULL GROUP BY project_id`); qerr == nil {
		for rows.Next() {
			var p string
			var n int64
			if serr := rows.Scan(&p, &n); serr == nil {
				attCount[p] = n
			}
		}
		rows.Close()
	}
	var totalResults, totalAtts int64
	for _, n := range resultRows {
		totalResults += n
	}
	for _, n := range attCount {
		totalAtts += n
	}
	dbBytes, _, dberr := DBBytes(ctx, d)
	if dberr != nil {
		return dberr
	}
	perDB, dberr := ProjectDBBytes(ctx, d)
	if dberr != nil {
		return dberr
	}
	pinned, dberr := PinnedUsageAll(ctx, d)
	if dberr != nil {
		return dberr
	}
	upsert := func(projectID string, blob, projDB, results, atts, pinnedBytes int64) error {
		// org_id went REAL with the tenancy migration (task 1.8: the
		// NULL-pending column from 00030 is now NOT NULL; slice 1 stamps
		// the default org, slice 2 threads the caller's).
		_, err := d.Write.ExecContext(ctx, d.Rebind(`
			INSERT INTO usage_snapshots (bucket_day, project_id, org_id, blob_bytes, db_bytes,
				result_rows, attachment_count, pinned_blob_bytes, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT (bucket_day, project_id) DO UPDATE SET
				blob_bytes = excluded.blob_bytes,
				db_bytes = excluded.db_bytes,
				result_rows = excluded.result_rows,
				attachment_count = excluded.attachment_count,
				pinned_blob_bytes = excluded.pinned_blob_bytes,
				created_at = excluded.created_at`),
			day, projectID, model.DefaultOrgID, blob, projDB, results, atts, pinnedBytes, now.UnixMilli())
		if err != nil {
			return fmt.Errorf("usage: snapshot upsert %s/%s: %w", day, projectID, err)
		}
		return nil
	}
	for _, p := range projects {
		if err := upsert(p, per[p], perDB[p], resultRows[p], attCount[p], pinned[p]); err != nil {
			return err
		}
	}
	if err := upsert("", global, dbBytes, totalResults, totalAtts, pinned[""]); err != nil {
		return err
	}
	return nil
}

// UsageTrendPoint is one day of the usage time series.
type UsageTrendPoint struct {
	Day             string `json:"day"`
	BlobBytes       int64  `json:"blob_bytes"`
	DBBytes         int64  `json:"db_bytes"`
	ResultRows      int64  `json:"result_rows"`
	AttachmentCount int64  `json:"attachment_count"`
	PinnedBlobBytes int64  `json:"pinned_blob_bytes"`
}

// UsageHistory reads the last N days of snapshots for one scope
// (projectID "" = the org-total row), oldest first. Days without a
// written bucket simply do not appear (the series is sparse, not
// zero-filled — consumers render the points that exist).
func UsageHistory(ctx context.Context, d *db.DB, projectID string, days int) ([]UsageTrendPoint, error) {
	if days <= 0 || days > 366 {
		days = 14
	}
	cutoff := time.Now().UTC().AddDate(0, 0, -(days - 1)).Format("2006-01-02")
	rows, err := d.Read.QueryContext(ctx, d.Rebind(`
		SELECT bucket_day, blob_bytes, db_bytes, result_rows, attachment_count, pinned_blob_bytes
		FROM usage_snapshots
		WHERE project_id = ? AND bucket_day >= ?
		ORDER BY bucket_day`), projectID, cutoff)
	if err != nil {
		return nil, fmt.Errorf("usage: history scan: %w", err)
	}
	defer rows.Close()
	// Non-nil ALWAYS: an empty window marshals as [], never null — the
	// OpenAPI contract (trend: array) and every consumer (the storage
	// view's sparkline pass, the TUI) map the slice; a nil here rendered
	// as JSON null and crashed the view mid-first-upload (no snapshots
	// exist until the quota job's first daily write).
	out := make([]UsageTrendPoint, 0, 8)
	for rows.Next() {
		var p UsageTrendPoint
		if err := rows.Scan(&p.Day, &p.BlobBytes, &p.DBBytes, &p.ResultRows, &p.AttachmentCount, &p.PinnedBlobBytes); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// --- next-sweep estimate ----------------------------------------------------------

// NextSweep estimates when the retention sweep next runs: the gc job's
// wall-clock anchor (TESTORAMA_GC_AT, default 02:00 local) at the default
// daily interval — the registry's actual schedule may differ (interval
// env knobs, CLI-only deployments), so this is an ESTIMATE consumers
// label as such. anchor empty (anchoring off) falls back to now+interval.
func NextSweep(now time.Time, anchor string, interval time.Duration) time.Time {
	if interval <= 0 {
		interval = DefaultGCInterval
	}
	if anchor == "" {
		return now.Add(interval)
	}
	h, m, err := parseClock(anchor)
	if err != nil {
		return now.Add(interval)
	}
	return nextWindow(now, h, m, interval)
}

// LastSweep reads the job registry's last recorded gc run (outcome + wall
// time) for the "last sweep" line next to the estimate; ok=false before
// the first run on this database.
func LastSweep(ctx context.Context, d *db.DB) (ranAt int64, outcome string, ok bool, err error) {
	var fin int64
	var out string
	err = d.Read.QueryRowContext(ctx, d.Rebind(
		`SELECT last_run_at, last_outcome FROM jobs WHERE name = ?`), JobGC).Scan(&fin, &out)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, "", false, nil // never ran on this database: not an error
	}
	if err != nil {
		return 0, "", false, fmt.Errorf("usage: last sweep scan: %w", err)
	}
	return fin, out, true, nil
}

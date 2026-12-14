package ingest

// Owner-shape evidence seeder (openspec fix-db-bloat-and-storage-view).
// Env-gated: TESTORAMA_OWNER_SHAPE=<dir> seeds a SQLite DB + fs blob
// plane at the OWNER-REPORTED shape through the REAL ingest path and
// prints the evidence (per-table row counts, DB bytes, blob-plane
// bytes, storage-view query timings). Not a pass/fail test — the
// assertions live in the perf/size regression tests; this is the
// measurement instrument the report quotes.
//
//	just testf TestSeedOwnerShape ./internal/ingest   (with the env set)
//
// Shape (owner report): 6 runs x 700 tests, 16,002 result rows,
// ~301k live attachment refs (~18.8 per result), blobs 474.3 MiB at
// ~1.6KB average (mostly small text logs — the rate a step-logging
// reporter like allure-pytest emits: one log per step, stdout/stderr
// per result, trace on failures).

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/storage"
)

const (
	shapeRuns       = 6    // runs
	shapeCases      = 700  // unique tests per run
	shapeResults    = 2667 // results per run (retries included) -> 16,002
	shapeRefsPerRes = 19   // attachment refs per result -> ~304k
)

// shapeResultJSON renders one allure2 result file body.
func shapeResultJSON(run, idx, attempt int, attNames []string, failed bool) []byte {
	name := fmt.Sprintf("test case %03d", idx%shapeCases)
	status := "passed"
	details := ""
	if failed {
		status = "failed"
		details = fmt.Sprintf(`,"statusDetails":{"message":"assertion failed at %s","trace":"`+
			strings.Repeat("AssertionError trace line\\n", 24)+`"}`, name)
	}
	// 3 steps, each attaching logs; result-level stdout/stderr/log fill
	// the 19 refs (4 result-level + 3x5 step-level).
	steps := make([]string, 0, 3)
	for s := 0; s < 3; s++ {
		atts := make([]string, 0, 5)
		for a := 0; a < 5; a++ {
			atts = append(atts, fmt.Sprintf(`{"name":"step %d log %d","source":%q,"type":"text/plain"}`,
				s, a, attNames[4+s*5+a]))
		}
		steps = append(steps, fmt.Sprintf(`{"name":"step %d","status":"passed","attachments":[%s]}`,
			s, strings.Join(atts, ",")))
	}
	resultAtts := []string{
		fmt.Sprintf(`{"name":"stdout","source":%q,"type":"text/plain"}`, attNames[0]),
		fmt.Sprintf(`{"name":"stderr","source":%q,"type":"text/plain"}`, attNames[1]),
		fmt.Sprintf(`{"name":"log","source":%q,"type":"text/plain"}`, attNames[2]),
		fmt.Sprintf(`{"name":"video","source":%q,"type":"text/plain"}`, attNames[3]),
	}
	return []byte(fmt.Sprintf(`{
 "uuid":"%08d-0000-4000-8000-%012d","historyId":"hist-%03d","testCaseId":"tc-%03d",
 "name":%q,"fullName":"Suite.%s","status":%q,"stage":"finished"%s,
 "start":1767139200000,"stop":1767139210000,
 "labels":[{"name":"suite","value":"Owner shape"},{"name":"severity","value":"critical"}],
 "parameters":[],"steps":[%s],"attachments":[%s]
}`, idx, idx, idx%shapeCases, idx%shapeCases, name, name, status, details,
		strings.Join(steps, ","), strings.Join(resultAtts, ",")))
}

// shapeLog renders one attachment body: small text with per-result
// variation (timestamps, ids) so hashes stay distinct like real logs.
func shapeLog(run, idx int, kind string, n int) []byte {
	var b strings.Builder
	for line := 0; line < 14+n%8; line++ {
		fmt.Fprintf(&b, "2026-02-0%dT12:%02d:%02dZ [%s] run=%d result=%d worker=%d step %d line %d did thing %d ok\n",
			1+run%9, n%60, line%60, kind, run, idx, idx%8, n, line, (idx*31+line*7+n)%997)
	}
	return []byte(b.String())
}

func TestSeedOwnerShape(t *testing.T) {
	dir := os.Getenv("TESTORAMA_OWNER_SHAPE")
	if dir == "" {
		t.Skip("evidence seeder: set TESTORAMA_OWNER_SHAPE=<dir> to run")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil { //nolint:gosec // G301: the evidence seeder's output directory, the operator's own TESTORAMA_OWNER_SHAPE, whose evidence files the operator reads: 0755 is the user's default for a tree handed to other tools; G703: the taint source is that environment variable, the operator's own configuration, never a network input (fix-lint-gosec, R-LG-3, R-LG-4)
		t.Fatal(err)
	}
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+filepath.Join(dir, "owner.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if err := d.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	st, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatal(err)
	}
	svc := NewService(d, st, Options{AutoCreateProjects: true})

	start := time.Now()
	totalRefs := 0
	for run := 0; run < shapeRuns; run++ {
		runRef := fmt.Sprintf("owner-shape-run-%d", run) // ExternalRef: live CI pattern
		for base := 0; base < shapeResults; base += 100 {
			files := make([]FileInput, 0, 100*20)
			for i := 0; i < 100 && base+i < shapeResults; i++ {
				idx := run*shapeResults + base + i
				failed := idx%20 == 0 // 5% failures
				atts := make([]string, shapeRefsPerRes)
				for a := range atts {
					atts[a] = fmt.Sprintf("%08d-%02d-attachment.txt", idx, a)
				}
				files = append(files, FileInput{
					Name:    fmt.Sprintf("%08d-result.json", idx),
					Content: shapeResultJSON(run, idx, 0, atts, failed),
				})
				for a, name := range atts {
					files = append(files, FileInput{Name: name, Content: shapeLog(run, idx, "log", a)})
				}
				totalRefs += shapeRefsPerRes
			}
			// Mimic the owner's server: the live manager's sweep prunes the
			// event_outbox to the 4096-row resume window every 30s (spec 05) —
			// without this the seeder overstates the DB by the unpruned
			// attachment.stored stream (~100MB at this shape).
			if base%500 == 0 {
				fmt.Printf("  run %d: %d/%d results...\n", run, base, shapeResults)
			}
			_, _ = d.Write.ExecContext(ctx, d.Rebind(`DELETE FROM event_outbox WHERE id NOT IN
				(SELECT id FROM event_outbox ORDER BY id DESC LIMIT 4096)`))
			res, aerr := svc.IngestBatch(ctx, "", BatchRequest{
				Project: "avantgarde", ExternalRef: runRef, Live: true, Files: files,
			})
			if aerr != nil {
				t.Fatalf("run %d batch %d: %v", run, base, aerr)
			}
			if res == nil {
				t.Fatalf("run %d batch %d: nil result", run, base)
			}
		}
	}
	seedDur := time.Since(start)

	// Evidence: counts + bytes + view-query timings.
	var results, atts, cases int64
	_ = d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM test_results`).Scan(&results)
	_ = d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM attachments WHERE deleted_at IS NULL`).Scan(&atts)
	_ = d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM test_cases`).Scan(&cases)
	// add-storage-v3: the registry-skip evidence — upload_files shrinks to
	// the rows that NEED tracking (result JSONs + context + globals), and
	// any legacy blob-keyed rows (pre-v3 DBs) stay countable for the
	// upgrade picture.
	var upRows, upBlob int64
	_ = d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM upload_files`).Scan(&upRows)
	_ = d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM upload_files WHERE storage_key LIKE '%/blobs/%'`).Scan(&upBlob)
	var dbBytes int64
	_ = d.Read.QueryRowContext(ctx, `PRAGMA page_count`).Scan(&dbBytes)
	var pageSize int64
	_ = d.Read.QueryRowContext(ctx, `PRAGMA page_size`).Scan(&pageSize)
	dbBytes *= pageSize

	fmt.Printf("\n=== OWNER SHAPE SEEDED (took %s) ===\n", seedDur.Truncate(time.Millisecond))
	fmt.Printf("dir=%s\nruns=%d results=%d cases=%d live attachment refs=%d\n",
		dir, shapeRuns, results, cases, atts)
	fmt.Printf("upload_files rows: %d (blob-keyed: %d) — registry-skip law: re-parse/context rows only\n", upRows, upBlob)
	fmt.Printf("DB bytes: %d (%.1f MiB)\n", dbBytes, float64(dbBytes)/(1<<20))
	objBytes := dirSize(filepath.Join(dir, "objects"))
	fmt.Printf("blob plane bytes (raw+blobs): %d (%.1f MiB)\n", objBytes, float64(objBytes)/(1<<20))

	// Storage-view query timings (the read path the view opens with).
	timeQuery(ctx, t, d, "GlobalUsage", `SELECT COALESCE(SUM(size),0) FROM blobs WHERE refcount > 0`)
	timeQuery(ctx, t, d, "ProjectUsageAll", `SELECT live.project_id, COALESCE(SUM(b.size),0)
		FROM (SELECT DISTINCT project_id, org_id, hash FROM attachments WHERE deleted_at IS NULL) live
		JOIN blobs b ON b.hash = live.hash AND b.org_id = live.org_id GROUP BY live.project_id`)
	timeQuery(ctx, t, d, "PinnedUsageAll-per", `SELECT a.project_id, COALESCE(SUM(b.size),0)
		FROM (SELECT DISTINCT project_id, hash FROM attachments WHERE deleted_at IS NULL
		AND testrun_id IN (SELECT id FROM testruns WHERE pinned = 1)) a JOIN blobs b ON b.hash = a.hash
		GROUP BY a.project_id`)
	timeQuery(ctx, t, d, "rowcount-results", `SELECT project_id, COUNT(*) FROM test_results GROUP BY project_id`)
	timeQuery(ctx, t, d, "rowcount-attachments", `SELECT project_id, COUNT(*) FROM attachments WHERE deleted_at IS NULL GROUP BY project_id`)
	for _, tbl := range []string{"testruns", "test_results", "attachments", "test_cases", "upload_files"} {
		timeQuery(ctx, t, d, "alloc-"+tbl, fmt.Sprintf(`SELECT project_id, COUNT(*) FROM %s GROUP BY project_id`, tbl))
	}
}

func timeQuery(ctx context.Context, t *testing.T, d *db.DB, name, q string) {
	t.Helper()
	start := time.Now()
	rows, err := d.Read.QueryContext(ctx, d.Rebind(q))
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		n++
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	fmt.Printf("query %-24s %12s (%d rows)\n", name, time.Since(start).Truncate(time.Microsecond), n)
}

func dirSize(path string) int64 {
	var total int64
	_ = filepath.WalkDir(path, func(_ string, e os.DirEntry, err error) error { //nolint:gosec // G703: path is the seeder's own output directory (TESTORAMA_OWNER_SHAPE), sized at the end of the run: the operator's configuration, never a network input (fix-lint-gosec, R-LG-4)
		if err == nil && !e.IsDir() {
			if fi, serr := e.Info(); serr == nil {
				total += fi.Size()
			}
		}
		return nil
	})
	return total
}

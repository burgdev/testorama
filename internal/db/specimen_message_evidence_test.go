// Specimen message-search evidence instrument (add-message-search).
// Env-gated like the storage-v2 twin: TESTORAMA_SPECIMEN_COPY=<db copy
// path> migrates a COPY of the owner-specimen DB through the
// message-search wave (00044 + the dictionary backfill) and prints the
// verification bar's numbers — dictionary rows/bytes vs the raw
// per-result text they dedupe, the FTS index bytes, and the timed FTS
// search over the biggest run's results (with a LIKE ground-truth count
// beside it). Never pointed at the live demo DB: the caller snapshots
// it read-only first (sqlite3 .backup / VACUUM INTO).
//
//	just testf TestSpecimenMessageSearchEvidence ./internal/db   (env set)
package db

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

func TestSpecimenMessageSearchEvidence(t *testing.T) {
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

	rawText := specimenOneInt(ctx, t, d, `SELECT COALESCE(sum(length(message)+length(trace)),0) FROM test_results`)
	fmt.Printf("BEFORE: raw message+trace bytes across results = %.2f MiB\n", float64(rawText)/1048576)

	fmt.Println("=== MIGRATE (00044 + the dictionary backfill) ===")
	start := time.Now()
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	fmt.Printf("migrate took %s\n", time.Since(start).Round(time.Millisecond))

	probe := func(q string, args ...any) (int64, string) {
		var n int64
		var s string
		if err := d.Read.QueryRowContext(ctx, d.Rebind(q), args...).Scan(&n, &s); err != nil { //nolint:gosec // G701: the statement is a constant of this test file (every probe passes its own literal SQL, the helpers only rebind it); every value is bound; no user input reaches the text (fix-lint-gosec, R-LG-7)
			t.Fatalf("probe: %v (%s)", err, q)
		}
		return n, s
	}
	probeStr := func(q string, args ...any) string {
		var s string
		if err := d.Read.QueryRowContext(ctx, d.Rebind(q), args...).Scan(&s); err != nil { //nolint:gosec // G701: the statement is a constant of this test file (every probe passes its own literal SQL, the helpers only rebind it); every value is bound; no user input reaches the text (fix-lint-gosec, R-LG-7)
			t.Fatalf("probe: %v (%s)", err, q)
		}
		return s
	}
	msgRows, _ := probe(`SELECT COUNT(*), '' FROM messages`)
	trRows, _ := probe(`SELECT COUNT(*), '' FROM traces`)
	rawStill := specimenOneInt(ctx, t, d, `SELECT COALESCE(sum(length(message)+length(trace)),0) FROM test_results`)
	dictBytes := specimenOneInt(ctx, t, d, `SELECT COALESCE(sum(length(text)),0) FROM messages`)
	trBytes := specimenOneInt(ctx, t, d, `SELECT COALESCE(sum(length(text)),0) FROM traces`)
	ftsKiB := func(table string) float64 {
		return float64(specimenOneInt(ctx, t, d,
			`SELECT COALESCE(sum(pgsize),0) FROM dbstat WHERE name = ?`, table)) / 1024
	}
	var marker string
	_ = d.Read.QueryRowContext(ctx,
		`SELECT value FROM storage_meta WHERE key = 'message_search_backfill'`).Scan(&marker)
	fmt.Printf("AFTER: marker=%s messages=%d rows/%.1f KiB traces=%d rows/%.1f KiB fts(msg)=%.1f KiB fts(tr)=%.1f KiB raw(dual-write)=%.2f MiB\n",
		marker, msgRows, float64(dictBytes)/1024, trRows, float64(trBytes)/1024,
		ftsKiB("messages_fts_data"), ftsKiB("traces_fts_data"), float64(rawStill)/1048576)
	if marker != "done" {
		t.Fatalf("backfill marker = %q; want done", marker)
	}

	// The search bar over the biggest failing run: FTS predicate (the
	// exact shape internal/query compiles) vs a LIKE ground truth, timed.
	runID := probeStr(`SELECT testrun_id FROM test_results
		WHERE status IN ('failed','broken') GROUP BY testrun_id ORDER BY COUNT(*) DESC LIMIT 1`)
	// a robust probe term: the most common FIRST WORD of the run's
	// failing messages (whole tokens keep FTS prefix ≡ LIKE)
	firstWord := func() string {
		rows, err := d.Read.QueryContext(ctx, d.Rebind( //nolint:gosec // G701: the statement is a constant of this test file (every probe passes its own literal SQL, the helpers only rebind it); every value is bound; no user input reaches the text (fix-lint-gosec, R-LG-7)
			`SELECT message, COUNT(*) AS n FROM test_results
			 WHERE testrun_id = ? AND message != '' GROUP BY message ORDER BY n DESC LIMIT 50`), runID)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		counts := map[string]int64{}
		for rows.Next() {
			var msg string
			var n int64
			if err := rows.Scan(&msg, &n); err != nil {
				t.Fatal(err)
			}
			if w := strings.Fields(msg); len(w) > 0 {
				counts[w[0]] += n
			}
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		top, hits := "", int64(0)
		for w, n := range counts {
			if n > hits {
				top, hits = w, n
			}
		}
		fmt.Printf("probe term %q hits %d failing results in the run\n", top, hits)
		return top
	}()
	if firstWord == "" {
		t.Skip("specimen run carries no failing messages to search")
	}
	ftsSQL := `SELECT COUNT(*) FROM test_results r WHERE r.testrun_id = ?
		AND r.message_id IN (SELECT m.hash FROM messages m
			JOIN messages_fts f ON f.rowid = m.rowid WHERE messages_fts MATCH ?)`
	match := `"` + firstWord + `"*`
	var ftsCount int64
	if err := d.Read.QueryRowContext(ctx, d.Rebind(ftsSQL), runID, match).Scan(&ftsCount); err != nil { //nolint:gosec // G701: the statement is a constant of this test file (every probe passes its own literal SQL, the helpers only rebind it); every value is bound; no user input reaches the text (fix-lint-gosec, R-LG-7)
		t.Fatalf("fts search: %v", err)
	}
	var likeCount int64
	if err := d.Read.QueryRowContext(ctx, d.Rebind( //nolint:gosec // G701: the statement is a constant of this test file (every probe passes its own literal SQL, the helpers only rebind it); every value is bound; no user input reaches the text (fix-lint-gosec, R-LG-7)
		`SELECT COUNT(*) FROM test_results WHERE testrun_id = ? AND message LIKE ?`),
		runID, "%"+firstWord+"%").Scan(&likeCount); err != nil {
		t.Fatal(err)
	}
	fmt.Printf("SEARCH run=%s term=%q: fts(prefix)=%d like(substring)=%d\n", runID, firstWord, ftsCount, likeCount)
	specimenTime(ctx, t, d, "message-fts-search", ftsSQL, runID, match)
	specimenQueryPlan(ctx, t, d, "message-fts-plan", ftsSQL, runID, match)
	specimenDBStat(ctx, t, d, "after message-search")
	fmt.Println("=== SPECIMEN MESSAGE-SEARCH EVIDENCE COMPLETE ===")
}

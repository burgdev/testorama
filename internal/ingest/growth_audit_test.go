package ingest

// growth_audit_test.go — add-ingest-batching task 4: the ingest growth
// audit. The owner's law: "we should not get slower with more data" —
// no ingest-path step may cost more per result as project history
// grows. This probe EXPLAINs and times every statement the ingest lane
// issues (per-file lookups, chunked IN-probes, run scans) against a
// REAL seeded audit database — the smallest run vs the biggest (the
// budget-10000 F8 shape) — and fails on any full-scan plan or per-row
// cost blowup.
//
// Gated: TESTORAMA_GROWTH_DB must point at a seeded audit scratch
// database (examples/synthetic/audit -keep; read-only open — the probe
// never writes). Absent → skip: CI never carries the multi-GiB world.
// Evidence runs:
//
//	TESTORAMA_GROWTH_DB=~/.../testorama.db go test ./internal/ingest -run TestIngestGrowthAudit -v
//
// The printed markdown table is the change's EXPLAIN evidence
// (proposal task 4: "EXPLAIN QUERY PLAN evidence in the report").

import (
	"context"
	"database/sql"
	"os"
	"strings"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

const growthChunk = 500 // the lane's IN-probe width (attResolveChunk)

func TestIngestGrowthAudit(t *testing.T) {
	dbPath := os.Getenv("TESTORAMA_GROWTH_DB")
	if dbPath == "" {
		t.Skip("TESTORAMA_GROWTH_DB not set — the growth audit runs against a seeded audit scratch database")
	}
	db, err := sql.Open("sqlite", "file:"+dbPath+"?mode=ro")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()
	gctx := context.Background()

	// The two runs under comparison: the audit's smallest and its
	// biggest. Project history rides along: every probe filters within a
	// run while the DB carries every run the world seeded — a plan that
	// walks project history shows up as per-row cost at the big run.
	rows, err := db.QueryContext(gctx, `
		SELECT t.id, COALESCE(t.external_ref, ''), COUNT(r.id)
		FROM testruns t LEFT JOIN test_results r ON r.testrun_id = t.id
		GROUP BY t.id ORDER BY COUNT(r.id)`)
	if err != nil {
		t.Fatalf("runs discover: %v", err)
	}
	defer rows.Close()
	type auditRun struct {
		id, label string
		n         int64
	}
	var runs []auditRun
	for rows.Next() {
		var r auditRun
		if err := rows.Scan(&r.id, &r.label, &r.n); err != nil {
			t.Fatal(err)
		}
		runs = append(runs, r)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(runs) == 0 {
		t.Fatal("no runs in the database")
	}
	// small = fewest results, big = most results; both carry their shape
	// label (external ref) for the evidence table.
	small, big := runs[0], runs[len(runs)-1]
	under := map[string]auditRun{"small": small, "big": big}
	t.Logf("world: small = %s (%d results), big = %s (%d results), %d runs seeded",
		small.label, small.n, big.label, big.n, len(runs))

	// Shared material per run: filenames, case ids, result ids, a
	// registry filename and a live attachment hash — the probe inputs.
	type material struct {
		fnames, caseIDs, resIDs []string
		regName, attHash        string
	}
	mat := map[string]material{}
	for label, r := range under {
		var m material
		grab := func(sqlStr string, n int, dst *[]string) {
			rs, err := db.QueryContext(gctx, sqlStr, r.id, n)
			if err != nil {
				t.Fatalf("material %q: %v", sqlStr, err)
			}
			defer rs.Close()
			for rs.Next() && len(*dst) < n {
				var v string
				if err := rs.Scan(&v); err != nil {
					t.Fatal(err)
				}
				*dst = append(*dst, v)
			}
			if err := rs.Err(); err != nil {
				t.Fatal(err)
			}
		}
		grab(`SELECT filename FROM test_results WHERE testrun_id = ?`, growthChunk, &m.fnames)
		grab(`SELECT DISTINCT case_id FROM test_results WHERE testrun_id = ?`, growthChunk, &m.caseIDs)
		grab(`SELECT id FROM test_results WHERE testrun_id = ?`, 100, &m.resIDs)
		mat[label] = m
	}
	// The single-value grabs (registry name, live attachment hash).
	for label, r := range under {
		var name, hash string
		_ = db.QueryRowContext(gctx, `SELECT filename FROM upload_files WHERE testrun_id = ? LIMIT 1`, r.id).Scan(&name)
		_ = db.QueryRowContext(gctx, `SELECT hash FROM attachments WHERE testrun_id = ? AND deleted_at IS NULL LIMIT 1`, r.id).Scan(&hash)
		m := mat[label]
		m.regName, m.attHash = name, hash
		mat[label] = m
	}

	ph := func(n int) string { return strings.TrimSuffix(strings.Repeat("?,", n), ",") }

	// The probe suite: every statement shape the ingest lane issues,
	// anchored like the audit harness's explain suite (source file:area).
	type probe struct {
		name    string
		sql     string
		args    func(r auditRun, m material) []any
		want    int64 // expected rows when statically known (0 = unchecked)
		retired bool  // historical evidence row: EXEMPT from the growth law (it is the violation this change buried)
	}
	probes := []probe{
		{
			name: "registry compare per file (latestRegistryTx)",
			sql: `SELECT version, content_hash, storage_key FROM upload_files
			      WHERE testrun_id = ? AND filename = ? AND status != 'noop'
			      ORDER BY version DESC LIMIT 1`,
			args: func(r auditRun, m material) []any { return []any{r.id, m.regName} },
		},
		{
			name: "registry read-back per attachment (attachmentFromRegistry)",
			sql: `SELECT content_hash, storage_key FROM upload_files
			      WHERE testrun_id = ? AND filename = ? AND status != 'noop'
			      ORDER BY version DESC LIMIT 1`,
			args: func(r auditRun, m material) []any { return []any{r.id, m.regName} },
		},
		{
			name:    "result id per file — the RETIRED probe (resultIDForFile)",
			retired: true,
			sql: `SELECT id FROM test_results
		      WHERE testrun_id = ? AND filename = ? ORDER BY seq DESC LIMIT 1`,
			args: func(r auditRun, m material) []any { return []any{r.id, m.fnames[0]} },
		},
		{
			name: "blob-plane noop probe (attachmentsLinkedTx)",
			sql: `SELECT 1 FROM attachments
			      WHERE testrun_id = ? AND hash = ? AND deleted_at IS NULL LIMIT 1`,
			args: func(r auditRun, m material) []any { return []any{r.id, m.attHash} },
		},
		{
			name: "resolution map chunk — THE NEW PROBE (resultIDsForFiles)",
			sql: `SELECT filename, id, seq FROM test_results
			      WHERE testrun_id = ? AND filename IN (` + ph(growthChunk) + `)`,
			args: func(r auditRun, m material) []any {
				out := []any{r.id}
				return append(out, stringsToAny(m.fnames)...)
			},
			want: int64(-1), // == len(fnames) of whichever run probed
		},
		{
			name: "retry-chain seed chunk — PINNED (latestResultsForCasesTx)",
			sql: `SELECT case_id, id FROM test_results INDEXED BY ix_results_case
		      WHERE testrun_id = ? AND is_latest = 1 AND case_id IN (` + ph(growthChunk) + `)
		      ORDER BY seq`,
			args: func(r auditRun, m material) []any {
				out := []any{r.id}
				return append(out, stringsToAny(m.caseIDs)...)
			},
		},
		{
			name: "retirement chunk read (retireLinkedAttachmentRefs)",
			sql:  `SELECT id, attachments_json FROM test_results WHERE id IN (` + ph(100) + `)`,
			args: func(r auditRun, m material) []any { return stringsToAny(m.resIDs) },
			want: int64(-2), // == len(resIDs)
		},
		{
			name: "landed-refs run scan — SORT-FREE (runLandedRefsTx)",
			sql: `SELECT content_hash, version, storage_key, created_at FROM upload_files
		      WHERE testrun_id = ? AND status != 'noop'`,
			args: func(r auditRun, m material) []any { return []any{r.id} },
		},
		{
			name: "declared-ref run scan (buildAttRefIndex)",
			sql:  `SELECT id, filename, attachments_json FROM test_results WHERE testrun_id = ?`,
			args: func(r auditRun, m material) []any { return []any{r.id} },
		},
	}

	type measured struct {
		plan     string
		rows     int64
		wall     time.Duration
		perRow   time.Duration
		wantRows int64
	}
	results := map[string]measured{}
	t.Logf("| probe | run | rows | wall | per-row | plan |")
	t.Logf("|---|---|---:|---:|---:|---|")
	for _, p := range probes {
		for _, label := range []string{"small", "big"} {
			r, m := under[label], mat[label]
			args := p.args(r, m)

			planRows, err := db.QueryContext(gctx, "EXPLAIN QUERY PLAN "+p.sql, args...)
			if err != nil {
				t.Fatalf("%s [%s]: EXPLAIN: %v", p.name, label, err)
			}
			var bits []string
			for planRows.Next() {
				var id, parent, notused int64
				var detail string
				if err := planRows.Scan(&id, &parent, &notused, &detail); err != nil {
					_ = planRows.Close() //nolint:sqlclosecheck // R-LR-1: closed inside the probe loop: a defer would stack one close per probe until the function returns
					t.Fatal(err)
				}
				bits = append(bits, detail)
			}
			if err := planRows.Err(); err != nil {
				t.Fatal(err)
			}
			_ = planRows.Close()
			plan := strings.Join(bits, " | ")

			var best time.Duration
			var n int64
			for rep := 0; rep < 3; rep++ {
				start := time.Now()
				exec, err := db.QueryContext(gctx, p.sql, args...)
				if err != nil {
					t.Fatalf("%s [%s]: exec: %v", p.name, label, err)
				}
				n = 0
				for exec.Next() {
					n++
				}
				if err := exec.Err(); err != nil {
					_ = exec.Close() //nolint:sqlclosecheck // R-LR-1: closed inside the repetition loop: a defer would stack one close per repetition until the function returns
					t.Fatalf("%s [%s]: walk: %v", p.name, label, err)
				}
				_ = exec.Close()
				if w := time.Since(start); rep == 0 || w < best {
					best = w
				}
			}
			var pr time.Duration
			if n > 0 {
				pr = best / time.Duration(n)
			}
			wantRows := p.want
			if wantRows == -1 {
				wantRows = int64(len(m.fnames))
			}
			if wantRows == -2 {
				wantRows = int64(len(m.resIDs))
			}
			results[p.name+"|"+label] = measured{plan: plan, rows: n, wall: best, perRow: pr, wantRows: wantRows}
			t.Logf("| %s | %s (%d results) | %d | %s | %s | `%s` |", p.name, r.label, r.n, n, best, pr, plan)

			// THE PLAN LAW (the audit's hard gate): every targeted lookup
			// must SEARCH an index — a SCAN verdict means the statement
			// walks history the filter should have bounded.
			if strings.Contains(plan, "SCAN") && !strings.Contains(plan, "USING INDEX") &&
				!strings.Contains(plan, "USING COVERING INDEX") &&
				!strings.Contains(plan, "SUBQUERY") && !strings.Contains(plan, "CO-ROUTINE") {
				t.Errorf("%s [%s]: plan is a full SCAN — %s", p.name, label, plan)
			}
		}
	}

	// THE GROWTH LAW: per-row cost at the big run must not blow up vs
	// the small run (bounded lookups ⇒ constant per-row; 4× headroom
	// absorbs scheduler noise — anything quadratic at 30k files fails).
	// Retired probes are exempt — they are the violation's evidence.
	for _, p := range probes {
		if p.retired {
			continue
		}
		s, b := results[p.name+"|small"], results[p.name+"|big"]
		if s.perRow <= 0 || b.perRow <= 0 {
			continue
		}
		if b.perRow > 4*s.perRow && b.perRow-s.perRow > 20*time.Microsecond {
			t.Errorf("%s: per-row cost grew with run size — small %s vs big %s (the growth law)",
				p.name, s.perRow, b.perRow)
		}
	}
	for _, p := range probes {
		for _, label := range []string{"small", "big"} {
			if r := results[p.name+"|"+label]; r.wantRows > 0 && r.rows != r.wantRows {
				t.Errorf("%s [%s]: rows = %d, want %d (probe material drifted)", p.name, label, r.rows, r.wantRows)
			}
		}
	}

	// THE ROUND-TRIP EVIDENCE: the retired per-file probe, 500 sequential
	// lookups vs the ONE chunk probe that replaced it (both on the big
	// run) — the number behind the 36.25% flat pprof share.
	mBig := mat["big"]
	start := time.Now()
	for _, f := range mBig.fnames {
		var id string
		_ = db.QueryRowContext(gctx, `SELECT id FROM test_results WHERE testrun_id = ? AND filename = ? ORDER BY seq DESC LIMIT 1`,
			big.id, f).Scan(&id)
	}
	seqWall := time.Since(start)
	chunk := results["resolution map chunk — THE NEW PROBE (resultIDsForFiles)|big"]
	t.Logf("ROUND-TRIP EVIDENCE (big run, %d filenames): %d sequential per-file probes = %s; ONE %d-name IN-probe = %s (%.0f round-trips saved per chunk)",
		len(mBig.fnames), len(mBig.fnames), seqWall, growthChunk, chunk.wall,
		float64(len(mBig.fnames)))
}

func stringsToAny(ss []string) []any {
	out := make([]any, len(ss))
	for i, s := range ss {
		out[i] = s
	}
	return out
}

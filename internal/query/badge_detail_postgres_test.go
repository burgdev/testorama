package query

// badge_detail_postgres_test.go — the PG-3 residue measurement (fable
// tier-4, fix-ledger-go item 1): the run-DETAIL badge now rides the
// batched read (one badge SQL shape for list + detail). This lane
// stages the tier-4 shape on a disposable Postgres — a finished 50k
// run, ~3k failed latest results probed against the defect plane —
// and measures, side by side on the SAME data:
//
//   - the OLD detail call (ingest.ResolvedSinceFails, per-run), and
//   - the NEW detail call (ingest.ResolvedSinceFailsBatch, 1-element),
//   - the full GetTestRunDetailForView surface,
//
// plus parity (both forms must answer the same badge) and the
// functional pin (the detail serves knownFailsResolvedSince on PG).
// The timings are LOGGED, never gated (hardware-dependent); the
// assertions gate parity + the served badge. Skips loudly when docker
// is unavailable (conformance_matrix_postgres_test pattern).
import (
	"context"
	"fmt"
	"sort"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
)

func bootBadgePG(t *testing.T) *Service {
	t.Helper()
	ctx := context.Background()
	pgc, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("testorama"),
		postgres.WithUsername("testorama"),
		postgres.WithPassword("testorama"),
	)
	if err != nil {
		skipPostgresLane(t, "badge detail probe", err)
	}
	t.Cleanup(func() {
		sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = pgc.Terminate(sctx)
	})
	dsn, cerr := pgc.ConnectionString(ctx, "sslmode=disable")
	if cerr != nil {
		t.Fatalf("connection string: %v", cerr)
	}
	d, derr := db.Open(ctx, dsn)
	if derr != nil {
		t.Fatalf("open postgres: %v", derr)
	}
	t.Cleanup(func() { _ = d.Close() })
	if derr := d.Migrate(ctx); derr != nil {
		t.Fatalf("migrate postgres: %v", derr)
	}
	return NewService(d, ExportOptions{})
}

// TestBadgeDetailBatchedPostgres stages the tier-4 shape (50k results,
// 3k failed latest, 1.5k defects fixed after the finish + occurrences,
// 500 still-open defect links) and measures the badge forms.
func TestBadgeDetailBatchedPostgres(t *testing.T) {
	s := bootBadgePG(t)
	ctx := context.Background()

	const (
		total  = 50000
		failed = 3000
		fixedN = 1500 // occurrence defects fixed AFTER finish → badge hits
		openN  = 500  // occurrence defects still open → known fails, no badge
	)
	must := func(q string, args ...any) {
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(q), args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	must(`INSERT INTO projects (id, name, created_at) VALUES ('big', 'big', 1)`)
	must(`INSERT INTO testruns (id, project_id, external_ref, lifecycle, verdict, finished_at, created_at, cnt_failed, cnt_total)
		VALUES ('run-big', 'big', 'ref-big', 'finished', 'failed', 1000, 1, ?, ?)`, failed, total)

	// One case row per failed result (the defect-link probes ride
	// case_id); passed results share a single case (no defect traffic).
	bulk := func(prefix string, n int, fn func(i int) string) {
		const step = 500
		for start := 0; start < n; start += step {
			end := start + step
			if end > n {
				end = n
			}
			q := prefix + fn(start)
			for i := start + 1; i < end; i++ {
				q += ", " + fn(i)
			}
			must(q)
		}
	}
	bulk(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at) VALUES `, failed, func(i int) string {
		return fmt.Sprintf(`('case-%06d', 'big', 'sk-%06d', 'full-name-hash', 'fn-%06d', 'n-%06d', 'run-big', 1)`,
			i, i, i, i)
	})
	must(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
		VALUES ('case-pass', 'big', 'sk-pass', 'full-name-hash', 'fn-pass', 'n-pass', 'run-big', 1)`)

	// Results: `failed` failed latest rows first, then passed filler.
	// (rid is the storage-tier row number — PG will not implicitly cast
	// random()'s double into BIGINT, and uniqueness is not required.)
	bulk(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, name, full_name, created_at, is_latest) VALUES `, failed, func(i int) string {
		return fmt.Sprintf(`(%d, 'res-f%06d', 'run-big', 'big', 'case-%06d', 'f.json', %d, 'failed', 'n', 'fn', 1000, 1)`,
			i+1, i, i, i+1)
	})
	bulk(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, name, full_name, created_at, is_latest) VALUES `, total-failed, func(i int) string {
		return fmt.Sprintf(`(%d, 'res-p%06d', 'run-big', 'big', 'case-pass', 'f.json', %d, 'passed', 'n', 'fn', 1000, 1)`,
			failed+i+1, i, failed+i+1)
	})

	// The defect plane: fixedN closed-after-finish defects (badge hits),
	// openN still-open defects (known fails — excluded by the NOT-half).
	bulk(`INSERT INTO defects (id, project_id, title, state, created_by, created_at, updated_at, fixed_at) VALUES `, fixedN, func(i int) string {
		return fmt.Sprintf(`('dfc-fix-%06d', 'big', 'fixed one %d', 'fixed', 'test', 1, 1, 5000)`, i, i)
	})
	bulk(`INSERT INTO defects (id, project_id, title, state, created_by, created_at, updated_at, fixed_at) VALUES `, openN, func(i int) string {
		return fmt.Sprintf(`('dfc-open-%06d', 'big', 'open one %d', 'known', 'test', 1, 1, NULL)`, i, i)
	})
	bulk(`INSERT INTO defect_occurrences (defect_id, result_id, project_id, case_id, testrun_id, created_at) VALUES `, fixedN, func(i int) string {
		return fmt.Sprintf(`('dfc-fix-%06d', 'res-f%06d', 'big', 'case-%06d', 'run-big', 1)`, i, i, i)
	})
	bulk(`INSERT INTO defect_occurrences (defect_id, result_id, project_id, case_id, testrun_id, created_at) VALUES `, openN, func(i int) string {
		return fmt.Sprintf(`('dfc-open-%06d', 'res-f%06d', 'big', 'case-%06d', 'run-big', 1)`, i, fixedN+i, fixedN+i)
	})
	if _, err := s.db.Write.ExecContext(ctx, `ANALYZE`); err != nil {
		t.Fatalf("analyze: %v", err)
	}

	// PARITY first (the gate): both forms answer the same badge.
	oldN, err := ingest.ResolvedSinceFails(ctx, s.db.Read, s.db.Rebind, "big", "run-big", 1000)
	if err != nil {
		t.Fatalf("per-run form: %v", err)
	}
	batch, err := ingest.ResolvedSinceFailsBatch(ctx, s.db.Read, s.db.Rebind, []string{"run-big"})
	if err != nil {
		t.Fatalf("batch form: %v", err)
	}
	if int64(batch["run-big"]) != oldN {
		t.Fatalf("badge divergence on identical data: per-run %d vs batch %d", oldN, batch["run-big"])
	}
	if oldN != fixedN {
		t.Fatalf("badge = %d, want %d (the closed-after-finish fails)", oldN, fixedN)
	}

	// The service surface: the detail serves the badge on PG.
	d, _, aerr := s.GetTestRunDetailForView(ctx, "", "big", "run-big", false)
	if aerr != nil {
		t.Fatalf("detail: %v", aerr)
	}
	if d.KnownFailsResolvedSince != fixedN {
		t.Fatalf("detail badge = %d, want %d", d.KnownFailsResolvedSince, fixedN)
	}

	// MEASUREMENT (logged, not gated): the old per-run call, the new
	// one-element batch, and the full detail surface — 8 warm iters, p50.
	p50 := func(ds []time.Duration) time.Duration {
		sort.Slice(ds, func(i, j int) bool { return ds[i] < ds[j] })
		return ds[len(ds)/2]
	}
	var perRow, batched, surface []time.Duration
	for i := 0; i < 8; i++ {
		t0 := time.Now()
		if _, err := ingest.ResolvedSinceFails(ctx, s.db.Read, s.db.Rebind, "big", "run-big", 1000); err != nil {
			t.Fatal(err)
		}
		perRow = append(perRow, time.Since(t0))

		t0 = time.Now()
		if _, err := ingest.ResolvedSinceFailsBatch(ctx, s.db.Read, s.db.Rebind, []string{"run-big"}); err != nil {
			t.Fatal(err)
		}
		batched = append(batched, time.Since(t0))

		t0 = time.Now()
		if _, _, aerr := s.GetTestRunDetailForView(ctx, "", "big", "run-big", false); aerr != nil {
			t.Fatal(aerr)
		}
		surface = append(surface, time.Since(t0))
	}
	t.Logf("PG badge probe (@%d results, %d failed latest): per-row %v | batch(1) %v | full detail %v (p50 of 8)",
		total, failed, p50(perRow), p50(batched), p50(surface))
}

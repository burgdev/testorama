// Postgres parity (task 4.1): the same migrations and ingest pipeline run
// against a real Postgres via testcontainers, asserting identical outcomes to
// the SQLite integration suite, plus the concurrent first-sighting race
// (spec 01: "unique index + retry"). Skips with a clear note when the docker
// socket is unavailable.
package server_test

import (
	"context"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/server"
	"github.com/burgdev/testorama/internal/storage"
)

// startPostgres boots a disposable Postgres; skips the test with a clear
// note when docker is not usable in this environment.
func startPostgres(t *testing.T) *postgres.PostgresContainer {
	t.Helper()
	ctx := context.Background()
	c, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("testorama"),
		postgres.WithUsername("testorama"),
		postgres.WithPassword("testorama"),
	)
	if err != nil {
		t.Skipf("docker/Postgres unavailable — Postgres parity skipped (SQLite suite covers the pipeline): %v", err)
	}
	t.Cleanup(func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = c.Terminate(shutdownCtx)
	})
	return c
}

// newPGEnv boots the full server against a disposable Postgres.
func newPGEnv(t *testing.T) *env {
	t.Helper()
	pgc := startPostgres(t)
	ctx := context.Background()
	dsn, err := pgc.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("connection string: %v", err)
	}
	d, err := db.Open(ctx, dsn)
	if err != nil {
		t.Fatalf("open postgres: %v", err)
	}
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate postgres: %v", err)
	}
	if d.Dialect != db.DialectPostgres {
		t.Fatalf("dialect = %s", d.Dialect)
	}
	st, err := storage.NewFS(filepath.Join(t.TempDir(), "objects"))
	if err != nil {
		t.Fatalf("storage: %v", err)
	}
	cfg := &config.Config{AutoCreateProjects: true, DiskCapRatio: 0.9,
		Limits: config.Limits{MaxBodyBytes: 100 << 20, MaxFileBytes: 50 << 20,
			MaxMultipartParts: 20000, ZipBombFactor: 10}}
	svc := ingest.NewService(d, st, ingest.Options{AutoCreateProjects: true, DiskCapRatio: 0.9})
	srv := server.New(cfg, d, st, svc, nil)
	t.Cleanup(func() { _ = d.Close() }) // registered before serveEnv: runs after the listener and the server closed
	ts := serveEnv(t, srv)
	return &env{ts: ts, dbh: d, store: st, svc: svc, client: ts.Client()}
}

// TestPostgresParity runs the canonical allure2 scenario against Postgres and
// asserts the same counts, verdict, properties and events as the SQLite run.
func TestPostgresParity(t *testing.T) {
	e := newPGEnv(t)
	files := allureFixture(t)

	resp, body := e.postMultipart(t, "/api/v1/projects/demo/uploads", files, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("upload = %d: %v", resp.StatusCode, body)
	}
	if id, _ := body["testrunId"].(string); !model.ValidID(id) || model.IDKind(id) != model.PrefixRun {
		t.Fatalf("testRunId = %v, want a grammar-conforming run_ id (the deterministic mint's org/project/ref hash is dialect-independent)", body["testrunId"])
	}
	c := counters(t, body)
	if f64(t, c, "total") != 2 || f64(t, c, "passed") != 2 || f64(t, c, "flaky") != 1 {
		t.Fatalf("postgres counters = %v, want SQLite parity (2 total / 2 passed / 1 flaky)", c)
	}
	if body["verdict"] != "passed" || body["lifecycle"] != "finished" {
		t.Fatalf("verdict/lifecycle = %v/%v", body["verdict"], body["lifecycle"])
	}
	testRunID := body["testrunId"].(string)

	// Idempotency parity.
	resp2, body2 := e.postMultipart(t, "/api/v1/projects/demo/uploads", files, nil)
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("re-upload = %d: %v", resp2.StatusCode, body2)
	}
	c2 := counters(t, body2)
	for _, k := range []string{"total", "passed", "flaky"} {
		if c[k] != c2[k] {
			t.Fatalf("re-upload changed counters on postgres: %v → %v", c, c2)
		}
	}

	// Properties + outbox parity.
	props := queryStrings(t, e,
		`SELECT key || '=' || value FROM testrun_properties WHERE testrun_id = ? ORDER BY key`, testRunID)
	joined := joinNonEmpty(props)
	for _, want := range []string{"branch=main", "env=staging", "build.order=42", "executor.name=github"} {
		if !contains(joined, want) {
			t.Errorf("postgres testRun properties missing %q: %v", want, props)
		}
	}
	evs := outboxEvents(t, e, testRunID)
	for _, want := range []string{"testrun.started", "result.ingested", "testcase.first_seen",
		"testrun.finished", "attachment.stored"} {
		if !contains(joinNonEmpty(evs), want) {
			t.Errorf("postgres outbox missing %q: %v", want, evs)
		}
	}

	// Normalizer recorded per result (spec 02).
	norm := queryStrings(t, e, `SELECT DISTINCT normalizer FROM test_results WHERE testrun_id = ?`, testRunID)
	if len(norm) != 1 || norm[0] != "allure2@1" {
		t.Errorf("normalizers = %v, want [allure2@1]", norm)
	}
}

// TestPostgresConcurrentFirstSighting races several concurrent uploads that
// all auto-create the same testRun; the unique index plus the retry must land
// every batch with exactly one testRun row (spec 01 failure table).
func TestPostgresConcurrentFirstSighting(t *testing.T) {
	e := newPGEnv(t)
	files := allureFixture(t)

	// Warm the project (and prove the pipeline) with a first, serial upload.
	resp, _ := e.postMultipart(t, "/api/v1/projects/race/uploads", files,
		map[string]string{"X-Testrun-Ref": "race#warmup"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("warmup = %d", resp.StatusCode)
	}

	const racers = 6
	var wg sync.WaitGroup
	errs := make([]error, racers)
	for i := 0; i < racers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			one := make(map[string][]byte)
			for k, v := range files {
				// Distinct filenames per racer: no registry/result conflicts;
				// only the TESTRUN first-sighting races.
				one[fmt.Sprintf("racer%d-%s", i, k)] = v
			}
			r, b := e.postMultipart(t, "/api/v1/projects/race/uploads", one,
				map[string]string{"X-Testrun-Ref": "race#1"})
			if r.StatusCode != http.StatusOK {
				errs[i] = fmt.Errorf("racer %d: %d %v", i, r.StatusCode, b)
			}
		}(i)
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Errorf("racer %d failed: %v", i, err)
		}
	}
	testRuns := queryStrings(t, e,
		`SELECT id FROM testruns WHERE external_ref = 'race#1'`)
	if len(testRuns) != 1 {
		t.Fatalf("testRuns for race#1 = %d, want exactly 1", len(testRuns))
	}
	results := queryStrings(t, e,
		`SELECT id FROM test_results WHERE testrun_id = ?`, testRuns[0])
	// The racers' bytes are IDENTICAL under distinct filenames — exactly
	// the per-run content-dedup shape (fix-upload-dedup): one racer's
	// batch lands (3 rows), the other racers are no-op+deduped. The
	// race this test pins is the TESTRUN first-sighting, which stays.
	if len(results) != 3 {
		t.Fatalf("result rows = %d, want 3 (one racer landed; the other %d deduped by the per-run content law)", len(results), racers-1)
	}
	// All racers upload the SAME cases (identical stable keys): the testRun
	// de-duplicates to 2 cases — 1 passed, 1 flaky checkout — regardless of
	// how many racers won the race (never double-counted).
	totals := queryStrings(t, e,
		`SELECT cnt_total || '/' || cnt_passed || '/' || cnt_flaky FROM testruns WHERE id = ?`, testRuns[0])
	if len(totals) != 1 || totals[0] != "2/2/1" {
		t.Fatalf("dedup counters = %v, want 2 total / 2 passed / 1 flaky", totals)
	}
}

func joinNonEmpty(ss []string) string {
	out := ""
	for _, s := range ss {
		out += s + ","
	}
	return out
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (func() bool {
		for i := 0; i+len(sub) <= len(s); i++ {
			if s[i:i+len(sub)] == sub {
				return true
			}
		}
		return false
	})()
}

// TestPostgresNullableCursorPaging pins the PG-dialect NULL contract of the
// keyset cursor: Postgres defaults to NULLS LAST on ASC / FIRST on DESC —
// the opposite of SQLite — so the emitted NULLS FIRST/LAST clauses and the
// NULL-aware tuple predicate must place NULLs identically on both engines.
func TestPostgresNullableCursorPaging(t *testing.T) {
	e := newPGEnv(t)
	if _, err := e.dbh.Write.ExecContext(context.Background(), e.dbh.Rebind(
		`INSERT INTO projects (id, name, description, created_at) VALUES (?, 'pgnull', '', ?)`),
		"pgnull", time.Now().UnixMilli()); err != nil {
		t.Fatal(err)
	}
	base := time.Now().UnixMilli()
	finished := []*int64{nil, int64Ptr(0), int64Ptr(0), int64Ptr(1000), int64Ptr(1000), int64Ptr(2000), nil, int64Ptr(3000)}
	for i, f := range finished {
		id := fmt.Sprintf("pgn_%04d", i)
		ref := fmt.Sprintf("pgn-%d", i)
		var fin any
		if f != nil {
			fin = *f
		}
		if _, err := e.dbh.Write.ExecContext(context.Background(), e.dbh.Rebind(
			`INSERT INTO testruns (id, project_id, external_ref, lifecycle, verdict, created_at, finished_at, cnt_total)
			 VALUES (?, 'pgnull', ?, 'finished', 'passed', ?, ?, 0)`),
			id, ref, base+int64(i), fin); err != nil {
			t.Fatal(err)
		}
	}

	walk := func(dir string) []string {
		t.Helper()
		var refs []string
		path := "/api/v1/projects/pgnull/testruns?limit=2&order=finished:" + dir + "&order=id:" + dir
		for {
			status, _, body := getJSON(t, e, path)
			if status != 200 {
				t.Fatalf("walk %s: %d %v", dir, status, body)
			}
			for _, m := range listItems(t, body) {
				refs = append(refs, m["externalRef"].(string))
			}
			links, _ := body["links"].(map[string]any)
			next, _ := links["next"].(string)
			if next == "" {
				return refs
			}
			path = next
		}
	}

	asc := walk("asc")
	wantAsc := []string{"pgn-0", "pgn-6", "pgn-1", "pgn-2", "pgn-3", "pgn-4", "pgn-5", "pgn-7"} // NULLs first
	if strings.Join(asc, ",") != strings.Join(wantAsc, ",") {
		t.Fatalf("postgres asc walk:\ngot  %v\nwant %v", asc, wantAsc)
	}
	desc := walk("desc")
	wantDesc := []string{"pgn-7", "pgn-5", "pgn-4", "pgn-3", "pgn-2", "pgn-1", "pgn-6", "pgn-0"} // NULLs last
	if strings.Join(desc, ",") != strings.Join(wantDesc, ",") {
		t.Fatalf("postgres desc walk:\ngot  %v\nwant %v", desc, wantDesc)
	}
}

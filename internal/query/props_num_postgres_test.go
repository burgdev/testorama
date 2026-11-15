// The Postgres twin of the B3-01 property numeric tests (fable Block 3):
// the same filters, the same seeded values, through the real ingest seam
// against a disposable Postgres — the dialect where the query-time CAST
// raised 22P02 (the opaque 500) and REAL (float4) collided integers
// above 2^24. Skips with a clear note when docker is unavailable
// (internal/server/postgres_test.go pattern).
package query

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/storage"
)

func bootPropStackPG(t *testing.T) (*Service, *ingest.Service) {
	t.Helper()
	ctx := context.Background()
	pgc, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("testorama"),
		postgres.WithUsername("testorama"),
		postgres.WithPassword("testorama"),
	)
	if err != nil {
		skipPostgresLane(t, "property parity", err)
	}
	t.Cleanup(func() {
		sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = pgc.Terminate(sctx)
	})
	dsn, err := pgc.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("connection string: %v", err)
	}
	d, err := db.Open(ctx, dsn)
	if err != nil {
		t.Fatalf("open postgres: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate postgres: %v", err)
	}
	st, err := storage.NewFS(t.TempDir())
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	ing := ingest.NewService(d, st, ingest.Options{AutoCreateProjects: true})
	return NewService(d, ExportOptions{}), ing
}

// TestPropertyNumericOrderJunkTextPostgres: junk text under an ordering
// operator never surfaces a 22P02 as an opaque 500, and the numeric rows
// are exactly the strict-grammar ones (12abc has no projection).
func TestPropertyNumericOrderJunkTextPostgres(t *testing.T) {
	s, ing := bootPropStackPG(t)
	for i, v := range []string{"10", "abc", "12abc", "1e5", "1234e56", "3"} {
		uploadPropRun(t, ing, "ci#pgjunk"+strconv.Itoa(i), "retries", v)
	}
	got := filterPropValues(t, s, "retries=lt=5", "retries")
	wantValues(t, got, "3")
	got = filterPropValues(t, s, "retries=gt=5", "retries")
	wantValues(t, got, "10", "1e5", "1234e56")
}

// TestPropertyBigIntPrecisionPostgres: REAL (float4) collided
// 1500000001 and 1500000002; the DOUBLE PRECISION projection keeps them
// distinct.
func TestPropertyBigIntPrecisionPostgres(t *testing.T) {
	s, ing := bootPropStackPG(t)
	uploadPropRun(t, ing, "ci#pgbig1", "pipeline", "1500000001")
	uploadPropRun(t, ing, "ci#pgbig2", "pipeline", "1500000002")
	got := filterPropValues(t, s, "pipeline=ge=1500000002", "pipeline")
	wantValues(t, got, "1500000002")
	got = filterPropValues(t, s, "pipeline=lt=1500000002", "pipeline")
	wantValues(t, got, "1500000001")
}

// TestPropertyEqualityStaysStringPostgres: the equality ruling holds on
// the Postgres lane too — build==42 is text comparison, 42.0 excluded.
func TestPropertyEqualityStaysStringPostgres(t *testing.T) {
	s, ing := bootPropStackPG(t)
	uploadPropRun(t, ing, "ci#pgeq1", "build", "42")
	uploadPropRun(t, ing, "ci#pgeq2", "build", "42.0")
	got := filterPropValues(t, s, "build==42", "build")
	wantValues(t, got, "42")
	got = filterPropValues(t, s, "build!=42", "build")
	wantValues(t, got, "42.0")
}

// TestDerivedDateMsBoundaryPostgres: the B3-01 boundary test's Postgres
// leg — the derived date-ms projection is DOUBLE PRECISION here (00045
// widened testrun_derived), so two stamps 30 s apart stay distinguishable
// (float4 spacing at 1.7e12 ms is 131 s — the pre-widening column fused
// them).
func TestDerivedDateMsBoundaryPostgres(t *testing.T) {
	s, ing := bootPropStackPG(t)
	ctx := context.Background()
	if _, err := s.db.Write.ExecContext(ctx,
		`INSERT INTO projects (id, name, created_at) VALUES ('props', 'props', 1)`); err != nil {
		t.Fatal(err)
	}
	seedConfirmedDerivedKey(t, s.db, "deploy.at", `^(?P<stamp>\d{13})$`, "stamp", "date")
	base := int64(1700000000000)
	late := base + 30*1000
	uploadPropRun(t, ing, "ci#pgdmb-a", "deploy.at", strconv.FormatInt(base, 10))
	uploadPropRun(t, ing, "ci#pgdmb-b", "deploy.at", strconv.FormatInt(late, 10))
	got := filterPropValues(t, s, "deploy.at.stamp=lt="+strconv.FormatInt(late, 10), "deploy.at")
	wantValues(t, got, strconv.FormatInt(base, 10))
	got = filterPropValues(t, s, "deploy.at.stamp=ge="+strconv.FormatInt(late, 10), "deploy.at")
	wantValues(t, got, strconv.FormatInt(late, 10))
}

// TestSuccessRatioFloat8Postgres (fable B3R2-05 — the RED leg): REAL is
// float4 on Postgres (~7 significant digits), so the three round-1
// success_ratio casts rounded 0.123456789 to 0.12345679 — the equality
// and boundary cells answered DIFFERENT rows than SQLite, and the group
// AVG drifted in the last digits. DOUBLE PRECISION makes the projection
// lane float8 on both dialects.
func TestSuccessRatioFloat8Postgres(t *testing.T) {
	s, _ := bootPropStackPG(t)
	seedRatioRuns(t, s)
	ctx := context.Background()
	res, aerr := s.ListTestRuns(ctx, model.DefaultOrgID, "ratios", ListOpts{Filter: "success_ratio==0.123456789", Limit: 10})
	if aerr != nil {
		t.Fatalf("success_ratio==: %d %s (%s)", aerr.Status, aerr.Message, aerr.Code)
	}
	if len(res.Items) != 1 || res.Items[0].ID != "run-ratio-passed" {
		t.Fatalf("success_ratio==0.123456789 matched %d runs, want exactly run-ratio-passed (float8 digits must survive the cast)", len(res.Items))
	}
	res, aerr = s.ListTestRuns(ctx, model.DefaultOrgID, "ratios", ListOpts{Filter: "success_ratio=le=0.123456789", Limit: 10})
	if aerr != nil {
		t.Fatalf("success_ratio=le=: %d %s (%s)", aerr.Status, aerr.Message, aerr.Code)
	}
	if len(res.Items) != 1 || res.Items[0].ID != "run-ratio-passed" {
		t.Fatalf("success_ratio=le=0.123456789 matched %d runs, want exactly run-ratio-passed", len(res.Items))
	}
	g, aerr := s.ListTestRuns(ctx, model.DefaultOrgID, "ratios", ListOpts{GroupBy: "verdict", Limit: 10})
	if aerr != nil {
		t.Fatalf("group_by=verdict: %d %s (%s)", aerr.Status, aerr.Message, aerr.Code)
	}
	for _, grp := range g.Groups {
		if grp.Group["verdict"] != "passed" {
			continue
		}
		if grp.SuccessRatio != 0.123456789 {
			t.Fatalf("group success_ratio = %.17g, want exactly 0.123456789 (the AVG cast must be float8, not float4)", grp.SuccessRatio)
		}
	}
}

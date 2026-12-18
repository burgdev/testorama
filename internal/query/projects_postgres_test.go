package query

// projects_postgres_test.go — the Postgres leg of the project listing and
// the single-project read (fix-pg-s3-blockers, item 1).
//
// Both reads join `spaces` and group by p.id alone while selecting and
// ordering by sp.* columns. SQLite accepts the loose GROUP BY; Postgres
// refuses it — SQLSTATE 42803, `column "sp.name" must appear in the GROUP
// BY clause or be used in an aggregate function` — which is the alpha.2
// deployment's "Projects unavailable: internal error" (the user's report
// of 2026-12-18, item 1: Postgres under CloudNativePG, C collation). The
// SQLite pins (spaces_test.go) cannot see the class: this leg runs the
// listing's shape on a disposable Postgres whose database is clustered
// with the C collation the report's deployment runs (and says so), so the
// pin is RED on the loose GROUP BY and GREEN on GROUP BY p.id, sp.id — the
// spaces primary key makes every sp.* column functionally dependent.
//
// The audit of every other GROUP BY over a joined table (the change's
// design) found one more site of the class, GetProject, pinned here on
// the same data; every other site groups the columns it selects.
//
// Skips loudly when docker is unavailable (the conformance_matrix_postgres
// test pattern); the skip is a gap, never a pass.

import (
	"context"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/model"
)

// bootProjectsPG boots the disposable Postgres of the project reads with
// the report's deployment shape: database collation C, encoding UTF8
// (CloudNativePG's default when no locale is set). The collation is
// pinned by the test, never assumed from the env.
func bootProjectsPG(t *testing.T) *Service {
	t.Helper()
	ctx := context.Background()
	pgc, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("testorama"),
		postgres.WithUsername("testorama"),
		postgres.WithPassword("testorama"),
		testcontainers.WithEnv(map[string]string{
			"POSTGRES_INITDB_ARGS": "--locale=C --encoding=UTF8",
		}),
	)
	if err != nil {
		skipPostgresLane(t, "projects listing", err)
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

// TestProjectsListingPostgres pins the two project reads on Postgres: the
// listing (GET /api/v1/projects) and the single read
// (GET /api/v1/projects/{project}) answer on a C-collated database, with
// the spaces plane intact — bucket order by space position then project
// id, ungrouped projects last, the space's name and slug on each row, the
// run count and the last run's stamp on a project that has runs, and the
// ungrouped row's empty space fields on both reads.
func TestProjectsListingPostgres(t *testing.T) {
	s := bootProjectsPG(t)
	ctx := context.Background()
	exec := func(q string, as ...any) {
		t.Helper()
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(q), as...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}

	// The leg's own premise: the database is clustered with C.
	var collate string
	if err := s.db.Read.QueryRowContext(ctx,
		`SELECT datcollate FROM pg_database WHERE datname = current_database()`).Scan(&collate); err != nil {
		t.Fatalf("read the database collation: %v", err)
	}
	if collate != "C" {
		t.Fatalf("this leg runs on the C collation of the report's deployment; datcollate = %q", collate)
	}

	// The SQLite pins' shape (spaces_test.go): two spaces by position,
	// their members, two loose projects — and runs on one grouped project,
	// so the listing's COUNT(l.id) and MAX(l.created_at) read real rows.
	exec(`INSERT INTO spaces (id, name, slug, description, position, created_at)
		VALUES ('sp-late', 'Zed Late', 'zed-late', '', 20, 1)`)
	exec(`INSERT INTO spaces (id, name, slug, description, position, created_at)
		VALUES ('sp-early', 'Alpha Early', 'alpha-early', '', 0, 1)`)
	exec(`INSERT INTO projects (id, name, created_at) VALUES ('zeta', 'zeta', 1)`)
	exec(`INSERT INTO projects (id, name, created_at) VALUES ('alpha', 'alpha', 1)`)
	exec(`INSERT INTO projects (id, name, created_at) VALUES ('mid', 'mid', 1)`)
	exec(`INSERT INTO projects (id, name, created_at) VALUES ('root-a', 'root-a', 1)`)
	exec(`UPDATE projects SET space_id = 'sp-early' WHERE id IN ('zeta', 'alpha')`)
	exec(`UPDATE projects SET space_id = 'sp-late' WHERE id = 'mid'`)
	exec(`INSERT INTO testruns (id, project_id, external_ref, lifecycle, verdict, finished_at, created_at)
		VALUES ('run-alpha-1', 'alpha', 'ref-1', 'finished', 'passed', 5, 5)`)
	exec(`INSERT INTO testruns (id, project_id, external_ref, lifecycle, verdict, finished_at, created_at)
		VALUES ('run-alpha-2', 'alpha', 'ref-2', 'finished', 'failed', 9, 9)`)

	// The listing: Postgres must answer it at all (the report's failure),
	// in the bucket order, with the spaces plane on the rows.
	items, aerr := s.Projects(ctx, model.DefaultOrgID, "")
	if aerr != nil {
		t.Fatalf("projects on Postgres: %v (the loose GROUP BY is SQLSTATE 42803 here)", aerr)
	}
	var order []string
	byID := map[string]ProjectItem{}
	for _, it := range items {
		order = append(order, it.ID)
		byID[it.ID] = it
	}
	want := []string{"alpha", "zeta", "mid", "root-a"}
	if len(order) != len(want) {
		t.Fatalf("order = %v, want %v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("order = %v, want %v (grouped by space position, id within; ungrouped last)", order, want)
		}
	}
	alpha := byID["alpha"]
	if alpha.SpaceID != "sp-early" || alpha.SpaceName != "Alpha Early" || alpha.SpaceSlug != "alpha-early" {
		t.Fatalf("alpha's space = (%q, %q, %q); want (sp-early, Alpha Early, alpha-early)", alpha.SpaceID, alpha.SpaceName, alpha.SpaceSlug)
	}
	if alpha.TestRuns != 2 || alpha.LastTestRun != 9 {
		t.Fatalf("alpha's runs = (%d, last %d); want (2, last 9)", alpha.TestRuns, alpha.LastTestRun)
	}
	if mid := byID["mid"]; mid.SpaceName != "Zed Late" || mid.SpaceSlug != "zed-late" || mid.TestRuns != 0 {
		t.Fatalf("mid's space = (%q, %q), runs %d; want (Zed Late, zed-late), runs 0", mid.SpaceName, mid.SpaceSlug, mid.TestRuns)
	}
	if root := byID["root-a"]; root.SpaceID != "" || root.SpaceName != "" || root.SpaceSlug != "" || root.SpaceIcon != "" {
		t.Fatalf("the ungrouped project carries space fields (%q, %q, %q, %q); want all empty", root.SpaceID, root.SpaceName, root.SpaceSlug, root.SpaceIcon)
	}

	// The single read: the same class on the same join — a grouped
	// project's space rides, an ungrouped project's stays empty, a
	// missing project answers the honest 404.
	one, aerr := s.GetProject(ctx, model.DefaultOrgID, "alpha")
	if aerr != nil {
		t.Fatalf("GetProject on Postgres: %v (the loose GROUP BY is SQLSTATE 42803 here)", aerr)
	}
	if one.ID != "alpha" || one.SpaceID != "sp-early" || one.SpaceName != "Alpha Early" || one.TestRuns != 2 {
		t.Fatalf("GetProject(alpha) = (%s, %q, %q, runs %d); want (alpha, sp-early, Alpha Early, runs 2)", one.ID, one.SpaceID, one.SpaceName, one.TestRuns)
	}
	loose, aerr := s.GetProject(ctx, model.DefaultOrgID, "root-a")
	if aerr != nil {
		t.Fatalf("GetProject(root-a) on Postgres: %v", aerr)
	}
	if loose.ID != "root-a" || loose.SpaceID != "" || loose.SpaceName != "" || loose.TestRuns != 0 {
		t.Fatalf("GetProject(root-a) = (%s, %q, %q, runs %d); want (root-a, \"\", \"\", runs 0)", loose.ID, loose.SpaceID, loose.SpaceName, loose.TestRuns)
	}
	if _, aerr := s.GetProject(ctx, model.DefaultOrgID, "nope"); aerr == nil || aerr.Status != 404 {
		t.Fatalf("GetProject(nope) = %v; want the honest 404", aerr)
	}
}

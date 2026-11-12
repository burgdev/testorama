// virtual_project_space_backfill_test.go — the 00039 backfill gate
// (openspec add-space-scope, review MUST 1): every write-path test
// stamps the binding through the validated store code, so nothing
// exercised the SQL the ALREADY-STORED rows went through on upgrade
// day. This test seeds the pre-00039 world directly (rows into
// projects + virtual_project_defs + virtual_project_members at schema
// 38, before the column exists), then applies 00039 alone and asserts
// the derivation law on the stored rows: same-space members stamp
// THAT space, mixed and all-ungrouped member sets stay NULL, and a
// zero-member row stays NULL (no phantom binding).
//
// It also pins the member-cascade law the review asked to confirm
// (minor 2): virtual_project_members.project_id carries ON DELETE
// CASCADE (00021), so a deleted member project leaves NO dangling
// member row behind — a stored member set can only shrink to real,
// present projects, never block a rename-only edit with a ghost.
//
// SQLite always runs; the same seed + assertions run against a
// disposable Postgres when docker is usable (the orgs_stamp_test
// parity pattern — portable SQL is proven portable, not hoped).
package migrations_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/pressly/goose/v3"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/model"
)

// vpSpaceVersion is 00039_virtual_project_space.sql's goose version —
// the boundary this test pins (seed at -1, apply exactly this one).
const vpSpaceVersion = 39

// runVirtualSpaceBackfill seeds the pre-00039 world, applies 00039,
// and asserts the backfill's derivation per row.
func runVirtualSpaceBackfill(t *testing.T, d *db.DB, dialect goose.Dialect) {
	t.Helper()
	ctx := context.Background()
	// The dialect-aware accessor (add-storage-v2): the split twins of
	// one version (00043) would collide as duplicates on a single-
	// dialect provider.
	mfs, err := db.MigrationsFS(d.Dialect)
	if err != nil {
		t.Fatal(err)
	}
	provider, err := goose.NewProvider(dialect, d.Write, mfs)
	if err != nil {
		t.Fatalf("goose provider: %v", err)
	}
	// Schema 38: the world BEFORE the binding column existed.
	if _, err := provider.UpTo(ctx, vpSpaceVersion-1); err != nil {
		t.Fatalf("up to %d (pre-00039): %v", vpSpaceVersion-1, err)
	}

	org := model.DefaultOrgID
	must := func(q string, args ...any) {
		t.Helper()
		if _, err := d.Write.ExecContext(ctx, d.Rebind(q), args...); err != nil {
			t.Fatalf("seed %q %v: %v", q, args, err)
		}
	}
	now := time.Now().UnixMilli()
	insSpace := `INSERT INTO spaces (id, org_id, slug, name, created_at) VALUES (?, ?, ?, ?, ?)`
	must(insSpace, "spc_alpha", org, "alpha", "Alpha", now)
	must(insSpace, "spc_beta", org, "beta", "Beta", now)
	insReal := `INSERT INTO projects (id, org_id, slug, space_id, kind, name, created_at)
		VALUES (?, ?, ?, ?, 'real', ?, ?)`
	must(insReal, "pro_a1", org, "a1", "spc_alpha", "a1", now)
	must(insReal, "pro_a2", org, "a2", "spc_alpha", "a2", now)
	must(insReal, "pro_b1", org, "b1", "spc_beta", "b1", now)
	must(insReal, "pro_b2", org, "b2", "spc_beta", "b2", now)
	must(`INSERT INTO projects (id, org_id, slug, kind, name, created_at)
		VALUES (?, ?, ?, 'real', ?, ?)`, "pro_u1", org, "u1", "u1", now)
	insVP := `INSERT INTO projects (id, org_id, slug, kind, name, created_at)
		VALUES (?, ?, ?, 'virtual', ?, ?)`
	insDef := `INSERT INTO virtual_project_defs (project_id, org_id, predicate, position, created_at, updated_at)
		VALUES (?, ?, '', 0, ?, ?)`
	insMem := `INSERT INTO virtual_project_members (vp_id, project_id, org_id, position)
		VALUES (?, ?, ?, ?)`
	vp := func(id string, members ...string) {
		must(insVP, id, org, id, id, now)
		must(insDef, id, org, now, now)
		for i, m := range members {
			must(insMem, id, m, org, i)
		}
	}
	// The stored-world cast: two same-space rows in DIFFERENT spaces
	// (a one-constant test would pass with anything), a cross-space
	// mix, an ungrouped+spaced mix (NULL is its own value), an
	// all-ungrouped row, and a zero-member row.
	vp("pro_vp_same_a", "pro_a1", "pro_a2")
	vp("pro_vp_same_b", "pro_b1", "pro_b2")
	vp("pro_vp_mixed", "pro_a1", "pro_b1")
	vp("pro_vp_nullmix", "pro_u1", "pro_a1")
	vp("pro_vp_ungrouped", "pro_u1")
	vp("pro_vp_zero")

	// 00039 runs — and ONLY 00039 (later files cannot mask this one).
	if _, err := provider.UpTo(ctx, vpSpaceVersion); err != nil {
		t.Fatalf("up to %d (00039): %v", vpSpaceVersion, err)
	}

	binding := func(id string) string {
		t.Helper()
		var sid string
		if err := d.Read.QueryRowContext(ctx, d.Rebind(
			`SELECT COALESCE(space_id, '') FROM virtual_project_defs WHERE project_id = ?`), id).Scan(&sid); err != nil {
			t.Fatalf("binding of %s: %v", id, err)
		}
		return sid
	}
	for _, tc := range []struct{ vp, want string }{
		{"pro_vp_same_a", "spc_alpha"}, // same-space members -> THAT space
		{"pro_vp_same_b", "spc_beta"},  // …in any space, not a lucky constant
		{"pro_vp_mixed", ""},           // cross-space -> NULL (grandfathered)
		{"pro_vp_nullmix", ""},         // ungrouped + spaced -> NULL (a mix is a mix)
		{"pro_vp_ungrouped", ""},       // all-ungrouped -> NULL
		{"pro_vp_zero", ""},            // zero members -> NULL (no covering group)
	} {
		if got := binding(tc.vp); got != tc.want {
			t.Errorf("00039 backfill: %s space_id = %q, want %q", tc.vp, got, tc.want)
		}
	}

	// Minor 2, confirmed behaviorally: deleting a member project
	// cascades its member rows away (00021 ON DELETE CASCADE) — no
	// dangling stored member can outlive the project it names.
	must(`DELETE FROM projects WHERE id = ?`, "pro_a1")
	var dangling int
	if err := d.Read.QueryRowContext(ctx, d.Rebind(
		`SELECT COUNT(*) FROM virtual_project_members WHERE project_id = 'pro_a1'`)).Scan(&dangling); err != nil {
		t.Fatalf("dangling probe: %v", err)
	}
	if dangling != 0 {
		t.Errorf("deleted member project left %d dangling member row(s) — the cascade is missing", dangling)
	}
}

// TestMigrationVirtualProjectSpaceBackfillSQLite runs the 00039
// backfill gate on the default dialect (always).
func TestMigrationVirtualProjectSpaceBackfillSQLite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "t.sqlite3")
	d, err := db.Open(context.Background(), "sqlite://"+path)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	runVirtualSpaceBackfill(t, d, goose.DialectSQLite3)
}

// TestMigrationVirtualProjectSpaceBackfillPostgres runs the SAME gate
// against a disposable Postgres — the backfill is portable SQL and
// must hold on both dialects. Skips when docker is unavailable.
func TestMigrationVirtualProjectSpaceBackfillPostgres(t *testing.T) {
	ctx := context.Background()
	c, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("testorama"),
		postgres.WithUsername("testorama"),
		postgres.WithPassword("testorama"),
	)
	if err != nil {
		t.Skipf("docker/Postgres unavailable — Postgres backfill gate skipped (SQLite suite covers the derivation): %v", err)
	}
	t.Cleanup(func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = c.Terminate(shutdownCtx)
	})
	dsn, err := c.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	d, err := db.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	runVirtualSpaceBackfill(t, d, goose.DialectPostgres)
}

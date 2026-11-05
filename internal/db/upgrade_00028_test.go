package db

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/pressly/goose/v3"
)

// TestSpacesUpgrade00028 pins the 00028 upgrade path (add-spaces):
// a deployment with pre-existing projects and role tables migrates
// additively — every project stays ungrouped (NULL space_id, the root
// bucket), the new tables are empty and writable — and the migration
// rolls back cleanly (Down drops the tables, restores projects, and
// ungroups any assigned member first via the FK).
func TestSpacesUpgrade00028(t *testing.T) {
	path := filepath.Join(t.TempDir(), "t.sqlite3")
	d, err := Open(context.Background(), "sqlite://"+path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer d.Close()
	ctx := context.Background()
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate up: %v", err)
	}
	// Roll back to the pre-00028 world (down only the spaces migration).
	mfs, err := migrations()
	if err != nil {
		t.Fatalf("migrations fs: %v", err)
	}
	provider, err := goose.NewProvider(goose.DialectSQLite3, d.Write, mfs)
	if err != nil {
		t.Fatalf("goose provider: %v", err)
	}
	if _, err := provider.DownTo(ctx, 27); err != nil {
		t.Fatalf("down to 27: %v", err)
	}

	// Legacy world: projects exist, no spaces anywhere (a group + user
	// row too — the grant lanes FK to them).
	seed := []struct {
		q  string
		as []any
	}{
		{`INSERT INTO projects (id, name, created_at) VALUES ('p1', 'p1', 1)`, nil},
		{`INSERT INTO projects (id, name, created_at) VALUES ('p2', 'p2', 1)`, nil},
		{`INSERT INTO users (id, login, created_at) VALUES ('u1', 'legacy.user', 1)`, nil},
		{`INSERT INTO groups (id, name, description, created_at) VALUES ('g1', 'legacy', '', 1)`, nil},
	}
	for _, s := range seed {
		if _, err := d.Write.ExecContext(ctx, s.q, s.as...); err != nil {
			t.Fatalf("seed %q: %v", s.q, err)
		}
	}

	// Up: the spaces world applies over the legacy rows.
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("up: %v", err)
	}

	// Legacy projects stay ungrouped.
	for _, id := range []string{"p1", "p2"} {
		var sid any
		if err := d.Read.QueryRowContext(ctx, d.Rebind(
			`SELECT space_id FROM projects WHERE id = ?`), id).Scan(&sid); err != nil {
			t.Fatalf("project %s: %v", id, err)
		}
		if sid != nil {
			t.Fatalf("project %s became grouped by the migration: %v", id, sid)
		}
	}

	// The new surface is writable: space, membership, both grant lanes,
	// a settings row — the shapes the resolution reads.
	writes := []struct {
		q  string
		as []any
	}{
		{`INSERT INTO spaces (id, name, description, position, created_at) VALUES ('sp1', 'Payments', '', 0, 1)`, nil},
		{d.Rebind(`UPDATE projects SET space_id = ? WHERE id = 'p1'`), []any{"sp1"}},
		{`INSERT INTO group_space_roles (group_id, space_id, role, standing_filter, updated_at, updated_by)
		  VALUES ('g1', 'sp1', 'viewer', '', 1, 'admin')`, nil},
		{`INSERT INTO user_space_roles (user_id, space_id, role, standing_filter, updated_at, updated_by)
		  VALUES ('u1', 'sp1', 'maintainer', '', 1, 'admin')`, nil},
		{`INSERT INTO space_settings (space_id, key, value, updated_at, updated_by)
		  VALUES ('sp1', 'theme', '"dark"', 1, 'admin')`, nil},
	}
	for _, w := range writes {
		if _, err := d.Write.ExecContext(ctx, w.q, w.as...); err != nil {
			t.Fatalf("write %q: %v", w.q, err)
		}
	}

	// The role CHECK keeps the five-role vocabulary (u1 FK exists).
	if _, err := d.Write.ExecContext(ctx,
		`INSERT INTO user_space_roles (user_id, space_id, role, standing_filter, updated_at, updated_by)
		 VALUES ('u1', 'sp1', 'root', '', 1, 'admin')`); err == nil {
		t.Fatal("unknown role accepted by group/user_space_roles CHECK")
	}

	// Down: the migration rolls back — assigned member ungroups, tables
	// drop, projects survive intact.
	if _, err := provider.DownTo(ctx, 27); err != nil {
		t.Fatalf("down to 27 (second): %v", err)
	}
	var n int
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM projects`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("projects lost in down-migration: %d", n)
	}
	for _, table := range []string{"spaces", "group_space_roles", "user_space_roles", "space_settings"} {
		if _, err := d.Read.QueryContext(ctx, `SELECT 1 FROM `+table+` LIMIT 1`); err == nil {
			t.Fatalf("table %s survived the down-migration", table)
		}
	}
}

package db

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/pressly/goose/v3"
)

// TestRequirementSourcesUpgrade00025 pins the 00025 upgrade path (the
// add-settings-ux G1-G4 discipline seam): a deployment with legacy
// requirement_config rows migrates to the named-sources world with
// BIT-IDENTICAL extraction semantics per project —
//
//   - every legacy config row becomes ONE project source named
//     'requirement' carrying the row's fields;
//   - the implicit default (absent row = label+link 'requirement')
//     becomes an explicit global 'requirement' source, seeded ONCE (only
//     because projects exist);
//   - every project that HAD a config row gets a hide of that global
//     default (its extraction was exactly its row's, never row+default);
//   - a project with NO row inherits exactly the global default — same
//     single-source world as before the upgrade.
func TestRequirementSourcesUpgrade00025(t *testing.T) {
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
	// Roll back to the pre-00025 world (down only the sources migration).
	mfs, err := migrations()
	if err != nil {
		t.Fatalf("migrations fs: %v", err)
	}
	provider, err := goose.NewProvider(goose.DialectSQLite3, d.Write, mfs)
	if err != nil {
		t.Fatalf("goose provider: %v", err)
	}
	if _, err := provider.DownTo(ctx, 24); err != nil {
		t.Fatalf("down to 24: %v", err)
	}

	// Legacy world: two projects. 'custom' has an explicit config row
	// (pattern + template); 'defaulted' relies on the implicit default.
	ins := RebindForTest(d, `INSERT INTO projects (id, name, created_at) VALUES (?, ?, 1)`)
	for _, p := range []string{"custom", "defaulted"} {
		if _, err := d.Write.ExecContext(ctx, ins, p, p); err != nil {
			t.Fatalf("seed project %s: %v", p, err)
		}
	}
	if _, err := d.Write.ExecContext(ctx, RebindForTest(d, `
		INSERT INTO requirement_config (project_id, label_name, link_type, key_pattern, url_template, updated_at, updated_by)
		VALUES ('custom', 'story', '', 'S(\d+)', 'https://x/{g1}', 42, 'op')`)); err != nil {
		t.Fatalf("seed legacy config: %v", err)
	}

	// The upgrade itself.
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate up (upgrade): %v", err)
	}

	// The legacy table is gone; the named-sources world took over.
	var one int
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='requirement_config'`).Scan(&one); err != nil {
		t.Fatalf("sqlite_master: %v", err)
	}
	if one != 0 {
		t.Fatal("requirement_config must be dropped")
	}

	// 'custom' carries its row as ONE project source, fields verbatim.
	var label, linkType, pat, urlTpl string
	var enabled int
	if err := d.Read.QueryRowContext(ctx, `
		SELECT label_name, link_type, key_pattern, url_template, enabled
		FROM requirement_sources WHERE project_id = 'custom'`).Scan(&label, &linkType, &pat, &urlTpl, &enabled); err != nil {
		t.Fatalf("custom source: %v", err)
	}
	if label != "story" || linkType != "" || pat != `S(\d+)` || urlTpl != "https://x/{g1}" || enabled != 1 {
		t.Fatalf("custom source fields: %q %q %q %q %d", label, linkType, pat, urlTpl, enabled)
	}
	// ...and its hide of the global default (single-source parity).
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM requirement_source_hides h JOIN requirement_sources s ON s.id = h.source_id
		 WHERE h.project_id = 'custom' AND s.project_id = '' AND s.name = 'requirement'`).Scan(&one); err != nil {
		t.Fatalf("custom hide: %v", err)
	}
	if one != 1 {
		t.Fatal("custom must hide the seeded global default (row semantics, not row+default)")
	}

	// The implicit default became explicit ONCE, on the global plane.
	if err := d.Read.QueryRowContext(ctx, `
		SELECT label_name, link_type, key_pattern FROM requirement_sources
		WHERE project_id = '' AND name = 'requirement'`).Scan(&label, &linkType, &pat); err != nil {
		t.Fatalf("global default: %v", err)
	}
	if label != "requirement" || linkType != "requirement" || pat != "" {
		t.Fatalf("global default fields: %q %q %q", label, linkType, pat)
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM requirement_sources WHERE project_id = ''`).Scan(&one); err != nil {
		t.Fatalf("global count: %v", err)
	}
	if one != 1 {
		t.Fatalf("exactly one seeded global, got %d", one)
	}

	// 'defaulted' (no row) inherits exactly the global default — no hide,
	// no project source: the same single-source world as pre-upgrade.
	if err := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM requirement_sources WHERE project_id = 'defaulted'`).Scan(&one); err != nil || one != 0 {
		t.Fatalf("defaulted project sources: %v (%d)", err, one)
	}
	if err := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM requirement_source_hides WHERE project_id = 'defaulted'`).Scan(&one); err != nil || one != 0 {
		t.Fatalf("defaulted hides: %v (%d)", err, one)
	}

	// The 00025 Down reverses to a workable legacy world: the project
	// 'requirement' source returns as a config row; the global plane and
	// the hides do not survive.
	if _, err := provider.DownTo(ctx, 24); err != nil {
		t.Fatalf("down to 24 (reverse): %v", err)
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT label_name, key_pattern FROM requirement_config WHERE project_id = 'custom'`).Scan(&label, &pat); err != nil {
		t.Fatalf("down-migrated config row: %v", err)
	}
	if label != "story" || pat != `S(\d+)` {
		t.Fatalf("down-migrated fields: %q %q", label, pat)
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='requirement_sources'`).Scan(&one); err != nil || one != 0 {
		t.Fatalf("sources table must be dropped on downgrade: %v (%d)", err, one)
	}
}

// TestRequirementSourcesFreshInstall00025 pins G4's other half: a FRESH
// install (no projects at migration time) seeds NOTHING — every project
// starts default-empty and extraction never runs silently.
func TestRequirementSourcesFreshInstall00025(t *testing.T) {
	path := filepath.Join(t.TempDir(), "t.sqlite3")
	d, err := Open(context.Background(), "sqlite://"+path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer d.Close()
	if err := d.Migrate(context.Background()); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	var one int
	if err := d.Read.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM requirement_sources`).Scan(&one); err != nil {
		t.Fatalf("count: %v", err)
	}
	if one != 0 {
		t.Fatalf("fresh install must seed no sources, got %d", one)
	}
}

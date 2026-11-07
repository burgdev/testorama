package db

import (
	"context"
	"path/filepath"
	"testing"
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
// TestRequirementSourcesUpgrade00025 was RETIRED by the orgs-tenancy
// schema collapse (the base-migration refresh, alpha drop-DB policy:
// "no migration, just drop all DBs and create new"): the legacy
// requirement_config upgrade path it pinned no longer exists — 00025
// now creates requirement_sources empty in its final shape, and there
// is no legacy world to upgrade from. The fresh-install law (no seeds)
// is pinned below and carried into the new schema.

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

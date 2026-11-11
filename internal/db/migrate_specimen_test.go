package db

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// TestMigrateSpecimenCopy applies pending migrations to a COPY of the
// owner-specimen DB (env-gated evidence tool, fix-db-bloat-and-storage-view):
// TESTORAMA_SPECIMEN_COPY=<db path>. Never pointed at the live demo DB.
func TestMigrateSpecimenCopy(t *testing.T) {
	path := os.Getenv("TESTORAMA_SPECIMEN_COPY")
	if path == "" {
		t.Skip("set TESTORAMA_SPECIMEN_COPY=<db copy path>")
	}
	ctx := context.Background()
	d, err := Open(ctx, "sqlite://"+filepath.Clean(path))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if err := d.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	var mode int
	if err := d.Read.QueryRowContext(ctx, `PRAGMA auto_vacuum`).Scan(&mode); err != nil {
		t.Fatal(err)
	}
	var pages, ps int64
	_ = d.Read.QueryRowContext(ctx, `PRAGMA page_count`).Scan(&pages)
	_ = d.Read.QueryRowContext(ctx, `PRAGMA page_size`).Scan(&ps)
	fmt.Printf("specimen copy migrated: auto_vacuum=%d, page_count*page_size=%.1f MiB\n",
		mode, float64(pages*ps)/1048576.0)
}

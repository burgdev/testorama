package blobledger

// anycold_test.go — the pins of the look for cold rows (openspec
// fix-micro-2026-12-25-blobledger-sql-param): it answers for each table's
// cold rows, and it stays on the partial indexes on Postgres whatever the
// plan cache settles on.

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/db"
)

func TestAnyCold(t *testing.T) {
	t.Parallel()
	anyColdPin(t, openLedgerDB(t))
}

// anyColdPin walks the answer over either engine: hot rows alone are not
// cold, and a cold row in either table is.
func anyColdPin(t *testing.T, d *db.DB) {
	t.Helper()
	ctx := context.Background()
	// One connection with the foreign keys off: the pack row needs no run.
	c, err := d.Write.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	off, on := `PRAGMA foreign_keys = OFF`, `PRAGMA foreign_keys = ON`
	if d.Dialect == db.DialectPostgres {
		off, on = `SET session_replication_role = replica`, `SET session_replication_role = origin`
	}
	exec := func(q string) {
		t.Helper()
		if _, err := c.ExecContext(ctx, d.Rebind(q)); err != nil {
			t.Fatal(err)
		}
	}
	defer func() {
		exec(on)
		_ = c.Close()
	}()
	want := func(state string, cold bool) {
		t.Helper()
		got, err := AnyCold(ctx, c)
		if err != nil {
			t.Fatal(err)
		}
		if got != cold {
			t.Errorf("%s: AnyCold = %v, want %v", state, got, cold)
		}
	}
	setBlob := func(place string) {
		t.Helper()
		if _, err := SetPlace(ctx, c, d.Rebind, "org1", "h", place, 2); err != nil {
			t.Fatal(err)
		}
	}
	exec(off)

	want("no rows", false)
	exec(`INSERT INTO orgs (id, slug, name, created_at) VALUES ('org1', 'org1', 'org1', 1)`)
	if err := Ref(ctx, c, d.Rebind, "org1", "h", 10, 4, 1); err != nil {
		t.Fatal(err)
	}
	exec(`INSERT INTO raw_packs (id, org_id, project_id, testrun_id, storage_key, sha256, size, members, created_at)
		VALUES ('pack1', 'org1', 'p', 'r', 'k', 's', 1, 1, 1)`)
	want("hot rows alone", false)
	setBlob(PlaceCold)
	want("a cold blob", true)
	setBlob(PlaceHot)
	want("the blob hot again", false)
	exec(`UPDATE raw_packs SET place = 'cold' WHERE id = 'pack1'`)
	want("a cold pack", true)
}

// oneStatement records the statement a single-row read sends.
type oneStatement struct {
	Querier
	query string
	args  []any
}

func (o *oneStatement) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	o.query, o.args = query, args
	return o.Querier.QueryRowContext(ctx, query, args...)
}

// anyColdPlanPin holds AnyCold's statement to both partial indexes under
// Postgres's generic plan, which a bound place cannot use.
func anyColdPlanPin(t *testing.T, d *db.DB) {
	t.Helper()
	ctx := context.Background()
	c, err := d.Write.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	rec := &oneStatement{Querier: c}
	if _, err := AnyCold(ctx, rec); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`SET plan_cache_mode = force_generic_plan`,
		`SET enable_seqscan = off`, // the tables are empty: a seq scan would win on cost
		`PREPARE any_cold AS ` + rec.query,
	} {
		if _, err := c.ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	execute := `EXPLAIN EXECUTE any_cold`
	if len(rec.args) > 0 { // a bound form must red on its plan, not on the arity
		quoted := make([]string, len(rec.args))
		for i, a := range rec.args {
			quoted[i] = fmt.Sprintf("'%v'", a)
		}
		execute += "(" + strings.Join(quoted, ", ") + ")"
	}
	rows, err := c.QueryContext(ctx, execute)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var plan strings.Builder
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			t.Fatal(err)
		}
		plan.WriteString(line + "\n")
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	for _, index := range []string{"ix_blobs_cold", "ix_raw_packs_cold"} {
		if !strings.Contains(plan.String(), index) {
			t.Errorf("the generic plan does not use %s:\n%s", index, plan.String())
		}
	}
}

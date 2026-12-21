package db_test

// upgrade_00065_test.go — the project repository pair's migration pins
// (openspec add-project-git-link, design §2, P10): the two columns on
// `projects` with NOT NULL DEFAULT '' on BOTH engines, the provider CHECK
// and the cross-column pair-law CHECK live at the database (they refuse a
// provider outside the two and a half pair by themselves), every
// pre-existing row reads ('', ''), and Down drops exactly the two columns;
// the house's up/down/up cycle (TestMigrationUpDownUpCycle) covers the
// chain. The Postgres half takes the embedded container (skips without
// docker; CI's R10 guard keeps the skip honest); the SQLite leg carries
// the laws.

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/pressly/goose/v3"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/burgdev/testorama/internal/db"
)

// TestUpgrade00065Shape pins the two columns, their defaults and their
// CHECKs on a fully migrated SQLite database, the (”, ”) read on a
// seeded row, and the Down round trip.
func TestUpgrade00065Shape(t *testing.T) {
	d, provider := newMigratedDB(t)
	ctx := context.Background()

	// The two columns, every one NOT NULL, in the design's order.
	rows, err := d.Read.QueryContext(ctx, `SELECT name, "notnull", type, COALESCE(dflt_value, '') FROM pragma_table_info('projects') WHERE name LIKE 'repo_%'`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var cols []string
	for rows.Next() {
		var name, typ, dflt string
		var notNull int
		if err := rows.Scan(&name, &notNull, &typ, &dflt); err != nil {
			t.Fatal(err)
		}
		if notNull != 1 {
			t.Errorf("column %s is nullable", name)
		}
		if dflt != "''" {
			t.Errorf("column %s default = %q, want ''", name, dflt)
		}
		cols = append(cols, name+" "+typ)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	want := []string{"repo_url TEXT", "repo_provider TEXT"}
	if len(cols) != len(want) {
		t.Fatalf("columns = %v, want %v (P10: the pair, nothing else)", cols, want)
	}
	for i := range want {
		if cols[i] != want[i] {
			t.Errorf("column %d = %q, want %q", i, cols[i], want[i])
		}
	}

	// The CHECKs are live at the database: the provider CHECK refuses
	// 'gitea'; the pair law refuses a half pair (an address without a
	// provider, and the reverse). The probes ride a SEEDED row: the fresh
	// schema carries none (a WHERE over an empty projects matches nothing
	// and would silently "pass").
	if _, err := d.Write.ExecContext(ctx,
		`INSERT INTO projects (id, name, created_at) VALUES ('pro_gitlinkprobe', 'git link probe', 1)`); err != nil {
		t.Fatal(err)
	}
	const probeWhere = ` WHERE id = 'pro_gitlinkprobe'`
	if _, err := d.Write.ExecContext(ctx,
		`UPDATE projects SET repo_provider = 'gitea'`+probeWhere); err == nil {
		t.Fatal("the provider CHECK did not refuse 'gitea' (M10b)")
	}
	if _, err := d.Write.ExecContext(ctx,
		`UPDATE projects SET repo_url = 'https://git.example.com/team/tool'`+probeWhere); err == nil {
		t.Fatal("the pair law did not refuse an address without a provider (M10b)")
	}
	if _, err := d.Write.ExecContext(ctx,
		`UPDATE projects SET repo_provider = 'gitlab'`+probeWhere); err == nil {
		t.Fatal("the pair law did not refuse a provider without an address (M10b)")
	}

	// The pair itself stores, and an existing row reads ('', '') before
	// any write (nothing rewritten by the migration).
	id := "pro_gitlinkprobe"
	var url, prov string
	if err := d.Read.QueryRowContext(ctx, `SELECT repo_url, repo_provider FROM projects WHERE id = ?`, id).Scan(&url, &prov); err != nil {
		t.Fatal(err)
	}
	if url != "" || prov != "" {
		t.Fatalf("a pre-existing row reads (%q, %q), want ('', '')", url, prov)
	}
	if _, err := d.Write.ExecContext(ctx,
		`UPDATE projects SET repo_url = 'https://git.example.com/team/tool', repo_provider = 'gitlab' WHERE id = ?`, id); err != nil {
		t.Fatalf("the stored pair refused: %v", err)
	}

	// Down drops exactly the two columns; Up restores them.
	if _, err := provider.DownTo(ctx, 64); err != nil {
		t.Fatalf("down to 64: %v", err)
	}
	for _, col := range []string{"repo_url", "repo_provider"} {
		var n int
		if err := d.Read.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM pragma_table_info('projects') WHERE name = ?`, col).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Fatalf("Down left the %s column behind", col)
		}
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("re-up: %v", err)
	}
	var n int
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM pragma_table_info('projects') WHERE name LIKE 'repo_%'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("re-Up restored %d repo columns, want 2", n)
	}
}

// TestUpgrade00065Postgres is the Postgres half: the same shape under
// information_schema, the CHECKs refusing a foreign provider and a half
// pair, the (”, ”) read and the Down round trip.
func TestUpgrade00065Postgres(t *testing.T) {
	ctx := context.Background()
	c, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("testorama"),
		postgres.WithUsername("testorama"),
		postgres.WithPassword("testorama"),
	)
	if err != nil {
		t.Skipf("docker/Postgres unavailable — 00065 Postgres pins skipped (SQLite suite covers the DDL): %v", err)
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
	t.Cleanup(func() { _ = d.Close() })
	pgFS, err := db.MigrationsFS(db.DialectPostgres)
	if err != nil {
		t.Fatal(err)
	}
	provider, err := goose.NewProvider(goose.DialectPostgres, d.Write, pgFS)
	if err != nil {
		t.Fatalf("provider: %v", err)
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("migrate up: %v", err)
	}

	// The two columns: names, types, defaults, nullability.
	rows, err := d.Read.QueryContext(ctx, `
		SELECT column_name, data_type, column_default, is_nullable
		FROM information_schema.columns
		WHERE table_name = 'projects' AND column_name LIKE 'repo_%'
		ORDER BY ordinal_position`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	type col struct {
		name, typ, dflt, nullable string
	}
	var got []col
	for rows.Next() {
		var c col
		if err := rows.Scan(&c.name, &c.typ, &c.dflt, &c.nullable); err != nil {
			t.Fatal(err)
		}
		got = append(got, c)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].name != "repo_url" || got[1].name != "repo_provider" {
		t.Fatalf("columns = %+v, want [repo_url repo_provider] (P10: M10a reds a missing column)", got)
	}
	for _, c := range got {
		if c.nullable != "NO" {
			t.Errorf("column %s is nullable", c.name)
		}
		if !strings.Contains(c.dflt, "''") {
			t.Errorf("column %s default = %q, want ''", c.name, c.dflt)
		}
	}

	// The CHECKs live: 'gitea' and both half pairs refuse. The probes
	// ride a seeded row: the fresh schema carries none (a WHERE over an
	// empty projects matches nothing and would silently "pass").
	if _, err := d.Write.ExecContext(ctx,
		`INSERT INTO projects (id, name, created_at) VALUES ('pro_pglinkprobe', 'git link probe', 1)`); err != nil {
		t.Fatal(err)
	}
	id := "pro_pglinkprobe"
	var url, prov string
	if err := d.Read.QueryRowContext(ctx, `SELECT repo_url, repo_provider FROM projects WHERE id = $1`, id).Scan(&url, &prov); err != nil {
		t.Fatal(err)
	}
	if url != "" || prov != "" {
		t.Fatalf("a pre-existing row reads (%q, %q), want ('', '')", url, prov)
	}
	for name, stmt := range map[string]string{
		"provider CHECK (gitea)":   `UPDATE projects SET repo_provider = 'gitea' WHERE id = $1`,
		"pair law (url only)":      `UPDATE projects SET repo_url = 'https://git.example.com/t/r' WHERE id = $1`,
		"pair law (provider only)": `UPDATE projects SET repo_provider = 'gitlab' WHERE id = $1`,
	} {
		if _, err := d.Write.ExecContext(ctx, stmt, id); err == nil {
			t.Errorf("Postgres: %s did not refuse (M10b)", name)
		}
	}
	if _, err := d.Write.ExecContext(ctx,
		`UPDATE projects SET repo_url = 'https://git.example.com/team/tool', repo_provider = 'gitlab' WHERE id = $1`, id); err != nil {
		t.Fatalf("the stored pair refused: %v", err)
	}

	if _, err := provider.DownTo(ctx, 64); err != nil {
		t.Fatalf("down to 64: %v", err)
	}
	rows, err = d.Read.QueryContext(ctx, `
		SELECT COUNT(*) FROM information_schema.columns
		WHERE table_name = 'projects' AND column_name LIKE 'repo_%'`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var left int
	for rows.Next() {
		if err := rows.Scan(&left); err != nil {
			t.Fatal(err)
		}
	}
	if left != 0 {
		t.Fatalf("Postgres Down left %d repo column(s) behind", left)
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("re-up: %v", err)
	}
}

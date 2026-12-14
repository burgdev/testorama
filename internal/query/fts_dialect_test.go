package query

// fts_dialect_test.go — the PG-4 dialect divergence, pinned per
// backend (fix-ledger-go item 2; fable block-5 §PG-4): `message~=`
// (and every dictionary-FTS field) compiles to FTS5 token-PREFIX
// matching on SQLite and ILIKE substring on Postgres — same data,
// same query, different answers (verified on the twins:
// message~="tion" → PG 50 hits, SQLite 0). Aligning the two is a
// semantics DECISION the spec has not made, so the honest-cheap
// contract (the ledger's ruling) is this file + the reference doc:
// each backend pins its DOCUMENTED behavior, the doc says the
// divergence out loud, and the portable subset (whole words) is
// pinned to agree on both. The rows are identical on both lanes —
// only the expectations move with the dialect.
import (
	"context"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/burgdev/testorama/internal/db"
)

// ftsDialectSeed rows: "assertion failed: expected 4" carries the
// mid-token substring "tion"; "Connection timeout after 30s" carries
// the case fold (TIMEOUT) and the tokenization trap ("conn timeout"
// is a valid FTS prefix AND but NOT a literal substring). The base
// project/run rows come from the caller (ftsSeedService on SQLite,
// inline inserts on the Postgres lane).
func ftsDialectSeed(t *testing.T, s *Service, project, run string) {
	t.Helper()
	ftsSeedResult(t, s, project, run, "res_a", "assertion failed: expected 4", "", 1)
	ftsSeedResult(t, s, project, run, "res_b", "Connection timeout after 30s", "", 2)
}

// ftsDialectList runs one filter over the seeded run and answers the
// matched ids.
func ftsDialectList(t *testing.T, s *Service, project, run, filter string) []string {
	t.Helper()
	page, aerr := s.ListResults(context.Background(), "", project, run,
		ListOpts{Filter: filter, Limit: 100})
	if aerr != nil {
		t.Fatalf("ListResults(%q): %d %s", filter, aerr.Status, aerr.Message)
	}
	ids := make([]string, 0, len(page.Items))
	for _, it := range page.Items {
		ids = append(ids, it.ID)
	}
	return ids
}

func ftsWant(t *testing.T, got, want []string, filter, dialect string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("[%s] %s = %v; want %v", dialect, filter, got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("[%s] %s = %v; want %v", dialect, filter, got, want)
		}
	}
}

// TestFtsDialectPinnedSQLite pins the DOCUMENTED SQLite behavior:
// tokens are word PREFIXES (FTS5, unicode61 case/diacritics-folding);
// a mid-token substring matches nothing.
func TestFtsDialectPinnedSQLite(t *testing.T) {
	t.Parallel()
	s := ftsSeedService(t, "ftsd", "run_d")
	ftsDialectSeed(t, s, "ftsd", "run_d")

	// The portable subset — whole words agree on every backend.
	ftsWant(t, ftsDialectList(t, s, "ftsd", "run_d", "message~=assertion"), []string{"res_a"}, "message~=assertion", "sqlite")
	// Word PREFIX (documented SQLite lane): "asser" → "assertion …".
	ftsWant(t, ftsDialectList(t, s, "ftsd", "run_d", "message~=asser"), []string{"res_a"}, "message~=asser", "sqlite")
	// Case folds (unicode61 tokenizer): uppercase term matches.
	ftsWant(t, ftsDialectList(t, s, "ftsd", "run_d", "message~=TIMEOUT"), []string{"res_b"}, "message~=TIMEOUT", "sqlite")
	// Multi-token terms AND as token prefixes: "conn" prefixes
	// "Connection", "timeout" is its own token.
	ftsWant(t, ftsDialectList(t, s, "ftsd", "run_d", "message~='conn timeout'"), []string{"res_b"}, "message~='conn timeout'", "sqlite")
	// The DIVERGENCE, SQLite side: a mid-token substring ("tion" inside
	// "assertion") matches NOTHING — FTS matches tokens, not bytes.
	ftsWant(t, ftsDialectList(t, s, "ftsd", "run_d", "message~=tion"), nil, "message~=tion", "sqlite")
	ftsWant(t, ftsDialectList(t, s, "ftsd", "run_d", "message~=nnection"), nil, "message~=nnection", "sqlite")
}

// TestFtsDialectPinnedPostgres pins the DOCUMENTED Postgres behavior
// on identical rows: the term is ONE case-insensitive literal
// SUBSTRING (ILIKE) — mid-token substrings match, and a multi-token
// term only matches when the whole phrase appears verbatim. Skips
// loudly when docker is unavailable (skipPostgresLane pattern).
func TestFtsDialectPinnedPostgres(t *testing.T) {
	ctx := context.Background()
	pgc, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("testorama"),
		postgres.WithUsername("testorama"),
		postgres.WithPassword("testorama"),
	)
	if err != nil {
		skipPostgresLane(t, "fts dialect pin", err)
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
	s := NewService(d, ExportOptions{})
	for _, base := range []string{
		`INSERT INTO projects (id, name, created_at) VALUES ('ftsd', 'ftsd', 1)`,
		`INSERT INTO testruns (id, project_id, external_ref, lifecycle, created_at, finished_at, verdict, cnt_failed, cnt_total)
			VALUES ('run_d', 'ftsd', 'ref', 'finished', 100, 200, 'failed', 1, 1)`,
	} {
		if _, err := d.Write.ExecContext(ctx, d.Rebind(base)); err != nil {
			t.Fatalf("seed base: %v", err)
		}
	}
	ftsDialectSeed(t, s, "ftsd", "run_d")

	// The portable subset — whole words agree on every backend.
	ftsWant(t, ftsDialectList(t, s, "ftsd", "run_d", "message~=assertion"), []string{"res_a"}, "message~=assertion", "postgres")
	// A prefix is also a substring: word prefixes match here too.
	ftsWant(t, ftsDialectList(t, s, "ftsd", "run_d", "message~=asser"), []string{"res_a"}, "message~=asser", "postgres")
	// Case-insensitive substring (ILIKE).
	ftsWant(t, ftsDialectList(t, s, "ftsd", "run_d", "message~=TIMEOUT"), []string{"res_b"}, "message~=TIMEOUT", "postgres")
	// The DIVERGENCE, PG side: mid-token substrings MATCH — "tion"
	// lives inside both "assertion" and "Connection" (SQLite pins
	// the same term to the honest empty).
	ftsWant(t, ftsDialectList(t, s, "ftsd", "run_d", "message~=tion"), []string{"res_a", "res_b"}, "message~=tion", "postgres")
	// The second divergence: a multi-token term is ONE literal phrase —
	// "conn timeout" is not a substring of "Connection timeout after
	// 30s", so PG answers the honest empty where SQLite matches.
	ftsWant(t, ftsDialectList(t, s, "ftsd", "run_d", "message~='conn timeout'"), nil, "message~='conn timeout'", "postgres")
}

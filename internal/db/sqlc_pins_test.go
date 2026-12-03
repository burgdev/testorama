// sqlc_pins_test.go — the committed-tree pins for the sqlc-generated
// code under internal/db/queries (openspec fix-sqlc-generate, R-S4).
//
// Two tests, three pins. Generated code is committed AND regenerated
// only through `just sqlc`; it is never edited by hand (a change goes
// to the query or the schema, then the recipe). Nothing else held the
// committed files to that truth: models.go was stale for weeks.
//
//   - TestSqlcSchemaListIsTheSQLiteView (binary-free, always runs):
//     sqlc.yaml's schema list IS db.MigrationsFS("sqlite")'s view, in
//     order. A migration added without its line generates no error
//     when no query reads its table, and sqlc diff is blind to it
//     (both sides lack the struct): the silent-stale class the change
//     exists to close. A new migration appends its line.
//   - TestSqlcGeneratedIsCurrent: (1) the orphan check, binary-free;
//     (2) sqlc diff on the committed tree, which skips with the
//     install line when the binary is absent locally and fails when CI
//     is set (CI installs the pinned sqlc).
package db_test

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/db"
	"go.yaml.in/yaml/v3"
)

// sqlcInstallLine is the one install line every skip/failure names.
// The pin lives in the justfile (`sqlc_version`, the _sqlc-check pin);
// a bump touches it, the sqlc tarball URL + sha256 both CI workflows
// install (.github/workflows/ci.yaml, release.yml), this constant AND
// the "sqlc v1.30.0" literals in the two messages below (they do not
// read it), and, through `just sqlc`, the regenerated code's
// "sqlc vX.Y.Z" header. Bump this with `sqlc_version`; the guard below
// compares the BINARY with that header and never reads this constant,
// so a miss here only stales the message text.
const sqlcInstallLine = "go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.30.0"

// sqlcVersionRe reads the version the generated code records on its
// header's "//   sqlc vX.Y.Z" line: the pin the generated output itself
// carries (every generated file's header names it).
var sqlcVersionRe = regexp.MustCompile(`(?m)^//   sqlc (v\d+\.\d+\.\d+)\s*$`)

// repoRoot is the module root: `go test` runs in the package directory
// (internal/db), so the root is two levels up, verified by go.mod.
func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("repo root: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("repo root %s: no go.mod (%v)", root, err)
	}
	return root
}

// sqlcConfig is the slice of sqlc.yaml's shape the list pin reads.
type sqlcConfig struct {
	SQL []struct {
		Engine string   `yaml:"engine"`
		Schema []string `yaml:"schema"`
	} `yaml:"sql"`
}

// TestSqlcSchemaListIsTheSQLiteView pins sqlc.yaml's schema list to
// dialectFS's SQLite view: every shared migration file and every
// .sqlite.sql twin, never a .postgres.sql twin, IN NAME ORDER, one
// "internal/db/migrations/<name>" line each (paths are relative to
// sqlc.yaml at the repo root). Never a glob: no single pattern admits
// the shared files and the .sqlite.sql twins while refusing the
// .postgres.sql twins (design R-S1), and a directory entry feeds the
// Postgres twins to the SQLite engine (the original bug).
func TestSqlcSchemaListIsTheSQLiteView(t *testing.T) {
	root := repoRoot(t)
	raw, err := os.ReadFile(filepath.Join(root, "sqlc.yaml")) //nolint:gosec // the repo's own sqlc.yaml at the module root; no untrusted input
	if err != nil {
		t.Fatalf("read sqlc.yaml: %v", err)
	}
	var cfg sqlcConfig
	if err := yaml.Unmarshal(raw, &cfg); err != nil {
		t.Fatalf("parse sqlc.yaml: %v", err)
	}
	if len(cfg.SQL) != 1 {
		t.Fatalf("sqlc.yaml: want exactly one sql entry, got %d", len(cfg.SQL))
	}
	if cfg.SQL[0].Engine != db.DialectSQLite {
		t.Fatalf("sqlc.yaml: sql[0].engine = %q, want %q", cfg.SQL[0].Engine, db.DialectSQLite)
	}
	got := cfg.SQL[0].Schema

	// The SQLite view: every *.sql entry of MigrationsFS("sqlite")'s
	// root ReadDir (dialectFS hides the other dialect's twins; ReadDir
	// yields name order). The embed FS is what the migration runner
	// sees, so it is the truth, not the directory on disk.
	migFS, err := db.MigrationsFS(db.DialectSQLite)
	if err != nil {
		t.Fatalf("migrations FS (%s): %v", db.DialectSQLite, err)
	}
	ents, err := fs.ReadDir(migFS, ".")
	if err != nil {
		t.Fatalf("read the migrations root: %v", err)
	}
	var want []string
	for _, e := range ents {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".sql") {
			continue
		}
		want = append(want, "internal/db/migrations/"+e.Name())
	}

	// Set differences first (each file named once, with its fix), then
	// order (only meaningful once the sets agree).
	gotSet := make(map[string]bool, len(got))
	for _, p := range got {
		gotSet[p] = true
	}
	wantSet := make(map[string]bool, len(want))
	for _, p := range want {
		wantSet[p] = true
	}
	setsEqual := true
	for _, w := range want {
		if !gotSet[w] {
			t.Errorf("sqlc.yaml's schema list lacks %s (the SQLite view has it): append it to sqlc.yaml's schema list", w)
			setsEqual = false
		}
	}
	for _, g := range got {
		if !wantSet[g] {
			t.Errorf("sqlc.yaml's schema list carries %s, which is not in the SQLite view (removed, or a .postgres.sql twin): delete the line", g)
			setsEqual = false
		}
	}
	if !setsEqual {
		return
	}
	for i := range want {
		if i >= len(got) || got[i] != want[i] {
			g := "<end of the list>"
			if i < len(got) {
				g = got[i]
			}
			t.Errorf("sqlc.yaml's schema list is out of order at [%d]: %s where the SQLite view has %s: write the list in name order", i, g, want[i])
			return
		}
	}
}

// TestSqlcGeneratedIsCurrent pins the committed generated files to what
// the pinned sqlc writes from the committed queries and schema, in the
// design's four steps: (1) the orphan check, binary-free, so it runs
// locally without sqlc (a stale orphan compiles and passes sqlc diff);
// (2) the binary: absent, fatal when CI is set, else skipped with the
// install line; (3) the version guard: the binary must be the version
// the generated code records (otherwise every file diffs on its
// "// sqlc vX" header and reads as drift); (4) sqlc diff, read-only,
// from the repo root: non-zero means a generated file is stale or
// hand-edited.
func TestSqlcGeneratedIsCurrent(t *testing.T) {
	root := repoRoot(t)
	queriesDir := filepath.Join(root, "internal", "db", "queries")

	// (1) Orphans, binary-free: every *.sql.go has its *.sql.
	generated, err := filepath.Glob(filepath.Join(queriesDir, "*.sql.go"))
	if err != nil {
		t.Fatalf("glob the generated files: %v", err)
	}
	for _, f := range generated {
		if query := strings.TrimSuffix(f, ".go"); !fileExists(query) {
			t.Errorf("sqlc: orphan %s (no %s); delete it or restore its query file", f, query)
		}
	}

	// (2) The binary.
	if _, err := exec.LookPath("sqlc"); err != nil {
		if os.Getenv("CI") != "" {
			t.Fatalf("sqlc: FAIL (sqlc v1.30.0 not installed; CI must install it: %s)", sqlcInstallLine)
		}
		t.Skipf("sqlc v1.30.0 not installed; install: %s", sqlcInstallLine)
	}

	// (3) The version guard, against the generated code's own header.
	ver, err := exec.Command("sqlc", "version").Output()
	if err != nil {
		t.Fatalf("sqlc version: %v", err)
	}
	have := strings.TrimSpace(string(ver))
	models, err := os.ReadFile(filepath.Join(queriesDir, "models.go")) //nolint:gosec // the repo's own generated models.go; no untrusted input
	if err != nil {
		t.Fatalf("read models.go: %v", err)
	}
	m := sqlcVersionRe.FindSubmatch(models)
	if m == nil {
		t.Fatalf("internal/db/queries/models.go: no \"//   sqlc vX.Y.Z\" header line found")
	}
	pin := string(m[1])
	if have != pin {
		if os.Getenv("CI") != "" {
			t.Fatalf("sqlc: found %s, the generated code records %s; CI must install the pinned version (go install github.com/sqlc-dev/sqlc/cmd/sqlc@%s)", have, pin, pin)
		}
		t.Skipf("sqlc: found %s, the generated code records %s (the pin); install: go install github.com/sqlc-dev/sqlc/cmd/sqlc@%s", have, pin, pin)
	}

	// (4) sqlc diff: read-only, from the repo root (sqlc.yaml's home).
	diff := exec.Command("sqlc", "diff")
	diff.Dir = root
	out, err := diff.CombinedOutput()
	if err != nil {
		t.Fatalf("sqlc diff: the committed generated code is stale or hand-edited (exit %v):\n%s\nchange the query or the schema, then just sqlc; never the generated file", err, out)
	}
}

// fileExists reports whether name is a regular file.
func fileExists(name string) bool {
	st, err := os.Stat(name)
	return err == nil && st.Mode().IsRegular()
}

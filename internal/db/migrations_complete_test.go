// migrations_complete_test.go — the migration-completeness guard
// (add-integration-hardening Tier 1, the requirements-missing-table bug
// class): a runtime query once hit a table the migrations never created
// because nothing tied "SQL strings in Go" to "CREATE TABLE in
// migrations/*.sql". This test is that tie: it extracts every statically
// referenced table name (FROM/JOIN/INTO/UPDATE/TABLE) from the Go
// sources, extracts every created table from the migration files, and
// fails on any reference with no creating migration — before the query
// can 500 in production. CTE names (WITH x AS (...)) are collected and
// excluded so subquery scaffolding doesn't read as a missing table.
//
// It is deliberately conservative in one direction only: a table that is
// created but never statically referenced is fine (dynamic/janitor use);
// a table that is referenced but never created is always a bug.
package db_test

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// sqlRefRe captures the table name in the static SQL shapes this
// codebase writes: FROM x / JOIN x / INTO x / UPDATE x / TABLE x. The
// keywords are matched CASE-SENSITIVELY (uppercase only): this repo's
// SQL convention is uppercase keywords, and a case-insensitive match
// drowns in English prose ("recovered from…", "typed into…"). The name
// must start lowercase (table names are snake_case; %s and (SELECT
// don't match, so dynamic fragments and subqueries are skipped).
var sqlRefRe = regexp.MustCompile(`(?s)\b(FROM|JOIN|INTO|UPDATE|TABLE)\s+([a-z_][a-z0-9_]*)`)

// cteNameRe finds CTE names so `FROM visible_cases` inside a WITH
// clause resolves to scaffolding, not a missing table (RECURSIVE
// included).
var cteNameRe = regexp.MustCompile(`(?s)(?:WITH(?:\s+RECURSIVE)?|,)\s+([a-z_][a-z0-9_]*)\s+AS\s*\(`)

// createTableRe finds created tables in the migration SQL. CREATE VIEW
// counts as a creation too (add-storage-v2): test_labels became a
// compatibility VIEW over the labels dictionary — a reference the
// scanner finds is served by a creation, whichever shape it takes.
// CREATE VIRTUAL TABLE counts as well (add-message-search): the FTS5
// external-content tables are real tables the Go SQL references.
var createTableRe = regexp.MustCompile(`(?is)CREATE\s+(?:VIRTUAL\s+)?(?:TABLE|VIEW)\s+(?:IF\s+NOT\s+EXISTS\s+)?([a-z_][a-z0-9_]*)`)

// runtimeCreated tables are created outside the migration files — by the
// goose migration runner itself — and are therefore exempt.
var runtimeCreated = map[string]bool{
	"goose_db_version": true, // goose's own bookkeeping table
}

// systemCatalogs are database-engine catalogs, not schema tables — the
// DB-bytes probe reads them (add-storage-analytics-retention A7: the
// Postgres whole-DB size sums pg_total_relation_size over the
// pg_class × pg_namespace catalog join). They can never have a
// migration CREATE TABLE.
var systemCatalogs = map[string]bool{
	"pg_class":     true,
	"pg_namespace": true,
	// the orgs delete-refusal catalog walk (add-orgs-tenancy slice 3 fix):
	// counts org-stamped tables via the ENGINE's own catalogs at runtime -
	// SQLite reads sqlite_master, Postgres information_schema + the
	// pragma views. Never a migration CREATE TABLE.
	"sqlite_master": true,
	// the serverless SSE bridge reads the trigger catalog to detect its LISTEN/NOTIFY wiring (add-serverless-deploy) - engine catalog, never a migration table
	"pg_trigger":              true,
	"information_schema":      true,
	"table_constraints":       true,
	"key_column_usage":        true,
	"table_privileges":        true,
	"referential_constraints": true,
}

// manuallyResolvedCTEs names CTEs whose definition lives in a different
// Go string fragment than their use (composed queries); the scanner
// can't see the join, so the resolution is recorded here with its site.
var manuallyResolvedCTEs = map[string]string{
	"n":   "internal/query: the dialect now() CTE (fields.go composes it)",
	"top": "internal/query/service.go:489 — Sprintf-composed WITH %stop AS (…) CTE",
}

// proseFalsePositives are English words the reference scan can lift out
// of doc strings when prose carries an uppercase SQL keyword ("merge
// INTO that defect" in an OpenAPI summary — the defect-view-v2 texts);
// no table can ever be named one of these, so the gate keeps its teeth
// while the prose stays readable.
var proseFalsePositives = map[string]bool{
	"that": true,
	"the":  true,
	"this": true,
}

// stripGoComments removes //… and /*…*/ spans while preserving string
// and raw-string contents, so SQL inside backticks survives but
// uppercase English keywords in comments ("the UPDATE alone would…")
// don't reach the reference scan. Comments become spaces (offsets and
// line numbers stay stable).
func stripGoComments(src string) string {
	var b strings.Builder
	b.Grow(len(src))
	i, n := 0, len(src)
	for i < n {
		switch c := src[i]; {
		case c == '/' && i+1 < n && src[i+1] == '/':
			j := strings.IndexByte(src[i:], '\n')
			if j < 0 {
				j = n - i
			}
			b.WriteString(strings.Repeat(" ", j))
			i += j
		case c == '/' && i+1 < n && src[i+1] == '*':
			j := strings.Index(src[i+2:], "*/")
			end := n
			if j >= 0 {
				end = i + 2 + j + 2
			}
			b.WriteString(strings.Map(func(r rune) rune {
				if r == '\n' {
					return '\n'
				}
				return ' '
			}, src[i:end]))
			i = end
		case c == '"' || c == '`':
			quote := c
			j := i + 1
			for j < n && src[j] != quote {
				if quote == '"' && src[j] == '\\' && j+1 < n {
					j++
				}
				j++
			}
			if j < n {
				j++ // closing quote
			}
			b.WriteString(src[i:j])
			i = j
		default:
			b.WriteByte(c)
			i++
		}
	}
	return b.String()
}

// refKeywordAliases lets a name referenced via UPDATE also satisfy the
// check against any creation (creations don't carry a verb).
func TestMigrationsCoverAllStaticallyReferencedTables(t *testing.T) {
	repoRoot := findRepoRoot(t)

	created := map[string]bool{} // table -> created by a migration
	migDir := filepath.Join(repoRoot, "internal", "db", "migrations")
	ents, err := os.ReadDir(migDir)
	if err != nil {
		t.Fatalf("read migrations dir: %v", err)
	}
	migFiles := 0
	for _, e := range ents {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".sql") {
			continue
		}
		migFiles++
		raw, rerr := os.ReadFile(filepath.Join(migDir, e.Name())) //nolint:gosec // G304: the test's own repository: migDir the package's migrations directory and e.Name() an entry ReadDir listed from it (fix-lint-gosec, R-LG-4)
		if rerr != nil {
			t.Fatalf("read migration %s: %v", e.Name(), rerr)
		}
		for _, m := range createTableRe.FindAllStringSubmatch(string(raw), -1) {
			created[strings.ToLower(m[1])] = true
		}
	}
	if migFiles == 0 || len(created) < 20 {
		t.Fatalf("migration scan found %d files / %d tables — the parser is broken", migFiles, len(created))
	}

	referenced := map[string]string{} // table -> first reference (file:line)
	ctes := map[string]bool{}
	// Walk the Go sources that own the SQL: internal/, cmd/, sdk/,
	// plugins/ — skipping tests (they may hand-roll scaffolding) and
	// generated/vendor trees.
	roots := []string{"internal", "cmd", "sdk", "plugins"}
	for _, root := range roots {
		base := filepath.Join(repoRoot, root)
		if _, err := os.Stat(base); err != nil {
			continue
		}
		err := filepath.WalkDir(base, func(path string, d os.DirEntry, werr error) error {
			if werr != nil || d.IsDir() {
				return werr
			}
			if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			raw, rerr := os.ReadFile(path) //nolint:gosec // G122: the walk is the test's own WalkDir over this package's sources, which no network client writes; G304: path is the walk's own path (fix-lint-gosec, R-LG-4, R-LG-5)
			if rerr != nil {
				return rerr
			}
			src := stripGoComments(string(raw))
			rel, _ := filepath.Rel(repoRoot, path)
			for _, m := range cteNameRe.FindAllStringSubmatch(src, -1) {
				ctes[strings.ToLower(m[1])] = true
			}
			for _, m := range sqlRefRe.FindAllStringSubmatchIndex(src, -1) {
				name := strings.ToLower(src[m[4]:m[5]])
				// Dynamic Sprintf aliases ("JOIN g%d …") capture the literal
				// prefix before the % — skip names that run straight into a
				// format verb.
				if m[5] < len(src) && src[m[5]] == '%' {
					continue
				}
				if _, dup := referenced[name]; !dup {
					line := 1 + strings.Count(src[:m[0]], "\n")
					referenced[name] = fmtRef(rel, line)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatalf("walk %s: %v", root, err)
		}
	}
	if len(referenced) < 20 {
		t.Fatalf("reference scan found %d tables — the extractor is broken", len(referenced))
	}

	var missing []string
	for name, ref := range referenced {
		if created[name] || ctes[name] || runtimeCreated[name] || systemCatalogs[name] || proseFalsePositives[name] {
			continue
		}
		if _, ok := manuallyResolvedCTEs[name]; ok {
			continue
		}
		missing = append(missing, name+" (first ref "+ref+")")
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		t.Errorf("%d statically referenced tables have no CREATE TABLE in internal/db/migrations — the requirements-missing-table class:\n  %s",
			len(missing), strings.Join(missing, "\n  "))
	}
	t.Logf("migration completeness: %d created, %d statically referenced, %d CTE scaffolds, 0 missing",
		len(created), len(referenced), len(ctes))
}

func fmtRef(rel string, line int) string {
	return rel + ":" + strconv.Itoa(line)
}

func findRepoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 6; i++ {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		dir = filepath.Dir(dir)
	}
	t.Fatal("go.mod not found above the test dir")
	return ""
}

package main

// pipe_grep_test.go — NO GATE ASKS A PIPE INTO `grep -q` (openspec
// fix-micro-2026-12-29-docs-and-gates, item 9; the token lint's class,
// token_lint_test.go). Under `pipefail` grep leaves at its match, the writer
// may die of SIGPIPE, and a match reads as a miss. In the org-scope lint the
// marker and the predicate reads then refuse a statement that carries them.
// (The view filter reads the statement while it is still one encoded line,
// so grep takes all of it first: changed with the others, staged by none.)
//
// THE NAMED MUTANTS: the marker read or the predicate read back in its pipe
// form reds its cell and the source cell; any other read of the three
// scripts back in pipe form reds the source cell.

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const orgScopeScript = "../../scripts/check-org-scope.sh"

// TestOrgScopeLintReadsAStatementLargerThanAPipe runs the lint over a
// scratch tree whose one view is larger than a pipe's buffer and carries its
// answer in its first lines: the pipe form misses it every time.
func TestOrgScopeLintReadsAStatementLargerThanAPipe(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skipf("bash is not on PATH (%v)", err)
	}
	script, err := os.ReadFile(orgScopeScript)
	if err != nil {
		t.Fatalf("the script is gone: %v", err)
	}
	rest := "  AND name <> '" + strings.Repeat("x", 256<<10) + "';\n"
	for _, cell := range []struct {
		name, head string
		passes     bool
	}{
		{"a predicate in the first lines", "CREATE VIEW v AS\nSELECT name FROM things\nWHERE org_id = 'a'\n", true},
		{"a marker in the first lines", "-- tenancy: global — the scratch view\nCREATE VIEW v AS\nSELECT name FROM things\nWHERE 1 = 1\n", true},
		{"neither", "CREATE VIEW v AS\nSELECT name FROM things\nWHERE 1 = 1\n", false},
	} {
		t.Run(cell.name, func(t *testing.T) {
			root := t.TempDir()
			for name, body := range map[string]string{
				"scripts/check-org-scope.sh":              string(script),
				"internal/db/migrations/00001_things.sql": "CREATE TABLE things (\n    org_id TEXT NOT NULL,\n    name TEXT\n);\n" + cell.head + rest,
			} {
				path := filepath.Join(root, name)
				if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			out, err := exec.Command(bash, filepath.Join(root, "scripts", "check-org-scope.sh")).CombinedOutput() //nolint:gosec // G204: the repository's own script, copied into the test's scratch tree
			if (err == nil) != cell.passes {
				t.Fatalf("the lint passed = %v, want %v: %v\n%.600s", err == nil, cell.passes, err, out)
			}
		})
	}
}

// TestGateScriptsPipeNothingIntoQuietGrep reads the three scripts the race
// was found in.
func TestGateScriptsPipeNothingIntoQuietGrep(t *testing.T) {
	piped := regexp.MustCompile(`\|\s*grep\s+-[A-Za-z]*q`)
	for _, path := range []string{orgScopeScript, "../../scripts/verify-release.sh", "../../scripts/ci/helm-chart.sh"} {
		for _, line := range strings.Split(readText(t, path), "\n") {
			if !strings.HasPrefix(strings.TrimSpace(line), "#") && piped.MatchString(line) {
				t.Errorf("%s: a pipe into grep -q (ask with a here-string): %s", path, strings.TrimSpace(line))
			}
		}
	}
}

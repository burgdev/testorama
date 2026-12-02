package query

// props_cast_lint_test.go — the anti-CAST lint promised by the round-1
// B3-01 fix text and delivered with B3R2-01 (fable Block 3 round 2):
// stored property TEXT is never cast at read time. The query-time cast
// was wrong on both dialects (SQLite coerces junk to 0 and returns the
// wrong rows; Postgres raises 22P02 as an opaque 500), and its last
// surviving instance — the live finisher's heartbeat predicate —
// overflowed Postgres int4 (a 13-digit ms timestamp), so live testRuns
// never timed out on Postgres. Numeric reads go through the WRITE-TIME
// projection (testrun_properties.num_value, maintained by every writer
// via model.PropNumProjection); text reads compare the stored text
// verbatim. This gate fails `just check` on any property-text cast in
// non-test Go code, in any package (the finisher was outside this one).

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// propTextCast matches the property-text cast under any table alias
// (p.value, tp.value, props.value — testrun_properties.value is THE
// property-text column), across line breaks inside the raw SQL string
// literals Go builds queries from. Matched over the WHOLE FILE, not
// line by line (the blobledger gate's B3R2-08 lesson: DML split across
// lines must not slip a line-oriented gate).
var propTextCast = regexp.MustCompile(`(?i)CAST\s*\(\s*[A-Za-z_][A-Za-z0-9_]*\.value\s+AS\s+[A-Za-z]+`)

// castAllowlist exempts a file ONLY with a reason naming why the cast
// is safe there. Entries whose file no longer trips the lint FAIL the
// test, so the allowlist can never rot. None expected: the finisher's
// predicate was the last instance.
var castAllowlist = map[string]string{}

// TestNoPropertyTextCast: no non-test .go file under the repo casts
// stored property text. Line comments are skipped — history comments
// may legitimately name the cast this lint banned (compile.go's
// round-1 note, finisher.go's B3R2-01 note); a cast in CODE, including
// one documented by a comment, fails.
func TestNoPropertyTextCast(t *testing.T) {
	t.Parallel()
	root := filepath.Join("..", "..") // internal/query → repo root
	var offenders []string
	found := map[string]bool{}
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, werr error) error {
		if werr != nil {
			return werr
		}
		if d.IsDir() {
			// The ROOT itself is ".." (repo root, two levels up from
			// this package) — the hidden-prefix check below would SkipDir
			// on it and the walk would visit NOTHING (the vacuous-lint
			// must-fix: the lint passed with the cast still in place).
			// Hidden/unwanted dirs are skipped only BELOW the root.
			if path != root {
				name := d.Name()
				if strings.HasPrefix(name, ".") || name == "node_modules" || name == "vendor" || name == "_work" || name == "archive" || name == "_site" {
					return filepath.SkipDir
				}
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		raw, rerr := os.ReadFile(path) //nolint:gosec // G122: the walk is over this repository's own checkout (root .., two levels above the package), which no network client writes; G304: path is a .go file that same WalkDir handed this callback under that root (fix-lint-gosec, R-LG-5, R-LG-4)
		if rerr != nil {
			return rerr
		}
		rel, rerr2 := filepath.Rel(root, path)
		if rerr2 != nil {
			return rerr2
		}
		lines := strings.Split(string(raw), "\n")
		// Whole-file scan (multiline-safe); comment lines are then
		// dropped from the report by their line index.
		for _, loc := range propTextCast.FindAllIndex(raw, -1) {
			line := 1 + strings.Count(string(raw[:loc[0]]), "\n")
			if trimmed := strings.TrimSpace(lines[line-1]); strings.HasPrefix(trimmed, "//") {
				continue
			}
			if _, ok := castAllowlist[rel]; ok {
				found[rel] = true
				continue
			}
			offenders = append(offenders, rel+":"+strconv.Itoa(line)+": "+strings.TrimSpace(lines[line-1]))
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk: %v", err)
	}
	if len(offenders) > 0 {
		t.Fatalf("property-text cast in production code (B3-01/B3R2-01: read the num_value projection — every testrun_properties writer maintains it via model.PropNumProjection; junk text projects NULL and never matches):\n%s",
			strings.Join(offenders, "\n"))
	}
	for rel := range castAllowlist {
		if !found[rel] {
			t.Errorf("cast allowlist entry %q no longer trips the lint — remove it", rel)
		}
	}
}

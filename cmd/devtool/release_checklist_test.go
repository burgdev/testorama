package main

// release_checklist_test.go — THE PIN of the release checklist's
// quiet-box step (openspec fix-release-notes-keep-alphas: the alpha.8
// confirmation's D1, its lasting cure). The journey battery owes its
// strict run by hand before a release (openspec/specs/journey-battery,
// "The quiet-box run SHALL be the same recipe in its strict form, run by
// hand on a quiet box before a release"); alpha.8 was the first release
// under that rule, and the confirmation found the step on no list. The
// two places a cut is read from — the handbook's "Cutting a release"
// (DEVELOPMENT.md) and the lane-master skill's "The release checklist" —
// each carry it BEFORE the cut's step, in the confirmation's words:
// `just scale quiet-box` green on a quiet box, turbo off, the log named;
// or the owner's waiver in the ledger.
//
// THE NAMED MUTANTS (each applied in a scratch copy of the text, red,
// restored): M4, the step's line removed from the handbook or from the
// skill — the pin reds naming the file; M5, the step placed after the
// cut's step in either — the pin reds naming the order.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	handbookPath = "../../DEVELOPMENT.md"
	skillPath    = "../../.agents/skills/lane-master/SKILL.md"
	quietBoxRun  = "just scale quiet-box"
	cutRecipe    = "just release cut"
)

// markdownSection is the section a level-two header opens in a markdown
// file: its header line to the next level-two header or the end of the
// file. A header the file no longer carries is fatal, never a pass.
func markdownSection(t *testing.T, path, header string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.FromSlash(path))
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	lines := strings.Split(string(raw), "\n")
	start := -1
	for i, line := range lines {
		if line == header {
			start = i
			break
		}
	}
	if start < 0 {
		t.Fatalf("%s: no header line %q — renamed? the pin follows the section's name (fix-release-notes-keep-alphas)", path, header)
	}
	end := len(lines)
	for i := start + 1; i < len(lines); i++ {
		if strings.HasPrefix(lines[i], "## ") {
			end = i
			break
		}
	}
	return strings.Join(lines[start:end], "\n")
}

// TestReleaseChecklistNamesTheQuietBoxRun — the handbook's and the
// skill's checklist each carry the quiet-box step, in its words, before
// the cut's step (M4 and M5 red here).
func TestReleaseChecklistNamesTheQuietBoxRun(t *testing.T) {
	const why = "(fix-release-notes-keep-alphas: the alpha.8 confirmation's D1 — the strict run stood on no list)"
	for _, where := range []struct{ path, header string }{
		{handbookPath, "## Cutting a release"},
		{skillPath, "## The release checklist"},
	} {
		section := markdownSection(t, where.path, where.header)
		step := strings.Index(section, quietBoxRun)
		if step < 0 {
			t.Errorf("%s %q carries no quiet-box step (%s) %s", where.path, where.header, quietBoxRun, why)
			continue
		}
		for _, words := range []string{"turbo off", "the log named", "waiver", "ledger"} {
			if !strings.Contains(section, words) {
				t.Errorf("%s %q: the quiet-box step does not say %q %s", where.path, where.header, words, why)
			}
		}
		cut := strings.Index(section, cutRecipe)
		if cut < 0 {
			t.Errorf("%s %q no longer names the cut (%s) — the pin reads the step's place before it %s", where.path, where.header, cutRecipe, why)
			continue
		}
		if step > cut {
			t.Errorf("%s %q: the quiet-box step stands after the cut's; it is owed before the cut %s", where.path, where.header, why)
		}
	}
}

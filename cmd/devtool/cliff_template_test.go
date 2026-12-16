package main

// cliff_template_test.go — THE PIN of the changelog templates'
// pull-request filter (openspec fix-micro-2026-12-15-b). The repository
// merges its pull requests with merge commits, and git-cliff 2.14.2
// matches only a merge commit to its pull request: every inner commit
// fell through the message catch-all into 🌀 Others, and `git-cliff
// --config .cliff/cliff.toml --tag v0.1.0-alpha.1` rendered 3 471
// entries. The requirement (openspec/specs/ci-release/spec.md,
// Label-driven changelogs) says MERGED-PR titles populate CHANGELOG.md,
// so every body template filters to the commits git-cliff matched to a
// pull request (remote.pr_number) BEFORE it groups: no inner commit, no
// direct commit (the release commit included), no empty group heading.
// The pin is STATIC and always runs (no git-cliff, no network): it reads
// the five configs off the tree.
//
// THE NAMED MUTANTS, each restored after it reds (the change's proposal
// records the runs): M1, the filter dropped from ONE config — its loop
// line is not the pinned one, the five lines differ, and the catch-all
// it still keeps is named; M2, the filter moved after the grouping — the
// pinned order (filter, then group_by) reds; on the real repository the
// same-pipe placement fails the render outright ("Filter `filter` was
// called on an incorrect value": group_by has yielded a map) and the
// inner-loop placement prints an EMPTY 🌀 Others heading wherever a group
// holds inner commits only; M3, one commit_parsers block made to differ —
// the five blocks are compared line by line.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	// cliffPRFilter and cliffGroupBy are the two pipes of the group loop,
	// in the order that keeps an emptied group from printing its heading.
	cliffPRFilter = `filter(attribute="remote.pr_number")`
	cliffGroupBy  = `group_by(attribute="group")`
	// cliffMessageCatchAll is the unconditional message catch-all parser as
	// the five configs write it: it GROUPS every commit, PR-matched or not,
	// so the loop line must carry the filter beside it.
	cliffMessageCatchAll = `{ message = ".*"`
)

// cliffConfigs are the five git-cliff configs and the list each body's
// group loop iterates: the main changelog reads the release's `commits`;
// each domain gate reads `dom_commits`, the list its body builds from the
// commits whose PR carries its domain label. Nothing else differs between
// the five loop lines.
var cliffConfigs = []struct{ file, source string }{
	{".cliff/cliff.toml", "commits"},
	{".cliff/cliff-api.toml", "dom_commits"},
	{".cliff/cliff-cli.toml", "dom_commits"},
	{".cliff/cliff-plugin.toml", "dom_commits"},
	{".cliff/cliff-web.toml", "dom_commits"},
}

// cliffLoopLine is the pinned group loop for a config's source list.
func cliffLoopLine(source string) string {
	return `{% for group, commits in ` + source + ` | ` + cliffPRFilter + ` | ` + cliffGroupBy + ` %}`
}

// cliffRead reads one config, relative to this package's directory (go
// test's working directory).
func cliffRead(t *testing.T, file string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(file)))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// cliffSection returns the lines between the one `opener` line and the
// first `closer` line after it (both exclusive), failing when the opener
// is missing or appears more than once, or when nothing closes it.
func cliffSection(t *testing.T, file, text, opener, closer, what string) []string {
	t.Helper()
	lines := strings.Split(text, "\n")
	start := -1
	for i, ln := range lines {
		if ln == opener {
			if start >= 0 {
				t.Fatalf("%s: %q opens the %s twice (lines %d and %d); it is read once", file, opener, what, start+1, i+1)
			}
			start = i
		}
	}
	if start < 0 {
		t.Fatalf("%s: no %q line; the %s is not found", file, opener, what)
	}
	for i := start + 1; i < len(lines); i++ {
		if lines[i] == closer {
			return lines[start+1 : i]
		}
	}
	t.Fatalf("%s: the %s opened on line %d is never closed by %q", file, what, start+1, closer)
	return nil
}

// cliffGroupLoop returns the body's ONE group loop line (the line opening
// `{% for group, commits in …`).
func cliffGroupLoop(t *testing.T, file, text string) string {
	t.Helper()
	var found []string
	for _, ln := range cliffSection(t, file, text, `body = """`, `"""`, "body template") {
		if strings.HasPrefix(ln, "{% for group, commits in ") {
			found = append(found, ln)
		}
	}
	if len(found) != 1 {
		t.Fatalf("%s: %d group loop lines in the body, want exactly one:\n  %s", file, len(found), strings.Join(found, "\n  "))
	}
	return found[0]
}

// cliffParserBlock returns the commit_parsers entries: the lines between
// `commit_parsers = [` and the closing `]`, joined by newlines.
func cliffParserBlock(t *testing.T, file, text string) string {
	t.Helper()
	return strings.Join(cliffSection(t, file, text, "commit_parsers = [", "]", "commit_parsers block"), "\n")
}

// cliffFiltersBeforeGrouping reports whether the loop line filters to
// pull requests BEFORE it groups.
func cliffFiltersBeforeGrouping(loop string) bool {
	f, g := strings.Index(loop, cliffPRFilter), strings.Index(loop, cliffGroupBy)
	return f >= 0 && g >= 0 && f < g
}

// TestCliffTemplatesRenderPullRequestsOnly pins, for each of the five
// configs, that the body's group loop filters to pull-request-matched
// commits BEFORE it groups; that the five loop lines are identical but
// for the source list each iterates; and that the unconditional message
// catch-all — which groups every commit — is never kept beside a body
// that does not filter.
func TestCliffTemplatesRenderPullRequestsOnly(t *testing.T) {
	var normalized []string
	for _, c := range cliffConfigs {
		text := cliffRead(t, c.file)
		loop := cliffGroupLoop(t, c.file, text)
		if want := cliffLoopLine(c.source); loop != want {
			t.Errorf("%s: the group loop is\n  %s\nwant the pull-request filter BEFORE the grouping over %s:\n  %s", c.file, loop, c.source, want)
		}
		if !cliffFiltersBeforeGrouping(loop) {
			t.Errorf("%s: the filter must run BEFORE group_by (after it, group_by has yielded a map and the render fails; inside the loop, an emptied group still prints its heading):\n  %s", c.file, loop)
		}
		normalized = append(normalized, strings.Replace(loop, " "+c.source+" | ", " <source> | ", 1))
		if strings.Contains(cliffParserBlock(t, c.file, text), cliffMessageCatchAll) && !cliffFiltersBeforeGrouping(loop) {
			t.Errorf("%s: keeps the unconditional message catch-all %s while the body does not filter to pull requests before grouping: every commit without a PR renders", c.file, cliffMessageCatchAll)
		}
	}
	for i, ln := range normalized[1:] {
		if ln != normalized[0] {
			t.Errorf("%s: the loop line differs from %s's beyond the source list:\n  %s\n  %s", cliffConfigs[i+1].file, cliffConfigs[0].file, normalized[0], ln)
		}
	}
}

// TestCliffParserBlocksAreIdentical pins the config's own law: the five
// commit_parsers blocks are the same text (grouping and multi-type
// priority live in one set; the domain gates filter in the template).
// M3 reds here on the first differing line.
func TestCliffParserBlocksAreIdentical(t *testing.T) {
	var blocks []string
	for _, c := range cliffConfigs {
		blocks = append(blocks, cliffParserBlock(t, c.file, cliffRead(t, c.file)))
	}
	for i, b := range blocks[1:] {
		if b == blocks[0] {
			continue
		}
		want, got := strings.Split(blocks[0], "\n"), strings.Split(b, "\n")
		for n := 0; n < len(want) && n < len(got); n++ {
			if want[n] != got[n] {
				t.Errorf("%s: the commit_parsers block differs from %s's at its line %d:\n  want %s\n  got  %s", cliffConfigs[i+1].file, cliffConfigs[0].file, n+1, want[n], got[n])
				break
			}
		}
		if len(want) != len(got) {
			t.Errorf("%s: the commit_parsers block has %d lines; %s's has %d", cliffConfigs[i+1].file, len(got), cliffConfigs[0].file, len(want))
		}
	}
}

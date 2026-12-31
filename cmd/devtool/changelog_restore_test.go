package main

// changelog_restore_test.go — THE CELL of the pre-release cut's last step
// (openspec fix-release-notes-keep-alphas, the alpha.8 confirmation's
// D2): `scripts/changelog-prerelease.py restore` puts every EARLIER
// pre-release section of CHANGELOG.md back as its own tag holds it, byte
// for byte, after the fold and before the commit. git-cliff re-renders
// the whole changelog from commits at every cut and prints
// pull-request-matched commits alone (cliff_template_test.go pins that
// filter; the repository's own tags show the loss: alpha.6 at
// v0.1.0-alpha.6 holds its notes paragraph and six lines, the same
// section on main the note and `[#76]` alone), so a pre-release's
// hand-worded lines live in the tagged file alone.
//
// The cell builds a scratch repository (git and python3 from PATH) with
// two tags, each file carrying its section with the auto note, a
// hand-worded notes paragraph and a line without a pull request; writes
// the file as the next cut's render leaves it (both sections re-printed
// with their pull-request line alone, the older with no group at all —
// the shape the repository's tags show); and runs the recipe's two steps
// in its order: fold --keep-version, then restore --except. THE RENDER IS
// A FIXTURE: git-cliff needs the GitHub API for its labels.
//
// THE NAMED MUTANTS, each applied in a scratch copy, red, restored (the
// change's proposal records them): M1, the restore call gone from the
// justfile's _release-cut — the recipe pin reds
// (TestReleaseCutRestoresEarlierPrereleaseSections); M2, the step reading
// the file as rendered in place of the tag's tree (its git show dropped:
// a no-op) — the cell reds with both sections one line each and their
// paragraphs gone; M3, the restore moved before the fold or after
// `git add CHANGELOG.md` — the recipe pin reds.

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const (
	restoreScript = "../../scripts/changelog-prerelease.py"
	changelogName = "CHANGELOG.md"
	// restorePreamble is the changelog's head as the config's header
	// writes it, short: everything before the first `## [` is the
	// preamble, which no step touches.
	restorePreamble = "<!-- Auto generated. Run 'GITHUB_TOKEN=… git-cliff --config cliff.toml -o CHANGELOG.md' -->\n\n# Changelog\n\nAll notable changes to this project will be documented in this file.\n\n"
)

// preNote is the auto pre-release note line, as changelog-prerelease.py's
// note_line writes it under a pre-release section's header.
func preNote(version string) string {
	return fmt.Sprintf("> Pre-release (alpha) — not the stable cut; the client's archives on the GitHub prerelease v%s, images tagged v%s", version, version)
}

// alpha1Tagged is the alpha.1 section as its tag holds it: the file's
// only section, so it ends as the changelog ends (the link, two blank
// lines). Two hand-worded lines, neither from a pull request.
func alpha1Tagged() string {
	return "## [0.1.0-alpha.1] - 2026-12-29\n\n" +
		preNote("0.1.0-alpha.1") + "\n\n" +
		"> Notes for this pre-release: the first pre-release; the two lines below were worded by hand, neither from a pull request.\n\n" +
		"#### 🚀 Features\n" +
		"- Word one of the first pre-release, by hand\n" +
		"- Word two of the first pre-release, by hand\n\n" +
		"[0.1.0-alpha.1]: https://github.com/burgdev/testorama/releases/tag/v0.1.0-alpha.1\n\n\n"
}

// alpha2Tagged is the alpha.2 section as its tag holds it: one line from
// a pull request, one by hand; the alpha.1 section follows it after one
// blank line.
func alpha2Tagged() string {
	return "## [0.1.0-alpha.2] - 2026-12-30\n\n" +
		preNote("0.1.0-alpha.2") + "\n\n" +
		"> Notes for this pre-release: the second pre-release; one line below has a pull request and one was worded by hand.\n\n" +
		"#### 🚀 Features\n" +
		"- A feature worded by hand for the second pre-release\n" +
		"#### 🐛 Fixes\n" +
		"- Keep one run of a job on one instance ([#76](https://github.com/burgdev/testorama/pull/76))\n\n" +
		"[0.1.0-alpha.2]: https://github.com/burgdev/testorama/compare/v0.1.0-alpha.1..v0.1.0-alpha.2\n"
}

// renderedForAlpha3 is CHANGELOG.md as the alpha.3 cut's render leaves
// it, before the fold: every section re-printed from commits, its
// pull-request line alone (no note yet: the fold adds it) — the older
// section with no group at all, as a range without a pull request prints.
func renderedForAlpha3() string {
	return restorePreamble +
		"## [0.1.0-alpha.3] - 2026-12-31\n\n" +
		"#### 🐛 Fixes\n" +
		"- Keep one run of a job on one instance ([#76](https://github.com/burgdev/testorama/pull/76))\n\n" +
		"[0.1.0-alpha.3]: https://github.com/burgdev/testorama/compare/v0.1.0-alpha.2..v0.1.0-alpha.3\n\n" +
		"## [0.1.0-alpha.2] - 2026-12-30\n\n" +
		"#### 🐛 Fixes\n" +
		"- Keep one run of a job on one instance ([#76](https://github.com/burgdev/testorama/pull/76))\n\n" +
		"[0.1.0-alpha.2]: https://github.com/burgdev/testorama/compare/v0.1.0-alpha.1..v0.1.0-alpha.2\n\n" +
		"## [0.1.0-alpha.1] - 2026-12-29\n\n" +
		"[0.1.0-alpha.1]: https://github.com/burgdev/testorama/releases/tag/v0.1.0-alpha.1\n\n\n"
}

// pythonAvailable skips only when the script's interpreter is absent and
// returns the script's absolute path (the cell runs it from a scratch
// repository, not from this package's directory).
func restoreTools(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skipf("changelog restore cell: python3 is not on PATH (%v)", err)
	}
	abs, err := filepath.Abs(restoreScript)
	if err != nil {
		t.Fatalf("resolve %s: %v", restoreScript, err)
	}
	if _, err := os.Stat(abs); err != nil {
		t.Fatalf("script missing at %s: %v", abs, err)
	}
	return abs
}

// gitRaw is git's stdout as bytes, untrimmed (a section is compared byte
// for byte, the file's end included).
func gitRaw(t *testing.T, dir string, args ...string) []byte {
	t.Helper()
	out, err := exec.Command(gitAvailable(t), append([]string{"-C", dir}, args...)...).Output() //nolint:gosec // G204: git from PATH on a fixed argv over the test's own scratch repository; no untrusted input
	if err != nil {
		t.Fatalf("git %v in %s: %v", args, dir, err)
	}
	return out
}

// taggedRepo builds the scratch repository: the alpha.1 file committed
// and tagged v0.1.0-alpha.1, then the alpha.2 file (its section over the
// untouched alpha.1 one) committed and tagged v0.1.0-alpha.2.
func taggedRepo(t *testing.T) string {
	t.Helper()
	repo := t.TempDir()
	gitIn(t, repo, "init", "-q")
	writeChangelog(t, repo, restorePreamble+alpha1Tagged())
	gitIn(t, repo, "add", "-A")
	gitIn(t, repo, "commit", "-q", "-m", "Release v0.1.0-alpha.1")
	gitIn(t, repo, "tag", "-a", "v0.1.0-alpha.1", "-m", "Release v0.1.0-alpha.1")
	writeChangelog(t, repo, restorePreamble+alpha2Tagged()+"\n"+alpha1Tagged())
	gitIn(t, repo, "add", "-A")
	gitIn(t, repo, "commit", "-q", "-m", "Release v0.1.0-alpha.2")
	gitIn(t, repo, "tag", "-a", "v0.1.0-alpha.2", "-m", "Release v0.1.0-alpha.2")
	return repo
}

func writeChangelog(t *testing.T, repo, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(repo, changelogName), []byte(text), 0o600); err != nil {
		t.Fatalf("write %s: %v", changelogName, err)
	}
}

func readChangelog(t *testing.T, repo string) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(repo, changelogName)) //nolint:gosec // G304: the test's own scratch repository's file at a fixed name; no untrusted input
	if err != nil {
		t.Fatalf("read %s: %v", changelogName, err)
	}
	return raw
}

// runPrerelease runs scripts/changelog-prerelease.py in the repository
// and returns its combined output.
func runPrerelease(t *testing.T, repo string, args ...string) string {
	t.Helper()
	cmd := exec.Command("python3", append([]string{restoreTools(t)}, args...)...) //nolint:gosec // G204: python3 from PATH on the repository's own script (resolved absolute) and the test's own arguments; no untrusted input
	cmd.Dir = repo
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("changelog-prerelease.py %v: %v\n%s", args, err, out)
	}
	return string(out)
}

// sectionSpan is one version's section in a changelog's bytes: its header
// line to the next header's start, or the end of the file — the bounds
// the restore step splices by (the same rule on both sides).
func sectionSpan(t *testing.T, text []byte, version string) []byte {
	t.Helper()
	header := regexp.MustCompile(`(?m)^## \[` + regexp.QuoteMeta(version) + `\](?: - \S+)?[ \t]*$`)
	m := header.FindIndex(text)
	if m == nil {
		t.Fatalf("no section [%s] in:\n%s", version, text)
	}
	rest := text[m[1]:]
	nxt := regexp.MustCompile(`(?m)^## \[`).FindIndex(rest)
	if nxt == nil {
		return text[m[0]:]
	}
	return text[m[0] : m[1]+nxt[0]]
}

// TestChangelogRestoreKeepsTaggedPrereleaseSections — the render for the
// alpha.3 cut runs through the recipe's two steps (fold, then restore)
// and both earlier sections come out byte-equal to their tags'; the
// section being cut stays as the fold made it; a second restore changes
// no byte (M2 reds here).
func TestChangelogRestoreKeepsTaggedPrereleaseSections(t *testing.T) {
	repo := taggedRepo(t)
	writeChangelog(t, repo, renderedForAlpha3())
	before := readChangelog(t, repo)
	for _, v := range []string{"0.1.0-alpha.1", "0.1.0-alpha.2"} {
		if bytes.Equal(sectionSpan(t, before, v), sectionSpan(t, gitRaw(t, repo, "show", "v"+v+":"+changelogName), v)) {
			t.Fatalf("the fixture's render of [%s] already equals its tag: the cell would prove nothing", v)
		}
	}

	runPrerelease(t, repo, "fold", "--file", changelogName, "--keep-version", "0.1.0")
	folded := readChangelog(t, repo)
	out := runPrerelease(t, repo, "restore", "--file", changelogName, "--except", "0.1.0-alpha.3")
	final := readChangelog(t, repo)

	for _, v := range []string{"0.1.0-alpha.1", "0.1.0-alpha.2"} {
		want := sectionSpan(t, gitRaw(t, repo, "show", "v"+v+":"+changelogName), v)
		got := sectionSpan(t, final, v)
		if !bytes.Equal(got, want) {
			t.Errorf("[%s] after the restore differs from its tag %s:\n--- got %d bytes ---\n%s\n--- want %d bytes ---\n%s", v, "v"+v, len(got), got, len(want), want)
		}
		if !bytes.Contains(got, []byte("> Notes for this pre-release:")) {
			t.Errorf("[%s] lost its hand-worded notes paragraph", v)
		}
	}
	if got, want := sectionSpan(t, final, "0.1.0-alpha.3"), sectionSpan(t, folded, "0.1.0-alpha.3"); !bytes.Equal(got, want) {
		t.Errorf("the section being cut moved under the restore:\n--- got ---\n%s\n--- as the fold left it ---\n%s", got, want)
	}
	// The whole file: the preamble, the new section as folded, then the
	// two tagged sections in their order.
	wantFile := restorePreamble + string(sectionSpan(t, folded, "0.1.0-alpha.3")) + alpha2Tagged() + "\n" + alpha1Tagged()
	if string(final) != wantFile {
		t.Errorf("the file after the two steps is not preamble + folded alpha.3 + the two tagged sections:\n--- got ---\n%s\n--- want ---\n%s", final, wantFile)
	}
	// The step says what it did, on one line, naming each section.
	if n := strings.Count(strings.TrimRight(out, "\n"), "\n"); out == "" || n > 0 {
		t.Errorf("the restore printed %d lines, want one:\n%s", n+1, out)
	}
	for _, v := range []string{"0.1.0-alpha.1 restored", "0.1.0-alpha.2 restored"} {
		if !strings.Contains(out, v) {
			t.Errorf("the restore's line does not name %q:\n%s", v, out)
		}
	}
	// A second run changes no byte.
	runPrerelease(t, repo, "restore", "--file", changelogName, "--except", "0.1.0-alpha.3")
	if again := readChangelog(t, repo); !bytes.Equal(again, final) {
		t.Errorf("a second restore changed the file")
	}
}

// TestChangelogRestoreStopsOnAMissingTag — a pre-release section whose
// tag the repository does not hold stops the step non-zero, naming the
// tag, before anything is written.
func TestChangelogRestoreStopsOnAMissingTag(t *testing.T) {
	repo := taggedRepo(t)
	writeChangelog(t, repo, renderedForAlpha3())
	gitIn(t, repo, "tag", "-d", "v0.1.0-alpha.2")
	before := readChangelog(t, repo)

	cmd := exec.Command("python3", restoreTools(t), "restore", "--file", changelogName, "--except", "0.1.0-alpha.3") //nolint:gosec // G204: python3 from PATH on the repository's own script (resolved absolute) and the test's own arguments; no untrusted input
	cmd.Dir = repo
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("a missing tag did not stop the step:\n%s", out)
	}
	if !strings.Contains(string(out), "v0.1.0-alpha.2") || !strings.Contains(string(out), "restore") {
		t.Errorf("the refusal does not name the step and the tag:\n%s", out)
	}
	if after := readChangelog(t, repo); !bytes.Equal(after, before) {
		t.Errorf("the step wrote the file before stopping")
	}
}

// TestReleaseCutRestoresEarlierPrereleaseSections — the static pin of the
// justfile's _release-cut: the steps read fold < restore < `git add
// CHANGELOG.md`, the restore on the pre-release branch alone (`if [ -n
// "$pre" ]`), its --except naming the version being cut (M1 and M3 red
// here).
func TestReleaseCutRestoresEarlierPrereleaseSections(t *testing.T) {
	const why = "(fix-release-notes-keep-alphas: the render prints pull-request-matched commits alone, so every earlier pre-release section goes back as its tag holds it)"
	lines := justfileCommands(justfileRecipeBody(t, "_release-cut"))
	indexOf := func(needle string) int {
		for i, c := range lines {
			if strings.Contains(c.line, needle) {
				return i
			}
		}
		return -1
	}
	fold := indexOf("changelog-prerelease.py fold --file CHANGELOG.md")
	add := indexOf("git add CHANGELOG.md")
	restores := 0
	restore := -1
	for i, c := range lines {
		if strings.Contains(c.line, "changelog-prerelease.py restore") {
			restores++
			restore = i
		}
	}
	if fold < 0 || add < 0 {
		t.Fatalf("justfile: _release-cut no longer folds CHANGELOG.md before `git add CHANGELOG.md` (fold=%d add=%d) %s", fold, add, why)
	}
	if restores != 1 {
		t.Fatalf("justfile: _release-cut carries %d restore calls, want exactly one %s", restores, why)
	}
	if fold >= restore || restore >= add {
		t.Fatalf("justfile: _release-cut's steps are not fold < restore < git add CHANGELOG.md (fold=%d restore=%d add=%d) %s", fold, restore, add, why)
	}
	onBranch := false
	for _, c := range lines[fold+1 : restore] {
		if c.line == `if [ -n "$pre" ]; then` {
			onBranch = true
		}
	}
	if !onBranch {
		t.Fatalf("justfile: the restore is not on the pre-release branch (`if [ -n \"$pre\" ]; then` between the fold and the restore) %s", why)
	}
	text := lines[restore].line
	if restore+1 < len(lines) && strings.HasPrefix(lines[restore+1].line, "--except") {
		text += " " + lines[restore+1].line
	}
	if !strings.Contains(text, `--except "${next#v}"`) {
		t.Fatalf("justfile: the restore does not except the version being cut: %q %s", text, why)
	}
}

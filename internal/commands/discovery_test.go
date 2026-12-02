package commands

// discovery_test.go — unit coverage for add-run-autodiscovery: slugify,
// project precedence (flag > [cli] > git > cwd), the env-file parser and
// {KEY} template expansion, and the results-dir discovery walker against
// REAL temp dirs with REAL written files (hidden dirs included, stale
// workspaces, second-dir notice).

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config/cfgfile"
)

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"Foo_Bar":         "foo-bar",
		"My Repo":         "my-repo",
		"UPPER.lower":     "upper-lower",
		"already-slug":    "already-slug",
		"v2.1_beta!":      "v2-1-beta-",
		"trailing space ": "trailing-space-",
		"":                "",
	}
	for in, want := range cases {
		if got := Slugify(in); got != want {
			t.Errorf("Slugify(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestResolveProjectIDPrecedence(t *testing.T) {
	// Flag (carrying env) beats everything.
	cs := &cfgfile.ClientSettings{Project: "from-settings"}
	id, src, err := resolveProjectID("from-flag", cs, true)
	if err != nil || id != "from-flag" || src != projectSourceFlag {
		t.Fatalf("flag should win: %q %q %v", id, src, err)
	}
	// [cli] beats the git/cwd fallbacks.
	id, src, err = resolveProjectID("", cs, true)
	if err != nil || id != "from-settings" || src != projectSourceCLI {
		t.Fatalf("settings should win over fallbacks: %q %q %v", id, src, err)
	}
	// Without settings: git repo name when inside one (the test repo is).
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	id, src, err = resolveProjectID("", &cfgfile.ClientSettings{}, true)
	if err != nil {
		t.Fatal(err)
	}
	if src != projectSourceGit && src != projectSourceCWD {
		t.Fatalf("expected a discovered source, got %q (%q)", src, id)
	}
	if id != Slugify(id) || id == "" {
		t.Fatalf("discovered id must be a non-empty slug, got %q", id)
	}
}

func TestResolveProjectIDRefusesGuess(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	_, _, err := resolveProjectID("", &cfgfile.ClientSettings{}, false)
	if err == nil {
		t.Fatal("upload semantics must refuse the guess")
	}
	if !strings.Contains(err.Error(), "--project") || !strings.Contains(err.Error(), "--project-") {
		t.Fatalf("error must ask for --project / --project-, got %v", err)
	}
}

// gitDirRepo builds a real git repo named name and chdirs into it.
func gitDirRepo(t *testing.T, name string) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	parent := t.TempDir()
	repo := filepath.Join(parent, name)
	if err := os.MkdirAll(repo, 0o750); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"git", "init", "-q"},
		{"git", "config", "user.email", "t@example.com"},
		{"git", "config", "user.name", "t"},
	} {
		cmd := exec.Command(args[0], args[1:]...) //nolint:gosec // G204: the suite's own command: git, from this helper's constant table (init, config), run in the test's scratch repository (fix-lint-gosec, R-LG-6)
		cmd.Dir = repo
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v: %v: %s", args, err, out)
		}
	}
	oldWD, _ := os.Getwd()
	t.Cleanup(func() { _ = os.Chdir(oldWD) })
	if err := os.Chdir(repo); err != nil {
		t.Fatal(err)
	}
	return repo
}

// TestResolveProjectIDGitFallback (spec scenario): a repo named Foo_Bar
// resolves to the slugified foo-bar with the git source.
func TestResolveProjectIDGitFallback(t *testing.T) {
	gitDirRepo(t, "Foo_Bar")
	id, src, err := resolveProjectID("", &cfgfile.ClientSettings{}, true)
	if err != nil {
		t.Fatal(err)
	}
	if id != "foo-bar" || src != projectSourceGit {
		t.Fatalf("repo fallback = %q (%q), want foo-bar (git)", id, src)
	}
}

func TestReadEnvPropsFileParity(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "env")
	body := "# comment\n! bang comment\n\nVERSION=1.2.3\nBUILD = 42\nempty=\nspaces around = kept \nnovaluekey\n"
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	props, err := readEnvPropsFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if props["VERSION"] != "1.2.3" || props["BUILD"] != "42" {
		t.Fatalf("parse drift: %+v", props)
	}
	if props["spaces around"] != "kept" {
		t.Fatalf("trailing spaces must be trimmed: %q", props["spaces around"])
	}
	// Parity: empty value is PRESENT but empty (template treats it as
	// missing); a line without = is skipped; comments are skipped.
	if v, ok := props["empty"]; !ok || v != "" {
		t.Fatalf("empty value must parse as present-but-empty, got %q %v", v, ok)
	}
	if _, ok := props["novaluekey"]; ok {
		t.Fatal("line without = must be skipped")
	}
	if len(props) != 4 {
		t.Fatalf("unexpected props: %+v", props)
	}
	// Missing file: nil, no error (the caller warns and degrades).
	if props, err := readEnvPropsFile(filepath.Join(dir, "gone")); err != nil || props != nil {
		t.Fatalf("missing env file must be nil/nil, got %v %v", props, err)
	}
}

func TestExpandEnvTemplate(t *testing.T) {
	env := map[string]string{"VERSION": "1.2.3", "BUILD": "42"}
	out, missing := expandEnvTemplate("ci-{VERSION}-{BUILD}", env)
	if out != "ci-1.2.3-42" || len(missing) != 0 {
		t.Fatalf("expansion = %q missing %v", out, missing)
	}
	out, missing = expandEnvTemplate("ci-{VERSION}-{MISSING}", env)
	if out != "ci-1.2.3-{MISSING}" || len(missing) != 1 || missing[0] != "MISSING" {
		t.Fatalf("missing key must stay literal: %q %v", out, missing)
	}
	// Parity: present-but-empty counts as missing (no empty slotting).
	empty := map[string]string{"E": ""}
	out, missing = expandEnvTemplate("x{E}y", empty)
	if out != "x{E}y" || len(missing) != 1 {
		t.Fatalf("empty value must count as missing: %q %v", out, missing)
	}
	if out, _ = expandEnvTemplate("no-refs", env); out != "no-refs" {
		t.Fatal("plain strings pass through")
	}
	if out, _ := expandEnvTemplate("ref", nil); out != "ref" {
		t.Fatal("nil env passes through")
	}
}

// --- results-dir discovery walker ---------------------------------------------

func writeDiscoveryFile(t *testing.T, path, content string, mtime time.Time) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, mtime, mtime); err != nil {
		t.Fatal(err)
	}
}

func TestDiscoverySnapshotFreshStaleAndHidden(t *testing.T) {
	root := t.TempDir()
	start := time.Now().Add(-time.Hour) // everything written after is fresh

	// Fresh files in a HIDDEN dir two levels below (spec scenario).
	writeDiscoveryFile(t, filepath.Join(root, "build", "e2e", ".allure-results", "a-result.json"), "{}", start.Add(time.Minute))
	// Stale dir: matching files, but written BEFORE the run start.
	writeDiscoveryFile(t, filepath.Join(root, "allure-results", "old-result.json"), "{}", start.Add(-2*time.Hour))
	// Ignored noise: not matching the ingest patterns.
	writeDiscoveryFile(t, filepath.Join(root, "out", "notes.txt"), "x", start.Add(time.Minute))
	// Skipped dirs: matching fresh files inside .git/node_modules never count.
	writeDiscoveryFile(t, filepath.Join(root, ".git", "x-result.json"), "{}", start.Add(time.Minute))
	writeDiscoveryFile(t, filepath.Join(root, "node_modules", "p", "y-attachment.bin"), "x", start.Add(time.Minute))

	fresh, stale := discoverySnapshot(root, start)
	if len(fresh) != 1 || filepath.Base(fresh[0].dir) != ".allure-results" || fresh[0].fresh != 1 {
		t.Fatalf("fresh candidates = %+v, want the hidden .allure-results dir", fresh)
	}
	if len(stale) != 1 || filepath.Base(stale[0].dir) != "allure-results" {
		t.Fatalf("stale candidates = %+v, want the old allure-results", stale)
	}
}

func TestDiscoverySnapshotRootItselfNeverCandidate(t *testing.T) {
	root := t.TempDir()
	now := time.Now()
	writeDiscoveryFile(t, filepath.Join(root, "top-result.json"), "{}", now)
	fresh, stale := discoverySnapshot(root, now.Add(-time.Minute))
	if len(fresh) != 0 || len(stale) != 0 {
		t.Fatalf("root must never be a candidate (pin -d .), got %+v %+v", fresh, stale)
	}
}

func TestRankDiscoveryCandidates(t *testing.T) {
	root := t.TempDir()
	mk := func(dir string, fresh int) dirSignal { return dirSignal{dir: dir, fresh: fresh} }
	cands := []dirSignal{
		mk(filepath.Join(root, "a", "shallow"), 2),
		mk(filepath.Join(root, "a", "b", "deep"), 5), // ties with other
		mk(filepath.Join(root, "z", "other"), 5),     // tie → shallowest wins
	}
	rankDiscoveryCandidates(root, cands)
	// Tie between "deep" (depth 2) and "other" (depth 1): shallowest wins.
	if cands[0].dir != filepath.Join(root, "z", "other") {
		t.Fatalf("tie must go to the shallowest: %+v", cands)
	}
	if cands[1].dir != filepath.Join(root, "a", "b", "deep") {
		t.Fatalf("second place = the deeper tie twin: %+v", cands)
	}
	if cands[2].dir != filepath.Join(root, "a", "shallow") {
		t.Fatalf("fewer fresh files ranks last: %+v", cands)
	}
}

// TestResultsDiscoveryLatchesHiddenDir (spec scenario, end-to-end through
// the driver): a hidden .allure-results two levels below receives files
// AFTER the walk started; the driver latches it.
func TestResultsDiscoveryLatchesHiddenDir(t *testing.T) {
	root := t.TempDir()
	start := time.Now()
	d := startResultsDiscovery(root, start, nil)
	t.Cleanup(d.stop)
	target := filepath.Join(root, "build", "e2e", ".allure-results")
	// Write fresh files slightly after start (as the child would).
	writeDiscoveryFile(t, filepath.Join(target, "one-result.json"), "{}", time.Now())
	writeDiscoveryFile(t, filepath.Join(target, "two-result.json"), "{}", time.Now())

	dir, ok := d.awaitLatch(5 * time.Second)
	if !ok || dir != target {
		t.Fatalf("latch = %q ok=%v, want %q", dir, ok, target)
	}
}

// TestResultsDiscoveryStaleNeverWins (spec scenario): an old
// allure-results exists; the walker records it as a stale candidate and
// never latches; once a fresh dir appears, THAT one latches.
func TestResultsDiscoveryStaleNeverWins(t *testing.T) {
	root := t.TempDir()
	start := time.Now()
	staleDir := filepath.Join(root, "allure-results")
	writeDiscoveryFile(t, filepath.Join(staleDir, "old-result.json"), "{}", start.Add(-time.Hour))
	freshDir := filepath.Join(root, "out", "allure-results")

	d := startResultsDiscovery(root, start, nil)
	t.Cleanup(d.stop)

	// Give the walker a tick against the stale-only workspace: no latch.
	if dir, ok := d.awaitLatch(1200 * time.Millisecond); ok {
		t.Fatalf("stale dir must never latch, got %q", dir)
	}
	if got := d.staleCandidates(); len(got) != 1 || got[0] != staleDir {
		t.Fatalf("stale candidates = %v, want [%s]", got, staleDir)
	}

	// Fresh files land in a DIFFERENT dir: it latches.
	writeDiscoveryFile(t, filepath.Join(freshDir, "new-result.json"), "{}", time.Now())
	dir, ok := d.awaitLatch(5 * time.Second)
	if !ok || dir != freshDir {
		t.Fatalf("fresh dir must latch: %q ok=%v", dir, ok)
	}

	// The failure message names the stale candidate.
	msg := d.failureMessage().Error()
	if !strings.Contains(msg, staleDir) {
		t.Fatalf("failure message must name stale candidates, got: %s", msg)
	}
}

// TestResultsDiscoveryNothingFound: empty root, no latch — the failure
// message stays actionable (root, patterns, -d hint) with no stale list.
func TestResultsDiscoveryNothingFound(t *testing.T) {
	root := t.TempDir()
	d := startResultsDiscovery(root, time.Now(), nil)
	t.Cleanup(d.stop)
	if _, ok := d.awaitLatch(1200 * time.Millisecond); ok {
		t.Fatal("nothing to find: must not latch")
	}
	msg := d.failureMessage().Error()
	for _, frag := range []string{"no results directory discovered", "-result.json", "-d"} {
		if !strings.Contains(msg, frag) {
			t.Fatalf("failure message must mention %q: %s", frag, msg)
		}
	}
}

func TestResolveDiscoveryRoot(t *testing.T) {
	oldWD, _ := os.Getwd()
	t.Cleanup(func() { _ = os.Chdir(oldWD) })
	dir := t.TempDir()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(dir, "build")
	if err := os.MkdirAll(sub, 0o750); err != nil {
		t.Fatal(err)
	}
	got, err := resolveDiscoveryRoot(&cfgfile.ClientSettings{DiscoveryRoot: "build"})
	if err != nil || got != sub {
		t.Fatalf("discovery_root build = %q %v, want %q", got, err, sub)
	}
	// Default: the working directory itself.
	got, err = resolveDiscoveryRoot(&cfgfile.ClientSettings{})
	if err != nil || got != dir {
		t.Fatalf("default root = %q %v, want %q", got, err, dir)
	}
	// Configured but not yet created: fine — the child may create the
	// root mid-run (the spec's own discovery_root = "build" case); the
	// walker retries every tick.
	got, err = resolveDiscoveryRoot(&cfgfile.ClientSettings{DiscoveryRoot: "gone"})
	if err != nil || got != filepath.Join(dir, "gone") {
		t.Fatalf("missing discovery_root must absolutize without error, got %q %v", got, err)
	}
}

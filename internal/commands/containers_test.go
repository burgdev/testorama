package commands

// containers_test.go — the discovery wakes on a container (openspec
// add-allure2-container-ingest, the cli delta "Results-dir latching",
// design §10, §11 P15): isDiscoveryFile answers true for
// `*-container.json` beside the standing two patterns and false for a
// stray .json; the `-d` help names the three patterns; a fresh directory
// that received only containers latches. M22 (the pattern removed) reds
// here.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestP15DiscoveryWakesOnContainers(t *testing.T) {
	for _, name := range []string{
		"3f104501-51cb-41d3-a276-f05b2d71aaab-container.json",
		"abc-result.json", "abc-attachment.txt", "abc-attachment.png",
	} {
		if !isDiscoveryFile(name) {
			t.Errorf("isDiscoveryFile(%q) = false, want true", name)
		}
	}
	for _, name := range []string{"report.json", "containers.json", "executor.json", "notes.txt", "container.json.bak", "x-container.json.old"} {
		if isDiscoveryFile(name) {
			t.Errorf("isDiscoveryFile(%q) = true, want false (a stray file)", name)
		}
	}

	// The -d help names the three patterns (the only place the user reads
	// what autodiscovery latches on).
	saved := os.Stderr
	f := filepath.Join(t.TempDir(), "help.txt")
	w, err := os.OpenFile(f, os.O_CREATE|os.O_WRONLY, 0o600) //nolint:gosec // G304/G302: the test's own temp file
	if err != nil {
		t.Fatal(err)
	}
	os.Stderr = w
	helpErr := Run([]string{"--help"})
	_ = w.Close()
	os.Stderr = saved
	if helpErr != nil {
		t.Fatalf("run --help: %v", helpErr)
	}
	help, err := os.ReadFile(f) //nolint:gosec // G304: the test's own temp file
	if err != nil {
		t.Fatal(err)
	}
	for _, frag := range []string{"*-result.json", "*-container.json", "*-attachment.*"} {
		if !strings.Contains(string(help), frag) {
			t.Errorf("the -d help does not name %s:\n%s", frag, help)
		}
	}

	// A directory that received only containers latches (the adapter
	// writes a test's container as its fixtures run, before the result).
	root := t.TempDir()
	start := time.Now()
	d := startResultsDiscovery(root, start, nil)
	t.Cleanup(d.stop)
	target := filepath.Join(root, "out", "allure-results")
	writeDiscoveryFile(t, filepath.Join(target, "one-container.json"), "{}", time.Now())
	writeDiscoveryFile(t, filepath.Join(target, "two-container.json"), "{}", time.Now())
	dir, ok := d.awaitLatch(5 * time.Second)
	if !ok || dir != target {
		t.Fatalf("a container-only directory must latch: latch = %q ok=%v, want %q", dir, ok, target)
	}
	if !strings.Contains(d.failureMessage().Error(), "*-container.json") {
		t.Errorf("the nothing-found message does not name the container pattern: %s", d.failureMessage().Error())
	}
}

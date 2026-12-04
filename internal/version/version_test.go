package version_test

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/version"
)

// ldflags-injected Version wins over build info (openspec: add-ci-release —
// goreleaser and release images inject the git tag).
func TestStringPrefersInjectedVersion(t *testing.T) {
	// NOT parallel: mutates the shared version.Version (a parallel
	// sibling's cleanup write raced this read under load — the tier-2
	// battery's DATA RACE).
	old := version.Version
	t.Cleanup(func() { version.Version = old })

	version.Version = "v1.2.3"
	if got := version.String(); got != "v1.2.3" {
		t.Fatalf("String() = %q, want %q", got, "v1.2.3")
	}
}

// Uninjected builds fall back to VCS build info ("dev-<sha12>") or "dev" —
// the pre-existing behavior, unchanged.
func TestStringFallsBackToDev(t *testing.T) {
	// NOT parallel: same shared-var discipline as above.
	old := version.Version
	t.Cleanup(func() { version.Version = old })

	version.Version = ""
	if got := version.String(); !strings.HasPrefix(got, "dev") {
		t.Fatalf("String() = %q, want a dev* fallback", got)
	}
}

// The ldflags linkname is real: a binary built with
// -X .../version.Version=v9.9.9 reports exactly that.
func TestLdflagsInjectionEndToEnd(t *testing.T) {
	t.Parallel()
	bin := filepath.Join(t.TempDir(), "testorama")
	build := exec.Command("go", "build", //nolint:gosec // G204: the suite's own command, go build of this repository's cmd/testorama into the test's temp dir (the ldflags the test's own): every argument a constant or the test's own path (fix-lint-gosec, R-LG-6)
		"-ldflags", "-X github.com/burgdev/testorama/internal/version.Version=v9.9.9",
		"-o", bin, "../../cmd/testorama")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	out, err := exec.Command(bin, "--version").Output() //nolint:gosec // G204: the testorama binary the suite built itself (bin, under its temp dir) with the constant argument --version (fix-lint-gosec, R-LG-6)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if got := strings.TrimSpace(string(out)); got != "v9.9.9" {
		t.Fatalf("--version = %q, want %q", got, "v9.9.9")
	}
}

// Integration: the built binary reports a version (bootstrap smoke, spec: project-scaffolding).
func TestBinaryReportsVersion(t *testing.T) {
	t.Parallel()
	bin := filepath.Join(t.TempDir(), "testorama")
	if out, err := exec.Command("go", "build", "-o", bin, "../../cmd/testorama").CombinedOutput(); err != nil { //nolint:gosec // G204: the suite's own command, go build of this repository's cmd/testorama into the test's temp dir (the ldflags the test's own): every argument a constant or the test's own path (fix-lint-gosec, R-LG-6)
		t.Fatalf("build: %v\n%s", err, out)
	}
	out, err := exec.Command(bin, "--version").Output() //nolint:gosec // G204: the testorama binary the suite built itself (bin, under its temp dir) with the constant argument --version (fix-lint-gosec, R-LG-6)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if !strings.HasPrefix(strings.TrimSpace(string(out)), "dev") {
		t.Fatalf("unexpected version output: %q", out)
	}
}

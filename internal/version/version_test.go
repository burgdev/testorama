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
	build := exec.Command("go", "build",
		"-ldflags", "-X github.com/burgdev/testorama/internal/version.Version=v9.9.9",
		"-o", bin, "../../cmd/testorama")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	out, err := exec.Command(bin, "--version").Output()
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
	if out, err := exec.Command("go", "build", "-o", bin, "../../cmd/testorama").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	out, err := exec.Command(bin, "--version").Output()
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if !strings.HasPrefix(strings.TrimSpace(string(out)), "dev") {
		t.Fatalf("unexpected version output: %q", out)
	}
}

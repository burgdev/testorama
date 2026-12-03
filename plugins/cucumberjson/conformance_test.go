package main

// conformance_test.go — the first-party conformance gate (openspec
// add-plugin-platform): the cucumberjson plugin must hold the wire
// contract defined in plugins/conformance — handshake negotiation,
// health, format.describe/detect/convert over the REAL subprocess.

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/burgdev/testorama/plugins/conformance"
)

func buildBinary(wd, out string) ([]byte, error) {
	cmd := exec.CommandContext(context.Background(), "go", "build", "-o", out, ".") //nolint:gosec // test build of the package under test
	cmd.Dir = wd
	return cmd.CombinedOutput()
}

func TestConformance(t *testing.T) {
	dir := t.TempDir()
	// Materialize the plugin dir exactly as the dist ships it: the
	// repo's plugin.yaml + the freshly built binary.
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	manifest, err := os.ReadFile(filepath.Join(wd, "plugin.yaml")) //nolint:gosec // G304: the test's own working directory (os.Getwd, the package dir of the checkout) and the constant manifest name (fix-lint-gosec, R-LG-4)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "plugin.yaml"), manifest, 0o600); err != nil { //nolint:gosec // t.TempDir test path, no untrusted input
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "cucumberjson")
	if out, err := buildBinary(wd, bin); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	src := t.TempDir()
	raw, err := os.ReadFile(filepath.Join(wd, "testdata", "oracle", "reference", "names", "wellDefined.json")) //nolint:gosec // vendored oracle fixture
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "cucumber.json"), raw, 0o600); err != nil { //nolint:gosec // t.TempDir test path, no untrusted input
		t.Fatal(err)
	}
	conformance.Run(t, conformance.Config{
		Dir:           dir,
		Formats:       []string{"cucumberjson"},
		FixtureSource: func(*testing.T) string { return src },
		MinResults:    1,
	})
}

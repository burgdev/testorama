package version_test

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Integration: the built binary reports a version (bootstrap smoke, spec: project-scaffolding).
func TestBinaryReportsVersion(t *testing.T) {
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

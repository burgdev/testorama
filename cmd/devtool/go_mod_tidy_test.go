package main

// go_mod_tidy_test.go — THE MODULE FILES ARE TIDY (openspec
// fix-micro-2026-12-19, item 1): `go mod tidy -diff` answers nothing at the
// tip. The drift this pin closes: the MinIO suite moved to Garage (PR #39)
// and left `testcontainers-go/modules/minio` a required module, while
// `testcontainers-go` itself — imported directly by the Garage suite, a
// Postgres suite of the query package and the synthetic generator — sat in
// the indirect block; `go mod tidy -diff` answered 34 lines, and goreleaser's
// `before` hook (`go mod tidy`) rewrote go.mod and go.sum at every publish,
// after the git-state validation had already passed. Nothing compiled
// differently: the pin is on the committed files being what tidy writes,
// so the hook changes nothing and a Dependabot bump is reviewed as the
// diff it is.
//
// THE NAMED MUTANTS: M1 the tree at the drift (the stale minio require
// above, `testcontainers-go` below marked indirect, the two minio lines of
// go.sum) reds naming them; M2 a direct requirement spelled `// indirect`
// reds; M3 a stale go.sum line reds. The command runs bare: tidy compiles
// nothing, and the cell already holds the compile slot (the slot never
// nests).

import (
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// moduleRoot is the repository's root, relative to this package's
// directory (go test's working directory).
const moduleRoot = "../.."

// TestGoModTidyAnswersNothing pins that `go mod tidy -diff` answers
// nothing on the committed tree: go.mod and go.sum are what tidy writes.
func TestGoModTidyAnswersNothing(t *testing.T) {
	goBin, err := exec.LookPath("go")
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatalf("go is not on PATH under CI: the module files cannot be read")
		}
		t.Skip("go is not on PATH")
	}
	cmd := exec.Command(goBin, "mod", "tidy", "-diff") //nolint:gosec // G204: the Go toolchain of the PATH, a fixed subcommand, over the repository's own module; no untrusted input
	cmd.Dir = moduleRoot
	var stdout, stderr strings.Builder
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err = cmd.Run()
	code := 0
	var ee *exec.ExitError
	switch {
	case errors.As(err, &ee):
		code = ee.ExitCode()
	case err != nil:
		t.Fatalf("go mod tidy -diff: %v (stderr %s)", err, stderr.String())
	}
	if code != 0 || stdout.Len() > 0 {
		t.Fatalf("go mod tidy -diff answers %d line(s) at the tip (exit %d): go.mod and go.sum are not what tidy writes — apply `go mod tidy` and commit what it writes\n%s%s",
			strings.Count(stdout.String(), "\n"), code, stdout.String(), stderr.String())
	}
	if stderr.Len() > 0 {
		t.Logf("go mod tidy -diff wrote to stderr (exit 0):\n%s", stderr.String())
	}
}

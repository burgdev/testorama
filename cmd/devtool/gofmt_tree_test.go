package main

// gofmt_tree_test.go — THE GO FILES ARE GOFMT-CLEAN (openspec
// fix-micro-2026-12-25, item 2): `gofmt -l` over the tree's Go files prints
// nothing. The drift this pin closes: `internal/db/ingestplans.go` and
// `internal/db/upgrade_00068_test.go` landed gofmt-dirty, and nothing
// reddened — CI's `fmt` recipe rewrites (`gofmt -w`) and never compares.
//
// THE WALK reads the files, not `git ls-files`, so a committed-tree
// archive (no .git) reads the same, and a lane's new file is read before
// it is added. Four directory names are not the tree's: `.git`,
// `node_modules` (third-party), `_work` (git-ignored scratch) and `.claude`
// (agent worktrees, whole copies of the repository). Every other directory
// is read, `_overlay` and `.semgrep` with their tracked Go files.
//
// THE NAMED MUTANT: any tracked Go file off gofmt's form (the two files
// above as they stood at `14bdbdf5`) reds naming it.

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestGofmtCleanTree pins that `gofmt -l` answers nothing over the tree's Go
// files, with the gofmt of the toolchain the module selects.
func TestGofmtCleanTree(t *testing.T) {
	goBin, err := exec.LookPath("go")
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatalf("go is not on PATH under CI: the Go files cannot be read")
		}
		t.Skip("go is not on PATH")
	}
	env := exec.Command(goBin, "env", "GOROOT") //nolint:gosec // G204: the Go toolchain of the PATH, a fixed subcommand
	env.Dir = moduleRoot
	goroot, err := env.Output()
	if err != nil {
		t.Fatalf("go env GOROOT: %v", err)
	}
	var files []string
	err = filepath.WalkDir(moduleRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "node_modules", "_work", ".claude":
				return filepath.SkipDir
			}
			return nil
		}
		if d.Type().IsRegular() && strings.HasSuffix(d.Name(), ".go") {
			rel, err := filepath.Rel(moduleRoot, path)
			if err != nil {
				return err
			}
			files = append(files, rel)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk the tree: %v", err)
	}
	if len(files) == 0 {
		t.Fatal("the walk found no Go file: the pin would pass on nothing")
	}
	gofmt := filepath.Join(strings.TrimSpace(string(goroot)), "bin", "gofmt")
	cmd := exec.Command(gofmt, append([]string{"-l"}, files...)...) //nolint:gosec // G204: the toolchain's own gofmt over the repository's own files
	cmd.Dir = moduleRoot
	var stdout, stderr strings.Builder
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("gofmt -l: %v\n%s", err, stderr.String())
	}
	if stdout.Len() > 0 {
		t.Fatalf("gofmt -l names %d file(s) over %d Go files — apply `gofmt -w` to each and commit what it writes\n%s",
			strings.Count(stdout.String(), "\n"), len(files), stdout.String())
	}
}

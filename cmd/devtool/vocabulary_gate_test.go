package main

// vocabulary_gate_test.go — THE VOCABULARY GATE READS A LANE'S NEW FILES
// (openspec fix-micro-2026-12-29-docs-and-gates, item 4). The blind spot
// this pin closes: the gate walked `git ls-files`, so a file not yet added
// passed it unseen.
//
// THE NAMED MUTANTS: the walk without `--others` reds the untracked cell;
// without `--exclude-standard` it reds the ignored cell.

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const vocabularyScript = "../../scripts/check-vocabulary.sh"

// bannedWord is spelled in two halves: the gate walks this file too.
const bannedWord = "laun" + "ch"

// TestVocabularyGateWalksUntrackedFiles runs the gate over a scratch
// repository: tracked clean files, then one planted word per cell.
func TestVocabularyGateWalksUntrackedFiles(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skipf("bash is not on PATH (%v)", err)
	}
	git, err := exec.LookPath("git")
	if err != nil {
		t.Skipf("git is not on PATH (%v)", err)
	}
	script, err := os.ReadFile(vocabularyScript)
	if err != nil {
		t.Fatalf("the script is gone: %v", err)
	}
	for _, cell := range []struct {
		name, planted string
		red           bool
	}{
		{"a clean tree passes", "", false},
		{"an untracked file reds", "new.md", true},
		{"an ignored file passes", "scratch.ignored", false},
	} {
		t.Run(cell.name, func(t *testing.T) {
			root := t.TempDir()
			write := func(name, body string) {
				path := filepath.Join(root, name)
				if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(body), 0o600); err != nil { //nolint:gosec // G703: a fixed name under the test's own scratch directory
					t.Fatal(err)
				}
			}
			run := func(args ...string) {
				cmd := exec.Command(git, args...) //nolint:gosec // G204: fixed git verbs over the test's scratch repository
				cmd.Dir = root
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("git %v: %v\n%s", args, err, out)
				}
			}
			write("scripts/check-vocabulary.sh", string(script))
			write(".gitignore", "*.ignored\n")
			for i := range 10 { // the gate refuses a walk of fewer than ten files
				write(fmt.Sprintf("filler-%d.md", i), "testrun\n")
			}
			run("init", "-q")
			run("add", "-A")
			if cell.planted != "" {
				write(cell.planted, "the "+bannedWord+" list\n")
			}
			cmd := exec.Command(bash, filepath.Join(root, "scripts", "check-vocabulary.sh")) //nolint:gosec // G204: the repository's own script, copied into the test's scratch tree
			cmd.Dir = root
			out, err := cmd.CombinedOutput()
			if cell.red {
				if err == nil || !strings.Contains(string(out), "vocab: "+cell.planted+":") {
					t.Fatalf("the gate passed a planted word in %s: err %v\n%s", cell.planted, err, out)
				}
				return
			}
			if err != nil || !strings.Contains(string(out), "vocab: OK") {
				t.Fatalf("the gate refused a tree with no word it walks: err %v\n%s", err, out)
			}
		})
	}
}

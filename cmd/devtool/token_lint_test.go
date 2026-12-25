package main

// token_lint_test.go — THE TOKEN LINT'S VERDICT IS THE TREE'S (openspec
// fix-micro-2026-12-25, item 1). The drift this pin closes: the lint asked
// `printf … | grep -qxF` under `pipefail`; grep leaves at its match, printf
// may then die of SIGPIPE, and a defined token read as MISSING (2 of 20,000
// runs on the tree's own list). The pin does not wait for the race: it gives
// the lint a definitions list far larger than a pipe's buffer, the
// referenced token sorting first, so the pipe form fails every time.
//
// THE NAMED MUTANT: the membership test back in its pipe form reds, naming
// a defined token as missing.

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// designLintScript is scripts/token-lint.sh, relative to this package's directory
// (go test's working directory).
const designLintScript = "../../scripts/token-lint.sh"

// TestTokenLintReadsADefinedTokenAsDefined runs the lint over a scratch tree
// (the script cds to its own parent's parent) and expects its OK.
func TestTokenLintReadsADefinedTokenAsDefined(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skipf("bash is not on PATH (%v)", err)
	}
	script, err := os.ReadFile(designLintScript)
	if err != nil {
		t.Fatalf("the script is gone: %v", err)
	}
	var defs strings.Builder
	defs.WriteString(":root {\n  --tor-a-first: 1px;\n")
	for i := range 8000 { // about 250 KiB of names: several pipe buffers
		fmt.Fprintf(&defs, "  --tor-filler-token-name-%05d: 1px;\n", i)
	}
	defs.WriteString("}\n")
	root := t.TempDir()
	for name, body := range map[string]string{
		"scripts/token-lint.sh":     string(script),
		"web/src/styles/tokens.css": defs.String(),
		"web/src/styles/brand.css":  "",
		"web/src/a.css":             ".a { width: var(--tor-a-first); }\n",
		"web/index.html":            "<!doctype html>\n",
	} {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	out, err := exec.Command(bash, filepath.Join(root, "scripts", "token-lint.sh")).CombinedOutput() //nolint:gosec // G204: the repository's own script, copied into the test's scratch tree
	if err != nil || !strings.Contains(string(out), "token-lint: OK") {
		t.Fatalf("the lint over a tree whose one referenced token is defined: err %v\n%.2000s", err, out)
	}
}

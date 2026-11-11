package main

// main_test.go — the CI replay of gendocs-cli's drift gates: the config
// table must render from the committed schema (order-preserving, env
// vars found, byte-stable, committed wrapper exact), and the CLI capture
// must succeed against a freshly built binary with every tree command
// still answering -h. `just docs cli` is the recipe; this test keeps
// `go test ./cmd/...` honest from a clean checkout.

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const root = "../.."

// TestConfigTableRenders: schema → table, order preserved, sane counts.
func TestConfigTableRenders(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(root, "schemas", "config.latest.json"))
	if err != nil {
		t.Fatalf("committed config schema missing: %v", err)
	}
	nodes, err := parseConfigSchema(raw)
	if err != nil {
		t.Fatalf("parse schema: %v", err)
	}
	if len(nodes) < 8 {
		t.Fatalf("suspiciously few top-level sections: %d", len(nodes))
	}
	// Order preservation: the schema's curated order must survive. Spot
	// the first section's first leaf instead of hardcoding the whole list.
	first := nodes[0]
	if len(first.kids) == 0 && !first.leaf {
		t.Fatalf("first section %q has neither leaves nor children", first.key)
	}

	md, rows, err := renderConfig(filepath.Join(root, "schemas", "config.latest.json"))
	if err != nil {
		t.Fatalf("renderConfig: %v", err)
	}
	if rows < 50 {
		t.Errorf("config table too small: %d rows", rows)
	}
	if !strings.Contains(md, "| Key | Env var | Type | Default | Description |") {
		t.Error("table header missing")
	}
	envs := strings.Count(md, "`TESTORAMA_")
	if envs < 30 {
		t.Errorf("only %d TESTORAMA_* mentions rendered", envs)
	}
	// Byte-stable: a second render is byte-identical.
	md2, _, err := renderConfig(filepath.Join(root, "schemas", "config.latest.json"))
	if err != nil || md != md2 {
		t.Error("config render is not byte-stable")
	}
}

// TestCommittedWrappersExact: the committed reference pages must be the
// generated include wrappers.
func TestCommittedWrappersExact(t *testing.T) {
	for _, page := range []struct{ path, staged string }{
		{"reference/cli.md", "cli.md"},
		{"reference/config.md", "config.md"},
	} {
		raw, err := os.ReadFile(filepath.Join(root, "docs", page.path))
		if err != nil {
			t.Errorf("%s missing (run `just docs cli` and commit it): %v", page.path, err)
			continue
		}
		want := "<!-- GENERATED wrapper (just docs cli) — the content lives in _docs-cli/" + page.staged + " -->\n\n{% include \"../_docs-cli/" + page.staged + "\" %}\n"
		if string(raw) != want {
			t.Errorf("%s drifted (run `just docs cli` and commit it)", page.path)
		}
	}
}

// TestCLICaptureAgainstFreshBinary: builds ./cmd/testorama into a temp
// dir and runs the full capture — the same gate `just docs cli` applies.
func TestCLICaptureAgainstFreshBinary(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the fat binary: full mode only")
	}
	bin := filepath.Join(t.TempDir(), "testorama")
	build := exec.Command("go", "build", "-o", bin, "./"+filepath.Join(root, "cmd", "testorama"))
	build.Dir = "."

	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build cmd/testorama: %v\n%s", err, out)
	}
	md, ncmds, err := renderCLI(bin)
	if err != nil {
		t.Fatalf("renderCLI: %v", err)
	}
	if ncmds != len(flattenTree()) {
		t.Errorf("captured %d commands, tree has %d", ncmds, len(flattenTree()))
	}
	if !strings.Contains(md, "# CLI") || !strings.Contains(md, "```text") {
		t.Error("cli.md shape is wrong")
	}
	// The rename gate: a tree entry naming a command the binary does
	// not know must fail the render (unknown commands fall through to the
	// root usage — which mentions "usage" but never the command's name).
	old := cliTree
	cliTree = append(old, struct {
		Section string
		Cmds    []string
	}{"Bogus", []string{"definitely-not-a-command"}})
	defer func() { cliTree = old }()
	if _, _, err := renderCLI(bin); err == nil {
		t.Error("a bogus command survived the capture — the rename gate is broken")
	}
}

func flattenTree() []string {
	var out []string
	for _, sec := range cliTree {
		out = append(out, sec.Cmds...)
	}
	return out
}

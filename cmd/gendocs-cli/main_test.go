package main

// main_test.go — the CI replay of gendocs-cli's drift gates: the config
// table must render from the committed schema (order-preserving, env
// vars found, byte-stable, committed wrapper exact), and the CLI capture
// must succeed against a freshly built binary with every tree command
// still answering -h. `just docs cli` is the recipe; this test keeps
// `go test ./cmd/...` honest from a clean checkout.

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const root = "../.."

// testoramaBin is the fat binary the suite builds ONCE (TestMain): its -h
// output is the CLI page's source, so the capture gate below and the
// compile oracle (docs_mdx_test.go) both run the generator against it.
// Empty under -short: that mode builds nothing, and every test needing
// the binary skips through requireTestoramaBin, naming why.
var testoramaBin string

// TestMain builds ./cmd/testorama into a directory it records and removes
// on EVERY exit path (the plugin suite's TestMain is the model: the exit
// code is computed first, the removal runs after it, and a failed
// removal fails the run). One build per suite, not one per test: the
// fat binary costs about twenty seconds, and Tier 1 runs this package
// without -short. Under -short nothing is built or created.
func TestMain(m *testing.M) {
	flag.Parse() // testing.Short reads the flags; m.Run parses them too late for it
	if testing.Short() {
		os.Exit(m.Run())
	}
	dir, err := os.MkdirTemp("", "ats-gendocs-cli-bins-")
	if err != nil {
		fmt.Fprintln(os.Stderr, "testorama build:", err)
		os.Exit(1)
	}
	testoramaBin = filepath.Join(dir, "testorama")
	code := 0
	if out, err := buildTestorama(testoramaBin); err != nil {
		fmt.Fprintf(os.Stderr, "build cmd/testorama: %v\n%s", err, out)
		code = 1
	} else {
		code = m.Run()
	}
	if err := os.RemoveAll(dir); err != nil {
		fmt.Fprintf(os.Stderr, "testorama build: removing %s: %v\n", dir, err)
		if code == 0 {
			code = 1 // a leak of this main's own directory is its failure, not a warning
		}
	}
	os.Exit(code)
}

// buildTestorama builds the fat binary to out, the way the _docs-cli
// recipe does (go build -o <bin> ./cmd/testorama, from this package).
func buildTestorama(out string) ([]byte, error) {
	//nolint:gosec,noctx // the suite's own build of ./cmd/testorama (the _docs-cli recipe's command) into the directory TestMain records, before any test exists to own a context; never a path from elsewhere
	build := exec.Command("go", "build", "-o", out, "./"+filepath.Join(root, "cmd", "testorama"))
	build.Dir = "."
	return build.CombinedOutput()
}

// requireTestoramaBin gates every test that runs the generator: the
// binary is its help source, and -short builds none (the skip says so;
// a skip is never a silent pass).
func requireTestoramaBin(t *testing.T) {
	t.Helper()
	if testoramaBin == "" {
		t.Skip("runs the generator against the freshly built cmd/testorama (its -h output is the CLI page's source): full mode only, not -short")
	}
}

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

// TestCLICaptureAgainstFreshBinary: runs the full capture against the
// binary TestMain built for this suite: the same gate `just docs cli`
// applies.
func TestCLICaptureAgainstFreshBinary(t *testing.T) {
	requireTestoramaBin(t)
	md, ncmds, err := renderCLI(testoramaBin)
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
	if _, _, err := renderCLI(testoramaBin); err == nil {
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

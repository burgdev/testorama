package full

// serve_test.go — regression pin for fix-micro-2026-12-13-b: the `serve`
// subcommand's usage, example, flag-set name, starter-config comments,
// and `testo init` guidance banner spell `serve` lowercase (matching
// cmd/testorama.main's lowercase-only dispatcher, which rejects
// `testorama Serve` with exit 2).

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

var capitalizedServeToken = regexp.MustCompile(`\bServe\b`)

// captureStream swaps *stream (os.Stdout or os.Stderr) for a pipe while
// fn runs, draining concurrently so writes never block, and restores
// *stream on every exit path.
func captureStream(t *testing.T, stream **os.File, fn func() error) (string, error) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	orig := *stream
	*stream = w
	restored := false
	restore := func() {
		if !restored {
			*stream = orig
			restored = true
		}
	}
	t.Cleanup(func() {
		restore()
		_ = w.Close()
		_ = r.Close()
	})

	type readResult struct {
		body string
		err  error
	}
	done := make(chan readResult, 1)
	go func() {
		b, rerr := io.ReadAll(r)
		done <- readResult{body: string(b), err: rerr}
	}()

	runErr := fn()
	restore()
	if err := w.Close(); err != nil {
		t.Fatalf("close pipe writer: %v", err)
	}
	res := <-done
	if err := r.Close(); err != nil {
		t.Fatalf("close pipe reader: %v", err)
	}
	if res.err != nil {
		t.Fatalf("read captured stream: %v", res.err)
	}
	return res.body, runErr
}

// TestServeUsageLowercase pins all six sites fixed in
// fix-micro-2026-12-13-b:
//   - `testorama serve -h` usage and example lines (serve.go),
//   - `starterConfig()` comments and `Init` post-write banner (init.go),
//   - every string literal in serve.go and init.go (including
//     pflag.NewFlagSet("serve", ...), which fs.Usage shadows at runtime).
//
// Reverting any one of the six strings back to capitalized `Serve` fails
// this test.
func TestServeUsageLowercase(t *testing.T) {
	t.Run("serve -h renders lowercase invocation and example", func(t *testing.T) {
		out, err := captureStream(t, &os.Stderr, func() error {
			return Serve([]string{"-h"})
		})
		if err != nil {
			t.Fatalf("Serve(-h): %v", err)
		}
		for _, want := range []string{
			"usage: testorama serve [--addr ADDR] [--insecure] [--no-migrate] [flags]",
			"testorama serve --addr 0.0.0.0:8080 --insecure",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("serve -h output missing %q:\n%s", want, out)
			}
		}
		if capitalizedServeToken.MatchString(out) {
			t.Errorf("serve -h output contains capitalized Serve token:\n%s", out)
		}
	})

	t.Run("init starter config and banner spell serve lowercase", func(t *testing.T) {
		cfg := starterConfig()
		for _, want := range []string{
			"restart `serve` to apply edits.",
			"serve prints the bound URL at boot.",
		} {
			if !strings.Contains(cfg, want) {
				t.Errorf("starterConfig() missing %q", want)
			}
		}
		if capitalizedServeToken.MatchString(cfg) {
			t.Errorf("starterConfig() contains capitalized Serve token:\n%s", cfg)
		}

		dir := t.TempDir()
		oldWD, err := os.Getwd()
		if err != nil {
			t.Fatalf("getwd: %v", err)
		}
		t.Cleanup(func() { _ = os.Chdir(oldWD) })
		if err := os.Chdir(dir); err != nil {
			t.Fatalf("chdir: %v", err)
		}
		out, runErr := captureStream(t, &os.Stdout, func() error {
			return Init([]string{})
		})
		if runErr != nil {
			t.Fatalf("Init(): %v", runErr)
		}
		if !strings.Contains(out, "testorama serve") {
			t.Errorf("Init() banner missing lowercase 'testorama serve':\n%s", out)
		}
		if capitalizedServeToken.MatchString(out) {
			t.Errorf("Init() banner contains capitalized Serve token:\n%s", out)
		}
	})

	t.Run("serve.go and init.go string literals carry no capitalized Serve token", func(t *testing.T) {
		fset := token.NewFileSet()
		serveFile, err := parser.ParseFile(fset, "serve.go", nil, 0)
		if err != nil {
			t.Fatalf("parse serve.go: %v", err)
		}
		initFile, err := parser.ParseFile(fset, "init.go", nil, 0)
		if err != nil {
			t.Fatalf("parse init.go: %v", err)
		}

		checked := 0
		for _, file := range []*ast.File{serveFile, initFile} {
			ast.Inspect(file, func(n ast.Node) bool {
				lit, ok := n.(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					return true
				}
				checked++
				val, uerr := strconv.Unquote(lit.Value)
				if uerr != nil {
					t.Errorf("%s: unquote %s: %v", fset.Position(lit.Pos()), lit.Value, uerr)
					return true
				}
				if capitalizedServeToken.MatchString(val) {
					t.Errorf("%s: string literal %q contains capitalized Serve token", fset.Position(lit.Pos()), val)
				}
				return true
			})
		}
		if checked < 10 {
			t.Fatalf("inspected only %d string literals across serve.go and init.go; expected >= 10", checked)
		}
	})
}

package wait

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// ORACLE (e), THE ZONE H GUARD (design section 10; law L4).
//
// internal/testutil is a test-only package: it ships no product code.
// Two independent legs keep it so, and the guard refuses to pass when
// either one walks nothing (its counts are logged, and a count below
// its floor fails the test):
//
//   - THE WALK: every non-test Go file under cmd/ and internal/ is read
//     for its imports (parsed, not grepped, so a comment cannot lie;
//     imports only, so the leg costs a second under -race and not seven,
//     and a build-ignored file go build accepts is not named as broken);
//     none may import a path under internal/testutil. Files under
//     internal/testutil itself are skipped: a helper may use a sibling.
//   - THE CLOSURE: go list -deps of the product binaries names no
//     package under internal/testutil. This leg sees a product import
//     from anywhere in the module, web/ included, which the walk does
//     not read.
//
// THE MUTANT, recorded in the change: a blank import of this package
// planted in a product file of an ISOLATED COPY (git archive HEAD under
// $TMPDIR/ats-helper-mut, never a probe in the shared tree) fails both
// legs, naming the file and the package.
func TestZoneHNoProductFileImportsTestutil(t *testing.T) {
	root := repoRoot(t)
	module := moduleName(t, root)
	testutil := module + "/internal/testutil"
	isTestutil := func(p string) bool { return p == testutil || strings.HasPrefix(p, testutil+"/") }

	// Leg 1: the walk.
	var files, hits []string
	for _, dir := range []string{"cmd", "internal"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, d fs.DirEntry, err error) error {
			switch {
			case err != nil:
				return err
			case d.IsDir():
				if path == filepath.Join(root, "internal", "testutil") {
					return filepath.SkipDir
				}
				return nil
			case !strings.HasSuffix(path, ".go"), strings.HasSuffix(path, "_test.go"):
				return nil
			}
			files = append(files, path)
			for _, imp := range importsOf(t, path) {
				if isTestutil(imp) {
					hits = append(hits, "walk: "+rel(root, path)+" imports "+imp)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatalf("walking %s: %v", dir, err)
		}
	}
	if len(files) < minProductFiles {
		t.Fatalf("walked only %d product files under cmd/ and internal/ (floor %d): the walk is broken, refusing to pass",
			len(files), minProductFiles)
	}

	// Leg 2: the closure.
	//nolint:gosec // go from PATH with the constant binary list, in the module root this test found: nothing is tainted
	cmd := exec.CommandContext(t.Context(), "go", append([]string{"list", "-deps"}, productBinaries...)...)
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go list -deps %s: %v\n%s", strings.Join(productBinaries, " "), err, out)
	}
	pkgs := strings.Fields(string(out))
	if len(pkgs) < minClosurePackages {
		t.Fatalf("go list -deps named %d packages (floor %d): it did not run in the module, refusing to pass",
			len(pkgs), minClosurePackages)
	}
	inClosure := make(map[string]bool, len(pkgs))
	for _, p := range pkgs {
		inClosure[p] = true
		if isTestutil(p) {
			hits = append(hits, "go list -deps: "+p+" is in the product closure")
		}
	}
	for _, bin := range productBinaries {
		if path := module + "/" + strings.TrimPrefix(bin, "./"); !inClosure[path] {
			t.Fatalf("go list -deps did not name %s: the closure leg read another module", path)
		}
	}
	for _, h := range hits {
		t.Errorf("zone H: %s", h)
	}
	t.Logf("zone H: %d product files under cmd/ and internal/ and %d packages in the closure of %s walked; %d import(s) of %s found",
		len(files), len(pkgs), strings.Join(productBinaries, " "), len(hits), testutil)
}

// productBinaries are the mains the justfile ships: the fat binary, the
// server binary, and the thin CI client (bin/testo-client, _build-thin).
// The dev-only tools under cmd/ (devtool, gendocs-cli) are covered by the
// walk leg alone.
var productBinaries = []string{"./cmd/testorama", "./cmd/testorama-srv", "./cmd/testo-client"}

// The floors of the two legs, law L4's "refuse to pass when it walks
// nothing": the tree holds several hundred product files and the closure
// several hundred packages; a count below these means the leg broke.
const (
	minProductFiles    = 100
	minClosurePackages = 100
)

// importsOf returns the file's import paths with parser.ImportsOnly: the
// package clause and the import block, the part go list reads too and
// all the walk needs. The body is left unparsed, which is the saving (a
// full parse of the tree cost seven seconds under -race on every just
// check; this costs one). What the full parse saw beyond the imports was
// a compiled file's broken body, which was never this guard's subject:
// go build and go vet fail on that file (go list -deps does not, so the
// closure leg never did), and just check builds. The full parse also
// failed a build-ignored file (//go:build ignore, run with go run) over
// a trailing import no build reads, a false failure go build does not
// share. The parser does not evaluate build constraints, so a
// build-ignored file's imports ARE read here: that file is the one
// go list skips, and the walk alone names it. A file whose package
// clause or import block does not parse still fails the test.
func importsOf(t *testing.T, path string) []string {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
	if err != nil {
		t.Errorf("%s does not parse: %v", path, err)
		return nil
	}
	var out []string
	for _, imp := range f.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			t.Errorf("%s: import path %s does not unquote: %v", path, imp.Path.Value, err)
			continue
		}
		out = append(out, p)
	}
	return out
}

// repoRoot walks up from the test's directory to go.mod (the precedent:
// migrations_complete_test.go).
func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found above the test dir")
		}
		dir = parent
	}
}

// moduleName reads the module line of the root's go.mod.
func moduleName(t *testing.T, root string) string {
	t.Helper()
	//nolint:gosec // go.mod at the module root this test walked up to: nothing is tainted
	data, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "module ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "module "))
		}
	}
	t.Fatalf("go.mod in %s has no module line", root)
	return ""
}

func rel(root, path string) string {
	r, err := filepath.Rel(root, path)
	if err != nil {
		return path
	}
	return r
}

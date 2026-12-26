package main

// caller_path_test.go — THE STATIC PIN of the path law (openspec
// improve-build-time, P9; the test-harness requirement "A test finds
// the repository from its working directory"). Under -trimpath, which
// the devtool sets (cap.go), the compiler records module paths, not
// directories: a path built from them names no file. CI runs without
// the flag and would never see such a helper, so the pin reads the
// sources instead.
//
// WHAT IT READS: every Go file of the module that is a test file or
// imports "testing" (a test-support package's helpers).
// WHAT IT REFUSES: every way to a compiler file name: runtime.Caller,
// runtime.Callers, runtime.CallersFrames (a frame's File) and any
// .FileLine call (runtime.Func's).
// THE NAMED LIST holds the files that read such names and build no path
// from them, each with its reason; an entry that no longer needs to be
// there reds too.
//
// THE NAMED MUTANT: one of the four cured helpers reverted to
// runtime.Caller.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// compilerNameReaders is the named list: module-relative file → why its
// use is lawful.
var compilerNameReaders = map[string]string{
	"internal/server/env_boot_test.go": "askingRoot names the root that asked for a boot by its frame's BASE name; it opens nothing",
}

// compilerNameUses lists the calls in one file that answer with a
// compiler file name, as "line: call".
func compilerNameUses(fset *token.FileSet, af *ast.File) []string {
	runtimeName := ""
	for _, imp := range af.Imports {
		if path, err := strconv.Unquote(imp.Path.Value); err != nil || path != "runtime" {
			continue
		}
		runtimeName = "runtime"
		if imp.Name != nil {
			runtimeName = imp.Name.Name
		}
	}
	var uses []string
	ast.Inspect(af, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		x, _ := sel.X.(*ast.Ident)
		fromRuntime := x != nil && runtimeName != "" && x.Name == runtimeName &&
			slices.Contains([]string{"Caller", "Callers", "CallersFrames"}, sel.Sel.Name)
		if fromRuntime || sel.Sel.Name == "FileLine" {
			uses = append(uses, strconv.Itoa(fset.Position(sel.Pos()).Line)+": ."+sel.Sel.Name)
		}
		return true
	})
	return uses
}

// isTestSide reports whether a file is a test file or imports testing.
func isTestSide(name string, af *ast.File) bool {
	if strings.HasSuffix(name, "_test.go") {
		return true
	}
	return slices.ContainsFunc(af.Imports, func(imp *ast.ImportSpec) bool { return imp.Path.Value == `"testing"` })
}

func TestNoTestBuildsAPathFromACompilerFileName(t *testing.T) {
	t.Parallel()
	root := filepath.Join("..", "..")
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("repo root %q missing go.mod: %v", root, err)
	}
	read := 0
	listed := map[string]bool{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			// what the go command itself does not build, and node's trees
			n := d.Name()
			if path != root && (strings.HasPrefix(n, ".") || strings.HasPrefix(n, "_") || n == "testdata" || n == "node_modules") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".go") {
			return nil
		}
		fset := token.NewFileSet()
		af, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		if !isTestSide(d.Name(), af) {
			return nil
		}
		read++
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		uses := compilerNameUses(fset, af)
		if len(uses) == 0 {
			return nil
		}
		if _, ok := compilerNameReaders[rel]; ok {
			listed[rel] = true
			return nil
		}
		for _, u := range uses {
			t.Errorf("%s:%s reads a compiler file name: under -trimpath it is a module path and no file. Find the repository from the working directory (go test sets it to the package's), or name the file in compilerNameReaders with its reason", rel, u)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if read == 0 {
		t.Fatal("no test file read: the walk is broken")
	}
	for rel := range compilerNameReaders {
		if !listed[rel] {
			t.Errorf("compilerNameReaders names %s, which no longer reads a compiler file name: remove the entry", rel)
		}
	}
}

// TestCompilerNameUses pins the reader itself on each spelling it
// refuses, and on the lookalikes it must leave alone.
func TestCompilerNameUses(t *testing.T) {
	t.Parallel()
	src := `package x
import (
	rt "runtime"
	"testing"
)
func f(t *testing.T) {
	rt.Caller(0)
	rt.Callers(0, nil)
	rt.CallersFrames(nil)
	rt.FuncForPC(0).FileLine(0)
	rt.FuncForPC(0).Name()
	_ = rt.GOOS
	other.Caller(0)
}
`
	fset := token.NewFileSet()
	af, err := parser.ParseFile(fset, "x.go", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"7: .Caller", "8: .Callers", "9: .CallersFrames", "10: .FileLine"}
	if got := compilerNameUses(fset, af); !slices.Equal(got, want) {
		t.Errorf("uses = %v, want %v", got, want)
	}
	if !isTestSide("x.go", af) {
		t.Error("a file that imports testing is test side")
	}
}

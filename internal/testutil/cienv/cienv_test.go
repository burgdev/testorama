package cienv

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestVarsSortedUniqueAndCloned(t *testing.T) {
	got := Vars()
	if len(got) == 0 {
		t.Fatal("Vars() is empty")
	}
	if !slices.IsSorted(got) {
		t.Fatalf("Vars() is not sorted: %v", got)
	}
	for i := 1; i < len(got); i++ {
		if got[i] == got[i-1] {
			t.Fatalf("Vars() carries duplicate %q", got[i])
		}
	}
	orig0 := got[0]
	got[0] = "MUTATED_CALLER_COPY"
	if again := Vars(); again[0] != orig0 {
		t.Fatalf("mutating Vars() copy affected package state: got %q, want %q", again[0], orig0)
	}
}

func TestScrubClearsAllVarsAndRestores(t *testing.T) {
	const keepKey = "TESTORAMA_CIENV_KEEP_SENTINEL"
	const keepVal = "preserve=me"
	t.Setenv(keepKey, keepVal)

	all := Vars()
	// Split across three pre-test states: non-empty, explicitly empty, and absent.
	nonEmpty := all[0 : len(all)-2]
	emptyKey := all[len(all)-2]
	absentKey := all[len(all)-1]

	for _, k := range nonEmpty {
		t.Setenv(k, "sentinel-"+k)
	}
	t.Setenv(emptyKey, "")
	t.Setenv(absentKey, "")
	if err := os.Unsetenv(absentKey); err != nil {
		t.Fatalf("setup unset %s: %v", absentKey, err)
	}

	t.Run("scrubbed", func(t *testing.T) {
		Scrub(t)
		for _, k := range all {
			if v, ok := os.LookupEnv(k); ok {
				t.Errorf("Scrub left %s=%q in process env", k, v)
			}
		}
		for _, kv := range os.Environ() {
			key, _, found := strings.Cut(kv, "=")
			if found {
				if _, drop := varSet[key]; drop {
					t.Errorf("Scrub left %q in os.Environ()", kv)
				}
			}
		}
		if got := os.Getenv(keepKey); got != keepVal {
			t.Errorf("Scrub altered unrelated %s=%q, want %q", keepKey, got, keepVal)
		}
	})

	// After subtest cleanup, every prior present/absent state must be restored.
	for _, k := range nonEmpty {
		want := "sentinel-" + k
		if got, ok := os.LookupEnv(k); !ok || got != want {
			t.Errorf("after Scrub cleanup, %s = (%q, %v), want (%q, true)", k, got, ok, want)
		}
	}
	if got, ok := os.LookupEnv(emptyKey); !ok || got != "" {
		t.Errorf("after Scrub cleanup, empty key %s = (%q, %v), want (\"\", true)", emptyKey, got, ok)
	}
	if got, ok := os.LookupEnv(absentKey); ok {
		t.Errorf("after Scrub cleanup, absent key %s = (%q, true), want absent", absentKey, got)
	}
	if got := os.Getenv(keepKey); got != keepVal {
		t.Errorf("after Scrub cleanup, %s=%q, want %q", keepKey, got, keepVal)
	}
}

func TestCleanEnvironStripsAllCIVarsAndPreservesRest(t *testing.T) {
	in := []string{
		"PATH=/usr/bin:/bin",
		"GITHUB_ACTIONS=true",
		"TESTORAMA_PROJECT=demo",
		"MY_KV=a=b=c",
		"GITHUB_UNRELATED_CUSTOM=keep",
	}
	for _, k := range Vars() {
		in = append(in, k+"=ci-val-"+k)
	}
	// Duplicate entry of a CI variable must also be dropped.
	in = append(in, "GITHUB_ACTIONS=false", "TMPDIR=/home/runner/.tmp-ci")
	snapshot := slices.Clone(in)

	got := CleanEnviron(in)
	want := []string{
		"PATH=/usr/bin:/bin",
		"TESTORAMA_PROJECT=demo",
		"MY_KV=a=b=c",
		"GITHUB_UNRELATED_CUSTOM=keep",
		"TMPDIR=/home/runner/.tmp-ci",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("CleanEnviron mismatch:\n got: %v\nwant: %v", got, want)
	}
	if !slices.Equal(in, snapshot) {
		t.Fatalf("CleanEnviron mutated caller slice")
	}
}

// TestBidirectionalExactSetGuardOverProductDetectors pins cienv.Vars()
// bidirectionally to the four product CI-environment detector sites by
// parsing their source AST (openspec fix-runner-exposed-tests):
//   - any variable a detector reads that Vars() misses fails (M-CI-DRIFT);
//   - any stale entry in Vars() no detector reads fails (M-CI-DEAD);
//   - each guarded symbol enforces a non-zero floor so a renamed or emptied
//     detector symbol cannot pass silently.
func TestBidirectionalExactSetGuardOverProductDetectors(t *testing.T) {
	root := repoRoot(t)

	vcsVars := extractCallLiteralsFromVar(t, filepath.Join(root, "internal", "vcs", "vcs.go"), "providers", "", "get")
	watchVars := extractCallLiteralsFromFunc(t, filepath.Join(root, "internal", "commands", "watch.go"), "executorFromEnv", "os", "Getenv")
	cliVars := extractSliceLiteralsFromVar(t, filepath.Join(root, "internal", "cli", "progressbar.go"), "ciEnvVars")
	dogBuildVars := extractCallLiteralsFromFunc(t, filepath.Join(root, "internal", "dogfood", "dogfood.go"), "buildContext", "os", "Getenv")
	dogWriteVars := extractCallLiteralsFromFunc(t, filepath.Join(root, "internal", "dogfood", "dogfood.go"), "writeContextFiles", "os", "Getenv")

	type site struct {
		label string
		vars  map[string]struct{}
	}
	sites := []site{
		{"internal/vcs/vcs.go:providers", vcsVars},
		{"internal/commands/watch.go:executorFromEnv", watchVars},
		{"internal/cli/progressbar.go:ciEnvVars", cliVars},
		{"internal/dogfood/dogfood.go:buildContext", dogBuildVars},
		{"internal/dogfood/dogfood.go:writeContextFiles", dogWriteVars},
	}

	detected := map[string]struct{}{}
	for _, s := range sites {
		if len(s.vars) == 0 {
			t.Errorf("detector symbol %s yielded 0 CI env variables (non-zero floor broken)", s.label)
		}
		for k := range s.vars {
			detected[k] = struct{}{}
		}
	}
	t.Logf("cienv guard counts: vcs.providers=%d commands.executorFromEnv=%d cli.ciEnvVars=%d dogfood.buildContext=%d dogfood.writeContextFiles=%d union=%d list=%d",
		len(vcsVars), len(watchVars), len(cliVars), len(dogBuildVars), len(dogWriteVars), len(detected), len(vars))

	var missing []string
	for k := range detected {
		if _, ok := varSet[k]; !ok {
			missing = append(missing, k)
		}
	}
	slices.Sort(missing)
	if len(missing) > 0 {
		t.Errorf("product CI detector reads variable(s) absent from cienv.Vars(): %v", missing)
	}

	var stale []string
	for _, k := range vars {
		if _, ok := detected[k]; !ok {
			stale = append(stale, k)
		}
	}
	slices.Sort(stale)
	if len(stale) > 0 {
		t.Errorf("cienv.Vars() carries stale variable(s) no product CI detector reads: %v", stale)
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("repo root (go.mod) not found above working directory")
		}
		dir = parent
	}
}

func parseSource(t *testing.T, path string) (*token.FileSet, *ast.File) {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	return fset, f
}

func findVarValue(t *testing.T, path, varName string) (*token.FileSet, ast.Expr) {
	t.Helper()
	fset, f := parseSource(t, path)
	for _, decl := range f.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.VAR {
			continue
		}
		for _, spec := range gd.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for i, name := range vs.Names {
				if name.Name == varName {
					if i >= len(vs.Values) {
						t.Fatalf("%s: var %s has no initializer", path, varName)
					}
					return fset, vs.Values[i]
				}
			}
		}
	}
	t.Fatalf("%s: var symbol %q not found", path, varName)
	return nil, nil
}

func findFuncBody(t *testing.T, path, funcName string) (*token.FileSet, *ast.BlockStmt) {
	t.Helper()
	fset, f := parseSource(t, path)
	for _, decl := range f.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if ok && fd.Recv == nil && fd.Name.Name == funcName {
			if fd.Body == nil {
				t.Fatalf("%s: func %s has no body", path, funcName)
			}
			return fset, fd.Body
		}
	}
	t.Fatalf("%s: func symbol %q not found", path, funcName)
	return nil, nil
}

// extractCallLiteralsFromVar inspects a package var initializer for calls to
// fnName("...") (or pkgName.fnName("...") when pkgName != "").
func extractCallLiteralsFromVar(t *testing.T, path, varName, pkgName, fnName string) map[string]struct{} {
	t.Helper()
	fset, expr := findVarValue(t, path, varName)
	return collectCallFirstArgStrings(t, fset, path, varName, expr, pkgName, fnName)
}

// extractCallLiteralsFromFunc inspects a function body for calls to
// pkgName.fnName("...") (or os.LookupEnv("...") alongside os.Getenv("...")).
func extractCallLiteralsFromFunc(t *testing.T, path, funcName, pkgName, fnName string) map[string]struct{} {
	t.Helper()
	fset, body := findFuncBody(t, path, funcName)
	return collectCallFirstArgStrings(t, fset, path, funcName, body, pkgName, fnName)
}

func collectCallFirstArgStrings(t *testing.T, fset *token.FileSet, path, sym string, node ast.Node, pkgName, fnName string) map[string]struct{} {
	t.Helper()
	out := map[string]struct{}{}
	ast.Inspect(node, func(n ast.Node) bool {
		ce, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if !matchesCall(ce.Fun, pkgName, fnName) {
			return true
		}
		if len(ce.Args) != 1 {
			t.Errorf("%s (%s): %s call at %s has %d args, want 1", path, sym, fnName, fset.Position(ce.Pos()), len(ce.Args))
			return true
		}
		lit, ok := ce.Args[0].(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			t.Errorf("%s (%s): non-literal env lookup at %s cannot be audited statically", path, sym, fset.Position(ce.Pos()))
			return true
		}
		val, err := strconv.Unquote(lit.Value)
		if err != nil {
			t.Errorf("%s (%s): unquote %s: %v", path, sym, lit.Value, err)
			return true
		}
		out[val] = struct{}{}
		return true
	})
	return out
}

func matchesCall(fun ast.Expr, pkgName, fnName string) bool {
	if pkgName == "" {
		id, ok := fun.(*ast.Ident)
		return ok && id.Name == fnName
	}
	sel, ok := fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	if !ok || pkg.Name != pkgName {
		return false
	}
	if sel.Sel.Name == fnName {
		return true
	}
	// Also catch os.LookupEnv if a detector switches from os.Getenv.
	return pkgName == "os" && fnName == "Getenv" && sel.Sel.Name == "LookupEnv"
}

// extractSliceLiteralsFromVar inspects a []string composite literal var.
func extractSliceLiteralsFromVar(t *testing.T, path, varName string) map[string]struct{} {
	t.Helper()
	fset, expr := findVarValue(t, path, varName)
	cl, ok := expr.(*ast.CompositeLit)
	if !ok {
		t.Fatalf("%s (%s): expected composite literal, got %T", path, varName, expr)
	}
	out := map[string]struct{}{}
	for _, elt := range cl.Elts {
		lit, ok := elt.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			t.Errorf("%s (%s): non-string element at %s", path, varName, fset.Position(elt.Pos()))
			continue
		}
		val, err := strconv.Unquote(lit.Value)
		if err != nil {
			t.Errorf("%s (%s): unquote %s: %v", path, varName, lit.Value, err)
			continue
		}
		out[val] = struct{}{}
	}
	return out
}

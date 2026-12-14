package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// TestE2EChildEnvIsolationGuard enforces the cmd/testorama child-environment
// wall statically across every *_test.go file in this package (openspec
// fix-runner-exposed-tests):
//   - os.Environ is allowed ONLY in e2eBaseEnv (which scrubs via cienv.CleanEnviron);
//   - os/exec.Command is allowed ONLY in e2eCommand, newE2EProc, and e2eRunEnv;
//   - os/exec.CommandContext is allowed ONLY in e2eCommandContext;
//   - os.StartProcess is forbidden everywhere in cmd/testorama tests;
//   - syscall.Exec is out of reach by construction (replaces the test process
//     itself instead of spawning a child, so no child environment exists).
//
// Every permitted site must also be observed (non-zero floor) so a renamed
// helper or broken walk cannot pass silently.
func TestE2EChildEnvIsolationGuard(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("read cmd/testorama dir: %v", err)
	}
	var testFiles []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), "_test.go") {
			testFiles = append(testFiles, e.Name())
		}
	}
	slices.Sort(testFiles)
	if len(testFiles) == 0 {
		t.Fatal("guard walked 0 *_test.go files under cmd/testorama; refusing to pass")
	}

	allowed := map[string]map[string]bool{
		"os.Environ":             {"e2eBaseEnv": true},
		"os/exec.Command":        {"e2eCommand": true, "newE2EProc": true, "e2eRunEnv": true},
		"os/exec.CommandContext": {"e2eCommandContext": true},
		"os.StartProcess":        {},
	}
	seenAllowed := map[string]int{}
	var listing []string

	fset := token.NewFileSet()
	for _, name := range testFiles {
		f, perr := parser.ParseFile(fset, name, nil, 0)
		if perr != nil {
			t.Fatalf("parse %s: %v", name, perr)
		}
		// Resolve actual import paths by local identifier (catches aliased imports).
		importPathByAlias := map[string]string{}
		for _, imp := range f.Imports {
			p, uerr := strconv.Unquote(imp.Path.Value)
			if uerr != nil {
				continue
			}
			alias := p
			if i := strings.LastIndex(p, "/"); i >= 0 {
				alias = p[i+1:]
			}
			if imp.Name != nil {
				alias = imp.Name.Name
			}
			importPathByAlias[alias] = p
		}

		// Track enclosing top-level function declaration as we walk.
		for _, decl := range f.Decls {
			enclosing := "<top-level>"
			if fd, ok := decl.(*ast.FuncDecl); ok {
				enclosing = fd.Name.Name
			}
			ast.Inspect(decl, func(n ast.Node) bool {
				sel, ok := n.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				pkgIdent, ok := sel.X.(*ast.Ident)
				if !ok {
					return true
				}
				pkgPath, ok := importPathByAlias[pkgIdent.Name]
				if !ok {
					return true
				}
				full := pkgPath + "." + sel.Sel.Name
				owners, guarded := allowed[full]
				if !guarded {
					return true
				}
				pos := fset.Position(sel.Pos())
				entry := fmt.Sprintf("%s:%d %s -> %s", name, pos.Line, enclosing, full)
				listing = append(listing, entry)
				if owners[enclosing] {
					seenAllowed[full+"@"+enclosing]++
				} else {
					t.Errorf("un-routed %s in %s (%s:%d): route child spawns through e2eCommand/e2eCommandContext/newE2EProc/e2eRun and env reads through e2eBaseEnv",
						full, enclosing, name, pos.Line)
				}
				return true
			})
		}
	}

	slices.Sort(listing)
	t.Logf("cmd/testorama child-env guard walked %d *_test.go files, found %d guarded call(s):\n  %s",
		len(testFiles), len(listing), strings.Join(listing, "\n  "))

	// Non-zero floor: every permitted harness site must actually exist.
	for full, owners := range allowed {
		for fn := range owners {
			if seenAllowed[full+"@"+fn] == 0 {
				t.Errorf("expected permitted call %s inside %s was not observed (guard floor broken)", full, fn)
			}
		}
	}
}

package server_test

// it_postgres_rebind_sweep_test.go — the standing rebind sweep
// (add-test-strategy B1, the fingerprint round's precedent): every
// placeholder-bearing SQL call site in internal/triage must pass its
// query through Rebind (s.db.Rebind or the threaded `rebind` func).
//
// WHY A STATIC SWEEP: SQLite — the dialect every it_* suite boots —
// accepts `?` natively, so no runtime test on it can ever catch the
// class; on Postgres the un-rebound `?` is a syntax error (SQLSTATE
// 42601) and the API 500s. History: the fingerprint round (1ad33f6)
// found 51 un-rebound queries across 9 triage files — on Postgres
// every defect write API 500ed, not just uploads; B1's own pair
// (matcher.go overriddenDefectsTx + activeDefectByMessageKeyTx) red
// TestPostgresParity + TestPostgresConcurrentFirstSighting. That
// round's verification was a one-off review-time AST scan; this sweep
// makes the class check standing so the 51-query incident cannot
// recur silently. (Postgres parity remains the runtime leg —
// postgres_test.go — but it needs docker; this net runs everywhere.)
//
// Census at landing (2026-11-12, 142 call sites): 129 s.db.Rebind,
// 13 threaded `rebind` func, 2 placeholder-free literals — the strict
// rule holds with ZERO allowlist entries, so any new shape (a
// variable, a builder call, a literal WITH `?`) reds with the fix in
// the message. Sibling packages were census-verified clean the same
// day (query 245/245, auth 74/74, reports 13/13 Rebind-wrapped;
// metrics/ingest route through local Rebind closures a static walk
// cannot prove) — widening the sweep beyond triage is a future
// round's call, not this one's.
//
// The B1 pair this sweep was cut for — pinned BY NAME so the fix
// cannot be refactored away while the sweep watches a different
// shape: matcher.go's overriddenDefectsTx (tx.QueryContext) and
// activeDefectByMessageKeyTx (tx.QueryRowContext) must appear in the
// visited set and be Rebind-wrapped.

import (
	"fmt"
	"go/ast"
	"go/parser"
	gotoken "go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// rebindSweepExecNames are the database/sql execution entry points the
// sweep walks. Prepare/PrepareContext are included for the future even
// though triage currently has none.
var rebindSweepExecNames = map[string]bool{
	"Exec": true, "Query": true, "QueryRow": true,
	"ExecContext": true, "QueryContext": true, "QueryRowContext": true,
	"Prepare": true, "PrepareContext": true,
}

// rebindSweepMinSites guards against the vacuous pass (this battery's
// recurring defect class): if the walk itself breaks — a parser
// regression, a renamed package path — it would visit nothing and
// green. triage carried 142 sites at the 2026-11-12 census; legitimate
// refactors shrink this slowly, so anything under the floor means the
// SWEEP broke, not the package.
const rebindSweepMinSites = 120

func TestTriageQueriesRebindSweep(t *testing.T) {
	root := filepath.Join("..", "triage")
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatalf("rebind sweep: read %s: %v (run from internal/server)", root, err)
	}
	fset := gotoken.NewFileSet()
	var sites int
	var violations []string
	// The B1 pair's pin (see the file header): each named function must
	// still execute SQL, and every site it executes must be clean.
	pairSites := map[string]int{}
	pairDirty := map[string]bool{}

	for _, ent := range entries {
		if ent.IsDir() || !strings.HasSuffix(ent.Name(), ".go") || strings.HasSuffix(ent.Name(), "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(root, ent.Name()), nil, 0)
		if err != nil {
			t.Fatalf("rebind sweep: parse %s: %v", ent.Name(), err)
		}
		// Functions first: the enclosing name is what the B1 pair pins on.
		ast.Inspect(f, func(n ast.Node) bool {
			fd, ok := n.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				return true
			}
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				ce, ok := n.(*ast.CallExpr)
				if !ok || len(ce.Args) == 0 {
					return true
				}
				sel, ok := ce.Fun.(*ast.SelectorExpr)
				if !ok || !rebindSweepExecNames[sel.Sel.Name] {
					return true
				}
				q := ce.Args[0]
				if strings.HasSuffix(sel.Sel.Name, "Context") {
					if len(ce.Args) < 2 {
						return true
					}
					q = ce.Args[1]
				}
				sites++
				pos := fset.Position(q.Pos())
				enclosing := fd.Name.Name

				// Shape (a): wrapped in Rebind — s.db.Rebind(...) or any
				// .Rebind selector (handles wrappers threaded through vars).
				if call, ok := q.(*ast.CallExpr); ok {
					switch fn := call.Fun.(type) {
					case *ast.SelectorExpr:
						if fn.Sel.Name == "Rebind" {
							if _, pinned := rebindSweepB1Pair[enclosing]; pinned {
								pairSites[enclosing]++
							}
							return true
						}
					case *ast.Ident:
						// Shape (b): the threaded rebind func param (the
						// fingerprint round's emit/triageRow discipline).
						if fn.Name == "rebind" {
							if _, pinned := rebindSweepB1Pair[enclosing]; pinned {
								pairSites[enclosing]++
							}
							return true
						}
					}
				}
				// Shape (c): a fully static, placeholder-free literal (or
				// literal concatenation) — legal without Rebind: no `?` to
				// rebind. A dynamic expression here is DIRTY even before
				// knowing its placeholders: static proof is the standard.
				lit, why := rebindSweepFoldLiteral(q)
				if why == "" && !strings.Contains(lit, "?") {
					if _, pinned := rebindSweepB1Pair[enclosing]; pinned {
						pairSites[enclosing]++
					}
					return true
				}
				if _, pinned := rebindSweepB1Pair[enclosing]; pinned {
					pairDirty[enclosing] = true
				}
				if why == "" {
					why = fmt.Sprintf("literal carries a placeholder (%q)", lit)
				}
				violations = append(violations, fmt.Sprintf(
					"%s:%d %s (%s): query %s — on Postgres the ? placeholder is a syntax error (SQLSTATE 42601); wrap it: s.db.Rebind(`...`) (or thread the rebind func like emit/triageRow)",
					filepath.Join("internal", "triage", ent.Name()), pos.Line, sel.Sel.Name, enclosing, why))
				return true
			})
			return true
		})
	}

	if sites < rebindSweepMinSites {
		t.Fatalf("rebind sweep visited only %d SQL call sites in internal/triage (floor %d; census 142 at 2026-11-12) — the WALK broke, fix the sweep rather than lowering the floor", sites, rebindSweepMinSites)
	}
	for fnName := range rebindSweepB1Pair {
		if pairSites[fnName] == 0 {
			t.Errorf("rebind sweep: matcher.go's %s executes no SQL the sweep can see — the B1 pair's pin went vacuous; update the pin to the function's current shape rather than deleting it", fnName)
		}
		if pairDirty[fnName] {
			t.Errorf("rebind sweep: matcher.go's %s (a B1 pair member) carries an un-rebound site — see the violations above", fnName)
		}
	}
	if len(violations) > 0 {
		t.Errorf("rebind sweep: %d un-rebound placeholder query site(s) in internal/triage:\n%s",
			len(violations), strings.Join(violations, "\n"))
	}
}

// rebindSweepFoldLiteral renders a fully-static string expression
// (string literals, + concatenation, parens); returns why-not when the
// expression is dynamic.
func rebindSweepFoldLiteral(e ast.Expr) (string, string) {
	switch v := e.(type) {
	case *ast.BasicLit:
		if v.Kind == gotoken.STRING {
			s, err := strconv.Unquote(v.Value)
			if err != nil {
				return "", "literal does not unquote"
			}
			return s, ""
		}
		return "", "non-string literal"
	case *ast.ParenExpr:
		return rebindSweepFoldLiteral(v.X)
	case *ast.BinaryExpr:
		if v.Op != gotoken.ADD {
			return "", "non-concat binary expression"
		}
		l, why := rebindSweepFoldLiteral(v.X)
		if why != "" {
			return "", why
		}
		r, why := rebindSweepFoldLiteral(v.Y)
		if why != "" {
			return "", why
		}
		return l + r, ""
	}
	return "", fmt.Sprintf("is dynamic (%T), not Rebind-wrapped", e)
}

// rebindSweepB1Pair names the two matcher functions whose missing
// s.db.Rebind reded the Postgres battery (the routed B1): the sweep
// pins that each STILL executes SQL and every execution is clean, so
// the fix cannot be refactored away while the sweep watches a
// different shape.
var rebindSweepB1Pair = map[string]bool{
	"overriddenDefectsTx":        true,
	"activeDefectByMessageKeyTx": true,
}

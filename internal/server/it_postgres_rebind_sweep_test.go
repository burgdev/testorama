package server_test

// it_postgres_rebind_sweep_test.go — the standing rebind sweep
// (add-test-strategy B1, the fingerprint round's precedent; widened to
// the orgs package by add-audit-fixes-4 finding 11): every
// placeholder-bearing SQL call site in the covered packages must pass
// its query through Rebind (s.db.Rebind or the threaded `rebind` func).
//
// WHY A STATIC SWEEP: SQLite — the dialect every it_* suite boots —
// accepts `?` natively, so no runtime test on it can ever catch the
// class; on Postgres the un-rebound `?` is a syntax error (SQLSTATE
// 42601) and the API 500s. History: the fingerprint round (1ad33f6)
// found 51 un-rebound queries across 9 triage files — on Postgres
// every defect write API 500ed, not just uploads; B1's own pair
// (matcher.go overriddenDefectsTx + activeDefectByMessageKeyTx) red
// TestPostgresParity + TestPostgresConcurrentFirstSighting. Run-8's
// audit then found the SAME class one package over: orgs.go's DeleteOrg
// census executed its fmt-assembled `WHERE org_id = ?` without Rebind —
// DeleteOrg was entirely unavailable on Postgres (fail-closed), and the
// triage-only sweep could not see it. That round widened the law from
// "triage" to every package whose SQL the walker can PROVE (see
// rebindSweepPkgs for the coverage line and the documented exclusions).
// That round's verification was a one-off review-time AST scan; this
// sweep makes the class check standing so neither incident can recur
// silently. (Postgres parity remains the runtime leg — postgres_test.go
// — but it needs docker; this net runs everywhere.)
//
// The B1 pair this sweep was cut for — pinned BY NAME so the fix
// cannot be refactored away while the sweep watches a different
// shape: matcher.go's overriddenDefectsTx (tx.QueryContext) and
// activeDefectByMessageKeyTx (tx.QueryRowContext) must appear in the
// visited set and be Rebind-wrapped. The finding-11 site is pinned the
// same way: orgs.go's DeleteOrg must stay visited and clean.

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
// though the covered packages currently have none.
var rebindSweepExecNames = map[string]bool{
	"Exec": true, "Query": true, "QueryRow": true,
	"ExecContext": true, "QueryContext": true, "QueryRowContext": true,
	"Prepare": true, "PrepareContext": true,
}

// rebindSweepPkg is one package under the standing rebind law.
type rebindSweepPkg struct {
	dir   string // relative to internal/server (the test's cwd)
	label string // the violation path's prefix
	floor int    // vacuous-pass guard: the walk broke, not the package
	// dynAllow pins functions whose query expression is DYNAMIC yet
	// proven placeholder-free by construction — the walker cannot fold
	// them, so each entry carries the count it may have and WHY. A new
	// dynamic site anywhere else (or one more in these) is red.
	dynAllow map[string]string
}

// rebindSweepPkgs is the coverage line (run-8 widening: triage → the
// provable set). Census at the 2026-11 widening: triage 150, orgs 36,
// query 245, auth 74, reports 13, db 42 — all clean under the walker's
// shapes except the pinned dynAllow entries. EXCLUDED, deliberately:
// ingest (service/hide route through LOCAL rebind closures a static
// walk cannot prove), ops (gc's mark loop carries loop-var literals),
// server (tus/ingest-adjacent closure pattern), metrics — each keeps
// its runtime Postgres parity leg; widening to them means teaching the
// walker assignment/closure tracking, a future round's call.
var rebindSweepPkgs = []rebindSweepPkg{
	{dir: "../triage", label: "internal/triage", floor: 140},
	{dir: "../orgs", label: "internal/orgs", floor: 32, dynAllow: map[string]string{
		// orgRefTables: one of two static, placeholder-free dialect
		// literals (sqlite pragma walk vs information_schema) picked by
		// driver — no `?` exists on either branch, so no Rebind is
		// needed; the expression is a variable the walker cannot fold.
		"orgRefTables": "the dialect-branched catalog walk (two static placeholder-free literals)",
	}},
	{dir: "../query", label: "internal/query", floor: 230},
	{dir: "../auth", label: "internal/auth", floor: 68},
	{dir: "../reports", label: "internal/reports", floor: 11},
	{dir: "../db", label: "internal/db", floor: 38},
}

// rebindSweepPins names functions that must keep executing SQL the
// walker can see AND stay clean, per package label — the historical
// incidents (B1's matcher pair; run-8's DeleteOrg census) pinned BY
// NAME so the fix cannot be silently refactored away.
var rebindSweepPins = map[string]map[string]bool{
	"internal/triage": {
		"overriddenDefectsTx":        true,
		"activeDefectByMessageKeyTx": true,
	},
	// add-audit-fixes-4 finding 11: the DeleteOrg census SQL is
	// fmt-assembled and was executed WITHOUT Rebind (PG 42601 — the
	// org plane's delete was fail-closed on Postgres).
	"internal/orgs": {"DeleteOrg": true},
}

func TestQueriesRebindSweep(t *testing.T) {
	for _, pkg := range rebindSweepPkgs {
		pkg := pkg
		t.Run(pkg.label, func(t *testing.T) {
			entries, err := os.ReadDir(pkg.dir)
			if err != nil {
				t.Fatalf("rebind sweep: read %s: %v (run from internal/server)", pkg.dir, err)
			}
			fset := gotoken.NewFileSet()
			sites := 0
			var violations []string
			pins := rebindSweepPins[pkg.label]
			pinSites := map[string]int{}
			pinDirty := map[string]bool{}
			dynSeen := map[string]int{}

			for _, ent := range entries {
				if ent.IsDir() || !strings.HasSuffix(ent.Name(), ".go") || strings.HasSuffix(ent.Name(), "_test.go") {
					continue
				}
				f, err := parser.ParseFile(fset, filepath.Join(pkg.dir, ent.Name()), nil, 0)
				if err != nil {
					t.Fatalf("rebind sweep: parse %s: %v", ent.Name(), err)
				}
				// Functions first: the enclosing name is what the pins hold.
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

						// Shape (a): wrapped in Rebind — s.db.Rebind(...) or
						// any .Rebind selector (handles wrappers threaded
						// through vars).
						if call, ok := q.(*ast.CallExpr); ok {
							switch fn := call.Fun.(type) {
							case *ast.SelectorExpr:
								if fn.Sel.Name == "Rebind" {
									pinSites[enclosing]++
									return true
								}
							case *ast.Ident:
								// Shape (b): the threaded rebind func param
								// (the fingerprint round's emit/triageRow
								// discipline).
								if fn.Name == "rebind" {
									pinSites[enclosing]++
									return true
								}
							}
						}
						// Shape (c): a fully static, placeholder-free literal
						// (or literal concatenation) — legal without Rebind:
						// no `?` to rebind. A dynamic expression here is
						// DIRTY even before knowing its placeholders: static
						// proof is the standard (dynAllow is the named,
						// reasoned exception).
						lit, why := rebindSweepFoldLiteral(q)
						if why == "" && !strings.Contains(lit, "?") {
							pinSites[enclosing]++
							return true
						}
						if why != "" {
							if _, allowed := pkg.dynAllow[enclosing]; allowed {
								dynSeen[enclosing]++
								pinSites[enclosing]++
								return true
							}
						}
						pinDirty[enclosing] = true
						if why == "" {
							why = fmt.Sprintf("literal carries a placeholder (%q)", lit)
						}
						violations = append(violations, fmt.Sprintf(
							"%s:%d %s (%s): query %s — on Postgres the ? placeholder is a syntax error (SQLSTATE 42601); wrap it: s.db.Rebind(`...`) (or thread the rebind func like emit/triageRow)",
							filepath.Join(pkg.label, ent.Name()), pos.Line, sel.Sel.Name, enclosing, why))
						return true
					})
					return true
				})
			}

			if sites < pkg.floor {
				t.Errorf("rebind sweep visited only %d SQL call sites in %s (floor %d) — the WALK broke, fix the sweep rather than lowering the floor", sites, pkg.label, pkg.floor)
			}
			for fnName := range pins {
				if pinSites[fnName] == 0 {
					t.Errorf("rebind sweep: %s's %s executes no SQL the sweep can see — the pin went vacuous; update the pin to the function's current shape rather than deleting it", pkg.label, fnName)
				}
				if pinDirty[fnName] {
					t.Errorf("rebind sweep: %s's %s (a pinned function) carries an un-rebound site — see the violations above", pkg.label, fnName)
				}
			}
			for fnName := range pkg.dynAllow {
				if dynSeen[fnName] == 0 {
					t.Errorf("rebind sweep: %s's dynAllow entry %s went vacuous (no dynamic site remains) — delete the stale allowlist entry", pkg.label, fnName)
				}
			}
			if len(violations) > 0 {
				t.Errorf("rebind sweep: %d un-rebound placeholder query site(s) in %s:\n%s",
					len(violations), pkg.label, strings.Join(violations, "\n"))
			}
		})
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

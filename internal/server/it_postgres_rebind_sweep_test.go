package server_test

// it_postgres_rebind_sweep_test.go — the standing rebind sweep
// (add-test-strategy B1, the fingerprint round's precedent; widened to
// the orgs package by add-audit-fixes-4 finding 11; widened REPO-WIDE
// by add-audit-followups item 4): every placeholder-bearing SQL call
// site in the covered packages must pass its query through Rebind
// (s.db.Rebind, the threaded `rebind` func, a local Rebind closure or
// method-value, a var assigned a Rebind call, or a parameter PROVEN to
// receive rebound material at every in-package call site).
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
// "triage" to every package whose SQL the walker could PROVE with its
// then shapes. The repo-wide round then taught the walker the shapes
// the old exclusions hinged on — the local Rebind closure
// (`q := func(s string) string { return s.db.Rebind(s) }`, ingest's
// historic blocker), the Rebind method-value (`q := s.db.Rebind`), the
// Rebind-assigned var (`q := s.db.Rebind(...)` then
// `QueryRow(ctx, q, ...)`), and PARAMETER PROOF (a fixpoint over the
// package's call graph showing every in-package caller of an
// unexported function passes rebound material — closes ingest's
// `q func(string) string` threading and notify's `q string` batches)
// — which let every remaining SQL-executing package join (see
// rebindSweepPkgs for the census and the reasoned dynAllow exceptions).
// That same widening found the class's next live specimen:
// tracker/plane.go's tailOnce ran its cursor-check
// `SELECT 1 FROM event_outbox WHERE id = ?` un-rebound — on Postgres
// the tracker tailer errored on every cursor check past the first
// processed event (pinned by name below). (Postgres parity remains the
// runtime leg — postgres_test.go — but it needs docker; this net runs
// everywhere.)
//
// The B1 pair this sweep was cut for — pinned BY NAME so the fix
// cannot be refactored away while the sweep watches a different
// shape: matcher.go's overriddenDefectsTx (tx.QueryContext) and
// activeDefectByMessageKeyTx (tx.QueryRowContext) must appear in the
// visited set and be Rebind-wrapped. The finding-11 site and the
// repo-wide round's find are pinned the same way.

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
	// them, so each entry carries WHY. A new dynamic site anywhere else
	// (or one more in these) is red.
	dynAllow map[string]string
}

// rebindSweepPkgs is the coverage line (add-audit-followups: repo-wide
// — every internal package executing raw SQL; the walker's closure,
// method-value, var and parameter-proven shapes dissolved the old
// exclusions). Census at the repo-wide widening (walked sites, the
// in-flight worktrees of the day): triage 157, orgs 36, query 245,
// auth 73, reports 13, db 57, ingest 113, server 47, ops 66, tracker 38,
// snapshot 35, metrics 34, live 23, case 13, schedule 11, notify 11,
// config 8, plugin 3, obs 3 — all clean under the walker's shapes
// except the pinned dynAllow entries. commands was censused and
// carries ZERO SQL call sites (deliberately absent, not missed).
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
	{dir: "../ingest", label: "internal/ingest", floor: 100},
	{dir: "../server", label: "internal/server", floor: 45},
	{dir: "../ops", label: "internal/ops", floor: 55, dynAllow: map[string]string{
		// sweepBlobs: the mark scan ranges over three STATIC,
		// placeholder-free literals (no `?` on any) — the loop var is
		// beyond the walker's fold; the literals live beside the loop.
		"sweepBlobs": "the mark scan: three static placeholder-free literals in a range loop",
		// ProjectDBBytes: fmt.Sprintf interpolates a table NAME from the
		// static dbAllocTables list (identifiers cannot be parameters);
		// the format string carries no `?`.
		"ProjectDBBytes": "fmt.Sprintf table-name interpolation (dbAllocTables); no ? placeholder exists",
	}},
	{dir: "../tracker", label: "internal/tracker", floor: 30},
	{dir: "../snapshot", label: "internal/snapshot", floor: 30},
	{dir: "../metrics", label: "internal/metrics", floor: 30},
	{dir: "../live", label: "internal/live", floor: 20, dynAllow: map[string]string{
		// listenOnce: "LISTEN " + const channel — LISTEN takes no
		// parameters (the code's own out-of-scope note); placeholder-free
		// by SQL grammar.
		"listenOnce": "LISTEN statement — the channel identifier cannot be a parameter; no ? exists",
		// ensureNotifyTrigger: CREATE FUNCTION / DROP TRIGGER / CREATE
		// TRIGGER DDL assembled from package CONSTANT identifiers — DDL
		// identifiers cannot be query parameters; no `?` exists.
		"ensureNotifyTrigger": "PG DDL from constant identifiers — identifiers cannot be parameters; no ? exists",
	}},
	{dir: "../case", label: "internal/case", floor: 12},
	{dir: "../schedule", label: "internal/schedule", floor: 9},
	{dir: "../notify", label: "internal/notify", floor: 9},
	{dir: "../config", label: "internal/config", floor: 8},
	{dir: "../plugin", label: "internal/plugin", floor: 3},
	{dir: "../obs", label: "internal/obs", floor: 2},
}

// rebindSweepPins names functions that must keep executing SQL the
// walker can see AND stay clean, per package label — the historical
// incidents (B1's matcher pair; run-8's DeleteOrg census; the
// repo-wide round's tailOnce cursor check) pinned BY NAME so the fix
// cannot be silently refactored away.
var rebindSweepPins = map[string]map[string]bool{
	"internal/triage": {
		// add-custom-patterns retired overriddenDefectsTx (00057 turned
		// every override defect into a tier-0 custom); the pin rides the
		// successor loader — same law, same hot path.
		"loadCustomCandidatesTx":     true,
		"activeDefectByMessageKeyTx": true,
	},
	// add-audit-fixes-4 finding 11: the DeleteOrg census SQL is
	// fmt-assembled and was executed WITHOUT Rebind (PG 42601 — the
	// org plane's delete was fail-closed on Postgres).
	"internal/orgs": {"DeleteOrg": true},
	// add-audit-followups (repo-wide widening): tailOnce's cursor-check
	// `SELECT 1 FROM event_outbox WHERE id = ?` ran un-rebound — on
	// Postgres the tracker tailer failed every cursor check after the
	// first processed event (the digest/comment/close lane stalled).
	"internal/tracker": {"tailOnce": true},
	// add-audit-followups (repo-wide widening): the storage-v2
	// backfill pin (runStorageV2Backfill) rides THAT change's commit —
	// the function is in its untracked zone; pinning it here breaks the
	// committed tree (the walker can't find what isn't there yet).
}

// --- per-package walk state --------------------------------------------------------

// rebindSweepFunc is one walked function of a package.
type rebindSweepFunc struct {
	name     string
	exported bool
	body     *ast.BlockStmt
	// env: locally-proven rebind-threaded names (see rebindSweepEnv).
	env *rebindSweepFuncEnv
	// paramIndex maps a flattened parameter name to its call-site arg
	// index (lenient: duplicate names keep the first).
	paramIndex map[string]int
	// provenParams: param indexes the call-graph fixpoint proved to
	// receive rebound material at EVERY in-package call site.
	provenParams map[int]bool
}

// rebindSweepCallSite is one in-package call of a walked function.
type rebindSweepCallSite struct {
	callee string
	args   []ast.Expr
	caller *rebindSweepFunc
}

// rebindSweepFuncEnv is the per-function proof environment: local names
// the walker has PROVEN rebind-threaded, collected from the function's
// own assignments before any SQL site is judged.
type rebindSweepFuncEnv struct {
	// vars holds names assigned `<expr>.Rebind(...)` (the value IS the
	// rebound string) or `q := s.db.Rebind` (a Rebind METHOD VALUE):
	// using such a name AS the query expression, CALLING it around the
	// query, or PASSING it as a rebound-material argument are all proof.
	vars map[string]bool
	// closures holds names assigned a one-statement func literal whose
	// single return is `<expr>.Rebind(<the param>)`: calling such a
	// closure around the query (or passing it onward) is proof — the
	// ingest/metrics/tus `q := func(s string) string { return
	// s.db.Rebind(s) }` pattern the repo-wide round dissolved.
	closures map[string]bool
}

// rebindSweepEnv walks one function body and collects the proof
// environment. Conservative by construction: a name is tracked only
// while EVERY assignment to it in the body is of the recognized shape;
// any other assignment (or a multi-name LHS) poisons it.
func rebindSweepEnv(body ast.Node) *rebindSweepFuncEnv {
	env := &rebindSweepFuncEnv{vars: map[string]bool{}, closures: map[string]bool{}}
	poisoned := map[string]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		as, ok := n.(*ast.AssignStmt)
		if !ok || len(as.Lhs) != 1 || len(as.Rhs) != 1 {
			if as != nil {
				// Multi-assign statements make any named LHS untrackable.
				for _, lhs := range as.Lhs {
					if id, ok := lhs.(*ast.Ident); ok {
						poisoned[id.Name] = true
					}
				}
			}
			return true
		}
		id, ok := as.Lhs[0].(*ast.Ident)
		if !ok {
			return true
		}
		switch rhs := as.Rhs[0].(type) {
		case *ast.CallExpr:
			if sel, ok := rhs.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Rebind" {
				env.vars[id.Name] = true // a Rebind call's result
				return true
			}
			poisoned[id.Name] = true
		case *ast.SelectorExpr:
			if rhs.Sel.Name == "Rebind" {
				env.vars[id.Name] = true // a Rebind method value (q := s.db.Rebind)
				return true
			}
			poisoned[id.Name] = true
		case *ast.FuncLit:
			if rebindSweepIsRebindClosure(rhs) {
				env.closures[id.Name] = true
				return true
			}
			poisoned[id.Name] = true
		default:
			poisoned[id.Name] = true
		}
		return true
	})
	for name := range poisoned {
		delete(env.vars, name)
		delete(env.closures, name)
	}
	return env
}

// rebindSweepIsRebindClosure reports whether fl is exactly
// `func(p string) string { return <recv>.Rebind(p) }` — one param, one
// statement, the param threaded straight into a Rebind selector call.
func rebindSweepIsRebindClosure(fl *ast.FuncLit) bool {
	if fl.Type == nil || len(fl.Type.Params.List) != 1 || len(fl.Type.Params.List[0].Names) != 1 {
		return false
	}
	param := fl.Type.Params.List[0].Names[0].Name
	if fl.Body == nil || len(fl.Body.List) != 1 {
		return false
	}
	ret, ok := fl.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return false
	}
	call, ok := ret.Results[0].(*ast.CallExpr)
	if !ok || len(call.Args) != 1 {
		return false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Rebind" {
		return false
	}
	arg, ok := call.Args[0].(*ast.Ident)
	return ok && arg.Name == param
}

// rebindSweepArgProven reports whether expression e is statically
// rebound material in caller's context: a .Rebind(...) call, or a
// locally-proven rebind var/closure, or one of the caller's own
// fixpoint-proven parameters.
func rebindSweepArgProven(e ast.Expr, caller *rebindSweepFunc) bool {
	switch v := e.(type) {
	case *ast.CallExpr:
		if sel, ok := v.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Rebind" {
			return true
		}
	case *ast.Ident:
		if caller.env.vars[v.Name] || caller.env.closures[v.Name] {
			return true
		}
		if idx, ok := caller.paramIndex[v.Name]; ok && caller.provenParams[idx] {
			return true
		}
	}
	return false
}

// rebindSweepProveParams runs the call-graph fixpoint: an unexported
// function's parameter is proven when EVERY in-package call site passes
// statically-rebound material at that index. Exported functions are
// never proven (other packages may call them with anything); duplicate
// function names in the package are never proven (ambiguous receiver).
func rebindSweepProveParams(funcs map[string]*rebindSweepFunc, dupNames map[string]bool, calls []rebindSweepCallSite) {
	// Callee name → call sites (only names resolving to exactly one
	// unexported function participate).
	sitesByName := map[string][]rebindSweepCallSite{}
	for _, c := range calls {
		sitesByName[c.callee] = append(sitesByName[c.callee], c)
	}
	changed := true
	for changed {
		changed = false
		for name, fn := range funcs {
			if fn.exported || dupNames[name] || fn.body == nil {
				continue
			}
			sites := sitesByName[name]
			if len(sites) == 0 {
				continue // never called in-package: nothing to prove from
			}
			for _, idx := range fn.paramIndex {
				if fn.provenParams[idx] {
					continue
				}
				allProven := true
				for _, c := range sites {
					if c.caller == nil || idx >= len(c.args) ||
						!rebindSweepArgProven(c.args[idx], c.caller) {
						allProven = false
						break
					}
				}
				if allProven {
					fn.provenParams[idx] = true
					changed = true
				}
			}
		}
	}
}

func TestQueriesRebindSweep(t *testing.T) {
	t.Parallel()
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

			// files: parsed non-test files (SQL sites are judged per
			// file AFTER the call-graph fixpoint proves parameters).
			type parsedFile struct {
				name string
				f    *ast.File
			}
			var files []parsedFile

			funcs := map[string]*rebindSweepFunc{}
			dupNames := map[string]bool{}
			var callSites []rebindSweepCallSite

			for _, ent := range entries {
				if ent.IsDir() || !strings.HasSuffix(ent.Name(), ".go") || strings.HasSuffix(ent.Name(), "_test.go") {
					continue
				}
				f, err := parser.ParseFile(fset, filepath.Join(pkg.dir, ent.Name()), nil, 0)
				if err != nil {
					t.Fatalf("rebind sweep: parse %s: %v", ent.Name(), err)
				}
				files = append(files, parsedFile{name: ent.Name(), f: f})
			}

			// Pass 1a: register every function (with its local proof env
			// and flattened param indexes) — REGISTRATION ONLY, so call
			// sites in pass 1b can resolve names declared later in the
			// file/package (a forward call would otherwise vanish from the
			// fixpoint and silently block param proofs).
			for _, pf := range files {
				ast.Inspect(pf.f, func(n ast.Node) bool {
					fd, ok := n.(*ast.FuncDecl)
					if !ok {
						return true
					}
					fn := &rebindSweepFunc{
						name: fd.Name.Name, exported: fd.Name.IsExported(), body: fd.Body,
						paramIndex: map[string]int{}, provenParams: map[int]bool{},
					}
					if _, dup := funcs[fn.name]; dup {
						// Same name on 2+ FuncDecls (legal Go across methods /
						// receivers): name-keyed call matching is ambiguous —
						// such names are never param-proven.
						dupNames[fn.name] = true
					} else {
						funcs[fn.name] = fn
					}
					if fd.Body == nil {
						return true
					}
					idx := 0
					for _, p := range fd.Type.Params.List {
						for _, id := range p.Names {
							if _, seen := fn.paramIndex[id.Name]; !seen {
								fn.paramIndex[id.Name] = idx
							}
							idx++
						}
					}
					fn.env = rebindSweepEnv(fd.Body)
					return true
				})
			}

			// Pass 1b: collect every in-package call site, attributing it to
			// the ENCLOSING function (calls inside nested func literals prove
			// from the enclosing function's env — the literals capture those
			// names).
			for _, pf := range files {
				ast.Inspect(pf.f, func(n ast.Node) bool {
					fd, ok := n.(*ast.FuncDecl)
					if !ok || fd.Body == nil {
						return true
					}
					fn := funcs[fd.Name.Name]
					if fn == nil || fn.body != fd.Body {
						return true // duplicate-named decl: attribute nothing
					}
					ast.Inspect(fd.Body, func(n ast.Node) bool {
						if ce, ok := n.(*ast.CallExpr); ok {
							var nm string
							switch fun := ce.Fun.(type) {
							case *ast.Ident:
								nm = fun.Name
							case *ast.SelectorExpr:
								nm = fun.Sel.Name
							}
							if nm != "" && funcs[nm] != nil {
								callSites = append(callSites, rebindSweepCallSite{
									callee: nm, args: ce.Args, caller: fn})
							}
						}
						return true
					})
					return true
				})
			}

			// Pass 2: the fixpoint proving parameters receive rebound
			// material at every in-package call site.
			rebindSweepProveParams(funcs, dupNames, callSites)

			// Pass 3: judge every SQL site with env + proven params.
			for _, pf := range files {
				ast.Inspect(pf.f, func(n ast.Node) bool {
					fd, ok := n.(*ast.FuncDecl)
					if !ok || fd.Body == nil {
						return true
					}
					fn := funcs[fd.Name.Name]
					if fn == nil || fn.body != fd.Body {
						return true // a duplicate-named decl: no proofs apply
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
						// through vars), a var ASSIGNED a Rebind call or method
						// value earlier in this function, or a fixpoint-proven
						// PARAMETER holding rebound material (notify's batches
						// receives its query string that way).
						if id, ok := q.(*ast.Ident); ok {
							if fn.env.vars[id.Name] {
								pinSites[enclosing]++
								return true
							}
							if idx, pio := fn.paramIndex[id.Name]; pio && fn.provenParams[idx] {
								pinSites[enclosing]++
								return true
							}
						}
						if call, ok := q.(*ast.CallExpr); ok {
							switch fn2 := call.Fun.(type) {
							case *ast.SelectorExpr:
								if fn2.Sel.Name == "Rebind" {
									pinSites[enclosing]++
									return true
								}
							case *ast.Ident:
								// Shape (b): the threaded rebind func param
								// (the fingerprint round's emit/triageRow
								// discipline), a PROVEN local Rebind closure or
								// method value (the ingest `q := func(s string)
								// string { return s.db.Rebind(s) }` and
								// `q := s.db.Rebind` lanes), or a fixpoint-PROVEN
								// parameter (every in-package caller passes
								// rebound material — ingest's `q func(string)
								// string` threading).
								if fn2.Name == "rebind" || fn.env.closures[fn2.Name] || fn.env.vars[fn2.Name] {
									pinSites[enclosing]++
									return true
								}
								if idx, ok := fn.paramIndex[fn2.Name]; ok && fn.provenParams[idx] {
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
							filepath.Join(pkg.label, pf.name), pos.Line, sel.Sel.Name, enclosing, why))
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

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
// THE SHAPES THE READER LEARNED (fix-server-red-set, R1) — each a
// construction the walker had misread as dynamic, each proven under
// its named mutant: a HOISTED CONST (a file-level string const is
// judged as the text it abbreviates, through the literal's own arms —
// no `?` is clean, a `?` is the literal's own violation — unless a
// parameter or local of the function binds that name); the rebind func
// by its lowercase name AS A SELECTOR too (`t.rebind(q)`: the DBTX
// adapter holding the threaded func in a struct field); and the
// PASS-THROUGH FORWARDER (a method forwarding its own query parameter
// into the same-named exec method on an unexported type — the text is
// the CALLER's and the Rebind obligation is judged at the callers, each
// an SQL site of its own; the walker counts the shape, and any other
// dynamic expression stays dirty). EVERY SAME-NAMED DECLARATION IS
// JUDGED: the registry holds a slice per name, since methods of one
// name on two types are two sites, not one (the name-keyed dedup once
// hid the second), while the ambiguity law stays in parameter proof,
// where a call by name cannot say which declaration it reaches. THE
// VACUITY GUARD: every site the registry counted is judged through the
// one site predicate, or the sweep reds naming the skipped sites — an
// oracle that can skip refuses to pass silently. THE WALK IS A FUNCTION
// (fix-micro-2026-12-05-tools, R4): rebindSweepWalk walks one package and
// returns its report, the test asserts on it, and the two guards the
// repo-wide round left unpinned — F1's shadowing clause, F3's
// unexported-receiver condition — are pinned on synthetic packages in
// rebind_sweep_guards_test.go, each red under its named mutant.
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

// shadows reports whether a parameter or a local of the function binds
// name: an identifier of that name is that binding, never a package
// const of the same name (F1's shadowing law).
func (fn *rebindSweepFunc) shadows(name string) bool {
	if _, isParam := fn.paramIndex[name]; isParam {
		return true
	}
	return fn.env.locals[name]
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
	// locals holds every name the body BINDS (an assignment's LHS, a
	// var/const declaration, a range key or value, a nested func
	// literal's own parameters and results): an identifier of such a
	// name is that binding, never a package const of the same name.
	locals map[string]bool
}

// rebindSweepEnv walks one function body and collects the proof
// environment. Conservative by construction: a name is tracked only
// while EVERY assignment to it in the body is of the recognized shape;
// any other assignment (or a multi-name LHS) poisons it.
func rebindSweepEnv(body ast.Node) *rebindSweepFuncEnv {
	env := &rebindSweepFuncEnv{vars: map[string]bool{}, closures: map[string]bool{}, locals: map[string]bool{}}
	poisoned := map[string]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		// The bound names first — a superset is the safe direction (a
		// shadowed name falls to the dynamic arm, never to the const's).
		switch v := n.(type) {
		case *ast.AssignStmt:
			for _, lhs := range v.Lhs {
				if id, ok := lhs.(*ast.Ident); ok {
					env.locals[id.Name] = true
				}
			}
		case *ast.DeclStmt:
			if gd, ok := v.Decl.(*ast.GenDecl); ok {
				for _, spec := range gd.Specs {
					if vs, ok := spec.(*ast.ValueSpec); ok {
						for _, id := range vs.Names {
							env.locals[id.Name] = true
						}
					}
				}
			}
		case *ast.RangeStmt:
			for _, e := range []ast.Expr{v.Key, v.Value} {
				if id, ok := e.(*ast.Ident); ok {
					env.locals[id.Name] = true
				}
			}
		case *ast.FuncLit:
			if v.Type != nil {
				for _, fl := range []*ast.FieldList{v.Type.Params, v.Type.Results} {
					if fl == nil {
						continue
					}
					for _, f := range fl.List {
						for _, id := range f.Names {
							env.locals[id.Name] = true
						}
					}
				}
			}
		}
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
// function names in the package are never proven (ambiguous receiver:
// the registry judges every same-named declaration, but a call by name
// still cannot say which declaration it reaches).
func rebindSweepProveParams(funcs map[string][]*rebindSweepFunc, dupNames map[string]bool, calls []rebindSweepCallSite) {
	// Callee name → call sites (only names resolving to exactly one
	// unexported function participate).
	sitesByName := map[string][]rebindSweepCallSite{}
	for _, c := range calls {
		sitesByName[c.callee] = append(sitesByName[c.callee], c)
	}
	changed := true
	for changed {
		changed = false
		for name, fns := range funcs {
			if len(fns) != 1 || dupNames[name] {
				continue // a duplicated name is never proven
			}
			fn := fns[0]
			if fn.exported || fn.body == nil {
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

// rebindSweepDecl resolves a FuncDecl to its registered function: the
// declaration of its name whose body is the decl's own (every
// same-named declaration is registered; a body belongs to one decl).
func rebindSweepDecl(funcs map[string][]*rebindSweepFunc, fd *ast.FuncDecl) *rebindSweepFunc {
	for _, fn := range funcs[fd.Name.Name] {
		if fn.body == fd.Body {
			return fn
		}
	}
	return nil
}

// rebindSweepExecSite reports whether n is an SQL exec call site the
// sweep judges — a selector call named in rebindSweepExecNames, with a
// query argument — and returns that selector and the query expression
// (the first argument; the second for the *Context names, ctx first).
// ONE predicate decides a site for both of the sweep's counts, pass 1a's
// registered and pass 3's judged, so the vacuity guard cannot drift
// from the judgment.
func rebindSweepExecSite(n ast.Node) (*ast.SelectorExpr, ast.Expr, bool) {
	ce, ok := n.(*ast.CallExpr)
	if !ok || len(ce.Args) == 0 {
		return nil, nil, false
	}
	sel, ok := ce.Fun.(*ast.SelectorExpr)
	if !ok || !rebindSweepExecNames[sel.Sel.Name] {
		return nil, nil, false
	}
	q := ce.Args[0]
	if strings.HasSuffix(sel.Sel.Name, "Context") {
		if len(ce.Args) < 2 {
			return nil, nil, false
		}
		q = ce.Args[1]
	}
	return sel, q, true
}

// rebindSweepSiteAt is a site's identity for the vacuity guard: its
// file and the line of its query expression.
func rebindSweepSiteAt(file string, fset *gotoken.FileSet, q ast.Expr) string {
	return file + ":" + strconv.Itoa(fset.Position(q.Pos()).Line)
}

// rebindSweepRecvUnexported reports whether fd is a method whose
// receiver's type is unexported — the pass-through forwarder's third
// condition (an exported type's forwarder stays dirty: another package
// may hold it). A decl without a receiver is not the shape.
func rebindSweepRecvUnexported(fd *ast.FuncDecl) bool {
	if fd.Recv == nil || len(fd.Recv.List) != 1 {
		return false
	}
	t := fd.Recv.List[0].Type
	if star, ok := t.(*ast.StarExpr); ok {
		t = star.X
	}
	switch v := t.(type) {
	case *ast.Ident:
		return !v.IsExported()
	case *ast.SelectorExpr:
		return !v.Sel.IsExported()
	}
	return false
}

// rebindSweepFoldQuery folds a query expression for Shape (c): an
// identifier naming a registered file-level const is that const's text
// (F1) unless a parameter or local of the enclosing function binds the
// same name — then the identifier is that binding, not the const; every
// other expression folds through rebindSweepFoldLiteral. The text meets
// Shape (c)'s own arms from there: no `?` is clean, a `?` is the
// literal's violation, so a const is never judged looser than the
// literal it abbreviates.
func rebindSweepFoldQuery(e ast.Expr, fn *rebindSweepFunc, consts map[string]string) (string, string) {
	if id, ok := e.(*ast.Ident); ok && !fn.shadows(id.Name) {
		if text, isConst := consts[id.Name]; isConst {
			return text, ""
		}
	}
	return rebindSweepFoldLiteral(e)
}

// rebindSweepReport is one package's walk: what TestQueriesRebindSweep
// asserts on, and what a synthetic-source test reads (the two guards'
// pins walk a temp dir as a package: fix-micro-2026-12-05-tools, R4).
type rebindSweepReport struct {
	sites            int             // the SQL call sites pass 3 judged
	registered       int             // the sites pass 1a registered (the vacuity guard's other count)
	skipped          []string        // the registered sites the judgment never reached (empty when none)
	passThroughSites int             // the pass-through forwarder's sites (shape (d))
	pinSites         map[string]int  // per enclosing function: the sites judged clean
	pinDirty         map[string]bool // per enclosing function: an un-rebound site
	dynSeen          map[string]int  // per function: the dynamic sites a dynAllow entry covered
	violations       []string
}

// rebindSweepWalk walks ONE package as the rebind sweep reads it: the
// non-test files under pkg.dir, the four passes, and the vacuity diff.
// The assertions stay in TestQueriesRebindSweep (its messages, byte for
// byte); a synthetic-source test calls this on a temp dir, where the
// reader's guards are pinned under their named mutants.
func rebindSweepWalk(pkg rebindSweepPkg) (*rebindSweepReport, error) {
	entries, err := os.ReadDir(pkg.dir)
	if err != nil {
		return nil, fmt.Errorf("rebind sweep: read %s: %w (run from internal/server)", pkg.dir, err)
	}
	fset := gotoken.NewFileSet()
	sites := 0
	var violations []string
	pinSites := map[string]int{}
	pinDirty := map[string]bool{}
	dynSeen := map[string]int{}
	// passThrough counts the pass-through forwarder's sites
	// (shape (d)), a tally beside pinSites.
	passThrough := map[string]int{}
	// judgedAt counts the sites pass 3 judged, by the identity
	// pass 1a registered them under (the vacuity guard's diff).
	judgedAt := map[string]int{}

	// files: parsed non-test files (SQL sites are judged per
	// file AFTER the call-graph fixpoint proves parameters).
	type parsedFile struct {
		name string
		f    *ast.File
	}
	var files []parsedFile

	funcs := map[string][]*rebindSweepFunc{}
	dupNames := map[string]bool{}
	var callSites []rebindSweepCallSite
	// consts: F1 — every file-level const the fold reads, name →
	// folded text (a string literal, a literal concatenation, a
	// const block's specs).
	consts := map[string]string{}
	// registered: F5 — the SQL exec sites inside EVERY parsed
	// FuncDecl body, whatever the registry's keying, through the
	// one site predicate pass 3 applies; registeredAt carries
	// their identities so the guard can name the skipped ones.
	registered := 0
	var registeredAt []string

	for _, ent := range entries {
		if ent.IsDir() || !strings.HasSuffix(ent.Name(), ".go") || strings.HasSuffix(ent.Name(), "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(pkg.dir, ent.Name()), nil, 0)
		if err != nil {
			return nil, fmt.Errorf("rebind sweep: parse %s: %w", ent.Name(), err)
		}
		files = append(files, parsedFile{name: ent.Name(), f: f})
	}

	// Pass 1a: register every function (with its local proof env
	// and flattened param indexes) — REGISTRATION ONLY, so call
	// sites in pass 1b can resolve names declared later in the
	// file/package (a forward call would otherwise vanish from the
	// fixpoint and silently block param proofs). F1's consts and
	// F5's registered count ride the same pass.
	for _, pf := range files {
		for _, decl := range pf.f.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok || gd.Tok != gotoken.CONST {
				continue
			}
			for _, spec := range gd.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok || len(vs.Values) != 1 {
					continue
				}
				if text, why := rebindSweepFoldLiteral(vs.Values[0]); why == "" {
					for _, name := range vs.Names {
						consts[name.Name] = text
					}
				}
			}
		}
		ast.Inspect(pf.f, func(n ast.Node) bool {
			fd, ok := n.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				return true
			}
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				if _, q, ok := rebindSweepExecSite(n); ok {
					registered++
					registeredAt = append(registeredAt, rebindSweepSiteAt(pf.name, fset, q))
				}
				return true
			})
			return true
		})
	}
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
			if len(funcs[fn.name]) > 0 {
				// Same name on 2+ FuncDecls (legal Go across methods /
				// receivers): name-keyed call matching is ambiguous —
				// such names are never param-proven. Every declaration is
				// still registered (F4: a slice per name).
				dupNames[fn.name] = true
			}
			funcs[fn.name] = append(funcs[fn.name], fn)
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
			fn := rebindSweepDecl(funcs, fd)
			if fn == nil {
				return true // no registered declaration of this body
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
					if nm != "" && len(funcs[nm]) > 0 {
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
			fn := rebindSweepDecl(funcs, fd)
			if fn == nil {
				return true // no registered declaration of this body
			}
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				sel, q, ok := rebindSweepExecSite(n)
				if !ok {
					return true
				}
				sites++
				judgedAt[rebindSweepSiteAt(pf.name, fset, q)]++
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
					// Shape (d), the pass-through forwarder (F3): the
					// query is the ENCLOSING function's own parameter,
					// the exec method carries the function's own name and
					// the receiver's type is unexported — the DBTX adapter
					// shape `func (x T) QueryRowContext(ctx, query string,
					// args ...any) *sql.Row`. The text is the CALLER's: the
					// Rebind obligation is judged at the callers, each an
					// SQL site of its own.
					if _, own := fn.paramIndex[id.Name]; own &&
						sel.Sel.Name == enclosing && rebindSweepRecvUnexported(fd) {
						passThrough[enclosing]++
						return true
					}
				}
				if call, ok := q.(*ast.CallExpr); ok {
					switch fn2 := call.Fun.(type) {
					case *ast.SelectorExpr:
						// `Rebind`, or the threaded rebind func held in a
						// struct field under its lowercase name (F2:
						// `t.rebind(q)`, the ident arm's name as a selector).
						if fn2.Sel.Name == "Rebind" || fn2.Sel.Name == "rebind" {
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
				// (or literal concatenation, or a file-level const naming
				// one — F1, judged as its text) — legal without Rebind:
				// no `?` to rebind. A dynamic expression here is DIRTY even
				// before knowing its placeholders: static proof is the
				// standard (dynAllow is the named, reasoned exception).
				lit, why := rebindSweepFoldQuery(q, fn, consts)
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

	passThroughSites := 0
	for _, n := range passThrough {
		passThroughSites += n
	}
	// the vacuity diff (F5): the registered sites pass 3 never judged,
	// named by their identity.
	var skipped []string
	if registered != sites {
		for _, at := range registeredAt {
			if judgedAt[at] > 0 {
				judgedAt[at]--
				continue
			}
			skipped = append(skipped, pkg.label+"/"+at)
		}
	}
	return &rebindSweepReport{
		sites: sites, registered: registered, skipped: skipped,
		passThroughSites: passThroughSites,
		pinSites:         pinSites, pinDirty: pinDirty, dynSeen: dynSeen,
		violations: violations,
	}, nil
}

func TestQueriesRebindSweep(t *testing.T) {
	t.Parallel()
	for _, pkg := range rebindSweepPkgs {
		pkg := pkg
		t.Run(pkg.label, func(t *testing.T) {
			rep, err := rebindSweepWalk(pkg)
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("rebind sweep: %s: %d SQL call sites judged (%d registered, %d pass-through forwarder sites)", pkg.label, rep.sites, rep.registered, rep.passThroughSites)
			// F5, the vacuity guard: every site pass 1a registered, over
			// every parsed body, is judged — through the one site
			// predicate — or the sweep reds naming the skipped sites.
			if len(rep.skipped) > 0 {
				t.Errorf("rebind sweep: the WALK skipped %d site(s) in %s: a declaration the registry counted and the judgment never reached:\n%s",
					len(rep.skipped), pkg.label, strings.Join(rep.skipped, "\n"))
			}
			if rep.sites < pkg.floor {
				t.Errorf("rebind sweep visited only %d SQL call sites in %s (floor %d) — the WALK broke, fix the sweep rather than lowering the floor", rep.sites, pkg.label, pkg.floor)
			}
			pins := rebindSweepPins[pkg.label]
			for fnName := range pins {
				if rep.pinSites[fnName] == 0 {
					t.Errorf("rebind sweep: %s's %s executes no SQL the sweep can see — the pin went vacuous; update the pin to the function's current shape rather than deleting it", pkg.label, fnName)
				}
				if rep.pinDirty[fnName] {
					t.Errorf("rebind sweep: %s's %s (a pinned function) carries an un-rebound site — see the violations above", pkg.label, fnName)
				}
			}
			for fnName := range pkg.dynAllow {
				if rep.dynSeen[fnName] == 0 {
					t.Errorf("rebind sweep: %s's dynAllow entry %s went vacuous (no dynamic site remains) — delete the stale allowlist entry", pkg.label, fnName)
				}
			}
			if len(rep.violations) > 0 {
				t.Errorf("rebind sweep: %d un-rebound placeholder query site(s) in %s:\n%s",
					len(rep.violations), pkg.label, strings.Join(rep.violations, "\n"))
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

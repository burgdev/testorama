package triage

// retriage_wait_pin_test.go THE STATIC PIN on awaitRetriage's anchor
// (openspec add-test-strategy, task 4.3b; design 6.3, RULING R5 with
// its oracle corrected; the code review's ruling of 2026-11-28). The
// behavioural reds are probabilistic: without the wait a -count=200 run
// of TestDefectCaseRuns is red three runs in four, and with the wait
// anchored on the WRONG fact, the kick's registration (the state leaving
// idle) instead of the pass's completion, 200 of 200 pass. No repeat
// count makes an oracle of that (law L4: "fails naming it" means
// deterministically), so this test reads the helper's own code.
//
// WHAT THE PIN PROVES: the exact shape of the package's one wait. WHAT
// IT DOES NOT: that every caller waits before its write (a caller that
// omits the wait has no oracle here; open question 12's whole case).
// Since fix-test-mechanics-batch-8 that gap is closed one level up: the
// environment's drain (drainRetriageLanes, registered by the env
// constructors to run before their database closes) covers every kicker
// at its test's end, and the caller's own wait is the mid-body form.
//
// THE RULES (the review's ruling), each failure naming its file and
// line. The first pin looked for a CONTAINED comparison
// `X.State != ReTriageRunning` among the closure's returns, and a
// comparison that decides nothing contains it too: it PASSED
// `err != nil || (false && st.State != ReTriageRunning)`,
// `err != nil || st.State != ReTriageRunning || true`, an early
// `return true` ahead of the real return, and a second wait.For
// anchored on ReTriageIdle placed before the right one (it read the
// LAST call it found, and one call only). It also refused a correct
// rewrite in redundant parentheses. Hence:
//
//   - THE ONE WAIT: awaitRetriage (matcher_test.go) calls wait.For
//     exactly ONCE, at any depth of its body. The call's LAST argument
//     is the closure that polls.
//   - THE ONE RETURN: that closure has exactly ONE return statement,
//     at any depth (a nested closure's return is a second return in the
//     body), and it is the closure's FINAL statement. A return that
//     decides before the anchor is read ends the wait on nothing.
//   - THE ANCHOR (law L1, a stable fact): that statement is
//     `return err != nil || X.State != ReTriageRunning`, parentheses and
//     whitespace aside, either operand order of the disjunction and of
//     each comparison, the variables free to be renamed: the
//     disjunction, at the TOP level, of the error comparison and the
//     state comparison. A conjunct is not it, nor an operand buried in
//     a nested expression: `false &&` before the comparison or
//     `|| true` after it decides nothing. The wait leaves off RUNNING,
//     the pass's completion (runReTriage sets done under the re-triage
//     lock after its last chunk's transaction committed), never the
//     kick's registration (StartFingerprintReTriage registers the pass
//     as running before the confirm returns, so an anchor on any other
//     state returns while the pass still writes). A == is the same
//     wrong anchor inverted.
//   - THE READ: X AND the error operand E are assigned in the closure,
//     in the SAME statement, from a ReTriageStatusOf call that is a
//     DIRECT statement of the closure's body (an element of its
//     statement list: not inside an if, a loop or a nested closure,
//     called or not); the variables may be DECLARED outside the closure,
//     since only where they are assigned is read. A status read before
//     the wait is stale: it decides on the kick's registration; an
//     error never assigned in the closure makes the return decide
//     nothing (always true, or by the state alone).
//   - NO METHOD FORM: no type in the package's test files declares a
//     method named awaitRetriage. The wait is the package function over
//     *Service, the one definition; the matchEnv method that let 29
//     callers in seven files say e.awaitRetriage(t, id) is deleted with
//     this pin, and a method planted back is named with its type.
//
// THE PIN IS NOT A BAN ON A CORRECT REWRITE. An equivalent re-anchor (a
// fact as stable: read after the pass's last write, so that every
// caller's next read follows it) updates this pin in the SAME change,
// under review. That is how the anchor stays a choice and never drifts.
//
// ORACLE (law L4), each recorded from an isolated copy of the tree at
// f6c25b60 with this change's nine files applied (the logs under TMPDIR,
// prefixed ats-t-pin2-). REFUSED by this pin, each naming
// matcher_test.go's line: `false &&` before the comparison; `|| true`
// after it; the decoy early return; a second wait.For on ReTriageIdle,
// before the right one and after it; the anchor as `!= ReTriageIdle`;
// the operator as `==`; the status read outside the closure; the read
// and the return in a nested closure never called; wait.For replaced by
// a loop; and the method rule, a method awaitRetriage planted back on
// *catEnv in categories_test.go, named with its file and type. The
// first pin PASSED the first four of these (the red this pin fixes).
// The CONVERSE passes: the helper as landed, and its honest rewrites
// (the disjunction's operands swapped; each comparison's operands
// swapped; redundant parentheses; extra whitespace; the variables
// renamed), which the first pin passed too, except the parentheses it
// refused. The package's tests green without the race detector.

import (
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"strings"
	"testing"
)

// retriageWaitHelperFile holds awaitRetriage, the package's one wait.
const retriageWaitHelperFile = "matcher_test.go"

// anchorText is the ruled shape of the closure's one return, as the
// ruling writes it.
const anchorText = "return err != nil || X.State != ReTriageRunning"

// anchorFact closes the anchor's failure: why RUNNING, and no other state.
const anchorFact = "the wait leaves off RUNNING, the pass's completion (runReTriage sets done under the re-triage lock after its last chunk's transaction committed), never the kick's registration (StartFingerprintReTriage registers the pass as running before the confirm returns, so an anchor on any other state returns while the pass still writes; a == is the same wrong anchor inverted)"

// reAnchorNote closes every failure of the anchor rules: the pin
// records the anchor, it does not forbid a better one.
const reAnchorNote = "an equivalent re-anchor (a fact as stable: read after the pass's last write, so that every caller's next read follows it) updates this pin in the SAME change, under review: the pin is the record that the anchor was chosen, not a ban on a correct rewrite"

// exprText renders n as the source a reader knows, for a message.
func exprText(fset *token.FileSet, n ast.Node) string {
	var sb strings.Builder
	if err := printer.Fprint(&sb, fset, n); err != nil {
		return "<unprintable>"
	}
	return sb.String()
}

// positionsText renders each node's position, in order, for a message.
func positionsText[T ast.Node](fset *token.FileSet, nodes []T) string {
	parts := make([]string, 0, len(nodes))
	for _, n := range nodes {
		parts = append(parts, fset.Position(n.Pos()).String())
	}
	return strings.Join(parts, ", ")
}

// unparen strips the parentheses around e, however many and wherever
// nested: the ruling reads the shape with parentheses aside.
func unparen(e ast.Expr) ast.Expr {
	for {
		p, ok := e.(*ast.ParenExpr)
		if !ok {
			return e
		}
		e = p.X
	}
}

// isIdent reports whether e is the identifier name.
func isIdent(e ast.Expr, name string) bool {
	id, ok := e.(*ast.Ident)
	return ok && id.Name == name
}

// isPkgCall reports whether fun is the call pkg.name (wait.For).
func isPkgCall(fun ast.Expr, pkg, name string) bool {
	sel, ok := fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != name {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	return ok && id.Name == pkg
}

// isMethodCall reports whether fun is a call of .name on any receiver
// (s.ReTriageStatusOf: the AST has no types, so the method is the name).
func isMethodCall(fun ast.Expr, name string) bool {
	sel, ok := fun.(*ast.SelectorExpr)
	return ok && sel.Sel.Name == name
}

// errorCmpVar reports whether e is `E != nil`, parentheses aside and in
// either operand order, and names E.
func errorCmpVar(e ast.Expr) (string, bool) {
	bin, ok := unparen(e).(*ast.BinaryExpr)
	if !ok || bin.Op != token.NEQ {
		return "", false
	}
	x, y := unparen(bin.X), unparen(bin.Y)
	if isIdent(x, "nil") {
		x, y = y, x
	}
	id, ok := x.(*ast.Ident)
	if !ok || id.Name == "nil" {
		return "", false
	}
	return id.Name, isIdent(y, "nil")
}

// stateCmpVar reports whether e is `X.State != ReTriageRunning`,
// parentheses aside and in either operand order, and names X.
func stateCmpVar(e ast.Expr) (string, bool) {
	bin, ok := unparen(e).(*ast.BinaryExpr)
	if !ok || bin.Op != token.NEQ {
		return "", false
	}
	x, y := unparen(bin.X), unparen(bin.Y)
	if isIdent(x, "ReTriageRunning") {
		x, y = y, x
	}
	state, ok := x.(*ast.SelectorExpr)
	if !ok || state.Sel.Name != "State" {
		return "", false
	}
	id, ok := state.X.(*ast.Ident)
	if !ok || id.Name == "ReTriageRunning" || !isIdent(y, "ReTriageRunning") {
		return "", false
	}
	return id.Name, true
}

// anchorVars names E and X when e is the ruled anchor, `E != nil ||
// X.State != ReTriageRunning`: a disjunction at the top level whose two
// operands, in either order, are the error comparison and the state
// comparison. A conjunct, or an operand that is itself an expression,
// is no anchor and names nothing.
func anchorVars(e ast.Expr) (errX, stateX string) {
	bin, ok := unparen(e).(*ast.BinaryExpr)
	if !ok || bin.Op != token.LOR {
		return "", ""
	}
	e1, isErr := errorCmpVar(bin.X)
	s1, isState := stateCmpVar(bin.Y)
	if !isErr || !isState {
		e1, isErr = errorCmpVar(bin.Y)
		s1, isState = stateCmpVar(bin.X)
	}
	if isErr && isState && e1 != s1 {
		return e1, s1
	}
	return "", ""
}

// TestRetriageWaitIsAnchoredOnThePass: THE ONE WAIT, THE ONE RETURN, THE
// ANCHOR and THE READ. The helper is PARSED (mode 0), never ImportsOnly:
// the rules read the helper's body, and ImportsOnly stops at the import
// block.
func TestRetriageWaitIsAnchoredOnThePass(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, retriageWaitHelperFile, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var helper *ast.FuncDecl
	for _, d := range f.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == "awaitRetriage" {
			helper = fn
		}
	}
	if helper == nil {
		t.Fatalf("%s: no package function awaitRetriage: the wait moved or was renamed, and every caller's wait is unowned. %s", retriageWaitHelperFile, reAnchorNote)
	}
	// THE ONE WAIT: every wait.For call of the helper's body, at any depth.
	var waits []*ast.CallExpr
	ast.Inspect(helper.Body, func(n ast.Node) bool {
		if c, ok := n.(*ast.CallExpr); ok && isPkgCall(c.Fun, "wait", "For") {
			waits = append(waits, c)
		}
		return true
	})
	if len(waits) == 0 {
		t.Fatalf("%s: awaitRetriage does not call wait.For: the wait moved or was reshaped (a loop is not the helper of law L3). %s", fset.Position(helper.Pos()), reAnchorNote)
	}
	if len(waits) > 1 {
		t.Fatalf("%s: awaitRetriage calls wait.For %d times, at %s: the package's wait is ONE. The first call found is not the wait by privilege: a second waits for whatever it likes, and a caller's read follows both. %s",
			fset.Position(waits[1].Pos()), len(waits), positionsText(fset, waits), reAnchorNote)
	}
	lit, ok := waits[0].Args[len(waits[0].Args)-1].(*ast.FuncLit)
	if !ok {
		last := waits[0].Args[len(waits[0].Args)-1]
		t.Fatalf("%s: awaitRetriage's wait.For takes a closure as its last argument, not %s. %s", fset.Position(waits[0].Pos()), exprText(fset, last), reAnchorNote)
	}
	if len(lit.Body.List) == 0 {
		t.Fatalf("%s: awaitRetriage's wait.For closure is empty; its final statement must be %s. %s. %s", fset.Position(lit.Pos()), anchorText, anchorFact, reAnchorNote)
	}
	// THE ONE RETURN: every return statement of the closure, at any depth.
	var returns []*ast.ReturnStmt
	ast.Inspect(lit.Body, func(n ast.Node) bool {
		if r, ok := n.(*ast.ReturnStmt); ok {
			returns = append(returns, r)
		}
		return true
	})
	switch {
	case len(returns) == 0:
		t.Errorf("%s: awaitRetriage's wait.For closure returns nothing; its one return is its final statement, %s. %s", fset.Position(lit.Pos()), anchorText, reAnchorNote)
	case len(returns) > 1:
		t.Errorf("%s: awaitRetriage's wait.For closure has %d return statements, at %s, and must have exactly one, its final statement: a return that decides before the anchor is read ends the wait on nothing. %s",
			fset.Position(returns[0].Pos()), len(returns), positionsText(fset, returns), reAnchorNote)
	}
	// THE ANCHOR: the closure's final statement. E and X are known once
	// it has the ruled shape.
	e, x := "", ""
	final := lit.Body.List[len(lit.Body.List)-1]
	if ret, ok := final.(*ast.ReturnStmt); ok && len(ret.Results) == 1 {
		e, x = anchorVars(ret.Results[0])
	}
	if x == "" {
		t.Errorf("%s: awaitRetriage's wait.For closure's final statement is `%s`, and must be `%s`: the disjunction, at the top level, of the error comparison and the state comparison, in either operand order (a conjunct, or an operand buried in a nested expression, decides nothing). %s. %s",
			fset.Position(final.Pos()), exprText(fset, final), anchorText, anchorFact, reAnchorNote)
		return
	}
	// THE READ: E and X assigned in the closure, in the SAME statement,
	// from a ReTriageStatusOf call that is a direct statement of the
	// closure's body (declared outside or in: only the assignment is
	// read).
	for _, st := range lit.Body.List {
		as, ok := st.(*ast.AssignStmt)
		if !ok || (as.Tok != token.ASSIGN && as.Tok != token.DEFINE) || len(as.Rhs) != 1 {
			continue
		}
		call, ok := unparen(as.Rhs[0]).(*ast.CallExpr)
		if !ok || !isMethodCall(call.Fun, "ReTriageStatusOf") {
			continue
		}
		hasE, hasX := false, false
		for _, lhs := range as.Lhs {
			if isIdent(lhs, e) {
				hasE = true
			}
			if isIdent(lhs, x) {
				hasX = true
			}
		}
		if hasE && hasX {
			return
		}
	}
	t.Errorf("%s: awaitRetriage's wait.For closure does not assign E (%s) and X (%s) in the same statement of its body from a ReTriageStatusOf call: the wait no longer reads the pass's published state, and its error, where it decides (a status read before the wait, or inside a nested closure, is stale: it decides on the kick's registration, or on nothing; an error operand never assigned in the closure makes the return decide nothing). %s",
		fset.Position(lit.Pos()), e, x, reAnchorNote)
}

// recvTypeName names a method's receiver type as a reader writes it: the
// star kept, the type parameter's brackets dropped.
func recvTypeName(e ast.Expr) string {
	star := ""
	for {
		switch x := e.(type) {
		case *ast.StarExpr:
			star += "*"
			e = x.X
		case *ast.ParenExpr:
			e = x.X
		case *ast.IndexExpr:
			e = x.X
		case *ast.IndexListExpr:
			e = x.X
		case *ast.Ident:
			return star + x.Name
		default:
			return star + "<unnamed>"
		}
	}
}

// TestRetriageWaitHasNoMethodForm: NO METHOD named awaitRetriage on any
// type of the package's test files. Each file is PARSED (mode 0): a
// method is a declaration in the body, past the import block.
func TestRetriageWaitHasNoMethodForm(t *testing.T) {
	fset := token.NewFileSet()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	parsed := 0
	for _, ent := range entries {
		name := ent.Name()
		if ent.IsDir() || !strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		parsed++
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Recv == nil || fn.Name.Name != "awaitRetriage" {
				continue
			}
			recv := "<unnamed>"
			if len(fn.Recv.List) > 0 {
				recv = recvTypeName(fn.Recv.List[0].Type)
			}
			t.Errorf("%s: a method awaitRetriage on %s: the wait is the package function awaitRetriage(t, *Service, defectID) in %s, the one definition. A method form (the matchEnv shim this pin deleted with, add-test-strategy task 4.3b) lets a caller reach the wait without the service named, and a copy waits for whatever it likes: say awaitRetriage(t, e.svc, id) at the caller and delete the method",
				fset.Position(fn.Pos()), recv, retriageWaitHelperFile)
		}
	}
	if parsed == 0 {
		wd, err := os.Getwd()
		if err != nil {
			wd = "<unknown>"
		}
		t.Fatalf("no _test.go file under %s: the pin reads the wrong directory", wd)
	}
}

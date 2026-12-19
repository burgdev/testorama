package triage

// retriage_drain_pin_test.go — THE STATIC PIN on the drain's three
// registrations (openspec fix-test-mechanics-batch-9, item 4; design §4;
// the pin batch 8 returned: under the hold the detector reported 7 of 10
// processes, the silent three its own scheduler edges — a red under
// repetition is evidence, never the oracle, law L4).
//
// THE LAW (test-strategy, "No oracle waits on a transient state", the
// scenario "A detached pass outlives its test: the environment drains the
// lane"): every constructor that opens a database and builds the lane's
// service registers ONE drain — the package function drainRetriageLanes,
// never a method, never a copy per environment — in a cleanup registered
// AFTER its database close, so it runs BEFORE it (cleanups run
// last-registered first) and the drain waits against an open database.
//
// THE READ, per constructor's file, by Go's parser (the shape of
// retriage_wait_pin_test.go):
//
//   - THE CONSTRUCTOR exists as a package function of its name.
//   - EXACTLY ONE call to the bare identifier drainRetriageLanes in its
//     body, at any depth — never a selector (a method on the environment),
//     never another name (a copy).
//   - THE CALL SITS INSIDE a function literal passed to t.Cleanup.
//   - THE ORDER: that t.Cleanup call follows the LAST t.Cleanup whose
//     function literal closes THE DATABASE — `.Close` on the identifier the
//     constructor's `db.Open` call assigns, never the first `.Close` of any
//     kind (a file's close registered ahead of the drain must not stand for
//     the database's: fix-test-mechanics-batch-9's code review, D6).
//
// Each failure names the constructor and its file. THE ORACLE HAS NOTHING
// TO CHECK: a file or a constructor gone is a red by name, never a silent
// pass. An equivalent re-homing (one constructor building on another, so
// the drain is registered once above both) updates this read in the SAME
// change, under review.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
)

// drainRegistrations names the three constructors that open a database and
// build the lane's service, by file.
var drainRegistrations = []struct {
	file        string
	constructor string
}{
	{"consumer_test.go", "newConsumerEnv"},
	{"defects_test.go", "newDefectsEnv"},
	{"ingest_stamp_test.go", "newStampEnv"},
}

// drainHelper is the ONE drain: a package function over the service.
const drainHelper = "drainRetriageLanes"

// TestRetriageDrainIsRegisteredByEveryEnvironment reads the three
// constructors and holds each registration to the rules above. Each file is
// PARSED (mode 0): the rules read the constructors' bodies.
func TestRetriageDrainIsRegisteredByEveryEnvironment(t *testing.T) {
	fset := token.NewFileSet()
	parsed := 0
	for _, site := range drainRegistrations {
		if _, err := os.Stat(site.file); err != nil {
			t.Errorf("%s: the file of %s cannot be read (%v): the drain's registration is unowned", site.file, site.constructor, err)
			continue
		}
		f, err := parser.ParseFile(fset, site.file, nil, 0)
		if err != nil {
			t.Errorf("%s: %v", site.file, err)
			continue
		}
		parsed++
		var ctor *ast.FuncDecl
		for _, d := range f.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == site.constructor {
				ctor = fn
			}
		}
		if ctor == nil {
			t.Errorf("%s: no package function %s: the constructor moved or was renamed, and the drain's registration is unowned", site.file, site.constructor)
			continue
		}
		pos := func(n ast.Node) string { return fset.Position(n.Pos()).String() }

		// Every call to the drain's name, at any depth, with the Cleanup
		// call (if any) that encloses it; every t.Cleanup call whose
		// function literal closes the database.
		var drainCalls []*ast.CallExpr
		var drainCleanups []*ast.CallExpr // the t.Cleanup calls, in order, that enclose a drain call
		var closeCleanups []ast.Node      // the t.Cleanup calls whose literal closes THE DATABASE
		// THE DATABASE: the identifier the constructor's db.Open call assigns
		// (`d, err := db.Open(…)` → d), read before anything is compared.
		dbVar := ""
		ast.Inspect(ctor.Body, func(n ast.Node) bool {
			as, ok := n.(*ast.AssignStmt)
			if !ok || len(as.Rhs) != 1 || len(as.Lhs) == 0 {
				return true // `d, err := db.Open(…)`: one call, two names — the handle is the first
			}
			call, ok := as.Rhs[0].(*ast.CallExpr)
			if !ok {
				return true
			}
			if sel, ok := call.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Open" && strings.HasPrefix(exprText(fset, sel.X), "db") {
				if id, ok := as.Lhs[0].(*ast.Ident); ok {
					dbVar = id.Name
				}
			}
			return true
		})
		if dbVar == "" {
			t.Errorf("%s: %s assigns no db.Open call to an identifier: the database the drain must precede is unnamed; the read resolves it from `name, err := db.Open(…)`", site.file, site.constructor)
			continue
		}
		isCleanup := func(c *ast.CallExpr) bool {
			sel, ok := c.Fun.(*ast.SelectorExpr)
			return ok && sel.Sel.Name == "Cleanup"
		}
		enclosingCleanup := func(n ast.Node) *ast.CallExpr {
			var found *ast.CallExpr
			ast.Inspect(ctor.Body, func(cur ast.Node) bool {
				c, ok := cur.(*ast.CallExpr)
				if !ok || !isCleanup(c) || found != nil {
					return found == nil
				}
				for _, a := range c.Args {
					if lit, ok := a.(*ast.FuncLit); ok && n.Pos() >= lit.Body.Pos() && n.End() <= lit.Body.End() {
						found = c
					}
				}
				return found == nil
			})
			return found
		}
		ast.Inspect(ctor.Body, func(n ast.Node) bool {
			c, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			if id, ok := c.Fun.(*ast.Ident); ok && id.Name == drainHelper {
				drainCalls = append(drainCalls, c)
				if cu := enclosingCleanup(c); cu != nil {
					drainCleanups = append(drainCleanups, cu)
				}
			}
			if isCleanup(c) {
				for _, a := range c.Args {
					if lit, ok := a.(*ast.FuncLit); ok {
						closesDatabase := false
						ast.Inspect(lit.Body, func(m ast.Node) bool {
							if cc, ok := m.(*ast.CallExpr); ok {
								// `.Close` on THE DATABASE's identifier — a file's close is not it (D6)
								if sel, ok := cc.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Close" {
									if id, ok := sel.X.(*ast.Ident); ok && id.Name == dbVar {
										closesDatabase = true
									}
								}
							}
							return true
						})
						if closesDatabase {
							closeCleanups = append(closeCleanups, c)
						}
					}
				}
			}
			return true
		})
		switch {
		case len(drainCalls) == 0:
			t.Errorf("%s: %s never calls %s: the tests it builds kick re-triage lanes that outlive their test into the next test's writes (CI's race). Register the ONE drain in a t.Cleanup after the database's close", site.file, site.constructor, drainHelper)
			continue
		case len(drainCalls) > 1:
			positions := make([]string, 0, len(drainCalls))
			for _, c := range drainCalls {
				positions = append(positions, pos(c))
			}
			t.Errorf("%s: %s calls %s %d times (%s): the law reads ONE registration — a second drain waits twice over the same lanes", site.file, site.constructor, drainHelper, len(drainCalls), strings.Join(positions, ", "))
			continue
		}
		if sel, ok := drainCalls[0].Fun.(*ast.SelectorExpr); ok {
			t.Errorf("%s: %s drains through %s.%s, a method or a copy, not the package function %s: a per-environment copy waits for whatever it likes. Say %s(t, svc) at the call", site.file, site.constructor, exprText(fset, sel.X), sel.Sel.Name, drainHelper, drainHelper)
			continue
		}
		if len(drainCleanups) != 1 {
			t.Errorf("%s: %s's call to %s (%s) sits in no t.Cleanup function literal: a drain the constructor merely calls would run before any lane was kicked, not at the test's end", site.file, site.constructor, drainHelper, pos(drainCalls[0]))
			continue
		}
		if len(closeCleanups) == 0 {
			t.Errorf("%s: %s registers no t.Cleanup that closes the database: the drain's order (after the close's cleanup, so before the close) has nothing to stand against", site.file, site.constructor)
			continue
		}
		// The LAST cleanup that closes the database: the drain follows every one of them.
		lastClose := closeCleanups[len(closeCleanups)-1]
		if drainCleanups[0].Pos() < lastClose.Pos() {
			t.Errorf("%s: %s registers the drain's cleanup (%s) BEFORE the database close's (%s, closing %s): cleanups run last-registered first, so the drain would run AFTER the close, against a closed database. Register it after the database's close cleanup", site.file, site.constructor, pos(drainCleanups[0]), pos(lastClose), dbVar)
			continue
		}
		t.Logf("%s: %s registers %s once, in a cleanup after the database %s's close (%s follows %s)", site.file, site.constructor, drainHelper, dbVar, pos(drainCleanups[0]), pos(lastClose))
	}
	if parsed == 0 {
		t.Fatalf("no constructor file parsed under %s: the read reads the wrong directory", mustWd())
	}
}

// mustWd names the working directory for a failure message.
func mustWd() string {
	wd, err := os.Getwd()
	if err != nil {
		return "<unknown>"
	}
	return wd
}

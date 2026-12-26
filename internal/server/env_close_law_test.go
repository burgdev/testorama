package server_test

// env_close_law_test.go — THE STATIC LAW (openspec fix-env-planes-close,
// task 3; design R-E4; the test-harness delta "Every test env closes its
// server before its database"): every server construction in this
// package's test files is closed by its own function. The design
// system's L-laws (web/tests/designSystemLaw.spec.ts) are the precedent.
//
// THE CONSTRUCTORS are read from the package's non-test source:
// NewWithOptions and every top-level function that returns a *Server
// through it, transitively (today New and NewWithVersions; a new one is
// caught with no edit here), qualified (server.X) or not.
//
// FOR A CONSTRUCTION ASSIGNED TO A VARIABLE v IN A FUNCTION F (a test, a
// helper, or a function literal), THE LAW ACCEPTS EXACTLY TWO THINGS:
//
//   (a) F contains a t.Cleanup(...) or a defer whose argument reaches
//       v.Close — as the method value (t.Cleanup(v.Close), the shared
//       helper's own shape), as a direct call, or inside the cleanup
//       closure (any depth: the closure's body invokes v.Close, or hands
//       v to a helper that does);
//   (b) F hands v, anywhere in its body, to a top-level function of the
//       package's test files (the shared helper included) whose OWN
//       body the law reads and finds closing its parameter — a direct
//       call, a defer, a cleanup or a closure (stopDetServer's shape).
//
// Returning v does not count. A method on the env that closes it is NOT
// a rule (bootTokenEnv's close() would pass while e2 is never closed).
// There is no "allowed set" of helper names: a helper counts only
// through its body. A construction that is not assigned to a plain
// variable inside a function (a call statement, `_`, a field
// assignment, a composite literal's field, a package-level var) FAILS
// CLOSED. The ratchet below is EMPTY and stays empty.

import (
	"go/ast"
	"go/parser"
	gotoken "go/token" // the package already declares a top-level token type (it_ui_paths_golden_test.go)
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// envCloseLawRatchet lists the constructions the law would accept
// without a Close, each with its reason. EMPTY and it stays empty: an
// entry here fails the law as loudly as a violation, so the list can
// never grow into an allowed set by accident.
var envCloseLawRatchet = map[string]string{}

func TestEveryTestEnvClosesItsServer(t *testing.T) {
	t.Parallel()
	if len(envCloseLawRatchet) != 0 {
		t.Errorf("the env-close law's ratchet must be EMPTY and stay empty; it lists %d entry(ies): %v", len(envCloseLawRatchet), envCloseLawRatchet)
	}
	// The package's directory is the working directory go test sets:
	// under -trimpath the compiler's file names are no directories
	// (openspec improve-build-time, R2).
	const dir = "."
	fset := gotoken.NewFileSet()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read %s: %v", dir, err)
	}
	var srcFiles, internal, external []*ast.File
	for _, ent := range entries {
		name := ent.Name()
		if !strings.HasSuffix(name, ".go") {
			continue
		}
		af, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}
		switch {
		case !strings.HasSuffix(name, "_test.go"):
			srcFiles = append(srcFiles, af)
		case af.Name.Name == "server_test":
			external = append(external, af)
		default:
			internal = append(internal, af)
		}
	}
	// 1. The constructors, derived from the source.
	ctors := map[string]bool{"NewWithOptions": true}
	for changed := true; changed; {
		changed = false
		for _, af := range srcFiles {
			for _, d := range af.Decls {
				fd, ok := d.(*ast.FuncDecl)
				if !ok || fd.Recv != nil || fd.Body == nil || ctors[fd.Name.Name] || !returnsServerPtr(fd) {
					continue
				}
				if invokesAnyCall(fd.Body, func(ce *ast.CallExpr) bool { return isConstructorCall(ce, ctors) }) {
					ctors[fd.Name.Name] = true
					changed = true
				}
			}
		}
	}
	// The derivation's self-check: the two constructors that reach
	// NewWithOptions through New must be in the set.
	for _, want := range []string{"New", "NewWithVersions"} {
		if !ctors[want] {
			t.Errorf("constructor derivation: %s is missing from %v (it returns a *Server through NewWithOptions)", want, ctors)
		}
	}
	// 2. The top-level functions of each test package, by name (methods
	// are not followed: there is no third rule).
	funcs := map[string]map[string]*ast.FuncDecl{"internal": {}, "external": {}}
	for kind, files := range map[string][]*ast.File{"internal": internal, "external": external} {
		for _, af := range files {
			for _, d := range af.Decls {
				if fd, ok := d.(*ast.FuncDecl); ok && fd.Recv == nil {
					funcs[kind][fd.Name.Name] = fd
				}
			}
		}
	}
	law := &envCloseLaw{ctors: ctors, funcs: funcs}
	for _, af := range internal {
		law.check(t, fset, af, "internal")
	}
	for _, af := range external {
		law.check(t, fset, af, "external")
	}
}

type envCloseLaw struct {
	ctors map[string]bool
	funcs map[string]map[string]*ast.FuncDecl
	kind  string // the package the file under check belongs to
}

// construction is one server construction: the call, the variable it is
// assigned to ("" when the law cannot classify the assignment), and the
// function whose body directly contains it (a declaration or a literal).
type construction struct {
	call *ast.CallExpr
	v    string
	body *ast.BlockStmt // the enclosing function's body; nil outside any function
	name string         // the enclosing function's name, for messages
}

// fnCtx is the function context the visitor carries: the enclosing
// declaration, the innermost function literal, and the name to report.
type fnCtx struct {
	fn   *ast.FuncDecl
	lit  *ast.FuncLit
	name string
}

func (c fnCtx) body() *ast.BlockStmt {
	if c.lit != nil {
		return c.lit.Body
	}
	if c.fn != nil {
		return c.fn.Body
	}
	return nil
}

type lawVisitor struct {
	law     *envCloseLaw
	fset    *gotoken.FileSet
	cur     fnCtx
	found   *[]construction
	seenRhs map[*ast.CallExpr]bool // constructions already classified through their assignment
}

func (v *lawVisitor) Visit(n ast.Node) ast.Visitor {
	if n == nil {
		return nil
	}
	switch x := n.(type) {
	case *ast.FuncDecl:
		if x.Body == nil {
			return nil
		}
		child := *v
		child.cur = fnCtx{fn: x, name: x.Name.Name}
		return &child
	case *ast.FuncLit:
		child := *v
		child.cur = fnCtx{fn: v.cur.fn, lit: x, name: v.cur.name + ".func"}
		return &child
	case *ast.AssignStmt:
		for i, rhs := range x.Rhs {
			ce, ok := rhs.(*ast.CallExpr)
			if !ok || !v.law.isConstructor(ce) {
				continue
			}
			v.seenRhs[ce] = true
			c := construction{call: ce, body: v.cur.body(), name: v.cur.name}
			if i < len(x.Lhs) {
				if id, ok := x.Lhs[i].(*ast.Ident); ok && id.Name != "_" {
					c.v = id.Name
				}
			}
			*v.found = append(*v.found, c)
		}
	case *ast.GenDecl:
		for _, spec := range x.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for i, val := range vs.Values {
				ce, ok := val.(*ast.CallExpr)
				if !ok || !v.law.isConstructor(ce) {
					continue
				}
				v.seenRhs[ce] = true
				c := construction{call: ce, body: v.cur.body(), name: v.cur.name}
				if i < len(vs.Names) && vs.Names[i].Name != "_" {
					c.v = vs.Names[i].Name
				}
				*v.found = append(*v.found, c)
			}
		}
	case *ast.CallExpr:
		// A construction anywhere else — a call statement, an argument, a
		// field's value, a non-ident or blank lhs — is unassigned: fails
		// closed.
		if v.law.isConstructor(x) && !v.seenRhs[x] {
			v.seenRhs[x] = true
			*v.found = append(*v.found, construction{call: x, body: v.cur.body(), name: v.cur.name})
		}
	}
	return v
}

func (law *envCloseLaw) check(t *testing.T, fset *gotoken.FileSet, af *ast.File, kind string) {
	law.kind = kind
	var found []construction
	v := &lawVisitor{law: law, fset: fset, found: &found, seenRhs: map[*ast.CallExpr]bool{}}
	ast.Walk(v, af)
	for _, c := range found {
		pos := fset.Position(c.call.Pos())
		if c.v == "" || c.body == nil {
			t.Errorf("%s:%d: %s: a server construction the law cannot classify (not assigned to a plain variable inside a function) fails closed — assign it and close it, or serve it through serveEnv", filepath.Base(pos.Filename), pos.Line, c.name)
			continue
		}
		if law.closesIn(c.body, c.v) {
			continue
		}
		t.Errorf("%s:%d: %s: constructs a server (%s) and never closes it (no t.Cleanup or defer here reaches %s.Close, and no helper it is handed to closes its parameter); add t.Cleanup(%s.Close) or defer %s.Close here, or serve it through serveEnv, or hand it to a helper whose own body closes it", filepath.Base(pos.Filename), pos.Line, c.name, c.v, c.v, c.v, c.v)
	}
}

// closesIn is the law's verdict on one function body: rule (a), then
// rule (b).
func (law *envCloseLaw) closesIn(body *ast.BlockStmt, v string) bool {
	return law.teardownReaches(body, v) || law.handedToCloser(body, v)
}

// teardownReaches — rule (a): some defer, or some t.Cleanup(x), anywhere
// in the function (nested closures included), where evaluating x reaches
// v.Close.
func (law *envCloseLaw) teardownReaches(body *ast.BlockStmt, v string) bool {
	return anyNode(body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.DeferStmt:
			return law.reachesClose(x.Call, v)
		case *ast.CallExpr:
			if sel, ok := x.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Cleanup" && len(x.Args) == 1 {
				return law.reachesClose(x.Args[0], v)
			}
		}
		return false
	})
}

// reachesClose: evaluating e invokes v.Close — the method value, a
// direct call, a closure whose body invokes it or hands v to a helper
// that does (any depth), or a local helper call with v as an argument
// whose body closes that parameter.
func (law *envCloseLaw) reachesClose(e ast.Expr, v string) bool {
	switch x := e.(type) {
	case *ast.SelectorExpr:
		return x.Sel.Name == "Close" && isIdent(x.X, v)
	case *ast.CallExpr:
		if isCloseCallOn(x, v) {
			return true
		}
		return law.handedToCloser(x, v)
	case *ast.FuncLit:
		return hasCloseSelector(x.Body, v) || law.handedToCloser(x.Body, v)
	}
	return false
}

// handedToCloser — rule (b): some call in body (any depth) passes v as
// an argument to a top-level test function of the package whose own
// body closes the parameter v lands in.
func (law *envCloseLaw) handedToCloser(body ast.Node, v string) bool {
	return anyNode(body, func(n ast.Node) bool {
		ce, ok := n.(*ast.CallExpr)
		return ok && law.helperCallCloses(ce, v)
	})
}

// helperCallCloses: ce calls a top-level test function of the right
// package with v among its arguments, and that function's body carries
// `param.Close` — as a direct call, a defer, a cleanup or a closure
// (stopDetServer's shape): one read of the body, no names.
func (law *envCloseLaw) helperCallCloses(ce *ast.CallExpr, v string) bool {
	var fd *ast.FuncDecl
	switch f := ce.Fun.(type) {
	case *ast.Ident:
		fd = law.funcs[law.kind][f.Name]
	case *ast.SelectorExpr:
		if isIdent(f.X, "server") {
			fd = law.funcs["internal"][f.Sel.Name]
		}
	}
	if fd == nil || fd.Body == nil {
		return false
	}
	i := argIndex(ce, v)
	if i < 0 {
		return false
	}
	p := paramName(fd, i)
	return p != "" && hasCloseSelector(fd.Body, p)
}

func paramName(fd *ast.FuncDecl, i int) string {
	if fd.Type.Params == nil {
		return ""
	}
	k := 0
	for _, fld := range fd.Type.Params.List {
		for _, n := range fld.Names {
			if k == i {
				return n.Name
			}
			k++
		}
	}
	return ""
}

func argIndex(ce *ast.CallExpr, v string) int {
	for i, a := range ce.Args {
		if isIdent(a, v) {
			return i
		}
	}
	return -1
}

// isCloseCallOn: ce is `name.Close(...)`.
func isCloseCallOn(ce *ast.CallExpr, name string) bool {
	sel, ok := ce.Fun.(*ast.SelectorExpr)
	return ok && sel.Sel.Name == "Close" && isIdent(sel.X, name)
}

// hasCloseSelector: `name.Close` appears anywhere in body (any depth) —
// a call's callee or a method value.
func hasCloseSelector(body ast.Node, name string) bool {
	return anyNode(body, func(n ast.Node) bool {
		s, ok := n.(*ast.SelectorExpr)
		return ok && s.Sel.Name == "Close" && isIdent(s.X, name)
	})
}

// anyNode: some node under body (body included) satisfies pred.
func anyNode(body ast.Node, pred func(ast.Node) bool) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if pred(n) {
			found = true
		}
		return !found
	})
	return found
}

// invokesAnyCall: some CallExpr under body satisfies pred.
func invokesAnyCall(body ast.Node, pred func(*ast.CallExpr) bool) bool {
	return anyNode(body, func(n ast.Node) bool {
		ce, ok := n.(*ast.CallExpr)
		return ok && pred(ce)
	})
}

func isConstructorCall(ce *ast.CallExpr, ctors map[string]bool) bool {
	switch f := ce.Fun.(type) {
	case *ast.Ident:
		return ctors[f.Name]
	case *ast.SelectorExpr:
		return isIdent(f.X, "server") && ctors[f.Sel.Name]
	}
	return false
}

func (law *envCloseLaw) isConstructor(ce *ast.CallExpr) bool { return isConstructorCall(ce, law.ctors) }

// returnsServerPtr: exactly one result, of type *Server.
func returnsServerPtr(fd *ast.FuncDecl) bool {
	if fd.Type.Results == nil || len(fd.Type.Results.List) != 1 {
		return false
	}
	star, ok := fd.Type.Results.List[0].Type.(*ast.StarExpr)
	return ok && isIdent(star.X, "Server")
}

func isIdent(e ast.Expr, name string) bool {
	id, ok := e.(*ast.Ident)
	return ok && id.Name == name
}

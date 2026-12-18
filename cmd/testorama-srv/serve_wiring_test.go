package main

// serve_wiring_test.go — P2b's leg for the serverless flavor's serve
// (fix-pg-s3-blockers; server-ops "Both serves take the pair from the one
// function"), the flavor Dockerfile.srv builds. A go/parser read of THIS
// package's own serve.go (srv_test.go's ListenTCP idiom) judging the
// call site's shape: the checker the ingest service takes and the checker
// the server takes are both fields of ONE ops.WireDisk result, and no
// *ops.Checker local or ops.NewChecker call exists in serve. The leg READS
// because the nil-safe receiver makes a typed nil inert at runtime — no
// boot can tell a true nil from a guarded one. The full binary's Serve
// carries its own leg (internal/commands/full/serve_wiring_test.go); M2c
// — the pre-change lines restored at ONE site — reds that site's leg and
// leaves the other green. A site the leg cannot find reds (fail-closed).

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

// TestSrvServeTakesTheDiskPairFromWireDisk is the serverless flavor's leg.
func TestSrvServeTakesTheDiskPairFromWireDisk(t *testing.T) {
	judgeServeDiskWiring(t, "serve.go", "serve")
}

// judgeServeDiskWiring reads file's function fnName and judges its disk-cap
// wiring: exactly one `x := ops.WireDisk(…)`; the ingest.NewService call's
// options literal carries `Disk: x.Disk`; the server.NewWithOptions call's
// fifth argument is `x.Checker`; no local of type *ops.Checker is declared
// and no ops.NewChecker is called. Every miss is named with its line.
func judgeServeDiskWiring(t *testing.T, file, fnName string) {
	t.Helper()
	fset := token.NewFileSet()
	pf, err := parser.ParseFile(fset, file, nil, 0)
	if err != nil {
		t.Fatalf("parse %s: %v", file, err)
	}
	var fn *ast.FuncDecl
	for _, d := range pf.Decls {
		if f, ok := d.(*ast.FuncDecl); ok && f.Name.Name == fnName && f.Body != nil {
			fn = f
		}
	}
	if fn == nil {
		t.Fatalf("%s: the serve function %s was not found — the call site moved; this leg cannot judge it", file, fnName)
	}
	pos := func(n ast.Node) string { return fmt.Sprintf("%s:%d", file, fset.Position(n.Pos()).Line) }
	isPkgCall := func(call *ast.CallExpr, pkg, name string) bool {
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return false
		}
		id, ok := sel.X.(*ast.Ident)
		return ok && id.Name == pkg && sel.Sel.Name == name
	}
	isCheckerPtrType := func(e ast.Expr) bool {
		star, ok := e.(*ast.StarExpr)
		if !ok {
			return false
		}
		sel, ok := star.X.(*ast.SelectorExpr)
		if !ok {
			return false
		}
		id, ok := sel.X.(*ast.Ident)
		return ok && id.Name == "ops" && sel.Sel.Name == "Checker"
	}
	fieldValue := func(cl *ast.CompositeLit, name string) ast.Expr {
		for _, el := range cl.Elts {
			if kv, ok := el.(*ast.KeyValueExpr); ok {
				if id, ok := kv.Key.(*ast.Ident); ok && id.Name == name {
					return kv.Value
				}
			}
		}
		return nil
	}
	isFieldOf := func(e ast.Expr, varName, field string) bool {
		sel, ok := e.(*ast.SelectorExpr)
		if !ok {
			return false
		}
		id, ok := sel.X.(*ast.Ident)
		return ok && id.Name == varName && sel.Sel.Name == field
	}

	var (
		wireDiskVar    string
		wireDiskCalls  int
		optionsLiteral *ast.CompositeLit
		newWithOptions int
		fifthArg       ast.Expr
	)
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.GenDecl:
			if x.Tok != token.VAR {
				return true
			}
			for _, sp := range x.Specs {
				if vs, ok := sp.(*ast.ValueSpec); ok && isCheckerPtrType(vs.Type) {
					t.Errorf("%s: %s declares a local of type *ops.Checker — the pre-change shape; the pair must come from ops.WireDisk", pos(vs), fnName)
				}
			}
		case *ast.AssignStmt:
			if len(x.Lhs) == 1 && len(x.Rhs) == 1 && x.Tok == token.DEFINE {
				if call, ok := x.Rhs[0].(*ast.CallExpr); ok && isPkgCall(call, "ops", "WireDisk") {
					wireDiskCalls++
					if id, ok := x.Lhs[0].(*ast.Ident); ok {
						wireDiskVar = id.Name
					}
				}
			}
		case *ast.CallExpr:
			if isPkgCall(x, "ops", "NewChecker") {
				t.Errorf("%s: %s builds a checker itself (ops.NewChecker) — the pair must come from ops.WireDisk", pos(x), fnName)
			}
			if isPkgCall(x, "ingest", "NewService") && len(x.Args) >= 3 {
				cl, ok := x.Args[2].(*ast.CompositeLit)
				if !ok {
					t.Errorf("%s: ingest.NewService's options argument is not a composite literal — this leg cannot read its Disk field", pos(x))
					return true
				}
				optionsLiteral = cl
			}
			if isPkgCall(x, "server", "NewWithOptions") && len(x.Args) >= 5 {
				newWithOptions++
				fifthArg = x.Args[4]
			}
		}
		return true
	})

	if wireDiskCalls != 1 || wireDiskVar == "" {
		t.Errorf("%s: %s must take the disk-cap pair from exactly one `x := ops.WireDisk(…)`; found %d", file, fnName, wireDiskCalls)
		return
	}
	if optionsLiteral == nil {
		t.Errorf("%s: %s no longer passes an ingest.Options literal to ingest.NewService — the call site moved; this leg cannot judge it", file, fnName)
		return
	}
	diskValue := fieldValue(optionsLiteral, "Disk")
	if diskValue == nil {
		t.Errorf("%s: the ingest.Options literal carries no Disk field — this leg cannot judge it", pos(optionsLiteral))
	} else if !isFieldOf(diskValue, wireDiskVar, "Disk") {
		t.Errorf("%s: ingest.Options.Disk must be %s.Disk (the interface field of the ONE ops.WireDisk result); got %s", pos(diskValue), wireDiskVar, exprString(diskValue))
	}
	if newWithOptions != 1 {
		t.Errorf("%s: %s must call server.NewWithOptions exactly once; found %d", file, fnName, newWithOptions)
		return
	}
	if !isFieldOf(fifthArg, wireDiskVar, "Checker") {
		t.Errorf("%s: server.NewWithOptions's fifth argument must be %s.Checker (the pointer field of the same ops.WireDisk result); got %s", pos(fifthArg), wireDiskVar, exprString(fifthArg))
	}
}

// exprString renders a small expression for a red line.
func exprString(e ast.Expr) string {
	switch x := e.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.SelectorExpr:
		return exprString(x.X) + "." + x.Sel.Name
	case *ast.CallExpr:
		return exprString(x.Fun) + "(…)"
	case *ast.StarExpr:
		return "*" + exprString(x.X)
	default:
		return fmt.Sprintf("%T", e)
	}
}

package server

import (
	"context"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"net"
	"strings"
	"testing"
)

// TestListenTCPNilAndCancelledContextRefuseBind pins fix-guards-complete-legible
// M2a: ListenTCP fails closed on a nil context (returning nil listener and
// "server: nil context", never panicking or binding), refuses an already-
// cancelled context across free numeric, occupied loopback (never EADDRINUSE),
// and empty-host addresses with nil listener and context.Canceled, and binds
// cleanly on a live context.
func TestListenTCPNilAndCancelledContextRefuseBind(t *testing.T) {
	occ, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("open occupied loopback listener: %v", err)
	}
	defer func() { _ = occ.Close() }()

	// Nil context: fail closed before select / bind(2) without panicking.
	var nilCtx context.Context
	for _, tc := range []struct {
		name string
		addr string
	}{
		{"free numeric", "127.0.0.1:0"},
		{"occupied loopback", occ.Addr().String()},
		{"empty host", ":0"},
	} {
		ln, lerr := ListenTCP(nilCtx, tc.addr)
		if ln != nil {
			_ = ln.Close()
		}
		if ln != nil || lerr == nil || !strings.Contains(lerr.Error(), "server: nil context") {
			t.Fatalf("ListenTCP(nil, %s %s) = (listener=%v, err=%v), want (false, server: nil context)",
				tc.name, tc.addr, ln != nil, lerr)
		}
	}

	// Cancelled context: refuse every address shape before bind(2).
	dead, cancel := context.WithCancel(t.Context())
	cancel()
	for _, tc := range []struct {
		name string
		addr string
	}{
		{"free numeric", "127.0.0.1:0"},
		{"occupied loopback", occ.Addr().String()},
		{"empty host", ":0"},
	} {
		ln, lerr := ListenTCP(dead, tc.addr)
		if ln != nil {
			_ = ln.Close()
		}
		if ln != nil || !errors.Is(lerr, context.Canceled) {
			t.Fatalf("ListenTCP(cancelled, %s %s) = (listener=%v, err=%v), want (false, context.Canceled)",
				tc.name, tc.addr, ln != nil, lerr)
		}
	}

	// Live context: binds and closes cleanly.
	ln, err := ListenTCP(t.Context(), "127.0.0.1:0")
	if err != nil {
		t.Fatalf("ListenTCP live: %v", err)
	}
	if err := ln.Close(); err != nil {
		t.Fatalf("close live listener: %v", err)
	}
}

// TestListenTCPGuardOrdering pins structurally on listen.go that:
//  1. Exactly one .Listen( call exists, inside ListenTCP;
//  2. Inside ListenTCP, an `if ctx == nil` guard precedes a non-blocking
//     `select` receiving `<-ctx.Done()`, which precedes `.Listen(`.
func TestListenTCPGuardOrdering(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "listen.go", nil, 0)
	if err != nil {
		t.Fatalf("parse listen.go: %v", err)
	}

	var listenInside, listenOutside int
	var nilGuardPos, selectGuardPos, listenPos token.Pos

	isCtxNilCheck := func(expr ast.Expr) bool {
		bin, ok := expr.(*ast.BinaryExpr)
		if !ok || bin.Op != token.EQL {
			return false
		}
		l, lok := bin.X.(*ast.Ident)
		r, rok := bin.Y.(*ast.Ident)
		if !lok || !rok {
			return false
		}
		return (l.Name == "ctx" && r.Name == "nil") || (l.Name == "nil" && r.Name == "ctx")
	}

	isCtxDoneRecv := func(n ast.Node) bool {
		var found bool
		ast.Inspect(n, func(m ast.Node) bool {
			u, ok := m.(*ast.UnaryExpr)
			if !ok || u.Op != token.ARROW {
				return true
			}
			call, ok := u.X.(*ast.CallExpr)
			if !ok || len(call.Args) != 0 {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "Done" {
				return true
			}
			if id, ok := sel.X.(*ast.Ident); ok && id.Name == "ctx" {
				found = true
				return false
			}
			return true
		})
		return found
	}

	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		fnName := fn.Name.Name
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.IfStmt:
				if fnName == "ListenTCP" && isCtxNilCheck(x.Cond) && !nilGuardPos.IsValid() {
					nilGuardPos = x.Pos()
				}
			case *ast.SelectStmt:
				if fnName != "ListenTCP" {
					return true
				}
				hasDefault, hasCtxDone := false, false
				for _, s := range x.Body.List {
					cc, ok := s.(*ast.CommClause)
					if !ok {
						continue
					}
					if cc.Comm == nil {
						hasDefault = true
					} else if isCtxDoneRecv(cc.Comm) {
						hasCtxDone = true
					}
				}
				if hasDefault && hasCtxDone && !selectGuardPos.IsValid() {
					selectGuardPos = x.Pos()
				}
			case *ast.CallExpr:
				if sel, ok := x.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Listen" {
					if fnName == "ListenTCP" {
						listenInside++
						if !listenPos.IsValid() {
							listenPos = x.Pos()
						}
					} else {
						listenOutside++
					}
				}
			}
			return true
		})
	}

	if listenInside != 1 || listenOutside != 0 {
		t.Errorf("listen.go .Listen( calls: inside ListenTCP=%d outside=%d, want 1 and 0", listenInside, listenOutside)
	}
	if !nilGuardPos.IsValid() || !selectGuardPos.IsValid() || !listenPos.IsValid() ||
		nilGuardPos >= selectGuardPos || selectGuardPos >= listenPos {
		t.Errorf("ListenTCP guard order: nilGuard=%v selectGuard=%v listen=%v (want nilGuard < selectGuard < listen)",
			nilGuardPos, selectGuardPos, listenPos)
	}
}

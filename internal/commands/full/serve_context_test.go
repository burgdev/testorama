package full

// serve_context_test.go pins M-C6 of fix-lint-context (design 3.4, R-LC-5)
// and fix-test-mechanics-batch-4 Item 1 (server-ops "A cancelled serve
// refuses every TCP listener bind"): every TCP bind in serve.go routes
// through listenTCP on the serve's ctx, checking ctx.Done() BEFORE bind(2)
// so an already-cancelled serve refuses numeric (free or already occupied),
// empty-host redirect, and named addresses with context.Canceled and a nil
// listener, and the serve's shutdown closes the bound listener.

import (
	"context"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestTLSListenerTakesTheServeContext: a dead serve context refuses the TLS
// bind on both a free numeric address (127.0.0.1:0) and an already-occupied
// loopback address (must return context.Canceled, never EADDRINUSE —
// proving bind(2) was never reached even under UID 0); a live serve binds,
// and its shutdown closes the listener.
func TestTLSListenerTakesTheServeContext(t *testing.T) {
	certPath, keyPath := selfSignedCert(t)

	occ, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("open occupied loopback listener: %v", err)
	}
	defer func() { _ = occ.Close() }()

	dead, cancel := context.WithCancel(t.Context())
	cancel()

	for _, tc := range []struct {
		name string
		addr string
	}{
		{"free numeric", "127.0.0.1:0"},
		{"occupied loopback", occ.Addr().String()},
	} {
		ln, lerr := newTLSListener(dead, tc.addr, certPath, keyPath)
		if ln != nil {
			_ = ln.Close()
		}
		if ln != nil || !errors.Is(lerr, context.Canceled) {
			t.Fatalf("M-C6 (%s %s): a cancelled serve must refuse the bind with context.Canceled and nil listener, got listener=%v err=%v",
				tc.name, tc.addr, ln != nil, lerr)
		}
	}

	// A live serve binds; its shutdown closes the listener.
	ln, err := newTLSListener(t.Context(), "127.0.0.1:0", certPath, keyPath)
	if err != nil {
		t.Fatalf("newTLSListener: %v", err)
	}
	addr := ln.Addr().String()
	srv := &http.Server{ReadHeaderTimeout: 5 * time.Second}
	served := make(chan error, 1)
	go func() { served <- srv.Serve(ln) }()
	shutdownCtx, scancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer scancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		t.Fatalf("shutdown: %v", err)
	}
	if err := <-served; !errors.Is(err, http.ErrServerClosed) {
		t.Fatalf("Serve returned %v, want http.ErrServerClosed", err)
	}
	// M-C6: the listener closed with the serve's shutdown.
	if conn, err := net.DialTimeout("tcp", addr, 2*time.Second); err == nil {
		_ = conn.Close()
		t.Fatalf("M-C6: the serve's shutdown must close the listener, %s still accepts", addr)
	}
}

// TestListenTCPTakesTheServeContext pins listenTCP directly for the plain
// HTTP bind (free and already-occupied numeric addresses) and the :80
// redirect bind (httpRedirectAddr) on a cancelled context, plus a live bind.
func TestListenTCPTakesTheServeContext(t *testing.T) {
	occ, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("open occupied loopback listener: %v", err)
	}
	defer func() { _ = occ.Close() }()

	dead, cancel := context.WithCancel(t.Context())
	cancel()

	for _, tc := range []struct {
		name string
		addr string
	}{
		{"free numeric", "127.0.0.1:0"},
		{"occupied loopback", occ.Addr().String()},
		{"redirect addr", httpRedirectAddr},
	} {
		ln, lerr := listenTCP(dead, tc.addr)
		if ln != nil {
			_ = ln.Close()
		}
		if ln != nil || !errors.Is(lerr, context.Canceled) {
			t.Fatalf("listenTCP(%s %s) on cancelled ctx: want listener=false err=context.Canceled, got listener=%v err=%v",
				tc.name, tc.addr, ln != nil, lerr)
		}
	}

	ln, err := listenTCP(t.Context(), "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listenTCP live: %v", err)
	}
	if err := ln.Close(); err != nil {
		t.Fatalf("close live listener: %v", err)
	}
}

// TestServeBindsThroughListenTCP pins structurally on serve.go that:
//
//  1. Every .Listen( call sits inside listenTCP (exact floor = 1);
//  2. Inside listenTCP, a select receiving <-ctx.Done() precedes .Listen(;
//  3. Every call to listenTCP (exact floor = 3: plain Serve, :80 redirect
//     Serve, and newTLSListener) and newTLSListener (exact floor = 1: TLS
//     Serve) passes the bare identifier ctx as its first argument.
func TestServeBindsThroughListenTCP(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "serve.go", nil, 0)
	if err != nil {
		t.Fatalf("parse serve.go: %v", err)
	}

	var listenInside, listenOutside int
	var listenTCPCalls, newTLSListenerCalls int
	var listenTCPGuardPos, listenTCPListenPos token.Pos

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
			case *ast.SelectStmt:
				if fnName != "listenTCP" {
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
				if hasDefault && hasCtxDone && !listenTCPGuardPos.IsValid() {
					listenTCPGuardPos = x.Pos()
				}
			case *ast.CallExpr:
				switch fun := x.Fun.(type) {
				case *ast.SelectorExpr:
					if fun.Sel.Name == "Listen" {
						if fnName == "listenTCP" {
							listenInside++
							if !listenTCPListenPos.IsValid() {
								listenTCPListenPos = x.Pos()
							}
						} else {
							listenOutside++
							t.Errorf("serve.go:%d (%s): direct .Listen( call outside listenTCP",
								fset.Position(x.Pos()).Line, fnName)
						}
					}
				case *ast.Ident:
					switch fun.Name {
					case "listenTCP":
						listenTCPCalls++
						if len(x.Args) < 1 {
							t.Errorf("serve.go:%d (%s): listenTCP missing ctx arg", fset.Position(x.Pos()).Line, fnName)
						} else if id, ok := x.Args[0].(*ast.Ident); !ok || id.Name != "ctx" {
							t.Errorf("serve.go:%d (%s): listenTCP arg 0 must be identifier ctx", fset.Position(x.Pos()).Line, fnName)
						}
					case "newTLSListener":
						newTLSListenerCalls++
						if len(x.Args) < 1 {
							t.Errorf("serve.go:%d (%s): newTLSListener missing ctx arg", fset.Position(x.Pos()).Line, fnName)
						} else if id, ok := x.Args[0].(*ast.Ident); !ok || id.Name != "ctx" {
							t.Errorf("serve.go:%d (%s): newTLSListener arg 0 must be identifier ctx", fset.Position(x.Pos()).Line, fnName)
						}
					}
				}
			}
			return true
		})
	}

	if listenOutside != 0 || listenInside != 1 {
		t.Errorf("serve.go .Listen( calls: inside listenTCP=%d outside=%d, want 1 and 0", listenInside, listenOutside)
	}
	if !listenTCPGuardPos.IsValid() || !listenTCPListenPos.IsValid() || listenTCPGuardPos >= listenTCPListenPos {
		t.Errorf("listenTCP: non-blocking select on <-ctx.Done() (pos=%v) must precede .Listen( (pos=%v)",
			listenTCPGuardPos, listenTCPListenPos)
	}
	if listenTCPCalls != 3 {
		t.Errorf("serve.go listenTCP calls = %d, want exactly 3 (plain Serve, :80 redirect Serve, newTLSListener)", listenTCPCalls)
	}
	if newTLSListenerCalls != 1 {
		t.Errorf("serve.go newTLSListener calls = %d, want exactly 1 (TLS Serve)", newTLSListenerCalls)
	}
}

// TestServeRedirectBindFailureClosesTLSListener pins that when Serve binds
// its TLS listener and the subsequent redirect bind fails (EADDRINUSE or a
// context cancel in the between-window), Serve closes the already-bound TLS
// listener before returning so the TLS address is immediately rebindable
// (fix-test-mechanics-batch-4 code review Defect 1).
func TestServeRedirectBindFailureClosesTLSListener(t *testing.T) {
	certPath, keyPath := selfSignedCert(t)

	// Hold an occupied loopback listener for httpRedirectAddr so the redirect
	// bind fails deterministically with EADDRINUSE even under UID 0.
	occRedir, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("open occupied redirect listener: %v", err)
	}
	defer func() { _ = occRedir.Close() }()
	prevRedirect := httpRedirectAddr
	httpRedirectAddr = occRedir.Addr().String()
	t.Cleanup(func() { httpRedirectAddr = prevRedirect })

	// Reserve a concrete loopback address for the TLS listener so we can
	// verify Serve closes it before returning.
	probe, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("pick tls address: %v", err)
	}
	tlsAddr := probe.Addr().String()
	if err := probe.Close(); err != nil {
		t.Fatalf("release picked tls address: %v", err)
	}

	dir := t.TempDir()
	t.Setenv("TESTORAMA_ADDR", tlsAddr)
	t.Setenv("TESTORAMA_AUTH", "none")
	t.Setenv("TESTORAMA_DB", "sqlite://"+filepath.Join(dir, "db.sqlite"))
	t.Setenv("TESTORAMA_STORAGE", "fs://"+filepath.Join(dir, "store"))
	t.Setenv("TESTORAMA_DISK_CAP", "1")
	t.Setenv("TESTORAMA_RECONCILE_INTERVAL", "0")
	t.Setenv("TESTORAMA_TLS_CERT_FILE", certPath)
	t.Setenv("TESTORAMA_TLS_KEY_FILE", keyPath)
	t.Setenv("TESTORAMA_TLS_REDIRECT_HTTP", "true")

	err = Serve(nil)
	if err == nil || !strings.Contains(err.Error(), "http→https redirect listener") {
		t.Fatalf("Serve with occupied redirect addr: err=%v, want redirect-listener failure", err)
	}

	// The TLS listener must already be closed: rebinding tlsAddr succeeds.
	rebind, rerr := net.Listen("tcp", tlsAddr)
	if rerr != nil {
		t.Fatalf("TLS listener %s leaked after failed redirect bind: rebind failed: %v", tlsAddr, rerr)
	}
	_ = rebind.Close()
}

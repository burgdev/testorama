package full

// serve_context_test.go pins M-C6 of fix-lint-context (design 3.4, R-LC-5),
// fix-test-mechanics-batch-4 Item 1, and fix-guards-complete-legible Item 2
// (server-ops "A cancelled serve refuses every TCP listener bind"): every TCP
// bind in serve.go routes through server.ListenTCP on the serve's ctx (with
// zero direct .Listen( calls in serve.go), and both offline command callers
// (tui_offline.go and report.go) pass their cancellable guard.ctx into
// scratch.Listen.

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

	"github.com/burgdev/testorama/internal/server"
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

// TestListenTCPTakesTheServeContext pins server.ListenTCP directly for the
// plain HTTP bind (free and already-occupied numeric addresses) and the :80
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
		ln, lerr := server.ListenTCP(dead, tc.addr)
		if ln != nil {
			_ = ln.Close()
		}
		if ln != nil || !errors.Is(lerr, context.Canceled) {
			t.Fatalf("server.ListenTCP(%s %s) on cancelled ctx: want listener=false err=context.Canceled, got listener=%v err=%v",
				tc.name, tc.addr, ln != nil, lerr)
		}
	}

	ln, err := server.ListenTCP(t.Context(), "127.0.0.1:0")
	if err != nil {
		t.Fatalf("server.ListenTCP live: %v", err)
	}
	if err := ln.Close(); err != nil {
		t.Fatalf("close live listener: %v", err)
	}
}

// TestServeBindsThroughListenTCP pins structurally on serve.go that:
//
//  1. Zero direct .Listen( calls remain in serve.go (the private listenTCP
//     helper is retired in favour of exported server.ListenTCP);
//  2. Every call to server.ListenTCP (exact floor = 3: plain Serve, :80
//     redirect Serve, and newTLSListener) and newTLSListener (exact floor = 1:
//     TLS Serve) passes the bare identifier ctx as its first argument.
func TestServeBindsThroughListenTCP(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "serve.go", nil, 0)
	if err != nil {
		t.Fatalf("parse serve.go: %v", err)
	}

	var directListenCalls, serverListenTCPCalls, newTLSListenerCalls int

	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		fnName := fn.Name.Name
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			x, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			switch fun := x.Fun.(type) {
			case *ast.SelectorExpr:
				if fun.Sel.Name == "Listen" {
					directListenCalls++
					t.Errorf("serve.go:%d (%s): direct .Listen( call — must route through server.ListenTCP",
						fset.Position(x.Pos()).Line, fnName)
				}
				if id, ok := fun.X.(*ast.Ident); ok && id.Name == "server" && fun.Sel.Name == "ListenTCP" {
					serverListenTCPCalls++
					if len(x.Args) < 1 {
						t.Errorf("serve.go:%d (%s): server.ListenTCP missing ctx arg", fset.Position(x.Pos()).Line, fnName)
					} else if arg, ok := x.Args[0].(*ast.Ident); !ok || arg.Name != "ctx" {
						t.Errorf("serve.go:%d (%s): server.ListenTCP arg 0 must be identifier ctx", fset.Position(x.Pos()).Line, fnName)
					}
				}
			case *ast.Ident:
				if fun.Name == "newTLSListener" {
					newTLSListenerCalls++
					if len(x.Args) < 1 {
						t.Errorf("serve.go:%d (%s): newTLSListener missing ctx arg", fset.Position(x.Pos()).Line, fnName)
					} else if arg, ok := x.Args[0].(*ast.Ident); !ok || arg.Name != "ctx" {
						t.Errorf("serve.go:%d (%s): newTLSListener arg 0 must be identifier ctx", fset.Position(x.Pos()).Line, fnName)
					}
				}
			}
			return true
		})
	}

	if directListenCalls != 0 {
		t.Errorf("serve.go direct .Listen( calls = %d, want 0", directListenCalls)
	}
	if serverListenTCPCalls != 3 {
		t.Errorf("serve.go server.ListenTCP calls = %d, want exactly 3 (plain Serve, :80 redirect Serve, newTLSListener)", serverListenTCPCalls)
	}
	if newTLSListenerCalls != 1 {
		t.Errorf("serve.go newTLSListener calls = %d, want exactly 1 (TLS Serve)", newTLSListenerCalls)
	}
}

// TestOfflineCallersPassGuardContextToScratchListen pins fix-guards-complete-
// legible M2b at the command callers: both tui_offline.go (tuiOffline) and
// report.go (Report) pass guard.ctx as the sole argument to scratch.Listen.
func TestOfflineCallersPassGuardContextToScratchListen(t *testing.T) {
	for _, tc := range []struct {
		file string
		fn   string
	}{
		{"tui_offline.go", "tuiOffline"},
		{"report.go", "Report"},
	} {
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, tc.file, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", tc.file, err)
		}
		var listenCalls int
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil || fn.Name.Name != tc.fn {
				continue
			}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				sel, ok := call.Fun.(*ast.SelectorExpr)
				if !ok || sel.Sel.Name != "Listen" {
					return true
				}
				recv, ok := sel.X.(*ast.Ident)
				if !ok || recv.Name != "scratch" {
					return true
				}
				listenCalls++
				if len(call.Args) != 1 {
					t.Errorf("%s:%d (%s): scratch.Listen takes %d args, want 1 (guard.ctx)",
						tc.file, fset.Position(call.Pos()).Line, tc.fn, len(call.Args))
					return true
				}
				argSel, ok := call.Args[0].(*ast.SelectorExpr)
				if !ok {
					t.Errorf("%s:%d (%s): scratch.Listen arg 0 must be guard.ctx",
						tc.file, fset.Position(call.Pos()).Line, tc.fn)
					return true
				}
				argBase, ok := argSel.X.(*ast.Ident)
				if !ok || argBase.Name != "guard" || argSel.Sel.Name != "ctx" {
					t.Errorf("%s:%d (%s): scratch.Listen arg 0 must be guard.ctx, got %s.%s",
						tc.file, fset.Position(call.Pos()).Line, tc.fn, argBase, argSel.Sel.Name)
				}
				return true
			})
		}
		if listenCalls != 1 {
			t.Errorf("%s (%s): scratch.Listen calls = %d, want exactly 1", tc.file, tc.fn, listenCalls)
		}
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

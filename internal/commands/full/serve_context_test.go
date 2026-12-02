package full

// serve_context_test.go pins M-C6 of fix-lint-context (design 3.4,
// R-LC-5) for the serve's listeners: the bind runs on the serve's context
// (a serve already cancelled refuses the bind, so nothing is left open),
// and the listener's lifetime is the serve's (its shutdown closes it).
// The mutant that binds on a fresh context turns the refusal leg green-for-
// the-wrong-reason and this test red.

import (
	"context"
	"errors"
	"net"
	"net/http"
	"testing"
	"time"
)

// TestTLSListenerTakesTheServeContext: a dead serve context refuses the
// bind; a live one binds, and the serve's shutdown closes the listener.
func TestTLSListenerTakesTheServeContext(t *testing.T) {
	certPath, keyPath := selfSignedCert(t)

	// A serve cancelled before the bind refuses it. The context reaches
	// the bind through the address resolution (the stdlib consults it
	// there and nowhere else: a numeric address binds without it), so
	// the address is a name, as an operator's --addr may be.
	dead, cancel := context.WithCancel(t.Context())
	cancel()
	ln, err := newTLSListener(dead, "localhost:0", certPath, keyPath)
	if ln != nil {
		_ = ln.Close()
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("M-C6: a cancelled serve must refuse the bind, got listener=%v err=%v", ln != nil, err)
	}

	// A live serve binds; its shutdown closes the listener.
	ln, err = newTLSListener(t.Context(), "127.0.0.1:0", certPath, keyPath)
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

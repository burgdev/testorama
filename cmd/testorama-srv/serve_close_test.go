package main

// serve_close_test.go — every production stop path closes its server
// (openspec fix-batch-queued-small-1224, server-ops): the server-only binary
// closes it also when the HTTP Shutdown ends at its budget with a request
// still waiting. Needs Docker (Postgres only flavor); skips without it.

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/server"
)

// TestSrvClosesItsServerAfterALateShutdown: an upload whose body never ends
// holds its handler past the Shutdown budget. serve still closes the server,
// while the database is open (the server's readyz pings it), and reports the
// Shutdown's error. Mutant: a return before the close.
func TestSrvClosesItsServerAfterALateShutdown(t *testing.T) {
	_, dsn := startPG(t)
	addr := fmt.Sprintf("127.0.0.1:%d", freePort(t))
	for key, value := range map[string]string{
		"TESTORAMA_DB": dsn, "TESTORAMA_STORAGE": "fs://" + t.TempDir(), "TESTORAMA_AUTH": "none",
		"TESTORAMA_ROLES": "", "TESTORAMA_ADDR": addr, "PORT": "", "TESTORAMA_ERRORS_DSN": "",
	} {
		t.Setenv(key, value)
	}
	origSignal, origClose, origBudget := srvSignalContext, closeServer, shutdownBudget
	t.Cleanup(func() { srvSignalContext, closeServer, shutdownBudget = origSignal, origClose, origBudget })
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	srvSignalContext = func() (context.Context, context.CancelFunc) { return ctx, stop }
	shutdownBudget = 300 * time.Millisecond
	var closes []int // the server's readyz status after each close
	closeServer = func(s *server.Server) {
		s.Close()
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
		req.Host = addr // the loopback bind refuses a foreign Host
		s.Handler().ServeHTTP(rec, req)
		closes = append(closes, rec.Code)
	}
	served := make(chan error, 1)
	go func() { served <- serve(nil) }()

	deadline := time.Now().Add(30 * time.Second)
	for {
		resp, err := http.Get("http://" + addr + "/readyz")
		if err == nil {
			drainBody(resp)
			if resp.StatusCode == http.StatusOK {
				break
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("the server never became ready: %v", err)
		}
		time.Sleep(10 * time.Millisecond)
	}
	// The request that outlasts the shutdown: its headers, then a body short
	// of its Content-Length.
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err := fmt.Fprintf(conn, "POST /api/v1/projects/proj/uploads HTTP/1.1\r\nHost: %s\r\n"+
		"Content-Type: application/zip\r\nX-Testrun-Ref: ci#late\r\nContent-Length: 1000\r\n\r\nPK", addr); err != nil {
		t.Fatal(err)
	}
	time.Sleep(200 * time.Millisecond) // the handler is reading the body
	stop()

	select {
	case serr := <-served:
		if !errors.Is(serr, context.DeadlineExceeded) {
			t.Errorf("serve answered %v, want the Shutdown's deadline error", serr)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("serve never returned")
	}
	if len(closes) != 1 || closes[0] != http.StatusOK {
		t.Errorf("the server was closed %v (its readyz status at each close), want once with the database open (200)", closes)
	}
}

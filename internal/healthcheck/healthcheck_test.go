package healthcheck

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/commands"
)

// deadAddr returns a loopback address nothing listens on: a listener is
// opened for its port number and closed at once.
func deadAddr(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	addr := ln.Addr().String()
	if err := ln.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	return addr
}

// TestTargetURL pins the address law: a wildcard bind is dialed through
// the loopback of its own family, everything else is kept, and the
// config default (a kernel-picked port) is refused with the knob named.
func TestTargetURL(t *testing.T) {
	cases := []struct {
		name    string
		addr    string
		tls     bool
		want    string
		wantErr string
	}{
		{name: "wildcard v4 dials loopback v4", addr: "0.0.0.0:8080", want: "http://127.0.0.1:8080/healthz"},
		{name: "wildcard v6 dials loopback v6", addr: "[::]:8080", want: "http://[::1]:8080/healthz"},
		{name: "empty host dials loopback v4", addr: ":8080", want: "http://127.0.0.1:8080/healthz"},
		{name: "an explicit loopback is kept", addr: "127.0.0.1:9000", want: "http://127.0.0.1:9000/healthz"},
		{name: "a name is kept", addr: "localhost:8080", want: "http://localhost:8080/healthz"},
		{name: "a TLS listener is dialed over https", addr: "0.0.0.0:8443", tls: true, want: "https://127.0.0.1:8443/healthz"},
		{name: "the config default cannot be probed", addr: "127.0.0.1:0", wantErr: "TESTORAMA_ADDR"},
		{name: "a port without a host is not an address", addr: "8080", wantErr: "invalid listen address"},
		{name: "a port out of range is refused", addr: "0.0.0.0:70000", wantErr: "TESTORAMA_ADDR"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			u, err := Target{Addr: tc.addr, TLS: tc.tls}.URL()
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("URL(%q): err = %v, want one naming %q", tc.addr, err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("URL(%q): %v", tc.addr, err)
			}
			if got := u.String(); got != tc.want {
				t.Fatalf("URL(%q) = %q, want %q", tc.addr, got, tc.want)
			}
		})
	}
}

// TestCheckPassesOnlyOn200: the verdict is 200 and nothing else — a
// 204, a 301 without a Location and a 503 all read as "not healthy" (a
// redirect that CAN be followed is TestCheckFailures/redirect_with_a_Location);
// the one request is a GET to /healthz.
func TestCheckPassesOnlyOn200(t *testing.T) {
	for _, status := range []int{http.StatusOK, http.StatusNoContent, http.StatusMovedPermanently, http.StatusServiceUnavailable} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			var gotMethod, gotPath string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotMethod, gotPath = r.Method, r.URL.Path
				w.WriteHeader(status)
			}))
			defer srv.Close()
			// dialed the way an image dials its own server: the wildcard
			// form of the port the test server bound on loopback
			_, port, err := net.SplitHostPort(srv.Listener.Addr().String())
			if err != nil {
				t.Fatalf("split: %v", err)
			}
			err = Check(context.Background(), Target{Addr: net.JoinHostPort("0.0.0.0", port)}, 2*time.Second)
			if gotMethod != http.MethodGet || gotPath != Path {
				t.Fatalf("the check sent %s %s, want GET %s", gotMethod, gotPath, Path)
			}
			if status == http.StatusOK {
				if err != nil {
					t.Fatalf("Check on 200: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), http.StatusText(status)) {
				t.Fatalf("Check on %d: err = %v, want one naming the status", status, err)
			}
		})
	}
}

// TestCheckFailures: a dead port, an expired budget and a plain-HTTP
// dial of a TLS listener each fail with their cause in the line.
func TestCheckFailures(t *testing.T) {
	t.Run("refused", func(t *testing.T) {
		addr := deadAddr(t)
		err := Check(context.Background(), Target{Addr: addr}, 2*time.Second)
		if err == nil || !strings.Contains(err.Error(), "refused") {
			t.Fatalf("dead port %s: err = %v, want the refusal", addr, err)
		}
	})
	t.Run("budget", func(t *testing.T) {
		release := make(chan struct{})
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			<-release
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()
		defer close(release)
		err := Check(context.Background(), Target{Addr: "0.0.0.0:" + portOf(t, srv)}, 50*time.Millisecond)
		if err == nil || !strings.Contains(err.Error(), "deadline") {
			t.Fatalf("a server past the budget: err = %v, want the deadline", err)
		}
	})
	t.Run("plain dial of a TLS listener", func(t *testing.T) {
		srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()
		err := Check(context.Background(), Target{Addr: "0.0.0.0:" + portOf(t, srv)}, 2*time.Second)
		if err == nil {
			t.Fatal("plain HTTP against a TLS listener passed, want the handshake failure")
		}
	})
	t.Run("redirect with a Location", func(t *testing.T) {
		// The listener's FIRST answer is the verdict: a 302 that points at
		// a healthy path must read as "302", never be chased. The client's
		// default policy would follow it and read 200 after TWO requests.
		var mu sync.Mutex
		var paths []string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mu.Lock()
			paths = append(paths, r.URL.Path)
			mu.Unlock()
			if r.URL.Path == Path {
				http.Redirect(w, r, "/somewhere-else", http.StatusFound)
				return
			}
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()
		err := Check(context.Background(), Target{Addr: "0.0.0.0:" + portOf(t, srv)}, 2*time.Second)
		if err == nil || !strings.Contains(err.Error(), "302") {
			t.Fatalf("a 302 with a Location to a healthy path: err = %v, want the failure naming 302", err)
		}
		mu.Lock()
		defer mu.Unlock()
		if len(paths) != 1 || paths[0] != Path {
			t.Fatalf("the listener saw %d request(s) %v, want exactly one GET to %s", len(paths), paths, Path)
		}
	})
}

// TestCheckTLS: a TLS target is probed over https and its certificate is
// not what is judged — httptest's self-signed pair must pass.
func TestCheckTLS(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != Path {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	if err := Check(context.Background(), Target{Addr: "0.0.0.0:" + portOf(t, srv), TLS: true}, 2*time.Second); err != nil {
		t.Fatalf("Check over TLS: %v", err)
	}
}

func portOf(t *testing.T, srv *httptest.Server) string {
	t.Helper()
	_, port, err := net.SplitHostPort(srv.Listener.Addr().String())
	if err != nil {
		t.Fatalf("split: %v", err)
	}
	return port
}

// TestCommand pins the subcommand's contract as a container runtime
// reads it: nil (exit 0) with one stdout line on a pass, an error (exit
// 1) with nothing on stdout on a failure, a commands.UsageError (exit 2)
// on a flag problem, and help as success.
func TestCommand(t *testing.T) {
	live := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer live.Close()
	listen := "0.0.0.0:" + portOf(t, live)
	ctx := context.Background()

	var out, errOut bytes.Buffer
	if err := Command(ctx, "testorama", nil, Target{Addr: listen}, &out, &errOut); err != nil {
		t.Fatalf("pass: %v", err)
	}
	if n := strings.Count(out.String(), "\n"); n != 1 {
		t.Fatalf("a pass printed %d lines, want exactly one:\n%s", n, out.String())
	}
	for _, want := range []string{"testorama: healthcheck ok", "http://127.0.0.1:" + portOf(t, live) + "/healthz", "200"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("the pass line %q lacks %q", out.String(), want)
		}
	}
	if errOut.Len() != 0 {
		t.Fatalf("a pass wrote to stderr: %q", errOut.String())
	}

	out.Reset()
	err := Command(ctx, "testorama", nil, Target{Addr: deadAddr(t)}, &out, &errOut)
	if err == nil || !strings.Contains(err.Error(), "refused") {
		t.Fatalf("a dead listener: err = %v, want the refusal", err)
	}
	if out.Len() != 0 {
		t.Fatalf("a failure printed to stdout: %q", out.String())
	}

	out.Reset()
	if err := Command(ctx, "testorama", nil, Target{Addr: "127.0.0.1:0"}, &out, &errOut); err == nil || !strings.Contains(err.Error(), ListenEnv) {
		t.Fatalf("the config default: err = %v, want it to name %s", err, ListenEnv)
	}

	out.Reset()
	if err := Command(ctx, "testorama", []string{"--addr", "8080"}, Target{Addr: listen}, &out, &errOut); err == nil || !strings.Contains(err.Error(), "invalid listen address") {
		t.Fatalf("--addr without a host: err = %v, want the invalid-address refusal", err)
	}

	// --addr overrides the target: the healthy server's port, reached
	// through the flag instead of the target.
	out.Reset()
	if err := Command(ctx, "testo-server", []string{"--addr", listen, "--timeout", "2s"}, Target{Addr: deadAddr(t)}, &out, &errOut); err != nil {
		t.Fatalf("--addr override: %v", err)
	}
	if !strings.Contains(out.String(), "testo-server: healthcheck ok") {
		t.Fatalf("the line carries the binary's name: %q", out.String())
	}

	for _, args := range [][]string{{"--bogus"}, {"extra"}, {"--timeout", "0s"}} {
		out.Reset()
		err := Command(ctx, "testorama", args, Target{Addr: listen}, &out, &errOut)
		var ue commands.UsageError
		if !errors.As(err, &ue) {
			t.Fatalf("%v: err = %v, want a commands.UsageError (exit 2)", args, err)
		}
		if out.Len() != 0 {
			t.Fatalf("%v printed to stdout: %q", args, out.String())
		}
	}

	for _, args := range [][]string{{"-h"}, {"--help"}} {
		out.Reset()
		errOut.Reset()
		if err := Command(ctx, "testorama", args, Target{Addr: listen}, &out, &errOut); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		usage, _ := io.ReadAll(&errOut)
		for _, want := range []string{"testorama healthcheck [--addr ADDR] [--timeout DURATION]", "--addr", "--timeout", "TESTORAMA_ADDR"} {
			if !strings.Contains(string(usage), want) {
				t.Fatalf("the help page lacks %q:\n%s", want, usage)
			}
		}
	}
}

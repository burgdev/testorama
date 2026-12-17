package healthcheck

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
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
// the loopback of its own family (the first of its two candidates —
// TestCheckWildcardBindAsksBothLoopbacks pins the second), everything
// else is kept, and an address the check cannot dial is refused before
// any dial naming which of three causes it is (design §5): F1 not a TCP
// host and port (the parser's reason — and a URL's scheme, a unix
// socket path, with it); F2 and F3 a port that is no TCP port number;
// F4 the config default's kernel-picked port. Each refusal names the
// knob and never another cause's words.
func TestTargetURL(t *testing.T) {
	cases := []struct {
		name     string
		addr     string
		certFile string
		want     string   // the URL asked first
		wantErrs []string // the refusal's cause words
		never    []string // another cause's words
	}{
		{name: "wildcard v4 dials loopback v4", addr: "0.0.0.0:8080", want: "http://127.0.0.1:8080/healthz"},
		{name: "wildcard v6 dials loopback v6", addr: "[::]:8080", want: "http://[::1]:8080/healthz"},
		{name: "empty host dials loopback v4", addr: ":8080", want: "http://127.0.0.1:8080/healthz"},
		{name: "an explicit loopback is kept", addr: "127.0.0.1:9000", want: "http://127.0.0.1:9000/healthz"},
		{name: "a name is kept", addr: "localhost:8080", want: "http://localhost:8080/healthz"},
		{name: "a TLS listener is dialed over https", addr: "0.0.0.0:8443", certFile: "/etc/testorama/tls/cert.pem", want: "https://127.0.0.1:8443/healthz"},
		// F1: not a TCP host and port.
		{name: "F1 a port without a host", addr: "8080", wantErrs: []string{"invalid listen address", "not a TCP host and port", "missing port"}, never: []string{"kernel-picked"}},
		{name: "F1 an IPv6 host without a port", addr: "::8080", wantErrs: []string{"invalid listen address", "not a TCP host and port"}, never: []string{"kernel-picked"}},
		{name: "F1 a URL with a scheme", addr: "tcp://0.0.0.0:8080", wantErrs: []string{"invalid listen address", "not a TCP host and port", `scheme "tcp"`}, never: []string{"kernel-picked"}},
		{name: "F1 a unix socket path is no TCP address", addr: "unix:///run/testorama.sock", wantErrs: []string{"invalid listen address", "not a TCP host and port", `scheme "unix"`}, never: []string{"kernel-picked", "is not a TCP port number"}},
		// F2 and F3: a port that is no TCP port number — the port quoted.
		{name: "F2 a service name is no port number", addr: ":http", wantErrs: []string{`the port "http" is not a TCP port number`, "TESTORAMA_ADDR"}, never: []string{"kernel-picked", "invalid listen address"}},
		{name: "F2 a word is no port number", addr: "0.0.0.0:abc", wantErrs: []string{`the port "abc" is not a TCP port number`, "TESTORAMA_ADDR"}, never: []string{"kernel-picked", "invalid listen address"}},
		{name: "F3 a negative port", addr: "0.0.0.0:-1", wantErrs: []string{`the port "-1" is not a TCP port number`}, never: []string{"kernel-picked"}},
		{name: "F3 a port past 65535", addr: "0.0.0.0:65536", wantErrs: []string{`the port "65536" is not a TCP port number`}, never: []string{"kernel-picked"}},
		{name: "F3 a port far out of range", addr: "0.0.0.0:70000", wantErrs: []string{`the port "70000" is not a TCP port number`}, never: []string{"kernel-picked"}},
		// F4: the port 0 — the config default's shape.
		{name: "F4 the config default cannot be probed", addr: "127.0.0.1:0", wantErrs: []string{"a kernel-picked port cannot be probed", "TESTORAMA_ADDR"}, never: []string{"invalid listen address", "not a TCP port number"}},
		{name: "F4 the empty host on the kernel-picked port", addr: ":0", wantErrs: []string{"a kernel-picked port cannot be probed", "TESTORAMA_ADDR"}, never: []string{"not a TCP port number"}},
		{name: "F4 the IPv6 loopback on the kernel-picked port", addr: "[::1]:0", wantErrs: []string{"a kernel-picked port cannot be probed", "TESTORAMA_ADDR"}, never: []string{"not a TCP port number"}},
		{name: "F4 a name on the kernel-picked port", addr: "localhost:0", wantErrs: []string{"a kernel-picked port cannot be probed", "TESTORAMA_ADDR"}, never: []string{"not a TCP port number"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			u, err := Target{Addr: tc.addr, TLSCertFile: tc.certFile}.URL()
			if len(tc.wantErrs) == 0 {
				if err != nil {
					t.Fatalf("URL(%q): %v", tc.addr, err)
				}
				if got := u.String(); got != tc.want {
					t.Fatalf("URL(%q) = %q, want %q", tc.addr, got, tc.want)
				}
				return
			}
			if err == nil {
				t.Fatalf("URL(%q) = %s, want the refusal naming %q", tc.addr, u, tc.wantErrs)
			}
			for _, want := range tc.wantErrs {
				if !strings.Contains(err.Error(), want) {
					t.Fatalf("URL(%q): err = %v, want it to name %q", tc.addr, err, want)
				}
			}
			for _, ban := range tc.never {
				if strings.Contains(err.Error(), ban) {
					t.Fatalf("URL(%q): err = %v, names %q — another cause's words", tc.addr, err, ban)
				}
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
			_, err = Check(context.Background(), Target{Addr: net.JoinHostPort("0.0.0.0", port)}, 2*time.Second)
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
		_, err := Check(context.Background(), Target{Addr: addr}, 2*time.Second)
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
		_, err := Check(context.Background(), Target{Addr: "0.0.0.0:" + portOf(t, srv)}, 50*time.Millisecond)
		if err == nil || !strings.Contains(err.Error(), "deadline") {
			t.Fatalf("a server past the budget: err = %v, want the deadline", err)
		}
	})
	t.Run("plain dial of a TLS listener", func(t *testing.T) {
		srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()
		_, err := Check(context.Background(), Target{Addr: "0.0.0.0:" + portOf(t, srv)}, 2*time.Second)
		if err == nil {
			t.Fatal("plain HTTP against a TLS listener passed, want the handshake failure")
		}
	})
	t.Run("the address is refused before the certificate file is read", func(t *testing.T) {
		// The order of the verdicts (fix-healthcheck-names-and-roles, design
		// §3): the flags, the role, then the address, then the certificate
		// file, then the dial. Both are wrong here — a port without a host
		// AND an absent certificate pair — and the line carries the
		// address's words, never the certificate's. The design stated the
		// order; nothing pinned it (the review's mutant M10, the read moved
		// ahead of the address, survived: fix-test-mechanics-batch-8, item 3).
		_, err := Check(context.Background(), Target{Addr: "8080", TLSCertFile: filepath.Join(t.TempDir(), "absent.pem")}, 2*time.Second)
		if err == nil || !strings.Contains(err.Error(), `invalid listen address "8080"`) {
			t.Fatalf("a port without a host and an absent certificate file: err = %v, want the address's refusal", err)
		}
		if strings.Contains(err.Error(), "read the configured certificate") {
			t.Fatalf("the certificate file is read before the address is refused: %v", err)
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
		_, err := Check(context.Background(), Target{Addr: "0.0.0.0:" + portOf(t, srv)}, 2*time.Second)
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

// familyListener listens on ONE loopback family — tcp4 on 127.0.0.1 or
// tcp6 on [::1] — at the port given ("0": the kernel's pick). A pin
// needing the IPv6 loopback skips, naming the lack, on a host without
// one (dualStackListener skips the same way).
func familyListener(t *testing.T, v6 bool, port string) net.Listener {
	t.Helper()
	network, ip := "tcp4", "127.0.0.1"
	if v6 {
		network, ip = "tcp6", "::1"
	}
	ln, err := net.Listen(network, net.JoinHostPort(ip, port))
	if err != nil {
		if v6 && port == "0" {
			t.Skipf("no IPv6 loopback on this host (%v): the pin needs one", err)
		}
		t.Fatalf("listen on %s %s:%s: %v", network, ip, port, err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	return ln
}

// dualStackListener listens on [::]:0 — one socket bound to the IPv6
// wildcard that accepts both loopbacks (the IPv4-mapped path): the shape
// a wildcard bind has with or without IPv6. It skips, naming the lack,
// on a host without the IPv6 listener.
func dualStackListener(t *testing.T) net.Listener {
	t.Helper()
	ln, err := net.Listen("tcp", "[::]:0")
	if err != nil {
		t.Skipf("no IPv6 listener on this host (%v): the pin needs the IPv6 loopback", err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	return ln
}

// firstConnListener records the remote address of the first connection
// it accepts — before any request is read, so a dial that reaches the
// listener and says nothing counts as asked.
type firstConnListener struct {
	net.Listener
	mu    sync.Mutex
	first string
}

func (l *firstConnListener) Accept() (net.Conn, error) {
	c, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}
	l.mu.Lock()
	if l.first == "" {
		l.first = c.RemoteAddr().String()
	}
	l.mu.Unlock()
	return c, nil
}

func (l *firstConnListener) firstRemote() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.first
}

// oneFamilyStub serves status at /healthz on the listener given and
// records what the check did to it: its requests, and the remote address
// of its first connection (the loopback the check asked first). It is
// closed with the test.
type oneFamilyStub struct {
	port     string
	first    *firstConnListener
	mu       sync.Mutex
	requests int
}

func serveOneFamily(t *testing.T, ln net.Listener, status int) *oneFamilyStub {
	t.Helper()
	first := &firstConnListener{Listener: ln}
	stub := &oneFamilyStub{
		port:  strconv.Itoa(ln.Addr().(*net.TCPAddr).Port),
		first: first,
	}
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		stub.mu.Lock()
		stub.requests++
		stub.mu.Unlock()
		if r.URL.Path != Path {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(status)
	}))
	srv.Listener = first
	srv.Start()
	t.Cleanup(srv.Close)
	return stub
}

func (s *oneFamilyStub) requestCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.requests
}

// samePortOnBothLoopbacks returns two listeners at ONE port number,
// [::1] (the kernel's pick) and 127.0.0.1 — V4's fixture. The port is
// picked again when IPv4 happens to hold it.
func samePortOnBothLoopbacks(t *testing.T) (v6, v4 net.Listener) {
	t.Helper()
	for try := 0; ; try++ {
		v6 = familyListener(t, true, "0") // skips without the IPv6 loopback
		port := strconv.Itoa(v6.Addr().(*net.TCPAddr).Port)
		var err error
		if v4, err = net.Listen("tcp4", net.JoinHostPort("127.0.0.1", port)); err == nil {
			t.Cleanup(func() { _ = v4.Close() })
			return v6, v4
		}
		_ = v6.Close()
		if try >= 4 {
			t.Fatalf("no port number free on both loopbacks: %v", err)
		}
	}
}

// closedOnBothLoopbacks returns a port number nothing listens on, on
// either loopback: a dual-stack wildcard listener is opened for its port
// and closed at once (a plain IPv4 one on a host without IPv6).
func closedOnBothLoopbacks(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "[::]:0")
	if err != nil {
		if ln, err = net.Listen("tcp4", "127.0.0.1:0"); err != nil {
			t.Fatalf("listen: %v", err)
		}
	}
	port := strconv.Itoa(ln.Addr().(*net.TCPAddr).Port)
	if err := ln.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	return port
}

// stallingListener is a listener that accepts every connection and never
// answers — a listener that is up and wedged: a dial that reaches it
// yields no HTTP answer until the client's budget is spent. Its
// connections are counted and held open, never read, never written, until
// the test ends.
type stallingListener struct {
	net.Listener
	mu    sync.Mutex
	conns []net.Conn
}

// serveStalling wraps ln in a stallingListener with its accept loop
// running; the listener and every connection it took are closed with the
// test.
func serveStalling(t *testing.T, ln net.Listener) *stallingListener {
	t.Helper()
	s := &stallingListener{Listener: ln}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			s.mu.Lock()
			s.conns = append(s.conns, c)
			s.mu.Unlock()
		}
	}()
	t.Cleanup(func() {
		_ = ln.Close()
		s.mu.Lock()
		for _, c := range s.conns {
			_ = c.Close()
		}
		s.mu.Unlock()
	})
	return s
}

func (s *stallingListener) connCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.conns)
}

// TestCheckSpentBudgetStopsAtTheFirstLoopback: one timeout covers every
// attempt, and the second candidate of a wildcard bind is asked only while
// budget remains — Check's budget break. The first loopback accepts and
// never answers, so the whole budget is spent awaiting its headers: the
// second is not asked (no connection, no request), the failure names the
// first candidate alone, and Check returns within the budget — it never
// reaches a second dial that, past the break, would carry no client
// timeout at all (an http.Client.Timeout of zero or less is no timeout:
// an image's HEALTHCHECK --timeout would kill the check with a bare
// "unhealthy"). The mutant: the break dropped (`i > 0 && remaining <= 0`
// never taken) — the second loopback answers 200 and Check passes naming
// it.
func TestCheckSpentBudgetStopsAtTheFirstLoopback(t *testing.T) {
	v6, v4 := samePortOnBothLoopbacks(t)           // skips, naming the lack, without the IPv6 loopback
	second := serveOneFamily(t, v6, http.StatusOK) // would answer 200 at once, were it asked
	first := serveStalling(t, v4)
	port := second.port
	const budget = 500 * time.Millisecond
	start := time.Now()
	u, err := Check(context.Background(), Target{Addr: "0.0.0.0:" + port}, budget)
	took := time.Since(start)
	if n := first.connCount(); n == 0 {
		t.Fatalf("the first loopback (127.0.0.1:%s) took no connection: the fixture is wrong and the pin proves nothing", port)
	}
	if n := second.requestCount(); n != 0 || second.first.firstRemote() != "" {
		t.Fatalf("the second loopback ([::1]:%s) was asked after the budget was spent: %d request(s), its first connection from %q — want none", port, n, second.first.firstRemote())
	}
	if err == nil || u != nil {
		t.Fatalf("Check = %v, %v: want the failure naming the first loopback's spent budget (the second was asked and its 200 took the verdict)", u, err)
	}
	for _, want := range []string{"http://127.0.0.1:" + port + "/healthz", "deadline"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("the failure = %v, want it to name %q", err, want)
		}
	}
	if strings.Contains(err.Error(), "[::1]") {
		t.Fatalf("the failure names the second loopback, which was not asked: %v", err)
	}
	if took > 2*budget {
		t.Fatalf("Check returned after %s under a budget of %s: the budget was spent on the first loopback and the second was not asked", took, budget)
	}
	t.Logf("the budget %s spent on http://127.0.0.1:%s/healthz (%d connection(s) held, never answered); [::1]:%s not asked; Check returned after %s", budget, port, first.connCount(), port, took)
}

// passLine runs Command for the target and returns its stdout: a pass
// (nil) with nothing on stderr is the precondition.
func passLine(t *testing.T, target Target) string {
	t.Helper()
	var out, errOut bytes.Buffer
	if err := Command(context.Background(), "testorama", nil, target, &out, &errOut); err != nil {
		t.Fatalf("Command(%s): %v, want the pass", target.Addr, err)
	}
	if errOut.Len() != 0 {
		t.Fatalf("Command(%s) wrote to stderr on a pass: %q", target.Addr, errOut.String())
	}
	return out.String()
}

// TestCheckWildcardBindAsksBothLoopbacks (design §4 and §6.3, V1–V6): a
// wildcard bind is one dual-stack socket, and in a container without
// IPv6 a dial to ::1 cannot be sourced while 127.0.0.1 still answers.
// The check asks the loopback of the bind's own family first and the
// other family's only when that probe yields NO HTTP answer; the first
// HTTP answer, whatever its status, is the verdict; a failure names the
// last candidate actually asked. V7, the arm through the real binary,
// lives in cmd/testorama.
func TestCheckWildcardBindAsksBothLoopbacks(t *testing.T) {
	t.Run("V1 an IPv6 wildcard reached only on IPv4", func(t *testing.T) {
		stub := serveOneFamily(t, familyListener(t, false, "0"), http.StatusOK)
		line := passLine(t, Target{Addr: "[::]:" + stub.port})
		if want := "GET http://127.0.0.1:" + stub.port + "/healthz 200"; !strings.Contains(line, want) {
			t.Fatalf("the pass line = %q, want it to name the loopback that answered: %q", line, want)
		}
	})
	t.Run("V2 an IPv4 wildcard reached only on IPv6", func(t *testing.T) {
		stub := serveOneFamily(t, familyListener(t, true, "0"), http.StatusOK) // skips without the IPv6 loopback
		line := passLine(t, Target{Addr: "0.0.0.0:" + stub.port})
		if want := "GET http://[::1]:" + stub.port + "/healthz 200"; !strings.Contains(line, want) {
			t.Fatalf("the pass line = %q, want it to name the IPv6 loopback that answered: %q", line, want)
		}
	})
	t.Run("V3 the family of the bind is asked first", func(t *testing.T) {
		// A dual-stack stub (one socket, both loopbacks) records the first
		// connection: [::1] for a [::] bind, 127.0.0.1 for 0.0.0.0.
		for _, bind := range []string{"[::]", "0.0.0.0"} {
			t.Run("bind "+bind, func(t *testing.T) {
				stub := serveOneFamily(t, dualStackListener(t), http.StatusOK)
				passLine(t, Target{Addr: bind + ":" + stub.port})
				want := "127.0.0.1:"
				if bind == "[::]" {
					want = "[::1]:"
				}
				if got := stub.first.firstRemote(); !strings.HasPrefix(got, want) {
					t.Fatalf("a %s bind: the first connection came from %q, want the bind's own loopback %q", bind, got, want)
				}
			})
		}
	})
	t.Run("V4 the first answer is the verdict", func(t *testing.T) {
		// One port number, two loopbacks: [::1] says 503, 127.0.0.1 says 200.
		v6, v4 := samePortOnBothLoopbacks(t)
		serveOneFamily(t, v6, http.StatusServiceUnavailable)
		well := serveOneFamily(t, v4, http.StatusOK)
		_, err := Check(context.Background(), Target{Addr: "[::]:" + well.port}, 2*time.Second)
		if err == nil || !strings.Contains(err.Error(), "503") || !strings.Contains(err.Error(), "[::1]:") {
			t.Fatalf("a 503 on the bind's own loopback: err = %v, want the 503 naming the [::1] dial — not bypassed by the 200 on the other family", err)
		}
		if n := well.requestCount(); n != 0 {
			t.Fatalf("the IPv4 stub saw %d request(s), want none: the first answer was the verdict", n)
		}
	})
	t.Run("V5 no loopback answers: the line names the last one asked", func(t *testing.T) {
		port := closedOnBothLoopbacks(t)
		_, err := Check(context.Background(), Target{Addr: "[::]:" + port}, 2*time.Second)
		if err == nil || !strings.Contains(err.Error(), "http://127.0.0.1:"+port+"/healthz") || !strings.Contains(err.Error(), "refused") {
			t.Fatalf("a [::] bind closed on both families: err = %v, want the LAST candidate asked in the line (http://127.0.0.1:%s/healthz: connection refused)", err, port)
		}
		// Each candidate asked is named, the last asked last: the bind's own
		// loopback first, the other family's after it.
		own, other := strings.Index(err.Error(), "[::1]:"+port), strings.Index(err.Error(), "127.0.0.1:"+port)
		if own < 0 || other < 0 || own > other {
			t.Fatalf("a [::] bind closed on both families: err = %v, want both loopbacks named, [::1]:%s before 127.0.0.1:%s", err, port, port)
		}
	})
	t.Run("V6 an explicit address is asked once", func(t *testing.T) {
		addr := deadAddr(t) // 127.0.0.1:<a closed port>
		_, err := Check(context.Background(), Target{Addr: addr}, 2*time.Second)
		if err == nil || !strings.Contains(err.Error(), "http://"+addr+"/healthz") || !strings.Contains(err.Error(), "refused") {
			t.Fatalf("an explicit address, closed: err = %v, want its refusal naming http://%s/healthz", err, addr)
		}
		if strings.Contains(err.Error(), "[::1]") {
			t.Fatalf("an explicit address was asked twice: %v (it has one candidate, no [::1])", err)
		}
	})
}

// selfSigned makes a self-signed server certificate for the names given
// (the common name, the DNS SANs, the IP SANs) and returns it as a
// tls.Certificate with its PEM bytes — the shape server.tls ships.
func selfSigned(t *testing.T, cn string, dns []string, ips []net.IP) (tls.Certificate, []byte) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: cn},
		DNSNames:     dns,
		IPAddresses:  ips,
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("create certificate: %v", err)
	}
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		t.Fatalf("marshal key: %v", err)
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	pair, err := tls.X509KeyPair(certPEM, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER}))
	if err != nil {
		t.Fatalf("key pair: %v", err)
	}
	return pair, certPEM
}

// tlsStub starts an httptest server that presents the given certificate
// and answers 200 at /healthz; it is closed with the test.
func tlsStub(t *testing.T, cert tls.Certificate) *httptest.Server {
	t.Helper()
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != Path {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	srv.TLS = &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12}
	srv.StartTLS()
	t.Cleanup(srv.Close)
	return srv
}

// TestCheckTLSVerifiesTheConfiguredCertificate: over TLS the probe
// verifies the listener against the server's OWN configured certificate —
// the leaf as its own root, the name taken from the certificate. Two
// stubs: the one presenting the configured certificate passes; the one
// presenting another certificate fails naming the verification error.
// Nothing is skipped (semgrep go-insecure-skip-verify: never in
// production code), and a certificate file that cannot be trusted for
// the dial fails BEFORE it, with the cause named.
func TestCheckTLSVerifiesTheConfiguredCertificate(t *testing.T) {
	// No loopback IP SAN: only the name the certificate carries
	// (certificateName → ServerName) can verify the loopback dial.
	configured, configuredPEM := selfSigned(t, "testorama", []string{"testorama.internal", "localhost"}, nil)
	other, _ := selfSigned(t, "someone-else", []string{"elsewhere.example"}, nil)
	certFile := filepath.Join(t.TempDir(), "cert.pem")
	if err := os.WriteFile(certFile, configuredPEM, 0o600); err != nil {
		t.Fatal(err)
	}
	target := func(srv *httptest.Server) Target {
		return Target{Addr: "0.0.0.0:" + portOf(t, srv), TLSCertFile: certFile}
	}

	t.Run("the configured certificate passes", func(t *testing.T) {
		if _, err := Check(context.Background(), target(tlsStub(t, configured)), 2*time.Second); err != nil {
			t.Fatalf("a listener presenting the configured certificate: %v", err)
		}
	})
	t.Run("another certificate fails naming the verification error", func(t *testing.T) {
		_, err := Check(context.Background(), target(tlsStub(t, other)), 2*time.Second)
		if err == nil || !strings.Contains(err.Error(), "x509:") {
			t.Fatalf("a listener presenting another certificate: err = %v, want the x509 verification failure (the name check: certificate is valid for elsewhere.example, not testorama.internal)", err)
		}
		if !strings.Contains(err.Error(), "https://") {
			t.Fatalf("the failure does not name the TLS dial: %v", err)
		}
		// The listener was REACHED on the first loopback and refused the
		// handshake: that line survives the other family's turn (the stub is
		// IPv4-only, so [::1] is asked next and refused) — a line naming the
		// refusal alone would send the operator to the listener, not the
		// certificate.
		if !strings.Contains(err.Error(), "https://127.0.0.1:") || !strings.Contains(err.Error(), "x509:") {
			t.Fatalf("the reached listener's own failure is not in the line: %v", err)
		}
	})
	t.Run("an unreadable certificate file fails naming the file", func(t *testing.T) {
		_, err := Check(context.Background(), Target{Addr: "0.0.0.0:9", TLSCertFile: filepath.Join(t.TempDir(), "absent.pem")}, 2*time.Second)
		if err == nil || !strings.Contains(err.Error(), "absent.pem") || !strings.Contains(err.Error(), "read the configured certificate") {
			t.Fatalf("an unreadable certificate file: err = %v, want the read failure naming the file", err)
		}
	})
	t.Run("a file without a certificate fails", func(t *testing.T) {
		notes := filepath.Join(t.TempDir(), "notes.pem")
		if err := os.WriteFile(notes, []byte("not a certificate\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		_, err := Check(context.Background(), Target{Addr: "0.0.0.0:9", TLSCertFile: notes}, 2*time.Second)
		if err == nil || !strings.Contains(err.Error(), "carries no PEM certificate") {
			t.Fatalf("a file without a certificate: err = %v, want the no-certificate refusal", err)
		}
	})
	t.Run("a certificate naming nothing fails naming the lack and the remedy", func(t *testing.T) {
		_, namelessPEM := selfSigned(t, "", nil, nil)
		file := filepath.Join(t.TempDir(), "nameless.pem")
		if err := os.WriteFile(file, namelessPEM, 0o600); err != nil {
			t.Fatal(err)
		}
		_, err := Check(context.Background(), Target{Addr: "0.0.0.0:9", TLSCertFile: file}, 2*time.Second)
		if err == nil {
			t.Fatal("a certificate naming nothing: Check passed, want the refusal naming the lack")
		}
		for _, want := range []string{"names nothing to verify the listener under", "no DNS name", "no IP address", "subjectAltName"} {
			if !strings.Contains(err.Error(), want) {
				t.Fatalf("a certificate naming nothing: err = %v, want the refusal naming %q", err, want)
			}
		}
		if strings.Contains(err.Error(), "common name") {
			t.Fatalf("a certificate without a common name: err = %v, speaks of a common name it does not carry", err)
		}
	})
}

// publicShapeChain builds the shape a public certificate has — a leaf
// under an intermediate under a root — naming ONLY host (a DNS SAN, no
// IP SAN), and returns the leaf as a tls.Certificate carrying its
// intermediate, plus the PEM file a server.tls operator holds: the leaf
// first, then the intermediate, then the root. Three certificates, made
// here; no network, no fixture on disk.
func publicShapeChain(t *testing.T, host string) (tls.Certificate, []byte) {
	t.Helper()
	newKey := func() *ecdsa.PrivateKey {
		key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			t.Fatalf("generate key: %v", err)
		}
		return key
	}
	now := time.Now()
	ca := func(cn string, serial int64) *x509.Certificate {
		return &x509.Certificate{
			SerialNumber:          big.NewInt(serial),
			Subject:               pkix.Name{CommonName: cn},
			NotBefore:             now.Add(-time.Hour),
			NotAfter:              now.Add(time.Hour),
			IsCA:                  true,
			BasicConstraintsValid: true,
			KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		}
	}
	create := func(tmpl, parent *x509.Certificate, pub any, parentKey *ecdsa.PrivateKey) (*x509.Certificate, []byte) {
		der, err := x509.CreateCertificate(rand.Reader, tmpl, parent, pub, parentKey)
		if err != nil {
			t.Fatalf("create %s: %v", tmpl.Subject.CommonName, err)
		}
		cert, err := x509.ParseCertificate(der)
		if err != nil {
			t.Fatalf("parse %s: %v", tmpl.Subject.CommonName, err)
		}
		return cert, der
	}
	rootKey := newKey()
	rootTmpl := ca("Testorama Proof Root", 1)
	root, rootDER := create(rootTmpl, rootTmpl, &rootKey.PublicKey, rootKey) // the root signs itself
	interKey := newKey()
	inter, interDER := create(ca("Testorama Proof Intermediate", 2), root, &interKey.PublicKey, rootKey)
	leafKey := newKey()
	leafTmpl := &x509.Certificate{
		SerialNumber: big.NewInt(3),
		Subject:      pkix.Name{CommonName: host},
		DNSNames:     []string{host},
		NotBefore:    now.Add(-time.Hour),
		NotAfter:     now.Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	_, leafDER := create(leafTmpl, inter, &leafKey.PublicKey, interKey)
	block := func(der []byte) []byte { return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}) }
	file := append(append(block(leafDER), block(interDER)...), block(rootDER)...)
	return tls.Certificate{Certificate: [][]byte{leafDER, interDER}, PrivateKey: leafKey}, file
}

// TestCheckTLSChainNamingOnlyTheHost: the shape a public certificate has
// — a leaf under an intermediate under a root, the file listing all three
// with the leaf first — whose SANs name ONLY the public host. The probe
// dials the loopback; only the name taken from the certificate
// (certificateName → ServerName) can verify that dial. A ServerName
// dropped lets the transport fill in the dialled 127.0.0.1 and fails
// naming the missing IP SANs (x509: cannot validate certificate for
// 127.0.0.1 because it doesn't contain any IP SANs) — the mutant this
// case exists to kill.
func TestCheckTLSChainNamingOnlyTheHost(t *testing.T) {
	leaf, chainPEM := publicShapeChain(t, "testorama.example.com")
	certFile := filepath.Join(t.TempDir(), "cert-chain.pem")
	if err := os.WriteFile(certFile, chainPEM, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Check(context.Background(), Target{Addr: "0.0.0.0:" + portOf(t, tlsStub(t, leaf)), TLSCertFile: certFile}, 2*time.Second); err != nil {
		t.Fatalf("a public-shape chain naming only the host, on the loopback dial: %v", err)
	}
}

// wildcardOnlyPair writes the configured file of the wildcard pins: a
// certificate whose one DNS name is the wildcard and whose common name
// is NOT it ("wild-only"). The difference is the pin's teeth: a pair
// whose common name equals its wildcard passes a verifier that skips
// the wildcard and falls to the common name, and would pin nothing.
func wildcardOnlyPair(t *testing.T) (wildcard tls.Certificate, certFile string) {
	t.Helper()
	wildcard, pemBytes := selfSigned(t, "wild-only", []string{"*.internal"}, nil)
	certFile = filepath.Join(t.TempDir(), "wildcard-only.pem")
	if err := os.WriteFile(certFile, pemBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	return wildcard, certFile
}

// TestCheckTLSWildcardOnlyCertificate (design §6.1, P1 and P2): the
// common shape from an internal CA — a certificate whose only DNS name
// is a wildcard. P1: the listener is verified under the wildcard itself
// and passes (a verifier that skips the wildcard and asks for the
// common name reads "certificate is valid for *.internal, not
// wild-only"). P2, the control: the wildcard still binds the handshake
// to the configured certificate — a listener under a name the wildcard
// COVERS is refused (Go's verifier grants a DNS name an exact match
// when the name asked for is not a valid hostname input, and a `*`
// makes it one; host.internal is not *.internal).
func TestCheckTLSWildcardOnlyCertificate(t *testing.T) {
	wildcard, certFile := wildcardOnlyPair(t)
	target := func(srv *httptest.Server) Target {
		return Target{Addr: "0.0.0.0:" + portOf(t, srv), TLSCertFile: certFile}
	}

	t.Run("P1 a wildcard-only certificate verifies", func(t *testing.T) {
		u, err := Check(context.Background(), target(tlsStub(t, wildcard)), 2*time.Second)
		if err != nil {
			t.Fatalf("a listener presenting the configured wildcard-only certificate: %v (a verifier asking for the common name reads: certificate is valid for *.internal, not wild-only)", err)
		}
		if u == nil || u.Scheme != "https" {
			t.Fatalf("the answering URL = %v, want the https dial the check made", u)
		}
	})
	t.Run("P2 a name the wildcard covers is still refused", func(t *testing.T) {
		covered, _ := selfSigned(t, "a-cn", []string{"host.internal"}, nil)
		_, err := Check(context.Background(), target(tlsStub(t, covered)), 2*time.Second)
		if err == nil || !strings.Contains(err.Error(), "x509:") {
			t.Fatalf("a listener under a name the wildcard covers: err = %v, want the x509 refusal (certificate is valid for host.internal, not *.internal)", err)
		}
	})
}

// TestCheckTLSCommonNameOnlyCertificateIsRefusedBeforeTheDial (design
// §6.1, P4): a certificate naming only its common name — the shape
// `openssl req -subj /CN=...` makes without -addext — is refused BEFORE
// the dial, the line naming the file, the lack, the common-name rule
// and the remedy. The address is a dead one: a dial would read
// "connection refused" here, and "legacy Common Name field" before a
// live listener — neither naming the file nor the lack.
func TestCheckTLSCommonNameOnlyCertificateIsRefusedBeforeTheDial(t *testing.T) {
	_, cnOnlyPEM := selfSigned(t, "testorama.local", nil, nil)
	file := filepath.Join(t.TempDir(), "cn-only.pem")
	if err := os.WriteFile(file, cnOnlyPEM, 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := Check(context.Background(), Target{Addr: "0.0.0.0:9", TLSCertFile: file}, 2*time.Second)
	if err == nil {
		t.Fatal("a certificate naming only its common name: Check passed, want the refusal before the dial")
	}
	for _, want := range []string{file, "names nothing to verify the listener under", "no DNS name", "no IP address", `common name "testorama.local"`, "subjectAltName"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("a certificate naming only its common name: err = %v, want the refusal naming %q", err, want)
		}
	}
	if strings.Contains(err.Error(), "refused") || strings.Contains(err.Error(), "legacy Common Name") {
		t.Fatalf("the dial happened: %v (want the refusal before it)", err)
	}
}

// TestCertificateName pins the name law (design §2 and §6.1, N1–N8):
// the name is taken from the certificate's DNS names and IP addresses
// alone — its first DNS name that is not a wildcard, else its first IP
// address, else its first wildcard DNS name (a DNS name containing
// `*`); never the common name. A certificate naming none of the three
// is refused: Go's verifier reads the DNS names and the IP addresses
// alone (Go 1.15 stopped falling back to the common name, 1.17 removed
// the switch), so a common name would be a name that never verifies.
func TestCertificateName(t *testing.T) {
	parse := func(pemBytes []byte) *x509.Certificate {
		t.Helper()
		block, _ := pem.Decode(pemBytes)
		cert, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			t.Fatalf("parse: %v", err)
		}
		return cert
	}
	cases := []struct {
		name    string
		cn      string
		dns     []string
		ips     []net.IP
		want    string
		wantErr string
	}{
		{name: "N1 the first DNS name", cn: "a-cn", dns: []string{"first.internal", "second.internal"}, want: "first.internal"},
		{name: "N2 a wildcard never outranks a DNS name", cn: "a-cn", dns: []string{"*.internal", "host.internal"}, want: "host.internal"},
		{name: "N3 an IP address outranks the wildcard and the common name", cn: "a-cn", dns: []string{"*.internal"}, ips: []net.IP{net.ParseIP("127.0.0.1")}, want: "127.0.0.1"},
		{name: "N4 only IP addresses: the first IP, never the common name", cn: "a-cn", ips: []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")}, want: "127.0.0.1"},
		{name: "N5 a wildcard-only certificate verifies under its wildcard", cn: "wild-only", dns: []string{"*.internal"}, want: "*.internal"},
		{name: "N6 two wildcards: the first", cn: "a-cn", dns: []string{"*.corp", "*.internal"}, want: "*.corp"},
		{name: "N7 a common name alone is refused", cn: "testorama.local", wantErr: "no DNS name"},
		{name: "N8 nothing at all is refused", wantErr: "no DNS name"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, pemBytes := selfSigned(t, tc.cn, tc.dns, tc.ips)
			got, err := certificateName(parse(pemBytes))
			if tc.wantErr != "" {
				if err == nil {
					t.Fatalf("certificateName = %q, want the refusal: a common name is no verification name in this Go", got)
				}
				if !strings.Contains(err.Error(), tc.wantErr) || strings.Contains(err.Error(), "common name") {
					t.Fatalf("certificateName's refusal = %v, want it to name %q and no common name", err, tc.wantErr)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Fatalf("certificateName = %q, %v; want %q", got, err, tc.want)
			}
		})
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

	// A role that binds no HTTP listener (the fat binary's worker-only
	// role): the role's line, nil (exit 0), no dial. The address here is
	// dead and the certificate file absent, and neither is consulted —
	// the verdict follows the flags and precedes the address, the
	// certificate and the dial.
	role := Target{Addr: deadAddr(t), TLSCertFile: filepath.Join(t.TempDir(), "absent.pem"), NoListenerRole: "worker"}
	out.Reset()
	errOut.Reset()
	if err := Command(ctx, "testorama", nil, role, &out, &errOut); err != nil {
		t.Fatalf("the role with no listener: %v", err)
	}
	if got, want := out.String(), "testorama: healthcheck ok — no listener to probe in this role (TESTORAMA_ROLES=worker)\n"; got != want {
		t.Fatalf("the role's line = %q, want exactly %q", got, want)
	}
	if errOut.Len() != 0 {
		t.Fatalf("the role's verdict wrote to stderr: %q", errOut.String())
	}
	// The flags still come first in that role: a usage error is 2, and
	// nothing of the role's line reaches stdout.
	for _, args := range [][]string{{"--bogus"}, {"extra"}} {
		out.Reset()
		err := Command(ctx, "testorama", args, role, &out, &errOut)
		var ue commands.UsageError
		if !errors.As(err, &ue) || out.Len() != 0 {
			t.Fatalf("%v in the role: err = %v, stdout %q (want a commands.UsageError, exit 2, nothing on stdout)", args, err, out.String())
		}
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

package main

// healthcheck_role_e2e_test.go: the fat binary's healthcheck arm in the
// role that binds no HTTP listener, and a wildcard bind answered by the
// other family's loopback, through main()'s own exit paths (openspec
// fix-healthcheck-names-and-roles, design §6.2 P5–P9 and §6.3 V7).
//
// The arm reads the role through the layers serve reads — the discovered
// testorama.toml, then TESTORAMA_ROLES (config.FromEnv) — and when the
// role binds no listener (config.ServesHTTP false) it dials nothing,
// prints the role's line and exits 0: after the flags, before the
// address, the certificate and the dial. The one spelling invisible to
// it is a file pinned by --config, which the arm reads only when it
// repeats the flag (P9) — the image's HEALTHCHECK cannot, and the docs
// say so.
//
// A live stub counts its requests: "the arm dialed it, or did not" is
// read from the listener, never from the line alone. Ports: a live stub
// binds 127.0.0.1:0 itself and the test reads the bound address; a dead
// port is the package's shared deadPort (e2e_test.go) — the port law
// (TestE2ENoFreePortServerBoot) forbids an inline twin. Every run sets
// XDG_CONFIG_HOME to an empty directory of its own: discovery's XDG
// layer is then the test's, never the developer's.

import (
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// roleLine is the arm's whole output in the worker-only role: the pass
// line's prefix, the words "no listener to probe in this role", and the
// role's knob and value as serve's own log line names it.
const roleLine = "testorama: healthcheck ok — no listener to probe in this role (TESTORAMA_ROLES=worker)\n"

// workerOnlyToml is the discovered file spelling of the worker-only role.
const workerOnlyToml = "[server]\nroles = \"worker\"\n"

// isolatedEnv is the arm's environment: the entries given, plus an empty
// XDG_CONFIG_HOME so the XDG layer of discovery finds nothing.
func isolatedEnv(t *testing.T, extra ...string) []string {
	t.Helper()
	return append(append([]string{}, extra...), "XDG_CONFIG_HOME="+t.TempDir())
}

// countingStub is a live /healthz listener on 127.0.0.1 — IPv4 only — that
// counts the requests it saw; closed with the test.
type countingStub struct {
	*httptest.Server
	mu   sync.Mutex
	hits int
}

func startCountingStub(t *testing.T) *countingStub {
	t.Helper()
	s := &countingStub{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		s.hits++
		s.mu.Unlock()
		if r.URL.Path != "/healthz" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(s.Close)
	return s
}

func (s *countingStub) port(t *testing.T) string {
	t.Helper()
	_, port, err := net.SplitHostPort(s.Listener.Addr().String())
	if err != nil {
		t.Fatalf("split the stub's address: %v", err)
	}
	return port
}

// wildcardAddr is the image's spelling of the stub's port: the IPv4
// wildcard bind, dialed through the loopback.
func (s *countingStub) wildcardAddr(t *testing.T) string {
	t.Helper()
	return "0.0.0.0:" + s.port(t)
}

func (s *countingStub) requestCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.hits
}

// wantRoleLine asserts the arm's verdict for a role that binds no
// listener: exit 0, the role's line as the whole of stdout (no dial in
// it), nothing on stderr — and that the live stub saw no request.
func wantRoleLine(t *testing.T, label string, out, errb string, code int, stub *countingStub) {
	t.Helper()
	if code != 0 || out != roleLine || errb != "" {
		t.Fatalf("%s: exit %d, stdout %q, stderr %q (want exit 0, the role's line alone on stdout, nothing on stderr)", label, code, out, errb)
	}
	if strings.Contains(out, "GET ") {
		t.Fatalf("%s: the role's line carries a dial: %q", label, out)
	}
	if n := stub.requestCount(); n != 0 {
		t.Fatalf("%s: the live stub saw %d request(s), want none — the role dials nothing", label, n)
	}
}

// wantDialed asserts the arm dialed the live stub exactly want times:
// exit 0, the GET line naming the loopback it reached, nothing on stderr.
func wantDialed(t *testing.T, label string, out, errb string, code int, stub *countingStub, want int) {
	t.Helper()
	if code != 0 || !strings.Contains(out, "testorama: healthcheck ok — GET http://127.0.0.1:"+stub.port(t)+"/healthz 200") || strings.Contains(out, "no listener to probe") || errb != "" {
		t.Fatalf("%s: exit %d, stdout %q, stderr %q (want exit 0, the GET line on stdout, nothing on stderr)", label, code, out, errb)
	}
	if n := stub.requestCount(); n != want {
		t.Fatalf("%s: the live stub saw %d request(s), want exactly %d", label, n, want)
	}
}

func writeWorkerToml(t *testing.T, file string) {
	t.Helper()
	if err := os.WriteFile(file, []byte(workerOnlyToml), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestE2EHealthcheckRoleWithoutListener(t *testing.T) {
	bin := testoramaBin(t)
	dir := t.TempDir() // the arm's working directory: no testorama.toml above it

	// On main the arm dialed regardless of the role: a live listener read
	// the GET line, a dead port `connection refused`, an unset address the
	// kernel-picked refusal, an unreadable pair the file named — exit 1
	// each, (unhealthy) for ever.
	t.Run("P5 the role reads healthy without a dial", func(t *testing.T) {
		stub := startCountingStub(t)
		out, errb, code := runHealth(t, bin, dir, isolatedEnv(t, "TESTORAMA_ROLES=worker", "TESTORAMA_ADDR="+stub.wildcardAddr(t)), "healthcheck")
		wantRoleLine(t, "the role, a LIVE listener at the wildcard address", out, errb, code, stub)
	})

	t.Run("P6 the same verdict for every address and certificate", func(t *testing.T) {
		stub := startCountingStub(t)
		absent := filepath.Join(t.TempDir(), "absent.pem")
		cases := []struct {
			name string
			env  []string
		}{
			{"a dead port", []string{"TESTORAMA_ROLES=worker", "TESTORAMA_ADDR=0.0.0.0:" + deadPort(t)}},
			{"the address unset", []string{"TESTORAMA_ROLES=worker"}},
			{"an unreadable TLS pair", []string{"TESTORAMA_ROLES=worker", "TESTORAMA_ADDR=" + stub.wildcardAddr(t), "TESTORAMA_TLS_CERT_FILE=" + absent, "TESTORAMA_TLS_KEY_FILE=" + absent + ".key"}},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				out, errb, code := runHealth(t, bin, dir, isolatedEnv(t, tc.env...), "healthcheck")
				wantRoleLine(t, "the role, "+tc.name, out, errb, code, stub)
			})
		}
	})

	t.Run("P7 the flags still come first", func(t *testing.T) {
		role := isolatedEnv(t, "TESTORAMA_ROLES=worker")
		out, errb, code := runHealth(t, bin, dir, role, "healthcheck", "--bogus")
		if code != 2 || !strings.Contains(errb, "unknown flag") || out != "" {
			t.Fatalf("--bogus in the role: exit %d, stdout %q, stderr %q (want exit 2, the flag error on stderr, nothing on stdout)", code, out, errb)
		}
		out, errb, code = runHealth(t, bin, dir, role, "healthcheck", "--help")
		if code != 0 || !strings.Contains(errb, "usage: testorama healthcheck") || out != "" {
			t.Fatalf("--help in the role: exit %d, stdout %q, stderr %q (want exit 0, the page on stderr, nothing on stdout)", code, out, errb)
		}
	})

	t.Run("P8 the role read through the layers serve reads", func(t *testing.T) {
		// server.roles in a testorama.toml in the arm's working directory:
		// the discovered file.
		fdir := t.TempDir()
		writeWorkerToml(t, filepath.Join(fdir, "testorama.toml"))
		stub := startCountingStub(t)
		out, errb, code := runHealth(t, bin, fdir, isolatedEnv(t, "TESTORAMA_ADDR="+stub.wildcardAddr(t)), "healthcheck")
		wantRoleLine(t, "the file's role, the env's address", out, errb, code, stub)
		// The env wins over the file, as it does for serve.
		out, errb, code = runHealth(t, bin, fdir, isolatedEnv(t, "TESTORAMA_ROLES=api", "TESTORAMA_ADDR="+stub.wildcardAddr(t)), "healthcheck")
		wantDialed(t, "the file's worker, TESTORAMA_ROLES=api over it", out, errb, code, stub, 1)
	})

	t.Run("P9 a file pinned by --config is the arm's when the arm repeats the flag", func(t *testing.T) {
		// The toml lives OUTSIDE discovery: not the cwd (dir), not the XDG
		// dir (isolatedEnv's empty one), not /etc.
		pinned := filepath.Join(t.TempDir(), "pinned.toml")
		writeWorkerToml(t, pinned)
		stub := startCountingStub(t)
		env := isolatedEnv(t, "TESTORAMA_ADDR="+stub.wildcardAddr(t))

		// (1) The arm as the image runs it — no flag: the pinned file is the
		// server's alone, the role is `all` to the arm, and it dials.
		out, errb, code := runHealth(t, bin, dir, env, "healthcheck")
		wantDialed(t, "the pinned file, the bare arm", out, errb, code, stub, 1)

		// (2) The same toml through --config on the arm: the role's line,
		// and no second request.
		out, errb, code = runHealth(t, bin, dir, env, "--config", pinned, "healthcheck")
		if code != 0 || out != roleLine || errb != "" {
			t.Fatalf("the pinned file, the flagged arm: exit %d, stdout %q, stderr %q (want exit 0, the role's line alone on stdout)", code, out, errb)
		}
		if n := stub.requestCount(); n != 1 {
			t.Fatalf("the pinned file, the flagged arm: the live stub saw %d request(s) in all, want the bare arm's one — the flagged arm did not dial", n)
		}
	})

	t.Run("the api role dials", func(t *testing.T) {
		// The control: a role that binds the listener dials it.
		stub := startCountingStub(t)
		out, errb, code := runHealth(t, bin, dir, isolatedEnv(t, "TESTORAMA_ROLES=api", "TESTORAMA_ADDR="+stub.wildcardAddr(t)), "healthcheck")
		wantDialed(t, "the api role", out, errb, code, stub, 1)
	})
}

// TestE2EHealthcheckWildcardBindV6AddressOnIPv4 (design §6.3, V7): the
// image's own spelling of an IPv6 wildcard bind, TESTORAMA_ADDR=[::]:<port>,
// over a listener reached on 127.0.0.1 alone — the container without
// IPv6, where a dial to ::1 cannot be sourced. The arm passes, and its
// line names the loopback that answered.
func TestE2EHealthcheckWildcardBindV6AddressOnIPv4(t *testing.T) {
	bin := testoramaBin(t)
	stub := startCountingStub(t) // 127.0.0.1 only
	out, errb, code := runHealth(t, bin, t.TempDir(), isolatedEnv(t, "TESTORAMA_ADDR=[::]:"+stub.port(t)), "healthcheck")
	if code != 0 || !strings.Contains(out, "testorama: healthcheck ok — GET http://127.0.0.1:"+stub.port(t)+"/healthz 200") || errb != "" {
		t.Fatalf("a [::] address over an IPv4-only listener: exit %d, stdout %q, stderr %q (want exit 0, the line naming the IPv4 loopback that answered)", code, out, errb)
	}
	if n := stub.requestCount(); n != 1 {
		t.Fatalf("the IPv4-only stub saw %d request(s), want exactly one", n)
	}
}

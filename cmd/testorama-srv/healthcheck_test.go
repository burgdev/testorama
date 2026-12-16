package main

// healthcheck_test.go: the container HEALTHCHECK's client arm through
// main()'s own exit paths (openspec fix-image-hardening-2026-12-16). The
// shared helper's unit tests pin the dial itself (internal/healthcheck);
// this pins the flavor's WIRING: the address law of serve (TESTORAMA_ADDR,
// else the platform's PORT, else the config default) is the one the check
// dials, and the exit codes are 0 / 1 / 2 as a container runtime reads
// them.
import (
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSrvHealthcheckArm(t *testing.T) {
	live := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer live.Close()
	_, port, err := net.SplitHostPort(live.Listener.Addr().String())
	if err != nil {
		t.Fatalf("split: %v", err)
	}

	// The platform's spelling: PORT alone — serve binds 0.0.0.0:$PORT,
	// the check dials it through loopback.
	out, errb, code := runSrv(t, []string{"PORT=" + port, "TESTORAMA_ADDR="}, "healthcheck")
	if code != 0 {
		t.Fatalf("PORT alone against a live listener: exit %d, want 0 (stdout %q, stderr %q)", code, out, errb)
	}
	for _, want := range []string{"testo-server: healthcheck ok", "http://127.0.0.1:" + port + "/healthz", "200"} {
		if !strings.Contains(out, want) {
			t.Fatalf("the pass line lacks %q: %q", want, out)
		}
	}

	// TESTORAMA_ADDR outranks PORT.
	_, _, code = runSrv(t, []string{"PORT=9", "TESTORAMA_ADDR=0.0.0.0:" + port}, "healthcheck")
	if code != 0 {
		t.Fatalf("TESTORAMA_ADDR over PORT: exit %d, want 0", code)
	}

	// --addr (the `serve --addr` spelling, repeated on the check) reaches
	// the shared command THROUGH THIS FLAVOR'S ARM: with PORT and
	// TESTORAMA_ADDR both empty it alone names the listener, dialed
	// through loopback.
	out, _, code = runSrv(t, []string{"PORT=", "TESTORAMA_ADDR="}, "healthcheck", "--addr", "0.0.0.0:"+port)
	if code != 0 || !strings.Contains(out, "http://127.0.0.1:"+port+"/healthz") {
		t.Fatalf("--addr: exit %d, stdout %q (want exit 0, the pass line naming the dialed address)", code, out)
	}

	// Neither set: the config default is a kernel-picked port — exit 1
	// naming the knob, never a silent 0.
	_, errb, code = runSrv(t, []string{"PORT=", "TESTORAMA_ADDR="}, "healthcheck")
	if code != 1 || !strings.Contains(errb, "TESTORAMA_ADDR") {
		t.Fatalf("the config default: exit %d, stderr %q (want exit 1 naming TESTORAMA_ADDR)", code, errb)
	}

	// A malformed PORT is the same refusal serve gives.
	_, errb, code = runSrv(t, []string{"PORT=not-a-port", "TESTORAMA_ADDR="}, "healthcheck")
	if code != 1 || !strings.Contains(errb, "PORT") {
		t.Fatalf("PORT=not-a-port: exit %d, stderr %q (want exit 1 naming PORT)", code, errb)
	}

	// Usage: a bad flag is 2; help is success.
	_, _, code = runSrv(t, nil, "healthcheck", "--bogus")
	if code != 2 {
		t.Fatalf("--bogus: exit %d, want 2", code)
	}
	_, errb, code = runSrv(t, nil, "healthcheck", "--help")
	if code != 0 || !strings.Contains(errb, "usage: testo-server healthcheck") {
		t.Fatalf("--help: exit %d, stderr %q (want exit 0, the page on stderr)", code, errb)
	}
}

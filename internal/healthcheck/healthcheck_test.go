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
		name     string
		addr     string
		certFile string
		want     string
		wantErr  string
	}{
		{name: "wildcard v4 dials loopback v4", addr: "0.0.0.0:8080", want: "http://127.0.0.1:8080/healthz"},
		{name: "wildcard v6 dials loopback v6", addr: "[::]:8080", want: "http://[::1]:8080/healthz"},
		{name: "empty host dials loopback v4", addr: ":8080", want: "http://127.0.0.1:8080/healthz"},
		{name: "an explicit loopback is kept", addr: "127.0.0.1:9000", want: "http://127.0.0.1:9000/healthz"},
		{name: "a name is kept", addr: "localhost:8080", want: "http://localhost:8080/healthz"},
		{name: "a TLS listener is dialed over https", addr: "0.0.0.0:8443", certFile: "/etc/testorama/tls/cert.pem", want: "https://127.0.0.1:8443/healthz"},
		{name: "the config default cannot be probed", addr: "127.0.0.1:0", wantErr: "TESTORAMA_ADDR"},
		{name: "a port without a host is not an address", addr: "8080", wantErr: "invalid listen address"},
		{name: "a port out of range is refused", addr: "0.0.0.0:70000", wantErr: "TESTORAMA_ADDR"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			u, err := Target{Addr: tc.addr, TLSCertFile: tc.certFile}.URL()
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
		if err := Check(context.Background(), target(tlsStub(t, configured)), 2*time.Second); err != nil {
			t.Fatalf("a listener presenting the configured certificate: %v", err)
		}
	})
	t.Run("another certificate fails naming the verification error", func(t *testing.T) {
		err := Check(context.Background(), target(tlsStub(t, other)), 2*time.Second)
		if err == nil || !strings.Contains(err.Error(), "x509:") {
			t.Fatalf("a listener presenting another certificate: err = %v, want the x509 verification failure (the name check: certificate is valid for elsewhere.example, not testorama.internal)", err)
		}
		if !strings.Contains(err.Error(), "https://") {
			t.Fatalf("the failure does not name the TLS dial: %v", err)
		}
	})
	t.Run("an unreadable certificate file fails naming the file", func(t *testing.T) {
		err := Check(context.Background(), Target{Addr: "0.0.0.0:9", TLSCertFile: filepath.Join(t.TempDir(), "absent.pem")}, 2*time.Second)
		if err == nil || !strings.Contains(err.Error(), "absent.pem") || !strings.Contains(err.Error(), "read the configured certificate") {
			t.Fatalf("an unreadable certificate file: err = %v, want the read failure naming the file", err)
		}
	})
	t.Run("a file without a certificate fails", func(t *testing.T) {
		notes := filepath.Join(t.TempDir(), "notes.pem")
		if err := os.WriteFile(notes, []byte("not a certificate\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		err := Check(context.Background(), Target{Addr: "0.0.0.0:9", TLSCertFile: notes}, 2*time.Second)
		if err == nil || !strings.Contains(err.Error(), "carries no PEM certificate") {
			t.Fatalf("a file without a certificate: err = %v, want the no-certificate refusal", err)
		}
	})
	t.Run("a certificate naming nothing fails naming the lack", func(t *testing.T) {
		_, namelessPEM := selfSigned(t, "", nil, nil)
		file := filepath.Join(t.TempDir(), "nameless.pem")
		if err := os.WriteFile(file, namelessPEM, 0o600); err != nil {
			t.Fatal(err)
		}
		err := Check(context.Background(), Target{Addr: "0.0.0.0:9", TLSCertFile: file}, 2*time.Second)
		if err == nil || !strings.Contains(err.Error(), "names nothing to verify the listener under") {
			t.Fatalf("a certificate naming nothing: err = %v, want the refusal naming the lack", err)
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
	if err := Check(context.Background(), Target{Addr: "0.0.0.0:" + portOf(t, tlsStub(t, leaf)), TLSCertFile: certFile}, 2*time.Second); err != nil {
		t.Fatalf("a public-shape chain naming only the host, on the loopback dial: %v", err)
	}
}

// TestCertificateName pins the name law: the first DNS SAN a client may
// verify by (a wildcard names many hosts, none of them a verification
// name — skipped), else the first IP SAN, else the common name, else
// nothing.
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
		wantErr bool
	}{
		{name: "the first DNS SAN", cn: "a-cn", dns: []string{"first.internal", "second.internal"}, want: "first.internal"},
		{name: "a wildcard is skipped for the next DNS SAN", cn: "a-cn", dns: []string{"*.internal", "host.internal"}, want: "host.internal"},
		{name: "only IP SANs: the first IP", cn: "a-cn", ips: []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")}, want: "127.0.0.1"},
		{name: "no SANs: the common name", cn: "the-cn", want: "the-cn"},
		{name: "nothing to verify under", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, pemBytes := selfSigned(t, tc.cn, tc.dns, tc.ips)
			got, err := certificateName(parse(pemBytes))
			if tc.wantErr {
				if err == nil {
					t.Fatalf("certificateName = %q, want the refusal", got)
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

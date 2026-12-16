package main

// The TLS arm of the image's probe, through the real binary (the fix round
// of D3's re-check, round 4): over TLS the arm verifies the listener
// against the server's OWN configured certificate — the pair and the
// address ride the env serve reads (server.tls.* ↔ TESTORAMA_TLS_*), the
// posture resolved by the one function serve uses (tlsListenerOn). The
// certificate names only a host (no loopback IP SAN): only the name the
// certificate carries (certificateName → ServerName) can verify the
// loopback dial. Ports: a live stub binds 127.0.0.1:0 itself and the
// test reads the bound address; a dead port is the package's shared
// deadPort (e2e_test.go) — the port law (TestE2ENoFreePortServerBoot)
// forbids an inline twin. The wildcard-only pair (openspec
// fix-healthcheck-names-and-roles, P3) rides the same arm.

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// selfSignedPEM writes a self-signed server pair whose common name and
// one DNS SAN are both name (no loopback IP SAN) into dir as cert.pem
// and key.pem, and returns the pair for a stub to present — the shape
// server.tls ships.
func selfSignedPEM(t *testing.T, dir, name string) (tls.Certificate, string, string) {
	t.Helper()
	return namedPairPEM(t, filepath.Join(dir, "cert.pem"), filepath.Join(dir, "key.pem"), name, []string{name})
}

// namedPairPEM writes a self-signed server pair carrying the common
// name and the DNS SANs given (no IP SANs) into the two files named, and
// returns the pair for a stub to present. The
// wildcard-only pair of the healthcheck's pins names a wildcard alone
// under a common name that is NOT it ("wild-only"): a pair whose common
// name equals its wildcard passes a verifier that skips the wildcard
// and falls to the common name, and would pin nothing.
func namedPairPEM(t *testing.T, certFile, keyFile, cn string, dns []string) (tls.Certificate, string, string) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: cn},
		DNSNames:     dns,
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
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})
	if err := os.WriteFile(certFile, certPEM, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keyFile, keyPEM, 0o600); err != nil {
		t.Fatal(err)
	}
	pair, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		t.Fatalf("key pair: %v", err)
	}
	return pair, certFile, keyFile
}

// tlsHealthStub starts an httptest server presenting cert that answers
// 200 at /healthz, and returns its port; it is closed with the test.
func tlsHealthStub(t *testing.T, cert tls.Certificate) string {
	t.Helper()
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/healthz" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	srv.TLS = &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12}
	srv.StartTLS()
	t.Cleanup(srv.Close)
	_, port, err := net.SplitHostPort(srv.Listener.Addr().String())
	if err != nil {
		t.Fatalf("split: %v", err)
	}
	return port
}

func TestE2EHealthcheckArmTLS(t *testing.T) {
	bin := testoramaBin(t)
	dir := t.TempDir() // no testorama.toml above it: the pair and the address ride the env
	configured, certFile, keyFile := selfSignedPEM(t, dir, "testorama.internal")
	tlsEnv := func(addr string) []string {
		return []string{"TESTORAMA_ADDR=" + addr, "TESTORAMA_TLS_CERT_FILE=" + certFile, "TESTORAMA_TLS_KEY_FILE=" + keyFile}
	}

	// The image's spelling over TLS: the wildcard bind, dialed through
	// loopback over https, verified against the configured certificate —
	// the pass line names both.
	port := tlsHealthStub(t, configured)
	out, errb, code := runHealth(t, bin, dir, tlsEnv("0.0.0.0:"+port), "healthcheck")
	if code != 0 {
		t.Fatalf("a TLS listener presenting the configured certificate: exit %d, want 0 (stdout %q, stderr %q)", code, out, errb)
	}
	for _, want := range []string{"testorama: healthcheck ok", "https://127.0.0.1:" + port + "/healthz", "TLS, verified against " + certFile} {
		if !strings.Contains(out, want) {
			t.Fatalf("the pass line lacks %q: %q", want, out)
		}
	}
	if errb != "" {
		t.Fatalf("a pass wrote to stderr: %q", errb)
	}

	// A listener presenting another certificate: exit 1, the x509
	// verification failure on stderr, nothing on stdout.
	other, _, _ := selfSignedPEM(t, t.TempDir(), "someone-else.internal")
	out, errb, code = runHealth(t, bin, dir, tlsEnv("127.0.0.1:"+tlsHealthStub(t, other)), "healthcheck")
	if code != 1 || !strings.Contains(errb, "x509:") || !strings.Contains(errb, "https://") || out != "" {
		t.Fatalf("a TLS listener presenting another certificate: exit %d, stdout %q, stderr %q (want exit 1, the x509 failure on stderr)", code, out, errb)
	}

	// A certificate file that cannot be read: exit 1 BEFORE the dial
	// (a dead port would otherwise answer "refused"), the file named.
	absent := filepath.Join(dir, "absent.pem")
	out, errb, code = runHealth(t, bin, dir, []string{"TESTORAMA_ADDR=127.0.0.1:" + deadPort(t), "TESTORAMA_TLS_CERT_FILE=" + absent, "TESTORAMA_TLS_KEY_FILE=" + keyFile}, "healthcheck")
	if code != 1 || !strings.Contains(errb, "read the configured certificate "+absent) || out != "" {
		t.Fatalf("an unreadable certificate file: exit %d, stdout %q, stderr %q (want exit 1 naming the file, before the dial)", code, out, errb)
	}
}

// TestE2EHealthcheckArmTLSWildcardOnlyPair (design §6.1, P3): the
// common shape from an internal CA — a pair whose only DNS name is a
// wildcard, under a common name that is not it — through the real
// binary's arm, the pair and the address on the env serve reads. The
// listener is verified under the wildcard and the container's check
// passes; a verifier that skipped the wildcard and asked for the common
// name read, here, `certificate is valid for *.internal, not wild-only`
// and exit 1 — the container (unhealthy) for ever.
func TestE2EHealthcheckArmTLSWildcardOnlyPair(t *testing.T) {
	bin := testoramaBin(t)
	dir := t.TempDir()
	wildcard, certFile, keyFile := namedPairPEM(t, filepath.Join(dir, "wildcard-cert.pem"), filepath.Join(dir, "wildcard-key.pem"), "wild-only", []string{"*.internal"})
	port := tlsHealthStub(t, wildcard)

	out, errb, code := runHealth(t, bin, t.TempDir(), []string{"TESTORAMA_ADDR=0.0.0.0:" + port, "TESTORAMA_TLS_CERT_FILE=" + certFile, "TESTORAMA_TLS_KEY_FILE=" + keyFile}, "healthcheck")
	if code != 0 {
		t.Fatalf("a TLS listener presenting the wildcard-only pair: exit %d, want 0 (stdout %q, stderr %q)", code, out, errb)
	}
	for _, want := range []string{"testorama: healthcheck ok", "https://127.0.0.1:" + port + "/healthz", "TLS, verified against " + certFile} {
		if !strings.Contains(out, want) {
			t.Fatalf("the pass line lacks %q: %q", want, out)
		}
	}
	if errb != "" {
		t.Fatalf("a pass wrote to stderr: %q", errb)
	}
}

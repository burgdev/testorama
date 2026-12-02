package full

// TLS listener + redirect tests (change add-tls): a self-signed cert is
// generated in-test; newTLSListener must serve a real https round-trip
// and redirectHandler must 308 to the https URL with the right port
// shape (bare host on 443, forced port otherwise).

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"github.com/burgdev/testorama/internal/config"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// selfSignedCert mints a throwaway cert/key pair on disk and returns the
// two paths.
func selfSignedCert(t *testing.T) (certPath, keyPath string) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "testorama-test"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		DNSNames:     []string{"localhost"},
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	certPath = filepath.Join(dir, "cert.pem")
	keyPath = filepath.Join(dir, "key.pem")
	certOut := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	if err := os.WriteFile(certPath, certOut, 0o600); err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	keyOut := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})
	if err := os.WriteFile(keyPath, keyOut, 0o600); err != nil {
		t.Fatal(err)
	}
	return certPath, keyPath
}

// TLS round-trip: the listener serves a real https request over the
// static cert, and the banner URL renders the https:// scheme.
func TestTLSListenerRoundTrip(t *testing.T) {
	certPath, keyPath := selfSignedCert(t)
	ln, err := newTLSListener(t.Context(), "127.0.0.1:0", certPath, keyPath)
	if err != nil {
		t.Fatalf("newTLSListener: %v", err)
	}
	defer func() { _ = ln.Close() }()

	srv := &http.Server{
		Handler:           http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("ok")) }),
		ReadHeaderTimeout: 5 * time.Second,
	}
	done := make(chan error, 1)
	go func() { done <- srv.Serve(ln) }()
	defer func() { _ = srv.Close() }()

	client := &http.Client{
		Timeout: 5 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, //nolint:gosec // test: self-signed fixture
		},
	}
	resp, err := client.Get("https://" + ln.Addr().String() + "/api/v1/health")
	if err != nil {
		t.Fatalf("https round-trip: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != 200 || resp.TLS == nil {
		t.Fatalf("https response = %d, TLS negotiated: %v", resp.StatusCode, resp.TLS != nil)
	}
	// TLS 1.2 floor (add-tls): a TLS1.1-only client must FAIL the
	// handshake (the listener pins MinVersion 1.2), a TLS1.2-capped
	// client must succeed — the floor is enforced, not advisory.
	oldClient := &http.Client{
		Timeout: 5 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true, MaxVersion: tls.VersionTLS11}, //nolint:gosec // test: must offer only TLS1.1
		},
	}
	// The refused handshake must never answer; if it does, the answer is
	// released before the test fails (a deferred close runs on t.Fatal's
	// Goexit too).
	resp11, err := oldClient.Get("https://" + ln.Addr().String() + "/api/v1/health")
	if resp11 != nil {
		defer resp11.Body.Close()
	}
	if err == nil {
		t.Fatal("TLS1.1-only client must be rejected by the TLS1.2 floor")
	}
	floorClient := &http.Client{
		Timeout: 5 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true, MinVersion: tls.VersionTLS12, MaxVersion: tls.VersionTLS12}, //nolint:gosec // test: self-signed fixture
		},
	}
	resp12, err := floorClient.Get("https://" + ln.Addr().String() + "/api/v1/health")
	if err != nil {
		t.Fatalf("TLS1.2 client rejected: %v", err)
	}
	_ = resp12.Body.Close()
	if got := listenerURL(ln, "https"); got != "https://"+ln.Addr().String() {
		t.Fatalf("listenerURL = %q, want https://%s", got, ln.Addr().String())
	}
	select {
	case err := <-done:
		t.Fatalf("server exited early: %v", err)
	default:
	}
}

// A broken cert pair is a boot error (never a silent plain-HTTP boot).
func TestTLSListenerBadCertFails(t *testing.T) {
	if _, err := newTLSListener(t.Context(), "127.0.0.1:0", "/nonexistent/cert.pem", "/nonexistent/key.pem"); err == nil {
		t.Fatal("missing cert files must fail the listener")
	}
	// And the both-or-neither contract keeps a lone knob from applying.
	if err := config.ValidateTLSCertPair("", "/k.pem"); err == nil {
		t.Fatal("key without cert must fail validation")
	}
}

// redirectHandler: 308 (method-preserving) to the same URL on https,
// forcing the TLS port onto the request host — except port 443, which
// renders the bare host.
func TestRedirectHandler(t *testing.T) {
	cases := []struct {
		name    string
		tlsPort string
		host    string
		want    string
	}{
		{"port forced", "8443", "example.com:80", "https://example.com:8443/api/v1/health?x=1"},
		{"host without port", "8443", "example.com", "https://example.com:8443/api/v1/health?x=1"},
		{"443 drops the port", "443", "example.com:80", "https://example.com/api/v1/health?x=1"},
		// IPv6 Host shapes: brackets stay well-formed whether the Host
		// carries a port or not (no double-wrapping "[[…]]").
		{"ipv6 host with port", "8443", "[2001:db8::1]:80", "https://[2001:db8::1]:8443/api/v1/health?x=1"},
		{"ipv6 host without port", "8443", "[2001:db8::1]", "https://[2001:db8::1]:8443/api/v1/health?x=1"},
		{"ipv6 host 443 bare", "443", "[2001:db8::1]:80", "https://[2001:db8::1]/api/v1/health?x=1"},
		{"ipv6 host 443 no port", "443", "[2001:db8::1]", "https://[2001:db8::1]/api/v1/health?x=1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ts := httptest.NewServer(redirectHandler(tc.tlsPort))
			defer ts.Close()
			req, err := http.NewRequest("GET", ts.URL+"/api/v1/health?x=1", nil)
			if err != nil {
				t.Fatal(err)
			}
			req.Host = tc.host
			client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse // capture the 308 itself
			}, Timeout: 5 * time.Second}
			resp, err := client.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = resp.Body.Close() }()
			if resp.StatusCode != http.StatusPermanentRedirect {
				t.Fatalf("status = %d, want 308", resp.StatusCode)
			}
			if got := resp.Header.Get("Location"); got != tc.want {
				t.Fatalf("Location = %q, want %q", got, tc.want)
			}
		})
	}
}

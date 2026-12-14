package config

// Trusted-proxy + TLS knob tests (change add-tls): the file layer
// (server.trusted_proxies / [server.tls]) and the env spellings
// (TESTORAMA_TRUSTED_PROXIES / TESTORAMA_TLS_*), mirroring the
// insecure_bind knob pattern: validated at the source with context,
// env wins over file, malformed values fail boot loudly.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The file layer applies both knobs and env unconditionally wins.
func TestConfigFileTrustedProxiesAndTLS(t *testing.T) {
	useConfigFile(t, writeConfigFile(t, "testorama.toml", `
[server]
addr = "127.0.0.1:9101"
trusted_proxies = ["10.0.0.0/8", "192.168.1.5"]

[server.tls]
cert_file = "/etc/testorama/cert.pem"
key_file = "/etc/testorama/key.pem"
redirect_http = true
`))
	c, err := FromEnv()
	if err != nil {
		t.Fatalf("FromEnv: %v", err)
	}
	want := []string{"10.0.0.0/8", "192.168.1.5"}
	if len(c.TrustedProxies) != 2 || c.TrustedProxies[0] != want[0] || c.TrustedProxies[1] != want[1] {
		t.Fatalf("TrustedProxies = %v, want %v", c.TrustedProxies, want)
	}
	if c.TLSCertFile != "/etc/testorama/cert.pem" || c.TLSKeyFile != "/etc/testorama/key.pem" {
		t.Fatalf("tls files = %q/%q", c.TLSCertFile, c.TLSKeyFile)
	}
	if !c.TLSRedirectHTTP {
		t.Fatal("tls.redirect_http = true did not apply")
	}
	if !c.FileSet["TESTORAMA_TRUSTED_PROXIES"] || !c.FileSet["TESTORAMA_TLS_CERT_FILE"] {
		t.Fatalf("FileSet missing the new knobs: %v", c.FileSet)
	}

	// Env beats file on both knobs (one knob never mixes layers).
	t.Setenv("TESTORAMA_TRUSTED_PROXIES", "172.16.0.0/12")
	t.Setenv("TESTORAMA_TLS_CERT_FILE", "/other/cert.pem")
	t.Setenv("TESTORAMA_TLS_KEY_FILE", "/other/key.pem")
	c, err = FromEnv()
	if err != nil {
		t.Fatalf("FromEnv with env: %v", err)
	}
	if len(c.TrustedProxies) != 1 || c.TrustedProxies[0] != "172.16.0.0/12" {
		t.Fatalf("env trusted proxies = %v, want [172.16.0.0/12]", c.TrustedProxies)
	}
	if c.TLSCertFile != "/other/cert.pem" || c.TLSKeyFile != "/other/key.pem" {
		t.Fatalf("env tls files = %q/%q", c.TLSCertFile, c.TLSKeyFile)
	}
}

// Malformed CIDR fails at load with file context (not at first request).
func TestConfigFileTrustedProxiesMalformedCIDR(t *testing.T) {
	useConfigFile(t, writeConfigFile(t, "testorama.toml", `
[server]
trusted_proxies = ["10.0.0.0/8", "not-a-cidr"]
`))
	_, err := FromEnv()
	if err == nil || !strings.Contains(err.Error(), "server.trusted_proxies") || !strings.Contains(err.Error(), "not-a-cidr") {
		t.Fatalf("malformed CIDR error = %v, want server.trusted_proxies context naming the entry", err)
	}
}

// The both-or-neither contract: a cert without its key (or vice versa)
// is a boot error naming the offending knob, from the file layer too.
func TestConfigFileTLSBothOrNeither(t *testing.T) {
	useConfigFile(t, writeConfigFile(t, "testorama.toml", `
[server.tls]
cert_file = "/etc/testorama/cert.pem"
`))
	if _, err := FromEnv(); err == nil || !strings.Contains(err.Error(), "cert_file and key_file must be set together") {
		t.Fatalf("cert-without-key error = %v, want the both-or-neither message", err)
	}
	// Empty-string boot values are rejected like every other file knob.
	useConfigFile(t, writeConfigFile(t, "testorama.toml", `
[server.tls]
cert_file = ""
key_file = ""
`))
	if _, err := FromEnv(); err == nil || !strings.Contains(err.Error(), "server.tls.cert_file must not be empty") {
		t.Fatalf("empty cert_file error = %v, want the not-empty message", err)
	}
}

// The env spellings parse and validate the same way.
func TestFromEnvTrustedProxiesAndTLS(t *testing.T) {
	t.Setenv("TESTORAMA_TRUSTED_PROXIES", "10.0.0.0/8, 192.168.1.5, fd00::/8")
	t.Setenv("TESTORAMA_TLS_CERT_FILE", "/c.pem")
	t.Setenv("TESTORAMA_TLS_KEY_FILE", "/k.pem")
	t.Setenv("TESTORAMA_TLS_REDIRECT_HTTP", "true")
	c, err := FromEnv()
	if err != nil {
		t.Fatalf("FromEnv: %v", err)
	}
	want := []string{"10.0.0.0/8", "192.168.1.5", "fd00::/8"}
	if len(c.TrustedProxies) != 3 || c.TrustedProxies[0] != want[0] || c.TrustedProxies[2] != want[2] {
		t.Fatalf("TrustedProxies = %v, want %v (comma-split, trimmed)", c.TrustedProxies, want)
	}
	if !c.TLSRedirectHTTP || c.TLSCertFile != "/c.pem" || c.TLSKeyFile != "/k.pem" {
		t.Fatalf("tls knobs = %q/%q/%v", c.TLSCertFile, c.TLSKeyFile, c.TLSRedirectHTTP)
	}

	t.Setenv("TESTORAMA_TRUSTED_PROXIES", "10.0.0.0/8, nonsense")
	if _, err := FromEnv(); err == nil || !strings.Contains(err.Error(), "TESTORAMA_TRUSTED_PROXIES") {
		t.Fatalf("env malformed CIDR error = %v, want the env-var context", err)
	}
	t.Setenv("TESTORAMA_TRUSTED_PROXIES", "")
	t.Setenv("TESTORAMA_TLS_KEY_FILE", "") // cert still set from above → mismatch
	if _, err := FromEnv(); err == nil || !strings.Contains(err.Error(), "must be set together") {
		t.Fatalf("env both-or-neither error = %v, want the contract message", err)
	}
}

// The "Serving TLS directly" snippet from docs/self-hosting/reverse-proxy/
// must boot: the strict loader rejects unknown keys, so the auth mode has
// to live in [auth] (mode), never under [server] (a doc regression once
// shipped exactly that — this is the snippet, verbatim, as a fixture).
func TestTLSReverseProxyDocSnippetBoots(t *testing.T) {
	useConfigFile(t, writeConfigFile(t, "testorama.toml", `
[server]
addr = "0.0.0.0:8443"

[server.tls]
cert_file = "/etc/testorama/cert.pem"
key_file  = "/etc/testorama/key.pem"

[auth]
mode = "keys"                # non-loopback bind needs real auth…
`))
	c, err := FromEnv()
	if err != nil {
		t.Fatalf("doc snippet must boot: %v", err)
	}
	if c.AuthMode != AuthKeys {
		t.Fatalf("doc snippet auth mode = %q, want keys", c.AuthMode)
	}
	if c.Addr != "0.0.0.0:8443" || c.TLSCertFile != "/etc/testorama/cert.pem" || c.TLSKeyFile != "/etc/testorama/key.pem" {
		t.Fatalf("doc snippet knobs = %q/%q/%q", c.Addr, c.TLSCertFile, c.TLSKeyFile)
	}
	// The regression shape itself must keep failing loudly (server.auth
	// is not a key) so it can never silently ship again.
	useConfigFile(t, writeConfigFile(t, "testorama.toml", `
[server]
addr = "0.0.0.0:8443"
auth = "keys"

[server.tls]
cert_file = "/etc/testorama/cert.pem"
key_file  = "/etc/testorama/key.pem"
`))
	if _, err := FromEnv(); err == nil || !strings.Contains(err.Error(), `unknown key "server.auth"`) {
		t.Fatalf("server.auth must stay an unknown key, got: %v", err)
	}
}

// redirect_http without a cert/key pair is refused from EVERY layer —
// env-only used to silently no-op (the :80 listener only opens when TLS
// is on). File and env spellings fail with the same message.
func TestTLSRedirectRequiresCertPair(t *testing.T) {
	t.Setenv("TESTORAMA_TLS_REDIRECT_HTTP", "1")
	_, err := FromEnv()
	if err == nil || !strings.Contains(err.Error(), "tls.redirect_http needs the TLS listener on") ||
		!strings.Contains(err.Error(), "TESTORAMA_TLS_CERT_FILE") {
		t.Fatalf("env redirect-without-certs error = %v, want the knob-naming message", err)
	}
	t.Setenv("TESTORAMA_TLS_REDIRECT_HTTP", "")

	useConfigFile(t, writeConfigFile(t, "testorama.toml", `
[server.tls]
redirect_http = true
`))
	if _, err := FromEnv(); err == nil || !strings.Contains(err.Error(), "tls.redirect_http needs the TLS listener on") {
		t.Fatalf("file redirect-without-certs error = %v, want the same contract", err)
	}
	// With the pair present the combination is fine (both spellings).
	t.Setenv("TESTORAMA_TLS_CERT_FILE", "/c.pem")
	t.Setenv("TESTORAMA_TLS_KEY_FILE", "/k.pem")
	t.Setenv("TESTORAMA_TLS_REDIRECT_HTTP", "true")
	if _, err := FromEnv(); err != nil {
		t.Fatalf("redirect with cert pair must boot: %v", err)
	}
}

// Export round-trip (add-tls): trusted_proxies + the TLS knobs survive
// every exported format — TOML boots back through the file loader, env
// lines re-apply through FromEnv, JSON carries the same data.
func TestExportRoundTripTrustedProxiesAndTLS(t *testing.T) {
	useConfigFile(t, writeConfigFile(t, "testorama.toml", `
[server]
addr = "127.0.0.1:9102"
trusted_proxies = ["10.0.0.0/8", "fd00::/8"]

[server.tls]
cert_file = "/etc/testorama/cert.pem"
key_file  = "/etc/testorama/key.pem"
redirect_http = true
`))
	c1, err := FromEnv()
	if err != nil {
		t.Fatalf("FromEnv: %v", err)
	}

	// TOML: export → file → boot reproduces the knobs.
	useConfigFile(t, writeConfigFile(t, "exported.toml", string(ExportTOML(c1))))
	c2, err := FromEnv()
	if err != nil {
		t.Fatalf("boot on exported TOML: %v", err)
	}
	if len(c2.TrustedProxies) != 2 || c2.TrustedProxies[0] != "10.0.0.0/8" || c2.TrustedProxies[1] != "fd00::/8" {
		t.Fatalf("trusted_proxies round-trip = %v", c2.TrustedProxies)
	}
	if c2.TLSCertFile != c1.TLSCertFile || c2.TLSKeyFile != c1.TLSKeyFile || !c2.TLSRedirectHTTP {
		t.Fatalf("tls round-trip = %q/%q/%v", c2.TLSCertFile, c2.TLSKeyFile, c2.TLSRedirectHTTP)
	}

	// env: sourceable lines re-apply through the env layer.
	envOut := string(ExportEnv(c1))
	for _, want := range []string{
		"export TESTORAMA_TRUSTED_PROXIES='10.0.0.0/8,fd00::/8'",
		"export TESTORAMA_TLS_CERT_FILE='/etc/testorama/cert.pem'",
		"export TESTORAMA_TLS_KEY_FILE='/etc/testorama/key.pem'",
		"export TESTORAMA_TLS_REDIRECT_HTTP='true'",
	} {
		if !strings.Contains(envOut, want) {
			t.Fatalf("env export missing %q:\n%s", want, envOut)
		}
	}
	for _, line := range strings.Split(envOut, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "export ") {
			continue
		}
		kv := strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(line, "export "), "'"), "'")
		name, value, _ := strings.Cut(kv, "=")
		value = strings.Trim(value, `'`)
		t.Setenv(name, value)
	}
	c3, err := FromEnv()
	if err != nil {
		t.Fatalf("boot on exported env: %v", err)
	}
	if len(c3.TrustedProxies) != 2 || c3.TLSCertFile != c1.TLSCertFile || c3.TLSKeyFile != c1.TLSKeyFile || !c3.TLSRedirectHTTP {
		t.Fatalf("env round-trip drift: %v %q/%q/%v", c3.TrustedProxies, c3.TLSCertFile, c3.TLSKeyFile, c3.TLSRedirectHTTP)
	}

	// JSON carries the same data for tooling.
	var doc map[string]any
	if err := json.Unmarshal(ExportJSON(c1), &doc); err != nil {
		t.Fatalf("ExportJSON: %v", err)
	}
	srv, _ := doc["server"].(map[string]any)
	proxies, _ := srv["trusted_proxies"].([]any)
	if len(proxies) != 2 || proxies[0] != "10.0.0.0/8" {
		t.Fatalf("json trusted_proxies = %v", srv["trusted_proxies"])
	}
	tlsObj, _ := srv["tls"].(map[string]any)
	if tlsObj["cert_file"] != "/etc/testorama/cert.pem" || tlsObj["redirect_http"] != true {
		t.Fatalf("json tls = %v", srv["tls"])
	}
}

// trusted_proxies is a HOT dir knob (add-tls): reload applies the new
// list (no pending-restart), an invalid entry rejects the reload and
// keeps the last-good list, and a set env var still pins the value.
func TestTrustedProxiesHotReloadThroughDir(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"testorama.yaml": "trusted_proxies:\n  - 10.0.0.0/8\n",
	})
	t.Setenv("TESTORAMA_TRUSTED_PROXIES", "")
	env, err := FromEnv()
	if err != nil {
		t.Fatal(err)
	}
	m, err := NewManager(env, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Stop()
	if got := m.Effective().TrustedProxies; len(got) != 1 || got[0] != "10.0.0.0/8" {
		t.Fatalf("boot list = %v", got)
	}

	// Reload applies the new list live: hot, never pending-restart.
	if err := os.WriteFile(filepath.Join(dir, "testorama.yaml"),
		[]byte("trusted_proxies:\n  - 192.168.0.0/16\n  - fd00::/8\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	snap, err := m.Reload()
	if err != nil {
		t.Fatal(err)
	}
	got := m.Effective().TrustedProxies
	if len(got) != 2 || got[0] != "192.168.0.0/16" || got[1] != "fd00::/8" {
		t.Fatalf("reloaded list = %v", got)
	}
	for _, pb := range snap.PendingBoot {
		if strings.Contains(pb, "trusted_proxies") {
			t.Fatalf("trusted_proxies must be hot, got pending-restart: %v", snap.PendingBoot)
		}
	}

	// Invalid entry: reload rejected, last-good list kept + alarm.
	if err := os.WriteFile(filepath.Join(dir, "testorama.yaml"),
		[]byte("trusted_proxies:\n  - not-a-cidr\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Reload(); err == nil {
		t.Fatal("invalid trusted_proxies must reject the reload")
	}
	if got := m.Effective().TrustedProxies; len(got) != 2 || got[0] != "192.168.0.0/16" {
		t.Fatalf("last-good list lost after rejection: %v", got)
	}
}

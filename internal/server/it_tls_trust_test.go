// Integration tests for change add-tls: trusted_proxies is a HOT knob —
// a config-dir reload swaps the server's live ProxyTrust, and the
// pre-auth per-IP limiter's buckets follow the new list without a
// restart (the spec's "independent buckets behind the proxy" scenario,
// applied live).
package server_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/server"
	"github.com/burgdev/testorama/internal/storage"
)

// TestTrustedProxiesHotReloadLimiterFollows drives the full reload path
// (testorama.yaml change → Manager.Reload → server hook → ProxyTrust
// swap) and asserts the limiter's bucket keys follow, in both
// directions:
//
//   - trust ON by reload: forwarded clients get independent buckets
//     (fresh identity passes while an exhausted one 429s — the peer
//     bucket no longer counts);
//   - trust OFF by reload: every request collapses back onto the
//     (already exhausted) peer bucket — a fresh forwarded identity
//     429s, proving the reload took effect and not just boot values.
func TestTrustedProxiesHotReloadLimiterFollows(t *testing.T) {
	t.Parallel()
	cfgDir := t.TempDir()
	if err := os.MkdirAll(cfgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeYAML := func(body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(cfgDir, "testorama.yaml"), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	writeYAML("trusted_proxies: []\n") // boot: trust nothing (XFF ignored)

	e := newAuthEnv(t, nil)
	st, err := storage.NewFS(filepath.Join(cfgDir, "objects"))
	if err != nil {
		t.Fatal(err)
	}
	svc := ingest.NewService(e.dbh, st, ingest.Options{AutoCreateProjects: true})
	cfg := &config.Config{Addr: ":0", DBURL: "sqlite://x", StorageURL: "fs://x", DiskCapRatio: 0.9,
		AutoCreateProjects: true, AuthMode: config.AuthKeys, AdminToken: adminToken,
		KeyPepper: "integration-pepper", EnvSet: map[string]bool{}, Limits: config.Limits{
			MaxBodyBytes: 64 << 20, MaxFileBytes: 50 << 20, MaxMultipartParts: 20000, ZipBombFactor: 10,
		}}
	mgr, err := config.NewManager(cfg, cfgDir, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer mgr.Stop()
	// Tight pre-auth cap (3/min, burst 3) so bucket identity is directly
	// observable in a handful of requests.
	srv := server.NewWithOptions(cfg, e.dbh, st, svc, nil,
		server.Options{Manager: mgr, IPRatePerMin: 3})
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	// get issues one admin request carrying the given X-Forwarded-For
	// (the httptest client always connects from 127.0.0.1 — the loopback
	// peer the trusted list toggles on and off).
	get := func(xff string) int {
		t.Helper()
		req, err := http.NewRequest("GET", ts.URL+"/api/v1/admin/config/status", nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+adminToken)
		req.Header.Set("X-Forwarded-For", xff)
		resp, err := ts.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		return resp.StatusCode
	}
	reload := func(yaml string) {
		t.Helper()
		writeYAML(yaml)
		if _, err := mgr.Reload(); err != nil {
			t.Fatalf("reload: %v", err)
		}
	}

	// Phase 0 — trust off at boot: all four requests share the single
	// peer bucket (127.0.0.1): three pass, the fourth 429s regardless
	// of the differing forwarded identities.
	for i, want := range []int{200, 200, 200, 429} {
		if got := get("198.51.100.7"); got != want {
			t.Fatalf("phase 0 request %d: status = %d, want %d (XFF must be ignored)", i+1, got, want)
		}
	}

	// Phase 1 — reload trusts the loopback proxy: buckets split by
	// forwarded client. Identity A burns its own bucket (3 pass, the
	// 4th 429s — note phase 0 keyed the peer, so A starts fresh)…
	reload("trusted_proxies:\n  - 127.0.0.1/8\n")
	for i, want := range []int{200, 200, 200, 429} {
		if got := get("198.51.100.7"); got != want {
			t.Fatalf("phase 1 request %d: status = %d, want %d (per-forwarded-client buckets)", i+1, got, want)
		}
	}
	// …while a FRESH identity still passes — independent per-client
	// buckets behind the proxy (the spec scenario, applied live): one
	// abusive client's 429 never spills onto its neighbor.
	if got := get("198.51.100.8"); got != 200 {
		t.Fatalf("fresh forwarded client with an exhausted neighbor: status = %d, want 200", got)
	}

	// Phase 2 — reload turns trust off again: a fresh forwarded identity
	// now 429s because every request keys back onto the exhausted peer
	// bucket. If the reload had not taken effect, this fresh identity
	// would sail through on its own bucket.
	reload("trusted_proxies: []\n")
	if got := get("198.51.100.9"); got != 429 {
		t.Fatalf("fresh forwarded client after trust-off reload: status = %d, want 429 (buckets must follow the reload)", got)
	}
}

package full

// urlsource_test.go — the --allow-private-hosts fetch wiring: the client
// lane's HTTP client rides the SSRF netguard with private destinations
// permitted when the flag rode URLStreamOptions (the per-invocation
// equivalent of the server's allow_private_hosts config). The listener
// binds 127.0.0.1 — a denied-class destination — so a fetch through the
// guarded transport only succeeds because the opt-in is wired: this pins
// that the flag reaches the guard and permits the dial end to end.

import (
	"archive/zip"
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/burgdev/testorama/internal/commands"
)

// servePrivateZip serves a one-result allure-results zip on a loopback
// listener (the LAN-artifact-server stand-in).
func servePrivateZip(t *testing.T) string {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("allure-results/11111111-aaaa-bbbb-cccc-111111111111-result.json")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = w.Write([]byte(`{"uuid":"11111111-aaaa-bbbb-cccc-111111111111",` +
		`"historyId":"h-private","name":"loopback fetch works","fullName":"org.demo.Loopback",` +
		`"status":"passed","stage":"finished","start":1719000000000,"stop":1719000001000}`))
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/zip")
		_, _ = w.Write(buf.Bytes())
	}))
	t.Cleanup(srv.Close)
	return srv.URL + "/report.zip"
}

// TestStreamURLSourceAllowPrivateFetchesLoopback pins the guard wiring:
// with AllowPrivateHosts set, the fetch client dials the loopback (a
// netguard-denied class) and the import classifies and emits normally.
func TestStreamURLSourceAllowPrivateFetchesLoopback(t *testing.T) {
	src := servePrivateZip(t)

	res, err := StreamURLSource(context.Background(), src, commands.URLStreamOptions{
		Ref: "private#1", AllowPrivateHosts: true, NoResume: true,
	}, t.TempDir(), nil, func(commands.URLStreamBatch) error { return nil }, nil)
	if err != nil {
		t.Fatalf("stream from loopback source: %v", err)
	}
	if res.Format != "allure-results" || res.Results != 1 {
		t.Fatalf("result = %s/%d, want allure-results/1", res.Format, res.Results)
	}
}

// TestStreamURLSourceUnflaggedAllowsLoopback pins the FALSE branch: without
// the flag the client fetch carries NO guard (the documented "client lane
// works on private networks: yes"). Swapping the AllowPrivateHosts
// branches — defaulting the unflagged path to a guarded transport — fails
// HERE (the loopback dial would be denied), not in production.
func TestStreamURLSourceUnflaggedAllowsLoopback(t *testing.T) {
	src := servePrivateZip(t)

	res, err := StreamURLSource(context.Background(), src, commands.URLStreamOptions{
		Ref: "plain#1", NoResume: true,
	}, t.TempDir(), nil, func(commands.URLStreamBatch) error { return nil }, nil)
	if err != nil {
		t.Fatalf("unflagged loopback fetch must succeed (no guard on this lane): %v", err)
	}
	if res.Format != "allure-results" || res.Results != 1 {
		t.Fatalf("result = %s/%d, want allure-results/1", res.Format, res.Results)
	}
}

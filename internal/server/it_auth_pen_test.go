// TEST-VERIFY pen-test round (change add-auth-config), e2e: adversarial
// SSE topic encodings over the real server, real-frame cross-project leak
// check on the live stream, cross-project 404-no-leak for upload batches
// and /files refs, per-key vs per-IP rate-bucket isolation under a junk
// burst, corrupt admin-digest repair across a restart, and DSN-credential
// redaction through the export API.
package server_test

import (
	"bufio"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/server"
	"github.com/burgdev/testorama/internal/storage"
)

// --- SSE bypass shapes over the real server ---------------------------------------

func TestSSEBypassShapesIntegration(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	_, token := e.createKey(keyBody("scoped", []string{"alpha"}, nil, ""))

	shapes := []struct {
		label string
		query string
		want  int
	}{
		{"testRun after own project", "/api/v1/events?topics=project.alpha,testrun.victim-id", 403},
		{"testRun before own project", "/api/v1/events?topics=testrun.victim-id,project.alpha", 403},
		{"percent-encoded comma", "/api/v1/events?topics=project.alpha%2Ctestrun.victim-id", 403},
		{"leading space", "/api/v1/events?topics=%20testrun.victim-id", 403},
		{"trailing space", "/api/v1/events?topics=testrun.victim-id%20", 403},
		{"plus-encoded space", "/api/v1/events?topics=+testrun.victim-id", 403},
		{"repeated param, testRun second", "/api/v1/events?topics=project.alpha&topics=testrun.victim-id", 403},
		{"star mixed with testRun", "/api/v1/events?topics=*%2Ctestrun.victim-id", 403},
		{"star then own project", "/api/v1/events?topics=*%2Cproject.alpha", 403},
		{"own project then star", "/api/v1/events?topics=project.alpha,*", 403},
		{"repeated param, star second", "/api/v1/events?topics=project.alpha&topics=*", 403},
		{"empty entry beside own project", "/api/v1/events?topics=project.alpha,", 403},
		{"empty topics value", "/api/v1/events?topics=", 403},
		{"comma-only topics", "/api/v1/events?topics=,,", 403},
		{"bare star", "/api/v1/events?topics=*", 403},
		{"whitespace-only topics", "/api/v1/events?topics=%20%20", 403},
		{"repeated param, foreign project second", "/api/v1/events?topics=project.alpha&topics=project.beta", 404},
	}
	for _, s := range shapes {
		status, _, body := e.call("GET", s.query, token, nil, nil)
		if status != s.want {
			t.Errorf("%s: %s = %d, want %d: %v", s.label, s.query, status, s.want, body)
			continue
		}
		if raw, _ := json.Marshal(body); strings.Contains(string(raw), "victim-id") {
			t.Errorf("%s: denial echoes the probed testRun id (existence oracle): %v", s.label, body)
		}
	}
	// The own-project stream still opens (the denials did not break the
	// happy path).
	req, _ := http.NewRequest("GET", e.ts.URL+"/api/v1/events?topics=project.alpha", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !strings.Contains(resp.Header.Get("Content-Type"), "text/event-stream") {
		t.Fatalf("own-project stream = %d %q", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
	buf := make([]byte, 16)
	if n, _ := resp.Body.Read(buf); n == 0 {
		t.Fatal("stream produced no immediate bytes")
	}
}

// TestSSEStarShapesAllowedForUnrestrictedPrincipalsIntegration: the
// scoped-key star denials above must not break the documented global
// stream for unrestricted principals — the admin token and a project-less
// global key open "*" (alone and mixed), no-topics and empty-topics
// streams.
func TestSSEStarShapesAllowedForUnrestrictedPrincipalsIntegration(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	_, global := e.createKey(keyBody("global", nil, nil, "")) // no projects → all
	for _, tok := range []string{adminToken, global} {
		for _, q := range []string{
			"/api/v1/events?topics=*",
			"/api/v1/events?topics=*%2Cproject.alpha",
			"/api/v1/events?topics=project.alpha,*",
			"/api/v1/events",
			"/api/v1/events?topics=",
		} {
			req, _ := http.NewRequest("GET", e.ts.URL+q, nil)
			req.Header.Set("Authorization", "Bearer "+tok)
			client := &http.Client{Timeout: 3 * time.Second}
			resp, err := client.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			status, ctype := resp.StatusCode, resp.Header.Get("Content-Type")
			buf := make([]byte, 16)
			n, _ := resp.Body.Read(buf)
			_ = resp.Body.Close() // closed inside the loop: a defer would hold every iteration's body open until the test returns; the body was read for the assertion, the close's error has no meaning
			if status != http.StatusOK || !strings.Contains(ctype, "text/event-stream") || n == 0 {
				t.Errorf("unrestricted principal on %s = %d %q (bytes %d), want 200 event-stream", q, status, ctype, n)
			}
		}
	}
}

// --- real frames: a scoped stream must not carry foreign frames -------------------

// penFrame is one parsed SSE data frame (this file's local reader; the
// sseConn machinery in it_live_test.go is bound to the env type).
type penFrame struct{ event, data string }

// penSubscribe opens an authenticated SSE stream and forwards data frames.
func penSubscribe(t *testing.T, ts *httptest.Server, client *http.Client, path, token string) <-chan penFrame {
	t.Helper()
	req, err := http.NewRequest("GET", ts.URL+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close() // the failure path: on the success path the body goes to the reader goroutine below, so the close cannot be deferred; the error has no meaning
		t.Fatalf("subscribe %s = %d, want 200", path, resp.StatusCode)
	}
	frames := make(chan penFrame, 256)
	go func(body io.Reader) {
		defer close(frames)
		br := bufio.NewReader(body)
		var ev string
		for {
			line, err := br.ReadString('\n')
			if err != nil {
				return
			}
			line = strings.TrimRight(line, "\r\n")
			switch {
			case strings.HasPrefix(line, "event: "):
				ev = strings.TrimPrefix(line, "event: ")
			case strings.HasPrefix(line, "data: "):
				frames <- penFrame{event: ev, data: strings.TrimPrefix(line, "data: ")}
				ev = ""
			}
		}
	}(resp.Body)
	// The stream is read by the goroutine until the test ends; the body is
	// closed here, at the test's cleanup (a defer in this helper would end
	// the stream at its return). The read reached no end the test asserts,
	// so the close's error is discarded.
	t.Cleanup(func() { _ = resp.Body.Close() })
	return frames
}

func TestSSEScopedStreamDeliversNoForeignFramesIntegration(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	_, token := e.createKey(keyBody("scoped", []string{"own"}, nil, ""))

	// Seed one foreign testRun first so its id is known for the case-variant
	// trap below.
	_, _, b1 := e.admin("POST", "/api/v1/projects/beta/testruns",
		strings.NewReader(`{"external_ref":"iso-beta#1"}`))
	betaTestRun, _ := b1["id"].(string)
	if betaTestRun == "" {
		t.Fatalf("beta seed testRun missing id: %v", b1)
	}

	// Stream A: the key's own project. Stream B: a case-variant testRun
	// topic (TESTRUN.<beta-id>) — the middleware correctly does not treat it
	// as a testRun topic, and the live manager matches topics case-exactly,
	// so it must deliver NOTHING even while beta events flow.
	streamA := penSubscribe(t, e.ts, e.client, "/api/v1/events?topics=project.own", token)
	streamB := penSubscribe(t, e.ts, e.client,
		"/api/v1/events?topics=TESTRUN."+betaTestRun, token)

	// Generate traffic on both sides of the isolation line.
	for i, p := range []string{"own", "beta", "own", "beta"} {
		ref := "iso-" + p + "#" + time.Now().Format("150405.000000000") + string(rune('a'+i))
		if status, _, body := e.admin("POST", "/api/v1/projects/"+p+"/testruns",
			strings.NewReader(`{"external_ref":"`+ref+`"}`)); status != http.StatusCreated {
			t.Fatalf("seed testRun %s = %d: %v", p, status, body)
		}
	}

	var got []penFrame
	var bFrames int
	deadline := time.After(2200 * time.Millisecond) // outbox tail polls at 200ms
collect:
	for {
		select {
		case <-deadline:
			break collect
		case f, ok := <-streamA:
			if ok {
				got = append(got, f)
			}
		case _, ok := <-streamB:
			if ok {
				bFrames++
			}
		}
	}

	// A carried the key's own frames…
	own := 0
	for _, f := range got {
		var d map[string]any
		if err := json.Unmarshal([]byte(f.data), &d); err != nil {
			t.Fatalf("unparsable frame data: %q", f.data)
		}
		if d["project"] != "own" {
			t.Fatalf("foreign frame on scoped stream: event=%s data=%s", f.event, f.data)
		}
		if f.event == "testrun.started" {
			own++
		}
	}
	if own == 0 {
		t.Fatal("scoped stream delivered no own-project testrun.started frames (fixture broken?)")
	}
	// …and the case-variant testRun stream carried nothing at all.
	if bFrames != 0 {
		t.Fatalf("case-variant testRun topic delivered %d frames (case-insensitive matching leak?)", bFrames)
	}
}

// --- cross-project 404-no-leak: upload batches and /files refs ---------------------

func TestCrossProjectUploadsAndFileRefsNoLeakIntegration(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)

	// Seed a testRun + uploaded file in each project via the admin token.
	seed := func(project, ref string) (batchID, testRunID string) {
		t.Helper()
		payload, contentType := multipartBody(t, map[string][]byte{"probe.txt": []byte("probe " + project)})
		req, _ := http.NewRequest("POST", e.ts.URL+"/api/v1/projects/"+project+"/uploads?live=1",
			strings.NewReader(string(payload)))
		req.Header.Set("Content-Type", contentType)
		req.Header.Set("Authorization", "Bearer "+adminToken)
		req.Header.Set("X-Testrun-Ref", ref)
		resp, err := e.client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var body map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&body)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("seed upload %s = %d: %v", project, resp.StatusCode, body)
		}
		batchID, _ = body["batchId"].(string)
		testRunID, _ = body["testrunId"].(string)
		if batchID == "" || testRunID == "" {
			t.Fatalf("seed upload response missing ids: %v", body)
		}
		return batchID, testRunID
	}
	alphaBatch, alphaTestRun := seed("alpha", "iso-alpha#1")
	betaBatch, betaTestRun := seed("beta", "iso-beta#1")

	_, token := e.createKey(keyBody("alpha-only", []string{"alpha"}, nil, ""))

	// Foreign batch status vs genuinely-unknown batch: identical 404s.
	s1, _, b1 := e.call("GET", "/api/v1/uploads/"+betaBatch, token, nil, nil)
	s2, _, b2 := e.call("GET", "/api/v1/uploads/no-such-batch-anywhere", token, nil, nil)
	if s1 != 404 || s2 != 404 || b1["error"] != "batch-not-found" || b2["error"] != "batch-not-found" {
		t.Fatalf("uploads isolation: %d/%d %v %v", s1, s2, b1, b2)
	}
	if fmt.Sprint(b1) != fmt.Sprint(b2) {
		t.Fatalf("foreign batch 404 differs from unknown batch 404: %v vs %v", b1, b2)
	}
	// Own batch is readable (the positive control).
	if s, _, _ := e.call("GET", "/api/v1/uploads/"+alphaBatch, token, nil, nil); s != 200 {
		t.Fatalf("own batch status = %d", s)
	}

	// Foreign /files ref vs never-existing project ref: identical 404s
	// (message echoes only the caller's probed project name).
	f1, _, fb1 := e.call("GET", "/files/p/beta/l/"+betaTestRun+"/raw/probe.txt", token, nil, nil)
	f2, _, fb2 := e.call("GET", "/files/p/beta-never-existed/l/x/raw/probe.txt", token, nil, nil)
	if f1 != 404 || f2 != 404 || fb1["error"] != "project-not-found" || fb2["error"] != "project-not-found" {
		t.Fatalf("files isolation: %d/%d %v %v", f1, f2, fb1, fb2)
	}
	delete(fb1, "message")
	delete(fb2, "message")
	if fmt.Sprint(fb1) != fmt.Sprint(fb2) {
		t.Fatalf("foreign ref 404 differs from nonexistent ref 404: %v vs %v", fb1, fb2)
	}
	// Own file ref is readable; the admin token reads the foreign one too.
	if s, _, _ := e.call("GET", "/files/p/alpha/l/"+alphaTestRun+"/raw/probe.txt", token, nil, nil); s != 200 {
		t.Fatalf("own file ref = %d", s)
	}
	if s, _, _ := e.call("GET", "/files/p/beta/l/"+betaTestRun+"/raw/probe.txt", adminToken, nil, nil); s != 200 {
		t.Fatalf("admin foreign file ref = %d", s)
	}
}

// --- per-key vs per-IP rate buckets -------------------------------------------------

func TestRateBucketIsolationJunkBurstIntegration(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, func(c *config.Config) {
		c.RateIngestPerMin = 3
		c.RateReadPerMin = 1000
	})
	_, keyA := e.createKey(keyBody("key-a", []string{"ci"}, nil, ""))
	_, keyB := e.createKey(keyBody("key-b", []string{"ci"}, nil, ""))

	// Junk burst from this test client's IP (same IP as the valid keys):
	// 60 invalid tokens, comfortably below the 120/min pre-IP cap so the
	// burst itself never 429s.
	junk401, junk429 := 0, 0
	for i := 0; i < 60; i++ {
		status, _, _ := e.call("GET", "/api/v1/projects/ci/testruns",
			"tor_junkburstnotarealkey0123456789", nil, nil)
		switch status {
		case 401:
			junk401++
		case 429:
			junk429++
		default:
			t.Fatalf("junk request = %d, want 401", status)
		}
	}
	if junk429 != 0 {
		t.Fatalf("junk burst of 60 hit the per-IP cap (cap misconfigured?): 429=%d", junk429)
	}

	write := func(token, ref string) int {
		status, _, _ := e.call("POST", "/api/v1/projects/ci/testruns", token,
			strings.NewReader(`{"external_ref":"`+ref+`"}`), nil)
		return status
	}
	// keyA still has its FULL per-key quota after 60 same-IP junk requests:
	// unauthenticated traffic never consumes a key bucket.
	for i := 0; i < 3; i++ {
		if s := write(keyA, "a"+strings.Repeat("x", i+1)); s != 201 {
			t.Fatalf("keyA write %d after junk burst = %d (junk ate the key bucket?)", i, s)
		}
	}
	// keyA's ingest bucket boundary is real…
	if s := write(keyA, "a4"); s != 429 {
		t.Fatalf("keyA 4th write = %d, want 429", s)
	}
	// …and keyB — same IP, same project — is untouched by keyA's burst.
	if s := write(keyB, "b1"); s != 201 {
		t.Fatalf("keyB write after keyA exhaustion = %d (buckets not isolated per key?)", s)
	}
	if s, _, _ := e.call("GET", "/api/v1/projects/ci/testruns", keyB, nil, nil); s != 200 {
		t.Fatalf("keyB read = %d", s)
	}
}

// --- corrupt admin digest repaired across a restart ---------------------------------

func TestAdminTokenCorruptDigestReMintsIntegration(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil) // env admin token set: no settings row exists

	// Simulate a pre-digest-fix rotation that stored the RAW token at rest.
	const corrupt = "tor_pre-digest-fix-raw-value-stored-by-old-bug"
	if _, err := e.dbh.Write.Exec(
		`INSERT INTO settings (name, value, secret, updated_at, updated_by)
		 VALUES ('auth.admin_token', ?, 1, 0, 'legacy-rotation')`, corrupt); err != nil {
		t.Fatal(err)
	}

	// Restart simulation: fresh server, same DB, NO env admin token. The
	// corrupt digest must not lock out the admin surface — bootstrap
	// re-mints and repairs the row (printed once to stderr).
	objDir := filepath.Join(t.TempDir(), "objects")
	st, _ := storage.NewFS(objDir)
	svc := ingest.NewService(e.dbh, st, ingest.Options{AutoCreateProjects: true})
	cfg2 := &config.Config{
		Addr: ":0", DBURL: "sqlite://restarted", StorageURL: "fs://" + objDir, DiskCapRatio: 0.9,
		AutoCreateProjects: true, AuthMode: config.AuthKeys, AdminToken: "",
		KeyPepper: "integration-pepper",
	}
	srv2 := server.New(cfg2, e.dbh, st, svc, nil)
	ts2 := serveEnv(t, srv2)

	var stored string
	if err := e.dbh.Read.QueryRow(
		`SELECT value FROM settings WHERE name = 'auth.admin_token'`).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if stored == corrupt {
		t.Fatal("corrupt raw value still at rest after restart (permanent lockout next boot)")
	}
	if len(stored) != 64 {
		t.Fatalf("repaired digest = %d chars, want 64-hex: %q", len(stored), stored)
	}
	if _, err := hex.DecodeString(stored); err != nil {
		t.Fatalf("repaired digest not hex (bootstrap would fail next boot): %v", err)
	}
	if stored == hex.EncodeToString([]byte(adminToken)) {
		t.Fatal("re-mint reused a known token instead of fresh entropy")
	}

	// The server is functional: unknown tokens get a clean 401 (bootstrap
	// did not crash auth), and the newly minted admin token (printed once,
	// not knowable here) is the only thing that would unlock admin — its
	// digest is the repaired row.
	req, _ := http.NewRequest("GET", ts2.URL+"/api/v1/admin/keys", nil)
	req.Header.Set("Authorization", "Bearer tor_someunknownadmintoken000000000000")
	resp, err := ts2.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 401 {
		t.Fatalf("post-repair admin surface = %d, want 401 for unknown tokens", resp.StatusCode)
	}
}

// --- export redacts DSN credentials through the API ---------------------------------

func TestConfigExportRedactsDSNCredentialsIntegration(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "testorama.yaml"),
		[]byte("auth:\n  mode: keys\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	e := newAuthEnv(t, nil)
	st, _ := storage.NewFS(filepath.Join(dir, "objects"))
	svc := ingest.NewService(e.dbh, st, ingest.Options{AutoCreateProjects: true})
	cfg := &config.Config{ //nolint:gosec // G101: the redaction test's fixture: a DSN with a password and a storage URL with a secret key, which the export must redact; never deployed (fix-lint-gosec, R-LG-9)
		Addr:         ":0",
		DBURL:        "postgres://testorama:dsn-supersecret@db.internal:5432/testorama",
		StorageURL:   "s3://reports?region=eu-west-1&secret_key=STORAGEKEYEXAMPLE",
		DiskCapRatio: 0.9, AutoCreateProjects: true, AuthMode: config.AuthKeys,
		AdminToken: adminToken, KeyPepper: "integration-pepper", EnvSet: map[string]bool{},
	}
	mgr, err := config.NewManager(cfg, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	srv := server.NewWithOptions(cfg, e.dbh, st, svc, nil, server.Options{Manager: mgr})
	ts := serveEnv(t, srv)

	req, _ := http.NewRequest("GET", ts.URL+"/api/v1/admin/config/export", nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	out := string(raw)
	if strings.Contains(out, "dsn-supersecret") || strings.Contains(out, "STORAGEKEYEXAMPLE") {
		t.Fatalf("export leaked DSN/storage credentials:\n%s", out)
	}
	if !strings.Contains(out, "postgres://testorama:REDACTED@db.internal:5432/testorama") {
		t.Fatalf("db DSN shape not preserved for drift triage:\n%s", out)
	}
	if !strings.Contains(out, "secret_key=REDACTED") {
		t.Fatalf("storage secret param not masked:\n%s", out)
	}
}

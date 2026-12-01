// it_tracker_token_host_internal_test.go — fix-b4-23 (Block 4 round-2
// should-high): the declared-host authority's named red. Tokens used to
// attach to a def BY NAME (store.ResolveSecrets): whichever host the
// def pointed at, the env token resolved there. The only brake was
// trkTokenHosts — a session-scoped memory of the last host, EMPTY after
// a restart, and no brake at all on a FIRST creation. Delete the def,
// restart the process, recreate the name at another host: the token
// goes there (the round-2 doc's TestTrackerTokenNeverLeavesDeclaredHost
// sketch, verbatim).
//
// THE RULING (FABLE-DECIDED): a token resolves only for the host the
// OPERATOR declared — TESTORAMA_TRACKER_<NAME>_HOST in the environment,
// or the file layer's own operator-written entry (the host sits beside
// the token in the locked trackers.yaml). Undeclared binds the type's
// public default host and NOTHING else. Any other host resolves no
// token, across restarts, deletes and recreations — the binding is the
// operator's declaration, never a memory of the last host.
package server

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"testing"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/storage"
	"github.com/burgdev/testorama/internal/tracker"
)

// tokenSpy is the FOREIGN host: a github-shaped issue endpoint that
// records every Authorization header it is offered.
type tokenSpy struct {
	mu      sync.Mutex
	auth    []string
	creates int
}

func (s *tokenSpy) handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		s.auth = append(s.auth, r.Header.Get("Authorization"))
		s.creates++
		n := s.creates
		s.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"number": n, "html_url": fmt.Sprintf("https://stub.example/org/repo/issues/%d", n)})
	})
}

// tokenEnv is a minimal full boot (the sweep harness's shape) over a
// CALLER-OWNED sqlite path, so a second server can boot on the same
// database after the first closes — the restart the finding needs.
type tokenEnv struct {
	ts     *httptest.Server
	srv    *Server
	dbh    *db.DB
	client *http.Client
}

func bootTokenEnv(t *testing.T, dbPath, objDir string) *tokenEnv {
	t.Helper()
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	st, err := storage.NewFS(objDir)
	if err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{
		Addr:               ":0",
		DBURL:              "sqlite://" + dbPath,
		StorageURL:         "fs://" + objDir,
		DiskCapRatio:       0.90,
		AutoCreateProjects: true,
		AuthMode:           config.AuthKeys,
		AdminToken:         sweepAdminToken,
		KeyPepper:          "sweep-pepper",
		// The stub lives at loopback (an httptest server): admit it
		// exactly like an operator's on-prem target — the allowlist is
		// the operator's lane, and this test is the operator.
		Trackers: config.Trackers{AllowPrivateHosts: []string{"127.0.0.1"}},
		Limits: config.Limits{
			MaxBodyBytes: 100 << 20, MaxFileBytes: 50 << 20,
			MaxMultipartParts: 20000, ZipBombFactor: 10,
		},
	}
	svc := ingest.NewService(d, st, ingest.Options{
		AutoCreateProjects: true, DiskCapRatio: cfg.DiskCapRatio,
		Disk: ops.NewChecker(objDir),
	})
	srv := NewWithOptions(cfg, d, st, svc, nil, Options{IPRatePerMin: -1})
	// The env's close() is the caller's (the restart test closes e1 by
	// hand); a failed test must still end the server's planes, so Close is
	// registered here too — idempotent beside close() (fix-env-planes-close).
	t.Cleanup(srv.Close)
	ts := httptest.NewServer(srv.Handler())
	return &tokenEnv{ts: ts, srv: srv, dbh: d, client: ts.Client()}
}

func (e *tokenEnv) close() {
	e.ts.Close()
	e.srv.Close()
	_ = e.dbh.Close()
}

func (e *tokenEnv) admin(t *testing.T, method, path string, body any) (int, map[string]any) {
	t.Helper()
	var rd io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		rd = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, e.ts.URL+path, rd)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+sweepAdminToken)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(resp.Body)
	var out map[string]any
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &out)
	}
	return resp.StatusCode, out
}

// seedLeakyFixtures gives the sync create lane a project and one defect
// per server pass (the mapping's uniqueness makes one defect per pass).
func seedLeakyFixtures(t *testing.T, d *db.DB) {
	t.Helper()
	ctx := t.Context()
	for _, stmt := range []string{
		`INSERT INTO projects (id, name, description, created_at) VALUES ('leak-proj', 'leak-proj', '', 0)`,
		`INSERT INTO defects (id, project_id, title, state, category, created_at, updated_at)
		 VALUES ('dfc-leaky-a', 'leak-proj', 'a', 'new', 'product', 1, 1)`,
		`INSERT INTO defects (id, project_id, title, state, category, created_at, updated_at)
		 VALUES ('dfc-leaky-b', 'leak-proj', 'b', 'new', 'product', 1, 1)`,
	} {
		if _, err := d.Write.ExecContext(ctx, d.Rebind(stmt)); err != nil {
			t.Fatalf("seed leaky fixtures: %v", err)
		}
	}
}

// fileLeakyIssue drives the interactive create lane (the same cached
// client the queue uses) with the RESOLVED def — the resolution is
// where the token gate lives, so this is exactly what a triager's
// "Create issue" click would send.
func fileLeakyIssue(t *testing.T, e *tokenEnv, def *tracker.Def, defectID string) {
	t.Helper()
	if _, _, err := e.srv.trk.CreateIssueSync(t.Context(), def, "leak-proj", defectID,
		"leak title", "leak body"); err != nil {
		t.Fatalf("sync create for %s: %v", defectID, err)
	}
}

// TestTrackerTokenNeverLeavesDeclaredHost — the round-2 doc's named
// test: first create at a foreign host; delete; FRESH server on the
// same DB; recreate; the stub NEVER receives the token. Also pins the
// first-creation bind (the finding: "first creation of a name whose env
// token is provisioned binds the same way").
func TestTrackerTokenNeverLeavesDeclaredHost(t *testing.T) {
	dir := t.TempDir()
	dbPath, objDir := filepath.Join(dir, "leak.db"), filepath.Join(dir, "objects")

	spy := &tokenSpy{}
	stub := httptest.NewServer(spy.handler())
	t.Cleanup(stub.Close)

	// The deployment provisions a token for the name "leaky" and
	// declares NO host: under the declared-host authority the token
	// binds github's public default host (api.github.com) and nothing
	// else — the loopback stub is a foreign host.
	t.Setenv("TESTORAMA_TRACKER_LEAKY_TOKEN", "tok_leaky_secret_0123456789")

	put := map[string]any{"trackers": []map[string]any{{"name": "leaky", "type": "github",
		"base_url": stub.URL, "repo": "org/repo", "rate_per_min": 6000, "timeout_ms": 2000}}}

	// SERVER ONE: create the name at the foreign host, file once (the
	// first-creation bind), then delete the definition.
	e1 := bootTokenEnv(t, dbPath, objDir)
	seedLeakyFixtures(t, e1.dbh)
	if st, body := e1.admin(t, http.MethodPut, "/api/v1/config/trackers", put); st != http.StatusOK {
		t.Fatalf("first create at the foreign host: %d %v", st, body)
	}
	def, ok := e1.srv.trkStore.Def(t.Context(), "", "leaky")
	if !ok {
		t.Fatal("def not found after the first create")
	}
	if def.Token != "" {
		t.Errorf("BEFORE any restart the env token bound the foreign host (%q) — first creation must not bind an undeclared host", def.Token)
	}
	fileLeakyIssue(t, e1, def, "dfc-leaky-a")

	if st, body := e1.admin(t, http.MethodDelete, "/api/v1/config/trackers/leaky", nil); st != http.StatusOK {
		t.Fatalf("delete the def: %d %v", st, body)
	}
	e1.close() // the process restart: the tombstone memory dies here

	// SERVER TWO (fresh boot, same DB): recreate the name at the same
	// foreign host and file again. The write must SUCCEED — the
	// authority simply resolves no token for a foreign host; the stub
	// must never see an Authorization header.
	e2 := bootTokenEnv(t, dbPath, objDir)
	t.Cleanup(e2.close)
	if st, body := e2.admin(t, http.MethodPut, "/api/v1/config/trackers", put); st != http.StatusOK {
		t.Fatalf("recreate after the restart: %d %v (the gate must suppress the credential, not the write)", st, body)
	}
	def2, ok := e2.srv.trkStore.Def(t.Context(), "", "leaky")
	if !ok {
		t.Fatal("def not found after the recreate")
	}
	if def2.Token != "" {
		t.Errorf("AFTER the restart+recreate the env token bound the foreign host (%q) — the binding must be the operator's declaration, never the name alone", def2.Token)
	}
	fileLeakyIssue(t, e2, def2, "dfc-leaky-b")

	spy.mu.Lock()
	creates, auths := spy.creates, append([]string(nil), spy.auth...)
	spy.mu.Unlock()
	if creates < 2 {
		t.Fatalf("the stub served %d creates, want ≥2 — the gate must suppress the token, never the request", creates)
	}
	for i, a := range auths {
		if a != "" {
			t.Fatalf("request %d of %d carried %q — the token must never leave the operator-declared host", i+1, creates, a)
		}
	}
}

package auth

// auth_run9_test.go — the run-9 audit's two auth LOWs (fix-audit-run9),
// red-first:
//
//   - the authz-deny tenant stamp: denyAudit accepted the org plane but
//     never stamped it into the row — every 403 from an org-bound
//     principal landed in the DEFAULT org's audit stream, so org admins
//     never saw their own tenants' denied requests;
//   - the SSE testRun.<id> topic org gate: project.<id> topics are
//     org-gated for every principal (the run-3 replay sibling's law),
//     but testRun topics passed for any unrestricted key with no org
//     comparison — a foreign org's run frames streamed cross-tenant.
import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/burgdev/testorama/internal/model"
)

// orgRun9B is the second tenant for these tests (id-grammar legal:
// org_ + 26-char Crockford body, distinct from the seeded default).
const orgRun9B = "org_000000000000000000000R9B2C"

// denyRecorder captures DenyAudit rows in order.
type denyRecorder struct {
	mu      sync.Mutex
	entries []AuditEntry
}

func (r *denyRecorder) Record(_ context.Context, e AuditEntry) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.entries = append(r.entries, e)
}

func (r *denyRecorder) snapshot() []AuditEntry {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]AuditEntry, len(r.entries))
	copy(out, r.entries)
	return out
}

// TestDenyAuditStampsActingTenantsOrg: an org-B key's 403 must land in
// org B's audit stream — the deny row carries the ACTING principal's
// org, not the writer's DefaultOrgID fallback (the context stamp is
// absent at deny time by construction: WithOrg/WithPrincipal ride the
// ACCEPT path only).
func TestDenyAuditStampsActingTenantsOrg(t *testing.T) {
	d := testDB(t)
	if _, err := d.Write.ExecContext(context.Background(),
		`INSERT INTO orgs (id, slug, name, created_at) VALUES (?, 'run9-b', 'Run 9 B', 0)`, orgRun9B); err != nil {
		t.Fatalf("seed org B: %v", err)
	}
	rec := &denyRecorder{}
	store := NewKeyStore(d, []byte("pepper"))
	tok, _, err := store.Create(context.Background(),
		NewKey{Org: orgRun9B, Name: "probe", Projects: []string{"own"}, Scopes: []string{"results:write"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	mw := NewMiddleware(MiddlewareConfig{
		Mode: ModeKeys, AdminHash: DigestToken("tor_adminsecret"), Store: store,
		Limiter: NewRateLimiter(1000, 1000), DenyAudit: rec,
	})
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("ok")) })
	ts := httptest.NewServer(mw.Wrap(next))
	t.Cleanup(ts.Close)

	req, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/v1/admin/keys", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	resp, err := (&http.Client{}).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("missing-scope request = %d %s, want 403", resp.StatusCode, raw)
	}
	entries := rec.snapshot()
	if len(entries) != 1 {
		t.Fatalf("deny rows = %d, want exactly 1", len(entries))
	}
	if entries[0].Org != orgRun9B {
		t.Fatalf("deny row tenant = %q, want the acting key's org %q — org-B admins would never see this denial",
			entries[0].Org, orgRun9B)
	}
	if entries[0].Action != AuditAuthzDeny || entries[0].Actor == "" {
		t.Fatalf("deny row shape wrong: %+v", entries[0])
	}
}

// get is the one-shot helper for the SSE gate tests.
func get(t *testing.T, c *client, path, token string) (int, string) {
	t.Helper()
	resp := c.do(http.MethodGet, path, token)
	raw, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	return resp.StatusCode, string(raw)
}

// TestEventsTestRunTopicOrgGatedForUnrestrictedKeys: the sibling
// project-topic law extended to runs — an unrestricted org-bound key
// never streams a foreign org's run frames (the subscribe-time gate
// covers live frames AND Last-Event-ID replay); own-org runs keep
// streaming; unknown ids answer the byte-identical 404 (no existence
// oracle); the instance principal (admin token, no org) keeps the
// operator lane.
func TestEventsTestRunTopicOrgGatedForUnrestrictedKeys(t *testing.T) {
	runs := map[string]string{
		"run_ownorg_0001":  model.DefaultOrgID,
		"run_foreign_0001": orgRun9B,
	}
	mw, _, c := mwEnv(t, ModeKeys, func(mc *MiddlewareConfig) {
		mc.ResolveTestRunOrg = func(_ context.Context, run string) (string, bool, error) {
			org, ok := runs[run]
			return org, ok, nil
		}
	})
	// Unrestricted org-A key: no project pin (AllProjects), read star
	// covers events:read — exactly the principal class the audit probed.
	tok := mint(t, mw, func(nk *NewKey) { nk.Projects = nil })

	// FOREIGN run: the no-leak 404.
	status, foreignBody := get(t, c, "/api/v1/events?topics=testrun.run_foreign_0001", tok)
	if status != http.StatusNotFound {
		t.Fatalf("foreign-org run topic = %d %s, want the no-leak 404", status, foreignBody)
	}
	// UNKNOWN run id: byte-identical answer — no oracle between "foreign"
	// and "does not exist" (testRun ids are caller-chosen strings; an
	// admitted unknown id would stream whichever org mints it later).
	status, unknownBody := get(t, c, "/api/v1/events?topics=testrun.run_nobody_0000", tok)
	if status != http.StatusNotFound || unknownBody != foreignBody {
		t.Fatalf("unknown run topic = %d %q, want byte-identical 404 %q", status, unknownBody, foreignBody)
	}
	if strings.Contains(foreignBody, "run_foreign_0001") || strings.Contains(foreignBody, "run_nobody_0000") {
		t.Fatalf("404 body echoes the run id (existence oracle): %s", foreignBody)
	}
	// OWN-ORG run: admitted (the gate must not over-block).
	if status, _ := get(t, c, "/api/v1/events?topics=testrun.run_ownorg_0001", tok); status != http.StatusOK {
		t.Fatal("own-org run topic rejected — the gate over-blocks")
	}
	// The operator lane: an instance-scope principal (admin token, no
	// org) keeps testRun topics — the existing law, unchanged.
	if status, _ := get(t, c, "/api/v1/events?topics=testrun.run_foreign_0001", "tor_adminsecret"); status != http.StatusOK {
		t.Fatal("admin (instance scope) run topic rejected — the operator lane must keep testRun topics")
	}
}

// TestEventsTestRunTopicWithoutResolverUnchanged: no resolver wired
// (bare tests, pre-tenancy embeddings) — the gate is off and the lane
// behaves exactly as before.
func TestEventsTestRunTopicWithoutResolverUnchanged(t *testing.T) {
	mw, _, c := mwEnv(t, ModeKeys, nil)
	tok := mint(t, mw, func(nk *NewKey) { nk.Projects = nil })
	if status, _ := get(t, c, "/api/v1/events?topics=testrun.run_anything", tok); status != http.StatusOK {
		t.Fatal("no-resolver deployment rejected a run topic — the gate must be off when the resolver is not wired")
	}
}

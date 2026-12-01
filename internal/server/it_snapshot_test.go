// Snapshot API integration tests (openspec add-state-snapshots): the
// export lanes (fresh / store / stored / version), the import round-trip
// across two servers (populate → export → fresh DB → import → state
// equal), idempotent re-import, error envelopes (future version, bad
// kind, over-cap), and the debounced job's registration on the registry.
package server_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/server"
	"github.com/burgdev/testorama/internal/snapshot"
	"github.com/burgdev/testorama/internal/storage"
)

type snapEnv struct {
	ts     *httptest.Server
	dbh    *db.DB
	srv    *server.Server
	client *http.Client
}

func newSnapEnv(t *testing.T) *snapEnv {
	t.Helper()
	dir := t.TempDir()
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+filepath.Join(dir, "t.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	st, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	cfg := &config.Config{
		Addr: ":0", DBURL: "sqlite://" + filepath.Join(dir, "t.db"),
		StorageURL: "fs://" + filepath.Join(dir, "objects"),
		AuthMode:   config.AuthKeys, AdminToken: adminToken,
		AutoCreateProjects: true, DiskCapRatio: 0.9,
	}
	svc := ingest.NewService(d, st, ingest.Options{AutoCreateProjects: true, DiskCapRatio: 0.9})
	srv := server.New(cfg, d, st, svc, nil)
	t.Cleanup(func() { _ = d.Close() }) // registered before serveEnv: runs after the listener and the server closed
	ts := serveEnv(t, srv)
	return &snapEnv{ts: ts, dbh: d, srv: srv, client: ts.Client()}
}

func (e *snapEnv) do(t *testing.T, method, path, body string) (int, string, http.Header) {
	t.Helper()
	req, err := http.NewRequest(method, e.ts.URL+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+adminToken)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw := make([]byte, 0, 4096)
	buf := make([]byte, 4096)
	for {
		n, rerr := resp.Body.Read(buf)
		raw = append(raw, buf[:n]...)
		if rerr != nil {
			break
		}
	}
	return resp.StatusCode, string(raw), resp.Header
}

// seedSnapState fills every section with recognizable data.
func seedSnapState(t *testing.T, d *db.DB, project string) {
	t.Helper()
	exec := func(q string, args ...any) {
		if _, err := d.Write.ExecContext(context.Background(), d.Rebind(q), args...); err != nil {
			t.Fatalf("seed %q: %v", q, err)
		}
	}
	exec(`INSERT INTO projects (id, name, description, created_at) VALUES (?, 'P', '', 1000)`, project)
	exec(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
		VALUES ('case-1', ?, 'sk1', 'full-name-hash', 'Login', 'Login', '', 1000)`, project)
	exec(`INSERT INTO settings (name, value, secret, updated_at, updated_by) VALUES ('ui.theme', 'dark', 0, 42, 'admin')`)
	exec(`INSERT INTO settings (name, value, secret, updated_at, updated_by) VALUES ('auth.admin_token', 'hashed-secret-never-leaves', 1, 43, 'admin')`)
	exec(`INSERT INTO case_window_config (project_id, window_testruns, window_days) VALUES (?, 5, 3)`, project)
	exec(`INSERT INTO defects (id, project_id, title, state, category, created_by, created_at, updated_at, fingerprint, message, occurrences)
		VALUES ('def-1', ?, 'Login broken', 'known', 'product', 'alice', 1, 2, 'fp1', 'boom', 7)`, project)
	exec(`INSERT INTO defect_links (defect_id, case_id, created_at) VALUES ('def-1', 'case-1', 3)`)
	exec(`INSERT INTO defect_scopes (id, defect_id, scope_type, scope_value) VALUES ('sc-1', 'def-1', 'label', 'smoke')`)
	until := int64(8888888)
	exec(`INSERT INTO mutes (id, project_id, case_id, scope, reason, until, defect_id, created_by, created_at)
		VALUES ('mute-1', ?, 'case-1', '', 'flake', ?, 'def-1', 'bob', 4)`, project, until)
	exec(`INSERT INTO saved_filters (id, project_id, name, filter, description, favorite, created_at, updated_at)
		VALUES ('f-1', ?, 'red', 'status=failed', '', 1, 5, 6)`, project)
	exec(`INSERT INTO plugin_state (plugin, key, value, updated_at) VALUES ('jira', 'board', 'X', 7)`)
	exec(`INSERT INTO template_vars (name, value, description, updated_at, updated_by) VALUES ('gitlab_host', 'https://git.example', 'self-hosted', 8, 'admin')`)
	exec(`INSERT INTO link_templates (name, scope, label, url_template, condition, description, sort_order, enabled)
		VALUES ('commit', 'run', 'Commit', 'https://git.example/-/commit/{props.git_hash?}', 'group==p1', 'api row', 10, 1)`)
}

func TestSnapshotExportImportRoundTrip(t *testing.T) {
	t.Parallel()
	env := newSnapEnv(t)
	seedSnapState(t, env.dbh, "p1")

	// Fresh export: current state, secrets absent.
	status, raw, _ := env.do(t, "GET", "/api/v1/projects/p1/snapshot", "")
	if status != 200 {
		t.Fatalf("fresh export: %d %s", status, raw)
	}
	export := raw // the snapshot document under test (raw gets reused below)
	var snap snapshot.Snapshot
	if err := json.Unmarshal([]byte(raw), &snap); err != nil {
		t.Fatalf("export not a snapshot: %v", err)
	}
	if snap.Kind != snapshot.Kind || snap.SchemaVersion != snapshot.CurrentSchemaVersion {
		t.Fatalf("envelope wrong: %+v", snap)
	}
	if strings.Contains(raw, "hashed-secret-never-leaves") || strings.Contains(raw, "auth.admin_token") {
		t.Fatal("export leaked a secret setting")
	}
	if len(snap.Sections.Defects.Defects) != 1 || len(snap.Sections.Mutes.Mutes) != 1 ||
		len(snap.Sections.Filters.Filters) != 1 || !snap.Sections.Windows.Set {
		t.Fatalf("sections incomplete: %+v", snap.Sections)
	}
	if len(snap.Sections.TemplateVars.Vars) != 1 || snap.Sections.TemplateVars.Vars[0].Name != "gitlab_host" {
		t.Fatalf("template_vars section missing: %+v", snap.Sections.TemplateVars)
	}
	if len(snap.Sections.LinkTemplates.Links) != 1 || snap.Sections.LinkTemplates.Links[0].Name != "commit" {
		t.Fatalf("link_templates section missing: %+v", snap.Sections.LinkTemplates)
	}

	// store=1 persists the next meta version; the stored lanes read it back.
	status, raw, hdr := env.do(t, "GET", "/api/v1/projects/p1/snapshot?store=1", "")
	if status != 200 || hdr.Get("X-Testorama-Snapshot-Version") != "1" {
		t.Fatalf("store lane: status=%d version=%q", status, hdr.Get("X-Testorama-Snapshot-Version"))
	}
	if status, raw, _ = env.do(t, "GET", "/api/v1/projects/p1/snapshot?stored=1", ""); status != 200 {
		t.Fatalf("stored lane: %d %s", status, raw)
	}
	if status, _, _ = env.do(t, "GET", "/api/v1/projects/p1/snapshot?version=1", ""); status != 200 {
		t.Fatalf("version lane: %d", status)
	}
	if status, raw, _ = env.do(t, "GET", "/api/v1/projects/p1/snapshot?version=9", ""); status != 404 ||
		!strings.Contains(raw, "snapshot-not-found") {
		t.Fatalf("unknown version: %d %s", status, raw)
	}

	// Import into a FRESH server (new DB + storage): state equals.
	fresh := newSnapEnv(t)
	status, raw2, _ := fresh.do(t, "POST", "/api/v1/projects/p1/snapshot/import", export)
	if status != 200 {
		t.Fatalf("import: %d %s", status, raw2)
	}
	var sum struct {
		Data struct {
			SchemaVersion int            `json:"schema_version"`
			Counts        map[string]int `json:"counts"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(raw2), &sum); err != nil {
		t.Fatal(err)
	}
	if sum.Data.SchemaVersion != snapshot.CurrentSchemaVersion || sum.Data.Counts["defects"] != 1 ||
		sum.Data.Counts["filters"] != 1 || sum.Data.Counts["plugin_state"] != 1 ||
		sum.Data.Counts["template_vars"] != 1 || sum.Data.Counts["link_templates"] != 1 {
		t.Fatalf("import summary wrong: %+v", sum.Data)
	}
	// Fresh DB has no case rows yet: links/mutes for unknown cases are
	// skipped and counted (the documented order is re-ingest first).
	if sum.Data.Counts["links_skipped_no_case"] != 1 || sum.Data.Counts["mutes_skipped_no_case"] != 1 {
		t.Fatalf("fresh-db skip counts wrong: %+v", sum.Data)
	}
	// Re-ingest lane: the case row comes back, and the idempotent
	// re-import heals the skipped rows.
	if _, err := fresh.dbh.Write.ExecContext(context.Background(), fresh.dbh.Rebind(
		`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
		 VALUES ('case-1', 'p1', 'sk1', 'full-name-hash', 'Login', 'Login', '', 1000)`)); err != nil {
		t.Fatal(err)
	}
	status, raw2, _ = fresh.do(t, "POST", "/api/v1/projects/p1/snapshot/import", export)
	if status != 200 {
		t.Fatalf("heal import: %d %s", status, raw2)
	}
	if err := json.Unmarshal([]byte(raw2), &sum); err != nil {
		t.Fatal(err)
	}
	if sum.Data.Counts["links"] != 1 || sum.Data.Counts["mutes"] != 1 {
		t.Fatalf("heal counts wrong: %+v", sum.Data)
	}
	// Idempotent re-import.
	if status, _, _ = fresh.do(t, "POST", "/api/v1/projects/p1/snapshot/import", export); status != 200 {
		t.Fatalf("re-import: %d", status)
	}
	// State equality via the second server's own fresh export.
	status, raw3, _ := fresh.do(t, "GET", "/api/v1/projects/p1/snapshot", "")
	if status != 200 {
		t.Fatalf("re-export: %d %s", status, raw3)
	}
	var again snapshot.Snapshot
	if err := json.Unmarshal([]byte(raw3), &again); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(snap.Sections, again.Sections) {
		t.Fatalf("state differs after API round-trip:\n%+v\n%+v", snap.Sections, again.Sections)
	}
}

func TestSnapshotImportErrors(t *testing.T) {
	t.Parallel()
	env := newSnapEnv(t)
	seedSnapState(t, env.dbh, "p1")

	// Future schema_version: hard 409, never best-effort.
	future := `{"kind":"testorama-state","schema_version":99,"project":"p1","sections":{}}`
	if status, raw, _ := env.do(t, "POST", "/api/v1/projects/p1/snapshot/import", future); status != 409 ||
		!strings.Contains(raw, "snapshot-future-version") {
		t.Fatalf("future version: %d %s", status, raw)
	}
	// Not a snapshot document.
	if status, raw, _ := env.do(t, "POST", "/api/v1/projects/p1/snapshot/import", `{"kind":"other","schema_version":1}`); status != 400 ||
		!strings.Contains(raw, "bad-snapshot") {
		t.Fatalf("bad kind: %d %s", status, raw)
	}
	// Project mismatch: snapshot for another project.
	other := `{"kind":"testorama-state","schema_version":1,"project":"elsewhere","sections":{}}`
	if status, raw, _ := env.do(t, "POST", "/api/v1/projects/p1/snapshot/import", other); status != 409 ||
		!strings.Contains(raw, "snapshot-project-mismatch") {
		t.Fatalf("project mismatch: %d %s", status, raw)
	}
}

func TestSnapshotExportTooLargeExplicit(t *testing.T) {
	t.Parallel()
	env := newSnapEnv(t)
	seedSnapState(t, env.dbh, "p1")
	for i := 0; i <= 1000; i++ { // one over the production cap
		id := fmt.Sprintf("cap-f-%d", i) // parameter value, never SQL text
		name := fmt.Sprintf("n%d", i)
		const insert = `INSERT INTO saved_filters (id, project_id, name, filter, description, favorite, created_at, updated_at)
			VALUES (?, 'p1', ?, 'status=failed', '', 0, 1, 2)`
		if _, err := env.dbh.Write.ExecContext(context.Background(), env.dbh.Rebind(insert), id, name); err != nil {
			t.Fatal(err)
		}
	}
	status, raw, _ := env.do(t, "GET", "/api/v1/projects/p1/snapshot", "")
	if status != 422 || !strings.Contains(raw, "snapshot-too-large") {
		t.Fatalf("over-cap export: %d %s", status, raw)
	}
}

func TestSnapshotJobOnRegistry(t *testing.T) {
	t.Parallel()
	env := newSnapEnv(t)
	if !env.srv.RunsJobs() {
		t.Skip("process runs no jobs (api role)")
	}
	for _, j := range env.srv.Jobs().Jobs() {
		if j.Name == snapshot.JobName && j.Interval > 0 {
			return // the debounced snapshot writer is scheduled
		}
	}
	t.Fatalf("job %q not on the registry", snapshot.JobName)
}

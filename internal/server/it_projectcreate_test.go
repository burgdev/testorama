// Integration tests for the explicit project-creation lane (openspec
// add-project-create): POST /api/v1/projects {name, description?} — the
// admin-scoped door (projects:write) for CI-locked installs where
// auto-create is off. Pins the create/collision/permission matrix, the
// slug derivation, the audit row (project.create) and the project.created
// outbox event (parity with the auto-create path).
package server_test

import (
	"context"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/server"
	"github.com/burgdev/testorama/internal/storage"
)

// newProjectCreateEnv boots the keys-mode server (fixed admin token, as
// newAuthEnv) with auto-create set on BOTH the config and the ingest
// service — the two flags the CI-locked install flips together.
func newProjectCreateEnv(t *testing.T, autoCreate bool) *authEnv {
	t.Helper()
	dir := t.TempDir()
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+filepath.Join(dir, "test.db"))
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
		Addr:               ":0",
		DBURL:              "sqlite://" + filepath.Join(dir, "test.db"),
		StorageURL:         "fs://" + filepath.Join(dir, "objects"),
		DiskCapRatio:       0.90,
		AutoCreateProjects: autoCreate,
		AuthMode:           config.AuthKeys,
		AdminToken:         adminToken,
		KeyPepper:          "integration-pepper",
		Limits: config.Limits{
			MaxBodyBytes:      100 << 20,
			MaxFileBytes:      50 << 20,
			MaxMultipartParts: 20000,
			ZipBombFactor:     10,
		},
	}
	svc := ingest.NewService(d, st, ingest.Options{
		AutoCreateProjects: autoCreate,
		DiskCapRatio:       cfg.DiskCapRatio,
		Disk:               ops.NewChecker(filepath.Join(dir, "objects")),
	})
	srv := server.New(cfg, d, st, svc, nil)
	t.Cleanup(func() { _ = d.Close() }) // registered before serveEnv: runs after the listener and the server closed
	ts := serveEnv(t, srv)
	return &authEnv{ts: ts, dbh: d, client: ts.Client(), t: t, srv: srv}
}

// projectCreate POSTs the create body with an optional bearer.
func projectCreate(e *authEnv, token, body string) (int, http.Header, map[string]any) {
	return e.call(http.MethodPost, "/api/v1/projects", token, strings.NewReader(body),
		map[string]string{"Content-Type": "application/json"})
}

// auditActionsFor returns the action set for one target (admin read).
func auditActionsFor(e *authEnv, target string) map[string]bool {
	_, _, audit := e.admin("GET", "/api/v1/admin/audit?limit=50", nil)
	out := map[string]bool{}
	if rows, _ := audit["data"].([]any); rows != nil {
		for _, r := range rows {
			if row, ok := r.(map[string]any); ok && row["target"] == target {
				if a, _ := row["action"].(string); a != "" {
					out[a] = true
				}
			}
		}
	}
	return out
}

func TestProjectCreateAPIMatrix(t *testing.T) {
	t.Parallel()
	e := newProjectCreateEnv(t, true)

	// CREATE: admin token → 201, the response carries the list shape
	// (id = the derived slug, name, description, createdAt) and the
	// project is immediately visible in the listing.
	status, _, parsed := projectCreate(e, adminToken, `{"name":"Payments API","description":"the money lane"}`)
	if status != http.StatusCreated {
		t.Fatalf("create = %d: %v", status, parsed)
	}
	data, _ := parsed["data"].(map[string]any)
	if data["id"] != "payments-api" || data["name"] != "Payments API" || data["description"] != "the money lane" {
		t.Fatalf("create response = %v", data)
	}
	if _, ok := data["createdAt"].(float64); !ok {
		t.Fatalf("create response missing createdAt: %v", data)
	}
	status, _, list := e.admin("GET", "/api/v1/projects", nil)
	if status != http.StatusOK {
		t.Fatalf("list = %d: %v", status, list)
	}
	if rows, _ := list["data"].([]any); len(rows) != 1 {
		t.Fatalf("listing after create = %v", list)
	}

	// Audited (project.create) with the created shape in After.
	if acts := auditActionsFor(e, "project:payments-api"); !acts["project.create"] {
		t.Fatalf("audit rows for project:payments-api = %v, want project.create", acts)
	}
	// Event parity: project.created lands in the outbox with the creating
	// admin as actor (the auto-create path emits the same type with
	// actor=system).
	var evType, evActor string
	if err := e.dbh.Read.QueryRow(
		`SELECT event_type, actor FROM event_outbox WHERE project_id = 'payments-api' AND event_type = 'project.created'`).
		Scan(&evType, &evActor); err != nil {
		t.Fatalf("project.created event missing: %v", err)
	}
	if evType != "project.created" || evActor != "admin" {
		t.Fatalf("event = %s/%s, want project.created/admin", evType, evActor)
	}

	// COLLISION — same name: 409 project-name-taken.
	status, _, parsed = projectCreate(e, adminToken, `{"name":"Payments API"}`)
	if status != http.StatusConflict || errCode(t, parsed) != "project-name-taken" {
		t.Fatalf("name collision = %d: %v", status, parsed)
	}
	// COLLISION — different name, same derived slug: 409 (the id is the
	// identity; two labels must not shadow one addressable project).
	status, _, parsed = projectCreate(e, adminToken, `{"name":"payments api"}`)
	if status != http.StatusConflict || errCode(t, parsed) != "project-name-taken" {
		t.Fatalf("slug collision = %d: %v", status, parsed)
	}
	// COLLISION — the name matches an AUTO-CREATED project's id (name ==
	// id on the ingest path): 409.
	if _, err := e.dbh.Write.Exec(
		`INSERT INTO projects (id, name, created_at) VALUES ('ci-lane', 'ci-lane', 0)`); err != nil {
		t.Fatal(err)
	}
	status, _, parsed = projectCreate(e, adminToken, `{"name":"ci-lane"}`)
	if status != http.StatusConflict || errCode(t, parsed) != "project-name-taken" {
		t.Fatalf("auto-created id collision = %d: %v", status, parsed)
	}

	// BAD SHAPE: blank name, punctuation-only name (slugs to "").
	for _, bad := range []string{`{"name":"  "}`, `{"name":"***"}`, `{"name":""}`, `{}`} {
		status, _, parsed = projectCreate(e, adminToken, bad)
		if status != http.StatusBadRequest || errCode(t, parsed) != "bad-name" {
			t.Fatalf("bad body %q = %d: %v", bad, status, parsed)
		}
	}

	// PERMISSION: a viewer key (read:*) gets the scope denial naming
	// projects:write — never a create.
	_, viewer := e.createKey(keyBody("viewer", []string{"payments-api"}, []string{"read:*"}, ""))
	status, _, parsed = projectCreate(e, viewer, `{"name":"Nope"}`)
	if status != http.StatusForbidden {
		t.Fatalf("viewer key = %d: %v", status, parsed)
	}
	if msg, _ := parsed["message"].(string); !strings.Contains(msg, "projects:write") {
		t.Fatalf("viewer denial must name the missing scope: %v", parsed)
	}
	// A project-scoped WILDCARD key never opens the admin plane (the
	// KindGlobal gate — admin-bundled means unrestricted or explicit).
	_, scopedStar := e.createKey(keyBody("scoped-star", []string{"payments-api"}, []string{"*"}, ""))
	status, _, parsed = projectCreate(e, scopedStar, `{"name":"Nope"}`)
	if status != http.StatusForbidden || errCode(t, parsed) != "forbidden" {
		t.Fatalf("project-scoped wildcard = %d: %v", status, parsed)
	}
	if msg, _ := parsed["message"].(string); !strings.Contains(msg, "unrestricted") {
		t.Fatalf("wildcard denial must name the admin-plane boundary: %v", parsed)
	}
	// A DELIBERATE narrow grant (projects:write on an admin-issued key)
	// IS the door — that is the CI-locked install's provisioning lane.
	_, provisioner := e.createKey(keyBody("provisioner", nil, []string{"projects:write"}, ""))
	status, _, parsed = projectCreate(e, provisioner, `{"name":"Edge Service"}`)
	if status != http.StatusCreated {
		t.Fatalf("projects:write key = %d: %v", status, parsed)
	}
	data, _ = parsed["data"].(map[string]any)
	if data["id"] != "edge-service" {
		t.Fatalf("provisioner create = %v", data)
	}
	// Unauthenticated: 401 (the door never opens anonymously).
	status, _, _ = projectCreate(e, "", `{"name":"Nope"}`)
	if status != http.StatusUnauthorized {
		t.Fatalf("anonymous = %d, want 401", status)
	}
}

// TestProjectCreateServesAutoCreateOff pins the WHY of the lane: with
// auto-create OFF the explicit create is the ONLY way to bring a project
// into existence — create, then ingest to the fresh id succeeds.
func TestProjectCreateServesAutoCreateOff(t *testing.T) {
	t.Parallel()
	e := newProjectCreateEnv(t, false)

	// Unknown project + auto-create off: ingest 404s (the locked install).
	status, _, parsed := e.call(http.MethodPost, "/api/v1/projects/locked/testruns", adminToken,
		strings.NewReader(`{"external_ref":"ci#1"}`), nil)
	if status != http.StatusNotFound || errCode(t, parsed) != "project-not-found" {
		t.Fatalf("ingest to unknown project = %d: %v", status, parsed)
	}
	// The explicit door: create, then the same ingest lands 201.
	status, _, parsed = projectCreate(e, adminToken, `{"name":"locked","description":"CI-locked lane"}`)
	if status != http.StatusCreated {
		t.Fatalf("create = %d: %v", status, parsed)
	}
	status, _, parsed = e.call(http.MethodPost, "/api/v1/projects/locked/testruns", adminToken,
		strings.NewReader(`{"external_ref":"ci#1"}`), nil)
	if status != http.StatusCreated {
		t.Fatalf("ingest after create = %d: %v", status, parsed)
	}
}

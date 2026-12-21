package server_test

// it_declared_test.go — the projects.yaml SERVER plane's pins
// (add-projects-as-config design §8): P1 boot applies before the
// listener; P2 a reload applies without a restart (M2a/M2b red); P3's
// surface half: undeclared rows untouched, no record names them (M3's
// record halves); P5 two servers on one database converge without
// refusals (M5); P6's surface half: a reload over unchanged
// declarations writes no records (M6b's audit half); P7 refusals fail
// closed with the three records (projects_error, the
// project.declare.rejected audit row, the config.reload_rejected
// alarm), nothing applied, the retry runs when the database is mended
// (M7a/M7b/M7f); P8 the reload answer carries 409 with the message
// while the loader snapshot stays good (+ P9's status reads). The
// loader's grammar pins (P4) live in internal/config, the store's
// whole-law pins in internal/auth, the process's boot abort in
// internal/commands/full.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/server"
	"github.com/burgdev/testorama/internal/storage"
)

const (
	declaredSpacePayments = "spc_01JZDECLAREDSPACE0000PAY1"
	declaredSpaceShop     = "spc_01JZDECLAREDSPACE0000SHO2"
)

// declaredWrite writes projects.yaml under the config dir.
func declaredWrite(t *testing.T, dir, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "projects.yaml"), []byte(content), 0o600); err != nil {
		t.Fatalf("write projects.yaml: %v", err)
	}
}

// declaredSpace seeds a space row before the boot application (the
// space must exist before the file names it).
func declaredSpace(t *testing.T, d *db.DB, id, slug string) {
	t.Helper()
	if _, err := d.Write.ExecContext(context.Background(), d.Rebind(
		`INSERT INTO spaces (id, org_id, slug, name, description, position, created_at)
		 VALUES (?, 'org_00000000000000000000000001', ?, ?, '', 0, ?)`),
		id, slug, slug, time.Now().UnixMilli()); err != nil {
		t.Fatalf("seed space %s: %v", id, err)
	}
}

// newDeclaredEnv builds the manager-wired server in serve.go's boot
// order — construct, APPLY (the boot application; a returned refusal is
// the boot abort's cause), then serve — and returns the env bound to
// THIS server, the manager and the config dir. preBoot (spaces, foreign
// rows) runs after the database opens and BEFORE the boot application,
// so a seed can be the refusal's cause.
func newDeclaredEnv(t *testing.T, preBoot func(t *testing.T, d *db.DB), projectsYAML string) (*authEnv, *config.Manager, string) {
	t.Helper()
	dir := t.TempDir()
	writeTestConfig(t, dir, "auth:\n  mode: keys\n  admin_token: "+adminToken+"\n")
	if projectsYAML != "" {
		declaredWrite(t, dir, projectsYAML)
	}
	ctx := context.Background()
	d, err := server.OpenEnvDB(t, ctx, filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if preBoot != nil {
		preBoot(t, d)
	}
	st, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatal(err)
	}
	svc := ingest.NewService(d, st, ingest.Options{AutoCreateProjects: true})
	cfg := &config.Config{Addr: ":0", DBURL: "sqlite://x", StorageURL: "fs://x", DiskCapRatio: 0.9,
		AutoCreateProjects: true, AuthMode: config.AuthKeys, AdminToken: adminToken,
		KeyPepper: "integration-pepper", ConfigDir: dir, EnvSet: map[string]bool{}}
	mgr, err := config.NewManager(cfg, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	srv := server.NewWithOptions(cfg, d, st, svc, nil, server.Options{Manager: mgr})
	// The boot application (serve.go calls it before the listener; a
	// refusal aborts the boot there — the process pin lives in
	// internal/commands/full). The env records it for the pins.
	env := &authEnv{dbh: d, t: t, srv: srv}
	env.bootDeclaredErr = srv.ApplyDeclaredProjects(ctx)
	ts := serveEnv(t, srv)
	env.ts = ts
	env.client = ts.Client()
	return env, mgr, dir
}

// declaredRow reads one project row back (name, description, space —
// nil when ungrouped).
func declaredRow(t *testing.T, d *db.DB, id string) (string, string, any) {
	t.Helper()
	var name, desc string
	var sp any
	if err := d.Read.QueryRowContext(context.Background(), d.Rebind(
		`SELECT name, description, space_id FROM projects WHERE id = ?`), id).
		Scan(&name, &desc, &sp); err != nil {
		t.Fatalf("read %s: %v", id, err)
	}
	return name, desc, sp
}

// declaredCountRows counts the projects rows.
func declaredCountRows(t *testing.T, d *db.DB) int {
	t.Helper()
	var n int
	if err := d.Read.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM projects`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// declaredAuditCount counts audit_log rows for one action targeting one
// project (target = project:<id>).
func declaredAuditCount(t *testing.T, d *db.DB, action, id string) int {
	t.Helper()
	var n int
	if err := d.Read.QueryRowContext(context.Background(), d.Rebind(
		`SELECT COUNT(*) FROM audit_log WHERE action = ? AND target = ?`),
		action, "project:"+id).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// declaredOutboxCount counts event_outbox rows for one type and one
// project.
func declaredOutboxCount(t *testing.T, d *db.DB, typ, id string) int {
	t.Helper()
	var n int
	if err := d.Read.QueryRowContext(context.Background(), d.Rebind(
		`SELECT COUNT(*) FROM event_outbox WHERE event_type = ? AND project_id = ?`),
		typ, id).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// declaredStatusError reads projects_error off the status route
// ("" = absent).
func declaredStatusError(t *testing.T, e *authEnv) string {
	t.Helper()
	status, _, body := e.admin("GET", "/api/v1/admin/config/status", nil)
	if status != http.StatusOK {
		t.Fatalf("config status = %d: %v", status, body)
	}
	data, _ := body["data"].(map[string]any)
	msg, _ := data["projects_error"].(string)
	return msg
}

// declaredAuditCountTarget counts audit_log rows for one action with an
// exact target string (the assign/unassign rows target
// space:<id>:<project>, the project rows project:<id>).
func declaredAuditCountTarget(t *testing.T, d *db.DB, action, target string) int {
	t.Helper()
	var n int
	if err := d.Read.QueryRowContext(context.Background(), d.Rebind(
		`SELECT COUNT(*) FROM audit_log WHERE action = ? AND target = ?`),
		action, target).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// declaredRejectedAudit reads the standing project.declare.rejected row
// (line, entry, message — the writer's new_value snapshot).
func declaredRejectedAudit(t *testing.T, d *db.DB) (line float64, entry, message string) {
	t.Helper()
	var snap []byte
	if err := d.Read.QueryRowContext(context.Background(), d.Rebind(
		`SELECT new_value FROM audit_log WHERE action = 'project.declare.rejected'
		 ORDER BY created_at DESC, id DESC LIMIT 1`)).Scan(&snap); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			t.Fatal("no project.declare.rejected audit row")
		}
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(snap, &m); err != nil {
		t.Fatalf("the rejected row's snapshot: %v", err)
	}
	line, _ = m["line"].(float64)
	entry, _ = m["entry"].(string)
	message, _ = m["message"].(string)
	return line, entry, message
}

// TestDeclaredBootAppliesReloadsIdempotent pins P1, P2 and P6's surface
// half: the boot applies before the listener serves; a reload applies a
// changed declaration without a restart (the name moves, no duplicate);
// a reload over UNCHANGED declarations writes no records. Red under
// M2a (boot-only), M2b (the reload recreates/duplicates), M6b's audit
// half (a rewrite audits).
func TestDeclaredBootAppliesReloadsIdempotent(t *testing.T) {
	e, mgr, dir := newDeclaredEnv(t, func(t *testing.T, d *db.DB) {
		declaredSpace(t, d, declaredSpacePayments, "payments")
	},
		"projects:\n  - id: checkout\n    name: Checkout\n    description: The checkout flows\n    space: payments\n  - id: platform-cli\n    name: Platform CLI\n")
	if e.bootDeclaredErr != nil {
		t.Fatalf("the boot application refused: %v", e.bootDeclaredErr)
	}
	// P1: the rows are the declarations (kind real, slug = id, space)
	// and the listing answers them from the first request.
	lst, _, lbody := e.admin("GET", "/api/v1/projects", nil)
	if lst != http.StatusOK {
		t.Fatalf("projects list = %d", lst)
	}
	ids := map[string]bool{}
	for _, it := range lbody["data"].([]any) {
		m, _ := it.(map[string]any)
		ids[m["id"].(string)] = true
	}
	if !ids["checkout"] || !ids["platform-cli"] {
		t.Fatalf("the listing misses the declared projects: %v", ids)
	}
	name, desc, sp := declaredRow(t, e.dbh, "checkout")
	if name != "Checkout" || desc != "The checkout flows" || sp != declaredSpacePayments {
		t.Fatalf("boot row checkout = %q %q %v", name, desc, sp)
	}
	var kind string
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT kind FROM projects WHERE id = 'checkout'`).Scan(&kind); err != nil || kind != "real" {
		t.Fatalf("kind = %q (%v), want real", kind, err)
	}
	if _, _, sp = declaredRow(t, e.dbh, "platform-cli"); sp != nil {
		t.Fatalf("platform-cli space = %v, want ungrouped", sp)
	}
	if declaredAuditCount(t, e.dbh, "project.create", "checkout") != 1 {
		t.Fatal("the boot create wrote no project.create audit row")
	}
	if declaredOutboxCount(t, e.dbh, "project.created", "checkout") != 1 {
		t.Fatal("the boot create wrote no project.created outbox row")
	}
	// The create row names the file (design §6: source projects.yaml).
	// The review's D4: the source dropped left every count green.
	var createSnap []byte
	if err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
		`SELECT new_value FROM audit_log WHERE action = 'project.create' AND target = 'project:checkout'`)).Scan(&createSnap); err != nil {
		t.Fatal(err)
	}
	var createdRow map[string]any
	if err := json.Unmarshal(createSnap, &createdRow); err != nil {
		t.Fatalf("the create row's snapshot: %v", err)
	}
	if createdRow["source"] != "projects.yaml" {
		t.Fatalf("the create row's source = %v, want projects.yaml", createdRow["source"])
	}
	// The outbox row rides the system actor (design §6). The review's
	// D4: the actor mutant survived the counts too.
	var actor string
	if err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
		`SELECT actor FROM event_outbox WHERE event_type = 'project.created' AND project_id = 'checkout'`)).Scan(&actor); err != nil || actor != "system" {
		t.Fatalf("the created outbox row's actor = %q (%v), want system", actor, err)
	}

	// P2: the name change applies on reload, no restart, no duplicate.
	declaredWrite(t, dir, "projects:\n  - id: checkout\n    name: Checkout Two\n    description: The checkout flows\n    space: payments\n  - id: platform-cli\n    name: Platform CLI\n")
	if _, err := mgr.Reload(); err != nil {
		t.Fatalf("reload: %v", err)
	}
	if name, _, _ = declaredRow(t, e.dbh, "checkout"); name != "Checkout Two" {
		t.Fatalf("after reload the name = %q, want Checkout Two (M2a: boot-only application)", name)
	}
	if got := declaredCountRows(t, e.dbh); got != 2 {
		t.Fatalf("projects rows = %d, want 2 (M2b: the reload duplicated)", got)
	}
	if declaredAuditCount(t, e.dbh, "project.declare.update", "checkout") != 1 {
		t.Fatal("the rename wrote no project.declare.update audit row")
	}
	// The declare.update row carries the before and after (design §6).
	// The review's D4: M2c, the snapshots swapped, left the count green.
	var oldSnap, newSnap []byte
	if err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
		`SELECT old_value, new_value FROM audit_log WHERE action = 'project.declare.update' AND target = 'project:checkout'`)).Scan(&oldSnap, &newSnap); err != nil {
		t.Fatalf("read the declare.update row: %v", err)
	}
	var updBefore, updAfter map[string]any
	if err := json.Unmarshal(oldSnap, &updBefore); err != nil {
		t.Fatalf("the declare.update row's old_value: %v", err)
	}
	if err := json.Unmarshal(newSnap, &updAfter); err != nil {
		t.Fatalf("the declare.update row's new_value: %v", err)
	}
	if updBefore["name"] != "Checkout" || updAfter["name"] != "Checkout Two" {
		t.Fatalf("the declare.update row reads name %v → %v, want Checkout → Checkout Two (M2c: before and after swapped)", updBefore["name"], updAfter["name"])
	}
	if updBefore["description"] != "The checkout flows" || updAfter["description"] != "The checkout flows" {
		t.Fatalf("the declare.update row reads description %v → %v, want The checkout flows both sides", updBefore["description"], updAfter["description"])
	}
	if updBefore["space"] != declaredSpacePayments || updAfter["space"] != declaredSpacePayments {
		t.Fatalf("the declare.update row reads space %v → %v, want %q both sides", updBefore["space"], updAfter["space"], declaredSpacePayments)
	}

	// P6 surface half: an unchanged reload writes NOTHING.
	before := declaredAuditCount(t, e.dbh, "project.declare.update", "checkout")
	if _, err := mgr.Reload(); err != nil {
		t.Fatalf("reload 2: %v", err)
	}
	if after := declaredAuditCount(t, e.dbh, "project.declare.update", "checkout"); after != before {
		t.Fatalf("an unchanged reload rewrote the row (audit %d → %d)", before, after)
	}
	if msg := declaredStatusError(t, e); msg != "" {
		t.Fatalf("projects_error standing after a clean run: %q", msg)
	}
}

// TestDeclaredUntouchedRowsHaveNoRecords pins P3's surface half: a
// hand-made project survives the application whole (name, description,
// space) and NO record names it — no audit row, no outbox row. Red
// under M3a and M3's record halves.
func TestDeclaredUntouchedRowsHaveNoRecords(t *testing.T) {
	e, mgr, dir := newDeclaredEnv(t, func(t *testing.T, d *db.DB) {
		declaredSpace(t, d, declaredSpacePayments, "payments")
	},
		"projects:\n  - id: checkout\n    name: Checkout\n    space: payments\n")
	if e.bootDeclaredErr != nil {
		t.Fatalf("the boot application refused: %v", e.bootDeclaredErr)
	}
	seedProj(t, e.dbh, "hand-made")
	if _, err := e.dbh.Write.ExecContext(context.Background(), e.dbh.Rebind(
		`UPDATE projects SET name = ?, description = ?, space_id = ? WHERE id = ?`),
		"Hand Made", "made by the admin API", declaredSpacePayments, "hand-made"); err != nil {
		t.Fatal(err)
	}

	// The file changes (a second declaration): the application RUNS.
	declaredWrite(t, dir, "projects:\n  - id: checkout\n    name: Checkout\n    space: payments\n  - id: second-row\n    name: Second Row\n")
	if _, err := mgr.Reload(); err != nil {
		t.Fatalf("reload: %v", err)
	}
	name, desc, sp := declaredRow(t, e.dbh, "hand-made")
	if name != "Hand Made" || desc != "made by the admin API" || sp != declaredSpacePayments {
		t.Fatalf("the undeclared row mutated: %q %q %v (M3a)", name, desc, sp)
	}
	if n := declaredAuditCount(t, e.dbh, "project.create", "hand-made"); n != 0 {
		t.Fatalf("%d audit rows name the undeclared project", n)
	}
	if n := declaredAuditCount(t, e.dbh, "project.declare.update", "hand-made"); n != 0 {
		t.Fatalf("%d declare.update rows name the undeclared project", n)
	}
	if n := declaredOutboxCount(t, e.dbh, "project.created", "hand-made"); n != 0 {
		t.Fatalf("%d outbox rows name the undeclared project", n)
	}
}

// TestDeclaredRefusalFailsClosedAndRetries pins P7's surface half: the
// refusal answers as an error (the boot abort's cause), NOTHING is
// applied (the valid first entry uncreated, the foreign row untouched),
// the three records land, projects_error stands — and a reload after
// the operator mended the DATABASE runs the application again and
// clears the key. Red under M7a (an earlier entry persisted), M7b (the
// foreign id taken over) and M7f (the guard comparing against the last
// LOADED declarations — the retry never runs).
func TestDeclaredRefusalFailsClosedAndRetries(t *testing.T) {
	const orgTwo = "org_00000000000000000000000002"
	e, mgr, _ := newDeclaredEnv(t, func(t *testing.T, d *db.DB) {
		// The refusal's cause stands BEFORE the boot application: org
		// two carries the id the file declares (A1).
		if _, err := d.Write.ExecContext(context.Background(), d.Rebind(
			`INSERT INTO orgs (id, slug, name, created_at) VALUES (?, ?, ?, ?)`),
			orgTwo, "tenant-two", "Tenant Two", time.Now().UnixMilli()); err != nil {
			t.Fatal(err)
		}
		if _, err := d.Write.ExecContext(context.Background(), d.Rebind(
			`INSERT INTO projects (id, org_id, slug, name, description, created_at) VALUES (?, ?, ?, ?, '', ?)`),
			"foreign-id", orgTwo, "foreign-id", "foreign-id", time.Now().UnixMilli()); err != nil {
			t.Fatal(err)
		}
	},
		"projects:\n  - id: valid-first\n    name: Valid First\n    description: the first entry\n  - id: foreign-id\n    name: Foreign\n")
	// The refusal aborted the boot; the pin reads the returned error.
	if e.bootDeclaredErr == nil {
		t.Fatal("the refused application answered nil")
	}

	if got := declaredCountRows(t, e.dbh); got != 1 {
		t.Fatalf("projects rows = %d, want 1 (M7a: the valid first entry was persisted)", got)
	}
	line, entry, message := declaredRejectedAudit(t, e.dbh)
	if line != 5 || entry != "foreign-id" {
		t.Fatalf("the rejected row names line %v entry %q, want 5 / foreign-id", line, entry)
	}
	if message == "" || !strings.Contains(e.bootDeclaredErr.Error(), message) {
		t.Fatalf("the boot error %q does not carry the refusal message %q", e.bootDeclaredErr.Error(), message)
	}
	var kept []byte
	if err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
		`SELECT payload FROM event_outbox WHERE event_type = 'projects.apply_rejected'
		 ORDER BY id DESC LIMIT 1`)).Scan(&kept); err != nil {
		t.Fatalf("the refusal landed no projects.apply_rejected alarm: %v", err)
	}
	if !strings.Contains(string(kept), `"kept":"projects"`) {
		t.Fatalf("the alarm payload = %s, want kept:projects + the error", kept)
	}
	if msg := declaredStatusError(t, e); !strings.Contains(msg, "foreign-id") {
		t.Fatalf("projects_error = %q, want the refusal naming the entry", msg)
	}
	// M7b: the foreign row was not taken over.
	var org string
	if err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
		`SELECT org_id FROM projects WHERE id = 'foreign-id'`)).Scan(&org); err != nil || org != orgTwo {
		t.Fatalf("foreign row org = %q (%v), want %q", org, err, orgTwo)
	}

	// THE RETRY (design §4): the database is mended (the foreign project
	// deleted), the FILE is unchanged — a reload re-runs the application
	// and clears projects_error.
	if _, err := e.dbh.Write.ExecContext(context.Background(),
		`DELETE FROM projects WHERE id = 'foreign-id'`); err != nil {
		t.Fatal(err)
	}
	if _, err := mgr.Reload(); err != nil {
		t.Fatalf("the mended reload refused: %v (M7f: the retry never ran)", err)
	}
	if _, _, sp := declaredRow(t, e.dbh, "valid-first"); sp != nil {
		t.Fatalf("valid-first space = %v, want ungrouped", sp)
	}
	if msg := declaredStatusError(t, e); msg != "" {
		t.Fatalf("projects_error = %q after the mended retry, want absent", msg)
	}
}

// TestDeclaredReloadRefusalAnswers409 pins P8 (+ P9): the reload's
// application part refuses while the loader snapshot is GOOD — the
// answer carries 409 with the application's message, the status route
// reads status ok with projects_error standing, and the mended retry
// answers 200 and clears the key.
func TestDeclaredReloadRefusalAnswers409(t *testing.T) {
	e, _, dir := newDeclaredEnv(t, nil,
		"projects:\n  - id: existing\n    name: Existing\n")
	if e.bootDeclaredErr != nil {
		t.Fatalf("the boot application refused: %v", e.bootDeclaredErr)
	}
	seedProj(t, e.dbh, "carrier")
	if _, err := e.dbh.Write.ExecContext(context.Background(), e.dbh.Rebind(
		`UPDATE projects SET name = 'Carried Name' WHERE id = 'carrier'`)); err != nil {
		t.Fatal(err)
	}
	declaredWrite(t, dir, "projects:\n  - id: existing\n    name: Existing\n  - id: taker\n    name: Carried Name\n")
	status, _, body := e.admin("POST", "/api/v1/admin/config/reload", nil)
	if status != http.StatusConflict {
		t.Fatalf("the refused reload answered %d: %v", status, body)
	}
	if code, _ := body["error"].(string); code != "projects-not-applied" {
		t.Fatalf("the 409 code = %q, want projects-not-applied", code)
	}
	if g, _ := body["guidance"].(string); !strings.Contains(g, "Carried Name") || !strings.Contains(g, "carrier") {
		t.Fatalf("the 409 guidance = %q, want the refusal naming the entry", g)
	}
	// The LOADER snapshot is good: status ok, projects_error standing.
	st, _, sbody := e.admin("GET", "/api/v1/admin/config/status", nil)
	if st != http.StatusOK {
		t.Fatalf("status = %d", st)
	}
	data, _ := sbody["data"].(map[string]any)
	if data["status"] != "ok" {
		t.Fatalf("status = %v, want ok (the loader accepted the file)", data["status"])
	}
	if pe, _ := data["projects_error"].(string); !strings.Contains(pe, "taker") {
		t.Fatalf("projects_error = %v, want the refusal naming taker", data["projects_error"])
	}
	// The mended retry answers 200 and clears the key.
	if _, err := e.dbh.Write.ExecContext(context.Background(),
		`DELETE FROM projects WHERE id = 'carrier'`); err != nil {
		t.Fatal(err)
	}
	status, _, body = e.admin("POST", "/api/v1/admin/config/reload", nil)
	if status != http.StatusOK {
		t.Fatalf("the mended reload answered %d: %v", status, body)
	}
	if msg := declaredStatusError(t, e); msg != "" {
		t.Fatalf("projects_error = %q after the mended reload, want absent", msg)
	}
}

// TestDeclaredLoaderFaultKeepsStanding pins P4's surface half: a file
// the LOADER refuses leaves the standing declarations serving, sets the
// drift status (last_error — NOT projects_error, the plane never ran)
// and the rejected-reload alarm; the mended file returns the status to
// ok.
func TestDeclaredLoaderFaultKeepsStanding(t *testing.T) {
	e, mgr, dir := newDeclaredEnv(t, nil,
		"projects:\n  - id: keeper\n    name: Keeper\n")
	if e.bootDeclaredErr != nil {
		t.Fatalf("the boot application refused: %v", e.bootDeclaredErr)
	}
	declaredWrite(t, dir, "projects:\n  - id: bad\n    name: &a Bad\n  - id: worse\n    name: *a\n")
	if _, err := mgr.Reload(); err == nil {
		t.Fatal("the loader accepted an alias-bearing file")
	}
	if name, _, _ := declaredRow(t, e.dbh, "keeper"); name != "Keeper" {
		t.Fatalf("the standing declaration moved: name %q", name)
	}
	st, _, sbody := e.admin("GET", "/api/v1/admin/config/status", nil)
	data, _ := sbody["data"].(map[string]any)
	if st != http.StatusOK || data["status"] != "drift" {
		t.Fatalf("status = %d/%v, want 200/drift", st, data["status"])
	}
	if _, has := data["projects_error"]; has {
		t.Fatal("projects_error standing on a LOADER refusal — the plane never ran")
	}
	var n int
	if err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
		`SELECT COUNT(*) FROM event_outbox WHERE event_type = 'config.reload_rejected'`)).Scan(&n); err != nil || n == 0 {
		t.Fatalf("rejected-reload alarms = %d (%v), want ≥1", n, err)
	}
	// The mend: the loader accepts again, the drift clears (the
	// application itself re-runs nothing — the declarations equal the
	// last applied and no refusal stands).
	declaredWrite(t, dir, "projects:\n  - id: keeper\n    name: Keeper\n")
	if _, err := mgr.Reload(); err != nil {
		t.Fatalf("the mended reload refused: %v", err)
	}
	if msg := declaredStatusError(t, e); msg != "" {
		t.Fatalf("projects_error = %q after the mend, want absent", msg)
	}
}

// TestDeclaredTwoServersConverge pins P5's surface half: a second
// server on the same database applies the same declarations — no
// refusal answers, the rows are the declarations, no declare.rejected
// audit row. Red under M5 (the second application refusing or renaming).
func TestDeclaredTwoServersConverge(t *testing.T) {
	e, _, dir := newDeclaredEnv(t, func(t *testing.T, d *db.DB) {
		declaredSpace(t, d, declaredSpacePayments, "payments")
	},
		"projects:\n  - id: shared\n    name: Shared\n    space: payments\n")
	if e.bootDeclaredErr != nil {
		t.Fatalf("the boot application refused: %v", e.bootDeclaredErr)
	}
	// A second manager + server on the SAME dir and database — the
	// second replica's boot (its own storage root; the service is
	// per-server).
	ctx := context.Background()
	st2, err := storage.NewFS(filepath.Join(dir, "objects2"))
	if err != nil {
		t.Fatal(err)
	}
	svc2 := ingest.NewService(e.dbh, st2, ingest.Options{AutoCreateProjects: true})
	cfg2 := &config.Config{Addr: ":0", DBURL: "sqlite://x", StorageURL: "fs://x", DiskCapRatio: 0.9,
		AutoCreateProjects: true, AuthMode: config.AuthKeys, AdminToken: adminToken,
		KeyPepper: "integration-pepper", ConfigDir: dir, EnvSet: map[string]bool{}}
	mgr2, err := config.NewManager(cfg2, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	srv2 := server.NewWithOptions(cfg2, e.dbh, st2, svc2, nil, server.Options{Manager: mgr2})
	// The env-close law: a constructed server closes (serveEnv is not
	// used — srv2 never serves — so the cleanup is the test's own;
	// Close is void, the cleanup wraps the call).
	t.Cleanup(srv2.Close)
	if aerr := srv2.ApplyDeclaredProjects(ctx); aerr != nil {
		t.Fatalf("the second server's boot refused (M5): %v", aerr)
	}
	if name, _, sp := declaredRow(t, e.dbh, "shared"); name != "Shared" || sp != declaredSpacePayments {
		t.Fatalf("the row after two boots = %q %v", name, sp)
	}
	var n int
	if err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
		`SELECT COUNT(*) FROM audit_log WHERE action = 'project.declare.rejected'`)).Scan(&n); err != nil || n != 0 {
		t.Fatalf("declare.rejected rows = %d (%v), want 0", n, err)
	}
}

// TestDeclaredFileWinsAfterHandMadeMove pins the file-wins law: the
// admin route's hand-made move of a DECLARED project stands through a
// reload that changes no declaration (nothing rewrites it), and is
// written back to the declaration at the reload that changes them.
func TestDeclaredFileWinsAfterHandMadeMove(t *testing.T) {
	e, mgr, dir := newDeclaredEnv(t, func(t *testing.T, d *db.DB) {
		declaredSpace(t, d, declaredSpacePayments, "payments")
		declaredSpace(t, d, declaredSpaceShop, "shop")
	},
		"projects:\n  - id: checkout\n    name: Checkout\n    space: payments\n")
	if e.bootDeclaredErr != nil {
		t.Fatalf("the boot application refused: %v", e.bootDeclaredErr)
	}
	// The hand-made move: the admin route moves checkout to shop.
	st, _, body := e.admin("POST", "/api/v1/admin/spaces/"+declaredSpaceShop+"/projects/checkout", nil)
	if st != http.StatusOK {
		t.Fatalf("the hand-made move = %d: %v", st, body)
	}
	// An UNRELATED file changes: the reload applies nothing — the
	// hand-made move stands.
	writeTestConfig(t, dir, "auth:\n  mode: keys\n  admin_token: "+adminToken+"\nlimits:\n  max_body_mb: 13\n")
	if _, err := mgr.Reload(); err != nil {
		t.Fatalf("the unrelated reload refused: %v", err)
	}
	if _, _, sp := declaredRow(t, e.dbh, "checkout"); sp != declaredSpaceShop {
		t.Fatalf("the hand-made move did not stand: space = %v", sp)
	}
	// The declarations CHANGE (a second entry joins, checkout still
	// payments): the set differs from the last application — the
	// application RUNS, and the whole-law writes checkout back to the
	// declaration (the file wins over the hand-made drift).
	declaredWrite(t, dir, "projects:\n  - id: checkout\n    name: Checkout\n    space: payments\n  - id: second-row\n    name: Second Row\n")
	if _, err := mgr.Reload(); err != nil {
		t.Fatalf("the declaring reload refused: %v", err)
	}
	if _, _, sp := declaredRow(t, e.dbh, "checkout"); sp != declaredSpacePayments {
		t.Fatalf("the file did not win: space = %v", sp)
	}
	if _, _, sp := declaredRow(t, e.dbh, "second-row"); sp != nil {
		t.Fatalf("second-row = %v, want ungrouped (the changed declarations applied)", sp)
	}
}

// TestDeclaredMoveRestampsAndMoves pins P10's surface half: the
// declared move goes through the membership cores — the row's space
// moves AND the virtual project bound to the old space re-stamps at
// once (an ungroup empties a sole-member binding); the move lands in
// the standing records (the assign audit row beside the declare.update).
func TestDeclaredMoveRestampsAndMoves(t *testing.T) {
	e, mgr, dir := newDeclaredEnv(t, func(t *testing.T, d *db.DB) {
		declaredSpace(t, d, declaredSpacePayments, "payments")
		declaredSpace(t, d, declaredSpaceShop, "shop")
	},
		"projects:\n  - id: checkout\n    name: Checkout\n    space: payments\n")
	if e.bootDeclaredErr != nil {
		t.Fatalf("the boot application refused: %v", e.bootDeclaredErr)
	}
	// A virtual project whose sole member is checkout: bound to payments.
	status, _, body := e.admin("POST", "/api/v1/admin/virtual-projects",
		jsonBody(t, map[string]any{"name": "vx", "members": []string{"checkout"}}))
	if status != http.StatusCreated {
		t.Fatalf("virtual create = %d: %v", status, body)
	}
	vpid, _ := body["data"].(map[string]any)["id"].(string)
	if sid := declaredBinding(t, e, vpid); sid != declaredSpacePayments {
		t.Fatalf("binding = %q, want payments", sid)
	}

	// The declared move: checkout moves to shop (an assign move through
	// the core). The binding re-stamps to shop at once.
	declaredWrite(t, dir, "projects:\n  - id: checkout\n    name: Checkout\n    space: shop\n")
	if _, err := mgr.Reload(); err != nil {
		t.Fatalf("reload: %v", err)
	}
	if _, _, sp := declaredRow(t, e.dbh, "checkout"); sp != declaredSpaceShop {
		t.Fatalf("checkout space = %v, want shop", sp)
	}
	if sid := declaredBinding(t, e, vpid); sid != declaredSpaceShop {
		t.Fatalf("binding after the move = %q, want shop (M10: the restamp separated)", sid)
	}
	if n := declaredAuditCountTarget(t, e.dbh, "space.project.assign", "space:"+declaredSpaceShop+":checkout"); n != 1 {
		t.Fatalf("assign audit rows = %d, want 1", n)
	}

	// The ungroup move: the declaration drops the space — the binding
	// empties at once (the sole member left every space).
	declaredWrite(t, dir, "projects:\n  - id: checkout\n    name: Checkout\n")
	if _, err := mgr.Reload(); err != nil {
		t.Fatalf("reload 2: %v", err)
	}
	if _, _, sp := declaredRow(t, e.dbh, "checkout"); sp != nil {
		t.Fatalf("checkout space = %v, want ungrouped", sp)
	}
	if sid := declaredBinding(t, e, vpid); sid != "" {
		t.Fatalf("binding after the ungroup = %q, want empty", sid)
	}
}

// declaredBinding reads the virtual project's stamped space id off the
// admin read (absent/empty = unbound).
func declaredBinding(t *testing.T, e *authEnv, id string) string {
	t.Helper()
	st, _, body := e.admin("GET", "/api/v1/admin/virtual-projects/"+id, nil)
	if st != http.StatusOK {
		t.Fatalf("virtual get = %d: %v", st, body)
	}
	data, _ := body["data"].(map[string]any)
	sid, _ := data["spaceId"].(string)
	return sid
}

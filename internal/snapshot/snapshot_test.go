// State-snapshot tests (openspec add-state-snapshots): secret exclusion,
// size caps, full DB round-trip (populate → export → fresh DB → import →
// state equal, plus idempotent re-import), the v1→vN transformer chain,
// debounce coalescing, and the store's version chain.
package snapshot_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/snapshot"
	"github.com/burgdev/testorama/internal/storage"
)

func openDB(t *testing.T) *db.DB {
	t.Helper()
	d, err := db.Open(context.Background(), "sqlite://"+filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := d.Migrate(context.Background()); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return d
}

func exec(t *testing.T, d *db.DB, query string, args ...any) {
	t.Helper()
	if _, err := d.Write.ExecContext(context.Background(), d.Rebind(query), args...); err != nil {
		t.Fatalf("exec %q: %v", query, err)
	}
}

// seedProject inserts a project + one test case (the FK root for links
// and mutes).
func seedProject(t *testing.T, d *db.DB, project string) {
	t.Helper()
	exec(t, d, `INSERT INTO projects (id, name, description, created_at) VALUES (?, 'P', '', 1000)`, project)
	seedCase(t, d, project, "case-1")
}

func seedCase(t *testing.T, d *db.DB, project, caseID string) {
	t.Helper()
	exec(t, d, `INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
		VALUES (?, ?, ?, 'full-name-hash', ?, ?, '', 1000)`,
		caseID, project, "sk-"+caseID, "Full."+caseID, caseID)
}

// populate fills every section with recognizable, round-trippable data.
func populate(t *testing.T, d *db.DB, project string) {
	t.Helper()
	seedProject(t, d, project)
	exec(t, d, `INSERT INTO settings (name, value, secret, updated_at, updated_by) VALUES ('ui.theme', 'dark', 0, 4242, 'admin')`)
	exec(t, d, `INSERT INTO settings (name, value, secret, updated_at, updated_by) VALUES ('auth.admin_token', 'sha256-hashed-secret-value', 1, 4243, 'admin')`)
	exec(t, d, `INSERT INTO case_window_config (project_id, window_testruns, window_days) VALUES (?, 12, 7)`, project)
	fixedAt := int64(9001)
	exec(t, d, `INSERT INTO defects (id, project_id, title, state, category, created_by, created_at, updated_at,
			fingerprint, message, fixed_at, verified_at, occurrences, last_occurrence_at)
		VALUES (?, ?, 'Login broken', 'fixed', 'product', 'alice', 100, 200, 'fp-1', 'boom', ?, NULL, 3, 250)`,
		"def-1", project, fixedAt)
	exec(t, d, `INSERT INTO defects (id, project_id, title, state, category, created_by, created_at, updated_at)
		VALUES (?, ?, 'Search flaky', 'known', 'test', 'bob', 110, 210)`, "def-2", project)
	exec(t, d, `INSERT INTO defect_links (defect_id, case_id, created_at) VALUES ('def-1', 'case-1', 300)`)
	exec(t, d, `INSERT INTO defect_scopes (id, defect_id, scope_type, scope_value) VALUES ('sc-1', 'def-1', 'label', 'smoke')`)
	until := int64(9999999)
	exec(t, d, `INSERT INTO mutes (id, project_id, case_id, scope, reason, until, defect_id, created_by, created_at)
		VALUES ('mute-1', ?, 'case-1', '', 'known flake', ?, 'def-2', 'bob', 400)`, project, until)
	exec(t, d, `INSERT INTO mutes (id, project_id, case_id, scope, reason, until, defect_id, created_by, created_at)
		VALUES ('mute-2', ?, 'case-1', 'env:ci', '', NULL, '', 'alice', 401)`, project)
	exec(t, d, `INSERT INTO saved_filters (id, project_id, name, filter, description, favorite, created_at, updated_at)
		VALUES ('f-1', ?, 'red', 'status=failed', 'failing', 1, 500, 501)`, project)
	exec(t, d, `INSERT INTO plugin_state (plugin, key, value, updated_at) VALUES ('jira', 'board', 'X', 600)`)
	exec(t, d, `INSERT INTO template_vars (name, value, description, updated_at, updated_by)
		VALUES ('gitlab_host', 'https://git.example', 'self-hosted', 700, 'admin')`)
	exec(t, d, `INSERT INTO template_vars (name, value, description, updated_at, updated_by)
		VALUES ('max_depth', '3', '', 701, 'ci-bot')`)
	exec(t, d, `INSERT INTO link_templates (name, scope, label, icon, url_template, condition, description, sort_order, enabled)
		VALUES ('commit', 'run', 'Commit', 'git', 'https://git.example/-/commit/{props.git_hash?}', 'group==p1', '', 10, 1)`)
	exec(t, d, `INSERT INTO link_templates (name, scope, label, icon, url_template, condition, description, sort_order, enabled)
		VALUES ('off', 'run', NULL, NULL, 'https://x.example/disabled', NULL, 'switched off', 20, 0)`)
}

func serialize(t *testing.T, ser *snapshot.Serializer, project string) *snapshot.Snapshot {
	t.Helper()
	snap, err := ser.Serialize(context.Background(), project)
	if err != nil {
		t.Fatalf("serialize: %v", err)
	}
	return snap
}

func TestSerializeExcludesSecrets(t *testing.T) {
	t.Parallel()
	d := openDB(t)
	populate(t, d, "p1")
	// Secret-shaped rows across every EXCLUDED table: keys are hashed
	// secrets, users/sessions are re-provisioned after a restore.
	exec(t, d, `INSERT INTO api_keys (id, name, key_hash, prefix, projects, scopes, pinned_api_version, created_by, created_at)
		VALUES ('key-1', 'ci', 'hash-of-tor_secret_token_value', 'tor_sec', '[]', '["*:*"]', '', 'admin', 1)`)
	exec(t, d, `INSERT INTO users (id, login, display_name, email, password_hash, disabled, created_at)
		VALUES ('u-1', 'alice', 'Alice', 'a@x.io', 'bcrypt-user-password-hash', 0, 1)`)
	exec(t, d, `INSERT INTO sessions (id, user_id, csrf, created_at, expires_at)
		VALUES ('sess-secret-1', 'u-1', 'csrf-token-xyz', 1, 2)`)

	snap := serialize(t, snapshot.NewSerializer(d, snapshot.SerializerOptions{}), "p1")
	body, err := json.Marshal(snap)
	if err != nil {
		t.Fatal(err)
	}
	// The settings section carries ONLY the non-secret row.
	if got := snap.Sections.Settings.Rows; len(got) != 1 || got[0].Name != "ui.theme" {
		t.Fatalf("settings section = %+v, want only ui.theme", got)
	}
	// And the whole document never mentions the excluded planes — by
	// construction (readers never query them) and pinned byte-wise here.
	for _, secret := range []string{
		"sha256-hashed-secret-value", "auth.admin_token",
		"hash-of-tor_secret_token_value", "tor_secret_token_value",
		"bcrypt-user-password-hash", "csrf-token-xyz", "sess-secret-1",
		"api_keys", "sessions", "users", "key-1", "u-1",
	} {
		if bytes.Contains(body, []byte(secret)) {
			t.Errorf("serialized snapshot leaks %q", secret)
		}
	}
}

func TestSizeCapsExplicitTruncationError(t *testing.T) {
	t.Parallel()
	d := openDB(t)
	seedProject(t, d, "p1")
	for i := 0; i < 3; i++ {
		exec(t, d, `INSERT INTO saved_filters (id, project_id, name, filter, description, favorite, created_at, updated_at)
			VALUES (?, 'p1', ?, 'status=failed', '', 0, 500, 501)`, fmt.Sprintf("f-%d", i), fmt.Sprintf("f%d", i))
	}
	ser := snapshot.NewSerializer(d, snapshot.SerializerOptions{MaxFilters: 2, MaxDefects: 2})
	_, err := ser.Serialize(context.Background(), "p1")
	var tooLarge *snapshot.ErrTooLarge
	if !errors.As(err, &tooLarge) || tooLarge.Section != "filters" || tooLarge.Count != 3 || tooLarge.Cap != 2 {
		t.Fatalf("want filters ErrTooLarge{3,2}, got %v", err)
	}
	// Same guard on defects.
	exec(t, d, `DELETE FROM saved_filters WHERE id = 'f-2'`)
	for i := 0; i < 3; i++ {
		exec(t, d, `INSERT INTO defects (id, project_id, title, state, category, created_by, created_at, updated_at)
			VALUES (?, 'p1', 'd', 'new', 'product', '', 1, 1)`, fmt.Sprintf("d-%d", i))
	}
	_, err = ser.Serialize(context.Background(), "p1")
	if !errors.As(err, &tooLarge) || tooLarge.Section != "defects" {
		t.Fatalf("want defects ErrTooLarge, got %v", err)
	}
}

func TestRoundTripFreshDB(t *testing.T) {
	t.Parallel()
	d := openDB(t)
	populate(t, d, "p1")
	snap := serialize(t, snapshot.NewSerializer(d, snapshot.SerializerOptions{}), "p1")
	body, err := json.Marshal(snap)
	if err != nil {
		t.Fatal(err)
	}

	// WIPE: a brand-new database (fresh file + migrations), the documented
	// disaster surface. Import auto-creates the project row; links/mutes
	// for the missing case are skipped + counted, then healed below.
	// (The round-trip authorizes every section — the authorization DENIAL
	// has its own adversarial suite, import_security_test.go.)
	allowGlobals := func(string) bool { return true }
	fresh := openDB(t)
	im := snapshot.NewImporter(fresh, snapshot.ImporterOptions{AllowProjectCreate: true, GlobalAuth: allowGlobals})
	sum, err := im.Import(context.Background(), "p1", body)
	if err != nil {
		t.Fatalf("import into fresh db: %v", err)
	}
	if sum.Counts["settings"] != 1 || sum.Counts["defects"] != 2 ||
		sum.Counts["filters"] != 1 || sum.Counts["plugin_state"] != 1 ||
		sum.Counts["template_vars"] != 2 || sum.Counts["link_templates"] != 2 ||
		sum.Counts["windows"] != 1 {
		t.Fatalf("import counts wrong: %+v", sum.Counts)
	}
	if sum.Counts["links_skipped_no_case"] != 1 || sum.Counts["mutes_skipped_no_case"] != 2 {
		t.Fatalf("fresh-db skip counts wrong: %+v", sum.Counts)
	}

	// Re-ingest lane of the restore path: the case rows come back, and a
	// re-import (idempotent upsert) heals the skipped rows.
	seedCase(t, fresh, "p1", "case-1")
	sum2, err := im.Import(context.Background(), "p1", body)
	if err != nil {
		t.Fatalf("re-import: %v", err)
	}
	if sum2.Counts["links"] != 1 || sum2.Counts["mutes"] != 2 {
		t.Fatalf("heal counts wrong: %+v", sum2.Counts)
	}

	// State equality: re-serialize the restored DB and diff the sections.
	again := serialize(t, snapshot.NewSerializer(fresh, snapshot.SerializerOptions{}), "p1")
	if !reflect.DeepEqual(snap.Sections, again.Sections) {
		a, _ := json.Marshal(snap.Sections)
		b, _ := json.Marshal(again.Sections)
		t.Fatalf("state differs after round-trip:\n--- have\n%s\n--- want\n%s", b, a)
	}
	if snapshot.ContentHash(snap.Sections) != snapshot.ContentHash(again.Sections) {
		t.Fatal("content hash differs after round-trip")
	}
}

// TestConfigSectionsRoundTrip pins the two config-plane sections
// (template vars + API-managed link templates) specifically, including
// the disabled link row and a same-count link edit moving the cheap
// fingerprint (link_templates has no updated_at — its fingerprint is a
// content hash, not a count).
func TestConfigSectionsRoundTrip(t *testing.T) {
	t.Parallel()
	d := openDB(t)
	populate(t, d, "p1")
	ser := snapshot.NewSerializer(d, snapshot.SerializerOptions{})
	snap := serialize(t, ser, "p1")

	vars := snap.Sections.TemplateVars.Vars
	if len(vars) != 2 || vars[0].Name != "gitlab_host" || vars[0].Value != "https://git.example" ||
		vars[0].Description != "self-hosted" || vars[0].UpdatedBy != "admin" {
		t.Fatalf("template_vars section = %+v", vars)
	}
	links := snap.Sections.LinkTemplates.Links
	if len(links) != 2 || links[0].Name != "commit" || links[0].Enabled != true ||
		links[0].Condition != "group==p1" || links[0].SortOrder != 10 {
		t.Fatalf("link_templates section = %+v", links)
	}
	if links[1].Name != "off" || links[1].Enabled != false || links[1].Label != "" ||
		links[1].Description != "switched off" {
		t.Fatalf("disabled link must round-trip its shape: %+v", links[1])
	}

	body, err := json.Marshal(snap)
	if err != nil {
		t.Fatal(err)
	}
	fresh := openDB(t)
	im := snapshot.NewImporter(fresh, snapshot.ImporterOptions{AllowProjectCreate: true, GlobalAuth: func(string) bool { return true }})
	if _, err := im.Import(context.Background(), "p1", body); err != nil {
		t.Fatalf("import: %v", err)
	}
	again := serialize(t, snapshot.NewSerializer(fresh, snapshot.SerializerOptions{}), "p1")
	if !reflect.DeepEqual(snap.Sections.TemplateVars, again.Sections.TemplateVars) ||
		!reflect.DeepEqual(snap.Sections.LinkTemplates, again.Sections.LinkTemplates) {
		t.Fatalf("config sections differ after round-trip:\n%+v\n%+v",
			snap.Sections.TemplateVars, again.Sections.TemplateVars)
	}

	// A same-count link edit (url change) must still move the fingerprint.
	fp0, err := ser.CheapFingerprint(context.Background(), "p1")
	if err != nil {
		t.Fatal(err)
	}
	exec(t, d, `UPDATE link_templates SET url_template = 'https://git.example/other' WHERE name = 'commit'`)
	exec(t, d, `UPDATE template_vars SET value = '4' WHERE name = 'max_depth'`)
	fp1, err := ser.CheapFingerprint(context.Background(), "p1")
	if err != nil {
		t.Fatal(err)
	}
	if fp0 == fp1 {
		t.Fatal("same-count config edits must move the cheap fingerprint")
	}
}

func TestTransformerChain(t *testing.T) {
	t.Parallel()
	d := openDB(t)
	seedProject(t, d, "p1")
	// A v1-era document whose plugin section was named "plugins".
	fixture := map[string]any{
		"kind":           snapshot.Kind,
		"schema_version": 1,
		"project":        "p1",
		"created_at":     123,
		"sections": map[string]any{
			"settings": map[string]any{"rows": []any{}},
			"patterns": map[string]any{"rules": []any{}},
			"windows":  map[string]any{"set": false},
			"defects":  map[string]any{"defects": []any{}, "links": []any{}, "scopes": []any{}},
			"mutes":    map[string]any{"mutes": []any{}},
			"filters":  map[string]any{"filters": []any{}},
			"plugins":  map[string]any{"entries": []any{map[string]any{"plugin": "jira", "key": "board", "value": "X", "updated_at": 9}}},
		},
	}
	body, _ := json.Marshal(fixture)
	rename := func(raw map[string]any) error { // v1 → v2: plugins → plugin_state
		sec, _ := raw["sections"].(map[string]any)
		if sec == nil {
			return errors.New("no sections")
		}
		if p, ok := sec["plugins"]; ok {
			delete(sec, "plugins")
			sec["plugin_state"] = p
		}
		raw["schema_version"] = float64(2)
		return nil
	}

	// Binary at v2: the v1→v2 transformer runs, import succeeds.
	im2 := snapshot.NewImporter(d, snapshot.ImporterOptions{Transformers: []snapshot.Transformer{rename}, Current: 2,
		GlobalAuth: func(string) bool { return true }})
	sum, err := im2.Import(context.Background(), "p1", body)
	if err != nil {
		t.Fatalf("v1 import through v2 chain: %v", err)
	}
	if !reflect.DeepEqual(sum.Transformed, []int{2}) || sum.SchemaVersion != 2 {
		t.Fatalf("transform bookkeeping wrong: %+v", sum)
	}
	var board string
	if err := d.Read.QueryRowContext(context.Background(),
		d.Rebind(`SELECT value FROM plugin_state WHERE plugin = 'jira' AND key = 'board'`)).Scan(&board); err != nil || board != "X" {
		t.Fatalf("transformed plugin_state not imported (board=%q err=%v)", board, err)
	}

	// Future version: hard error, never best-effort.
	future := map[string]any{"kind": snapshot.Kind, "schema_version": 3, "project": "p1", "sections": map[string]any{}}
	fb, _ := json.Marshal(future)
	if _, err := im2.Import(context.Background(), "p1", fb); !errors.Is(err, snapshot.ErrFutureVersion) {
		t.Fatalf("future version: want ErrFutureVersion, got %v", err)
	}

	// Chain gap: binary at v3 with only one transformer installed.
	im3 := snapshot.NewImporter(d, snapshot.ImporterOptions{Transformers: []snapshot.Transformer{rename}, Current: 3})
	var missing *snapshot.ErrMissingTransformer
	if _, err := im3.Import(context.Background(), "p1", body); !errors.As(err, &missing) || missing.From != 2 {
		t.Fatalf("chain gap: want ErrMissingTransformer{From:2}, got %v", err)
	}

	// Wrong kind and project mismatch are hard errors too.
	bad, _ := json.Marshal(map[string]any{"kind": "other", "schema_version": 2, "sections": map[string]any{}})
	if _, err := im2.Import(context.Background(), "p1", bad); !errors.Is(err, snapshot.ErrBadKind) {
		t.Fatalf("bad kind: got %v", err)
	}
	pm, _ := json.Marshal(map[string]any{"kind": snapshot.Kind, "schema_version": 2, "project": "other", "sections": map[string]any{}})
	if _, err := im2.Import(context.Background(), "p1", pm); !errors.Is(err, snapshot.ErrProjectMismatch) {
		t.Fatalf("project mismatch: got %v", err)
	}
}

func TestDebouncerCoalescing(t *testing.T) {
	t.Parallel()
	d := openDB(t)
	populate(t, d, "p1")
	fs := mustFS(t)
	store := snapshot.NewStore(fs)
	ser := snapshot.NewSerializer(d, snapshot.SerializerOptions{Now: func() time.Time { return now0 }})
	now := now0
	deb := snapshot.NewDebouncer(ser, store, 30*time.Second, func() time.Time { return now })
	ctx := context.Background()

	// t=0: first sight of the dirty state arms the window, no write.
	tick(t, deb, ctx, 0)
	// Burst of further mutations inside the window: every tick re-arms —
	// the burst coalesces into ONE eventual version.
	for i, dt := range []time.Duration{5 * time.Second, 12 * time.Second, 20 * time.Second} {
		now = now0.Add(dt)
		exec(t, d, `UPDATE saved_filters SET favorite = ? WHERE id = 'f-1'`, i%2 == 0)
		tick(t, deb, ctx, 0)
	}
	// Quiet for 35s since the LAST mutation: the write fires.
	now = now0.Add(55 * time.Second)
	tick(t, deb, ctx, 1)
	// Further quiet ticks spend no version: the content hash in the
	// pointer matches, so the re-armed state disarms without writing.
	now = now0.Add(200 * time.Second)
	tick(t, deb, ctx, 0)
	now = now0.Add(300 * time.Second)
	tick(t, deb, ctx, 0)

	// Exactly one version object + pointer at v1.
	p, err := store.Pointer(ctx, "p1")
	if err != nil || p == nil || p.Version != 1 {
		t.Fatalf("pointer = %+v err=%v, want version 1", p, err)
	}
	objs, err := fs.List(ctx, "meta/p1/")
	if err != nil || len(objs) != 2 { // state-v1.json + state-latest.json
		t.Fatalf("meta objects = %v err=%v, want exactly the v1 snapshot + pointer", objs, err)
	}

	// A real state change settles into v2 — the chain keeps growing.
	exec(t, d, `INSERT INTO settings (name, value, secret, updated_at, updated_by) VALUES ('x.y', '1', 0, 1, '')`)
	now = now0.Add(400 * time.Second)
	tick(t, deb, ctx, 0) // arm
	now = now0.Add(500 * time.Second)
	tick(t, deb, ctx, 1) // settle → v2
	p, _ = store.Pointer(ctx, "p1")
	if p == nil || p.Version != 2 {
		t.Fatalf("pointer after second burst = %+v, want version 2", p)
	}
}

var now0 = time.UnixMilli(1_700_000_000_000)

func tick(t *testing.T, deb *snapshot.Debouncer, ctx context.Context, wantWritten int) {
	t.Helper()
	sum, err := deb.Tick(ctx)
	if err != nil {
		t.Fatalf("tick: %v (summary %v)", err, sum)
	}
	if got := sum["written"].(int); got != wantWritten {
		t.Fatalf("tick wrote %d snapshots, want %d (summary %v)", got, wantWritten, sum)
	}
}

func TestStoreVersionChainDistinct(t *testing.T) {
	t.Parallel()
	fs := mustFS(t)
	store := snapshot.NewStore(fs)
	ctx := context.Background()
	base := func(n int) *snapshot.Snapshot {
		s := &snapshot.Snapshot{Kind: snapshot.Kind, SchemaVersion: 1, Project: "p1", CreatedAt: int64(n)}
		s.Sections.Settings.Rows = []snapshot.SettingRow{{Name: fmt.Sprintf("k%d", n), Value: "v"}}
		return s
	}
	v1, _, err := store.Write(ctx, "p1", base(1))
	if err != nil || v1 != 1 {
		t.Fatalf("write 1: v=%d err=%v", v1, err)
	}
	// Concurrent writes through one store allocate distinct versions
	// (in-process mutex; cross-process the job lease owns the lane).
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			if _, _, err := store.Write(ctx, "p1", base(n)); err != nil {
				t.Errorf("concurrent write: %v", err)
			}
		}(i + 2)
	}
	wg.Wait()
	p, err := store.Pointer(ctx, "p1")
	if err != nil || p == nil || p.Version != 5 {
		t.Fatalf("pointer = %+v err=%v, want version 5", p, err)
	}
	objs, err := fs.List(ctx, "meta/p1/")
	if err != nil || len(objs) != 6 { // v1..v5 + pointer
		t.Fatalf("meta objects = %v err=%v, want 6", objs, err)
	}
	if _, _, err := store.ReadVersion(ctx, "p1", 3); err != nil {
		t.Fatalf("read v3: %v", err)
	}
	if _, _, err := store.ReadVersion(ctx, "p1", 99); err == nil {
		t.Fatal("read v99: want error")
	}
	if _, _, _, err := store.ReadLatest(ctx, "p1"); err != nil {
		t.Fatalf("read latest: %v", err)
	}
}

func mustFS(t *testing.T) *storage.FS {
	t.Helper()
	st, err := storage.NewFS(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return st
}

// TestSerializeBoundaryGatesSections (add-user-management slice 3,
// review fix): a per-principal export is a VIEW — the case/run-derived
// sections (defects + links + scopes, mutes, tracker issues) ship only
// rows the boundary admits; config-plane sections stay whole. A case is
// visible iff it appears in a visible run; a defect rides the triage
// plane's tie (an occurrence in a visible run, or a linked case in one).
func TestSerializeBoundaryGatesSections(t *testing.T) {
	t.Parallel()
	d := openDB(t)
	exec(t, d, `INSERT INTO projects (id, name, description, created_at) VALUES ('p', 'P', '', 1000)`)
	// Two runs; the boundary admits run-vis only. Cases appear via results.
	for _, run := range []string{"run-vis", "run-inv"} {
		exec(t, d, `INSERT INTO testruns (id, project_id, lifecycle, created_at) VALUES (?, 'p', 'finished', 1000)`, run)
	}
	for _, pair := range []struct{ run, caseID string }{{"run-vis", "case-vis"}, {"run-inv", "case-inv"}} {
		exec(t, d, `INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
			VALUES (?, 'p', ?, 'full-name-hash', ?, ?, ?, 1000)`, pair.caseID, "sk-"+pair.caseID, pair.caseID, pair.caseID, pair.run)
		exec(t, d, `INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, name, full_name, created_at)
			VALUES (abs(random()), ?, ?, 'p', ?, 'f.json', 1, 'failed', ?, ?, 1000)`,
			"res-"+pair.caseID, pair.run, pair.caseID, pair.caseID, pair.caseID)
	}
	// Defects: tied to visible case / invisible case / untied.
	exec(t, d, `INSERT INTO defects (id, project_id, title, state, category, created_by, created_at, updated_at)
		VALUES ('d-vis', 'p', 'vis', 'new', 'product', 'a', 1, 1)`)
	exec(t, d, `INSERT INTO defects (id, project_id, title, state, category, created_by, created_at, updated_at)
		VALUES ('d-inv', 'p', 'inv', 'new', 'product', 'a', 2, 2)`)
	exec(t, d, `INSERT INTO defect_links (defect_id, case_id, created_at) VALUES ('d-vis', 'case-vis', 10)`)
	exec(t, d, `INSERT INTO defect_links (defect_id, case_id, created_at) VALUES ('d-inv', 'case-inv', 11)`)
	exec(t, d, `INSERT INTO defect_scopes (id, defect_id, scope_type, scope_value) VALUES ('sc-vis', 'd-vis', 'label', 'x')`)
	exec(t, d, `INSERT INTO defect_scopes (id, defect_id, scope_type, scope_value) VALUES ('sc-inv', 'd-inv', 'label', 'y')`)
	exec(t, d, `INSERT INTO mutes (id, project_id, case_id, scope, reason, created_by, created_at)
		VALUES ('m-vis', 'p', 'case-vis', '', 'vis mute', 'a', 1)`)
	exec(t, d, `INSERT INTO mutes (id, project_id, case_id, scope, reason, created_by, created_at)
		VALUES ('m-inv', 'p', 'case-inv', '', 'inv mute', 'a', 1)`)
	exec(t, d, `INSERT INTO tracker_issues (id, project_id, tracker, defect_id, issue_key, created_at, updated_at)
		VALUES ('ti-vis', 'p', 'gh', 'd-vis', 'K-1', 1, 1)`)
	exec(t, d, `INSERT INTO tracker_issues (id, project_id, tracker, defect_id, issue_key, created_at, updated_at)
		VALUES ('ti-inv', 'p', 'gh', 'd-inv', 'K-2', 1, 1)`)
	exec(t, d, `INSERT INTO settings (name, value, secret, updated_at, updated_by) VALUES ('ui.theme', 'dark', 0, 1, 'a')`)

	bounded := snapshot.NewSerializer(d, snapshot.SerializerOptions{
		Standing: func(context.Context, string) (*snapshot.Boundary, error) {
			return &snapshot.Boundary{RunFrag: "(l.id = ?)", Args: []any{"run-vis"}}, nil
		}})
	snap, err := bounded.Serialize(context.Background(), "p")
	if err != nil {
		t.Fatalf("bounded serialize: %v", err)
	}
	if ids := defectIDs(snap); len(ids) != 1 || ids[0] != "d-vis" {
		t.Fatalf("bounded defects: %v", ids)
	}
	for _, l := range snap.Sections.Defects.Links {
		if l.CaseID != "case-vis" || l.DefectID != "d-vis" {
			t.Fatalf("bounded link leaked: %+v", l)
		}
	}
	if len(snap.Sections.Defects.Links) != 1 || len(snap.Sections.Defects.Scopes) != 1 ||
		snap.Sections.Defects.Scopes[0].ID != "sc-vis" {
		t.Fatalf("bounded links/scopes: %+v %+v", snap.Sections.Defects.Links, snap.Sections.Defects.Scopes)
	}
	for _, m := range snap.Sections.Mutes.Mutes {
		if m.CaseID != "case-vis" {
			t.Fatalf("bounded mute leaked: %+v", m)
		}
	}
	if len(snap.Sections.Mutes.Mutes) != 1 {
		t.Fatalf("bounded mutes: %+v", snap.Sections.Mutes.Mutes)
	}
	if len(snap.Sections.TrackerIssues.Issues) != 1 || snap.Sections.TrackerIssues.Issues[0].DefectID != "d-vis" {
		t.Fatalf("bounded tracker issues: %+v", snap.Sections.TrackerIssues.Issues)
	}
	if len(snap.Sections.Settings.Rows) != 1 {
		t.Fatalf("config-plane section must stay whole: %+v", snap.Sections.Settings.Rows)
	}

	// The unrestricted export (the debounced job's shape) carries everything.
	full := snapshot.NewSerializer(d, snapshot.SerializerOptions{})
	fsnap, err := full.Serialize(context.Background(), "p")
	if err != nil {
		t.Fatalf("full serialize: %v", err)
	}
	if ids := defectIDs(fsnap); len(ids) != 2 {
		t.Fatalf("full defects: %v", ids)
	}
	if len(fsnap.Sections.Mutes.Mutes) != 2 || len(fsnap.Sections.TrackerIssues.Issues) != 2 {
		t.Fatalf("full mutes/tracker issues: %+v", fsnap.Sections)
	}

	// A boundary resolution failure refuses the export (fail closed).
	broken := snapshot.NewSerializer(d, snapshot.SerializerOptions{
		Standing: func(context.Context, string) (*snapshot.Boundary, error) {
			return nil, errors.New("auth store down")
		}})
	if _, err := broken.Serialize(context.Background(), "p"); err == nil {
		t.Fatal("broken boundary must refuse the export")
	}
}

func defectIDs(s *snapshot.Snapshot) []string {
	out := make([]string, 0, len(s.Sections.Defects.Defects))
	for _, d := range s.Sections.Defects.Defects {
		out = append(out, d.ID)
	}
	return out
}

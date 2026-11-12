package server_test

// it_prefill_isolation_test.go — the run-4 MED regression
// (prefill-testrun-param-cross-project-run-disclosure): the explicit
// ?testrun= on the prefill route is caller-supplied and must be bound to
// the route's project — a foreign run renders the SAME minimal shape as a
// nonexistent one (byte-identical response, no existence oracle), while
// the own project's run still renders its title/external_ref/properties.

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
)

func TestPrefillTestRunParamProjectBound(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	yaml := `
- name: probe
  scope: test
  url: https://tracker.example/new
  title: "run {testrun.title} ref {testrun.external_ref}"
  body: "case {test.name} secret={props.secret}"
`
	if err := os.WriteFile(filepath.Join(dir, "links.yaml"), []byte(yaml), 0o644); err != nil {
		t.Fatal(err)
	}
	e := newAuthEnv(t, func(cfg *config.Config) { cfg.ConfigDir = dir })
	ctx := context.Background()
	must := func(q string, args ...any) {
		t.Helper()
		if _, err := e.dbh.Write.ExecContext(ctx, e.dbh.Rebind(q), args...); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now().UnixMilli()
	must(`INSERT INTO projects (id, name, created_at) VALUES ('proj-a','proj-a',?), ('proj-b','proj-b',?)`, now, now)
	// The caller's own case in proj-a (with a latest result on the own run).
	must(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, name, full_name, first_seen_at)
		VALUES ('case-a', 'proj-a', 'sk-a', 'history-id', 'OwnCase', 'pkg.OwnCase', ?)`, now)
	must(`INSERT INTO testruns (id, project_id, external_ref, title, lifecycle, created_at)
		VALUES ('run-a1', 'proj-a', 'OWN-REF-1', 'OWN-TITLE-1', 'finished', ?)`, now)
	must(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, is_latest, created_at)
		VALUES (abs(random()), 'res-a', 'run-a1', 'proj-a', 'case-a', 'x.json', 1, 'failed', 1, ?)`, now)
	must(`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES ('run-a1', 'secret', 'OWN-PROP', 'api')`)
	// The foreign run in proj-b carrying the secrets the caller must never see.
	must(`INSERT INTO testruns (id, project_id, external_ref, title, lifecycle, created_at)
		VALUES ('run-b9', 'proj-b', 'FOREIGN-EXTREF-42', 'FOREIGN-TITLE-secret-sprint', 'finished', ?)`, now)
	must(`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES ('run-b9', 'secret', 'FOREIGN-PROP-hush', 'api')`)

	// A proj-a-only read:* key (the audit's attacker: lowest-trust viewer).
	_, _, out := e.call("POST", "/api/v1/admin/keys", adminToken,
		jsonBody(t, map[string]any{"name": "pf", "scopes": []string{"read:*"}, "projects": []string{"proj-a"}}), nil)
	viewerTok, _ := out["token"].(string)
	if viewerTok == "" {
		t.Fatalf("key mint: %v", out)
	}

	prefill := func(run string) (int, []byte) {
		return e.rawCall(t, "GET", "/api/v1/projects/proj-a/testcases/case-a/prefill?template=probe&testrun="+run, viewerTok, "")
	}

	// Positive control: the OWN project's run renders its title/ref/prop.
	status, own := prefill("run-a1")
	if status != 200 {
		t.Fatalf("own prefill = %d: %s", status, own)
	}
	for _, want := range []string{"OWN-TITLE-1", "OWN-REF-1", "OWN-PROP"} {
		if !strings.Contains(string(own), want) {
			t.Fatalf("own prefill missing %s: %s", want, own)
		}
	}

	// The attack: a foreign project's run id must NOT render foreign
	// metadata — and must answer BYTE-identically to a nonexistent run
	// (no existence oracle).
	status, foreign := prefill("run-b9")
	if status != 200 {
		t.Fatalf("foreign prefill = %d: %s", status, foreign)
	}
	for _, leak := range []string{"FOREIGN-TITLE", "FOREIGN-EXTREF", "FOREIGN-PROP", "secret-sprint", "hush"} {
		if strings.Contains(string(foreign), leak) {
			t.Fatalf("cross-project leak: foreign run data %q rendered: %s", leak, foreign)
		}
	}
	_, missing := prefill("run-does-not-exist")
	if string(foreign) != string(missing) {
		t.Fatalf("foreign vs nonexistent prefill differ:\nforeign:  %s\nmissing:  %s", foreign, missing)
	}

	// A HIDDEN own-project run keeps today's minimal shape too.
	must(`UPDATE testruns SET hidden = 1 WHERE id = 'run-a1'`)
	_, hidden := prefill("run-a1")
	if string(hidden) != string(missing) {
		t.Fatalf("hidden own run vs nonexistent differ:\nhidden:   %s\nmissing:  %s", hidden, missing)
	}
}

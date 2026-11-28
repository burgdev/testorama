package triage

// plugin_identity_jspin_test.go — THE JS BRANCH PIN (openspec
// add-detector-plugin-protocol, design section 10: THE ONE NAMED
// EXCEPTION). The read path's plugin branch in asyncIdentityFor
// (jsdetector.go) may change; the JS branch above it stays
// BYTE-IDENTICAL and is pinned twice: by behavior (a seeded JS row's
// identity — ids and generations — through the resolver and through the
// gen-aware read, before and after the plugin branch's fix) and by
// source (the branch's exact text).

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

// jsBranchGolden is the JS branch of asyncIdentityFor, verbatim. Any
// edit to it — even whitespace — fails the pin.
const jsBranchGolden = `	if name, ok := parseJSType(fpType); ok {
		// the table is the authority for the js family — an attached hook
		// never owns a script type (the vocabulary law reserves js:)
		scope := scopeOf(ctx, q, rebind, project)
		r, st, err := s.resolveJSTx(ctx, q, rebind, scope, project, name)
		if err != nil {
			s.fpPlaneWarn("js:"+fpType, "JS detector resolution failed — the type reads unregistered this result (matching falls back, never fails)",
				"project", project, "err", err.Error())
			return asyncIdentity{}, false
		}
		if st != jsStatusResolved {
			return asyncIdentity{}, false
		}
		return asyncIdentity{producer: r.row.id, gen: jsFactGen(r.codeHash, r.marker(s, ctx, q, rebind, project))}, true
	}
`

// TestJSIdentityBranchSourceIsByteIdentical pins the JS branch's text.
func TestJSIdentityBranchSourceIsByteIdentical(t *testing.T) {
	src := readSource(t, "jsdetector.go")
	i := strings.Index(src, "func (s *Service) asyncIdentityFor(")
	if i < 0 {
		t.Fatal("asyncIdentityFor not found in jsdetector.go")
	}
	fn := src[i:]
	j := strings.Index(fn, "\n}\n")
	if j < 0 {
		t.Fatal("asyncIdentityFor's end not found")
	}
	fn = fn[:j]
	k := strings.Index(fn, "\tif name, ok := parseJSType(fpType); ok {")
	if k < 0 {
		t.Fatal("the JS branch not found inside asyncIdentityFor")
	}
	branch := fn[k:]
	// the branch ends at its own closing brace (a line that is exactly
	// "\t}"; the inner blocks close with two tabs); whatever follows is
	// the hook branch (the named exception's home)
	end := strings.Index(branch, "\n\t}\n")
	if end < 0 {
		t.Fatal("the JS branch's closing brace not found")
	}
	branch = branch[:end+len("\n\t}\n")]
	if branch != jsBranchGolden {
		t.Fatalf("the JS branch of asyncIdentityFor must stay byte-identical (design section 10, the one named exception covers the PLUGIN branch only):\n--- have\n%s\n--- want\n%s", branch, jsBranchGolden)
	}
}

// TestJSIdentityPathPinnedBeforeAndAfter — the JS identity path's result
// for a JS type is exactly what it was: a seeded JS row (org tier, one
// active generation) resolves to (row id, c<codeHash>.e<engine>.g<marker>)
// through asyncIdentityFor, the gen-aware read finds a fact stored under
// that identity, and a marker bump moves the tag's last leg alone.
func TestJSIdentityPathPinnedBeforeAndAfter(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()
	e.ensureProjectRow(t)
	row := e.addJSDetector(t, jsOrgDefault, JSTierOrg, jsOrgDefault, "alpha")
	e.activateJS(t, jsOrgDefault, row, jsCode, "hashAlpha")
	id, ok := e.svc.asyncIdentityFor(ctx, e.d.Read, e.d.Rebind, "p1", "js:g.alpha")
	want := asyncIdentity{producer: row, gen: "chashAlpha.e" + JSEngineVersion + ".g0"}
	if !ok || id != want {
		t.Fatalf("the JS identity path: got %+v ok=%v, want %+v", id, ok, want)
	}
	// the gen-aware read finds a fact stored under exactly that identity:
	// the result row first (the fact's FK), then the store (its own tx)
	for _, q := range []struct {
		q  string
		as []any
	}{
		{`INSERT OR IGNORE INTO testruns (id, project_id, created_at) VALUES ('l1', 'p1', ?)`, []any{nowMillis()}},
		{`INSERT OR IGNORE INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_at)
		VALUES ('jpc1', 'p1', 'sk-jp1', 'history-id', 'Case.jp1', 'jp1', ?)`, []any{nowMillis()}},
		{`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, stable_key, message, created_at)
		VALUES (1, 'jp1', 'l1', 'p1', 'jpc1', 'r.json', 1, 'failed', 'sk-jp1', 'boom', ?)`, []any{nowMillis()}},
	} {
		if _, err := e.d.Write.ExecContext(ctx, q.q, q.as...); err != nil {
			t.Fatal(err)
		}
	}
	e.setPolicy(t, "p1", `{"enabled":["js:g.alpha","top","bottom"],"primary":"js:g.alpha"}`)
	n, err := e.svc.storeAsyncFacts(ctx, "p1", []ResultTypedFingerprints{{ResultID: "jp1", Facts: []TypedFingerprint{{Type: "js:g.alpha", Hash: "k"}}}},
		map[string]asyncIdentity{"js:g.alpha": id})
	if err != nil || n != 1 {
		t.Fatalf("store the JS fact under the pinned identity: n=%d err=%v", n, err)
	}
	tx2, err := e.d.Write.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	hash := e.svc.asyncStoredFactTx(ctx, tx2, "p1", "jp1", "js:g.alpha")
	_ = tx2.Rollback() // released before the next write (SQLite's single writer)
	if hash != HostHashKey("js:g.alpha", row, want.gen, "k") {
		t.Fatalf("the gen-aware read must find the fact under the JS identity: got %q", hash)
	}
	// a marker bump moves the tag's last leg alone (ids and code hash stay)
	raw, _ := json.Marshal(detectionGenMarker{Generation: 2})
	if _, err := e.d.Write.ExecContext(ctx, e.d.Rebind(`INSERT INTO settings (name, value, secret, updated_at, updated_by) VALUES (?, ?, 0, ?, ?)
		ON CONFLICT(name) DO UPDATE SET value = excluded.value`), detectionGenPrefix+"p1:"+row, string(raw), nowMillis(), ActorSystem); err != nil {
		t.Fatal(err)
	}
	id2, _ := e.svc.asyncIdentityFor(ctx, e.d.Read, e.d.Rebind, "p1", "js:g.alpha")
	if id2 != (asyncIdentity{producer: row, gen: "chashAlpha.e" + JSEngineVersion + ".g2"}) {
		t.Fatalf("a marker bump moves only the tag's last leg: got %+v", id2)
	}
}

// ensureProjectRow inserts the p1 project row (the JS read path needs it).
func (e *typedEnv) ensureProjectRow(t *testing.T) {
	t.Helper()
	if _, err := e.d.Write.ExecContext(context.Background(),
		`INSERT OR IGNORE INTO projects (id, name, created_at) VALUES ('p1', 'p1', ?)`, nowMillis()); err != nil {
		t.Fatalf("ensure project: %v", err)
	}
}

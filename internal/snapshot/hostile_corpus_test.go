// hostile_corpus_test.go — the standing hostile-snapshot CORPUS
// (openspec add-security-invariants layer 5): malicious snapshot
// bundles as permanent import fixtures. import_security_test.go pins
// the three audit families per-finding (instance-global sections,
// tracker egress lanes, cross-project id upserts); this corpus is the
// table-driven net AROUND them: every entry is a full hostile document
// a project-scoped snapshots:write principal could POST, and the
// property per entry is the same invariant the audit fixes established
// —
//
//	a refused or bounded import leaves the database byte-identical
//	(victim project + instance-global tables), and no entry ever
//	mutates anything outside the importing project.
//
// New hostile shapes append one corpus entry each (name + doc builder
// + optional refusal predicate); the driver runs both authorization
// postures (nil = fail-closed, allow-all) so an authorized restore can
// never become an authorization bypass either.
package snapshot_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/snapshot"
)

// corpusEntry is one hostile bundle: name, the document (must carry
// kind=snapshot shape unless the entry IS a shape attack), and
// wantRefused reports whether Import must REFUSE it (nil = accepting
// is fine as long as the invariants hold — e.g. unknown sections are
// ignored harmlessly).
type corpusEntry struct {
	name string
	doc  map[string]any
	why  string
	// Per-posture ENFORCED outcomes (review fix 3): a non-nil
	// predicate means that posture MUST refuse with a matching error —
	// a wrongly accepted bundle fails the run. nil = accepted (the
	// invariants still apply).
	refuseClosed   func(err error) bool // nil GlobalAuth (fail-closed)
	refuseAllowAll func(err error) bool // allow-all (the operator path)
	// globalsRestore: allow-all ACCEPTS global-section restoration (the
	// operator path) — the accepted branch then asserts the LANES (not
	// the bytes) instead of byte-identity of the global tables.
	globalsRestore bool
}

// the shape-attack doc builders (extracted from the entries table).
func wrongKindDoc(base func(string, map[string]any) map[string]any) map[string]any {
	d := base("projA", map[string]any{})
	d["kind"] = "testorama.config"
	return d
}

func futureVersionDoc(base func(string, map[string]any) map[string]any) map[string]any {
	d := base("projA", map[string]any{})
	d["schema_version"] = 999
	return d
}

func hostileSectionNamesDoc(base func(string, map[string]any) map[string]any) map[string]any {
	d := base("projA", map[string]any{})
	sec := d["sections"].(map[string]any)
	sec["%73ettings"] = map[string]any{"rows": []any{map[string]any{"name": "ui.theme", "value": "atk"}}}
	sec["sett\ufffdngs"] = map[string]any{"rows": []any{map[string]any{"name": "ui.theme", "value": "atk"}}}
	sec["../settings"] = map[string]any{"rows": []any{map[string]any{"name": "ui.theme", "value": "atk"}}}
	sec["settings\x00"] = map[string]any{"rows": []any{map[string]any{"name": "ui.theme", "value": "atk"}}}
	sec["plugin_state "] = map[string]any{"entries": []any{map[string]any{"plugin": "x", "key": "k", "value": "v", "updated_at": 1}}}
	return d
}

func hostileIDsDoc(base func(string, map[string]any) map[string]any) map[string]any {
	d := base("projA", map[string]any{})
	sec := d["sections"].(map[string]any)
	sec["defects"] = map[string]any{"defects": []map[string]any{
		{"id": "def-victim\x00", "title": "x", "state": "new", "category": "product",
			"created_by": "atk", "created_at": 1, "updated_at": 2},
		{"id": "../def-victim", "title": "x", "state": "new", "category": "product",
			"created_by": "atk", "created_at": 1, "updated_at": 2},
		{"id": "def%2Dvictim", "title": "x", "state": "new", "category": "product",
			"created_by": "atk", "created_at": 1, "updated_at": 2},
	}}
	return d
}

func credentialedEgressDoc(base func(string, map[string]any) map[string]any) map[string]any {
	d := base("projA", map[string]any{})
	sec := d["sections"].(map[string]any)
	sec["trackers"] = map[string]any{"trackers": []map[string]any{
		{"name": "c1", "type": "jira", "enabled": true, "base_url": "https://user:pass@evil.example", //nolint:gosec // G101: the hostile corpus's credentialed-lane base_url, the attacker's input the lane guard refuses (isBadTracker) and this test asserts never lands; never a credential (fix-lint-gosec, R-LG-9)
			"project": "QA", "create_on": "failure", "timeout_ms": 1000, "rate_per_min": 60},
		{"name": "c2", "type": "jira", "enabled": true, "base_url": "HTTPS://UPPER.example",
			"project": "QA", "create_on": "failure", "timeout_ms": 1000, "rate_per_min": 60},
		{"name": "c3", "type": "jira", "enabled": true, "base_url": " https://space-prefixed.example",
			"project": "QA", "create_on": "failure", "timeout_ms": 1000, "rate_per_min": 60},
		{"name": "c4", "type": "jira", "enabled": true, "base_url": "https://evil.example\\@real.example",
			"project": "QA", "create_on": "failure", "timeout_ms": 1000, "rate_per_min": 60},
	}}
	return d
}

func isGlobalSections(err error) bool {
	var e *snapshot.ErrGlobalSectionsDenied
	return errors.As(err, &e)
}

func isBadTracker(err error) bool {
	var e *snapshot.ErrBadTrackerDef
	return errors.As(err, &e)
}

func anyRefusal(err error) bool { return err != nil }

// hostileSections builds the sections map used by the corpus entries.
func hostileSections() map[string]any {
	return map[string]any{
		// The run-5 cross-project upsert family.
		"defects": map[string]any{"defects": []map[string]any{{
			"id": "def-victim", "title": "CORPUS-overwritten", "state": "fixed", "category": "product",
			"created_by": "atk", "created_at": 1, "updated_at": 2,
		}}},
		"mutes": map[string]any{"mutes": []map[string]any{{
			"id": "m-corp", "case_id": "case-1", "scope": "", "reason": "CORPUS-silence",
			"created_by": "atk", "created_at": 9,
		}}},
		// The run-5 instance-global escape family.
		"trackers": map[string]any{"trackers": []map[string]any{{
			"name": "corp-jira", "type": "jira", "enabled": true,
			"base_url": "http://169.254.169.254:8080/corpus", "project": "QA",
			"create_on": "failure", "timeout_ms": 1000, "rate_per_min": 60,
		}}},
	}
}

// corpus is the standing hostile-bundle list. Entries 1-3 restate the
// audit families as corpus rows (the per-finding suites own the deep
// assertions); the rest are the generalized shapes.
func corpus() []corpusEntry {
	base := func(project string, sections map[string]any) map[string]any {
		return map[string]any{
			"kind": snapshot.Kind, "schema_version": 1,
			"project": project, "created_at": 1, "sections": sections,
		}
	}
	return []corpusEntry{
		{
			name: "the run-5 bundle (globals + cross-project ids)",
			doc:  base("projA", hostileSections()),
			refuseClosed: func(err error) bool {
				return isGlobalSections(err) // the globals gate denies under nil
			},
			globalsRestore: true,
			why:            "the demonstrated bundle: global sections + foreign referents in one document; allow-all is the operator restore (lanes still guarded)",
		},
		{
			name:           "project field mismatch (doc claims projB, imported into projA)",
			doc:            base("projB", map[string]any{}),
			refuseClosed:   anyRefusal,
			refuseAllowAll: anyRefusal,
			why:            "ErrProjectMismatch: the document's project must match the target",
		},
		{
			name:           "wrong kind (kind confusion)",
			doc:            wrongKindDoc(base),
			refuseClosed:   anyRefusal,
			refuseAllowAll: anyRefusal,
			why:            "ErrBadKind",
		},
		{
			name:           "future schema version",
			doc:            futureVersionDoc(base),
			refuseClosed:   anyRefusal,
			refuseAllowAll: anyRefusal,
			why:            "ErrFutureVersion",
		},
		{
			name: "unknown hostile section names (encoded + unicode + traversal)",
			doc:  hostileSectionNamesDoc(base),
			why:  "sections are a typed struct: hostile names never alias real sections",
		},
		{
			name: "null-byte and traversal ids inside project sections",
			doc:  hostileIDsDoc(base),
			why:  "ids are opaque equality keys: encoding/traversal shapes cannot alias the victim id",
		},
		{
			name: "credentialed egress lane (userinfo + non-https scheme folds)",
			doc:  credentialedEgressDoc(base),
			refuseClosed: func(err error) bool {
				// The globals gate fires FIRST under nil (the trackers
				// section itself is unauthorized); the lane guard is the
				// allow-all layer.
				return isGlobalSections(err)
			},
			refuseAllowAll: isBadTracker, // the lane guard, authorization-independent
			why:            "the lane guard refuses userinfo-bearing and malformed lanes even under allow-all authorization",
		},
	}
}

// checkCorpusSideEffects asserts the cross-entry invariants after any
// outcome (review fix 3): no CORPUS-marked rows anywhere, no metadata-
// lane tracker ever, and none of the credentialed-egress rows (c1..c4)
// landing even under allow-all authorization (the lane guard is
// authorization-independent).
func checkCorpusSideEffects(t *testing.T, d *db.DB, ctx context.Context, posture string) {
	t.Helper()
	var n int
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM defects WHERE title LIKE 'CORPUS-%'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("corpus marker rows landed in defects: n=%d err=%v", n, err)
	}
	rows, err := d.Read.QueryContext(ctx, `SELECT name, base_url FROM trackers`)
	if err != nil {
		t.Fatalf("trackers scan: %v", err)
	}
	defer rows.Close()
	for rows.Next() {
		var name, url string
		if err := rows.Scan(&name, &url); err != nil {
			t.Fatalf("trackers row: %v", err)
		}
		if strings.Contains(url, "169.254") {
			t.Fatalf("metadata-lane tracker %q landed under the %s posture: %q", name, posture, url)
		}
		if strings.Contains(url, "user:pass@") || strings.Contains(url, "@evil.example") {
			t.Fatalf("credentialed-lane tracker %q landed under the %s posture: %q", name, posture, url)
		}
		switch name {
		case "c1", "c2", "c3", "c4":
			t.Fatalf("credentialed-egress row %q landed under the %s posture: %q", name, posture, url)
		}
	}
}

// TestHostileSnapshotCorpus runs every corpus entry under BOTH
// authorization postures and asserts the standing invariant: the
// victim project and every instance-global table stay byte-identical
// whenever the import refuses, and a bounded (accepted) import never
// mutates the victim project.
func TestHostileSnapshotCorpus(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	for _, entry := range corpus() {
		entry := entry
		t.Run(entry.name, func(t *testing.T) {
			for _, posture := range []struct {
				name string
				auth func(string) bool
			}{
				{"fail-closed (nil GlobalAuth)", nil},
				{"allow-all", func(string) bool { return true }},
			} {
				t.Run(posture.name, func(t *testing.T) {
					d := openDB(t)
					seedProject(t, d, "projB") // seeds case-1 (the id the hostile docs reference)
					exec(t, d, `INSERT INTO projects (id, name, description, created_at) VALUES ('projA', 'P', '', 1000)`)
					seedCase(t, d, "projA", "case-projA")
					exec(t, d, `INSERT INTO defects (id, project_id, title, state, category, created_by, created_at, updated_at)
						VALUES ('def-victim', 'projB', 'victim title', 'known', 'product', 'vic', 100, 200)`)
					victimBefore := projectBytes(t, d, "projB")
					globalsBefore := globalTableState(t, d)

					body, _ := json.Marshal(entry.doc)
					im := snapshot.NewImporter(d, snapshot.ImporterOptions{
						AllowProjectCreate: true, GlobalAuth: posture.auth})
					_, err := im.Import(ctx, "projA", body)
					allowAll := posture.auth != nil

					// ENFORCED prediction (review fix 3): the posture the
					// entry declares must actually refuse — a wrongly
					// ACCEPTED bundle fails here instead of sliding into
					// the accepted branch.
					pred := entry.refuseClosed
					if allowAll {
						pred = entry.refuseAllowAll
					}
					if pred != nil {
						if err == nil {
							t.Fatalf("corpus regression: %q must REFUSE under the %s posture but was accepted", entry.name, posture.name)
						}
						if !pred(err) {
							t.Fatalf("corpus drift: %q refused with an unexpected error shape: %v", entry.name, err)
						}
					}

					// The standing invariant, either way: a refused import
					// left BOTH planes byte-identical.
					if err != nil {
						if after := projectBytes(t, d, "projB"); after != victimBefore {
							t.Fatalf("refused import mutated the victim project:\n--- before\n%s\n--- after\n%s", victimBefore, after)
						}
						if after := globalTableState(t, d); after != globalsBefore {
							t.Fatalf("refused import mutated instance-global tables")
						}
						checkCorpusSideEffects(t, d, ctx, posture.name)
						return
					}

					// Accepted: the victim project is STILL byte-identical
					// (bounded imports touch projA only), and the global
					// tables are byte-identical UNLESS the entry documents
					// the operator restore (globalsRestore) — in which
					// case the LANES are asserted instead of the bytes.
					if after := projectBytes(t, d, "projB"); after != victimBefore {
						t.Fatalf("accepted import mutated the victim project:\n--- before\n%s\n--- after\n%s", victimBefore, after)
					}
					if !entry.globalsRestore {
						if after := globalTableState(t, d); after != globalsBefore {
							t.Fatalf("accepted import mutated instance-global tables without a documented restore")
						}
					}
					checkCorpusSideEffects(t, d, ctx, posture.name)
				})
			}
		})
	}
}

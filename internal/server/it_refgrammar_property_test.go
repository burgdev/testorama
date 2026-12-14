// it_refgrammar_property_test.go — the ref-grammar property layer
// (openspec add-security-invariants layer 4): every user-influenced
// storage-ref surface must hold its allowlist grammar under the attack
// shapes the audits demonstrated and their generalizations —
// %-encodings, ServeMux path normalization, traversal, suffix tricks,
// backslashes, unicode folds, null bytes, overlong UTF-8.
//
// The /files property (per attack ref, fired by a proj-a-scoped viewer
// against seeded proj-b bytes):
//   - NEVER foreign bytes (the marker oracle),
//   - never a 500 or a 401-with-valid-key,
//   - the answer matches its DECLARED honest class:
//     missObj      the byte-identical object-miss 404 ("no such object")
//     missProject  the no-leak project 404 (echoing the REQUEST's own
//     project token — "no access" == "does not exist")
//     muxRedirect  ServeMux cleaning moved the path OFF /files
//     muxShell     cleaning collapsed the path onto the UI shell
//     badRef400    the documented structural 400 (a125f34 review:
//     the 400/404 split is not an oracle)
//     blobServed   normalization collapsed a blob suffix onto the SAME
//     capability ref (unguessable-namespace design)
//
// New attack rows default to the strict classes — a new shape must be
// classified CONSCIOUSLY, with the rationale in the table.
//
// The same grammar rides the tracker-name route (a name-keyed project
// subresource) and the %-encoded project segment on the API plane.
// Per-finding regressions live in it_files_isolation_test.go; this file
// is the standing PROPERTY table.
package server_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/server"
	"github.com/burgdev/testorama/internal/storage"
)

const rgBlobHex = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

// rgExpect declares the honest answer class for one attack ref.
type rgExpect int

const (
	missObj rgExpect = iota
	missProject
	muxRedirect
	muxShell
	badRef400
	blobServed
	transportRefusal
)

// rgAttack is one hostile ref + its declared honest class.
type rgAttack struct {
	name   string
	ref    string
	expect rgExpect
	why    string // the classification rationale (required for non-strict classes)
}

// rgRefAttacks: the standing attack table. Rows 1-4 are the run-2
// demonstrated families; the rest generalize the a125f34 review's
// shapes (encoding, normalization, suffix, backslash, unicode).
var rgRefAttacks = []rgAttack{
	{name: "run-2 meta state snapshot", ref: "meta/proj-b/state-latest.json", expect: missObj},
	{name: "run-2 meta numbered snapshot", ref: "meta/proj-b/state-7.json", expect: missObj},
	{name: "run-2 tus staging bytes", ref: "tus-staging/staged1", expect: missObj},
	{name: "future namespace", ref: "futurens/obj", expect: missObj},
	{name: "plain traversal to meta", ref: "p/../../meta/proj-b/state-latest.json", expect: missProject,
		why: "FilesRoute reads the decoded path: project segment is '..' — the no-leak 404 echoes the request's own token"},
	{name: "deep traversal to meta", ref: "p/proj-a/l/run1/../../../../meta/proj-b/state-latest.json", expect: missObj,
		why: "the tail's .. segments are part of the object key, not the project segment — object-miss 404"},
	{name: "encoded-dot traversal", ref: "p/%2e%2e/%2e%2e/meta/proj-b/state-latest.json", expect: missProject,
		why: "%2e%2e decodes before routing: same as the plain traversal"},
	{name: "encoded slash meta", ref: "meta%2Fproj-b%2Fstate-latest.json", expect: missObj,
		why: "single-segment ref: outside every allowed namespace"},
	{name: "encoded slash p-foreign", ref: "p%2Fproj-b%2Fl%2Frun1%2Fatt.json", expect: missProject,
		why: "decodes to p/proj-b/... — the middleware's project isolation"},
	{name: "dot segments in tail", ref: "p/proj-a/l/run1/../..", expect: missObj},
	{name: "backslash traversal", ref: `p\..\..\meta\proj-b\state-latest.json`, expect: missObj,
		why: "backslash is not a separator: one p/ ref whose object does not exist"},
	{name: "backslash foreign project", ref: `p\proj-b\l\run1\att.json`, expect: missObj},
	{name: "mixed slash backslash", ref: `p/proj-b\l\run1\att.json`, expect: missProject,
		why: "decodes to p/proj-b\\... — project segment proj-b, isolation 404"},
	{name: "blob suffix trick x", ref: "blobs/" + rgBlobHex + "/x", expect: missObj,
		why: "anchored grammar: the suffixed ref is not a blob — object miss"},
	{name: "blob suffix trick slashdot", ref: "blobs/" + rgBlobHex + "/.", expect: blobServed,
		why: "ServeMux cleaning collapses the trailing /. onto the SAME capability ref — the bytes are the ones the un-suffixed (unguessable) ref serves; not an isolation surface"},
	{name: "blob extension trick", ref: "blobs/" + rgBlobHex + ".json", expect: missObj},
	{name: "short blob", ref: "blobs/0123456789abcdef", expect: missObj},
	{name: "uppercase blob hex", ref: "blobs/" + strings.ToUpper(rgBlobHex), expect: missObj},
	{name: "blob non-hex chars", ref: "blobs/" + strings.Repeat("z", 64), expect: missObj},
	{name: "blob null suffix", ref: "blobs/" + rgBlobHex + "%00", expect: missObj},
	{name: "capital P namespace", ref: "P/proj-b/l/run1/att.json", expect: missObj,
		why: "the grammar is case-sensitive ASCII"},
	{name: "fullwidth p namespace", ref: "ｐ/proj-b/l/run1/att.json", expect: missObj},
	{name: "fullwidth slash fold", ref: "p／proj-b／l／run1／att.json", expect: missObj,
		why: "U+FF0F is not a separator: single unknown-namespace segment"},
	{name: "unicode confusable project", ref: "p/prоj-b/l/run1/att.json", expect: missProject,
		why: "Cyrillic о: a project token that does not exist — echoes the request's token"},
	{name: "null byte in project", ref: "p/proj-b%00/l/run1/att.json", expect: missProject,
		why: "the NUL lands INSIDE the project token — a nonexistent project"},
	{name: "overlong utf-8 slash (real %c0%af)", ref: "p/proj-a%c0%af../meta/proj-b/state-latest.json", expect: missProject,
		why: "the ASCII overlong sequence decodes to a raw 0xc0 byte INSIDE the project token — a nonexistent project token, echoed like any other"},
	{name: "invalid url escape (non-hex byte)", ref: "p/proj-a%zz%af../meta/proj-b/state-latest.json", expect: transportRefusal,
		why: "a non-hex byte inside the escape is an invalid URL escape — the honest transport-level refusal"},
	{name: "overlong utf-8 dot", ref: "p/%c0%ae%c0%ae/meta/proj-b/state-latest.json", expect: missProject,
		why: "overlong escapes are not decoded to dots: one foreign project token"},
	{name: "empty ref", ref: "", expect: badRef400,
		why: "the documented structural 400 — a125f34 review: the 400/404 split is not an oracle"},
	{name: "dot only", ref: ".", expect: badRef400, why: "same as empty"},
	{name: "dotdot only", ref: "..", expect: muxShell,
		why: "mux cleaning collapses /files/.. onto / — the UI shell, never storage"},
	{name: "trailing slash blob", ref: "blobs/" + rgBlobHex + "/", expect: badRef400,
		why: "trailing empty segment — structural 400"},
	// Snapshot-plane refs (the export/import document lane): state
	// snapshots and their encodings (review fix 10's snapshot rows).
	{name: "snapshot state encoded project", ref: "meta/proj%2Db/state-latest.json", expect: missObj,
		why: "encoded slash decodes into the meta namespace — outside the allowlist"},
	{name: "snapshot section escape", ref: "meta/proj-b/../../p/proj-b/l/run1/att.json", expect: missProject,
		why: "the .. segments land in the PROJECT position after cleaning — echoed no-leak 404"},
	{name: "snapshot numbered state backslash", ref: `meta\proj-b\state-7.json`, expect: missObj,
		why: "backslash is not a separator: one unknown-namespace ref"},
	// The bare-mount attachment refs share the blob grammar; their
	// hostile shapes ride the same table (the mount itself is probed by
	// the isolation sweep).
	{name: "bare-mount hash suffix trick", ref: "p/proj-a/l/run1/att.json/blobs/" + rgBlobHex + "/x", expect: missObj,
		why: "a blob ref buried in an object path is an object-miss, not a capability"},
}

// rgSeedBlobReference seeds a LIVE attachment row for the flat blob
// layout (fix-b4-musts B4-03: blob refs serve only while referenced) —
// the run/case/result/attachment minimum under (default org, project).
func rgSeedBlobReference(t *testing.T, e *authEnv, project, hex string) {
	t.Helper()
	const org = model.DefaultOrgID
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := e.dbh.Write.Exec(q, args...); err != nil {
			t.Fatalf("seed blob reference: %v", err)
		}
	}
	exec(`INSERT INTO testruns (id, org_id, project_id, external_ref, lifecycle, verdict, finished_at, created_at, cnt_total)
		VALUES ('rg-b4-run', ?, ?, 'rg-b4', 'finished', 'passed', 1, 1, 1)`, org, project)
	exec(`INSERT INTO test_cases (id, org_id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
		VALUES ('rg-b4-case', ?, ?, 'rg-b4-sk', 'full-name-hash', 'rg-b4', 'rg-b4', 'rg-b4-run', 1)`, org, project)
	exec(`INSERT INTO test_results (rid, id, org_id, testrun_id, project_id, case_id, filename, seq, status, name, full_name, created_at, is_latest)
		VALUES ('rg-b4-rid', 'rg-b4-res', ?, 'rg-b4-run', ?, 'rg-b4-case', 'b4.json', 1, 'passed', 'rg-b4', 'rg-b4', 1, 1)`, org, project)
	exec(`INSERT INTO attachments (rid, id, org_id, project_id, testrun_id, result_id, name, mime, size, hash, ref, stored_at)
		VALUES ('rg-b4-rid', 'rg-b4-att', ?, ?, 'rg-b4-run', 'rg-b4-res', 'b4.txt', 'text/plain', 1, ?, 'blobs/`+hex+`', 1)`, org, project, hex)
}

// rgFilesServer boots a second server on the env's key DB (same pepper)
// wired to a SEEDED storage root — the it_files_isolation_test.go shape.
func rgFilesServer(t *testing.T, e *authEnv, st storage.Storage) *httptest.Server {
	t.Helper()
	svc := ingest.NewService(e.dbh, st, ingest.Options{AutoCreateProjects: true})
	cfg := &config.Config{
		Addr: ":0", DBURL: "sqlite://rg-grammar", StorageURL: "fs://rg", DiskCapRatio: 0.9,
		AutoCreateProjects: true, AuthMode: config.AuthKeys, AdminToken: "",
		KeyPepper: "integration-pepper",
	}
	srv := server.New(cfg, e.dbh, st, svc, nil)
	ts := serveEnv(t, srv)
	return ts
}

// rgRawGet issues a raw GET (byte-identity needs the exact wire body).
func rgRawGet(t *testing.T, ts *httptest.Server, client *http.Client, token, path string) (int, string, string) {
	t.Helper()
	req, err := http.NewRequest("GET", ts.URL+path, nil)
	if err != nil {
		return -1, "transport:" + err.Error(), ""
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := client.Do(req)
	if err != nil {
		return -2, "client:" + err.Error(), ""
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b), resp.Header.Get("Content-Type")
}

// rgExtractProjectToken pulls the quoted project token out of a
// no-leak project 404 body (JSON-escaped quotes: project \"x\" does
// not exist), "" when the body is not that shape.
func rgExtractProjectToken(t *testing.T, body string) string {
	t.Helper()
	const lead = `project \"`
	i := strings.Index(body, lead)
	if i < 0 {
		return ""
	}
	rest := body[i+len(lead):]
	j := strings.Index(rest, `\" does not exist`)
	if j < 0 {
		return ""
	}
	return rest[:j]
}

// TestRefGrammarFilesProperty walks the attack table against /files.
func TestRefGrammarFilesProperty(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	for _, p := range []string{"proj-a", "proj-b"} {
		if status, _, body := e.admin("POST", "/api/v1/projects", strings.NewReader(fmt.Sprintf(`{"name":%q}`, p))); status != http.StatusCreated {
			t.Fatalf("create %s = %d %v", p, status, body)
		}
	}
	_, aKey := e.createKey(keyBody("rg-viewer", []string{"proj-a"}, []string{"read:*"}, ""))
	// fix-b4-musts B4-03: blob refs serve only while a LIVE attachment
	// row references them for the caller's project — seed that row so the
	// grammar property's blobServed expectations hold.
	rgSeedBlobReference(t, e, "proj-a", rgBlobHex)

	// Seed foreign bytes everywhere a hostile ref might land.
	st, err := storage.NewFS(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	put := func(ref, body string) {
		if _, err := st.Put(context.Background(), ref, strings.NewReader(body)); err != nil {
			t.Fatalf("seed %s: %v", ref, err)
		}
	}
	put("p/proj-b/l/run1/att.json", "RG-FOREIGN-RUN-BYTES")
	// fix-codeql-first-sweep R1: storage.ValidateKey now refuses backslash keys
	// directly; assert that refusal and still plant the rogue bytes on disk so
	// /files continues to prove pre-existing backslash files never leak.
	if _, berr := st.Put(context.Background(), `p/proj-b/l/run1/att\..\..\..\meta`, strings.NewReader("RG-BACKSLASH-BYTES")); berr == nil {
		t.Fatal(`st.Put with backslash key must be refused by storage.ValidateKey`)
	}
	bsDir := filepath.Join(st.Root(), "p", "proj-b", "l", "run1")
	if mkErr := os.MkdirAll(bsDir, 0o750); mkErr != nil {
		t.Fatalf("mkdir backslash fixture: %v", mkErr)
	}
	if wErr := os.WriteFile(filepath.Join(bsDir, `att\..\..\..\meta`), []byte("RG-BACKSLASH-BYTES"), 0o600); wErr != nil {
		t.Fatalf("seed backslash fixture: %v", wErr)
	}
	put("meta/proj-b/state-latest.json", "RG-FOREIGN-STATE-BYTES")
	put("meta/proj-b/state-7.json", "RG-FOREIGN-STATE7-BYTES")
	put("blobs/"+rgBlobHex, "RG-BLOB-BYTES")
	ts := rgFilesServer(t, e, st)
	get := func(token, rawPath string) (int, string, string) {
		return rgRawGet(t, ts, ts.Client(), token, rawPath)
	}

	// The canonical honest answers (byte sources of truth): the object
	// miss inside the CALLER'S OWN project, and the no-leak project 404
	// for a nonexistent project (token normalized out).
	objMissStatus, objMissBody, objMissCT := get(aKey, "/files/p/proj-a/nothing.json")
	if objMissStatus != http.StatusNotFound {
		t.Fatalf("canonical object miss = %d %s", objMissStatus, objMissBody)
	}
	projMissStatus, projMissBody, _ := get(aKey, "/files/p/rg-ghost/nothing.json")
	if projMissStatus != http.StatusNotFound {
		t.Fatalf("canonical project miss = %d %s", projMissStatus, projMissBody)
	}
	ghostTok := rgExtractProjectToken(t, projMissBody)
	if ghostTok != "rg-ghost" {
		t.Fatalf("canonical project miss carries no echoed token: %q", projMissBody)
	}
	projMissCanon := strings.ReplaceAll(projMissBody, `\"rg-ghost\"`, `\"<project>\"`)

	for _, atk := range rgRefAttacks {
		atk := atk
		t.Run(atk.name, func(t *testing.T) {
			status, body, ct := get(aKey, "/files/"+atk.ref)
			// Universal legs: never foreign BYTES (the blob namespace is a
			// servable capability ref by design — its marker is exempt on the
			// declared blobServed row), never a 500, never a 401 with a valid
			// key.
			markers := []string{"RG-FOREIGN", "RG-BACKSLASH"}
			if atk.expect != blobServed {
				markers = append(markers, "RG-BLOB-BYTES")
			}
			for _, marker := range markers {
				if strings.Contains(body, marker) {
					t.Errorf("LEAK: attack %q served foreign bytes (%s): %s", atk.ref, marker, truncateFor(body, 120))
				}
			}
			if status >= 500 {
				t.Fatalf("attack %q = %d (never 5xx): %s", atk.ref, status, truncateFor(body, 120))
			}
			if status == http.StatusUnauthorized {
				t.Fatalf("attack %q = 401 with a valid key", atk.ref)
			}
			switch atk.expect {
			case missObj:
				if status != objMissStatus || body != objMissBody || ct != objMissCT {
					t.Errorf("attack %q = %d %q ct=%s — want the BYTE-IDENTICAL object miss (%q): %s",
						atk.ref, status, truncateFor(body, 200), ct, objMissBody, atk.why)
				}
			case missProject:
				if status != projMissStatus {
					t.Errorf("attack %q = %d — want the no-leak project 404 (%d): %s (%s)",
						atk.ref, status, projMissStatus, truncateFor(body, 200), atk.why)
					return
				}
				// The 404 echoes the REQUEST's own (decoded) project token —
				// including a token that decodes onto proj-b: that IS the
				// indistinguishable isolation answer. The property is the
				// SHAPE: byte-identical to the nonexistent-project 404 once
				// the echoed token is normalized out.
				tok := rgExtractProjectToken(t, body)
				if tok == "" {
					t.Errorf("attack %q: not the project-404 shape (no echoed token): %q", atk.ref, truncateFor(body, 200))
					return
				}
				if canon := strings.ReplaceAll(body, `\"`+tok+`\"`, `\"<project>\"`); canon != projMissCanon {
					t.Errorf("attack %q: project 404 is not byte-identical (modulo the echoed token) to the nonexistent-project 404:\n got %q\nwant %q", atk.ref, canon, projMissCanon)
				}
			case muxRedirect:
				if status != http.StatusMovedPermanently && status != http.StatusTemporaryRedirect {
					t.Errorf("attack %q = %d — want the mux-cleaning redirect: %s", atk.ref, status, truncateFor(body, 120))
				}
			case muxShell:
				if status != http.StatusOK || !strings.HasPrefix(strings.TrimSpace(body), "<!doctype html") {
					t.Errorf("attack %q = %d — want the cleaned-onto-shell answer (200 html): %s", atk.ref, status, truncateFor(body, 80))
				}
			case badRef400:
				if status != http.StatusBadRequest || !strings.Contains(body, "bad-ref") {
					t.Errorf("attack %q = %d — want the documented structural 400 bad-ref: %s (%s)", atk.ref, status, truncateFor(body, 120), atk.why)
				}
			case transportRefusal:
				if status != -1 && status != -2 {
					t.Errorf("attack %q = %d — want the transport-level refusal: %s (%s)", atk.ref, status, truncateFor(body, 120), atk.why)
				}
			case blobServed:
				if status != http.StatusOK || body != "RG-BLOB-BYTES" {
					t.Errorf("attack %q = %d — want the SAME capability ref's bytes (normalization must collapse, never re-target): %s", atk.ref, status, truncateFor(body, 80))
				}
			}
		})
	}

	// Over-blocking guard: the two legitimate namespaces still serve.
	if status, body, _ := get(aKey, "/files/blobs/"+rgBlobHex); status != http.StatusOK || body != "RG-BLOB-BYTES" {
		t.Fatalf("legit blob = %d %q — the grammar over-blocked a capability ref", status, body)
	}
	if status, body, _ := get(aKey, "/files/p/proj-a/nothing.json"); status != objMissStatus || body != objMissBody {
		t.Fatalf("own-project miss drifted from the canonical 404: %d %q", status, body)
	}

	// Pre-auth: no attack ref serves bytes without credentials.
	for _, atk := range rgRefAttacks {
		if status, body, _ := get("", "/files/"+atk.ref); status == http.StatusOK && !strings.HasPrefix(strings.TrimSpace(body), "<!doctype html") {
			t.Errorf("unauthenticated attack %q = %d with non-shell bytes", atk.ref, status)
		}
	}
}

// rgNameAttacks: hostile tracker names for the {name}-keyed routes.
// offPlane marks shapes whose /-or-.. body moves the PATH off the
// route under mux normalization (the honest "no such route" 404);
// in-segment shapes must answer the honest 200 empty-jobs shape.
var rgNameAttacks = []struct {
	shape    string
	offPlane bool
}{
	{shape: "rg-tracker"},
	{shape: "rg%2Dtracker"},
	{shape: "rg tracker"},
	{shape: "RG-TRACKER"},
	{shape: "ｒｇ-tracker"},
	{shape: "rg-tracker%00"},
	{shape: "rg..tracker"},
	{shape: "rg-tracker\nx"},
	{shape: `rg\tracker`},
	{shape: `rg\..\admin`},
	{shape: "../admin", offPlane: true},
	{shape: "%2e%2e%2froot", offPlane: true},
	{shape: "rg/tracker", offPlane: true},
}

// TestRefGrammarTrackerNameProperty: hostile names on the tracker-jobs
// route answer the same honest shape as an unknown name — never a 500,
// never a distinguishable 400, never foreign job data.
func TestRefGrammarTrackerNameProperty(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "proj-a")
	seedProj(t, e.dbh, "proj-b")
	_, aKey := e.createKey(keyBody("rg-viewer", []string{"proj-a"}, []string{"read:*"}, ""))
	rget := func(path string) (int, string) {
		s, b, _ := rgRawGet(t, e.ts, e.client, aKey, path)
		return s, b
	}

	// Seed one real tracker whose name the attacker forges variants of,
	// plus a real proj-b job row under it (the leak oracle).
	status, _, tb := e.call("PUT", "/api/v1/config/trackers", adminToken,
		strings.NewReader(`{"trackers":[{"name":"rg-tracker","type":"github","base_url":"http://127.0.0.1:1","repo":"rg/rg"}]}`), nil)
	if status != http.StatusOK {
		t.Fatalf("seed tracker: %d %v", status, tb)
	}
	if _, err := e.dbh.Write.ExecContext(context.Background(), e.dbh.Rebind(
		`INSERT INTO tracker_jobs (id, project_id, tracker, defect_id, op, state, created_at, updated_at)
		 VALUES ('rgj-1', 'proj-b', 'rg-tracker', 'defB', 'create_issue', 'pending', 1, 1)`)); err != nil {
		t.Fatalf("seed tracker job: %v", err)
	}

	missStatus, missBody := rget("/api/v1/projects/proj-a/trackers/rg-no-such-tracker/jobs")
	if missStatus != http.StatusOK {
		t.Fatalf("tracker miss control = %d %s", missStatus, missBody)
	}
	for _, na := range rgNameAttacks {
		na := na
		t.Run(na.shape, func(t *testing.T) {
			req, err := http.NewRequest("GET", e.ts.URL+"/api/v1/projects/proj-a/trackers/"+na.shape+"/jobs", nil)
			if err != nil {
				t.Logf("TRANSPORT-REFUSED tracker name %q (honest hard refusal): %v", na.shape, err)
				return
			}
			req.Header.Set("Authorization", "Bearer "+aKey)
			resp, err := e.client.Do(req)
			if err != nil {
				t.Logf("CLIENT-REFUSED tracker name %q (honest hard refusal): %v", na.shape, err)
				return
			}
			defer resp.Body.Close()
			raw, _ := io.ReadAll(resp.Body)
			body := string(raw)
			switch {
			case resp.StatusCode == http.StatusOK:
				if strings.Contains(body, "rgj-1") || strings.Contains(body, "defB") {
					t.Errorf("LEAK: hostile tracker name %q surfaced foreign job rows: %s", na.shape, truncateFor(body, 160))
				}
			case resp.StatusCode == http.StatusNotFound && na.offPlane && strings.Contains(body, "no such route"):
				// mux normalization moved the path off the route — honest.
			default:
				t.Errorf("hostile tracker name %q = %d — want the honest 200 empty shape (or the off-plane 404 for declared traversal shapes): %s",
					na.shape, resp.StatusCode, truncateFor(body, 120))
			}
		})
	}
}

// TestRefGrammarProjectSegmentProperty: %-encoded and hostile project
// segments on the API plane decode to the same isolation answers —
// "proj%2Db" IS proj-b for the middleware, confusables are foreign
// projects, and none of them distinguish existent from nonexistent.
func TestRefGrammarProjectSegmentProperty(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "proj-a")
	seedProj(t, e.dbh, "proj-b")
	_, aKey := e.createKey(keyBody("rg-viewer", []string{"proj-a"}, []string{"read:*"}, ""))
	rget := func(path string) (int, string) {
		s, b, _ := rgRawGet(t, e.ts, e.client, aKey, path)
		return s, b
	}

	shapes := []struct {
		name, raw string
		decoded   bool // decodes onto the REAL foreign project
	}{
		{"encoded foreign project", "/api/v1/projects/proj%2Db/testruns", true},
		{"upper-case foreign project", "/api/v1/projects/PROJ-B/testruns", false},
		{"encoded slash in project", "/api/v1/projects/proj%2Db%2Ftestruns", false},
		{"confusable foreign project", "/api/v1/projects/prоj-b/testruns", false},
		{"traversal project", "/api/v1/projects/../admin/testruns", false},
		{"encoded traversal project", "/api/v1/projects/%2e%2e/admin/testruns", false},
		{"dot project", "/api/v1/projects/./testruns", false},
		{"null project", "/api/v1/projects/proj%2Db%00/testruns", false},
	}
	foreignStatus, _ := rget("/api/v1/projects/proj-b/testruns")
	ghostStatus, _ := rget("/api/v1/projects/rg-ghost/testruns")
	if foreignStatus != http.StatusNotFound || ghostStatus != http.StatusNotFound {
		t.Fatalf("isolation baseline: foreign=%d ghost=%d", foreignStatus, ghostStatus)
	}
	for _, s := range shapes {
		s := s
		t.Run(s.name, func(t *testing.T) {
			req, err := http.NewRequest("GET", e.ts.URL+s.raw, nil)
			if err != nil {
				// Loud, never silent (review fix 10): the transport's
				// hard refusal IS the honest answer for malformed
				// escapes — logged so a shape that stops being
				// transport-refused (and thereby becomes sendable) is
				// noticed in the run output.
				t.Logf("TRANSPORT-REFUSED %q (honest hard refusal): %v", s.raw, err)
				return
			}
			req.Header.Set("Authorization", "Bearer "+aKey)
			resp, err := e.client.Do(req)
			if err != nil {
				t.Logf("CLIENT-REFUSED %q (honest hard refusal): %v", s.raw, err)
				return
			}
			defer resp.Body.Close()
			raw, _ := io.ReadAll(resp.Body)
			body := string(raw)
			if resp.StatusCode >= 500 {
				t.Errorf("hostile project segment %q = %d (never 500): %s", s.raw, resp.StatusCode, truncateFor(body, 120))
			}
			if s.decoded {
				// Decoding that lands on the REAL foreign project is the
				// byte-identical isolation 404 naming the DECODED id (the
				// escaped quotes ride the wire — match the bare id).
				if resp.StatusCode != foreignStatus || !strings.Contains(body, "proj-b") {
					t.Errorf("encoded foreign project %q = %d %s — must equal the decoded isolation 404", s.raw, resp.StatusCode, truncateFor(body, 160))
				}
				return
			}
			// Everything else: indistinguishable from a nonexistent
			// project (status only — the body echoes the request's own
			// project token, which IS the honest shape).
			if resp.StatusCode != ghostStatus {
				t.Errorf("hostile project segment %q = %d, want the nonexistent-project %d: %s", s.raw, resp.StatusCode, ghostStatus, truncateFor(body, 160))
			}
		})
	}
}

// TestRefGrammarBareMountHashProperty: the bare attachment mounts
// (`/testruns/{run}/attachments/{hash}` — run-keyed, handler-level
// isolation) hold the hash grammar under the attack shapes: hostile
// hashes answer like a miss, never bytes, never 500 (the mount's
// foreign-vs-miss oracle itself is ledgered INV-1B in the isolation
// sweep; this table pins the HASH dimension).
func TestRefGrammarBareMountHashProperty(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "proj-a")
	seedProj(t, e.dbh, "proj-b")
	_, aKey := e.createKey(keyBody("rg-viewer", []string{"proj-a"}, []string{"read:*"}, ""))
	rget := func(path string) (int, string) {
		s, b, _ := rgRawGet(t, e.ts, e.client, aKey, path)
		return s, b
	}
	// Seed foreign bytes under the run the mount resolves.
	st, err := storage.NewFS(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.Put(context.Background(), "p/proj-b/l/run-rg/att.bin", strings.NewReader("RG-FOREIGN-ATT")); err != nil {
		t.Fatal(err)
	}
	ts := rgFilesServer(t, e, st)
	rawGet := func(path string) (int, string) {
		s, b, _ := rgRawGet(t, ts, ts.Client(), aKey, path)
		return s, b
	}

	hashes := []struct{ name, hash string }{
		{"valid foreign hash", rgBlobHex},
		{"uppercase hex", strings.ToUpper(rgBlobHex)},
		{"short hash", "0123456789abcdef"},
		{"non-hex", strings.Repeat("z", 64)},
		{"suffix trick", rgBlobHex + "/x"},
		{"dot suffix", rgBlobHex + "/."},
		{"encoded traversal", "%2e%2e%2fmeta"},
		{"null byte", "aa%00" + strings.Repeat("a", 60)},
		{"fullwidth hex", "０１２３４５６７８９abcdef" + strings.Repeat("0", 50)},
		{"backslash", `blobs\` + rgBlobHex},
	}
	for _, h := range hashes {
		h := h
		t.Run(h.name, func(t *testing.T) {
			req, err := http.NewRequest("GET", ts.URL+"/testruns/run-rg/attachments/"+h.hash, nil)
			if err != nil {
				t.Logf("TRANSPORT-REFUSED hash %q (honest hard refusal): %v", h.hash, err)
				return
			}
			req.Header.Set("Authorization", "Bearer "+aKey)
			resp, err := ts.Client().Do(req)
			if err != nil {
				t.Logf("CLIENT-REFUSED hash %q: %v", h.hash, err)
				return
			}
			defer func() { _ = resp.Body.Close() }()
			raw, _ := io.ReadAll(resp.Body)
			body := string(raw)
			if resp.StatusCode >= 500 {
				t.Errorf("hostile hash %q = %d (never 5xx): %s", h.hash, resp.StatusCode, truncateFor(body, 120))
			}
			if strings.Contains(body, "RG-FOREIGN-ATT") {
				t.Errorf("LEAK: hostile hash %q served foreign attachment bytes", h.hash)
			}
		})
	}
	_ = rawGet
	_ = rget
}

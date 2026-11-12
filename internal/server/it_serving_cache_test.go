// Integration tests for the serving/caching policy (the two-class design):
// attachments (content-addressed, immutable by construction) vs synthesized
// report JSON (mutable-while-live via `private, no-cache`, bounded-after-
// finish via `private, max-age=300`), the properties digest inside the
// report ETag, and the server.public_attachments CDN opt-in.
package server_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/ingest"
)

// attachmentGet fetches one attachment URL and returns status + headers +
// body (shared shape for the viewer mount and the comment mount).
func attachmentGet(t *testing.T, e *env, url, ifNoneMatch string) (int, http.Header, []byte) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	if ifNoneMatch != "" {
		req.Header.Set("If-None-Match", ifNoneMatch)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	body := make([]byte, 0)
	buf := make([]byte, 4096)
	for {
		n, rerr := resp.Body.Read(buf)
		body = append(body, buf[:n]...)
		if rerr != nil {
			break
		}
	}
	return resp.StatusCode, resp.Header, body
}

// TestServingCacheAttachmentClass pins the attachment class on the report
// viewer mount: private + immutable + the content hash as the ETag, and a
// 304 round-trip on If-None-Match (content-addressing means same hash =
// same bytes forever — no upload window needed).
func TestServingCacheAttachmentClass(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	id := seedEmbedded(t, e, "cache", "run-1", false)

	var hash string
	if err := e.dbh.Read.QueryRowContext(t.Context(),
		`SELECT hash FROM attachments WHERE testrun_id = ? LIMIT 1`, id).Scan(&hash); err != nil {
		t.Fatalf("fixture attachment missing: %v", err)
	}
	url := e.ts.URL + "/testruns/" + id + "/report/awesome/data/attachments/" + hash

	status, hdr, body := attachmentGet(t, e, url, "")
	if status != 200 {
		t.Fatalf("attachment = %d: %s", status, body)
	}
	if cc := hdr.Get("Cache-Control"); cc != "private, immutable, max-age=31536000" {
		t.Errorf("attachment cache-control = %q, want private, immutable, max-age=31536000 (attachments can be sensitive — shared caches must not retain them)", cc)
	}
	if etag := hdr.Get("ETag"); etag != `"`+hash+`"` {
		t.Errorf("attachment ETag = %q, want the content hash %q", etag, hash)
	}

	// Conditional re-fetch: the validator answers 304 with no body.
	status, hdr, body = attachmentGet(t, e, url, `"`+hash+`"`)
	if status != http.StatusNotModified {
		t.Fatalf("If-None-Match re-fetch = %d, want 304", status)
	}
	if len(body) != 0 {
		t.Errorf("304 carried a body: %d bytes", len(body))
	}
	if cc := hdr.Get("Cache-Control"); cc != "private, immutable, max-age=31536000" {
		t.Errorf("304 cache-control = %q", cc)
	}
}

// TestServingCacheCommentAttachmentClass pins the same class on the comment
// attachment mount (a raw blob serve): private + immutable + hash ETag +
// the 304 round-trip.
func TestServingCacheCommentAttachmentClass(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	caseID := collabSeedCase(t, e, "acme", "r1", "Cache class test")

	png := []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a, 9, 9}
	sum := sha256.Sum256(png)
	hash := hex.EncodeToString(sum[:])

	status, one := collabComment(t, e, "acme", caseID, "shot",
		map[string]any{"name": "shot.png", "mime": "image/png", "data": b64(png)})
	if status != 201 {
		t.Fatalf("create with attachment: %d %v", status, one)
	}
	cm, _ := one["data"].(map[string]any)
	url := e.ts.URL + "/api/v1/projects/acme/testcases/" + caseID + "/comments/" +
		cm["id"].(string) + "/attachments/" + hash

	st, hdr, body := attachmentGet(t, e, url, "")
	if st != 200 {
		t.Fatalf("comment attachment = %d: %s", st, body)
	}
	if cc := hdr.Get("Cache-Control"); cc != "private, immutable, max-age=31536000" {
		t.Errorf("comment attachment cache-control = %q", cc)
	}
	if etag := hdr.Get("ETag"); etag != `"`+hash+`"` {
		t.Errorf("comment attachment ETag = %q, want %q", etag, hash)
	}
	if st, _, body = attachmentGet(t, e, url, `"`+hash+`"`); st != http.StatusNotModified {
		t.Errorf("If-None-Match re-fetch = %d, want 304", st)
	}
}

// TestServingCacheCDNFlag pins the opt-in: server.public_attachments flips
// EXACTLY the attachment class to public (viewer mount); the synthesized
// report JSON keeps its private lifecycle headers under the flag — the
// flag is a cache-visibility choice for operator-fronted private CDNs,
// never an access-control one.
func TestServingCacheCDNFlag(t *testing.T) {
	t.Parallel()
	on := newEnv(t, func(cfg *config.Config, _ *ingest.Options) { cfg.PublicAttachments = true })
	id := seedEmbedded(t, on, "cache", "run-1", false)

	var hash string
	if err := on.dbh.Read.QueryRowContext(t.Context(),
		`SELECT hash FROM attachments WHERE testrun_id = ? LIMIT 1`, id).Scan(&hash); err != nil {
		t.Fatalf("fixture attachment missing: %v", err)
	}
	status, hdr, body := attachmentGet(t, on,
		on.ts.URL+"/testruns/"+id+"/report/awesome/data/attachments/"+hash, "")
	if status != 200 {
		t.Fatalf("attachment = %d: %s", status, body)
	}
	if cc := hdr.Get("Cache-Control"); cc != "public, immutable, max-age=31536000" {
		t.Errorf("flag-on attachment cache-control = %q, want public, immutable, max-age=31536000", cc)
	}
	if etag := hdr.Get("ETag"); etag != `"`+hash+`"` {
		t.Errorf("flag-on attachment ETag = %q", etag)
	}

	// The synthesized class stays PRIVATE under the flag (both lifecycle
	// arms) — only the attachment class is publicized.
	status, hdr, body = attachmentGet(t, on,
		on.ts.URL+"/testruns/"+id+"/report/awesome/widgets/statistic.json", "")
	if status != 200 {
		t.Fatalf("synthesized data = %d: %s", status, body)
	}
	if cc := hdr.Get("Cache-Control"); cc != "private, max-age=300" {
		t.Errorf("flag-on synthesized cache-control = %q, want private, max-age=300 (the flag never publicizes report JSON)", cc)
	}

	live := seedEmbedded(t, on, "cache", "live-1", true)
	status, hdr, body = attachmentGet(t, on,
		on.ts.URL+"/testruns/"+live+"/report/awesome/widgets/statistic.json", "")
	if status != 200 {
		t.Fatalf("live synthesized data = %d: %s", status, body)
	}
	if cc := hdr.Get("Cache-Control"); cc != "private, no-cache" {
		t.Errorf("flag-on live synthesized cache-control = %q, want private, no-cache", cc)
	}
}

// TestServingCacheReportLifecycleSwitch pins the synthesized-JSON class:
// the ETag validator ALWAYS rides, and the Cache-Control switches on the
// lifecycle the server already knows — live = private, no-cache (must
// revalidate, 304s free), finished = private, max-age=300 (bounded
// freshness window).
func TestServingCacheReportLifecycleSwitch(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	live := seedEmbedded(t, e, "cache", "live-1", true)
	fin := seedEmbedded(t, e, "cache", "run-1", false)

	fetch := func(id, inm string) (int, http.Header, []byte) {
		return attachmentGet(t, e, e.ts.URL+"/testruns/"+id+"/report/awesome/widgets/statistic.json", inm)
	}

	// LIVE: validator + must-revalidate-every-time.
	status, hdr, body := fetch(live, "")
	if status != 200 {
		t.Fatalf("live data = %d: %s", status, body)
	}
	liveETag := hdr.Get("ETag")
	if liveETag == "" {
		t.Fatal("live synthesized data carries no ETag")
	}
	if cc := hdr.Get("Cache-Control"); cc != "private, no-cache" {
		t.Errorf("live cache-control = %q, want private, no-cache", cc)
	}
	if status, _, _ = fetch(live, liveETag); status != http.StatusNotModified {
		t.Errorf("live If-None-Match = %d, want 304 (revalidation is free)", status)
	}
	// The stamp moves with the data: a property edit invalidates and the
	// next conditional fetch answers 200 with a fresh ETag (report.mode is
	// pinned first so a report.url edit cannot flip the run to link mode
	// mid-test — the etag move is the point here, the mode flip is pinned
	// in TestServingCachePropertyEditInvalidates).
	if _, err := e.dbh.Write.ExecContext(t.Context(),
		`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES (?, 'report.mode', 'embedded', 'api')`,
		live); err != nil {
		t.Fatal(err)
	}
	if _, err := e.dbh.Write.ExecContext(t.Context(),
		`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES (?, 'report.url', 'https://r.example/1/', 'api')`,
		live); err != nil {
		t.Fatal(err)
	}
	status, hdr, _ = fetch(live, liveETag)
	if status != 200 {
		t.Errorf("live stale If-None-Match = %d, want 200 (stamp moved)", status)
	}
	if hdr.Get("ETag") == liveETag {
		t.Error("live ETag did not move after a property edit")
	}

	// FINISHED: validator + a bounded freshness window.
	status, hdr, body = fetch(fin, "")
	if status != 200 {
		t.Fatalf("finished data = %d: %s", status, body)
	}
	finETag := hdr.Get("ETag")
	if finETag == "" {
		t.Fatal("finished synthesized data carries no ETag")
	}
	if cc := hdr.Get("Cache-Control"); cc != "private, max-age=300" {
		t.Errorf("finished cache-control = %q, want private, max-age=300", cc)
	}
	if status, _, _ = fetch(fin, finETag); status != http.StatusNotModified {
		t.Errorf("finished If-None-Match = %d, want 304", status)
	}
}

// TestServingCachePropertyEditInvalidates pins the SnapshotFor memo fix
// end to end through the report routes: a testrun_properties edit moves
// the ETag AND rebuilds the memoized snapshot — the pre-fix bug served a
// stale snapshot until server restart (FOLLOWUPS: report.mode/report.url
// edits).
func TestServingCachePropertyEditInvalidates(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	id := seedEmbedded(t, e, "cache", "run-1", false)
	url := e.ts.URL + "/testruns/" + id + "/report/awesome/widgets/statistic.json"

	status, hdr, body := attachmentGet(t, e, url, "")
	if status != 200 {
		t.Fatalf("initial fetch = %d: %s", status, body)
	}
	first := hdr.Get("ETag")
	if first == "" {
		t.Fatal("no ETag on synthesized data")
	}

	// A report.url edit with the mode pinned to embedded: same 200 path,
	// but the stamp (now hashing the properties digest) moves — a
	// conditional client sees fresh data. (Without the pin, setting
	// report.url alone would flip the run to link mode — that flip is the
	// second half of this test.)
	if _, err := e.dbh.Write.ExecContext(t.Context(),
		`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES (?, 'report.mode', 'embedded', 'api')`,
		id); err != nil {
		t.Fatal(err)
	}
	status, hdr, _ = attachmentGet(t, e, url, "")
	if status != 200 {
		t.Fatalf("embedded-pinned fetch = %d", status)
	}
	if _, err := e.dbh.Write.ExecContext(t.Context(),
		`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES (?, 'report.url', 'https://ci.example/r/1/', 'api')`,
		id); err != nil {
		t.Fatal(err)
	}
	status, hdr, body = attachmentGet(t, e, url, first)
	if status != 200 {
		t.Fatalf("stale If-None-Match after property edit = %d, want 200", status)
	}
	if hdr.Get("ETag") == first {
		t.Fatal("ETag did not move after a report.url edit")
	}

	// The exact reported bug: flipping report.mode=link must reach the
	// viewer tree IMMEDIATELY (the fresh snapshot's link-mode 404), not
	// the stale memoized embedded snapshot's 200.
	if _, err := e.dbh.Write.ExecContext(t.Context(),
		`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES (?, 'report.mode', 'link', 'api')
		 ON CONFLICT (testrun_id, key, source) DO UPDATE SET value = excluded.value`,
		id); err != nil {
		t.Fatal(err)
	}
	status, hdr, body = attachmentGet(t, e, url, "")
	if status != 404 {
		t.Fatalf("post-link-mode fetch = %d: %s — stale memoized snapshot survived the property edit", status, body)
	}
	var je struct {
		Error   string `json:"error"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(body, &je); err != nil {
		t.Fatalf("link-mode 404 body: %v", err)
	}
	if !strings.Contains(je.Message, "external report") {
		t.Errorf("link-mode message = %q", je.Message)
	}
}

// --- attachment-parity inline types (web-lane flag) ------------------------------

// TestAttachmentParityInlineTypes pins the widened viewer allowlist: bmp,
// jpg, svg+xml, tiff and ogg serve INLINE with their NATURAL content
// types on both attachment mounts (comment + report viewer). Before the
// parity batch an unknown-but-inline-safe declaration downgraded or
// downloaded. SVG additionally carries the script-blocking CSP — <img>
// contexts never execute scripts, but a direct navigation must not
// either.
func TestAttachmentParityInlineTypes(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	caseID := collabSeedCase(t, e, "acme", "r1", "Parity test")

	cases := []struct{ name, mime, wantCT string }{
		{"logo.bmp", "image/bmp", "image/bmp"},
		{"shot.jpg", "image/jpeg", "image/jpeg"},
		{"diagram.svg", "image/svg+xml", "image/svg+xml"},
		{"scan.tiff", "image/tiff", "image/tiff"},
		{"audio.ogg", "video/ogg", "video/ogg"},
	}
	for _, tc := range cases {
		raw := []byte("parity-bytes-" + tc.name)
		sum := sha256.Sum256(raw)
		hash := hex.EncodeToString(sum[:])
		status, one := collabComment(t, e, "acme", caseID, "parity "+tc.name,
			map[string]any{"name": tc.name, "mime": tc.mime, "data": b64(raw)})
		if status != 201 {
			t.Fatalf("%s: create comment: %d %v", tc.name, status, one)
		}
		cm, _ := one["data"].(map[string]any)
		url := e.ts.URL + "/api/v1/projects/acme/testcases/" + caseID + "/comments/" +
			cm["id"].(string) + "/attachments/" + hash
		st, hdr, body := attachmentGet(t, e, url, "")
		if st != 200 {
			t.Fatalf("%s: serve = %d: %s", tc.name, st, body)
		}
		if ct := hdr.Get("Content-Type"); ct != tc.wantCT {
			t.Errorf("%s: content-type = %q, want the natural %q", tc.name, ct, tc.wantCT)
		}
		if cd := hdr.Get("Content-Disposition"); cd != "inline" {
			t.Errorf("%s: disposition = %q, want inline", tc.name, cd)
		}
		if tc.mime == "image/svg+xml" {
			if csp := hdr.Get("Content-Security-Policy"); !strings.Contains(csp, "default-src 'none'") {
				t.Errorf("%s: inline svg CSP = %q, want the script-blocking guard", tc.name, csp)
			}
		}
	}

	// The NAME-based arm (no declared mime): the suffix alone resolves
	// the natural type + inline (the declared mime may be absent).
	raw := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\"/>")
	sum := sha256.Sum256(raw)
	hash := hex.EncodeToString(sum[:])
	status, one := collabComment(t, e, "acme", caseID, "no-declared-mime",
		map[string]any{"name": "chart.svg", "data": b64(raw)})
	if status != 201 {
		t.Fatalf("name-arm create: %d %v", status, one)
	}
	cm, _ := one["data"].(map[string]any)
	st, hdr, body := attachmentGet(t, e, e.ts.URL+"/api/v1/projects/acme/testcases/"+
		caseID+"/comments/"+cm["id"].(string)+"/attachments/"+hash, "")
	if st != 200 {
		t.Fatalf("name-arm serve = %d: %s", st, body)
	}
	if ct := hdr.Get("Content-Type"); ct != "image/svg+xml" {
		t.Errorf("name-arm content-type = %q, want image/svg+xml", ct)
	}
	if cd := hdr.Get("Content-Disposition"); cd != "inline" {
		t.Errorf("name-arm disposition = %q, want inline", cd)
	}
	if csp := hdr.Get("Content-Security-Policy"); !strings.Contains(csp, "default-src 'none'") {
		t.Errorf("name-arm svg CSP = %q", csp)
	}
}

// TestAttachmentParityViewerMount pins the widened allowlist on the report
// viewer mount (serveAttachment — the path the vendored viewer's <img>
// and <video> tags fetch), seeded directly: an svg attachment row + blob
// serve inline with the natural type, the script-blocking CSP, AND the
// attachment cache class (private, immutable + the hash ETag) intact.
func TestAttachmentParityViewerMount(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	id := seedEmbedded(t, e, "cache", "run-1", false)

	var resultID string
	if err := e.dbh.Read.QueryRowContext(t.Context(),
		`SELECT id FROM test_results WHERE testrun_id = ? AND is_latest = 1 LIMIT 1`, id).Scan(&resultID); err != nil {
		t.Fatal(err)
	}
	raw := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\"><style>rect{fill:red}</style><rect width=\"4\" height=\"4\"/></svg>")
	sum := sha256.Sum256(raw)
	hash := hex.EncodeToString(sum[:])
	if _, _, err := e.store.PutIfAbsent(t.Context(), "blobs/"+hash, strings.NewReader(string(raw))); err != nil {
		t.Fatal(err)
	}
	if _, err := e.dbh.Write.ExecContext(t.Context(),
		`INSERT INTO attachments (rid, id, project_id, testrun_id, result_id, name, mime, size, hash, ref, stored_at)
		 VALUES (abs(random()), 'parity-1', 'cache', ?, ?, 'diagram.svg', 'image/svg+xml', ?, ?, ?, 0)`,
		id, resultID, len(raw), hash, "blobs/"+hash); err != nil {
		t.Fatal(err)
	}

	url := e.ts.URL + "/testruns/" + id + "/report/awesome/data/attachments/" + hash
	st, hdr, body := attachmentGet(t, e, url, "")
	if st != 200 {
		t.Fatalf("viewer svg attachment = %d: %s", st, body)
	}
	if ct := hdr.Get("Content-Type"); ct != "image/svg+xml" {
		t.Errorf("content-type = %q, want image/svg+xml", ct)
	}
	if cd := hdr.Get("Content-Disposition"); cd != "inline" {
		t.Errorf("disposition = %q, want inline", cd)
	}
	if csp := hdr.Get("Content-Security-Policy"); !strings.Contains(csp, "default-src 'none'") {
		t.Errorf("inline svg CSP = %q, want the script-blocking guard", csp)
	}
	if cc := hdr.Get("Cache-Control"); cc != "private, immutable, max-age=31536000" {
		t.Errorf("cache-control = %q", cc)
	}
	if etag := hdr.Get("ETag"); etag != `"`+hash+`"` {
		t.Errorf("ETag = %q, want %q", etag, hash)
	}
}

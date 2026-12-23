package server_test

// it_report_door_test.go — the report mount and the attachment read under
// the ledger-aware door (openspec fix-storage-trust-registered-blobs,
// design §8): P10 THROUGH THE SERVER (the server's store is the verifying
// reader: a removed attachment's read flags the ledger row once, the next
// status build reports partial) and P11 (a snapshot-linked run: a page
// load issues no storage request; a download, a sub-path and a matching
// If-None-Match each issue ONE GET; a gone snapshot answers the mount's
// stale-link 404 with its guidance, its sub-path the stale link and not
// the takeover). The counting store wraps the real fs backend under the
// whole server; every request it sees is a request to S3.

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/storage"
)

func tallyLedgerFlags(t *testing.T, e *env, hash string) (refcount, missingAt int64, ok bool) {
	t.Helper()
	if err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
		`SELECT refcount, missing_at FROM blobs WHERE hash = ?`), hash).Scan(&refcount, &missingAt); err != nil {
		return 0, 0, false
	}
	return refcount, missingAt, true
}

// TestP10ThroughTheServer: an attachment removed behind the ledger's back
// answers 404 on its first read (not streamed) and that read FLAGS the row
// once; a second read writes nothing; the report status reports partial.
// A present attachment streams and flags nothing.
func TestP10ThroughTheServer(t *testing.T) {
	t.Parallel()
	e, ts := newTallyEnv(t, false)
	id := seedEmbedded(t, e, "rep", "run-1", false)
	var hash, ref string
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT hash, ref FROM attachments WHERE testrun_id = ? LIMIT 1`, id).Scan(&hash, &ref); err != nil {
		t.Fatalf("fixture attachment missing: %v", err)
	}
	attURL := "/testruns/" + id + "/report/awesome/data/attachments/" + hash

	// A present attachment streams through the verifying reader: the read
	// is hashed, the bytes match, nothing is flagged.
	if status, _, _ := getRaw(t, e, attURL); status != 200 {
		t.Fatalf("present attachment = %d", status)
	}
	if _, missingAt, ok := tallyLedgerFlags(t, e, hash); !ok || missingAt != 0 {
		t.Fatalf("a clean read flagged the row (ok=%v missing_at=%d)", ok, missingAt)
	}
	gets := ts.gets.Load()

	// The object vanishes; the first read answers 404 and flags.
	orgID, hash64, _ := storage.BlobKeyParts(ref)
	sharded := filepath.Join(e.store.Root(), orgID, "blobs", hash64[:2], hash64)
	if err := os.Remove(sharded); err != nil {
		t.Fatal(err)
	}
	if status, _, _ := getRaw(t, e, attURL); status != 404 {
		t.Fatalf("a removed attachment must not stream: %d", status)
	}
	if _, missingAt, ok := tallyLedgerFlags(t, e, hash); !ok || missingAt == 0 {
		t.Fatalf("the 404 read did not flag the row (ok=%v missing_at=%d)", ok, missingAt)
	}
	if got := ts.gets.Load() - gets; got != 1 {
		t.Fatalf("the 404 read issued %d GETs, want 1", got)
	}
	if ts.exists.Load() != 0 {
		t.Fatalf("presence probes = %d, want 0", ts.exists.Load())
	}
	// The second read writes nothing (the stamp stays where the hand set it).
	if _, err := e.dbh.Write.ExecContext(context.Background(), `UPDATE blobs SET missing_at = 5 WHERE hash = ?`, hash); err != nil {
		t.Fatal(err)
	}
	if status, _, _ := getRaw(t, e, attURL); status != 404 {
		t.Fatalf("a removed attachment must not stream (second read): %d", status)
	}
	if _, missingAt, _ := tallyLedgerFlags(t, e, hash); missingAt != 5 {
		t.Fatalf("the second miss wrote again (missing_at=%d, want 5)", missingAt)
	}
	// The status endpoint (a fresh Build) reads the ledger: partial.
	status, _, sbody := getJSON(t, e, "/api/v1/projects/rep/testruns/"+id+"/report")
	if status != 200 {
		t.Fatalf("report status = %d: %v", status, sbody)
	}
	if data, _ := sbody["data"].(map[string]any); data["synthesis_ok"] != "partial" {
		t.Fatalf("synthesis_ok after the flagging read = %v, want partial", data["synthesis_ok"])
	}
}

// TestP11ReportMountSnapshotRequests: on a snapshot-linked run the page
// costs no storage request, every mount request that needs the bytes
// costs exactly one GET, and the mount's answers are what they were.
func TestP11ReportMountSnapshotRequests(t *testing.T) {
	t.Parallel()
	e, ts := newTallyEnv(t, false)
	id := seedEmbedded(t, e, "rep", "run-1", false)
	body := putSnapshot(t, e, "rep", id, "report-snapshot.zip")
	base := "/testruns/" + id + "/report/"

	// A page load: the named styles' shell and a data fetch, and the
	// status API — none reaches the store.
	if status, _, _ := getRaw(t, e, base+"awesome/"); status != 200 && status != 503 {
		t.Fatalf("awesome shell = %d", status)
	}
	if status, _, _ := getRaw(t, e, base+"awesome/widgets/statistic.json"); status != 200 {
		t.Fatalf("data fetch = %d", status)
	}
	if status, _, _ := getJSON(t, e, "/api/v1/projects/rep/testruns/"+id+"/report"); status != 200 {
		t.Fatalf("status = %d", status)
	}
	if ts.gets.Load() != 0 || ts.exists.Load() != 0 {
		t.Fatalf("a page load issued gets=%d exists=%d, want 0 and 0", ts.gets.Load(), ts.exists.Load())
	}

	// The download: one GET, the zip, its ETag.
	status, hdr, got := getRaw(t, e, base)
	if status != 200 || string(got) != string(body) {
		t.Fatalf("download = %d (%d bytes, want %d)", status, len(got), len(body))
	}
	etag := hdr.Get("ETag")
	if etag == "" {
		t.Fatal("no ETag on the snapshot download")
	}
	if n := ts.gets.Load(); n != 1 {
		t.Fatalf("the download issued %d GETs, want 1", n)
	}

	// A sub-path: the takeover 404, after one GET (the open is the probe).
	status, _, got = getRaw(t, e, base+"some-style/x.json")
	if status != 404 || !strings.Contains(string(got), "the uploaded snapshot (a zip download)") {
		t.Fatalf("sub-path = %d %s, want the takeover 404", status, got)
	}
	if n := ts.gets.Load(); n != 2 {
		t.Fatalf("the sub-path issued %d GETs, want 1", n-1)
	}

	// A matching If-None-Match: 304, after one GET.
	req, err := http.NewRequest(http.MethodGet, e.ts.URL+base, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("If-None-Match", etag)
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != 304 {
		t.Fatalf("If-None-Match = %d, want 304", resp.StatusCode)
	}
	if n := ts.gets.Load(); n != 3 {
		t.Fatalf("the 304 issued %d GETs, want 1", n-2)
	}
	if ts.exists.Load() != 0 {
		t.Fatalf("the mount issued %d HEADs, want 0", ts.exists.Load())
	}

	// A gone snapshot: the mount's stale-link 404 with its guidance, byte
	// for byte; its sub-path answers the stale link too (the open failed
	// before the takeover could answer).
	if err := e.store.Delete(context.Background(), "blobs/"+sha256Hex(body)); err != nil {
		t.Fatal(err)
	}
	const staleMsg = "the report_snapshot link is stale"
	const staleGuidance = "the linked snapshot is not registered for this testRun or was pruned; re-import with --include-report or clear the property; the named styles (/report/awesome/, /report/testorama/) stay available"
	status, _, got = getRaw(t, e, base)
	if status != 404 || !strings.Contains(string(got), staleMsg) || !strings.Contains(string(got), staleGuidance) {
		t.Fatalf("gone snapshot = %d %s, want the stale-link 404 with its guidance", status, got)
	}
	status, _, got = getRaw(t, e, base+"some-style/x.json")
	if status != 404 || !strings.Contains(string(got), staleMsg) || strings.Contains(string(got), "the uploaded snapshot (a zip download)") {
		t.Fatalf("gone snapshot's sub-path = %d %s, want the stale link, not the takeover", status, got)
	}
}

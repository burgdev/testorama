package server_test

// it_access_stamp_test.go — the access stamp's server pins (openspec
// add-access-aware-retention, design §7.8, §7.12-14, §7.19): the closed
// list of stamping call sites, table-driven over the run-scoped routes
// and the byte planes; the conditional 304 and the memoized answer still
// stamp; a listing, a miss and a denial stamp nothing; the stamp written
// end to end holds the sweep; and Close flushes the last cadence.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/storage"
)

// stampOf reads one run's access stamp (unix seconds; 0 = never read).
func stampOf(t *testing.T, e *env, runID string) int64 {
	t.Helper()
	var stamp int64
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT last_accessed_at FROM testruns WHERE id = ?`, runID).Scan(&stamp); err != nil {
		t.Fatalf("run stamp %s: %v", runID, err)
	}
	return stamp
}

// resetStamp clears the run's stamp (the table's per-row isolation).
func resetStamp(t *testing.T, e *env, runID string) {
	t.Helper()
	if _, err := e.dbh.Write.ExecContext(context.Background(),
		`UPDATE testruns SET last_accessed_at = 0 WHERE id = ?`, runID); err != nil {
		t.Fatalf("reset stamp: %v", err)
	}
}

// flushStamps forces the recorder's flush (the cadence's test seam).
func flushStamps(t *testing.T, e *env) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := e.srv.FlushAccessStamps(ctx); err != nil {
		t.Fatalf("flush access stamps: %v", err)
	}
}

// firstAttachment returns the run's first live attachment row's (hash,
// ref) — the byte planes' fixture.
func firstAttachment(t *testing.T, e *env, runID string) (hash, ref string) {
	t.Helper()
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT hash, ref FROM attachments WHERE testrun_id = ? AND deleted_at IS NULL LIMIT 1`, runID).
		Scan(&hash, &ref); err != nil {
		t.Fatalf("fixture attachment of %s: %v", runID, err)
	}
	return hash, ref
}

// firstResult returns the run's first result id.
func firstResult(t *testing.T, e *env, runID string) string {
	t.Helper()
	var id string
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT id FROM test_results WHERE testrun_id = ? ORDER BY seq LIMIT 1`, runID).Scan(&id); err != nil {
		t.Fatalf("fixture result of %s: %v", runID, err)
	}
	return id
}

// TestAccessStampRunReadSurfacesIT pins design §7.19's first half: each
// family in §2.2's closed list stamps the run where the handler resolves
// it (the compare read stamps BOTH runs). One table, one row per route:
// the stamp is cleared, the route is hit, the flush lands, the stamp
// must carry the read.
func TestAccessStampRunReadSurfacesIT(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	id := seedEmbedded(t, e, "p1", "access-routes", false)
	base := seedEmbedded(t, e, "p1", "access-base", false)
	res := firstResult(t, e, id)
	hash, _ := firstAttachment(t, e, id)

	routes := []struct {
		name string
		path string
	}{
		{"the run detail", "/api/v1/projects/p1/testruns/" + id},
		{"the result list", "/api/v1/projects/p1/testruns/" + id + "/results"},
		{"the results tree", "/api/v1/projects/p1/testruns/" + id + "/results/tree?group_by=suite"},
		{"the failure groups", "/api/v1/projects/p1/testruns/" + id + "/failure-groups"},
		{"the report status", "/api/v1/projects/p1/testruns/" + id + "/report"},
		{"the compare read", "/api/v1/projects/p1/testruns/" + id + "/compare?base=" + base},
		{"the run artifacts list", "/api/v1/projects/p1/testruns/" + id + "/artifacts"},
		{"the result document", "/api/v1/projects/p1/testruns/" + id + "/results/" + res + "/document"},
		{"the result attachments", "/api/v1/projects/p1/testruns/" + id + "/results/" + res + "/attachments"},
		{"the report viewer mount", "/testruns/" + id + "/report/"},
		{"the report viewer data file", "/testruns/" + id + "/report/awesome/data/history-trend.json"},
		{"the per-result viewer", "/testruns/" + id + "/results/" + res + "/report/"},
		{"the bare attachment shell", "/testruns/" + id + "/attachments/" + hash},
	}
	for _, rt := range routes {
		t.Run(rt.name, func(t *testing.T) {
			resetStamp(t, e, id)
			resetStamp(t, e, base)
			status, _, _ := getRaw(t, e, rt.path)
			if status != 200 && status != 304 {
				t.Fatalf("%s answered %d", rt.name, status)
			}
			flushStamps(t, e)
			if got := stampOf(t, e, id); got == 0 {
				t.Fatalf("%s did not stamp the run (the flush landed nothing)", rt.name)
			}
			// The compare read stamps BOTH runs it read.
			if strings.Contains(rt.path, "/compare") && stampOf(t, e, base) == 0 {
				t.Fatalf("the compare read did not stamp the base run")
			}
		})
	}
}

// TestAccessStampBytePlanesIT pins design §7.19's second half: each byte
// plane stamps the objects it serves beside the run — the blob row by
// (org, hash) for a blob-keyed ref, the pack row by the ref's key for a
// packed member.
func TestAccessStampBytePlanesIT(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	id := seedEmbedded(t, e, "p1", "access-bytes", false)
	hash, ref := firstAttachment(t, e, id)
	org, _, _ := storage.BlobKeyParts(ref)

	// blobStamp reads the blob row's stamp (0 = never read).
	blobStamp := func() int64 {
		var stamp int64
		if err := e.dbh.Read.QueryRowContext(context.Background(),
			`SELECT last_accessed_at FROM blobs WHERE org_id = ? AND hash = ?`, org, hash).Scan(&stamp); err != nil {
			t.Fatalf("blob stamp: %v", err)
		}
		return stamp
	}

	// The report viewer's attachment bytes (serveAttachmentRow): the run
	// beside the blob.
	resetStamp(t, e, id)
	if status, _, _ := getRaw(t, e, "/testruns/"+id+"/report/awesome/data/attachments/"+hash); status != 200 {
		t.Fatalf("the attachment bytes answered %d", status)
	}
	flushStamps(t, e)
	if stampOf(t, e, id) == 0 {
		t.Fatal("the attachment read did not stamp the run")
	}
	if blobStamp() == 0 {
		t.Fatal("the attachment read did not stamp the blob row")
	}

	// The /files plane's blob-keyed serve (serveFileBytes): the blob row.
	if _, err := e.dbh.Write.ExecContext(context.Background(),
		`UPDATE blobs SET last_accessed_at = 0 WHERE hash = ?`, hash); err != nil {
		t.Fatal(err)
	}
	if status, _, _ := getRaw(t, e, "/files/"+ref); status != 200 {
		t.Fatalf("the /files serve answered %d", status)
	}
	flushStamps(t, e)
	if blobStamp() == 0 {
		t.Fatal("the /files serve did not stamp the blob row")
	}

	// The run-artifact body (handleRunArtifactBody): the run beside the
	// object its row names (the ref read off the row the handler just had
	// the service resolve).
	artID := "art-access"
	if _, err := e.dbh.Write.ExecContext(context.Background(), e.dbh.Rebind(
		`INSERT INTO run_artifacts (rid, id, org_id, project_id, testrun_id, kind, name, mime, size, content, hash, ref, source, created_at)
		 VALUES (1, ?, ?, 'p1', ?, 'attachment', 'shot.png', 'image/png', ?, '', ?, ?, 'api', ?)`),
		artID, org, id, 0, hash, ref, time.Now().UnixMilli()); err != nil {
		t.Fatalf("seed run artifact: %v", err)
	}
	resetStamp(t, e, id)
	if _, err := e.dbh.Write.ExecContext(context.Background(),
		`UPDATE blobs SET last_accessed_at = 0 WHERE hash = ?`, hash); err != nil {
		t.Fatal(err)
	}
	if status, _, _ := getRaw(t, e, "/api/v1/projects/p1/testruns/"+id+"/artifacts/"+artID); status != 200 {
		t.Fatalf("the run-artifact body answered %d", status)
	}
	flushStamps(t, e)
	if stampOf(t, e, id) == 0 {
		t.Fatal("the run-artifact body did not stamp the run")
	}
	if blobStamp() == 0 {
		t.Fatal("the run-artifact body did not stamp the blob row its ref names")
	}

	// The comment attachment (handleCommentAttachment): the blob row by
	// (org, hash) — the comment plane's read of the blob the comment's
	// ref names.
	caseID := collabSeedCase(t, e, "p1", "r1", "Access stamp case")
	png := []byte{0x89, 'P', 'N', 'G', 1, 2, 3, 4}
	sum := sha256.Sum256(png)
	cHash := hex.EncodeToString(sum[:])
	_, one := collabComment(t, e, "p1", caseID, "attached", map[string]any{
		"name": "c.png", "mime": "image/png", "data": b64(png),
	})
	cmID, _ := one["data"].(map[string]any)["id"].(string)
	if cmID == "" {
		t.Fatalf("the comment id is missing from %v", one)
	}
	if _, err := e.dbh.Write.ExecContext(context.Background(),
		`UPDATE blobs SET last_accessed_at = 0 WHERE hash = ?`, cHash); err != nil {
		t.Fatal(err)
	}
	if status, _, _ := getRaw(t, e, "/api/v1/projects/p1/testcases/"+caseID+"/comments/"+cmID+"/attachments/"+cHash); status != 200 {
		t.Fatalf("the comment attachment answered %d", status)
	}
	flushStamps(t, e)
	var cStamp int64
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT last_accessed_at FROM blobs WHERE hash = ?`, cHash).Scan(&cStamp); err != nil {
		t.Fatal(err)
	}
	if cStamp == 0 {
		t.Fatal("the comment attachment read did not stamp the blob row")
	}
}

// TestAccessStamp304AndMemoizedIT pins design §7.13: a conditional
// request answered 304 and a request served from the memoized snapshot
// both land the run's stamp (the stamp lands before any cache branch).
func TestAccessStamp304AndMemoizedIT(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	id := seedEmbedded(t, e, "p1", "access-cache", false)

	// The finished-run data cache: the first GET answers 200 with an
	// ETag; the second, conditional, answers 304 — and stamps.
	path := "/api/v1/projects/p1/testruns/" + id + "/results"
	status, hdr, _ := getRaw(t, e, path)
	if status != 200 {
		t.Fatalf("the first read answered %d", status)
	}
	etag := hdr.Get("ETag")
	if etag == "" {
		t.Fatal("the finished-run read carried no ETag (the cache plane is off?)")
	}
	// Drain the first read's touched entry (the 304 pin must see ONLY the
	// conditional request's stamp — a leftover entry would mask it).
	flushStamps(t, e)
	resetStamp(t, e, id)
	req, _ := http.NewRequest(http.MethodGet, e.ts.URL+path, nil)
	req.Header.Set("If-None-Match", etag)
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusNotModified {
		t.Fatalf("the conditional read answered %d, want 304", resp.StatusCode)
	}
	flushStamps(t, e)
	if stampOf(t, e, id) == 0 {
		t.Fatal("a conditional 304 did not stamp the run (the stamp must land before the cache branch)")
	}

	// The memoized snapshot: the same synthesized data file twice — the
	// second build is the memo; it stamps too.
	dataPath := "/testruns/" + id + "/report/awesome/data/history-trend.json"
	if status, _, _ := getRaw(t, e, dataPath); status != 200 {
		t.Fatalf("the first data read answered %d", status)
	}
	flushStamps(t, e)
	resetStamp(t, e, id)
	if status, _, _ := getRaw(t, e, dataPath); status != 200 {
		t.Fatalf("the memoized data read answered %d", status)
	}
	flushStamps(t, e)
	if stampOf(t, e, id) == 0 {
		t.Fatal("a memoized-snapshot answer did not stamp the run")
	}
}

// TestAccessStampListingMissDenialIT pins design §7.14: the runs list, a
// miss (the id is unknown) and a denial (no credentials on the auth
// plane) stamp nothing — the refusal and the miss resolved nothing.
func TestAccessStampListingMissDenialIT(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	id := seedEmbedded(t, e, "p1", "access-negative", false)

	// The runs list answers many runs: it stamps nothing.
	flushStamps(t, e)
	if status, _, _ := getRaw(t, e, "/api/v1/projects/p1/testruns"); status != 200 {
		t.Fatalf("the runs list answered %d", status)
	}
	flushStamps(t, e)
	if got := stampOf(t, e, id); got != 0 {
		t.Fatalf("the runs list stamped the runs: %d", got)
	}
	// An unknown id is a miss: it stamps nothing.
	if status, _, _ := getRaw(t, e, "/api/v1/projects/p1/testruns/run_nope"); status != 404 {
		t.Fatalf("the miss answered %d, want 404", status)
	}
	flushStamps(t, e)
	var n int
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM testruns WHERE last_accessed_at != 0`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("a miss stamped %d runs", n)
	}
	// A denial on the auth plane (the keys mode): the middleware refuses
	// before any handler resolves anything.
	ae := newAuthEnv(t, nil)
	seedProj(t, ae.dbh, "alpha")
	aID := cmpUploadAlpha(t, ae, "access-denied", []map[string]any{
		{"name": "S.deny", "fullName": "S.deny", "status": "passed", "start": 1, "stop": 2},
	})
	req, _ := http.NewRequest(http.MethodGet,
		ae.ts.URL+"/api/v1/projects/alpha/testruns/"+aID, nil)
	req.Header.Set("Authorization", "Bearer not-a-token")
	resp, err := ae.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("the denied read answered %d, want 401", resp.StatusCode)
	}
	fctx, fcancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer fcancel()
	if err := ae.srv.FlushAccessStamps(fctx); err != nil {
		t.Fatal(err)
	}
	var aStamp int64
	if err := ae.dbh.Read.QueryRowContext(context.Background(),
		`SELECT last_accessed_at FROM testruns WHERE id = ?`, aID).Scan(&aStamp); err != nil {
		t.Fatal(err)
	}
	if aStamp != 0 {
		t.Fatalf("the denied read stamped the run: %d", aStamp)
	}
}

// TestAccessStampHoldsTheSweepIT pins design §7.8 end to end: an API
// read with the recorder wired, the flush forced, the sweep holds the
// run past a TTL it would otherwise take — the plumbing (handler →
// touched set → flush → column → the sweep's effective access) whole.
func TestAccessStampHoldsTheSweepIT(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	id := seedEmbedded(t, e, "p1", "access-hold", false)

	// A minimal valid ladder whose testrun TTL (7d) the backdated run
	// (20d old) is past; the grace at 14. Never-read, the run would die
	// (its write is 20d old — the ops cell §7.1 pins that); READ, its
	// effective access is the read — held.
	if _, err := e.dbh.Write.ExecContext(context.Background(),
		`UPDATE testruns SET created_at = ? WHERE id = ?`,
		time.Now().Add(-20*24*time.Hour).UnixMilli(), id); err != nil {
		t.Fatal(err)
	}
	ladder := func(grace int) ops.Ladder {
		return ops.Ladder{
			AttachmentsLargeDays: 1, AttachmentsDays: 1,
			RawPassedDays: 1, RawFailedDays: 5, ResultGraceDays: 1,
			TestRunDays: 7, LargeSizeBytes: 128, AccessGraceDays: grace,
		}
	}
	view := ops.RetentionView{Global: ladder(14), Projects: map[string]ops.ProjectRetention{}}

	// THE READ: the run's detail, then the flush.
	// Two newer runs so the org keep-floor does not shield the 20-day-old
	// run (the floor shields the newest 2 non-live runs org-wide).
	seedEmbedded(t, e, "p1", "access-hold-f1", false)
	seedEmbedded(t, e, "p1", "access-hold-f2", false)
	if status, _, _ := getRaw(t, e, "/api/v1/projects/p1/testruns/"+id); status != 200 {
		t.Fatalf("the detail read answered %d", status)
	}
	flushStamps(t, e)
	if stampOf(t, e, id) == 0 {
		t.Fatal("the read's stamp did not land with the flush")
	}
	// The sweep holds the read run past its TTL.
	if _, err := ops.RunGC(context.Background(), e.dbh, e.store, view, ops.GCOptions{}); err != nil {
		t.Fatal(err)
	}
	if n := countRuns(t, e, id); n != 1 {
		t.Fatal("the read run must be HELD past its TTL while the grace stands")
	}
	// The grace off (0): the age-only ladder takes the run (the stamp
	// exists but the ladder is access-blind).
	view.Global = ladder(0)
	if _, err := ops.RunGC(context.Background(), e.dbh, e.store, view, ops.GCOptions{}); err != nil {
		t.Fatal(err)
	}
	if n := countRuns(t, e, id); n != 0 {
		t.Fatal("the grace at 0 must be the age-only ladder: the run dies on age alone")
	}
}

// TestAccessStampCloseFlushesIT pins design §7.12: a read within the
// last cadence, the server closes (no flush called by hand — the 60 s
// cadence has not ticked), and the close's final flush lands the stamp.
func TestAccessStampCloseFlushesIT(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	id := seedEmbedded(t, e, "p1", "access-close", false)

	if status, _, _ := getRaw(t, e, "/api/v1/projects/p1/testruns/"+id); status != 200 {
		t.Fatalf("the detail read answered %d", status)
	}
	if got := stampOf(t, e, id); got != 0 {
		t.Fatalf("the read must not have written the column yet (the cadence has not ticked): %d", got)
	}
	// Close: the final flush lands the last cadence's stamps.
	e.srv.Close()
	if got := stampOf(t, e, id); got == 0 {
		t.Fatal("the close's final flush did not land the stamp")
	}
}

// countRuns reports whether the run's row still stands.
func countRuns(t *testing.T, e *env, id string) int {
	t.Helper()
	var n int
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM testruns WHERE id = ?`, id).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// TestAccessStampPackedMemberIT pins the storage delta's scenario "A pack
// member's read stamps the pack": each byte plane that serves a member
// stamps the pack's row.
func TestAccessStampPackedMemberIT(t *testing.T) {
	t.Parallel()
	e, _ := newPackEnv(t)
	id, shot := packedUpload(t, e, "p1", "access-pack")
	hash := hashHex(shot)
	ref := attachmentRef(t, e, id, hash)
	if !storage.IsPackRef(ref) {
		t.Fatalf("the fixture attachment is not packed: %q", ref)
	}
	for _, path := range []string{
		"/testruns/" + id + "/report/awesome/data/attachments/" + hash,
		"/files/" + ref,
	} {
		if _, err := e.dbh.Write.ExecContext(context.Background(),
			`UPDATE raw_packs SET last_accessed_at = 0`); err != nil {
			t.Fatal(err)
		}
		if status, _, _ := getRaw(t, e, path); status != 200 {
			t.Fatalf("%s answered %d", path, status)
		}
		flushStamps(t, e)
		var stamp int64
		if err := e.dbh.Read.QueryRowContext(context.Background(),
			`SELECT last_accessed_at FROM raw_packs WHERE testrun_id = ?`, id).Scan(&stamp); err != nil {
			t.Fatal(err)
		}
		if stamp == 0 {
			t.Fatalf("%s did not stamp the pack row", path)
		}
	}
}

// TestAccessStampResultReadsThroughVirtualIT: the result list, its CSV,
// the tree and the failure groups stamp the run they resolve through a
// virtual project's URL too; a run outside the members stamps nothing.
func TestAccessStampResultReadsThroughVirtualIT(t *testing.T) {
	t.Parallel()
	e, vp := vresEnv(t)
	stamp := func(run string) int64 {
		fctx, fcancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer fcancel()
		if err := e.srv.FlushAccessStamps(fctx); err != nil {
			t.Fatal(err)
		}
		var at int64
		if err := e.dbh.Read.QueryRowContext(context.Background(),
			`SELECT last_accessed_at FROM testruns WHERE id = ?`, run).Scan(&at); err != nil {
			t.Fatal(err)
		}
		if _, err := e.dbh.Write.ExecContext(context.Background(),
			`UPDATE testruns SET last_accessed_at = 0`); err != nil {
			t.Fatal(err)
		}
		return at
	}
	for _, tail := range []string{"/results", "/results?format=csv", "/results/tree?group_by=suite", "/failure-groups"} {
		req, _ := http.NewRequest(http.MethodGet, e.ts.URL+"/api/v1/projects/"+vp+"/testruns/rv-two"+tail, nil)
		req.Header.Set("Authorization", "Bearer "+adminToken)
		resp, err := e.client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != 200 {
			t.Fatalf("%s through the virtual URL answered %d", tail, resp.StatusCode)
		}
		if stamp("rv-two") == 0 {
			t.Errorf("%s through the virtual URL did not stamp the run", tail)
		}
	}
	if status, _, _ := e.admin("GET", "/api/v1/projects/"+vp+"/testruns/rv-out/results", nil); status != 404 {
		t.Fatalf("the outsider's run answered %d, want 404", status)
	}
	if stamp("rv-out") != 0 {
		t.Error("a refused read stamped the outsider's run")
	}
}

// TestAccessStampRefusedResultReadsIT: a run the reader is not shown (a
// hidden run without ?show=hidden) answers 404 and stamps nothing.
func TestAccessStampRefusedResultReadsIT(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	id := seedEmbedded(t, e, "p1", "access-hidden", false)
	if _, err := e.dbh.Write.ExecContext(context.Background(),
		`UPDATE testruns SET hidden = 1 WHERE id = ?`, id); err != nil {
		t.Fatal(err)
	}
	for _, tail := range []string{"/results", "/results/tree?group_by=suite", "/failure-groups"} {
		resetStamp(t, e, id)
		if status, _, _ := getRaw(t, e, "/api/v1/projects/p1/testruns/"+id+tail); status != 404 {
			t.Fatalf("%s of a hidden run answered %d, want 404", tail, status)
		}
		flushStamps(t, e)
		if stampOf(t, e, id) != 0 {
			t.Errorf("the refused %s stamped the run", tail)
		}
	}
}

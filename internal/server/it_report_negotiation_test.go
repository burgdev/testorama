// Integration tests for the standalone /report/ URL negotiation
// (add-ui-refactor D0): a testRun carrying a report-snapshot artifact
// serves THAT zip at the mount (as-is download — decision in design
// notes); without one the vendored synthesized mount answers unchanged,
// metric-s2 augmentation hook intact. Adversarial cases: cross-run blob
// links and pruned blobs never serve foreign or fabricated bytes.
package server_test

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/rand"
	"net/http"
	"strings"
	"testing"
	"time"
)

// putSnapshot writes a snapshot zip into blob storage and registers it in
// upload_files for the testRun — the same write path the remote-import
// job will use (staging write → blob store → run-level artifact registry
// row + report_snapshot property link).
func putSnapshot(t *testing.T, e *env, project, testRun, filename string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("index.html")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte("<html>uploaded pre-generated report</html>")); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	body := buf.Bytes()
	obj, err := e.store.Put(context.Background(), "blobs/"+sha256Hex(body), bytes.NewReader(body))
	if err != nil {
		t.Fatalf("put snapshot blob: %v", err)
	}
	now := time.Now().UnixMilli()
	var batchID string
	if err := e.dbh.Write.QueryRowContext(context.Background(), e.dbh.Rebind(
		`INSERT INTO upload_batches (id, project_id, testrun_id, live, transform_skipped, created_at, completed_at)
		 VALUES (?, ?, ?, 0, 0, ?, ?) RETURNING id`),
		"batch-snap-"+testRun, project, testRun, now, now).Scan(&batchID); err != nil {
		t.Fatalf("insert snapshot batch: %v", err)
	}
	if _, err := e.dbh.Write.ExecContext(context.Background(), e.dbh.Rebind(
		`INSERT INTO upload_files (id, batch_id, testrun_id, project_id, filename, version,
		 content_hash, size, storage_key, status, detail, created_at)
		 VALUES (?, ?, ?, ?, ?, 1, ?, ?, ?, 'stored', '', ?)`),
		"uf-"+testRun, batchID, testRun, project, filename, obj.Hash, obj.Size, obj.Key, now); err != nil {
		t.Fatalf("insert snapshot upload_files row: %v", err)
	}
	// The link property (source api — last writer wins, same as setProp).
	if _, err := e.dbh.Write.ExecContext(context.Background(),
		`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES (?, 'report_snapshot', ?, 'api')
		 ON CONFLICT (testrun_id, key, source) DO UPDATE SET value = excluded.value`,
		testRun, obj.Key); err != nil {
		t.Fatalf("set report_snapshot prop: %v", err)
	}
	return body
}

func TestReportSnapshotNegotiation(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	id := seedEmbedded(t, e, "rep", "snap-1", false)

	// Baseline: no snapshot → the BASE path serves the TESTORAMA style
	// directly (D0.4: default, no redirect — it is the SPA shell, not the
	// vendored app), while the AWESOME style keeps the pre-namespace
	// vendored mount: metric-s2 augmentation hook and brand intact.
	status, hdr, body := getRaw(t, e, "/testruns/"+id+"/report/")
	if status != 200 || hdr.Get("Content-Type") != "text/html; charset=utf-8" {
		t.Fatalf("base style shell: status=%d ct=%q", status, hdr.Get("Content-Type"))
	}
	if strings.Contains(string(body), "window.allureReportOptions") {
		t.Error("base shell renders the vendored app — the default style is testorama, served directly")
	}
	status, hdr, body = getRaw(t, e, "/testruns/"+id+"/report/awesome/")
	if status != 200 || !strings.Contains(string(body), "window.allureReportOptions") {
		t.Fatalf("vendored shell: status=%d", status)
	}
	// The metric-s2 augmentation hook was RETIRED (user call, web parity
	// round): the vendored pane renders its own report, no injected
	// metric cards — the per-result `testorama` annotation still ships
	// in the data files for the composed pane.
	if strings.Contains(string(body), "__testoramaMetrics") {
		t.Error("retired metric augmentation hook still present in the vendored shell")
	}
	if !strings.Contains(hdr.Get("Content-Security-Policy"), "nonce-") {
		t.Error("shell CSP nonce missing")
	}

	// Attach a snapshot: the SAME URL now serves the artifact as-is.
	zipBytes := putSnapshot(t, e, "rep", id, "report-snapshot.zip")
	status, hdr, body = getRaw(t, e, "/testruns/"+id+"/report/")
	if status != 200 {
		t.Fatalf("snapshot mount: status=%d body=%s", status, body)
	}
	if hdr.Get("Content-Type") != "application/zip" {
		t.Errorf("content-type = %q, want application/zip", hdr.Get("Content-Type"))
	}
	if cd := hdr.Get("Content-Disposition"); !strings.HasPrefix(cd, "attachment;") {
		t.Errorf("content-disposition = %q, want attachment (never rendered inline)", cd)
	}
	if hdr.Get("X-Content-Type-Options") != "nosniff" || hdr.Get("Content-Security-Policy") != "default-src 'none'" {
		t.Errorf("inert-download headers missing: nosniff=%q csp=%q",
			hdr.Get("X-Content-Type-Options"), hdr.Get("Content-Security-Policy"))
	}
	if !bytes.Equal(body, zipBytes) {
		t.Error("served bytes differ from the uploaded snapshot (round-trip must be byte-identical)")
	}

	// Takeover precedence (D0.4): the artifact owns ONLY the base path —
	// the named styles stay available beside it (awesome = the vendored
	// app, testorama = the composed SPA shell).
	status, _, body = getRaw(t, e, "/testruns/"+id+"/report/awesome/")
	if status != 200 || !strings.Contains(string(body), "window.allureReportOptions") {
		t.Errorf("awesome style under takeover = %d, want the vendored shell (always available)", status)
	}
	status, _, body = getRaw(t, e, "/testruns/"+id+"/report/testorama/")
	if status != 200 || strings.Contains(string(body), "window.allureReportOptions") {
		t.Errorf("testorama style under takeover = %d, want the SPA shell", status)
	}

	// Content-addressed ETag + revalidation.
	etag := hdr.Get("ETag")
	if etag == "" {
		t.Fatal("snapshot download carries no ETag")
	}
	req, _ := http.NewRequest(http.MethodGet, e.ts.URL+"/testruns/"+id+"/report/", nil)
	req.Header.Set("If-None-Match", etag)
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusNotModified {
		t.Errorf("snapshot revalidation = %d, want 304", resp.StatusCode)
	}

	// index.html alias serves the same download; sub-paths do not exist
	// (the snapshot is not expanded into a static tree).
	status, _, body = getRaw(t, e, "/testruns/"+id+"/report/index.html")
	if status != 200 || !bytes.Equal(body, zipBytes) {
		t.Errorf("index.html alias = %d (bytes match: %v)", status, bytes.Equal(body, zipBytes))
	}
	status, _, body = getRaw(t, e, "/testruns/"+id+"/report/widgets/statistic.json")
	if status != 404 || !strings.Contains(string(body), "snapshot") {
		t.Errorf("sub-path under snapshot = %d %s, want 404 naming the snapshot", status, body)
	}

	// The report-status API routes on the artifact mode.
	status, _, body = getRaw(t, e, "/api/v1/projects/rep/testruns/"+id+"/report")
	if status != 200 {
		t.Fatalf("report status: %d %s", status, body)
	}
	if !strings.Contains(string(body), `"mode":"artifact"`) {
		t.Errorf("report status = %s, want mode artifact", body)
	}

	// The per-result viewer is NOT negotiated away: single-result mounts
	// stay synthesized (the snapshot is a run-level artifact).
	var rid string
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT id FROM test_results WHERE testrun_id = ? AND is_latest = 1 LIMIT 1`, id).Scan(&rid); err != nil {
		t.Fatal(err)
	}
	status, _, body = getRaw(t, e, "/testruns/"+id+"/results/"+rid+"/report/")
	if status != 200 || !strings.Contains(string(body), "window.allureReportOptions") {
		t.Errorf("per-result viewer under snapshot run = %d, want synthesized shell", status)
	}
}

func TestReportSnapshotOwnershipIsEnforced(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	runA := seedEmbedded(t, e, "rep", "own-a", false)
	runB := seedEmbedded(t, e, "rep", "own-b", false)

	// runB legitimately carries a snapshot…
	snap := putSnapshot(t, e, "rep", runB, "report-snapshot.zip")
	status, _, body := getRaw(t, e, "/testruns/"+runB+"/report/")
	if status != 200 || !bytes.Equal(body, snap) {
		t.Fatalf("runB snapshot = %d", status)
	}
	// …but its storage key must not be readable through runA: link it there
	// WITHOUT an upload_files row for runA (the ownership rule).
	var key string
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT storage_key FROM upload_files WHERE testrun_id = ?`, runB).Scan(&key); err != nil {
		t.Fatal(err)
	}
	if _, err := e.dbh.Write.ExecContext(context.Background(),
		`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES (?, 'report_snapshot', ?, 'api')
		 ON CONFLICT (testrun_id, key, source) DO UPDATE SET value = excluded.value`,
		runA, key); err != nil {
		t.Fatal(err)
	}
	status, _, body = getRaw(t, e, "/testruns/"+runA+"/report/")
	if status != 404 || !strings.Contains(string(body), "stale") {
		t.Errorf("cross-run blob link = %d %s, want 404 stale (never the foreign bytes)", status, body)
	}

	// A link to a nonexistent blob is stale too (pruned snapshot).
	var junk [32]byte
	_, _ = rand.Read(junk[:])
	fakeRef := "blobs/" + sha256Hex(junk[:])
	if _, err := e.dbh.Write.ExecContext(context.Background(),
		`INSERT INTO upload_files (id, batch_id, testrun_id, project_id, filename, version,
		 content_hash, size, storage_key, status, detail, created_at)
		 SELECT ?, batch_id, ?, project_id, 'gone.zip', 2, ?, 1, ?, 'stored', '', 0 FROM upload_files WHERE testrun_id = ? LIMIT 1`,
		"uf-gone-"+runA, runA, "deadbeef", fakeRef, runA); err != nil {
		t.Fatalf("seed gone-file row: %v", err)
	}
	if _, err := e.dbh.Write.ExecContext(context.Background(),
		`UPDATE testrun_properties SET value = ? WHERE testrun_id = ? AND key = 'report_snapshot'`,
		fakeRef, runA); err != nil {
		t.Fatal(err)
	}
	status, _, _ = getRaw(t, e, "/testruns/"+runA+"/report/")
	if status != 404 {
		t.Errorf("pruned-blob link = %d, want 404 stale", status)
	}
}

// TestReportViewerDimsFilteredSynthesis pins the D6 filtered synthesis at
// the serving edge: ?dims= narrows the viewer's data files over the
// label/env/param vocabulary, the filtered ETag differs, and the
// unfiltered default stays byte-identical.
func TestReportViewerDimsFilteredSynthesis(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	id := seedEmbedded(t, e, "rep", "dims-1", false)

	// Unfiltered baseline.
	status, hdr0, base := getRaw(t, e, "/testruns/"+id+"/report/awesome/widgets/statistic.json")
	if status != 200 {
		t.Fatalf("baseline statistic: %d", status)
	}
	etag0 := hdr0.Get("ETag")

	// Filter to the checkout case by label (fixture: severity blocker
	// labels the checkout case, whose LATEST attempt is the passed retry)
	// — total drops to 1, the login case drops out entirely.
	status, hdr1, filtered := getRaw(t, e, "/testruns/"+id+"/report/awesome/widgets/statistic.json?dims=severity=blocker")
	if status != 200 {
		t.Fatalf("filtered statistic: %d", status)
	}
	if !strings.Contains(string(filtered), `"total":1`) || !strings.Contains(string(filtered), `"passed":1`) ||
		strings.Contains(string(filtered), `"failed":`) {
		t.Errorf("filtered statistic = %s, want total=1 passed=1 (the checkout case only)", filtered)
	}
	if hdr1.Get("ETag") == etag0 {
		t.Error("filtered dataset shares the unfiltered ETag (304s would alias across filter sets)")
	}

	// Prefix vocabularies: label:, param: (fixture param env=staging on
	// the login case), env: (testRun property from environment.properties).
	for _, dim := range []string{"label:severity=blocker", "param:env=staging"} {
		status, _, body := getRaw(t, e, "/testruns/"+id+"/report/awesome/widgets/statistic.json?dims="+dim)
		if status != 200 || strings.Contains(string(body), `"total":0`) {
			t.Errorf("dims %s = %d %s", dim, status, body)
		}
	}
	// env: filter that matches nothing → empty-but-valid dataset.
	status, _, body := getRaw(t, e, "/testruns/"+id+"/report/awesome/widgets/statistic.json?dims=env:nope=void")
	if status != 200 {
		t.Errorf("empty env dims = %d %s", status, body)
	}

	// The tree narrows under the same filter (the wrapped viewer consumes
	// one dataset): unfiltered tree carries both fixture suites.
	status, _, treeAll := getRaw(t, e, "/testruns/"+id+"/report/awesome/widgets/default/tree.json")
	if status != 200 || !strings.Contains(string(treeAll), "Auth tests") || !strings.Contains(string(treeAll), "Shop tests") {
		t.Fatalf("unfiltered tree = %d", status)
	}
	status, _, treeOne := getRaw(t, e, "/testruns/"+id+"/report/awesome/widgets/default/tree.json?dims=severity=blocker")
	if status != 200 || strings.Contains(string(treeOne), "Auth tests") {
		t.Errorf("filtered tree = %d %s, want Shop tests only", status, treeOne)
	}

	// Unfiltered default after all of this: byte-identical, same ETag.
	status, hdr2, again := getRaw(t, e, "/testruns/"+id+"/report/awesome/widgets/statistic.json")
	if status != 200 || !bytes.Equal(again, base) || hdr2.Get("ETag") != etag0 {
		t.Error("unfiltered default changed after a filtered request")
	}

	// Malformed dims: 400 with guidance, never a half-filtered 200.
	status, _, body = getRaw(t, e, "/testruns/"+id+"/report/awesome/widgets/statistic.json?dims=novalue")
	if status != 400 || !strings.Contains(string(body), "key=value") {
		t.Errorf("malformed dims = %d %s, want 400 naming the pair shape", status, body)
	}
}

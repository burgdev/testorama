// Per-result synthesis tests (openspec: add-ui-complete): the single-result
// dataset shape (one leaf, retry chain, breadcrumbs), the golden fetch
// contract extension (the same vendored build fetches the same data-path
// set against the per-result snapshot), ETag discipline, and the
// attachment listing (incl. pruned blobs degrading to missed).
package reports_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/blobstore"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/reports"
	"github.com/burgdev/testorama/internal/storage"
)

// attemptsOf returns the fixture's checkout case attempts: the latest
// (passed retry) and the non-latest failed first attempt (which carries
// the screenshot attachment).
func attemptsOf(t *testing.T, snap *reports.Snapshot) (latest, failed *reports.ResultRow) {
	t.Helper()
	for i := range snap.Results {
		r := &snap.Results[i]
		if r.IsLatest {
			latest = r
		} else {
			failed = r
		}
	}
	if latest == nil || failed == nil {
		t.Fatalf("fixture should carry a latest attempt + one retry (latest=%v failed=%v)", latest != nil, failed != nil)
	}
	return latest, failed
}

func TestResultSnapshotShape(t *testing.T) {
	t.Parallel()
	e := newReportEnv(t)
	testRun := e.seed("res", "run-1", "main", false)
	syn := reports.NewSynthesizer(e.db, e.st)
	snap := e.build(testRun)
	latest, failed := attemptsOf(t, snap)

	rs, err := syn.ResultSnapshotFor(e.ctx, "", testRun, latest.ID)
	if err != nil {
		t.Fatalf("ResultSnapshotFor: %v", err)
	}

	// Exactly one tree leaf: the chosen attempt.
	if len(rs.Latest) != 1 || rs.Latest[0].ID != latest.ID {
		t.Fatalf("per-result Latest = %v, want exactly [%s]", rs.Latest, latest.ID)
	}
	// The retry chain rides along (both attempts of the case) — pinned
	// via the chosen attempt's detail (retriesCount + the retries array).
	if len(rs.Results) != 2 {
		t.Fatalf("per-result Results = %d attempts, want 2 (latest + retry)", len(rs.Results))
	}

	// Counters describe the ONE test: total=1, the chosen status=1, the
	// other statuses absent.
	data, err := rs.Data("widgets/statistic.json")
	if err != nil {
		t.Fatal(err)
	}
	var stat map[string]int64
	_ = json.Unmarshal(data, &stat)
	if stat["total"] != 1 || stat["retries"] != 1 {
		t.Errorf("per-result statistic = %v, want total=1 retries=1", stat)
	}
	if stat[latest.Status] != 1 {
		t.Errorf("per-result statistic[%s] = %d, want 1 (stat=%v)", latest.Status, stat[latest.Status], stat)
	}
	for _, st := range []string{"passed", "failed", "broken", "skipped", "unknown"} {
		if st == latest.Status {
			continue
		}
		if v, ok := stat[st]; ok && v != 0 {
			t.Errorf("per-result statistic leaks testRun-wide %s=%d", st, v)
		}
	}

	// Tree: exactly one leaf under the suite group — breadcrumbs survive.
	data, err = rs.Data("widgets/default/tree.json")
	if err != nil {
		t.Fatal(err)
	}
	var tree struct {
		Root struct {
			Leaves []string `json:"leaves"`
			Groups []string `json:"groups"`
		} `json:"root"`
		LeavesByID map[string]any            `json:"leavesById"`
		GroupsByID map[string]map[string]any `json:"groupsById"`
	}
	_ = json.Unmarshal(data, &tree)
	if len(tree.LeavesByID) != 1 {
		t.Errorf("per-result tree leaves = %d, want exactly 1", len(tree.LeavesByID))
	}
	if len(tree.GroupsByID) == 0 {
		t.Error("per-result tree lost the suite groups (breadcrumb metadata)")
	}

	// The chosen attempt's detail keeps its retry chain + breadcrumbs.
	data, err = rs.Data("data/test-results/" + latest.ID + ".json")
	if err != nil {
		t.Fatal(err)
	}
	var detail map[string]any
	_ = json.Unmarshal(data, &detail)
	if retries, _ := detail["retries"].([]any); len(retries) != 1 {
		t.Errorf("detail retries = %v, want the 1 sibling attempt", detail["retries"])
	}
	if n, _ := detail["retriesCount"].(float64); n != 1 {
		t.Errorf("detail retriesCount = %v, want 1", detail["retriesCount"])
	}
	if bc, _ := detail["breadcrumbs"].([]any); len(bc) == 0 {
		t.Error("detail lost breadcrumbs (suite path)")
	}

	// Retry-first view: opening the FAILED first attempt also works; the
	// leaf is that attempt.
	rs2, err := syn.ResultSnapshotFor(e.ctx, "", testRun, failed.ID)
	if err != nil {
		t.Fatalf("ResultSnapshotFor(retry attempt): %v", err)
	}
	if len(rs2.Latest) != 1 || rs2.Latest[0].ID != failed.ID {
		t.Fatalf("retry-first Latest = %v", rs2.Latest)
	}

	// Unknown result: the explicit miss, never a fabricated dataset.
	if _, err := syn.ResultSnapshotFor(e.ctx, "", testRun, "no-such-result"); !errors.Is(err, reports.ErrResultNotFound) {
		t.Errorf("unknown result err = %v, want ErrResultNotFound", err)
	}
}

// TestResultSnapshotGoldenContract extends the spec-06 golden fetch
// contract to the per-result variant: the SAME vendored build fetches the
// same data-path set; every concrete recorded path must synthesize valid
// JSON against the per-result snapshot, and the parametrized ids the
// pane's viewer fetches (the chosen result's detail, its case's env
// group, its attachment hash) must all resolve.
func TestResultSnapshotGoldenContract(t *testing.T) {
	t.Parallel()
	e := newReportEnv(t)
	testRun := e.seed("goldres", "run-1", "main", false)
	syn := reports.NewSynthesizer(e.db, e.st)
	snap := e.build(testRun)
	latest, _ := attemptsOf(t, snap)
	rs, err := syn.ResultSnapshotFor(e.ctx, "", testRun, latest.ID)
	if err != nil {
		t.Fatalf("ResultSnapshotFor: %v", err)
	}

	raw, err := os.ReadFile(filepath.Join("testdata", "golden-fetch-paths.json"))
	if err != nil {
		t.Fatalf("read golden fixture: %v", err)
	}
	var golden goldenFile
	if err := json.Unmarshal(raw, &golden); err != nil {
		t.Fatalf("parse golden fixture: %v", err)
	}
	if golden.VendoredVersion != reports.VendoredVersion {
		t.Fatalf("golden fixture records version %q but the vendored build is %q", golden.VendoredVersion, reports.VendoredVersion)
	}

	// Every concrete recorded path serves valid JSON from the per-result
	// snapshot too (same shell, same fetch set — no viewer fork).
	for _, dp := range golden.DataPaths {
		if strings.Contains(dp.Path, "{id}") {
			continue
		}
		data, err := rs.Data(dp.Path)
		if err != nil {
			t.Errorf("golden path %s against per-result snapshot: %v", dp.Path, err)
			continue
		}
		if !json.Valid(data) {
			t.Errorf("golden path %s: per-result bytes are not valid JSON", dp.Path)
		}
	}

	// Parametrized ids the pane's viewer fetches.
	if _, err := rs.Data("data/test-results/" + latest.ID + ".json"); err != nil {
		t.Errorf("chosen result detail: %v", err)
	}
	if _, err := rs.Data("data/test-env-groups/" + latest.CaseID + ".json"); err != nil {
		t.Errorf("case env group: %v", err)
	}
	for _, a := range latest.Attachments {
		rc, _, err := syn.AttachmentLive(e.ctx, testRun, a.Hash)
		if err != nil {
			t.Errorf("attachment %s does not resolve against the per-result snapshot: %v", a.Hash, err)
			continue
		}
		_ = rc.Close()
	}
	// A sibling case's result detail is NOT part of this dataset.
	if other := otherCaseID(snap, latest.CaseID); other != "" {
		if _, err := rs.Data("data/test-results/" + other + ".json"); err == nil {
			t.Error("a foreign case's detail must not resolve in the per-result dataset")
		}
	}
}

func otherCaseID(snap *reports.Snapshot, exclude string) string {
	for i := range snap.Latest {
		if snap.Latest[i].CaseID != exclude {
			return snap.Latest[i].ID
		}
	}
	return ""
}

// TestResultSnapshotETag pins the cache discipline: the per-result ETag is
// distinct from the testRun ETag, stable while inputs are unchanged, and
// moves when the testRun's stamp moves (a new attempt bumps result_seq).
func TestResultSnapshotETag(t *testing.T) {
	t.Parallel()
	e := newReportEnv(t)
	testRun := e.seed("etag", "run-1", "main", true) // live: appends allowed
	syn := reports.NewSynthesizer(e.db, e.st)
	snap := e.build(testRun)
	latest, _ := attemptsOf(t, snap)

	rs, err := syn.ResultSnapshotFor(e.ctx, "", testRun, latest.ID)
	if err != nil {
		t.Fatal(err)
	}
	testRunSnap, err := syn.SnapshotFor(e.ctx, "", testRun)
	if err != nil {
		t.Fatal(err)
	}
	if rs.ETag() == testRunSnap.ETag() {
		t.Fatal("per-result ETag must not collide with the testRun ETag")
	}

	// Memoized derivation: same inputs → same tag.
	rs2, err := syn.ResultSnapshotFor(e.ctx, "", testRun, latest.ID)
	if err != nil {
		t.Fatal(err)
	}
	if rs2.ETag() != rs.ETag() {
		t.Errorf("per-result ETag unstable across derivations: %s vs %s", rs.ETag(), rs2.ETag())
	}

	// A new attempt of the same case moves result_seq → the testRun stamp
	// moves → the per-result stamp moves with it.
	retry, err := os.ReadFile(filepath.Join("..", "ingest", "testdata", "allure2", "02-checkout-passed-retry-result.json"))
	if err != nil {
		t.Fatal(err)
	}
	e.appendToProject("etag", testRun, []ingest.FileInput{{
		Name: "10-another-retry-result.json",
		// Fresh stop time: the attempt must be REAL content (identical
		// bytes would dedupe per-run — fix-upload-dedup — and never move
		// the seq). The pattern tracks the fixture's stop timestamp.
		Content: []byte(strings.Replace(string(retry), `"stop": 1767139205200`, `"stop": 1767139305200`, 1)),
	}})
	rs3, err := syn.ResultSnapshotFor(e.ctx, "", testRun, latest.ID)
	if err != nil {
		t.Fatal(err)
	}
	if rs3.ETag() == rs.ETag() {
		t.Errorf("per-result ETag did not move after a new attempt: %s", rs.ETag())
	}
}

// TestAttachmentsFor covers the listing API backing the UI chips: shape,
// viewer URL, the empty case (no attachments), unknown ids, and the
// honest missed flag after a retention prune.
func TestAttachmentsFor(t *testing.T) {
	t.Parallel()
	e := newReportEnv(t)
	testRun := e.seed("atts", "run-1", "main", false)
	syn := reports.NewSynthesizer(e.db, e.st)
	snap := e.build(testRun)
	latest, failed := attemptsOf(t, snap)

	// The screenshot rides on the failed first attempt.
	items, err := syn.AttachmentsFor(e.ctx, "", testRun, failed.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("attachments = %d items, want 1: %+v", len(items), items)
	}
	a := items[0]
	if a.Name == "" || a.Mime != "image/png" || a.Size == 0 || a.Hash == "" {
		t.Errorf("attachment listing item incomplete: %+v", a)
	}
	if a.Missed {
		t.Error("attachment with a live blob must not be flagged missed")
	}
	if a.URL != "/testruns/"+testRun+"/report/awesome/data/attachments/"+a.Hash {
		t.Errorf("attachment URL = %q", a.URL)
	}

	// The latest attempt has no attachments: empty, never null, never an
	// error.
	none, err := syn.AttachmentsFor(e.ctx, "", testRun, latest.ID)
	if err != nil || len(none) != 0 {
		t.Errorf("attachment-free result: items=%v err=%v", none, err)
	}

	// Unknown ids stay explicit misses.
	if _, err := syn.AttachmentsFor(e.ctx, "", testRun, "no-such"); !errors.Is(err, reports.ErrResultNotFound) {
		t.Errorf("unknown result err = %v, want ErrResultNotFound", err)
	}
	if _, err := syn.AttachmentsFor(e.ctx, "other-project", testRun, latest.ID); !errors.Is(err, reports.ErrTestRunNotFound) {
		t.Errorf("foreign project err = %v, want ErrTestRunNotFound", err)
	}

	// The blob removed behind the ledger's back (an operator, a lost disk)
	// → the first live read answers not-streamed and FLAGS the row (the
	// server's store reads through blobstore.Reader — openspec
	// fix-storage-trust-registered-blobs, design §4/§6), and the NEXT
	// build reports the miss. Until then the data files still list the
	// attachment (R1: presence is never probed for).
	if err := e.st.Delete(e.ctx, failed.Attachments[0].Ref); err != nil {
		t.Fatalf("prune blob: %v", err)
	}
	if items, err := syn.AttachmentsFor(e.ctx, "", testRun, failed.ID); err != nil || len(items) != 1 || items[0].Missed {
		t.Fatalf("before any read the ledger still trusts the row: %+v %v", items, err)
	}
	synLive := reports.NewSynthesizer(e.db, blobstore.NewReader(e.st, e.db))
	if _, _, err := synLive.AttachmentLive(e.ctx, testRun, failed.Attachments[0].Hash); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("a removed attachment answered %v, want storage.ErrNotFound whole", err)
	}
	syn2 := reports.NewSynthesizer(e.db, blobstore.NewReader(e.st, e.db))
	items2, err := syn2.AttachmentsFor(e.ctx, "", testRun, failed.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(items2) != 1 || !items2[0].Missed {
		t.Fatalf("pruned blob must surface as missed after the read flagged it: %+v", items2)
	}
}

// TestLateAttachmentLinkageIsFresh pins the add-ui-complete fix: a blob
// that links to an already-counted result in a LATER batch does not move
// testRun counters or result_seq — the attachment stamp (count, max
// stored_at) must still move the memo/ETag so the snapshot serves the
// linked attachment, and the URL must stream the bytes live (the demo
// round hit exactly this: results batch → pane open → attachment batch →
// stale "missed" 404 while the blob demonstrably existed).
func TestLateAttachmentLinkageIsFresh(t *testing.T) {
	t.Parallel()
	e := newReportEnv(t)
	// Live testRun; first batch carries ONLY the result JSON (its attachment
	// ref is declared, the png has not arrived yet).
	res := allureFiles(e.t, "")
	var only []ingest.FileInput
	for _, f := range res {
		if strings.HasSuffix(f.Name, "01-checkout-failed-result.json") {
			only = append(only, f)
		}
	}
	if len(only) != 1 {
		t.Fatal("fixture checkout result not found")
	}
	out, aerr := e.svc.IngestBatch(e.ctx, model.DefaultOrgID, ingest.BatchRequest{
		Project: "late", ExternalRef: "late-run", Live: true, Files: only})
	if aerr != nil {
		t.Fatalf("ingest result batch: %d %s", aerr.Status, aerr.Message)
	}
	testRun := out.TestRunID
	syn := reports.NewSynthesizer(e.db, e.st)

	// Snapshot mid-flight: the declared ref has no row yet.
	snap1, err := syn.SnapshotFor(e.ctx, "", testRun)
	if err != nil {
		t.Fatal(err)
	}
	var failed *reports.ResultRow
	for i := range snap1.Results {
		if snap1.Results[i].Status == "failed" {
			failed = &snap1.Results[i]
		}
	}
	if failed == nil {
		t.Fatal("no failed attempt in the first batch")
	}
	if len(failed.Attachments) != 0 {
		t.Fatalf("pre-arrival snapshot should list no attachments, got %d", len(failed.Attachments))
	}

	// The attachment arrives in its own batch (late linkage by source name).
	var png ingest.FileInput
	for _, f := range allureFiles(e.t, "") {
		if strings.HasSuffix(f.Name, "screenshot-1-attachment.png") {
			png = f
		}
	}
	if png.Name == "" {
		t.Fatal("fixture png not found")
	}
	e.appendToProject("late", testRun, []ingest.FileInput{png})

	// The stamp moves → the memo rebuilds → the snapshot lists the link
	// with missed=false, and the live URL streams the real bytes.
	snap2, err := syn.SnapshotFor(e.ctx, "", testRun)
	if err != nil {
		t.Fatal(err)
	}
	var linked *reports.ResultRow
	for i := range snap2.Results {
		if snap2.Results[i].Status == "failed" {
			linked = &snap2.Results[i]
		}
	}
	if linked == nil || len(linked.Attachments) != 1 {
		t.Fatalf("post-arrival snapshot should list the linked attachment, got %+v", linked)
	}
	if linked.Attachments[0].Missing {
		t.Error("linked attachment must not be flagged missed (blob exists)")
	}
	if snap2.ETag() == snap1.ETag() {
		t.Error("attachment linkage must move the ETag (stale memo otherwise)")
	}
	rc, row, err := syn.AttachmentLive(e.ctx, testRun, linked.Attachments[0].Hash)
	if err != nil {
		t.Fatalf("live attachment lookup failed for a present blob: %v", err)
	}
	_ = rc.Close()
	if row.Mime != "image/png" {
		t.Errorf("live row mime = %q, want image/png", row.Mime)
	}
	// Pruned-blob honesty: delete the object, the live lookup says no —
	// and through the server's store (blobstore.Reader) the read flags the
	// row, so the NEXT build misses it too.
	if err := e.st.Delete(e.ctx, linked.Attachments[0].Ref); err != nil {
		t.Fatal(err)
	}
	if _, _, err := syn.AttachmentLive(e.ctx, testRun, linked.Attachments[0].Hash); !errors.Is(err, storage.ErrNotFound) {
		t.Errorf("a pruned attachment answered %v, want storage.ErrNotFound whole", err)
	}
	synLive := reports.NewSynthesizer(e.db, blobstore.NewReader(e.st, e.db))
	if _, _, err := synLive.AttachmentLive(e.ctx, testRun, linked.Attachments[0].Hash); !errors.Is(err, storage.ErrNotFound) {
		t.Errorf("a pruned attachment answered %v through the verifying reader, want storage.ErrNotFound whole", err)
	}
	snap3 := e.build(testRun)
	if !snap3.Partial() {
		t.Error("the build after the flagging read must report the attachment missed (partial)")
	}
}

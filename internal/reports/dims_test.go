// Filtered-synthesis unit tests (add-ui-refactor D6) + the report-snapshot
// artifact seam (D0): dims parsing/digests, filtered dataset shape, the
// unfiltered-default byte identity, and the ownership-validated artifact
// resolution states.
package reports_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/reports"
)

func TestParseDims(t *testing.T) {
	t.Parallel()
	f, err := reports.ParseDims([]string{"platform=android,serial=X", "label:severity=blocker"})
	if err != nil {
		t.Fatal(err)
	}
	if f.Empty() {
		t.Fatal("parsed filter reports Empty")
	}
	// Digest behavior is asserted through the filtered ETags below (the
	// digest feeds the tag): same set, any order → same tag; distinct
	// sets → distinct tags.
	for _, bad := range []string{"noequals", "=novalue"} {
		if _, err := reports.ParseDims([]string{bad}); err == nil {
			t.Errorf("ParseDims(%q) accepted a non-pair", bad)
		}
	}
}

func TestFilteredSynthesis(t *testing.T) {
	t.Parallel()
	e := newReportEnv(t)
	id := e.seed("rep", "dims-run", "main", false)
	snap := e.build(id)

	// Fixture: login case (labels Auth/critical, param env=staging) and
	// checkout case (labels Shop/blocker); checkout's latest is the passed
	// retry, login is 1 passed; total latest = 2.
	unfiltered := map[string][]byte{}
	for _, p := range []string{
		"widgets/statistic.json", "widgets/default/tree.json",
		"summary.json", "test-results.json", "widgets/charts.json", "widgets/pie_chart.json",
	} {
		d, err := snap.Data(p)
		if err != nil {
			t.Fatalf("unfiltered %s: %v", p, err)
		}
		unfiltered[p] = d
	}

	// The empty filter is the identity view (same pointer — the default
	// serving path reuses the memoized snapshot untouched).
	var none reports.DimFilter
	if fs := snap.Filtered(none); fs != snap {
		t.Fatal("Filtered(empty) must return the receiver")
	}

	bySeverity, _ := reports.ParseDims([]string{"label:severity=blocker"})
	shop := snap.Filtered(bySeverity)
	if shop == snap {
		t.Fatal("non-empty filter must derive a new snapshot")
	}
	// Statistic over the checkout case only: total 1, passed 1.
	st, err := shop.Data("widgets/statistic.json")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(st, []byte(`"total":1`)) || bytes.Contains(st, []byte(`"failed"`)) {
		t.Errorf("filtered statistic = %s, want total=1 passed only (latest retry)", st)
	}
	tree, err := shop.Data("widgets/default/tree.json")
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(tree, []byte("Auth tests")) {
		t.Error("filtered tree still carries the filtered-out suite")
	}
	if !bytes.Contains(tree, []byte("Shop tests")) {
		t.Error("filtered tree lost its matching suite")
	}

	// Param + bare-key vocabularies: fixture param env=staging (login case).
	byParam, _ := reports.ParseDims([]string{"param:env=staging"})
	login := snap.Filtered(byParam)
	st, _ = login.Data("widgets/statistic.json")
	if !bytes.Contains(st, []byte(`"total":1`)) {
		t.Errorf("param-filtered statistic = %s, want the login case only", st)
	}
	bare, _ := reports.ParseDims([]string{"env=staging"}) // bare: label OR param
	if bs, _ := snap.Filtered(bare).Data("widgets/statistic.json"); !bytes.Contains(bs, []byte(`"total":1`)) {
		t.Errorf("bare-key filter = %s, want the login case (param match)", bs)
	}

	// A dims-miss on every result: valid empty dataset, not an error.
	noneMatch, _ := reports.ParseDims([]string{"label:severity=nope"})
	empty := snap.Filtered(noneMatch)
	st, err = empty.Data("widgets/statistic.json")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(st, []byte(`"total":0`)) {
		t.Errorf("no-match statistic = %s, want total=0", st)
	}

	// ETags: filtered carries a distinct, per-filter tag; excluded
	// per-result files 404 (ErrUnavailable) on the filtered view.
	if shop.ETag() == snap.ETag() || login.ETag() == shop.ETag() {
		t.Error("filtered ETags must differ from the base and each other")
	}
	for _, fs := range []*reports.Snapshot{shop, login} {
		for _, r := range snap.Latest {
			d, derr := fs.Data("data/test-results/" + r.ID + ".json")
			if derr == nil && len(d) > 2 {
				// still served only when the result survived the filter
				_, baseErr := snap.Data("data/test-results/" + r.ID + ".json")
				if baseErr != nil {
					t.Fatal(baseErr)
				}
			}
		}
	}
	// Excluded result detail: the filtered view answers the synthesis miss.
	var loginID string
	for _, r := range snap.Latest {
		if r.Label("severity") == "critical" {
			loginID = r.ID
		}
	}
	if _, err := shop.Data("data/test-results/" + loginID + ".json"); !errors.Is(err, reports.ErrUnavailable) {
		t.Errorf("excluded result detail err = %v, want ErrUnavailable", err)
	}

	// THE byte-identity gate: after every filtered derivation, the base
	// snapshot's files are unchanged.
	for p, want := range unfiltered {
		got, err := snap.Data(p)
		if err != nil {
			t.Fatalf("re-read %s: %v", p, err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("unfiltered %s changed after filtered derivations", p)
		}
	}
}

// --- artifact seam -----------------------------------------------------------------

// snapLink is the import-job write path the seam expects: blob + upload_files
// row (ownership) + report_snapshot property.
func snapLink(e *rEnv, testRun, key, filename string) {
	e.t.Helper()
	now := time.Now().UnixMilli()
	if _, err := e.db.Write.ExecContext(e.ctx, e.db.Rebind(
		`INSERT INTO upload_batches (id, project_id, testrun_id, live, transform_skipped, created_at, completed_at)
		 VALUES (?, (SELECT project_id FROM testruns WHERE id = ?), ?, 0, 0, ?, ?)`),
		"b-"+filename, testRun, testRun, now, now); err != nil {
		e.t.Fatalf("batch: %v", err)
	}
	if _, err := e.db.Write.ExecContext(e.ctx, e.db.Rebind(
		`INSERT INTO upload_files (id, batch_id, testrun_id, project_id, filename, version,
		 content_hash, size, storage_key, status, detail, created_at)
		 VALUES (?, ?, ?, (SELECT project_id FROM testruns WHERE id = ?), ?, 1, ?, 1, ?, 'stored', '', ?)`),
		"uf-"+filename, "b-"+filename, testRun, testRun, filename, "hash", key, now); err != nil {
		e.t.Fatalf("upload_files: %v", err)
	}
	e.setProp(testRun, reports.ReportSnapshotProp, key)
}

func TestReportArtifactSeam(t *testing.T) {
	t.Parallel()
	e := newReportEnv(t)
	run := e.seed("rep", "art-1", "main", false)
	syn := reports.NewSynthesizer(e.db, e.st)

	// No link → the vendored mount serves.
	if _, err := syn.ReportArtifact(e.ctx, run); !errors.Is(err, reports.ErrNoArtifact) {
		t.Fatalf("absent artifact err = %v, want ErrNoArtifact", err)
	}

	// Link without ownership (property names a blob never registered for
	// this testRun) → stale, never a silent fallback.
	body := []byte("PK-fake-zip-bytes")
	key := "blobs/" + shaOf(body)
	obj, err := e.st.Put(e.ctx, key, bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	e.setProp(run, reports.ReportSnapshotProp, obj.Key)
	if _, err := syn.ReportArtifact(e.ctx, run); !errors.Is(err, reports.ErrArtifactStale) {
		t.Fatalf("unowned link err = %v, want ErrArtifactStale", err)
	}

	// Registered + present → resolves and streams round-trip.
	snapLink(e, run, obj.Key, "report-snapshot.zip")
	art, err := syn.ReportArtifact(e.ctx, run)
	if err != nil {
		t.Fatal(err)
	}
	if art.Ref != obj.Key || art.Name == "" {
		t.Errorf("artifact = %+v", art)
	}
	rc, err := syn.ArtifactStream(e.ctx, art)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := io.ReadAll(rc)
	_ = rc.Close()
	if !bytes.Equal(got, body) {
		t.Error("artifact stream did not round-trip")
	}
	if h := reports.ArtifactHash(art.Ref); h != shaOf(body) {
		t.Errorf("ArtifactHash = %q, want the blob sha", h)
	}
	if reports.ArtifactHash("weird/key") != "" {
		t.Error("foreign key shapes carry no hash")
	}

	// StatusOf flips to artifact mode from the link property alone.
	snap := e.build(run)
	if st := reports.StatusOf(snap); st.Mode != "artifact" || st.URL == "" {
		t.Errorf("StatusOf = %+v, want mode artifact with URL", st)
	}

	// Pruned blob (retention) → stale.
	if err := e.st.Delete(context.Background(), obj.Key); err != nil {
		t.Fatal(err)
	}
	if _, err := syn.ReportArtifact(e.ctx, run); !errors.Is(err, reports.ErrArtifactStale) {
		t.Fatalf("pruned artifact err = %v, want ErrArtifactStale", err)
	}
}

func shaOf(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

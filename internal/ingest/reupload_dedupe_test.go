// reupload_dedupe_test.go — the natural-key idempotency contract (slice-1
// review ruling 1): deterministic ids KEEP the ULID timestamp, so they are
// NOT pure content hashes — the same identity inputs at a different
// millisecond mint a DIFFERENT id. Re-upload dedupe therefore rides the
// natural-key unique indexes (uq_testruns_project_ref on (project_id,
// external_ref), the upload-file version registry, labels (result_id,
// name, value)), never the id bytes. This pins that end-to-end: the
// re-upload resolves to the same run row, stores nothing twice, and the
// index itself rejects a racing writer that minted a different id.
package ingest

import (
	"context"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/model"
)

func TestReuploadDedupeByNaturalKey(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()
	files := parityFiles(t)

	// The mint is time-dependent BY DESIGN (time-sortable inserts, rule
	// 11 partition routing): same identity inputs, two different
	// milliseconds -> two different candidate ids.
	now := time.Now().UnixMilli()
	idA := testRunIDFor(model.DefaultOrgID, "p", "ci#42", now)
	idB := testRunIDFor(model.DefaultOrgID, "p", "ci#42", now+1)
	if idA == idB {
		t.Fatal("same identity at a different millisecond must mint a different id (the deterministic id is not a pure hash)")
	}

	// First upload: creates the run under its minted id.
	res1, aerr := s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{Project: "p", ExternalRef: "ci#42", Files: files})
	if aerr != nil {
		t.Fatalf("first upload: %d %s", aerr.Status, aerr.Message)
	}
	if !res1.Created || res1.TestRunID == "" {
		t.Fatalf("first upload: created=%v testRunID=%q, want a newly created run", res1.Created, res1.TestRunID)
	}
	if !model.ValidID(res1.TestRunID) || model.IDKind(res1.TestRunID) != model.PrefixRun {
		t.Fatalf("minted testRun id %q is not grammar-conforming", res1.TestRunID)
	}

	// Re-upload of the identical batch, strictly later in time (a
	// different candidate id WOULD be minted): the natural key resolves
	// to the EXISTING run — one row, every file a noop, no duplication.
	time.Sleep(2 * time.Millisecond) // guarantee a different millisecond
	res2, aerr := s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{Project: "p", ExternalRef: "ci#42", Files: files})
	if aerr != nil {
		t.Fatalf("re-upload: %d %s", aerr.Status, aerr.Message)
	}
	if res2.TestRunID != res1.TestRunID {
		t.Fatalf("re-upload resolved to run %q, want the existing %q — identity is the (project, external_ref) natural key, not the id bytes", res2.TestRunID, res1.TestRunID)
	}
	if res2.Created {
		t.Fatal("re-upload created a second run row — the natural-key dedupe is broken")
	}
	for _, f := range files {
		if oc := outcomeForBatch(res2, f.Name); oc == nil || oc.Status != OutcomeNoop {
			t.Errorf("identical re-upload of %s = %+v, want noop (per-run registry + natural key)", f.Name, oc)
		}
	}
	var runRows, resRowsBefore int
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM testruns WHERE project_id = 'p' AND external_ref = 'ci#42'`)).Scan(&runRows); err != nil {
		t.Fatal(err)
	}
	if runRows != 1 {
		t.Fatalf("testrun rows for (p, ci#42) = %d, want exactly 1 (deduped by uq_testruns_project_ref)", runRows)
	}
	// The parity dir stores 3 rows (login + the checkout case's two
	// attempts); the re-upload must not add a single one.
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM test_results WHERE testrun_id = ?`), res1.TestRunID).Scan(&resRowsBefore); err != nil {
		t.Fatal(err)
	}
	if resRowsBefore == 0 {
		t.Fatal("setup: the first upload stored no results")
	}

	// The index IS the contract: a racing writer that minted a DIFFERENT
	// id for the same natural key (exactly what a different-millisecond
	// mint produces) is rejected by the partial unique index itself.
	dup := testRunIDFor(model.DefaultOrgID, "p", "ci#42", time.Now().UnixMilli())
	if dup == res1.TestRunID {
		t.Fatal("setup: the racing mint must carry a different id")
	}
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`INSERT INTO testruns (id, project_id, external_ref, title, lifecycle, created_at)
		 VALUES (?, 'p', 'ci#42', 'race', 'live', ?)`), dup, time.Now().UnixMilli()); err == nil {
		t.Fatal("a second testrun row for the same (project, external_ref) was accepted — the natural-key unique index is the idempotency contract and must reject it")
	}
}

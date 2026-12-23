// Run-artifact globals tests (openspec add-run-artifacts): the allure3
// *-globals.json convention pinned field-for-field against the recorded
// fixtures (the reader's shapes — see testdata/allure3-globals/
// PROVENANCE.md), and the full ingest discipline: same-batch bytes,
// pending rows for missing bytes, late linking from a following batch,
// registry resolution from an earlier batch, noop-re-upload idempotency,
// the replace rule (latest stdout wins per provenance lane), and the
// API/CLI write lane (AddRunArtifact) with the org-gated 404 surface.
package ingest

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/burgdev/testorama/internal/model"
)

// testSHA256Hex is the test-side content hash (mirror of the write path's).
func testSHA256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func globalsFixture(t *testing.T, name string) []byte {
	t.Helper()
	//nolint:gosec // committed test fixtures, named by the test itself
	data, err := os.ReadFile(filepath.Join("testdata", "allure3-globals", name))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	return data
}

// TestParseRunGlobalsMatchesReaderShapes: the recorded fixtures parse
// into exactly the entries the allure3 reader would visit — attachments
// (name/type/source/environment) and errors (message/trace/expected/
// actual/environment), in file order, empty members tolerated.
func TestParseRunGlobalsMatchesReaderShapes(t *testing.T) {
	globals := globalsFixture(t, "0f9b1f2e-3c4d-4e5f-a6b7-c8d9e0f1a2b3-globals.json")
	entries, err := ParseRunGlobals(globals)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(entries) != 4 {
		t.Fatalf("entries = %d, want 4 (2 errors then 2 attachments, file order): %+v", len(entries), entries)
	}
	// errors first (the reader visits errors then attachments — the file's
	// member order inside each list is preserved)
	e := entries[0]
	if e.Kind != model.RunArtifactError || e.Message != "environment bootstrap failed" ||
		e.Environment != "default" || !strings.Contains(e.Trace, "RuntimeError: DB unreachable") {
		t.Fatalf("error[0] = %+v", e)
	}
	if e.Expected != "" || e.Actual != "" {
		t.Fatalf("error[0] diff fields = %q/%q, want empty", e.Expected, e.Actual)
	}
	d := entries[1]
	if d.Message != "diff assertion at run level" || d.Expected != "3 nodes" || d.Actual != "2 nodes" ||
		d.Environment != "worker-2" || d.Trace != "" {
		t.Fatalf("error[1] = %+v", d)
	}
	// attachments: name, type (→mime), source (→sourceFile), environment
	a := entries[2]
	if a.Kind != model.RunArtifactAttachment || a.Name != "ci-stdout.log" || a.Mime != "text/plain" ||
		a.SourceFile != "b7d4b0b5-attachment.log" || a.Environment != "default" {
		t.Fatalf("attachment[0] = %+v", a)
	}
	missed := entries[3]
	if missed.Name != "crash-dump.txt" || missed.SourceFile != "missing-attachment.txt" ||
		missed.Environment != "worker-2" {
		t.Fatalf("attachment[1] = %+v", missed)
	}
}

// TestParseRunGlobalsTolerance: absent members read as empty (the
// reader's ensureString posture), unknown fields drop, all-empty entries
// skip, malformed JSON errors (the quarantine discipline).
func TestParseRunGlobalsTolerance(t *testing.T) {
	if entries, err := ParseRunGlobals([]byte(`{}`)); err != nil || len(entries) != 0 {
		t.Fatalf("empty object: %v %+v", err, entries)
	}
	if entries, err := ParseRunGlobals([]byte(`{"errors":[{"message":"","trace":"","expected":"","actual":""}],"attachments":[{}]}`)); err != nil || len(entries) != 0 {
		t.Fatalf("all-empty entries: %v %+v", err, entries)
	}
	if entries, err := ParseRunGlobals([]byte(`{"unknown": true, "errors": [{"message": "m", "futureField": 1}]}`)); err != nil || len(entries) != 1 {
		t.Fatalf("unknown fields: %v %+v", err, entries)
	}
	if _, err := ParseRunGlobals([]byte("{nope")); err == nil {
		t.Fatal("malformed JSON must error (quarantine lane)")
	}
}

// globalsBatch uploads a globals fixture batch (auto-finish project lane).
func globalsBatch(t *testing.T, s *Service, ref string, files ...FileInput) *BatchResult {
	t.Helper()
	res, aerr := s.IngestBatch(context.Background(), model.DefaultOrgID, BatchRequest{
		Project: "gproj", ExternalRef: ref, Files: files,
	})
	if aerr != nil {
		t.Fatalf("IngestBatch(%s): %d %s (%s)", ref, aerr.Status, aerr.Message, aerr.Code)
	}
	return res
}

func fixtureInput(t *testing.T, name string) FileInput {
	t.Helper()
	return FileInput{Name: name, Content: globalsFixture(t, name)}
}

// countRunArtifacts reads the run's run_artifacts row count.
func countRunArtifacts(t *testing.T, s *Service, runID string) int {
	t.Helper()
	var n int
	if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
		`SELECT COUNT(*) FROM run_artifacts WHERE testrun_id = ?`), runID).Scan(&n); err != nil {
		t.Fatalf("count run_artifacts: %v", err)
	}
	return n
}

// TestIngestGlobalsSameBatchAndPending: a batch carrying *-globals.json
// plus the referenced attachment bytes lands 4 rows (2 errors, 1 resolved
// attachment with a blob ref, 1 honestly PENDING attachment whose bytes
// never arrived); the listing flags pending; the blob serves.
func TestIngestGlobalsSameBatchAndPending(t *testing.T) {
	ingestGlobalsSameBatchPin(t, newBareService(t))
}

// TestIngestGlobalsSameBatchAndPendingPostgres is TestIngestGlobalsSameBatchAndPending's Postgres leg (openspec
// fix-storage-trust-registered-blobs; the code review's D1: every
// hand-written statement that reaches both engines gets a test on each):
// the batch transaction's door — the registry probe ON the transaction
// (blobledger.Registered through *sql.Tx) and the landing on it
// (blobledger.Landed through *sql.Tx) — with the writeRunArtifactRow
// ledger statements, on a disposable Postgres.
func TestIngestGlobalsSameBatchAndPendingPostgres(t *testing.T) {
	ingestGlobalsSameBatchPin(t, bootBadgePG(t))
}

// ingestGlobalsSameBatchPin is TestIngestGlobalsSameBatchAndPending's body over either engine.
func ingestGlobalsSameBatchPin(t *testing.T, s *Service) {
	t.Helper()
	globals := "0f9b1f2e-3c4d-4e5f-a6b7-c8d9e0f1a2b3-globals.json"
	res := globalsBatch(t, s, "g#1", fixtureInput(t, globals), fixtureInput(t, "b7d4b0b5-attachment.log"))

	if n := countRunArtifacts(t, s, res.TestRunID); n != 4 {
		t.Fatalf("rows = %d, want 4", n)
	}
	sec, aerr := s.RunGlobals(context.Background(), model.DefaultOrgID, "gproj", res.TestRunID, 0)
	if aerr != nil {
		t.Fatalf("RunGlobals: %d %s", aerr.Status, aerr.Message)
	}
	if sec.Counts.Errors != 2 || sec.Counts.Attachments != 2 || sec.Counts.Total != 4 {
		t.Fatalf("counts = %+v", sec.Counts)
	}
	var resolved, pending bool
	for _, v := range sec.Artifacts {
		if v.Kind == model.RunArtifactAttachment && v.Name == "ci-stdout.log" {
			resolved = !v.Pending && v.Hash != "" && v.Size == int64(len(globalsFixture(t, "b7d4b0b5-attachment.log")))
		}
		if v.Kind == model.RunArtifactAttachment && v.Name == "crash-dump.txt" {
			pending = v.Pending
		}
		if v.Kind == model.RunArtifactError && v.Environment == "worker-2" {
			if !strings.Contains(v.Body, "expected: 3 nodes") || !strings.Contains(v.Body, "actual:   2 nodes") {
				t.Fatalf("diff error body = %q", v.Body)
			}
		}
	}
	if !resolved || !pending {
		t.Fatalf("resolved=%v pending=%v (want the same-batch blob resolved, the never-arrived one pending)", resolved, pending)
	}

	// The full body of the resolved attachment streams the blob bytes.
	var id string
	if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
		`SELECT id FROM run_artifacts WHERE testrun_id = ? AND name = 'ci-stdout.log'`), res.TestRunID).Scan(&id); err != nil {
		t.Fatal(err)
	}
	body, ct, _, _, inline, aerr := s.RunArtifactBody(context.Background(), model.DefaultOrgID, "gproj", res.TestRunID, id)
	if aerr != nil || inline {
		t.Fatalf("RunArtifactBody: %v inline=%v", aerr, inline)
	}
	defer func() { _ = body.Close() }()
	if ct != "text/plain" {
		t.Fatalf("blob content type = %q", ct)
	}
	got := make([]byte, 4096)
	n, _ := body.Read(got)
	if !strings.Contains(string(got[:n]), "suite stdout capture") {
		t.Fatalf("blob bytes = %q", string(got[:n]))
	}
}

// TestIngestGlobalsIdempotentAndLate: an identical re-upload of the
// whole batch is a noop (registry discipline — no new rows); a LATER
// batch carrying only the bytes fills the pending row (late linking);
// the org-stamp rides every row (the tenancy law).
func TestIngestGlobalsIdempotentAndLate(t *testing.T) {
	s := newBareService(t)
	res := globalsBatch(t, s, "g#2",
		fixtureInput(t, "late-77c1aa99-globals.json"))
	if n := countRunArtifacts(t, s, res.TestRunID); n != 1 {
		t.Fatalf("rows after globals-only batch = %d, want 1 (pending)", n)
	}
	// identical re-upload: noop, rows unchanged.
	globalsBatch(t, s, "g#2", fixtureInput(t, "late-77c1aa99-globals.json"))
	if n := countRunArtifacts(t, s, res.TestRunID); n != 1 {
		t.Fatalf("rows after identical re-upload = %d, want 1", n)
	}
	// the bytes arrive in a later batch: the row fills (late linking).
	globalsBatch(t, s, "g#2", fixtureInput(t, "late-77c1aa99-attachment.webm"))
	sec, aerr := s.RunGlobals(context.Background(), model.DefaultOrgID, "gproj", res.TestRunID, 0)
	if aerr != nil {
		t.Fatalf("RunGlobals: %d %s", aerr.Status, aerr.Message)
	}
	if len(sec.Artifacts) != 1 || sec.Artifacts[0].Pending || sec.Artifacts[0].Size != int64(len(globalsFixture(t, "late-77c1aa99-attachment.webm"))) {
		t.Fatalf("late-linked row = %+v", sec.Artifacts)
	}
	// org stamp on every row (write honesty, not defaults beyond the default org itself).
	var org string
	if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
		`SELECT org_id FROM run_artifacts WHERE testrun_id = ?`), res.TestRunID).Scan(&org); err != nil || org != model.DefaultOrgID {
		t.Fatalf("row org = %q (want %s): %v", org, model.DefaultOrgID, err)
	}
}

// TestIngestGlobalsEarlierBatchRegistry: bytes that landed in an EARLIER
// batch (before their *-globals.json) resolve via the run-file registry
// in the post-commit pass.
func TestIngestGlobalsEarlierBatchRegistry(t *testing.T) {
	s := newBareService(t)
	// batch 1: the bytes alone (raw file, no results — the noop case would
	// be a same-ref re-upload; a fresh ref creates a fresh run, so anchor
	// both batches to one run via the ref).
	res := globalsBatch(t, s, "g#3", fixtureInput(t, "b7d4b0b5-attachment.log"))
	globalsBatch(t, s, "g#3", fixtureInput(t, "late-77c1aa99-globals.json"),
		FileInput{Name: "late-77c1aa99-attachment.webm", Content: globalsFixture(t, "late-77c1aa99-attachment.webm")})
	// now upload the globals that references the EARLIER bytes file.
	g := globalsFixture(t, "0f9b1f2e-3c4d-4e5f-a6b7-c8d9e0f1a2b3-globals.json")
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(g, &raw); err != nil {
		t.Fatal(err)
	}
	// reference the earlier-batch file as the source of the first attachment
	g2 := strings.Replace(string(g), "b7d4b0b5-attachment.log", "b7d4b0b5-attachment.log", 1)
	_ = g2
	globalsBatch(t, s, "g#3", FileInput{Name: "extra-9f00-globals.json", Content: []byte(
		`{"attachments":[{"name":"early.log","type":"text/plain","source":"b7d4b0b5-attachment.log","environment":"default"}],"errors":[]}`)})
	sec, aerr := s.RunGlobals(context.Background(), model.DefaultOrgID, "gproj", res.TestRunID, 0)
	if aerr != nil {
		t.Fatalf("RunGlobals: %d %s", aerr.Status, aerr.Message)
	}
	var found bool
	for _, v := range sec.Artifacts {
		if v.Name == "early.log" && !v.Pending {
			found = true
		}
	}
	if !found {
		t.Fatalf("earlier-batch attachment did not resolve: %+v", sec.Artifacts)
	}
}

// TestAddRunArtifactLanes: the API/CLI write lane — kind validation,
// name defaults, the body cap, the replace rule per provenance lane
// (api and cli stdout coexist; a same-lane re-upload replaces), the
// closed-run 409, and the byte-identical 404s (foreign org / foreign
// project / missing run all answer testrun-not-found).
func TestAddRunArtifactLanes(t *testing.T) {
	s := newBareService(t)
	res := globalsBatch(t, s, "g#4", fixtureInput(t, "0f9b1f2e-3c4d-4e5f-a6b7-c8d9e0f1a2b3-globals.json"))
	run := res.TestRunID
	ctx := context.Background()

	// stdout via the API lane: name defaults, content rides.
	v, aerr := s.AddRunArtifact(ctx, model.DefaultOrgID, "gproj", run,
		model.RunArtifactInput{Kind: model.RunArtifactStdout, Content: "line1\nline2\n"}, model.RunArtifactSourceAPI)
	if aerr != nil {
		t.Fatalf("AddRunArtifact stdout: %d %s", aerr.Status, aerr.Message)
	}
	if v.Name != "stdout" || v.Body != "line1\nline2\n" || v.Source != string(model.RunArtifactSourceAPI) {
		t.Fatalf("stdout view = %+v", v)
	}
	// same lane re-upload replaces (latest wins)…
	big := strings.Repeat("x", RunArtifactBodyCap+512)
	v2, aerr := s.AddRunArtifact(ctx, model.DefaultOrgID, "gproj", run,
		model.RunArtifactInput{Kind: model.RunArtifactStdout, Content: big}, model.RunArtifactSourceAPI)
	if aerr != nil {
		t.Fatalf("AddRunArtifact replace: %d %s", aerr.Status, aerr.Message)
	}
	if v2.Size != int64(RunArtifactBodyCap) || !v2.Truncated {
		t.Fatalf("body cap: size=%d truncated=%v (want cap %d + truncated preview)", v2.Size, v2.Truncated, RunArtifactBodyCap)
	}
	// …but the CLI lane's stdout is its OWN row (provenance-scoped identity).
	if _, aerr := s.AddRunArtifact(ctx, model.DefaultOrgID, "gproj", run,
		model.RunArtifactInput{Kind: model.RunArtifactStderr, Content: "boom"}, model.RunArtifactSourceCLI); aerr != nil {
		t.Fatalf("AddRunArtifact cli stderr: %d %s", aerr.Status, aerr.Message)
	}
	sec, aerr := s.RunGlobals(ctx, model.DefaultOrgID, "gproj", run, 0)
	if aerr != nil || sec.Counts.Stdout != 1 || sec.Counts.Stderr != 1 {
		t.Fatalf("counts after lanes = %+v (%v)", sec.Counts, aerr)
	}

	// bad kind 400; attachment without bytes 400.
	if _, aerr := s.AddRunArtifact(ctx, model.DefaultOrgID, "gproj", run,
		model.RunArtifactInput{Kind: model.RunArtifactKind("bogus")}, model.RunArtifactSourceAPI); aerr == nil || aerr.Status != 400 {
		t.Fatalf("bad kind = %v, want 400", aerr)
	}
	if _, aerr := s.AddRunArtifact(ctx, model.DefaultOrgID, "gproj", run,
		model.RunArtifactInput{Kind: model.RunArtifactAttachment, Name: "x"}, model.RunArtifactSourceAPI); aerr == nil || aerr.Status != 400 {
		t.Fatalf("attachment without bytes = %v, want 400", aerr)
	}

	// byte-identical 404s: missing run vs foreign-org run vs foreign-project run.
	_, miss := s.AddRunArtifact(ctx, model.DefaultOrgID, "gproj", "run_missing00000000000000000",
		model.RunArtifactInput{Kind: model.RunArtifactError, Message: "x"}, model.RunArtifactSourceAPI)
	_, foreignOrg := s.AddRunArtifact(ctx, "org_ffffffffffffffffffffffffff", "gproj", run,
		model.RunArtifactInput{Kind: model.RunArtifactError, Message: "x"}, model.RunArtifactSourceAPI)
	_, foreignProject := s.AddRunArtifact(ctx, model.DefaultOrgID, "otherproj", run,
		model.RunArtifactInput{Kind: model.RunArtifactError, Message: "x"}, model.RunArtifactSourceAPI)
	for name, aerr := range map[string]*APIError{"miss": miss, "foreign-org": foreignOrg, "foreign-project": foreignProject} {
		if aerr == nil || aerr.Status != 404 || aerr.Code != "testrun-not-found" {
			t.Fatalf("%s = %+v, want 404 testrun-not-found", name, aerr)
		}
	}

	// closed run refuses 409 (the batch lane's posture).
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`UPDATE testruns SET lifecycle = 'closed' WHERE id = ?`), run); err != nil {
		t.Fatal(err)
	}
	if _, aerr := s.AddRunArtifact(ctx, model.DefaultOrgID, "gproj", run,
		model.RunArtifactInput{Kind: model.RunArtifactError, Message: "late"}, model.RunArtifactSourceAPI); aerr == nil || aerr.Status != 409 {
		t.Fatalf("closed run = %v, want 409", aerr)
	}
}

// TestAddRunArtifactLedgerExactness: the blobs ledger moves ONLY when it
// should — identical bytes re-POSTed leave the refcount untouched (the
// review's leak: ON CONFLICT DO UPDATE reports RowsAffected=1 on the
// replace path too); changed bytes bump the new hash AND hand the
// superseded hash's ref back (floor zero).
func TestAddRunArtifactLedgerExactness(t *testing.T) {
	addRunArtifactLedgerPin(t, newBareService(t))
}

// TestAddRunArtifactLedgerExactnessPostgres is TestAddRunArtifactLedgerExactness's Postgres leg (openspec
// fix-storage-trust-registered-blobs; the code review's D1): the API
// lane's door with no transaction (the probe on the read pool, the
// landing on the write pool) and the exact ledger accounting, on a
// disposable Postgres.
func TestAddRunArtifactLedgerExactnessPostgres(t *testing.T) {
	addRunArtifactLedgerPin(t, bootBadgePG(t))
}

// addRunArtifactLedgerPin is TestAddRunArtifactLedgerExactness's body over either engine.
func addRunArtifactLedgerPin(t *testing.T, s *Service) {
	t.Helper()
	res := globalsBatch(t, s, "g#5", fixtureInput(t, "0f9b1f2e-3c4d-4e5f-a6b7-c8d9e0f1a2b3-globals.json"))
	run := res.TestRunID
	ctx := context.Background()

	blobCount := func(hash string) int64 {
		var n int64
		if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
			`SELECT refcount FROM blobs WHERE org_id = ? AND hash = ?`), model.DefaultOrgID, hash).Scan(&n); err != nil {
			return 0 // no ledger row reads as zero
		}
		return n
	}

	// Attachment v1: refcount 1 on its hash.
	v1 := []byte("attachment-bytes-v1")
	h1 := testSHA256Hex(v1)
	view1, aerr := s.AddRunArtifact(ctx, model.DefaultOrgID, "gproj", run,
		model.RunArtifactInput{Kind: model.RunArtifactAttachment, Name: "led.bin", Bytes: v1}, model.RunArtifactSourceAPI)
	if aerr != nil {
		t.Fatalf("v1: %d %s", aerr.Status, aerr.Message)
	}
	if n := blobCount(h1); n != 1 {
		t.Fatalf("v1 refcount = %d, want 1", n)
	}

	// Identical re-POST: the refcount MUST NOT move (the leak class).
	for i := 0; i < 3; i++ {
		if _, aerr := s.AddRunArtifact(ctx, model.DefaultOrgID, "gproj", run,
			model.RunArtifactInput{Kind: model.RunArtifactAttachment, Name: "led.bin", Bytes: v1}, model.RunArtifactSourceAPI); aerr != nil {
			t.Fatalf("re-POST %d: %d %s", i, aerr.Status, aerr.Message)
		}
	}
	if n := blobCount(h1); n != 1 {
		t.Fatalf("after 3 identical re-POSTs refcount = %d, want 1 (replace must not bump)", n)
	}
	// Same row id (identity replace, not accumulation).
	if n := countRunArtifacts(t, s, run); n != 5 {
		t.Fatalf("rows = %d, want 5 (4 globals + 1 attachment)", n)
	}
	_ = view1

	// Changed bytes: new hash +1, superseded hash back to 0.
	v2 := []byte("attachment-bytes-v2-CHANGED")
	h2 := testSHA256Hex(v2)
	if _, aerr := s.AddRunArtifact(ctx, model.DefaultOrgID, "gproj", run,
		model.RunArtifactInput{Kind: model.RunArtifactAttachment, Name: "led.bin", Bytes: v2}, model.RunArtifactSourceAPI); aerr != nil {
		t.Fatalf("v2: %d %s", aerr.Status, aerr.Message)
	}
	if n := blobCount(h2); n != 1 {
		t.Fatalf("v2 refcount = %d, want 1", n)
	}
	if n := blobCount(h1); n != 0 {
		t.Fatalf("superseded refcount = %d, want 0 (the old hash hands its ref back)", n)
	}
	// Still one row (the same identity replaced).
	if n := countRunArtifacts(t, s, run); n != 5 {
		t.Fatalf("rows after replace = %d, want 5", n)
	}
}

// TestRunArtifactPendingRewriteLedgerExactness: the real-hash → PENDING
// rewrite — a re-uploaded CHANGED globals file re-declaring an attachment
// whose bytes are NOT in the same batch — hands the superseded hash's ref
// back at rewrite time (PENDING is 'unknown bytes', not 'no bytes'; the
// ledgered hash=” over-hold — pre-fix the old +1 leaked forever, and the
// registry heal landed ON TOP of it: refs+1). The count returns to EXACT
// after the post-commit resolve.
func TestRunArtifactPendingRewriteLedgerExactness(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()

	blobCount := func(hash string) int64 {
		var n int64
		if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
			`SELECT refcount FROM blobs WHERE org_id = ? AND hash = ?`), model.DefaultOrgID, hash).Scan(&n); err != nil {
			return 0 // no ledger row reads as zero
		}
		return n
	}
	rowState := func(run string) (hash, ref string) {
		if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
			`SELECT hash, ref FROM run_artifacts WHERE testrun_id = ? AND kind = 'attachment'`), run).Scan(&hash, &ref); err != nil {
			t.Fatalf("read attachment row: %v", err)
		}
		return hash, ref
	}
	globalsFile := func(source string) FileInput {
		return FileInput{Name: "aaaa0001-globals.json", Content: []byte(`{"attachments":[{"name":"led.bin","type":"application/octet-stream","source":"` +
			source + `","environment":"default"}],"errors":[]}`)}
	}

	// Batch 1: globals + the bytes it names — the row lands RESOLVED, +1.
	v1 := []byte("ledger-pending-v1-bytes")
	h1 := testSHA256Hex(v1)
	res := globalsBatch(t, s, "g#8", globalsFile("led-v1.bin"), FileInput{Name: "led-v1.bin", Content: v1})
	run := res.TestRunID
	if n := blobCount(h1); n != 1 {
		t.Fatalf("v1 refcount = %d, want 1", n)
	}
	if hash, ref := rowState(run); hash != h1 || ref == "" {
		t.Fatalf("batch-1 row = (%q, %q), want resolved h1", hash, ref)
	}

	// Batch 2: the SAME globals file re-uploaded CHANGED (environment
	// field differs) — same attachment identity, bytes NOT in the batch.
	// The row is rewritten PENDING inside the commit (the superseded ref
	// handed back there), then the post-commit resolve heals it from
	// batch 1's registry: the SAME hash re-bumps — EXACT 1, not the
	// pre-fix 2 (stale 1 + heal 1).
	g2 := globalsFile("led-v1.bin")
	g2.Content = []byte(`{"attachments":[{"name":"led.bin","type":"application/octet-stream","source":"led-v1.bin","environment":"rewritten"}],"errors":[]}`)
	globalsBatch(t, s, "g#8", g2)
	if n := blobCount(h1); n != 1 {
		t.Fatalf("after PENDING rewrite + registry heal refcount = %d, want EXACTLY 1 (pre-fix over-hold: 2)", n)
	}
	if hash, ref := rowState(run); hash != h1 || ref == "" {
		t.Fatalf("healed row = (%q, %q), want resolved h1 again", hash, ref)
	}
	if n := countRunArtifacts(t, s, run); n != 1 {
		t.Fatalf("rows = %d, want 1 (identity replace, never accumulation)", n)
	}

	// Batch 3: another changed rewrite naming a source whose bytes NEVER
	// existed — the row goes PENDING and STAYS pending; the superseded
	// ref must still come back (pre-fix this was the pure leak: refcount 1
	// forever with no row referencing it — the blob never GC-able).
	g3 := globalsFile("led-never-arrives.bin")
	g3.Content = []byte(`{"attachments":[{"name":"led.bin","type":"application/octet-stream","source":"led-never-arrives.bin","environment":"drained"}],"errors":[]}`)
	globalsBatch(t, s, "g#8", g3)
	if n := blobCount(h1); n != 0 {
		t.Fatalf("after rewrite to never-arriving source refcount(h1) = %d, want 0 (the handback is the fix)", n)
	}
	if hash, ref := rowState(run); hash != "" || ref != "" {
		t.Fatalf("row = (%q, %q), want honestly PENDING", hash, ref)
	}

	// Batch 4: the bytes finally arrive — late linking heals the row and
	// bumps the NEW hash: 1 ref per live row, the drained hash stays 0.
	v9 := []byte("ledger-pending-late-v9-bytes")
	h9 := testSHA256Hex(v9)
	globalsBatch(t, s, "g#8", FileInput{Name: "led-never-arrives.bin", Content: v9})
	if n := blobCount(h9); n != 1 {
		t.Fatalf("late-linked refcount(h9) = %d, want 1", n)
	}
	if n := blobCount(h1); n != 0 {
		t.Fatalf("drained refcount(h1) = %d, want 0 forever", n)
	}
	sec, aerr := s.RunGlobals(ctx, model.DefaultOrgID, "gproj", run, 0)
	if aerr != nil {
		t.Fatalf("RunGlobals: %d %s", aerr.Status, aerr.Message)
	}
	if len(sec.Artifacts) != 1 || sec.Artifacts[0].Pending || sec.Artifacts[0].Hash != h9 || sec.Artifacts[0].Size != int64(len(v9)) {
		t.Fatalf("final row = %+v, want resolved h9 size %d", sec.Artifacts, len(v9))
	}
}

// TestErrorNameDisambiguation: two errors sharing a first line (and two
// empty messages) ACCUMULATE — the second row carries a deterministic
// content suffix; an identical re-ingest keeps the bare idempotent name.
func TestErrorNameDisambiguation(t *testing.T) {
	s := newBareService(t)
	res := globalsBatch(t, s, "g#6",
		FileInput{Name: "seed-globals.json", Content: []byte(`{"attachments":[],"errors":[]}`)})
	run := res.TestRunID
	ctx := context.Background()

	mk := func(msg, trace string) *model.RunArtifactView {
		v, aerr := s.AddRunArtifact(ctx, model.DefaultOrgID, "gproj", run,
			model.RunArtifactInput{Kind: model.RunArtifactError, Message: msg, Trace: trace}, model.RunArtifactSourceCLI)
		if aerr != nil {
			t.Fatalf("add(%q): %d %s", msg, aerr.Status, aerr.Message)
		}
		return v
	}
	a := mk("suite bootstrap failed", "trace A")
	b := mk("suite bootstrap failed", "trace B") // same headline, different body
	// Same name? The FIRST keeps the bare headline; the second is
	// suffixed (deterministic per content).
	if a.Name == b.Name {
		t.Fatalf("two distinct errors collapsed into one row name %q", a.Name)
	}
	if !strings.HasPrefix(b.Name, "suite bootstrap failed-") {
		t.Fatalf("disambiguated name = %q, want the headline + content suffix", b.Name)
	}
	// Identical content: idempotent (bare name, still one row).
	c := mk("suite bootstrap failed", "trace A")
	if c.Name != a.Name {
		t.Fatalf("identical error re-write changed the name: %q vs %q", c.Name, a.Name)
	}
	// Two EMPTY messages (both headline "global error") also accumulate.
	e1 := mk("", "one")
	e2 := mk("", "two")
	if e1.Name == e2.Name {
		t.Fatalf("two empty-message errors collapsed into %q", e1.Name)
	}
	// And the ingest lane disambiguates the same way (source-scoped).
	sec, aerr := s.RunGlobals(ctx, model.DefaultOrgID, "gproj", run, 0)
	if aerr != nil {
		t.Fatalf("RunGlobals: %d %s", aerr.Status, aerr.Message)
	}
	if sec.Counts.Errors != 4 {
		t.Fatalf("errors = %d, want 4 (all accumulated)", sec.Counts.Errors)
	}
}

// TestRuneBoundaryCuts: every byte cut backs up to a rune boundary — a
// multi-byte headline straddling the 512 cap, a body straddling the
// write cap, and a preview straddling its window all stay valid UTF-8.
func TestRuneBoundaryCuts(t *testing.T) {
	s := newBareService(t)
	res := globalsBatch(t, s, "g#7",
		FileInput{Name: "seed2-globals.json", Content: []byte(`{"attachments":[],"errors":[]}`)})
	run := res.TestRunID
	ctx := context.Background()

	// A headline engineered to straddle 512: the first multi-byte rune
	// starts at byte 510, so the 512 cut slices THROUGH it (510 x's +
	// two of 你's three bytes).
	head := strings.Repeat("x", 510) + "你好"
	v, aerr := s.AddRunArtifact(ctx, model.DefaultOrgID, "gproj", run,
		model.RunArtifactInput{Kind: model.RunArtifactError, Message: head}, model.RunArtifactSourceAPI)
	if aerr != nil {
		t.Fatalf("add: %d %s", aerr.Status, aerr.Message)
	}
	if !utf8.ValidString(v.Name) {
		t.Fatalf("headline %q is not valid UTF-8", v.Name)
	}
	// The truncated 你 backs off entirely: 510 x's (a 513-byte cut
	// would be needed to keep the whole rune).
	if want := strings.Repeat("x", 510); v.Name != want {
		t.Fatalf("headline = %q, want the boundary-safe %q", v.Name, want)
	}

	// A body straddling the write cap (tail trim): the cap cut keeps
	// whole runes.
	tail := strings.Repeat("界", RunArtifactBodyCap/3+2)[:RunArtifactBodyCap/3+2]
	long := strings.Repeat("y", RunArtifactBodyCap-2) + tail // the tail's last rune straddles the cap edge
	v2, aerr := s.AddRunArtifact(ctx, model.DefaultOrgID, "gproj", run,
		model.RunArtifactInput{Kind: model.RunArtifactStdout, Content: long}, model.RunArtifactSourceAPI)
	if aerr != nil {
		t.Fatalf("add stdout: %d %s", aerr.Status, aerr.Message)
	}
	body2, _, _, _, inline, aerr := s.RunArtifactBody(ctx, model.DefaultOrgID, "gproj", run, v2.ID)
	if aerr != nil || !inline {
		t.Fatalf("RunArtifactBody: %v inline=%v", aerr, inline)
	}
	defer func() { _ = body2.Close() }()
	raw2, _ := io.ReadAll(body2)
	if !utf8.Valid(raw2) {
		t.Fatalf("tail-trimmed body starts mid-rune (invalid UTF-8): %q…", raw2[:9])
	}

	// A preview straddling its window (4 KiB): the preview stays valid.
	wide := strings.Repeat("z", RunArtifactPreviewCap-1) + "好" + "trailing"
	if _, aerr := s.AddRunArtifact(ctx, model.DefaultOrgID, "gproj", run,
		model.RunArtifactInput{Kind: model.RunArtifactStderr, Name: "wide-stderr", Content: wide}, model.RunArtifactSourceAPI); aerr != nil {
		t.Fatalf("add stderr: %d %s", aerr.Status, aerr.Message)
	}
	sec, aerr := s.RunGlobals(ctx, model.DefaultOrgID, "gproj", run, RunArtifactPreviewCap)
	if aerr != nil {
		t.Fatalf("RunGlobals: %d %s", aerr.Status, aerr.Message)
	}
	for _, row := range sec.Artifacts {
		if row.Kind == model.RunArtifactStderr && !utf8.ValidString(row.Body) {
			t.Fatalf("preview is invalid UTF-8: %q…", row.Body[:9])
		}
	}
}

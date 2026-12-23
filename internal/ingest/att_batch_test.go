package ingest

// att_batch_test.go — add-ingest-batching: the chunk-batched attachment
// lane's equivalence laws. The pipeline (resolution map → parallel blob
// prepare → chunk transactions) replaces the sequential per-attachment
// store; these tests pin what "zero behavior change" means at the unit
// seam:
//
//   - the resolution map answers EXACTLY what the per-file probe it
//     replaces answered (max-seq wins; chunked over the 500-file probe
//     boundary; absent files stay absent — the caller's fail-batch law);
//   - duplicate content under distinct names keeps the sequential
//     store's verdicts: ONE blob on disk, refcount per distinct ref, and
//     attachment.stored events link-for-link with the first-sighting
//     dedup flags (fresh link false, twin link true);
//   - a batch exceeding the commit chunk lands ALL its links across
//     chunk transactions, events ordered by id in declaration order.

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/burgdev/testorama/internal/model"
)

// mapProbeWorld seeds a run with result rows for direct probe tests:
// n distinct filenames (seq 1) plus one filename carrying three rows
// (seq 1, 5, 9 — max-seq must win). Returns the run id and the
// max-seq row's id for the triple.
func mapProbeWorld(t *testing.T, s *Service, n int) (testRunID, latestID string) {
	t.Helper()
	ctx := context.Background()
	now := int64(1730000000000)
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(q), args...); err != nil {
			t.Fatalf("seed %q: %v", q, err)
		}
	}
	exec(`INSERT INTO projects (id, name, description, created_at) VALUES ('p1', 'p1', '', ?)`, now)
	exec(`INSERT INTO testruns (id, project_id, title, lifecycle, created_at) VALUES ('L1', 'p1', 'l', 'finished', ?)`, now)
	ins := func(id, filename string, seq int64) {
		exec(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_at)
		      VALUES (?, 'p1', ?, 'full-name-hash', ?, ?, ?)`, "c-"+id, "k-"+id, filename, filename, now)
		exec(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, created_at)
		      VALUES (abs(random()), ?, 'L1', 'p1', ?, ?, ?, 'passed', ?)`, id, "c-"+id, filename, seq, now)
	}
	for i := 0; i < n; i++ {
		ins(fmt.Sprintf("r-%04d", i), fmt.Sprintf("f-%04d-result.json", i), 1)
	}
	ins("r-triple-a", "triple-result.json", 1)
	ins("r-triple-b", "triple-result.json", 5)
	ins("r-triple-c", "triple-result.json", 9)
	return "L1", "r-triple-c"
}

// TestResultIDsForFilesMatchesPerFileProbe: the chunked IN-probe must
// agree with resultIDForFile on every filename (the max-seq law), split
// chunks transparently past attResolveChunk, and leave never-landed
// filenames absent (storeAttachments fails the batch on those — the
// per-file probe's sql.ErrNoRows law, now the caller's).
func TestResultIDsForFilesMatchesPerFileProbe(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()
	runID, latestID := mapProbeWorld(t, s, 1001) // > attResolveChunk (500): three probes

	names := make([]string, 0, 1002)
	for i := 0; i < 1001; i++ {
		names = append(names, fmt.Sprintf("f-%04d-result.json", i))
	}
	names = append(names, "triple-result.json")
	got, err := s.resultIDsForFiles(ctx, runID, names)
	if err != nil {
		t.Fatalf("resultIDsForFiles: %v", err)
	}
	if len(got) != len(names) {
		t.Fatalf("map size = %d, want %d (every landed filename resolves)", len(got), len(names))
	}
	for _, fn := range names {
		// The RETIRED probe's SQL, inlined: the map must answer exactly what
		// `WHERE testrun_id=? AND filename=? ORDER BY seq DESC LIMIT 1`
		// answered (the max-seq law) — the method itself is deleted (the
		// review's fix-or-DELETE ruling: the shape's ix_results_testrun
		// plan must not survive for any caller).
		var want string
		if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
			`SELECT id FROM test_results WHERE testrun_id = ? AND filename = ? ORDER BY seq DESC LIMIT 1`),
			runID, fn).Scan(&want); err != nil {
			t.Fatalf("retired-shape probe %s: %v", fn, err)
		}
		if got[fn] != want {
			t.Fatalf("map[%s] = %s, retired-shape probe = %s (the laws must agree)", fn, got[fn], want)
		}
	}
	if got["triple-result.json"] != latestID {
		t.Fatalf("triple filename resolved to %s, want the max-seq row %s", got["triple-result.json"], latestID)
	}
	absent, err := s.resultIDsForFiles(ctx, runID, []string{"never-landed-result.json"})
	if err != nil {
		t.Fatalf("absent probe: %v", err)
	}
	if len(absent) != 0 {
		t.Fatalf("never-landed filename resolved to %v — the caller's fail-batch law needs absence", absent)
	}
}

// attRefJSON is one declared attachment entry.
type attRefJSON struct {
	Name   string `json:"name"`
	Source string `json:"source"`
	Type   string `json:"type"`
}

// resultWithAtts builds an Allure2 result file declaring the given
// attachment refs (distinct start times keep multi-result batches
// deterministic in commit order).
func resultWithAtts(name, history string, start int64, atts []attRefJSON) FileInput {
	type resultFile struct {
		UUID        string       `json:"uuid"`
		HistoryID   string       `json:"historyId"`
		Name        string       `json:"name"`
		FullName    string       `json:"fullName"`
		Status      string       `json:"status"`
		Stage       string       `json:"stage"`
		Start       int64        `json:"start"`
		Stop        int64        `json:"stop"`
		Attachments []attRefJSON `json:"attachments"`
	}
	r := resultFile{UUID: "u-" + history, HistoryID: history, Name: history,
		FullName: "Batch." + history, Status: "passed", Stage: "finished",
		Start: start, Stop: start + 100, Attachments: atts}
	b, err := json.Marshal(r)
	if err != nil {
		panic(err)
	}
	return FileInput{Name: name, Content: b}
}

// storedEvents returns attachment.stored events from the outbox ordered
// by id (the replay order consumers see), payload-unmarshalled.
func storedEvents(t *testing.T, s *Service, testRunID string) []map[string]any {
	t.Helper()
	rows, err := s.db.Read.QueryContext(context.Background(), s.db.Rebind(
		`SELECT payload FROM event_outbox WHERE event_type = 'attachment.stored' AND testrun_id = ?
		 ORDER BY id`), testRunID)
	if err != nil {
		t.Fatalf("events read: %v", err)
	}
	defer rows.Close()
	var out []map[string]any
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			t.Fatalf("events scan: %v", err)
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(raw), &m); err != nil {
			t.Fatalf("payload unmarshal %q: %v", raw, err)
		}
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// TestStoreAttachmentsDuplicateContentVerdicts: two results declaring
// byte-identical attachment content under distinct names — the -dupfrac
// shape. The sequential store's laws, link for link: one blob on disk,
// refcount 2 (one per distinct ref), and two attachment.stored events
// whose dedup flags are the first-sighting verdicts (fresh link false,
// twin link true — exactly what back-to-back per-blob puts reported).
func TestStoreAttachmentsDuplicateContentVerdicts(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()
	twin := []byte("duplicate-content-twin-payload-for-att-batch")
	files := []FileInput{
		resultWithAtts("a-result.json", "case-a", 1767139201000, []attRefJSON{
			{Name: "shot-a", Source: "shot-a.png", Type: "image/png"}}),
		resultWithAtts("b-result.json", "case-b", 1767139202000, []attRefJSON{
			{Name: "shot-b", Source: "shot-b.png", Type: "image/png"}}),
		{Name: "shot-a.png", Content: twin},
		{Name: "shot-b.png", Content: twin},
	}
	res, aerr := s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{
		Project: "proj", ExternalRef: "dup#1", Files: files,
	})
	if aerr != nil {
		t.Fatalf("IngestBatch: %d %s (%s)", aerr.Status, aerr.Message, aerr.Code)
	}
	hash := sha256Hex(twin)

	// One blob on disk (content addressing): the key EXISTS, at exactly
	// the ref the events carry. refcount 2 (two distinct refs — the
	// unique-ref dedupe keys (result_id, name, hash)).
	if ok, err := s.st.Exists(ctx, blobKey(model.DefaultOrgID, hash)); err != nil || !ok {
		t.Fatalf("blob exists = (%v, %v), want (true, nil) (one copy of the twin bytes)", ok, err)
	}
	var rc int64
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT refcount FROM blobs WHERE org_id = ? AND hash = ?`),
		model.DefaultOrgID, hash).Scan(&rc); err != nil {
		t.Fatalf("ledger read: %v", err)
	}
	if rc != 2 {
		t.Fatalf("refcount = %d, want 2 (one per distinct ref)", rc)
	}

	// Events link-for-link in declaration order with the sequential
	// first-sighting verdicts: the fresh landing reports dedup=false,
	// the twin (same bytes, second link) reports dedup=true. The
	// SAME-BATCH blob-plane files then flow through pass 2 as well (the
	// original lane's law: a fresh blob-plane file is not skipped there —
	// its declared ref re-links as a no-op INSERT and re-emits with
	// dedup=true): 2 events per link, second pass all-true — the
	// original per-blob store emitted exactly the same stream.
	evs := storedEvents(t, s, res.TestRunID)
	if len(evs) != 4 {
		t.Fatalf("attachment.stored events = %d, want 4 (pass-1 link + pass-2 re-link per twin)", len(evs))
	}
	if evs[0]["name"] != "shot-a" || evs[0]["dedup"] != false {
		t.Fatalf("first event = %v, want name=shot-a dedup=false (fresh first sighting)", evs[0])
	}
	if evs[1]["name"] != "shot-b" || evs[1]["dedup"] != true {
		t.Fatalf("second event = %v, want name=shot-b dedup=true (the twin's sighting)", evs[1])
	}
	evTwo := map[string]bool{"shot-a": false, "shot-b": false}
	for _, ev := range evs[2:] {
		name, _ := ev["name"].(string)
		if evTwo[name] {
			t.Fatalf("pass-2 re-linked %s twice", name)
		}
		evTwo[name] = true
	}
	for _, ev := range evs {
		if ev["hash"] != hash || ev["ref"] != blobKey(model.DefaultOrgID, hash) {
			t.Fatalf("event carries the wrong blob identity: %v", ev)
		}
	}

	// Re-running the identical blob store is a no-op on the ledger plane
	// (the busy-retry law: the unique ref dedupes, no increment).
	if err := s.storeAttachmentBlob(ctx, model.DefaultOrgID, "proj", res.TestRunID,
		twin, hash, "shot-a", "image/png", mustResultID(t, s, res.TestRunID, "a-result.json"), "a-result.json",
		int64(1730000000000)); err != nil {
		t.Fatalf("re-store: %v", err)
	}
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT refcount FROM blobs WHERE org_id = ? AND hash = ?`),
		model.DefaultOrgID, hash).Scan(&rc); err != nil {
		t.Fatal(err)
	}
	if rc != 2 {
		t.Fatalf("refcount after idempotent re-store = %d, want 2 (no new ref, no increment)", rc)
	}
}

func mustResultID(t *testing.T, s *Service, testRunID, filename string) string {
	t.Helper()
	ids, err := s.resultIDsForFiles(context.Background(), testRunID, []string{filename})
	if err != nil {
		t.Fatalf("result id for %s: %v", filename, err)
	}
	if ids[filename] == "" {
		t.Fatalf("result id for %s: not found", filename)
	}
	return ids[filename]
}

// TestStoreAttachmentsAcrossChunkBoundary: a single result declaring
// attCommitChunk+1 attachments lands every link across TWO chunk
// transactions — rows complete, events complete, and event id order
// equals declaration order (the sequencer's monotonic-within-pass law).
func TestStoreAttachmentsAcrossChunkBoundary(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()
	const n = attCommitChunk + 1
	files := make([]FileInput, 0, n+1)
	atts := make([]attRefJSON, 0, n)
	for i := 0; i < n; i++ {
		src := fmt.Sprintf("att-%03d.bin", i)
		atts = append(atts, attRefJSON{Name: src, Source: src, Type: "application/octet-stream"})
	}
	files = append(files, resultWithAtts("many-result.json", "case-many", 1767139201000, atts))
	for i := 0; i < n; i++ {
		files = append(files, FileInput{
			Name:    fmt.Sprintf("att-%03d.bin", i),
			Content: []byte(fmt.Sprintf("chunk-boundary-payload-%03d", i)),
		})
	}
	res, aerr := s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{
		Project: "proj", ExternalRef: "chunk#1", Files: files,
	})
	if aerr != nil {
		t.Fatalf("IngestBatch: %d %s (%s)", aerr.Status, aerr.Message, aerr.Code)
	}
	var rows int
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM attachments WHERE testrun_id = ?`), res.TestRunID).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if rows != n {
		t.Fatalf("attachment rows = %d, want %d (every link landed across chunks)", rows, n)
	}
	// Events: the full ORIGINAL stream — pass 1 lands every declared ref
	// in declaration order (fresh verdicts), then pass 2 re-links the
	// same-batch blob-plane files as no-op INSERTs (dedup=true, the
	// already-sighted verdict) in the same order. 2×n events, the second
	// half all-true — the sequential store's exact stream.
	evs := storedEvents(t, s, res.TestRunID)
	if len(evs) != 2*n {
		t.Fatalf("attachment.stored events = %d, want %d (pass-1 links + pass-2 re-links)", len(evs), 2*n)
	}
	for i, ev := range evs {
		want := fmt.Sprintf("att-%03d.bin", i%n)
		if ev["name"] != want {
			t.Fatalf("event %d name = %v, want %s (id order = declaration order, pass by pass)", i, ev["name"], want)
		}
		if i >= n && ev["dedup"] != true {
			t.Fatalf("pass-2 event %d = %v, want dedup=true (already sighted)", i, ev)
		}
	}
}

// TestParseAndHashFilesParallelEquivalence: the prepare pool's outputs
// are index-ordered and identical to the serial compute (the registry
// compare feeds on these hashes; any drift is a silent dedup break).
func TestParseAndHashFilesParallelEquivalence(t *testing.T) {
	shot, err := os.ReadFile(filepath.Join("testdata", "allure2", "screenshot-1-attachment.png"))
	if err != nil {
		t.Fatalf("fixture: %v", err)
	}
	files := fixtureFiles(t)
	files = append(files, fixtureFilesWithAttachment(t)...)
	files = append(files, FileInput{Name: "extra.bin", Content: shot})
	parsed, hashes := parseAndHashFiles(files)
	if len(parsed) != len(files) || len(hashes) != len(files) {
		t.Fatalf("outputs parallel: parsed=%d hashes=%d files=%d", len(parsed), len(hashes), len(files))
	}
	for i := range files {
		w := parseFile(files[i])
		want, werr := w.results, w.err
		got := parsed[i]
		if (got.err == nil) != (werr == nil) || len(got.results) != len(want) ||
			(got.container == nil) != (w.container == nil) || len(got.props) != len(w.props) || len(got.globals) != len(w.globals) {
			t.Fatalf("file %d: parallel parse drifted from serial (results %d vs %d, err=%v vs %v)",
				i, len(got.results), len(want), got.err, werr)
		}
		if hashes[i] != sha256Hex(files[i].Content) {
			t.Fatalf("file %d: hash drift (%s vs %s) — the registry compare would dedupe wrongly",
				i, hashes[i], sha256Hex(files[i].Content))
		}
	}
}

// TestLateAttachmentAfterReplacementLinksLiveResult — the opus review's
// four-batch repro (fix 1), verbatim in shape: a declared attachment,
// a cache-warming raw batch, a REPLACEMENT of the declaring result (no
// late attachment in that batch — the batch that used to leave the
// stale link cached, because the cache only invalidated when a batch
// BOTH replaced a file AND needed the index), then the late x.png. The
// stale cached link pointed at the DELETED v1 result row: the chunk's
// INSERT hit `FOREIGN KEY constraint failed` and every retry failed —
// a 500 that never healed until restart. The liveness sweep (one pk
// IN-probe before the chunks commit) drops dead links from the jobs
// AND the cached index: the late x.png must link to the LIVE v2 row.
func TestLateAttachmentAfterReplacementLinksLiveResult(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()
	atts := []attRefJSON{{Name: "x", Source: "x.png", Type: "image/png"}}

	// Batch 1 — a-result.json declares x.png (x.png not yet arrived).
	res, aerr := s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{
		Project: "proj", ExternalRef: "stale#1",
		Files: []FileInput{resultWithAtts("a-result.json", "case-a", 1767139201000, atts)},
	})
	if aerr != nil {
		t.Fatalf("batch 1: %d %s (%s)", aerr.Status, aerr.Message, aerr.Code)
	}
	run := res.TestRunID
	cont := func(ref string, files ...FileInput) {
		t.Helper()
		if _, aerr := s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{
			Project: "proj", ExternalRef: ref, TestRunID: run, Files: files,
		}); aerr != nil {
			t.Fatalf("batch %s: %d %s (%s)", ref, aerr.Status, aerr.Message, aerr.Code)
		}
	}

	// Batch 2 — an UNRELATED raw file: no parsed results, so pass 2 runs
	// and WARMS the run's cached declared-ref index with batch 1's link
	// (pointing at the v1 result row).
	cont("stale#2", FileInput{Name: "unrelated.bin", Content: []byte("cache-warmer")})

	// Batch 3 — a-result.json REPLACED with different bytes (same
	// declared attachment): the v1 result row is DELETED and a fresh row
	// lands under a new seq and id. No late attachment in THIS batch, so
	// the index is never touched — under the old code the stale v1 link
	// survived in the cache exactly here.
	cont("stale#3", resultWithAtts("a-result.json", "case-a", 1767139209000, atts))

	// Batch 4 — x.png arrives late. Must SUCCEED (the old code's 500:
	// the cached dead link failed the chunk INSERT on the attachments
	// FOREIGN KEY, on every retry until restart).
	cont("stale#4", FileInput{Name: "x.png", Content: []byte("late-png-payload")})

	// Exactly ONE attachment row, linked to the LIVE (v2) a-result row.
	liveID := mustResultID(t, s, run, "a-result.json")
	var n int
	var gotResult string
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*), COALESCE(MAX(result_id), '') FROM attachments WHERE testrun_id = ?`),
		run).Scan(&n, &gotResult); err != nil {
		t.Fatal(err)
	}
	if n != 1 || gotResult != liveID {
		t.Fatalf("attachment rows = %d (result %s), want exactly 1 linked to the live v2 row %s — "+
			"a dead cached link must be dropped, never a FOREIGN KEY 500", n, gotResult, liveID)
	}
	// And the live row is NOT the deleted v1 row: the v1 id must be gone
	// from test_results entirely (the replacement deleted it).
	var v1 int
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM test_results WHERE testrun_id = ? AND filename = ?`),
		run, "a-result.json").Scan(&v1); err != nil {
		t.Fatal(err)
	}
	if v1 != 1 {
		t.Fatalf("a-result.json rows = %d, want 1 (the replacement deleted v1 and re-landed v2)", v1)
	}
	// The event stream: one attachment.stored for the late link, fresh
	// sighting (dedup=false).
	evs := storedEvents(t, s, run)
	if len(evs) != 1 || evs[0]["name"] != "x" || evs[0]["dedup"] != false {
		t.Fatalf("attachment.stored events = %v, want exactly one fresh sighting for x", evs)
	}
}

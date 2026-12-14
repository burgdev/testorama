package ingest_test

// profile_harness_test.go — THE COMMITTED PROFILE HARNESS
// (add-ingest-batching, opus review): the pprof evidence's re-runnable
// substrate, shipped in-tree. What it carries, per the review's musts:
//
//   - CROSS-BATCH ATTACHMENT ORDER: the fixture splits results (batch 1)
//     from their attachment files (batch 2 — the late-link arm through
//     the cached declared-ref index) and adds batch-3 results that
//     reference batch-2 files (the registry read-back arm). The dedup
//     re-upload never exercises these arms; this does.
//   - PER-PHASE WALL TIMERS, fsync attribution included: otel stage
//     spans (parse / store / emit / attachments) plus a timing storage
//     wrapper — the table separates the fs stage's fsync waits (the
//     off-CPU wall, ~59s of the 84s pass in the review's profile) from
//     db transaction time, so the ≤90s target is provable, not vibes.
//   - THE TRIAGE STAMP OPTION: TESTORAMA_PROFILE_STAMP=on wires the real
//     triage matcher (the server's initTriage shape) — the review caught
//     the bare-Service harness running defectStamp nil, so triage was
//     never measured. Default off (the growth clause's honest shape).
//   - THE STATE-DIFF ORACLE: the identical fixture ingested into TWO
//     fresh services must produce IDENTICAL structural state —
//     attachment rows minus id/rid/stored_at, ledger refcounts+sizes,
//     event_outbox type+name+dedup order, attachments_json retirement,
//     and (stamp on) the triage world's counts. This is a DETERMINISM
//     oracle (new code vs new code), NOT an equivalence proof — the
//     equivalence evidence is the review's cross-tree run (opus review,
//     2026-11-22): the same fixture and dump on a git archive of HEAD
//     and on the WIP tree produced 2094 identical state lines, with
//     the stamp off AND on. Triage coverage caveat, stated honestly:
//     the stamp-on world exercises the SUGGEST tier only
//     (suggestions=1 — MatchFailureTx attaches to EXISTING defects and
//     a fresh world has none); defects, occurrences, fingerprint
//     facts/claims and case_revisions are NOT exercised by this
//     harness — their equivalence rests on the covered surfaces plus
//     the triage suites, not on this diff.
//
// Evidence scale (the profile's shape): the committed defaults are
// CI-fast; knobs scale up:
//
//	TESTORAMA_PROFILE_RESULTS=2000 TESTORAMA_PROFILE_IMAGE_KB=512 \
//	TESTORAMA_PROFILE_STAMP=on go test ./internal/ingest -run 'TestIngestProfileHarness' -v

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/storage"
	"github.com/burgdev/testorama/internal/testutil/dbtemplate"
	"github.com/burgdev/testorama/internal/triage"
)

// --- the timing storage wrapper -----------------------------------------

// timedStorage accumulates Put/PutIfAbsent wall time and call counts —
// the fs stage's attribution (stage+rename+fsync [+zstd where
// compressible]) separated from the DB's transaction wall.
type timedStorage struct {
	storage.Storage
	putWall   atomic.Int64 // nanoseconds
	putBytes  atomic.Int64
	putCalls  atomic.Int64
	absentHit atomic.Int64
}

func (t *timedStorage) Put(ctx context.Context, key string, r io.Reader) (storage.Object, error) {
	start := time.Now()
	obj, err := t.Storage.Put(ctx, key, r)
	t.putWall.Add(int64(time.Since(start)))
	t.putCalls.Add(1)
	t.putBytes.Add(obj.Size)
	return obj, err
}

func (t *timedStorage) PutIfAbsent(ctx context.Context, key string, r io.Reader) (storage.Object, bool, error) {
	start := time.Now()
	obj, existed, err := t.Storage.PutIfAbsent(ctx, key, r)
	t.putWall.Add(int64(time.Since(start)))
	t.putCalls.Add(1)
	t.putBytes.Add(obj.Size)
	if existed {
		t.absentHit.Add(1)
	}
	return obj, existed, err
}

// --- the fixture ----------------------------------------------------------

type profileFixture struct {
	batch1 []ingest.FileInput // result JSONs (declare the attachments)
	batch2 []ingest.FileInput // the attachment files (late arrivals)
	batch3 []ingest.FileInput // fresh results referencing batch-2 files
	// expected links: (result filename, att name, att content hash)
	links []expLink
}

type expLink struct {
	resultFile string
	name       string
	hash       string
}

type profileOpts struct {
	results int
	logKB   int
	imageKB int
	stampOn bool
}

func profileOptsFromEnv() profileOpts {
	o := profileOpts{results: 240, logKB: 4, imageKB: 64}
	if v := os.Getenv("TESTORAMA_PROFILE_RESULTS"); v != "" {
		_, _ = fmt.Sscanf(v, "%d", &o.results) // an optional knob of the profiling harness: a value that does not parse leaves the default (fix-lint-gosec, R-LG-2)
	}
	if v := os.Getenv("TESTORAMA_PROFILE_LOG_KB"); v != "" {
		_, _ = fmt.Sscanf(v, "%d", &o.logKB) // an optional knob of the profiling harness: a value that does not parse leaves the default (fix-lint-gosec, R-LG-2)
	}
	if v := os.Getenv("TESTORAMA_PROFILE_IMAGE_KB"); v != "" {
		_, _ = fmt.Sscanf(v, "%d", &o.imageKB) // an optional knob of the profiling harness: a value that does not parse leaves the default (fix-lint-gosec, R-LG-2)
	}
	o.stampOn = strings.EqualFold(os.Getenv("TESTORAMA_PROFILE_STAMP"), "on")
	if o.results < 12 {
		o.results = 12
	}
	return o
}

type attRef struct {
	Name   string `json:"name"`
	Source string `json:"source"`
	Type   string `json:"type"`
}

type resultFile struct {
	UUID        string   `json:"uuid"`
	HistoryID   string   `json:"historyId"`
	TestCaseID  string   `json:"testCaseId"`
	Name        string   `json:"name"`
	FullName    string   `json:"fullName"`
	Status      string   `json:"status"`
	Stage       string   `json:"stage"`
	Start       int64    `json:"start"`
	Stop        int64    `json:"stop"`
	Message     string   `json:"message,omitempty"`
	Attachments []attRef `json:"attachments"`
}

// buildProfileFixture is fully deterministic (one seeded rand): the same
// call yields byte-identical files, so two services ingest the same
// world and the state diff is exact. Attachments: every result carries a
// text log + a CSV; every 8th an image; every 4th image reuses the BASE
// image's bytes under its own name (the -dupfrac shape: same hash,
// distinct names).
func buildProfileFixture(o profileOpts) profileFixture {
	rng := rand.New(rand.NewSource(20261121)) //nolint:gosec // deterministic fixture bytes are the point — not cryptography
	f := profileFixture{}
	base := int64(o.results / 4) // attachments per class group
	_ = base
	image := func(i int) []byte {
		b := make([]byte, o.imageKB*1024)
		b[0], b[1], b[2], b[3] = 0x89, 'P', 'N', 'G' // magic (skip-list byte-identical)
		_, _ = rng.Read(b[8:])                       // math/rand's Read never fails (fix-lint-gosec, R-LG-2)
		return b
	}
	baseImage := image(0)
	detBlob := make([]byte, 4096)
	_, _ = rng.Read(detBlob) // math/rand's Read never fails (fix-lint-gosec, R-LG-2)
	hashOf := func(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }
	mkResult := func(i int, atts []attRef, failed bool) []byte {
		st := "passed"
		msg := ""
		if failed {
			st = "failed"
			msg = fmt.Sprintf("assertion failed: expected ok got FAIL-%04d (stable failure identity %d)", i, i%97)
		}
		rf := resultFile{
			UUID:       fmt.Sprintf("prf-%06d-0000-0000-0000-%012d", i, i),
			HistoryID:  fmt.Sprintf("hist-%06d", i),
			TestCaseID: fmt.Sprintf("tc-%06d", i),
			Name:       fmt.Sprintf("case %d does the thing", i),
			FullName:   fmt.Sprintf("Profile.case%d does the thing", i),
			Status:     st, Stage: "finished",
			Start: 1767139200000 + int64(i)*1000, Stop: 1767139200000 + int64(i)*1000 + 80,
			Message: msg, Attachments: atts,
		}
		b, _ := json.Marshal(rf)
		return b
	}
	for i := 0; i < o.results; i++ {
		atts := []attRef{
			{Name: "log", Source: fmt.Sprintf("log-%06d.txt", i), Type: "text/plain"},
			{Name: "metrics", Source: fmt.Sprintf("metrics-%06d.csv", i), Type: "text/csv"},
		}
		if i%8 == 0 {
			atts = append(atts, attRef{Name: "screenshot", Source: fmt.Sprintf("shot-%06d.png", i), Type: "image/png"})
		}
		f.batch1 = append(f.batch1, ingest.FileInput{
			Name: fmt.Sprintf("r-%06d-result.json", i), Content: mkResult(i, atts, i%3 == 0)})
		for _, a := range atts {
			var content []byte
			dup := false
			switch {
			case strings.HasPrefix(a.Source, "log-"):
				content = make([]byte, o.logKB*1024)
				copy(content, detBlob[:2048])
				copy(content[2048:], fmt.Appendf(nil, "log %06d tail\n", i))
			case strings.HasPrefix(a.Source, "metrics-"):
				// UNIQUE bytes per file: identical content twins noop under the
				// run's content-dedupe (fix-upload-dedup) and never link — the
				// deliberate dup pair below pins that law instead.
				content = []byte(fmt.Sprintf("metric,value,unit\nduration,%d,ms\nfps,60,Hz\nfile,%06d,id\n", i%90, i))
			default: // shot-
				if i == 0 || i%32 == 8 { // i=0 ANCHORS the BASE bytes (links); every
					// 4th later image reuses them under its own name — same hash,
					// distinct filename → a per-run content noop: NO raw copy, NO
					// link (the dedup law, pinned by the missing expected link).
					content = baseImage
					dup = i != 0
				} else {
					content = image(i)
				}
			}
			f.batch2 = append(f.batch2, ingest.FileInput{Name: a.Source, Content: content})
			if !dup {
				f.links = append(f.links, expLink{
					resultFile: fmt.Sprintf("r-%06d-result.json", i), name: a.Name, hash: hashOf(content)})
			}
		}
	}
	// Batch 3: fresh results referencing batch-2 files — pass 1's registry
	// read-back arm (the bytes landed in an EARLIER batch; the result is
	// new). Two results, one failed (the stamp has work even here).
	f.batch3 = append(f.batch3, ingest.FileInput{
		Name: "late-0000-result.json",
		Content: mkResult(o.results, []attRef{
			{Name: "log", Source: "log-000000.txt", Type: "text/plain"},
			{Name: "screenshot", Source: "shot-000000.png", Type: "image/png"},
		}, true)})
	f.batch3 = append(f.batch3, ingest.FileInput{
		Name: "late-0001-result.json",
		Content: mkResult(o.results+1, []attRef{
			{Name: "metrics", Source: "metrics-000001.csv", Type: "text/csv"},
		}, false)})
	log0 := f.batch2[0].Content
	f.links = append(f.links, expLink{resultFile: "late-0000-result.json", name: "log", hash: hashOf(log0)})
	shot0 := f.batch2[2].Content // shot-000000.png (i=0: log, metrics, shot)
	f.links = append(f.links, expLink{resultFile: "late-0000-result.json", name: "screenshot", hash: hashOf(shot0)})
	f.links = append(f.links, expLink{resultFile: "late-0001-result.json", name: "metrics",
		hash: hashOf([]byte(fmt.Sprintf("metric,value,unit\nduration,%d,ms\nfps,60,Hz\nfile,%06d,id\n", 1%90, 1)))})
	return f
}

// --- world construction ---------------------------------------------------

// ingestWorld boots a fresh service (a copy of the template the binary
// migrated once under dir, plus fs storage; openspec
// add-db-template-fixture, design 2), optionally with the real triage
// stamp attached and its consumer running: the server's initTriage
// shape, minus the HTTP plane.
func ingestWorld(t *testing.T, dir string, stampOn bool) (*ingest.Service, *timedStorage, *db.DB, context.CancelFunc) {
	t.Helper()
	ctx := context.Background()
	// The caller names a directory it has not made (a world's own
	// subdirectory under the test's TempDir); the open made it before, the
	// copy needs it first.
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatalf("world dir: %v", err)
	}
	d, err := db.Open(ctx, "sqlite://"+dbtemplate.Copy(t, dir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	fsSt, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatalf("storage: %v", err)
	}
	ts := &timedStorage{Storage: fsSt}
	svc := ingest.NewService(d, ts, ingest.Options{AutoCreateProjects: true})
	var cancel context.CancelFunc
	if stampOn {
		tri := triage.NewService(d, triage.DefaultSettings())
		svc.AttachDefectMatcher(tri)
		svc.AttachCategoriesSeeder(tri)
		cctx, c := context.WithCancel(ctx)
		triage.NewConsumer(d, tri, triage.DefaultSettings()).Start(cctx)
		cancel = c
	} else {
		cancel = func() {}
	}
	return svc, ts, d, cancel
}

// ingestFixture runs the three cross-batch uploads and returns the run id.
func ingestFixture(t *testing.T, svc *ingest.Service, f profileFixture) string {
	t.Helper()
	ctx := context.Background()
	batches := [][]ingest.FileInput{f.batch1, f.batch2, f.batch3}
	var runID string
	for bi, files := range batches {
		req := ingest.BatchRequest{
			Project: "prof", ExternalRef: fmt.Sprintf("profile#%d", bi+1), Files: files,
		}
		if runID != "" {
			// Cross-batch continuation: batches 2-3 land in the SAME run
			// (the CLI's upload-session shape — a new ref would mint a new
			// run and the late-link arms would have nothing to link).
			req.TestRunID = runID
		}
		res, aerr := svc.IngestBatch(ctx, model.DefaultOrgID, req)
		if aerr != nil {
			t.Fatalf("batch %d: %d %s (%s)", bi+1, aerr.Status, aerr.Message, aerr.Code)
		}
		if res.TestRunID != "" {
			runID = res.TestRunID
		}
	}
	return runID
}

// --- the structural state dump (the diff oracle's both sides) -------------

// worldState is the STRUCTURAL state: every volatile column (ids,
// timestamps, rid) normalized away — the review's diff list.
type worldState struct {
	attachments  []string // (result filename, name, mime, size, hash, ref)
	ledger       []string // (hash, refcount, size, compressed_size)
	events       []string // (type, name, dedup) in id order
	declaredRefs []string // (result filename, declared-ref count AFTER retirement)
	triage       []string // per-table counts (stamp-on worlds)
}

func dumpWorld(t *testing.T, q *db.DB, runID string) worldState {
	t.Helper()
	w := worldState{}
	rows, err := q.Read.Query(`
		SELECT r.filename, a.name, a.mime, a.size, a.hash, a.ref
		FROM attachments a JOIN test_results r ON r.id = a.result_id
		WHERE a.testrun_id = ? AND a.deleted_at IS NULL
		ORDER BY r.filename, a.name`, runID)
	if err != nil {
		t.Fatalf("dump attachments: %v", err)
	}
	for rows.Next() {
		var fn, name, mime, hash, ref string
		var size int64
		if err := rows.Scan(&fn, &name, &mime, &size, &hash, &ref); err != nil {
			_ = rows.Close() // an abort path: the scan's own error is fatal on the next line; the close only releases the rows (fix-lint-gosec, R-LG-2)
			t.Fatal(err)
		}
		w.attachments = append(w.attachments, fmt.Sprintf("%s|%s|%s|%d|%s|%s", fn, name, mime, size, hash, ref))
	}
	_ = rows.Close() // a read-side close of the harness's rows after its loop: no reader for its error (fix-lint-gosec, R-LG-2)
	rows, err = q.Read.Query(`
		SELECT b.hash, b.refcount, b.size, b.compressed_size FROM blobs b
		WHERE b.hash IN (SELECT hash FROM attachments WHERE testrun_id = ?)
		ORDER BY b.hash`, runID)
	if err != nil {
		t.Fatalf("dump ledger: %v", err)
	}
	for rows.Next() {
		var hash string
		var rc, size, comp int64
		if err := rows.Scan(&hash, &rc, &size, &comp); err != nil {
			_ = rows.Close() // an abort path: the scan's own error is fatal on the next line; the close only releases the rows (fix-lint-gosec, R-LG-2)
			t.Fatal(err)
		}
		w.ledger = append(w.ledger, fmt.Sprintf("%s|%d|%d|%d", hash, rc, size, comp))
	}
	_ = rows.Close() // a read-side close of the harness's rows after its loop: no reader for its error (fix-lint-gosec, R-LG-2)
	rows, err = q.Read.Query(`
		SELECT event_type, COALESCE(json_extract(payload, '$.name'), ''),
		       COALESCE(json_extract(payload, '$.dedup'), '')
		FROM event_outbox WHERE testrun_id = ? ORDER BY id`, runID)
	if err != nil {
		t.Fatalf("dump events: %v", err)
	}
	for rows.Next() {
		var typ, name, dedup string
		if err := rows.Scan(&typ, &name, &dedup); err != nil {
			_ = rows.Close() // an abort path: the scan's own error is fatal on the next line; the close only releases the rows (fix-lint-gosec, R-LG-2)
			t.Fatal(err)
		}
		w.events = append(w.events, fmt.Sprintf("%s|%s|%s", typ, name, dedup))
	}
	_ = rows.Close() // a read-side close of the harness's rows after its loop: no reader for its error (fix-lint-gosec, R-LG-2)
	rows, err = q.Read.Query(`
		SELECT filename, attachments_json FROM test_results
		WHERE testrun_id = ? AND attachments_json NOT IN ('', '[]')
		ORDER BY filename`, runID)
	if err != nil {
		t.Fatalf("dump declared refs: %v", err)
	}
	for rows.Next() {
		var fn, refs string
		if err := rows.Scan(&fn, &refs); err != nil {
			_ = rows.Close() // an abort path: the scan's own error is fatal on the next line; the close only releases the rows (fix-lint-gosec, R-LG-2)
			t.Fatal(err)
		}
		w.declaredRefs = append(w.declaredRefs, fmt.Sprintf("%s|%s", fn, refs))
	}
	_ = rows.Close() // a read-side close of the harness's rows after its loop: no reader for its error (fix-lint-gosec, R-LG-2)
	for _, tbl := range []string{"defects", "defect_occurrences", "triage_suggestions", "case_revisions"} {
		var n int64
		if err := q.Read.QueryRow(`SELECT COUNT(*) FROM ` + tbl).Scan(&n); err != nil {
			// A swallowed error here compared a missing table as equal zero
			// (the review's finding): the diff must FAIL, not pass quietly.
			t.Fatalf("triage count %s: %v — a missing table must fail the diff, not compare equal", tbl, err)
		}
		w.triage = append(w.triage, fmt.Sprintf("%s=%d", tbl, n))
	}
	return w
}

func (w worldState) String() string {
	return fmt.Sprintf("atts=%d ledger=%d events=%d declared=%d triage=%v",
		len(w.attachments), len(w.ledger), len(w.events), len(w.declaredRefs), w.triage)
}

func assertEqStrings(t *testing.T, what string, a, b []string) {
	t.Helper()
	if len(a) != len(b) {
		t.Fatalf("%s: counts differ (%d vs %d) — worlds are not equivalent", what, len(a), len(b))
	}
	sort.Strings(a)
	sort.Strings(b)
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("%s[%d]: %q vs %q — worlds are not equivalent", what, i, a[i], b[i])
		}
	}
}

// --- the tests --------------------------------------------------------------

// TestIngestProfileHarness is the committed profile substrate: the
// cross-batch fixture through a REAL service, per-phase walls (otel
// spans + the timing storage wrapper — fsync/put wall separated from db
// time), optional triage stamp, and the two-world determinism diff.
func TestIngestProfileHarness(t *testing.T) {
	o := profileOptsFromEnv()
	f := buildProfileFixture(o)

	// otel span recorder: parse/store/emit/attachments stage walls.
	rec := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(rec))
	prev := otel.GetTracerProvider()
	otel.SetTracerProvider(tp)
	t.Cleanup(func() { otel.SetTracerProvider(prev) })

	root := t.TempDir()
	svc, ts, q, cancel := ingestWorld(t, filepath.Join(root, "a"), o.stampOn)
	defer cancel()
	defer q.Close()
	nResults := int64(o.results + 2)

	spanMark := len(rec.Ended())
	start := time.Now()
	runID := ingestFixture(t, svc, f)
	total := time.Since(start)

	// Aggregate the batch-stage spans since the mark (names are
	// testorama.ingest.<stage> — sum by stage suffix).
	stage := map[string]time.Duration{}
	for _, sp := range rec.Ended()[spanMark:] {
		name := sp.Name()
		if i := strings.LastIndex(name, "."); i >= 0 {
			name = name[i+1:]
		}
		stage[name] += sp.EndTime().Sub(sp.StartTime())
	}
	putWall := time.Duration(ts.putWall.Load())
	atts := stage["attachments"]
	t.Logf("| phase | wall | note |")
	t.Logf("|---|---:|---|")
	t.Logf("| parse (parallel pool) | %s | results+hash prepare |", stage["parse"])
	t.Logf("| store (batch db tx) | %s | registry+result inserts (incl. RAW puts) |", stage["store"])
	t.Logf("| attachments pass WALL | %s | map + parallel staging + chunk txs |", atts)
	t.Logf("| └ storage puts, SUMMED over the pool | %s | %d calls, %d bytes, %d absent-hits (parallel: wall ≈ sum/pool) |",
		putWall, ts.putCalls.Load(), ts.putBytes.Load(), ts.absentHit.Load())
	t.Logf("| TOTAL | %s | %d results, %.1f ms/result |", total, nResults,
		float64(total.Milliseconds())/float64(nResults))
	t.Logf("stamp=%v run=%s", o.stampOn, runID)

	// THE STATE DIFF: the identical fixture into a second fresh world —
	// structural state must be EXACTLY equal. This proves the batched
	// pass is DETERMINISTIC (new vs new); the old-vs-new EQUIVALENCE
	// evidence is the review's cross-tree run — the same fixture and
	// dump on a git archive of HEAD vs the WIP tree, 2094 state lines
	// identical, stamp off and on (evidence.md §equivalence). The triage
	// counts carry the coverage caveat above: near-zero state in a
	// fresh stamp-on world is the harness's shape, not a triage verdict.
	svc2, _, q2, cancel2 := ingestWorld(t, filepath.Join(root, "b"), o.stampOn)
	defer cancel2()
	defer q2.Close()
	runID2 := ingestFixture(t, svc2, f)
	wa, wb := dumpWorld(t, q, runID), dumpWorld(t, q2, runID2)
	assertEqStrings(t, "attachment rows (minus id/rid/stored_at)", wa.attachments, wb.attachments)
	assertEqStrings(t, "ledger (refcount+sizes)", wa.ledger, wb.ledger)
	assertEqStrings(t, "event_outbox (type+name+dedup, id order)", wa.events, wb.events)
	assertEqStrings(t, "declared refs after retirement", wa.declaredRefs, wb.declaredRefs)
	assertEqStrings(t, "triage world (counts)", wa.triage, wb.triage)

	// THE PINNED INVARIANTS: the fixture's expected links all landed
	// (name and hash byte-exact), every expected blob is on the plane,
	// and no declared ref survives its link.
	if len(wa.attachments) != len(f.links) {
		// Name the drift, not just the count — the first few rows with no
		// expected link and the first few expected links with no row.
		expKeys := map[string]bool{}
		for _, lk := range f.links {
			expKeys[lk.resultFile+"|"+lk.name] = true
		}
		gotKeys := map[string]bool{}
		for _, a := range wa.attachments {
			parts := strings.SplitN(a, "|", 3)
			gotKeys[parts[0]+"|"+parts[1]] = true
			if !expKeys[parts[0]+"|"+parts[1]] {
				t.Logf("unexpected row: %s", a)
			}
		}
		for k := range expKeys {
			if !gotKeys[k] {
				t.Logf("missing expected link: %s", k)
			}
		}
		t.Fatalf("attachment rows = %d, want %d (every fixture link, pass 1 + late + read-back)",
			len(wa.attachments), len(f.links))
	}
	got := map[string]bool{}
	for _, a := range wa.attachments {
		got[a] = true
	}
	for _, lk := range f.links {
		key := lk.resultFile + "|" + lk.name + "|"
		hit := false
		for g := range got {
			if strings.HasPrefix(g, key) && strings.Contains(g, "|"+lk.hash+"|") {
				hit = true
				break
			}
		}
		if !hit {
			t.Fatalf("expected link missing: %s (hash %s…)", key, lk.hash[:12])
		}
	}
	// Retirement completeness WITH the dedup law's exception: every
	// LINKED ref retires; the deliberate dup twins' declared refs stay —
	// their bytes never linked (the bytes are on the plane under the
	// anchor's ref; a leftover declared ref is inert by law) — exactly
	// the fixture's 8 dup screenshots and nothing else.
	if len(wa.declaredRefs) != 0 {
		for i := 0; i < o.results; i += 32 {
			dupKey := fmt.Sprintf("r-%06d-result.json|", i+8)
			if i+8 >= o.results {
				continue
			}
			found := false
			for j, dr := range wa.declaredRefs {
				if strings.HasPrefix(dr, dupKey) && strings.Contains(dr, `"name":"screenshot"`) {
					found = true
					wa.declaredRefs = append(wa.declaredRefs[:j], wa.declaredRefs[j+1:]...)
					break
				}
			}
			if !found {
				t.Fatalf("dup twin %s screenshot ref missing from the leftover set (dedup law drifted)", dupKey)
			}
		}
		if len(wa.declaredRefs) != 0 {
			t.Fatalf("%d LINKED refs survive retirement — first: %s",
				len(wa.declaredRefs), wa.declaredRefs[0])
		}
	}
	if o.stampOn {
		var suggestions int64
		if err := q.Read.QueryRow(`SELECT COUNT(*) FROM triage_suggestions`).Scan(&suggestions); err != nil {
			t.Fatalf("suggestions: %v", err)
		}
		if suggestions == 0 {
			t.Fatal("stamp ON but zero suggestions minted — the harness measured nothing (the review's nil-stamp catch)")
		}
	}
}

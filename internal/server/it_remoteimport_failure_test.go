package server_test

// it_remoteimport_failure_test.go — the failed-import run contract
// (locked-517 incident's orphaned live run): a job that dies MID-STREAM
// after ≥1 landed batch finalizes its run promptly (finished with the
// honest landed counts, reason implicit-batch — the idempotent ingest
// makes the retry converge), the job status carries the run id, and a
// failure with ZERO landed batches leaves the late-binding lane with no
// run at all.

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// jsonUnmarshalPayload is one strict decode for the frame helpers.
func jsonUnmarshalPayload(raw string, v any) error { return json.Unmarshal([]byte(raw), v) }

// failingAfterSource serves dir as a listing tree whose RESULT-file
// bodies start failing (500 — a NON-transient mid-stream break; the
// transient classes 503/connection-refused now retry-and-heal inside
// importfmt, pinned by importfmt/retry_test.go) once more than
// `failAfter` have been served — a source that breaks under the
// import mid-stream. After the FIRST failure episode the source heals
// (serves everything again), so a re-import of the SAME URL exercises
// the retry-convergence contract.
// With the emitter's held-back discipline (a full batch flushes only at
// the next boundary), 600 files failing after 520 fetches lands exactly
// batch 1 (256), holds batch 2, and dies assembling batch 3.
func failingAfterSource(t *testing.T, dir string, failAfter int64) (*httptest.Server, *int64) {
	t.Helper()
	var bodyFetches int64
	// healed flips ONCE, atomically: the walk pool fetches result files
	// CONCURRENTLY (openspec add-import-parallel), so the fixture's
	// handlers must be safe for overlapping requests — exactly one
	// request (the CAS winner that crosses failAfter) fails, everything
	// before and after serves.
	var healed atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := filepath.Join(dir, filepath.Clean("/"+r.URL.Path))
		if st, err := os.Stat(p); err == nil && !st.IsDir() { //nolint:gosec // G703: the test's own fixture server: r.URL.Path is confined under the fixture dir by the leading-slash Clean join, and its only client is the server under test fetching the fixture's own listing (fix-lint-gosec, R-LG-4)
			if strings.HasSuffix(p, "-result.json") && !healed.Load() {
				if n := atomic.AddInt64(&bodyFetches, 1); n > failAfter && healed.CompareAndSwap(false, true) {
					// the mid-stream break: one NON-transient failure, then
					// recovery (a 503 here would now be retried and absorbed
					// by the fetch layer — not the failure this test pins)
					http.Error(w, "source changed mid-stream", http.StatusInternalServerError)
					return
				}
			}
			http.ServeFile(w, r, p) //nolint:gosec // G703: the test's own fixture server: r.URL.Path is confined under the fixture dir by the leading-slash Clean join, and its only client is the server under test fetching the fixture's own listing (fix-lint-gosec, R-LG-4)
			return
		}
		entries, err := os.ReadDir(p)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		var b strings.Builder
		b.WriteString("<html><body>")
		for _, e := range entries {
			href := e.Name()
			if e.IsDir() {
				href += "/"
			}
			fmt.Fprintf(&b, `<a href="%s">%s</a> `, href, e.Name())
		}
		b.WriteString("</body></html>")
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(b.String()))
	}))
	t.Cleanup(srv.Close)
	return srv, &bodyFetches
}

// TestRemoteImportMidStreamFailureFinalizesRun: batch 1 lands (256
// files), the source then fails mid-stream — the job reports error, the
// status carries the run id, and the run is FINISHED (not left live for
// the 15-minute heartbeat timeout) with the counts of what actually
// landed. The emitter's held-back discipline (a full batch flushes only
// at the NEXT boundary) means the failure must strike two batch-widths
// in: 600 files with fetches failing after 520 lands exactly batch 1
// (256), holds batch 2, and dies assembling batch 3.
func TestRemoteImportMidStreamFailureFinalizesRun(t *testing.T) {
	t.Parallel()
	e, c := streamingEnv(t, allowPrivateCfg)
	createIdentityProject(t, e, "imp")
	dir := t.TempDir()
	genImportResultsDir(t, dir, 600)
	src, _ := failingAfterSource(t, dir, 520)

	jobID, _ := enqueueProjectImport(t, c, "imp", `{"url":"`+src.URL+`/"}`)
	final := projectImportStatus(t, c, "imp", jobID, "error", 60*time.Second)

	errObj, _ := final["error"].(map[string]any)
	if code, _ := errObj["code"].(string); code != "import-failed" {
		t.Fatalf("error code = %v, want import-failed (%v)", errObj, final)
	}
	runID, _ := final["testrunId"].(string)
	if runID == "" {
		t.Fatalf("failed job status must carry the run id: %v", final)
	}
	// The incident's core assertion: the run finished NOW, not via the
	// heartbeat timeout.
	assertRunLifecycle(t, e, "imp", runID, "finished", "implicit-batch")

	// Honest counts: exactly batch 1's 256 results landed (batch 2 was
	// still held back, batch 3 never assembled — nothing partial).
	status, _, body := getJSON(t, e, "/api/v1/projects/imp/testruns/"+runID)
	if status != 200 {
		t.Fatalf("run detail: %d %v", status, body)
	}
	counters, _ := listData(t, body)["counters"].(map[string]any)
	if total, _ := counters["total"].(float64); total != 256 {
		t.Errorf("run counters.total = %v, want 256 (batch 1 landed whole, the rest never committed): %v", counters["total"], counters)
	}
	// The last batch progress frame agrees with the landed state.
	if last := lastBatchFrameCounts(t, e); last != nil {
		if imported, _ := last["imported"].(float64); imported != 256 {
			t.Errorf("last batch frame imported = %v, want 256: %v", imported, last)
		}
	}
	// The retry converges on the SAME run once the source heals: a
	// re-import of the same URL (now recovered) lands the remaining
	// files on the same finished run — late batches on a finished run are
	// accepted; only closed runs reject.
	job2, _ := enqueueProjectImport(t, c, "imp", `{"url":"`+src.URL+`/"}`)
	final2 := projectImportStatus(t, c, "imp", job2, "done", 60*time.Second)
	if got, _ := final2["testrunId"].(string); got != runID {
		t.Errorf("re-import landed on run %q, want the same run %q (idempotent convergence)", got, runID)
	}
	status2, _, body2 := getJSON(t, e, "/api/v1/projects/imp/testruns/"+runID)
	if status2 != 200 {
		t.Fatalf("run detail after re-import: %d %v", status2, body2)
	}
	counters2, _ := listData(t, body2)["counters"].(map[string]any)
	if total, _ := counters2["total"].(float64); total != 600 {
		t.Errorf("run counters.total after the healed re-import = %v, want 600: %v", counters2["total"], counters2)
	}
}

// TestRemoteImportFailureZeroBatchesStaysAbsent: a source that fails
// before ANY batch flushes (the very first file fetch fails) must not
// materialize a run on the late-binding lane — no run row, nothing for
// the heartbeat to finish.
func TestRemoteImportFailureZeroBatchesStaysAbsent(t *testing.T) {
	t.Parallel()
	e, c := streamingEnv(t, allowPrivateCfg)
	createIdentityProject(t, e, "imp")
	dir := t.TempDir()
	genImportResultsDir(t, dir, 5)
	src, _ := failingAfterSource(t, dir, 0) // the first result fetch 500s (non-transient)

	jobID, _ := enqueueProjectImport(t, c, "imp", `{"url":"`+src.URL+`/"}`)
	final := projectImportStatus(t, c, "imp", jobID, "error", 30*time.Second)
	if errObj, _ := final["error"].(map[string]any); errObj == nil {
		t.Fatalf("expected an error envelope: %v", final)
	}
	if got, _ := final["testrunId"].(string); got != "" {
		t.Errorf("status testrunId = %q, want empty (zero batches — no run)", got)
	}
	var n int
	if err := e.dbh.Read.QueryRow(
		`SELECT COUNT(*) FROM testruns WHERE project_id = ?`, "imp").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Errorf("testruns for project imp = %d, want 0 — zero-batch failures never create a run", n)
	}
}

// lastBatchFrameCounts returns the LAST import.progress batch frame's
// cumulative counts (nil when the import emitted none).
func lastBatchFrameCounts(t *testing.T, e *env) map[string]any {
	t.Helper()
	rows, err := e.dbh.Read.Query(
		`SELECT payload FROM event_outbox WHERE event_type = 'import.progress' ORDER BY created_at, id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var last map[string]any
	for rows.Next() {
		var raw string
		if serr := rows.Scan(&raw); serr != nil {
			t.Fatal(serr)
		}
		var payload map[string]any
		if unmarshalErr := jsonUnmarshalPayload(raw, &payload); unmarshalErr != nil {
			continue
		}
		if phase, _ := payload["phase"].(string); phase == "batch" {
			counts, _ := payload["counts"].(map[string]any)
			last = counts
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("import.progress events: %v", err)
	}
	return last
}

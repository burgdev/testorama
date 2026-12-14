// Integration tests for the project-scoped identity lane (openspec
// add-remote-import-identity): POST /api/v1/projects/{p}/remote-import
// with no run named. Pins the three ref-resolution tiers (explicit
// resolve-or-create > executor-derived job#buildOrder — including the
// late-batch executor an over-one-batch report carries > server-assigned
// UP-<8hex>), same-URL convergence, the returned-ref contract (job GET +
// SSE done frame), UP- format + URL normalization, the project-bound
// status route, idempotent re-POST, and that run listings/RSQL treat
// assigned refs exactly like any other.
package server_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/server"
	"github.com/burgdev/testorama/internal/testutil/wait"
)

// upRefPattern pins the server-assigned ref format: UP- + exactly 8
// lowercase hex (sha256(normalized-url)[:8]).
var upRefPattern = regexp.MustCompile(`^UP-[0-9a-f]{8}$`)

// allowPrivateCfg is the streamingEnv knob for these fixtures (the
// listing sources are loopback httptest servers).
func allowPrivateCfg(cfg *config.Config) { cfg.Imports.AllowPrivateHosts = true }

// createIdentityProject bootstraps the project row directly. The seam
// fix (openspec add-project-create) made the enqueue auto-create aware,
// so this bootstrap is no longer REQUIRED — but these tests pin ref
// resolution on a known-present project, never the seam (the seam has
// its own tests below).
func createIdentityProject(t *testing.T, e *env, project string) {
	t.Helper()
	if _, err := e.dbh.Write.Exec(
		`INSERT INTO projects (id, name, created_at) VALUES (?, ?, ?)`,
		project, project, time.Now().UnixMilli()); err != nil {
		t.Fatal(err)
	}
}

// projectImportStatus polls the PROJECT-scoped job status route until the
// wanted status, returning the final data payload.
func projectImportStatus(t *testing.T, c importClient, project, jobID, want string, timeout time.Duration) map[string]any {
	t.Helper()
	deadline := time.Now().Add(timeout)
	var last map[string]any
	for time.Now().Before(deadline) {
		resp, err := c.client.Get(c.base + "/api/v1/projects/" + project + "/remote-import/" + jobID)
		if err != nil {
			t.Fatal(err)
		}
		var parsed map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&parsed)
		_ = resp.Body.Close()
		if resp.StatusCode == 200 {
			data, _ := parsed["data"].(map[string]any)
			last = data
			if s, _ := data["status"].(string); s == want {
				return data
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("project import job %s never reached %q within %s (last: %v)", jobID, want, timeout, last)
	return nil
}

// projectImportStatusWait polls the PROJECT-scoped job status route through
// wait.For until the wanted status, returning the final data payload. When
// the wait fails, t.Cleanup logs the last job payload alongside wait.For's
// bound/quiet/multiple line.
func projectImportStatusWait(t *testing.T, c importClient, project, jobID, want string, b wait.Bound) map[string]any {
	t.Helper()
	var last map[string]any
	var done bool
	t.Cleanup(func() {
		if !done && t.Failed() {
			t.Logf("project import job %s never reached %q (last: %v)", jobID, want, last)
		}
	})
	wait.For(t, b, func() bool {
		resp, err := c.client.Get(c.base + "/api/v1/projects/" + project + "/remote-import/" + jobID)
		if err != nil {
			t.Fatal(err)
		}
		var parsed map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&parsed)
		_ = resp.Body.Close()
		if resp.StatusCode == 200 {
			data, _ := parsed["data"].(map[string]any)
			last = data
			if s, _ := data["status"].(string); s == want {
				done = true
				return true
			}
		}
		return false
	})
	return last
}

// enqueueProjectImport POSTs the project-scoped route and returns the job
// id + the 202 data payload (failing the test on anything but 202).
func enqueueProjectImport(t *testing.T, c importClient, project, body string) (string, map[string]any) {
	t.Helper()
	status, parsed := c.post("/api/v1/projects/"+project+"/remote-import", body)
	if status != http.StatusAccepted {
		t.Fatalf("project remote-import POST = %d: %v", status, parsed)
	}
	data, _ := parsed["data"].(map[string]any)
	jobID, _ := data["jobId"].(string)
	if jobID == "" {
		t.Fatalf("no jobId in %v", parsed)
	}
	return jobID, data
}

// genIdentityResultsDir writes n result files under the name pattern
// plus (optionally) executor.json. Patterns that sort BEFORE "executor…"
// ("aaa-…") push the executor into a LATE batch once n crosses the
// 256-file default — the shape a per-batch executor peek would miss.
func genIdentityResultsDir(t *testing.T, dir, pattern string, n int, executor string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < n; i++ {
		body := fmt.Sprintf(`{"uuid":"uid-%04d","name":"case %d","status":"passed","start":%d,"stop":%d,"labels":[{"name":"suite","value":"gen"}]}`,
			i, i, 1700000000000+i, 1700000001000+i)
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf(pattern, i)), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if executor != "" {
		writeImportFile(t, filepath.Join(dir, "executor.json"), executor)
	}
}

// TestRemoteImportIdentityExplicitRef pins tier 1: an explicit body ref on
// an executor-LESS source binds resolve-or-create — the run did not
// exist, the import creates it under exactly that ref (whitespace
// trimmed), and the returned-ref contract answers the same ref everywhere
// (202 up front, job GET at done). Tier 3 would apply without the ref.
func TestRemoteImportIdentityExplicitRef(t *testing.T) {
	t.Parallel()
	e, c := streamingEnv(t, allowPrivateCfg)
	createIdentityProject(t, e, "imp")
	dir := t.TempDir()
	genIdentityResultsDir(t, dir, "aaa-%04d-result.json", 3, "")
	src, _ := listingSource(t, dir)

	jobID, accepted := enqueueProjectImport(t, c, "imp",
		`{"url":"`+src.URL+`/", "ref":"  ci-manual#7  "}`)
	if got, _ := accepted["ref"].(string); got != "ci-manual#7" {
		t.Fatalf("202 ref = %q, want the trimmed explicit ref ci-manual#7: %v", got, accepted)
	}
	final := projectImportStatus(t, c, "imp", jobID, "done", 20*time.Second)
	if got, _ := final["ref"].(string); got != "ci-manual#7" {
		t.Fatalf("job ref = %q, want ci-manual#7: %v", got, final)
	}
	runID, _ := final["testrunId"].(string)
	if runID == "" {
		t.Fatalf("no testrunId after done: %v", final)
	}
	assertRunLifecycle(t, e, "imp", runID, "finished", "implicit-batch")
	// Resolve-or-create: the run exists under the explicit ref (the
	// first batch created it — nothing pre-existed).
	status, _, runBody := getJSON(t, e, "/api/v1/projects/imp/testruns/"+runID)
	if status != 200 {
		t.Fatalf("run detail: %d %v", status, runBody)
	}
	if got, _ := listData(t, runBody)["externalRef"].(string); got != "ci-manual#7" {
		t.Fatalf("run externalRef = %q, want ci-manual#7: %v", got, runBody)
	}
}

// TestRemoteImportIdentityExecutorDerived pins tier 2 — the hard case: an
// executor-bearing source with MORE files than one batch (256 default)
// whose executor.json sorts after every result file, so it rides the
// SECOND batch. The job must still resolve the executor-derived ref
// (job#buildOrder), never the UP- fallback. Without the pre-stream probe
// a per-batch peek would see no executor in batch 1 and fall through to
// the assigned ref (or fail with external-ref-required outright).
func TestRemoteImportIdentityExecutorDerived(t *testing.T) {
	t.Parallel()
	e, c := streamingEnv(t, allowPrivateCfg)
	createIdentityProject(t, e, "imp")
	dir := t.TempDir()
	genIdentityResultsDir(t, dir, "aaa-%04d-result.json", 300,
		`{"buildName":"late-job","buildOrder":9,"type":"jenkins"}`)
	src, _ := listingSource(t, dir)

	jobID, _ := enqueueProjectImport(t, c, "imp", `{"url":"`+src.URL+`/"}`)
	// quiet box (-race): 6.6s wait (461ms non-race; TestRemoteImportIdentityExecutorDerived, 2026-12-12);
	// 50x (5m50s) covers a 20-hog saturated -race run (65.3s measured).
	final := projectImportStatusWait(t, c, "imp", jobID, "done", wait.Bound{
		What:     "project import job reaches done",
		Quiet:    7 * time.Second,
		Multiple: 50,
		Every:    50 * time.Millisecond,
	})
	if got, _ := final["ref"].(string); got != "late-job#9" {
		t.Fatalf("ref = %q, want executor-derived late-job#9 (the probe must beat the late batch): %v", got, final)
	}
	if got, _ := final["testrunId"].(string); got == "" {
		t.Fatalf("no testrunId: %v", final)
	}
	counts, _ := final["counts"].(map[string]any)
	if imported, _ := counts["imported"].(float64); imported != 301 {
		t.Fatalf("imported = %v, want 301 (300 results + executor.json): %v", imported, counts)
	}
	// The batch count proves the multi-batch shape the probe exists for.
	if frames := importProgressPhaseCount(t, e, "batch"); frames < 2 {
		t.Fatalf("expected a multi-batch import (300 files over the 256-file default), got %d batch frames", frames)
	}
}

// TestRemoteImportIdentityAssigned pins tier 3: an executor-less source
// gets the server-assigned UP-<8hex> ref — format-pinned, deterministic
// (the exact mint of the server's own function for this URL), and the
// SAME value the job status GET and the SSE done frame carry.
func TestRemoteImportIdentityAssigned(t *testing.T) {
	t.Parallel()
	e, c := streamingEnv(t, allowPrivateCfg)
	createIdentityProject(t, e, "imp")
	dir := t.TempDir()
	genIdentityResultsDir(t, dir, "aaa-%04d-result.json", 3, "")
	src, _ := listingSource(t, dir)
	srcURL := src.URL + "/"

	sse := openSSE(t, e, "project.imp", "")
	defer sse.close()

	jobID, _ := enqueueProjectImport(t, c, "imp", `{"url":"`+srcURL+`"}`)
	final := projectImportStatus(t, c, "imp", jobID, "done", 20*time.Second)
	ref, _ := final["ref"].(string)
	if !upRefPattern.MatchString(ref) {
		t.Fatalf("assigned ref %q does not match ^UP-[0-9a-f]{8}$: %v", ref, final)
	}
	if want := server.AssignedImportRefForTest(srcURL); ref != want {
		t.Fatalf("assigned ref = %s, want the deterministic mint %s", ref, want)
	}
	// The SSE done frame carries the ref (returned-ref contract).
	frame := sse.wait(t, 20*time.Second, "import.progress", `"phase":"done"`)
	var done map[string]any
	if err := json.Unmarshal([]byte(frame.data), &done); err != nil {
		t.Fatalf("done frame not JSON: %v (%s)", err, frame.data)
	}
	if doneRef, _ := done["ref"].(string); doneRef != ref {
		t.Fatalf("done frame ref = %q, want %q: %v", doneRef, ref, done)
	}
	if got, _ := done["testrunId"].(string); got == "" {
		t.Fatalf("done frame has no testrunId: %v", done)
	}
}

// TestRemoteImportIdentitySameURLConvergence pins the convergence
// contract: two project-scoped imports of the same executor-less URL —
// two jobs, ONE run. The second import dedupes every file (imported 0),
// the project's run list holds exactly one run, and RSQL filtering by the
// assigned external_ref finds it (the query plane is unchanged for
// assigned refs). The folded-in re-POST leg (formerly the deleted
// TestRemoteImportIdentityIdempotentRePOST) pins the same contract on
// the EXPLICIT-ref lane: two enqueues under one ref, two jobs, one
// finished run, unchanged counts.
func TestRemoteImportIdentitySameURLConvergence(t *testing.T) {
	t.Parallel()
	e, c := streamingEnv(t, allowPrivateCfg)
	createIdentityProject(t, e, "imp")
	dir := t.TempDir()
	genIdentityResultsDir(t, dir, "aaa-%04d-result.json", 4, "")
	src, _ := listingSource(t, dir)

	job1, _ := enqueueProjectImport(t, c, "imp", `{"url":"`+src.URL+`/"}`)
	final1 := projectImportStatus(t, c, "imp", job1, "done", 20*time.Second)
	ref1, _ := final1["ref"].(string)
	run1, _ := final1["testrunId"].(string)

	job2, _ := enqueueProjectImport(t, c, "imp", `{"url":"`+src.URL+`/"}`)
	final2 := projectImportStatus(t, c, "imp", job2, "done", 20*time.Second)
	ref2, _ := final2["ref"].(string)
	run2, _ := final2["testrunId"].(string)

	if ref2 != ref1 || run2 != run1 {
		t.Fatalf("same URL diverged: run1=%s/%s run2=%s/%s", run1, ref1, run2, ref2)
	}
	counts, _ := final2["counts"].(map[string]any)
	if imported, _ := counts["imported"].(float64); imported != 0 {
		t.Fatalf("re-import imported %v files, want 0 (dedupe): %v", imported, counts)
	}
	if deduped, _ := counts["deduped"].(float64); deduped != 4 {
		t.Fatalf("re-import deduped = %v, want 4: %v", deduped, counts)
	}

	// The project's run list holds exactly the one converged run.
	status, _, listBody := getJSON(t, e, "/api/v1/projects/imp/testruns")
	if status != 200 {
		t.Fatalf("run list: %d %v", status, listBody)
	}
	list, _ := listBody["data"].([]any)
	if len(list) != 1 {
		t.Fatalf("project holds %d runs after two same-URL imports, want 1: %v", len(list), listBody)
	}
	// RSQL by the assigned ref finds the run (refs are first-class; the
	// field name is external_ref, like the column).
	fstatus, _, fbody := getJSON(t, e, "/api/v1/projects/imp/testruns?filter="+
		url.QueryEscape(`external_ref=="`+ref1+`"`))
	if fstatus != 200 {
		t.Fatalf("RSQL filter by assigned ref: %d %v", fstatus, fbody)
	}
	filtered, _ := fbody["data"].([]any)
	if len(filtered) != 1 {
		t.Fatalf("RSQL externalRef==%s found %d runs: %v", ref1, len(filtered), fbody)
	}

	// The EXPLICIT-ref re-POST contract (folded leg): enqueueing the same
	// explicit-ref import twice runs two jobs but leaves ONE finished run
	// with unchanged counts. A FRESH source dir — the convergence phases
	// above already imported src, so reusing it would make job3 itself
	// import 0 and "job4 imported 0" would prove nothing about the
	// re-POST dedupe. The fresh dir gives this phase its own real first
	// landing (job3 imports 4), so job4's 0 genuinely pins the dedupe.
	dir2 := t.TempDir()
	genIdentityResultsDir(t, dir2, "bbb-%04d-result.json", 4, "")
	src2, _ := listingSource(t, dir2)
	body := `{"url":"` + src2.URL + `/", "ref":"repost#1"}`
	job3, _ := enqueueProjectImport(t, c, "imp", body)
	final3 := projectImportStatus(t, c, "imp", job3, "done", 20*time.Second)
	counts3, _ := final3["counts"].(map[string]any)
	if imported, _ := counts3["imported"].(float64); imported != 4 {
		t.Fatalf("re-POST phase's first landing imported %v, want 4 (the fresh source's real landing): %v", imported, counts3)
	}
	job4, _ := enqueueProjectImport(t, c, "imp", body)
	final4 := projectImportStatus(t, c, "imp", job4, "done", 20*time.Second)
	if job3 == job4 {
		t.Fatalf("re-POST returned the same job id %s", job3)
	}
	run3, _ := final3["testrunId"].(string)
	run4, _ := final4["testrunId"].(string)
	if run3 != run4 {
		t.Fatalf("re-POST landed on a different run: %s vs %s", run3, run4)
	}
	assertRunLifecycle(t, e, "imp", run3, "finished", "implicit-batch")
	countsRe, _ := final4["counts"].(map[string]any)
	if imported, _ := countsRe["imported"].(float64); imported != 0 {
		t.Fatalf("re-POST imported %v, want 0 (idempotent dedupe): %v", imported, countsRe)
	}
}

// staticReportSource serves dir the way a published report is really
// hosted (GH-Pages / nginx DirectoryIndex): "http://host/" IS
// index.html — no directory listing markup at the root. This is the
// transport shape where a REAL shell's options block is reachable.
func staticReportSource(t *testing.T, dir string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.FileServer(http.Dir(dir)))
	t.Cleanup(srv.Close)
	return srv
}

// TestRemoteImportIdentityAllure3ShellExecutor pins the tier-2 probe on
// the allure3-report family against a REAL shell-shaped index.html —
// the genuine allure@3.16.0 fixture (internal/importfmt/testdata/
// allure3-report): the options object is followed by template HTML
// (`…};\n</script>…`), so only a decoder-style one-value parse reads it.
// The probe must share the stream's own parser — a drifted whole-tail
// json.Unmarshal ALWAYS failed on real shells and silently demoted
// every allure3 report to the UP- tier (two runs for one source once a
// re-import of our own synthesized report derived job#buildOrder).
func TestRemoteImportIdentityAllure3ShellExecutor(t *testing.T) {
	t.Parallel()
	e, c := streamingEnv(t, allowPrivateCfg)
	createIdentityProject(t, e, "imp")
	src := staticReportSource(t, filepath.Join("..", "importfmt", "testdata", "allure3-report"))

	jobID, _ := enqueueProjectImport(t, c, "imp", `{"url":"`+src.URL+`/"}`)
	final := projectImportStatus(t, c, "imp", jobID, "done", 30*time.Second)
	if got, _ := final["format"].(string); got != "allure3-report" {
		t.Fatalf("classified format = %q, want allure3-report: %v", got, final)
	}
	// The fixture's options block carries executor ci-tests / buildOrder
	// 42 (recorded from the genuine CLI) — the executor tier must win.
	if got, _ := final["ref"].(string); got != "ci-tests#42" {
		t.Fatalf("ref = %q, want executor-derived ci-tests#42 (the probe must parse the REAL shell — options object + trailing HTML — not fall to UP-): %v", got, final)
	}
	if ev := importRefEvent(t, e, jobID); ev["tier"] != "executor" {
		t.Fatalf("ref event = %v, want tier executor", ev)
	}
}

// flakyExecutorSource serves dir as an apache-style listing like
// listingSource, but the first failN GETs of executor.json answer 500
// (failN < 0: every GET 500s) — the transient-unavailability shape the
// probe's bounded retry exists for.
func flakyExecutorSource(t *testing.T, dir string, failN int64) *httptest.Server {
	t.Helper()
	var execFetches int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := filepath.Join(dir, filepath.Clean("/"+r.URL.Path))
		if strings.HasSuffix(p, "executor.json") {
			n := atomic.AddInt64(&execFetches, 1)
			if failN < 0 || n <= failN {
				http.Error(w, "transient", 500)
				return
			}
		}
		if st, err := os.Stat(p); err == nil && !st.IsDir() { //nolint:gosec // G703: the test's own fixture server: r.URL.Path is confined under the fixture dir by the leading-slash Clean join, and its only client is the server under test fetching the fixture's own listing (fix-lint-gosec, R-LG-4)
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
		for _, en := range entries {
			href := en.Name()
			if en.IsDir() {
				href += "/"
			}
			fmt.Fprintf(&b, `<a href="%s">%s</a> `, href, en.Name())
		}
		b.WriteString("</body></html>")
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(b.String()))
	}))
	t.Cleanup(srv.Close)
	return srv
}

// importRefEvent returns the job's recorded identity decision — the
// import.progress frame with phase "ref" (tier + unavailable paths).
func importRefEvent(t *testing.T, e *env, jobID string) map[string]any {
	t.Helper()
	rows, err := e.dbh.Read.Query(
		`SELECT payload FROM event_outbox WHERE event_type = 'import.progress'`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var raw string
		if serr := rows.Scan(&raw); serr != nil {
			t.Fatal(serr)
		}
		var payload struct {
			Job         string   `json:"job"`
			Phase       string   `json:"phase"`
			Tier        string   `json:"tier"`
			Ref         string   `json:"ref"`
			Unavailable []string `json:"unavailable"`
		}
		if json.Unmarshal([]byte(raw), &payload) == nil && payload.Job == jobID && payload.Phase == "ref" {
			// re-marshal the fields we assert on
			out := map[string]any{"tier": payload.Tier, "ref": payload.Ref}
			if len(payload.Unavailable) > 0 {
				out["unavailable"] = payload.Unavailable
			}
			return out
		}
	}
	if rerr := rows.Err(); rerr != nil {
		t.Fatal(rerr)
	}
	t.Fatalf("no phase:ref event recorded for job %s", jobID)
	return nil
}

// TestRemoteImportIdentityProbeRetry pins the probe's transient handling
// (the MED review finding): a 5xx on the executor probe is NOT absence.
// First sub-case: executor.json 500s once, then serves — the bounded
// retry must recover it and the executor tier must win (the pre-fix code
// read "absent", minted UP-<hash>, and a healthy re-import then derived
// job#buildOrder — two runs for one source). Second sub-case: the
// executor stays unavailable — the demotion to the assigned ref is
// honest and RECORDED (phase:ref event with tier + unavailable paths).
func TestRemoteImportIdentityProbeRetry(t *testing.T) {
	t.Parallel()
	e, c := streamingEnv(t, allowPrivateCfg)
	createIdentityProject(t, e, "imp")

	// Transient: first executor.json GET 500s, the retry recovers it.
	dir := t.TempDir()
	genIdentityResultsDir(t, dir, "aaa-%04d-result.json", 2,
		`{"buildName":"flaky-job","buildOrder":11}`)
	src := flakyExecutorSource(t, dir, 1)
	jobID, _ := enqueueProjectImport(t, c, "imp", `{"url":"`+src.URL+`/"}`)
	final := projectImportStatus(t, c, "imp", jobID, "done", 30*time.Second)
	if got, _ := final["ref"].(string); got != "flaky-job#11" {
		t.Fatalf("ref = %q, want executor-derived flaky-job#11 (one 5xx must not demote tier 2): %v", got, final)
	}
	if ev := importRefEvent(t, e, jobID); ev["tier"] != "executor" {
		t.Fatalf("ref event = %v, want tier executor", ev)
	}

	// Demoted-and-recorded: the probe's TWO reads (attempt + bounded
	// retry) both 500, so the executor stays unavailable and the identity
	// falls to the assigned tier — but the stream's own later read
	// serves, the import lands, and the demotion is RECORDED, not silent
	// (the exact shape that would otherwise mint two runs for one source
	// on a healthy re-import).
	dir2 := t.TempDir()
	genIdentityResultsDir(t, dir2, "aaa-%04d-result.json", 2,
		`{"buildName":"flaky-job","buildOrder":12}`)
	src2 := flakyExecutorSource(t, dir2, 2)
	jobID2, _ := enqueueProjectImport(t, c, "imp", `{"url":"`+src2.URL+"/"+`"}`)
	final2 := projectImportStatus(t, c, "imp", jobID2, "done", 30*time.Second)
	ref2, _ := final2["ref"].(string)
	if !upRefPattern.MatchString(ref2) {
		t.Fatalf("ref = %q, want the assigned UP- fallback: %v", ref2, final2)
	}
	ev := importRefEvent(t, e, jobID2)
	if ev["tier"] != "assigned" {
		t.Fatalf("ref event = %v, want tier assigned", ev)
	}
	unavail, _ := ev["unavailable"].([]string)
	if len(unavail) != 1 || unavail[0] != "executor.json" {
		t.Fatalf("ref event unavailable = %v, want [executor.json]", ev)
	}
}

// TestRemoteImportIdentityExplicitBeatsExecutor pins the tier ORDER on an
// executor-bearing source: an explicit ref still wins (tier 1 > tier 2).
func TestRemoteImportIdentityExplicitBeatsExecutor(t *testing.T) {
	t.Parallel()
	e, c := streamingEnv(t, allowPrivateCfg)
	createIdentityProject(t, e, "imp")
	dir := t.TempDir()
	genIdentityResultsDir(t, dir, "aaa-%04d-result.json", 3,
		`{"buildName":"derived-job","buildOrder":3}`)
	src, _ := listingSource(t, dir)

	jobID, _ := enqueueProjectImport(t, c, "imp",
		`{"url":"`+src.URL+`/", "ref":"override#1"}`)
	final := projectImportStatus(t, c, "imp", jobID, "done", 20*time.Second)
	if got, _ := final["ref"].(string); got != "override#1" {
		t.Fatalf("ref = %q, want the explicit override#1 (tier 1 beats the executor tier): %v", got, final)
	}
}

// TestRemoteImportIdentityStatusBinding pins the project-scoped status
// route's ownership: a job answers on ITS project and 404s with the
// anti-oracle envelope on any other; once the run resolved, the
// RUN-scoped status route serves the same job (one shared plane) —
// and a fresh process (empty in-memory plane) answers done from the
// durable fallback (the folded-in durability leg: one boot covers
// binding AND restart-safety for the late-bound job whose accepted
// audit row carries no testrun).
func TestRemoteImportIdentityStatusBinding(t *testing.T) {
	t.Parallel()
	e, c := streamingEnv(t, allowPrivateCfg)
	createIdentityProject(t, e, "imp")
	dir := t.TempDir()
	genIdentityResultsDir(t, dir, "aaa-%04d-result.json", 2, "")
	src, _ := listingSource(t, dir)

	jobID, _ := enqueueProjectImport(t, c, "imp", `{"url":"`+src.URL+`/"}`)
	final := projectImportStatus(t, c, "imp", jobID, "done", 20*time.Second)
	ref, _ := final["ref"].(string)

	// A DIFFERENT EXISTING project: the anti-oracle envelope (identical
	// to an unknown job id — a wrong project learns nothing beyond
	// "not here"). An unknown project passes the auto-create-aware gate
	// and lands on the same import-job-unknown envelope (no job could
	// exist for it).
	createIdentityProject(t, e, "other")
	resp, err := c.client.Get(c.base + "/api/v1/projects/other/remote-import/" + jobID)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != 404 || !strings.Contains(string(raw), "import-job-unknown") {
		t.Fatalf("cross-project status = %d: %s", resp.StatusCode, raw)
	}
	// Unknown id: 404.
	resp2, err := c.client.Get(c.base + "/api/v1/projects/imp/remote-import/no-such-job")
	if err != nil {
		t.Fatal(err)
	}
	raw2, _ := io.ReadAll(resp2.Body)
	_ = resp2.Body.Close()
	if resp2.StatusCode != 404 || !strings.Contains(string(raw2), "import-job-unknown") {
		t.Fatalf("unknown job = %d: %s", resp2.StatusCode, raw2)
	}
	// The run-scoped route serves the same job once the run resolved.
	resp3, err := c.client.Get(c.base + escapeImportPath(
		"/api/v1/projects/imp/testruns/"+ref+"/remote-import/"+jobID))
	if err != nil {
		t.Fatal(err)
	}
	raw3, _ := io.ReadAll(resp3.Body)
	_ = resp3.Body.Close()
	if resp3.StatusCode != 200 || !strings.Contains(string(raw3), `"done"`) {
		t.Fatalf("run-scoped status of a project-scoped job = %d: %s", resp3.StatusCode, raw3)
	}

	// Durability (folded from the deleted TestRemoteImportIdentity-
	// Durability): a fresh process answers done from the durable
	// fallbacks for this late-bound job.
	srv2 := server.New(importEnvConfig(), e.dbh, e.store, e.svc, nil)
	ts2 := serveEnv(t, srv2)
	resp4, err := http.Get(ts2.URL + "/api/v1/projects/imp/remote-import/" + jobID)
	if err != nil {
		t.Fatal(err)
	}
	raw4, _ := io.ReadAll(resp4.Body)
	_ = resp4.Body.Close()
	if resp4.StatusCode != 200 || !strings.Contains(string(raw4), `"done"`) {
		t.Fatalf("durable project-scoped status = %d: %s", resp4.StatusCode, raw4)
	}
}

// TestRemoteImportIdentityUPNormalization pins the recorded URL
// normalization decision (identity hashing input): scheme+host
// case-insensitive, default ports dropped (non-default kept), path
// CASE-SENSITIVE and never slash-folded, query order-insensitive,
// fragment ignored.
func TestRemoteImportIdentityUPNormalization(t *testing.T) {
	t.Parallel()
	same := [][2]string{
		{"https://CI.Example.Test/Artifacts/42/", "https://ci.example.test/Artifacts/42/"},
		{"https://ci.example.test:443/a/", "https://ci.example.test/a/"},           // default port dropped
		{"http://ci.example.test:80/a", "http://ci.example.test/a"},                // http default dropped
		{"https://ci.example.test:8443/a/", "https://ci.example.test:8443/a/"},     // non-default kept
		{"https://ci.example.test/r?b=2&a=1", "https://ci.example.test/r?a=1&b=2"}, // query order
		{"https://ci.example.test/r#section", "https://ci.example.test/r"},         // fragment
	}
	for _, pair := range same {
		if a, b := server.AssignedImportRefForTest(pair[0]), server.AssignedImportRefForTest(pair[1]); a != b {
			t.Errorf("normalized identity of %q != %q (%s vs %s)", pair[0], pair[1], a, b)
		}
	}
	diff := [][2]string{
		{"https://ci.example.test/Artifacts/", "https://ci.example.test/artifacts/"}, // path case
		{"https://ci.example.test/a", "https://ci.example.test/a/"},                  // no slash folding
		{"https://ci.example.test/r?a=1", "https://ci.example.test/r?a=2"},           // query values
	}
	for _, pair := range diff {
		if a, b := server.AssignedImportRefForTest(pair[0]), server.AssignedImportRefForTest(pair[1]); a == b {
			t.Errorf("normalized identity of %q collides with %q", pair[0], pair[1])
		}
	}
	// The normalized form itself is the canonical URL string.
	if got := server.NormalizeImportURLForTest("https://CI.Example.Test:443/r?b=2&a=1"); got != "https://ci.example.test/r?a=1&b=2" {
		t.Fatalf("normalize = %q", got)
	}
}

// importProgressPhaseCount counts import.progress frames of one phase in
// the event outbox.
func importProgressPhaseCount(t *testing.T, e *env, phase string) int {
	t.Helper()
	rows, err := e.dbh.Read.Query(
		`SELECT payload FROM event_outbox WHERE event_type = 'import.progress'`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		var raw string
		if serr := rows.Scan(&raw); serr != nil {
			t.Fatal(serr)
		}
		var payload struct {
			Phase string `json:"phase"`
		}
		if json.Unmarshal([]byte(raw), &payload) == nil && payload.Phase == phase {
			n++
		}
	}
	if rerr := rows.Err(); rerr != nil {
		t.Fatal(rerr)
	}
	return n
}

// TestRemoteImportIdentityAutoCreateSeam pins the URL-import 404 seam fix
// (openspec add-project-create, task 1.3 — the user-reproduced bug): with
// auto-create ON (the default), enqueueing an import for a BRAND-NEW
// project name answers 202 — the enqueue carries the same auto-create
// awareness /uploads has, and the job's first ingest batch provisions the
// project row. Before the fix the enqueue 404'd before any job ran while
// a --results-dir upload to the same name succeeded.
func TestRemoteImportIdentityAutoCreateSeam(t *testing.T) {
	t.Parallel()
	e, c := streamingEnv(t, allowPrivateCfg)
	// NO createIdentityProject — the whole point: the project is unknown.
	dir := t.TempDir()
	genIdentityResultsDir(t, dir, "seam-%04d-result.json", 3, "")
	src, _ := listingSource(t, dir)

	jobID, _ := enqueueProjectImport(t, c, "brand-new", `{"url":"`+src.URL+`/"}`)
	final := projectImportStatus(t, c, "brand-new", jobID, "done", 20*time.Second)

	// The project row landed (provisioned by the first batch, not by the
	// enqueue) and the run finished under the assigned UP- ref.
	var one int
	if err := e.dbh.Read.QueryRow(`SELECT 1 FROM projects WHERE id = 'brand-new'`).Scan(&one); err != nil {
		t.Fatalf("project row never landed: %v", err)
	}
	if ref, _ := final["ref"].(string); !upRefPattern.MatchString(ref) {
		t.Fatalf("assigned ref = %q, want UP-<8hex>", ref)
	}
	assertRunLifecycle(t, e, "brand-new", final["testrunId"].(string), "finished", "implicit-batch")

	// The same enqueue WITHOUT auto-create 404s (below) — and a status
	// poll in the pre-batch window must answer the job, not a project
	// 404: the job above is already done, but the same route serves it.
	again := projectImportStatusOK(t, c, "brand-new", jobID)
	if s, _ := again["status"].(string); s != "done" {
		t.Fatalf("status after done = %v, want done", again)
	}
}

// projectImportStatusOK is projectImportStatus's single-poll variant: one
// GET, failing on anything but 200 (the seam's status-window assert).
func projectImportStatusOK(t *testing.T, c importClient, project, jobID string) map[string]any {
	t.Helper()
	resp, err := c.client.Get(c.base + "/api/v1/projects/" + project + "/remote-import/" + jobID)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var parsed map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&parsed)
	if resp.StatusCode != 200 {
		t.Fatalf("project import status = %d: %v", resp.StatusCode, parsed)
	}
	data, _ := parsed["data"].(map[string]any)
	return data
}

// TestRemoteImportIdentityAutoCreateOffRefuses pins the other half of the
// seam: with auto-create OFF (CI-locked installs), the enqueue keeps the
// honest 404 project-not-found — with the explicit-create guidance naming
// the new door (POST /api/v1/projects).
func TestRemoteImportIdentityAutoCreateOffRefuses(t *testing.T) {
	t.Parallel()
	e := newEnv(t, func(cfg *config.Config, o *ingest.Options) {
		cfg.AutoCreateProjects = false
		o.AutoCreateProjects = false
	})
	c := importClient{t: t, base: e.ts.URL, client: e.client}

	status, parsed := c.post("/api/v1/projects/locked-down/remote-import", `{"url":"http://127.0.0.1:9/r"}`)
	if status != http.StatusNotFound || errCode(t, parsed) != "project-not-found" {
		t.Fatalf("enqueue with auto-create off = %d: %v", status, parsed)
	}
	if g, _ := parsed["guidance"].(string); !strings.Contains(g, "POST /api/v1/projects") {
		t.Fatalf("404 guidance must name the explicit-create door: %v", parsed)
	}
	// And no job state was minted for the refused project.
	var n int
	if err := e.dbh.Read.QueryRow(`SELECT COUNT(1) FROM jobs WHERE name LIKE 'remote-import:%'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("refused enqueue left %d job rows", n)
	}
}

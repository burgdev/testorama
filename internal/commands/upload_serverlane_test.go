package commands

// upload_serverlane_test.go — the ref-less URL lane (openspec
// add-remote-import-identity): `testo upload <URL>` with NO --testrun-ref
// enqueues the project-scoped server job, polls it to done, prints the
// outcome and the returned-ref completion line. A fake API server drives
// the wire contract; the fat-binary seam is stubbed non-nil (only the
// full binary reaches this code).

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/burgdev/testorama/internal/testutil/cienv"
)

// fakeJobServer accepts the project-scoped remote-import enqueue, the job
// status polls, and the run-detail GET; it records every request.
type fakeJobServer struct {
	mu        sync.Mutex
	srv       *httptest.Server
	enqueued  []string                        // raw enqueue bodies
	polls     int                             // status GETs
	stuck     bool                            // never leave "running"
	enqueueSt string                          // the 202's ref ("" = tier 3, resolves during the job)
	finalRef  string                          // the done frame's ref
	jobErr    *struct{ Code, Message string } // when set, the job ends error
	runView   map[string]any

	// Progress-surfacing fields (openspec add-remote-import fix): when
	// runningFiles > 0 the one "running" frame carries them. NOTE: the fake
	// labels them phase "fetch" to pin the renderer; the real status route
	// answers these counters under phase "import" (the fetch walk and the
	// emit loop are one phase server-side).
	runningFiles         int64
	runningBytes         int64
	runningEstimateFiles int64
	runningEstimateExact bool
}

func newFakeJobServer(t *testing.T) *fakeJobServer {
	t.Helper()
	cienv.Scrub(t)
	f := &fakeJobServer{
		finalRef: "UP-aa11bb22",
		runView: map[string]any{
			"id": "tr-9", "projectId": "p1", "externalRef": "UP-aa11bb22",
			"lifecycle": "finished", "verdict": "passed",
			"counters": map[string]any{"passed": 3, "total": 3},
		},
	}
	mux := http.NewServeMux()
	writeJSON := func(w http.ResponseWriter, v any) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(v)
	}
	mux.HandleFunc("POST /api/v1/projects/{p}/remote-import", func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		f.mu.Lock()
		f.enqueued = append(f.enqueued, string(raw))
		f.mu.Unlock()
		resp := map[string]any{"jobId": "j-1", "status": "queued", "url": "http://src.test/r"}
		if f.enqueueSt != "" {
			resp["ref"] = f.enqueueSt
		}
		writeJSON(w, map[string]any{"data": resp})
	})
	mux.HandleFunc("GET /api/v1/projects/{p}/remote-import/{id}", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		f.polls++
		n := f.polls
		f.mu.Unlock()
		if n == 1 || f.stuck { // one running frame, then the terminal one (or never, when stuck)
			running := map[string]any{"id": "j-1", "status": "running", "phase": "fetch"}
			if f.runningFiles > 0 {
				running["filesFetched"] = f.runningFiles
				running["bytesFetched"] = f.runningBytes
				running["estimate"] = map[string]any{
					"files": f.runningEstimateFiles, "filesExact": f.runningEstimateExact}
			}
			writeJSON(w, map[string]any{"data": running})
			return
		}
		if f.jobErr != nil {
			writeJSON(w, map[string]any{"data": map[string]any{
				"id": "j-1", "status": "error",
				"error": map[string]any{"status": 502, "code": f.jobErr.Code, "message": f.jobErr.Message}}})
			return
		}
		writeJSON(w, map[string]any{"data": map[string]any{
			"id": "j-1", "status": "done", "phase": "done", "ref": f.finalRef,
			"testrunId": "tr-9", "finished": true,
			"counts": map[string]int{"imported": 3, "deduped": 0, "quarantined": 0}}})
	})
	mux.HandleFunc("GET /api/v1/projects/{p}/testruns/{id}", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"data": f.runView})
	})
	// The streaming lane's zero-batch tail (resolve + finish) — only hit
	// by the explicit-ref test's stub.
	mux.HandleFunc("POST /api/v1/projects/{p}/testruns", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, f.runView)
	})
	mux.HandleFunc("POST /api/v1/projects/{p}/testruns/{id}/finish", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, f.runView)
	})
	f.srv = httptest.NewServer(mux)
	t.Cleanup(f.srv.Close)
	return f
}

// stubFatSeam makes the URL lane available (the fat-binary injection).
func stubFatSeam(t *testing.T) {
	t.Helper()
	prev := StreamURLSource
	StreamURLSource = func(context.Context, string, URLStreamOptions, string,
		func(URLEstimate), func(URLStreamBatch) error, func(int, int64, string)) (*URLStreamResult, error) {
		return nil, fmt.Errorf("the streaming lane must not run on the server-lane tests")
	}
	t.Cleanup(func() { StreamURLSource = prev })
}

// TestUploadURLServerLaneCompletion pins the returned-ref contract on the
// CLI side: no --testrun-ref → one enqueue to the project-scoped route,
// poll to done, the completion line prints the ref verbatim with the
// reuse guidance.
func TestUploadURLServerLaneCompletion(t *testing.T) {
	stubFatSeam(t)
	f := newFakeJobServer(t)

	out, errOut := captureOutput(t, func() error {
		return Upload([]string{
			"--api-url", f.srv.URL, "--project", "p1",
			"--format", "text", "--retries", "1", "http://src.test/report.zip",
		})
	})
	// The returned-ref contract lines print on stderr (add-cli-verbosity:
	// contracts are log-lane citizens); stdout carries only data.
	if !strings.Contains(errOut, "testrun tr-9 (UP-aa11bb22)") {
		t.Fatalf("stderr missing the outcome line with the ref:\n%s", errOut)
	}
	want := "Imported as ref UP-aa11bb22 — reuse --testrun-ref UP-aa11bb22 to add further imports to the same testrun."
	if !strings.Contains(errOut, want) {
		t.Fatalf("stderr missing the completion line %q:\n%s", want, errOut)
	}
	if strings.Contains(out, "Imported as ref") {
		t.Fatalf("contract line leaked to stdout:\n%s", out)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.enqueued) != 1 {
		t.Fatalf("enqueue POSTs = %d, want exactly 1", len(f.enqueued))
	}
	if !strings.Contains(f.enqueued[0], `"url":"http://src.test/report.zip"`) {
		t.Fatalf("enqueue body wrong: %s", f.enqueued[0])
	}
	if strings.Contains(f.enqueued[0], "ref") {
		t.Fatalf("ref-less upload must not send a ref: %s", f.enqueued[0])
	}
	if f.polls < 2 {
		t.Fatalf("polls = %d, want ≥2 (a running frame then done)", f.polls)
	}
}

// TestUploadURLServerLaneJSON pins the JSON output shape: one object with
// the job id, the resolved ref, the run id and lifecycle/verdict.
func TestUploadURLServerLaneJSON(t *testing.T) {
	stubFatSeam(t)
	f := newFakeJobServer(t)

	out := captureStdout(t, func() error {
		return Upload([]string{
			"--api-url", f.srv.URL, "--project", "p1",
			"--format", "json", "--retries", "1", "http://src.test/report.zip",
		})
	})
	var parsed struct {
		JobID     string `json:"jobId"`
		Ref       string `json:"externalRef"`
		TestRunID string `json:"testrunId"`
		Lifecycle string `json:"lifecycle"`
		Verdict   string `json:"verdict"`
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(parsed2lines(out))), &parsed); err != nil {
		t.Fatalf("stdout not one JSON object: %v\n%s", err, out)
	}
	if parsed.JobID != "j-1" || parsed.Ref != "UP-aa11bb22" || parsed.TestRunID != "tr-9" {
		t.Fatalf("json = %+v", parsed)
	}
	if parsed.Lifecycle != "finished" || parsed.Verdict != "passed" {
		t.Fatalf("json lifecycle/verdict = %s/%s", parsed.Lifecycle, parsed.Verdict)
	}
}

// TestUploadURLServerLaneExplicitRefRidesStreaming pins that a ref
// CARRIED means the client-side streaming lane (never the server lane).
func TestUploadURLServerLaneExplicitRefRidesStreaming(t *testing.T) {
	stubFatSeam(t)
	f := newFakeJobServer(t)

	var gotRef string
	prev := StreamURLSource
	StreamURLSource = func(_ context.Context, _ string, o URLStreamOptions, _ string,
		_ func(URLEstimate), onBatch func(URLStreamBatch) error, _ func(int, int64, string)) (*URLStreamResult, error) {
		gotRef = o.Ref
		return &URLStreamResult{Format: "allure-results"}, nil
	}
	t.Cleanup(func() { StreamURLSource = prev })

	_ = captureStdout(t, func() error {
		return Upload([]string{
			"--api-url", f.srv.URL, "--project", "p1", "--testrun-ref", "ci#1",
			"--format", "text", "--retries", "1", "http://src.test/report.zip",
		})
	})
	if gotRef != "ci#1" {
		t.Fatalf("streaming lane ref = %q, want ci#1", gotRef)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.enqueued) != 0 {
		t.Fatalf("explicit-ref upload enqueued %d server jobs, want 0", len(f.enqueued))
	}
}

// TestUploadURLServerLaneHeaderRefusal pins the secret posture: client
// -held --header values cannot ride the ref-less server lane (the SERVER
// fetches; secrets never cross the API) — a pointed usage error, no
// request made.
func TestUploadURLServerLaneHeaderRefusal(t *testing.T) {
	stubFatSeam(t)
	f := newFakeJobServer(t)

	err := Upload([]string{
		"--api-url", f.srv.URL, "--project", "p1",
		"--header", "X-Ci-Auth: tok-1", "http://src.test/report.zip",
	})
	var ue UsageError
	if !errors.As(err, &ue) {
		t.Fatalf("err = %v (%T), want a UsageError", err, err)
	}
	if !strings.Contains(err.Error(), "--header") || !strings.Contains(err.Error(), "--testrun-ref") {
		t.Fatalf("refusal must name the tradeoff: %v", err)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.enqueued) != 0 {
		t.Fatalf("refused upload still enqueued: %v", f.enqueued)
	}
}

// TestUploadURLServerLaneEnvHeaderRefusal pins the SAME refusal for the
// env form: TESTORAMA_IMPORT_HEADER_<NAME> entries merge into the
// client-held header set before the lane check, so they cannot silently
// vanish on the ref-less lane (correct by construction — this test
// keeps it true).
func TestUploadURLServerLaneEnvHeaderRefusal(t *testing.T) {
	stubFatSeam(t)
	f := newFakeJobServer(t)
	t.Setenv("TESTORAMA_IMPORT_HEADER_X-Ci-Auth", "tok-env")

	err := Upload([]string{
		"--api-url", f.srv.URL, "--project", "p1",
		"http://src.test/report.zip",
	})
	var ue UsageError
	if !errors.As(err, &ue) {
		t.Fatalf("err = %v (%T), want a UsageError", err, err)
	}
	if !strings.Contains(err.Error(), "TESTORAMA_IMPORT_HEADER") || !strings.Contains(err.Error(), "--testrun-ref") {
		t.Fatalf("refusal must name the env form and the streaming-lane alternative: %v", err)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.enqueued) != 0 {
		t.Fatalf("refused upload still enqueued: %v", f.enqueued)
	}
}

// TestUploadURLServerLaneJobTimeout pins the overall bound: a job stuck
// "running" (a wedged lease) must not hang the CLI forever — past
// --job-timeout it exits naming the job id and how to re-check, and
// never implies the import died (the server job continues).
func TestUploadURLServerLaneJobTimeout(t *testing.T) {
	stubFatSeam(t)
	f := newFakeJobServer(t)
	f.stuck = true

	err := Upload([]string{
		"--api-url", f.srv.URL, "--project", "p1",
		"--job-timeout", "60ms", "--retries", "1", "http://src.test/report.zip",
	})
	if err == nil {
		t.Fatal("stuck job returned nil")
	}
	for _, want := range []string{"j-1", "still running", "/api/v1/projects/p1/remote-import/j-1"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("timeout error missing %q: %v", want, err)
		}
	}
}

// TestUploadURLServerLaneJobError pins the failure mapping: a job that
// ends error fails the upload (exit-class error naming the server's
// envelope), never a silent success.
func TestUploadURLServerLaneJobError(t *testing.T) {
	stubFatSeam(t)
	f := newFakeJobServer(t)
	f.jobErr = &struct{ Code, Message string }{Code: "fetch-failed", Message: "dial tcp: no route"}

	err := Upload([]string{
		"--api-url", f.srv.URL, "--project", "p1",
		"--format", "text", "--retries", "1", "http://src.test/report.zip",
	})
	if err == nil {
		t.Fatal("failed job returned nil")
	}
	if !strings.Contains(err.Error(), "fetch-failed") || !strings.Contains(err.Error(), "no route") {
		t.Fatalf("error must carry the server envelope: %v", err)
	}
}

// TestUploadURLServerLaneAllowPrivateRefusal pins the security posture:
// --allow-private-hosts lifts the netguard for the LOCAL fetch only — a
// CLI flag must never reach the server's SSRF options. On the ref-less
// lane (the SERVER fetches) it is a pointed usage refusal naming both
// remedies, and NO enqueue is made.
func TestUploadURLServerLaneAllowPrivateRefusal(t *testing.T) {
	stubFatSeam(t)
	f := newFakeJobServer(t)

	err := Upload([]string{
		"--api-url", f.srv.URL, "--project", "p1",
		"--allow-private-hosts", "--retries", "1", "http://10.0.3.30/artifacts/42/allure-report",
	})
	var ue UsageError
	if !errors.As(err, &ue) {
		t.Fatalf("err = %v (%T), want a UsageError", err, err)
	}
	for _, want := range []string{"--allow-private-hosts", "--testrun-ref", "allow_private_hosts"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("refusal missing %q: %v", want, err)
		}
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.enqueued) != 0 {
		t.Fatalf("refused upload still enqueued: %v", f.enqueued)
	}
}

// TestUploadAllowPrivateHostsRequiresURLSource pins that the flag is
// URL-source-scoped: a --results-dir upload never fetches a remote
// location, so the opt-in there is a pointed usage error, not a silent
// no-op.
func TestUploadAllowPrivateHostsRequiresURLSource(t *testing.T) {
	cienv.Scrub(t)
	stubFatSeam(t)
	err := Upload([]string{
		"--api-url", "http://x.test", "--project", "p1",
		"--testrun-ref", "ci#1", "--allow-private-hosts",
		"--results-dir", t.TempDir(),
	})
	var ue UsageError
	if !errors.As(err, &ue) {
		t.Fatalf("err = %v (%T), want a UsageError", err, err)
	}
	if !strings.Contains(err.Error(), "applies only to URL sources") {
		t.Fatalf("refusal must scope the flag to URL sources: %v", err)
	}
}

// TestUploadResultsDirRefStillRequired pins that the ref stays REQUIRED
// for --results-dir uploads (no report to derive an identity from).
func TestUploadResultsDirRefStillRequired(t *testing.T) {
	cienv.Scrub(t)
	stubFatSeam(t)
	err := Upload([]string{
		"--api-url", "http://x.test", "--project", "p1",
		"--results-dir", t.TempDir(),
	})
	if err == nil || !strings.Contains(err.Error(), "--testrun-ref is required") {
		t.Fatalf("err = %v, want the required-ref error", err)
	}
}

// TestUploadURLServerLaneMaxFilesOverride pins the bug fix: --max-files
// on the ref-less server lane must reach the enqueue body as max_files
// (previously it was parsed but silently dropped — the flag had no
// effect on this lane at all, server config.max_files always won).
// --max-files 0 (the flag default, "no override") must send no
// max_files key at all — the server's own default applies, same
// absent-key convention the ref field already uses on this lane.
func TestUploadURLServerLaneMaxFilesOverride(t *testing.T) {
	stubFatSeam(t)
	f := newFakeJobServer(t)

	if err := Upload([]string{
		"--api-url", f.srv.URL, "--project", "p1",
		"--max-files", "50000", "--format", "text", "--retries", "1", "http://src.test/report.zip",
	}); err != nil {
		t.Fatalf("upload: %v", err)
	}
	f.mu.Lock()
	enqueued := append([]string(nil), f.enqueued...)
	f.mu.Unlock()
	if len(enqueued) != 1 {
		t.Fatalf("enqueue POSTs = %d, want exactly 1", len(enqueued))
	}
	if !strings.Contains(enqueued[0], `"max_files":50000`) {
		t.Fatalf("enqueue body missing max_files override: %s", enqueued[0])
	}

	f2 := newFakeJobServer(t)
	if err := Upload([]string{
		"--api-url", f2.srv.URL, "--project", "p1",
		"--format", "text", "--retries", "1", "http://src.test/report.zip",
	}); err != nil {
		t.Fatalf("upload (no override): %v", err)
	}
	f2.mu.Lock()
	defer f2.mu.Unlock()
	if len(f2.enqueued) != 1 {
		t.Fatalf("enqueue POSTs = %d, want exactly 1", len(f2.enqueued))
	}
	if strings.Contains(f2.enqueued[0], "max_files") {
		t.Fatalf("--max-files 0 (default) must send no max_files key — the deployment default applies: %s", f2.enqueued[0])
	}
}

// TestUploadURLServerLaneProgressLine pins the silence fix: the poll
// loop must render the job's live phase/counters instead of saying
// nothing between the enqueue line and the terminal outcome. The fake
// server's one "running" frame carries filesFetched/estimate (labeled
// "fetch" here to pin the renderer — the real route reports these
// counters under phase "import"); on a non-TTY (every test run)
// jobProgressLine logs once per phase, so the running frame's "fetch"
// phase must produce a visible line naming the counts.
func TestUploadURLServerLaneProgressLine(t *testing.T) {
	stubFatSeam(t)
	f := newFakeJobServer(t)
	f.runningFiles, f.runningBytes = 7, 12345
	f.runningEstimateFiles, f.runningEstimateExact = 20, true

	_, errOut := captureOutput(t, func() error {
		return Upload([]string{
			"--api-url", f.srv.URL, "--project", "p1",
			"--format", "text", "--retries", "1", "http://src.test/report.zip",
		})
	})
	if !strings.Contains(errOut, "fetch: ↓ 7/20 files") {
		t.Fatalf("stderr missing the live fetch-progress line:\n%s", errOut)
	}
}

// parsed2lines trims the captured stdout to the LAST non-empty line if
// several were written (the enqueue notices go to stderr; stdout carries
// exactly the outcome object).
func parsed2lines(out string) string {
	lines := strings.Split(strings.TrimSpace(out), "\n")
	return lines[len(lines)-1]
}

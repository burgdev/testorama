package commands

// watch_executor_test.go — the wrapper side of the executor-at-creation
// law: the watch/run create body (prepare) pins the executor context on
// the run BEFORE any results import, and the batch lanes (project-level
// uploads) carry X-Testrun-Executor on every POST — any batch can be the
// first one that lands, and the first batch creates the run.

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/testutil/cienv"
)

// fakeExecutorServer accepts the create/upload/finish calls the wrapper
// lanes make and records the executor carriers (create body + header).
type fakeExecutorServer struct {
	mu       sync.Mutex
	srv      *httptest.Server
	creates  []map[string]any // parsed create bodies
	headers  []string         // X-Testrun-Executor per upload POST
	uploadN  int
	finishes []string // raw finish bodies
}

func newFakeExecutorServer(t *testing.T) *fakeExecutorServer {
	t.Helper()
	f := &fakeExecutorServer{}
	mux := http.NewServeMux()
	writeJSON := func(w http.ResponseWriter, v any) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(v)
	}
	view := map[string]any{
		"id": "tr-1", "projectId": "acme", "externalRef": "ci#1",
		"lifecycle": "live", "verdict": "unknown",
		"counters": map[string]any{"passed": 0, "total": 0},
	}
	mux.HandleFunc("POST /api/v1/projects/{p}/testruns", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		f.mu.Lock()
		f.creates = append(f.creates, body)
		f.mu.Unlock()
		w.WriteHeader(http.StatusCreated)
		writeJSON(w, view)
	})
	mux.HandleFunc("POST /api/v1/projects/{p}/uploads", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		f.mu.Lock()
		f.uploadN++
		f.headers = append(f.headers, r.Header.Get("X-Testrun-Executor"))
		f.mu.Unlock()
		writeJSON(w, map[string]any{
			"batchId": "b-1", "testrunId": "tr-1", "externalRef": "ci#1",
			"lifecycle": "finished", "verdict": "unknown",
			"counters": map[string]any{"passed": 0, "total": 0},
		})
	})
	mux.HandleFunc("POST /api/v1/projects/{p}/testruns/{id}/uploads", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		f.mu.Lock()
		f.uploadN++
		f.headers = append(f.headers, r.Header.Get("X-Testrun-Executor"))
		f.mu.Unlock()
		writeJSON(w, map[string]any{
			"batchId": "b-1", "testrunId": "tr-1", "lifecycle": "live", "verdict": "unknown",
			"counters": map[string]any{"passed": 0, "total": 0},
		})
	})
	mux.HandleFunc("POST /api/v1/projects/{p}/testruns/{id}/finish", func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		f.mu.Lock()
		f.finishes = append(f.finishes, string(raw))
		f.mu.Unlock()
		writeJSON(w, view)
	})
	f.srv = httptest.NewServer(mux)
	t.Cleanup(f.srv.Close)
	return f
}

// setFakeCIEnv pins the executorFromEnv inputs to a GitHub-shaped context.
func setFakeCIEnv(t *testing.T) {
	t.Helper()
	cienv.Scrub(t)
	t.Setenv("GITHUB_ACTIONS", "true")
	t.Setenv("GITHUB_JOB", "ci-tests")
	t.Setenv("GITHUB_RUN_NUMBER", "42")
	t.Setenv("GITHUB_SERVER_URL", "https://ci.test")
	t.Setenv("GITHUB_REPOSITORY", "acme/app")
	t.Setenv("GITHUB_RUN_ID", "77")
}

// TestWatchPreparePinsExecutorAtCreation: the watch lane's create body
// carries the wrapper executor context — the run exists with its props
// from the very first wire call, before any results batch.
func TestWatchPreparePinsExecutorAtCreation(t *testing.T) {
	setFakeCIEnv(t)
	f := newFakeExecutorServer(t)
	root := t.TempDir()
	a := &agent{
		cl: newClient(f.srv.URL, "", 5*time.Second), project: "acme",
		ref: "prepare-exec#1", root: root, title: "prepare-exec#1",
		pg:       &progress{format: "json", w: io.Discard, tw: io.Discard},
		uploaded: map[string]string{}, last: map[string]fileSig{},
		changed: map[string]time.Time{}, pendingSet: map[string]bool{},
	}
	if err := a.prepare(t.Context()); err != nil {
		t.Fatalf("prepare: %v", err)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.creates) != 1 {
		t.Fatalf("create POSTs = %d, want 1", len(f.creates))
	}
	exec, ok := f.creates[0]["executor"].(map[string]any)
	if !ok {
		t.Fatalf("create body carries no executor: %v", f.creates[0])
	}
	for key, want := range map[string]any{
		"name": "testorama-agent", "type": "testorama-agent",
		"buildName": "ci-tests", "buildOrder": float64(42),
		"buildUrl": "https://ci.test/acme/app/actions/runs/77",
	} {
		if got := exec[key]; got != want {
			t.Errorf("executor.%s = %v, want %v", key, got, want)
		}
	}
}

// TestCreationExecutorLabelsEmbeddedRunner: testo run labels itself
// testorama-run at creation — mirroring the executor its finish body
// sends, so the pinned props never flip names mid-run.
func TestCreationExecutorLabelsEmbeddedRunner(t *testing.T) {
	setFakeCIEnv(t)
	watch := (&agent{}).creationExecutor()
	if watch["name"] != "testorama-agent" {
		t.Errorf("watch executor.name = %v, want testorama-agent", watch["name"])
	}
	run := (&agent{embedded: true}).creationExecutor()
	if run["name"] != "testorama-run" || run["type"] != "testorama-run" {
		t.Errorf("embedded executor = %v, want testorama-run labels", run)
	}
	if run["buildName"] != "ci-tests" {
		t.Errorf("embedded executor.buildName = %v, want the CI context", run["buildName"])
	}
}

// TestUploadBatchLaneRidesExecutorHeader: the dir-upload batch lane pins
// the wrapper executor on EVERY batch POST (the first batch may be the
// run-create via X-Testrun-Ref auto-resolution).
func TestUploadBatchLaneRidesExecutorHeader(t *testing.T) {
	setFakeCIEnv(t)
	f := newFakeExecutorServer(t)
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "environment.properties"),
		[]byte("ci.exit_code=0\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	out, errOut := captureOutput(t, func() error {
		return Upload([]string{
			"--api-url", f.srv.URL, "--project", "acme",
			"--testrun-ref", "ci#1", "--results-dir", root,
			"--format", "json", "--retries", "1",
		})
	})
	if strings.Contains(errOut, "upload failed") || strings.Contains(errOut, "unreachable") {
		t.Fatalf("upload failed: %s%s", out, errOut)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.uploadN == 0 {
		t.Fatalf("no upload POST recorded (stderr: %s)", errOut)
	}
	if len(f.headers) != f.uploadN {
		t.Fatalf("header records = %d, uploads = %d", len(f.headers), f.uploadN)
	}
	var exec map[string]any
	if err := json.Unmarshal([]byte(f.headers[0]), &exec); err != nil {
		t.Fatalf("X-Testrun-Executor not JSON: %q (%v)", f.headers[0], err)
	}
	if exec["buildName"] != "ci-tests" || exec["name"] != "testorama-agent" {
		t.Fatalf("header executor = %v, want the CI context", exec)
	}
}

package commands

// upload_git_test.go — the upload-time git context capture wiring
// (add-analytics-foundations tasks 3.1+3.2): CI env vars and direct
// .git reads (env-over-.git) land as git.* properties riding the batch
// zip's environment.properties, --no-git-props opts out, and the
// capture wins per-key over a repo-authored environment.properties.

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/burgdev/testorama/internal/testutil/cienv"
)

const ghCommit = "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b"

// gitBatchServer accepts the batch POST and records the posted zip's
// environment.properties plus the title query param.
type gitBatchServer struct {
	mu    sync.Mutex
	srv   *httptest.Server
	props string // environment.properties body of the last batch
	title string // title query param of the last batch
	n     int
}

func newGitBatchServer(t *testing.T) *gitBatchServer {
	t.Helper()
	g := &gitBatchServer{}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/projects/{p}/uploads", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		props := ""
		if zr, err := zip.NewReader(bytes.NewReader(body), int64(len(body))); err == nil {
			for _, zf := range zr.File {
				if zf.Name != "environment.properties" {
					continue
				}
				rc, oerr := zf.Open()
				if oerr != nil {
					continue
				}
				raw, _ := io.ReadAll(rc)
				_ = rc.Close()
				props = string(raw)
			}
		}
		g.mu.Lock()
		g.props, g.title, g.n = props, r.URL.Query().Get("title"), g.n+1
		g.mu.Unlock()
		_ = json.NewEncoder(w).Encode(map[string]any{
			"batchId": "b-1", "projectId": "p1", "testrunId": "tr-1",
			"externalRef": "ci#1", "lifecycle": "finished", "verdict": "passed",
			"counters": map[string]any{"passed": 1, "total": 1},
		})
	})
	g.srv = httptest.NewServer(mux)
	t.Cleanup(g.srv.Close)
	return g
}

// gitResultsDir writes a minimal results dir (one file — the batch lane
// refuses an empty tree) and optionally a repo-authored
// environment.properties.
func gitResultsDir(t *testing.T, envProps string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "result.json"), []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if envProps != "" {
		if err := os.WriteFile(filepath.Join(dir, "environment.properties"), []byte(envProps), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func (g *gitBatchServer) state(t *testing.T) (props, title string) {
	t.Helper()
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.n == 0 {
		t.Fatal("no batch POST arrived")
	}
	return g.props, g.title
}

// TestUploadGitPropsFromEnvRideBatch: the CI env vars (the primary
// source, task 3.1) ride the batch zip as environment.properties
// git.* pairs. The cwd is moved OUTSIDE any repository so the .git
// fallback stays out of the assertion (pure env capture).
func TestUploadGitPropsFromEnvRideBatch(t *testing.T) {
	cienv.Scrub(t)
	t.Setenv("GITHUB_ACTIONS", "true")
	t.Setenv("GITHUB_REF_TYPE", "branch")
	t.Setenv("GITHUB_REF_NAME", "main")
	t.Setenv("GITHUB_SHA", ghCommit)
	t.Chdir(t.TempDir())
	g := newGitBatchServer(t)
	dir := gitResultsDir(t, "")

	_, errOut := captureOutput(t, func() error {
		return Upload([]string{
			"--api-url", g.srv.URL, "--project", "p1", "--testrun-ref", "ci#1",
			"--results-dir", dir, "--retries", "1", "-v",
		})
	})
	props, _ := g.state(t)
	if !strings.Contains(props, "git.branch=main") {
		t.Errorf("environment.properties missing git.branch=main:\n%s", props)
	}
	if !strings.Contains(props, "git.commit="+ghCommit) {
		t.Errorf("environment.properties missing git.commit:\n%s", props)
	}
	if strings.Contains(props, "git.tag=") {
		t.Errorf("branch pipeline must not report a tag:\n%s", props)
	}
	if !strings.Contains(errOut, "git context: branch=main") {
		t.Errorf("stderr missing the capture note:\n%s", errOut)
	}
}

// TestUploadGitPropsNoGitPropsOptOut: --no-git-props skips the capture
// entirely — no environment.properties is synthesized for it.
func TestUploadGitPropsNoGitPropsOptOut(t *testing.T) {
	cienv.Scrub(t)
	t.Setenv("GITHUB_ACTIONS", "true")
	t.Setenv("GITHUB_REF_TYPE", "branch")
	t.Setenv("GITHUB_REF_NAME", "main")
	t.Setenv("GITHUB_SHA", ghCommit)
	t.Chdir(t.TempDir())
	g := newGitBatchServer(t)
	dir := gitResultsDir(t, "")

	_, errOut := captureOutput(t, func() error {
		return Upload([]string{
			"--api-url", g.srv.URL, "--project", "p1", "--testrun-ref", "ci#1",
			"--results-dir", dir, "--retries", "1", "--no-git-props",
		})
	})
	props, _ := g.state(t)
	if props != "" {
		t.Errorf("opted-out upload synthesized environment.properties:\n%s", props)
	}
	if strings.Contains(errOut, "git context:") {
		t.Errorf("opted-out upload still narrates the capture:\n%s", errOut)
	}
}

// TestUploadGitPropsCaptureWinsOverRepoFile: a repo-authored
// environment.properties keeps its unrelated keys, but the capture
// replaces the git.* values it knows (the capture knows the real
// context; the file fills the REST). Keys the capture does NOT have
// (e.g. git.tag on a branch pipeline) keep the file's value — that is
// the file's own claim, not the capture's to erase.
func TestUploadGitPropsCaptureWinsOverRepoFile(t *testing.T) {
	cienv.Scrub(t)
	t.Setenv("GITHUB_ACTIONS", "true")
	t.Setenv("GITHUB_REF_TYPE", "branch")
	t.Setenv("GITHUB_REF_NAME", "main")
	t.Setenv("GITHUB_SHA", ghCommit)
	t.Chdir(t.TempDir())
	g := newGitBatchServer(t)
	dir := gitResultsDir(t, "git.branch=stale\nhost=runner-7\n")

	captureOutput(t, func() error {
		return Upload([]string{
			"--api-url", g.srv.URL, "--project", "p1", "--testrun-ref", "ci#1",
			"--results-dir", dir, "--retries", "1",
		})
	})
	props, _ := g.state(t)
	for _, want := range []string{
		"git.branch=main", "git.commit=" + ghCommit, "host=runner-7",
	} {
		if !strings.Contains(props, want) {
			t.Errorf("environment.properties missing %q:\n%s", want, props)
		}
	}
	if strings.Contains(props, "stale") || strings.Count(props, "git.branch=") != 1 {
		t.Errorf("capture must replace the file's git.branch exactly once, got:\n%s", props)
	}
	if strings.Contains(props, "git.tag=") {
		t.Errorf("a branch pipeline reports no tag (nothing captured, none authored), got:\n%s", props)
	}
}

// TestUploadGitPropsFromDotGit: no CI vars — the direct .git file
// reads (the fallback, task 3.2) capture from the checkout the upload
// runs in, branch AND tag AND commit.
func TestUploadGitPropsFromDotGit(t *testing.T) {
	cienv.Scrub(t)
	const head = "0e3d3e48149a8f4ebd7ab2c2e0f57d86f5b9f0bb"
	repo := t.TempDir()
	for rel, content := range map[string]string{
		".git/HEAD":             "ref: refs/heads/main\n",
		".git/refs/heads/main":  head + "\n",
		".git/refs/tags/v1.2.3": head + "\n",
	} {
		p := filepath.Join(repo, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(repo) // the walk-up starts at the working directory
	g := newGitBatchServer(t)
	dir := gitResultsDir(t, "")

	_, errOut := captureOutput(t, func() error {
		return Upload([]string{
			"--api-url", g.srv.URL, "--project", "p1", "--testrun-ref", "ci#1",
			"--results-dir", dir, "--retries", "1", "-v",
		})
	})
	props, _ := g.state(t)
	for _, want := range []string{
		"git.branch=main", "git.tag=v1.2.3", "git.commit=" + head,
	} {
		if !strings.Contains(props, want) {
			t.Errorf("environment.properties missing %q:\n%s", want, props)
		}
	}
	if !strings.Contains(errOut, "[git]") {
		t.Errorf("capture note should attribute the fields to the .git read:\n%s", errOut)
	}
}

// TestUploadGitPropsResultsDirRepoFallback: testo runs OUTSIDE the
// checkout but the results dir sits INSIDE it — the second capture
// dir finds the repo.
func TestUploadGitPropsResultsDirRepoFallback(t *testing.T) {
	cienv.Scrub(t)
	const head = "0e3d3e48149a8f4ebd7ab2c2e0f57d86f5b9f0bb"
	repo := t.TempDir()
	if err := os.MkdirAll(filepath.Join(repo, ".git", "refs", "heads"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, ".git", "HEAD"), []byte("ref: refs/heads/main\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, ".git", "refs", "heads", "main"), []byte(head+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir()) // cwd has no repo — the results dir is the fallback
	g := newGitBatchServer(t)
	results := filepath.Join(repo, "allure-results")
	if err := os.MkdirAll(results, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(results, "result.json"), []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	captureOutput(t, func() error {
		return Upload([]string{
			"--api-url", g.srv.URL, "--project", "p1", "--testrun-ref", "ci#1",
			"--results-dir", results, "--retries", "1",
		})
	})
	props, _ := g.state(t)
	if !strings.Contains(props, "git.branch=main") || !strings.Contains(props, "git.commit="+head) {
		t.Errorf("environment.properties missing the .git-captured context:\n%s", props)
	}
}

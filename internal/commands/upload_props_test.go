package commands

// upload_props_test.go — the milestone/version stamp flags
// (add-analytics-foundations task 3.3, CLI side) and the URL-lane
// property wiring (review 3.5c): --milestone/--version (and their
// TESTORAMA_* env vars) ride the upload as environment.properties
// milestone=/version= pairs like env-file entries, win per-key over
// env-file entries, expand {KEY} refs from the env file — and URL
// sources capture git context from the ENV ONLY (the local checkout
// would be some other repository), with the riding properties merged
// into the staged batches' environment.properties.

import (
	"archive/zip"
	"bytes"
	"context"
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

// propsBatchServer accepts batch POSTs and records the
// environment.properties body of EVERY batch (the dir lane posts one).
type propsBatchServer struct {
	mu    sync.Mutex
	srv   *httptest.Server
	props []string
}

func newPropsBatchServer(t *testing.T) *propsBatchServer {
	t.Helper()
	p := &propsBatchServer{}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/projects/{p}/uploads", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		props := ""
		if zr, err := zip.NewReader(bytes.NewReader(body), int64(len(body))); err == nil {
			for _, zf := range zr.File {
				if zf.Name != "environment.properties" {
					continue
				}
				if rc, oerr := zf.Open(); oerr == nil {
					raw, _ := io.ReadAll(rc)
					_ = rc.Close()
					props = string(raw)
				}
			}
		}
		p.mu.Lock()
		p.props = append(p.props, props)
		p.mu.Unlock()
		_ = json.NewEncoder(w).Encode(map[string]any{
			"batchId": "b-1", "projectId": "p1", "testrunId": "tr-1",
			"externalRef": "ci#1", "lifecycle": "finished", "verdict": "passed",
			"counters": map[string]any{"passed": 1, "total": 1},
		})
	})
	p.srv = httptest.NewServer(mux)
	t.Cleanup(p.srv.Close)
	return p
}

func (p *propsBatchServer) last(t *testing.T) string {
	t.Helper()
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.props) == 0 {
		t.Fatal("no batch POST arrived")
	}
	return p.props[len(p.props)-1]
}

// writeClientConfig chdirs into a scratch dir carrying testorama.toml
// ([cli] env_file) plus the env file itself — the CWD probe of the
// config discovery finds it deterministically.
func writeClientConfig(t *testing.T, envFile string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "testorama.toml"),
		[]byte("[cli]\nenv_file = \"props.env\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "props.env"), []byte(envFile), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
}

// TestUploadMilestoneVersionFlagsRideBatch: --milestone and --version
// stamp their properties on the batch zip's environment.properties —
// exactly one pair each, alongside any other riding entries.
func TestUploadMilestoneVersionFlagsRideBatch(t *testing.T) {
	cienv.Scrub(t)
	t.Chdir(t.TempDir()) // no repo, no CI env — the flags are the only source
	g := newPropsBatchServer(t)
	dir := gitResultsDir(t, "")

	captureOutput(t, func() error {
		return Upload([]string{
			"--api-url", g.srv.URL, "--project", "p1", "--testrun-ref", "ci#1",
			"--results-dir", dir, "--retries", "1",
			"--milestone", "v1.2", "--version", "1.2.3-rc.1",
		})
	})
	props := g.last(t)
	for _, want := range []string{"milestone=v1.2\n", "version=1.2.3-rc.1\n"} {
		if !strings.Contains(props, want) {
			t.Errorf("environment.properties missing %q:\n%s", want, props)
		}
		if strings.Count(props, strings.TrimRight(want, "\n")+"=") > 1 {
			t.Errorf("property stamped more than once:\n%s", props)
		}
	}
}

// TestUploadMilestoneVersionEnvVars: TESTORAMA_MILESTONE /
// TESTORAMA_VERSION ride when the flags are absent (the env var is the
// flag default — flag > env var > env-file entry).
func TestUploadMilestoneVersionEnvVars(t *testing.T) {
	cienv.Scrub(t)
	t.Setenv("TESTORAMA_MILESTONE", "sprint-7")
	t.Setenv("TESTORAMA_VERSION", "2.0.0")
	t.Chdir(t.TempDir())
	g := newPropsBatchServer(t)
	dir := gitResultsDir(t, "")

	captureOutput(t, func() error {
		return Upload([]string{
			"--api-url", g.srv.URL, "--project", "p1", "--testrun-ref", "ci#1",
			"--results-dir", dir, "--retries", "1",
		})
	})
	props := g.last(t)
	if !strings.Contains(props, "milestone=sprint-7") || !strings.Contains(props, "version=2.0.0") {
		t.Errorf("env-var stamps missing:\n%s", props)
	}
}

// TestUploadMilestoneFlagPrecedence: with an [cli] env file in play,
// the explicit flag wins per-key over the env-file's milestone entry
// while UNRELATED env-file keys keep riding; without the flag, the
// env-file entry rides as-is.
func TestUploadMilestoneFlagPrecedence(t *testing.T) {
	cienv.Scrub(t)
	t.Run("flag wins over env-file key, unrelated keys ride", func(t *testing.T) {
		writeClientConfig(t, "milestone=envfile-ms\nhost=runner-7\n")
		g := newPropsBatchServer(t)
		dir := gitResultsDir(t, "")

		captureOutput(t, func() error {
			return Upload([]string{
				"--api-url", g.srv.URL, "--project", "p1", "--testrun-ref", "ci#1",
				"--results-dir", dir, "--retries", "1", "--milestone", "flag-ms",
			})
		})
		props := g.last(t)
		if !strings.Contains(props, "milestone=flag-ms") {
			t.Errorf("flag stamp missing:\n%s", props)
		}
		if strings.Contains(props, "envfile-ms") || strings.Count(props, "milestone=") != 1 {
			t.Errorf("flag must replace the env-file milestone exactly once:\n%s", props)
		}
		if !strings.Contains(props, "host=runner-7") {
			t.Errorf("unrelated env-file key dropped:\n%s", props)
		}
	})
	t.Run("env-file entry rides when the flag is absent", func(t *testing.T) {
		writeClientConfig(t, "milestone=envfile-ms\n")
		g := newPropsBatchServer(t)
		dir := gitResultsDir(t, "")

		captureOutput(t, func() error {
			return Upload([]string{
				"--api-url", g.srv.URL, "--project", "p1", "--testrun-ref", "ci#1",
				"--results-dir", dir, "--retries", "1",
			})
		})
		if props := g.last(t); !strings.Contains(props, "milestone=envfile-ms") {
			t.Errorf("env-file milestone must ride untouched:\n%s", props)
		}
	})
}

// TestUploadMilestoneTemplateExpansion: {KEY} refs in the flag values
// expand from the [cli] env file (the same expansion ref/title use); a
// missing key keeps the literal placeholder and warns.
func TestUploadMilestoneTemplateExpansion(t *testing.T) {
	cienv.Scrub(t)
	t.Run("expands from the env file", func(t *testing.T) {
		writeClientConfig(t, "sprint=42\n")
		g := newPropsBatchServer(t)
		dir := gitResultsDir(t, "")

		captureOutput(t, func() error {
			return Upload([]string{
				"--api-url", g.srv.URL, "--project", "p1", "--testrun-ref", "ci#1",
				"--results-dir", dir, "--retries", "1",
				"--milestone", "sprint-{sprint}", "--version", "1.{sprint}.0",
			})
		})
		props := g.last(t)
		if !strings.Contains(props, "milestone=sprint-42") {
			t.Errorf("milestone template not expanded:\n%s", props)
		}
		if !strings.Contains(props, "version=1.42.0") {
			t.Errorf("version template not expanded:\n%s", props)
		}
	})
	t.Run("missing key stays literal and warns", func(t *testing.T) {
		writeClientConfig(t, "sprint=42\n")
		g := newPropsBatchServer(t)
		dir := gitResultsDir(t, "")

		_, errOut := captureOutput(t, func() error {
			return Upload([]string{
				"--api-url", g.srv.URL, "--project", "p1", "--testrun-ref", "ci#1",
				"--results-dir", dir, "--retries", "1",
				"--milestone", "rc-{missing_key}",
			})
		})
		props := g.last(t)
		if !strings.Contains(props, "milestone=rc-{missing_key}") {
			t.Errorf("missing template key must keep the literal:\n%s", props)
		}
		if !strings.Contains(errOut, "no value for {missing_key}") {
			t.Errorf("stderr missing the placeholder warning:\n%s", errOut)
		}
	})
}

// TestUploadMilestoneRidesWithGitCapture: the stamps compose with the
// git capture on one environment.properties — git.* pairs from the CI
// env, milestone/version from the flags.
func TestUploadMilestoneRidesWithGitCapture(t *testing.T) {
	cienv.Scrub(t)
	t.Setenv("GITHUB_ACTIONS", "true")
	t.Setenv("GITHUB_REF_TYPE", "branch")
	t.Setenv("GITHUB_REF_NAME", "main")
	t.Setenv("GITHUB_SHA", ghCommit)
	t.Chdir(t.TempDir())
	g := newPropsBatchServer(t)
	dir := gitResultsDir(t, "")

	captureOutput(t, func() error {
		return Upload([]string{
			"--api-url", g.srv.URL, "--project", "p1", "--testrun-ref", "ci#1",
			"--results-dir", dir, "--retries", "1", "--milestone", "v1.2",
		})
	})
	props := g.last(t)
	for _, want := range []string{"git.branch=main", "git.commit=" + ghCommit, "milestone=v1.2"} {
		if !strings.Contains(props, want) {
			t.Errorf("environment.properties missing %q:\n%s", want, props)
		}
	}
}

// writeDotGitRepo builds a scratch checkout with a plain .git (branch
// local-branch at shaFeat) and returns its root — the local-context
// decoy for the URL-lane tests.
func writeDotGitRepo(t *testing.T) string {
	t.Helper()
	repo := t.TempDir()
	for rel, content := range map[string]string{
		".git/HEAD":                    "ref: refs/heads/local-branch\n",
		".git/refs/heads/local-branch": "1383539bb0b761a53a1fd7e5f3f2b6f0e2ba1d33\n",
		".git/refs/tags/v9.9.9":        "1383539bb0b761a53a1fd7e5f3f2b6f0e2ba1d33\n",
	} {
		p := filepath.Join(repo, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return repo
}

// TestUploadURLSourceGitCaptureEnvOnly pins review 3.5c: a URL source
// never attaches the LOCAL checkout's context — testo may run inside a
// wholly different repository. No CI vars → nothing rides at all; CI
// vars → they ride (they describe the pipeline that triggered the
// import).
func TestUploadURLSourceGitCaptureEnvOnly(t *testing.T) {
	fs := &fakeStream{}
	fs.install(t)
	setup := func(t *testing.T) *propsBatchServer {
		t.Helper()
		cienv.Scrub(t)
		g := newPropsBatchServer(t)
		t.Chdir(writeDotGitRepo(t)) // cwd IS a checkout — the decoy
		return g
	}
	t.Run("no CI vars: local repo context stays out", func(t *testing.T) {
		g := setup(t)
		captureOutput(t, func() error {
			return Upload([]string{
				"--api-url", g.srv.URL, "--project", "p1", "--testrun-ref", "ci#1",
				"--retries", "1", "http://src.test/report.zip",
			})
		})
		for _, props := range func() []string {
			g.mu.Lock()
			defer g.mu.Unlock()
			return append([]string{}, g.props...)
		}() {
			if props != "" {
				t.Errorf("URL batch carried environment.properties with local-context properties:\n%s", props)
			}
		}
	})
	t.Run("CI vars ride; the local branch never does", func(t *testing.T) {
		g := setup(t)
		t.Setenv("GITHUB_ACTIONS", "true")
		t.Setenv("GITHUB_REF_TYPE", "branch")
		t.Setenv("GITHUB_REF_NAME", "remote-main")
		t.Setenv("GITHUB_SHA", ghCommit)
		captureOutput(t, func() error {
			return Upload([]string{
				"--api-url", g.srv.URL, "--project", "p1", "--testrun-ref", "ci#1",
				"--retries", "1", "--milestone", "v1.2", "http://src.test/report.zip",
			})
		})
		props := g.last(t)
		for _, want := range []string{
			"git.branch=remote-main", "git.commit=" + ghCommit, "milestone=v1.2",
		} {
			if !strings.Contains(props, want) {
				t.Errorf("URL batch environment.properties missing %q:\n%s", want, props)
			}
		}
		for _, banned := range []string{"local-branch", "v9.9.9", "1383539"} {
			if strings.Contains(props, banned) {
				t.Errorf("URL batch carried LOCAL checkout context (%q):\n%s", banned, props)
			}
		}
	})
}

// TestUploadURLSourcePropsMergeStaged: the riding properties merge into
// a staged batch's EXISTING environment.properties per-key (riding keys
// win, staged survivors keep their lines) — the same contract the dir
// lane's zipDirStream applies.
func TestUploadURLSourcePropsMergeStaged(t *testing.T) {
	cienv.Scrub(t)
	prev := StreamURLSource
	StreamURLSource = func(ctx context.Context, rawURL string, o URLStreamOptions, spoolRoot string,
		onEstimate func(URLEstimate), onBatch func(URLStreamBatch) error,
		onProgress func(int, int64, string)) (*URLStreamResult, error) {
		bd := tDir(t)
		if err := os.MkdirAll(bd, 0o750); err != nil {
			return nil, err
		}
		if err := os.WriteFile(filepath.Join(bd, "a-result.json"), []byte("{}\n"), 0o600); err != nil {
			return nil, err
		}
		if err := os.WriteFile(filepath.Join(bd, "environment.properties"),
			[]byte("milestone=staged-ms\nstaged.key=staged-value\n"), 0o600); err != nil {
			return nil, err
		}
		if err := onBatch(URLStreamBatch{Index: 1, Last: true, Dir: bd,
			Files: []string{"a-result.json", "environment.properties"}}); err != nil {
			return nil, err
		}
		return &URLStreamResult{Format: "allure-results", Files: 2, Results: 1}, nil
	}
	t.Cleanup(func() { StreamURLSource = prev })

	t.Chdir(t.TempDir())
	g := newPropsBatchServer(t)
	captureOutput(t, func() error {
		return Upload([]string{
			"--api-url", g.srv.URL, "--project", "p1", "--testrun-ref", "ci#1",
			"--retries", "1", "--milestone", "flag-ms", "http://src.test/report.zip",
		})
	})
	props := g.last(t)
	for _, want := range []string{"milestone=flag-ms", "staged.key=staged-value"} {
		if !strings.Contains(props, want) {
			t.Errorf("staged merge wrong, missing %q:\n%s", want, props)
		}
	}
	if strings.Contains(props, "staged-ms") || strings.Count(props, "milestone=") != 1 {
		t.Errorf("riding key must win per-key over the staged value:\n%s", props)
	}
}

// TestUploadServerLaneMilestoneIgnored: the ref-less server lane has no
// client-side batches to carry properties — --milestone/--version warn
// and are ignored, like --title.
func TestUploadServerLaneMilestoneIgnored(t *testing.T) {
	cienv.Scrub(t)
	fj := newFakeJobServer(t)
	fs := &fakeStream{}
	fs.install(t)
	t.Chdir(t.TempDir())

	_, errOut := captureOutput(t, func() error {
		return Upload([]string{
			"--api-url", fj.srv.URL, "--project", "p1",
			"--milestone", "v1.2", "--retries", "1", "http://src.test/report.zip",
		})
	})
	if !strings.Contains(errOut, "--milestone/--version apply to --testrun-ref runs") {
		t.Errorf("stderr missing the ignored-flags warning:\n%s", errOut)
	}
}

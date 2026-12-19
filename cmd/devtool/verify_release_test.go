package main

// verify_release_test.go — the recorded-answers pin for
// scripts/verify-release.sh, both steps (openspec
// add-prerelease-client-assets, P3; design §2 and §5).
//
// The script reads the GitHub API with curl and the JSON with python3
// (the scripts/ci-fast-path.sh precedent), so a loopback httptest stub
// answers every call — the release listing by page, the delete, the
// release read, the checksums asset, releases/latest and the public
// download URL — from the recorded answers under
// scripts/testdata/verify-release/ and the mutations each leg makes of
// them. No network, no fixed port; the script's work directory is the
// test's own TMPDIR.
//
// NAMED MUTANTS: M4 (the expected names without the Darwin arm64
// archive) reds the complete set; M10 (the check ignoring releases/latest)
// reds "latest names the tag"; M11 (before-publish leaving drafts alone,
// or after-publish counting published releases alone) reds the draft legs.
// Round 2's three notes are pinned here too: the token is read on BOTH
// steps (a missing one reds before any publish), the listing walks every
// page, and a draft carrying ANOTHER tag is never touched.

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
)

const (
	verifyReleaseScript   = "../../scripts/verify-release.sh"
	verifyReleaseFixtures = "../../scripts/testdata/verify-release"
	verifyReleaseRepo     = "burgdev/testorama"
	verifyReleaseTag      = "v0.1.0-alpha.3"
)

// verifyReleaseTools skips only if a tool the script needs is absent.
func verifyReleaseTools(t *testing.T) string {
	t.Helper()
	for _, tool := range []string{"bash", "curl", "python3", "tar", "awk", "diff"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("verify-release pin: %s is not on PATH (%v)", tool, err)
		}
	}
	abs, err := filepath.Abs(verifyReleaseScript)
	if err != nil {
		t.Fatalf("resolve %s: %v", verifyReleaseScript, err)
	}
	if _, err := os.Stat(abs); err != nil {
		t.Fatalf("script missing at %s: %v", abs, err)
	}
	return abs
}

type stubAsset struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Size int    `json:"size"`
}

type stubRelease struct {
	ID         int         `json:"id"`
	TagName    string      `json:"tag_name"`
	Name       string      `json:"name"`
	Draft      bool        `json:"draft"`
	Prerelease bool        `json:"prerelease"`
	Body       string      `json:"body"`
	Assets     []stubAsset `json:"assets"`
}

type stubRequest struct {
	Method string
	Path   string
	Query  string
	Auth   bool // carried an Authorization header
}

// releaseAPI is the loopback GitHub: the release listing by page, the
// release read and delete, the checksums asset, releases/latest, and the
// public download URL. Every field a leg changes is plain data.
type releaseAPI struct {
	t        *testing.T
	srv      *httptest.Server
	mu       sync.Mutex
	releases []stubRelease
	// failPage makes that page of the listing answer 500 (0: never).
	failPage int
	// latest: the status releases/latest answers and, at 200, its tag.
	latestStatus int
	latestTag    string
	checksums    string
	archive      []byte
	// downloadStatus is what the public download URL answers (0: 200).
	downloadStatus int
	requests       []stubRequest
}

func loadFixture(t *testing.T, name string) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(verifyReleaseFixtures, name)) //nolint:gosec // G304: a recorded fixture under scripts/testdata at a fixed name; no untrusted input
	if err != nil {
		t.Fatalf("fixture %s: %v", name, err)
	}
	return raw
}

// happyRelease reads the recorded prerelease release (the eleven assets)
// and renames it to the tag a leg wants.
func happyRelease(t *testing.T, tag string, prerelease bool) stubRelease {
	t.Helper()
	var rel stubRelease
	if err := json.Unmarshal(loadFixture(t, "release-prerelease.json"), &rel); err != nil {
		t.Fatalf("release-prerelease.json: %v", err)
	}
	if tag != verifyReleaseTag {
		rel.TagName = tag
		rel.Name = tag
		rel.Body = strings.ReplaceAll(rel.Body, strings.TrimPrefix(verifyReleaseTag, "v"), strings.TrimPrefix(tag, "v"))
		for i := range rel.Assets {
			rel.Assets[i].Name = strings.ReplaceAll(rel.Assets[i].Name, strings.TrimPrefix(verifyReleaseTag, "v"), strings.TrimPrefix(tag, "v"))
		}
	}
	rel.Prerelease = prerelease
	return rel
}

func fixtureRelease(t *testing.T, name string) stubRelease {
	t.Helper()
	var rel stubRelease
	if err := json.Unmarshal(loadFixture(t, name), &rel); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return rel
}

// clientArchive builds the recorded download: a tar.gz holding an
// executable testo-client that prints the given version.
func clientArchive(t *testing.T, version string) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	body := fmt.Sprintf("#!/bin/sh\necho '%s'\n", version)
	if err := tw.WriteHeader(&tar.Header{Name: "testo-client", Mode: 0o755, Size: int64(len(body))}); err != nil {
		t.Fatalf("tar header: %v", err)
	}
	if _, err := tw.Write([]byte(body)); err != nil {
		t.Fatalf("tar body: %v", err)
	}
	if err := tw.Close(); err != nil {
		t.Fatalf("tar close: %v", err)
	}
	if err := gz.Close(); err != nil {
		t.Fatalf("gzip close: %v", err)
	}
	return buf.Bytes()
}

func newReleaseAPI(t *testing.T) *releaseAPI {
	t.Helper()
	api := &releaseAPI{t: t, latestStatus: http.StatusNotFound, checksums: string(loadFixture(t, "checksums.txt"))}
	api.archive = clientArchive(t, verifyReleaseTag)
	mux := http.NewServeMux()
	record := func(r *http.Request, auth bool) {
		api.mu.Lock()
		api.requests = append(api.requests, stubRequest{Method: r.Method, Path: r.URL.Path, Query: r.URL.RawQuery, Auth: auth})
		api.mu.Unlock()
	}
	writeJSON := func(w http.ResponseWriter, status int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if err := json.NewEncoder(w).Encode(v); err != nil {
			t.Errorf("stub encode: %v", err)
		}
	}
	mux.HandleFunc("GET /repos/{owner}/{repo}/releases", func(w http.ResponseWriter, r *http.Request) {
		record(r, r.Header.Get("Authorization") != "")
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		if page < 1 {
			page = 1
		}
		perPage, _ := strconv.Atoi(r.URL.Query().Get("per_page"))
		if perPage < 1 {
			perPage = 30
		}
		api.mu.Lock()
		defer api.mu.Unlock()
		if api.failPage > 0 && page >= api.failPage {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "stub: page unavailable"})
			return
		}
		start := (page - 1) * perPage
		if start > len(api.releases) {
			start = len(api.releases)
		}
		end := start + perPage
		if end > len(api.releases) {
			end = len(api.releases)
		}
		writeJSON(w, http.StatusOK, api.releases[start:end])
	})
	mux.HandleFunc("GET /repos/{owner}/{repo}/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		record(r, r.Header.Get("Authorization") != "")
		api.mu.Lock()
		status, tag := api.latestStatus, api.latestTag
		api.mu.Unlock()
		if status == http.StatusOK {
			writeJSON(w, status, map[string]any{"tag_name": tag})
			return
		}
		writeJSON(w, status, map[string]string{"message": "Not Found"})
	})
	mux.HandleFunc("GET /repos/{owner}/{repo}/releases/assets/{id}", func(w http.ResponseWriter, r *http.Request) {
		record(r, r.Header.Get("Authorization") != "")
		api.mu.Lock()
		defer api.mu.Unlock()
		id, _ := strconv.Atoi(r.PathValue("id"))
		for _, rel := range api.releases {
			for _, a := range rel.Assets {
				if a.ID == id && a.Name == "checksums.txt" {
					w.Header().Set("Content-Type", "application/octet-stream")
					_, _ = w.Write([]byte(api.checksums))
					return
				}
			}
		}
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "Not Found"})
	})
	mux.HandleFunc("DELETE /repos/{owner}/{repo}/releases/{id}", func(w http.ResponseWriter, r *http.Request) {
		record(r, r.Header.Get("Authorization") != "")
		id, _ := strconv.Atoi(r.PathValue("id"))
		api.mu.Lock()
		defer api.mu.Unlock()
		for i, rel := range api.releases {
			if rel.ID == id {
				api.releases = append(api.releases[:i], api.releases[i+1:]...)
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "Not Found"})
	})
	mux.HandleFunc("GET /repos/{owner}/{repo}/releases/{id}", func(w http.ResponseWriter, r *http.Request) {
		record(r, r.Header.Get("Authorization") != "")
		id, _ := strconv.Atoi(r.PathValue("id"))
		api.mu.Lock()
		defer api.mu.Unlock()
		for _, rel := range api.releases {
			if rel.ID == id {
				writeJSON(w, http.StatusOK, rel)
				return
			}
		}
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "Not Found"})
	})
	mux.HandleFunc("GET /{owner}/{repo}/releases/download/{tag}/{asset}", func(w http.ResponseWriter, r *http.Request) {
		record(r, r.Header.Get("Authorization") != "")
		api.mu.Lock()
		status, archive := api.downloadStatus, api.archive
		api.mu.Unlock()
		if status != 0 {
			w.WriteHeader(status)
			return
		}
		w.Header().Set("Content-Type", "application/gzip")
		_, _ = w.Write(archive)
	})
	api.srv = httptest.NewServer(mux)
	t.Cleanup(api.srv.Close)
	return api
}

// setLeg installs everything a leg sets, under the stub's lock (the
// handlers read the same fields under it).
func (api *releaseAPI) setLeg(releases []stubRelease, latestStatus int, latestTag, checksums string, archive []byte, downloadStatus int) {
	api.mu.Lock()
	defer api.mu.Unlock()
	if releases == nil {
		releases = []stubRelease{} // an empty listing is a JSON array, never null
	}
	api.releases = releases
	api.latestStatus = latestStatus
	api.latestTag = latestTag
	if checksums != "" {
		api.checksums = checksums
	}
	if archive != nil {
		api.archive = archive
	}
	api.downloadStatus = downloadStatus
}

// filler returns n published releases carrying other tags (for the
// pagination legs: they fill page one, 100 to a page).
func filler(n int) []stubRelease {
	out := make([]stubRelease, 0, n)
	for i := 0; i < n; i++ {
		tag := fmt.Sprintf("v0.0.%d", i+1)
		out = append(out, stubRelease{ID: 100000 + i, TagName: tag, Name: tag, Draft: false, Prerelease: false, Body: "## [x]", Assets: nil})
	}
	return out
}

func (api *releaseAPI) deletedIDs() []int {
	api.mu.Lock()
	defer api.mu.Unlock()
	var ids []int
	for _, rq := range api.requests {
		if rq.Method == http.MethodDelete {
			id, _ := strconv.Atoi(rq.Path[strings.LastIndex(rq.Path, "/")+1:])
			ids = append(ids, id)
		}
	}
	return ids
}

func (api *releaseAPI) listedPages() []string {
	api.mu.Lock()
	defer api.mu.Unlock()
	var pages []string
	for _, rq := range api.requests {
		if rq.Method == http.MethodGet && rq.Path == "/repos/"+verifyReleaseRepo+"/releases" {
			pages = append(pages, rq.Query)
		}
	}
	return pages
}

func (api *releaseAPI) requested(pathPrefix string) []stubRequest {
	api.mu.Lock()
	defer api.mu.Unlock()
	var hits []stubRequest
	for _, rq := range api.requests {
		if strings.HasPrefix(rq.Path, pathPrefix) {
			hits = append(hits, rq)
		}
	}
	return hits
}

// runVerify executes scripts/verify-release.sh in a private TMPDIR with
// the ambient GitHub variables scrubbed first, the stub's URLs and the
// leg's overrides applied.
func runVerify(t *testing.T, api *releaseAPI, step string, env map[string]string) (stdout, stderr string, exitCode int) {
	t.Helper()
	scriptAbs := verifyReleaseTools(t)
	cmd := exec.Command("bash", scriptAbs, step) //nolint:gosec // G204: the repository's own scripts/verify-release.sh on a fixed step in t.TempDir(); no untrusted input
	scrub := map[string]bool{
		"GITHUB_REPOSITORY": true, "GITHUB_REF_NAME": true, "GH_TOKEN": true,
		"GITHUB_API_URL": true, "GITHUB_SERVER_URL": true, "REPO": true, "TAG": true,
		"VERIFY_RELEASE_DOWNLOAD_RETRIES": true, "VERIFY_RELEASE_DOWNLOAD_WAIT": true,
	}
	var childEnv []string
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		if scrub[name] {
			continue
		}
		childEnv = append(childEnv, kv)
	}
	childEnv = append(childEnv,
		"TMPDIR="+t.TempDir(),
		"GITHUB_REPOSITORY="+verifyReleaseRepo,
		"GITHUB_REF_NAME="+verifyReleaseTag,
		"GH_TOKEN=stub-token",
		"GITHUB_API_URL="+api.srv.URL,
		"GITHUB_SERVER_URL="+api.srv.URL,
		"VERIFY_RELEASE_DOWNLOAD_RETRIES=2",
		"VERIFY_RELEASE_DOWNLOAD_WAIT=0",
	)
	for k, v := range env {
		childEnv = append(childEnv, k+"="+v)
	}
	cmd.Env = childEnv
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	err := cmd.Run()
	code := 0
	var ee *exec.ExitError
	switch {
	case errors.As(err, &ee):
		code = ee.ExitCode()
	case err != nil:
		t.Fatalf("exec verify-release.sh: %v", err)
	}
	return outBuf.String(), errBuf.String(), code
}

func TestVerifyReleaseBeforePublish(t *testing.T) {
	draft := fixtureRelease(t, "release-draft.json")
	foreign := fixtureRelease(t, "release-foreign-tag-draft.json")
	published := happyRelease(t, verifyReleaseTag, true)
	deepDraft := draft
	deepDraft.ID = 9500

	tests := []struct {
		name        string
		releases    []stubRelease
		env         map[string]string
		failPage    int
		wantCode    int
		wantDeleted []int
		wantStdout  string
		wantPages   int // listing requests made (0: unchecked)
	}{
		{name: "a draft and a published release: the draft deleted, the published left to the replace mode",
			releases: []stubRelease{draft, published}, wantCode: 0, wantDeleted: []int{draft.ID}, wantStdout: "1 draft(s) carrying v0.1.0-alpha.3 deleted"},
		{name: "a draft alone: deleted", releases: []stubRelease{draft}, wantCode: 0, wantDeleted: []int{draft.ID}, wantStdout: "1 draft(s)"},
		{name: "a published release alone: nothing deleted", releases: []stubRelease{published}, wantCode: 0, wantDeleted: nil},
		{name: "no release at all: nothing deleted", releases: nil, wantCode: 0, wantDeleted: nil},
		{name: "a draft carrying ANOTHER tag is never touched (round 2, note 3)",
			releases: []stubRelease{foreign, draft}, wantCode: 0, wantDeleted: []int{draft.ID}, wantStdout: "1 draft(s)"},
		{name: "the listing walks every page: a draft on page two is found (round 2, note 2)",
			releases: append(filler(100), deepDraft), wantCode: 0, wantDeleted: []int{deepDraft.ID}, wantPages: 2},
		{name: "no token: red before any publish (round 2, note 1)", releases: []stubRelease{draft}, env: map[string]string{"GH_TOKEN": ""}, wantCode: 1, wantDeleted: nil},
		{name: "a listing page that cannot be read fails closed", releases: append(filler(100), draft), failPage: 2, wantCode: 1, wantDeleted: nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			api := newReleaseAPI(t)
			api.setLeg(tc.releases, 0, "", "", nil, 0)
			api.mu.Lock()
			api.failPage = tc.failPage
			api.mu.Unlock()
			stdout, stderr, code := runVerify(t, api, "before-publish", tc.env)
			if code != tc.wantCode {
				t.Fatalf("exit %d, want %d\nstdout:\n%s\nstderr:\n%s", code, tc.wantCode, stdout, stderr)
			}
			if got := api.deletedIDs(); fmt.Sprint(got) != fmt.Sprint(tc.wantDeleted) {
				t.Fatalf("deleted %v, want %v\nstdout:\n%s\nstderr:\n%s", got, tc.wantDeleted, stdout, stderr)
			}
			if tc.wantStdout != "" && !strings.Contains(stdout, tc.wantStdout) {
				t.Fatalf("stdout lacks %q:\n%s", tc.wantStdout, stdout)
			}
			if tc.wantCode == 1 && !strings.Contains(stdout, "::error::verify-release:") {
				t.Fatalf("a red prints no ::error:: annotation:\n%s", stdout)
			}
			if tc.wantPages > 0 && len(api.listedPages()) != tc.wantPages {
				t.Fatalf("listing read %d page(s) (%v), want %d", len(api.listedPages()), api.listedPages(), tc.wantPages)
			}
			for _, rq := range api.requested("/repos/") {
				if !rq.Auth && rq.Query != "" {
					t.Fatalf("an API request carried no token: %+v", rq)
				}
			}
		})
	}
}

func TestVerifyReleaseAfterPublish(t *testing.T) {
	draft := fixtureRelease(t, "release-draft.json")

	withDroppedName := happyRelease(t, verifyReleaseTag, true)
	withDroppedName.Assets = withDroppedName.Assets[1:] // the Linux x86_64 client archive

	flagFalse := happyRelease(t, verifyReleaseTag, true)
	flagFalse.Prerelease = false

	twice := happyRelease(t, verifyReleaseTag, true)
	second := twice
	second.ID = 9002

	emptyAsset := happyRelease(t, verifyReleaseTag, true)
	emptyAsset.Assets[0].Size = 0

	emptyBody := happyRelease(t, verifyReleaseTag, true)
	emptyBody.Body = ""

	staleHeader := happyRelease(t, verifyReleaseTag, true)
	staleHeader.Body = "## [0.1.0-alpha.2] - 2026-12-12\n\n- old\n"

	deep := happyRelease(t, verifyReleaseTag, true)
	deep.ID = 9600

	stable := happyRelease(t, "v0.2.0", false)
	stableChecksums := strings.ReplaceAll(string(loadFixture(t, "checksums.txt")), "0.1.0-alpha.3", "0.2.0")

	tests := []struct {
		name         string
		releases     []stubRelease
		latestStatus int
		latestTag    string
		checksums    string
		archive      []byte
		download     int
		env          map[string]string
		wantCode     int
		wantError    string // a fragment of the ::error:: line (empty: none)
		wantNoLatest bool   // releases/latest must NOT be asked (the stable shape alone)
	}{
		{name: "the complete set", releases: []stubRelease{happyRelease(t, verifyReleaseTag, true)}, wantCode: 0},
		{name: "one asset name dropped (M4's mirror)", releases: []stubRelease{withDroppedName}, wantCode: 1, wantError: "not the eleven goreleaser builds"},
		{name: "the prerelease flag false", releases: []stubRelease{flagFalse}, wantCode: 1, wantError: "prerelease flag reads False"},
		{name: "a draft beside the published release", releases: []stubRelease{draft, happyRelease(t, verifyReleaseTag, true)}, wantCode: 1, wantError: "2 release(s) carry v0.1.0-alpha.3"},
		{name: "two published releases for the tag", releases: []stubRelease{happyRelease(t, verifyReleaseTag, true), second}, wantCode: 1, wantError: "2 release(s) carry"},
		{name: "releases/latest names the prerelease (M10's mirror)", releases: []stubRelease{happyRelease(t, verifyReleaseTag, true)}, latestStatus: http.StatusOK, latestTag: verifyReleaseTag, wantCode: 1, wantError: "releases/latest names the prerelease"},
		{name: "releases/latest names another tag: fine", releases: []stubRelease{happyRelease(t, verifyReleaseTag, true)}, latestStatus: http.StatusOK, latestTag: "v0.1.0", wantCode: 0},
		{name: "an empty asset", releases: []stubRelease{emptyAsset}, wantCode: 1, wantError: "empty asset(s)"},
		{name: "a stale notes header", releases: []stubRelease{staleHeader}, wantCode: 1, wantError: "release notes of v0.1.0-alpha.3 open with"},
		{name: "an empty body (the alpha.3 release as goreleaser published it)", releases: []stubRelease{emptyBody}, wantCode: 1, wantError: "release notes of v0.1.0-alpha.3 open with ''"},
		{name: "checksums.txt not naming the ten", releases: []stubRelease{happyRelease(t, verifyReleaseTag, true)}, checksums: "abc  only_one.tar.gz\n", wantCode: 1, wantError: "checksums.txt does not name exactly the ten archives"},
		{name: "the listing walks every page: the release on page two", releases: append(filler(100), deep), wantCode: 0},
		{name: "a stable tag: flag false, releases/latest never asked", releases: []stubRelease{stable}, checksums: stableChecksums, archive: clientArchive(t, "v0.2.0"), env: map[string]string{"GITHUB_REF_NAME": "v0.2.0"}, wantCode: 0, wantNoLatest: true},
		{name: "the documented download answers 404: red after the retries", releases: []stubRelease{happyRelease(t, verifyReleaseTag, true)}, download: http.StatusNotFound, wantCode: 1, wantError: "the documented download"},
		{name: "the downloaded client prints another version", releases: []stubRelease{happyRelease(t, verifyReleaseTag, true)}, archive: clientArchive(t, "v0.1.0-alpha.2"), wantCode: 1, wantError: "prints 'v0.1.0-alpha.2'"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			api := newReleaseAPI(t)
			latest := tc.latestStatus
			if latest == 0 {
				latest = http.StatusNotFound // the repository's state today: no stable release
			}
			api.setLeg(tc.releases, latest, tc.latestTag, tc.checksums, tc.archive, tc.download)
			stdout, stderr, code := runVerify(t, api, "after-publish", tc.env)
			if code != tc.wantCode {
				t.Fatalf("exit %d, want %d\nstdout:\n%s\nstderr:\n%s", code, tc.wantCode, stdout, stderr)
			}
			if tc.wantError != "" && !strings.Contains(stdout, tc.wantError) {
				t.Fatalf("stdout lacks %q:\n%s", tc.wantError, stdout)
			}
			if tc.wantCode == 1 {
				lines := strings.Split(strings.TrimSpace(stdout), "\n")
				n := 0
				for _, line := range lines {
					if strings.HasPrefix(line, "::error::verify-release: ") {
						n++
					}
				}
				if n != 1 || !strings.Contains(stdout, "::error::verify-release: ") || !strings.Contains(stdout, tc.wantError) {
					t.Fatalf("the red is not one ::error:: annotation naming %q:\n%s", tc.wantError, stdout)
				}
			}
			asked := false
			for range api.requested("/repos/" + verifyReleaseRepo + "/releases/latest") {
				asked = true
			}
			if tc.wantNoLatest && asked {
				t.Fatalf("releases/latest was asked on the stable shape")
			}
			if !tc.wantNoLatest && tc.wantCode == 0 && !asked {
				t.Fatalf("a green prerelease leg never asked releases/latest")
			}
			if len(api.deletedIDs()) != 0 {
				t.Fatalf("after-publish deleted %v", api.deletedIDs())
			}
			// The documented download carries NO token; every API call does.
			for _, rq := range api.requested("/" + verifyReleaseRepo + "/releases/download/") {
				if rq.Auth {
					t.Fatalf("the documented download carried a token: %+v", rq)
				}
			}
			for _, rq := range api.requested("/repos/") {
				if !rq.Auth {
					t.Fatalf("an API request carried no token: %+v", rq)
				}
			}
		})
	}
}

func TestVerifyReleaseUsage(t *testing.T) {
	api := newReleaseAPI(t)
	for _, args := range []string{"", "publish", "before-publish extra"} {
		stdout, stderr, code := runVerify(t, api, args, nil)
		if code != 2 || !strings.Contains(stderr, "usage:") || stdout != "" {
			t.Fatalf("args %q: exit %d, stdout %q, stderr %q", args, code, stdout, stderr)
		}
	}
	if _, _, code := runVerify(t, api, "before-publish", map[string]string{"GITHUB_REF_NAME": "v1.2.3-rc1"}); code != 1 {
		t.Fatalf("a refused tag shape exits %d, want 1", code)
	}
}

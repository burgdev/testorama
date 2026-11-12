// it_remoteimport_maxfiles_test.go — the per-job max_files override fix
// (user bug report: --max-files on the CLI never reached the server's
// [imports] max_files cap; a real-world import died at 10,001 files
// against the 10,000 default with no way to raise it for one job
// without a deployment-wide config change). Pins: a request MAY raise
// the effective cap past the deployment default (unlike the attachment
// gate, which may only lower it — D4), bounded by the hard ceiling; a
// request MAY also lower it; negative and past-ceiling values refuse
// honestly before any fetch.
package server_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
)

// TestRemoteImportMaxFilesOverrideRaisesPastDefault pins the actual bug
// fix: a deployment default BELOW the source's file count would refuse
// the import (the reported failure mode) unless the per-job max_files
// override raises the effective cap for this job only.
func TestRemoteImportMaxFilesOverrideRaisesPastDefault(t *testing.T) {
	t.Parallel()
	_, c := streamingEnv(t, func(cfg *config.Config) {
		cfg.Imports.AllowPrivateHosts = true
		cfg.Imports.MaxFiles = 3 // the deployment default — would refuse 8 files
	})
	dir := t.TempDir()
	genImportResultsDir(t, dir, 8)
	src, _ := listingSource(t, dir)
	createImportRun(t, c, "imp", "maxfiles-raise#1")

	final := waitForImportDone(t, c, "imp", "maxfiles-raise#1", src.URL+"/", `,"max_files":20`, 15*time.Second)
	counts, _ := final["counts"].(map[string]any)
	if imported, _ := counts["imported"].(float64); imported != 8 {
		t.Fatalf("imported = %v, want 8 — the per-job max_files=20 override must raise the 3-file deployment default (%v)", counts, final)
	}
}

// TestRemoteImportMaxFilesOverrideLowersCap pins that a per-job value
// is actually HONORED when it lowers the cap too (not merely ignored in
// favor of the deployment default) — the refusal must carry the
// request's number, not the deployment's.
func TestRemoteImportMaxFilesOverrideLowersCap(t *testing.T) {
	t.Parallel()
	_, c := streamingEnv(t, func(cfg *config.Config) {
		cfg.Imports.AllowPrivateHosts = true
		cfg.Imports.MaxFiles = 100 // generous deployment default
	})
	dir := t.TempDir()
	genImportResultsDir(t, dir, 8)
	src, _ := listingSource(t, dir)
	createImportRun(t, c, "imp", "maxfiles-lower#1")

	status, parsed := c.post("/api/v1/projects/imp/testruns/maxfiles-lower#1/remote-import",
		`{"url":"`+src.URL+`/","max_files":3}`)
	if status != http.StatusAccepted {
		t.Fatalf("POST = %d: %v", status, parsed)
	}
	data, _ := parsed["data"].(map[string]any)
	jobID, _ := data["jobId"].(string)

	final := importStatus(t, c, "imp", "maxfiles-lower#1", jobID, "error", 15*time.Second)
	errObj, _ := final["error"].(map[string]any)
	if code, _ := errObj["code"].(string); code != "cap-exceeded" {
		t.Fatalf("error code = %v, want cap-exceeded (%v)", errObj, final)
	}
	// The preflight walk stops counting at cap+1 (honest partial count,
	// same shape TestRemoteImportPreflightRefuses pins) — "4 files > cap
	// 3", never the deployment default 100.
	msg, _ := errObj["message"].(string)
	if !strings.Contains(msg, "4") || !strings.Contains(msg, "cap 3") {
		t.Fatalf("refusal must carry the REQUEST's cap (4 files > cap 3), not the deployment default 100: %q", msg)
	}
}

// TestRemoteImportMaxFilesNegativeRefused pins the same negative-value
// posture the attachment gate already has: a negative file count is a
// pointed 400, synchronous (no job, no fetch).
func TestRemoteImportMaxFilesNegativeRefused(t *testing.T) {
	t.Parallel()
	_, c := streamingEnv(t, func(cfg *config.Config) { cfg.Imports.AllowPrivateHosts = true })
	createImportRun(t, c, "imp", "maxfiles-neg#1")

	status, parsed := c.post("/api/v1/projects/imp/testruns/maxfiles-neg#1/remote-import",
		`{"url":"http://example.test/x","max_files":-1}`)
	if status != 400 || errCode(t, parsed) != "bad-max-files" {
		t.Fatalf("status/code = %d/%v, want 400/bad-max-files", status, parsed)
	}
}

// TestRemoteImportMaxFilesCeilingRefused pins the hard ceiling: a
// request past it refuses honestly (never silently clamped), naming
// both numbers, before any job is created.
func TestRemoteImportMaxFilesCeilingRefused(t *testing.T) {
	t.Parallel()
	_, c := streamingEnv(t, func(cfg *config.Config) { cfg.Imports.AllowPrivateHosts = true })
	createImportRun(t, c, "imp", "maxfiles-ceiling#1")

	status, parsed := c.post("/api/v1/projects/imp/testruns/maxfiles-ceiling#1/remote-import",
		`{"url":"http://example.test/x","max_files":300000}`)
	if status != 400 || errCode(t, parsed) != "cap-exceeded" {
		t.Fatalf("status/code = %d/%v, want 400/cap-exceeded", status, parsed)
	}
	msg, _ := parsed["message"].(string)
	if !strings.Contains(msg, "300000") || !strings.Contains(msg, "200000") {
		t.Fatalf("refusal must name both the request and the ceiling: %q", msg)
	}
}

// TestRemoteImportMaxFilesUnknownFieldMentionsIt pins that max_files
// joined the known-field list (a typo'd sibling key must not get a
// known-field list that is already stale).
func TestRemoteImportMaxFilesUnknownFieldMentionsIt(t *testing.T) {
	t.Parallel()
	_, c := streamingEnv(t, func(cfg *config.Config) { cfg.Imports.AllowPrivateHosts = true })
	createImportRun(t, c, "imp", "maxfiles-unknown#1")

	status, parsed := c.post("/api/v1/projects/imp/testruns/maxfiles-unknown#1/remote-import",
		`{"url":"http://example.test/x","bogus_field":1}`)
	if status != 400 {
		t.Fatalf("status = %d, want 400: %v", status, parsed)
	}
	msg, _ := parsed["message"].(string)
	if !strings.Contains(msg, "max_files") {
		t.Fatalf("known-field list must mention max_files: %q", msg)
	}
}

// TestRemoteImportProgressSurfacesFetchFrames pins the progress-
// surfacing fix: the status route now carries live fetch counters
// (filesFetched/estimate) fed by importfmt.Options.Progress — formerly
// unset server-side, so the CLI poll loop had nothing to render between
// the enqueue line and the terminal outcome. At least one import.progress
// SSE frame of phase "fetch" must land with a filesFetched count, and
// the job's final state must carry the preflight estimate and the full
// fetched-file count.
func TestRemoteImportProgressSurfacesFetchFrames(t *testing.T) {
	t.Parallel()
	e, c := streamingEnv(t, func(cfg *config.Config) { cfg.Imports.AllowPrivateHosts = true })
	dir := t.TempDir()
	genImportResultsDir(t, dir, 8)
	src, _ := listingSource(t, dir)
	createImportRun(t, c, "imp", "progress#1")

	final := waitForImportDone(t, c, "imp", "progress#1", src.URL+"/", "", 15*time.Second)
	if ff, _ := final["filesFetched"].(float64); ff != 8 {
		t.Fatalf("filesFetched = %v, want 8 (%v)", final["filesFetched"], final)
	}
	est, _ := final["estimate"].(map[string]any)
	if est == nil {
		t.Fatalf("estimate missing from the done state: %v", final)
	}
	if files, _ := est["files"].(float64); files != 8 {
		t.Fatalf("estimate.files = %v, want 8", est["files"])
	}

	rows, qerr := e.dbh.Read.Query(
		`SELECT payload FROM event_outbox WHERE event_type = 'import.progress' ORDER BY created_at, id`)
	if qerr != nil {
		t.Fatal(qerr)
	}
	defer rows.Close()
	var fetchFrames int
	for rows.Next() {
		var raw string
		if serr := rows.Scan(&raw); serr != nil {
			t.Fatal(serr)
		}
		if strings.Contains(raw, `"phase":"fetch"`) && strings.Contains(raw, "filesFetched") {
			fetchFrames++
		}
	}
	if fetchFrames < 1 {
		t.Fatalf("expected ≥1 fetch-progress SSE frame carrying filesFetched, got %d", fetchFrames)
	}
}

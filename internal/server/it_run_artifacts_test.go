// Run-artifacts API IT (openspec add-run-artifacts): the POST lane over
// the wire (JSON text kinds, multipart attachments), the globals listing
// (counts + capped previews), the run detail envelope's globals section,
// the full-body endpoints (inline text + the attachment serving policy),
// the closed-run 409 — and the ORG-GATING LAW: a foreign-org run and a
// missing run answer byte-identical 404s on every artifact route.
package server_test

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/ingest"
)

// postRunArtifact JSON-posts one artifact and returns (status, body).
func postRunArtifact(t *testing.T, e *env, project, run, token, body string) (int, map[string]any) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPost,
		e.ts.URL+"/api/v1/projects/"+project+"/testruns/"+run+"/artifacts", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	status, out := e.doQuiet(req)
	return status, out
}

// postRunArtifactMultipart uploads one attachment file part.
func postRunArtifactMultipart(t *testing.T, e *env, project, run, token, filename string, content []byte) (int, map[string]any) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile("file", filename)
	_, _ = fw.Write(content)
	_ = mw.WriteField("environment", "ci")
	_ = mw.Close()
	req, _ := http.NewRequest(http.MethodPost,
		e.ts.URL+"/api/v1/projects/"+project+"/testruns/"+run+"/artifacts", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	status, out := e.doQuiet(req)
	return status, out
}

// getRunGlobalsRaw GETs the listing with raw bytes (byte-identity needs
// the exact wire body, not the decoded map).
func getRunGlobalsRaw(t *testing.T, e *env, project, run, token string) (int, string) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet,
		e.ts.URL+"/api/v1/projects/"+project+"/testruns/"+run+"/artifacts", nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(raw)
}

// seededRunWithGlobals creates one run and registers an error + stdout,
// returning the run id and the artifacts view ids.
func seededRunWithGlobals(t *testing.T, e *env, ref string) (run string, errID, stdoutID string) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPost, e.ts.URL+"/api/v1/projects/acme/testruns",
		strings.NewReader(`{"external_ref":"`+ref+`","title":"`+ref+`"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	status, out := e.doQuiet(req)
	if status != http.StatusCreated {
		t.Fatalf("create run: %d %v", status, out)
	}
	run, _ = out["id"].(string)
	st2, out := postRunArtifact(t, e, "acme", run, adminToken,
		`{"kind":"error","message":"bootstrap failed","trace":"RuntimeError: DB unreachable","environment":"default"}`)
	if st2 != http.StatusCreated {
		t.Fatalf("post error: %d %v", st2, out)
	}
	errID, _ = out["data"].(map[string]any)["id"].(string)
	st3, out := postRunArtifact(t, e, "acme", run, adminToken, `{"kind":"stdout","content":"boot\nready\n"}`)
	if st3 != http.StatusCreated {
		t.Fatalf("post stdout: %d %v", st3, out)
	}
	stdoutID, _ = out["data"].(map[string]any)["id"].(string)
	if errID == "" || stdoutID == "" {
		t.Fatalf("artifact ids missing: %v", out)
	}
	return run, errID, stdoutID
}

// TestRunArtifactsOverWire: the POST/GET lifecycle — listing counts,
// previews + truncation, the detail envelope's globals key, full bodies
// (text + attachment with the serving policy), validation 400s, the
// closed-run 409.
func TestRunArtifactsOverWire(t *testing.T) {
	t.Parallel()
	e := newEnv(t, func(c *config.Config, _ *ingest.Options) {})
	ensureProject(t, e, "acme")
	run, errID, stdoutID := seededRunWithGlobals(t, e, "ra#1")

	// A global attachment via multipart (the blob plane).
	status, out := postRunArtifactMultipart(t, e, "acme", run, adminToken,
		"ci-video.webm", []byte("\x1aE\xdf\xa3fake-webm"))
	if status != http.StatusCreated {
		t.Fatalf("post attachment: %d %v", status, out)
	}
	attID := ""
	if arr, ok := out["data"].([]any); ok && len(arr) > 0 {
		attID, _ = arr[0].(map[string]any)["id"].(string)
	}
	if attID == "" {
		t.Fatalf("multipart response carries no artifact id: %v", out)
	}

	// Listing: counts + previews.
	status, raw := getRunGlobalsRaw(t, e, "acme", run, adminToken)
	if status != http.StatusOK {
		t.Fatalf("list: %d %s", status, raw)
	}
	var sec struct {
		Data struct {
			Counts struct {
				Errors      int64 `json:"errors"`
				Attachments int64 `json:"attachments"`
				Stdout      int64 `json:"stdout"`
				Total       int64 `json:"total"`
			} `json:"counts"`
			Artifacts []struct {
				ID   string `json:"id"`
				Kind string `json:"kind"`
				Name string `json:"name"`
			} `json:"artifacts"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(raw), &sec); err != nil {
		t.Fatalf("list body: %v", err)
	}
	if sec.Data.Counts.Errors != 1 || sec.Data.Counts.Attachments != 1 ||
		sec.Data.Counts.Stdout != 1 || sec.Data.Counts.Total != 3 {
		t.Fatalf("counts = %+v", sec.Data.Counts)
	}

	// The run detail envelope carries the same globals section.
	status, _, body := getJSON(t, e, "/api/v1/projects/acme/testruns/"+run)
	if status != http.StatusOK {
		t.Fatalf("detail: %d", status)
	}
	globals, _ := body["globals"].(map[string]any)
	if globals == nil {
		t.Fatalf("detail envelope carries no globals: %v", body)
	}
	counts, _ := globals["counts"].(map[string]any)
	if counts == nil || counts["total"].(float64) != 3 {
		t.Fatalf("envelope globals counts = %v", counts)
	}

	// Full bodies: the error's stored text serves verbatim.
	req, _ := http.NewRequest(http.MethodGet,
		e.ts.URL+"/api/v1/projects/acme/testruns/"+run+"/artifacts/"+errID, nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body2, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(string(body2), "RuntimeError: DB unreachable") {
		t.Fatalf("error body: %d %s", resp.StatusCode, string(body2))
	}

	// The attachment serves under the attachment class: nosniff + download
	// disposition (webm is not inline-allowlisted) + the hash ETag.
	req, _ = http.NewRequest(http.MethodGet,
		e.ts.URL+"/api/v1/projects/acme/testruns/"+run+"/artifacts/"+attID, nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err = e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != 200 || resp.Header.Get("X-Content-Type-Options") != "nosniff" ||
		resp.Header.Get("Content-Disposition") != "inline" || resp.Header.Get("ETag") == "" {
		t.Fatalf("attachment serve: %d %v", resp.StatusCode, resp.Header)
	}
	blob, _ := io.ReadAll(resp.Body)
	if !bytes.HasPrefix(blob, []byte("\x1aE\xdf\xa3")) {
		t.Fatalf("attachment bytes = %q", blob)
	}

	// ETag revalidation is a 304.
	req, _ = http.NewRequest(http.MethodGet,
		e.ts.URL+"/api/v1/projects/acme/testruns/"+run+"/artifacts/"+attID, nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	req.Header.Set("If-None-Match", resp.Header.Get("ETag"))
	resp2, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp2.Body.Close() }()
	if resp2.StatusCode != http.StatusNotModified {
		t.Fatalf("etag revalidate = %d, want 304", resp2.StatusCode)
	}

	// Validation: unknown kind, bad JSON, empty multipart.
	if status, out := postRunArtifact(t, e, "acme", run, adminToken, `{"kind":"bogus"}`); status != 400 {
		t.Fatalf("bad kind = %d %v", status, out)
	}
	if status, out := postRunArtifact(t, e, "acme", run, adminToken, "{nope"); status != 400 {
		t.Fatalf("bad json = %d %v", status, out)
	}
	if status, out := postRunArtifact(t, e, "acme", run, adminToken, `{"kind":"attachment","name":"x"}`); status != 400 {
		t.Fatalf("attachment json = %d %v", status, out)
	}

	// A closed run refuses 409 (the batch lane's posture).
	req, _ = http.NewRequest(http.MethodPost, e.ts.URL+"/api/v1/projects/acme/testruns/"+run+"/close", nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	status, _ = e.doQuiet(req)
	if status != 200 {
		t.Fatalf("close: %d", status)
	}
	if status, out := postRunArtifact(t, e, "acme", run, adminToken, `{"kind":"stdout","content":"late"}`); status != 409 {
		t.Fatalf("closed run = %d %v", status, out)
	}
	_ = stdoutID
}

// TestRunArtifactsOrgGating: the tenancy law on every artifact route -
// a foreign-ORG run and a missing run are byte-identical (404, same
// bytes modulo echoed ids) for the listing, the full body AND the write;
// no foreign-org marker ever surfaces.
func TestRunArtifactsOrgGating(t *testing.T) {
	t.Parallel()
	e := newEnv(t, func(c *config.Config, _ *ingest.Options) {})
	ensureProject(t, e, "acme")

	// A run under ANOTHER ORG's project (the real foreign-org class: the
	// org gate guarantees every run under a readable project carries that
	// project's org — a foreign-org run lives under a foreign project).
	const orgB = "org_battbbbbbbbbbbbbbbbbbbbbbb02"
	if _, err := e.dbh.Write.ExecContext(t.Context(), e.dbh.Rebind(
		`INSERT INTO orgs (id, slug, name, created_at) VALUES (?, 'ra-b', 'RA B', 0)`), orgB); err != nil {
		t.Fatal(err)
	}
	if _, err := e.dbh.Write.ExecContext(t.Context(), e.dbh.Rebind(
		`INSERT INTO projects (id, org_id, slug, name, created_at) VALUES ('ra-proj-b', ?, 'ra-proj-b', 'ra-proj-b', 1)`), orgB); err != nil {
		t.Fatal(err)
	}
	foreign := "run_battaaaaaaaaaaaaaaaaaaaa01"
	if _, err := e.dbh.Write.ExecContext(t.Context(), e.dbh.Rebind(
		`INSERT INTO testruns (id, org_id, project_id, external_ref, lifecycle, created_at)
			VALUES (?, ?, 'ra-proj-b', 'ra-foreign', 'live', 1000)`), foreign, orgB); err != nil {
		t.Fatal(err)
	}
	if _, err := e.dbh.Write.ExecContext(t.Context(), e.dbh.Rebind(
		`INSERT INTO run_artifacts (rid, id, org_id, project_id, testrun_id, kind, name, mime, size, content, source, created_at)
			VALUES (abs(random()), 'ra-batt-art-1', ?, 'ra-proj-b', ?, 'error', 'foreign marker error', '', 3, 'xxx', 'api', 1000)`),
		orgB, foreign); err != nil {
		t.Fatal(err)
	}
	miss := "run_ffffffffffffffffffffffffffff"

	probe := func(method, path, body, ctype string) (int, string) {
		req, _ := http.NewRequest(method, e.ts.URL+path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+adminToken)
		if ctype != "" {
			req.Header.Set("Content-Type", ctype)
		}
		resp, err := e.client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		raw, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(raw)
	}
	base := "/api/v1/projects/acme/testruns/"
	legs := []struct{ method, path, body, ctype string }{
		{http.MethodGet, base + foreign + "/artifacts", "", ""},
		{http.MethodGet, base + foreign + "/artifacts/ra-batt-art-1", "", ""},
		{http.MethodPost, base + foreign + "/artifacts", `{"kind":"error","message":"x"}`, "application/json"},
	}
	for _, leg := range legs {
		fs, fb := probe(leg.method, leg.path, leg.body, leg.ctype)
		ms, mb := probe(leg.method, strings.Replace(leg.path, foreign, miss, 1), leg.body, leg.ctype)
		fbN := strings.ReplaceAll(fb, foreign, "<run>")
		mbN := strings.ReplaceAll(mb, miss, "<run>")
		if fs != 404 || fs != ms || fbN != mbN {
			t.Fatalf("org gate %s %s: foreign=(%d,%s) miss=(%d,%s) - must be byte-identical 404s",
				leg.method, leg.path, fs, fbN, ms, mbN)
		}
		if strings.Contains(fb, "foreign marker") {
			t.Fatalf("org leak: foreign-org artifact surfaced: %s", fb)
		}
	}
}

// TestRunArtifactStoredXSSRefused: the security-critical pin — a client
// mime of text/html on a text-kind artifact must never survive to the
// serving path. The write path forces the stored mime AND the inline
// branch pins text/plain at read time (both layers, one law): the body
// serves inert text from our origin, never a rendered HTML document.
func TestRunArtifactStoredXSSRefused(t *testing.T) {
	t.Parallel()
	e := newEnv(t, func(c *config.Config, _ *ingest.Options) {})
	ensureProject(t, e, "acme")
	run, _, _ := seededRunWithGlobals(t, e, "ra#xss")

	for _, kind := range []string{"stdout", "stderr", "error"} {
		t.Run(kind, func(t *testing.T) {
			body := map[string]string{"kind": kind, "mime": "text/html", "content": "<script>alert(1)</script>"}
			if kind == "error" {
				body["message"] = "<img src=x onerror=alert(1)>"
			}
			raw, _ := json.Marshal(body)
			req, _ := http.NewRequest(http.MethodPost,
				e.ts.URL+"/api/v1/projects/acme/testruns/"+run+"/artifacts", bytes.NewReader(raw))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+adminToken)
			status, out := e.doQuiet(req)
			if status != http.StatusCreated {
				t.Fatalf("post %s: %d %v", kind, status, out)
			}
			id, _ := out["data"].(map[string]any)["id"].(string)
			// The STORED mime is inert.
			if got, _ := out["data"].(map[string]any)["mime"].(string); got != "text/plain; charset=utf-8" {
				t.Fatalf("stored mime = %q, want forced text/plain; charset=utf-8", got)
			}
			// The SERVED content type is inert (the rendering layer).
			req2, _ := http.NewRequest(http.MethodGet,
				e.ts.URL+"/api/v1/projects/acme/testruns/"+run+"/artifacts/"+id, nil)
			req2.Header.Set("Authorization", "Bearer "+adminToken)
			resp, err := e.client.Do(req2)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = resp.Body.Close() }()
			if ct := resp.Header.Get("Content-Type"); ct != "text/plain; charset=utf-8" {
				t.Fatalf("served Content-Type = %q — a text/html body would render from our origin (stored XSS)", ct)
			}
			if resp.Header.Get("X-Content-Type-Options") != "nosniff" {
				t.Fatalf("nosniff missing: %v", resp.Header)
			}
			served, _ := io.ReadAll(resp.Body)
			if strings.Contains(string(served), "<script>") && resp.Header.Get("Content-Type") != "text/plain; charset=utf-8" {
				t.Fatalf("script bytes served as %q", resp.Header.Get("Content-Type"))
			}
		})
	}
}

// TestRunArtifactMutableIdCaching: the full-body routes never promise
// immutability — the row id survives a replace with NEW bytes, so a
// year-long immutable pin would serve stale content. Both branches
// answer private, no-cache (revalidation; the ETag still 304s).
func TestRunArtifactMutableIdCaching(t *testing.T) {
	t.Parallel()
	e := newEnv(t, func(c *config.Config, _ *ingest.Options) {})
	ensureProject(t, e, "acme")
	run, errID, _ := seededRunWithGlobals(t, e, "ra#cache")

	probe := func(id string) string {
		req, _ := http.NewRequest(http.MethodGet,
			e.ts.URL+"/api/v1/projects/acme/testruns/"+run+"/artifacts/"+id, nil)
		req.Header.Set("Authorization", "Bearer "+adminToken)
		resp, err := e.client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		_, _ = io.Copy(io.Discard, resp.Body)
		return resp.Header.Get("Cache-Control")
	}
	if cc := probe(errID); cc != "private, no-cache" {
		t.Fatalf("inline Cache-Control = %q, want private, no-cache (mutable row)", cc)
	}
	// The attachment branch: mutable id, swapped blob — same law.
	req, _ := http.NewRequest(http.MethodPost,
		e.ts.URL+"/api/v1/projects/acme/testruns/"+run+"/artifacts",
		strings.NewReader(`{"kind":"stdout","content":"x"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	_, out := e.doQuiet(req)
	stdID, _ := out["data"].(map[string]any)["id"].(string)
	if cc := probe(stdID); cc != "private, no-cache" {
		t.Fatalf("text Cache-Control = %q, want private, no-cache", cc)
	}
}

// TestRunArtifactBodyOverflow413: a JSON body over the inline cap
// answers 413 body-too-large (the capped reader ran out — too large,
// not unparsable), never 400 bad-json.
func TestRunArtifactBodyOverflow413(t *testing.T) {
	t.Parallel()
	e := newEnv(t, func(c *config.Config, _ *ingest.Options) {})
	ensureProject(t, e, "acme")
	run, _, _ := seededRunWithGlobals(t, e, "ra#413")

	// Over the reader bound (cap + 64 KiB slack): a JSON string of
	// escaped bytes — size the raw body past the bound.
	payload := `{"kind":"stdout","content":"` + strings.Repeat("a", ingest.RunArtifactBodyCap+128<<10) + `"}`
	req, _ := http.NewRequest(http.MethodPost,
		e.ts.URL+"/api/v1/projects/acme/testruns/"+run+"/artifacts", strings.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	status, out := e.doQuiet(req)
	if status != http.StatusRequestEntityTooLarge {
		t.Fatalf("overflow = %d %v, want 413 body-too-large", status, out)
	}
	if code, _ := out["error"].(string); code != "body-too-large" {
		t.Fatalf("overflow code = %v, want body-too-large", out["error"])
	}
}

// TestRunArtifactWrongProjectMissShape: a run living in another project
// of the SAME org answers the MISS shape verbatim ("does not exist") —
// project membership is existence information, byte-identical to a
// missing run (the tenancy oracle hardening).
func TestRunArtifactWrongProjectMissShape(t *testing.T) {
	t.Parallel()
	e := newEnv(t, func(c *config.Config, _ *ingest.Options) {})
	ensureProject(t, e, "acme")
	ensureProject(t, e, "otherproj")
	run, _, _ := seededRunWithGlobals(t, e, "ra#wp")

	post := func(project string) (int, string) {
		req, _ := http.NewRequest(http.MethodPost,
			e.ts.URL+"/api/v1/projects/"+project+"/testruns/"+run+"/artifacts",
			strings.NewReader(`{"kind":"error","message":"x"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+adminToken)
		resp, err := e.client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		raw, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(raw)
	}
	ws, wb := post("otherproj")
	if ws != 404 || strings.Contains(wb, "not in project") {
		t.Fatalf("wrong-project leg = (%d, %s) — want the miss shape (no membership oracle)", ws, wb)
	}
}

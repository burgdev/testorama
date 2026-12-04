package tui

// api_realroute_test.go — the result-data fetches against ACTUAL server
// routes (the add-tui-v2 P0 regression, re-pinned to the API plane by
// add-offline-report task 2): 5c5fe63 moved the report data tree under
// a style segment, the TUI kept fetching the bare /report/data/… path,
// and every mocked test still passed while the terminal 404'd on every
// result open. Here a real SQLite-backed server is booted (the
// internal/server integration harness pattern), the committed allure2
// fixture is uploaded through the public API, and the fetcher's
// resultDetail + downloadAttachment run over the real document API —
// a route move now breaks the build, not a user session.

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/server"
	"github.com/burgdev/testorama/internal/storage"
)

// bootRealServer starts a full server (migrations, fs storage, ingest
// service, none-auth) on a temp SQLite DB — the same wiring
// internal/server's it_test.go newEnv uses, trimmed to what a report
// mount read needs.
func bootRealServer(t *testing.T) *httptest.Server {
	t.Helper()
	dir := t.TempDir()
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	st, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	cfg := &config.Config{
		Addr:               ":0",
		DBURL:              "sqlite://" + filepath.Join(dir, "test.db"),
		StorageURL:         "fs://" + filepath.Join(dir, "objects"),
		DiskCapRatio:       0.90,
		AutoCreateProjects: true,
		Limits: config.Limits{
			MaxBodyBytes:      100 << 20,
			MaxFileBytes:      50 << 20,
			MaxMultipartParts: 20000,
			ZipBombFactor:     10,
		},
	}
	svc := ingest.NewService(d, st, ingest.Options{
		AutoCreateProjects: true,
		DiskCapRatio:       cfg.DiskCapRatio,
		Disk:               ops.NewChecker(filepath.Join(dir, "objects")),
	})
	ts := httptest.NewServer(server.New(cfg, d, st, svc, nil).Handler())
	t.Cleanup(func() {
		ts.Close()
		_ = d.Close()
	})
	return ts
}

// uploadFixture posts the committed allure2 fixture directory as one
// multipart batch, returning the finished testRun id.
func uploadFixture(t *testing.T, base, project string) string {
	t.Helper()
	dir := filepath.Join("..", "ingest", "testdata", "allure2")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read fixture dir: %v", err)
	}
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	for _, n := range names {
		if n == "executor.json" {
			// executor.json carries report.url → link mode (an external
			// report link; the embedded synthesis is disabled for the run —
			// the same reason internal/server's embedFixture strips it)
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, n)) //nolint:gosec // G304: the test's own committed fixture directory (internal/ingest/testdata/allure2) joined with an entry name ReadDir listed from it (fix-lint-gosec, R-LG-4)
		if err != nil {
			t.Fatalf("read %s: %v", n, err)
		}
		fw, err := mw.CreateFormFile("file", n)
		if err != nil {
			t.Fatalf("form file: %v", err)
		}
		if _, err := fw.Write(data); err != nil {
			t.Fatalf("write part: %v", err)
		}
	}
	if err := mw.Close(); err != nil {
		t.Fatalf("close multipart: %v", err)
	}
	req, err := http.NewRequest(http.MethodPost, base+"/api/v1/projects/"+project+"/uploads", &body)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("X-Testrun-Ref", "tui-realroute#1")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("upload: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		t.Fatalf("upload: status %d body %s", resp.StatusCode, raw)
	}
	var out struct {
		TestRunID string `json:"testrunId"`
	}
	if err := json.Unmarshal(raw, &out); err != nil || out.TestRunID == "" {
		t.Fatalf("upload response: %v (%s)", err, raw)
	}
	return out.TestRunID
}

// TestReportDataRealRoute drives resultDetail + downloadAttachment over
// the REAL document-API routes: a route move (or any wire change) fails
// HERE, not in a terminal session.
func TestReportDataRealRoute(t *testing.T) {
	ts := bootRealServer(t)
	const project = "demo"
	runID := uploadFixture(t, ts.URL, project)
	f := newFetcher(newTestClient(ts.URL), project, 50)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	rows, total, err := f.listResults(ctx, runID, "", 500)
	if err != nil {
		t.Fatalf("listResults over real routes: %v", err)
	}
	if total < 3 || len(rows) < 3 {
		t.Fatalf("fixture must seed 3 attempts, got %d rows (total %d)", len(rows), total)
	}
	var failed, passed, retry ResultRow
	for _, r := range rows {
		switch {
		case r.FullName == "ShopTests.guest can check out" && r.Status == "failed":
			failed = r
		case r.FullName == "AuthTests.user can log in" && r.Status == "passed":
			passed = r
		case r.FullName == "ShopTests.guest can check out" && r.Status == "passed":
			retry = r
		}
	}
	if failed.ID == "" || passed.ID == "" || retry.ID == "" {
		t.Fatalf("fixture rows not found: %+v", rows)
	}

	// the synthesized per-result document over the real API
	doc, err := f.resultDetail(ctx, runID, failed.ID)
	if err != nil {
		t.Fatalf("resultDetail over the real document API: %v — route moved?", err)
	}
	if doc.ID != failed.ID || doc.Status != "failed" {
		t.Fatalf("doc identity: %+v", doc)
	}
	if !strings.Contains(doc.Error.Message, "CARD_DECLINED") {
		t.Fatalf("error block must carry the fixture message: %+v", doc.Error)
	}
	if len(doc.Steps) == 0 || doc.Steps[0].Name != "add item to cart" {
		t.Fatalf("steps must render the fixture body: %+v", doc.Steps)
	}

	// the attachment bytes over the real API (the result-scoped route:
	// the hash must pair with THIS result)
	pdoc, err := f.resultDetail(ctx, runID, passed.ID)
	if err != nil {
		t.Fatalf("resultDetail (passed attempt): %v", err)
	}
	if len(pdoc.Attachments) == 0 || pdoc.Attachments[0].Link.ID == "" {
		t.Fatalf("passed attempt must carry the screenshot link: %+v", pdoc.Attachments)
	}
	got, err := f.downloadAttachment(ctx, runID, passed.ID, pdoc.Attachments[0].Link.ID)
	if err != nil {
		t.Fatalf("downloadAttachment over the real document API: %v — route moved?", err)
	}
	want, err := os.ReadFile(filepath.Join("..", "ingest", "testdata", "allure2", "screenshot-1-attachment.png"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("attachment bytes: got %d bytes, want the fixture png (%d)", len(got), len(want))
	}
	// the pairing boundary on the real route: the same hash under a
	// result it is NOT linked to (the retry attempt carries no
	// attachments) must 404 — the route is result-scoped, not
	// run-scoped; a silent hit here would mean the server stopped
	// enforcing the (result, hash) pair
	if _, err := f.downloadAttachment(ctx, runID, retry.ID, pdoc.Attachments[0].Link.ID); err == nil {
		t.Fatal("a hash linked to another result must 404 on the document API")
	}

	// pin the path shape too (belt + suspenders with the mocked
	// TestResultDetailPaths): the fetcher must target the API plane
	if !strings.HasPrefix(f.resultDetailPath(runID, "x"), "/api/v1/projects/demo/testruns/"+runID+"/results/") ||
		!strings.HasSuffix(f.resultDetailPath(runID, "x"), "/document") ||
		strings.Contains(f.resultDetailPath(runID, "x"), "/report/") {
		t.Fatalf("resultDetailPath must live on the document API: %s", f.resultDetailPath(runID, "x"))
	}
	if !strings.HasSuffix(f.attachmentPath(runID, "x", "h"), "/results/x/attachments/h") {
		t.Fatalf("attachmentPath must be result-scoped: %s", f.attachmentPath(runID, "x", "h"))
	}
}

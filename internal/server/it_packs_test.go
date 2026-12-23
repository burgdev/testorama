package server_test

// it_packs_test.go — the server's pack pins (openspec add-ingest-batch-packs,
// design §9 P13): handleFiles serves a packed attachment by ONE ranged read
// with the standing headers; a foreign project's pack ref is refused as
// every p/{project} ref is (the byte-identical 404) while the owning
// project's key serves it; the manual run-storage delete keeps a pack a
// live attachment member holds and reports it as `retained` beside
// `deleted`, and takes it once the last hold is gone (M23: a held pack
// deleted). M22 (the project isolation bypassed) is auth.FilesRoute's,
// outside this change's diff: the pin asserts the refusal, and the mutant
// is recorded as not runnable inside the zone.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/server"
	"github.com/burgdev/testorama/internal/storage"
)

// serverTally counts the backend's reads by method around the fs store
// and carries the stored capability itself (the Reader's pack read
// would otherwise walk past it to the backend).
type serverTally struct {
	storage.Storage
	gets, getRanges atomic.Int64
}

func (s *serverTally) Unwrap() storage.Storage { return s.Storage }

func (s *serverTally) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	s.gets.Add(1)
	return s.Storage.Get(ctx, key)
}

func (s *serverTally) GetRange(ctx context.Context, key string, offset, length int64) ([]byte, error) {
	s.getRanges.Add(1)
	return storage.StoredOr(s.Storage).GetRange(ctx, key, offset, length)
}

func (s *serverTally) PutStored(ctx context.Context, key string, r io.Reader) (storage.Object, error) {
	return storage.StoredOr(s.Storage).PutStored(ctx, key, r)
}

var _ storage.Stored = (*serverTally)(nil)

// newPackEnv is newEnv with the pack ceiling ON and a counting store.
func newPackEnv(t *testing.T) (*env, *serverTally) {
	t.Helper()
	dir := envTempDir(t)
	ctx := context.Background()
	d, err := server.OpenEnvDB(t, ctx, filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	fs, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	tally := &serverTally{Storage: fs}
	cfg := &config.Config{
		Addr:               ":0",
		DBURL:              "sqlite://" + filepath.Join(dir, "test.db"),
		StorageURL:         "fs://" + filepath.Join(dir, "objects"),
		DiskCapRatio:       0.90,
		AutoCreateProjects: true,
		Limits:             config.Limits{MaxBodyBytes: 100 << 20, MaxFileBytes: 50 << 20, MaxMultipartParts: 20000, ZipBombFactor: 10},
	}
	svc := ingest.NewService(d, tally, ingest.Options{
		AutoCreateProjects: true,
		DiskCapRatio:       cfg.DiskCapRatio,
		Disk:               ops.NewChecker(filepath.Join(dir, "objects")),
		PackCeiling:        64 << 10,
	})
	srv := server.New(cfg, d, tally, svc, nil)
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(func() {
		ts.Close()
		srv.Close()
		_ = d.Close()
	})
	return &env{ts: ts, srv: srv, dbh: d, store: fs, svc: svc, client: ts.Client()}, tally
}

func packPNG(i, n int) []byte {
	b := make([]byte, n)
	copy(b, []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1A, '\n'})
	copy(b[8:], []byte(fmt.Sprintf("attachment-%d|", i)))
	for j := 24; j < n; j++ {
		b[j] = byte((i*7 + j%13) & 0xff)
	}
	return b
}

func packResultWith(i int, atts [][3]string) []byte {
	list := []map[string]string{}
	for _, a := range atts {
		list = append(list, map[string]string{"name": a[0], "source": a[1], "type": a[2]})
	}
	attJSON, _ := json.Marshal(list)
	return []byte(fmt.Sprintf(`{"uuid":"9a0f6c3e-3333-4aaa-9001-%012d","historyId":"h%d","testCaseId":"c%d","name":"result %d","fullName":"F.r%d","status":"passed","stage":"finished","start":1,"stop":2,"attachments":%s}`, i, i, i, i, i, attJSON))
}

func hashHex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// packedUpload ingests a result with its small attachment (a member of the
// batch's pack) and an orphan raw file (a member with a registry row), and
// answers the run id and the attachment's bytes.
func packedUpload(t *testing.T, e *env, project, ref string) (string, []byte) {
	t.Helper()
	shot := packPNG(21, 6<<10)
	files := map[string][]byte{
		"01-result.json": packResultWith(1, [][3]string{{"shot", "a.png", "image/png"}}),
		"a.png":          shot,
		"orphan.bin":     packPNG(22, 300),
	}
	resp, body := e.postMultipart(t, "/api/v1/projects/"+project+"/uploads", files, map[string]string{"X-Testrun-Ref": ref})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("upload = %d: %v", resp.StatusCode, body)
	}
	return body["testrunId"].(string), shot
}

func attachmentRef(t *testing.T, e *env, runID, hash string) string {
	t.Helper()
	var ref string
	if err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
		`SELECT ref FROM attachments WHERE testrun_id = ? AND hash = ? AND deleted_at IS NULL`), runID, hash).Scan(&ref); err != nil {
		t.Fatalf("attachments row: %v", err)
	}
	return ref
}

// TestP13FilesServesAPackedAttachmentByRange: the attachment's row names a
// pack member; one GET /files/{ref} answers its bytes with the standing
// headers, and the backend sees exactly ONE ranged read and no whole read.
func TestP13FilesServesAPackedAttachmentByRange(t *testing.T) {
	e, tally := newPackEnv(t)
	runID, shot := packedUpload(t, e, "demo", "ci#files")
	ref := attachmentRef(t, e, runID, hashHex(shot))
	if !storage.IsPackRef(ref) {
		t.Fatalf("the attachment's row names %q, want a pack member's ref", ref)
	}
	before, ranges := tally.gets.Load(), tally.getRanges.Load()
	req := mustRequest(t, http.MethodGet, e.ts.URL+"/files/"+ref+"?type=image/png", nil)
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /files/{pack ref} = %d: %s", resp.StatusCode, body)
	}
	if !bytes.Equal(body, shot) {
		t.Fatalf("the served bytes differ from the attachment (%d bytes, want %d)", len(body), len(shot))
	}
	if got := tally.getRanges.Load() - ranges; got != 1 {
		t.Fatalf("%d ranged reads for one packed attachment, want exactly 1", got)
	}
	if got := tally.gets.Load() - before; got != 0 {
		t.Fatalf("%d whole-object reads for one packed attachment, want none", got)
	}
	for h, want := range map[string]string{
		"Content-Type":           "image/png",
		"Content-Disposition":    "inline",
		"Cache-Control":          "private, no-store",
		"X-Content-Type-Options": "nosniff",
	} {
		if got := resp.Header.Get(h); got != want {
			t.Errorf("%s = %q, want %q (the serving headers are unchanged)", h, got, want)
		}
	}
	// The raw member serves the same way (a registry row's ref).
	var orphanRef string
	if err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
		`SELECT storage_key FROM upload_files WHERE testrun_id = ? AND filename = 'orphan.bin'`), runID).Scan(&orphanRef); err != nil {
		t.Fatal(err)
	}
	if !storage.IsPackRef(orphanRef) {
		t.Fatalf("the orphan's registry row names %q, want a pack member's ref", orphanRef)
	}
	resp2, err2 := e.client.Do(mustRequest(t, http.MethodGet, e.ts.URL+"/files/"+orphanRef, nil))
	if err2 != nil {
		t.Fatal(err2)
	}
	body2, _ := io.ReadAll(resp2.Body)
	_ = resp2.Body.Close()
	if resp2.StatusCode != http.StatusOK || !bytes.Equal(body2, packPNG(22, 300)) {
		t.Fatalf("GET /files/{raw member} = %d (%d bytes), want 200 and the orphan's bytes", resp2.StatusCode, len(body2))
	}
	// A ref whose shape is a pack's but names nothing answers the miss.
	packKey, _, _ := storage.PackRefParts(ref)
	ghost := storage.PackRef(packKey, strings.Repeat("f", 64))
	resp3, _ := e.do(t, mustRequest(t, http.MethodGet, e.ts.URL+"/files/"+ghost, nil))
	if resp3.StatusCode != http.StatusNotFound {
		t.Fatalf("a pack ref naming no member = %d, want 404", resp3.StatusCode)
	}
}

// TestP13ForeignProjectsPackRefRefused: the p/{project} isolation covers a
// pack ref as every project ref (M22 is the isolation's own — the pin
// asserts its refusal): a key scoped to proj-a gets the byte-identical
// 404 for proj-b's pack member, and proj-b's own key serves it.
func TestP13ForeignProjectsPackRefRefused(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	for _, p := range []string{"proj-a", "proj-b"} {
		if status, _, body := e.admin("POST", "/api/v1/projects", strings.NewReader(fmt.Sprintf(`{"name":%q}`, p))); status != http.StatusCreated {
			t.Fatalf("create %s = %d %v", p, status, body)
		}
	}
	_, projAKey := e.createKey(keyBody("proj-a-viewer", []string{"proj-a"}, []string{"read:*"}, ""))
	_, projBKey := e.createKey(keyBody("proj-b-viewer", []string{"proj-b"}, []string{"read:*"}, ""))

	objDir := t.TempDir()
	st, err := storage.NewFS(objDir)
	if err != nil {
		t.Fatal(err)
	}
	svc := ingest.NewService(e.dbh, st, ingest.Options{AutoCreateProjects: true, PackCeiling: 64 << 10})
	cfg := &config.Config{
		Addr: ":0", DBURL: "sqlite://files-guard", StorageURL: "fs://" + objDir, DiskCapRatio: 0.9,
		AutoCreateProjects: true, AuthMode: config.AuthKeys, AdminToken: "",
		KeyPepper: "integration-pepper",
	}
	srv := server.New(cfg, e.dbh, st, svc, ops.NewChecker(objDir))
	ts := serveEnv(t, srv)

	shot := packPNG(31, 5<<10)
	if _, aerr := svc.IngestBatch(context.Background(), "org_00000000000000000000000001", ingest.BatchRequest{
		Project: "proj-b", ExternalRef: "ci#iso", Files: []ingest.FileInput{
			{Name: "01-result.json", Content: packResultWith(2, [][3]string{{"shot", "a.png", "image/png"}})},
			{Name: "a.png", Content: shot},
		},
	}); aerr != nil {
		t.Fatalf("ingest: %d %s", aerr.Status, aerr.Message)
	}
	var runID, ref string
	if err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
		`SELECT a.testrun_id, a.ref FROM attachments a WHERE a.hash = ?`), hashHex(shot)).Scan(&runID, &ref); err != nil {
		t.Fatal(err)
	}
	if !storage.IsPackRef(ref) || !strings.HasPrefix(ref, "p/proj-b/l/") {
		t.Fatalf("the attachment's row names %q, want a member of a proj-b pack", ref)
	}
	get := func(token, path string) int {
		req, _ := http.NewRequest("GET", ts.URL+path, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := ts.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		_, _ = io.ReadAll(resp.Body)
		return resp.StatusCode
	}
	if code := get(projAKey, "/files/"+ref+"?type=image/png"); code != http.StatusNotFound {
		t.Fatalf("a foreign project's pack ref = %d for proj-a's key, want the byte-identical 404 (M22)", code)
	}
	if code := get(projBKey, "/files/"+ref+"?type=image/png"); code != http.StatusOK {
		t.Fatalf("the owning project's key on its own pack member = %d, want 200", code)
	}
}

// TestP13ManualDeleteKeepsAHeldPack: the manual run-storage delete keeps a
// pack a live attachment member holds and counts it as `retained`; once
// the last hold is gone (the attachment tombstoned) the next call takes
// it and reports it under `deleted` (M23: a held pack deleted).
func TestP13ManualDeleteKeepsAHeldPack(t *testing.T) {
	e, _ := newPackEnv(t)
	runID, shot := packedUpload(t, e, "demo", "ci#del")
	if !storage.IsPackRef(attachmentRef(t, e, runID, hashHex(shot))) {
		t.Fatal("the fixture's attachment is not a pack member")
	}
	path := "/api/v1/projects/demo/testruns/" + runID + "/storage"
	resp, body := e.do(t, mustRequest(t, http.MethodDelete, e.ts.URL+path, nil))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("storage delete = %d: %v", resp.StatusCode, body)
	}
	if body["deleted"] != float64(0) || body["retained"] != float64(1) {
		t.Fatalf("first delete = %v: the pack holds a live attachment member and must be kept (retained 1, deleted 0) (M23)", body)
	}
	// The report still serves the attachment: the pack is whole.
	if got := attachmentRef(t, e, runID, hashHex(shot)); got == "" {
		t.Fatal("the attachments row vanished")
	}
	rresp, rerr := e.client.Do(mustRequest(t, http.MethodGet, e.ts.URL+"/files/"+attachmentRef(t, e, runID, hashHex(shot))+"?type=image/png", nil))
	if rerr != nil {
		t.Fatal(rerr)
	}
	kept, _ := io.ReadAll(rresp.Body)
	_ = rresp.Body.Close()
	if rresp.StatusCode != http.StatusOK || !bytes.Equal(kept, shot) {
		t.Fatalf("after the delete the kept pack's member = %d (%d bytes), want 200 and the attachment", rresp.StatusCode, len(kept))
	}
	// The last hold goes: the tombstoned attachment no longer names a
	// live member; the next delete takes the pack.
	if _, err := e.dbh.Write.ExecContext(context.Background(), e.dbh.Rebind(
		`UPDATE attachments SET deleted_at = 1 WHERE testrun_id = ?`), runID); err != nil {
		t.Fatal(err)
	}
	resp2, body2 := e.do(t, mustRequest(t, http.MethodDelete, e.ts.URL+path, nil))
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("second delete = %d: %v", resp2.StatusCode, body2)
	}
	if body2["deleted"] != float64(1) || body2["retained"] != float64(0) {
		t.Fatalf("second delete = %v: with the last hold gone the pack goes (deleted 1, retained 0)", body2)
	}
	// The object is gone; the index keeps history as it does for raw
	// objects today (the row stays, and the sweep's listing records the
	// truth of it: a pack whose object is absent is flagged).
	var packKey string
	if err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
		`SELECT storage_key FROM raw_packs WHERE testrun_id = ?`), runID).Scan(&packKey); err != nil {
		t.Fatal(err)
	}
	if ok, _ := e.store.Exists(context.Background(), packKey); ok {
		t.Fatalf("the unheld pack's object %s survived the manual delete", packKey)
	}
	if body2["prefix"] != "p/demo/l/"+runID {
		t.Fatalf("the response's prefix = %v", body2["prefix"])
	}
}

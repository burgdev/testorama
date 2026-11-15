package server_test

// it_files_isolation_test.go - regression tests for the /files namespace
// allowlist (audit run-2, openspec add-files-namespace-guard): a key scoped
// to proj-a with read:* must NEVER read proj-b's state snapshots
// (meta/proj-b/state-*.json), staged upload bytes (tus-staging/...), or any
// future non-p/ namespace; project isolation on p/... must keep working; and
// content-addressed blobs/{64hex} stay servable (the unguessability premise
// holds ONLY for that namespace).
//
// The audit's offline harness demonstrated the pre-fix bypass against a real
// middleware + migrated SQLite keystore + FS storage; this reproduces the
// same shape through the standard integration env: a second server sharing
// the key DB (same pepper), wired to a seeded storage root.
import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/server"
	"github.com/burgdev/testorama/internal/storage"
)

func TestFilesNamespaceIsolationIntegration(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)

	// Both projects exist, so a foreign-project 404 is a true isolation
	// answer, not an existence artifact.
	for _, p := range []string{"proj-a", "proj-b"} {
		if status, _, body := e.admin("POST", "/api/v1/projects",
			strings.NewReader(fmt.Sprintf(`{"name":%q}`, p))); status != http.StatusCreated {
			t.Fatalf("create %s = %d %v", p, status, body)
		}
	}

	// The audit's dummy principal: an ordinary viewer key scoped to proj-a
	// with read:* (files is not an admin resource, so read:* covers
	// files:read).
	_, projAKey := e.createKey(keyBody("proj-a-viewer", []string{"proj-a"}, []string{"read:*"}, ""))

	// Seeded storage root: the foreign snapshot, a real blob, staged bytes.
	objDir := t.TempDir()
	st, err := storage.NewFS(objDir)
	if err != nil {
		t.Fatal(err)
	}
	const foreignState = `{"kind":"state","project":"proj-b","sections":{"defects":"SECRET-STATE"}}`
	if _, err := st.Put(context.Background(), "meta/proj-b/state-latest.json",
		strings.NewReader(foreignState)); err != nil {
		t.Fatal(err)
	}
	const blobHex = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	if _, err := st.Put(context.Background(), "blobs/"+blobHex,
		strings.NewReader("BLOBBY-BYTES")); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(st.Root(), "tus-staging"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(st.Root(), "tus-staging", "staged123"),
		[]byte("STAGED-BYTES"), 0o600); err != nil {
		t.Fatal(err)
	}

	// A second server on the same key DB (same pepper) and the seeded
	// storage: the /files route under test.
	svc := ingest.NewService(e.dbh, st, ingest.Options{AutoCreateProjects: true})
	cfg := &config.Config{
		Addr: ":0", DBURL: "sqlite://files-guard", StorageURL: "fs://" + objDir, DiskCapRatio: 0.9,
		AutoCreateProjects: true, AuthMode: config.AuthKeys, AdminToken: "",
		KeyPepper: "integration-pepper",
	}
	srv := server.New(cfg, e.dbh, st, svc, ops.NewChecker(objDir))
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	get := func(token, path string) (int, string) {
		req, err := http.NewRequest("GET", ts.URL+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		resp, err := ts.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(b)
	}

	// Case 1 - p/... foreign project stays isolated (the middleware's
	// no-leak 404; must survive this change unchanged).
	if code, body := get(projAKey, "/files/p/proj-b/l/run1/att.json"); code != http.StatusNotFound {
		t.Fatalf("p-ref foreign project = %d %s, want 404", code, body)
	}

	// Case 2 - meta/ foreign snapshot: refused, foreign bytes never served.
	code, body := get(projAKey, "/files/meta/proj-b/state-latest.json")
	if code != http.StatusNotFound {
		t.Fatalf("meta-ref foreign project = %d %s, want 404", code, body)
	}
	if strings.Contains(body, "SECRET-STATE") {
		t.Fatalf("meta-ref leaked foreign state bytes: %s", body)
	}

	// Case 3 - tus-staging: refused, staged bytes never served.
	code, body = get(projAKey, "/files/tus-staging/staged123")
	if code != http.StatusNotFound {
		t.Fatalf("tus-staging ref = %d %s, want 404", code, body)
	}
	if strings.Contains(body, "STAGED-BYTES") {
		t.Fatalf("tus-staging ref leaked staged bytes: %s", body)
	}

	// Case 4 - blobs/{64 lowercase hex} (re-baselined by fix-b4-musts
	// B4-03): the serve-time reference check — the blob serves only while
	// a LIVE attachment row references the hash in the caller's org,
	// in a project the caller can read. Unreferenced bytes: the
	// storage-miss 404 (the pre-fix capability-URL free-for-all is
	// closed); referenced: still servable.
	if code, body := get(projAKey, "/files/blobs/"+blobHex); code != http.StatusNotFound {
		t.Fatalf("unreferenced blob ref = %d %q, want 404 — no live attachment row, no serve", code, body)
	}
	// Seed the live reference (the project's own run/case/result/
	// attachment — fix-b4-musts B4-03): proj-a is the key's project.
	rgSeedBlobReference(t, e, "proj-a", blobHex)
	if code, body := get(projAKey, "/files/blobs/"+blobHex); code != http.StatusOK || body != "BLOBBY-BYTES" {
		t.Fatalf("referenced blob ref = %d %q, want 200 BLOBBY-BYTES", code, body)
	}

	// Case 5 - unknown/future namespace: refused (forward guard).
	if code, body := get(projAKey, "/files/futurens/some-object"); code != http.StatusNotFound {
		t.Fatalf("future namespace = %d %s, want 404", code, body)
	}

	// Case 6 - malformed blob refs (wrong length, uppercase): refused.
	if code, _ := get(projAKey, "/files/blobs/0123456789abcdef"); code != http.StatusNotFound {
		t.Fatalf("short blob ref = %d, want 404", code)
	}
	if code, _ := get(projAKey, "/files/blobs/"+strings.ToUpper(blobHex)); code != http.StatusNotFound {
		t.Fatalf("uppercase blob ref = %d, want 404", code)
	}

	// Unauthenticated stays pre-auth 401 (no free oracle either).
	if code, _ := get("", "/files/meta/proj-b/state-latest.json"); code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated meta ref = %d, want 401", code)
	}
}

// TestFilesCacheControlPrivateNoStore (add-audit-fixes-4 finding 9):
// /files/{ref} serves AUTHENTICATED user content — the response carries
// Cache-Control: private, no-store on every deployment shape (no proxy
// or browser cache may retain bytes that outlive the credential that
// authorized them; the surface has no ETag, so nothing may be retained
// at all — the serveAttachmentRow class one plane over).
func TestFilesCacheControlPrivateNoStore(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	objDir := t.TempDir()
	st, err := storage.NewFS(objDir)
	if err != nil {
		t.Fatal(err)
	}
	const blobHex = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	if _, err := st.Put(context.Background(), "blobs/"+blobHex,
		strings.NewReader("CACHE-CONTROL-BYTES")); err != nil {
		t.Fatal(err)
	}
	// The same second-server shape as the namespace guard above.
	svc := ingest.NewService(e.dbh, st, ingest.Options{AutoCreateProjects: true})
	cfg := &config.Config{
		Addr: ":0", DBURL: "sqlite://files-cc", StorageURL: "fs://" + objDir, DiskCapRatio: 0.9,
		AutoCreateProjects: true, AuthMode: config.AuthKeys, AdminToken: "",
		KeyPepper: "integration-pepper",
	}
	srv := server.New(cfg, e.dbh, st, svc, ops.NewChecker(objDir))
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()
	_, key := e.createKey(keyBody("files-cc", []string{"cc"}, []string{"read:*"}, ""))
	// fix-b4-musts B4-03: seed the LIVE reference the serve-time check
	// needs (the cc project's own attachment row for the hash).
	if status, _, body := e.admin("POST", "/api/v1/projects", strings.NewReader(`{"name":"cc"}`)); status != http.StatusCreated {
		t.Fatalf("create cc: %d %v", status, body)
	}
	rgSeedBlobReference(t, e, "cc", blobHex)
	req, err := http.NewRequest("GET", ts.URL+"/files/blobs/"+blobHex, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+key)
	resp, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("blob ref = %d, want 200", resp.StatusCode)
	}
	if cc := resp.Header.Get("Cache-Control"); cc != "private, no-store" {
		t.Fatalf("Cache-Control = %q, want %q (finding 9: authenticated user content, never cached)", cc, "private, no-store")
	}
}

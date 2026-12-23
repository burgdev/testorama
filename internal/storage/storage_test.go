package storage

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// probeCounting counts the Storage methods the suite drives; P1's
// method-boundary form (the HTTP-boundary form is the S3 backend's own).
type probeCounting struct {
	Storage
	puts, exists, gets int
}

func (c *probeCounting) Put(ctx context.Context, key string, r io.Reader) (Object, error) {
	c.puts++
	return c.Storage.Put(ctx, key, r)
}

func (c *probeCounting) Exists(ctx context.Context, key string) (bool, error) {
	c.exists++
	return c.Storage.Exists(ctx, key)
}

func (c *probeCounting) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	c.gets++
	return c.Storage.Get(ctx, key)
}

func (c *probeCounting) Unwrap() Storage { return c.Storage }

// runConformance exercises the Storage contract (spec 03 "Abstraction") for
// any backend: put/get round-trip, hashes, THE WRITE-PATH PIN (openspec
// fix-storage-trust-registered-blobs, design §8 P1: no write path probes
// presence — a Put on a new key is one write and no probe, a Get one
// read), exists, idempotent delete, ordered list. The interface carries
// no put-if-absent (P2's source walk pins that): a backend's dedup is the
// blobs ledger's verdict, never a probe.
func runConformance(t *testing.T, s Storage) {
	t.Helper()
	ctx := context.Background()
	counting := &probeCounting{Storage: s}
	s = counting
	if err := s.Delete(ctx, "conformance/a.txt"); err != nil {
		t.Fatalf("pre-clean: %v", err)
	}

	obj, err := s.Put(ctx, "conformance/a.txt", strings.NewReader("hello testorama"))
	if err != nil {
		t.Fatalf("put: %v", err)
	}
	wantHash := sha256Hex([]byte("hello testorama"))
	if obj.Hash != wantHash {
		t.Errorf("hash = %s, want %s", obj.Hash, wantHash)
	}
	if obj.Size != int64(len("hello testorama")) {
		t.Errorf("size = %d", obj.Size)
	}
	rc, err := s.Get(ctx, "conformance/a.txt")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	got, err := io.ReadAll(rc)
	_ = rc.Close() // a read-side close of a store object the test read to its end: no reader for its error (fix-lint-gosec, R-LG-2)
	if err != nil || string(got) != "hello testorama" {
		t.Fatalf("round-trip = %q err=%v", got, err)
	}

	// THE WRITE-PATH PIN (P1): the round-trip above was ONE Put and ONE
	// Get — no presence probe on the write path. The interface has no
	// put-if-absent any more (a dedup hit used to cost a HEAD and a full
	// re-write; the blobs ledger decides a write now, through
	// internal/blobstore), and a corrupt object is repaired by a landing
	// of flagged content — a plain Put, which the atomic-overwrite test
	// below pins — not by a probe-before-write.
	if counting.puts != 1 || counting.exists != 0 || counting.gets != 1 {
		t.Errorf("write path: puts=%d exists=%d gets=%d, want 1, 0, 1 (a Put on a new key is one write and no probe; a Get one read)",
			counting.puts, counting.exists, counting.gets)
	}
	if _, err := s.Put(ctx, "conformance/b.txt", strings.NewReader("second")); err != nil {
		t.Fatalf("put (new key): %v", err)
	}
	if counting.puts != 2 || counting.exists != 0 {
		t.Errorf("second write path: puts=%d exists=%d, want 2, 0", counting.puts, counting.exists)
	}

	ok, err := s.Exists(ctx, "conformance/a.txt")
	if err != nil || !ok {
		t.Errorf("exists = %v err=%v", ok, err)
	}
	ok, err = s.Exists(ctx, "conformance/missing")
	if err != nil || ok {
		t.Errorf("exists(missing) = %v err=%v", ok, err)
	}

	objs, err := s.List(ctx, "conformance/")
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(objs) != 2 || objs[0].Key != "conformance/a.txt" || objs[1].Key != "conformance/b.txt" {
		t.Errorf("list = %+v, want ordered a.txt, b.txt", objs)
	}

	// The two explicit Exists above were the suite's only probes.
	if counting.exists != 2 {
		t.Errorf("the suite probed presence %d times, want its own 2 explicit Exists alone", counting.exists)
	}

	// Delete is idempotent; missing keys are not an error.
	if err := s.Delete(ctx, "conformance/b.txt"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if err := s.Delete(ctx, "conformance/b.txt"); err != nil {
		t.Errorf("delete (idempotent): %v", err)
	}
	if _, err := s.Get(ctx, "conformance/b.txt"); !errors.Is(err, ErrNotFound) {
		t.Errorf("get after delete = %v, want ErrNotFound", err)
	}

	// Key traversal is rejected at the interface boundary.
	if _, err := s.Put(ctx, "../escape.txt", strings.NewReader("x")); err == nil {
		t.Errorf("traversal key accepted")
	}
	if _, err := s.Put(ctx, "/absolute.txt", strings.NewReader("x")); err == nil {
		t.Errorf("absolute key accepted")
	}

	// The ranged block (add-ingest-batch-packs): every backend that carries
	// the stored capability runs it; one Put and four GetRange, no probe.
	if st, ok := AsStored(s); ok {
		runStoredConformance(t, st)
	}
}

// TestFSConformance runs the contract suite against the fs backend.
func TestFSConformance(t *testing.T) {
	s, err := NewFS(t.TempDir())
	if err != nil {
		t.Fatalf("new fs: %v", err)
	}
	runConformance(t, s)
}

// TestFSAtomicWriteOverwrites ensures Put replaces existing objects atomically
// (tmp+rename), leaving either the old or the new content — never a partial.
func TestFSAtomicWriteOverwrites(t *testing.T) {
	s, err := NewFS(t.TempDir())
	if err != nil {
		t.Fatalf("new fs: %v", err)
	}
	ctx := context.Background()
	for _, content := range []string{"v1-content", "v2-content-longer", "v3"} {
		if _, err := s.Put(ctx, "mut/key.bin", bytes.NewReader([]byte(content))); err != nil {
			t.Fatalf("put: %v", err)
		}
		rc, err := s.Get(ctx, "mut/key.bin")
		if err != nil {
			t.Fatalf("get: %v", err)
		}
		got, _ := io.ReadAll(rc)
		_ = rc.Close() // a read-side close of a store object the test read to its end: no reader for its error (fix-lint-gosec, R-LG-2)
		if string(got) != content {
			t.Fatalf("content = %q, want %q", got, content)
		}
	}
}

// TestS3InterfaceConformance is the compile-time guarantee that the S3
// backend satisfies the same interface (live S3 is exercised via MinIO in
// the docker-gated test below).
func TestS3InterfaceConformance(t *testing.T) {
	var _ Storage = (*S3)(nil)
}

// TestOpenRejectsUnknownScheme guards the backend URL contract.
func TestOpenRejectsUnknownScheme(t *testing.T) {
	if _, err := Open("gcs://bucket"); err == nil {
		t.Fatal("gcs scheme accepted")
	}
	if _, err := Open("nopath"); err == nil {
		t.Fatal("scheme-less URL accepted")
	}
}

// TestValidateKeyRejectsCrossPlatformHostiles pins fix-codeql-first-sweep M1:
// backslashes, NUL bytes, and Windows drive/volume prefixes are refused
// alongside standard traversal and absolute keys.
func TestValidateKeyRejectsCrossPlatformHostiles(t *testing.T) {
	bad := []string{
		"",
		"../escape.txt",
		"/etc/passwd",
		"p/demo/l/r1/raw/../../escape.txt",
		`p/demo/l/r1/raw/..\..\escape.txt`,
		`..\..\escape.txt`,
		"p/demo/l/r1/raw/nul\x00byte.txt",
		`C:\Windows\Temp\x.txt`,
		"C:/Windows/Temp/x.txt",
		"C:foo.txt",
		"z:bar/baz.json",
	}
	for _, k := range bad {
		if err := ValidateKey(k); err == nil {
			t.Errorf("ValidateKey(%q) = nil, want error", k)
		}
	}
	good := []string{
		"p/demo/l/r1/raw/result-1.json",
		"org1/blobs/" + strings.Repeat("a", 64),
		"p/demo/l/r1/raw/2026-12-13T10:00:00Z.png",
	}
	for _, k := range good {
		if err := ValidateKey(k); err != nil {
			t.Errorf("ValidateKey(%q) = %v, want nil", k, err)
		}
	}
}

// TestFSPathContainmentBothBranchesAndRootSep pins fix-codeql-first-sweep M1:
// FS.path wraps both the blobKeyHash fanout branch and the generic branch in
// containment without doubling a trailing separator on root "/".
func TestFSPathContainmentBothBranchesAndRootSep(t *testing.T) {
	hash := strings.Repeat("a", 64)
	blobKey := "org1/blobs/" + hash
	genericKey := "p/demo/l/r1/raw/ok.json"

	fsDir, err := NewFS(t.TempDir())
	if err != nil {
		t.Fatalf("NewFS: %v", err)
	}
	for _, k := range []string{blobKey, genericKey} {
		dst, perr := fsDir.path(k)
		if perr != nil {
			t.Fatalf("fsDir.path(%q) = %v, want nil", k, perr)
		}
		if !strings.HasPrefix(dst, fsDir.root) {
			t.Fatalf("fsDir.path(%q) = %q, outside root %q", k, dst, fsDir.root)
		}
	}
	// Symlinked storage root (e.g. macOS /var -> /private/var) stays purely
	// lexical and admits both generic and blob-fanout keys without mismatch.
	symBase := t.TempDir()
	realRoot := filepath.Join(symBase, "real-store")
	if mkErr := os.MkdirAll(realRoot, 0o750); mkErr != nil {
		t.Fatal(mkErr)
	}
	symRoot := filepath.Join(symBase, "sym-store")
	if slErr := os.Symlink(realRoot, symRoot); slErr != nil {
		t.Fatal(slErr)
	}
	symFS, err := NewFS(symRoot)
	if err != nil {
		t.Fatalf("NewFS(symRoot): %v", err)
	}
	for _, k := range []string{blobKey, genericKey} {
		dst, perr := symFS.path(k)
		if perr != nil {
			t.Fatalf("symFS.path(%q) = %v, want nil", k, perr)
		}
		if !strings.HasPrefix(dst, symFS.root+string(filepath.Separator)) {
			t.Fatalf("symFS.path(%q) = %q, outside root %q", k, dst, symFS.root)
		}
	}
	// Root ending with separator ("/") must not double the separator in prefix check.
	rootFS := &FS{root: "/"}
	if dst, perr := rootFS.path(genericKey); perr != nil || dst != "/p/demo/l/r1/raw/ok.json" {
		t.Errorf("rootFS.path(generic) = (%q, %v), want (/p/demo/l/r1/raw/ok.json, nil)", dst, perr)
	}
	wantBlob := "/org1/blobs/" + hash[:2] + "/" + hash
	if dst, perr := rootFS.path(blobKey); perr != nil || dst != wantBlob {
		t.Errorf("rootFS.path(blob) = (%q, %v), want (%q, nil)", dst, perr, wantBlob)
	}
	// Zero-value unrooted FS fails closed through FS.path's checkUnderRoot call
	// on both branches (pins that FS.path cannot bypass checkUnderRoot).
	unrootedFS := &FS{}
	for _, k := range []string{genericKey, blobKey} {
		if dst, perr := unrootedFS.path(k); perr == nil {
			t.Errorf("unrootedFS.path(%q) = (%q, nil), want escape error", k, dst)
		}
	}
	// Containment helper directly rejects root-equal, sibling-prefix, and parent escapes.
	for _, tc := range []struct{ root, dst string }{
		{"/var/data", "/var/data"},
		{"/var/data", "/var/data-evil/file"},
		{"/var/data", "/var/other/file"},
		{"/var/data", "/etc/passwd"},
	} {
		if got, cerr := checkUnderRoot(tc.root, tc.dst, "probe"); cerr == nil || got != "" {
			t.Errorf("checkUnderRoot(%q, %q) = (%q, %v), want (\"\", escape error)", tc.root, tc.dst, got, cerr)
		}
	}
	if got, cerr := checkUnderRoot("/", "/p/demo/file", "probe"); cerr != nil || got != "/p/demo/file" {
		t.Errorf("checkUnderRoot(/, /p/demo/file) = (%q, %v), want (/p/demo/file, nil)", got, cerr)
	}
}

// TestValidateKeySchemeRelativeCompleteCheck pins fix-guards-complete-legible
// M1a: ValidateKey refuses // and /\ explicitly as scheme-relative keys ahead
// of the backslash and single-leading-slash checks, while preserving refusal
// of single-slash and backslash keys and acceptance of legitimate single-letter
// leading segments (p/..., a/b.json, tus-staging).
func TestValidateKeySchemeRelativeCompleteCheck(t *testing.T) {
	for _, k := range []string{"//evil.example/x", `/\evil.example/x`, "//", `/\`} {
		err := ValidateKey(k)
		if err == nil || !strings.Contains(err.Error(), "scheme-relative") {
			t.Errorf("ValidateKey(%q) = %v, want explicit scheme-relative rejection", k, err)
		}
	}
	if err := ValidateKey("/etc/passwd"); err == nil || !strings.Contains(err.Error(), "absolute key") {
		t.Errorf("ValidateKey(/etc/passwd) = %v, want absolute key rejection", err)
	}
	if err := ValidateKey(`a\b`); err == nil || !strings.Contains(err.Error(), "backslash") {
		t.Errorf("ValidateKey(a\\b) = %v, want backslash rejection", err)
	}
	for _, k := range []string{
		"p/demo/l/r1/raw/result-1.json",
		"a/b.json",
		"tus-staging",
		"org1/blobs/" + strings.Repeat("a", 64),
	} {
		if err := ValidateKey(k); err != nil {
			t.Errorf("ValidateKey(%q) = %v, want nil", k, err)
		}
	}
}

// TestNoPutIfAbsentDeclared is P2 (openspec fix-storage-trust-registered-
// blobs, design §8): no method named PutIfAbsent is declared anywhere
// under internal/ — on a backend, a wrapper, a test double or an
// interface. The method left storage.Storage with its every implementor;
// a backend that regains one is the presence probe waiting to return.
// (Comments may still name it: history is not a declaration.)
func TestNoPutIfAbsentDeclared(t *testing.T) {
	t.Parallel()
	root := filepath.Join("..") // internal/ — the package's own directory's parent
	var offenders []string
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, werr error) error {
		if werr != nil {
			return werr
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		f, perr := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
		if perr != nil {
			return perr
		}
		check := func(name *ast.Ident) {
			if name != nil && name.Name == "PutIfAbsent" {
				offenders = append(offenders, path)
			}
		}
		for _, decl := range f.Decls {
			switch dcl := decl.(type) {
			case *ast.FuncDecl:
				if dcl.Recv != nil {
					check(dcl.Name)
				}
			case *ast.GenDecl:
				for _, spec := range dcl.Specs {
					if ts, ok := spec.(*ast.TypeSpec); ok {
						if it, ok := ts.Type.(*ast.InterfaceType); ok {
							for _, m := range it.Methods.List {
								for _, n := range m.Names {
									check(n)
								}
							}
						}
					}
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk: %v", err)
	}
	if len(offenders) > 0 {
		t.Fatalf("a method named PutIfAbsent is declared under internal/ (the interface lost it; the ledger decides a write):\n%s",
			strings.Join(offenders, "\n"))
	}
}

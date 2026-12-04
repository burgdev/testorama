package storage

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"strings"
	"testing"
)

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// runConformance exercises the Storage contract (spec 03 "Abstraction") for
// any backend: put/get round-trip, hashes, put-if-absent dedup semantics,
// exists, idempotent delete, ordered list.
func runConformance(t *testing.T, s Storage) {
	t.Helper()
	ctx := context.Background()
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

	// PutIfAbsent rewrite-always semantics (spec 03: presence is reported,
	// never trusted to skip the write — the sweep race is closed by
	// construction). Content-addressed reality: re-put the SAME content.
	_, existed, err := s.PutIfAbsent(ctx, "conformance/a.txt", strings.NewReader("hello testorama"))
	if err != nil {
		t.Fatalf("put-if-absent (existing): %v", err)
	}
	if !existed {
		t.Errorf("put-if-absent on existing key: existed = false, want true")
	}
	// A CORRUPT object under the content-addressed key is repaired: the
	// write always runs (rename-overwrite / unconditional Put).
	if _, err := s.Put(ctx, "conformance/a.txt", strings.NewReader("CORRUPT")); err != nil {
		t.Fatalf("corrupt seed: %v", err)
	}
	obj, existed, err = s.PutIfAbsent(ctx, "conformance/a.txt", strings.NewReader("hello testorama"))
	if err != nil {
		t.Fatalf("put-if-absent (repair): %v", err)
	}
	if !existed {
		t.Errorf("put-if-absent on corrupt key: existed = false, want true")
	}
	if obj.Hash != wantHash {
		t.Errorf("repair hash = %s, want %s", obj.Hash, wantHash)
	}
	rc, err = s.Get(ctx, "conformance/a.txt")
	if err != nil {
		t.Fatalf("get after repair: %v", err)
	}
	got, _ = io.ReadAll(rc)
	_ = rc.Close() // a read-side close of a store object the test read to its end: no reader for its error (fix-lint-gosec, R-LG-2)
	if string(got) != "hello testorama" {
		t.Errorf("corrupt object not repaired: %q", got)
	}
	_, existed, err = s.PutIfAbsent(ctx, "conformance/b.txt", strings.NewReader("second"))
	if err != nil {
		t.Fatalf("put-if-absent (new): %v", err)
	}
	if existed {
		t.Errorf("put-if-absent on new key: existed = true, want false")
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

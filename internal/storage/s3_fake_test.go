package storage

// s3_fake_test.go — the package's use of THE FAKE S3 (openspec
// add-storage-backpressure, design section 8, task 1.0): the fake itself
// is internal/testutil/fakes3 (one fake for the module: obs's and the
// server's pins stand their S3 store on it too); this file opens the REAL
// backend through it.

import (
	"bytes"
	"context"
	"io"
	"net/url"
	"testing"

	"github.com/burgdev/testorama/internal/testutil/fakes3"
)

// openFake serves the fake and opens the real backend through it (the
// env-key lane, path style), with the storage settings opts.
func openFake(t *testing.T, opts OpenOptions) (*S3, *fakes3.Fake) {
	t.Helper()
	fake := fakes3.Start(t)
	t.Setenv("AWS_ACCESS_KEY_ID", "test")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "test")
	st, err := openS3With("testorama?endpoint="+url.QueryEscape(fake.URL())+"&region=us-east-1&pathstyle=1", opts)
	if err != nil {
		t.Fatalf("open the fake backend: %v", err)
	}
	return st, fake
}

// TestFakeS3Conformance: the Storage contract suite runs green against the
// fake (task 1.0's own gate) — the fake speaks every method the module
// issues, the multipart's and the pack's ranged read included (a 40 MiB
// object lands through it).
func TestFakeS3Conformance(t *testing.T) {
	st, fake := openFake(t, OpenOptions{})
	runConformance(t, st)
	ctx := context.Background()
	big := bytes.Repeat([]byte("x"), 40*MiB)
	obj, err := st.Put(ctx, "conformance/big.bin", bytes.NewReader(big))
	if err != nil {
		t.Fatalf("multipart put: %v", err)
	}
	if obj.Size != int64(len(big)) {
		t.Errorf("size = %d", obj.Size)
	}
	rc, err := st.Get(ctx, "conformance/big.bin")
	if err != nil {
		t.Fatalf("get big: %v", err)
	}
	got, err := io.ReadAll(rc)
	_ = rc.Close()
	if err != nil || !bytes.Equal(got, big) {
		t.Fatalf("round-trip of the multipart object failed: %d bytes, err=%v", len(got), err)
	}
	if n := fake.Count("POST"); n != 2 {
		t.Errorf("the multipart issued %d POSTs, want 2 (create and complete)", n)
	}
	t.Logf("requests: PUT %d, HEAD %d, GET %d, POST %d, DELETE %d",
		fake.Count("PUT"), fake.Count("HEAD"), fake.Count("GET"),
		fake.Count("POST"), fake.Count("DELETE"))
}

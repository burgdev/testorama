package storage

// s3_counts_test.go — the request counts at the HTTP boundary (openspec
// fix-storage-trust-registered-blobs, design §8): P1 (a Put on a new key
// is ONE PUT and no HEAD; a Get one GET — counted at the S3 endpoint fake,
// internal/testutil/fakes3) and P16 (the conformance suite against Garage
// through a counting reverse proxy in front of the container's endpoint: no
// HEAD on any write path, the suite's two explicit Exists the only HEADs).
// The proxy records into the module's one ledger (fakes3.Ledger): its
// request plane is the fake's, its response plane (each RESPONSE's method,
// status and Range header — the pack leg reads a ranged GET's 206 off it)
// is the proxy's own reading of the same log.

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/testutil/fakes3"
)

// TestP1S3WritePathCountsAtTheHTTPBoundary: through the real SDK client
// against the endpoint fake, a Put on a new key issues exactly one PUT
// and no HEAD; a Get one GET; the explicit Exists is the only HEAD.
func TestP1S3WritePathCountsAtTheHTTPBoundary(t *testing.T) {
	fake := fakes3.Start(t)
	t.Setenv("AWS_ACCESS_KEY_ID", "test")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "test")
	st, err := openS3("testorama?endpoint=" + url.QueryEscape(fake.URL()) + "&region=us-east-1&pathstyle=1")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	content := []byte("hello testorama")
	obj, err := st.Put(ctx, "org1/blobs/"+sha256Hex(content), bytes.NewReader(content))
	if err != nil {
		t.Fatal(err)
	}
	if obj.Hash != sha256Hex(content) {
		t.Errorf("hash = %s", obj.Hash)
	}
	if got := fake.Count("PUT"); got != 1 {
		t.Errorf("a Put on a new key issued %d PUTs, want 1", got)
	}
	if got := fake.Count("HEAD"); got != 0 {
		t.Errorf("a Put on a new key issued %d HEADs, want 0 (no presence probe on a write path)", got)
	}
	// A second Put of the same key: still one PUT and no HEAD — the
	// backend has no put-if-absent; the ledger decides which writes run.
	if _, err := st.Put(ctx, "org1/blobs/"+sha256Hex(content), bytes.NewReader(content)); err != nil {
		t.Fatal(err)
	}
	if got := fake.Count("PUT"); got != 2 {
		t.Errorf("two Puts issued %d PUTs, want 2", got)
	}
	if got := fake.Count("HEAD"); got != 0 {
		t.Errorf("two Puts issued %d HEADs, want 0", got)
	}
	rc, err := st.Get(ctx, "org1/blobs/"+sha256Hex(content))
	if err != nil {
		t.Fatal(err)
	}
	got, _ := io.ReadAll(rc)
	_ = rc.Close()
	if !bytes.Equal(got, content) {
		t.Fatal("round-trip mismatch")
	}
	if n := fake.Count("GET"); n != 1 {
		t.Errorf("a Get issued %d GETs, want 1", n)
	}
	if ok, err := st.Exists(ctx, "org1/blobs/"+sha256Hex(content)); err != nil || !ok {
		t.Fatalf("exists = %v %v", ok, err)
	}
	if n := fake.Count("HEAD"); n != 1 {
		t.Errorf("the explicit Exists issued %d HEADs, want 1 (the only HEAD)", n)
	}
	// The request log, verbatim, for the record.
	t.Logf("requests: %s", strings.Join(fake.Requests(), ", "))
}

// countingProxy is a reverse proxy in front of a container's endpoint
// that keeps the signed Host (SigV4 signs it) and records every method.
type countingProxy struct {
	ledger fakes3.Ledger
	target *url.URL
	srv    *httptest.Server
}

func newCountingProxy(t testing.TB, target string) *countingProxy {
	t.Helper()
	u, err := url.Parse(target)
	if err != nil {
		t.Fatal(err)
	}
	cp := &countingProxy{target: u}
	cp.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cp.ledger.Record(r.Method, r.URL.Path)
		// Rewrite the upstream URL, keep r.Host: the signature covers it.
		up := *r.URL
		up.Scheme = u.Scheme
		up.Host = u.Host
		r2 := r.Clone(r.Context())
		r2.URL = &up
		r2.RequestURI = ""
		resp, err := http.DefaultTransport.RoundTrip(r2)
		if err != nil {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		defer func() { _ = resp.Body.Close() }()
		for k, vs := range resp.Header {
			for _, v := range vs {
				w.Header().Add(k, v)
			}
		}
		w.WriteHeader(resp.StatusCode)
		_, _ = io.Copy(w, resp.Body)
		cp.ledger.RecordResponse(r.Method, resp.StatusCode, r.Header.Get("Range"))
	}))
	t.Cleanup(cp.srv.Close)
	return cp
}

// TestP16GarageConformanceCountsThroughTheProxy: the Storage contract
// suite against Garage on a disposable container, every request counted
// at a proxy before the container: no HEAD on any write path, and the
// suite's two explicit Exists calls are the only HEADs (both after the
// last PUT). Skips ONLY when no docker daemon answers.
func TestP16GarageConformanceCountsThroughTheProxy(t *testing.T) {
	endpoint := garageS3(t) // the disposable Garage, its key, bucket and allowance
	proxy := newCountingProxy(t, endpoint)
	// The backend opens through the proxy: the SDK signs the request for
	// the proxy's Host, and the proxy keeps that Host towards Garage.
	st, err := openS3("testorama?endpoint=" + url.QueryEscape(proxy.srv.URL) + "&region=garage&pathstyle=1")
	if err != nil {
		t.Fatalf("open s3 backend: %v", err)
	}
	runConformance(t, st)

	// Three PUTs: a.txt, b.txt, and the ranged block's one PutStored
	// (add-ingest-batch-packs; the two traversal keys are refused before
	// any request). The ranged block adds four GETs and no probe.
	if got := proxy.ledger.Count("PUT"); got != 3 {
		t.Errorf("the suite issued %d PUTs, want 3 (a.txt, b.txt, the ranged block's pack)", got)
	}
	if got := proxy.ledger.Count("HEAD"); got != 2 {
		t.Errorf("the suite issued %d HEADs, want exactly the two explicit Exists", got)
	}
	// Per write: no PUT comes right after a HEAD (the suite's explicit
	// Exists probes are not write paths; the ranged block's pack PUT
	// follows the suite's probes and probes nothing itself).
	if at, bad := proxy.ledger.PutAfterHead(); bad {
		t.Errorf("a HEAD came right before a write path's PUT (request %d): %v", at, proxy.ledger.Requests())
	}
	// The same log, the pack leg's reading: the ranged block's three
	// member-range GETs answered 206 (the leg itself pins the rest).
	if got := proxy.ledger.ResponsesOf("GET", http.StatusPartialContent); got < 3 {
		t.Errorf("the ranged block's GETs answered %d 206s through the proxy, want at least its three member ranges", got)
	}
	t.Logf("requests through the proxy: %s", strings.Join(proxy.ledger.Requests(), ", "))
	t.Logf("responses through the proxy: %s", strings.Join(proxy.ledger.Responses(), ", "))
}

package storage

// s3_counts_test.go — the request counts at the HTTP boundary (openspec
// fix-storage-trust-registered-blobs, design §8): P1 (a Put on a new key
// is ONE PUT and no HEAD; a Get one GET — counted at an in-package S3
// endpoint fake) and P16 (the conformance suite against Garage through a
// counting reverse proxy in front of the container's endpoint: no HEAD on
// any write path, the suite's two explicit Exists the only HEADs).

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

// requestLedger records every request's method and key, in order.
type requestLedger struct {
	mu       sync.Mutex
	requests []string // "METHOD path"
	bodies   map[string][]byte
}

func (l *requestLedger) record(method, key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.requests = append(l.requests, method+" "+key)
}

func (l *requestLedger) count(method string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	n := 0
	for _, r := range l.requests {
		if strings.HasPrefix(r, method+" ") {
			n++
		}
	}
	return n
}

// lastIndex answers the index of the last request of the method (-1: none).
func (l *requestLedger) lastIndex(method string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	for i := len(l.requests) - 1; i >= 0; i-- {
		if strings.HasPrefix(l.requests[i], method+" ") {
			return i
		}
	}
	return -1
}

// fakeS3 is a minimal S3 endpoint: an in-memory object map behind
// PutObject / GetObject / HeadObject / DeleteObject / ListObjectsV2,
// every request recorded. Auth is not checked (the SDK signs; the fake
// ignores).
type fakeS3 struct {
	ledger requestLedger
}

func (f *fakeS3) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	key := r.URL.Path
	f.ledger.record(r.Method, key)
	if f.ledger.bodies == nil {
		f.ledger.bodies = map[string][]byte{}
	}
	f.ledger.mu.Lock()
	defer f.ledger.mu.Unlock()
	switch r.Method {
	case http.MethodPut:
		body, _ := io.ReadAll(r.Body)
		f.ledger.bodies[key] = body
		sum := sha256.Sum256(body)
		w.Header().Set("ETag", `"`+hex.EncodeToString(sum[:8])+`"`)
		w.WriteHeader(http.StatusOK)
	case http.MethodGet:
		body, ok := f.ledger.bodies[key]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`<Error><Code>NoSuchKey</Code><Message>gone</Message></Error>`))
			return
		}
		w.Header().Set("Content-Length", itoa(len(body)))
		w.Header().Set("ETag", `"x"`)
		_, _ = w.Write(body)
	case http.MethodHead:
		if _, ok := f.ledger.bodies[key]; !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Length", itoa(len(f.ledger.bodies[key])))
		w.WriteHeader(http.StatusOK)
	case http.MethodDelete:
		delete(f.ledger.bodies, key)
		w.WriteHeader(http.StatusNoContent)
	default: // ListObjectsV2 and anything else: an empty listing
		type obj struct {
			Key  string `xml:"Key"`
			Size int    `xml:"Size"`
		}
		var contents []obj
		prefix := r.URL.Query().Get("prefix")
		for k, b := range f.ledger.bodies {
			if strings.HasPrefix(k, prefix) {
				contents = append(contents, obj{Key: k, Size: len(b)})
			}
		}
		sort.Slice(contents, func(i, j int) bool { return contents[i].Key < contents[j].Key })
		out, _ := xml.Marshal(struct {
			XMLName  xml.Name `xml:"ListBucketResult"`
			Prefix   string   `xml:"Prefix"`
			Contents []obj    `xml:"Contents"`
		}{Prefix: prefix, Contents: contents})
		w.Header().Set("Content-Type", "application/xml")
		_, _ = w.Write(out)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}

// TestP1S3WritePathCountsAtTheHTTPBoundary: through the real SDK client
// against the endpoint fake, a Put on a new key issues exactly one PUT
// and no HEAD; a Get one GET; the explicit Exists is the only HEAD.
func TestP1S3WritePathCountsAtTheHTTPBoundary(t *testing.T) {
	fake := &fakeS3{}
	srv := httptest.NewServer(fake)
	t.Cleanup(srv.Close)
	t.Setenv("AWS_ACCESS_KEY_ID", "test")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "test")
	st, err := openS3("testorama?endpoint=" + url.QueryEscape(srv.URL) + "&region=us-east-1&pathstyle=1")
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
	if got := fake.ledger.count("PUT"); got != 1 {
		t.Errorf("a Put on a new key issued %d PUTs, want 1", got)
	}
	if got := fake.ledger.count("HEAD"); got != 0 {
		t.Errorf("a Put on a new key issued %d HEADs, want 0 (no presence probe on a write path)", got)
	}
	// A second Put of the same key: still one PUT and no HEAD — the
	// backend has no put-if-absent; the ledger decides which writes run.
	if _, err := st.Put(ctx, "org1/blobs/"+sha256Hex(content), bytes.NewReader(content)); err != nil {
		t.Fatal(err)
	}
	if got := fake.ledger.count("PUT"); got != 2 {
		t.Errorf("two Puts issued %d PUTs, want 2", got)
	}
	if got := fake.ledger.count("HEAD"); got != 0 {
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
	if n := fake.ledger.count("GET"); n != 1 {
		t.Errorf("a Get issued %d GETs, want 1", n)
	}
	if ok, err := st.Exists(ctx, "org1/blobs/"+sha256Hex(content)); err != nil || !ok {
		t.Fatalf("exists = %v %v", ok, err)
	}
	if n := fake.ledger.count("HEAD"); n != 1 {
		t.Errorf("the explicit Exists issued %d HEADs, want 1 (the only HEAD)", n)
	}
	// The request log, verbatim, for the record.
	t.Logf("requests: %s", strings.Join(fake.ledger.requests, ", "))
}

// countingProxy is a reverse proxy in front of a container's endpoint
// that keeps the signed Host (SigV4 signs it) and records every method.
type countingProxy struct {
	ledger requestLedger
	target *url.URL
	srv    *httptest.Server
}

func newCountingProxy(t *testing.T, target string) *countingProxy {
	t.Helper()
	u, err := url.Parse(target)
	if err != nil {
		t.Fatal(err)
	}
	cp := &countingProxy{target: u}
	cp.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cp.ledger.record(r.Method, r.URL.Path)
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
	ctx := context.Background()
	var secretBytes [32]byte
	if _, err := rand.Read(secretBytes[:]); err != nil { // the rpc secret: 32 random bytes
		t.Fatalf("rpc secret: %v", err)
	}
	rpcSecret := hex.EncodeToString(secretBytes[:])
	req := testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        garageImage,
			Files:        []testcontainers.ContainerFile{{Reader: strings.NewReader(garageConfig(rpcSecret)), ContainerFilePath: "/etc/garage.toml", FileMode: 0o400}},
			ExposedPorts: []string{"3900/tcp"},
			WaitingFor: wait.ForHTTP("/").WithPort("3900/tcp").WithStartupTimeout(2 * time.Minute).
				WithStatusCodeMatcher(func(code int) bool { return code == 403 }),
		},
		Started: true,
	}
	c, err := testcontainers.GenericContainer(ctx, req)
	if err != nil {
		t.Skipf("docker/Garage unavailable — P16 skipped (the interface conformance test and P1's endpoint fake cover the backend): %v", err)
	}
	t.Cleanup(func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = c.Terminate(shutdownCtx)
	})
	garage := func(args ...string) string {
		t.Helper()
		return garageExec(ctx, t, c, args...)
	}
	node := ""
	for _, line := range strings.Split(garage("status"), "\n") {
		if len(line) >= 16 && isHex(line[:16]) {
			node = line[:16]
			break
		}
	}
	if node == "" {
		t.Fatalf("garage status: no node id in its output")
	}
	garage("layout", "assign", "-z", "dc1", "-c", "1G", node)
	garage("layout", "apply", "--version", "1")
	keyOut := garage("key", "create", "testorama-ci")
	keyID := strings.TrimSpace(lastField(keyOut, "Key ID:"))
	secret := strings.TrimSpace(lastField(keyOut, "Secret key:"))
	if keyID == "" || secret == "" {
		t.Fatalf("garage key create: the table's fields are empty:\n%s", keyOut)
	}
	garage("bucket", "create", "testorama")
	garage("bucket", "allow", "testorama", "--key", keyID, "--read", "--write", "--owner")

	t.Setenv("AWS_ACCESS_KEY_ID", keyID)
	t.Setenv("AWS_SECRET_ACCESS_KEY", secret)
	host, err := c.Host(ctx)
	if err != nil {
		t.Fatalf("garage host: %v", err)
	}
	port, err := c.MappedPort(ctx, "3900/tcp")
	if err != nil {
		t.Fatalf("garage s3 port: %v", err)
	}
	endpoint := "http://" + host + ":" + port.Port()
	proxy := newCountingProxy(t, endpoint)
	// The backend opens through the proxy: the SDK signs the request for
	// the proxy's Host, and the proxy keeps that Host towards Garage.
	st, err := openS3("testorama?endpoint=" + url.QueryEscape(proxy.srv.URL) + "&region=garage&pathstyle=1")
	if err != nil {
		t.Fatalf("open s3 backend: %v", err)
	}
	runConformance(t, st)

	if got := proxy.ledger.count("PUT"); got != 2 {
		t.Errorf("the suite issued %d PUTs, want 2 (a.txt, b.txt: the two traversal keys are refused before any request)", got)
	}
	if got := proxy.ledger.count("HEAD"); got != 2 {
		t.Errorf("the suite issued %d HEADs, want exactly the two explicit Exists", got)
	}
	if lastPut, firstHead := proxy.ledger.lastIndex("PUT"), proxy.ledger.indexOf("HEAD"); firstHead >= 0 && lastPut >= 0 && firstHead < lastPut {
		t.Errorf("a HEAD preceded a write path's PUT: %v", proxy.ledger.requests)
	}
	t.Logf("requests through the proxy: %s", strings.Join(proxy.ledger.requests, ", "))
}

func (l *requestLedger) indexOf(method string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	for i, r := range l.requests {
		if strings.HasPrefix(r, method+" ") {
			return i
		}
	}
	return -1
}

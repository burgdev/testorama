package storage

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	tcexec "github.com/testcontainers/testcontainers-go/exec"
	"github.com/testcontainers/testcontainers-go/wait"
)

// garageImage is the user's own S3 backend (the alpha.3 report: Garage, path
// style), pinned by tag AND digest (openspec add-ci-pg-s3-e2e, R2): a bump is
// a deliberate edit. MinIO's image is no longer served by its registry.
const garageImage = "dxflrs/garage:v2.6.0@sha256:4b5a318fc9fe2fbec5d3af590eeafe05d83492e6411266fa0b9e215c20264013"

// garageConfig is the file Garage refuses to start without, with the run's
// own RPC secret (R9: 32 random bytes, hex-encoded — never a committed
// literal; 65 hex characters are refused, the legacy replication_mode too).
func garageConfig(rpcSecret string) string {
	return "replication_factor = 1\n" +
		"consistency_mode = \"consistent\"\n" +
		"metadata_dir = \"/var/lib/garage/meta\"\n" +
		"data_dir = \"/var/lib/garage/data\"\n" +
		"db_engine = \"sqlite\"\n" +
		"rpc_bind_addr = \"[::]:3901\"\n" +
		"rpc_public_addr = \"127.0.0.1:3901\"\n" +
		"rpc_secret = \"" + rpcSecret + "\"\n" +
		"[s3_api]\n" +
		"s3_region = \"garage\"\n" +
		"api_bind_addr = \"[::]:3900\"\n" +
		"[s3_web]\n" +
		"bind_addr = \"[::]:3902\"\n" +
		"index = \"index.html\"\n"
}

// garageExec runs Garage's CLI inside the container and returns its combined
// output; anything but exit 0 fails the suite — never a skip (R11: a key,
// layout or bucket failure is the test's to report).
func garageExec(ctx context.Context, t testing.TB, c testcontainers.Container, args ...string) string {
	t.Helper()
	code, out, err := c.Exec(ctx, append([]string{"/garage"}, args...), tcexec.Multiplexed())
	if err != nil {
		t.Fatalf("garage %s: %v", strings.Join(args, " "), err)
	}
	text, _ := io.ReadAll(out)
	if code != 0 {
		t.Fatalf("garage %s: exit %d\n%s", strings.Join(args, " "), code, text)
	}
	return string(text)
}

// TestS3ConformanceGarage runs the full Storage contract suite against the S3
// backend on a disposable Garage container (the production shape: path style,
// a key allowed on one bucket). Skips ONLY when no daemon answers, with the
// one vocabulary word the CI guard reads (docker/Garage unavailable); the key,
// the layout and the bucket are made through Garage's own CLI, and any
// failure there fails the suite (openspec add-ci-pg-s3-e2e, R11).
func TestS3ConformanceGarage(t *testing.T) {
	ctx := context.Background()
	var secretBytes [32]byte
	if _, err := rand.Read(secretBytes[:]); err != nil {
		t.Fatalf("rpc secret: %v", err)
	}
	rpcSecret := hex.EncodeToString(secretBytes[:])
	req := testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        garageImage,
			Files:        []testcontainers.ContainerFile{{Reader: strings.NewReader(garageConfig(rpcSecret)), ContainerFilePath: "/etc/garage.toml", FileMode: 0o400}},
			ExposedPorts: []string{"3900/tcp"},
			WaitingFor: wait.ForHTTP("/").WithPort("3900/tcp").WithStartupTimeout(2 * time.Minute).
				WithStatusCodeMatcher(func(code int) bool { return code == 403 }), // anonymous access refused: the API is up
		},
		Started: true,
	}
	c, err := testcontainers.GenericContainer(ctx, req)
	if err != nil {
		t.Skipf("docker/Garage unavailable — S3 conformance skipped (the interface conformance test covers the backend): %v", err)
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

	// The layout first: until it is applied, every admin operation — key
	// creation included — answers `Layout not ready`. Then the key, the
	// bucket and its allowance: Garage's own CLI, inside the container.
	// `key create` prints a table on stdout (Key ID: / Secret key: lines); its
	// log lines ride stderr, which the combined reader appends.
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

	// The backend opens through the DEFAULT lane (env-key credentials —
	// openspec reduce-srv-binary): the conformance suite exercises the exact
	// construction production uses.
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

	st, err := openS3("testorama?endpoint=" + url.QueryEscape(endpoint) + "&region=garage&pathstyle=1")
	if err != nil {
		t.Fatalf("open s3 backend: %v", err)
	}
	runConformance(t, st)

	// Prefix scoping: keys land under the bucket only, List("") sees them.
	objs, err := st.List(ctx, "")
	if err != nil {
		t.Fatalf("list all: %v", err)
	}
	for _, o := range objs {
		if o.Key == "" {
			t.Errorf("empty key in listing")
		}
	}
}

// lastField returns the value after the label on the line carrying it, or "".
func lastField(out, label string) string {
	for _, line := range strings.Split(out, "\n") {
		if i := strings.Index(line, label); i >= 0 {
			return strings.TrimSpace(line[i+len(label):])
		}
	}
	return ""
}

func isHex(s string) bool {
	if s == "" {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil
}

// garageS3 starts a disposable Garage (the production shape) and returns
// the S3 endpoint with its key, bucket and allowance made through Garage's
// own CLI and the credentials set in the test's env. Skips ONLY when no
// daemon answers; any failure after that fails the suite (R11).
func garageS3(t testing.TB) string {
	t.Helper()
	ctx := context.Background()
	var secretBytes [32]byte
	if _, err := rand.Read(secretBytes[:]); err != nil {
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
		t.Skipf("docker/Garage unavailable — the pack leg skipped (the fs leg and the interface conformance cover the backend): %v", err)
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
	return "http://" + host + ":" + port.Port()
}

// TestP14GarageRangeAndGetRangeMisses is the Garage leg's ranged block
// (openspec add-ingest-batch-packs, design §9 P14; the round 1 record's
// Q7: Garage's Range GET is verified HERE alone). A pack built by the
// format's encoder lands byte-exact through PutStored; every member is
// read back by ONE ranged GetObject that Garage answers 206 with exactly
// the frame, verified by the decoder; a range past the object's end is a
// 416 the backend maps to ErrNotFound, a missing key a 404 mapped the
// same way (a range STRADDLING the end is Garage's clamped 206, a short
// body: the same miss); and the request ledger holds exactly one PUT and
// seven GETs, no HEAD.
func TestP14GarageRangeAndGetRangeMisses(t *testing.T) {
	endpoint := garageS3(t)
	proxy := newCountingProxy(t, endpoint)
	// The backend opens through the proxy: the SDK signs for the proxy's
	// Host, and the proxy keeps that Host towards Garage.
	st, err := openS3("testorama?endpoint=" + url.QueryEscape(proxy.srv.URL) + "&region=garage&pathstyle=1")
	if err != nil {
		t.Fatalf("open s3 backend: %v", err)
	}
	stored, ok := AsStored(st)
	if !ok {
		t.Fatalf("the S3 backend must carry the stored capability (%T)", st)
	}
	ctx := context.Background()

	// A three-member pack, compressed: the JSON member a zstd frame, the
	// PNG raw (the skip-list).
	inputs := p2Inputs()
	pack, members, err := EncodePack(inputs, PackOptions{Compress: true, Level: 3})
	if err != nil {
		t.Fatalf("encode pack: %v", err)
	}
	const key = "p/demo/l/run_0123456789/packs/0123456789abcdef0123456789abcdef.tpk"
	obj, err := stored.PutStored(ctx, key, bytes.NewReader(pack))
	if err != nil {
		t.Fatalf("put stored: %v", err)
	}
	if obj.Size != int64(len(pack)) || obj.Hash != sha256Hex(pack) {
		t.Fatalf("put stored = size %d hash %s, want the pack's %d %s (byte-exact)", obj.Size, obj.Hash, len(pack), sha256Hex(pack))
	}
	// The object IS the pack, byte for byte, read whole.
	rc, err := st.Get(ctx, key)
	if err != nil {
		t.Fatalf("get whole: %v", err)
	}
	whole, rerr := io.ReadAll(rc)
	_ = rc.Close() // a read-side close of a store object the test read to its end: no reader for its error (fix-lint-gosec, R-LG-2)
	if rerr != nil || !bytes.Equal(whole, pack) {
		t.Fatalf("the stored object is %d bytes equal=%v err=%v, want the pack's %d", len(whole), bytes.Equal(whole, pack), rerr, len(pack))
	}
	if err := WalkPack(whole, func(PackMember, []byte) error { return nil }); err != nil {
		t.Fatalf("the stored pack does not walk: %v", err)
	}
	// The ledger so far: the pack's one PUT, then the whole read (a plain
	// GET, no Range, answered 200).
	if got := proxy.ledger.count("PUT"); got != 1 || proxy.ledger.count("GET") != 1 {
		t.Fatalf("after the whole read the ledger holds %d PUTs and %d GETs, want 1 and 1", got, proxy.ledger.count("GET"))
	}
	if last := proxy.ledger.lastResponse(); last != "GET 200" {
		t.Fatalf("the whole read was answered %q, want \"GET 200\" without a Range", last)
	}

	// Every member by ONE ranged read, answered 206, exactly its frame.
	for i, m := range members {
		frame, err := stored.GetRange(ctx, key, m.Offset, m.FrameLen)
		if err != nil {
			t.Fatalf("member %s: get range [%d,+%d): %v", m.Name, m.Offset, m.FrameLen, err)
		}
		if int64(len(frame)) != m.FrameLen {
			t.Fatalf("member %s: the range returned %d bytes, want exactly %d", m.Name, len(frame), m.FrameLen)
		}
		got, content, err := DecodeFrame(frame, m.Hash)
		if err != nil {
			t.Fatalf("member %s: its frame does not verify: %v", m.Name, err)
		}
		// DecodeFrame answers what the frame declares; the offset is the
		// index's (the reader asked for it), set here before the compare.
		got.Offset = m.Offset
		if got != m || !bytes.Equal(content, inputs[i].Content) {
			t.Fatalf("member %s: the range decoded to another member (%+v) or other bytes", m.Name, got)
		}
	}
	// The ledger so far: one PUT, the whole read, and three ranged GETs
	// answered 206, each with its frame's Range header.
	if n := proxy.ledger.count("PUT"); n != 1 {
		t.Errorf("the pack write issued %d PUTs, want 1", n)
	}
	if ranged := proxy.ledger.responsesOf("GET", http.StatusPartialContent); ranged != len(members) {
		t.Errorf("%d ranged GETs answered 206, want one per member (%d)", ranged, len(members))
	}
	if n := proxy.ledger.count("HEAD"); n != 0 {
		t.Errorf("the ranged reads issued %d HEADs, want none", n)
	}
	// The exact Range header of one member (the offset and the last byte).
	wantRange := fmt.Sprintf("bytes=%d-%d", members[1].Offset, members[1].Offset+members[1].FrameLen-1)
	if !proxy.ledger.sawRange(wantRange, http.StatusPartialContent) {
		t.Errorf("no 206 answered the PNG member's range %q", wantRange)
	}

	// A range straddling the end (four bytes inside, four past it): Garage
	// clamps the last byte to the object's size and answers 206 with FOUR
	// bytes — RFC 9110's reading — and the short body is the capability's
	// miss (a truncated or a replaced object reads exactly like this).
	if _, err := stored.GetRange(ctx, key, int64(len(pack))-4, 8); !errors.Is(err, ErrNotFound) {
		t.Errorf("a range straddling the pack's end = %v, want ErrNotFound (the short read)", err)
	}
	if last := proxy.ledger.lastResponse(); !strings.HasPrefix(last, "GET 206") {
		t.Errorf("the straddling range was answered %q, want Garage's clamped 206 (the leg's record of its Range behaviour)", last)
	}
	// A range starting AT the end is unsatisfiable: Garage's 416 is
	// ErrNotFound.
	if _, err := stored.GetRange(ctx, key, int64(len(pack)), 1); !errors.Is(err, ErrNotFound) {
		t.Errorf("a range at the pack's end = %v, want ErrNotFound", err)
	}
	if last := proxy.ledger.lastResponse(); !strings.HasPrefix(last, "GET 416") {
		t.Errorf("the range at the end was answered %q, want a 416", last)
	}
	// A missing pack: NoSuchKey, a 404.
	if _, err := stored.GetRange(ctx, "p/demo/l/run_0123456789/packs/ffffffffffffffffffffffffffffffff.tpk", 0, 6); !errors.Is(err, ErrNotFound) {
		t.Errorf("a range on a missing pack = %v, want ErrNotFound", err)
	}
	if last := proxy.ledger.lastResponse(); !strings.HasPrefix(last, "GET 404") {
		t.Errorf("the range on a missing pack was answered %q, want a 404", last)
	}
	// The whole ledger: one PUT and seven GETs (the whole read's 200; three
	// member 206s; the straddling range's clamped 206; the 416; the 404),
	// no HEAD.
	if got := proxy.ledger.count("GET"); got != 7 {
		t.Errorf("the leg issued %d GETs, want 7", got)
	}
	if got := proxy.ledger.count("HEAD"); got != 0 {
		t.Errorf("the leg issued %d HEADs, want none", got)
	}
	t.Logf("the request ledger, in order: %s", strings.Join(proxy.ledger.responses, ", "))
}

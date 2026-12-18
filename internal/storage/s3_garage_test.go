package storage

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"io"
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
func garageExec(ctx context.Context, t *testing.T, c testcontainers.Container, args ...string) string {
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

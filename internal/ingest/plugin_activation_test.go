package ingest

// plugin_activation_test.go — transform activation at the ingest seam
// (openspec: add-plugin-system, slice 2a). End-to-end over REAL plugin
// subprocesses: the reference hello plugin (examples/plugins/hello, the
// executable form of the wire docs) proves the happy path, and a hung
// testplugin behind the dispatcher proves a slow plugin never blocks the
// pipeline (bounded waits, fail-policy honored, batches still commit).
//
// The plugin binaries are built lazily (only these tests pay the build
// cost; the rest of the ingest suite is untouched).

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/plugin"
)

var (
	pluginBinsOnce sync.Once
	helloBinPath   string
	testpluginBin  string
	pluginBinsErr  error
)

// buildPluginBins builds the hello reference plugin and the testplugin
// double once for this test binary.
func buildPluginBins(t *testing.T) (hello, testp string) {
	t.Helper()
	pluginBinsOnce.Do(func() {
		dir, err := os.MkdirTemp("", "testorama-ingest-plugin-bins-")
		if err != nil {
			pluginBinsErr = err
			return
		}
		root, err := filepath.Abs(filepath.Join("..", ".."))
		if err != nil {
			pluginBinsErr = err
			return
		}
		helloBinPath = filepath.Join(dir, "hello")
		testpluginBin = filepath.Join(dir, "testplugin")
		for _, b := range []struct{ out, pkg string }{
			{helloBinPath, "./examples/plugins/hello"},
			{testpluginBin, "./internal/plugin/testplugin"},
		} {
			cmd := exec.Command("go", "build", "-o", b.out, b.pkg) //nolint:gosec // G204: the suite's own command, go build of this repository's plugin package into the test's temp dir: every argument a constant or the test's own path (fix-lint-gosec, R-LG-6)
			cmd.Dir = root
			if out, err := cmd.CombinedOutput(); err != nil {
				pluginBinsErr = fmt.Errorf("building %s: %w\n%s", b.pkg, err, out)
				return
			}
		}
	})
	if pluginBinsErr != nil {
		t.Fatalf("plugin binaries: %v", pluginBinsErr)
	}
	return helloBinPath, testpluginBin
}

// ingestTestPluginManifest is the testplugin manifest with a configurable
// fail policy (mirrors internal/plugin's host-test fixture, including
// the formats: declaration the 1.1.0 manifest law requires when the
// provider:results.format capability is declared; capabilities are the
// canonical registry spellings — the bare 1.0.0 names were dropped in
// alpha).
func ingestTestPluginManifest(fail string) string {
	return `
id: testorama.testplugin
name: Testplugin
version: 1.0.0
api: ">=1.0.0 <2.0.0"
entrypoint: ./testplugin
capabilities: [hook:results.transform, provider:results.format, provider:defects.template, hook:requests.gate]
formats: [testplugin.fmt]
transforms:
  - hook: transform_results
    fail: ` + fail + `
`
}

// startPluginHost boots a host over one plugin directory tree and waits
// for it to settle.
func startPluginHost(t *testing.T, root string, opts plugin.Options) *plugin.Host {
	t.Helper()
	h := plugin.NewHost(opts, nil, nil)
	t.Cleanup(func() { h.Stop(context.Background()) })
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("plugin Load: %v", err)
	}
	if err := h.Start(context.Background()); err != nil {
		t.Fatalf("plugin Start: %v", err)
	}
	return h
}

// TestPluginTransformActivationE2E: the hello plugin rides the real
// pipeline — batch in, labels augmented by the plugin, chain recorded on
// the testRun row, dispatcher counters clean.
func TestPluginTransformActivationE2E(t *testing.T) {
	hello, _ := buildPluginBins(t)
	root := t.TempDir()
	dir := filepath.Join(root, "hello")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile(filepath.Join("..", "..", "examples", "plugins", "hello", "plugin.yaml"))
	if err != nil {
		t.Fatalf("read hello manifest: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "plugin.yaml"), src, 0o600); err != nil { //nolint:gosec // G703: the test's own temp plugin dir (a child of t.TempDir()) joined with the constant plugin.yaml (fix-lint-gosec, R-LG-4)
		t.Fatal(err)
	}
	if raw, err := os.ReadFile(hello); err != nil { //nolint:gosec // G304: the test's own path: the plugin binary the suite built into its temp dir (fix-lint-gosec, R-LG-4)
		t.Fatal(err)
	} else if err := os.WriteFile(filepath.Join(dir, "hello"), raw, 0o755); err != nil { //nolint:gosec // G306: a test plugin's binary, written executable so the host the test starts can run it; G703: the test's own path, the plugin directory this test created under its temp root (fix-lint-gosec, R-LG-3, R-LG-4)
		t.Fatal(err)
	}

	h := startPluginHost(t, root, plugin.Options{Enabled: true, Dir: root})
	d := plugin.NewTransformDispatcher(h, plugin.TransformDispatcherOptions{}, nil)
	t.Cleanup(func() { _ = d.Stop(context.Background()) })

	s := newBareService(t)
	s.AttachPluginTransforms(d)

	res, aerr := s.IngestBatch(context.Background(), model.DefaultOrgID, BatchRequest{
		Project: "proj", ExternalRef: "ci#1", Files: []FileInput{{
			Name:    "login-result.json",
			Content: []byte(`{"historyId":"hist-e2e","name":"login","fullName":"Suite.login","status":"passed","labels":[{"name":"severity","value":"critical"}]}`),
		}},
	})
	if aerr != nil {
		t.Fatalf("IngestBatch: %d %s (%s)", aerr.Status, aerr.Message, aerr.Code)
	}
	_ = res

	// The plugin's label landed in test_labels alongside the parsed one.
	var n int
	label := struct{ name, value string }{}
	if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
		`SELECT COUNT(*), COALESCE(MAX(CASE WHEN name='plugin' THEN value END), '')
		 FROM test_labels`)).Scan(&n, &label.value); err != nil {
		t.Fatalf("labels query: %v", err)
	}
	if n != 2 || label.value != "testorama.hello" {
		t.Fatalf("labels: %d rows, plugin label = %q — want 2 rows with plugin=testorama.hello", n, label.value)
	}

	// The chain record names the plugin lane (spec 02: chain recorded).
	var chain string
	if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
		`SELECT transform_chain FROM testruns WHERE id = ?`), res.TestRunID).Scan(&chain); err != nil {
		t.Fatalf("chain query: %v", err)
	}
	want := `"kind":"plugin","id":"testorama.hello"`
	if !strings.Contains(chain, want) {
		t.Fatalf("transform_chain = %s, want it to contain %s", chain, want)
	}

	// No dead letters on the happy path.
	for _, st := range h.Statuses() {
		if st.Pending != 0 || st.Dropped != 0 {
			t.Fatalf("dispatcher accounting: pending %d dropped %d, want 0/0", st.Pending, st.Dropped)
		}
	}
}

// TestPluginSlowTransformDoesNotBlockIngest: a plugin that hangs on
// transform.apply (per-call budget 200 ms) cannot wedge the pipeline.
// Fail-open: every batch commits, each marked transform_skipped, no
// plugin labels; the breaker opens and later batches fail FAST.
func TestPluginSlowTransformDoesNotBlockIngest(t *testing.T) {
	_, testp := buildPluginBins(t)
	root := t.TempDir()
	dir := filepath.Join(root, "tp")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "plugin.yaml"),
		[]byte(ingestTestPluginManifest("fail-open")), 0o600); err != nil {
		t.Fatal(err)
	}
	if raw, err := os.ReadFile(testp); err != nil { //nolint:gosec // G304: the test's own path: the plugin binary the suite built into its temp dir (fix-lint-gosec, R-LG-4)
		t.Fatal(err)
	} else if err := os.WriteFile(filepath.Join(dir, "testplugin"), raw, 0o755); err != nil { //nolint:gosec // G306: a test plugin's binary, written executable so the host the test starts can run it; G703: the test's own path, the plugin directory this test created under its temp root (fix-lint-gosec, R-LG-3, R-LG-4)
		t.Fatal(err)
	}
	h := startPluginHost(t, root, plugin.Options{
		Enabled: true, Dir: root, Timeout: 200 * time.Millisecond,
		Plugins: map[string]plugin.PluginOptions{
			"testorama.testplugin": {
				Env:     map[string]string{"TESTPLUGIN_MODE": "hang"},
				Timeout: 200 * time.Millisecond,
			},
		},
	})
	d := plugin.NewTransformDispatcher(h, plugin.TransformDispatcherOptions{
		QueuePerPlugin: 1, MaxInFlight: 4, EnqueueTimeout: 50 * time.Millisecond,
	}, nil)
	t.Cleanup(func() { _ = d.Stop(context.Background()) })

	s := newBareService(t)
	s.AttachPluginTransforms(d)

	start := time.Now()
	for i := 0; i < 4; i++ {
		res, aerr := s.IngestBatch(context.Background(), model.DefaultOrgID, BatchRequest{
			Project: "proj", ExternalRef: "ci#slow", Files: []FileInput{{
				Name:    fmt.Sprintf("slow-%d-result.json", i),
				Content: []byte(fmt.Sprintf(`{"historyId":"hist-slow-%d","name":"slow case %d","fullName":"Suite.slow case","status":"passed"}`, i, i)),
			}},
		})
		if aerr != nil {
			t.Fatalf("batch %d failed: %d %s (%s) — a hung plugin must not fail a fail-open batch", i, aerr.Status, aerr.Message, aerr.Code)
		}
		_ = res
	}
	el := time.Since(start)
	// Three timed-out calls (≤ ~600 ms) open the breaker; the fourth is
	// immediate. Generous ceiling, hard bound: no hang.
	if el > 10*time.Second {
		t.Fatalf("4 batches against a hung plugin took %s — ingest is blocked", el)
	}

	// Batches 1–3 each timed out the plugin and were marked fail-open.
	// Batch 4 ran after the breaker opened: a disabled plugin exposes no
	// hooks (spec 07), so its chain was plugin-free from the start — no
	// skip flag, no hang, just a clean batch.
	var skipped, labels int
	if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
		`SELECT COALESCE(SUM(transform_skipped), 0) FROM upload_batches`)).Scan(&skipped); err != nil {
		t.Fatal(err)
	}
	if skipped != 3 {
		t.Fatalf("transform_skipped batches = %d, want 3 (fail-open marks every batch it attempted)", skipped)
	}
	if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
		`SELECT COUNT(*) FROM test_labels WHERE name = 'plugin'`)).Scan(&labels); err != nil {
		t.Fatal(err)
	}
	if labels != 0 {
		t.Fatalf("hung plugin somehow labeled %d results", labels)
	}
	// …and the plugin reached the breaker: the later batches were fast
	// because the circuit was open, not because the plugin recovered.
	waitUntilState(t, h, plugin.StateDisabled)
}

// TestPluginFailClosedRejectsBatch: the same hung plugin under a
// fail-closed manifest rejects the batch (409 transform-fail-closed),
// nothing indexed — per-plugin fail policy honored end to end.
func TestPluginFailClosedRejectsBatch(t *testing.T) {
	_, testp := buildPluginBins(t)
	root := t.TempDir()
	dir := filepath.Join(root, "tp")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "plugin.yaml"),
		[]byte(ingestTestPluginManifest("fail-closed")), 0o600); err != nil {
		t.Fatal(err)
	}
	if raw, err := os.ReadFile(testp); err != nil { //nolint:gosec // G304: the test's own path: the plugin binary the suite built into its temp dir (fix-lint-gosec, R-LG-4)
		t.Fatal(err)
	} else if err := os.WriteFile(filepath.Join(dir, "testplugin"), raw, 0o755); err != nil { //nolint:gosec // G306: a test plugin's binary, written executable so the host the test starts can run it; G703: the test's own path, the plugin directory this test created under its temp root (fix-lint-gosec, R-LG-3, R-LG-4)
		t.Fatal(err)
	}
	h := startPluginHost(t, root, plugin.Options{
		Enabled: true, Dir: root,
		Plugins: map[string]plugin.PluginOptions{
			"testorama.testplugin": {
				Env:     map[string]string{"TESTPLUGIN_MODE": "hang"},
				Timeout: 150 * time.Millisecond,
			},
		},
	})
	d := plugin.NewTransformDispatcher(h, plugin.TransformDispatcherOptions{}, nil)
	t.Cleanup(func() { _ = d.Stop(context.Background()) })

	s := newBareService(t)
	s.AttachPluginTransforms(d)

	start := time.Now()
	_, aerr := s.IngestBatch(context.Background(), model.DefaultOrgID, BatchRequest{
		Project: "proj", ExternalRef: "ci#closed", Files: []FileInput{{
			Name:    "closed-result.json",
			Content: []byte(`{"historyId":"hist-closed","name":"closed case","fullName":"Suite.closed case","status":"passed"}`),
		}},
	})
	if aerr == nil || aerr.Status != 409 || aerr.Code != "transform-fail-closed" {
		t.Fatalf("want 409 transform-fail-closed, got %+v", aerr)
	}
	if el := time.Since(start); el > 5*time.Second {
		t.Fatalf("fail-closed rejection took %s — must be bounded by the call budget", el)
	}
	// Nothing was indexed for the batch.
	var results int
	if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
		`SELECT COUNT(*) FROM test_results WHERE filename = 'closed-result.json'`)).Scan(&results); err != nil {
		t.Fatal(err)
	}
	if results != 0 {
		t.Fatalf("fail-closed batch indexed %d results — must reject as a unit", results)
	}
}

// TestPluginActivationZeroOverheadWithoutSource: no attached source (the
// default — plugins disabled) leaves the declared chain untouched and
// records no plugin lane. Also proves PluginTransforms(nil) is a no-op.
func TestPluginActivationZeroOverheadWithoutSource(t *testing.T) {
	if got := PluginTransforms(nil); got != nil {
		t.Fatalf("PluginTransforms(nil) = %v, want nil", got)
	}
	s := newBareService(t)
	if src := s.pluginSource(); src != nil {
		t.Fatal("no source attached — pluginSource must be nil")
	}
	if chain := s.batchChain(); len(chain) != len(s.opt.Transforms) {
		t.Fatalf("batchChain with no source changed the chain: %v", chain)
	}
	res, aerr := s.IngestBatch(context.Background(), model.DefaultOrgID, BatchRequest{
		Project: "proj", ExternalRef: "ci#plain", Files: []FileInput{{
			Name:    "plain-result.json",
			Content: []byte(`{"historyId":"hist-plain","name":"plain","fullName":"Suite.plain","status":"passed"}`),
		}},
	})
	if aerr != nil {
		t.Fatalf("IngestBatch: %v", aerr)
	}
	var chain string
	if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
		`SELECT transform_chain FROM testruns WHERE id = ?`), res.TestRunID).Scan(&chain); err != nil {
		t.Fatal(err)
	}
	if chain != "[]" {
		t.Fatalf("transform_chain = %s, want [] (no plugin lane)", chain)
	}
	_ = model.StatusPassed // model import pinned by the fixture shape above
}

func waitUntilState(t *testing.T, h *plugin.Host, want plugin.State) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		for _, st := range h.Statuses() {
			if st.State == want {
				return
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("plugin never reached state %s", want)
}

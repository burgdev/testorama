package importfmt

// pluginadapt_test.go — the plugin-format seam end to end (openspec:
// add-plugin-platform): REAL junit and OTR plugin processes spawned
// through the plugin host, attached into the importfmt registry, driven
// through Classify (detection order + confidence rules) and
// StreamFormat (claim-check convert → Emitter ingest).

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/plugin"
)

var (
	junitBin string
	otrBin   string
)

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "testorama-plugin-fmt-bins-")
	if err != nil {
		fmt.Fprintln(os.Stderr, "plugin build:", err)
		os.Exit(1)
	}
	defer os.RemoveAll(dir)
	here, _ := os.Getwd()
	root := filepath.Join(here, "..", "..")
	junitBin = filepath.Join(dir, "junit")
	otrBin = filepath.Join(dir, "otr")
	for _, b := range []struct{ out, pkg string }{
		{junitBin, "./plugins/junit"},
		{otrBin, "./plugins/otr"},
	} {
		cmd := exec.Command("go", "build", "-o", b.out, b.pkg) //nolint:gosec // G204: the suite's own build: go build of this repository's plugins (./plugins/junit and ./plugins/otr, constants) into the TestMain's temp dir; the binary and the argv are the test's own (fix-lint-gosec, R-LG-6)
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "GOCACHE="+os.TempDir()+"/go-cache-fmt")
		if out, err := cmd.CombinedOutput(); err != nil {
			fmt.Fprintf(os.Stderr, "building %s: %v\n%s", b.pkg, err, out)
			os.Exit(1)
		}
	}
	os.Exit(m.Run())
}

// startPluginHost boots a plugin host over generated plugin dirs.
// disable maps plugin ids to disabled.
func startPluginHost(t *testing.T, disable map[string]bool) *plugin.Host {
	t.Helper()
	root := t.TempDir()
	for _, p := range []struct{ id, name, bin string }{
		{"testorama.junit", "junit", junitBin},
		{"testorama.otr", "otr", otrBin},
	} {
		dir := filepath.Join(root, p.id)
		if err := os.MkdirAll(dir, 0o750); err != nil {
			t.Fatal(err)
		}
		// one manifest per plugin: the same shape, the formats line the plugin's own
		var manifest string
		if p.name == "junit" {
			manifest = fmt.Sprintf(`
id: %s
name: %s
version: 1.0.0
api: ">=1.0.0 <2.0.0"
entrypoint: ./%s
capabilities: [provider:results.format]
formats: [junit]
`, p.id, p.name, p.name)
		} else {
			manifest = fmt.Sprintf(`
id: %s
name: %s
version: 1.0.0
api: ">=1.0.0 <2.0.0"
entrypoint: ./%s
capabilities: [provider:results.format]
formats: [otr]
`, p.id, p.name, p.name)
		}
		if err := os.WriteFile(filepath.Join(dir, plugin.ManifestFile), []byte(manifest), 0o600); err != nil {
			t.Fatal(err)
		}
		raw, err := os.ReadFile(p.bin)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, p.name), raw, 0o755); err != nil { //nolint:gosec // G306: a plugin binary written 0755 so the plugin host the test starts can exec it; G703: the test's own temp plugin dir (root, a t.TempDir child) joined with the entry's constant name (fix-lint-gosec, R-LG-3, R-LG-4)
			t.Fatal(err)
		}
	}
	plugins := map[string]plugin.PluginOptions{}
	for id := range disable {
		off := false
		plugins[id] = plugin.PluginOptions{Enabled: &off}
	}
	h := plugin.NewHost(plugin.Options{Enabled: true, Dir: root, Plugins: plugins}, nil, nil)
	t.Cleanup(func() { h.Stop(context.Background()) })
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("plugin load: %v", err)
	}
	if err := h.Start(context.Background()); err != nil {
		t.Fatalf("plugin start: %v", err)
	}
	return h
}

const junitTree = `<?xml version="1.0"?>
<testsuites name="root" timestamp="2026-11-05T09:00:00Z">
  <testsuite name="core" timestamp="2026-11-05T09:00:00Z">
    <testcase name="first passes" classname="core.Tests" time="0.1"/>
    <testcase name="second fails" classname="core.Tests" time="0.2">
      <failure message="boom">stack</failure>
    </testcase>
  </testsuite>
</testsuites>`

const otrDoc = `<?xml version="1.0"?>
<h:execution xmlns:h="https://schemas.opentest4j.org/reporting/hierarchy/0.2.0" xmlns:c="https://schemas.opentest4j.org/reporting/core/0.2.0">
  <h:root name="engine" start="2026-11-05T10:00:00Z" duration="PT1S">
    <h:child name="otr test" start="2026-11-05T10:00:00Z" duration="PT0.5S">
      <c:result status="SUCCESSFUL"/>
    </h:child>
  </h:root>
</h:execution>`

// attachRegistry builds a registry with plugin formats attached.
func attachRegistry(t *testing.T, h *plugin.Host) *Registry {
	t.Helper()
	reg := NewRegistry()
	if err := AttachPluginFormats(context.Background(), reg, h, PluginFormatOptions{}); err != nil {
		t.Fatalf("attach: %v", err)
	}
	return reg
}

func TestPluginFormatJunitRoundTrip(t *testing.T) {
	h := startPluginHost(t, nil)
	reg := attachRegistry(t, h)
	if _, ok := reg.Get("junit"); !ok {
		t.Fatal("junit not registered")
	}

	src := t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "TEST-core.xml"), []byte(junitTree), 0o600); err != nil {
		t.Fatal(err)
	}
	loc, err := OpenLocal(src, Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer loc.Close()
	f, err := reg.Classify(context.Background(), loc)
	if err != nil {
		t.Fatalf("classify: %v", err)
	}
	if f.ID() != "junit" {
		t.Fatalf("classified as %s, want junit", f.ID())
	}

	var files []ingest.FileInput
	out, err := StreamFormat(context.Background(), f, loc, Options{}, StreamConfig{}, nil, func(_ context.Context, b *StreamBatch) error {
		files = append(files, b.Files...)
		return nil
	})
	if err != nil {
		t.Fatalf("stream: %v", err)
	}
	if out.Report.Results != 2 || out.Report.Format != "junit" {
		t.Fatalf("report wrong: %+v", out.Report)
	}
	results := 0
	for _, fi := range files {
		if !strings.HasSuffix(fi.Name, "-result.json") {
			continue
		}
		r, perr := ingest.ParseAllure2Result(fi.Name, fi.Content)
		if perr != nil {
			t.Fatalf("converted result not parseable by the batch lane: %v", perr)
		}
		if r.Name == "" || r.FullName == "" {
			t.Fatalf("result identity missing: %+v", r)
		}
		results++
	}
	if results != 2 {
		t.Fatalf("want 2 parsed results, got %d", results)
	}
}

func TestPluginFormatOtrRoundTrip(t *testing.T) {
	h := startPluginHost(t, nil)
	reg := attachRegistry(t, h)

	src := t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "report.otrxml"), []byte(otrDoc), 0o600); err != nil {
		t.Fatal(err)
	}
	loc, err := OpenLocal(src, Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer loc.Close()
	f, err := reg.Classify(context.Background(), loc)
	if err != nil {
		t.Fatalf("classify: %v", err)
	}
	if f.ID() != "otr" {
		t.Fatalf("classified as %s, want otr", f.ID())
	}
	var files []ingest.FileInput
	out, err := StreamFormat(context.Background(), f, loc, Options{}, StreamConfig{}, nil, func(_ context.Context, b *StreamBatch) error {
		files = append(files, b.Files...)
		return nil
	})
	if err != nil {
		t.Fatalf("stream: %v", err)
	}
	if out.Report.Results != 1 {
		t.Fatalf("report wrong: %+v", out.Report)
	}
	var sawResult bool
	for _, fi := range files {
		if strings.HasSuffix(fi.Name, "-result.json") {
			if _, perr := ingest.ParseAllure2Result(fi.Name, fi.Content); perr != nil {
				t.Fatalf("otr result not parseable: %v", perr)
			}
			sawResult = true
		}
	}
	if !sawResult {
		t.Fatal("no result files in the otr batch")
	}
}

func TestCoreFormatsWinBeforePlugins(t *testing.T) {
	// A local allure-results dir classifies as allure-results even with
	// plugins attached (detection order: core first — no plugin detect
	// ever runs, so no staging cost).
	h := startPluginHost(t, nil)
	reg := attachRegistry(t, h)
	src := t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "x-result.json"),
		[]byte(`{"name":"r","fullName":"r","status":"passed","uuid":"u1"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	loc, err := OpenLocal(src, Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer loc.Close()
	f, err := reg.Classify(context.Background(), loc)
	if err != nil {
		t.Fatalf("classify: %v", err)
	}
	if f.ID() != IDAllureResults {
		t.Fatalf("core order broken: classified as %s", f.ID())
	}
}

func TestPluginDownDistinctUnavailable(t *testing.T) {
	h := startPluginHost(t, map[string]bool{"testorama.junit": true, "testorama.otr": true})
	reg := attachRegistry(t, h)

	src := t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "TEST-core.xml"), []byte(junitTree), 0o600); err != nil {
		t.Fatal(err)
	}
	loc, err := OpenLocal(src, Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer loc.Close()
	_, err = reg.Classify(context.Background(), loc)
	if !errors.Is(err, plugin.ErrFormatUnavailable) {
		t.Fatalf("classify must abort with the distinct unavailable error, got %v", err)
	}
	var fe *plugin.FormatUnavailableError
	if !errors.As(err, &fe) || fe.PluginID == "" || fe.FormatID == "" {
		t.Fatalf("unavailable error fields wrong: %+v", fe)
	}
	// Forced --format path: known id, down provider → same distinct
	// error (never "unknown format", never fallthrough).
	f, ok := reg.Get("junit")
	if !ok {
		t.Fatal("junit must stay registered (down, not gone)")
	}
	_, err = f.Import(context.Background(), loc, Options{})
	if !errors.Is(err, plugin.ErrFormatUnavailable) {
		t.Fatalf("forced-format import on a down plugin: want unavailable, got %v", err)
	}
}

// startJunitOnlyHost boots a host with ONLY the junit plugin (the
// resume-semantics tests in stream_test drive it).
func startJunitOnlyHost(t *testing.T) *plugin.Host {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, "testorama.junit")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	manifest := `
id: testorama.junit
name: Testorama JUnit XML format
version: 1.0.0
api: ">=1.0.0 <2.0.0"
entrypoint: ./junit
capabilities: [provider:results.format]
formats: [junit]
`
	if err := os.WriteFile(filepath.Join(dir, plugin.ManifestFile), []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(junitBin) //nolint:gosec // G304: junitBin, the path of this suite's own binary built by TestMain into its temp dir, read back to seed the plugin dir (fix-lint-gosec, R-LG-4)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "junit"), raw, 0o755); err != nil { //nolint:gosec // G306: a plugin binary written 0755 so the plugin host the test starts can exec it; G703: the test's own temp plugin dir joined with the constant name junit (fix-lint-gosec, R-LG-3, R-LG-4)
		t.Fatal(err)
	}
	h := plugin.NewHost(plugin.Options{Enabled: true, Dir: root}, nil, nil)
	t.Cleanup(func() { h.Stop(context.Background()) })
	if err := h.Load(context.Background()); err != nil {
		t.Fatalf("plugin load: %v", err)
	}
	if err := h.Start(context.Background()); err != nil {
		t.Fatalf("plugin start: %v", err)
	}
	return h
}

// stubProvider stubs a plugin.FormatProvider for the pure rules tests.
type stubProvider struct {
	id     string
	conf   float64
	claims bool
	detErr error
}

func (s stubProvider) ID() string { return s.id }

func (s stubProvider) Describe(context.Context) ([]plugin.FormatDescriptor, error) {
	return nil, nil
}

func (s stubProvider) Detect(context.Context, string, string) (plugin.FormatDetectResult, error) {
	if s.detErr != nil {
		return plugin.FormatDetectResult{}, s.detErr
	}
	return plugin.FormatDetectResult{Detected: s.claims, Confidence: s.conf}, nil
}

func (s stubProvider) Convert(context.Context, string, string) (*plugin.ConvertOutcome, error) {
	return nil, errors.New("not implemented in stub")
}

// stubHost implements PluginHost with fixed registrations.
type stubHost struct {
	regs []plugin.FormatRegistration
}

func (s *stubHost) FormatRegistrations() []plugin.FormatRegistration { return s.regs }

func TestConfidenceTieIsError(t *testing.T) {
	host := &stubHost{regs: []plugin.FormatRegistration{
		{PluginID: "testorama.a", Descriptor: plugin.FormatDescriptor{ID: "fa", Priority: 10},
			State: plugin.StateRunning, Provider: stubProvider{id: "a", claims: true, conf: 0.9}},
		{PluginID: "testorama.b", Descriptor: plugin.FormatDescriptor{ID: "fb", Priority: 5},
			State: plugin.StateRunning, Provider: stubProvider{id: "b", claims: true, conf: 0.9}},
	}}
	reg := NewRegistry()
	if err := AttachPluginFormats(context.Background(), reg, host, PluginFormatOptions{}); err != nil {
		t.Fatal(err)
	}
	src := t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "x.bin"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	loc, err := OpenLocal(src, Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer loc.Close()
	_, err = reg.Classify(context.Background(), loc)
	var tie *ClassificationTieError
	if !errors.As(err, &tie) {
		t.Fatalf("want tie error, got %v", err)
	}
	if len(tie.Claims) != 2 {
		t.Fatalf("tie claims wrong: %v", tie.Claims)
	}
}

func TestHighestConfidenceWins(t *testing.T) {
	host := &stubHost{regs: []plugin.FormatRegistration{
		// Higher PRIORITY is asked first, but LOWER confidence loses.
		{PluginID: "testorama.a", Descriptor: plugin.FormatDescriptor{ID: "fa", Priority: 10},
			State: plugin.StateRunning, Provider: stubProvider{id: "a", claims: true, conf: 0.6}},
		{PluginID: "testorama.b", Descriptor: plugin.FormatDescriptor{ID: "fb", Priority: 5},
			State: plugin.StateRunning, Provider: stubProvider{id: "b", claims: true, conf: 0.95}},
	}}
	reg := NewRegistry()
	if err := AttachPluginFormats(context.Background(), reg, host, PluginFormatOptions{}); err != nil {
		t.Fatal(err)
	}
	src := t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "x.bin"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	loc, err := OpenLocal(src, Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer loc.Close()
	f, err := reg.Classify(context.Background(), loc)
	if err != nil {
		t.Fatalf("classify: %v", err)
	}
	if f.ID() != "fb" {
		t.Fatalf("confidence must win over priority order: got %s", f.ID())
	}
}

// TestClassifyIsolatesConcurrentStages is the review-round race
// regression: the classify-bound staging must be PER CALL. Two
// concurrent classify+stream flows (two sources) through ONE registry
// may never see each other's stage — before the per-call boundFormat
// the shared adapter's stage field was last-writer-wins, silently
// converting source A's import against source B's staged copy (a
// cross-project mix-up). Run under -race (just testf) the old shape
// also data-races outright.
func TestClassifyIsolatesConcurrentStages(t *testing.T) {
	h := startJunitOnlyHost(t)
	reg := NewRegistry()
	if err := AttachPluginFormats(context.Background(), reg, h, PluginFormatOptions{}); err != nil {
		t.Fatal(err)
	}
	// Two sources, distinguishable by content: one result each, with
	// DIFFERENT names so a mix-up is observable in the landed batch.
	newSrc := func(marker string) string {
		dir := t.TempDir()
		xml := fmt.Sprintf(`<?xml version="1.0"?>
<testsuites name="root">
  <testsuite name="s">
    <testcase name="%s" classname="c" time="0.1"/>
  </testsuite>
</testsuites>`, marker)
		if err := os.WriteFile(filepath.Join(dir, "TEST-s.xml"), []byte(xml), 0o600); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	const runs = 4
	var wg sync.WaitGroup
	errs := make(chan error, runs*2)
	for i := 0; i < runs; i++ {
		for _, marker := range []string{"alpha-case", "beta-case"} {
			wg.Add(1)
			go func(marker string) {
				defer wg.Done()
				loc, oerr := OpenLocal(newSrc(marker), Options{})
				if oerr != nil {
					errs <- oerr
					return
				}
				defer loc.Close()
				f, cerr := reg.Classify(context.Background(), loc)
				if cerr != nil {
					errs <- cerr
					return
				}
				var names []string
				_, serr := StreamFormat(context.Background(), f, loc, Options{}, StreamConfig{}, nil, func(_ context.Context, b *StreamBatch) error {
					for _, fi := range b.Files {
						if strings.HasSuffix(fi.Name, "-result.json") {
							r, perr := ingest.ParseAllure2Result(fi.Name, fi.Content)
							if perr != nil {
								errs <- perr
								return nil
							}
							names = append(names, r.Name)
						}
					}
					return nil
				})
				if serr != nil {
					errs <- serr
					return
				}
				if len(names) != 1 || names[0] != marker {
					errs <- fmt.Errorf("import of %s landed %v (stage cross-talk)", marker, names)
				}
			}(marker)
		}
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
}

// TestClassifyReleasesStageOnEveryNonWinnerPath pins the staging
// lifecycle: no-claim, tie and down-plugin paths must not leak the
// staged temp dir (the winner path releases inside the import). A
// local-dir source releases nothing (no copy), so this drives a ZIP
// archive location — always staged to a temp dir.
func TestClassifyReleasesStageOnEveryNonWinnerPath(t *testing.T) {
	// A zip whose only entry nothing claims (junit probe: not XML).
	zipURL := func(t *testing.T) *Location {
		t.Helper()
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		w, err := zw.Create("notes.txt")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte("not a format")); err != nil {
			t.Fatal(err)
		}
		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/zip")
			_, _ = w.Write(buf.Bytes())
		}))
		t.Cleanup(srv.Close)
		loc, err := OpenLocation(context.Background(), srv.URL+"/report.zip", Options{})
		if err != nil {
			t.Fatal(err)
		}
		if loc.Kind != KindArchive {
			t.Fatalf("location kind %s, want archive", loc.Kind)
		}
		t.Cleanup(func() { _ = loc.Close() }) // the test's own location released at cleanup: a read-side close
		return loc
	}
	stagedDirs := func(t *testing.T) int {
		t.Helper()
		ents, err := os.ReadDir(os.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for _, e := range ents {
			if strings.HasPrefix(e.Name(), "testorama-plugin-stage-") {
				n++
			}
		}
		return n
	}
	t.Run("no claim", func(t *testing.T) {
		// A live junit plugin that simply does not claim the zip's lone
		// text file.
		h := startJunitOnlyHost(t)
		reg := NewRegistry()
		if err := AttachPluginFormats(context.Background(), reg, h, PluginFormatOptions{}); err != nil {
			t.Fatal(err)
		}
		before := stagedDirs(t)
		if _, err := reg.Classify(context.Background(), zipURL(t)); err == nil {
			t.Fatal("no-claim classify must error")
		}
		if after := stagedDirs(t); after != before {
			t.Fatalf("no-claim path leaked a staged dir (%d → %d)", before, after)
		}
	})
	t.Run("tie", func(t *testing.T) {
		host := &stubHost{regs: []plugin.FormatRegistration{
			{PluginID: "testorama.a", Descriptor: plugin.FormatDescriptor{ID: "fa"},
				State: plugin.StateRunning, Provider: stubProvider{id: "a", claims: true, conf: 0.9}},
			{PluginID: "testorama.b", Descriptor: plugin.FormatDescriptor{ID: "fb"},
				State: plugin.StateRunning, Provider: stubProvider{id: "b", claims: true, conf: 0.9}},
		}}
		reg := NewRegistry()
		if err := AttachPluginFormats(context.Background(), reg, host, PluginFormatOptions{}); err != nil {
			t.Fatal(err)
		}
		before := stagedDirs(t)
		if _, err := reg.Classify(context.Background(), zipURL(t)); err == nil {
			t.Fatal("tie classify must error")
		}
		if after := stagedDirs(t); after != before {
			t.Fatalf("tie path leaked a staged dir (%d → %d)", before, after)
		}
	})
	t.Run("down plugin", func(t *testing.T) {
		h := startPluginHost(t, map[string]bool{"testorama.junit": true, "testorama.otr": true})
		reg := NewRegistry()
		if err := AttachPluginFormats(context.Background(), reg, h, PluginFormatOptions{}); err != nil {
			t.Fatal(err)
		}
		before := stagedDirs(t)
		if _, err := reg.Classify(context.Background(), zipURL(t)); !errors.Is(err, plugin.ErrFormatUnavailable) {
			t.Fatalf("down-plugin classify must abort with the unavailable error, got %v", err)
		}
		if after := stagedDirs(t); after != before {
			t.Fatalf("down-plugin path leaked a staged dir (%d → %d)", before, after)
		}
	})
}

func TestDetectionFailureAbortsNoSilentSkip(t *testing.T) {
	host := &stubHost{regs: []plugin.FormatRegistration{
		{PluginID: "testorama.a", Descriptor: plugin.FormatDescriptor{ID: "fa", Priority: 10},
			State: plugin.StateRunning, Provider: stubProvider{id: "a", detErr: errors.New("wire died")}},
		{PluginID: "testorama.b", Descriptor: plugin.FormatDescriptor{ID: "fb", Priority: 5},
			State: plugin.StateRunning, Provider: stubProvider{id: "b", claims: true, conf: 0.9}},
	}}
	reg := NewRegistry()
	if err := AttachPluginFormats(context.Background(), reg, host, PluginFormatOptions{}); err != nil {
		t.Fatal(err)
	}
	src := t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "x.bin"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	loc, err := OpenLocal(src, Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer loc.Close()
	// A DETECTION FAILURE aborts classification — never a silent skip
	// of the failing plugin, never silent fallthrough to fb.
	if _, err := reg.Classify(context.Background(), loc); err == nil || !strings.Contains(err.Error(), "wire died") {
		t.Fatalf("detection failure must abort: %v", err)
	}
}

package plugin

// compat_test.go — the compat gate (openspec: add-plugin-platform,
// tasks 8/14): the protocol runs BOTH directions against the previous
// minor, and every assertion drives a REAL process (stub replay of
// recorded bytes or the current testplugin) — never an in-test
// reimplementation of the host's acceptance logic.
//
//   - previous-minor PLUGIN against the current host: a stub process
//     answering with RECORDED 1.0.0 fixture bytes (initialize
//     exact-echo, importFormats.list registration, canonical
//     capability names, no apiRange awareness) driven through the real
//     Host.
//   - previous-minor HOST against the current plugins: raw stdio
//     frames shaped exactly like a 1.0.0 host's (no apiRange field,
//     api 1.0.0) driven into the current testplugin — the answer must
//     be the 1.0.0 exact echo.
//   - negotiation refusals: the REAL handshake (real Host + real
//     testplugin answering outside both ranges) must fail naming both
//     sides; the highest-common success is pinned by the current-frame
//     test.
//   - wire tolerance both ways: unknown fields in a newer plugin's
//     responses are ignored; unknown capabilities in the handshake are
//     a warning (real handshake), in the manifest a load refusal.

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// --- fixtures: the previous-minor (1.0.0) wire, verbatim ------------------------

// fixtureInitializeResult100 is a RECORDED 1.0.0-era initialize result
// (a real plugin's bytes from before 1.1.0 existed): exact-echo api,
// canonical capability names (the alpha law erased the pre-grammar
// bare vocabulary — these stand-in bytes speak the registry spelling),
// no extra fields. A current host MUST accept this plugin and
// negotiate 1.0.0.
const fixtureInitializeResult100 = `{"plugin":{"id":"testorama.testplugin","name":"Testplugin","version":"1.0.0"},"api":"1.0.0","capabilities":["hook:results.transform","provider:results.format","provider:defects.template","hook:requests.gate"]}`

// fixtureImportFormatsList100 is the recorded 1.0.0 registration
// answer (id/name only — the deprecated shape the adapter still
// consumes for one cycle).
const fixtureImportFormatsList100 = `{"formats":[{"id":"testplugin.fmt","name":"Testplugin format"}]}`

// fixtureInitializeParams100 is a RECORDED 1.0.0-era host's initialize
// params: no apiRange field (it did not exist). Current plugins MUST
// tolerate its absence and answer the 1.0.0 law (exact echo).
const fixtureInitializeParams100 = `{"host":{"name":"testorama","version":"0.9.0"},"api":"1.0.0","capabilities":["hook:results.transform","provider:results.format","provider:defects.template","hook:requests.gate"]}`

// decodeInto unmarshals a fixture into a wire type — the fixtures stay
// honest (they must parse as the shapes they claim to be).
func decodeInto(t *testing.T, raw string, v any) {
	t.Helper()
	if err := json.Unmarshal([]byte(raw), v); err != nil {
		t.Fatalf("fixture does not parse as its shape: %v", err)
	}
}

func TestCompatFixturesParseAsShapes(t *testing.T) {
	var res InitializeResult
	decodeInto(t, fixtureInitializeResult100, &res)
	if res.API != "1.0.0" || res.Plugin.ID != "testorama.testplugin" {
		t.Fatalf("1.0.0 initialize fixture wrong: %+v", res)
	}
	var params InitializeParams
	decodeInto(t, fixtureInitializeParams100, &params)
	if params.APIRange != "" {
		t.Fatalf("1.0.0 params fixture must not carry apiRange")
	}
	var formats importFormatsResult
	decodeInto(t, fixtureImportFormatsList100, &formats)
	if len(formats.Formats) != 1 || formats.Formats[0].ID != "testplugin.fmt" {
		t.Fatalf("1.0.0 formats fixture wrong: %+v", formats)
	}
}

// stub100Script writes a minimal POSIX-shell plugin that answers
// initialize and importFormats.list with the RECORDED 1.0.0 fixture
// bytes — the previous-minor PLUGIN stand-in. The result bodies are
// the captured bytes; only the JSON-RPC envelope (request-id echo) is
// live mechanics, exactly as the recorded plugin behaved.
func stub100Script(t *testing.T) string {
	t.Helper()
	script := "#!/bin/sh\n" +
		"# Recorded 1.0.0-era plugin double (compat fixture replay).\n" +
		"while IFS= read -r line; do\n" +
		"  case \"$line\" in\n" +
		"    *'\"method\":\"initialize\"'*)\n" +
		"      id=$(printf '%s' \"$line\" | sed -n 's/.*\"id\":\\([0-9][0-9]*\\).*/\\1/p')\n" +
		"      printf '{\"jsonrpc\":\"2.0\",\"id\":%s,\"result\":%s}\\n' \"$id\" '" + fixtureInitializeResult100 + "'\n" +
		"      ;;\n" +
		"    *'\"method\":\"importFormats.list\"'*)\n" +
		"      id=$(printf '%s' \"$line\" | sed -n 's/.*\"id\":\\([0-9][0-9]*\\).*/\\1/p')\n" +
		"      printf '{\"jsonrpc\":\"2.0\",\"id\":%s,\"result\":%s}\\n' \"$id\" '" + fixtureImportFormatsList100 + "'\n" +
		"      ;;\n" +
		"    *'\"method\":\"shutdown\"'*)\n" +
		"      exit 0\n" +
		"      ;;\n" +
		"  esac\n" +
		"done\n"
	dir := t.TempDir()
	path := filepath.Join(dir, "stub100")
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil { //nolint:gosec // G306: a test stub script, written executable so the host under test can run it; the test's own temp dir (fix-lint-gosec, R-LG-3)
		t.Fatal(err)
	}
	return path
}

// startCompatHost boots a REAL host over one plugin dir (manifest +
// entrypoint) and returns it after Start settled (err carries start
// refusals for the negative cases).
func startCompatHost(t *testing.T, manifest, entry string) (*Host, error) {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, "testorama.testplugin")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ManifestFile), []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := copyFile(entry, filepath.Join(dir, "testplugin")); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Join(dir, "testplugin"), 0o755); err != nil { //nolint:gosec // G302: a test plugin's binary, made executable so the host the test starts can run it (fix-lint-gosec, R-LG-3)
		t.Fatal(err)
	}
	h := NewHost(Options{Enabled: true, Dir: root}, nil, nil)
	t.Cleanup(func() { h.Stop(context.Background()) })
	if err := h.Load(context.Background()); err != nil {
		return h, err
	}
	return h, h.Start(context.Background())
}

// TestPreviousMinorPluginAgainstCurrentHost drives the RECORDED 1.0.0
// bytes (the stub above) through the current Host: handshake must
// accept, negotiated version must be 1.0.0, registration must ride the
// deprecated importFormats.list adapter. The bytes, not a current
// binary's retro mode, are the oracle here.
func TestPreviousMinorPluginAgainstCurrentHost(t *testing.T) {
	if runtimeGOOS() == "windows" {
		t.Skip("sh stub: unix only")
	}
	// The manifest a 1.0.0-era plugin shipped: canonical capability
	// names (the only vocabulary under the alpha law), a 1.0.0-only
	// api range (apiRange awareness did not exist).
	manifest := `
id: testorama.testplugin
name: Testplugin
version: 1.0.0
api: "=1.0.0"
entrypoint: ./testplugin
capabilities: [provider:results.format]
`
	h, err := startCompatHost(t, manifest, stub100Script(t))
	if err != nil {
		t.Fatalf("current host refused a recorded 1.0.0 plugin: %v", err)
	}
	p := h.find("testorama.testplugin")
	if got := p.negotiatedAPI(); got != "1.0.0" {
		t.Fatalf("negotiated %q, want 1.0.0", got)
	}
	regs := h.FormatRegistrations()
	if len(regs) != 1 || regs[0].Descriptor.ID != "testplugin.fmt" || regs[0].Descriptor.Name != "Testplugin format" {
		t.Fatalf("1.0.0 registration shape wrong: %+v", regs)
	}
	if regs[0].State != StateRunning || regs[0].Provider == nil {
		t.Fatalf("1.0.0 plugin should be running: %+v", regs[0])
	}
}

// compatEnvHost boots a real host over the CURRENT testplugin with the
// given TESTPLUGIN_* environment knobs.
func compatEnvHost(t *testing.T, manifest string, env map[string]string) (*Host, error) {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, "testorama.testplugin")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ManifestFile), []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := copyFile(testPluginBin, filepath.Join(dir, "testplugin")); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Join(dir, "testplugin"), 0o755); err != nil { //nolint:gosec // G302: a test plugin's binary, made executable so the host the test starts can run it (fix-lint-gosec, R-LG-3)
		t.Fatal(err)
	}
	h := NewHost(Options{Enabled: true, Dir: root,
		Plugins: map[string]PluginOptions{"testorama.testplugin": {Env: env}}}, nil, nil)
	t.Cleanup(func() { h.Stop(context.Background()) })
	if err := h.Load(context.Background()); err != nil {
		return h, err
	}
	return h, h.Start(context.Background())
}

const compatManifest = `
id: testorama.testplugin
name: Testplugin
version: 1.0.0
api: ">=1.0.0 <2.0.0"
entrypoint: ./testplugin
capabilities: [provider:results.format]
formats: [testplugin.fmt]
`

// TestHandshakeOutsideRangeRefused drives the REAL handshake (current
// Host + current testplugin answering manipulated versions) for the
// refusal cases: an answer above the host's range and an answer below
// the manifest's floor both fail Start with an IncompatibleError
// naming BOTH sides — the acceptance logic is the shipped one, not an
// inline reimplementation.
func TestHandshakeOutsideRangeRefused(t *testing.T) {
	t.Run("plugin answers above host range", func(t *testing.T) {
		h, err := compatEnvHost(t, compatManifest, map[string]string{"TESTPLUGIN_MODE": "wrongapi"})
		if err == nil {
			h.Stop(context.Background())
			t.Fatal("handshake above the host range must be refused")
		}
		var inc *IncompatibleError
		if !errors.As(err, &inc) {
			t.Fatalf("want IncompatibleError, got %v", err)
		}
		if inc.PluginID != "testorama.testplugin" || inc.HostAPI != PluginAPI || inc.HostRange != PluginAPIRange {
			t.Fatalf("refusal must name both sides: %+v", inc)
		}
		if !strings.Contains(err.Error(), PluginAPI) || !strings.Contains(err.Error(), "2.0.0") {
			t.Fatalf("refusal message must name host api and the plugin's answer: %v", err)
		}
	})
	t.Run("plugin answers below manifest floor", func(t *testing.T) {
		// The manifest demands 1.1.0+; the plugin (default mode) answers
		// 1.0.0 — outside the manifest's own range: refusal.
		floor := strings.Replace(compatManifest, `">=1.0.0 <2.0.0"`, `">=1.1.0 <2.0.0"`, 1)
		h, err := compatEnvHost(t, floor, nil)
		if err == nil {
			h.Stop(context.Background())
			t.Fatal("handshake below the manifest floor must be refused")
		}
		var inc *IncompatibleError
		if !errors.As(err, &inc) {
			t.Fatalf("want IncompatibleError, got %v", err)
		}
		if inc.GotVersion != "1.0.0" || inc.PluginRange != ">=1.1.0 <2.0.0" {
			t.Fatalf("refusal fields wrong: %+v", inc)
		}
	})
	t.Run("highest common version accepted", func(t *testing.T) {
		// Wide manifest + a plugin implementing 1.1.0: the negotiated
		// version is the highest COMMON one, and registration rides the
		// 1.1.0 surface (format.describe).
		h, err := compatEnvHost(t, compatManifest, map[string]string{
			"TESTPLUGIN_API": "1.1.0", "TESTPLUGIN_FORMATS": "1"})
		if err != nil {
			t.Fatalf("highest-common negotiation must start: %v", err)
		}
		if got := h.find("testorama.testplugin").negotiatedAPI(); got != "1.1.0" {
			t.Fatalf("negotiated %q, want 1.1.0", got)
		}
		regs := h.FormatRegistrations()
		if len(regs) != 1 || regs[0].Descriptor.Priority != 50 {
			t.Fatalf("1.1.0 registration should carry descriptors: %+v", regs)
		}
	})
}

// TestPreviousMinorHostAgainstCurrentPlugin drives RAW 1.0.0-shaped
// host frames (no apiRange) into the current testplugin: the answer
// must be the 1.0.0 exact echo, and the plugin must keep serving.
func TestPreviousMinorHostAgainstCurrentPlugin(t *testing.T) {
	if testing.Short() {
		t.Skip("subprocess")
	}
	cmd := spawnRaw(t, testPluginBin, nil)
	defer cmd.close()

	// initialize exactly as a 1.0.0 host sent it (the fixture above).
	var params map[string]any
	decodeInto(t, fixtureInitializeParams100, &params)
	cmd.send(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": params})
	resp := cmd.recv(t, 1)
	if resp.Error != nil {
		t.Fatalf("initialize failed: %v", resp.Error)
	}
	var res InitializeResult
	decodeInto(t, string(resp.Result), &res)
	if res.API != "1.0.0" {
		t.Fatalf("previous-minor host got api %q, want the 1.0.0 exact echo", res.API)
	}
	// The deprecated registration round-trip still works over 1.0.0.
	cmd.send(map[string]any{"jsonrpc": "2.0", "id": 2, "method": "importFormats.list", "params": map[string]any{}})
	resp = cmd.recv(t, 2)
	if resp.Error != nil {
		t.Fatalf("importFormats.list failed: %v", resp.Error)
	}
	var formats importFormatsResult
	decodeInto(t, string(resp.Result), &formats)
	if len(formats.Formats) != 1 {
		t.Fatalf("formats shape wrong: %+v", formats)
	}
}

// TestCurrentHostFrameAgainstCurrentPlugin pins the CURRENT frame
// shape (apiRange present): the plugin answers within both ranges —
// the highest-common-version rule.
func TestCurrentHostFrameAgainstCurrentPlugin(t *testing.T) {
	if testing.Short() {
		t.Skip("subprocess")
	}
	cmd := spawnRaw(t, testPluginBin, map[string]string{"TESTPLUGIN_API": "1.1.0"})
	defer cmd.close()
	cmd.send(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": InitializeParams{
		Host: HostInfo{Name: "testorama", Version: "test"},
		API:  PluginAPI, Capabilities: []string{CapResultsFormat}, APIRange: PluginAPIRange,
	}})
	resp := cmd.recv(t, 1)
	var res InitializeResult
	decodeInto(t, string(resp.Result), &res)
	// With apiRange present the plugin answers the highest version it
	// implements inside both ranges: 1.1.0.
	if res.API != "1.1.0" {
		t.Fatalf("answer %q, want the highest common 1.1.0", res.API)
	}
	// And an apiRange-aware answer BELOW the host range is still the
	// 1.0.0 exact echo when the host proposes 1.0.0 (previous-minor
	// host against current plugin, current binary, raw frame).
	cmd2 := spawnRaw(t, testPluginBin, map[string]string{"TESTPLUGIN_API": "1.1.0"})
	defer cmd2.close()
	cmd2.send(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": InitializeParams{
		Host: HostInfo{Name: "testorama", Version: "0.9.0"},
		API:  "1.0.0", Capabilities: []string{CapResultsFormat},
	}})
	resp2 := cmd2.recv(t, 1)
	decodeInto(t, string(resp2.Result), &res)
	if res.API != "1.0.0" {
		t.Fatalf("1.0.0-proposing host got %q, want the 1.0.0 exact echo", res.API)
	}
}

// TestWireToleranceUnknownFields: a newer plugin's responses carry
// unknown fields — the host ignores them (Go's decoder default, but
// this is CONTRACT, pinned here).
func TestWireToleranceUnknownFields(t *testing.T) {
	var res InitializeResult
	raw := `{"plugin":{"id":"p","name":"P","version":"1.0.0","futureField":{"x":1}},"api":"1.1.0","capabilities":["observer:events"],"anotherNewField":true}`
	if err := json.Unmarshal([]byte(raw), &res); err != nil {
		t.Fatalf("unknown fields must be tolerated: %v", err)
	}
	if res.Plugin.ID != "p" || res.API != "1.1.0" {
		t.Fatalf("decode wrong: %+v", res)
	}
	var hr HealthResult
	if err := json.Unmarshal([]byte(`{"status":"ok","detail":"","brandNew":123}`), &hr); err != nil {
		t.Fatalf("health tolerance: %v", err)
	}
}

// TestHandshakeToleratesExtraCapabilities: an unknown capability in
// the HANDSHAKE is a warning (tolerated) — driven through the REAL
// handshake: the testplugin reports extras beyond its manifest
// declaration and the host still reaches running. The manifest stays
// strict — the same unknown name fails at load.
func TestHandshakeToleratesExtraCapabilities(t *testing.T) {
	h, err := compatEnvHost(t, compatManifest, map[string]string{
		"TESTPLUGIN_EXTRA_CAPS": "provider:future.thing,observer:events",
	})
	if err != nil {
		t.Fatalf("handshake with extra capabilities must be tolerated: %v", err)
	}
	p := h.find("testorama.testplugin")
	if st := p.curState(); st != StateRunning {
		t.Fatalf("plugin with extra handshake caps should run, state %s", st)
	}
	if got := p.negotiatedAPI(); got != "1.0.0" {
		t.Fatalf("negotiated %q, want 1.0.0", got)
	}
	// Manifest side: unknown capability names are load refusals.
	m := `id: testorama.x
name: X
version: 1.0.0
api: ">=1.0.0 <2.0.0"
entrypoint: ./x
capabilities: [provider:future.thing]
`
	mdir := t.TempDir()
	if err := os.WriteFile(filepath.Join(mdir, ManifestFile), []byte(m), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadManifest(mdir); err == nil {
		t.Fatal("manifest with grammar-shaped unknown capability must be refused")
	} else if !strings.Contains(err.Error(), "registry") {
		t.Fatalf("refusal should name the registry: %v", err)
	}
}

// --- raw stdio driver -----------------------------------------------------------

type rawProc struct {
	in  *os.File
	out *os.File
	sc  *bufio.Scanner
}

// spawnRaw starts one plugin binary speaking raw stdio. extra env
// entries join TESTORAMA_PLUGIN_ID (the identity the process reports).
func spawnRaw(t *testing.T, bin string, extraEnv map[string]string) *rawProc {
	t.Helper()
	stdinR, stdinW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdoutR, stdoutW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	atr := os.Getenv("TESTORAMA_PLUGIN_ID")
	if atr == "" {
		atr = "testorama.testplugin"
	}
	env := []string{"TESTORAMA_PLUGIN_ID=" + atr}
	for k, v := range extraEnv {
		env = append(env, k+"="+v)
	}
	procAttr := &os.ProcAttr{Files: []*os.File{stdinR, stdoutW, os.Stderr}, Env: env}
	p, err := os.StartProcess(bin, []string{bin}, procAttr)
	if err != nil {
		t.Fatal(err)
	}
	rp := &rawProc{in: stdinW, out: stdoutR, sc: bufio.NewScanner(stdoutR)}
	rp.sc.Buffer(make([]byte, 0, 256<<10), 64<<20)
	t.Cleanup(func() {
		_ = p.Kill()
		_, _ = p.Wait()
	})
	return rp
}

func (r *rawProc) close() {
	_ = r.in.Close()
	_ = r.out.Close()
}

func (r *rawProc) send(frame any) {
	raw, _ := json.Marshal(frame)
	_, _ = r.in.Write(append(raw, '\n'))
}

type rawFrame struct {
	ID     int64           `json:"id"`
	Result json.RawMessage `json:"result"`
	Error  *rpcError       `json:"error"`
}

func (r *rawProc) recv(t *testing.T, id int64) rawFrame {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if !r.sc.Scan() {
			t.Fatal("plugin closed stdout")
		}
		line := strings.TrimSpace(r.sc.Text())
		if line == "" {
			continue
		}
		var f rawFrame
		if err := json.Unmarshal([]byte(line), &f); err != nil {
			t.Fatalf("unreadable frame %q: %v", line, err)
		}
		if f.ID == id {
			return f
		}
	}
	t.Fatalf("no response for id %d", id)
	return rawFrame{}
}

// runtimeGOOS isolates the one runtime dependency (the sh stub skips
// on Windows; the Go-binary paths are portable).
func runtimeGOOS() string {
	if out, err := exec.Command("go", "env", "GOOS").Output(); err == nil {
		return strings.TrimSpace(string(out))
	}
	return "unknown"
}

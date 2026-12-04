package plugin

// compat_test.go — the compat gate (openspec: add-plugin-platform,
// tasks 8/14): the protocol runs BOTH directions against the previous
// minor, and every assertion drives a REAL process (stub replay of
// recorded bytes or the current testplugin) — never an in-test
// reimplementation of the host's acceptance logic.
//
//   - previous-minor PLUGIN against the current host: a stub process
//     answering with RECORDED 1.0.0 fixture bytes (initialize
//     exact-echo, canonical capability names, no apiRange awareness)
//     driven through the real Host. Since plugin API 1.3.0 the recorded
//     1.0.0 plugin carries NO format capability: the 1.0.x format
//     registration adapter is gone (add-plugin-supplied-rules, R-R2),
//     and a 1.0.0 FORMAT plugin is refused at spawn with the removal
//     named — the refusal is this file's TestImportFormatsListRemovedAt130.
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
// no extra fields, and NO format capability: a 1.0.0 plugin the current
// host MUST keep loading and negotiating 1.0.0.
const fixtureInitializeResult100 = `{"plugin":{"id":"testorama.testplugin","name":"Testplugin","version":"1.0.0"},"api":"1.0.0","capabilities":["hook:results.transform","provider:defects.template","hook:requests.gate"]}`

// fixtureInitializeResult100Format is the recorded answer of a 1.0.0-era
// FORMAT plugin (provider:results.format declared): since plugin API
// 1.3.0 the host REFUSES it at spawn — the 1.0.x id/name registration
// call it needs is gone with the host's one-cycle adapter for it
// (TestImportFormatsListRemovedAt130).
const fixtureInitializeResult100Format = `{"plugin":{"id":"testorama.testplugin","name":"Testplugin","version":"1.0.0"},"api":"1.0.0","capabilities":["hook:results.transform","provider:results.format","provider:defects.template","hook:requests.gate"]}`

// fixtureImportFormatsList100 is the recorded 1.0.0 registration answer
// (id/name only — the deprecated shape the removed adapter consumed).
// The stub still answers the method with it, so the removal's oracle is
// exact: the host never ASKS (the stub's request log), and an adapter
// restored by a mutant would load the plugin and turn the test red.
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
	for _, c := range res.Capabilities {
		if c == CapResultsFormat {
			t.Fatal("the standing 1.0.0 fixture must not declare the format capability (a 1.0.0 format plugin is refused since 1.3.0)")
		}
	}
	decodeInto(t, fixtureInitializeResult100Format, &res)
	if res.API != "1.0.0" || !containsStr(res.Capabilities, CapResultsFormat) {
		t.Fatalf("1.0.0 format initialize fixture wrong: %+v", res)
	}
	var params InitializeParams
	decodeInto(t, fixtureInitializeParams100, &params)
	if params.APIRange != "" {
		t.Fatalf("1.0.0 params fixture must not carry apiRange")
	}
	var formats formatDescribeResult
	decodeInto(t, fixtureImportFormatsList100, &formats)
	if len(formats.Formats) != 1 || formats.Formats[0].ID != "testplugin.fmt" {
		t.Fatalf("1.0.0 formats fixture wrong: %+v", formats)
	}
}

// stub100Script writes a minimal POSIX-shell plugin that answers
// initialize (with the RECORDED 1.0.0 fixture bytes it is given) and the
// deprecated importFormats.list (the recorded registration answer) — the
// previous-minor plugin stand-in. The result bodies are the captured
// bytes; only the JSON-RPC envelope (request-id echo) is live mechanics,
// exactly as the recorded plugin behaved. Every request line is appended
// to the returned log: the oracle of which methods the host actually
// SENT (the removal's "importFormats.list is never called").
func stub100Script(t *testing.T, initializeResult string) (entry, requestLog string) {
	t.Helper()
	log := filepath.Join(t.TempDir(), "requests.log")
	script := "#!/bin/sh\n" +
		"# Recorded 1.0.0-era plugin double (compat fixture replay).\n" +
		"LOG='" + log + "'\n" +
		"while IFS= read -r line; do\n" +
		"  printf '%s\\n' \"$line\" >> \"$LOG\"\n" +
		"  case \"$line\" in\n" +
		"    *'\"method\":\"initialize\"'*)\n" +
		"      id=$(printf '%s' \"$line\" | sed -n 's/.*\"id\":\\([0-9][0-9]*\\).*/\\1/p')\n" +
		"      printf '{\"jsonrpc\":\"2.0\",\"id\":%s,\"result\":%s}\\n' \"$id\" '" + initializeResult + "'\n" +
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
	return path, log
}

// recordedMethods reads a stub's request log: one JSON-RPC line per
// request, reduced to its method names.
func recordedMethods(t *testing.T, log string) []string {
	t.Helper()
	//nolint:gosec // the stub's request log is a fixture path this test created under t.TempDir() (the test only reads it back)
	raw, err := os.ReadFile(log)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		t.Fatal(err)
	}
	var out []string
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		if line == "" {
			continue
		}
		var req struct {
			Method string `json:"method"`
		}
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			t.Fatalf("stub request log carries a non-JSON line %q: %v", line, err)
		}
		out = append(out, req.Method)
	}
	return out
}

// startCompatHost boots a REAL host over one plugin dir (manifest +
// entrypoint) and returns it after Start settled (err carries start
// refusals for the negative cases).
func startCompatHost(t *testing.T, manifest, entry string) (*Host, error) {
	t.Helper()
	return startCompatHostAudit(t, manifest, entry, nil)
}

// TestPreviousMinorPluginAgainstCurrentHost drives the RECORDED 1.0.0
// bytes (the stub above) through the current Host: handshake must
// accept, negotiated version must be 1.0.0, and the plugin must serve
// its 1.0.0 hooks. The bytes, not a current binary's retro mode, are the
// oracle here. Since plugin API 1.3.0 the recorded plugin carries no
// format capability (the 1.0.x registration adapter is gone: the refusal
// is TestImportFormatsListRemovedAt130), so nothing registers and the
// deprecated method is never sent.
func TestPreviousMinorPluginAgainstCurrentHost(t *testing.T) {
	if runtimeGOOS() == "windows" {
		t.Skip("sh stub: unix only")
	}
	// The manifest a 1.0.0-era plugin shipped: canonical capability
	// names (the only vocabulary under the alpha law), a 1.0.0-only
	// api range (apiRange awareness did not exist), no format.
	manifest := `
id: testorama.testplugin
name: Testplugin
version: 1.0.0
api: "=1.0.0"
entrypoint: ./testplugin
capabilities: [hook:results.transform, provider:defects.template, hook:requests.gate]
`
	stub, log := stub100Script(t, fixtureInitializeResult100)
	h, err := startCompatHost(t, manifest, stub)
	if err != nil {
		t.Fatalf("current host refused a recorded 1.0.0 plugin: %v", err)
	}
	p := h.find("testorama.testplugin")
	if got := p.negotiatedAPI(); got != "1.0.0" {
		t.Fatalf("negotiated %q, want 1.0.0", got)
	}
	if st := p.curState(); st != StateRunning {
		t.Fatalf("a recorded 1.0.0 plugin must run, state %s (last error: %s)", st, p.errDetail())
	}
	if hooks := h.TransformHooks(); len(hooks) != 1 || hooks[0].ID() != "testorama.testplugin" {
		t.Fatalf("a 1.0.0 plugin keeps serving its 1.0.0 hooks: %d transform hooks", len(hooks))
	}
	if regs := h.FormatRegistrations(); len(regs) != 0 {
		t.Fatalf("a plugin without the format capability registers no format: %+v", regs)
	}
	for _, m := range recordedMethods(t, log) {
		if m == "importFormats.list" {
			t.Fatal("the host sent the removed importFormats.list to a 1.0.0 plugin")
		}
	}
}

// TestImportFormatsListRemovedAt130 pins the deprecation law's due
// removal (add-plugin-supplied-rules, R-R2 and REVIEW ROUND 1, Q-R1):
// the one-cycle adapter that served the 1.0.x id/name registration call
// to format plugins negotiated below 1.1.0 is gone with plugin API
// 1.3.0. A 1.0.0 FORMAT plugin is refused at spawn, permanently, with
// the removal named, and the method is never sent; a 1.0.0 plugin
// WITHOUT the capability loads as before; a format plugin that speaks
// 1.1.0 or the host's current version registers through format.describe
// as before. It REPLACES TestFormatRegistrationLegacyList, which pinned
// the adapter itself. RED under a restored adapter: the 1.0.0 format
// stub would load (the stub answers the method).
func TestImportFormatsListRemovedAt130(t *testing.T) {
	if runtimeGOOS() == "windows" {
		t.Skip("sh stub: unix only")
	}
	const formatManifest100 = `
id: testorama.testplugin
name: Testplugin
version: 1.0.0
api: "=1.0.0"
entrypoint: ./testplugin
capabilities: [provider:results.format]
`
	t.Run("a 1.0.0 format plugin is refused with the removal named", func(t *testing.T) {
		stub, log := stub100Script(t, fixtureInitializeResult100Format)
		sink := &auditSink{}
		h, err := startCompatHostAudit(t, formatManifest100, stub, sink)
		if err == nil {
			h.Stop(context.Background())
			t.Fatal("a 1.0.0 format plugin must be refused since plugin API 1.3.0")
		}
		var dep *DeprecatedMethodRemovedError
		if !errors.As(err, &dep) {
			t.Fatalf("want DeprecatedMethodRemovedError, got %T: %v", err, err)
		}
		if dep.PluginID != "testorama.testplugin" || dep.Capability != CapResultsFormat || dep.Method != "importFormats.list" || dep.RemovedIn != "1.3.0" || dep.Negotiated != "1.0.0" || dep.Needs != "1.1.0" {
			t.Fatalf("the refusal must name the method, the minor it died in, the negotiated version and the fix: %+v", dep)
		}
		for _, want := range []string{"importFormats.list", "1.3.0", "format.describe", "1.0.0"} {
			if !strings.Contains(err.Error(), want) {
				t.Fatalf("the refusal must name %q: %v", want, err)
			}
		}
		p := h.find("testorama.testplugin")
		if st := p.curState(); st != StateDisabled {
			t.Fatalf("the refusal is permanent: the plugin must be disabled at once, state %s", st)
		}
		if n := len(h.TransformHooks()); n != 0 {
			t.Fatalf("a refused plugin serves nothing: %d transform hooks", n)
		}
		// A 1.0.0-era manifest predates the formats: key, so the refused
		// plugin holds no load-time declaration either: nothing registers,
		// and its id is never silently served by another plugin.
		if regs := h.FormatRegistrations(); len(regs) != 0 {
			t.Fatalf("a refused 1.0.0 format plugin registers nothing (no formats: declaration, no describe): %+v", regs)
		}
		// Permanent: one attempt, the rejected row, no restart ladder.
		waitUntil(t, 2*time.Second, func() bool { return sink.contains(AuditRejected) }, "the plugin.rejected row")
		time.Sleep(300 * time.Millisecond) // a restart ladder would show within the default 250 ms backoff
		if st := h.Statuses()[0]; st.Restarts != 0 || st.State != StateDisabled {
			t.Fatalf("a permanent refusal never restarts: %+v", st)
		}
		for _, e := range sink.events() {
			if e.Action == AuditRejected && (!strings.Contains(e.Detail, "importFormats.list") || e.To != string(StateDisabled)) {
				t.Fatalf("the rejected row must name the removal and the disabled end state: %+v", e)
			}
		}
		for _, m := range recordedMethods(t, log) {
			if m == "importFormats.list" {
				t.Fatal("the host sent the removed importFormats.list: the adapter is back")
			}
		}
	})
	t.Run("a 1.0.0 plugin without the capability loads as before", func(t *testing.T) {
		// The double at its EXPLICIT 1.0.0 answer over a manifest without
		// the format capability: negotiated 1.0.0, running, serving hooks.
		manifest := `
id: testorama.testplugin
name: Testplugin
version: 1.0.0
api: "=1.0.0"
entrypoint: ./testplugin
capabilities: [hook:results.transform, provider:defects.template, hook:requests.gate]
`
		h, err := compatEnvHost(t, manifest, map[string]string{"TESTPLUGIN_API": "1.0.0"})
		if err != nil {
			t.Fatalf("a 1.0.0 plugin without the format capability must load as before: %v", err)
		}
		if got := h.find("testorama.testplugin").negotiatedAPI(); got != "1.0.0" {
			t.Fatalf("negotiated %q, want 1.0.0", got)
		}
		if len(h.TransformHooks()) != 1 || len(h.FormatRegistrations()) != 0 {
			t.Fatalf("a 1.0.0 non-format plugin serves its hooks and registers no format")
		}
	})
	t.Run("the first-party shape registers through format.describe as before", func(t *testing.T) {
		// The double answering 1.1.0 (a first-party plugin's answer) and,
		// by its moved default (REVIEW ROUND 1, FIX 7), the host's current
		// version: both register through format.describe, descriptors and
		// the id/name aggregation both filled, the deprecated method never
		// sent (the double has no such case any more: a call would be
		// answered -32601 and the spawn refused).
		for name, env := range map[string]map[string]string{
			"answers 1.1.0": {"TESTPLUGIN_API": "1.1.0", "TESTPLUGIN_FORMATS": "1"},
			"default":       {"TESTPLUGIN_FORMATS": "1"},
		} {
			h, err := compatEnvHost(t, compatManifest, env)
			if err != nil {
				t.Fatalf("%s: a format plugin speaking 1.1.0 or later must start: %v", name, err)
			}
			want := "1.1.0"
			if name == "default" {
				want = PluginAPI
			}
			if got := h.find("testorama.testplugin").negotiatedAPI(); got != want {
				t.Fatalf("%s: negotiated %q, want %s", name, got, want)
			}
			regs := h.FormatRegistrations()
			if len(regs) != 1 || regs[0].Descriptor.ID != "testplugin.fmt" || regs[0].Descriptor.Priority != 50 || regs[0].Provider == nil {
				t.Fatalf("%s: registration must ride format.describe with descriptors: %+v", name, regs)
			}
			if imps := h.ImportFormats(); len(imps) != 1 || imps[0].Format.ID != "testplugin.fmt" {
				t.Fatalf("%s: the id/name aggregation is filled from the describe: %+v", name, imps)
			}
		}
	})
}

// startCompatHostAudit is startCompatHost with an audit sink wired
// before Start.
func startCompatHostAudit(t *testing.T, manifest, entry string, sink *auditSink) (*Host, error) {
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
	var auditFn AuditFunc
	if sink != nil {
		auditFn = sink.record
	}
	h := NewHost(Options{Enabled: true, Dir: root}, nil, auditFn)
	t.Cleanup(func() { h.Stop(context.Background()) })
	if err := h.Load(context.Background()); err != nil {
		return h, err
	}
	return h, h.Start(context.Background())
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
		// The manifest demands 1.1.0+; the plugin answers 1.0.0 (its
		// EXPLICIT 1.0.0 answer: the default moved to the host's current
		// version with plugin API 1.3.0) — outside the manifest's own
		// range: refusal.
		floor := strings.Replace(compatManifest, `">=1.0.0 <2.0.0"`, `">=1.1.0 <2.0.0"`, 1)
		h, err := compatEnvHost(t, floor, map[string]string{"TESTPLUGIN_API": "1.0.0"})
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
	t.Run("the host's current version by default", func(t *testing.T) {
		// The double's default answer is the host's CURRENT version (REVIEW
		// ROUND 1, FIX 7): the wide manifest negotiates it, and a format
		// plugin thereby registers through format.describe, never through
		// the removed 1.0.x call.
		h, err := compatEnvHost(t, compatManifest, nil)
		if err != nil {
			t.Fatalf("the host's current version must start: %v", err)
		}
		if got := h.find("testorama.testplugin").negotiatedAPI(); got != PluginAPI {
			t.Fatalf("negotiated %q, want the host's current %s", got, PluginAPI)
		}
		if regs := h.FormatRegistrations(); len(regs) != 1 || regs[0].Descriptor.Priority != 50 {
			t.Fatalf("the current version registers through format.describe: %+v", regs)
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
	// The plugin keeps serving over 1.0.0: a 1.0.0 method round-trips
	// (the deprecated registration call is gone from the wire since
	// plugin API 1.3.0 and from this double with it).
	cmd.send(map[string]any{"jsonrpc": "2.0", "id": 2, "method": MethodHealthCheck, "params": map[string]any{}})
	resp = cmd.recv(t, 2)
	if resp.Error != nil {
		t.Fatalf("health.check failed: %v", resp.Error)
	}
	var hr HealthResult
	decodeInto(t, string(resp.Result), &hr)
	if hr.Status != "ok" {
		t.Fatalf("health shape wrong: %+v", hr)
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
	if got := p.negotiatedAPI(); got != PluginAPI {
		t.Fatalf("negotiated %q, want the host's current %s (the double's default answer)", got, PluginAPI)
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

// Package conformance is Testorama's plugin conformance suite (openspec:
// add-plugin-platform): the contract every first-party format plugin must
// hold, driven over the REAL wire (manifest + subprocess + JSON-RPC), the
// same way the plugin host drives plugins in production. It guards against
// drift between internal/plugin's expectations and the first-party plugins
// (junit, OTR) — and third-party plugin authors can run their plugins
// against it too.
//
// Usage from a plugin's test:
//
//	conformance.Run(t, conformance.Config{
//	    Dir: "/path/to/plugin-dir", // plugin.yaml + entrypoint
//	    Formats: []string{"junit"},
//	    FixtureSource: func(t *testing.T) string { … return srcDir },
//	    // FixtureMinResults: minimum results the fixture converts to.
//	})
package conformance

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Config parameterizes one conformance run.
type Config struct {
	// Dir is the plugin directory (plugin.yaml + entrypoint).
	Dir string
	// Formats lists the format ids the plugin must serve.
	Formats []string
	// FixtureSource materializes ONE source directory the plugin's
	// formats must detect + convert (≥1 result).
	FixtureSource func(t *testing.T) string
	// MinResults is the minimum results the fixture must convert to
	// (default 1).
	MinResults int
}

// Run executes the conformance checks.
func Run(t *testing.T, cfg Config) {
	t.Helper()
	if cfg.Dir == "" || cfg.FixtureSource == nil {
		t.Fatal("conformance: Dir and FixtureSource are required")
	}
	if cfg.MinResults == 0 {
		cfg.MinResults = 1
	}
	c := newClient(t, cfg.Dir)

	t.Run("Manifest", func(t *testing.T) { checkManifest(t, cfg) })
	t.Run("Handshake", func(t *testing.T) { c.handshake(t, cfg) })
	t.Run("Health", func(t *testing.T) { c.health(t) })
	t.Run("Describe", func(t *testing.T) { c.describe(t, cfg) })
	t.Run("Detect", func(t *testing.T) { c.detect(t, cfg) })
	t.Run("Convert", func(t *testing.T) { c.convert(t, cfg) })
	t.Run("Shutdown", func(t *testing.T) { c.shutdown(t) })
}

// --- manifest checks -----------------------------------------------------------

func checkManifest(t *testing.T, cfg Config) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(cfg.Dir, "plugin.yaml"))
	if err != nil {
		t.Fatalf("plugin.yaml unreadable: %v", err)
	}
	m := string(raw)
	// The minimal law: id, api range, entrypoint, capability, formats.
	for _, want := range []string{"id:", "api:", "entrypoint:", "provider:results.format"} {
		if !strings.Contains(m, want) {
			t.Errorf("manifest missing %q", want)
		}
	}
	for _, f := range cfg.Formats {
		if !strings.Contains(m, "formats:") || !strings.Contains(m, f) {
			t.Errorf("manifest must declare format %q in formats:", f)
		}
	}
}

// --- wire client ----------------------------------------------------------------

type client struct {
	cmd    *exec.Cmd
	stdin  *os.File
	stdout *os.File
	sc     *bufio.Scanner
	nextID int64
}

func newClient(t *testing.T, dir string) *client {
	t.Helper()
	// The manifest's entrypoint is the binary to spawn.
	entry := entrypointOf(t, dir)
	cmd := exec.CommandContext(context.Background(), entry) //nolint:gosec // test harness spawning the plugin binary the TEST points at (operator-provided plugin dir)
	cmd.Env = []string{"TESTORAMA_PLUGIN_ID=" + manifestID(t, dir), "TESTORAMA_PLUGIN_API=1.1.0"}
	stdinR, stdinW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdoutR, stdoutW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	cmd.Stdin = stdinR
	cmd.Stdout = stdoutW
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatalf("spawn: %v", err)
	}
	_ = stdinR.Close()
	_ = stdoutW.Close()
	c := &client{cmd: cmd, stdin: stdinW, stdout: stdoutR, sc: bufio.NewScanner(stdoutR)}
	c.sc.Buffer(make([]byte, 0, 256<<10), 64<<20)
	t.Cleanup(func() {
		_ = c.stdin.Close()
		done := make(chan struct{})
		go func() { _ = c.cmd.Wait(); close(done) }()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			_ = c.cmd.Process.Kill()
			<-done
		}
	})
	return c
}

func entrypointOf(t *testing.T, dir string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, "plugin.yaml")) //nolint:gosec // test-provided plugin dir
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "entrypoint:") {
			ep := strings.TrimSpace(strings.TrimPrefix(line, "entrypoint:"))
			return filepath.Join(dir, strings.TrimPrefix(ep, "./"))
		}
	}
	t.Fatal("entrypoint missing")
	return ""
}

func manifestID(t *testing.T, dir string) string {
	t.Helper()
	raw, _ := os.ReadFile(filepath.Join(dir, "plugin.yaml")) //nolint:gosec // test-provided plugin dir
	for _, line := range strings.Split(string(raw), "\n") {
		if strings.HasPrefix(line, "id:") {
			return strings.TrimSpace(strings.TrimPrefix(line, "id:"))
		}
	}
	return "unknown.plugin"
}

type frame struct {
	ID     int64           `json:"id"`
	Result json.RawMessage `json:"result"`
	Error  *struct {
		Message string `json:"message"`
	} `json:"error"`
	Method string `json:"method"`
}

func (c *client) call(t *testing.T, method string, params any) json.RawMessage {
	t.Helper()
	c.nextID++
	id := c.nextID
	raw, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": params})
	if _, err := c.stdin.Write(append(raw, '\n')); err != nil {
		t.Fatalf("send %s: %v", method, err)
	}
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		if !c.sc.Scan() {
			t.Fatalf("%s: plugin closed stdout", method)
		}
		line := strings.TrimSpace(c.sc.Text())
		if line == "" {
			continue
		}
		var f frame
		if err := json.Unmarshal([]byte(line), &f); err != nil {
			t.Fatalf("%s: unreadable frame %q: %v", method, line, err)
		}
		if f.Method != "" {
			continue // notification (progress/log) — tolerated
		}
		if f.ID != id {
			continue
		}
		if f.Error != nil {
			t.Fatalf("%s errored: %s", method, f.Error.Message)
		}
		return f.Result
	}
	t.Fatalf("%s: timed out", method)
	return nil
}

func (c *client) notify(method string, params any) {
	raw, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "method": method, "params": params})
	_, _ = c.stdin.Write(append(raw, '\n'))
}

// --- the checks -------------------------------------------------------------------

func (c *client) handshake(t *testing.T, cfg Config) {
	t.Helper()
	res := c.call(t, "initialize", map[string]any{
		"host":         map[string]any{"name": "conformance", "version": "test"},
		"api":          "1.1.0",
		"apiRange":     ">=1.0.0 <2.0.0",
		"capabilities": []any{"provider:results.format"},
	})
	var init struct {
		Plugin struct {
			ID      string `json:"id"`
			Name    string `json:"name"`
			Version string `json:"version"`
		} `json:"plugin"`
		API          string   `json:"api"`
		Capabilities []string `json:"capabilities"`
	}
	if err := json.Unmarshal(res, &init); err != nil {
		t.Fatalf("initialize result: %v", err)
	}
	if init.Plugin.ID != manifestID(t, cfg.Dir) {
		t.Errorf("identity: process reports %q, manifest declares %q", init.Plugin.ID, manifestID(t, cfg.Dir))
	}
	if init.API == "" {
		t.Error("api version missing from initialize result")
	}
	if !strings.HasPrefix(init.API, "1.") {
		t.Errorf("api %q outside the host's supported range", init.API)
	}
	if !contains(init.Capabilities, "provider:results.format") {
		t.Errorf("capabilities must include provider:results.format: %v", init.Capabilities)
	}
	c.notify("initialized", map[string]any{})
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

func (c *client) health(t *testing.T) {
	t.Helper()
	res := c.call(t, "health.check", map[string]any{})
	var h struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(res, &h); err != nil || h.Status == "" {
		t.Fatalf("health.check result malformed: %s %v", res, err)
	}
	if h.Status != "ok" && h.Status != "degraded" {
		t.Errorf("health status %q not in {ok, degraded}", h.Status)
	}
}

func (c *client) describe(t *testing.T, cfg Config) {
	t.Helper()
	res := c.call(t, "format.describe", map[string]any{})
	var out struct {
		Formats []struct {
			ID       string   `json:"id"`
			Name     string   `json:"name"`
			Priority int      `json:"priority"`
			Hints    []string `json:"hints"`
		} `json:"formats"`
	}
	if err := json.Unmarshal(res, &out); err != nil {
		t.Fatalf("format.describe malformed: %v", err)
	}
	if len(out.Formats) == 0 {
		t.Fatal("format.describe returned no formats")
	}
	for _, want := range cfg.Formats {
		found := false
		for _, f := range out.Formats {
			if f.ID == want {
				found = true
				if f.Name == "" {
					t.Errorf("format %q has no display name", want)
				}
			}
		}
		if !found {
			t.Errorf("format.describe does not serve %q", want)
		}
	}
}

func (c *client) detect(t *testing.T, cfg Config) {
	t.Helper()
	src := cfg.FixtureSource(t)
	for _, f := range cfg.Formats {
		res := c.call(t, "format.detect", map[string]any{"format": f, "path": src, "maxReadBytes": 65536})
		var det struct {
			Detected   bool    `json:"detected"`
			Confidence float64 `json:"confidence"`
		}
		if err := json.Unmarshal(res, &det); err != nil {
			t.Fatalf("format.detect(%s) malformed: %v", f, err)
		}
		if !det.Detected {
			t.Errorf("format.detect(%s) did not claim the fixture: %s", f, res)
		}
		if det.Confidence <= 0 || det.Confidence > 1 {
			t.Errorf("format.detect(%s) confidence %v outside (0,1]", f, det.Confidence)
		}
	}
}

func (c *client) convert(t *testing.T, cfg Config) {
	t.Helper()
	src := cfg.FixtureSource(t)
	scratch := t.TempDir()
	for _, f := range cfg.Formats {
		res := c.call(t, "format.convert", map[string]any{"format": f, "path": src, "scratchDir": scratch})
		var out struct {
			Results   int               `json:"results"`
			Files     int               `json:"files"`
			Warnings  []string          `json:"warnings"`
			Checksums map[string]string `json:"checksums"`
		}
		if err := json.Unmarshal(res, &out); err != nil {
			t.Fatalf("format.convert(%s) malformed: %v", f, err)
		}
		if out.Results < cfg.MinResults {
			t.Errorf("format.convert(%s) produced %d results (want ≥ %d)", f, out.Results, cfg.MinResults)
		}
		// Scratch layout: flat, regular files, result JSON schema.
		ents, err := os.ReadDir(scratch)
		if err != nil {
			t.Fatal(err)
		}
		results := 0
		for _, e := range ents {
			fi, err := e.Info()
			if err != nil {
				t.Fatal(err)
			}
			if fi.Mode()&os.ModeSymlink != 0 || !fi.Mode().IsRegular() {
				t.Errorf("scratch entry %q is not a regular file", e.Name())
				continue
			}
			if strings.ContainsAny(e.Name(), "/\\") {
				t.Errorf("scratch entry %q is not flat", e.Name())
			}
			if strings.HasSuffix(e.Name(), "-result.json") {
				results++
				raw, _ := os.ReadFile(filepath.Join(scratch, e.Name())) //nolint:gosec // G304: the test's own scratch (t.TempDir()) joined with a DirEntry name ReadDir listed from that same scratch, a base name without a separator (fix-lint-gosec, R-LG-4)
				var doc struct {
					Name   string `json:"name"`
					Status string `json:"status"`
				}
				if err := json.Unmarshal(raw, &doc); err != nil {
					t.Errorf("%s is not valid result JSON: %v", e.Name(), err)
				} else if doc.Name == "" {
					t.Errorf("%s lacks a name", e.Name())
				}
			}
			if sum, ok := out.Checksums[e.Name()]; ok && sum != "" {
				raw, _ := os.ReadFile(filepath.Join(scratch, e.Name())) //nolint:gosec // G304: the test's own scratch (t.TempDir()) joined with a DirEntry name ReadDir listed from that same scratch, a base name without a separator (fix-lint-gosec, R-LG-4)
				if got := fmt.Sprintf("%x", sha256Sum(raw)); got != strings.TrimPrefix(sum, "sha256:") {
					t.Errorf("%s checksum mismatch", e.Name())
				}
			}
		}
		if results < cfg.MinResults {
			t.Errorf("scratch holds %d result files (want ≥ %d)", results, cfg.MinResults)
		}
	}
}

func sha256Sum(data []byte) []byte {
	sum := sha256.Sum256(data)
	return sum[:]
}

func (c *client) shutdown(t *testing.T) {
	t.Helper()
	c.notify("shutdown", map[string]any{})
	_ = c.stdin.Close()
	done := make(chan error, 1)
	go func() { done <- c.cmd.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("shutdown must exit 0, got %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("plugin did not exit promptly on shutdown")
	}
}

package main

// compat_py_test.go — the non-Go compat participant (openspec
// add-plugin-platform, tasks 7/8): the Python txt-report example is
// driven with BOTH protocol generations' host frames — a 1.0.0-shaped
// initialize (no apiRange; exact-echo law) and the current 1.1.0
// frame (apiRange + format.* methods) — proving language independence
// AND both compat directions on a non-Go plugin. Skipped when python3
// is unavailable (CI portability; the Go-side compat gate covers the
// law regardless).

import (
	"bufio"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func pythonAvailable() bool {
	_, err := exec.LookPath("python3")
	return err == nil
}

func writeTxtSource(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "tests.txt"), []byte("pass alpha\nfail beta\nskip gamma\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

// drivePython runs one scripted exchange against the Python plugin.
func drivePython(t *testing.T, initParams map[string]any) (api string, results int) {
	t.Helper()
	wd, _ := os.Getwd()
	script := filepath.Join(wd, "txt-report.py")
	cmd := exec.CommandContext(context.Background(), "python3", script) //nolint:gosec // test harness spawning the repo's own Python example plugin
	cmd.Env = []string{"TESTORAMA_PLUGIN_ID=example.txt-report"}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _, _ = cmd.Process.Wait() }()
	sc := bufio.NewScanner(stdout)
	// Wire cap: 64 MiB lines (the documented contract).
	sc.Buffer(
		make([]byte, 0, 256<<10),
		64<<20,
	)
	send := func(frame any) {
		raw, _ := json.Marshal(frame)
		_, _ = stdin.Write(append(raw, '\n'))
	}
	recv := func(id int64) map[string]any {
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line == "" {
				continue
			}
			var f struct {
				ID     int64           `json:"id"`
				Result json.RawMessage `json:"result"`
				Error  *struct {
					Message string `json:"message"`
				} `json:"error"`
				Method string `json:"method"`
			}
			if err := json.Unmarshal([]byte(line), &f); err != nil {
				t.Fatalf("unreadable: %v", err)
			}
			if f.Method != "" {
				continue // progress notification
			}
			if f.ID != id {
				continue
			}
			if f.Error != nil {
				t.Fatalf("id %d: %s", id, f.Error.Message)
			}
			var m map[string]any
			if err := json.Unmarshal(f.Result, &m); err != nil {
				t.Fatal(err)
			}
			return m
		}
		t.Fatal("stdout closed")
		return nil
	}

	send(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": initParams})
	init := recv(1)
	api = init["api"].(string)

	// The registration + conversion only make sense when the plugin
	// negotiated 1.1.0 (the format.* methods).
	if api == "1.1.0" {
		send(map[string]any{"jsonrpc": "2.0", "id": 2, "method": "format.describe", "params": map[string]any{}})
		desc := recv(2)
		fmts := desc["formats"].([]any)
		if len(fmts) != 1 || fmts[0].(map[string]any)["id"] != "txt-report" {
			t.Fatalf("describe wrong: %v", desc)
		}
		src := writeTxtSource(t)
		scratch := t.TempDir()
		send(map[string]any{"jsonrpc": "2.0", "id": 3, "method": "format.convert",
			"params": map[string]any{"format": "txt-report", "path": src, "scratchDir": scratch}})
		conv := recv(3)
		results = int(conv["results"].(float64))
		ents, _ := os.ReadDir(scratch)
		var resultFiles int
		for _, e := range ents {
			if strings.HasSuffix(e.Name(), "-result.json") {
				resultFiles++
				raw, _ := os.ReadFile(filepath.Join(scratch, e.Name())) //nolint:gosec // G304: the test's own scratch (t.TempDir()) joined with a DirEntry name ReadDir listed from that same scratch, a base name without a separator (fix-lint-gosec, R-LG-4)
				var doc struct {
					Name   string `json:"name"`
					Status string `json:"status"`
				}
				if err := json.Unmarshal(raw, &doc); err != nil || doc.Name == "" {
					t.Fatalf("result schema broken: %s %v", e.Name(), err)
				}
			}
		}
		if resultFiles != results {
			t.Fatalf("scratch/results mismatch: %d vs %d", resultFiles, results)
		}
	}
	send(map[string]any{"jsonrpc": "2.0", "method": "shutdown", "params": map[string]any{}})
	return api, results
}

func TestPythonPluginCurrentHostFrame(t *testing.T) {
	if !pythonAvailable() {
		t.Skip("python3 not available")
	}
	api, results := drivePython(t, map[string]any{
		"host":         map[string]any{"name": "testorama", "version": "test"},
		"api":          "1.1.0",
		"apiRange":     ">=1.0.0 <2.0.0",
		"capabilities": []any{"provider:results.format"},
	})
	if api != "1.1.0" {
		t.Fatalf("negotiated %q, want 1.1.0", api)
	}
	if results != 3 {
		t.Fatalf("convert results %d, want 3", results)
	}
}

func TestPythonPluginPreviousMinorHostFrame(t *testing.T) {
	if !pythonAvailable() {
		t.Skip("python3 not available")
	}
	// EXACTLY the 1.0.0-era frame: no apiRange, api 1.0.0. The plugin
	// must answer the 1.0.0 exact-echo law. (Capabilities are the
	// canonical registry spellings: the pre-grammar bare names were
	// dropped in alpha.)
	api, _ := drivePython(t, map[string]any{
		"host":         map[string]any{"name": "testorama", "version": "0.9.0"},
		"api":          "1.0.0",
		"capabilities": []any{"hook:results.transform", "provider:results.format", "provider:defects.template", "hook:requests.gate"},
	})
	if api != "1.0.0" {
		t.Fatalf("previous-minor host got api %q, want the 1.0.0 exact echo", api)
	}
}

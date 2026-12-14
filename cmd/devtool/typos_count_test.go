package main

// typos_count_test.go — the pin of the spelling count gate's driver
// (openspec fix-micro-2026-12-05-tools, R1): scripts/typos-count.mjs is run
// against a FAKE typos-lsp written by this test (a Node script speaking
// just enough LSP: initialize answered, every didOpen answered by one
// publish carrying one diagnostic per "PROBE" — unless the mode says
// otherwise), so the driver's protocol, its rule and its guard are read
// without the engine and on any machine. THE NAMED MUTANTS: M1, `<` for
// `<=` in the rule, reds the passing case (three findings, max three);
// M2, the unanswered guard dropped, reds the partial server; M3, a
// config injected (initializationOptions sent), and M4, no workspace
// folder, red the init assertion — the two facts that make the driver
// read the REPO's dictionary and not the engine's defaults.

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// typosCountScript is the driver, relative to this package's directory.
const typosCountScript = "../../scripts/typos-count.mjs"

// fakeTyposLSP is the fake server. It records its argv and its
// initialize params to the file $FAKE_RECORD (the test reads them back:
// spawned bare, the root as the one workspace folder, nothing injected),
// then answers every didOpen with one publish: one diagnostic per
// "PROBE" in the text, as the real engine reports a misspelling
// (`message`, `source: "typos"`). FAKE_MODE: "" = every open answered;
// "partial" = only the first file's; "silent" = none.
const fakeTyposLSP = `#!/usr/bin/env node
import fs from "node:fs";
const bt = String.fromCharCode(96); // the backtick the engine's messages quote a word with
let buf = Buffer.alloc(0);
const mode = process.env.FAKE_MODE ?? "";
let opened = 0;
process.stdin.on("data", (chunk) => {
  buf = Buffer.concat([buf, chunk]);
  for (;;) {
    const sep = buf.indexOf("\r\n\r\n");
    if (sep < 0) break;
    const m = /Content-Length: (\d+)/i.exec(buf.subarray(0, sep).toString("utf8"));
    const len = Number(m[1]);
    if (buf.length < sep + 4 + len) break;
    const msg = JSON.parse(buf.subarray(sep + 4, sep + 4 + len).toString("utf8"));
    buf = buf.subarray(sep + 4 + len);
    const send = (o) => { const s = JSON.stringify(o); process.stdout.write("Content-Length: " + Buffer.byteLength(s) + "\r\n\r\n" + s); };
    if (msg.id !== undefined && msg.method === undefined) continue;
    if (msg.method === "initialize") {
      fs.writeFileSync(process.env.FAKE_RECORD, JSON.stringify({ argv: process.argv.slice(2), params: msg.params }));
      send({ jsonrpc: "2.0", id: msg.id, result: { capabilities: {}, serverInfo: { name: "typos", version: "0.0.0-fake" } } });
    } else if (msg.method === "workspace/symbol") {
      send({ jsonrpc: "2.0", id: msg.id, error: { code: -32601, message: "unsupported" } });
    } else if (msg.method === "shutdown") {
      send({ jsonrpc: "2.0", id: msg.id, result: null });
    } else if (msg.method === "exit") {
      process.exit(0);
    } else if (msg.method === "textDocument/didOpen") {
      opened++;
      if (mode === "silent" || (mode === "partial" && opened > 1)) continue;
      const text = msg.params.textDocument.text;
      const diagnostics = [];
      let at = text.indexOf("PROBE");
      while (at >= 0) {
        diagnostics.push({ range: { start: { line: 0, character: at }, end: { line: 0, character: at + 5 } }, severity: 3, source: "typos", message: bt + "PROBE" + bt + " is the fake's misspelling" });
        at = text.indexOf("PROBE", at + 5);
      }
      send({ jsonrpc: "2.0", method: "textDocument/publishDiagnostics", params: { uri: msg.params.textDocument.uri, diagnostics } });
    }
  }
});
`

// typosCountRun runs the driver in a git repository of three files
// (a.md, b.md, c.md: PROBE once each in the first three) and returns
// its stdout, stderr and exit code.
func typosCountRun(t *testing.T, repo, fake, record string, mode string, env map[string]string, args ...string) (string, string, int) {
	t.Helper()
	cmd := exec.Command("node", append([]string{typosCountScript, "--root", repo, "--binary", fake}, args...)...) //nolint:gosec // G204: the driver under test, the repository's own script, on the test's own temp paths; no untrusted input
	cmd.Env = append(os.Environ(), "FAKE_RECORD="+record, "FAKE_MODE="+mode, "CI=", "TYPOS_LSP=")
	for k, v := range env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	var stdout, stderr strings.Builder
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	code := 0
	var ee *exec.ExitError
	switch {
	case errors.As(err, &ee):
		code = ee.ExitCode()
	case err != nil:
		t.Fatalf("run the driver: %v (stderr %s)", err, stderr.String())
	}
	return stdout.String(), stderr.String(), code
}

// typosCountRepo makes the repository the cases run over: three tracked
// files with one misspelling each and one clean file, and the fake
// server OUTSIDE it (its own text holds the marker: the repository's
// count must be the four files' alone). The marker, PROBE, is a word
// the real engine accepts, so this file stays clean under the gate. It returns the repository, the fake's
// path and the path the fake records its initialize to.
func typosCountRepo(t *testing.T) (string, string, string) {
	t.Helper()
	repo := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		if out, err := exec.Command("git", append([]string{"-C", repo}, args...)...).CombinedOutput(); err != nil { //nolint:gosec // G204: git on the test's own temp repository, a fixed subcommand list; no untrusted input
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init", "-q")
	run("config", "user.email", "t@t")
	run("config", "user.name", "t")
	for name, text := range map[string]string{
		"a.md": "PROBE first\n", "b.md": "PROBE second\n", "c.md": "PROBE third\n", "d.md": "clean\n",
	} {
		if err := os.WriteFile(filepath.Join(repo, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	run("add", "a.md", "b.md", "c.md", "d.md")
	fake := filepath.Join(t.TempDir(), "fake-typos-lsp.mjs")
	if err := os.WriteFile(fake, []byte(fakeTyposLSP), 0o700); err != nil { //nolint:gosec // G306: the fake server must be executable for the driver's bare spawn; this test's own script in its own temp dir (fix-lint-gosec, R-LG-4)
		t.Fatal(err)
	}
	return repo, fake, filepath.Join(t.TempDir(), "init.json")
}

// TestTyposCountDriver pins the driver's rule and guard against the fake
// server (the file header names the mutants).
func TestTyposCountDriver(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node is not installed")
	}
	repo, fake, record := typosCountRepo(t)
	// the driver reads the root through realpath: the expected URI does too
	real, err := filepath.EvalSymlinks(repo)
	if err != nil {
		t.Fatal(err)
	}
	repo = real

	// Three findings (a.md, b.md, c.md) over the four tracked files: the
	// count line, then OK at the max.
	stdout, stderr, code := typosCountRun(t, repo, fake, record, "", nil, "--max", "3")
	if code != 0 || !strings.Contains(stdout, "typos: 3 findings over 4 files (typos 0.0.0-fake, spawned bare, no dictionary at the root;") ||
		!strings.Contains(stdout, "typos: OK — 3 at or under the dictionary's recorded count 3") || stderr != "" {
		t.Fatalf("max 3: exit %d\nstdout:\n%s\nstderr:\n%s\nwant exit 0, the count line and the OK line", code, stdout, stderr)
	}
	for _, f := range []string{"  a.md:1:1  `PROBE` is the fake's misspelling", "  b.md:1:1", "  c.md:1:1"} {
		if !strings.Contains(stdout, f) {
			t.Errorf("max 3: the findings list lacks %q", f)
		}
	}
	if strings.Contains(stdout, "d.md:") {
		t.Errorf("max 3: the clean file is listed:\n%s", stdout)
	}

	// Over the max: exit 1, the findings, the FAIL line naming both.
	stdout, stderr, code = typosCountRun(t, repo, fake, record, "", nil, "--max", "2")
	if code != 1 || !strings.Contains(stderr, "typos: FAIL — 3 over the dictionary's recorded count 2") || !strings.Contains(stdout, "typos: 3 findings over 4 files") {
		t.Fatalf("max 2: exit %d\nstdout:\n%s\nstderr:\n%s\nwant exit 1 and the FAIL line naming the count and the max", code, stdout, stderr)
	}

	// THE GUARD: a server that answers one of four opens fails the gate
	// by name — the count is never the answered files' alone.
	stdout, stderr, code = typosCountRun(t, repo, fake, record, "partial", nil, "--max", "3")
	if code != 1 || !strings.Contains(stderr, "the engine answered 1 of 4 opens") || !strings.Contains(stderr, "b.md") || !strings.Contains(stderr, "d.md") || strings.Contains(stderr, "a.md") {
		t.Fatalf("partial: exit %d\nstdout:\n%s\nstderr:\n%s\nwant exit 1, the unanswered files named and the answered one not", code, stdout, stderr)
	}
	stdout, stderr, code = typosCountRun(t, repo, fake, record, "silent", nil, "--max", "3")
	if code != 1 || !strings.Contains(stderr, "the engine answered 0 of 4 opens") {
		t.Fatalf("silent: exit %d\nstdout:\n%s\nstderr:\n%s\nwant exit 1 and the guard's line", code, stdout, stderr)
	}

	// THE INITIALIZE, as pi-lens sends it beside a repo-owned dictionary:
	// the server spawned bare (no argv), the root as rootUri and as the
	// one workspace folder, and no initializationOptions (M3, M4).
	raw, err := os.ReadFile(record) //nolint:gosec // G304: the fake's own record under t.TempDir()
	if err != nil {
		t.Fatal(err)
	}
	var rec struct {
		Argv   []string `json:"argv"`
		Params struct {
			RootUri               string           `json:"rootUri"`
			WorkspaceFolders      []map[string]any `json:"workspaceFolders"`
			InitializationOptions json.RawMessage  `json:"initializationOptions"`
		} `json:"params"`
	}
	if err := json.Unmarshal(raw, &rec); err != nil {
		t.Fatalf("the fake's record does not parse: %v\n%s", err, raw)
	}
	wantUri := "file://" + repo
	if len(rec.Argv) != 0 {
		t.Errorf("the driver spawned the server with argv %v; want none (pi-lens spawns it bare)", rec.Argv)
	}
	if rec.Params.RootUri != wantUri || len(rec.Params.WorkspaceFolders) != 1 || rec.Params.WorkspaceFolders[0]["uri"] != wantUri {
		t.Errorf("initialize: rootUri %q, workspace folders %+v; want %q as the root and as the ONE workspace folder (the server resolves the dictionary from it)", rec.Params.RootUri, rec.Params.WorkspaceFolders, wantUri)
	}
	if len(rec.Params.InitializationOptions) != 0 && string(rec.Params.InitializationOptions) != "null" {
		t.Errorf("initialize carried initializationOptions %s; want none: the repo's dictionary is read alone", rec.Params.InitializationOptions)
	}
}

// TestTyposCountWithoutTheBinary pins the absent-binary leg: a loud
// skip outside CI (exit 0), a failure under it (exit 1). The child's HOME
// is an empty directory and its PATH holds node's directory alone, so
// the discovery finds neither the managed copy nor a typos-lsp on the
// box's own PATH (a cargo install, for one): the leg under test is the
// absent binary, not the box (fix round 1, C2).
func TestTyposCountWithoutTheBinary(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	repo, fake, record := typosCountRepo(t)
	noHome := map[string]string{"HOME": t.TempDir(), "PATH": filepath.Dir(node)}
	stdout, stderr, code := typosCountRun(t, repo, fake, record, "", noHome, "--max", "2", "--binary", filepath.Join(repo, "nowhere", "typos-lsp"))
	if code != 0 || !strings.Contains(stdout, "typos: SKIPPED (typos-lsp not found") || stderr != "" {
		t.Fatalf("absent, outside CI: exit %d\nstdout:\n%s\nstderr:\n%s\nwant exit 0 and the SKIPPED line", code, stdout, stderr)
	}
	noHome["CI"] = "true"
	stdout, stderr, code = typosCountRun(t, repo, fake, record, "", noHome, "--max", "2", "--binary", filepath.Join(repo, "nowhere", "typos-lsp"))
	if code != 1 || !strings.Contains(stderr, "typos: SKIPPED") || !strings.Contains(stderr, "a failure under CI") {
		t.Fatalf("absent, under CI: exit %d\nstdout:\n%s\nstderr:\n%s\nwant exit 1 and the line", code, stdout, stderr)
	}
}

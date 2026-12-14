#!/usr/bin/env node
// typos-count.mjs — THE SPELLING COUNT GATE (openspec fix-micro-2026-12-05-tools,
// R1; the dictionary's law: fix-typos-dictionary, R-TD7; the lane's
// reading of the engine: `_work/briefs/impl-typos-dictionary.report.md`).
//
// The repository's typos dictionary (`_typos.toml`) is the config of the
// coding agent's spelling advisory: pi-lens spawns `typos-lsp` bare over
// the repo root and injects nothing while the repo owns a dictionary.
// One unknown key or table name in that file makes the server discard
// the WHOLE file and serve its defaults in silence — every exclusion
// gone, thousands of findings (3,453 on 2026-12-05) where the dictionary
// reads 2. The count is the only proof that the file is live: a gate.
//
// This script drives the SAME engine the way pi-lens drives it
// (pi-lens 4.4.4, dist TyposServer): the binary found by --binary, then
// $TYPOS_LSP, then ~/.pi-lens/bin/typos-lsp (pi-lens's managed copy),
// then PATH; spawned with NO arguments; cwd the repository root; the
// initialize request carrying rootUri and ONE workspace folder — the
// server resolves the dictionary from the workspace folder's path and,
// with none, falls to its catch-all route and its defaults — and NO
// initializationOptions (the repo's file is read alone). One didOpen per
// file of `git ls-files -co --exclude-standard` (tracked, and untracked
// but not ignored) that is text and at most 8 MiB; typos-lsp answers
// every didOpen with exactly one publish (lsp.rs: did_open always
// reports), so a request round trip after the opens is the barrier and
// an open left unanswered is a FAILURE naming the file — never a
// smaller count.
//
// usage: node scripts/typos-count.mjs [--max N] [--root DIR] [--binary PATH] [--json FILE]
//   --max N      fail (exit 1) when the count is over N: the dictionary's
//                recorded count, pinned in the justfile's `typos` recipe
//   --root DIR   the repository root (default: git's toplevel of the cwd)
//   --binary     the typos-lsp binary (default: $TYPOS_LSP, then
//                ~/.pi-lens/bin/typos-lsp, then PATH)
//   --json FILE  also write {summary, findings} there
// exit: 0 = pass (or skipped: the binary absent, outside CI); 1 = over
//       the max, an unanswered open, or a server that failed; 2 = usage;
//       the binary absent under CI is 1 (the _sqlc-check precedent).
import { spawn, execFileSync } from "node:child_process";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";

const argv = process.argv.slice(2);
const known = new Set(["--max", "--root", "--binary", "--json"]);
const opts = {};
for (let i = 0; i < argv.length; i++) {
  const a = argv[i];
  if (!known.has(a)) usage(`unknown argument ${a}`);
  if (i + 1 >= argv.length) usage(`${a} wants a value`);
  opts[a] = argv[++i];
}
function usage(msg) {
  console.error(`typos: usage: ${msg}\n  node scripts/typos-count.mjs [--max N] [--root DIR] [--binary PATH] [--json FILE]`);
  process.exit(2);
}
if (opts["--max"] !== undefined && !/^[0-9]+$/.test(opts["--max"])) usage(`--max wants a non-negative integer (got '${opts["--max"]}')`);

const root = fs.realpathSync(opts["--root"] ?? execFileSync("git", ["rev-parse", "--show-toplevel"], { encoding: "utf8" }).trim());
const rootUri = pathToFileURL(root).href;

// --- the binary -----------------------------------------------------------------
function findBinary() {
  // An explicit path (--binary, $TYPOS_LSP) is the operator's statement: it
  // is taken when it exists, executable or not (the spawn reports a
  // refusal); the discovered candidates must be executable.
  for (const c of [opts["--binary"], process.env.TYPOS_LSP].filter(Boolean)) {
    if (fs.existsSync(c)) return c;
  }
  const managed = path.join(os.homedir(), ".pi-lens", "bin", "typos-lsp");
  const discovered = fs.existsSync(managed) ? [managed] : [];
  discovered.push(...(process.env.PATH ?? "").split(path.delimiter).filter(Boolean).map((d) => path.join(d, "typos-lsp")));
  for (const c of discovered) {
    try {
      fs.accessSync(c, fs.constants.X_OK);
      return c;
    } catch {
      // not there or not executable: the next candidate
    }
  }
  return null;
}

const binary = findBinary();
if (!binary) {
  const line = "typos: SKIPPED (typos-lsp not found: pi-lens keeps it at ~/.pi-lens/bin/typos-lsp, or point TYPOS_LSP at it; the dictionary's count is unproven until then)";
  if (process.env.CI) {
    console.error(line + " — a failure under CI");
    process.exit(1);
  }
  console.log(line);
  process.exit(0);
}

// --- the files ------------------------------------------------------------------
// git ls-files -z: NUL-separated, so a name is never split on a newline.
let files = execFileSync("git", ["ls-files", "-z", "-co", "--exclude-standard"], { cwd: root, maxBuffer: 1 << 28 })
  .toString("utf8").split("\0").filter(Boolean);
const skipped = { big: 0, binary: 0 };
function isText(p) {
  const fd = fs.openSync(p, "r");
  try {
    const b = Buffer.alloc(8192);
    const n = fs.readSync(fd, b, 0, 8192, 0);
    return !b.subarray(0, n).includes(0);
  } finally {
    fs.closeSync(fd);
  }
}
files = files.filter((f) => {
  const p = path.join(root, f);
  let st;
  try {
    st = fs.statSync(p);
  } catch {
    return false;
  }
  if (!st.isFile()) return false;
  if (st.size > 8 * 1024 * 1024) {
    skipped.big++;
    return false;
  }
  if (!isText(p)) {
    skipped.binary++;
    return false;
  }
  return true;
});

// --- the server, as pi-lens runs it ----------------------------------------------
const child = spawn(binary, [], { cwd: root, stdio: ["pipe", "pipe", "pipe"] });
let stderrText = "";
child.stderr.on("data", (c) => {
  stderrText += c.toString();
});

let buf = Buffer.alloc(0);
const pending = new Map();
let nextId = 1;
const findings = [];
const answered = new Set();
let publishes = 0;
let serverInfo = null;
const notices = [];

function onMessage(msg) {
  if (msg.id !== undefined && msg.method === undefined) {
    const p = pending.get(msg.id);
    pending.delete(msg.id);
    if (msg.error) p?.rej(new Error(JSON.stringify(msg.error)));
    else p?.res(msg.result);
    return;
  }
  if (msg.method === "textDocument/publishDiagnostics") {
    publishes++;
    let file;
    try {
      file = decodeURIComponent(msg.params.uri.slice(rootUri.length + 1));
    } catch {
      file = msg.params.uri;
    }
    answered.add(file);
    for (const d of msg.params.diagnostics ?? []) {
      findings.push({
        file, line: d.range.start.line + 1, col: d.range.start.character + 1,
        message: d.message, severity: d.severity, source: d.source,
      });
    }
    return;
  }
  notices.push({ method: msg.method, params: msg.params });
}
child.stdout.on("data", (chunk) => {
  buf = Buffer.concat([buf, chunk]);
  for (;;) {
    const sep = buf.indexOf("\r\n\r\n");
    if (sep < 0) break;
    const m = /Content-Length: (\d+)/i.exec(buf.subarray(0, sep).toString("utf8"));
    if (!m) {
      console.error("typos: the server spoke a frame without a Content-Length");
      process.exit(1);
    }
    const len = Number(m[1]);
    if (buf.length < sep + 4 + len) break;
    const body = buf.subarray(sep + 4, sep + 4 + len).toString("utf8");
    buf = buf.subarray(sep + 4 + len);
    onMessage(JSON.parse(body));
  }
});
const exited = new Promise((res) => child.on("exit", (code, signal) => res({ code, signal })));
child.on("error", (e) => {
  console.error(`typos: cannot start ${binary}: ${e.message}`);
  process.exit(1);
});
const send = (msg) => {
  const s = JSON.stringify(msg);
  child.stdin.write(`Content-Length: ${Buffer.byteLength(s)}\r\n\r\n${s}`);
};
const request = (method, params) =>
  new Promise((res, rej) => {
    const id = nextId++;
    pending.set(id, { res, rej });
    send({ jsonrpc: "2.0", id, method, params });
  });
const notify = (method, params) => send({ jsonrpc: "2.0", method, params });
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const deadline = (ms) => new Promise((_, rej) => setTimeout(() => rej(new Error(`the server did not answer within ${ms} ms`)), ms));

// THE INITIALIZE, as pi-lens sends it with a repo-owned dictionary: no
// initializationOptions at all (pi-lens's typosInitialization returns
// undefined then), the root as rootUri and as the one workspace folder.
const initParams = { processId: process.pid, rootUri, workspaceFolders: [{ name: path.basename(root), uri: rootUri }], capabilities: {} };
const t0 = Date.now();
try {
  const init = await Promise.race([request("initialize", initParams), deadline(30_000)]);
  serverInfo = init?.serverInfo ?? null;
  notify("initialized", {});
  let opened = 0;
  for (const f of files) {
    const text = fs.readFileSync(path.join(root, f), "utf8");
    notify("textDocument/didOpen", { textDocument: { uri: pathToFileURL(path.join(root, f)).href, languageId: "", version: 1, text } });
    opened++;
  }
  // the barrier: a request the server answers after every open before it
  // (it supports no workspace/symbol: the error IS the answer), then a
  // short quiet window for a publish still in flight
  await Promise.race([request("workspace/symbol", { query: "typos-count-barrier" }).catch(() => null), deadline(30_000)]);
  const quietMs = 1500;
  let lastChange = Date.now();
  while (answered.size < opened && Date.now() - lastChange < quietMs) {
    const before = publishes;
    await sleep(50);
    if (publishes !== before) lastChange = Date.now();
  }
  await request("shutdown", {}).catch(() => null);
  notify("exit", null);
} catch (e) {
  child.kill("SIGKILL");
  console.error(`typos: the engine failed: ${e.message}`);
  if (stderrText) console.error(stderrText.slice(0, 2000));
  process.exit(1);
}
const drainUntil = Date.now() + 3000;
while (Date.now() < drainUntil && child.exitCode === null) await sleep(25);
if (child.exitCode === null) child.kill("SIGKILL");
const exit = child.exitCode === null ? { killed: true } : await exited;

findings.sort((a, b) => a.file.localeCompare(b.file) || a.line - b.line || a.col - b.col);
const unanswered = files.filter((f) => !answered.has(f));

// --- the report -----------------------------------------------------------------
const localConfig = ["typos.toml", "_typos.toml", ".typos.toml"].find((n) => fs.existsSync(path.join(root, n)));
const engine = serverInfo ? `${serverInfo.name} ${serverInfo.version ?? "?"}` : "an engine that named itself nothing";
const summary = {
  root, binary, engine, localConfig: localConfig ?? null,
  filesOpened: files.length, filesAnswered: answered.size, filesUnanswered: unanswered.length,
  skipped, findings: findings.length, scanMs: Date.now() - t0, exit,
};
if (opts["--json"]) fs.writeFileSync(opts["--json"], JSON.stringify({ summary, findings }, null, 1) + "\n");

console.log(`typos: ${findings.length} findings over ${files.length} files (${engine}, spawned bare, ${localConfig ? `the repo's ${localConfig}` : "no dictionary at the root"}; ${skipped.binary} binary and ${skipped.big} oversized files not opened)`);
for (const f of findings) console.log(`  ${f.file}:${f.line}:${f.col}  ${f.message}`);

let failed = false;
if (unanswered.length > 0) {
  failed = true;
  const shown = unanswered.slice(0, 20).map((f) => `  ${f}`).join("\n");
  console.error(`typos: FAIL — the engine answered ${answered.size} of ${files.length} opens: ${unanswered.length} file(s) left unread, so the count is not the tree's:\n${shown}${unanswered.length > 20 ? `\n  … and ${unanswered.length - 20} more` : ""}`);
}
if (opts["--max"] !== undefined) {
  const max = Number(opts["--max"]);
  if (findings.length > max) {
    failed = true;
    console.error(`typos: FAIL — ${findings.length} over the dictionary's recorded count ${max}${findings.length > max * 10 && max > 0 ? " (a count in the thousands where the dictionary reads a handful: one unknown key or table name makes the server discard the WHOLE file and serve its defaults in silence)" : ""}`);
  } else {
    console.log(`typos: OK — ${findings.length} at or under the dictionary's recorded count ${max}`);
  }
}
process.exit(failed ? 1 : 0);

// lib/allure.mjs — a zero-dependency allure2 adapter for node:test
// (examples/demo/tests/js — openspec: add-example-suites).
//
// Tests import describe/test plus the metadata helpers from here; the
// custom reporter (lib/allure_reporter.mjs) imports the SAME module
// instance (the suite runs with `node --test --test-isolation=none`,
// so tests and reporter share one process and one ESM cache).
//
// Why the wrappers: node:test events reach a custom reporter BUFFERED —
// every test body can finish before the reporter sees its first
// test:pass — so metadata cannot ride a FIFO. Instead each wrapped
// test owns a record keyed by its name (TestContext.name; keep names
// unique within the suite), and an AsyncLocalStorage scopes every
// helper call (label/attach/step/withRetries) to the running test even
// across awaits. The reporter pops the record by name when the test's
// pass/fail event finally arrives.
//
// What the adapter produces (the pytest-rerunfailures + allure-pytest
// shapes Testorama ingests natively — internal/ingest/allure2.go):
//   * labels from describe ancestry (parentSuite/suite/subSuite, the
//     allure jest mapping) + explicit epic/feature/story/severity/tags
//   * parameters + a distinct ALLURE_ID per parameterized variant
//   * attachment files written next to the results, referenced by
//     {name, source, type}
//   * nested step trees with status + wall time
//   * one result file PER retry attempt (same historyId) — a retry
//     chain; flaky when attempts disagree
//
// Parity target: examples/demo/tests/python (same status palette, same matrix,
// same attachment flavors) — see examples/README.md.

import { AsyncLocalStorage } from 'node:async_hooks';
import { createHash, randomUUID } from 'node:crypto';
import { mkdirSync, writeFileSync } from 'node:fs';
import { extname } from 'node:path';

import {
  describe as nodeDescribe,
  test as nodeTest,
} from 'node:test';

// The results dir: allure2 shape, gitignored, wiped fresh by the
// reporter at run start (deterministic re-runs).
export const RESULTS_DIR = process.env.JS_ALLURE_DIR || '.allure-results';

// Shared state with the reporter (single module instance — see header).
export const state = {
  // Metadata per test, keyed by test name; the reporter pops on
  // the test's completion event.
  records: new Map(),
  // Describe identities by `${file}:${line}` (from enqueue events) —
  // lets the reporter ignore describe blocks' own pass/fail events.
  suites: new Map(),
};

const als = new AsyncLocalStorage(); // { record } for the running test

function newRecord() {
  return { labels: [], parameters: [], attachments: [], steps: [], attempts: [] };
}

// Current test's record — inside a wrapped test body (helpers only).
function record() {
  const store = als.getStore();
  if (!store) throw new Error('allure helpers must be called inside a test (import test/describe from lib/allure.mjs)');
  return store.record;
}

// --- describe/test wrappers -------------------------------------------

let describeStack = []; // outermost first; correct at test() call time
// because a describe body runs synchronously through the registration
// below when node:test executes it.

export function describe(name, fn) {
  nodeDescribe(name, () => {
    describeStack = [...describeStack, name];
    try {
      fn();
    } finally {
      describeStack = describeStack.slice(0, -1);
    }
  });
}

// test(name, fn) | test(name, options, fn) — same signatures as
// node:test. The wrapper owns the record + the AsyncLocalStorage
// scope; the record is keyed eagerly by NAME at call time (a skipped
// test's body never runs — inside the describe body — so nothing can
// wait for the callback), and ancestry is captured at CALL time too
// (the stack is popped again by the time node:test invokes the body).
export function test(name, optsOrFn, fnOrNone) {
  const opts = fnOrNone === undefined ? {} : optsOrFn;
  const fn = fnOrNone === undefined ? optsOrFn : fnOrNone;
  const ancestry = [...describeStack];
  const rec = newRecord();
  rec.ancestry = ancestry;
  state.records.set(name, rec);
  nodeTest(name, opts, (t, ...rest) => als.run({ record: rec }, () => fn(t, ...rest)));
}

// --- labels ----------------------------------------------------------

export function label(name, value) {
  record().labels.push({ name, value: String(value) });
}

export const epic = (v) => label('epic', v);
export const feature = (v) => label('feature', v);
export const story = (v) => label('story', v);
export const owner = (v) => label('owner', v);
export const severity = (v) => label('severity', v);
export function tag(...values) {
  for (const v of values) label('tag', v);
}
// ALLURE_ID: the strongest case-identity signal (stable-key chain hit
// #1) — the python matrix sets it per combo so variants never collapse.
export function allureId(v) {
  label('ALLURE_ID', v);
}

export function parameter(name, value) {
  record().parameters.push({ name, value: String(value) });
}

// --- attachments -----------------------------------------------------

const EXT_BY_TYPE = new Map([
  ['text/plain', 'txt'],
  ['application/json', 'json'],
  ['text/csv', 'csv'],
  ['text/html', 'html'],
  ['image/png', 'png'],
]);

export function attach(name, content, type = 'text/plain') {
  const ext = EXT_BY_TYPE.get(type) || extname(name).slice(1) || 'txt';
  const source = `${randomUUID()}-attachment.${ext}`;
  const body = typeof content === 'string' ? content : JSON.stringify(content, null, 2);
  mkdirSync(RESULTS_DIR, { recursive: true });
  writeFileSync(`${RESULTS_DIR}/${source}`, body);
  record().attachments.push({ name, source, type });
}

// --- steps -----------------------------------------------------------

// step('name', fn): records a nested step; a thrown error marks the
// step broken (and propagates, failing the test) — the allure shape.
export async function step(name, fn) {
  const rec = record();
  const start = Date.now();
  const entry = { name, status: 'passed', stage: 'finished', start, stop: start, steps: [], attachments: [] };
  const parentStack = step._stack?.get(rec) || [];
  try {
    step._stack ??= new Map();
    step._stack.set(rec, [...parentStack, entry]);
    await fn();
  } catch (err) {
    entry.status = 'broken';
    entry.statusDetails = { message: String(err.message || err) };
    throw err;
  } finally {
    entry.stop = Date.now();
    step._stack.set(rec, parentStack);
    const sink = parentStack.length ? parentStack[parentStack.length - 1].steps : rec.steps;
    sink.push(entry);
  }
}

// --- retries (the flaky palette) --------------------------------------

// withRetries(maxAttempts, attemptFn): runs attemptFn (attempt number
// in) until it passes or attempts run out. Every FAILED attempt is
// recorded; the reporter emits one result file per recorded attempt
// plus the final outcome — a retry chain with a stable historyId, the
// pytest-rerunfailures shape.
export async function withRetries(maxAttempts, attemptFn) {
  const rec = record();
  for (let attempt = 1; attempt <= maxAttempts; attempt++) {
    const start = Date.now();
    try {
      await attemptFn(attempt);
      return; // passed — node:test sees a pass; earlier attempts stay recorded
    } catch (err) {
      rec.attempts.push({
        status: 'failed',
        message: String(err.message || err),
        trace: String(err.stack || ''),
        start,
        stop: Date.now(),
      });
      if (attempt === maxAttempts) throw err;
    }
  }
}

// --- identity ---------------------------------------------------------

// historyId/testCaseId: sha256 over fullName + canonical parameters —
// one stable identity per case (and per parameterized variant), the
// same recipe examples/demo/tests/python/conftest.py rewrites allure-pytest ids
// with. 32 hex chars, the length allure adapters ship.
export function historyIdFor(fullName, parameters = []) {
  const material = fullName + '\0' + parameters
    .map((p) => `${p.name}=${p.value}`)
    .sort()
    .join('|');
  return createHash('sha256').update(material).digest('hex').slice(0, 32);
}

// --- seeded RNG (DEMO_SEED parity with the python suite) --------------

export function seededRng(seedEnv = process.env.JS_SEED || process.env.DEMO_SEED) {
  // mulberry32 — tiny, deterministic, good enough for demo flakes.
  // Default 8: the flaky test's first draw strikes, the retry passes
  // (a deterministic retry chain, like DEMO_SEED=3 does for python).
  let a = Number.parseInt(seedEnv || '8', 10) >>> 0;
  return () => {
    a = (a + 0x6d2b79f5) | 0;
    let t = Math.imul(a ^ (a >>> 15), 1 | a);
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

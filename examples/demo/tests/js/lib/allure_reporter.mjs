// lib/allure_reporter.mjs — a node:test reporter that writes allure2
// result JSONs (examples/demo/tests/js — openspec: add-example-suites).
//
// Run:
//   node --test --test-isolation=none \
//        --test-reporter=./lib/allure_reporter.mjs test_demo.mjs
//
// --test-isolation=none is the load-bearing flag: tests and this
// reporter share one process, so lib/allure.mjs's module state (the
// per-test metadata records) is visible here — that is the whole
// adapter. Events arrive BUFFERED (bodies can all finish before the
// first event reaches this loop), so nothing here depends on event
// timing: each completion event pops its test's record by name.
//
// The reporter:
//   1. takes describe ancestry from the record (captured at
//      registration by the lib wrappers) → parentSuite/suite/subSuite,
//   2. classifies failures: AssertionError → "failed", anything else →
//      "broken" (the allure vocabulary split; node:test reports both as
//      plain failures with the real error on `cause`),
//   3. emits ONE result file per recorded retry attempt plus the final
//      outcome (same historyId → Testorama chains them as retries and
//      flags flaky when they disagree),
//   4. writes files as `${seq}-${uuid}-result.json` — the seq prefix
//      keeps upload order chronological (batches upload alphabetically,
//      like every allure watcher).
//
// It also prints a compact spec-style line per test (single reporter,
// no interleaving) and environment.properties at the summary event.

import { mkdirSync, rmSync, writeFileSync } from 'node:fs';
import { platform, release, version as nodeVersion } from 'node:os';
import { randomUUID } from 'node:crypto';

import { RESULTS_DIR, historyIdFor, state } from './allure.mjs';

// Wipe + recreate: deterministic re-runs (the python suite's just
// recipes do the same wipe before each cycle).
rmSync(RESULTS_DIR, { recursive: true, force: true });
mkdirSync(RESULTS_DIR, { recursive: true });

let seq = 0;
const counts = { passed: 0, failed: 0, broken: 0, skipped: 0, flaky: 0, files: 0 };

const key = (d) => `${d.file}:${d.line}`;

function writeResult(record) {
  const name = `${String(++seq).padStart(4, '0')}-${randomUUID()}-result.json`;
  writeFileSync(`${RESULTS_DIR}/${name}`, JSON.stringify(record));
  counts.files++;
}

function ancestryToSuiteLabels(ancestry) {
  if (!ancestry.length) return [];
  const [parentSuite, suite, ...rest] = ancestry;
  const labels = [];
  if (ancestry.length >= 2) labels.push({ name: 'parentSuite', value: parentSuite });
  labels.push({ name: 'suite', value: ancestry.length >= 2 ? suite : parentSuite });
  if (rest.length) labels.push({ name: 'subSuite', value: rest.join('/') });
  return labels;
}

function emitResult({ name, ancestry, durationMs, status, message, trace, pending }) {
  const fullName = [...ancestry, name].join(' > ');
  const stop = Date.now();
  const start = stop - Math.round(durationMs ?? 0);
  const parameters = pending.parameters;
  const labels = [
    ...ancestryToSuiteLabels(ancestry),
    ...pending.labels,
    { name: 'language', value: 'javascript' },
    { name: 'framework', value: 'node:test' },
  ];
  const base = {
    name,
    fullName,
    historyId: historyIdFor(fullName, parameters),
    testCaseId: historyIdFor(fullName, parameters),
    status,
    stage: 'finished',
    start,
    stop,
    parameters,
    labels,
    attachments: pending.attachments,
  };
  if (message || trace) base.statusDetails = { message: message || '', trace: trace || '' };
  if (pending.steps.length) base.steps = pending.steps;
  // Retry chain: every recorded failed attempt becomes its own result
  // file (same historyId), THEN the final outcome — chronological via
  // the seq filename prefix.
  for (const attempt of pending.attempts) {
    writeResult({
      ...base,
      status: attempt.status,
      statusDetails: { message: attempt.message, trace: attempt.trace },
      start: attempt.start,
      stop: attempt.stop,
      steps: [],
      attachments: [],
    });
  }
  writeResult({ ...base, uuid: randomUUID() });
}

// node:test reports assertion and runtime failures identically; the
// real error rides `cause` (an Error instance in-process).
function classifyFailure(data) {
  const err = data.details?.error?.cause ?? data.details?.error ?? {};
  const message = String(err.message ?? 'test failed');
  const trace = String(err.stack ?? '');
  const isAssertion = err.code === 'ERR_ASSERTION' || err.name === 'AssertionError';
  return { status: isAssertion ? 'failed' : 'broken', message, trace };
}

export default async function* allureReporter(source) {
  let out = '';
  for await (const event of source) {
    const { type, data } = event;
    if (type === 'test:enqueue' && data.type === 'suite') {
      state.suites.set(key(data), data.name);
      continue;
    }
    if (type !== 'test:pass' && type !== 'test:fail' && type !== 'test:skip') continue;
    if (state.suites.has(key(data))) continue; // describe blocks are not results

    const pending = state.records.get(data.name) ?? {
      labels: [], parameters: [], attachments: [], steps: [], attempts: [], ancestry: [],
    };
    state.records.delete(data.name);
    const durationMs = data.details?.duration_ms;
    let line;
    let status;
    let message = '';
    let trace = '';
    if (type === 'test:pass' && !data.skip) {
      counts.passed++;
      status = 'passed';
      line = `✔ ${data.name}`;
    } else if (data.skip || type === 'test:skip') {
      // node:test reports SKIPPED tests as test:pass with a `skip`
      // reason riding the event — split them back out here.
      counts.skipped++;
      status = 'skipped';
      message = data.skip || 'skipped';
      line = `↓ ${data.name} (${message})`;
    } else {
      ({ status, message, trace } = classifyFailure(data));
      if (status === 'failed') counts.failed++; else counts.broken++;
      line = `✘ ${data.name} [${status}] ${message.split('\n')[0]}`;
    }
    emitResult({
      name: data.name,
      ancestry: pending.ancestry ?? [],
      durationMs,
      status,
      message,
      trace,
      pending,
    });
    if (pending.attempts.length > 0 && status === 'passed') counts.flaky++;
    out += `${line}\n`;
  }
  // environment.properties — the test-run properties surface (python parity).
  const seed = process.env.JS_SEED || process.env.DEMO_SEED || '8';
  writeFileSync(
    `${RESULTS_DIR}/environment.properties`,
    [
      'demo.suite=js-node-test',
      `demo.seed=${seed}`,
      `node.version=${nodeVersion}`,
      `platform=${platform()} ${release()}`,
      'allure.adapter=examples/demo/tests/js custom reporter',
      'serial_number=SN-DEMO-42',
      '',
    ].join('\n'),
  );
  const total = counts.passed + counts.failed + counts.broken + counts.skipped;
  out += `\njs-suite: passed=${counts.passed} failed=${counts.failed} broken=${counts.broken}`
    + ` skipped=${counts.skipped} flaky=${counts.flaky} total=${total}`
    + ` → ${counts.files} result files in ${RESULTS_DIR}/\n`;
  yield out;
}

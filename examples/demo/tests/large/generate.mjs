#!/usr/bin/env node
// generate.mjs — the Testorama large example suite (examples/demo/tests/large —
// openspec: add-example-suites).
//
// A deterministic generator: hundreds of test cases across SIX
// hierarchy label levels, mixed statuses, parameterized axes, retry
// chains — the volume a real dogfooding project produces, in one
// command:
//
//   node generate.mjs [--seed 42] [--out .allure-results]
//
// SAME SEED = SAME REPORT, byte for byte: every choice (statuses,
// names, durations, ids) draws from a seeded mulberry32 stream, and
// timestamps derive from a fixed epoch — not the clock. Regenerate
// with the same seed and you get identical files; change the seed and
// you get a different-but-statistically-equal suite.
//
// Shape (what the suite exercises):
//   * hierarchy: epic > feature > story (behaviors tree) AND
//     parentSuite > suite > subSuite (suites tree) plus package —
//     six label levels; the trees, the lazy loading and the grouped
//     charts all get real depth to walk
//   * volume: 4 epics × 3 features × 3 stories × ~10 cases ≈ 360+
//     cases — the results list paginates (default page 50), keyset
//     cursors kick in, the tree expands level by level
//   * statuses: ~78% passed, 8% failed, 6% broken, 6% skipped
//     (seeded draws)
//   * parameterized axes: every story carries a matrix case with a
//     2-value browser axis (parameters + distinct historyIds)
//   * retries/flakes: ~6% of the passing cases get a failed first
//     attempt (same historyId → retry chains; flaky where they
//     disagree)
//   * attachments: failed/broken cases carry a text log; every 7th
//     case a JSON payload — the report loads real bytes
//
// The result files are plain allure2 JSON (internal/ingest/allure2.go
// is the parser): uuid, historyId, labels, parameters, attachments —
// valid for ANY ingest lane (upload, watch, remote import). Upload
// with the watcher: `just examples large` (generate + upload + report
// URL in one command), or manually:
//
//   testorama watch --once --api-url http://127.0.0.1:8670 \
//     --project examples-large --testrun-ref large-42 \
//     --results-dir examples/demo/tests/large/.allure-results

import { createHash } from 'node:crypto';
import { mkdirSync, rmSync, writeFileSync } from 'node:fs';
import { parseArgs } from 'node:util';

const { values: args } = parseArgs({
  options: {
    seed: { type: 'string', default: '42' },
    out: { type: 'string', default: '.allure-results' },
  },
});
const SEED = Number.parseInt(args.seed, 10) >>> 0;
const OUT = args.out;

// --- seeded RNG (the determinism core) ---------------------------------

function mulberry32(seed) {
  let a = seed;
  return () => {
    a = (a + 0x6d2b79f5) | 0;
    let t = Math.imul(a ^ (a >>> 15), 1 | a);
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}
const rng = mulberry32(SEED);
const pick = (arr) => arr[Math.floor(rng() * arr.length)];
const chance = (p) => rng() < p;

// --- deterministic identity --------------------------------------------

const sha = (s) => createHash('sha256').update(s).digest('hex');

const historyIdFor = (fullName, parameters) =>
  sha(`${fullName}\0${parameters.map((p) => `${p.name}=${p.value}`).sort().join('|')}`).slice(0, 32);

// uuid v4-shaped, from the seeded stream — deterministic per call order.
function uuid() {
  const hex = (n) => Math.floor(rng() * 16 ** n).toString(16).padStart(n, '0');
  return `${hex(8)}-${hex(4)}-4${hex(3)}-a${hex(3)}-${hex(12)}`;
}

// Fixed epoch + deterministic offsets: byte-identical regeneration.
const BASE_MS = Date.UTC(2026, 10, 9, 9, 0, 0); // 2026-11-09T09:00:00Z
let clock = BASE_MS;
const tick = () => (clock += 40 + Math.floor(rng() * 420));

// --- the world: domains, components, names ------------------------------

const EPICS = [
  { epic: 'Commerce Platform', suites: ['Storefront', 'Checkout', 'Catalog'] },
  { epic: 'Fleet Telemetry', suites: ['Ingest Gateway', 'Stream Core', 'Alerting'] },
  { epic: 'Media Pipeline', suites: ['Transcoders', 'Delivery Edge', 'Asset Store'] },
  { epic: 'Identity & Access', suites: ['Login Flows', 'Token Service', 'Admin Console'] },
];

const FEATURES = ['Core', 'Integrations', 'Performance'];

const STORIES = [
  'happy path', 'error handling', 'retry semantics', 'pagination', 'idempotency',
  'concurrency', 'backpressure', 'schema evolution', 'observability', 'access control',
  'cache invalidation', 'failure isolation',
];

const VERBS = ['validates', 'renders', 'streams', 'rejects', 'throttles', 'exports', 'resumes',
  'compacts', 'routes', 'archives', 'verifies', 'indexes', 'rotates', 'reconciles', 'dedupes'];
const THINGS = ['payload shape', 'cursor stability', 'quota headers', 'retry backoff',
  'idempotency keys', 'shard assignment', 'schema drift', 'metric cardinality', 'token expiry',
  'cache keys', 'dead letters', 'manifest integrity', 'rate limits', 'bulk inserts',
  'webhook signatures', 'attachment bytes', 'report snapshots', 'migration ordering'];

const OWNERS = ['team-atlas', 'team-borealis', 'team-cascade', 'team-delta', 'team-ember'];
const SEVERITIES = ['blocker', 'critical', 'normal', 'minor', 'trivial'];
const ENVS = ['staging', 'prod-eu', 'prod-us', 'canary'];
const BROWSERS = ['chromium', 'firefox'];

const FAIL_MESSAGES = [
  (t) => `assertion failed: ${t} produced an unexpected value (expected fixture drift, seed-bound)`,
  (t) => `${t}: off-by-one in the cursor window — got 51 rows for a page of 50`,
  (t) => `timeout after 30s waiting for ${t} to converge (deterministic, seeded)`,
];
const BROKEN_MESSAGES = [
  (t) => `infrastructure error: connection refused while exercising ${t} (sandbox endpoint down)`,
  (t) => `panic simulated: nil dereference in the ${t} harness (broken, not an assertion)`,
  (t) => `dependency unavailable: fixture service for ${t} did not boot`,
];
const SKIP_REASONS = [
  (t) => `${t} is behind the feature flag LARGE_FEATURE_PREVIEW (skips until enabled)`,
  (t) => `${t} only applies to the prod topology — skipped on this axis`,
  (t) => `${t} awaits the v2 schema rollout (tracked; skips for now)`,
];

// --- generation ---------------------------------------------------------

rmSync(OUT, { recursive: true, force: true });
mkdirSync(OUT, { recursive: true });

let seq = 0;
const counts = { passed: 0, failed: 0, broken: 0, skipped: 0, flaky: 0, files: 0, attempts: 0 };
const levelCounts = new Map(); // label level -> distinct values

function note(level, value) {
  const k = `${level}::${value}`;
  if (!levelCounts.has(k)) levelCounts.set(k, 0);
  levelCounts.set(k, (levelCounts.get(k) || 0) + 1);
}

function writeResult(record) {
  const name = `${String(++seq).padStart(4, '0')}-${uuid()}-result.json`;
  writeFileSync(`${OUT}/${name}`, JSON.stringify(record));
  counts.files++;
}

function emitCase({ epic, feature, story, suite, subSuite, pkg, name, status, parameters = [], attempts = [] }) {
  const fullName = `${epic} > ${feature} > ${story} > ${name}`;
  const labels = [
    { name: 'epic', value: epic },
    { name: 'feature', value: feature },
    { name: 'story', value: story },
    { name: 'parentSuite', value: `${epic} Domain` },
    { name: 'suite', value: suite },
    { name: 'subSuite', value: `${subSuite} (${feature})` },
    { name: 'package', value: pkg },
    { name: 'severity', value: pick(SEVERITIES) },
    { name: 'owner', value: pick(OWNERS) },
    { name: 'env', value: pick(ENVS) },
    { name: 'language', value: 'javascript' },
    { name: 'framework', value: 'testorama large generator' },
  ];
  for (const l of labels) note(l.name, l.value);

  const hist = historyIdFor(fullName, parameters);
  const base = (status, message, start) => ({
    name,
    fullName,
    historyId: hist,
    testCaseId: hist,
    status,
    stage: 'finished',
    start,
    stop: start + 8 + Math.floor(rng() * 900),
    parameters,
    labels,
    statusDetails: message ? { message, trace: '' } : undefined,
  });

  // Retry chain: the failed attempts first (same historyId), then the
  // final outcome — chronological via the seq filename prefix.
  for (const a of attempts) {
    writeResult({ ...base(a.status, a.message, a.start), uuid: uuid() });
    counts.attempts++;
  }
  const thing = name.replace(/^[a-z]+ (the )?/, '');
  let msg;
  if (status === 'failed') msg = pick(FAIL_MESSAGES)(thing);
  else if (status === 'broken') msg = pick(BROKEN_MESSAGES)(thing);
  else if (status === 'skipped') msg = pick(SKIP_REASONS)(thing);
  const start = tick();
  const record = { ...base(status, msg, start), uuid: uuid() };

  // Attachments: logs on failures (the first thing you reach for), a
  // JSON payload on every 7th case — real bytes for the report viewer.
  if (status === 'failed' || status === 'broken') {
    const source = `${uuid()}-attachment.txt`;
    writeFileSync(
      `${OUT}/${source}`,
      `[${new Date(start).toISOString()}] ${name}\nstatus=${status}\nsuite=${suite}/${subSuite}\n`
      + `retries=${attempts.length}\nhint=deterministic fixture (seed ${SEED})\n`,
    );
    record.attachments = [{ name: 'case-log.txt', source, type: 'text/plain' }];
  } else if (seq % 7 === 0) {
    const source = `${uuid()}-attachment.json`;
    writeFileSync(
      `${OUT}/${source}`,
      JSON.stringify({ case: name, seed: SEED, window: { rows: 50, cursor: 'opaque' } }, null, 2),
    );
    record.attachments = [{ name: 'case-context.json', source, type: 'application/json' }];
  }
  writeResult(record);
  counts[status]++;
  if (attempts.length > 0 && status === 'passed') counts.flaky++;
}

const caseName = () => `${pick(VERBS)} ${pick(THINGS)}`;

// A seeded roll → the status palette (~78/8/6/6), in one place.
const statusForRoll = (roll) => {
  if (roll < 0.78) return 'passed';
  if (roll < 0.86) return 'failed';
  if (roll < 0.92) return 'broken';
  return 'skipped';
};

for (const e of EPICS) {
  for (let f = 0; f < FEATURES.length; f++) {
    const feature = FEATURES[f];
    const suite = e.suites[f];
    for (let s = 0; s < 3; s++) {
      // Stories distinct within an epic+feature (draws without
      // replacement): a repeated story name would merge two areas' case
      // namespaces and risk historyId collisions across areas.
      if (s === 0) e._storyPool = [...STORIES];
      const story = e._storyPool.splice(Math.floor(rng() * e._storyPool.length), 1)[0];
      const subSuite = `Area ${s + 1}`;
      const pkg = `com.acme.${epicSlug(e.epic)}.${feature.toLowerCase()}.story${s + 1}`;
      const ctx = { epic: e.epic, feature, story, suite, subSuite, pkg };

      // Names unique within a story: draws without replacement — a
      // duplicate name inside one story would collide the historyId and
      // chain as a bogus retry (the suite's identity material is
      // fullName + parameters).
      const used = new Set();
      const uniqueName = () => {
        let n = caseName();
        let guard = 0;
        while (used.has(n) && guard++ < 500) n = caseName();
        used.add(n);
        return n;
      };

      // 9 plain cases per story, seeded statuses.
      for (let c = 0; c < 9; c++) {
        const name = uniqueName();
        const status = statusForRoll(rng());
        // ~6% of passing cases flake first (failed attempt → retry chain)
        const attempts = status === 'passed' && chance(0.06)
          ? [{ status: 'failed', message: `transient strike on ${name} (seeded flake, attempt 1)`, start: tick() }]
          : [];
        emitCase({ ...ctx, name, status, attempts });
      }

      // The parameterized matrix case: a browser axis × 2 — distinct
      // historyIds per variant (parameters feed the identity hash).
      const matrixName = uniqueName();
      for (const browser of BROWSERS) {
        const roll = rng();
        let status = 'passed';
        if (roll >= 0.9) status = 'skipped';
        else if (roll >= 0.8) status = 'failed';
        emitCase({
          ...ctx,
          name: `${matrixName} [${browser}]`,
          status,
          parameters: [{ name: 'browser', value: browser }],
        });
      }
    }
  }
}

function epicSlug(s) { return s.toLowerCase().replace(/[^a-z0-9]+/g, '-'); }

// Context files: environment.properties (run properties) + executor.json
// (CI context — external_ref becomes "large-suite-<seed>#1").
writeFileSync(
  `${OUT}/environment.properties`,
  [
    'demo.suite=large-generator',
    `demo.seed=${SEED}`,
    'generator=examples/demo/tests/large/generate.mjs',
    'hierarchy=epic>feature>story + parentSuite>suite>subSuite + package',
    'serial_number=SN-DEMO-42',
    '',
  ].join('\n'),
);
writeFileSync(
  `${OUT}/executor.json`,
  `${JSON.stringify({
    name: 'testorama-examples',
    type: 'testorama',
    buildName: `large-suite-${SEED}`,
    buildOrder: 1,
    reportName: `Large example suite (seed ${SEED})`,
  }, null, 2)}\n`,
);

const total = counts.passed + counts.failed + counts.broken + counts.skipped;
const levels = [...new Set([...levelCounts.keys()].map((k) => k.split('::')[0]))]
  .map((l) => {
    const values = new Set([...levelCounts.keys()].filter((k) => k.startsWith(`${l}::`)).map((k) => k.split('::')[1]));
    return `${l}(${values.size})`;
  });
console.log(`large-suite: seed=${SEED} cases=${total} files=${counts.files}`);
console.log(`  statuses: passed=${counts.passed} failed=${counts.failed} broken=${counts.broken} skipped=${counts.skipped}`
  + ` flaky=${counts.flaky} (retry attempts beyond the final: ${counts.attempts})`);
console.log(`  hierarchy levels (${levels.length}): ${levels.join(' · ')}`);
console.log(`  → ${OUT}/ (environment.properties + executor.json included)`);

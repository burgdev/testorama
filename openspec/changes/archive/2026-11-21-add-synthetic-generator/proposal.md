# The synthetic test-run generator: the scale fixture

## Why (the owner, 2026-11-21, verbatim)

"Create a huge test run example. A run with 4000 results, around 1 GB
one run. Deep hierarchy (different levels). Many attachments (small
and large (eg pictures and video). Auto generate much of it. Results
often random. Between 0 and 20% fails/broken. 0-5% skipped.

Add labels used for grouping, eg serial number with 8 different
numbers (per run) and platform (also per run). Others are different
inside a run ..

Make sure to have many setup and teardown. Use metrics and test
descriptions (raw and some html).

It needs to run fast. Most images should be different (not all). So
we can not dedupe all, but some runs of course.

Language I don't care, use something which is fast and let u with
little code generate this suite. Also retries should be supported,
some tests should have retries, up to 3. Make number of retries a
parameter for the run."

## What Changes

A generator producing Allure2-results directories (the ingest-native
format; the demo/import/volume-watch paths all consume it):

1. THE TOOL: examples/synthetic/gen (Go — fast, zero deps beyond
   stdlib, one binary; `go run ./examples/synthetic/gen`), writing a
   results dir + attachments to disk.
2. THE SHAPE: -results N (default 4000); deep hierarchy — suites ->
   stories -> sub-stories with varied depth (3-6 levels, the labels
   suite/story/subStory/subSuite mixed per case); ~1GB per run by
   default via the attachment mix; statuses seeded-random: failed/
   broken drawn from a 0-20% band (the -failrate flag), skipped 0-5%
   (-skiprate), the rest passed.
3. THE ATTACHMENTS: many per run — small (KB text logs), medium
   (100KB-5MB images), large (10-80MB videos); MOST images unique
   (seeded noise — cheap: generated pattern buffers, not crypto) with
   a controlled duplicate fraction (-dupfrac, e.g. 10% reuse one of a
   few base images) so dedup finds some, never all.
4. THE LABELS: per-RUN constants — serial number drawn from 8 values
   (-serials 8) and platform (a small set, -platforms) stamped on
   every result; per-RESULT variance — owner, severity, epic/feature/
   story tags, host, thread drawn per case so in-run grouping has
   variety.
5. THE STEPS: many setup/teardown — beforeAll/beforeEach/afterEach/
   afterAll stage entries per case (the allure2 'stage' field), some
   failing setups cascading to broken results.
6. THE METRICS + DESCRIPTIONS: metrics (name/value/unit, a few per
   result) and descriptions — raw text AND descriptionHtml (valid
   minimal html) mixed per case.
7. THE RETRIES: -retries K (0-3, default 0) — a fraction of the
   failed tests emit retry historyId chains (the same historyId with
   earlier failed attempts then a final outcome), K the max chain
   length, honoring the ingest's clone-skip law (identical
   historyId+start+stop never duplicates).
8. THE SPEED: all-local generation (no network), streaming writes,
   image bytes from seeded PRNG into shared buffers — a 1GB run in
   well under a minute on this box (a gate).
9. THE DOC: examples/synthetic/README.md — the flags, a sizing table,
   the ingest one-liner (testo upload / the volume watch).

## Capabilities

ingest: the synthetic generator produces scale fixtures for testing
ingest, storage, grouping, dashboards, and GC at the 4000-result/1GB
shape with controlled randomness.


## The owner's refinements (2026-11-21, verbatim)

1. "testo run should still work?" — both paths verified: testo
   upload on the finished dir AND testo run WRAPPING the generator
   (-d dir -- gen ...) with results streaming live.
2. "Then u can make it even a bit more generic and use a upper limit
   as argument. I could also generate 10000." — -results takes any
   N; -budget caps total attachment bytes.
3. "Use proper go traces." — goroutine headers, file.go:line,
   panics; the shapes the fingerprint normalizer eats.
4. "Retries only until it passes." — flaky chains fail..pass; a
   minority exhaust K re-executions and stay failed. K = RETRIES
   (a chain carries up to K+1 attempts).
5. "The percent number do not need to be exact, just around. In the
   end it must feel like a proper test run, e.g. always similar
   tests fail. Same defects, some new per run (not much).." — the
   series model: -series/-run, a stable known-failing core (same
   traces -> same fingerprints -> the same defects recurring), small
   churn (onset + geometric duration intervals so defects persist
   and heal, not flicker), a stable flaky population.

## The advisor's rulings (applied)

- VERDICT: GENERATOR. A thin real allure-go contract suite (~50
  tests, adapter fidelity) is a SEPARATE follow-up, not bundled.
- Case identities SHALL be unique per series (an assertion guards
  it; the WIP's 5x8x8 name space collides at scale).
- This fixture NEVER emits multiple parameter variants under one
  testCaseId (the retry-chaining/parameters identity gap is
  escalated to the owner as its own change).
- Attempts: strictly increasing starts, distinct uuids, distinct
  bytes (immune to both the allure3 clone-skip and allure2 content
  dedup). Re-uploading the same -seed/-run deduplicates BY DESIGN;
  -run advances buildOrder + timestamps.
- THE JITTER RULE: numeric jitter anywhere (NormalizeLine erases
  numbers); structural jitter only BETWEEN the top-3 and bottom-3
  surviving frames; message variance numeric-only; NEW defects from
  churn differ in WORDS (numeric differences merge into the
  existing defect).
- Trace shapes: testify-style puts Error Trace: FRAMES FIRST (the
  WIP's message-first windows key every assertion on its message);
  panic traces keep the realistic shared-toolchain tail (the
  normalizer's /go/src exclusion gap is REAL, spun off separately —
  the proof asserts defect counts under both top and auto anchors).
- Hierarchy: parentSuite>suite>subSuite + epic>feature>story; depth
  4-6 via dotted package; subStory dropped (not an Allure label).
- The clock anchor is a FIXED PAST date (the WIP's 2027 future
  anchor breaks retention); aged dashboards are NOT bought (runs
  order by server ingest time — the dev backdate seam is a separate
  follow-up).
- Setup/teardown ride the folded beforeStages/testStage/afterStages
  carrier (the ingest-native shape; the container-file format is
  unparsed).
- Also emitted: executor.json buildOrder per -run, environment
  .properties, links (issue/tms), parameters[].excluded,
  step-scoped attachments, matched attachment mimes. The
  statusDetails.flaky/known/muted flags render for realism but are
  NOT asserted (ingest drops them for allure2).

## Spun off separately (the ledger)

(a) retry chaining ignores parameter variants; (b) the normalizer's
Go-toolchain/vendor exclusion gaps; (c) the dev backdate seam for
aged dashboards; (d) the thin allure-go contract suite.

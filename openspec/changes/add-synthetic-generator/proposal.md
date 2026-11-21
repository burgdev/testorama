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

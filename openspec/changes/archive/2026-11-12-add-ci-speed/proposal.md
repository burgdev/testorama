# Proposal: add-ci-speed (the three-tier test ladder + SPA code splitting)

## Why (owner rulings, verbatim)

> "Do we need so many tests? Why are they slow? Ideally all tests together
> take max a few minutes. Maybe a longer full check on release."

plus the five test-strategy rulings (same session):

> "Can we not use the same DB for multiple tests, or create a baseline db
> which each test can use"
> "definitely run them in parallel wherever possible"
> "Do we have coverage measurements?"
> "We should not have multiple tests which do the same. Try to simplify it."
> "Integration tests should cover most, unit tests are less important"

(a) the full server suite needed ~100m at race on this box (the 20m CI
timeout failed); (b) the vite build warned about a ~600KB-gzip single
app chunk — lazy routes + a vendor split shave first-paint.

## What changes

### The three-tier suite (the owner's tier law)

- **TIER 1 `just test` (<5 min)**: all pure unit tests + web vitest +
  a curated ~20 smoke IT set (login, upload, report, tree, defects
  CRUD — `scripts/server-smoke-it.txt`, drift-guarded) + NO race.
- **TIER 2 `just check` (~15-20 min)**: Tier 1 + -race + the full
  ingest/query/db/auth packages + security sweeps (the slowest
  wall-clock server IT families carved out via
  `scripts/server-slow-it.txt` — the tier's tunable valve) + coverage
  (merged profile, total % printed). The PR gate.
- **TIER 3 `just release` (hours)**: everything + all IT files + e2e +
  journeys + dogfood + the full web gates + docs. The merge-to-main
  gate. The version cut moves to `just release cut` (it never ran
  tests; it tags).
- NO tests deleted — classified into tiers. CI maps (ci.yaml): Tier 3
  on merge to main, Tier 2 on PR (coverage profile uploaded as an
  artifact).

### Ruling 1 — baseline DB

ONE migrated baseline DB per test binary (`internal/server/
baseline_db_test.go`): newEnv copies it (~10ms) instead of running the
full migration chain per test. Migrated-but-EMPTY (no seeded rows —
every IT keeps its from-scratch semantics). `TESTORAMA_NO_BASELINE_DB=1`
opts out (bisection valve).

### Ruling 2 — parallel

`t.Parallel()` added to every IT that owns its state (isolated temp DB
+ dynamic ports): 487 server ITs across 96 files + the six heavy
non-server packages (query, snapshot, reports, version, tracker —
~400s serial → ~57s wall). Stays SERIAL by design: the env-mutating
families (os.Setenv users) and the process-global-state sharers
(upload-lease live plane, login rate limiter — proven by bisection,
not guessed). The shard battery bounds in-shard concurrency with
`-parallel` (SERVER_SHARD_PARALLEL, default 6 × 4 shards ≈ 24 live
envs).

### Ruling 3 — coverage

`go test -cover -coverprofile` wired into Tier 2: every battery shard
writes a profile, the recipe merges them with the rest-packages
profile into `$TMPDIR/cover-total.out` and prints the total. CI
uploads the profile as an artifact.

### Ruling 4 — deduplication (FOLLOW-UP LANE)

"reduce the server IT count from ~900 to ~500 without losing
assertion coverage" — the profiling table (tasks.md) identifies the
candidate families; consolidation needs per-family assertion review
and is deliberately NOT rushed into this lane (see tasks.md §5).

### Ruling 5 — integration-first (FOLLOW-UP LANE)

When consolidating: keep ITs, drop unit tests whose assertions an IT
already exercises. Same follow-up lane as ruling 4.

### SPA code splitting

Lazy routes for every view (routes.ts — already fully lazy at HEAD) +
vendor chunk split via closure-based `manualChunks`
(web/vite.config.ts: 'vendor-vue' + 'vendor' carry the entry's static
node_modules closure; substring-bucket splitting is banned — it caused
the production TDZ crash). Target: initial JS under 300KB gzipped —
measured 286.33KB (index 33.48 + vendor-vue 45.98 + vendor 206.87),
down from ~600KB single-chunk.

## Impact

justfile (the tier recipes), scripts/server-smoke-it.txt +
scripts/server-slow-it.txt (new manifests), .github/workflows/ci.yaml
(tier mapping + coverage artifact), internal/server ITs (t.Parallel +
baseline DB harness), internal/{query,snapshot,reports,version,tracker}
tests (t.Parallel), web/vite.config.ts (manualChunks). No behavior
change in production code.

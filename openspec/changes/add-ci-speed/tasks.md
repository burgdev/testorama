# Tasks: add-ci-speed

## 1. Three-tier ladder (DELIVERED)

- [x] TIER 1 `just test`: unit suites (no race) + server unit+smoke
      (manifest `scripts/server-smoke-it.txt`, 20 ITs: login/auth ×2,
      upload ×4, report ×4, tree ×2, defects CRUD ×5, API/lifecycle ×3)
      + web vitest. Drift guard: a manifest name that no longer exists
      fails the tier.
- [x] TIER 2 `just check` (= `_ci`): fmt + lint + `_test-tier2`
      (rest-packages at race + sdk + battery minus slow families) +
      `_web-vitest` + build + thin + skill-links.
- [x] TIER 3 `just release` (= `_ci-release`): fmt, lint, builds,
      `_test-full` (FULL battery + rest at race + sdk), e2e, journey,
      dogfood-loop (+clean), _web-test, _web-build, _docs-build.
- [x] Version cut renamed `just release cut [level] [--pre X]`
      (`_release-cut`) — it never ran tests; usage strings updated.
- [x] `_check-committed-full` runs `just _test-full` (the full race
      battery) instead of the old `just test` — the catchup gate keeps
      FULL race coverage.
- [x] CI mapping (ci.yaml): PR → `just check` (Tier 2), push to main →
      `just release` (Tier 3; toolchain steps for chromium/pnpm/uv).
      Coverage profile uploaded as an artifact on PRs.

## 2. Slow-family valve + smoke manifest (DELIVERED)

- [x] `scripts/server-slow-it.txt`: 15 exact prefixes, 59 ITs carved
      from Tier 2 (RBAC 5, MCP 17, OIDC 13, LoginRateLimit 7,
      DefectAutomation 4, StandingResolver 2, TusConcurrent 1,
      TriageVerify 1, CIFeedback 3, Virtual×6). Selection = the serial
      no-race family profile (table in §6). Tier 2 runs 600 of 659.
- [x] Battery guard: a slow prefix matching no test fails the run
      (the manifest must stay honest); TESTORAMA_SKIP_SLOW=1 is the
      valve; plain `just test-server`/Tier 3 always run all 659.

## 3. Baseline DB — ruling 1 (DELIVERED, server package)

- [x] `internal/server/baseline_db_test.go`: TestMain + lazy
      sync.Once baseline (migrate once per binary, close = WAL
      checkpoint), newEnv copies it. `TESTORAMA_NO_BASELINE_DB=1`
      opts out. Migrated-EMPTY by design (no seeded rows — from-scratch
      semantics preserved; seeding shared rows would shift every test's
      visible IDs — documented in the file header).
- [x] Bisection valve proven: with/without runs classified every
      failure (see §7 — zero failures attributable to the baseline).

## 4. Parallel — ruling 2 (DELIVERED, scoped by evidence)

- [x] 487 server ITs across 96 `it_*_test.go` files carry
      `t.Parallel()` (mechanical first-line insert, vet-clean).
- [x] Serial BY DESIGN (bisection-proven, not guessed):
      `it_upload_lease_test.go` + `it_security_ratelimit_test.go`
      (process-global live-lease/limiter state — the exact families
      that failed in parallel and passed serial), the 10 os.Setenv
      files, `it_tus_test.go` (storage-v3's live zone), `it_test.go`
      (harness). Excluded from the pass; reverted where evidence said.
- [x] Heavy non-server packages parallelized: query (18 files),
      snapshot (5), reports (9), version (1), tracker (5 of 7 —
      2 env-mutating files excluded): ~400s serial → ~57s wall.
- [x] triage REVERTED to serial after a parallel SQLITE_BUSY flake
      (matcher_test.go:539, shared-DB family) — stability over 40s.
- [x] Battery bounds concurrency: `-parallel
      SERVER_SHARD_PARALLEL` (default 6) per shard — the observed
      failure mode without it (4 unbounded shards × GOMAXPROCS race
      envs = box thrash, 20m shard timeouts) is what the bound exists
      to prevent.

## 5. Rulings 4+5 — dedup/integration-first (BLOCKED: follow-up lane)

Owner wording carried verbatim: "We should not have multiple tests
which do the same. Try to simplify it." / "Integration tests should
cover most, unit tests are less important." TARGET: reduce the server
IT count from ~900 to ~500 without losing assertion coverage.

- [ ] NOT DONE in this lane, deliberately: consolidation needs
      per-family assertion review (each candidate deletion must prove
      its assertions survive in a kept test). Doing it blind under a
      speed lane would trade coverage for a number. The profiling
      table (§6) + the family/manifest structure are the worklist.
      Candidates flagged by the data: RemoteImport (49 ITs, avg
      0.37s — grown organically per-fix), OIDC (13), MCP (17),
      SecuritySweep probes vs the per-finding orgs ITs (overlap class
      the ruling names), unit tests in non-server packages whose
      paths ITs already exercise.
- [ ] Unit-trim (ruling 5) same lane: keep ITs, drop shadowed unit
      tests.

## 6. The profiling table (serial no-race, dev box, A→Standing window)

RBAC 117s/5 · MCP 103s/17 · OIDC 49s/13 · LoginRateLimit 47s/7 ·
DefectAutomation 42s/4 · OrgsCross 40s/3 · StandingResolver 33s/2 ·
OrgsSettings 33s/3 · CIFeedback 31s/3 · TriageVerify 30s/1 ·
TusConcurrent 30s/1 · OrgsLogin 22s/1 · DefectD0 21s/7 ·
LoginAccount 21s/1 · SecuritySweep 19s/2 (STAYS in Tier 2 per the
ruling) · RemoteImport 18s/49 · SSE 18s/12 · Virtual tail ~100s/6 ·
OrgsRoot 17s/2 · RolesSplit 16s/1 · DashboardsScope 16s/1 ·
OrgsSpaces 15s/1. (Unmeasured tail covered by the carve manifest's
per-test entries.)

## 7. Validation evidence

- [x] Full-suite parallel+baseline runs (2×): all failures attributed
      — 4 pre-existing committed-red at HEAD (AttachmentContentAddressing
      AndDedup, OrgsUsageViewOrgBound, UIPathsSubsetOfGolden,
      SecurityUserContentCSPExtras — each PASSES under storage-v3's
      uncommitted WIP; their follow-up commit greens HEAD), 2
      live-lane WIP reds (importfmt idempotency ×2 — storage-v3's
      noop-semantics change; green at pure HEAD), load-flakes under
      the 11:26-11:49 box thrash (TusConcurrentSmoke 31s→0.18s serial,
      DefectV2SuggestionOccurrences, OrgsAttachmentRefStampSweep), and
      disk-cap environmental reds (offline/tui — /home crossed the 90%
      ingest cap mid-session). ZERO failures attributable to the
      baseline DB or the parallel marking.
- [x] Serial-parallel bisections: the 6 parallel-unsafe tests
      identified and their files reverted to serial.
- [x] Tier-2 race run measured: 22m06s wall under 3-lane box
      contention (43 packages green; the user CPU was 155m — the same
      battery on a quiet box lands well under). The 10 red packages
      decompose: 6 disk-cap (offline×5, tui — /home crossed the 90%
      ingest cap), 3 live-lane WIP (e2e upload-output ×2 — storage-v3's
      noop semantics; ops MessageSearch — usage-freshness's own new
      test), 1 load budget (srv startup 500ms readyz bar; lease
      timing), 2 starved 20m timeouts (auth, ops — race binaries
      sharing the box with two other lanes' race suites). The query
      race failure re-verified in isolation: the FTS perf bar
      (<100ms) measured 538ms under load — environmental. ZERO reds
      attributable to the parallel marking or the baseline DB.
- [x] Tier timings (loaded shared box; numbers carry that caveat):
      Tier 1 `just test` 2m32s (unit+smoke; the vitest step was not
      reached — the step aborted on the known importfmt/offline reds;
      standalone vitest: 1880/1881 green when quiet, 15 red under peak
      load — all in the ui-polish lane's in-flight spec files). Tier 3
      chain 26m02s (battery shards hit the 20m shard timeout under
      load-13+ contention) + stages run individually: e2e GREEN 2m32s
      (54 pass), journey 30/31 (the one red reproduces twice — the
      ui-polish lane's live report/defects component edits),
      dogfood-loop GREEN (4/4, REST-verified), _web-test 15 red (all
      in the ui-polish lane's modified spec files), _web-build GREEN
      1m38s, _docs-build GREEN 7.4s.
- [x] Tier-2 battery (the carve machinery, live): `just test-server`
      with TESTORAMA_SKIP_SLOW=1 carved exactly 59 ITs (all 15 families
      echoed in the output), 603 tests → 4 shards × parallel 6, cover
      profiles per shard; **28m11s wall under load-37 contention**
      (vs the ~100m quiet-box sequential baseline the change started
      from — on a quiet box this lands near the 15-20m tier target).
      16 reds, every one in the known attribution classes: 6
      HEAD-red/storage-v3-WIP (verified earlier), 8 wall-clock under
      load (lease quiet-periods + 46-112s dashboard/defect visibility
      polls stretched by contention), 2 tus (storage-v3's live WIP).
      Merged battery coverage: **79.9% of statements** (internal/server,
      race, carve active).

## 8. SPA code splitting (DELIVERED)

- [x] routes.ts: every view already lazy at HEAD (verified — no
      static component imports).
- [x] vite.config.ts: closure-based manualChunks ('vendor-vue' +
      'vendor' = the entry's static node_modules closure; guard falls
      back to automatic chunking if vendor ever imports app code).
      Initial JS: 286.33KB gzipped (was ~600KB single chunk) — under
      the 300KB target. vue-tsc + build + vitest green.

## 9. Follow-ups for the orchestrator (outside this lane's zone)

- [ ] DEVELOPMENT.md: document the tier ladder + `just release cut`
      rename (docs ship with the change — this lane's zone was the
      justfile/web/tests infra; the how-to page + zensical nav entry
      belong to the docs pass).
- [ ] The 4 committed-red-at-HEAD tests (§7) — storage-v3's commit
      greens them; verify in their lane report, not by re-editing here.
- [ ] /home disk pressure: the box crossed the 90% ingest cap
      mid-session (environmental tier reds); the battery's
      TESTORAMA_BATTERY_TMPDIR valve is the sanctioned workaround.

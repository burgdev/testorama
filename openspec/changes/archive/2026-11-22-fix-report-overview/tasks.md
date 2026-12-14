# Tasks

- [x] 1. The donut parity (proportions + separation)
- [x] 2. The unified status badge + the overview number row (the
      designer pass first)
- [x] 3. The fade law + the Failures cut-off
- [x] 4. The order menu relocation
- [x] 5. The skeleton placement fix
- [x] 6. The finished-run result cache (+ the reload timing proof)
- [x] 7. Gates: the pairs, the badge at three widths, the timings

## Retro-fix round (the sonnet review, FIX-FIRST — 6 fixes, applied)

1. **Error responses never carry the frozen headers** — the pre-check
   stamped ETag + max-age=300 before validation, so a 400/404/500 on a
   finished run cached the error for 5 min. Fix: the one JSON error
   writer (`writeJSON`, status ≥ 400) strips the ETag and forces
   `no-store`. Gate: `TestFinishedCacheErrorAnswersNeverCached`
   (bad-limit 400 ×3 surfaces + invisible-run 404 ×3, all asserting
   no-store + no validator).
2. **The SWR split-deployment bug** — revalidation called `api()` with
   the absolute url → `buildUrl` re-prepended `apiBase()` → every
   revalidation rejected (swallowed) and the stale entry lived
   forever. Fix: revalidate with the original path+params; the
   absolute URL stays the cache key only. Gate:
   `web/tests/reportCache.spec.ts` (the split-base case + same-origin
   no-regression + the sessionStorage key shape).
3. **The cache outlives the session** — `__resetReportCache` had no
   production caller. Fix: reportCache clears both tiers on
   `tor:keychange` (module-scope listener) AND `auth.logout()` clears
   explicitly before the keychange wave. Gate: the keychange spec.
4. **The etag's principal gap** — the hash omitted the visibility
   boundary. Fix: the hash folds the principal identity
   (kind:id, admins/none collapse to `unbounded`) + the resolved
   show-hidden flag; the client reset (fix 3) covers the browser-side
   sharing. Residual (recorded, not fixed here): the DETAIL path's
   `TestRunETag` and the HTTP fresh-window across auth changes are
   unchanged — ruling for the reviewer if they want more.
5. **The last inverted fades** — DashboardTabs' `.dtabs-list`/`.dchips`
   pair faded the edge that held nothing (`start`→`to right`). Fix:
   the corrected pair (`start`→`to left`), the EDGE LAW comment
   matching useScrollFades' contract.
6. **The evidence** — the three zai/ shots sharing md5 `b636ffb8…`
   were all LIGHT (luma 241): the builder set the bare `theme` mirror
   key, but the boot reads the prefs BUCKET. Fix: the builder seeds
   the bucket, verifies `html[data-theme]` before capture, and fails
   on byte-identical pairs; all four 1440 shots re-shot (distinct
   md5s; dark luma 32/31 vs light 241/240; vision-verified), the
   report shot now selects a result (distinct from the overview
   landing). The timing JSON states its target (`secondLoadDataMs <
   300`) and derives the predicate from that number (8.5ms → true);
   the full-reload wall clock ships as labeled context (334ms).

Gates: `TestFinishedRun*` + `TestFinishedCacheErrorAnswersNeverCached`
(-race, ok), `just web test` (vocab/token/vue-tsc/vitest/lint — the 4
pre-existing dashboardTabs failures and the untracked
`tests/visual/a11y.vis.ts` vue-tsc error are proven not-mine by A/B
stash), evidence scripts re-run against the embedded prod UI
(`just demo restart`).

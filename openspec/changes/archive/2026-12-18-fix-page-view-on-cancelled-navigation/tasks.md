# Tasks: fix-page-view-on-cancelled-navigation

THE LAWS, as this lane kept them: a private clone at `~/.tmp-ci/pageview-impl`
on `fix-page-view-on-cancelled-navigation`, branched from the spec's tip
`da607850` (the fold commit on `2e7cd1b6`) — `main` at `cb1906d0` is already
under it (fetched, merged: already up to date; this spec was written there);
the worktree READ-ONLY; logs under `~/.tmp-ci/pageview-impl-logs/`;
`TMPDIR=~/.tmp-ci`; a PRIVATE `web/node_modules` (a real directory, never a
symlink); every test through the devtool (`dev web test` whole; a focused
file by the recipe's own line, `pnpm exec vitest run <file> --maxWorkers=2`),
`dev lint` ONCE at the end; private ports, never 8670 or 8694; every server
started in the background with its pid recorded and stopped at the end. A4:
the specs state what a test pins and which mutants red; the mechanics are
the implementer's. The owner's standing word is in the proposal, verbatim.
The design is `design.md` (seven sections).

THE ZONE: `web/src/main.ts` (the call in `bootstrap()`),
`web/src/lib/analytics.ts` (the installer), `web/tests/analytics.spec.ts`
(the five-shape pin), `web/tests/spaceRouting.spec.ts` (the sequence's pin,
in the reversed-redirect describe). Nothing else under `web/src`; no
template, style or render path.

THE MASTER'S RULING (the review's equivalent, its record §2, taken when the
lane was dispatched): the check lives INSIDE `pageViewRoute` — widened to
`(to, _from?, failure?)` in `web/src/lib/analytics.ts` — and `main.ts`'s
line, `router.afterEach(pageViewRoute)`, is UNTOUCHED: the smaller diff, and
the subscription cannot regress by construction. Tasks 1.1 and 1.2 read
under it below; the pins install the production function either way, and
M1/M2 are edits to `analytics.ts` either way.

## 1. The subscription

- [x] 1.1 By the ruling: `pageViewRoute` itself is the subscription — widened to `(to, _from?: RouteLocationNormalizedLoaded, failure?: NavigationFailure | void)` (vue-router's own `NavigationHookAfter` types, a type-only import; the `to` signature, the name, the cells and the settings-section law unchanged) — with the check inside: `if (failure !== undefined) return`. No installer is exported. The module's header and the function's doc comment state the law: a page view is counted for a navigation that completed — cancelled, aborted and duplicated count none; a guard's redirect counts once, for the route it landed on.
- [x] 1.2 By the ruling: `web/src/main.ts` is byte-untouched (md5 `95162868…` before and after) — `router.afterEach(pageViewRoute)` stays, and with the widened function it hands the failure over by construction. The slot does not move (design §2's recommended slot was the installer's; the queued first-view observation stays queued, not pinned).
- [x] 1.3 Nothing else moves under `web/src`: the diff under it is `lib/analytics.ts` alone (the header sentence, the type import, the doc comment, the signature and the one check).
## 2. The pins (unit, on real routers)

- [x] 2.1 P1, the sequence: a third cell in the reversed-redirect describe
  of `web/tests/spaceRouting.spec.ts`, beside the race's pin, on
  `bootPending` with the chunk hold (the race cell's own mechanics), the
  shim loaded fresh with `window.umami` recording and the production
  function from that fresh module installed BEFORE the first landing: the
  views sent, in order, are the flat landing's (`project-space-redirect`),
  the fragment navigation's (`project-space-redirect`) and the report's
  (`testrun-report`) — exactly one for the report, the cancelled
  redirect's target never (design §4: the ordered list compared whole; a
  bare count of one passes the inverted mutant). The describe's header
  comment gains the pin and its two mutants. As built: the cell is LAST in
  the describe (`vi.resetModules()` makes the later `import()`s fresh
  copies); `bootPending` gained an optional `subscribe(router)`, called
  before the first landing; the cell also asserts the landing (the report
  record, `#rid`). Red on the tip: `project-space-redirect,
  project-space-redirect, testrun-report, testrun-report`.
- [x] 2.2 P2, the five shapes: a new describe in `web/tests/analytics.spec.ts`
  on a minimal real router (a memory history, a six-route table; each
  shape a fresh router; the shim loaded fresh by the file's `loadShim`
  idiom with `window.umami` recording; the production function from the
  same fresh module, by main.ts's own line): a plain navigation counts
  `a`, `b`; a navigation a later one supersedes counts none and the later
  one `c` (the earlier one held in a guard, released after the later
  lands); a navigation a guard refuses counts none (`a` alone after `x` is
  refused); a navigation to the page already shown counts none (`a`
  alone); a navigation a guard redirects counts one, for the route it
  landed on (`a`, `z`). Each list compared whole. As built: one cell per
  shape (a red line names its shape), the shape's own guard registered
  ahead of the subscription (main.ts's order), and each cell first proving
  its shape by the router's own verdict (`isNavigationFailure` of the
  cancelled/aborted/duplicated kind, or the landing). Red on the tip:
  superseded `c, b`; refused `a, x`; duplicated `a, a` (plain and
  redirected green on both: the controls).
- [x] 2.3 P3: the existing analytics cells green and unchanged (eight on `main` at `cb1906d0`: `12-baseline-analytics.log`); `tests/errors.spec.ts` green; `spaceRouting.spec.ts`'s standing cells green (its race cell's body untouched: the file's diff is the header sentence, `bootPending`'s `subscribe` opt and the new cell).
- [x] 2.4 The mutants, each applied to the check in `web/src/lib/analytics.ts` (M1, M2 and the partial ones) and each red on its named pin, the red lines recorded in the handoff (A9), every file restored by byte copy with the md5 equal: M1 the failure check removed → P1 reads `testrun-report` twice and a four-long list, P2's superseded, refused and duplicated shapes count their targets; M2 the check inverted → P1's list is the cancelled redirect's `testrun-report` alone (the landing uncounted), P2's plain navigation counts none, superseded reads `b`, refused `x`, redirected none (duplicated alone stays green, as the spec says). The review's partial ones: cancelled-only excluded → P2 refused and duplicated; aborted + cancelled only → P2 duplicated; duplicated-only → P1 four long (and P2 superseded, refused); a `beforeEach` subscription (applied to the pins' install line — `main.ts`'s line is unimportable and untouched) → P1 four long and P2 superseded `c, b` (refused and redirected stay green under it: the shape's own guard, registered ahead, ends the navigation first).
- [x] 2.5 The A18 proof: the diff under `web/src` is not empty, so the lane takes the pixel-identical pair of one surface — the report page — before and after, on its own build (the recipe's own steps by hand, the install left out), and names the pair's files in the handoff. As taken, on the committed tree `7e03cdd0` with `analytics.ts` at the parent's bytes for the before: one seed, one port (8975), the server swapped by the recipe's own stop and start lines, one build stamp for both builds (the nav rail's badge); the repo's own `tests/visual/capture-pairs.mjs`; 14 pairs — the report page's (`report-ours-light.png`, `report-ours-dark.png`) byte-identical, 12 of 14 byte-identical, `board-light` and `runs-light` differ by 11 and 17 px at a delta of 1–2/255 on the anti-aliased right edge of the CSV button's rounded corner, where two shots of the SAME build differ too (the A/B/A: `after1` vs `after2` reads `board-dark` 13 px and `runs-dark` 17 px at the same box). Files: `_work/design-pairs/s1b/{before,after1,after2}/` in the clone; `73-a18-pairs.log`, `74-a18-aba.log` under the lane's logs.
## 3. The landing line

- [x] 3.1 The landing's title is the changelog line (no tag, imperative, pasteable verbatim): **Count a page view only for a navigation that completed** — the implementation commit's subject.
## 4. The gates (this spec's own, evidence under the spec lane's logs)

- [x] 4.1 `python3 build-deltas.py --check --root <clone>` rc 0,
  `TOTAL lost words: 0` (`gate-deltas-build.log`, `gate-deltas-check.log`).
- [x] 4.2 `openspec validate fix-page-view-on-cancelled-navigation --strict`
  (`gate-validate.log`) and `--all --strict` (`gate-validate-all.log`).
- [x] 4.3 `bash scripts/check-vocabulary.sh` (`gate-vocab.log`).
- [x] 4.4 `./devtool typos` (`gate-typos.log`).
- [x] 4.5 The design at 400 lines or fewer; no line-number citation in the
  change's files.
- [x] 4.6 At the landing (it touches `web/`): `bash scripts/token-lint.sh` and the LAW specs by file (`glyphLaw.spec.ts`, `designSystemLaw.spec.ts`, `reportTypeFloor.spec.ts`) in the committed-tree check; its focused cells: `analytics.spec.ts`, `spaceRouting.spec.ts`, `errors.spec.ts`. In this lane's committed-tree check (`7e03cdd0`): token-lint OK; the LAW specs by file — 3 files, 128 passed, 1 skipped; the focused cells — 3 files, 38 passed; `dev web test` whole rc 0 (327 files, 5429 passed, 1 skipped; eslint 0 errors). The official visual suite once (`dev visual`): 38 passed, 1 failed — the one red is `perf.vis.ts`'s 60fps probe, pre-existing on this box (the same cell reds on the BEFORE build with the same reading, `78-perf-before-build.log`; the deep-link lane's `D1-dev-visual-160.log` carries the same red on a tree without this change).

# Tasks: fix-page-view-on-cancelled-navigation

THE LAWS: a private self-contained clone on a lane branch from `main` (this
spec was written at `cb1906d0`); the worktree READ-ONLY; logs under
`~/.tmp-ci/<lane>-logs/`; `TMPDIR=~/.tmp-ci`; a PRIVATE `web/node_modules`
(a real directory, never a symlink); every test through the devtool
(`dev test <Focus> <pkg>` focused, `dev build`, `dev check`, `dev web …`),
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

## 1. The subscription

- [ ] 1.1 `web/src/lib/analytics.ts`: the page-view subscription becomes an
  exported installer that takes the router and returns `afterEach`'s
  unsubscribe — the `initErrors(app, router, dsn)` pattern — with the
  failure read: the shim is handed the route only when the third argument
  is void (design §1; `!failure` or `failure !== undefined`, the
  implementer's choice). `pageViewRoute` is unchanged: name, signature,
  cells, the settings-section law. The module's header and the
  installer's doc comment state the law: a page view is counted for a
  navigation that completed — cancelled, aborted and duplicated count
  none; a guard's redirect counts once, for the route it landed on.
- [ ] 1.2 `web/src/main.ts`: `bootstrap()` calls the installer in place of
  `router.afterEach(pageViewRoute)`, in the slot design §2 recommends —
  beside `installLayers(router)`, before the awaited errors chunk; its
  comment names the law in one line and the queued first-view observation
  is not claimed as pinned.
- [ ] 1.3 Nothing else moves under `web/src`: `installLayers`'s
  `afterEach`, the two `beforeEach` guards, `initErrors`'s filter, the
  adapters and the tags.

## 2. The pins (unit, on real routers)

- [ ] 2.1 P1, the sequence: a third cell in the reversed-redirect describe
  of `web/tests/spaceRouting.spec.ts`, beside the race's pin, on
  `bootPending` with the chunk hold (the race cell's own mechanics), the
  shim loaded fresh with `window.umami` recording and the installer taken
  from that fresh module and installed BEFORE the first landing: the views
  sent, in order, are the flat landing's (`project-space-redirect`), the
  fragment navigation's (`project-space-redirect`) and the report's
  (`testrun-report`) — exactly one for the report, the cancelled
  redirect's target never (design §4: the ordered list compared whole; a
  bare count of one passes the inverted mutant). The describe's header
  comment gains the pin and its two mutants.
- [ ] 2.2 P2, the five shapes: a new describe in `web/tests/analytics.spec.ts`
  on a minimal real router (a memory history, a six-route table; each
  shape a fresh router; the shim loaded fresh by the file's `loadShim`
  idiom with `window.umami` recording; the installer from the same fresh
  module): a plain navigation counts `a`, `b`; a navigation a later one
  supersedes counts none and the later one `c` (the earlier one held in a
  guard, released after the later lands); a navigation a guard refuses
  counts none (`a` alone after `x` is refused); a navigation to the page
  already shown counts none (`a` alone); a navigation a guard redirects
  counts one, for the route it landed on (`a`, `z`). Each list compared
  whole.
- [ ] 2.3 P3: the existing analytics cells green and unchanged (eight on
  `main` at `cb1906d0`: `12-baseline-analytics.log`); `tests/errors.spec.ts`
  green; `spaceRouting.spec.ts`'s standing cells green.
- [ ] 2.4 The mutants, each applied to the installer in
  `web/src/lib/analytics.ts`, each red on its named pin, the red lines
  recorded in the handoff (A9): M1 the failure check removed (every settled
  navigation handed to the shim) → P1 reads `testrun-report` twice and a
  four-long list, P2's superseded, refused and duplicated shapes count
  their targets; M2 the check inverted (only a failed navigation handed to
  the shim) → P1's list is the cancelled redirect's `testrun-report` alone
  (the landing uncounted), P2's plain navigation counts none and each
  failed shape counts its target alone.
- [ ] 2.5 The A18 proof: the diff under `web/src` is not empty, so the lane
  takes the pixel-identical pair of one surface — the report page — before
  and after, on its own build (the recipe's own steps by hand, the install
  left out), and names the pair's files in the handoff.

## 3. The landing line

- [ ] 3.1 The landing's title is the changelog line (no tag, imperative,
  pasteable verbatim): **Count a page view only for a navigation that
  completed**.

## 4. The gates (this spec's own, evidence under the spec lane's logs)

- [x] 4.1 `python3 build-deltas.py --check --root <clone>` rc 0,
  `TOTAL lost words: 0` (`gate-deltas-build.log`, `gate-deltas-check.log`).
- [x] 4.2 `openspec validate fix-page-view-on-cancelled-navigation --strict`
  (`gate-validate.log`) and `--all --strict` (`gate-validate-all.log`).
- [x] 4.3 `bash scripts/check-vocabulary.sh` (`gate-vocab.log`).
- [x] 4.4 `./devtool typos` (`gate-typos.log`).
- [x] 4.5 The design at 400 lines or fewer; no line-number citation in the
  change's files.
- [ ] 4.6 At the landing (it touches `web/`): `bash scripts/token-lint.sh`
  and the LAW specs by file (`glyphLaw.spec.ts`, `designSystemLaw.spec.ts`,
  `reportTypeFloor.spec.ts`) in the committed-tree check; its focused
  cells: `analytics.spec.ts`, `spaceRouting.spec.ts`, `errors.spec.ts`.

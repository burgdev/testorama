# Evidence: fix-report-stage-toggle (the implementer's record)

The lane's record (fallback GLM, 2026-12-06) for the code review (A9, by
mutation) and the UI review (A10, on the pairs). The shots, the triptychs,
the sheets and the logs are TRANSIENT (`$HOME/.tmp-ci`); this file carries
the readings. The work sits in the clone `$HOME/.tmp-ci/frst-clone`, branch
`fix-report-stage-toggle`, on the branch tip `887f0c2a` (opus's three folds
in: thirteen scenarios).

## 1. The builds, the cells, the states

- BEFORE: the tip's web build (`cbbfa9b2`'s tree, `web/dist` stamped
  `2026-12-06T12:44:52Z`; `887f0c2a` differs from it in `openspec/` files
  only: `git diff --stat cbbfa9b2 887f0c2a -- web internal api cmd` is
  empty), served from a static server that proxies the API to the lane's
  own instance.
- AFTER: this change's tree on `887f0c2a` (`web/dist` stamped
  `2026-12-06T13:36:20Z`, built by `dev web build`), served by the lane's
  own server instance (`bin/testorama` of the clone on `127.0.0.1:8691`,
  a copy of the demo database and a hard-linked storage tree: the demo's
  data, the shared demo server untouched).
- The oracle: the vendored report on the same instance.
- The cells: 1440 (a fine pointer) and 390 (a phone: touch and mobile
  emulation, a coarse pointer, no hover), light and dark. A fresh context
  per shot, reduced motion, the clock frozen, the theme by one init key.
- The shapes: A `res_01M8YRG6GWTH2QDCQ2P5TTJMNR` (leaf-only stages), B
  `res_01M8YRG73J9STXQFJSQ6RXRSZ5` (roots only, broken), C on the wire (a
  Playwright route on the document endpoint, and on the vendored data file
  for the oracle, adds an expandable child to the first Set up step and the
  first body step).
- The states: fresh; Set up c1, c2, c3; Tear down c1, c2, c3; the Test body
  c1, c2; then the ghost: c1, c2, on a closed section (the body closed by
  the header, then the ghost; Set up never opened, then the ghost), and
  the section closed by the header with the ghost still present.
- 444 shots (ours 296, the oracle 148), 0 failed, 0 page errors.

## 2. The readings (design 5)

`$HOME/.tmp-ci/frst-evidence/SUMMARY.md` holds the four tables; their
verdict lines:

- THE DEFECT on BEFORE reads in 12 of 12 cells: a leaf-only stage never
  closes (Set up and Tear down stay `true` on the second click; the
  leaf-only or nested Test body stays `true` on its first click). The
  broken result's body (shape B) alone cycled, by the accident the
  diagnosis names.
- THE FIX on AFTER: every stage alternates with each click on the three
  shapes in 12 of 12 cells (`aria-expanded` and the body together).
- The ghost: none on shape A; exactly one on B and C, beside its header,
  while the section is open and while it is closed; titled and named where
  the oracle's is mute; 24 x 24 px.
- The hit area: 24 px at 1440 (the walk from the centre: 12 + 1 + 11); at
  390 under the coarse pointer the `.tor-hit` `::before` computes 44 px and
  the effective height is 44 px on every state (S3). The oracle's own
  toggle measures 22 x 22 px at 1440 AND at 390 under the coarse pointer
  in these readings (see 6, item 4).
- The header's box height: 0 of 36 (cell x shape x stage) differ between
  BEFORE and AFTER over all states (35 px at 1440 and 36 px at 390, on
  every state; the Test body's row wrapper moved nothing).
- The oracle alternates with every click on the three shapes in 12 of 12
  cells, both widths, both themes, both pointer media.

The glyphs by their drawing (`log-glyphs.json`): on B the none act wears
the single chevron up and the all act the single chevron down (S1); on C
all is the double down, none the double up, the first-level act the single
chevron the way it moves.

S2 on the wire: the body closed by the header, the ghost naming "Collapse
all steps" (B) or "Expand all steps" (C): its click opens the section with
that act applied (B: every root closed; C: every row open); the never-opened
Set up on C opens with all applied; the header alone closes.

## 3. The pins and their reds (design 3, with the folds)

`web/tests/composedResultDetail.spec.ts`, the describe block
`fix-report-stage-toggle`:

- red first on the tip: 7 failed | 62 passed (`red-tip-final-spec.log`);
  P1 `expected 'true' to be 'false'` (Set up's second click), P2 no ghost
  on the roots-only stage, P3 the header's first click leaves the body
  open, P4 the close never comes, P5 no ghost, P6 the failed nested row
  closed on the open, P7 no glyph to read.
- green after: 69 passed (`green-2-steer.log`).
- the mutants, each on the clone's component, each restored to the pristine
  sha256/16 `838d6da6d3e97f6c` (`$HOME/.tmp-ci/frst-logs/mut-*.log`; the
  edits in `edits-*.json`; the runner `mutants.py` + `mutant.py`):

| mutant | verdict | the pin's statement it reds | the reading | restored |
|---|---|---|---|---|
| `P1-true-all3` | red | `expect(expanded(setup)).toBe('false')` | expected 'true' to be 'false' | restored |
| `P1-same-all3` | red | `expect(expanded(setup)).toBe('true')` | expected 'false' to be 'true' | restored |
| `P1-true-setup-only` | red | `expect(expanded(setup)).toBe('false')` | expected 'true' to be 'false' | restored |
| `P1-same-setup-only` | red | `expect(expanded(setup)).toBe('true')` | expected 'false' to be 'true' | restored |
| `P1-fix-setup-alone` | red | `expect(expanded(teardown)).toBe('false')` | expected 'true' to be 'false' | restored |
| `P1-true-body-only` | red | `expect(expanded(body)).toBe('false')` | expected 'true' to be 'false' | restored |
| `P1-same-body-only` | red | `expect(expanded(body)).toBe('false')` | expected 'true' to be 'false' | restored |
| `P1-fix-body-alone` | red | `expect(expanded(setup)).toBe('false')` | expected 'true' to be 'false' | restored |
| `P1-true-teardown-only` | red | `expect(expanded(teardown)).toBe('false')` | expected 'true' to be 'false' | restored |
| `P1-same-teardown-only` | red | `expect(expanded(teardown)).toBe('true')` | expected 'false' to be 'true' | restored |
| `P1-fix-teardown-alone` | red | `expect(expanded(setup)).toBe('false')` | expected 'true' to be 'false' | restored |
| `P2-guard-true` | red | `expect(ghosts(setup)).toHaveLength(0)` | the ghost on the leaf-only stage | restored |
| `P2-guard-nested` | red | `expect(ghosts(teardown)).toHaveLength(1)` | no ghost on the roots-only stage | restored |
| `P3-header-cycles` | red | `expect(expanded(body)).toBe('false')` | expected 'true' to be 'false' | restored |
| `P3-ghost-closes-open-section` | red | `expect(expanded(body), note).toBe('true')` | `aria-expanded` leaves "true" | restored |
| `P3-ghost-leaves-closed-section-closed` | red | `expect(bodyOf(body2)).toBe(true)` | the body absent after the click | restored |
| `P4-close-writes-store` | red | `expect(rowOpen(body(), 'b0')).toBe(true)` | the row closed after the reopen | restored |
| `P4-drop-on-close` | red | `expect(rowOpen(body(), 'b1')).toBe(true)` | the place lost at the reopen | restored |
| `P4-drop-on-switch` | red | `expect(rowOpen(body(), 'b1')).toBe(true)` | the place lost after the switch | restored |
| `P5-nested-in-header` | red | the `.steps-head-row > [data-testid=…]` pin | the DOM pin | restored |
| `P5-tor-hit-on-island-host` | red | `toContain('tor-hit')` on the ghost's button | the hit extension off the button | restored |
| `P6-first-on-open` | red | `expect(rowOpen(teardown, 'release session')).toBe(true)` | the failed nested row closed | restored |
| `P7-static-glyph` | red | `expect(glyph(body, 'body')).toBe(UP)` | the glyph does not change | restored |
| `P7-S1-doubles-on-roots-only` | red | `expect(glyph(teardown, 'teardown')).toBe(UP)` | a double where the single belongs | restored |

P4's local-storage reading: the key set after every toggle and ghost click
equals the key set before them (nothing written).

## 4. The steer, one line each

- S2 (the ghost on a closed section): it sets the stage's touched flag true
  first, then applies its act; it never closes a section (the header alone
  closes). The scenario "The ghost on a closed section shows its act" is
  pinned in P3's third part (the body closed by the header; the Set up
  never opened); its two mutants red as the table says.
- S1 (single chevrons on a roots-only stage): `hasNestedNode` keys the
  doubles; P7's roots-only cells read the single chevrons beside the closed
  header and after it opens; the mutant `P7-S1-doubles-on-roots-only` reds.
- S3 (the 44 px coarse floor): `className: 'tor-hit'` rides the package's
  own `<button>` through the island props, never the island host; P5 pins
  both (the button wears it, the host does not), the mutant
  `P5-tor-hit-on-island-host` reds; the walk measures 24 px at 1440 and
  44 px at 390 under the coarse pointer.

## 5. The gates (the devtool; `$HOME/.tmp-ci/frst-logs/`)

- `dev web build`: the BEFORE and the AFTER builds (`build-before.log`,
  `build-after-2.log`; `build-after.log` is the failed first attempt: a
  type error in the new spec's typing, fixed before anything else ran).
- The report's vitest slice and the laws, by file, two workers
  (`slice-report-laws.log`): 17 files, 474 passed, 1 skipped by design
  (`designSystemLaw.spec.ts`'s `it.skipIf(!SEED)` seeding test); the design
  law's ratchets and the glyph law green, the growth check passed.
- `scripts/token-lint.sh`, `scripts/check-vocabulary.sh`,
  `scripts/check-quarantine.sh`: OK (the three cheap legs `_web-test`
  runs before vitest). The copy greps: no em dash in the ghost's copy, the
  forbidden word absent from the diff.
- `dev lint`, once, at the end: exit 0 (`lint.log`, 1m26s).
- `dev check` (the lane gate): NOT run, see 6.

## 6. Deviations and decisions, recorded for review

1. Focused vitest by hand: `cd web && pnpm run test --maxWorkers=2 <files>`
   (the recipe `_web-vitest`'s own line). The devtool's `web vitest` gate
   takes no file argument (it refused `-- tests/x.spec.ts`), and the whole
   web suite is not this lane's to run; the lane-worker skill's by-hand
   clause provides the cap.
2. `dev check` is BLOCKED by the dispatch brief's wording ("never the whole
   web suite"; the heavy whole-package runs are the master's quiet-window
   job): `just _ci` runs `_web-vitest` (the whole web suite) and the Go
   battery. Task 5.2 stays open for the master's committed-tree check.
3. The evidence server: the first pass hit the SHARED demo server's
   pre-auth rate limit (429 on the document endpoint, three shots lost) and
   was stopped at once; every reading above comes from the lane's own
   instance (`$HOME/.tmp-ci/frst-demo`: a `sqlite3` backup of the demo
   database, a `cp -al` hard-linked storage tree, the clone's binary, the
   two rate knobs off). It is stopped after the run.
4. The oracle's toggle measures 22 x 22 px at 1440 and at 390 under the
   coarse pointer in these readings (design 2's own row says 22 x 22 at
   both widths), not 24 and 44 as the steer's sentence has it; ours meets
   the STYLEGUIDE floors regardless (24 fine, 44 coarse).
5. The spec was silent on: the name `stageToggle` (deleted: the three
   `@click`s read `!setupOpen`, `!testOpen`, `!teardownOpen` directly); the
   ghost's `data-testid` (on the island host, the header row's direct child
   as the shared-fixture toggle's pin reads it; `title`, `aria-label` and
   `tor-hit` on the native button); a structural pin for S3 (added to P5,
   with its mutant); a mutant for S1 (added).
6. The lens advisory at the turn's end named `internal/server/
   it_upload_lease_test.go` (a Go file outside this change, untouched): a
   single-file typecheck cascade, not a gate, not edited.

## 7. The files

`$HOME/.tmp-ci/frst-evidence/`: `SUMMARY.md` (the readings), `shots/`
(444), `triptychs/` (148: BEFORE | ORACLE | AFTER per state and cell),
`sheets/` (24: one build's states in sequence per cell),
`log-ours.json`, `log-awesome.json`, `log-meta.json`, `log-glyphs.json`,
`evidence.mjs`, `glyphs.mjs`, `summarize.mjs`, `montages.sh`,
`serve-dist.mjs`; `run1-pre-steer/` and `run2-headers-under-strip/` are the
two earlier passes (the first before the steer, against the shared server;
the second with the stage headers framed under the sticky strip), kept for
the record and superseded.

## 8. The fix round (round 1 of both reviews: the one defect, F1)

Both reviews of `46a37827` name F1 (the code review's MEDIUM, the UI
review's P1): under "hide fixtures" a stage whose every expandable node is
a shared fixture kept its ghost, a control whose act moved hidden rows only.

- THE FIX: the two guards read the visible lists
  (`hasExpandableNode(visibleSetupSteps)` / `(visibleTeardownSteps)`); the
  act keeps the full lists (`subtreeToggleProps('setup', setupSteps)` /
  `('teardown', teardownSteps)`, unchanged); the Test body has no filtered
  list and is unchanged.
- THE PIN: P2b, beside P2 (`web/tests/composedResultDetail.spec.ts`): Set
  up of ONE shared nested step, Tear down of one plain expandable root plus
  one shared nested one; with the fixtures hidden the `setup-all-shared`
  note shows and Set up renders no ghost while Tear down renders one, named
  for the whole subtree ("Expand all steps in Tear down"); shown again, both
  render one and the Tear down's act has reached the hidden nested row too;
  the flag reset in a `finally`.
- RED FIRST, on a scratch copy (a `git archive` of `46a37827`'s `web/`
  plus the new spec; the clone's tree never mutated for a red or a mutant):
  1 failed | 69 passed, P2b `expected [ DOMWrapper ] to have a length of +0
  but got 1` on `expect(ghosts(setup)).toHaveLength(0)` under the hidden
  fixtures (`fix1-red-on-46a37827.log`).
- GREEN on the clone: 70 passed (`fix1-green.log`).
- THE MUTANTS, on the scratch copy, each restored
  (`mut-fix1-guard-unfiltered.log`, `mut-fix1-act-on-visible-list.log`;
  the edits in `edits-fix1-*.json`; the runner `mutant-scratch.py`):
  the guard back on the unfiltered lists reds on the same line (`+0 but
  got 1`); the act on the visible list reds on the name line
  (`'Collapse all steps in Tear down'` to be `'Expand all steps in Tear
  down'`).
- THE GATES of the round: the three law specs by file, two workers, 120
  passed, 1 skipped by design (`fix1-laws.log`); the zone's ESLint on the
  two web files exit 0 (`zone-eslint-fix1.log`); `dev lint` once more, at
  the end, exit 0 (`lint-fix1.log`, 1m11s).
- THE LINES: design 1 carries the review's two sentences (the guard on the
  visible list; the test-level error row outside the guard, F2); design 3's
  table carries P2b's row (this lane's wording: the act-on-visible-list
  mutant's red is the name line); the delta's requirement carries the
  review's sentence; tasks.md carries 4.3. No scenario was added (the
  review gave none); the count stays thirteen.
- THE SHOTS (`$HOME/.tmp-ci/frst-evidence/fix1/`): a BEFORE (46a37827's
  build, the lane's `dist-after` of the first round, served by
  `serve-dist.mjs`) and AFTER (this fix's build, `web/dist` stamped
  `2026-12-06T15:10:42Z`, the lane's own instance) pair of the hide-fixtures
  case at 1440 and 390 in both themes, five states each (40 shots, 0 failed,
  0 page errors; `pairs/` holds the twenty side-by-side pairs,
  `log-fix1.json` the readings). On all four cells: BEFORE under the hidden
  fixtures keeps Set up's ghost beside the note and its click changes only
  its title and glyph; AFTER renders none there, restores it when the
  fixtures show again, and Tear down's ghost (a visible plain root) stays
  in both. The case is on the wire (the named result's Set up made one
  shared nested step; no shared step exists in the demo's named results).

A note for the master on this round's first shot pass: the lane's instance
port of the first round (8691) had been re-taken by another lane's
`testorama-before…` server in between, so the lane's new instance failed to
bind and that pass shot a foreign build. Caught by checking the served
chunk names against the disk's; re-shot on a fresh port (46913) with the
served build verified first. The foreign server was not touched.

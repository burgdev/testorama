# Fix the registry strips' stale snap pin: the rail follows the landed ruling; the ask-9 cell reads the rule where it lives (a re-pin, the product stands)

## Why

ONE UNIT CELL is red on the tip `27c2f7e7`, since `4b03b24d` (the
landing of fix-grouping-control-and-defect-head, 2026-12-08 14:30),
queued by the ledger as this change: `web/tests/mobileReportCompact.spec.ts`,
the describe "ask 9: the defect view gets the same treatment", the
cell "the lane quick row + chip row touch-scroll with fades; the count
folds on scroll", its line 403: `expected '.rl-quick {\n  display:
flex;…' to contain 'scroll-snap-type: x proximity'`. That landing's
own check runs three visual suites (keyViews, styleguide, coarseFloor)
and the journeys, never this file; the live-label lane's
touched-families run found it and proved it pre-existing on `4b49b0d2`,
at least eight and a half hours after the landing. The ledger's beat
calls it "the run list quick rail's visual cell"; both nouns read
otherwise on the tip: `.rl-` is the REGISTRY lane's prefix
(`components/defects/RegistryLane.vue`; the run list owns no
`.rl-quick`), and the cell is a vitest source-scan cell under jsdom,
not a Playwright one (no file under `web/tests/visual` names a scroll
snap).

THE OWNER'S DIRECTIVE for this change (the master's brief): measure
the rail's computed snap on the tip against a clean seed, read what
the cell expects against the landed ruling, and RULE, a product fix or
a re-pin. Never a gate widened to pass.

THE MEASUREMENT (design 1; the evidence in `evidence.md`: the tip
`27c2f7e7` in a
clone, a private build by the recipe's own steps, the scratch port
8952, a clean seed; Chromium 156.0.8078.4, Playwright 1.64.1, vitest
4.1.12; the tree moved to `d62a66cd` during the run, and the seven
files this change names or measured read the same blob at both). The
rail's snap is pinned at three tiers; two are green and
one is red:

| Tier | The pin | On the tip |
|---|---|---|
| computed, a real browser | `ds-defects-look.e2e.ts`: P6 (1440, 820, 390, 360) and F2 (a), (b) | GREEN, 9 passed. `.rl-quick` and `.chiprow` read `scroll-snap-type: none`, their items `scroll-snap-align: none`, on a fine pointer at 1440, 820, 640 and 390 (a direct 4px write stays 4px at 1440 and 390); `x`, their items `start`, on a coarse pointer at 1440, 390 and 360 (a 4px write rounds to 0) |
| source, by a rule parse | `defectsLook.spec.ts` P6 "scroll-snap rides touch alone" | GREEN: one snap rule per strip, its media `(pointer: coarse)` alone |
| source, by a character window | `mobileReportCompact.spec.ts`, ask 9, line 403 | RED since `4b03b24d`: 1 failed, 33 passed |

WHAT THE CELL EXPECTS: the first 900 characters after the first
`.rl-quick {` of the style block to contain `scroll-snap-type: x
proximity` (and the first 600, `overflow-x: auto`). Measured by the
cell's own slicing through its life:

| Revision | `.rl-quick`: the snap's character in the 900 window | The cell |
|---|---|---|
| `9ad30033` (2026-11-20, fix-mobile-report: the cell written; the snap IN the base rule) | 148 | green |
| `87b7833f` (2026-11-22: the snap moved under `(pointer: coarse), (max-width: 640px)`) | 238 | green: its meaning gone, the base rule no longer snaps |
| `4b03b24d^` | 859 | green, 12 characters of slack (the declaration ended at 888 of 900) |
| `4b03b24d`, and the tip (D2's comment of seven lines before the rule) | 1316 | RED |

`.chiprow` reads 147, 236, 730, 784: green throughout (its comment grew
by one line).

THE READING: THE CELL's, three times over (design 1 and 2). (1) A LENGTH
PIN: with the law unmoved, the comment deleted turns it green (the
snap at 839) and one comment line of 58 characters turns it red (1381).
(2) IT NEVER READ THE MEDIA: the snap moved into the base rule, a snap
at EVERY tier and on a fine pointer (the wheel trap at every width),
leaves it GREEN (212); it was green through the landed wheel trap (the
snap at 640px or less on a fine pointer, F2's defect) and turned red at
the fix that made the snap a touch-tier property in truth. (3) THE
PRODUCT FOLLOWS THE LANDED RULING at every tier measured: `web-ui-defects`
"The registry's filter bar is three one-line rows" ("the snap stays a
touch-tier property"; "on a fine pointer the strip SHALL scroll free
at every width (no snap: a wheel step moves it by its own pixels)"; the
scenarios "a fine pointer at 640px or less" and "a touch tier with a
wheel"), RULED by fix-grouping-control-and-defect-head's D2 and carried
into the main spec by `4b03b24d`. Under D2's own mutant (the media back
to the coarse-or-compact pair) the computed pin reds where the ruling
says: 640 and 390 on a fine pointer read `x` (2 failed, 7 passed, on a
real build).

THE RULING: A RE-PIN. The product stands; `RegistryLane.vue` is read,
never edited. The cell is brought to the landed law and reads the rule
where it lives.

## What Changes

- **THE RE-PIN** (design 3; `web/tests/mobileReportCompact.spec.ts`,
  the ask-9 cell's loop and one rule reader beside the file's
  `styleOf`). Per strip, by a parse of the rules: ONE base rule carrying
  `overflow-x: auto` and no snap; exactly ONE snap rule, under
  `@media (pointer: coarse)` and no other media, carrying
  `scroll-snap-type: x proximity`; its items' `scroll-snap-align: start`
  under that media alone. The fades, the fold and the cell's title are
  unchanged. The comment cites the ruling and the report's own strip,
  which carries no snap at any tier (ask 3, its own ruling).
- **No product file, no token, no wire, no grammar, no migration, no
  primitive, no engine.** Not breaking. No visual baseline moves (no
  pixel moves).
- **The delta** (`specs/test-strategy/spec.md`, ONE requirement
  MODIFIED: "The tiers and what each may depend on"): one sentence on a
  source pin's shape (selector, media and declaration by a parse of the
  rules, never a window of characters from another rule) and one
  scenario, "A comment grows between two rules". RULED BY THIS SPEC for
  the review (design 7): no `web-ui-*` ruling moves, and
  `openspec validate --strict` refuses a delta-less change.
- **Docs:** the strategy page's Web unit row (its Shape cell) and one
  paragraph under the tiers table carry the sentence.
- **THE MUTANTS, RUN by this spec's author** (design 4, `evidence.md`):
  eight at the unit tier on a prototype of the re-cut cell (M1a, M1b,
  M2 to M7), each applied once, measured, restored, the checksum equal;
  M2 once more at the computed tier on a real build.
- **The sibling red returned, not absorbed** (design 9, F-1):
  `intentTokenMigration.spec.ts` is the queued
  `fix-tor-meta-line-intent-token` (`TorMetaLine.vue` 113 and 114,
  `.sg-pill`, from C1's landing `7952ba49`): it shares the ledger line
  and nothing else.

## Capabilities

### New Capabilities

(None.)

### Modified Capabilities

- `test-strategy`: ONE requirement, MODIFIED.
  - "The tiers and what each may depend on": the block as the main spec
    reads it, plus one sentence (a pin that reads a style block binds
    what it asserts to the rule that holds it: the selector, the media
    prelude when the rule stands under one, and the declaration in that
    rule's body; never a window of characters measured from another
    rule, which pins the length of whatever stands between, a comment
    included) and one scenario (a comment grows between two rules, the
    rules unmoved: the window pin reds, the rule pin holds, and the red
    is ruled a stale pin, re-cut to the landed ruling with the line
    that holds it cited; the product is never moved back to satisfy a
    window).
- NOT MODIFIED, and why: `web-ui-defects` "The registry's filter bar is
  three one-line rows" (the ruling the rail follows: current and
  complete, the touch tier's snap by its scenario "a touch tier with a
  wheel", the fine pointer's freedom at every width by its text and its
  scenario "a fine pointer at 640px or less"); `journey-battery` "A
  stale journey is brought to the product's truth" (applied here to a
  unit cell as its own text says of journeys; this change writes no new
  journey law); `test-strategy` "No red stays without a disposition"
  (this change IS the red's disposition, fix, by its task).

## Impact

- **Code (by symbol; two zones, design 6):** Z1
  `web/tests/mobileReportCompact.spec.ts` (the ask-9 cell's loop; a
  `cssRules` reader beside `styleOf`); Z2
  `docs-site/docs/developers/test-strategy.md` (the Web unit row's Shape
  cell; one paragraph under the tiers table). `RegistryLane.vue`,
  `TorGroupLevels.vue`, `useWheelSideways.ts`, `defectsLook.spec.ts`,
  `mobileDefectsLayout.spec.ts`, the journeys and the visual suites:
  untouched.
- **Pins and mutants (design 4):** the re-cut cell green on the tip (34
  passed); five mutants red it at its own messages (M2 to M6), two
  leave it green with the law unmoved (M1a, M1b), one by ruling (M7).
- **Docs:** one table cell and one paragraph; nothing else falsified.
- **The order:** lands alone. The two changes in flight at `d62a66cd`
  name neither file: `fix-l21-muted-words-on-class-fills` (Z8 is
  `TestRunReportView.vue` and `testRunReport.spec.ts`) and
  `fix-l21-scanner-class-fills` (`designLaw/scan.ts`,
  `statusContrast.spec.ts`, `web/STYLEGUIDE.md`).
  `fix-run-switcher-spec-spy-leak` landed meanwhile (`4b132744`) and
  awaits its archive: its delta ADDS a sibling requirement in
  `test-strategy`, its L8 block has been on the strategy page since
  the fold `7a9ae57a`, and its landing touched neither of this
  change's files.
- **Review tiers:** the spec's review at opus (round 1; re-checks on
  sonnet, A6); the code review at GLM in a fresh context (a routine
  change: one spec file, by mutation, A9); no UI review (no UI file).
  The unit tier alone for the lane; the journey cells of design 4 are
  named for the master's committed-tree check.

## Deferred

- **Nothing of this change is deferred.** Found on the way, returned to
  the master and NOT absorbed (design 9): F-1 the sibling red (above);
  F-2 the two quick strips differ by ruling (the report's
  `.rp-quick-scroll` reads `none` at a coarse 390: fix-mobile-report's
  task 1; the registry's strips snap at the touch tier: both landed;
  whether the registry's strips share the report's load-flip hazard is
  unmeasured: on the clean seed both read `data-scroll='start'` at
  load at 390 and 360); F-3 the idiom's footprint (eleven window pins
  in the unit specs: eight in this file, two of them in this cell, and
  three in `mobileDefectsLayout.spec.ts`; their slack unmeasured); F-4
  `-webkit-overflow-scrolling` is not a computed property in Chromium
  156 (inert there; its text pinned by one cell, this file's ask 3).
- **Rejected, not deferred (design 3):** widening the window (still a
  length pin); retiring the snap assertions in favour of
  `defectsLook.spec.ts` P6 (the ask-9 record would fall silent where
  the two views differ); a shared rule-reader module (a refactor of
  green pins, wider than the finding); the snap moved back toward the
  cell (the wheel trap again).

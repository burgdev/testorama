# Fix the run switcher spec's spy leak: the popover-390 cells restore the viewport getter they stub, and the K5 cell reads the engine's own state with no workaround

## Why

THE MASTER's BRIEF, verbatim (the dispatch of 2026-12-09; the owner's explicit
instructions are spec content, carried verbatim): "THE FINDING (test
mechanics, low, latent): `web/tests/reportV3RunSwitcher.spec.ts`'s
popover-390 cells stub `documentElement.clientWidth` to 390
(`vi.spyOn(..., 'clientWidth', 'get').mockReturnValue(390)`) and never
restore it; the stub outlives the cells into every later cell of the file;
with it the engine's `isTabbable` finds nothing in jsdom; the row-semantics
K5 cell carries an un-stub workaround. THE FIX, PROVEN (26 passed whole; K5
alone without its workaround; two shuffled seeds): in the `it.each` cell hold
the spy (`const clientWidth = vi.spyOn(…)`), wrap the cell's body in `try { …
} finally { clientWidth.mockRestore() }`; then the K5 cell's un-stub line and
its four comment lines go. THE RECORD:
`_work/briefs/code-review-fix-run-switcher-row-semantics.prereview-glm54.md`
(its Q1)."

THE RECORD (the GLM-5.4 pre-review of `fix-run-switcher-row-semantics`, its
Q1), verbatim to its finding: "`vi.spyOn(document.documentElement,
'clientWidth', 'get').mockReturnValue(390)` is never restored, so the stub
outlives the cell into every later cell and the engine's `isTabbable` finds
nothing in jsdom; any later cell needing a Tab must un-stub it first". THE
STUB is the archived `fix-run-switcher-popover-390`'s (landed `3ba676a6`);
THE WORKAROUND is the archived `fix-run-switcher-row-semantics`'s (landed
`3843da9c`; its K5 cell). THE RULINGS, in order: the record QUEUED it, not
fix-first ("the change's pins do not need the fix"; "a test-hygiene hazard,
LOW, latent");
sonnet's confirmation ruled "the fix edits that same spec file, its right
home: the daily micro, A13" (the ledger's 07:34 entry); the micro's spec HELD
it (its H-1: test mechanics is not one of A13's classes); the ledger's beat
of 21:13 opened THIS change ("test mechanics, its fix proven on Dec 8"). So:
not a micro item by the micro's own reading, and not a fix round on an
approved change: a change of its own, with the test-strategy delta the master
ruled (this review's round 1, confirmed).

MEASURED FIRST, on the tip `fc337c23` (a clone; vitest 4.1.12, jsdom 27.4.0;
the spec file's checksum `8956e8c3…` read before and after every run; design
1). Every fix and mutant below was APPLIED IN THE CLONE's WORKING TREE,
measured and restored: this spec commits no web file.

- THE FILE on the tip: 39 cells, 39 passed in its own order and under the
  shuffled seeds 11 and 12 (the brief's and the record's 26 was THEIR tip's
  `c34e7f60`: the archived `fix-switcher-cursor-after-filter` added 13 cells
  below).
- THE LEAK: a scratch cell appended to the file, asserting the viewport
  getter reads 0, REDS after the popover-390 cells ("expected 390 to be +0"),
  passes alone, and passes after K5 too (the workaround hands every cell
  below K5 an unstubbed viewport).
- THE PIN's BEFORE: the K5 cell with its workaround gone passes ALONE and
  REDS in the file's order (the Tab is intercepted; focus lands on the panel
  card, not the quick filter): 1 failed, 38 passed.
- THE FIX, as a scratch (+14 / −16): 39 passed whole; K5 alone green; the
  scratch cell reads 0 after the popover-390 cells; seeds 11 to 14 green.
- THE MUTANT (the fix with its `mockRestore()` dropped): ONE later cell reds
  in the file's order, K5 (1 failed, 38 passed); under six seeds four red it
  (11, 14, 15, 16) and two let it live (12, 13), those two ordering the
  row-semantics cells BEFORE the popover-390 ones (design 3, hazard 2).
- THE GUARD (design 2, D3; added by this spec): with it the fix stays green
  (the file's order, seed 12) and the mutant reds at the leaking cells in
  every order (the file's order 3 failed; seeds 12 and 13: 2 failed).

## What Changes

- **The popover-390 cells hold their spy and restore it (design 2, D1).** In
  the `it.each` cell the spy is held (`const clientWidth = vi.spyOn(…)`) and
  the cell's body sits in `try { … } finally { clientWidth.mockRestore() }`:
  the viewport getter reads 390 inside the cell and the engine's own 0 after
  it, by a green or by a red.
- **The K5 cell carries no workaround (D2).** Its five comment lines and its
  un-stub statement go (six lines on the tip; the brief's "four comment
  lines" is a miscount, read on the tip): their reason is gone, and the cell
  reads the engine's own state as every other cell does.
- **The guard (D3; ADDED BY THIS SPEC, not in the brief: RULED
  KEPT).** The popover-390 describe's own `afterEach` asserts the getter reads
  0: a stub that outlives its cell reds AT its own cell, in every order (the
  brief's two pins kill the mutant by order alone).
- **The pins (design 4):** the K5 cell without its workaround, alone and in
  the file's order; a shuffled-seed run, two of its seeds naming an order
  where the row-semantics cells run first; the guard. **The mutant:** the
  restore dropped (the two popover-390 cells red by the guard; K5 reds
  behind them).
- **No product file, no component, no config, no token, no wire, no
  migration.** The law rides as the test-strategy delta (the ADDED requirement
  in this change's `specs/test-strategy/spec.md`) and the strategy page gains
  its L8 block. Not breaking.

## Capabilities

### New Capabilities

(None.)

### Modified Capabilities

- **`test-strategy`** (the delta, ADDED requirement): 'A cell restores what
  it stubs' — the master's ruling (2026-12-09, this review, confirmed): the law
  the guard carries is capability content, not test internals; `openspec
  validate --strict` passes on it.

## Impact

- **Code (by symbol; ONE zone, design 5):**
  `web/tests/reportV3RunSwitcher.spec.ts` alone: the popover-390 describe's
  `it.each` cell and its new `afterEach`; the K5 cell's opening block. No
  `src/` file: `TorPopover.vue`'s `isTabbable` is READ, never edited (its
  painted test is right: jsdom has no layout engine); `web/vitest.config.ts`
  untouched (design 2). The zone's docs (the master's ruling of 2026-12-09;
  design 5, design 6): the strategy page `docs-site/docs/developers/test-strategy.md`
  (its L8 block and counts, landed with the folds at `7a9ae57a`) and the two
  index files, `DEVELOPMENT.md` and `docs-site/docs/developers/index.md` (one
  count each: "the eight laws").
- **Pins and mutants (design 4):** three pins, one mutant, each by
  measurement.
- **Docs:** the strategy page rides (design 6, as folded: the law's L8 block
  and the three 'seven' counts; landed with the folds at `7a9ae57a`); the two
  off-page counts join it (the master's ruling of 2026-12-09:
  `DEVELOPMENT.md:71` and `docs-site/docs/developers/index.md:13` read "the
  eight laws"); nothing else falsified.
- **The order:** lands alone. No open change names the file (read over
  `openspec/changes/` minus the archive at the tip); an in-flight change not
  yet in the tree cannot be read from here.
- **Review tiers:** the spec's review at opus (round 1; re-checks on sonnet,
  A6); the code review at GLM in a fresh context (a routine change: one spec
  file, by mutation, A9); no UI review (no UI file). The unit tier alone: no
  server, no journey.

## Deferred

- **Nothing of this change is deferred.** The record's Q2 to Q5 (a testrun's
  identity and the lineage scope, a misnamed results part, the demo seed's
  properties, the panel scan below the scroll fold) stay in the queue as the
  record left them: not this change's.
- **Rejected, not deferred (design 2):** a file-wide `vi.restoreAllMocks()`
  in an `afterEach`, and the vitest config's `restoreMocks`.

# Design: fix-run-switcher-spec-spy-leak

Basis: the master's brief (the proposal's Why, verbatim), the record's Q1, and a dry run on the tip `fc337c23` in a clone (`$HOME/.tmp-ci/spy-spec`, branch `spy-spec`; vitest 4.1.12, jsdom 27.4.0; `web/node_modules` a symlink to the worktree's). Every edit below was APPLIED THERE by exact single replacement, measured and restored: the spec file's checksum `8956e8c3…` read before and after each run, equal; the logs under `$HOME/.tmp-ci/spy-spec-logs/`, never committed.

## 1. The leak, by symbol

`reportV3RunSwitcher.spec.ts`'s popover-390 describe holds one `it.each` cell (titled `%s → the wrapper's translate %s`; two cells) whose first statement, before `mountSwitcher()`, is `vi.spyOn(document.documentElement, 'clientWidth', 'get').mockReturnValue(390)`. Nothing releases it: the file's own `afterEach` wipes `document.body` alone, and `web/vitest.config.ts` sets no `restoreMocks`. The spy is an OWN accessor on `documentElement` shadowing the prototype's getter (measured: a configurable getter, no setter), and it lives as long as the FILE's environment (vitest isolates files, never cells). In jsdom the real getter reads 0; under the stub `isTabbable` (`TorPopover.vue`) takes its painted test, `document.documentElement.clientWidth > 0 && el.getClientRects().length === 0`, which no jsdom element passes (jsdom has no layout engine): `tabbablesIn` returns nothing and `focusPanelStart` falls back to the panel. The engine is RIGHT and is not edited (its own comment: the rect check runs "only where a layout engine exists").

THE DEPENDENT. One cell of the file dispatches a Tab the engine intercepts: the K5 cell ("U2 (K5): a Tab on the focused trigger is intercepted and lands on the quick filter"). Its opening block (five comment lines and an un-stub statement: six lines on the tip) restores the getter in its first statement, which also hands every cell BELOW K5 an unstubbed viewport. Every other cell is indifferent: the component's own open path focuses the filter (`RunSwitcher.vue`: `void nextTick(() => filterEl.value?.focus())`), never the engine's tabbable walk. The other spy of those cells, `stubBox`'s `getBoundingClientRect`, sits on the card the body wipe discards: it dies with its element.

MEASURED on the tip: 39 cells (the record's 26 was its tip's `c34e7f60`; the archived cursor-after-filter change added 13 below), all green in the file's order and under seeds 11 and 12; the scratch cell reads 390 after the popover-390 cells, 0 alone, 0 after K5; under the leak K5 reds on its SECOND assertion only (`onTriggerKeydown` calls `preventDefault` before `focusPanelStart`): "expected <div …>…</div> to be <input …></input>" (the panel card for the quick filter). And the mechanics, measured: `mockRestore()` deletes the own accessor (the getter answers 0 again); a second `vi.spyOn` on the same accessor hands back the SAME spy.

## 2. The fix: three rulings

- **D1: the cell holds its spy; `finally` releases it.** The cell's body, from `mountSwitcher()` to `w.unmount()`, moves one level deeper:
```ts
    const clientWidth = vi.spyOn(document.documentElement, 'clientWidth', 'get').mockReturnValue(390)
    try {
      // … the cell's body as it stands, `w.unmount()` included
    } finally {
      clientWidth.mockRestore()
    }
```
  `mockRestore()`, the record's own call, releases the own accessor. A comment of one to three lines states the law (the implementer's words): the viewport getter is this cell's alone, and a stub that outlives it reaches every later cell's tabbable walk. No assertion moves or is edited.
- **D2: the K5 cell's workaround goes WHOLE:** six lines (the five comment lines and the un-stub statement); nothing else in the cell moves. The brief's "four comment lines" is a miscount on this tip; the micro's H-1 read it right ("five comment lines and a `mockRestore()`": six lines).
- **D3: the guard.** The popover-390 describe's own `afterEach` asserts `document.documentElement.clientWidth` is 0, with a message and a comment carrying the law. Two measurements ask for it: the mutant's kill is BY ORDER under the brief's pins (hazard 2), and a cell that times out holds its stub past the timeout, its `finally` running only when the body settles (hazard 3); the hook runs in both cases and reds with its own message. Its scope is the describe: no other cell of the file stubs the getter (two sites at the tip, the stub and the workaround). ADDED BY THIS SPEC, not the brief: RULED KEPT (this review, round 1).
- **Rejected:** (i) a file-wide `afterEach(() => vi.restoreAllMocks())`, and the config's `restoreMocks: true`: both restore the file's top-level `console.error` spy after the first cell (measured for the first: `vi.isMockFunction(console.error)` false after the call), reach every spec's file-level spies, and the second edits a shared config: wider than the finding. (ii) A describe-level `afterEach` restoring a shared `let`: the green road's equal of D1; the lifetime then reads in two places. (iii) An edit to `isTabbable` or its painted test: the engine is right. (iv) Leaving the workaround: the leak stays for every cell that a different order puts between the popover-390 cells and K5.

## 3. Hazards, each closed

| # | Hazard | Closed by |
|---|---|---|
| 1 | HALF A CHANGE: the workaround gone without the restore reds K5 in the file's order (measured on the tip: 1 failed, 38 passed; alone green) | both edits in one commit; the diff's oracle (task 2.4) |
| 2 | THE KILL IS BY ORDER: under the brief's pins the mutant reds only where K5 runs after the popover-390 cells; vitest 4.1.12's shuffle orders the describe blocks among themselves (seeds 12 and 13 let it live; 11, 14, 15, 16 kill it) | D3: the guard reds at the leaking cells in every order (measured: seeds 12 and 13, 2 failed each) |
| 3 | A TIMED-OUT CELL holds its stub past the timeout (its `finally` runs only when the body settles): it would outlive the cell for the rest of that run | D3: the hook runs at the timeout and reads 390 |
| 4 | READERS AFTER THE CELL's END: the popover's exit-fade timer (120 ms) may read the viewport after the restore | nothing new: it then reads 0, as 37 of the file's 39 cells always did (K5 un-stubs itself on the tip); the engine's shift reader falls back to `window.innerWidth` on 0 |
| 5 | A LATER CELL stubs the getter elsewhere and leaks | the guard reds at the next popover-390 cell, its message naming the leak; silence today |

## 4. The pins, and the mutants that red them

| # | The pin | Red (the mutant, what reds) |
|---|---|---|
| P1 | The K5 cell WITHOUT its workaround: alone green; green in the file's order (39 passed) | M1, the restore dropped (the fix with `clientWidth.mockRestore()` gone): in the file's order K5 reds on `document.activeElement`; alone K5 stays green under M1 (no stub reaches it) |
| P2 | A SHUFFLED-SEED RUN: at least four seeds, 39 passed each; two of them read, in the verbose reporter's order, the row-semantics cells before the popover-390 ones (on 4.1.12: seeds 12 and 13; re-read after a vitest bump) | no mutant: the pin is the fixed file's order-independence (on the tip the orders that put the popover-390 cells first pass only through K5's workaround) |
| P3 | THE GUARD: after each popover-390 cell the getter reads 0 | M1, in any order: both popover-390 cells red by the guard (the file's order: 3 failed, the two and K5; seeds 12 and 13: 2 failed, the guard alone) |

The risky mutant (M1) is logged and restored green (A9), the checksum read before and after. M0, the half change (the workaround gone, no restore), is the lane's BEFORE (task 1.1): K5 red in the file's order.

## 5. Zones (one zone, one owner)

| Zone | Files | Notes |
|---|---|---|
| SSL-Z | `web/tests/reportV3RunSwitcher.spec.ts`: the popover-390 describe's `it.each` cell and its `afterEach`; the K5 cell's opening block | No open change names it (`fix-grouping-picker-combobox-laws`, `fix-l21-scanner-class-fills`: read at the tip). `TorPopover.vue`, `RunSwitcher.vue`, `web/vitest.config.ts`, `tests/setup.ts`: untouched |
| SSL-Z, docs | `docs-site/docs/developers/test-strategy.md`: the law's L8 block and the three counts, landed with the folds (`7a9ae57a`: the lane edits it not); `DEVELOPMENT.md` and `docs-site/docs/developers/index.md`: the one count each, "the seven laws" read "the eight laws" | The page rides and the two index files join it (the master's ruling of 2026-12-09). No open change names the three (read at the tip); doc lines alone |

## 6. Docs

Three docs ride (the master's ruling of 2026-12-09: the two off-page counts join the page). `docs-site/docs/developers/test-strategy.md` gains the law's L8 block and the three 'seven' counts read 'eight' (landed with the folds, `7a9ae57a`); the two off-page counts follow it: `DEVELOPMENT.md:71` ('the seven laws of a test') and `docs-site/docs/developers/index.md:13` ('the seven laws') read 'the eight laws'. Nothing falsified: the main specs, `DESIGN.md`, `PRODUCT.md`, `web/STYLEGUIDE.md` and the two archived changes name neither the workaround nor the stub's lifetime. The record's Q1 is closed by this change's commit (the ledger line, task 5.4).

## 7. Review tiers

The spec's review at opus (round 1), its re-checks on sonnet (A6). The code review at GLM in a fresh context on the lane's commit (a routine change; A9: the file by hand, the mutant by the reviewer's hand). No UI review: no UI file. The implementer never commits; the master lands by strict pathspec and re-checks the committed tree (the file whole, two seeds, the token lint, the LAW specs: tasks 5.2 and 5.3).

## 8. What the brief was silent on, ruled here (for the review)

- **The guard (D3):** beyond the brief's two pins; hazard 2's measurement asks for it.
- **The brief's counts on this tip:** "four comment lines" reads five (six lines with the statement); "the later cells red" reads ONE cell (K5) under the mutant; "26 passed whole" reads 39 (the tip moved under the record).
- **The delta, RULED:** the master's ruling (this review, round 1, confirmed): a delta IS owed — the ADDED requirement in `test-strategy` (FD1's text, this record), so the change validates and the law exists; the page carries it as L8.

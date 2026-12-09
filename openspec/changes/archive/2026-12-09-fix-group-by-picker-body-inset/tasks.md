# Tasks: fix-group-by-picker-body-inset

Lane law (AGENTS.md): every command through the devtool (`dev test <Focus> <pkg>` focused, `dev build`, `dev check`; `dev lint` ONCE, at the end). The web unit slice runs by hand, the lane-worker law's form (`cd web && pnpm run test <spec files> --maxWorkers=2`; `test` is `vitest run`; the devtool's `dev test` is Go's `testf` and runs no vitest). The implementer never commits; the master lands by strict pathspec and re-checks the committed tree. Code by symbol; test mechanics are the implementer's (A4). Five zones (design 5). No change is open; none touches a zone. The lane measures first: design 1's table is the CSS's arithmetic and the records' figures, and any that moves is reported before a pin is written to it.

## 1. Z1: the group-by picker (`TorGroupByPicker.vue`)

- [x] 1.1 Finding 1 (design 1): `.tgp-pop` loses `width: 100%`; its `margin: calc(var(--tor-space-3) * -1)` stays; a comment names the house grammar (the content eats the card's padding and takes the padding box: a block box's `auto` width under negative side margins; a percentage width pins it to the content box, 24 px narrow and hugging the left border) and this change.
- [x] 1.2 Finding 2 (design 2): one `@media (pointer: coarse)` block in the style puts `min-height: 44px` on `.tgp-grow` and `.tgp-navrow`; its comment states the law (a stacked row that is a control takes the box floor: its box is both the hit target and the visual, the grouping chip's shape; never a hit inset between stacked rows: a later sibling's band eats it, 33 / 38 / 28 measured on the archived change's replica) and this change. The options keep the role's floor alone (the block does not name `.tgp-row`).
- [x] 1.3 Nothing else: the gallery's logic, the star, the fills, the roles, the keyboard walk, `.tgp-gallery`'s own inset, the nav column token and the row height law untouched.

## 2. Z2: the filter picker (`TorFilterPicker.vue`)

- [x] 2.1 The fills (design 3, the archived shape): on `.tfp-row`'s `:hover` and `.active` the `.tfp-type`, `.tfp-tag` and `.tfp-prefix` read `--color-text-secondary`; on `.tfp-list.saved .tfp-row`'s `:hover` the `.tfp-savedfilter`; on `.tfp-navrow:not(.active)`'s `:hover` the `.tfp-navcount` (the active row keeps `--color-nav-item-text-active`); on `.tfp-navrow.dim`'s `:hover` the label. `.tfp-navrow.dim .tfp-navcount { opacity: 0.6 }` LEAVES (L22; a comment names the law and the formula's figures). `.tfp-mark` stays muted (the 3:1 non-text law); `.tfp-key` inherits.
- [x] 2.2 The roles (design 3, the archived shape): the row `button`s carry `role="option"`, the row id (`tfp-row-${i}`) and `aria-selected`; the `li`s round the rows, the section heads and the no-match note carry `role="presentation"`; the head's `role="group"`, its `aria-labelledby` and its `p`'s `id` leave (nothing reads the id). `ul#tfp-list`, its name, the combobox's `aria-controls`, `flatRows`, `onSearchKeydown`'s scroll-into-view, every testid and the inset ring stay. A template comment states the two laws (an option holds no focusable child; a list item takes no role of its own).
- [x] 2.3 The floor (design 3): one `@media (pointer: coarse)` block puts `min-height: 44px` on `.tfp-navrow` and `.tfp-list.saved .tfp-row` alone (the options take the role's). The dead narrow variant (`.tfp-navstrip`, `.tfp-navchip`) is untouched.
- [x] 2.4 Nothing else: the search grammar, the Saved pane, the value step, `openField`, the nav strip's markup untouched; the Saved pane's references stay as they are (the proposal's Deferred).

## 3. Z3: the journeys (`tests/journey/ds-runs-narrow.e2e.ts`)

- [x] 3.1 P1 (design 4): the P1 cells (390 touch, 360 touch, 1440) gain the body's geometry: the card's box and the body's (its width the card's less 2, its gaps one border's width a side and equal), the list's client width the body's less 160, the none row's note at least 88 px at 390 and 58 at 360 and still clipped, whole at 1440; the landed reads kept (the name whole, the row's and the list's scroll boxes equal their client boxes, the accessible name).
- [x] 3.2 P2: the P3 cell (390 touch; a 360 twin; the 1440 cell) gains the gallery's rows (`.tgp-grow`) and the nav's (`.tgp-navrow`): at touch at least 44 tall with `min-height` 44 px, the sweep over each landing on THAT row, a tap 1 px inside a nav row's bottom edge selecting its group and a tap 1 px inside a gallery row's bottom edge applying its grouping; 32 at 1440.
- [x] 3.3 P4: the filter picker's cells: `scanPanel` takes its panel (`[data-testid="filter-popover"]` beside the landed `.tor-pop`); the dark theme at 390 touch with the cursor on a registry row (`build.name` on Test runs), the draft-tag cell on the run view's results filter (`label.platform`: its prefix, draft tag and kind) at 1440 dark (Test runs' filter context has no Label group and the results filter's + is not clickable at 390), a search dimming nav rows with the pointer on a dimmed one (label and count secondary, the count's opacity 1), the Saved pane with the pointer on a saved row (a saved filter made for the cell: the filters API or the save popover, the count reported), a search that matches nothing, the light theme at rest; the token reads per quiet text; the options, nav rows and saved rows at least 44 tall at 390 touch and 32 at 1440; the tap on a nav row's bottom edge. The Saved pane's dangling references (`aria-valid-attr-value`), if axe reports them, are logged under other, never gated.
- [x] 3.4 The journey mutants, logged (A9): design 4's last column for P1, P2 and P4, each restored, green.

The spec review's observations (round 1, opus; non-blocking; the implementer's, A4):

- **O1** P1's "the list's client width equals the body's less 160": `.tgp-list` scrolls (`overflow-y: auto`); a classic scrollbar would take ~15 px off its client width at 1440. Read the list's border box (`getBoundingClientRect`) or confirm the runner hides scrollbars.
- **O2** P4's 390 cells sit on the deferred 26 px overrun (no clip): the rows' right ends pass the card's edge. Keep the sweep's points inside the viewport and record the overrun's measure in the handoff (the deferred item asks for it first).

## 4. Z4: the unit pin (`tests/torFilter.spec.ts`)

- [x] 4.1 P3 (design 4): a new describe at the file's end, by testid and role, through `mountFilter` and `openPicker`: `#tfp-list` a listbox named "Fields" with the search's `aria-controls` resolving; every `filter-picker-field-*` testid on a `BUTTON[role="option"]` carrying `aria-selected` and its row id, inside an `li[role="presentation"]`; no `li` under the listbox carrying `group` or `option`; the head's `li` presentational, no `aria-labelledby`, its `p` without an id; no `[role="option"]` containing a `button`; a no-match search's `.tfp-note` inside an `li[role="presentation"]`; Enter on the search with the cursor on a row opens that row's value step.
- [x] 4.2 The unit mutants, logged: design 4's P3 row, each restored, green.

## 5. Z5: the styleguide

- [x] 5.1 `web/STYLEGUIDE.md`, "The grouping levels": design 6's two laws after the passage's picker sentences.
- [x] 5.2 `web/STYLEGUIDE.md`, "A11y floors": design 6's sentence (the stacked-row law; the sibling's three). No other line of the file moves.

## 6. The gates

- [x] 6.1 The unit slice by file, the by-hand form above: `tests/torFilter.spec.ts` and `tests/torGroupByPicker.spec.ts` green whole.
- [x] 6.2 The journeys of 3.1 to 3.3 green on the seed (the lane's focused runs; the battery is the master's quiet-window job).
- [x] 6.3 `dev build` and `dev check` (the lane gate) green.
- [x] 6.4 `openspec validate fix-group-by-picker-body-inset --strict` green.
- [x] 6.5 `bash scripts/check-vocabulary.sh` green over the tree, the change's own files included.
- [x] 6.6 `./devtool typos` green.
- [x] 6.7 The screenshots for the UI review (design 7): the add picker open at 1440, 390 touch and 360 touch, both themes, the none row active (the body flush in its card: read on purpose); the gallery's and nav's rows 44 beside the options'; the filter picker at 390 touch and 1440, both themes, a dimmed nav row under the pointer.
- [x] 6.8 THE WEB GATES AT EVERY LANDING: `bash scripts/token-lint.sh` and the LAW specs by file (`glyphLaw.spec.ts`, `designSystemLaw.spec.ts` with L21's and L22's lists still EMPTY, `reportTypeFloor.spec.ts`) named in the handoff for the master's committed-tree check; the web surfaces named: the Test runs add picker, the filter picker on Test runs.
- [x] 6.9 `dev lint`, once, at the end.

## 7. The landing (the master's)

- [x] 7.1 The reviews at design 7's tiers; a fix round answers a fix-first. (sonnet APPROVED-WITH-FOLDS, its two folds applied; opus APPROVED; no fix round)
- [x] 7.2 The two MODIFIED blocks re-verified byte-exact against the main specs as the landing finds them (cut at `684c9e5c`: zero words removed; the design-system block's five base lines re-wrapped at the spans' edges, their words unchanged; the query-builder block a pure insertion). (the master's word-level check at the landing: the design-system block a pure insertion after the review's F1; the query-builder block a pure insertion)
- [x] 7.3 The ledger line (A12): the three deferred findings of `fix-group-by-picker-a11y` closed by this change's commit; this proposal's Deferred carried verbatim, never dropped. (the ledger entry of the landing: the three deferred findings closed by this commit; this proposal's Deferred carried verbatim)
- [x] 7.4 Archive the change.

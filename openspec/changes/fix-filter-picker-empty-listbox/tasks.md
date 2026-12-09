# Tasks: fix-filter-picker-empty-listbox

Lane law (AGENTS.md): every command through the devtool (`dev test <Focus> <pkg>` focused, `dev build`, `dev check`; `dev lint` ONCE, at the end). The web unit slice runs by hand, the lane-worker law's form (`cd web && pnpm run test <spec files> --maxWorkers=2`; `test` is `vitest run`; the devtool's `dev test` is Go's `testf` and runs no vitest). The implementer never commits; the master lands by strict pathspec and re-checks the committed tree. Code by symbol; test mechanics are the implementer's (A4). Four zones (design 6). Two changes are open (`fix-listbox-hosts-kind`, `fix-switcher-overflow-tab-trap`): disjoint by file, the second by its journey file's choosing. The lane measures first: design 1's figures are this spec lane's, on its own build of the ruled shape; any that moves is reported before a pin is written to it.

## 1. Z1: the filter picker (`TorFilterPicker.vue`)

- [x] 1.1 THE LIST (design 2, law 1): `ul#tfp-list`'s `role` is bound (`:role="flatRows.length ? 'listbox' : undefined"`); the no-match note's `li` loses `role="presentation"` and carries none; `id="tfp-list"`, `aria-label="Fields"`, the class, the options' and the section heads' roles, the row ids and `aria-selected` untouched. The template's comment over the list gains the law's two sentences (a listbox exists while it owns an option, an empty search leaves a plain list; a plain list's item is bare: a presentational one reds the engine's `list` rule) and this change.
- [x] 1.2 THE SEARCH (design 2, law 2): `:aria-expanded="flatRows.length > 0"`; `aria-controls="tfp-list"`, `aria-autocomplete="list"`, the placeholder, the testid and the keydown handler stay. A comment names the house pair (the run switcher's: `aria-expanded` bound, `aria-controls` constant) and the engine's pass for a closed combobox's reference.
- [x] 1.3 THE NAV ROWS (design 2, law 3): each `.tfp-navrow`'s `aria-controls` is bound (`:aria-controls="flatRows.length ? 'tfp-list' : undefined"`: the toggle law, worn while the listbox exists). The dead narrow variant's chips are untouched.
- [x] 1.4 THE SAVED PANE (design 2, law 4; design 3): `sections` answers an empty list at rest while `navKey` is `saved`, before the first group's fallback; a comment states why (the pane renders no row: the search reads collapsed there and Enter and the arrows act on nothing; on the tip Enter opened an invisible row's value step and dropped focus to the body).
- [x] 1.5 Nothing else: the style whole (no style edit: design 4), `onSearchKeydown`'s branches, the scroll-into-view, `openField`, the value step and its back, the Saved pane's markup and rows, `groupCounts`, every testid; `TorGroupByPicker.vue` untouched.

## 2. Z2: the unit pins (`tests/torFilter.spec.ts`)

- [x] 2.1 The P3 describe's standing cell that named the note's item presentational ("a search that matches nothing keeps its note inside a presentational list item") reads the bare item of a plain list (design 5's P1a).
- [x] 2.2 P1a, P1b and P1c (design 5), by testid and role through `mountFilter` and `openPicker`: the empty search (the list without a role, the bare item, no option, no `aria-selected`, no row id, the search collapsed with its reference resolving, no nav row's reference; Enter and the arrows opening nothing; PageDown clearing the query with the Saved row active); the field list (the listbox, the search expanded, every nav row's reference resolving, Enter on the cursor's row); the Saved pane (no `#tfp-list`, the search collapsed with `aria-controls="tfp-list"`, no nav row's reference; Enter and the arrows opening nothing with the search the active element; PageDown showing the listbox with one `aria-selected="true"`).
- [x] 2.3 The unit mutants, logged: design 5's column for P1a, P1b and P1c (the role left on; the item made presentational; `aria-expanded` left true; a nav row's reference constant; `sections` answering rows under the Saved pane), each restored, green.

## 3. Z3: the journeys (`tests/journey/ds-runs-narrow.e2e.ts`)

- [x] 3.1 The filter picker's cells gate SIX rules (design 5's P2): the gated list's four beside `aria-valid-attr-value` and `list`, by a list of those cells' own; the group-by picker's cells' gated set does not move; an incomplete node of `aria-required-children`, `aria-valid-attr-value` or `list` over the filter picker's panel FAILS the cell (design 5's hazards 1 and 2).
- [x] 3.2 The no-match cell: `expectPanelClean`'s `logOnly` argument leaves; the cell reads the DOM of P1a, the keyboard (Enter, ArrowDown and ArrowUp: the search mounted and the active element, no value step) and the note's look (its computed colour the muted token resolved on it, 13 px, an 8 px inset, one line in the cells that reach it (dark at 390 touch, light at 1440: the `dark || !touch` branch)), through `expectReads` where it fits.
- [x] 3.3 The open cell (the Saved pane): the DOM reads of P1c; its scan gates `aria-valid-attr-value` (x7 on the tip, no rule logged).
- [x] 3.4 The run view's cell gates and reads alike (x5 on the tip).
- [x] 3.5 The journey mutants, logged (A9): design 5's P2 row, each restored, green.

## 4. Z4: the styleguide

- [x] 4.1 `web/STYLEGUIDE.md`, "A11y floors": design 6's sentence after the body-inset sentence. No other line of the file moves.

## 5. The gates

- [x] 5.1 The unit slice by file, the by-hand form above: `tests/torFilter.spec.ts` and `tests/torGroupByPicker.spec.ts` green whole.
- [x] 5.2 The journeys of 3.1 to 3.4 green on the seed (the lane's focused runs; the battery is the master's quiet-window job).
- [ ] 5.3 `dev build` and `dev check` (the lane gate) green.
- [x] 5.4 `openspec validate fix-filter-picker-empty-listbox --strict` green.
- [x] 5.5 `bash scripts/check-vocabulary.sh` green over the tree, the change's own files included.
- [ ] 5.6 `./devtool typos` green.
- [ ] 5.7 The shot pairs for the UI review (design 7): the empty search and the Saved pane at 1440 and at 390 touch, both themes, against the tip's (the spec lane's fifteen pairs differ by 0 pixels: the lane's own are the review's evidence).
- [ ] 5.8 THE WEB GATES AT EVERY LANDING: `bash scripts/token-lint.sh` and the LAW specs by file (`glyphLaw.spec.ts`, `designSystemLaw.spec.ts` with the ratchet lists still EMPTY, `reportTypeFloor.spec.ts`) named in the handoff for the master's committed-tree check; the web surfaces named: the filter picker on Test runs and on the run view's results filter.
- [x] 5.9 `dev lint`, once, at the end.

## 6. The landing (the master's)

- [ ] 6.1 The reviews at design 7's tiers; a fix round answers a fix-first.
- [ ] 6.2 The MODIFIED block re-verified byte-exact against the main spec as the landing finds it (cut at `33a46e09`, the block byte-identical at `98b32e5c`: two phrases deleted, each leaving its comma an "and" as the proposal names them, the law passage and two scenarios inserted, the two edited sentences re-flowed to their next untouched lines with their words otherwise unchanged); re-cut only if another change lands on the block first.
- [ ] 6.3 The ledger line (A12): the two deferrals of `fix-group-by-picker-body-inset` (the empty listbox, the Saved pane's references) closed by this change's commit; this proposal's Deferred carried verbatim, never dropped.
- [ ] 6.4 Archive the change.

# Tasks: fix-group-by-picker-a11y

Lane law (AGENTS.md): every command through the devtool (`dev test <Focus> <pkg>` focused, `dev build`, `dev check`; `dev lint` ONCE, at the end). The web unit slice runs by hand, the lane-worker law's form (`cd web && pnpm run test <spec files> --maxWorkers=2`; `test` is `vitest run`; the devtool's `dev test` is Go's `testf` and runs no vitest). The implementer never commits; the master lands by strict pathspec and re-checks the committed tree. Code by symbol; test mechanics are the implementer's (A4). Four zones (design 5). No in-flight change touches them.

## 1. Z1: the picker (`TorGroupByPicker.vue`)

- [x] 1.1 P-2, the fill rules (design 2): on `.tgp-row`'s `:hover`, `.active` and `.picked` the `.tgp-type`, `.tgp-tag` and `.tgp-prefix` read `--color-text-secondary`; on `.tgp-grow`'s `:hover` and `:focus-visible` the `.tgp-gkey` and `.tgp-gtag`; on `.tgp-navrow:not(.active)`'s `:hover` the `.tgp-navcount` (the `.active` nav row keeps `--color-nav-item-text-active`); on `.tgp-navrow.dim`'s `:hover` the row's label; on `.tgp-grow.picked`'s `:hover` and `:focus-visible` the row's picked pair (design 2). A comment above the rules names the muted-on-fill law (L21) and this change. `.tgp-mark` stays muted (the 3:1 non-text law); `.tgp-key` needs nothing (it inherits its row's colour).
- [x] 1.2 P-3, the listbox's shape (design 3): the row `button`s carry `role="option"`, the row id (`${testid}-row-${i}`) and `aria-selected`; the `li`s round the rows, the section heads and the no-match note carry `role="presentation"`; the head's `role="group"` and `aria-labelledby` leave (that group named no option). The `ul#tgp-list`, its name, the combobox's `aria-controls`, `flatRows`, `onSearchKeydown`'s scroll-into-view, every testid and the inset ring stay (under a coarse pointer the options take the global 44px floor of the role and paint 44: design 3's ruling). A template comment states the two laws (an option holds no focusable child; a list item takes no role of its own: presentational).
- [x] 1.3 P-1: nothing moves (design 1). `.tgp-name`, `.tgp-type`, `.tgp-key` and `dimNote('')` stay as F7 landed them; the F7 comment may gain one sentence naming this change's ruling (the ellipsis is the designed yield, its boundary pinned).
- [x] 1.4 Nothing else: the gallery's logic, the star, `pick`, `applyPreset`, the search grammar and the coarse rules untouched.

## 2. Z2: the journeys (`tests/journey/ds-runs-narrow.e2e.ts`)

- [x] 2.1 P1 (design 4): the F7 leg extended: 360 beside 390 (the same measure, a context of its own); the row button's and the list's `scrollWidth` equal to their `clientWidth`; the option's accessible name whole ("No grouping" then "One flat list, no groups", space-joined in Chromium); one cell at 1440 reading the note whole (its `scrollWidth` no more than its `clientWidth`).
- [x] 2.2 P2: the axe cells, a scoped scan over `.tor-pop` at every impact level, gating `color-contrast`: the dark theme with a grouping set at open (the none row active; picked alone where the grouping is empty), the cursor walked onto a registry row (a scoped search such as `env.` lists registry fields alone), the pointer on a gallery row, on a picked gallery row (the grouping `verdict` picks the built-in "by verdict" row), on a nav row that is not the active one, and on a nav row a search has dimmed; the light theme at open. The theme set through the app's own key (the Allure `theme` key in localStorage) with `data-theme` asserted before each scan. Each named quiet text's computed colour equal to the row's secondary token in that state (the active nav row's count its active text colour; the picked gallery row's name the active text colour on the accent fill).
- [x] 2.3 P3: the same scans gating `aria-allowed-role`, `nested-interactive` and `aria-required-children`: at open; a search that matches nothing (the note); a registry section's head in the list. Tab reaches a row and Enter on it picks (the chips change); the none row's box at least 44 tall at 390 touch and 32 at 1440; every tap on a row lands on THAT row and the rows' boxes do not overlap. Any OTHER rule's finding over the panel is reported in the record, never swallowed.
- [x] 2.4 The journey mutants, logged (A9): design 4's last column for P1 to P3, each restored, green.

## 3. Z3: the unit pin (`tests/torGroupByPicker.spec.ts`)

- [x] 3.1 P4 (design 4): a new describe at the file's end, by testid and role: the `-field-` testids on `BUTTON[role="option"]` with `aria-selected`, each inside an `li[role="presentation"]`; no `li` under `#tgp-list` carrying `group` or `option`; the head's `li` carrying `presentation` and no `aria-labelledby`; no `[role="option"]` containing a `button`; a no-match search's `.tgp-note` inside an `li[role="presentation"]`.
- [x] 3.2 The unit mutants, logged: design 4's P4 row, each restored, green.

## 4. Z4: the styleguide line

- [x] 4.1 `web/STYLEGUIDE.md`, "The grouping levels": the sentence of design 6 after the passage's picker sentences; no other line of the file moves.

## 5. The gates

- [x] 5.1 The unit slice by file, the by-hand form above: `tests/torGroupByPicker.spec.ts` green whole.
- [x] 5.2 The journeys of 2.1 to 2.3 green on the seed (the lane's focused runs; the battery is the master's quiet-window job).
- [x] 5.3 `dev build` and `dev check` (the lane gate) green. (by hand: the hand build stood in; the lane never runs the installing recipes)
- [x] 5.4 `openspec validate fix-group-by-picker-a11y --strict` green.
- [x] 5.5 `bash scripts/check-vocabulary.sh` green over the tree, the change's own files included.
- [x] 5.6 `./devtool typos` green.
- [x] 5.7 The screenshots for the UI review (design 7): the Test runs add picker open at 390 touch and at 1440, both themes, the none row active, a registry row under the cursor, a gallery row hovered and a picked gallery row hovered; the option rows 44 tall at 390 touch.
- [x] 5.8 THE WEB GATES AT EVERY LANDING: `bash scripts/token-lint.sh` and the LAW specs by file (`glyphLaw.spec.ts`, `designSystemLaw.spec.ts` with L21's lists still EMPTY, `reportTypeFloor.spec.ts`) named in the handoff for the master's committed-tree check.
- [x] 5.9 `dev lint`, once, at the end.

## 6. The landing (the master's)

- [x] 6.1 The reviews at design 7's tiers; a fix round answers a fix-first. (on the fallback while Claude was closed; opus and sonnet re-confirm at the 21:20 reset)
- [x] 6.2 The MODIFIED block re-verified byte-exact against the main spec as the landing finds it (cut at `bbdbd226`: the requirement whole, its 224 lines; the additions are the one sentence's extension, the extended scenario and the two scenarios, nothing else).
- [x] 6.3 The ledger line (A12): the review's P-1 to P-3 closed by this change's commit; the sibling `TorFilterPicker.vue` carried verbatim with this change's shape (the proposal's Deferred), never dropped.
- [x] 6.4 Archive the change.

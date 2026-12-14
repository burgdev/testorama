# Fix the filter picker's empty listbox: a listbox exists while it owns an option, the search is expanded while its listbox is, and the Saved pane claims no list

## Why

THE MASTER'S BRIEF, verbatim: "THE FINDING:
`_work/briefs/code-review-fix-group-by-picker-body-inset.sonnet.md` and
`ui-review-fix-group-by-picker-body-inset.opus.md`. TorFilterPicker's
no-match search leaves `#tfp-list` an EMPTY LISTBOX (axe
aria-required-children, critical). The Saved pane leaves a dangling
`aria-controls` (7 nodes). One change."

"Candidates to measure: a presentational or aria-hidden fallback row, or
the listbox role dropped while the list is empty; the Saved pane's ids
and references. State the law, the keyboard consequence (the search's
Enter, the active descendant), the pins and their mutants, and the empty
state's look in both themes against the design tokens."

"Reply: the commit, the measured facts, the candidates with your
recommendation." (The brief's lane instructions, the clone on the branch
`epl-spec` and the private port 8919, are this lane's method: design 1.)

THE RECORD THIS CHANGE ANSWERS. The queue's wording (the sonnet code
review's return 2, ruled NOT a defect of `fix-group-by-picker-body-inset`
and queued; the ledger at `b7b8b542`): "TorFilterPicker's no-match search
leaves #tfp-list an empty listbox (axe aria-required-children, critical);
candidate: a pinned presentational or aria-hidden fallback, or the role
dropped while flatRows is empty; with the Saved pane's dangling
aria-controls, one change". The archived proposal's own candidate for
the Saved pane: "the references worn while the listbox renders,
`aria-expanded` false while the Saved pane shows". The opus UI review's
record: the only violation in its 72 filter-picker scans was
`aria-valid-attr-value` on the Saved pane (x7 on Test runs, x5 on the run
view); its table's last row holds both deferrals, the references and the
empty listbox, "logged and not gated", while the main spec's own
scenario promised zero.

MEASURED, ON THE BUILT TREE (design 1; axe-core 4.14.1, Chromium
156.0.8078.4, five cells, both surfaces). The tip, at `33a46e09`: a
search that matches nothing reads `aria-required-children` critical x1
in every cell ("Required ARIA children role not present: group, option")
over a listbox holding one presentational item; the Saved pane reads
`aria-valid-attr-value` critical x7 on Test runs and x5 on the run view
(the search and every nav row naming an absent `#tfp-list`), and
Chromium's tree shows the combobox controlling nothing. THE KEYBOARD ON
THE TIP, unasked by either record: in the Saved pane Enter on the search
opens the VALUE STEP of an invisible row (the first group's first field)
and focus falls to `BODY`; the arrows move a cursor nothing renders. The
candidates, each the DOM edit it is: the presentational fallback is the
tip (a violation); the `aria-hidden` fallback and the childless listbox
land on the engine's needs-review channel (incomplete, never clean); the
role dropped alone with the item still presentational reds `list`
(serious); the archived candidate's first half alone (`aria-expanded`
false on the search) leaves the nav rows red x6 / x4; the references
simply dropped red `aria-required-attr` critical (a combobox REQUIRES
`aria-controls` while it is expanded).

THE RULING (design 2), four sentences: THE LISTBOX EXISTS WHILE IT OWNS
AN OPTION (the list wears `role="listbox"` exactly with a row; empty, it
is a plain list and its note sits in a BARE item); THE SEARCH IS
EXPANDED WHILE ITS LISTBOX IS (`aria-expanded` bound to the rows;
`aria-controls` kept on the list's id: the house comboboxes' own pair,
`RunSwitcher`'s and `ResultDefectLinks`'); A NAV ROW'S REFERENCE IS WORN
WHILE THE LISTBOX EXISTS and none while it does not (the grouped list's
toggle law); THE SAVED PANE OWNS NO ROW of the walk (the search reads
collapsed there, and Enter and the arrows act on nothing). Built so, the
panel reads zero violations in all fifteen scans, the incomplete channel
reads as the tip's (the touch cells' `color-contrast` records alone,
UI-3's), the tree is truthful in each state, and all fifteen before and
after shot pairs differ by 0 pixels: the change moves no pixel.

## What Changes

- **The list is a listbox while it owns an option.** In
  `TorFilterPicker.vue`'s template `ul#tfp-list`'s `role` is bound
  (`listbox` with a row, absent without) and the no-match note's `li`
  loses `role="presentation"` (design 2, law 1). Its id, its name
  ("Fields"), its class, the options' and the heads' roles stay.
- **The search is expanded while its listbox is.** The search's
  `aria-expanded` is bound to the rows; `aria-controls="tfp-list"` stays
  (design 2, law 2).
- **A nav row's reference follows the listbox.** Each `.tfp-navrow`'s
  `aria-controls` is worn with a row and absent without (design 2, law
  3).
- **The Saved pane owns no row.** `sections` answers an empty list at
  rest while the Saved pane shows (design 2, law 4; design 3): Enter and
  the arrows act on nothing there, as they already did in the empty
  search; PageDown still shows a group's list with the cursor on its
  first row.
- **The pins.** The unit describe gains three cells (the empty search,
  the field list, the Saved pane) and its no-match cell is re-worded
  (it named the note's item presentational); the journey's filter
  picker cells gate `aria-valid-attr-value` and `list` beside the four,
  read the incomplete channel of the three role rules, and read the
  empty state's DOM, keyboard and look (design 5).
- **One styleguide hunk.** "A11y floors" gains the law (design 6).
- **No style, token, wire, grammar, migration, engine or card change.**
  Not breaking. `TorFilter.vue`, `TorGroupByPicker.vue`,
  `TorPopover.vue`, `RunSwitcher.vue`, `ResultDefectLinks.vue`,
  `base.css`, `tokens.css`, `brand.css`, `web/tests/designLaw/*` and
  `DESIGN.md` are untouched.

## Capabilities

### New Capabilities

(None.)

### Modified Capabilities

- `web-ui-query-builder`: MODIFIED requirement "One filter component,
  every surface" (the main spec's block at `33a46e09`, byte-identical at
  `98b32e5c`; byte-exact save:
  two phrases DELETED, each leaving its comma an "and", each named ("and the no-match note's list item",
  in the requirement's text; "and the note's list item", in the listbox
  scenario's THEN: the note's item is bare now, never presentational);
  the law passage INSERTED on the value step's sentence; two scenarios
  INSERTED after "The listbox's options are the row buttons", "An empty
  search is no listbox" and "The Saved pane owns no rows and claims no
  list"; the two edited sentences RE-FLOWED to their next untouched
  lines (five base lines in the requirement's text, four in the
  scenario's), their words otherwise unchanged; verified word by word by
  script). THE HOME, as
  before: the requirement names `TorFilter`, whose field picker
  `TorFilterPicker` is, and its picker sentences are the field picker's
  own. `design-system` is untouched: the grouping picker never empties
  (its none row is always in the list), so its requirement holds as it
  stands; the law rides the styleguide's hunk and this requirement, and
  a design-system requirement opens when a second list can empty.

## Impact

- **Code (by symbol; four zones, design 6):** Z1
  `web/src/components/filter/TorFilterPicker.vue` (the list's `role`
  binding; the note's item; the search's `aria-expanded`; the nav rows'
  `aria-controls`; `sections`'s Saved branch; the comments); Z2
  `web/tests/torFilter.spec.ts` (the P3 describe); Z3
  `web/tests/journey/ds-runs-narrow.e2e.ts` (the filter picker's cells);
  Z4 `web/STYLEGUIDE.md` (one hunk).
- **Pins and mutants (design 5):** the unit cells (the role left on; the
  item made presentational again; `aria-expanded` left true; a nav row's
  reference made constant; `sections` answering rows under the Saved
  pane again) and the journey cells (each of those the cell it reds).
- **Docs:** `web/STYLEGUIDE.md` rides the change (design 6).
- **The order:** `fix-listbox-hosts-kind` is open at `33a46e09` (its
  spec approved, its implementation opened). Its zones are
  `ResultDefectLinks.vue`, `MilestoneCombobox.vue`, two unit specs, ONE
  NEW file under `web/tests/journey/` and `web/styleguide/TorPopover.md`;
  this change edits the EXISTING `ds-runs-narrow.e2e.ts` and
  `web/STYLEGUIDE.md`: disjoint by file, either order lands. The two
  deltas touch different spec files (`design-system` and `web-ui-defects`
  there, `web-ui-query-builder` here). Its sentence ("a panel that holds
  a field, a list or any control SHALL mount `dialog` and carry the
  `listbox` role on its inner list") finds the filter picker compliant
  (`TorFilter.vue` mounts it `kind: 'dialog'`; the inner list wears the
  role while it is a listbox). A SECOND change opened while this spec
  was written, `fix-switcher-overflow-tab-trap` (`98b32e5c`): its zones
  are `TorPopover.vue`, `TorPopover.spec.ts`, `web/styleguide/TorPopover.md`
  and `web/tests/journey/` for "a file of the implementer's choosing"
  (its pins 1, 2 and 7). Its pin 7 (the grouping picker on Test runs) would naturally sit in
  `ds-runs-narrow.e2e.ts`, whose picker cells and gated list this change
  edits. THE MASTER's RULING: the tab trap's journey pins land in a NEW
  file under `web/tests/journey/`, and `ds-runs-narrow.e2e.ts` is this
  change's alone until it lands. Its
  delta is `design-system`'s: not this change's block.
- **Measured, not assumed:** this lane built the tree (the clone at
  `~/.tmp-ci/epl-spec`, the web by hand with the worktree's
  `node_modules` symlinked, the journey recipe's scratch server on the
  private port 8919 against the clean seed) and measured the tip, every
  candidate and the ruled shape: the logs under
  `~/.tmp-ci/epl-logs/measure-*.{log,json}`, the shots under
  `~/.tmp-ci/epl-shots/{baseline,builtH}/`. The figures in the delta's
  scenarios are these; the lane re-measures at its own build and reports
  any that moves.

## Deferred

- **CLOSED BY THIS CHANGE:** the archived `fix-group-by-picker-body-inset`
  proposal's first Deferred, "The Saved pane's dangling references", and
  its design 3's tail, "the no-match search's empty listbox (axe
  aria-required-children, critical: pre-existing)".
- **The pickers name no active descendant.** Neither
  `TorFilterPicker.vue` nor `TorGroupByPicker.vue` sets
  `aria-activedescendant` on its search in any state (measured; the
  APG's combobox contract asks for it, and the house's other comboboxes,
  `RunSwitcher.vue` and `ResultDefectLinks.vue`, name the cursor's
  option). In the empty state there is nothing to name (no option, no
  row id), so this change's law holds with or without it. The candidate
  shape: `:aria-activedescendant="`tfp-row-${activeIdx}`"`, absent with
  no row; it belongs with the cursor-and-pick ruling below and with the
  no-match announcement through `#tor-live` (`layers.ts`'s `announce`,
  as `ResultDefectLinks.vue` announces "No matching defect."): the
  pickers' combobox change.
- **The filter picker's card at a phone width**, carried from the
  archived proposal (measured there by its opus UI review, its UI-2: the
  body overruns its card by 13 px past the edge and 26 px past its
  content box at 390 and 360, on both surfaces): the sibling's own
  change, queued; visible in this change's 390 shots as on the tip.
- **The dead narrow variant.** `.tfp-navstrip[role="tablist"]` over
  un-roled `.tfp-navchip` buttons: `narrow` is passed by no host, so it
  never renders; if it ever did, `aria-required-children` would red. The
  daily micro's (A13), with its removal or its roles. Carried verbatim.
- **The compact buttons of the button family at touch.** The star row's
  `.tgp-starbtn` and `.tgp-starsave` (26 px) and the value step's commit
  `.tfp-commit-btn` (28 px): standalone buttons, `.tor-hit`'s own class.
  The pickers' next change. Carried verbatim.
- **`aria-selected` tracks the keyboard's cursor, not the pick** (the
  archived code review's OBS-1): a ruling for the pickers' next change,
  still open. Carried verbatim.
- **A grouped listbox in the APG's shape** (the archived proposal's
  Deferred): unchanged, recorded so the next picker work finds it.
  Carried verbatim.
- **The Saved pane's own semantics.** Its container is a role-less `div`
  of buttons under no name (as on the tip): the nav's `aria-current`
  says which pane shows and Tab reaches the rows. With the combobox's
  walk settled here, a named region or a true list for it is the
  pickers' change's question, never this change's.
- **A doc line for the micro (A13).** DESIGN.md's semantic table prints
  the light `--color-bg-overlay` as `#ffffff`; `brand.css` (the
  authoritative file) binds `#fbfefe`, and the built card reads
  `rgb(251, 254, 254)`.
- **The value step lands focus nowhere.** Enter on any row (not only
  the Saved pane's invisible one) unmounts the search
  (`v-if="!stepField"`), and `TorFilterValueStep.vue` takes no focus, so
  focus falls to `BODY` (WCAG 2.4.3). Law 4 removes the Saved pane's path
  alone. The pickers' combobox change. Carried verbatim.

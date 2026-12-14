# Design: fix-filter-picker-empty-listbox

Basis: the master's brief (quoted whole in the proposal), read at HEAD
`33a46e09`: the two records under `_work/briefs/` (the sonnet code
review, `code-review-fix-group-by-picker-body-inset.sonnet.md`: its
return 2 and the queued wording; the opus UI review,
`ui-review-fix-group-by-picker-body-inset.opus.md`: its 3b, 3c and its
last row); the archived `fix-group-by-picker-a11y` and
`fix-group-by-picker-body-inset` (their proposals, the latter's design 3
and 4, its delta, its tasks); `openspec/FOLLOWUPS.md`'s queue line;
`TorFilterPicker.vue` whole (script, template, style);
`TorGroupByPicker.vue`'s search and list (the none row);
`TorFilter.vue`'s mount (`kind: 'dialog'` at its popover); the house's
other two search comboboxes whole in their search, list and no-match
markup (`report/RunSwitcher.vue`, `defects/ResultDefectLinks.vue`) and
`ui/layers.ts`'s `announce`; `TorPopover.vue`'s `.tor-pop`;
`tokens.css`, `brand.css`, `base.css` (`.tor-empty-note`); DESIGN.md
("Semantic vars", "Typography & spacing", "Accessibility", "Style
laws"); `web/STYLEGUIDE.md` ("Patterns: the page state ladder", "A11y
floors"); the main spec's "One filter component, every surface" and
`web-ui-shell`'s "A group's expand toggle names the rows it shows"; the
journeys (`ds-runs-narrow.e2e.ts`: `pickerCell`, `scanPanel`,
`expectPanelClean`, `expectReads`, the P4 cells and their helpers) and
`torFilter.spec.ts`'s P3 describe with `mountFilter` and `openPicker`;
axe-core 4.14.1 AS INSTALLED (the evaluate sources of
`aria-required-children`, `aria-valid-attr-value`, `aria-required-attr`
and the `list` rule's `only-listitems`, read in `axe.js`); WAI-ARIA 1.2
and the APG's combobox pattern, fetched and quoted in design 2 (each
passage located again in the fetched page's own text). THE OPEN CHANGE
`fix-listbox-hosts-kind` (its zones, design 6). THIS LANE BUILT AND
MEASURED (design 1): the clone at `~/.tmp-ci/epl-spec` from `e5bc23df`
(the product code, the tests and `web/STYLEGUIDE.md` are byte-identical
to `33a46e09`: `git diff --quiet`), the branch `epl-spec`.

## 1. Measured, on the built tree

THE METHOD. The web built by hand in the clone (`gen-web-buildinfo.sh`,
`pnpm run build`, `gen-embed.sh`: no `pnpm install`, the worktree's
`node_modules` reached through a symlink, the opus UI review's own form;
`web/node_modules` is untracked there and stays out of the commit). The
server: the journey recipe's own (`JOURNEY_PORT=8919 just _journey-serve`
through the compile slot): the embedded dist, the clean seed (demo-seed
and seed-journey), a scratch port and a scratch DB under `.journey/`,
stopped by its recorded pid after the exe check (`just _journey-stop`).
The script `web/epl-measure.mjs` (the lane's, untracked): axe-core
4.14.1 over `[data-testid="filter-popover"]`, NO impact filtered, the
incomplete channel read with its rule's impact; the accessibility tree
through CDP (`Accessibility.queryAXTree`); the contrast by compositing
each ancestor's fill; localStorage cleared, the theme through the app's
own key and `data-theme` asserted before every scan; reduced motion.
Chromium 156.0.8078.4, Playwright 1.64.1. FIVE CELLS: dark and light at
1440, dark and light at 390 with touch, and the run view's results
filter dark at 1440 (the Tests tab). THREE STATES in each: at open (a
saved filter made for the cell through the filters API and deleted
after it: `filters left []`), a group's list at rest, and a search that
matches nothing. The candidates: each the DOM edit it is, on the built
tree, read by the same axe, then undone (the script's own restore scan
reads the tip's finding again). THE RULED SHAPE: built for real (the
patch saved as `~/.tmp-ci/epl-logs/H-probe.patch`) and measured whole.
THE RECORDS: `~/.tmp-ci/epl-logs/measure-*.log` and `.json`
(baseline, candidates, axtree-baseline, builtH, s9, fprime, kb-saved,
kb-saved-H); the shots `~/.tmp-ci/epl-shots/{baseline,builtH}/` (fifteen
pairs).

THE TIP.

| The state | axe over the panel | The DOM |
|---|---|---|
| a search that matches nothing | `aria-required-children`, critical, x1, in every cell: "Required ARIA children role not present: group, option" | `ul#tfp-list[role=listbox]` > `li[role=presentation]` > `p.tfp-note` "No matching field."; 0 option, 0 `aria-selected`, 0 `tfp-row-N` |
| the Saved pane (at open) | `aria-valid-attr-value`, critical: x7 on Test runs (the search and 6 nav rows), x5 on the run view (the search and 4): "Invalid ARIA attribute value: aria-controls=\"tfp-list\"" | `#tfp-list` absent; the search `aria-expanded="true"`, `aria-controls="tfp-list"`; every nav row `aria-controls="tfp-list"`; Chromium's tree: the combobox WITHOUT `controls`, the nav buttons without |
| a group's list at rest | zero violations in every cell; the touch cells' `color-contrast` incompletes (16: the search "has no value", the rows "partially obscured": the UI review's UI-3, the overrun's) | 7 references, all resolving; `listbox "Fields"` with its options, `selected` on the cursor |

The run view at rest carries 20 such `color-contrast` incompletes
(identical on the tip and under the ruled shape: not this change's). In
no state does either picker's search carry an `aria-activedescendant`.

THE KEYBOARD ON THE TIP (the script untouched). In the empty search
Enter, ArrowDown and ArrowUp open nothing (the walk's own guard on an
empty `flatRows`); PageDown lands on Saved (the one nav row whose count
the query does not bind: its saved filters') and clears the query. IN
THE SAVED PANE, unasked by either record: Enter opens the VALUE STEP of
an invisible row (the first group's first field: `sections` falls back
to the first group at rest) and focus falls to `BODY` (the search
unmounts and the value step lands focus nowhere); ArrowDown and
ArrowUp move a cursor nothing renders; ArrowDown twice and Enter open
another invisible row; PageDown shows the Status list with the cursor
on `verdict`; Tab walks to the Saved nav row.

THE CANDIDATES, BY AXE (dark at 1440; the run view answers alike, its
nav rows fewer by two):

| The empty search | axe |
|---|---|
| A1 the tip: the note in a PRESENTATIONAL item | VIOLATION `aria-required-children` critical x1 |
| A2 the note's item `aria-hidden="true"` (A2b: the note's `p`) | no violation; INCOMPLETE `aria-required-children` x1: "Expecting ARIA children role to be added: group, option" (the engine hides the item, finds no content, asks for review) |
| B the role dropped, the item still presentational | VIOLATION `list` serious x1: "List element has direct children that are not allowed: [role=presentation]" |
| B2 the role dropped, the item BARE | CLEAN: 0 violations, 0 incomplete |
| B3 B with the list's name dropped | `list` alike (the item is the cause, never the name) |
| C the note outside, a CHILDLESS listbox | INCOMPLETE `aria-required-children` x1 |
| D the note's item `role="option"` | clean by axe, a lie: the note would be the cursor |
| E `aria-busy="true"` on the empty listbox | clean by axe, a lie on a settled state (ARIA 5.2.6's remedy is a widget mid-update) |
| B4 B2 with the search `aria-expanded="false"`; B5 B4 with the search's `aria-controls` dropped too | CLEAN both: a CLOSED combobox may name nothing (the engine's own pass) |

| The Saved pane | axe |
|---|---|
| S1 the search's and the nav rows' references absent | VIOLATION `aria-required-attr` critical x1 on the search: "Required ARIA attribute not present: aria-controls" (an EXPANDED combobox requires it) |
| S3 the search's reference absent alone | `aria-required-attr` x1 and the nav rows' `aria-valid-attr-value` x6 |
| S8 the nav rows' references absent alone | `aria-valid-attr-value` x1 (the search) |
| S2 the Saved pane's container wears `id="tfp-list"` | CLEAN |
| S7 the search controls the body (a new id), the nav rows' references absent | CLEAN |
| S4 `aria-expanded="false"` on the search ALONE | `aria-valid-attr-value` x6 (the run view x4): the nav rows stay red |
| S4b `false` on the search AND every nav row | clean by axe, a state those buttons never show |
| S9 the archived candidate WHOLE: `false` on the search, the search's and the nav rows' references absent | CLEAN; the tree: `combobox {autocomplete: list, expanded: false}`, the nav buttons bare |

So: the archived candidate's two halves are each necessary and together
sufficient; neither of the brief's two in-list shapes is clean (one is
the violation, the other moves it to the review channel); the role
dropped is clean only with the item bare; and "the references dropped"
cannot reach the search while it reads expanded.

THE RULED SHAPE, BUILT (design 2's four laws): ZERO violations in all
fifteen scans; the incomplete channel the tip's, node for node (the
touch cells' 2, 16 and 1 `color-contrast`; the run view's 20 at rest).
THE TREES: the empty search: `combobox "Search all fields…" {autocomplete:
list, expanded: false, controls: tfp-list}` > `list "Fields"` >
`listitem` > `paragraph` "No matching field."; the nav buttons bare. The
Saved pane: `combobox {autocomplete: list, expanded: false}` (its
dangling reference is not exposed), the nav buttons bare, the saved
rows. At rest: as on the tip. THE KEYBOARD: the empty search as on the
tip; THE SAVED PANE: Enter, ArrowDown, ArrowUp and ArrowDown twice then
Enter open nothing, the search stays mounted and IS the active element,
the Saved pane shows; PageDown shows the Status list, the search
`expanded: true`, one `aria-selected="true"` (the cursor reset to the
first row). THE LOOK: fifteen before and after pairs, 0 differing
pixels (PIL's `ImageChops.difference`, every pair one size).

## 2. The law, and why each other shape stays out

THE SOURCES, quoted. WAI-ARIA 1.2, `combobox`: Required States and
Properties `aria-controls`, `aria-expanded`; "A `combobox` is said to be
expanded when both the `combobox` element showing its current value and
its associated popup element are visible. Authors MUST set
`aria-expanded` to `true` on an element with role `combobox` when it is
expanded and `false` when it is collapsed."; "Authors MUST ensure the
popup element associated with a `combobox` has a role of `listbox`,
`tree`, `grid`, or `dialog`. Authors MUST set `aria-controls` on a
`combobox` element to a value that refers to the `combobox` popup
element." `listbox`: Required Owned Elements `option`, `group` to
`option`; on an empty listbox: not stated. 5.2.6 Required Owned
Elements: "There may be times that required owned elements are missing,
for example, while editing or while loading a data set. When a widget is
missing required owned elements due to script execution or loading,
authors MUST mark a containing element with `aria-busy` equal to
`true`." The APG's combobox pattern: "The combobox element has
aria-controls set to a value that refers to the element that serves as
the popup. Note that `aria-controls` only needs to be set when the popup
is visible."; "When the combobox popup is not visible, the element with
role `combobox` has aria-expanded set to `false`."; "the popup may
appear and disappear as the user types"; on a no-results popup: not
stated. THE ENGINE (axe 4.14.1): `aria-required-children` matches an
EXPLICIT role with required owned elements only (a `ul` without the
attribute is never asked); a presentational item is transparent and its
text counts as content, so the tip is a violation; an item hidden from
AT is skipped, and a listbox with no content is "needs review" (its
`reviewEmpty` list names `listbox`); `aria-busy="true"` passes it;
`aria-valid-attr-value` resolves an `idref` and passes it on a closed
combobox; `aria-required-attr` passes a closed combobox; the `list`
rule refuses a `presentation` item in a plain list.

THE HOUSE. `RunSwitcher.vue` and `ResultDefectLinks.vue` are the two
search comboboxes the house has beside the pickers, and they agree:
`:aria-expanded` bound to having options, `aria-controls` constant on
the list's id, `aria-activedescendant` on the cursor's option, and the
no-match line OUTSIDE a listbox they do not render without one
(`ResultDefectLinks.vue`'s own header: "the WAI-ARIA editable-combobox
shape the house uses (RunSwitcher/TorFilter)"). The grouped list's
toggle (web-ui-shell, "A group's expand toggle names the rows it
shows"): `aria-controls` worn while its rows render and "no
`aria-controls` while ... none of its rows renders". `web/STYLEGUIDE.md`
"A11y floors": "a flat list's group toggle carries `aria-controls`
naming the rows it shows, absent while none render". The pickers stand
outside both: a constant `aria-expanded="true"` and the note INSIDE
the list (the archived `fix-group-by-picker-a11y` carried the group-by
picker's markup, where the none row keeps the listbox never empty); the
filter picker's nav rows, alone, wear their reference always.

THE RULING, four laws. ONE CONDITION turns them all: the listbox owns
an option (`flatRows.length > 0`).

1. **THE LISTBOX EXISTS WHILE IT OWNS AN OPTION.** `ul#tfp-list`'s
   `role` is bound (`listbox` with a row, absent without); the no-match
   note's `li` is BARE. A plain list holding one quiet fact is what the
   empty search IS; Chromium exposes `list "Fields"` > `listitem` >
   the note, so a reader finds the words. WHY NOT THE OTHERS: A2 hides
   the one sentence the state has to say from the very users the rule
   protects and still lands on review; C moves the note out and leaves a
   childless listbox on review; D makes a sentence an option (the
   cursor, `aria-selected`, Enter); E tells AT a settled list is
   loading; B alone reds `list`: a plain list's item may take no
   presentational role. THE HOUSE'S OTHER SHAPE (the listbox unrendered
   without an option, the note a sibling line: `RunSwitcher`'s and
   `ResultDefectLinks`') is NOT TAKEN here: the picker's note stays in
   its list column as its sibling's does, the element keeps the pane's
   geometry, and `#tfp-list` keeps meaning "the list" to every test. It
   is clean by axe as well (measured by DOM edit on the built shape,
   both themes: 0 violations, 0 incomplete; C's review verdict was the
   CHILDLESS listbox's, which keeps the role).
2. **THE SEARCH IS EXPANDED WHILE ITS LISTBOX IS.**
   `:aria-expanded="flatRows.length > 0"`; `aria-controls="tfp-list"`
   stays. The house pair exactly (`RunSwitcher.vue`: `:aria-expanded=
   "visible.length > 0"` over a constant `:aria-controls`). In the
   Saved pane the reference names an absent id: the engine passes a
   closed combobox's (measured, S4's search and the built shape), the
   APG allows it ("only needs to be set when the popup is visible"),
   and the run switcher's does the same.
3. **A NAV ROW'S REFERENCE IS WORN WHILE THE LISTBOX EXISTS.**
   `:aria-controls="flatRows.length ? 'tfp-list' : undefined"` on each
   `.tfp-navrow`: the toggle law verbatim (the grouping picker's nav
   rows carry none at all: its shape is a subset of this one).
4. **THE SAVED PANE OWNS NO ROW.** `sections` answers an empty list at
   rest while `navKey` is `saved`, before the first group's fallback.
   Through the same condition the search reads collapsed there, the nav
   rows name nothing, and the walk's own guards make Enter and the
   arrows act on nothing (design 3). The tip's Enter in that pane
   opened a row the pane never showed and dropped focus to the body:
   pre-existing, found by this lane's measure, and the direct
   consequence of the brief's "the search's Enter".

NOT TAKEN: THE CARD AS THE POPUP (the component's convention until
now): `aria-expanded` constant true, and the right pane's container
wearing the id in each of its forms (S2: one attribute) or the search
controlling the body (S7). Both measured clean, and the smallest edits
in the table. They leave ARIA 1.2's MUST on the popup's role unmet in
two states (the role-less Saved container, the plain list) under an
`expanded` that promises a popup, and they keep the Saved pane's
invisible walk. Recorded as the fold should the review prefer the
smaller change: S2's exact shape is the Saved pane's `div` gaining
`id="tfp-list"` (the two branches never render together), with laws 1
and 4 standing and laws 2 and 3 dropped. ALSO NOT TAKEN: S4b (a state
the nav rows never show); the Saved pane as a second listbox (the
archived design 3's ruling stands: its rows apply at once).

## 3. The keyboard consequence

THE EMPTY SEARCH (measured on the built shape, each theme and width):
Enter, ArrowDown and ArrowUp: the card stays, the search stays mounted
and holds focus, no value step opens; nothing carries `aria-selected`;
no `tfp-row-N` id exists, so the walk's scroll-into-view finds nothing
and stays silent. The nav's own keys keep their walk: PageDown and
PageUp read the nav's counts, so from the empty search PageDown lands
on Saved (the one row whose count the query leaves) and clears the
query: the Saved pane shows, the search reads collapsed still.

THE ACTIVE DESCENDANT. Neither picker names one in any state (measured
on the tip's and the built shape's trees of the filter picker; read in
the grouping picker's source), where the APG asks for it
("the combobox has aria-activedescendant set to a value that refers to
the focused element within the popup") and the house's two comboboxes
do. The law for this change: THE EMPTY STATE OWNS NO CURSOR. There is
no option, no `aria-selected` carrier and no row id in it, so no
binding can name it: a later `:aria-activedescendant` on
`tfp-row-${activeIdx}` finds no element and stays absent (Vue writes no
attribute for `undefined`). The binding itself is the pickers' combobox
change (the proposal's Deferred), with `aria-selected` against the pick
and the announcement through `#tor-live`.

THE SAVED PANE. The tip's Enter is in design 1. Ruled: the walk, the
cursor and Enter act exactly while the listbox exists; in the Saved
pane they act on nothing and focus stays in the search. PageDown still
walks: it shows a group's list with the cursor reset to the first row
(`activeIdx` clamps to 0 when `flatRows` empties: the standing watcher).
WHAT DOES NOT MOVE: Escape's two steps (the scope, then the close), Tab's
walk (the search, the nav rows, the saved rows or the first option; the
engine's contract), the scope prefixes, `openField`, the value step and
its back, every testid.

## 4. The empty state's look, both themes, against the tokens

NO STYLE EDIT: the template's attributes alone. Measured on the built
shape and identical to the tip in all fifteen pairs (0 differing
pixels), the design basis the tokens and the ladder, not a redraw.

- **The note** (`.tfp-note`): `--color-text-muted` (dark `#a2afae`, read
  `rgb(162, 175, 174)`; light `#596463`, `rgb(89, 100, 99)`), 13 px
  (`--tor-text-xs`; above `--tor-text-min`, the 12 px floor), weight
  400, line height 19.5 px (the font's normal), padding 8 px
  (`--tor-space-2`), no margin, no fill of its own, opacity 1 (L22).
- **The fill under it**: the card's `.tor-pop` background
  `--color-bg-overlay` (dark `#212c2c`, read `rgb(33, 44, 44)`; light
  `#fbfefe`, read `rgb(251, 254, 254)`: `brand.css`'s value).
- **The ratios**, by compositing each ancestor's fill: 6.35:1 dark,
  6.04:1 light (AA's 4.5:1 met with margin, as the dimmed nav row's
  muted text reads next to it).
- **The box**: the note 320 by 35.5 at 1440 (the list 320 by 197, the
  card 480 by 237); 182 by 35.5 at 390 (the list 182 by 269, the card
  316 by 321): one line whole at both widths (scroll box equal to
  client box).
- **Around it**: the search with its inset ring; the nav column (the
  active group keeps its fill and reads 0; the other groups dim to the
  muted tier with 0; Saved keeps its count, which the query does not
  bind); the right column otherwise empty. The rung is the ladder's
  NOTE ("a quiet fact inside a panel, never an action, never a centered
  pane": `web/STYLEGUIDE.md`, "Patterns"), in the picker's own dense
  xs scale (its kind and its filter text's), not the page's
  `.tor-empty-note` (sm, 8 by 12): the note was never this change's to
  resize, and no ruling asks it.
- **At 390** the overrun (UI-2, deferred) shows in the shots as on the
  tip: the search field 13 px past the card's edge.

THE GLANCE: in both themes, at 1440 and at 390, the card reads as at
rest, with one quiet line where the rows were; the copy "No matching
field." is unchanged (no em dash; sentence case).

## 5. Pins and the mutants that red them

| # | Tier | The pin | Red (the mutant) |
|---|---|---|---|
| P1a | unit, `torFilter.spec.ts` (the P3 describe, `mountFilter` and `openPicker`) | A search that matches nothing: `#tfp-list` carries NO `role` attribute and keeps its id and its name "Fields"; the note inside an `li` that carries no role; nothing under the picker with `option`, `aria-selected` or a `tfp-row-N` id; the search `aria-expanded="false"`, its `aria-controls="tfp-list"` resolving to that list; no `.tfp-navrow` with `aria-controls`; Enter, ArrowDown and ArrowUp: the search mounted, no value step; PageDown: the query cleared, the Saved nav row active | the role left `listbox`; `presentation` back on the note's item; `aria-expanded` left true; a nav row's reference made constant |
| P1b | unit | A group's list at rest: `#tfp-list` a listbox named "Fields"; the search `aria-expanded="true"`; every nav row's `aria-controls` resolving to it; Enter on the cursor's row opens its value step (the standing cell) | the role binding inverted |
| P1c | unit | The Saved pane at open: `#tfp-list` absent; the search `aria-expanded="false"` with `aria-controls="tfp-list"`; no nav row with `aria-controls`; Enter, ArrowDown and ArrowUp: no value step, the search the document's active element, the Saved pane showing; PageDown: the listbox, `aria-expanded="true"`, exactly one `aria-selected="true"` | `sections` answering the first group's rows under the Saved pane again (the search reads expanded, Enter opens the value step); `aria-expanded` left true; a nav row's reference constant |
| P2 | journey, `ds-runs-narrow.e2e.ts` (the filter picker's cells: 390 touch dark and light, 1440 light; the run view dark at 1440) | axe over the panel gates SIX rules (`color-contrast`, `aria-allowed-role`, `nested-interactive`, `aria-required-children`, `aria-valid-attr-value`, `list`) at every impact level, and the incomplete channel of the last three reads zero nodes: at open (the Saved pane), the saved row under the pointer, at rest, a registry row under the cursor, the dimmed nav row, a search that matches nothing (no rule logged), the light theme at rest; the no-match cell reads the DOM (P1a's), the keyboard (the search mounted and focused after Enter) and the note's look (its computed colour the muted token resolved on it, 13 px, an 8 px inset, one line: the scroll box equal to the client box, in the cells that reach it (dark at 390 touch, light at 1440: the `dark || !touch` branch)); the open cell reads the Saved pane's DOM (P1c's) | the role left `listbox` (the no-match cell: `aria-required-children`); `presentation` back (`list`); a nav row's reference constant (the open cell x6, the run view x4; the no-match cell by its DOM read); a childless listbox (the incomplete channel); an `aria-hidden` note (the no-match cell's DOM read alone: on the ruled shape the list is plain and axe asks it nothing); `aria-expanded` left true (the DOM reads); `sections`'s branch dropped (the open cell's reads) |

A9: the mutants run on the shared caches and are logged. A4: the
mechanics are the implementer's; the hazards: (1) `AXE_GATED` names four
rules for the group-by picker's cells too: the filter picker's cells
take their own six (a second list or a parameter), and the group-by
cells' gating does not move; (2) `scanPanel` reads a gated rule's
incomplete nodes as contrast candidates and logs the rest `unverified`:
for the filter picker's cells an incomplete node of
`aria-required-children`, `aria-valid-attr-value` or `list` FAILS the
cell (measured on the role-kept shapes: the childless listbox lands there; the `aria-hidden` note on the ruled shape is the DOM read's); (3) the
no-match cell's `logOnly` argument leaves, and its assertion "the note's
list item is presentational" flips to "carries no role" (its locator
`#tfp-list .tfp-note` still finds the note: the list element stays);
(4) the unit's `openPicker` opens on the Saved pane (its mounted filter
carries saved filters): P1c needs no click, P1b clicks a nav row first,
and P1a types from the field list (typing from the Saved pane shows the
list: one more assertion's worth); (5) jsdom lays nothing out: the look
is the journey's alone; (6) the seed carries no saved filter: the cells
make one through `ensureSavedFilter`, the count reported; (7) "the
search keeps focus" is `document.activeElement` after the cell focused
the input (`trigger('keydown')` moves no focus of its own).

## 6. Zones, docs and the landing order

| Zone | Files | Laws |
|---|---|---|
| Z1 the filter picker | `web/src/components/filter/TorFilterPicker.vue` (the list's `role`; the note's item; the search's `aria-expanded`; the nav rows' `aria-controls`; `sections`'s Saved branch; the comments) | 1 to 4 |
| Z2 the unit pins | `web/tests/torFilter.spec.ts` (the P3 describe) | P1 |
| Z3 the journeys | `web/tests/journey/ds-runs-narrow.e2e.ts` (the filter picker's cells; the gated list) | P2 |
| Z4 the styleguide | `web/STYLEGUIDE.md` ("A11y floors": one hunk) | docs |

Untouched: `TorFilter.vue`, `TorGroupByPicker.vue`, `TorPopover.vue`,
`RunSwitcher.vue`, `ResultDefectLinks.vue`, `MilestoneCombobox.vue`,
`base.css`, `tokens.css`, `brand.css`, `DESIGN.md`,
`web/tests/designLaw/*` (the ratchet lists stay EMPTY).

THE ORDER: `fix-listbox-hosts-kind` is open at `33a46e09` (Z1
`ResultDefectLinks.vue`, Z2 `MilestoneCombobox.vue`, Z3
`defectsCustomPatterns.spec.ts`, Z4 `milestoneCombobox.spec.ts`, Z5
`web/tests/journey/` for ONE NEW file, Z6 `web/styleguide/TorPopover.md`).
The two zone maps meet on the directory `web/tests/journey/` alone: that
change adds a file, this one edits `ds-runs-narrow.e2e.ts`; disjoint by
file, either order lands. The deltas touch different spec files. A
SECOND change opened while this spec was written,
`fix-switcher-overflow-tab-trap` (`98b32e5c`): `TorPopover.vue`,
`TorPopover.spec.ts`, `web/styleguide/TorPopover.md` and
`web/tests/journey/` for "a file of the implementer's choosing" (its
pins 1, 2 and 7). Its pin 7 (the grouping picker on Test runs) would naturally sit in
`ds-runs-narrow.e2e.ts`, whose picker cells and gated list this change
edits. THE MASTER's RULING: the tab trap's journey pins land in a NEW file
under `web/tests/journey/`, and `ds-runs-narrow.e2e.ts` is this change's alone
until it lands. Its delta is `design-system`'s;
the main spec's query-builder block is byte-identical at `98b32e5c`.

DOCS RIDING THE CHANGE: `web/STYLEGUIDE.md`, "A11y floors", after the
body-inset sentence: "A SEARCH'S LISTBOX EXISTS WHILE IT OWNS AN OPTION:
the list wears its `listbox` role only with a row to walk, an empty
search leaves it a plain list whose note sits in a bare item, the search
reads `aria-expanded` true exactly while the listbox exists (keeping
`aria-controls` on the list's id: the run switcher's pair), and a nav
row's `aria-controls` is worn exactly while the listbox exists (never a
listbox without an option, never a reference to nothing)
(fix-filter-picker-empty-listbox)." The MODIFIED requirement is the
spec's doc.

## 7. The review tiers

The spec review: opus (hard rule 2), round 1 and any round with a logic
change; re-checks on sonnet (A6). The code review: sonnet (product code:
one component's four template edits and one computed's branch), by
mutation.
The UI review: NO PIXEL MOVES (measured: fifteen pairs at 0 differing
pixels; the change writes attributes and one branch), so the master's
call as `fix-listbox-hosts-kind` reasons it: a did-it-render pair at the
flash tier over the empty search and the Saved pane, both themes, 1440
and 390, with the axe scans of the implementer's own run, is the most
this change asks; an opus glance is welcome, never required. Code and
UI in parallel on one commit (A10).

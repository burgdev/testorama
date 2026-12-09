# Design: fix-listbox-hosts-kind

## 0. The ruling, and one correction to the brief

THE RULING (the opus spec review of `fix-run-switcher-row-semantics`,
round 1, at `eb52645a`; proposal, Why): ONE change, the two hosts made
compliant plus the sentence and its doc row. The sentence is carried
VERBATIM (design 3). The two hosts are `ResultDefectLinks.vue` (the
attach picker) and `MilestoneCombobox.vue` (the milestone picker).

THE CORRECTION. The dispatch brief says the two hosts "still mount
without" `kind="listbox"`. They mount WITH it: `MilestoneCombobox.vue`
since `112227c3` (2026-11-23), `ResultDefectLinks.vue` since `81d494f2`
(2026-11-24), both read so at the review's `eb52645a` and at this
change's base `3c235cf3`. The violation the reviewer named (that
change's design 5 (b): "two other hosts mount `kind="listbox"` over a
filter field today") is the KIND ON A PANEL THAT IS NOT A LISTBOX: the
same `aria-required-children` the switcher had. The direction is the
switcher's own, `listbox` to `dialog`. Read literally ("make them mount
`listbox`") the brief would find nothing to do and leave the defect; this
design follows the finding file and flags the inversion to the master.

## 1. What a kind moves, read over the engine

`TorPopover.vue` reads `kind` in four places and moves three things: the
panel's `:role="kind"` (its `aria-label` is `label`'s at every kind), the
trigger's `'aria-haspopup': props.kind` in `triggerProps`, and the
keyboard contract's K5 arm (`onTriggerKeydown` returns early for a
`listbox`: a Tab on the trigger is left to the browser; a `dialog` or
`menu` intercepts it into the panel's first tabbable). The fourth read is
the prop's own type and default. No style under `web/src` keys on
`[role="listbox"]` or `[role="dialog"]`, and the engine's style block
keys on no role: THE KIND MOVES NO PIXEL. So the before and after differ
in two attributes, one key handler's arm and the axe verdict, at every
width and theme alike (design 2, measured).

K5's CONSEQUENCE, NAMED. Under `listbox` a Tab on the trigger of the
open panel runs the browser's own Tab: focus leaves the trigger, and K6
(focus leaving) closes the panel. Under `dialog` the Tab is intercepted
into the panel's first tabbable. On both hosts the state is rare by
construction (every open moves focus into the panel, K2) but reachable:
a browser's focus restoration, a hand put on the trigger. Measured, not
inferred (design 2).

## 2. The measurement (the probe)

THE SETUP. The lane's scratch server through the journey recipe
(`JOURNEY_PORT=8920`, the demo seed plus the journey seed; the compile
capped at four workers), the SPA from source through Vite on loopback
8921, Playwright 1.64.1 over Chromium for Testing 159.0.8154.6, axe-core
4.14.1 through `@axe-core/playwright` 4.14.0. Four runs of one probe,
each a fresh page per cell: (A) the tip, `kind="listbox"`; (B)
`kind="dialog"` on both hosts; (C) B plus `role="listbox"` and
`aria-label="Milestones"` on the milestone list alone; (D) C plus
`role="presentation"` on its list items. The cells: 1440 by 900, and 390
by 844 with touch, light and dark by the H1 recipe (the emulated scheme,
the app's theme key, `data-theme` asserted before every scan). The
reaches: the milestone picker on `ci-nightly#1`'s report head; the attach
picker on the same testrun's `api/login` result, the detail's Defects
tab (an auth=none viewer triages). The probe, its seven run logs (the
tip read in three runs: both hosts, the attach cells, the candidates
state) and the last run's four screenshots (the milestone picker, variant
D) sit under `_work/probes/fix-listbox-hosts-kind/` (untracked, like the
briefs); the source was restored after the runs.

EVERY FACT BELOW IS IDENTICAL at 1440 and at 390, in both themes, except
the dark-only contrast findings of design 6 (b). "Leaves" means: focus
leaves the trigger for the page's next tabbable and the panel closes.

### 2.1 MilestoneCombobox

| Read | A: the tip (`listbox`) | B: `dialog` | C: B + the list's role | D: C + presentational `li` |
|---|---|---|---|---|
| the panel's role, name | `listbox`, "Milestone" | `dialog`, "Milestone" | `dialog` | `dialog` |
| the trigger's `aria-haspopup` | `listbox` | `dialog` | `dialog` | `dialog` |
| listboxes under the panel | 0 (the `ul` has no role) | 0 | 1: `ul.mst-list "Milestones"` | 1 |
| options / tabbables in the panel | 3 / 4 | 3 / 4 | 3 / 4 | 3 / 4 |
| axe over the panel, gated | `aria-required-children` critical x1 on the panel; `aria-required-parent` critical x3 (every option) | `aria-required-parent` critical x3 | `aria-required-children` critical on the list; `aria-required-parent` critical x3; `listitem` serious x3 | ZERO |
| Tab from the trigger, panel open | LEAVES: `pane-tab-tests` | the filter field, panel OPEN | as B | as B |
| Tab from the field (first tabbable) | the first option button, inside | same | same | same |
| Tab from the last option | `pane-tab-tests`, closed (K3) | same | same | same |
| Shift+Tab from the field | the trigger, closed (K4) | same | same | same |
| Shift+Tab from the trigger | `report-menu`, closed | same | same | same |

FOCUS AFTER THE OPEN: the PANEL holds focus, not the filter field (the
host's `searchEl.focus()` after its own `nextTick`, then the engine's
`nextTick(() => panelEl.focus())`): the kind does not move it (A to D
alike); design 6 (c).

### 2.2 ResultDefectLinks

| Read | A: the tip (`listbox`) | B: `dialog` |
|---|---|---|
| the panel's role, name | `listbox`, "Defects to attach" | `dialog`, "Defects to attach" |
| the trigger's `aria-haspopup` | `listbox` | `dialog` |
| listboxes under the panel: at open / after a search answers | 0 / 1: `ul.rdl-cands "Defects to attach"` | 0 / 1 (the same list) |
| tabbables in the panel | 1 (the combobox field; the rows' Attach buttons are `tabindex="-1"`) | 1 |
| axe at open | `aria-required-children` critical x1 on the panel | ZERO |
| axe with a candidate | `aria-required-children` critical x1 on the panel; `nested-interactive` serious x1 on the option | `nested-interactive` serious x1 on the option (design 6 (a)) |
| Tab from the trigger, panel open | LEAVES: the suggestions' first row (`result-defects-row-…`) | the combobox field, panel OPEN |
| Tab from the field (the only tabbable) | the suggestions' first row, closed (K3) | same |
| Shift+Tab from the field | the trigger, closed (K4) | same |
| Shift+Tab from the trigger | `detail-tab-attachments`, closed | same |

The candidates list is `v-if`'d on a search's answer: at open the panel
is a listbox holding a field and nothing else, which is why the critical
finding reads at open too. The search word was `journey` (the demo
project's one defect after the journey seed, "journey-new-defect": one
candidate).

WHAT THE TABLES SAY. (1) The kind moves exactly the role, the attribute
and the trigger's Tab: every landing inside the panel is the same letter
for letter across the columns (K3 and K4 never read the kind). (2) B
alone makes the attach picker clean at open; the milestone picker needs
the role on its list (B still reads `aria-required-parent` on every
option). (3) The role on the `ul` ALONE is worse than none (C): a
`listbox` owns options, and a plain `li` is a `listitem` with no list.
The wrappers must be presentational (D), the shape the grouping picker
landed (`TorGroupByPicker.vue`: "the `li` round it ... take
`role="presentation"`: a list item takes no role of its own") and its
law words ("its list items ... presentational (no role of their own)",
`web-ui-query-builder`). `role="none"` reads the same to axe (measured
in D's first run); the house's spelling at its ten sites is
`presentation`, and the spec names that one.

## 3. The sentence: its text, its home, its scenario, its doc row

THE TEXT, verbatim from the ruling:

> A popover's `kind` names what its panel is. A `listbox` kind SHALL be
> mounted only by a panel that IS the listbox, its options and nothing
> else; a panel that holds a field, a list or any control SHALL mount
> `dialog` and carry the `listbox` role on its inner list, under its own
> name.

THE HOME: design-system's "The popover keyboard contract" (MODIFIED;
the main spec's block at `3c235cf3` byte for byte, plus the sentence as
its own paragraph after the body and one scenario at its end). Why
there: the requirement already speaks per kind (its K5 bullet names the
`listbox` exemption); the sentence says which kind a host may mount.
The sentence sits after the preview-focus paragraph, the law of the
host, and before the scenarios.

THE SCENARIO, "A panel that holds more than its options mounts dialog",
is written host-agnostic (the law) and pins structure, not a site: the
panel's role `dialog` under its label, the trigger's `aria-haspopup`
`dialog`, at most one listbox under the panel, named and owning every shown
option through presentational wrappers alone, `aria-required-children`,
`aria-required-parent` and `aria-allowed-role` at zero; the mutant: the
kind mounted again reads `listbox` twice and the scan critical. The
three rules ARE the sentence's structural reader: wherever axe scans an
open panel, a kind that lies about its panel reds. The two sites' pins
live in the sites' own requirements (designs 4.1 and 4.2).

NO RATCHET LAW, NO KNOWN LIST. A corpus law ("no host mounts
`kind="listbox"`") would forbid the true listbox panel the sentence
allows and is not written. The ratchet's files are untouched: the lists
are empty and stay empty (the ruling's own reason).

THE DOC ROW (`web/styleguide/TorPopover.md`, the API table's `kind` row;
its Meaning today reads "the panel's role"). The row's Meaning becomes,
exactly: "the panel's role. A popover's `kind` names what its panel is:
mount `listbox` only on a panel that IS the listbox, its options and
nothing else; a panel that holds a field, a list or any control mounts
`dialog` and carries the `listbox` role on its inner list, under its own
name (its list items presentational where they wrap the options:
fix-listbox-hosts-kind)". No other line of the chapter moves (K5's row
already states the exemption).

## 4. Each host: the shape on the tip, the change, what stays

### 4.1 ResultDefectLinks (one attribute)

The panel is the engine's `dialog` named "Defects to attach", holding
the combobox field ("Search defects to attach", `role="combobox"`,
`aria-controls` the list's id) and the notes; once a search answers, the
candidates list `ul.rdl-cands[role="listbox"][aria-label="Defects to
attach"]` joins it. The list ALREADY carries the role and the same words
as its name: nothing moves to it and no copy is written (the switcher's
ruling: a shared name is permitted, and the words are the tip's own).
The rows are `li[role="option"]`, the listbox's own children. THE
CHANGE: `kind="dialog"`, and one clause of the header's "THE PICKER
(U10)" paragraph naming the kind's reason. THE K5 CONSEQUENCE (design
1): a Tab from the trigger of the open panel now enters the field.

HOME: `web-ui-defects`, "Manual secondary defect links" (MODIFIED: the
main block byte for byte plus THE ATTACH VERB's PICKER IS A DIALOG OVER
ITS LIST and one scenario). The requirement is the verb's (the
component's home since `add-custom-patterns` ADDED it); the picker had no
scenario anywhere in the main specs until now. Both mounts (the result
detail's Defects tab through `ResultDefectsTab`, the case view's) are the
one component: the unit cell reads the component, the journey walks the
report's tab.

### 4.2 MilestoneCombobox (three attributes)

The panel is the engine's `dialog` named "Milestone", holding the filter
field ("Filter milestones or create one"), the loading, error and empty
notes, the list and the action error line. THE CHANGE: `kind="dialog"`;
`role="listbox"` and `aria-label="Milestones"` on the options' `ul`;
`role="presentation"` on each of its `li`; one clause of the header
comment. The options stay the row buttons (`button[role="option"]`,
each with its `aria-selected`, its testid, its handlers): the grouping
picker's shape, measured clean in D.

THE NAME, RULED: "Milestones", the list's own. The plural is the
product's word for the set (the rail's Milestones, the lane's), where
the dialog keeps the control's singular ("Milestone", the tip's words).
The list holds "Unassigned" and the create row beside the milestones:
the name is the list's SUBJECT, as the grouping picker's listbox "Grouping
fields" holds its "No grouping" row. Not taken: the panel's words on the
list (a singular name over a plural set); `aria-labelledby` the trigger
(the trigger's name changes with the assignment; a list's name should
not).

WHAT STAYS, recorded: the options are tabbable (four tabbables in the
panel; Tab walks the field then each option, K3 closing at the last):
the host's own keyboard model (the arrows move the cursor, Enter
commits), untouched by the sentence's law and by this change (design
6 (c)). The action and load errors keep `role="alert"`. The compact
frame's tokens (design-system's "The compact milestone frame is a
token") are untouched: the trigger's box is the same.

HOME: `design-system`, ADDED "The milestone picker's panel is a dialog
over its list", beside the component's token law (its only other home in
the main specs: no web-ui capability ever specced the control). Both
mounts (the report head's compact form, the unassigned runs lane's) are
the one component; the journey walks the report head.

## 5. Pins and the mutants that red them

| # | Host | Tier | The pin | Red (the mutant) |
|---|---|---|---|---|
| 1 | attach picker | unit, `defectsCustomPatterns.spec.ts`, the picker's standing test | after open: the panel's role `dialog` under "Defects to attach", the trigger's `aria-haspopup` `dialog`; after the search answers: exactly ONE listbox under the panel, the candidates list, named, its id the field's `aria-controls`; focus put on the trigger while open, a Tab intercepted and landed on the combobox field | `kind="listbox"` back: the role and the attribute read `listbox`, the Tab not intercepted |
| 2 | attach picker | journey, 390 with touch, both themes, the report's Defects tab | at open and with a search that answers: axe over `.tor-pop` at every impact level, `aria-required-children`, `aria-required-parent` and `aria-allowed-role` zero; the shape (role, name, attribute, the listboxes under the panel) in the record | `kind="listbox"` back: `aria-required-children` critical on the panel, in both states |
| 3 | milestone picker | unit, `milestoneCombobox.spec.ts` | after open: the panel's role `dialog` under "Milestone", `aria-haspopup` `dialog`; exactly one listbox under the panel, the options' `ul`, named "Milestones"; every option's nearest `[role="listbox"]` is that `ul`; every `li` under the panel carries `role="presentation"`; focus on the trigger while open, a Tab intercepted and landed on the filter field | the kind back (the first three reads and the Tab); the `ul`'s role dropped (no listbox: the nearest read empty on every option); the `presentation` dropped (a bare `li` reads) |
| 4 | milestone picker | journey, 390 with touch, both themes, the report head | at open: the same scan, the same three rules; the shape in the record | the kind back (critical on the panel and on every option); the role alone (`aria-required-children` on the list, `listitem` x3) |
| 5 | the engine | unit, `TorPopover.spec.ts`, UNEDITED | P3 (K5: "a listbox's Tab is left to the field") and P4 (K6: a listbox's trigger) stay green: the engine keeps its kind and its contract | none (untouched by design) |

The standing assertion `defectsCustomPatterns.spec.ts` makes on the
attach trigger's `aria-haspopup` moves from `listbox` to `dialog` (the
one test that names the kind: counted over `web/tests`). A9: every
mutant is applied, run, restored, its checksum logged. A4: the mechanics
are the implementer's; the hazards: (1) jsdom runs no axe: the unit
cells read attributes and structure, the journey scans. (2) Both panels
teleport to the layer container at body level: the unit queries
globally (the standing test does). (3) K5 reads `isPinned()`: the cell
opens by a click on the trigger, then focuses the trigger and reads the
dispatched keydown's `defaultPrevented` and `document.activeElement`.
(4) The candidates list is `v-if`'d: the attach cell's "exactly one
listbox" read runs after the debounce answers; at open it reads zero
and the pin says so. (5) THE JOURNEY WAITS ON STABLE FACTS: the attach
cell's search word comes from a defect the cell creates (never the
seed's, which another journey may move); the milestone cell waits for
the lazy list's first answer (a count above zero), never a fixed count
(the seed's assignment is data). (6) The scan is a SIBLING of
`scanPanel` (local to `ds-runs-narrow.e2e.ts`: read and mirrored, never
imported or edited), gated at ZERO violations apart from two rules, `nested-interactive`
and `color-contrast`, which are REPORTED in the record (rule, impact,
nodes), never swallowed and never gated; the three structural rules are
named in the log (design 6 (a) and (b) are born red on the tip and are not this
change's). (7) The cells assert `data-theme` before they scan (H1).
(8) The pins run at 390 with touch: the facts are width-independent
(measured at 1440 too, design 2), and the phone is the tightest cell.
(9) `coarseFloor.vis.ts` lists the milestone trigger: its box is
untouched. (10) The styleguide's TorPopover chapter mounts `kind="menu"`
and the default: nothing there moves.

## 6. Found on the way, flagged to the master, NOT absorbed

(a) THE ATTACH PICKER's OPTION HOLDS A FOCUSABLE CHILD: axe
`nested-interactive`, serious, on `#rdl-pick-opt-0` with a candidate (A
and B alike: the kind does not move it). The row's "Attach" `button`
(`tabindex="-1"`) sits inside the `li[role="option"]`; the grouping
picker's law is "an option holds NO focusable child (it is named by its
own content)". Its fix is the option's (the row is already the pick
target by click and by Enter through `aria-activedescendant`): a small
change of its own, with its spec.
(b) THE HIGHLIGHTED ROW's MUTED WORDS, DARK THEME: axe `color-contrast`,
serious, on the milestone list's `.mst-opt.hi > .mst-opt-meta` (x1) and
on the attach candidates' `.rdl-cand.active .rdl-cand-id .tor-eid-pfx`
and `.rdl-cand-btn` (x2): the muted tier on the hover fill, L21's
`:class` blind spot's class (`.hi` and `.active` arrive through
`:class` bindings), the switcher's U1 again. Unmeasured ratios; the
contrast gate's measurer is the tool. One change for the three sites.
(c) THE MILESTONE PICKER's OPEN LANDS FOCUS ON THE PANEL, not its
field: the engine's `nextTick(() => panelEl.focus())` runs after the
host's own `searchEl.focus()` (design 2.1). A reader on the dialog
reaches the field with one Tab (K3 lets the panel's own Tab run); not a
defect of any law today. Recorded for the engine's owner: a `focus`
slot prop or an open option would let a host name the landing.
(d) THE `listbox` KIND HAS NO HOST after this change (read over
`web/src`: the prop's type and the K5 arm alone name it). The engine
keeps it (design 3); a true all-options panel may mount it some day.
(e) THE BRIEF's INVERTED PHRASING (design 0).

## 7. Zones, docs, reviews and the landing order

ZONES (each file one owner; no other change is open at `3c235cf3`):
Z1 `web/src/components/defects/ResultDefectLinks.vue` (one attribute,
one comment clause); Z2 `web/src/components/milestones/MilestoneCombobox.vue`
(three attributes, one comment clause); Z3 `web/tests/defectsCustomPatterns.spec.ts`
(the standing assertion moved; pin 1); Z4 `web/tests/milestoneCombobox.spec.ts`
(pin 3); Z5 `web/tests/journey/` (pins 2 and 4, one new file of the
implementer's choosing); Z6 `web/styleguide/TorPopover.md` (the `kind`
row); Z7 this change. UNTOUCHED: `TorPopover.vue`, `TorPopover.spec.ts`,
`designSystemLaw.spec.ts`, `designLaw/known/*.json`, `RunSwitcher.vue`,
`TorGroupByPicker.vue`, `sections/TorPopover.vue`, the token sheets,
`brand.css`.

DOCS: the one row (Z6). `DESIGN.md` and `PRODUCT.md` need no line: the
sentence is the engine's contract's, and the contract's chapter is the
styleguide's. CHANGELOG: the master's line at the landing.

REVIEWS (the owner's ruling of 2026-12-03; A5, A6, A9, A10): the spec
by opus (round 1), re-check rounds on sonnet; the code review by sonnet
(product code: two components' attributes; small: two unit cells, one
journey file, one doc row), by mutation; the UI review is THE MASTER's
CALL: no pixel moves (design 1's reading: no style keys on either role;
the before and after shots at both widths and themes are the
implementer's, tasks 1.3 and 7.4), so a did-it-render pair at the flash
tier is the most this change asks.

THE ORDER: the predecessor is archived; no other change is open; the
two MODIFIED blocks are re-verified byte-exact against the main spec as
the landing finds it (tasks 7.2; re-cut only if another change lands on
a block first). The landing's web gates on the committed tree:
`bash scripts/token-lint.sh` and the LAW specs by file (`glyphLaw`,
`designSystemLaw`, `reportTypeFloor`); the ratchet lists still empty.

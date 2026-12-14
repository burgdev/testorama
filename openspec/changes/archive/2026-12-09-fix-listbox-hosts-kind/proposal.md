# Fix the listbox hosts' kind: the milestone picker and the attach picker mount dialogs over their lists, and the kind's sentence lands in the popover contract

## Why

ONE RULING, TWO HOSTS. The opus spec review of `fix-run-switcher-row-semantics`
(round 1, 2026-12-09, `_work/briefs/spec-review-fix-run-switcher-row-semantics.round1-opus.md`,
read at `eb52645a`) found the missing law while approving that change's U2
(the switcher's panel went from `kind="listbox"` to `kind="dialog"`): no
sentence says WHICH kind a panel that holds more than options mounts, and
two other hosts break the law the reviewer wrote. The ruling, verbatim:
"THE MISSING SENTENCE (design 5 (c)): NOT a law's sentence in this
change. A SHALL landed with two named violators (`ResultDefectLinks`,
`MilestoneCombobox`) is a law born red, and the ratchet lists are empty
by law. Queue ONE change: the two hosts made compliant plus the sentence
and its doc row, behind this one." The sentence, verbatim (that change's
design 5 (c)): "A popover's `kind` names what its panel is. A `listbox`
kind SHALL be mounted only by a panel that IS the listbox, its options
and nothing else; a panel that holds a field, a list or any control
SHALL mount `dialog` and carry the `listbox` role on its inner list,
under its own name." This change is that one change.

THE ENGINE. `TorPopover.vue`'s `kind` moves three things and no more
(read over the source; design 1): the panel's `role`, the trigger's
`aria-haspopup`, and the keyboard contract's K5 arm (`onTriggerKeydown`
returns early for a `listbox`; a Tab on the trigger of a `dialog` or
`menu` enters the panel). No style keys on either role anywhere under
`web/src`: the kind moves no pixel.

THE VIOLATION, MEASURED FIRST (design 2). Both hosts mount `kind="listbox"`
TODAY (`MilestoneCombobox.vue` since `112227c3`, `ResultDefectLinks.vue`
since `81d494f2`; both read so at the review's `eb52645a` and at this
change's base `3c235cf3`), on panels that are not a listbox: the
milestone picker's holds a filter field, notes, alerts and the options
in an un-roled list; the attach picker's holds a combobox field, notes
and its own candidates list. Measured on the lane's scratch server (the
journey recipe's seed, port 8920) with the SPA from source, Chromium
159.0.8154.6 and axe-core 4.14.1, at 1440 and at 390 with touch, in both
themes, identical at every width and theme: the milestone picker's panel
reads axe `aria-required-children` critical on the panel AND
`aria-required-parent` critical on every option (its list carries no
role); the attach picker's reads `aria-required-children` critical on
the panel, at open and with a candidate; and on both a Tab from the
trigger of the OPEN panel leaves the trigger and the panel closes (the
`listbox` kind is K5-exempt, and the focus leaving fires K6). With
`kind="dialog"` the attach picker scans clean at open and the Tab from
its trigger enters the field, panel open; the milestone picker under
`dialog` ALONE still reads `aria-required-parent` critical on every
option: its list needs the role, and the role on the `ul` alone reds
THREE rules (`aria-required-children` on the list, `aria-required-parent`
on the options, `listitem` on every row's wrapper) until the row
wrappers go presentational, the grouping picker's own shape. Then the
scan reads zero.

ONE CORRECTION TO THE DISPATCH BRIEF, recorded here because a spec is
cut on facts: the brief says the two hosts "still mount without" the
kind. They mount WITH it; that is the violation. The change's direction
is `listbox` to `dialog`, the switcher's own (design 0).

## What Changes

- **The sentence, verbatim**, in the design system's "The popover
  keyboard contract" (MODIFIED: the main spec's block byte for byte
  plus the sentence and ONE scenario, "A panel that holds more than its
  options mounts dialog"), and its doc row: the `kind` row of
  `web/styleguide/TorPopover.md` (design 2).
- **`MilestoneCombobox.vue`, three attributes** (design 3):
  `kind="dialog"`; `role="listbox"` and `aria-label="Milestones"` on the
  options' `ul`; `role="presentation"` on each of its `li` (the grouping
  picker's shape: an option is its row's own button, a list item takes
  no role of its own), plus one clause of the header comment. The panel
  is the dialog "Milestone" holding the filter field, the notes, the
  listbox "Milestones" and the action error line; the trigger's
  `aria-haspopup` reads `dialog`; a Tab from the trigger enters the
  filter field.
- **`ResultDefectLinks.vue`, one attribute** (design 3):
  `kind="dialog"`, plus one clause of the header comment. The panel is
  the dialog "Defects to attach" holding the combobox field and the
  notes; the candidates list ALREADY carries `role="listbox"` and the
  same words as its `aria-label` (the switcher's precedent: a shared
  name is permitted): nothing moves to it and no copy is written.
- **The engine is untouched.** `TorPopover.vue` keeps its `listbox`
  kind, its K5 arm and its unit pins (`TorPopover.spec.ts` P3 and P4):
  after this change NO host mounts the kind (measured over `web/src`),
  and retiring it is the engine's own change, never this one's.
- **The pins (design 5):** per host, a unit cell (the roles, the name,
  the attribute, exactly one listbox under the panel (the attach
  picker's after its search answers: at open it reads zero), every
  option owned by it, a Tab from the trigger intercepted) and a
  journey's axe scan over the open panel at 390 with touch in both
  themes, at every impact level, gated at zero violations apart from
  `nested-interactive` and `color-contrast` (reported in the record,
  never gated: born red on the tip, design 6), with
  `aria-required-children`, `aria-required-parent` and
  `aria-allowed-role` (the three rules that READ the sentence's
  structure) named in the log; the standing `aria-haspopup` assertion
  in `defectsCustomPatterns.spec.ts` moves from `listbox` to `dialog`.
- **The mutants (design 5):** the `listbox` kind mounted again (the
  roles, the attribute, the un-intercepted Tab, the scan critical on the
  panel); the list's role dropped (no listbox under the milestone
  panel: the ownership read comes back empty on every option); the
  wrappers' `presentation` dropped (a bare list item reads under the
  listbox: the scan's `listitem`).
- **No ratchet law, no known list, no token, wire, grammar, migration,
  primitive or engine change.** `web/tests/designLaw/known/*.json` is
  untouched: the lists are empty and stay empty (the ruling's reason
  this sentence waited for its hosts). Not breaking.

## Capabilities

### New Capabilities

(None.)

### Modified Capabilities

- `design-system`: ONE requirement MODIFIED and ONE ADDED.
  - MODIFIED "The popover keyboard contract": the block AS THE MAIN SPEC
    READS IT at `3c235cf3` (cut byte for byte; diffed: a pure addition,
    0 lines changed or lost) plus the sentence as its own paragraph and
    the scenario "A panel that holds more than its options mounts dialog"
    (the panel's role `dialog` under its label, the trigger's
    `aria-haspopup` `dialog`, at most one listbox under the panel, named
    and owning every shown option through presentational wrappers alone,
    three rules at zero; the mutant: the kind mounted again).
  - ADDED "The milestone picker's panel is a dialog over its list" (the
    component's only other home in the main specs is this capability's
    token law, "The compact milestone frame is a token"): the dialog
    "Milestone", the listbox "Milestones" whose options are the row
    buttons through presentational list items, the Tab from the trigger,
    the measured before; the scenario "The milestone picker's panel under
    the scan and the Tab" with its two mutants.
- `web-ui-defects`: ONE requirement, MODIFIED.
  - "Manual secondary defect links" (the attach verb's own, the
    component's home since `add-custom-patterns`): the block as the main
    spec reads it plus THE ATTACH VERB's PICKER IS A DIALOG OVER ITS LIST
    and the scenario "The attach picker's panel is a dialog over one
    listbox" (the dialog "Defects to attach", the one listbox once a
    search answers, the Tab from the trigger; the mutant: the kind
    mounted again).
- NOT MODIFIED, and why: "The compact milestone frame is a token" (a
  token law: the panel's semantics are its own requirement); "Law L38,
  one popover engine" (the engine is untouched); "Run context in nav"
  (the switcher is already compliant, archived at its landing); the
  `web-ui-query-builder` picker laws (the precedent this change follows,
  not edits).

## Impact

- **Code (by symbol; design 6):** Z1
  `web/src/components/defects/ResultDefectLinks.vue` (one attribute, one
  comment clause); Z2 `web/src/components/milestones/MilestoneCombobox.vue`
  (three attributes, one comment clause); Z3
  `web/tests/defectsCustomPatterns.spec.ts` (the standing assertion
  moved, the unit cell); Z4 `web/tests/milestoneCombobox.spec.ts` (the
  unit cell); Z5 `web/tests/journey/` (one file of the implementer's
  choosing); Z6 `web/styleguide/TorPopover.md` (the `kind` row);
  Z7 this change. `TorPopover.vue`, `TorPopover.spec.ts`,
  `designSystemLaw.spec.ts`, `designLaw/known/*.json`, `RunSwitcher.vue`,
  `TorGroupByPicker.vue`, the styleguide's `sections/TorPopover.vue`, the
  token sheets and `brand.css` untouched.
- **No pixel moves.** The kind is bound to three things and no style
  (design 1); the cells ran at both widths and themes (design 2), and
  the before and after shots are the implementer's (tasks 1.3 and 7.4).
  The UI review's tier is the master's call (design 7): a did-it-render
  pair at most.
- **Both mounts of each component move together** (the milestone picker
  on the report head and in the unassigned runs lane; the attach picker
  on the result detail's Defects tab and in the case view): one
  component, one change, the unit cells read the component.
- **Found on the way, flagged to the master, NOT absorbed (design 6):**
  the attach picker's option holds a focusable child (`nested-interactive`,
  serious, with a candidate); the two hosts' highlighted rows carry the
  muted tier on the hover fill in the dark theme (`color-contrast`,
  serious: L21's `:class` blind spot's class, unmeasured); the milestone
  picker's open lands focus on the panel, not its field; the `listbox`
  kind left with no host; the brief's inverted phrasing.
- **The order:** the predecessor is archived
  (`2026-12-09-fix-run-switcher-row-semantics`); no other change is open
  at `3c235cf3`; the two MODIFIED blocks are re-checked at the landing
  (tasks 7.2).

## Deferred

None. The findings of design 6 are the master's to queue, each with its
measured facts; none is this change's by the ruling that scoped it ("the
two hosts made compliant plus the sentence and its doc row").

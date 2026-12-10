# Fix the milestone picker's keyboard model: the field holds focus, the arrows walk the options, the field names the cursor

## Why

ONE FINDING (P2), QUEUED BY A SPEC REVIEW:
`_work/briefs/spec-review-fix-listbox-hosts-kind.round1-opus.md`, its risk
5, verbatim: "The two oddities (open lands on the panel; every option a
tab stop): NOT this change's ... Queue ONE change for the milestone
picker's keyboard model (the open's landing via the engine's own option,
the options off the tab order behind `aria-activedescendant`, the attach
picker's shape); it is engine-adjacent, so the engine's owner reviews
it." The milestone picker mounted the dialog kind since
`fix-listbox-hosts-kind` (archived: its inner list the one listbox, named
Milestones, its items presentational).

THE MEASURE, on the tip (`d048ecb4`; design 1): in Chromium at 1440 with a
fine pointer and at 390 with touch, on the run page's report head and (the
landing and the Tab order) on the unassigned runs lane, the landing, the
Tab order and axe in both themes. EVERY OPEN (a click, a tap, Enter,
Space) focuses the filter field and then the engine's panel: focus rests
on the PANEL, where no key of the picker acts. BY TAB ALONE the reader
reaches the field and then stands on EVERY option in turn
(eleven Tabs out of a ten-row list, twelve with the clear row). THE CURSOR
is a fill with no voice (no combobox role, no `aria-activedescendant`;
`aria-selected` names the run's assignment while the fill is the row Enter
commits) and an INDEX (after a search it falls off the list in three of
four measured cells; an assigned run's first open puts it on the clear
row, so Enter on the field CLEARS the assignment where its second open
puts it on the current row).

THE CAUSE (design 2): the picker's landing call is awaited INSIDE the
`update:open` handler, so it is queued BEFORE the engine's own K2 call and
undone by it (the house pickers land from a watcher on the open: the
panel, then the search, measured); its rows are `button[role=option]`
with no `tabindex`, natively in the Tab order and counted by the engine's
reader (K3 closes at the LAST of eleven); its keydown handler rides the
field alone; its pre-select reads the options before the lazy list answers.

## What Changes

- **THE LAW (design 3; the delta's eight scenarios).** THE OPEN LANDS ON
  THE FILTER FIELD, by a pointer press, by Enter and by Space (the
  picker's own landing, queued after the engine's, from a watcher on the
  open). THE OPTIONS ARE NO TAB STOPS: each stays its row button with
  `tabindex="-1"`; the field is the panel's one tabbable control (Tab from
  it closes and lands after the trigger, Shift+Tab closes on the trigger,
  Tab from the trigger enters it). THE FIELD IS THE COMBOBOX THAT NAMES
  ITS CURSOR (`role`, `aria-autocomplete`, `aria-controls`,
  `aria-expanded` by the list's existence, `aria-activedescendant` by the
  cursor: present exactly while the cursor rests on an option); the
  cursor's option is the one `aria-selected` option. THE CURSOR BELONGS TO
  AN OPTION, NEVER TO A POSITION: the open hands it the run's own row (or
  nowhere); every change of the options settles it (its option while
  listed, else the first milestone matched, else the create option, else
  at rest home or nowhere; never the clear option by a search's hand);
  the arrows walk every listed option and wrap; from nowhere the first and
  the last. ENTER commits the cursor's option and closes, quiet nowhere,
  quiet on a repeated keydown. A pointer press on the picker's content
  but the field keeps the field's focus.
- **Three clauses the brief did not name, each forced by the landing or
  measured (design 3.4 to 3.6):** the cursor's HOME and settle (the
  landing makes Enter-at-open one key: measured on the tip it clears an
  assigned run and assigns the first milestone to an unassigned one); the
  repeat guard (a keydown with `repeat` set, dispatched on the field,
  commits the row under the cursor: measured); the press guard (a press
  on the gap between two rows rests focus on the panel: measured). The
  master may strike the last two; the first cannot go.
- **The engine does not move (design 3.1):** `TorPopover.vue` untouched;
  its contract's clause holds as written (K2 moves focus INTO the panel;
  where in the panel is the host's). The retake path's landing is the
  engine's own finding (design 7d).
- **The pins (design 5):** nine, in the journey (1440 and 390 touch, both
  themes; the lane at 1440) and the unit tier, with the tip-green guards
  named.
- **The mutants:** the landing moved back; an option's `tabindex` dropped;
  the descendant dropped or dangling; `aria-selected` on the pick's row;
  the home dropped to the first row or bound to the open alone; the settle
  dropped; the wrap, the scroll or the repeat guard dropped; the press's
  default restored; `aria-expanded` pinned true; the cursor bound to the
  options alone.
- **Spec:** ONE MODIFIED requirement (below), cut from the current main
  spec (`d048ecb4`): the block's 38 lines kept verbatim, none removed.
- **Docs:** the block is the doc; no other line names the picker's keys.
- **No engine, token, wire, grammar, migration, host or CSS change; no
  pixel moves** (the picker closed is unchanged; open, the house ring
  moves from nothing to the field). Not breaking.

## Capabilities

### New Capabilities

(None.)

### Modified Capabilities

- `design-system`: ONE requirement, MODIFIED.
  - "The milestone picker's panel is a dialog over its list": the block AS
    THE MAIN SPEC READS IT (byte for byte this change's base) plus the
    keyboard model's paragraph (the measure on the tip) and its six laws,
    and eight scenarios: "The open lands on the filter field", "The
    options are no tab stops", "The field is the combobox and names its
    cursor", "The open hands the cursor the run's own row", "The cursor
    belongs to an option across a search", "The arrows walk every option;
    a held Enter is quiet", "A pointer press keeps the field's focus" and
    "The list absent reads expanded false", each naming its mutant.
- NOT MODIFIED, and why: design-system "The popover keyboard contract"
  (no clause moves: K2, K5 and the landing after the trigger hold as
  written; the engine is not edited; the retake path (design 7d) is the
  engine owner's change and would touch every host's K2 pin);
  design-system "Grouping levels are one primitive" and web-ui-query-builder
  "One filter component, every surface" (their rows are Tab stops too,
  design 6: another change's zones); web-ui-reports (the run switcher
  already carries the cursor law and bare rows); web-ui-defects (the
  attach picker's rows are already no tab stops).

## Impact

- **Code (by symbol; four zones, design 9):** Z1
  `web/src/components/milestones/MilestoneCombobox.vue` (`onOpen`: the
  landing moved to a watcher; `cursor`: an option or nowhere, with home
  and settle; `onKeydown`: from nowhere, the repeat guard; the template:
  the rows' `tabindex` and ids, the field's combobox attributes, the
  press guard); Z2 `web/tests/milestoneCombobox.spec.ts` (the unit cells);
  Z3 `web/tests/journey/milestone-picker-keyboard-model.e2e.ts` (new);
  Z4 the spec block. `TorPopover.vue` untouched.
- **Pins and mutants (design 5):** nine pins; the mutants that red them
  named per pin.
- **Docs:** the block (rule 5); no other line is falsified.
- **The kin hosts (design 6):** the grouping picker and the filter picker
  carry the cursor laws and Tab-stop rows; the run switcher and the attach
  picker carry bare rows: none edited.
- **Found on the way, flagged to the master, NOT absorbed (design 7):**
  the grouping and filter pickers' Tab-stop rows; the ArrowDown entry the
  house is split on; the clear row first; the retake path's landing in
  every search-first host; a held Enter on the grouping add picker; the
  engine doc's missing line; the software keyboard on a phone.
- **The order:** no change is open at `d048ecb4`; no file is shared.

## Deferred

NONE of this change's own. Design 7's findings are the master's to queue,
each with its measure.

# Proposal: fix-small-2026-12-28-late-answers-and-rows

## Why

The owner's words of Dec 28, verbatim: "One more improvements, do smaller fixes
and maybe even features in a combined lane. I would expect a bugfixe to take max
1h, new feature 1 to 4h max .."

Five small defects found by the reviews of `fix-loading-states`,
`fix-touch-floors` and `fix-version-label-scope-view`, in one lane.

## What changes

1. **Milestones, a late answer.** `load` in `MilestonesView` wrote whatever
   answered last. An answer for a project the reader has left, the list or the
   Unassigned count, is now dropped, landed or failed.
2. **Defects after a project switch.** The view keeps its instance, and nothing
   cleared the new-items pill: the former project's count stayed. The pill is
   cleared on the switch and the new project is read in full.
   That read also cures a worse defect found here: only the full read marks a
   project answered, and a switch ran the live true-up alone, so the page stayed
   on its placeholder for good.
3. **The Unassigned tab after a project switch.** The tab's lane (on the
   Milestones page) reads once, on mount. It is now keyed by project.
4. **The History row.** With three defect chips and the "+1", the row ran past
   its edge at 390, and at 820 "this testrun" broke letter by letter. The chips
   wrap inside the row, and a row too narrow for one line wraps its later items.
5. **The Global tab's Off.** After an unread global value, Off did nothing and
   said nothing. It still saves nothing, and says why.

## Price

At 390 a History row whose chips do not fit on one line grows by one chip line
and its room: under a coarse pointer two chip lines stand 28 px apart, so that
each chip keeps its 44 px. At 820 the current run's row with four defects puts
its date on a second line.

## Not in this change

A project switch on Defects keeps the reader's search, filter and chips, as
before.

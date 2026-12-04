# Fix the report anatomy: the run id on the sub row at 88 px, the head's height unchanged

## Why

Lane E of `add-ui-page-anatomy` (task 4.E) dropped out on its pixel
gate: three of its four swaps were pixel-equal, but the run's id fits
no line of the report head without growing it. Measured on the parity
run (`ci-nightly#1`), the sub row (`.rp-sub`, the master of
`TorPaneHeader`'s count line) has 58 px free at 1440 and 82 at 390
against the 88 px the id needs (80 px of id plus the row's 8 px gap);
the top row has 68; the fact line is full. The master ruled
`TestRunReportView.vue` into `ANATOMY_EXEMPT` (task 5) and this
follow-up BLOCKED on a head-room ruling.

THE OWNER'S WORDS (2026-12-04, about 09:00), verbatim, in order, on the
master's offer of `seven`, `wrap` or `prefix` for the report head's run
id: "58px", then "Then use 88".

The ruling as the master reads it, carried as this change's law: the
id takes its full display form (the prefix plus the last seven,
AGENTS.md hard rule 7) ON THE SUB ROW, ON ONE LINE; the head's HEIGHT
stays equal (145 px at 1440, 140 at 390 on the nightly run) and the
page below does not move; the missing 30 px at 1440 and 6 at 390 come
from the row's own content or spacing, named by measurement.

## What Changes

- **The sub row stops saying the resting lifecycle.** A finished run's
  sub row no longer carries the word "finished" (44 px plus its 8 px
  gap: 52 px freed at every width). The row keeps every word that
  says something the head does not already say: "live now" with its
  dot, "closed", "finished by <reason>" for a non-explicit finish, the
  hidden tag. This is the measured source of the 88 px (design 3).
- **The run's id on the sub row**, last, through `TorEntityId`
  (`kind="run"`, the text form): `RUN-` plus the last seven characters
  of the run id, the full id in `title`, one line. The run's name
  stays the h1.
- **The milestone control's name yields before the row wraps.** By the
  master's zone grant, the opt-in `compact` prop of
  `MilestoneCombobox.vue` (only the report's sub row passes it) gains a
  truncating name with an ellipsis, down to a measured floor, while the
  control's existing tooltip keeps the full name: E1 is overturned (the
  opus review, round 1), the id never adds a line; only a row whose
  name cannot yield enough (a non-explicit finish reason or the hidden
  tag beside a short name) carries the id, whole, on a second line
  (+20 px) (design 5, design 9).
- **Lane E's three equal swaps land with it**, from its labelled,
  unlanded patches: the pane head on `TorPaneHeader` level 1 (two
  rows), the filter bar on `TorFilterBar`, the verdict pill and the
  defect chips lowercase (R-U4). The six host copies of the
  primitive's missing rules ride as named INTERIM rules with zone P as
  their removal owner, the precedent A2, D and F landed with.
- **The exemption is lifted.** `TestRunReportView.vue` leaves
  `ANATOMY_EXEMPT` (where `add-ui-page-anatomy` task 5 puts it) and
  joins `MIGRATED_VIEWS`; the anatomy laws L26 to L36 then read it.
- **The pixel gate gains two laws for this view**: the head's height
  equal to the before on every gate cell, and the page below the head
  unmoved (outside the four masked regions, the before and after are
  pixel-equal).
- Ledgered as a parity ruling (from lane E's check, design 9 of the
  anatomy): the overview pane's title is OUR addition (the vendored
  report carries one title); kept, unchanged here.

## Capabilities

### New Capabilities

(none)

### Modified Capabilities

- `design-system`: the capability `add-ui-page-anatomy` writes the
  anatomy into. Two requirements are ADDED: the report head carries
  the run id on its sub row at an unchanged height, and the report is
  a migrated view under the anatomy laws (lifting its exemption).

## Impact

- `web/src/views/TestRunReportView.vue`: the head (both rows, the sub
  row, the id), the filter bar's wrapper, the INTERIM rules.
- `web/src/components/report/RunOverviewView.vue` and
  `web/src/components/report/ResultDefectsTab.vue`: one
  `text-transform: capitalize` line each, removed (kept files; the
  removals are tasks, as lane E's letter had them).
- `web/src/components/milestones/MilestoneCombobox.vue`: the truncating
  name under the `compact` form alone (the master's zone grant, design
  9); nothing else in the file moves.
- `web/tests/designLaw/migratedViews.ts`: the report's entry moves from
  `ANATOMY_EXEMPT` to `MIGRATED_VIEWS`.
- The report's vitest slice, its journeys and its visual baselines
  (`report-*`), refreshed with the diffs read.
- Sequencing: lands AFTER `add-ui-page-anatomy` task 5 (which adds the
  exemption this change lifts). No API, schema or server change.
- Review tiers: spec opus (two rounds at most, A5); code sonnet; UI
  opus (the parity surface).

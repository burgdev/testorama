## ADDED Requirements

### Requirement: The report head carries the run id on its sub row at an unchanged height

The report view (`TestRunReportView.vue`) SHALL render the run's id on
the head's sub row (the row under the h1 holding the verdict chip, the
lifecycle item and the milestone control), as the row's LAST item,
through `TorEntityId` with `kind="run"` in its text form: the prefix
`RUN-` plus the last seven characters of the run id, the full id in
its `title`, on ONE line. The id SHALL NOT be shortened, front-cut or
stripped of its prefix, and the h1 SHALL stay the run's name. The
owner's words of 2026-12-04, verbatim, in order: "58px", then
"Then use 88".

The sub row's lifecycle item SHALL render "live now" with its live dot
for a live run, "closed" for a closed run and NOTHING for a finished
run; "finished by <reason>" for a non-explicit finish and the hidden
tag SHALL render as before. Dropping the resting word "finished" is
the measured source of the id's room (52 px freed at every width
against the 30 px missing at 1440 and the 6 at 390); the type size and
the id's form SHALL NOT be the source.

The head's height SHALL equal its height before this change on every
gate cell of the report (the parity run `ci-nightly#1`: 145 px at 1440,
125 at 820, 140 at 390), and the page below the head SHALL not move:
outside the masked regions (the pane head, the filter bar, the id's
box, the pill's word) the before and after are pixel-equal at the
visual suite's threshold. A run whose sub row is on one line before
this change SHALL be on one line after: the milestone control's name in
its compact form SHALL yield width, ellipsized, its full name in the
control's title, before the row wraps. Only a row whose name cannot
yield enough (a non-explicit finish reason or the hidden tag beside a
short name) MAY carry the id, whole, on the row's second line.

#### Scenario: The parity run's sub row at 1440

- **WHEN** the report of `ci-nightly#1` (failed, finished explicitly,
  milestone "Release 1.3" assigned manually) renders at 1440
- **THEN** the sub row reads the "failed" chip, the milestone control
  and `RUN-` plus the last seven characters of the run id on one line,
  with no "finished" word; the id's `title` is the full run id; and
  the head is 145 px tall

#### Scenario: The parity run's sub row at 390

- **WHEN** the same report renders at 390
- **THEN** the sub row holds the same three items on one line and the
  head is 140 px tall

#### Scenario: The id never breaks

- **WHEN** any report renders its sub row at 1440, 820 or 390
- **THEN** the id's prefix and tail share one line box, and the id is
  never split across lines

#### Scenario: The lifecycle words that stay

- **WHEN** the report renders a live run, a closed run and a run
  finished by timeout
- **THEN** the sub row reads "live now" with its dot, "closed", and
  "finished by timeout" once, respectively, and a hidden run under
  `?show=hidden` reads its hidden tag as before

#### Scenario: The head does not grow

- **WHEN** the gate's report cells (the sweep's 36 and the parity
  run's) are shot before and after this change, both themes, at 1440,
  820 and 390
- **THEN** the head's height is equal on every cell and, outside the
  four masked regions, the cells are pixel-equal at
  `maxDiffPixelRatio` 0.001

#### Scenario: A medium milestone name does not cost a line

- **WHEN** a finished run with a manual milestone whose name renders
  about 100 px at 1440 (about 130 px at 390), one line before this
  change, renders its report
- **THEN** the sub row holds the chip, the control with its name
  ellipsized and its full name in the title, and the id on one line,
  and the head's height equals its height before this change

#### Scenario: The prefix is not optional

- **WHEN** the id renders as the seven-character tail alone, or as a
  hand-built `RUN-` string outside `lib/entityId`
- **THEN** the report's id pin fails, and a hand-built string fails
  law L1

### Requirement: The report is a migrated view under the anatomy laws

`TestRunReportView.vue` SHALL leave `ANATOMY_EXEMPT` and be listed in
`MIGRATED_VIEWS` (with no row files) in the same commit that puts it
on the anatomy: its pane head on `TorPaneHeader` level 1 in two rows
(the top row: the crumb row and the Overview verb in `nav`; the live
dot, the fullscreen control and the more menu in `actions`; the title
row: the run's h1, followed by the sub row and the fact line as the
one block the scroll fold returns), its filter bar on `TorFilterBar`,
and the verdict pill and the defect chips reading their status word
in lowercase. The laws L26 to L36 SHALL read it with zero waivers;
`KEPT_FILES` SHALL stay as it is. The host copies of rules the
primitives lack SHALL each name zone P as their removal owner.

#### Scenario: Listed once

- **WHEN** the anatomy block of `designSystemLaw.spec.ts` runs after
  this change
- **THEN** `TestRunReportView.vue` is in `MIGRATED_VIEWS`, not in
  `ANATOMY_EXEMPT`, and L26 to L36 pass on it

#### Scenario: The exemption cannot come back silently

- **WHEN** the report is moved back into `ANATOMY_EXEMPT`
- **THEN** the gate fails: `MIGRATED_VIEWS` shrank against its base

#### Scenario: The overview title is kept

- **WHEN** the report's overview pane renders the run's name as its
  title beside the verdict pill
- **THEN** it renders as before this change (OUR addition, recorded
  as a ruling: the vendored report carries one title)

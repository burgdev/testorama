# design-system delta

## MODIFIED Requirements

### Requirement: The Workspace right pane never outranks the page h1

A Workspace's page h1 SHALL be a `TorPaneHeader` level 1 (the left
pane's title in the report, Cases and Defects; the header leading the
split in the compare modes). In the list-selection Workspaces (Cases,
Defects) and in the report's overview the right pane's title SHALL be a `TorPaneHeader` level 2
that is never larger than the h1 and never repeats the h1's title or
count. One kept parity site is named and SHALL NOT be swapped: the
compare modes' pair header (`report/compare/PairHeader.vue`, the pair's
own anatomy).

#### Scenario: The Cases overview after its lane

- **WHEN** Cases renders with nothing selected
- **THEN** the left pane's "Test cases" is the page h1 at the level-1
  rule, the right pane's heading is a level-2 header at the same or a
  smaller size, and no "Test cases" title or "42 test cases" count
  renders in the right pane

#### Scenario: The Defects overview after its lane

- **WHEN** Defects renders with a defect selected after its lane
- **THEN** the overview's title is a level-2 header at the same or a
  smaller size than the page h1 "Defects", and no "Defects" title or
  count repeats in the right pane

#### Scenario: The report's panes

- **WHEN** the report renders (bare or under the shell)
- **THEN** the left pane's run title is the page h1, and the overview's
  own title is a level-2 header reading "Overview": neither the run's
  title nor its verdict renders a second time in the right pane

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

The id SHALL add no height: the head of the parity run `ci-nightly#1`
SHALL be no taller than 125 px at 1440 and 1024, 110 at 820 and 132 at
390 (openspec improve-run-view: the fact line on one line). The id SHALL
NOT push the sub row onto a second line: the milestone control's name in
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
  the head is at most 125 px tall

#### Scenario: The parity run's sub row at 390

- **WHEN** the same report renders at 390
- **THEN** the sub row holds the same three items on one line and the
  head is at most 132 px tall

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

- **WHEN** the parity run's report renders in both themes at 1440, 1024,
  820 and 390
- **THEN** the head is no taller than 125, 125, 110 and 132 px

#### Scenario: A medium milestone name does not cost a line

- **WHEN** a finished run with a manual milestone whose name renders
  about 100 px at 1440 (about 130 px at 390) renders its report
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
(the top row: the back verb and, where it renders, the Overview verb in
`nav`; the live dot where it renders, the fullscreen control and the more menu in `actions`; the title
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

#### Scenario: The overview carries no second title

- **WHEN** the report's overview pane renders
- **THEN** it holds neither the run's name nor a verdict pill (openspec
  improve-run-view: the vendored report carries one title, and so does
  ours)

## ADDED Requirements

### Requirement: A pane head's actions are never the part that is cut

From 1024 up, a level-1 `TorPaneHeader`'s `actions` cluster SHALL keep its
full width and SHALL end inside the header's own box, whatever `nav`
holds. When the top row has too little room, the `nav` side SHALL be the
one that gives way. Below 1024 the wrapping row is unchanged.

#### Scenario: A nav too long for the row

- **WHEN** a level-1 header in a 340 px pane holds a `nav` wider than the
  room its actions leave
- **THEN** the last control in `actions` ends inside the header's box and
  takes a click at its centre

# Fix the report's Defects tab below 1024: a picked row opens its detail (the sheet), and the pick rides the URL at every tier

## Why

THE FINDING (P2), the master's brief of 2026-12-10, verbatim: "at 390
touch the Defects tab of a testrun's report opens NO detail: a row
tapped opens nothing (pre-existing on both binaries the reviewer had)".
Its source: the L21 sites' code review
(`_work/briefs/code-review-fix-l21-muted-words-on-class-fills.prereview-glm54.md`,
its R3): "AT 390 the Defects tab opens no defect detail (tap, click and
Enter on the open button all leave `#tab=defects`) on BOTH binaries."

MEASURED ON THE TIP (`d048ecb4`; a hand build of the justfile's own web
steps in a clone, binary sha256 `a06a190d7f2ba889`, a private server on
a clean seed with the journey seed on port 8963; the record under
`~/.tmp-ci/d39-spec-logs/`, its `README.md` names every file). The run
`ci-nightly#1`; one of its two run-scoped suggestions confirmed through
the public API so the tab lists BOTH row kinds (the clean seed lists
queue rows alone, and agrees cell for cell):

| tier | inputs (both themes, a defect row and a queue row) | what opened |
|---|---|---|
| 1440 | 8 of 8 (a click, Enter) | the right plane |
| 820 | 12 of 12 (a real tap, a click, Enter) | NOTHING |
| 390 | 12 of 12 (a real tap, a click, Enter) | NOTHING |

- THE INPUT LANDS: under the finger at the row's centre sits the row's
  open verb (`button.dopen`) in every cell; after the input the row is
  banded (`on`, `aria-selected="true"`): the pick registers in the
  view's state and nothing paints. The hash never moves, the console
  carries no line, no request follows the input. Below the wide tier the
  page holds no right plane (`.rp-right`: 0) and no sheet
  (`detail-sheet`: 0).
- THE ENTRY STATE: at every tier the tab's silent auto-pick bands its
  first row on open; below the wide tier that band has no detail
  anywhere. At 390, after a tap, browser Back leaves the report (the
  tap pushed no entry).
- RULED OUT: the test detail's OWN Defects tab (`ResultDefectsTab.vue`,
  rows that expand in place) opens its rows at 390 in both themes. The
  finding is the RUN report's tab (the registry lane that
  `TestRunReportView.vue` mounts).

THE CAUSE (design 1): `67f66bd7` (2026-11-19, `fix-defect-surfaces-2`)
put the picked row's detail on the report's right plane (the owner:
"Defect details needs to be at the same location the test details
are"), inside the section that had existed at the wide tier alone since
`c1ead7b4` (2026-11-14, the compact posture); below the wide tier the
report's `TorSheet` branch renders the test's detail alone. The detail
has had no below-wide posture since birth: three weeks live, at 820 as
at 390. Before that change the tab's picker sat in the tab body, in
view at every tier.

NO JOURNEY READS IT: no `web/tests/journey/*.e2e.ts` picks a row of the
tab (none reads `run-defects-body`'s rows or `run-defect-detail`);
`report.e2e.ts`'s honest-back ladder reads the wide auto-pick only. The
battery had no eye here.

## What Changes

- **The posture (design 2).** Below 1024 a picked row opens the
  report's detail SHEET, the primitive the test's detail and the run
  summary already use, carrying the wide plane's payload whole: the
  tests with the picked defect in this run above the picked row's own
  defect view, in its sheet posture. The sheet is the registry's own
  sheet for its detail (the oracle: `DefectsView.vue` below 1024): Back
  reading "Defects", no title, the pager cluster (position, previous,
  next, open standalone), Escape and the backdrop closing through the
  URL, focus back on the opener.
- **The pick is URL state at every tier (design 3).** One new hash
  segment, `pick=<id>`: a pick pushes, stepping and dismissing replace,
  selection and tab writes keep it. A shareable link
  (`#tab=defects&pick=<id>`) and a reload now reopen a pick on the
  desktop too, where the pick was view state.
- **The entry state (design 4).** The auto-pick is the wide pane's own:
  it fires when the tab's rows land at the wide tier with no pick in
  the URL, writes nothing, and bands nothing below the wide tier. On a
  phone the tab opens as an unbanded list; a sheet opens for a pick
  alone.
- **The hand-off, corrected (design 4).** A pick is handed on only when
  its row left the tab's feeds. Today the check reads the defect feed
  alone, so a picked SUGGESTION jumps to the first defect row whenever
  the defect feed re-lands with the suggestion still listed (reproduced
  at 1440: a link added in the test detail's picker moved the band and
  the pane from `SUG-014RN9C` to `DFC-HCKGZ6Y` while both rows stayed).
- **The pins (design 5):** a journey cell at 390 touch (the brief's):
  the row opens its detail; its siblings for the keyboard, the entry
  state, a test of the list and Back; a unit file for the grammar, the
  writes, the tiers and the hand-off; the standing pins re-pinned where
  the URL now carries the pick.
- **The mutants (design 5):** each pin's, named.
- **Spec:** FIVE MODIFIED requirements, cut from the current main specs
  by an assembler that fails loudly on drift (`build-deltas.py`).
- **No token, wire, grammar-of-the-filter, migration or engine change.
  Not breaking.**

## Capabilities

### New Capabilities

(None.)

### Modified Capabilities

- `web-ui-defects`: "The run page carries a Defects tab", MODIFIED: the
  main spec's paragraph and its two scenarios byte-exact, plus one
  paragraph (the detail is the report's one detail location at every
  tier: the right plane from 1024, the sheet below; opened by a fresh
  pick from every open path and by no other event; the pick is URL
  state; the sheet carries the wide plane's payload whole) and five
  scenarios: the row tapped on a phone, the keyboard's path at 390, the
  tab opening unbanded, the pane from 1024 as before, a test of the list
  and Back.
- `web-ui-reports`, THREE requirements MODIFIED:
  - "The report's selection back law": the main spec's text byte-exact
    plus one paragraph (the pick is its own history entry at every
    tier: push, replace on step and dismissal, kept beside a test
    opened from the pick's list; a pick under an open test replaces) and
    five scenarios.
  - "The report's tab rides the URL hash": the grammar list gains
    `pick=<id>`; one paragraph (the canonical order rid, tab, pick,
    summary; a pick write carries `tab=defects` and drops `summary`;
    selection and tab writes keep the pick; a malformed value reads as
    absent); three scenarios.
  - "The Defects tab is the run-scoped triage master-detail": REWRITTEN
    under its heading. Its text still described the PICKER the product
    deleted on 2026-11-19 (`DefectPicker.vue`, `67f66bd7`) and has not
    honoured since: no delta ever retired it. The new text is the flat
    list, the detail location, the wide auto-pick (view state) and the
    hand-off over both feeds. The picker's two scenarios ("Switching
    defects never requires closing first", "The open test survives only
    as a member") are REPLACED by the landed behaviour, stated ("A pick
    under an open test waits for the test"): RETURNED to the master
    (design 7), since the old law and the product disagree.
- `web-ui-shell`: "Deterministic back affordances", MODIFIED: the main
  spec's paragraph and four scenarios byte-exact; the last scenario's
  THEN reworded (the tab-local pick is URL state: the back click
  replaces its segment away; still no page navigation).

`design-system`'s "The Workspace right pane is a sheet below 1024, never
a stack" is NOT moved: this change satisfies it.

## Impact

- **Code (by symbol; design 6):** Z1 `web/src/views/TestRunReportView.vue`
  (the pick's write and read, the sheet's defect payload and header,
  the auto-pick's tier, the hand-off over both feeds, the back ladder's
  read of the pick); Z2 `web/src/lib/reportHash.ts` (the `pick`
  segment: parse, the canonical order, the writers' keep); Z3
  `web/tests/reportDefectsSheet.spec.ts` (new); Z4
  `web/tests/journey/report-defects-sheet.e2e.ts` (new); Z5 the
  standing pins that name the old view-state pick
  (`reportBackNavigation.spec.ts`: three hash strings). NOT touched:
  `RegistryLane.vue`, `RegistryRow.vue`, `DefectView.vue` (its `sheet`
  prop is the registry's own), `ui/TorSheet.vue`, `ComposedResultDetail.vue`,
  `ResultDefectsTab.vue`, every token, `STYLEGUIDE.md`, the journeys'
  `helpers.ts`, the seed scripts.
- **Pins and mutants (design 5).**
- **The battery's own dependency (design 4):** `report.e2e.ts`'s
  honest-back ladder reads the wide auto-pick; it stays, and the ladder
  reads a URL pick of either kind.
- **Found on the way, RETURNED, not absorbed (design 7):** the
  Attachments tab's preview is the same class (measured: 1440 opens the
  plane, 820 and 390 open nothing, 6 of 6 inputs at each); the wide
  pane's defect pager titles promise ← and → and its close verb Esc, and
  neither key does anything in the report's pane (measured at 1440); a
  picked SUGGESTION is no level of the header back's ladder today: the
  button reads "Back to test runs" and one click leaves the report
  (measured at 1440; the ladder reads `selectedDefectId` alone).
- **The order:** a P2 live on the phone for three weeks. No change sat
  open at `d048ecb4`; three spec lanes were dispatched with this one
  (their zones unknown to this lane): Z1 is the tree's hottest file,
  and the master's zone check at the return is the guard.

## Deferred

(None. The Attachments sibling is a finding for the master, measured
and recorded in design 7; it is not a deferral of this change's scope.)

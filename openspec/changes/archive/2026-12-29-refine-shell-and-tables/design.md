# Design: refine-shell-and-tables

Basis: the review's UX22, UX24 and UX34; `DESIGN.md` (the type scale, the quiet
presentations, Accessibility); `web/STYLEGUIDE.md` ("A long list is windowed", "A11y
floors"); the laws L30 and L32. Built on and not undone: `add-page-titles`,
`fix-user-menu-name-only`, `simplify-ui-words`, `refine-control-look`, `fix-touch-floors`
lot 1. Owner rulings that stand: R12 (no small capitals on the defect surfaces), the
full test name in the header, the report's stop at 407 px.

## State today

Read on a build of `main` `2857affd` over a seeded world of five projects (`casepage` is
the first in the listing), with a real browser at 1440, 820 and 390.

### The rail (UX22)

After a visit to `demo`, the same at all three widths:

| Page | The five entries open | The badge counts | Highlighted | Names the project |
|---|---|---|---|---|
| Projects | `demo` | `casepage` | none | nothing |
| a space | `demo` | `casepage` | none | nothing |
| Storage | `demo` | `casepage` | Storage | nothing |
| Settings | `demo` | `casepage` | Settings | nothing |
| Preferences | `demo` | `casepage` | Preferences | nothing |
| Settings with `?project=mobile` | `mobile` | `casepage` | Settings | the page's own select |

Defects reads 6 there and "1" and "11" inside `demo`. Three causes, all in the client:

1. `App.vue` holds three answers to one question. `settingsProject` reads the route, then
   the settings query, then the remembered project, then the first listed. `badgeProject`
   and `goToPlace` (the `g` keys) skip the middle two.
2. `stores/navBadges.ts` keeps counts without their project. A switch or a failed read
   leaves the previous project's numbers up; a late answer overwrites a newer one.
3. `SettingsView`'s `projectId` has its own fallback, the first listed. A bare `/settings`
   edits `casepage` while the rail points at `demo`.

### Column heads (UX24)

| Form | Hosts |
|---|---|
| capitals, `--tor-text-xs`, 500, tracked, 37 px | `TestRunTable`, `TestRunGroupedList`, `DashboardView`'s projects table |
| capitals, `--tor-text-xs`, 400, 36 px | `StorageView` |
| sentence case, `--tor-text-sm`, 600, 35 px | `RegistryLane`, the wide Defects table |
| sentence case, `--tor-text-xs`, 500, muted | `MilestonesTable`, `UnassignedRunsLane`, `MySessions`, `MyTokens`, `NotificationsSection` and about eleven more, most in Settings |

Law L32 licenses the capitals twice: by the `th` selector, and by the form (a small size
with `--tor-tracking-caps`). `web-ui-defects`, FX-4, still records the Defects table as
upper case; the code moved long ago.

### Status forms (UX24)

| Form | Where |
|---|---|
| dot and word, `TorStatusLabel` | the rows of Test runs, Dashboards, a space, a test case, the run switcher, the report |
| filled pill, `TorStatusChip`, in a head | the report's head, `TorDetailHeader`, the entity cards |
| filled pill in a ROW | `UnassignedRunsLane`, the census rows of `MilestonesTable`, `PatternEditor`'s preview, `ReportCompareView`'s list |
| bordered pill, `.mst-verdict` | `MilestonesTable` alone |

The bordered pill also paints "no case data" in the violet of the status "unknown".
`TorStatusChip.md` recommends the pill for lists, against `DESIGN.md` ("the quiet
presentations stay quiet").

### Tab stops (UX34)

Real Tab presses at 1440, from the page's top:

| List | First stop in the list | Stops inside | Rows | Arrow keys today |
|---|---|---|---|---|
| Test runs | 30th | 36 | 18 | up and down |
| Test cases | 28th | 37 | windowed | none |
| Test cases, tree | 29th | 42 | windowed | none |
| Defects | 31st | 24 | 12 | none; `j` and `k` move |
| a test run report's Defects tab | 13th | 6 | 3 | none; no `j`, `k` or `x` either |

In Test runs the row and its link are both stops; in Defects the checkbox and the title.
In the windowed lists each Tab mounts more rows, so the count grows with the list. End in
Test cases scrolls the focused row out of the window and the focus falls to the page.
Defects says `role="tree"`, a promise of arrow keys that it does not keep. Ctrl+Enter on
a run's link opens it in the same tab at both tiers: the row's key handler takes the press.
In a grouped list, "Show all n in this group" pressed by key drops the focus to the page.

TWO TABS ARE CALLED DEFECTS in the report. The test run's (`pane-panel-defects`) mounts the
Defects page's own `RegistryLane`, through `LateRegistryLane`: it is the one measured here.
A test result's (`ResultDefectsTab`) is another list, of its own rows. Read again in the
fix round: `j`, `k` and `x` act on the Defects page and do nothing in the test run's tab,
because `installDefectsKeys` has one caller, `DefectsView`.

## Rulings

### UX22

**R1. The shell acts on one project.** One function answers it: the address's project,
then Settings' `?project=`, then the remembered project while the listing still has it,
then the first listed. The entries, the badges, the `g` keys, the links to Settings, the
rail's line (R3) and `SettingsView`'s own fallback read it. It leaves `App.vue` for a
small module, because two files need it. *Not taken:* correcting `badgeProject` alone.
The comment over `settingsProject` already claims "one chain, no divergent copies", and
two copies grew beside it.

**R2. A badge counts the project it stands beside.** The store keeps its project counts
with the project's id. On a switch they clear at once; an answer for another project is
dropped; a failed read keeps the same project's last counts and never another's. The
storage badge is the instance's and does not clear.

**R3. On a page without a project in its address, the rail names the one it acts on.**
One line above the five entries: the project's name, `--tor-text-min`, muted, cut with an
ellipsis, the whole name in its title. It is text: no control, no heading. The name comes
from the listing and is never a raw id (`add-page-titles`, R6). While the listing is
unread the line's room is held empty; with no project there is no line.
*Why the name:* the entries are the way back to the work just left, and the review
recommends it. *Not taken:* hiding the entries, which loses that way back; the name on
every page, which repeats the breadcrumb's select; a second project select, a new control.

**R4. The line costs 16 px and no wrong press.** Its height is 16 px and it cancels the
rail's own gap of 4 px. Prototyped on the running build, the five entries moved 16 px and
a press at each old centre met the same entry, 4 px inside its edge. Contrast 5.19 to 1 in
light, 8.22 to 1 in dark. The line stands above the list, outside it, and starts at the
entries' icon edge. The collapsed rail and the phone's bar show no line and move nothing.
The mini rail's list of five takes the project as its accessible name, and each entry's
title names it on both ("Test runs · demo, 1 new test run"; a phone never shows a title).
The bar, which has no list, is answered on arrival: the page's title and the breadcrumb's
select name the project. The expanded rail does all of it too.

**R5. The highlight stays as it is.** It names the page: Storage, Settings and
Preferences light their own entry; Projects and a space light none. An entry of a project
the page is not about never lights. *Allure parity* gives no basis here: the vendored
report holds one run and has no rail and no projects.

**The rail's older requirement is corrected here** (`web-ui-shell`, "The nav rail's
expanded layout"). It still says "right-anchored"; two later owner words made the rows
icon first and the brand left aligned, and `navRailOwnerRound.spec.ts` pins that. The
delta follows the rail; no pixel moves for it. The same stale words in `App.vue`'s comment
go with lot 1, those in `NavBadge.vue` to the micro queue.

### UX24

**R6. One form for a column head:** sentence case, `--tor-text-xs`, weight 500,
`--color-text-muted`, no tracking. It is a rule, not a component: the padding, the band
and the sort control stay each host's. *The price:* five hosts, one rule each. *Against
the review,* which asked for `--tor-text-sm`: that is the size of the cells, and it would
change the 16 hosts that already agree instead of the five that do not. *And FX-4's
ledgered cure* for the registry's heads (`--tor-text-sm` 600, which the code wears) gives
way to the same one form. A shared component would touch all 21 for four declarations.
Injected on the running build, every head keeps its height (35, 36 and 37 px) and the
columns shift by up to 45 px of width as the shorter words give room back.

**R7. L32 stops licensing a capital column head, by any form.** A `th` or
`[role=columnheader]` selector with `text-transform: uppercase` fails, also at a small
size with caps tracking. Section labels keep their licence, Storage's figures among them.
Compare's `.pvt-h` (the class of real `th`s, 2xs capitals) and `.prop-header` (a list's
label) pass the scan by their form; their files belong to `fix-touch-floors` lot 2. The
first is a column head and returns to the queue as UX24's next item (design-system, "A
column head has one form"). The law tightens with the last capital `th` it reads, so in
lot 2b.

**R8. A status in a row is the dot and the word; in a head it is the filled pill.** A head
is a page's, a pane's or a card's. Two of the four row hosts that wear the pill take
`TorStatusLabel` here: Milestones and Unassigned runs. The other two, `PatternEditor`'s
preview and `ReportCompareView`'s list, become a small change of their own: their files
wait for `fix-touch-floors` lot 2 and `fix-loading-states` lot 3, and nothing here needs
them. `TorStatusChip.md` and `TorStatusLabel.md` say which form goes where.

**R9. The bordered pill retires.** A milestone's verdict is `TorStatusLabel` with its own
words ("new failed", "known fail"), its lock, its title and its test id kept. "no case
data" takes the hollow neutral mark of "no results": nothing was measured, so no status
colour; the mapping is `verdictBadge`'s empty case in `milestones.ts`. *Not statuses,
untouched:* the milestone's open or released word, the triage chips, the match tags, the
defect's glyph.

### UX34

**R10. A list is one tab stop.** Test runs, Test cases and Defects, flat, grouped or as a
tree, wide or narrow, a test run report's Defects tab included. Tab enters at the row last
focused, else the first; the next Tab leaves the list. The key last focused is kept in
memory by the walk, per list, for the visit; a reload starts at the first row. In a grouped
list the key names the group and the row. A row the list does not show gives way to its
group's head, else to the first row: Test runs grouped comes back with its groups closed.

**R11. The arrows walk the list's rows, not the mounted ones.** Up and down go to the
neighbour, a group's head included; Home and End to the ends. A row outside the window is
mounted, scrolled to and focused. At an end the key does nothing. On a group's head,
right opens and left closes. On a row left and right do nothing, as today: they page an
open detail from the detail's own pane, which keeps them.

**R12. The stop is the row's own open control:** the run's link in Test runs at both tiers
(`RunListRow` holds the link beside its row: two stops today), the title in Test cases and
Defects, the toggle on a group's head, the one control of a group's note row (R12a); the row
itself is no stop. The link and not the row, because Ctrl+Enter and "open in new tab" need a
link, on a phone's list too; so the host's Enter leaves a press with Ctrl, Meta or Shift to
the browser. Enter and Space open as today. The ring is the control's own (L14: no host draws
one): round the row where the control lies over it (Test cases, the two-line Defects rows),
round the link, the title or the toggle elsewhere; the wide flat Test runs row keeps its
hover tint while its link has the focus. *One host of
`RunListRow` is outside:* Unassigned runs keeps its row as a stop, with the link and the
picker, because it is no list of this ruling and `phone-lists.e2e.ts` (P14) pins it.

**R12a. A group's foot is walked.** "Show n more", "Show all n in this group" and Retry
stand in note rows of the group, on no run row, so "the current row" never reaches them.
Each is a row with one control: a stop of the walk, reached by the arrows after the
group's last shown run. A note without a control ("loading runs…") is passed over. A key
press on one takes the control away or moves it down, so the focus goes to the first run
it brought. While the read runs the control is gone or off, and the focus waits on the
group's head. A read that brings no run gives it to the control that stands there then
(Retry, "Show n more"), else to the group's last shown run: never to the page. A control that leaves on its press without a read (the last "Show n more" of a group whose
rows are all loaded) takes the focus to the group's head before it leaves, then to the first
run it brought.

**R13. A row's other controls stay reachable.** They are tab stops on the current row only
("filter" on the no-value group's head, the verb of a wide Defects row). On the Defects
page the checkbox alone leaves the Tab order: `x` and Shift+X select from the row and the
`?` sheet lists them; "Select all shown" stays a stop. It stays a checkbox to a pointer
and to a screen reader. In a test run's report no key selects, so there the checkbox is
one of these other controls, a stop on the current row: out of the Tab order it would be
out of the keyboard's reach. The lane learns from its host that `x` answers; without that
word the box is a stop. So R10 is exact for a row with one control, and one stop per
control of the current row otherwise.

**R14. `j` and `k` stay on the Defects page,** and move the same focus; the report's tab
gains neither. They walk rows only and open a closed group on the way; the arrows also
stop at heads.

*Left out by name:* Milestones, Projects, Manage dashboards, a space and Storage: few
rows, or several verbs of equal weight in each. A test result's own Defects tab
(`ResultDefectsTab`): ten defects at most and one suggestion, each row a disclosure whose
open part holds verbs, a link and at times an editor, which must follow the row in the Tab
order; its file is also `fix-touch-floors` lot 2's. The 27 to 30 stops before a list: the
skip link passes them. The `?` sheet gains no line, so nothing on screen moves.

One helper carries the walk, `lib/listWalk.ts`: the ordered keys, the current one, the
next for a key press. Mounting and focusing stay the host's. Its model is the keyboard
walk of `RunsSurface`, which is not rewritten here.

## Pins and mutants

J is a journey cell, U a unit cell. Each is seen red at the lot's base first.

| Lot | Cell | Asserts | Mutant that reds it |
|---|---|---|---|
| 1 | J1 | after a visit to a project that is not the first listed, on the five pages: the entries' links, the badge request, the badge's number and the rail's line name that project; `g` then `d` opens its Defects | `items[0]` back in the badge's or the keys' chain |
| 1 | J2 | Settings with `?project=`: line, links and badge follow it; a bare Settings edits the project the rail names | `SettingsView`'s own fallback back |
| 1 | J3 | 1440: a press at each entry's centre, measured on a project's page, meets the same entry on Storage; no line on the project's page; 820: no entry moves, the list and the titles name the project; 390: no tab moves, the titles name the project, and Test runs from the bar lands on `demo`, the browser title and the breadcrumb's select naming it | the line at 24 px; the line shown on every page; the title without the name; the list without its name; the bar's links on `items[0]` |
| 1 | U1 | counts clear on a switch; an older project's late answer is dropped; a failed read after a switch shows no number; the storage badge stays | the project check removed; the clear removed; storage cleared too |
| 1 | U2 | the line while the listing is unread (room, no text), with no project (no line), with an unlisted id (never the id) | the raw id as fallback |
| 2b | U3 | L32 fails a `th` and a `[role=columnheader]` in capitals, with and without the small tracked form; a section label in that form passes | the `th` licence back; the form checked first |
| 2a, 2b | J4 | the five hosts at 1440, four in lot 2a and Test runs grouped in 2b: each visible head computes the size, weight, colour, case and tracking of `MilestonesTable`'s; the head's height is the base's | any one of the five declarations dropped in one host |
| 3 | U4 | source scan: `TorStatusChip` is mounted only by the heads the test names and, by name as returned, `PatternEditor` and `ReportCompareView`; no `.mst-verdict` rule remains | the pill back in one row host |
| 3 | U5 | each milestone verdict: its word, its tone, the lock when frozen, the test id; "no case data" wears the neutral mark | the empty verdict mapped to "unknown"; the lock dropped |
| 4 | U6 | the walk: next, previous, ends, a note's control among the keys, a key that left the list, an empty list | an off-by-one at each end; the current key kept after its row left; the note's control left out of the keys |
| 4 | J5 | Test runs flat and grouped, Test cases flat and tree, 1440 and 390: Tab in, Tab out within the current row's controls; down 40 times and End reach rows that were not mounted, the focus on them; back from a test run that is not the first, Tab enters at its row in the flat list and at its group's head in the grouped one; the stop stays enterable while its row is scrolled away, in Test runs and in Test cases | the row's `tabindex` back beside the link at 1440; the link's `tabindex` back beside the row at 390; the walk over mounted rows; the key not kept (Tab enters at the first row on return); the stop's row left to the window (Test runs and Test cases red at the walk's End) |
| 4 | J5a | Test runs grouped, 1440 and 390: the down arrow from a group's last shown run reaches "Show n more", "Show all n in this group" and, after a refused read, Retry; Enter there, with the answer held, puts the focus on the group's head, then on the first run it brought, and after a second refusal on Retry; the last "Show n more" of a group whose rows are all loaded takes the focus to the first run it revealed, never the page; Unassigned runs at 390 keeps its three stops a row | the note rows out of the walk; the focus left to the control that went; that last reveal left to fall; `RunListRow` without its stop in every host |
| 4 | J6 | Ctrl+Enter on a run opens a new tab at 1440 and at 390; Space opens; left and right in an open test case's pane page it, and on a row do nothing | the row's Enter taking the press with Ctrl; the stop moved to the row; left and right bound on a row too |
| 5 | J7 | Defects: the same as J5; `x` selects from the row and Tab passes no checkbox; `j` crosses into a closed group and opens it; left and right on a head | the checkbox a stop again; `toggle` in place of open |
| 5 | J7a | a test run report's Defects tab: Tab in, then the current row's checkbox, which Space checks, then out; the arrows, Home and End | the checkbox out of the Tab order there too; every row's checkbox a stop |
| 5 | J8 | axe on the Defects tree, no new finding against the base | `role="treeitem"` lost from the row |

Existing pins that move with the code: `nav.e2e.ts` (its note on the fallback, the titles
on the five pages), the L32 fixture "The licensed set passes", the six `.mst-verdict`
entries of `intentTokenMigration.spec.ts`, `milestones.spec.ts`,
`ds-milestones-list.e2e.ts`, and the row focus in `ds-runs-narrow.e2e.ts`,
`defectsWorkflows.spec.ts` and `defectsFrameV3.spec.ts`. The last three are read before
the code: a pin that breaks outside the lot's count goes back to the master.
`phone-lists.e2e.ts` was read: its one focused row is Unassigned runs' (P14), which stays
green unchanged; no lot edits it.

## Evidence

- **Lot 1** moves pixels on Projects, a space, Storage, Settings and Preferences at 1440.
  Pair: the five pages in light and dark, plus one project page, which must be identical;
  820 and 390 identical except for the badge's number.
- **Lot 2a** moves pixels in four tables. Pair: Test runs flat, the projects table,
  Storage, the wide Defects table; 1440 and 820, light and dark. **Lot 2b**: Test runs
  grouped, the same.
- **Lot 3** moves pixels in two row hosts. Pair: Milestones with an open census and
  Unassigned runs; 1440 and 390, light and dark. The status contrast is read, not assumed:
  the tone now stands on the page.
- **Lots 4 and 5** move no pixel at rest. Pair: each list at rest, equal by
  sum, and with its first row focused, equal but in Test runs flat and below 1024, where the
  ring moves from the row to its link; plus the tab-stop table above, before and after.
  In lot 4 the ring moves from the row to its link on
  the narrow grouped run row too (`RunListRow` in both lists); the narrow group head's toggle
  and filter verb, whose outline the title part's overflow clipped to an arc, take
  `tor-ring-inset` (a whole ring inside, the same colour); and `RunListRow`'s link draws its
  ring inside in every host, Unassigned runs' included (its id part's overflow clips an outer
  ring). Both are lot 4 rulings. In lot 5 one focused-state pixel moves: the report's Defects
  tab with the current row's checkbox focused shows the row's cursor perimeter
  (`.reg-row.cursor`, the pre-existing mark that follows the open verb's focus), because Tab
  now reaches that checkbox through the verb; at rest 20 of 20 are equal. In lot 5, in a
  test run report's Defects tab, the current row carries the pre-existing j/k cursor
  mark while its checkbox holds the focus: Tab reaches the box through the row's open
  verb, whose focus sets the cursor, and the mark (the focus ring's own colour, a 1-px
  outline round the row, no new decoration) shows with the box's own ring inside it. A
  lot-5 ruling, recorded here.

The before is built at the lot's base, the after at its tip, one recipe for both.

## Zone

A baseline is evidence of a landing and no file of the change (the master's ruling, D1): the
count is source, tests and documents, and the baselines a lot retakes stand beside it.

| Lot | Files | Count | Baselines retaken (`keyViews`) |
|---|---|---|---|
| 1 | `App.vue`, `lib/shellProject.ts` (new), `stores/navBadges.ts`, `views/SettingsView.vue`, `navBadgesStore.spec.ts`, `badgesAndNav.spec.ts`, `journey/nav.e2e.ts`, `DESIGN.md` | 8 | `projects-overview`, light and dark (the line on Projects) |
| 2a | `TestRunTable.vue`, `DashboardView.vue`, `StorageView.vue`, `RegistryLane.vue`, `defectsFloorsFx.spec.ts` (its note on the registry's heads), `journey/table-heads.e2e.ts` (new), `STYLEGUIDE.md` | 7 | `runs`, light and dark |
| 2b | `TestRunGroupedList.vue`, `designLaw/scan.ts`, `designSystemLaw.fixtures.spec.ts`, `journey/table-heads.e2e.ts`, `STYLEGUIDE.md` | 5 | none |
| 3 | `MilestonesTable.vue`, `milestones.ts`, `UnassignedRunsLane.vue`, `TorStatusChip.md`, `TorStatusLabel.md`, `milestones.spec.ts`, `intentTokenMigration.spec.ts` (U4 too), `journey/ds-milestones-list.e2e.ts`, `STYLEGUIDE.md` | 9 | none |
| 4 | `lib/listWalk.ts` (new), `TestRunTable.vue`, `RunListRow.vue`, `TestRunGroupedList.vue`, `CasesView.vue`, `listWalk.spec.ts` (new), `journey/list-keys.e2e.ts` (new), `journey/ds-runs-narrow.e2e.ts`, `STYLEGUIDE.md` | 9 | none |
| 5 | `RegistryLane.vue`, `RegistryRow.vue`, `DefectsView.vue`, `defectsWorkflows.spec.ts`, `defectsFrameV3.spec.ts`, `journey/list-keys.e2e.ts`, `DESIGN.md` | 7 | none |

The `defects` baseline shows the two-line list, which has no column head: it must not move.

| Lot | Pixels and interaction (A18) | Review |
|---|---|---|
| 1, 2a, 2b, 3 | pixels move; 2a, 2b and 3 move no interaction | code, and UI in its full form over the pair |
| 4, 5 | no pixel at rest; the way by keyboard changes | code, and UI in its full form: the tab-stop tables and the key cells, the pair equal by sum at rest, the moved ring read |

### Shared files and the order

TF is `fix-touch-floors`, LS is `fix-loading-states`. "First" means whichever is ready lands
first, never side by side, and the other reads it: neither needs the other's code there.

| Lot | File | Also held by | Order |
|---|---|---|---|
| 1 | `App.vue` | LS 1b | after LS 1b |
| 1 | `SettingsView.vue` | LS 1b; TF 3 | after LS 1b; first with TF 3 |
| 1, 5 | `DESIGN.md` | LS 1a | after LS 1a |
| 2a | `RegistryLane.vue` | LS 1a | after LS 1a |
| 2a | `DashboardView.vue` | LS 1a; TF 3 | after LS 1a; first with TF 3 |
| 2a, 2b, 3, 4 | `STYLEGUIDE.md` | LS 1a; TF 2 | after LS 1a; first with TF 2 |
| 2b, 4 | `TestRunGroupedList.vue` | LS 3 | after LS 3; 2b before 4 |
| 2b | `journey/table-heads.e2e.ts` | lot 2a | after 2a |
| 3 | `MilestonesTable.vue`, `milestones.spec.ts`, `journey/ds-milestones-list.e2e.ts` | TF 3 | first with TF 3 |
| 4 | `TestRunTable.vue` | lot 2a | after 2a |
| 4 | `CasesView.vue` | LS 1a; TF 3 | after LS 1a; first with TF 3 |
| 5 | `RegistryLane.vue`, `DefectsView.vue` | LS 1a; lot 2a | after both |
| 5 | `RegistryRow.vue` | TF 3 | first with TF 3 |
| 5 | `lib/listWalk.ts` (read), `journey/list-keys.e2e.ts` | lot 4 | after 4 |

So: **2a**, then **3**, open first, behind LS 1a alone; **1** behind LS 1b; **2b** behind
LS 3; then **4**; then **5**. LS 3 itself waits for LS 2 and TF 2. LS R2 and R4 (the
`counting` block of the two heads) are not touched: no lot edits `TorPageHeader` or
`TorPaneHeader`. Not in any lot: `TestRunReportView`, `ResultDefectsTab`, `RunSwitcher`,
`CompareModeView`, `PatternEditor`, `ReportCompareView`.

## Size

As one, 36 files, tests and documents counted: not the small class (A20). By lot 8, 7, 5,
9, 9 and 7: each fits, with no new screen or control. An eleventh file returns to the
master. The order of worth is 1, 4, 5, 2a, 3, 2b: lot 1 corrects a wrong number, the
others a form. The files allow the order above.

## Returned to the queue

- **The two compare rows** (`PatternEditor`'s preview, `ReportCompareView`'s list): UX24's
  second form, their own small change (`refine-compare-row-statuses`), after TF 2 and LS 3. U4 names both until then.
- **Compare's column heads** (`.pvt-h`, `.cmv-pdelta-table th`): UX24's next item, after
  TF 2.
- **`NavBadge.vue`'s comment** ("right-anchored"): the next micro.
- **`RegistryRow`'s `aria-keyshortcuts`** names `x` in the report's tab, where no key
  answers: a micro after lot 5, which gives the lane the host's word it needs.
- **Space on the wide grouped run row**: it scrolls the page; its narrow twin and the flat
  row open. On Space the row clicks its own link, whose route carries a
  hidden run's `?show=hidden`; `onRunKeydown`'s `open` drops it.

## Ruled

The phone shows no line (review round 1, accepted): the bar has four 64 px tabs and no
room; R1 and R2 cure its two untruths, and R4 says how it names the project. Baselines do
not count (D1). Lot 2 is two lots (D2).

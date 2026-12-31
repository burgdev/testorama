# Design: fix-settings-small-defects

Measured on `main` `f09a18f2` (`05ae312c` is in it): its own bundle and binary, one server
without sign-in, Chromium. The lists are answered on the wire, as `touch-floors-settings.e2e.ts`
stages them. Logs, script, readings and shots: `~/.tmp-ci/settings-small-spec-logs/`
(`tools/m.mjs`, `tools/cure.css`, `tools/calc.mjs`; `ink-*`, `width-*`, `edge-*`, `defaults-*`,
`sess-*`, `shots/`; round 1's readings, `round1-*` and `defaults-col-*`, by `tools/m-round1.mjs` and
`tools/m-r1b.mjs`). The after side is the cure injected as CSS over the same build.

A ratio is read from the painted colours: every ground from the page up to the element, each
opacity as the browser composes it. axe agrees within 0.05. The surfaces are canvas (the page's ground) and
primary (a card).

## Item 1. An off row is quiet by its ink

`tr.muted` in `NotificationsSection` sets `opacity: 0.5` on the whole row. Four tables do the
same: `tr.disabled` (`RequirementsSourcesSection`, `MilestoneSourcesCard`), `tr.off` (0.55,
`GlobalRequirementsSources`), and Label kinds on two parts of a hidden kind (`tr.dim .kind`,
`tr.dim .displayname`). The reviews of `fix-touch-floors-settings` ruled them one line, so they
are absorbed here.

| Read in an off row | Light, before | Dark, before | Light, after | Dark, after |
|---|---|---|---|---|
| the column's word at 390: notifications | 2.04 | 2.94 | 5.19 | 8.22 |
| the column's word at 390: sources and rules (project; Global sources) | 2.11; 2.22 | 2.90; 3.30 | 5.75; 5.19 | 7.72; 8.22 |
| the name | 3.13 to 3.61 | 4.61 to 5.43 | 5.19 to 5.75 | 7.72 to 8.22 |
| a verb with a word (Unmute, Off, Edit, Hide) | 2.42 to 2.74 | 3.17 to 3.57 | 8.08 | 8.70 |
| Delete's icon | 2.04 to 2.22 | 2.90 to 3.30 | 5.19 to 5.75 | 7.72 to 8.22 |
| the "project" origin chip | 2.30 | 2.70 | 6.83 | 6.58 |
| a hidden kind; its display name | 2.29; 3.13 | 3.41; 4.69 | 5.19 | 8.22 |

axe finds no `color-contrast` on these views after the cure (up to seven nodes before).

**R1. The row's words take `--color-text-muted`; nothing in the row takes an opacity.** The name
and every value step down to it. A verb, an icon and a chip keep the ink and the ground they have
in a live row: "Unmute" is as live as "Mute". The state is said by a word (Unmute, Off, hidden),
so the ink is never its only sign.

**R2. One shared rule in `base.css`**, on a marker class of its own (`tor-row-off`), worn by the
four tables whose cells wear `tor-cell-name` and `tor-cell-fact` (Milestone sources' order number too).
It outranks the cells' own ink (`.meta`, `.scope`) by its marker, with no `!important`. The four
scoped opacity rules go. Label kinds keeps `dim` and says the same ink on its two parts, which
carry inks of their own.

**R3. A hidden kind's display name under the pointer takes the secondary ink**: it is a button,
and muted on its hover fill reads 4.09:1 on the page's ground (secondary 5.50:1).

Kept: the opacity of a row being saved or dragged (`tr.busy`, `tr.dragging`), which lasts a
moment, and that of disabled controls (DESIGN.md, "Control looks").

## Item 2. Four tables follow their own room

The row layout begins below a 1024 window. At 1024 the app's rail comes back and the pane
is narrower than it was at 1023, so the table comes back where there is least room for it. "Room" is
the width of the box that holds the table.

| Table | It needs: mouse, finger | Room at 1023, 1024, 1280, 1440 | Cut from 1024 to about |
|---|---|---|---|
| My notifications | 613, 633 | 631, 452, 708, 868 | 1185; 1205 |
| My tokens | 781, 801 | 631, 452, 708, 868 | 1353; 1373 |
| Label kinds | 600, 660 | 935, 512, 768, 836 | 1112; 1172 |
| Milestone sources, project | 498, 518 | 893, 470, 726, 794 | 1052; 1072 |

At 1024 My tokens stands 329 px past its pane and both Revokes are out of sight, still at 1280. Milestone
sources fits from 1052 only by breaking its words: at 1024 a rule stands 503 px tall.
Runtime settings and the project's Requirement sources fit at every width read; the global one needs
451 (471 under a finger) of its 512 at 1024 (the review's probe; lot 2 reads it on the page). They
are not touched.

**R4. Under 664 px of room the four tables are rows**, by the layout they have on a
phone (640 and below): a container query on the box that holds the table, inside `(min-width: 1024px)`.
664 is the widest of the four but My tokens (660, Label kinds under a finger), rounded up to the
grid of 4. In windows, with the rail open: Label kinds is rows to 1175, Milestone sources to
1217, the two of Preferences to 1235. The window's two lines (640, 1023) stay as they are.
Milestone sources names its container in the project scope alone: the global table has
one column and two verbs fewer and fits at 1024 under both pointers. The global table's reading is
the before side, where no container names it: a table, over 0 and cut 0 at 1024 and 1180
(`width-before*.log`); the cure as first injected named both scopes, and `width-after*.log` shows
the rows that made of it.

**R5. My tokens' three dates wrap between each other**, inside one only where the lane is narrower
than the date (168 px at 320), with a real gap: its Activity cell reads "2mo ago· used" today, the
dot glued to the word before it. The table then fits at 664 (`edge-after*.log`). At 1440 with a
mouse its rows keep their heights (40 and 84); under a finger they go from 57 and 99 to 45 and 84.
The rows below 1024 move too: at 360, 390 and 820 the last date stands on one line instead of two;
at 320 the long token's row is 20 px taller. At 1023 nothing moves.

**R6. The rule stands a third time in `base.css`.** CSS cannot join a window's condition with a
container's, so the declarations repeat, as they do today between the two tiers. The opt-in is
the container's name (`tbl-room`), set by the hosts (Milestone sources: in the project scope alone);
no new marker. What `MyTokens` and `LabelKindRegistry` add inside their own tier rules repeats with
it. The block of 641 to 1023 that sets the offers beside "Hidden" is not repeated. A unit cell holds the three
blocks equal (C8). Not taken: the container in place of the 640 line for all nine tables (it turns five
that fit into rows from 1024 to about 1200, the project's Requirement sources from 39 to 163 px a row at 1180); a
class set by script (the first paint would show the wrong form).

Heights of a row, mouse, at 1024: a subscription 74 and 57 to 185; a token 57 and 120 to 137 and
156; a kind about 121 to 94 or 122; a rule 503 and 405 to 159 and 184. Under a finger: 230; 157 and 176;
191 to 157 or 205; 503 and 405 to 199 and 247.

## Item 3. Two inks

| | Light: canvas, primary | Dark: canvas, primary |
|---|---|---|
| `.cstrip-copy`, before | 4.38, 4.83 | 9.46, 8.71 |
| `.cstrip-copy`, after | 4.84, 4.84 | 9.53, 9.53 |
| `.member-x`, before | 4.50, not staged | 6.69, not staged |
| `.member-x`, after | 6.05 | 8.31 |

**R7. The confirm strip paints an opaque ground**: `--tor-diff-text` at 10% mixed into
`--color-bg-primary`, in place of the translucent wash. The amber stays its sign and its ink. The
cure stands on the ground and not on the ink because four hosts write
their own sentence in the amber ink (`DismissSuggestionAsk`, `MuteDefectCases`, `DefectView`,
`RegistryLane`): they heal with it, unedited.
A solid colour and not a gradient, so axe can read it. The plain tone does not move. In light
the strip keeps its look on a card and is a little lighter on the page's ground; in dark its wash
goes from 12% to 10%.

**R8. The chip's remove takes `--color-text-secondary`.** It reads 4.50 here (4.52 by
arithmetic) where the review read 4.47: on the line either way, and axe does not flag it. The
reason is the law, not the figure: muted is not licensed on a fill (L21), and the chip has one.

## Item 4. The expiry reads forward

`relTime` holds any coming moment at "just now". My sessions shows it under Expires: a session
good until Dec 31, 9:00, read on Dec 29 at 13:00, says "just now" (`sess-before.log`).

**R9. A coming moment reads "in" and the largest whole unit**, cut and never rounded up, with the
units of `relTime`: "in 40s", "in 5m", "in 3h", "in 1d", "in 2mo", "in 1y". It is a function of
its own beside it (`relTimeUntil`); a moment that has passed reads as `relTime` says it, for the
server lists ended sessions too. `relTime` keeps its floor: a clock a second
ahead of the reader's must not read "in 1s" in a list of runs. The full date stays in the title.
The new words are shorter than the widest of today ("11mo ago"), so the table's width holds.

## Item 5. Defaults follows its room

Lot 4 of `fix-touch-floors-settings` stacked every row under a finger at every width, since the
grouping switch needs 300 px and the control column has 228 at 1024.

| Window | Room | Column beside the label | Finger today | Mouse today | After, both |
|---|---|---|---|---|---|
| 820 | 428 | 204 | stacked | switch 204 wide, labels cut | stacked |
| 1023 | 631 | 364 | stacked | beside, whole | beside |
| 1024 | 452 | 228 | stacked | switch 228 wide, labels cut | stacked |
| 1090 | 518 | 294 | stacked | switch 294 wide, labels cut | stacked |
| 1100 | 528 | 302 | stacked | beside, whole | beside |
| 1440 | 868 | 506 | stacked, 965 tall | beside, 667 tall | beside, 667 tall |

**R10. A row of Defaults stacks where its section has less than 524 px, whatever the pointer.**
524 is where the control column reaches the switch's 300: (524 - 24) x 3/5. The layout follows
the width, the floor the pointer: the house's own law, which the pointer rule broke in both
directions. The segments keep their band and their one line under a finger. A mouse sees a change
from 641 to 915 and from 1024 to 1095: the rows stack and the two labels read whole. From 916 to
1023 the section has the room (631 at 1023) and the rows stand beside their label, now under a
finger too. `SettingRow` and its other
sections are not touched.

## Item 6. The draft chip

`.status.draft` draws the skipped status's slate on the control fill: 4.36 light on the page
(axe 4.33), 7.84 dark. **R11. It takes the secondary ink of the other two chips**: 5.97 and 7.05.
It keeps its stronger border and its words ("draft · found 1mo ago"), which is what tells it from
"default". A test's status colour on a registry's state was a borrowed sign as well.

## Acceptance

Journey cells in a new file, `settings-defects.e2e.ts`, with its own stage, so the shard that
holds the touch floors does not grow; C10 and C11 in lot 3's files. Each is seen red at the lot's base first.

| Cell | Lot | It pins | Red at the base |
|---|---|---|---|
| C1 | 1 | In both themes, at 1440 with a mouse and at 390 with touch: in an off row of each of the four source and subscription tables, and in a hidden kind's row, every text, column word and verb reads 4.5:1 or more; the name wears the muted ink and a live row's does not; a verb's ink and ground equal those of the same verb in a live row | yes |
| C2 | 1 | The hidden kind's display name reads 4.5:1 or more under the pointer | yes |
| C3 | 1 | The chip's remove wears the secondary ink, and reads 4.5:1 or more | by its ink alone |
| C4 | 1 | The strip's sentence reads 4.5:1 or more on the page's ground and on a card, and the strip's ground is opaque | yes |
| C5 | 1 | The draft chip reads 4.5:1 or more; its border differs from the default chip's | yes |
| C6 | 2 | With a mouse and with touch, at 1024, 1180, 1280 and 1440, and 1 px either side of each table's line: none of the four tables is wider than its room and no verb ends outside it; under 664 it is rows, each value with its column's word, the roles in the tree; from 664 the head row is in view; the global Milestone sources stays a table at 1024 and 1180, uncut | yes |
| C7 | 2 | My tokens at 1280: Revoke answers at its centre; a date is never broken, and a gap parts it from the next; at 390 with touch no date is broken | yes |
| C8 | 2 | Unit: the three blocks of the row layout hold the same declarations | new |
| C9 | 2 | With a mouse and with touch at 820, 915, 916, 1023, 1024, 1095, 1096 and 1440: the grouping switch is 300 wide with both labels whole; rows stand beside their label at 916, 1023 and from 1096, stacked at 820, 915, 1024 and 1095 | yes, at every width for one pointer or the other |
| C10 | 3 | Unit: `relTimeUntil` at each unit's edge, at now and in the past | new |
| C11 | 3 | My sessions with the clock fixed: a session good for 44 hours reads "in 1d", an ended one "4h ago", both with the date in the title; at 320 with touch the table is no wider than its section; the strip's verb is found by `session-confirm-verb-<id>` | yes |

### Mutants, each red in its cell

| | Mutant | Red |
|---|---|---|
| M1 | an opacity of 0.5 back on the off row | C1 |
| M2 | the marker's rule reaching the row's buttons | C1 (the verb's ink) |
| M3 | the shared rule no longer outranking `.meta` and `.scope` | C1 (a value's ink) |
| M4 | the display name's hover ink dropped | C2 |
| M5 | the remove back at the muted ink | C3 |
| M6 | the strip's wash back over whatever lies under it | C4, on the page's ground |
| M7 | the slate back on the draft chip | C5 |
| M8 | the container's name dropped from one host | C6, that table at 1024 |
| M9 | the line at 640 | C6, Label kinds with touch, 1 px under its line |
| M10 | the dates back on one line | C6 and C7 at 1280 |
| M11 | one declaration of the third block changed | C8 |
| M12 | Defaults' rule under `(pointer: coarse)` again | C9 with a mouse at 1024 |
| M13 | the line at 500 | C9 at 1095 (299 px of column) |
| M14 | `relTime` back under Expires | C11 |
| M15 | the unit rounded up | C10 |
| M16 | the name on both scopes | C6, the global table at 1024 |
| M17 | the strip's `verb-testid` unbound again | C11 (the strip's verb) |

## The tests that move

- `touch-floors-settings.e2e.ts`, K14 at 1024: it asks for offers on two lines or more in a
  table. There Label kinds is rows, and the four offers stand on one line. Lot 2 re-pins that
  width: rows, each offer 22 tall and inside its row, J1 and J2 as before. 1180 (room 668)
  and 1366 stay tables, unedited.
- Its D1 cells at 1440 stay green unedited: no box moves there. The lot runs the file whole.
- `labelKinds.spec.ts` finds the class `dim`, which stays. `m6NotificationsVp.spec.ts` reads no class.
- No visual baseline names Settings or Preferences. Should one hold an open confirm strip, lot 1
  retakes it by the committed recipe and names it.

## Evidence (A18, the full form)

Pixels move in every lot, so each owes the UI review and a pair. One recipe, the `@pair` cells of
the lot's own journey file: shot before the assertions, light and dark; before at the lot's base
on `main`, after at the tip; each side's log names its commit and every shot's sha256, and the
manifest carries axe with its nodes and the computed ratios.

- Lot 1: the five tables with an off row, the chip, the draft chip, at 1440 and 390; the strip on
  the page's ground, on a card, in a dialog, and on one defect page (its hosts outside Settings).
- Lot 2: the four tables at 1024, 1180, 1280 and 1440, mouse and touch; My tokens besides at 320, 360, 390,
  820 and 1023 with touch (1023 must not move); the global Milestone sources at 1024 and 1180, mouse
  and touch (it must not move); Defaults at 820, 1023, 1024 and 1440, mouse and touch.
- Lot 3: My sessions at 1440, 390 and 320.

The UI review judges beyond the numbers: whether an off row still reads as off, and
the four tables' rows on a laptop.

## Zone and lots

| Lot | Files | Count |
|---|---|---|
| 1 | `styles/base.css`, `web/STYLEGUIDE.md`; `preferences/NotificationsSection.vue`; `settings/`: `RequirementsSourcesSection.vue`, `GlobalRequirementsSources.vue`, `LabelKindRegistry.vue`, `FilterGroupsEditor.vue`; `analytics/MilestoneSourcesCard.vue`; `defects/ConsequenceStrip.vue`; `settings-defects.e2e.ts` (new) | 10 |
| 2 | `styles/base.css`, `web/STYLEGUIDE.md`; `preferences/`: `NotificationsSection.vue`, `MyTokens.vue`, `DefaultsSection.vue`; `settings/LabelKindRegistry.vue`, `analytics/MilestoneSourcesCard.vue`; `settings-defects.e2e.ts`, `touch-floors-settings.e2e.ts`; `settingsTableRows.spec.ts` (new) | 10 |
| 3 | `lib/format.ts`, `preferences/MySessions.vue`; `relTimeUntil.spec.ts`, `settings-sessions.e2e.ts` (both new) | 4 |

Order: 3 beside 1 (no file in common); then 2, which waits for 1 (six files in common, five of them on `main` today). If one
lane is free, 3 goes first: it is the one false fact of the six.

`fix-touch-floors-rest` is open: its lots 1, 3 and 4 name `STYLEGUIDE.md`, lot 1 `base.css`. One
lane holds either file at a time; whoever lands second merges. No component is shared.

**A sentence this change makes false.** "The coarse-pointer floor reaches the named sites" says of
the tables "Above those widths they stay tables". The open change carries that requirement whole
as MODIFIED, so this one cannot modify it without undoing it. At lot 2's landing the master
folds, in that delta or, once it is archived, in `openspec/specs`. The line breaks after "Above" in
both, so a grep of one line finds nothing:

- OLD: "Above⏎those widths they stay tables, their rows"
- NEW: "Above⏎those widths they stay tables while their room holds them ("A Settings table follows its own room"), their rows"

## Returned

| To | What | Why |
|---|---|---|
| a change of its own, after lot 3 | "just now" for a coming moment: `RegistryRow` (twice), `DefectHeader` (twice), `MuteOverview`, `DefectCasesSection`, `OverviewTab`, and the toast of `CaseDetailView` | the same false fact on a mute's end, outside Settings; `relTimeUntil` is its cure |

## Unsure of

- **Q1. An off row's quiet.** From 0.5 to the muted ink the row is less faint: a hidden
  kind goes from secondary to muted, one small step. The words say the state; the UI review rules
  whether it is enough.
- **Q2. A longer content** than the staged one still widens a table over 664: a project's id or a
  predicate of 40 characters does not break. No table promises every word; the lines are for this stage.
- **Q3. Label kinds and a project's Milestone sources** were not in the brief. Ruled in round 1: they
  stay in, the same defect and the same cure.
- **Q4. Not measured**: a real finger; the rail closed (the room is wider and the query follows
  it); the bands of the four tables' rows from 1024 under touch, which C6's lane reads by J1 and J2
  before it builds.
- **Q5. A project's Milestone sources from 641 to 647 with touch** (the master's ruling): 511 px of
  room at 641 against 518 needed. Lot 2 reads it at 641 and 744 with touch; if it is cut, it comes
  back as a finding with its numbers, never a silent widening of R4. Read here (`round1-before.log`):
  7 px past its box at 641, 1 at 647, whole from 648; its first rule 503 tall at 641, 152 at 744.

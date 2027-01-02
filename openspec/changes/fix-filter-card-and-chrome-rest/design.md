# Design: fix-filter-card-and-chrome-rest

Measured on `main` `bbd86d21`, 2027-01-02: that commit's bundle, one server without sign-in over the journey
seed, Chromium. An "after" figure is the prototype's: the cures written in the sources, bundled, served beside
the base and then reverted (`_work/prototype.patch`). Probes, logs and shots, all git-ignored: `_work/probe/`,
`_work/logs/`, `_work/shots/`.

**Standing law**: the floor is `design-system`, "Every control answers a finger over 44 px"; widths change at
640 and 1023 only; the design-system laws are `web/tests/designSystemLaw.spec.ts`.

## Item 1. The condition card follows its condition

**Mechanism.** `TorFilter` keeps the open card's condition as a place (`condWork.at`: which row, which term),
read once in `openCondition`. Every other edit of the same bar (`toggleGap`, `toggleTermGap`, `applyDrop`,
`gripKey`, `ungroupAt`, `applyWrap`, `removeCoords`, `removeTerms`, `removeValue`) moves the conditions and
leaves the place. The card's next write then lands on whatever stands there. Its ticks are a copy too, read at
the same moment.

**Measured** (`filter-base.log`; the filter is `verdict==failed,branch==main,branch==dev` unless named, the
card open on `branch==main`; with a finger "Remove condition", with a mouse "No value"):

| The edit beside it, in the dialog | Base: what the card's verb hits | After |
|---|---|---|
| the first "or" tapped (390 touch, 1440 mouse) | `branch==dev` | `branch==main` |
| `branch==dev` moved before it by its grip, in an "and" row (both) | `branch==dev` | `branch==main` |
| Ungroup of a group before it, the card on `branch==dev` (both) | `verdict==broken` | `branch==dev` |
| the first condition's cross (1440) | `branch==dev` | `branch==main` |
| `main` crossed out of `branch=in=(main,dev)` under that condition's own card, then `x` added (1440) | `main` comes back: `(main,dev,x)` | `(dev,x)` |
| a board's pinned filter, an "and" row, the first connector (1440) | none: a new `branch==''` is written into the first row, and `branch==main` stands | `branch==main` |
| a connector inside a group, the card on its `branch==dev` (1440) | `branch==qa`, the next one | `branch==dev` |
| the first of two equal conditions removed, the card on the second (1440) | `branch==dev`, the next one | its own |
| the filter replaced from outside, by the dialog's RSQL lane (1440) | the second of the new conditions | the card closes, nothing written |
| Group of two others, the card on `branch==dev` (1440) | none: a new `branch==''` at the end | the card closes: see below |

On a page bar (Test runs at 1440) the card closes on every edit, its own included: the filter goes to the
address and a route change closes the card. So the reach is the hosts that hold a draft, as the finder read it.

- **R1. The card belongs to its condition.** After any edit made in the same bar the open card names the same
  condition, wherever that now stands, and every verb of the card acts on it. The condition is known by what it
  is, never by its place and never by its text: of two equal conditions the card keeps its own.
- **R2. The card shows what its condition holds.** An edit that changes the condition under its own card (a
  value's cross, a value edited in place) shows in the card at once: operator, ticks and "No value".
- **R3. A card without its condition closes**, writing nothing, with the focus as a closing card leaves it: the
  condition removed by its own cross, by its group's cross, or the filter replaced from outside the bar (a
  host's reset, another control, a link).
- **R4. A page bar keeps its road**: there the card closes with the address, as today.

**Why not "close the card on any change that is not its own"** (the finder's proposed cure): it is safe and a
few lines shorter, but a reader who turns an "or" into an "and" while choosing values loses the card for an edit
that never touched its condition, and the master's brief asks that the address follow. R3 keeps that cure for
the one case where there is nothing to follow. **Cost**: about 35 lines in `TorFilter.vue`; nothing on the page.

**A way that works** (the prototype's; the means are the lane's): `cloneChains` keeps each leaf's object, so the
edited list still holds the condition itself; its rank among the leaves is its rank after the round trip through
the text, since writing and reading keep the order. `applyWrap` was the one road the prototype left out, and the
last row of the table shows what R3 then does: the card closes and hurts nothing. R1 asks that it follow there too.

## Item 2. One name for one thing in the Defects page

`DefectsView` computes `narrowed` (the Overview holds a term, or its rows were read under one). `pagerTotal`
declares a local of the same name for another question: whether a chip, Category, Override or a filter narrows
the feeds.

- **R5. The local takes a name of its own** (`feedsNarrowed`, or better). No behaviour, no cell: the type check
  and `defects` unit specs stay green.

## Item 3. The stale comment

`RegistryLane`'s `update:search` says "(?q=)" and "both hosts bind it". Neither holds: an old link's `?q=` is a
term of the filter, and only the report's Defects tab binds the event; the Defects page passes an empty word.

- **R6. The comment reads**: "D20: the empty state's "Clear the filters" clears the host's search word through
  here. The report's Defects tab alone binds it; the Defects page passes an empty word (an old link's ?q= is a
  term of its filter)". The server's `q` and the comments that name it stay: they are true.

## Item 4. The dialog's lower corners

**Mechanism.** `TorDialog`'s panel has a rounded border (`--tor-radius-card`) and does not clip. Two parts that
paint a ground can end it, both square: the body of a reading dialog (its scroll shadows are painted in the
overlay's colour) and the "Discard changes?" strip (`.tor-dlg-ask`). A dialog whose footer ends it paints nothing
there.

**Measured** (`rest-base-46.log`, 820x700, four device pixels to one CSS pixel; what differs from a panel that
clips, in a 12 px square at each lower corner):

| Dialog | Base, left and right | After |
|---|---|---|
| filter help (reading), light and dark | 299 to 301 device pixels, steps of 27 and 33 | 0 to 2 device pixels, a step of 3 or less |
| the filter dialog's "Discard changes?", light and dark | 300 and 310, steps of 15 to 29 | 0 to 1, a step of 3 or less |
| the filter dialog at rest (a footer) | 0 | 0 |

- **R7. The part that ends the panel inherits the panel's lower corners** (`inherit`, on the body when it is the
  last part and on the strip). The one radius is the panel's token, so at 640 and below, where the panel is
  square, its parts are too, with no rule of their own.

**Refused: the panel clipping its content** (`overflow: clip`). It cures the paint and takes the footer's verbs
from 44 to 42 px under a finger (Help, Cancel, Apply at 820 with touch: their bands end on the border).
**Cost**: none.

## Item 5. The base menu on a short screen

**Mechanism.** `BaseTrigger`'s `.bt-menu` may stand 420 px whatever the screen; in Matrix mode
`CompareModeView`'s `.cmv-baseopt-table` scrolls inside it, up to 360.

**Measured** (`rest-base.log`, `rest-proto.log`; top and foot of the menu, then of the base's entry as it opens;
Defect over 52 runs, its default base; Matrix over 24 variants):

| Screen | Defect, base | Defect, after | Matrix, base | Matrix, after |
|---|---|---|---|---|
| 320x568 touch | 212 to 632; entry to 632, out of reach | 212 to 480; entry to 480 | 212 to 572 | 212 to 480 |
| 320x568 mouse | 182 to 602; entry to 602, out of reach | 182 to 450; entry to 450 | 182 to 542 | 182 to 450 |
| 568x320 touch | 163 to 583; out of reach | 163 to 307; entry to 307 | 163 to 523; entry 321 to 365, out of reach | 163 to 307; entry 213 to 257 |
| 844x390 touch | 125 to 545; out of reach | 125 to 304; entry to 304 | 125 to 485 | 125 to 304; entry 193 to 237 |
| 390x844 touch | 212 to 632 | 212 to 618 | 212 to 572 | the same |
| 1440x900 mouse | 95 to 515 | the same | 95 to 455 | the same |

- **R8. The menu is never taller than half the screen less 16 px**: `min(420px, calc(50dvh -
  var(--tor-space-4)))`. The queue's `min(420px, 50dvh)` was tried: at 568x320 its foot stands at 323, 3 px under
  the screen.
- **R9. Matrix's inner list takes the same bound with its own 360**: with the outer bound alone its base stays
  out of reach at 568x320 (321 to 365), because the box that scrolls is the inner one and half of it is cut.

**Cost**: at 390x844 the menu is 14 px shorter. From 872 px of height up nothing moves.

## Item 6. The editor's headings

**Mechanism.** The board editor has one `h1`, the board's name; `DashboardSettingsPanel` and `WidgetConfigPanel`,
which take turns in the aside, are headed by an `h3`. Axe's `heading-order` names each (`rest-base-46.log`).

- **R10. Both are an `h2`.** `DESIGN.md` gives the ladder: page h1, the pane's or the topic's heading h2, a
  section inside it h3. The aside is a pane of the page; it has no h2 above it to be a section of. The element
  alone changes; the size and weight stay (`--tor-text-sm`, 600), as `TorPageHeader`'s level 2 "changes the
  element only". The widget panel is the same defect, one line, never seen because the lots' shots opened the
  settings. **After**: axe is clean with either panel, and both panels are equal by sum to the base's at 1024 and
  1440, light and dark. **Cost**: none.

## Item 7. A milestone's name on a phone

**Mechanism.** `MilestonesTable`'s narrow row puts the chevron, the name, the verdict, the lifecycle word and the
menu on line 1. The name alone gives way. Under a finger the chevron and the menu stand 44 wide each.

**Measured** (`rest-base-7.log`, `rest-proto.log`; six verdicts, open and released; "Release 1.3" needs 75 px):

| Width | Base, the name's px by verdict, released | After |
|---|---|---|
| 320 touch | unknown 0 (the verdict's dot stands on the chevron), new failed 11, known fail 12, no case data 17, passed 32, broken 33 | unknown 26, new failed 74, the rest whole |
| 320 mouse | unknown 3, new failed 51, known fail 52, no case data 57, passed 72, broken 73 | unknown 66, the rest whole |
| 360 touch | unknown 3, new failed 51, known fail 52, no case data 57, passed 72, broken 73 | unknown 66, the rest whole |
| 390 touch | unknown 33, the rest whole | whole |
| 820 touch | whole; 12 px between the verdict and the word | the same |

The same line squeezes the rename field: at 320 and at 390, under both pointers, the field is **18 px** wide, the
"old name keeps resolving" hint beside it running on under the verdict and past the row. After, on the open "new
failed" row: 92 at 320 touch, 132 at 320 mouse, 162 at 390 touch, 202 at 390 mouse, the hint on line 2.

- **R11. At 640 and below the lifecycle word, and while renaming the hint, stand on line 2 before the counts.**
  Line 1 keeps the name, the verdict and the menu. From 641 up the row is unchanged.
- **R12. Line 2 wraps where it does not fit**, the word first. Nothing is dropped, cut or drawn past the row: kept
  from wrapping at 320, a "manual" row's counts end at 344 in a row that ends at 308.
- **R13. Where the verdict and the word share a line (641 to 1023) 12 px stand between them**, now pinned. At 640
  and below the verdict's extra 6 px go: no word follows it, and the name gains them.

**Cost**: a milestone that wears "manual" stands three lines at 320 (45 to 69 px), and at 360 when it is released;
a row being renamed grows from 47 to 69 px (mouse) and 64 to 86 (touch). "unknown / not run" still cuts the name at 320 touch
(26 px released, with its lock: "Re…"; 44 open); the whole name stays in the `title` and in the census.

**Refused**: a shorter verdict (the standing text keeps its words); a cut verdict ("nothing cut", the status
rows); dropping the word beside the lock (it does not tell released from archived); dropping "manual" (the
anatomy's UI review asked for it).

## Item 8. The lost tag load, said aloud

**What the record says.** The queue's "no longer announces" is not what happened: before
`improve-web-performance` a refused index read "no tags in this run" and said nothing either. The lot drew the
truth, with Retry; the announcement was offered as a fold and not taken.

**The law.** None demands it. L1 to L20 have no live-region law, nor do L21 to L38; the standing "One copy
behavior" binds copying alone; `DESIGN.md` names contrast and the keyboard. So it is a ruling, and ours:

- **R14. While the tag menu is open, a failed load is said once in the polite live region**: "The tags did not
  load", the words drawn. Each failure is said, so a Retry that fails again is heard. The means is the house's
  `announce()`, outside the menu: a live region inside `role="menu"` is axe's `aria-required-children`.
- **R15. With the menu closed nothing is said.** A label filter asks for the index too; its failure draws
  nothing, and the rows shown are the server's. This is narrower than the offered fold, which spoke then too.

**Why**: a reader who cannot see the menu presses it, hears "Loading tags" and then nothing; the other failures
of a reader's own act are said (`TorErrorState`, the copy verbs). **Measured**: the region hears nothing at the
base; after, the sentence with the menu open, nothing with a label filter alone. **Cost**: one line, no pixel.

## Cells and mutants

Red at the lot's base, green at its tip; a guard is green on both. Homes are proposals (A4).

| Cell | Pins | Mutants that red it |
|---|---|---|
| C1 (unit, a draft host) | the card open on a condition; then each edit of item 1's list beside it, one at a time (a connector, in a group too; a grip's move; Ungroup; another's cross; Group): the card's verb hits its own condition, and the opened chip is the one that says expanded | M1: the place kept; M2: one road left out (Group's: the card closes, where it should follow) |
| C2 (unit) | of two equal conditions the card keeps its own after the first is removed or moved | M3: the condition found again by its text |
| C3 (unit) | a value crossed out, or edited in place, under its own card: the tick follows, and the next tick does not bring the old value back | M4: the place followed, the ticks not read again |
| C4 (unit) | the condition removed by its cross, by its group's cross, or the filter replaced by the host: the card closes and nothing is written | M5: the card left open on the next condition; M6: the host's change not noticed |
| C5 (journey, 390 touch and 1440 mouse, the filter's dialog) | the finder's repro: the first "or", then the card's verb, then Apply: the address holds `branch==dev` and not `branch==main` | M1 |
| C6 (guard, 1440) | on a page bar the card closes when a connector changes the address | none: R4 is the base's |
| C7 (journey, 820 touch, light and dark) | the lower corners of filter help and of the "Discard changes?" strip compute the panel's radius; at 390 both are square; the footer's verbs answer 44 | M7: the body's half dropped; M8: the strip's half dropped; M9: the panel clips (42) |
| C8 (journey, 320x568 both pointers, 568x320 and 844x390 touch) | in Defect (52 runs, the default base) and Matrix (24 variants): the menu's foot is on the screen, the base's entry answers a point at its middle | M10: 420 alone; M11: the inner 360 alone; M12: 50dvh without the 16 |
| C9 (guard, 1440x900) | the menu stands 420 in Defect and 360 in Matrix | M13: half the screen without the 420 |
| C10 (journey) | the index refused with the menu open: the live region says the sentence, and again after a Retry that fails; refused under a label filter alone: it says nothing | M14: nothing said; M15: said whatever the menu |
| C11 (journey, 1024 and 1440) | axe's `heading-order` is clean with the settings and with a widget selected, each panel's heading at level 2 | M16, M17: an `h3` back in either panel |
| C12 (journey, 320, 360 and 390, both pointers, item 7's twelve rows staged) | at 390 every name is whole; at 320 and 360 a name is at least 60 px, "unknown / not run" at 320 touch at least 20 released and 40 open; no part overlaps another or passes the row's edge; the word stands on line 2 | M18: the word back on line 1; M19: line 2 not wrapping (a "manual" row at 320) |
| C13 (journey, 820) | the verdict and the word stand on one line, 12 px apart | M20: the gap's rule dropped (6) |
| C14 (journey, 320 and 390, both pointers) | the rename field is at least 60 px wide and overlaps neither the chevron nor the verdict | M18 |

**Pins that move.** Two, both item 7's: `milestones.spec.ts` reads the narrow recipe in the source, and
`ds-milestones-list.e2e.ts` reads the word on line 1 at 390 (its 820 half stands). With the prototype the eleven
unit specs of these surfaces gave 521 green and that one red, and 44 journey cells of the filter, milestones and
base-menu files that one red. Another moved pin goes to the master.

## The lots

| Lot | Items | Files outside `openspec/` | Count |
|---|---|---|---|
| 1 | 1, 2, 3 | `TorFilter.vue`, `DefectsView.vue`, `RegistryLane.vue`; `torFilter.spec.ts`, `filter-field.e2e.ts` | 5 |
| 2 | 4, 5, 8 | `TorDialog.vue`, `BaseTrigger.vue`, `CompareModeView.vue`, `TestRunReportView.vue`; `dialog-corners.e2e.ts` (new), `compare-base.e2e.ts`, `web-performance.e2e.ts`; `web/styleguide/TorDialog.md` | 8 |
| 3 | 6, 7 | `DashboardSettingsPanel.vue`, `WidgetConfigPanel.vue`, `MilestonesTable.vue`; `milestones.spec.ts`, `ds-milestones-list.e2e.ts`, `dashboards.e2e.ts`; `web/styleguide/TorListRow.md` | 7 |

**Order.** No two lots share a file: they may run at once, and each is whole without the others. Each is a bugfix
lane's one-hour box (A22). If a box runs short, lot 1 gives back items 2 and 3, lot 2 item 8, lot 3 item 6.

**Against `fix-false-claims-rest`** (open; its lot 3 waits for the owner's Q-O1): that lot writes
`CompareModeView.vue` and `compare-base.e2e.ts`. Never beside this lot 2; the second starts from the first's
landing. Its delta also restates "The search index is fetched when something reads it" whole, so item 8 stands
here as a requirement of its own, and neither archive overwrites the other.

**Costs.** One bundle a lot, no Go.

## Evidence (A18)

The before at the lot's base on `main`, the after at its tip, one committed recipe; each side's log names its
commit and every shot's sha256. Light and dark.

| Lot | Form | Shots |
|---|---|---|
| 1 | cheap: an interaction changes, no markup, style or control moves | the dialog after the first "or" with the card open, and after the card's verb: 390 touch, 1440 mouse; at 1440 also the card after a value is crossed out under it (R2), and the bar after the card's condition is removed by its cross (R3). Items 2 and 3 owe the code review alone |
| 2 | full: a style moves | filter help and the "Discard changes?" strip at 820 and 1440, and at 390 equal by sum; the base menu in Defect and Matrix at C8's screens, and at 1440x900 equal by sum. Item 8 moves no pixel: the code review alone, C10 its proof |
| 3 | full: a row's layout moves | the twelve staged rows at 320, 360 and 390, both pointers, and at 820 and 1440 equal by sum; one row being renamed at 320 and 390; the two panels at 1024 and 1440, equal by sum, with axe's lists |

## Returned

| To | What | Why |
|---|---|---|
| the queue, `fix-filter-selection-stale-places` | the filter's selection for Group names places too: in the dialog `b` and `c` selected of `a,b,c,d`, `a` removed by its cross, Group: `c` and `d` are grouped (measured); the armed grip is a place as well: `c` armed by Space in `failed,b,c,d`, the first "or" switched: `d` reads pressed (measured) | the same cause in another state; a selected group has no identity across an edit, so it needs a ruling of its own (follow, or let go). It can reuse lot 1's means |
| the queue, to be read first | the grip's Up arrow on a row of one condition leaves the order as it was (`verdict==failed,branch==main,branch==dev`, `dev` armed, Up) | read in `keyboardTarget`: Up anchors on the row before with "or", and a row of one lands in its own slot; what it should do there is not written |
| the queue, as it stands | `RegistryLane`'s `search` prop and the report's `defectSearch`, which only ever hold "" | tooling, a removal over two hosts; item 3 folds the comment alone |

## Unsure of

- **No real finger and one engine**: touch is Chromium's emulation; a phone's own bars move `dvh`, and were not read.
- **The trigger's place**: R8 holds while the trigger's foot stands in the screen's upper half (114 to 201 in the
  probes). Below it, read on the prototype: at 320x320 with a mouse (foot 171) the menu ends 6 px under the screen;
  at 320x360 with touch (foot 201) the engine turns it upward and its top stands 2 px over. The entry is reachable in both.
- **Group with a card open** (item 1) was seen to close the card on the prototype, never to follow: C1 settles it.
- **Two figures of item 7's "after" are sums**: 66 px at 320 with a mouse is the 60 read before R13's 6 px were
  given, and "whole" for the four shorter verdicts is the 69 to 75 read then. "unknown" and "new failed" were
  read with them, at 320 and 360 under touch.
- **A three-line row under a finger**: the floors' sweep of Milestones passed on the prototype at 390 and 820, its
  phone and tablet widths, where no such row stands. At 320 the "N runs" link's band hangs upward from the third
  line, and lot 3 reads it there by hand.
- **The prototype's type check and token lint** were green; `dev lint` and the whole unit suite were not run.

## For the owner

No question blocks the change. One ruling changes what the owner sees daily and is theirs to overturn: R11, on a
phone "released" or "open" under the name instead of beside the verdict, with its third line for "manual"
milestones at 320.

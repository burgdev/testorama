# Design: fix-run-view-filter-card-clipped

Basis: the master's brief of 2026-12-09 and the ledger
(`openspec/FOLLOWUPS.md`: the opus UI review of
`fix-group-by-picker-body-inset`, its UI-1, "QUEUED as
`fix-run-view-filter-card-clipped` (P1)"), against HEAD `8741d663`. THE
RECORD: `_work/briefs/ui-review-fix-group-by-picker-body-inset.opus.md`
(checks 3d and 4, finding UI-1, its shot of the card cut mid-row). THE
CODE: `TorFilter.vue` (the four `.torf-pop` panels, `popKind`, the
manual `pushLayer` with `opener: null`, `onDocPointerdown` under its
`design-law-ok L4` marker, `closePopovers` and its §3.4 focus return,
the focus law of fix 2, `pickersInline`, the expand dialog's nested
block bar); `ui/TorPopover.vue` (`openNow`, `closeNow` and `EXIT_MS`,
the retake, `triggerProps`, the module-scope outside listener, K1 to
K7, `measureShift`); `ui/layers.ts` (`pushLayer`, `popLayer` and its
opener return, `closeTransient`, `onEsc`); `TorGroupByPicker.vue` and
`RunSwitcher.vue` (the `dialog` kind on a 480 card; the mount to
mirror); `TestRunReportView.vue` (`.rp-tabpane`, the grid, the sticky
cluster, the run view's `TorFilter` mount); `DashboardNewPopover.vue`
(a manual popover holding a form and an `NSelect`). THE LAWS:
design-system ("Law L38, one popover engine"; "The popover keyboard
contract"; "The ratchet's known lists are empty and the
audit-cluster-2 debt is closed"); the design system's DESIGN §3.6,
§7.3 and §8.9 (the S6b ruling this change supersedes for the page
surface); web-ui-query-builder ("One filter component, every surface",
as the archived picker change left it). THE PINS READ:
`torFilter.spec.ts` (`mountFilter` attaches to the body; the overlay
cell; "the DIALOG picker is contained"; the More popover's cell, which
reads its teleported panel through the document), `torFilterBlocks.spec`
(its one panel read), `torGroupByPicker.spec.ts` (the global query
pattern), `ds-runs-narrow.e2e.ts` (its P4 cells read `filter-popover`
through the page), `designSystemLaw.spec.ts` (the closeout block's
waiver cell), `designLaw/known/S6b.json`, `journey/helpers.ts`
(`assertPanelInsideGutter`). The archived siblings READ FIRST:
`fix-popover-wrapper-overhang` (the wrapper's box, the shift on the
wrapper), `fix-run-switcher-row-semantics` (the panel is a dialog; a
composite is never a `listbox` kind), `fix-group-by-picker-body-inset`
(the picker's own laws, untouched here).

THE MASTER'S WORDS, verbatim: "on the run view's Tests tab at 1440, THE
FILTER CARD (.torf-pop in web/src/components/filter/TorFilter.vue) IS
CLIPPED BY THE SCROLLING TAB PANE: only 220 to 586 of the card's 207 to
713 shows, and a tap at a row's right end lands on the page behind it.
THE FIX (the reviewer's direction): route the card through the ui/
popover layer (the popover primitive TorPopover.vue with its layer in
layers.ts: the card escapes the pane's clip and its hit area is whole)."
"THE PIN: with the filter card open on the run view's Tests tab at 1440
(and 820), the card's box lies whole inside the viewport, not clipped
by the pane (a measure of the card's rect against the viewport and the
pane's clip), in both themes; a real tap at a row's right end lands on
that row; its mutant (the layer routing dropped)."

THE CUT. No change is open: the main spec is the tree's. This change
carries TWO MODIFIED blocks, each the main spec's block byte for byte
plus this change's text: web-ui-query-builder's "One filter component,
every surface" (one paragraph, five scenarios: a pure addition, checked
by the diff at the spec review); design-system's "The ratchet's known
lists are empty and the audit-cluster-2 debt is closed" (two spans: the
waiver's sentence and the closeout scenario's line, plus one scenario;
found while reading, design 3). NOT MODIFIED, and why: Law L38 (no
`shiftIntoView`, so its host list is the same: design 2) and "The
popover keyboard contract" (its text already binds every popover; the
queued `fix-listbox-hosts-kind` owns its next edit). Tasks 7.2 re-cut
both blocks at the landing should another change land on them first.

## 1. The clip, its numbers, and its cause

THE NUMBERS (the review, 1440, both themes). The card (`.torf-pop`:
the picker's 480 plus the panel's 12 px padding and 1 px border at each
side) spans 207 to 713. Its tab pane, `.rp-tabpane.rp-tests`, spans 220
to 586: the report is a two-column grid whose left column is the
browser, 366 wide at 1440. So 13 px of the card's left and 127 px of
its right lie outside the pane, and the pane paints over them: the
sweep's right-edge points resolve to `.ov-card`, the detail pane behind,
and a tap there lands on that page.

THE CAUSE, one sentence: the card is an ABSOLUTE CHILD of the filter's
root inside a scroll container (`.rp-tabpane` carries `overflow-y: auto`
for the per-pane scroll law, and a scroll container clips both axes),
and a descendant whose containing block lies inside it can never paint
outside it.

WHY IT IS WHERE IT IS. DESIGN §8.9's S6b ruling put the bar's panels on
the layer stack but kept their DOM in-root ("ride the stack, not the
teleport"), so that the fix-filter-unification geometry (the +N fit,
the inline in-dialog variant) and the spec reads through the component
tree stayed untouched; the local outside listener took L4's one waiver
because the engine's listener only sees teleported panels. The ruling
weighed the zone, not the clip: a pane narrower than 506 px was always
going to cut the card. The run view at 1440 is that pane.

## 2. The routing: one engine, one anchor, the card's own room

ONE `TorPopover`, MANUAL. The component mounts one `TorPopover`
(`trigger="manual"`, `v-model:open` on a writable `popOpen`, `kind` the
engine's `dialog`, `placement="bottom-start"`, no `width`, no
`shiftIntoView`) whose default slot holds the four panels' markup as it
stands (`popKind` still selects the one shown); the writable `popOpen`
replaces the manual `pushLayer`/`popLayer` pair. The inline variant
mounts no engine (design 4). The `dialog` kind is the switcher's ruling
applied: a panel that holds a field, a list or any control is a named
dialog; the picker's own combobox and listbox roles stay where they are
(its search, `#tfp-list`), and the panel adds no second listbox.

THE NAME IS EACH PANEL's OWN. The engine's `label` follows `popKind`:
the add action's "Add filter condition" for the picker, the token's
"Edit condition <key> <op>" for the value step, "Save this query" for
the save form, the filter's name for the named card. No new copy.

THE ANCHOR IS THE ROOT; THE ROOT IS NO CONTROL. The trigger slot wraps
the filter's root (`[data-testid="tor-filter"]`), so the card opens
where it opens today: its left edge on the bar's, under the root's box
(32 px: the slot while editing, the row at rest; the block layout's full
height). The root binds the slot's `ref` ALONE (one function ref that
also keeps `rootEl`): the engine's `aria-haspopup`, `aria-expanded` and
`aria-controls` name a control the reader activates, and a container of
the input, the tokens and three actions is none (each panel's opener
keeps the semantics it has: the field token's `aria-expanded` and
`aria-haspopup`, the actions' names). `web/styleguide/TorPopover.md`
gains the composite-trigger line (design 7). The root keeps
`v-bind="$attrs"` (hosts pass a class; none passes an id: checked).

WHAT MOVES IN THE CARD's LOOK, RULED. (1) THE GAP: the hand-rolled
`top: calc(100% + 6px)` goes with the hand-rolled panel, and the engine's
own gap takes its place (Naive's popover body: `--n-space`, 6 px; the
switcher's card alike). (2) THE SHADOW:
`--tor-shadow-overlay`, the engine's floating shadow, for
`--tor-shadow-md`: the card floats above the page now (DESIGN §5.1).
(3) THE MOTION: the engine's `tor-pop-in` enter (the same preset the
panel already wore) and its 120 ms opacity-only exit (design 3). The
widths (480, 340, 320, 360), the padding, the border and the radius
tokens are the engine panel's and unchanged in value. The UI review
looks at the card under the focused bar in both themes (design 8).

THE ROOM IS THE CARD's OWN, SO L38 DOES NOT MOVE. The card keeps the
fix-filter-unification narrow law (`max-width: calc(100vw - 48px)` on
the panel and the picker), and the follower's own flip mirrors the
placement when its right edge would pass the viewport; every
page-surface host today mounts the bar from its row's left edge (the
default `.torf` is `flex: 1` and every host's class widens it; the
dashboards' block bars fill their panels), so at 1440 (207 to 713) and
at 820 the card lies inside the viewport without a shift. THE TIER's
CORRECTION (the spec review, round 1), carried: at 1440 the pane cuts
the card HORIZONTALLY (13 px left and 127 px right: a pane with
`overflow-y: auto` clips both axes); the viewport has room (the card
ends at 713 of 1440): once the card leaves the pane no shift is needed.
`shiftIntoView` is the engine's room law for a FIXED-width card at a side
edge (the grouping picker's, the switcher's); passing it here would widen
Law L38's host list for a room the card already keeps. Not passed; the pin
measures the box anyway (design 5, pin 1), and a host that ever mounts
a narrow bar right of centre at a phone width finds the prop one
attribute away (its own change, growing L38's list then).

## 3. The close and focus laws under the engine

THE OUTSIDE CLOSE IS THE ENGINE's. `onDocPointerdown` and its
`design-law-ok L4` marker leave the component: the engine's ONE
document listener closes on a pointerdown outside the card's layer
container and outside the trigger (the root: a tap on the bar is never
outside), and a pointerdown inside the card is inside the container.
It is never an OUTSIDE pointerdown, and the focus the bar takes is no
leave either: RULED, today's behaviour is kept. Unguarded it would be
K6's: the engine compares a focus move's target with the trigger by
EQUALITY, and the trigger is the root, where every bar control's
`focusout` and `keydown` arrives, so a move from the card to any bar
control (a tap on the input with the picker open) or between two would
close the card, and a Tab on any bar control would enter it (K5 on the
root). The component guards the bar in its own zone, the engine
untouched: a `focusout` whose destination (`relatedTarget`) lies inside
the root is stopped before either of the engine's listeners hears it
(on the card's side a capture-phase listener on the card's layer
container, the engine's panel itself included (a tap on its padding
focuses it), gone with the layer; on the root's side the row holding
the bar and its actions), and a bar control's Tab `keydown` is
stopped below the root only while a next bar control remains after
the focused one: the browser's walk stands for those, and the last
control's Tab is left to reach the root, where K5 enters the card, as
today. A focus move from the card into the bar keeps the card open,
the switch's openers included; a Tab on a bar control goes to the
next bar control, never into the card, save the last control's,
which enters it, as today.
The panel's content wrapper binds the bar's `onBarKeydown` too, so the
expand shortcut works inside the card as today.
The save form's folder select keeps its menu inside the card's layer
container (Naive injects the popover BODY, the wrapper round the engine's
panel, as a nested select's teleport target, as `DashboardNewPopover`'s
start-from select), so a pick there closes nothing. With the listener
goes the waiver's reason: `known/S6b.json` loses its `L4` entry (the
file stays, its lists empty), the closeout block's cell expects `[]` and
its title and comment lose "the one standing waiver", `web/STYLEGUIDE.md`'s
sentence follows, and design-system's two spans move (THE CUT). A waiver
whose reason died may not stand.

ESC, BACK AND THE ROUTE are the stack's, as before: the engine's layer
is in the stack, so `onEsc`, `closeTopForTraversal` and
`closeTransient` reach the card through `closeNow`. The panels'
`@keydown.esc` bindings may stay or go (never a window or document
listener: L15); they are not the close's owner.

THE EXIT FADES WITH ITS CONTENT. Today a close unmounts the panel at
once. Under the engine the panel stays 120 ms with opacity to 0, and
the card's content must stay in it through that: a content dropped at
the close's start leaves an emptied box flashing at the wrapper's place.
So every close path funnels through the engine (the component sets
`popOpen` false, or the engine closes on its own) and `popKind`, with
`condWork` and `namedCard`, clears when the engine reports the close
(`update:open` false, emitted after the fade), never at its start.

A PANEL TAKES ANOTHER's PLACE. The pointer case: focus sits in the
open panel (the picker's search); a field token is clicked; the browser
focuses the token; the move ends in the bar, no leave (the guard
above), and the click opens the value step. An exit may be running all
the same (a Tab out of the card's end, an Escape): a token clicked
inside its fade would drop the new panel if the component only swapped
`popKind`. The engine's own answer is its RETAKE (`openNow` while
`closing`): the component's switch path re-asserts the open (the
writable `popOpen` false, then true on the next tick), which lands as
the retake: an exit already started, or the one the false starts, is
cancelled before a paint, and the content swaps under the one card (a
browser that focuses no button on click makes no move at all; the
re-assertion is the same there). One layer throughout; a switch that
clears `popKind` on the way is the mutant.

THE FOCUS RETURN IS THE BAR's. The engine's opener is the root, which
takes no focus: wherever the contract says "to the trigger" (Escape,
Shift+Tab out of the start, a close that held focus), the component's
own §3.4 return runs after the engine's pop: the `update:open` handler
calls the close path, whose standing nextTick reads focus on the body
and lands it on the input. So the overlay stays open after an Escape
from the card, as today, and the second Escape on the input still
blurs and collapses (the twice law). K3 lands on the first tabbable
after the root in document order (the run view's tags menu), which the
contract names and the UI review walks once.

THE FOCUS LANDING ON OPEN outlives the engine's K2. The engine focuses
its own panel one tick after the open; a host landing registered in the
handler runs BEFORE it and is overridden (the named card's and the save
form's `nextTick` today), one registered by the content's own mount
runs after it (the picker's search today). The three landings stay the
law (the search, the card, the name field); the mechanics are the
implementer's (design 5, hazard 6). The retake re-runs K2 one tick after
the re-assertion, so a switch's landing must outlive that too.

## 4. The inline variant and the block layout

THE INLINE VARIANT KEEPS ITS PLACE (one completion, below). The expand dialog's nested block bar
(`pickersInline`) keeps its panels in flow under the dialog's body with
their surface, riding the dialog's own layer with no engine mounted: the
standing cell "the DIALOG picker is contained" stays green and unedited,
and the named-card edit's inline mount alike. The code review's
completion: the save form and the named card join the picker's in-flow
law (`inline` on every panel). THE BLOCK LAYOUT on a page
surface (the dashboards' panels and the board's filter bar) rides the
engine like the bar: today its absolute panel is clipped by its sheet
body exactly as the run view's pane clips the bar's; under the engine
it is the sheet layer's child in its own container (DESIGN §3.6's
nested rule), and the card opens under the block's full height, as
today. Measured once by the UI review as a glance (design 8); the
finding's cells are the run view's.

## 5. Pins and the mutants that red them

| # | Finding | Tier | The pin | Red (the mutant) |
|---|---|---|---|---|
| 1 | UI-1 | journey, the run view's Tests tab, 1440 by 900 fine and 820 by 1100 touch, both themes | the card's box inside the viewport on every side; no descendant of the tab pane, inside a layer container; `elementFromPoint` 1 px inside the four corners and the four edge midpoints resolves inside the card; a real tap 1 px inside the first option row's right edge opens its value step; the pane's scroll unmoved | THE TIP (the BEFORE run): at 1440 the card 207 to 713, absolute under the pane, the points right of 586 on the page behind, the tap missing; THE ROUTING DROPPED (the panels in-root again, in flow): the same reds at 1440, the tap off the row; at 820 the routing alone reds, the geometry green by the narrow tier's |
| 2 | UI-1, the inline surface | unit, `torFilter.spec.ts`, the document read | per panel: `role="dialog"` with its name, inside a `[data-tor-layer]` body child, no descendant of the root, one layer in the stack; the root the trigger element carrying no state attribute; no `shiftIntoView`; the inline variant in flow under the root with no layer, every panel wearing `inline` (the save form and the named card too, each keeping its own class) | the routing dropped: the panel is the root's absolute child, no layer; the save form's or the named card's `inline` binding dropped: that panel reads bare in the inline variant |
| 3 | the close | unit | each close path (outside, Escape, focus out, route change, the component's own) leaves the layer in the stack through the fade with the content in place, gone after; focus on the input and the overlay open where the close left focus nowhere; a focus move from the card to the bar's input keeps the card open (from a content control and from the engine's panel itself), a Tab keydown on a bar control never moves focus into the card, and the last bar control's Tab keydown enters the card, as today | the content dropped at the start: the card reads emptied through the fade; the local outside listener back: a pointerdown inside the card closes it; the bar's guard dropped: the focus move to the input closes the card and every bar control's Tab enters it; the guard stretched to the last control: its Tab no longer enters the card; the card's guard bound on the content wrapper alone: the move from the engine's panel to the input closes the card |
| 4 | the switch | unit | picker to value step from a token with focus in the search (the move to the bar no leave; the re-assertion's exit retaken), alike a token clicked inside an Escape close's fade, value step to picker and to the save form: the card stays open with the new content, one layer, after the fade's span and after the enter motion, and focus holds the new panel's landing (the picker's search, the save form's name field) | the reopening dropped: the new panel closes when the fade ends; the landing left to the content's mount: focus reads on the engine's panel after the switch |
| 5 | the landing | unit | opening lands focus on the picker's search, the named card's root, the save form's name field | the landing registered before the engine's K2: focus reads on the engine's panel |
| 6 | L4 | gate, `designSystemLaw.spec.ts` | `TorFilter.vue` carries no document or window pointer/click listener and the S6b slice no waiver; the closeout cell reads `[]` | the listener back: the L4 ratchet names the file; the record back: the closeout cell fails |
| 7 | the look | the UI pairs (design 8) | the card at the engine's 6 px gap under the root's box, the overlay shadow, in both themes; the pane's clip gone in the shot | none (evidence) |
| 8 | the shortcut | unit | the bar's expand shortcut (Ctrl+Shift+F) pressed with focus in the card opens the expand dialog, the card closing with it, as today | the content wrapper's binding dropped: the teleported panel's keydown never reaches the root and the shortcut opens nothing |

A9: the mutants run on the shared caches and are logged, each restored.
A4: the mechanics are the implementer's; twelve hazards to honour. (1)
The journey waits on a stable fact: the field list holds at least one
option before the measure (the `#tfp-list` options count read: the
run-results context's built-in result fields), and the first option's
testid is read from the row, never hand-typed. (2)
The card for the measure is the ENGINE's panel (`.tor-pop`), found from
the picker's testid: the component's content wrapper keeps
`filter-popover`, the panel above it is the card. (3) The 820 cells are
the narrow tier's regression guard: the pane spans the viewport there
(the grid is one column at 1023 and below), so they are green on the tip
by geometry; the BEFORE records them and says so, never a skip. (4) The
unit reads the panel THROUGH THE DOCUMENT (the More popover's cell and
`torGroupByPicker.spec.ts`'s pattern: `document.querySelector`); the
standing cells' assertions keep their substance, their reads move. (5)
jsdom lays nothing out and the engine's `isTabbable` reads a layout rect: the
unit cells read the engine's state and attributes, never a Tab walk that
depends on boxes; the leaked `clientWidth` stub is the micro's, not leaned
on; the bar's guard reads the bar's tabbables in the DOM, never a box. (6)
The focus landings of pin 5: the engine's K2 focus lands one tick after the
open; a landing in the content's own mount wins, one in the opening handler
does not; after a switch the retake's K2 lands later still and the mount
does not win: the component re-lands after it (pin 4). (7) The exit's content
law and the switch's retake are ONE mechanism in the component (the
writable `popOpen` and the `update:open` handler); a switch that clears
`popKind` on the way out reds pin 4. (8) `ds-runs-narrow.e2e.ts`'s P4
cells read `filter-popover` through the page and stay green unedited;
the new journey lives in its own file. (9) The axe scan of the page
with the card open reads `aria-allowed-attr` zero (the root carries no
state attribute); the Saved pane's dangling `#tfp-list` reference is the
sibling's deferred finding, named in the record, not this change's. (10)
The save form's folder select is tapped once at 1440: the menu inside
the card's layer container, a pick keeping the card open. (11) The dashboards' block
layout is glanced once (design 4); a defect there is a finding with its
numbers, returned to the master. (12) The root's `ref` serves both the
component (`rootEl`) and the engine (the slot's function ref); the
engine re-arms its trigger listeners if the root is ever replaced.

## 6. Not taken (with the why), and found on the way

- **Keeping the panels in-root and only clipping less: a wider pane, or
  `overflow: visible` on `.rp-tabpane`.** The pane is the per-pane
  scroll law's (each tab keeps its scroll; the page never scrolls); a
  visible pane scrolls the page and breaks the law for one card.
  Rejected.
- **A hand-positioned `Teleport` into a layer container (no engine).**
  Law L38 and the contract name one engine; a hand teleport rebuilds
  the follower, the outside close and the focus return by hand, under
  another waiver. Rejected.
- **`shiftIntoView` on the card.** The card keeps its own room (design
  2); the prop would move Law L38's host list for nothing measured.
  Rejected here, named for the day a host needs it.
- **The root wearing the engine's trigger attributes verbatim.** A
  container is no control; the state belongs to each opener (design 2).
  Rejected.
- **`kind="listbox"` for the picker.** The switcher's U2: a listbox owns
  options alone; the panel holds a combobox, a list and a nav. The
  picker's inner list is the listbox, as the archived change ruled.
- **A role on the root (`group`, `combobox`) to wear the state.**
  `group` allows `aria-expanded` and not `aria-haspopup`; `combobox`
  around three buttons is a nested-interactive risk and a semantic
  redesign of the bar. Not this change's.

FOUND ON THE WAY, flagged to the master, NOT absorbed. (a) THE PICKER's
FIRST-ESCAPE LAW IS DEAD: `TorFilterPicker`'s `onSearchKeydown` clears
a typed group scope on the first Escape and closes on the second, but
the stack's capture-phase listener closes the layer first (the search
wears no `data-tor-esc-self`): pre-existing, unchanged by this routing,
the same under the engine. (b) THE CARD OVERLAPS THE GROWN BAR: with
tokens wrapped to two or three rows the card opens under the root's
32 px box and covers the editing overlay's lower rows: today's
geometry, kept. (c) THE BLOCK LAYOUT's CLIP in the dashboards' sheets
(design 4): closed by this routing, unmeasured before. (d) UI-2 and
UI-3 (the picker body's overrun at 390 and 360; the unmeasured touch
contrast) stay in the sibling's queue; the archived change's record
names them.

## 7. Zones, docs and the landing order

FIVE ZONES. Z1 `web/src/components/filter/TorFilter.vue` (the engine
mount and the writable open state; the trigger slot on the root; the
close and switch paths; the bar's guards and the wrapper's `onBarKeydown`;
the content wrapper's surface rules reduced to the engine's panel; the S6b
block comment rewritten; `onDocPointerdown` and its L4 marker gone). Z2
`web/tests/torFilter.spec.ts` and `web/tests/torFilterBlocks.spec.ts` (the
document reads; pins 2 to 5 and 8).
Z3 `web/tests/journey/` (pin 1, in a file of the implementer's
choosing). Z4 the waiver's records: `web/tests/designLaw/known/S6b.json`
(the `L4` waiver line), `web/tests/designSystemLaw.spec.ts` (the
closeout cell's expected list, its title and comment: pin 6). Z5 the
docs: `web/STYLEGUIDE.md` (the one sentence on the standing waiver),
`web/styleguide/TorPopover.md` (the composite-trigger line). NOT
TOUCHED: `TorPopover.vue` and `layers.ts` (the queued
`fix-switcher-overflow-tab-trap` owns the engine's next edit),
`TorFilterPicker.vue` and `TorFilterValueStep.vue` (`fix-filter-picker-
empty-listbox`, UI-2), `TestRunReportView.vue` (the pane keeps its
scroll), `ds-runs-narrow.e2e.ts`, `designLaw/laws.ts` and `scan.ts`,
`brand.css`, `tokens.css`. The design-system block edited here is the
ratchet's, not the keyboard contract's (`fix-listbox-hosts-kind` owns
that one). DOCS: `web/STYLEGUIDE.md`'s "the one standing waiver" sentence
is falsified by the retirement and moves with it; DESIGN §8.9 is the
archived change's and stands as history (this design records the
supersession); `openspec/specs/design-system`'s two spans (THE CUT).
THE ORDER: no change is open; tasks 7.2 re-cut both blocks at the
landing.

## 8. The review tiers

The spec review: opus, round 1 (A6; re-check rounds on sonnet). The code
review: sonnet (product code: a component's mount and its close paths
through the engine), a fresh context, by mutation (A9: the mutants of
design 5, each restored). The UI review: opus (rule 2's tier for
UI), the demo seed on the lane's own server, both themes, the card open
on the run view's Tests tab at 1440 by 900 and at 820 by 1100 with
touch: the card's box against the viewport and the pane (pin 1's
measure, the review's own numbers: 207 to 713 against 220 to 586
before), the sweeps at the card's edges, the real tap, the card's look
under the focused bar (the gap, the overlay shadow: design 2), the
keyboard walk (Tab out of the end, Shift+Tab out of the start, Escape: focus
back on the input, the overlay open; a tap in the bar's input with the card
open keeps it open, a Tab on a bar control walks the bar, Tab on the last
control enters the card), the folder select's pick, one glance at the
dashboards' block layout, and axe over the page with the card open
at every impact level (`aria-allowed-attr` and `aria-required-children`
zero; the Saved pane's deferred reference named). Before and after
beside the review's cut card. Code and UI in parallel on one commit
(A10).

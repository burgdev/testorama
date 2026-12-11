# Design: fix-popover-engine-retake

## 0. The record, and what binds

MEASURED FIRST on the tip `22754d2c` (the worktree's
`design-testorama-allure-architecture` at this lane's clone): the
justfile's web steps by hand, the install left out, under the compile
slot; binary sha256 `af831a1936a62921`, bundle `index-4jqMpQ_Z.js`; a
private server on 8985 over a clean seed (the demo seed and the journey
seed), started in the background with its streams closed and stopped by
its recorded pid; two probe testruns (each two failed results, one
confirmed) made through the public API and hidden, their defects
invalidated. THE RECORD `~/.tmp-ci/ppr-spec-logs/` (its
`README.md` names every file): `probes/item1.log` (the open, eleven
tiers), `item1-control.log` (nine Settings sections at 390 and 1024),
`item2-scratch-unit-on-tip.log` and `item2-unit-facts.jsonl` (the
roads), `item2-live.log` (five trials), `item3.log` and
`item3-sheet-focus.json` (the sheet's postures),
`item3-ring-*.log|.png` (the root's ring),
`item3-sheet/sheet-scratch-unit-on-tip.log` and
`item3-sheet-landing.log` (the sheet's landing: the red cells, the
landing emulated), `item4.log`, `item4-scan.log` and `item4-rdl.log`
(the five hosts, the font held),
`item4-grow.log` (the growth), `item5/leak-*.log` (the leak: the
default order and four shuffled seeds). The pins below were written as cells on the tip and read RED
where this design says red (items 1, 2, 4, 5; item 3's sheet pins S1,
S2 and J4 red, its law pin L1 green with its mutant red). WHAT BINDS: A16 (one batch, one
lane, one code review, one UI review where a pixel moves: A18), A4
(what a test pins and which mutant reds; the mechanics the
implementer's), the vocabulary law, and every ruling below read against
the landed shapes it names.

## 1. Item 1: the open's focus fires before the follower places the panel

FINDING (P1): on `/settings` (the General section, the page's landing
section) the page header's description popover opens off-screen at
every width up to 1024: at 390 with touch the document scrolls 0 to 467
and the panel sits at [19.2, -335, 378, -246]; 550: 386; 615 and 616:
298; 640: 287; 820: 296; 1024: 322 ([-178, -110]); 1440: 65, the panel
still on screen; both themes; Escape restores the scroll and the focus.
The same open on the seven sections whose document has no range
(Defects, Detectors, Detection policy, Links, Filters, Requirements,
Milestones) opens on screen at [132, 221]: Labels (2581 of range) bites
alike (467 at 390, 484 at 1024).
CAUSE, read at the call (`focusLog`: the panel's state when the engine
focuses it): the focus is a plain `focus()` (no options) on a panel
whose follower carries no `v-placement` yet, its rect [0, 844, 359, 89]
(the end of the body, where the layer's container stands in flow); the
document scrolls across that one call. THE ORDER that makes it so: the
engine queues `nextTick(() => panelEl.value?.focus())` in `openNow`
BEFORE the flush (its callback rides the flush promise); vueuc's
follower queues its own `nextTick().then(syncPosition)` from a watcher
INSIDE the flush; promise callbacks run in registration order, so the
focus runs first, on the unplaced panel, and the placement one
microtask later lifts it to the trigger's DOCUMENT position, which the
scroll has carried off-screen. Frames at 390: no panel at 1062 ms, the
focus at 1075, the first placed frame at 1079 already scrolled.
THE RULING: the engine's own focus on its panel carries `{ preventScroll:
true }` at its three sites (`openNow`'s fresh open, `pinOpen`, the
retake). The panel's room is the follower's (L38: the engine owns its
room) and a scroll is never the engine's intent; the option changes
nothing where nothing would scroll (the placed panel of a pin or a
retake). K5's `focusPanelStart` KEEPS the plain focus: its panel is
placed, and revealing a control below the fold of a tall panel is the
browser's own Tab semantics; K3's landing and K4's return (on the page,
placed elements) keep theirs. NOT the other road (a focus deferred to
the first placement): it couples K2's timing to the follower's
`v-placement` attribute, moves every unit cell's `nextTick` landing by
a frame, and gains nothing the option does not. The hosts' landings
keep their order (the milestone picker's law: the panel first, the
host's field after it, both on the flush promise). The Settings
sections' overflow is not this change's (section 8).

## 2. Item 2: the retake after a host-begun close hides the panel

FINDING (P2): a v-model host that closes its popover itself (a pick:
`open.value = false`) and a trigger click inside the 120 ms exit: the
panel unmounts, ONE layer stays in the stack, the host's `open` reads
false, focus rests on `body` (jsdom; on the trigger, which the click
focused, live), and the retake reports nothing. THE GHOST: the
trigger's next click is `openNow` on a live layer, `pinOpen` on the
hidden panel: nothing opens; the host's own `open` true meets
`isOpen && !layer` false: the panel shows on the stale layer with no
landing; an outside press or an Escape clears the ghost (its close
pops the layer; the host, already false, is told nothing new). Live,
the runs list's grouping picker, five trials (the pick, the trigger
re-clicked 2 to 4 ms later): 5 of 5 the ghost, `aria-expanded` false.
THE TWO ROADS the tip serves: a close the ENGINE began (Escape: the
layer's `close` arrives with the host's `open` still true, the false
report being the exit timer's) and the trigger's own second click:
the retake keeps the panel, one layer, the host's `open` true, focus on
the panel; measured green beside the red.
CAUSE: `closeNow` moves the entry to `closingEntry` and arms the exit
timer that reports false and pops; the retake branch of `openNow`
restores the entry, the outside registration, the trigger's arming, the
viewport watch and the focus, and never reports to the host. On the
host-begun road the host's `open` reads false through the fade, the
retake clears `closing`, and `:show="open || closing"` falls to false:
NPopover unmounts the panel under a live layer.
THE RULING: a retake after a close the HOST began reports
`update:open` true ONCE, in the retake (`if (!props.open) emit(...)`,
the prop being the host's own word, read at the retake however it came to read
true: a host that sets its `open` true itself inside the fade reaches the
same branch through the watcher and is told nothing, P5c); after a close
the ENGINE began it
reports nothing, as today: the host's `open` never left true, and a
second true would run every `@update:open` listener again for no
state change (the milestone picker's `onOpen(true)` clears its typed
search: a behaviour nobody asked for). After the report the host-begun
road IS the engine-begun road: the panel stays, the layer is one, the
host's `open` true, K2 lands on the panel, the trigger's next click
closes, and a host that lands from a watcher on its `open` (the house
shape) lands as at any open, its `open` having gone false and true.
The milestone picker's own requirement ("a close the engine began ...
emits no `update:open`") stands verbatim.

## 3. Item 3: the focus lands on the layer root on a sheet's open, RULED

FINDING (returned by the phone batch, its design 4): at 390 with touch
the report's Defects sheet, opened by a tap AND by Enter on the row's
open verb, rests the focus on `[data-tor-layer]` (tabindex -1), one
level above `.tor-sheet-frame` (tabindex -1, the `pane-keydown`
binding), and ArrowRight and ArrowLeft are DEAD from the open (4 of 4
presses); after a tap into the body (the browser's mousedown lands the
nearest focusable ancestor: the frame) they step; from the Back verb,
inside the frame, they step; the registry's sheet at 820 and at 390
rests on the root alike. Not the pointer's alone: every open of the
sheet lands there.
THE CONTRACT at its sources: the design system's own ruling doc
(`openspec/changes/archive/2026-11-24-add-design-system/DESIGN.md`
§7.3: "on open, focus moves to the layer's first field, or to its
heading for read layers") and `layers.ts` ("the layer's container
receives focus (read layers focus their heading; peek hover previews
pass `focusOnOpen: false`)"); three owners land on their own tick
(TorDialog: `[autofocus]`, else its panel; TorFullscreen: its panel;
TorPopover: K2 on its panel); TorSheet alone never lands: neither a
first field nor a heading nor a frame. WHY THE STACK DOES NOT LAND FOR
THE OWNER: at the push the container is EMPTY (the content teleports into it after `teleportTarget`
is set), and a modal push must move focus off `#app` in the push
itself: the push makes `#app` inert, a focused element in it becomes
unfocusable, and the browser's fixup would drop the focus to `body`,
outside every layer (the S5 GUI's law at the open, the mirror of "inert
lifts before focus returns"). THE ALTERNATIVE WEIGHED, not ruled: a
stack that re-landed on the layer's dialog once it mounts (a mutation
observer per modal layer) would serve the sheet with no owner change,
but it moves the landing of EVERY modal open (TorDialog, TorFullscreen,
the sheet: a behaviour change owed its own review), it must guess the
landing where the owner knows it (the house's dialog default is its
panel, never its first control; the sheet's is its FRAME, inside the
dialog's own panel, or the frame's keydown hears nothing), and two of
the three modal primitives already land on their own tick: the outlier
is the finding. THE RULING: THE LANDING IS TWO STEPS and both stand: the
stack lands the container in the push; an owner whose keys ride an
element below the container lands its own on its first tick. A layer
whose focus stays on its container is a finding of ITS OWNER, never of
the stack. TORSHEET's LANDING IS THIS BATCH's OWN ITEM (the master's
grant of 2026-12-11: no other lane owns the primitive): in its open
branch, after the push and the teleport target, the frame is focused
one tick later (`frameEl.value?.focus({ preventScroll: true })`, the
TorFullscreen shape), and only while the focus still rests on the
layer's container at that tick (a host payload that lands its own
field on its mount keeps it: the two-step law one level down). The
FRAME, never NDrawer's `role="dialog"` panel: the frame carries
`tabindex="-1"` and the `pane-keydown` binding inside that panel, and
a keydown on the parent never passes through the child. The frame
joins the house's landing elements in painting no ring (`.tor-dlg`,
`.tor-fs`, `.tor-pop`: `outline: none`; measured, no pixel moves
today: the drawer clips the frame's outline, 0 pixels with the rule
and without, either modality). The landing reaches every sheet mount
(the report's, the registry's two, the case overview, the nav's More
menu and the dashboards' More, the styleguide's four); the dialog's
and the fullscreen's landings stand untouched.
MEASURED ON THE TIP (jsdom, the sheet mounted closed then opened: the
root `tor-sheet-right` holds focus two flushes on, a keydown on it
unheard, one on the frame heard) AND THE LANDING EMULATED live (the
frame focused the moment the sheet is up): at 390 touch the report's
Defects sheet, opened by a tap and by Enter, lands the frame with the
document's scroll unmoved and ArrowRight steps the pick with no tap
into the body (the suggestion, then back); the registry's sheet at 820
and at 390 lands the frame and ArrowRight steps its pager (1 / 15 to
2 / 15); the nav's More menu at 390 (the bottom placement) lands the
frame.
THE ROOT's RING, measured and dismissed: after a KEYBOARD open the root
matches `:focus-visible` (outline solid 1px in the house ring colour)
and paints no pixel: the root spans the viewport exactly ([0, 0, 390,
844]), an outline draws outside its box, and the sheet's mask covers
the inside (a 4px inside ring forced on the root as a probe differences
0 pixels against none); after a pointer open `:focus-visible` is false.
WHAT MOVES: `TorSheet.vue` (the landing and the frame's outline rule);
`torSheet.spec.ts`, `layers.spec.ts` and the journey gain their cells;
`layers.ts` in comments only (the second step); the main spec gains
the clause and the sheet's scenario.

## 4. Item 4: the single `measureShift` read, and the hosts' audit

THE READ TODAY: one read on the first frame with a placed box of width;
the arithmetic (the parking, the enter scale's correction, the right
edge first, then the left) lands the shift on the wrapper, and nothing
reads again before the unmount. vueuc re-syncs the follower on fonts
ready, on scroll and on resize, never on the content's own size; a
card that changes after the read keeps the shift of its old box.
THE AUDIT (the font held back 1.5 s, the box sampled per frame from
before the open to a second after the font landed):

| host | `width` | at 390 | at 1440 | the font's landing |
|---|---|---|---|---|
| RunSwitcher | 400 | 374, shift 68 | 400, none | changes nothing |
| ResultDefectLinks | 420 | 374, shift 33 | 420, none | changes nothing |
| TorGroupByPicker | 480 | 374, shift -97 | 480, none | changes nothing |
| MilestoneCombobox | 350 | 350, shift -46 | 350, none | changes nothing |
| TorPageHeader (the description popover) | none | 358.8, none | 506, none | 560.4 and the trigger at 889 before, 506 and 824 after; no shift written at any tier (the follower's flip anchors the card at the trigger's right edge) |

VERDICT: NO LIVE HOST REDS TODAY. A fixed width is font-independent
from the first placed frame (`min(Wpx, 100vw - 16px)`); the one
content-sized host changes after the read and needs no shift where it
changes. NO HOST's OWN FIX IS RETURNED. THE HAZARD IS THE ENGINE's,
and it is real the moment a content-sized card grows: the description
popover with a 700px unbreakable block appended after the open (the
async-content stand-in; the font's landing was the live instance
before the phone batch gave the milestone panel its width: 306 wide at
70 ms, 350 at 88) ends at [824, 1550], the document widened to 1550 at
1440 and to 1200 at 1100 ([474, 1200]), and past the LEFT gutter at 820
and 390 ([-48, 678], [-348, 378]) with the page not widened (re-measured
on the tip's build with a clean block: the first probe's block text ran
267px past its box and had added as much to every width).
AT 390 THAT CARD OUTGROWS THE ROOM (726 against 374): no shift brings both
edges inside; the landed arithmetic's last word is the left edge (the shift
+356, [8, 734]). A card wider than the room less both gutters is its
host's content to bound, and J3's 390 leg grows within the room: a block
growing the card 14px, MEASURED on the tip's build `e34f285a96a10cd6`, both
themes: [19.2, 378] grown to [5.2, 378], no shift written, the left edge
2.8px past the gutter, the document 390; the re-read lands [8.2, 381] (+3).
THE RULING: the engine owns the room WHILE THE PANEL IS OPEN (L38: "with
a panel open, the page SHALL NOT grow wider than its viewport"), so the
shift is read AGAIN whenever the card's box changes: (a) the card's own
size (a size observer on the card; jsdom has none unless a cell
stubs one), and (b) the follower's re-placement (the wrapper's
`transform`: vueuc's write at every sync, fonts ready included). The
engine's OWN writes, the shift and the parking, never re-trigger the
read (the callback compares the placement it last read; `translate` is
not `transform`): a read that re-triggered itself would chain in microtasks
(its two style writes, each a record) and never yield a frame. UNCHANGED: the first read's timing
("A shifted card paints in place"), the arithmetic, the keep through
the exit fade (no re-read while closing: the card fades where it
stands), the drop at the unmount. NOT RULED: a vertical re-read (the
shift is horizontal by its law; the follower's flip owns the vertical
room).

## 5. The pins: every pin with its mutant

RED ON THE TIP unless marked: L1 a law's pin, and P5, P5b, P5c, P8 and S3
green on the tip (no retake reported, no re-read, no landing there), red
on their mutants. Unit cells in `web/tests/ui/TorPopover.spec.ts` (P) and
`layers.spec.ts` (L); the journey cells in
`web/tests/journey/popover-engine.e2e.ts` (J).

| # | pin | what it reads | the mutant that reds it |
|---|---|---|---|
| P1 | K2's focus carries `preventScroll` | a spy on `HTMLElement.prototype.focus`: the calls whose context is the panel, at the fresh open, at a pin (a preview then a click) and at a retake (Escape, 30 ms, a trigger click), each carry `{ preventScroll: true }` | the option dropped at any site: that site's call reads no argument |
| P2 | K5's entry keeps the plain focus | the call whose context is the panel's first control carries no options | `preventScroll` added there: the argument appears (the browser's Tab semantics lost on a tall panel) |
| J1 | an open never scrolls the document | `/settings` General at 390 touch, 820 and 1024, both themes: tap, click and Enter on the description trigger; `scrollY` equal before and after, the panel inside the viewport, focus on it; Escape: the trigger, the scroll unmoved | the option dropped at the open: the document scrolls 467, 296, 322 and the panel reads off-screen |
| P3 | a retake after a HOST-begun close | the host's `open` false, 30 ms, a trigger click, 200 ms: the panel mounted, one layer, the host's `open` true, focus on the panel, `update:open` true reported once more | the report dropped: the panel unmounted under one layer, the host false, focus on `body` |
| P4 | the ghost never forms | after P3's retake the trigger's next click closes (the fade ends, no panel, no layer); the click after opens fresh (a new layer) | the report dropped: the next click opens nothing and the layer stands |
| P5 | the condition: an ENGINE-begun retake reports nothing | Escape, 30 ms, a trigger click: the count of true reports is the open's one | the condition dropped (always report): a second true |
| P5b | the trigger-begun road alike | the trigger's second click, 30 ms, a click: the panel stays and the count of true reports is one | the condition dropped: a second true |
| P5c | a host that opens itself inside the fade is told nothing | the host's `open` false, 30 ms, the host's own `open` true (no click), 200 ms: the panel mounted, one layer, the host's `open` true, and the count of true reports is the open's one | a flag for who began the close, read instead of the prop: a second true over a host whose `open` is already true (its `onOpen(true)` runs again for no state change) |
| J2 | a retake after a pick keeps the panel | the runs list's grouping picker, 1440 and 390 touch: the pick, the trigger clicked inside the exit (the clock held: the exit's timer installed and not run until the click landed, or a bounded retry that fails only when every attempt lost the race): the panel visible, one layer, `aria-expanded` true, focus inside it; the next click closes it | the report dropped: no panel, one layer, `aria-expanded` false (5 of 5 on the tip) |
| L1 | the landing is two steps (a law's pin) | `pushLayer` with `focusOnOpen`: focus on the container in the push; a child appended and focused on a later tick holds it; the pop returns the opener from inside | the container focus dropped from the push: focus stays on the opener (an inert `#app` element in a browser); the pop's return dropped: the child keeps focus after the pop |
| S1 | the sheet lands its frame (unit, `torSheet.spec.ts`) | mounted closed, `open` true, two flushes: `.tor-sheet-frame` exists and holds focus; the layer root does not | the landing dropped: the root holds focus (the tip: `DIV|layer-root`) |
| S2 | the arrows are heard from the landing (unit) | a keydown dispatched on whatever holds focus after the open reaches `pane-keydown` (ArrowRight heard once) | the landing dropped: nothing heard (the tip: `[]`) |
| S3 | a payload's own landing stands (unit) | a payload that focuses its input on mount: the input holds focus after the flushes | the guard dropped: the frame overrides the input |
| J4 | a sheet's keys answer from the open (journey) | at 390 touch the report's Defects sheet by a tap and by Enter: the focus on `.tor-sheet-frame`, the scroll unmoved, ArrowRight steps the pick with no tap into the body; the registry's sheet at 820 and 390: the frame, ArrowRight steps its pager; the nav's More menu at 390: the frame | the landing dropped: the layer root, the arrows dead (4 of 4 on the tip), the pager still |
| P6 | the shift is read again on the card's growth | `shiftIntoView`, the stubbed box [100, 374] reads no shift (inside already); the box grown to [100, 474] and the size observer's callback fired: -92, inside the gutter (a box grown past the room reads the left correction's word, -92 too: the landed arithmetic runs right first, then left, so the re-read is proven by the change from none, never by that number alone) | the observer dropped: no shift stands, the right edge 92 past the gutter (the journey's red) |
| P7 | the shift is read again on the follower's re-placement | the wrapper's `transform` rewritten (the follower moved the card 50 px right) with the stub following: the shift follows | the placement observer dropped: the old shift stands |
| P8 | the engine's own writes never re-trigger the read | after the settled first read, three frames add no rect read | the filter dropped: the reads pass the cell's bound (the chain; unbounded, it hangs before a frame) |
| J3 | a card that grows after the open comes back inside | the description popover at 1440, both themes, a 700px block appended after the open, and at 390 touch a block growing the card 14px (a growth the room holds: the card no wider than the viewport less both gutters): within two frames the card lies inside the gutter on both sides and the document's width equals the viewport's | the re-read dropped: [824, 1550], the document 1550 wide at 1440; at 390 the card grown to [5.2, 378], its left edge 2.8px past the gutter (measured on the tip's build, both themes) |
| P9 | a cell restores what it stubs (item 5) | the five `clientWidth` stubs restored in their own cells (a `finally`), and the file's `afterEach` asserts the real value (0) after every cell | one restore dropped: the `afterEach` reds at that cell, in every cell order |

ITEM 5's own measure is the pin's before: the file with a cell appended
after its last reads 390, and the engine's `isTabbable` finds nothing
under the stub (K5's entry fails); under three shuffled seeds 13, 15
and 2 cells red. The fix lands FIRST in the lane (every new cell of
this batch is written into that file).

## 6. The hazards, the engine's shared primitives first

1. **`openNow`'s three focus sites change their argument and nothing
   else**; `focusPanelStart` (K5), K3's landing and K4's return keep
   the plain focus (P2 is the line). A unit cell that asserts the
   landing after `nextTick` is untouched: jsdom ignores the option.
2. **The retake's report against the hosts' listeners**: the
   condition keeps the engine-begun road byte-identical in behaviour
   (P5, P5b) and the host's own mid-fade `open` true untold (P5c); on
   the host-begun road the listeners run once more, over
   a host that has already run its own close (the milestone's
   `onOpen(true)`: `ensureLoaded` idempotent, the query already
   cleared). A host landing from a watcher runs as at any open.
3. **The re-read's loop**: the engine writes `translate` and the
   parking on the same wrapper vueuc writes `transform` on; an
   unfiltered style observer chains re-reads in microtasks and never yields
   a frame (P8's cell bounds its read count, so the mutant reds where it
   would hang). The re-read runs
   the landed arithmetic unchanged and parks before it reads.
4. **No re-read while closing**: the shift lives through the exit
   fade by law ("A shifted card paints in place"); a shrinking content
   under the fade must not move the fading card.
5. **The journey's race (J2)**: the window is 120 ms; two CDP clicks
   land 2 to 4 ms apart on a quiet box and may not under load. The
   implementer holds the exit's timer with the page clock (installed
   after the open, run after the click) or bounds a retry; a cell that
   fails on a lost race is a flake, and the spec forbids it.
6. **The growth's model (J3)**: the injected block stands for a
   host's async content; the cell's comment says so, and its facts are
   the engine's (the wrapper's shift, the document's width), never a
   host's layout; at 390 the block is sized to the room (section 4).
7. **`layers.ts` moves in comments only**; a reviewer who finds a
   logic change there has found a zone breach.
7b. **The sheet's landing against its hosts**: it runs one tick after
   the open and only while the focus still rests on the container
   (S3), so a payload's mount-time landing is never overridden; the
   dirty ask's return focus reads the frame where it read the root
   (Keep editing lands the frame either way); the exit's focus return
   reads the layer as holding focus either way. The landing carries
   `preventScroll` like item 1's: a landing never scrolls.
8. **The leak's fix first (P9)**: the five stubs restored in their own
   cells and the `afterEach` assertion; the shuffled-seed run is the
   lane's own check, not a gate.
9. **Shared files**: TorPopover.vue, layers.ts and their two specs were
   touched by no change in flight (the picker batch's landing touched
   its six hosts and their specs alone); J2 reads the grouping picker's
   engine facts only, so the picker batch's fix round (its settle
   scroll) moves none of its assertions.
10. **The UI review's pairs (A18)**: item 1 on `/settings` General at
    390, 820 and 1024, both themes (before: scrolled, off-screen;
    after: on screen); item 2 the grouping picker's retake (before: no
    panel; after: the panel); item 4 the growth pair at 1440 and 390.
    Item 3's landing moves no pixel (measured: the frame's outline is
    clipped; pairs on the report's sheet, the registry's and the nav's
    More menu at 390, both themes, are the proof); item 5 moves no
    pixel (an empty diff under every other `web/src` path).

## 7. Zones, the deltas, the risks

ZONES: `web/src/components/ui/TorPopover.vue`; `web/src/components/ui/layers.ts`
(comments); `web/src/components/ui/TorSheet.vue` (the landing and the
frame's outline rule; the master's grant); `web/styleguide/TorPopover.md`
(the K2 row and the `shiftIntoView` row); `web/tests/ui/TorPopover.spec.ts`;
`web/tests/ui/layers.spec.ts`; `web/tests/ui/torSheet.spec.ts`;
`web/tests/journey/popover-engine.e2e.ts` (new). OUTSIDE: TorDialog,
every TorPopover host, every sheet's host (the report view, DefectsView,
CasesView, BottomBar, DashboardTabs), the picker files,
FilterGroupsEditor, the Settings view. THE DELTAS, every MODIFIED
block cut from the CURRENT main spec by the lane's assembler
(`build-deltas.py`, its `--check` the landing's gate), zero words lost:
design-system's "The popover keyboard contract" (K2's clause; the
scenario "An open never scrolls the document") and "Law L38, one popover
engine" (the retake's report and its scenario; the second read and its
scenario); web-ui-shell's "Modal containment" (the two-step landing,
its scenario and the sheet's: the layer stack's law lives there). web-ui-settings: no
scenario of it names the description popover; none moves.
RISKS: (a0) the sheet's landing reaches six product mounts: a payload
that relied on the root holding focus (none found: every focus return
reads the layer, and the ask returns to the frame) would see the frame
instead; (a) `preventScroll` at the open leaves a too-tall panel's lower
part to the reader's scroll, as on every non-scrolling page today; (b)
the retake's report makes the host-begun road visible where it was a
ghost: the enter motion plays again, as on the engine-begun road; (c)
the re-read adds an observer per open panel, dropped at the unmount;
(d) no host reads the ghost (every host closes through its own
`open` false and reopens through true): each sees its trigger work.

## 8. The returned items

- **THE PHONE BATCH's JOURNEY PINS THAT TAP INTO THE BODY**
  (`report-defects-sheet.e2e.ts`: "after a tap into the body") stay
  green and true after this change (the tap lands the frame as the
  landing now does); dropping the tap is their owner's, the
  test-mechanics class, not owed.
- **THE SETTINGS GENERAL AND LABELS SECTIONS' DOCUMENTS OVERFLOW**
  (644 and 2581 px of range at 390; 322 and 2227 at 1024): the shell
  should scroll, the document not (the bottom bar lifts with the page:
  the phone batch's UI review, R1's shots). To the queue at this change's
  landing as a spec of its own (the master's line; no queue line exists
  at this spec's writing).
- **TWO HOST SPECS NAME THIS DEFECT AS THEIR WAITS' REASON**
  (`torGroupLevels.spec.ts`: "a re-click DURING the fade hides the
  panel: a TorPopover retake quirk, ledgered"; `defectsFrameV3.spec.ts`:
  "a path a host-driven close leaves inconsistent, so a second pick
  waits the fade out"): their waits stay lawful after the fix; their
  comments go stale: two VERBATIM-TRIVIAL folds at the landing (A8),
  both files outside this zone.
- **THE FOUR FIXED-WIDTH HOSTS ARE SOUND**: recorded in the audit
  (section 4); nothing to fix.
- **THE ROOT's RING**: dismissed (section 3); recorded for whoever
  opens a `flow` container whose box is not the viewport's.
- **THE MILESTONE PICKER's RETAKE LANDING** (the engine-begun road):
  the focus rests on the bare panel there, no host landing running;
  lawful under the picker's own sentence ("the engine's owner's path")
  and unchanged here; the host's to land if it wants its field there.

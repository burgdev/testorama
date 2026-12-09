# Design: fix-switcher-overflow-tab-trap

Basis: the master's brief of 2026-12-09 ("MEASURE FIRST: the cause, the
browser, and each candidate's behaviour ... The fix belongs in
`ui/TorPopover`: state the law, the contract's clauses, the pins and their
mutants"), against HEAD `193ccef6`. THE RECORD: the opus re-confirmation
of `fix-run-switcher-row-semantics`
(`_work/briefs/ui-reconfirmation-fix-run-switcher-row-semantics-opus.md`,
its F1, P1, pre-existing). THE CODE: `web/src/components/ui/TorPopover.vue`
(`TABBABLE_SELECTOR`, `isTabbable`, `tabbablesIn`, `onPanelKeydown`,
`focusPanelStart`, `tabbableAfterTrigger`); `RunSwitcher.vue` (`.rs-list`:
`max-height: min(320px, 46vh); overflow-y: auto`, its `li[role=option]`
rows, the footer's scope toggle and `TorLoadMore`); `TorGroupByPicker.vue`
(`.tgp-gallery`, `.tgp-nav`, `.tgp-list`); `web/src/styles/base.css` (the
global `:focus-visible` rule); `web/tests/ui/TorPopover.spec.ts` (the TAB
CONTRACT describe, `mountContract`, `key`). THE LAWS: design-system "The
popover keyboard contract" (K1 to K7); the HTML Standard §6.6.2; the
Chrome for Developers post "Keyboard focusable scrollers".

THE MEASURE (the skill's rules, on a clone). `~/.tmp-ci/sot-spec`, branch
`sot-spec`, HEAD `193ccef6`: web built by hand (no install; node_modules
symlinked; `vue-tsc -b && vite build` EXIT 0), embedded (217 files), Go
built through the compile slot (four workers). The server: `serve
--insecure` on 127.0.0.1:8917 (checked free), a fresh sqlite DB, the clean
demo seed (7 testruns; later 52 more through the public API, 59, so the
list has a next page, and one saved filter of a 629-character expression),
`TESTORAMA_HEARTBEAT_TIMEOUT=24h`. THE BROWSER: the repository's engine,
Playwright 1.64.1's Chromium 156.0.8078.4 (HeadlessChrome); the only
engine installed here, so the only one measured. Two prototypes of the
engine were built and served in turn, then reverted (their patches are
kept). Probes, outputs and shots: `~/.tmp-ci/sot-spec-tmp/` (`probe/`,
`probe{1,1b,2,3,4,5,6,7}*.out`, `shots/`, `b-prototype.patch`,
`b2-prototype.patch`). The server is stopped, the port free, no process
of the lane left.

## 1. The cause: a stop the engine cannot see, cited and measured

THE RULE. The HTML Standard (§6.6.2, Data model) counts among a
document's focusable areas "The scrollable regions of elements that are
being rendered and are not inert", and leaves the Tab order to the user
agent: an area is "sequentially focusable if it is included in its
Document's sequential focus navigation order and the user agent
determines that it is sequentially focusable". Chromium's determination
(Chrome for Developers, "Keyboard focusable scrollers"; the feature was
announced for 130 and pushed back to 132): "scrollers are keyboard
focusable by default if they have no keyboard focusable children", and
not when they carry a `tabindex`. The Web Platform Tests' interop issue
1089: "Scroll containers have been focusable in Firefox since version 4
and Chrome since version 132"; "Safari does not make scroll containers
focusable at all". The motive is WCAG 2.1.1 Keyboard: a region a pointer
scrolls must scroll by keyboard too.

THE CLAUSES, measured on a blank page in the installed Chromium (probe
3; Tab walked from a button before sixteen boxes, one nested, to a button
after): a stop is a scroller with `overflow: auto` or `scroll` on an axis that
HAS scrollable overflow (one that fits is skipped, `overflow: hidden` is
skipped, `overflow: visible` is no scroller), that carries no `tabindex`
(`-1` is skipped, `0` is a stop even with a button inside), whose
descendants are none of them keyboard-focusable (a button skips it; a
DISABLED button does not; buttons with `tabindex="-1"` do not, so a roving
widget's own container is a stop), that holds no nested such scroller (the
inner one takes the stop), that is not inert, whatever its role (a
`ul[role=listbox]` of `li[role=option]` is a stop). Four facts the engine
must know: `tabIndex` reads -1 on every such stop, so the platform cannot
be ASKED; it is keyboard-focusable but not mouse-focusable (a click on its
own box leaves focus where it was); programmatic `focus()` works on it;
with focus on it the scrolling keys are the platform's (ArrowDown 40 px a
press, PageDown 185, Space 280 on the probe; on the switcher 0 to 80 in
two presses while `aria-activedescendant` and the active row stood still).
It wears the house ring in the app: base.css's global `:focus-visible`
rule, `outline: solid 1px` (light `rgb(4, 108, 115)`, dark `rgb(39, 202,
133)`), offset 2 px, whole inside the panel (the list 655 to 1045 in the
panel 650 to 1050; `shots/tip-list-focused-{light,dark}-1440.png`).

THE ENGINE's FAULT. `tabbablesIn` lists controls by a selector; the
platform's stop matches none of it. `onPanelKeydown` finds the focused
list at index -1 and reads it as "a non-tabbable child" (K3's roving-menu
arm, meant for an item with `tabindex="-1"`): Tab closes the popover and
lands after the trigger, Shift+Tab closes it on the trigger.

THE TIP, measured (probes 1 and 5). On `live-run-44`'s report at 1440 in
both themes: the scoped list (one row) fits, 56 in 56, and is no stop; in
All runs (7 rows) the list reads 404 in 320 and carries no `tabindex`. Tab
from the quick filter rests on `ul.rs-list` (the panel open, the ring on
it); the next Tab CLOSES the panel and lands on `user-chip`, the control
after the trigger: the scope toggle is skipped. Shift+Tab from the list
closes the panel on the trigger. From the scope toggle, focused by mouse,
Shift+Tab rests on the list and the next Shift+Tab closes the panel: the
filter is never reached backward. Escape from the list returns to the
trigger. At 390 with touch the same seed reads 326 in 320 (the
re-confirmation's instance hid one testrun and read 320 in 320: the trap
follows the overflow, whatever the width): Tab from the filter rests on
the list, the next closes the panel on `report-back-btn`. With 59 testruns
(51 rows, 3006 in 320; 2351 in 320 at 390) the footer holds the scope
toggle AND "Load older runs": forward, filter, list, out; backward from
Load more, toggle, list, out. Both footer controls are unreachable by
keyboard, both faces, both widths. The entry (K5, Tab from the trigger)
still lands on the filter.

THE ORACLE, measured and cleared (probe 1b). The grouping picker on the
Test runs list at 1440 and at 390 with touch: `.tgp-gallery`, `.tgp-nav`
and `.tgp-list` each hold buttons (1, 2 and 4 keyboard-focusable
descendants), so none is a platform stop; the walk is search, gallery
row, two group rows, four option buttons, out on the sort control. The
brief's "likely the same defect" is not: the picker's options ARE buttons.

A SECOND REAL HOST, measured (probe 7). The filter bar's named card
(`TorFilter.vue`, a `dialog` since `fix-run-view-filter-card-clipped`)
holds `.named-rsql`, a `p` with `max-height: 72px; overflow: auto`: with
the long expression it reads 309 in 70, no `tabindex`, before the card's
seven controls. Its own walk is broken by another cause (design 5): the
landing on open is the host's wrapper `div.torf-pop.named[tabindex=-1]`,
and Tab from it closes the card, on the tip and under every candidate.

## 2. The candidates, measured on the real switcher (probes 2, 4, 6)

| Candidate | Forward, list overflowing | Backward from the toggle | The list last, or fitting | Else |
|---|---|---|---|---|
| tip | filter, list, OUT (toggle and Load more skipped) | toggle, list, OUT | filter, OUT | — |
| A1 `tabindex="-1"` on the list (a host attribute) | filter, toggle, Load more, OUT | toggle, filter, trigger | as the tip | a list focused by hand: Tab OUT, the toggle skipped; the list's own keys scroll nothing; every other host untouched |
| A2 `tabindex="0"` on the list (a host attribute; the engine already lists `[tabindex]`) | filter, list, toggle, Load more, OUT | toggle, list, filter, trigger | a FITTING list is a stop too (172 in 172: filter-clear, list, toggle) | every other host untouched |
| B1 the engine models every stop in advance (controls plus the rule's scrollers) in K3, K4 and the landing; K5 on controls | filter, list, toggle, Load more, OUT | toggle, list, filter, trigger | last: filter, list, OUT; fitting: no stop | K5 lands on the filter; the landing reader costs 2 to 4 ms a leave; exact only where the platform makes such stops (design 3) |
| B2 the engine reads the step from the keydown's target (design 3) | filter, list, toggle, Load more, OUT | toggle, list, filter, trigger | last: filter, OUT (as the tip); fitting: no stop | K5 and the landing untouched; one computed style read on a Tab |

All five were walked in both themes at 1440 and at 390 with touch, in All
runs. Under A1, A2, B1 and B2: K5 from the trigger lands on the filter;
Escape from the list returns to the trigger; Enter on the list picks
nothing and the URL stands; the ring is the house's; the picker's walk is
unchanged; an explicit `tabindex="-1"` is never a stop and `tabindex="0"`
is a control. Under B1 and B2 the existing pins stayed green
(`TorPopover.spec.ts`, `reportV3RunSwitcher.spec.ts`,
`torGroupByPicker.spec.ts`: 84 cells) and the unit tier planted a stop
in jsdom (an inline `overflow-y: auto` and stubbed scroll geometry; four
cells under B1, five under B2).

## 3. The ruling: a scroller the platform focuses is a step, read from the event

TAKEN: B2. One reader beside `tabbablesIn`: is the keydown's target a
child of the panel that carries no `tabindex`, is a scroll container
(computed `overflow` `auto` or `scroll` on an axis) with scrollable
overflow on that axis (`scrollHeight > clientHeight`, or the widths), and
is not one of the panel's tabbable controls? Then it is a STEP: its
place in the panel's order is by document position among the controls,
and `onPanelKeydown` continues (the key is not intercepted, the browser's
own Tab moves focus) while a control follows it (Tab) or precedes it
(Shift+Tab); where none does, K3 or K4 applies as from the last or first
control. Everything else is as it was: a child that is no control and no
such scroller (a roving menu's item) leaves; `focusPanelStart` (K5) and
`tabbableAfterTrigger` (the landing) count controls alone.

WHY THE EVENT's TARGET IS THE PROOF. Focus on a `tabindex`-less scroller
inside a pinned panel was put there by the platform's own Tab (or by a
host's script): the platform has already answered "is this a stop here?"
for THIS engine. The engine copies nothing and asks nothing: in Safari,
where no scroller is a stop, no keydown ever targets one, and every
platform-driven walk reads exactly as today.

WHY NOT B1 (the model), though it walked right. To keep its edge decisions
true it must know in advance whether THIS engine makes such stops: in an
engine that makes none it would count a stop the browser skips, and so
leave un-intercepted where it should own the edge: a Tab from the last
control of a panel ENDING in a scroller, or a Shift+Tab from the first
control of a panel STARTING with one, would walk out of the teleported
panel to wherever that engine's own order goes and close through K6 with
the landing K3 and K4 promise broken. Staying exact needs a capability
probe per document (a throwaway off-screen scroller that takes
`focus()` or not) and a seam for the unit tier. Its only gain over B2 is
a trailing or a leading scroller becoming a forward step: no host's
finding (design 5).

WHY NOT A1 AND A2. Both are host attributes: each host must remember, and
the next scroller a host mounts is trapped again (two are known today:
design 5). A1 also takes the platform's affordance away (the list's keys
scroll nothing) and keeps a residue (focus on the list by hand or by a
click on a row gap, then Tab: OUT, the footer skipped, since a `-1` child
leaves). A2 makes a list that fits a stop too: a ring on a list that
cannot scroll, measured. Both stay LAWFUL under the ruling: an explicit
`tabindex` keeps the author's word, and the engine reads it as today.

WHY K5 AND THE LANDING COUNT CONTROLS ALONE. Every host's entry is
pinned where its own spec put it; eleven menu hosts (nineteen mounts) keep
their roving on their own roots, never measured from a scroller; the landing is
promised as "the first tabbable control after the trigger" and reads so
in every cell (here `user-chip`, at 390 `report-back-btn`). The edges are
read among the controls too, as before: a scroller that TRAILS the last
control is not reached by Tab from it, and one that LEADS the first is
not reached by Shift+Tab from it (measured under B2 on the switcher with
its footer hidden: filter, OUT, as the tip; on the named card, Shift+Tab
from Edit expression closes to the bar's input, as the tip). The step
exists where focus is on it; the clause adds no stop of its own. A host
that wants its scroller entered first, or walked onto from its last
control, gives it `tabindex="0"`.

THE STEP's KEYS ARE THE PLATFORM's. Arrows, Page and Space scroll it;
Enter picks nothing (measured: the URL stands, the panel open). Binding
the combobox's keys to the list is not taken: the cursor already scrolls
the active row into view, and a second set of keys on one list is a new
interaction no finding asks for.

THE RING. The step wears base.css's global `:focus-visible` ring and
nothing of its own (L14): measured whole inside the panel, both themes.
No token, no rule and no host change.

## 4. Pins and the mutants that red them

| # | Tier | The pin | Red (the mutant) |
|---|---|---|---|
| 1 | journey, the report trail at 1440, both themes; and at 390 with touch where the list overflows too (the overflow read before the walk: `scrollHeight > clientHeight`) | All runs: Tab from the filter rests on the list, the panel open; the next on the scope toggle, the next on Load more where a next page exists, the next closes on the control after the trigger | the step rule dropped: the panel closes at the list |
| 2 | journey, the same cells | from the scope toggle, Shift+Tab rests on the list (open), the next on the filter, the next closes on the trigger; Escape from the list returns to the trigger | the step rule dropped: the second Shift+Tab closes the panel |
| 3 | unit, `TorPopover.spec.ts`, the contract's fixture: an input, a planted scroller (inline `overflow-y: auto`, stubbed `scrollHeight` and `clientHeight`), two buttons; the keydown dispatched ON the scroller | Tab on it not intercepted, the layer open; Shift+Tab on it not intercepted; Tab from the first button not intercepted; Tab from the second closes and lands after the trigger | the step rule dropped: Tab on the scroller closes with both buttons unreached |
| 4 | unit, the same fixture with no button after the scroller, then none before | Tab on it closes and lands after the trigger (K3); Shift+Tab on it, with the input before, not intercepted; with nothing before, closes on the trigger (K4) | the step made to continue always (the edge never fires: the first and third cells red) |
| 5 | unit, `tabindex="-1"` on the scroller; a fitting one (equal scroll and client); a roving menu's item; `tabindex="0"` | the first three leave as a child that is no control; the last is a control (focusable, Tab not intercepted) | the `tabindex` clause dropped (the -1 cell red); the overflow clause dropped (the fitting cell red); any focused child made a step (the menu cell red) |
| 6 | unit, a planted scroller BEFORE the first control; one AFTER the trigger outside the panel | K5 enters at the first control; the landing after the trigger is the first control, the outside scroller skipped | the step rule applied to the entry or the landing: red |
| 7 | journey, the grouping picker on the Test runs list | the walk rests on its controls alone (search, gallery row, group rows, options), never on a scroller, and leaves on the control after the trigger | none (a guard: the oracle host measured clear) |
| 8 | the UI pairs (design 8) | the ring on the list in both themes at 1440 and at 390, whole inside the panel; the cursor unmoved after arrows on the list | none (evidence) |

A9: the mutants run on the shared caches and are logged, each restored.
A4: the mechanics are the implementer's; six hazards to honour. (1) The
unit tier dispatches the keydown ON the planted scroller: the engine
reads `e.target`, and jsdom cannot focus a `tabindex`-less element, so
the event's target IS the platform's simulated action; never a real
`focus()` there. (2) jsdom computes no layout: the scroll geometry is
stubbed on the element, the overflow declared inline (measured: jsdom's
`getComputedStyle` reads it). (3) Pin 4's distinguishing read is
Shift+Tab and the layer's state, not the landing: under the tip a Tab on
a trailing scroller lands on the same control. (4) The journey states its
world by stable facts: the overflow before the walk, and whether a next
page exists (the demo seed holds fewer than 50 testruns: the Load more
leg reads the toggle as the last control and says so). (5) A journey
cell that filters the list must do so with a query the seeded rows match
(the battery's seed grows; a query matching nothing removes the list and
the cell asserts nothing). (6) Every read settles after Vue's flush and
the exit fade (350 ms), as the re-confirmation's cells do.

## 5. Found on the way, flagged to the master, NOT absorbed

(a) THE NAMED CARD CANNOT BE WALKED BY KEYBOARD (P1, since
`fix-run-view-filter-card-clipped`). Its landing on open is the host's
wrapper `div.torf-pop.named[tabindex="-1"]`; Tab AND Shift+Tab from it
close the card (K3's and K4's non-tabbable-child arm), so its seven
controls (Edit expression, Rename, the three scope buttons, an icon
button, Remove) are reached by pointer alone. Measured on the tip and
under B2 (probe 7). The fix is the host's: land on the engine's panel
or on the first control. A change of its own. (b) THE SAME ARM,
GENERALLY: a host that lands focus on a
`tabindex="-1"` wrapper inside a panel cannot Tab forward from it. (c)
`ResultDefectLinks.vue`'s `.rdl-cands` (a `listbox` kind on the tip, a
`dialog` once `fix-listbox-hosts-kind` lands; `li[role=option]` rows
whose Attach buttons are `tabindex="-1"`; nothing after the list):
by reading a platform stop when it overflows, with the backward face only
(Shift+Tab from the list closes instead of returning to the field); under
this ruling it is a step. Unmeasured (no candidate list on the seed).
(d) `FacetMenu.vue`'s `.fm-menu` when every checkbox is disabled and no
clear button shows: by reading a stop; under this ruling a step.
(e) A PANEL WHOSE ONLY STOP IS A SCROLLER (a passive text block, no
control): K5 enters the panel and Tab closes it; the scroller is never
reached. None exists today; a host that mounts one gives it
`tabindex="0"`. (f) THE GROUPING LEVELS' `+` TRIGGER does not open on
ArrowDown (three traces: `TorGroupLevels.vue` binds the slot props
alone; the picker's default trigger binds `pin()`). (g) The model (B1)
as the fuller engine, if a trailing scroller must ever become a forward
step: it needs the capability probe of design 3.

## 6. Not taken (with the why)

- **A1 and A2, the host attributes.** Design 3: per host, blind to the
next scroller, each with a measured cost.
- **B1, the model.** Design 3: exact only with a capability probe, for a
gain no finding asks.
- **A dev warning on a panel that holds a `tabindex`-less scroller** (the
merged-listener precedent). It sees a defect without repairing it; here
the engine can be right unconditionally.
- **A `tabindex="-1"` on `.rs-list` beside the engine fix** (the list
never a step in the switcher). Not taken here: whether the combobox's
list should be a rest the platform's own keys scroll is a product ruling
on the switcher, the master's and not the engine's law; under this
ruling the attribute is one line if the master so rules.

## 7. Zones, docs and the landing order

FOUR ZONES. Z1 `web/src/components/ui/TorPopover.vue` (the step reader,
its use in `onPanelKeydown`, the header's K3 and K4 wording: the child
that is no tabbable control splits in two, a roving menu's item that
leaves and a scroller the platform focused, a step). Z2
`web/tests/ui/TorPopover.spec.ts` (pins 3 to 6 in the TAB CONTRACT
describe). Z3 `web/tests/journey/` (pins 1, 2 and 7, a file of
the implementer's choosing). Z4 `web/styleguide/TorPopover.md` (the K3
and K4 rows, one paragraph on the platform's step). NOT TOUCHED: every
host (`RunSwitcher.vue`, `TorGroupByPicker.vue`, `TorFilter.vue`, the
rest), `layers.ts`, `base.css`, `tokens.css`, `brand.css`,
`web/tests/designLaw/*` (the ratchet's lists stay empty), the styleguide
section and its baselines (no pixel moves: the ring is the global rule's).
DOCS: `TorPopover.md`'s two rows move with the change (rule 5); no other
line is falsified. THE ORDER: `fix-listbox-hosts-kind` is AHEAD of this
change (its spec landed at `d88514e5`, approved in round 2 at
`cef7bf80`, its implementation opened at `33a46e09`) and shares two
files with it: its MODIFIED block adds one sentence to THIS requirement
(after the clause list) and its Z6 edits `TorPopover.md`'s `kind` row.
Both blocks are pure additions to the main spec's block as it reads at
`193ccef6` and at `279d27fc` (the same bytes, verified by digest), so
the landing order is that change first: this block is re-cut on the
main spec with its sentence (this paragraph and scenarios after it) and
this change's two rows follow its `kind` row (tasks 7.2). Its zones edit
no line of `TorPopover.vue` and leave `TorPopover.spec.ts` unedited.

## 8. The review tiers

The spec review: opus, round 1 (A6; re-check rounds on sonnet). The code
review: sonnet, a fresh context (product code: the engine), by mutation
(A9). The UI review: opus (rule 2's tier for UX), in parallel on one
commit (A10), on a live testrun with the lane's own server and a list
that overflows: the forward and backward walks at 1440 in both themes and
at 390 with touch, the ring on the list (the two shots of design 1 as the
pair), Escape and Enter on the list, the picker's walk once.

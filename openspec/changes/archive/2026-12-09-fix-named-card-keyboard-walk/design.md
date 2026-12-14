# Design: fix-named-card-keyboard-walk

Basis: the master's brief of 2026-12-09 ("A REGRESSION (P1) OF THE
CHANGE LANDED THIS MORNING ... the filter bar's NAMED CARD cannot be
walked by keyboard ... Measure first: where focus lands on open, where
Tab and Shift+Tab go from there, on the tip before the morning's landing
(`80ab482f^`) and now. Fix in the filter's zone unless the engine must
move: say which. State the pins and their mutants, and the kin hosts by
reading only"), the master's note of the same day (`.named-rsql` is a
LEADING scroller: rule which landing reaches it; TorFilter's own
`onPanelKeydown` rides the wrapper), against HEAD `46a92390`. THE
RECORD: `fix-switcher-overflow-tab-trap`'s design, section 5, (a) and
(b). THE CODE: `web/src/components/filter/TorFilter.vue` (`openNamedCard`,
`landFocus`, `showPanel`, `onPopUpdate`, `returnFocusFromPanel`,
`onPanelKeydown`, `onBarKeydown`, `onBarTab`, `barTabbables`,
`TorFilterHost`, the named card's template: its wrapper `tabindex="-1"`
and `.named-rsql`); `web/src/components/ui/TorPopover.vue` (`openNow`,
`onPanelKeydown`, `focusPanelStart`, `tabbablesIn`, `isTabbable`);
`web/tests/torFilter.spec.ts` (`mountCard`, `openKind`, the landing
cell). THE LAWS: design-system "The popover keyboard contract" (K2 to
K5); web-ui-query-builder "One filter component, every surface";
`web/styleguide/TorPopover.md`; the HTML Standard's focusable areas and
the platform's keyboard-focusable scrollers, as the sibling design
cites them (Chromium since 132 and Firefox make one a stop; Safari
none).

THE MEASURE (the skill's rules, on a clone). `~/.tmp-ci/nck-spec`,
branch `nck-spec`. TWO TREES built through the devtool (`./devtool web
build`: the frozen install, `vue-tsc -b` and `vite build`, the embed,
the Go build; through the compile slot): `649793b3` (`80ab482f^`, THE
TREE BEFORE) and `46a92390` (NOW); each `serve --insecure` on
127.0.0.1:8943 with a fresh sqlite database and its own fs store, the
demo seed through the public API, and two saved filters made through
the API: "nck short" (`status==failed`) and "nck long expression" (287
characters: twenty-four `branch==bNN` terms in two AND chains). The
brief's port 8923 was held by another lane's Vite server (its pid and
cwd read: not this lane's, left alone); 8943 was taken. THE BROWSER:
the repository's engine, Playwright 1.64.1's Chromium 156.0.8078.4
(HeadlessChrome), the only engine installed here. The page:
`/projects/demo/testruns?saved=<id>` (the named token in the bar); the
card opened by Enter on the token. THE CANDIDATES were emulated in the
page on NOW, no product file edited: focus moved by script (the first
control; the engine's panel), `tabindex` set by script, the taken rule
by a keydown listener on the wrapper itself (where the component's own
handler runs) and the sibling's step by a capture listener on the
block, each stopping a forward Tab before the engine's panel reads it.
Probes, outputs and shots: `~/.tmp-ci/nck-spec-tmp/` (`probe/`,
`probe{1..7}-*.out`, `shots/`). The server is stopped, the port free.

## 1. The defect, measured on both trees

| | THE TREE BEFORE (`649793b3`) | NOW (`46a92390`) |
|---|---|---|
| The card | the component's own: absolute in the root | the engine's panel (`dialog`, named by the filter) holding the wrapper |
| The landing (Enter on the token) | the wrapper `div.torf-pop.named[tabindex=-1]`, the house ring painted (`outline: solid 1px`, offset 2 px) | the same wrapper, the panel's child, the same ring |
| Tab from the landing | SHORT: Edit expression. LONG: the expression block first (a stop of the platform), then Edit expression; then Rename, the three scope buttons, the checkbox, Remove from query, then ON through the page (the grouping add trigger, "Clear the filter", the body, the skip link) with THE CARD STILL OPEN | THE CARD CLOSES; focus on the grouping picker's add trigger (the first tabbable after the root) |
| Shift+Tab from the landing | the bar's actions (help, expand, save), the card still open | THE CARD CLOSES; the input, the overlay open |
| Escape from the landing, from Edit | the card closes; the input; the overlay open | the same |
| A pointer open | the wrapper (no ring: a pointer) | the same |
| A click on the card's words, then Tab | the wrapper, then the walk above | the wrapper, then THE CARD CLOSES |
| The expand shortcut on the landing | the expand dialog opens | the same |

THE ENGINE's OWN ENTRY (Tab from the bar's last tabbable, the help
action, with the card open): Edit expression, the card open, on NOW.
No keyboard path reaches the bar with the card open (every Tab and
Shift+Tab from the landing closes it), so by keyboard alone none of
the seven controls is reached on NOW; on the tree before every one was.

THE EXPRESSION BLOCK (`.named-rsql`, `max-height: 72px; overflow:
auto`). BEFORE: one line, 2312 wide in 332 (a sideways stop: ArrowRight
0 to 40, ArrowDown nothing). NOW at 1440: it wraps, 153 in 70
(ArrowDown 0 to 33-36 under the candidates that reach it, 36 under the
taken rule); the short expression reads 36 in 36; at 390 the short one
314 in 314. The block carries no `tabindex`.

## 2. The cause: a landing the engine reads as a menu's item

BEFORE, the card was the component's own and no Tab law touched it: the
landing walked by the browser's own order and nothing closed the card
on Tab (free, and sticky: it stayed open through the page).

THE MORNING's LANDING (lawful) put the card under the engine, whose K3
and K4 close at the ends, and kept "the three landings" as its own law:
the named card's by `landFocus(() => contentEl.value)` ("THE LANDING
outlives the engine's K2"), the wrapper. The engine's `onPanelKeydown`
lists the panel's tabbable controls (`tabbablesIn`), finds the wrapper
at -1 and reads it as "a non-tabbable child: a roving menu's item" (the
ARIA menu pattern, Tab leaves): Tab runs K3 (close, land after the
trigger), Shift+Tab runs K4 (close, the trigger; the root takes no
focus, so the component's return lands the input). The wrapper is no
menu's item: it is a dialog's content, holding seven controls.

THE ARCHIVED CHANGE's CELLS never walked from the landing: its unit pin
5 reads where focus lands (green on both trees: the landing is right),
and its journey and its UI review walk "Tab out of the end, Shift+Tab
out of the start" on the picker, whose landing is its search (a
control). The named card's landing is in no cell.

THE WRAPPER's `tabindex="-1"` makes it click-focusable as well (measured:
a click on the card's name or scope words focuses it), so the
pointer-then-keyboard path is trapped by the same arm.

## 3. The ruling: the named card is no menu

TAKEN: THE CARD's OWN STEP, in the filter's zone. While the named card
is open on a page surface, a forward Tab whose target lies in the card
and is not one of the card's tabbable controls (the landing itself; the
expression block where the platform makes it a stop) is THE BROWSER's OWN WALK: the component keeps
that keydown from reaching the engine's panel, in the wrapper's own
keydown binding (`onPanelKeydown`, where the expand shortcut already
rides: the master's note), the technique the archived change used for
the bar's guard (`onBarTab`). The key is neither prevented nor handled:
the browser walks from the wrapper to its first stop, the block or Edit
expression. Everything else stays the engine's: Shift+Tab from the
landing and from any such part (K4: the card closes, the input, the
overlay open), Tab from the last control (K3: closes, lands after the
root), Escape, the close paths, K5's entry (the first control).

### 3.1 The candidates, measured on NOW

OUT is "the card closed"; a forward OUT lands on the grouping picker's
add trigger.

| Candidate | Short, forward | Long, forward | The landing's ring | The shortcut on the landing | A click on the words, Tab |
|---|---|---|---|---|---|
| NOW | OUT at once | OUT at once | painted | opens | OUT |
| C1 the first control | Edit, Rename, the scope buttons, the checkbox, Remove, OUT | the same: THE BLOCK NEVER REACHED | painted (on Edit) | opens | OUT (the wrapper stays click-focusable) |
| C1 with `tabindex="0"` on the block | as C1 | as C1 forward; Shift+Tab from Edit rests on the block (ArrowDown scrolls), then the input; with the SHORT expression a stop that scrolls nothing (36 in 36) | | | |
| C2 the engine's panel | Edit, ..., Remove, OUT | the block, then OUT (today's engine); under the sibling's step: the block, Edit, ..., OUT | NONE (`outline: none`) | OPENS NOTHING | OUT unless the wrapper loses its `tabindex` |
| C3 the card's own step (TAKEN) | Edit, Rename, personal, group, project, the checkbox, Remove, OUT | the block (ArrowDown 0 to 36), Edit, Rename, the scope buttons, the checkbox, Remove, OUT | painted | opens | walks (the block, Edit) |

Under C2 and C3 Shift+Tab from the landing and from Edit closed the
card onto the input, and Escape likewise (under C1 the landing IS Edit
expression). Under C3 Shift+Tab ON the block closes the card onto the input too
(K4's outcome, as from the first control); at 390 with a fine pointer
the short expression's walk reads as at 1440.

### 3.2 The leading block: ruled reached from the landing

The block leads the card's controls, so the sibling's step cannot reach
it (its edges are read among the controls: design 3 there) and a
landing on the first control never rests on it: the long expression
could not be scrolled by keyboard (WCAG 2.1.1), where the tree before
reached it. Under C3 the landing is the card and the browser's own Tab
rests on the block where the platform makes it one (measured here in
Chromium alone, the only engine installed; the sibling's citations add
Firefox and exclude Safari, where the walk goes straight to Edit
expression and no scroller scrolls by keyboard): measured, ArrowDown
scrolls.
`tabindex="0"` on the block is not taken: it is a stop when the
expression fits too (a ring on a block that scrolls nothing, measured),
it is reached backward only (from Edit), and K5's entry would land on
it instead of Edit expression.

### 3.3 Why the filter's zone, and the engine does not move

- THE ENGINE's CONTRACT IS WHOLE. K3's arm is the ARIA menu pattern and
  serves the roving hosts (WidgetRenderer's `menuitemradio` items,
  `tabindex="-1"` leaves; the sibling's design counts eleven menu
  hosts). By the sweep of the hosts' own script (design 5), TorFilter's
  named wrapper is the only landing on a `tabindex="-1"` element that
  HOLDS tabbable controls. An arm split in the engine ("a non-tabbable
  child that holds tabbables walks") re-rules every menu host for one
  host's landing, and is a third edit of `TorPopover.vue` beside the
  two changes in flight on it.
- C2, THE ENGINE's OWN K2 LANDING, was measured: it reaches the block
  with no rule of the component's, and costs four things the tree
  before had. The ring: the panel's own `outline: none` outranks the
  global `:focus-visible` rule, so the landing paints nothing
  (`shots/now-c2-panel-{light,dark}-1440.png` against
  `shots/now-landing-{light,dark}-1440.png`). The shortcut: the
  component's handler rides the wrapper and never sees a keydown on the
  panel (measured: nothing opens). The click on the words: trapped
  unless the wrapper loses its `tabindex` on a page surface. The order:
  on an overflowing block the walk depends on the sibling's step having
  landed (measured: OUT at the block under today's engine). A ring
  needs an engine style rule: the engine would move for a host.
- C3 IS ONE RULE in one file of the filter's zone, keeps the tree
  before's ring, shortcut and walk, and depends on no order.

### 3.4 What stays

The landing (`landFocus` on the wrapper: the archived pin 5 stays
green), the wrapper's `tabindex="-1"`, the ring, the shortcut, the
inline variant (no engine: its landing and walk are the browser's
already; the rule does nothing there), K5's entry, K3 at the last
control, K4, Escape, the close and switch paths. No token, no CSS, no
grammar, no wire.

### 3.5 The order

`fix-filter-picker-empty-listbox` (ahead: spec approved, in implementation) MODIFIES the same requirement block and edits
`web/tests/torFilter.spec.ts` (its P3 describe). This change LANDS AFTER
it: its block is re-cut at the landing from the main spec as that archive
leaves it (the law inserted after the landings sentence's "field);", the
four scenarios appended after the block's last scenario), and its Z2
edits begin only once that change has landed (rule 3).
`fix-switcher-overflow-tab-trap` shares no file (the engine, its spec
cell, its journey file, its chapter); the rule composes with its step in
either order: under C3 the block's Tab never reaches the engine.

## 4. Pins and the mutants that red them

| # | Tier | The pin | Red (the mutant) |
|---|---|---|---|
| 1 | journey, the Test runs list at 1440 with a fine pointer, the LONG expression (the token present and the block's overflow read before the walk: `scrollHeight` greater than `clientHeight`) | Enter on the token lands on the wrapper, the ring painted (computed `outline-style` not `none`); Tab rests on the expression block, the card open; ArrowDown moves its `scrollTop`; the next Tab on Edit expression; then Rename, each scope button that is not disabled, the checkbox, Remove from query; the next Tab closes the card and lands on the first tabbable after the root (read: outside the root and every layer) | THE TIP and NOW: the first Tab closes the card; the rule dropped: the same; the rule covering the landing alone: the second Tab closes at the block |
| 2 | journey, the same cells, the SHORT expression (the block read fitting) | the first Tab rests on Edit expression; the walk as pin 1 | `tabindex="0"` on the block (design 3.2's rejected candidate): the first Tab rests on the fitting block |
| 3 | journey, both expressions | Shift+Tab from the landing closes the card, the input focused, the overlay open; Escape from the landing likewise | the rule stretched to Shift+Tab: focus lands on the page element before the card's layer (K6 closes the card there), not the input |
| 4 | journey, the long expression | a click on the card's words focuses the wrapper; Tab walks as from the landing | the rule dropped: OUT |
| 5 | unit, `torFilter.spec.ts`, beside the landing cell | a Tab keydown dispatched on the wrapper and on the block: neither `defaultPrevented`, neither reaching the engine's panel (a listener on the panel hears none), the card up after the fade's span, one layer; Shift+Tab on the wrapper, Tab on Remove from query and Tab on the picker's content wrapper each reach the panel and close their card | the rule dropped (the first two cells red); stretched to Shift+Tab (the third); stretched to the controls (the fourth); stretched to every panel (the fifth) |
| 6 | journey and unit (the archived pins 5 and 8 kept, the named card added) | a keyboard open lands on the wrapper with the ring painted; Ctrl+Shift+F dispatched on the landing opens the expand dialog | the landing moved off the wrapper: both red (C2's measured costs) |
| 7 | journey, 390 with a fine pointer, the SHORT expression (the long one's token sits behind the bar's `+N` chip there: design 6a) | the walk of pin 2 | the rule dropped: the first Tab closes the card |
| 8 | the UI pairs (design 9) | the landing's ring in both themes at 1440 and at 390: the tree before's look, kept (`shots/now-landing-*` are the BEFORE) | none (evidence) |

A9: the mutants run on the shared caches and are logged, each restored.
A4: the mechanics are the implementer's; ten hazards to honour. (1)
jsdom lays nothing out and walks no Tab: the unit tier dispatches the
keydown ON the element (the engine reads `e.target`) and reads REACH (a
listener on the engine's panel), `defaultPrevented`, and the card after
the fade; never a focus move. (2) The reach listener is added after the
engine's own, on the same element: it hears the event only when nothing
below stopped it. (3) The journey makes its own saved filters through
the public API (the battery's seed holds none) and states its world by
facts read before each walk: the token present in the bar, the block's
overflow or fit. (4) The long expression keeps its token VISIBLE at the
width used: few terms and long text (twenty-four terms hid the named
token behind the `+N` chip at 390, measured: no token in the DOM). (5)
The first tabbable after the root is read as a fact, never hand-typed
(at 1440 it is the grouping picker's add trigger today). (6) Every read
settles after Vue's flush and the exit fade (350 ms). (7) The ring is
read after a KEYBOARD open: a pointer open focuses the same wrapper
without `:focus-visible` (measured). (8) The rule names the card's
tabbables by the component's own reader (`barTabbables`' selector), and
a disabled scope button is no tabbable of the card: the platform skips
it, and the pin says "each scope button that is not disabled". (9) The
rule reads `popKind` and is bound where `pickersInline` already
branches: inline, no engine, nothing to keep a key from. (10) The rule
stops propagation alone: the key is never `preventDefault`ed there (the
browser's Tab is the walk), and the shortcut handler runs on as before.

## 5. The kin hosts, by reading only

- `ResultDefectLinks.vue`' CANDIDATE LIST (the sibling's (c)): the
  picker is `kind="listbox"`; its landing is its search (a combobox
  input: `filterEl.value?.focus()` on open), a control. `.rdl-cands`
  (`max-height: 220px; overflow-y: auto`) holds `li[role=option]` rows
  whose Attach buttons are `tabindex="-1"`: by reading a platform stop
  when it overflows, under the sibling's step. It lands on no wrapper:
  NOT this change's, and this change's zones touch it not.
- `FacetMenu.vue`'s ALL-DISABLED MENU (the sibling's (d)): `kind="dialog"`;
  its landing is the first checkbox (`querySelector('input')?.focus()`),
  a control; with every checkbox disabled that call focuses nothing and
  focus stays on the engine's panel, where K2 put it: Tab from a panel
  holding no tabbable closes by the contract. `.fm-menu` (`max-height:
  280px; overflow-y: auto`) is a stop by reading only where it
  overflows. NOT this change's.
- THE SWEEP of the files that mount TorPopover (30 by the tag,
  TorFilter through `TorFilterHost`; their own script, not their
  content children): the landings by
  script are a search or filter input (the quick chips, the grouping
  picker, the milestone combobox, the history key picker, the run
  switcher, the sidebar's label input, the facet menu), a tab or a row
  (the dashboard tabs, the registry and defect rows, the table's rows),
  a roving leaf (WidgetRenderer's items; the report view's menu lands on
  `button.menu-item` elements: tabbable), or none of their own (the
  engine's panel). One lands on a `tabindex="-1"` wrapper that holds
  tabbable controls: TorFilter's named card.

## 6. Found on the way, flagged to the master, NOT absorbed

(a) AT 390 THE LONG EXPRESSION's NAMED TOKEN sits behind the bar's `+N`
chip (measured: no `filter-named-token` in the DOM with twenty-four
terms): the card cannot be opened from the token at that width, before
and now. (b) THE ENGINE's PANEL PAINTS NO RING when keyboard-focused
(its own `outline: none`): every host without a landing of its own lands
ringless (measured under C2): a design-system question, the master's.
(c) THE ENGINE's TWO ENTRIES DIFFER: K2 lands on the panel, K5's entry
on its first control: a note for the sibling's review, no finding. (d)
The expression block scrolled SIDEWAYS before the morning's landing (one
line, 2312 in 332) and wraps since (153 in 70): an improvement nobody
claimed; recorded. (e) The long expression's token wore `edited` in
every shot though the page's filter is the saved filter's own text (the
short one did not): seen, not followed.

## 7. Not taken (with the why)

- **C1, the landing on the first control.** The leading block is never
  reached (design 3.2): the tree before reached it.
- **`tabindex="0"` on the block.** A stop when the expression fits,
  reached backward only, K5's entry moved (design 3.2).
- **C2, the landing on the engine's panel.** Four measured costs and an
  order, against one rule (design 3.3).
- **An arm split in the engine.** One host's landing against every menu
  host's contract, a third edit of the engine file (design 3.3).
- **The wrapper's `tabindex` dropped on a page surface.** The landing
  needs it (`landFocus`), and the click on the words is covered by the
  rule.
- **The rule for every panel of the component.** Measured on the named
  card alone; by reading the other three land on a control or the
  engine's panel. The day one lands on a non-control, this rule is its
  template.

## 8. Zones, docs and the landing order

FOUR ZONES. Z1 `web/src/components/filter/TorFilter.vue` (the named
card's step in `onPanelKeydown`: its condition and comment; nothing
else). Z2 `web/tests/torFilter.spec.ts` (pins 5 and 6's unit cells,
beside the landing cell). Z3 `web/tests/journey/named-card-keyboard-
walk.e2e.ts` (pins 1 to 4, 6 and 7: new). Z4 the spec block
(`openspec/specs/web-ui-query-builder/spec.md`: this change's MODIFIED
block at the landing). NOT TOUCHED: `TorPopover.vue`,
`TorPopover.spec.ts`, `layers.ts`, `base.css`, `tokens.css`,
`TorFilterPicker.vue`, `TorFilterValueStep.vue`, `web/styleguide/*`,
`web/STYLEGUIDE.md` (no line of it names the named card's keys: nothing
falsified), `web/tests/designLaw/*` (the ratchet's lists stay empty),
the styleguide section and its baselines (no pixel moves: the ring is
the wrapper's own, already painted). DOCS: the block is the doc (rule
5). WEB SURFACES for the landing's gates (the token lint and the LAW
specs by file): the Test runs list's filter bar, its named card. THE
ORDER: after fix-filter-picker-empty-listbox (design 3.5): the block
re-cut, Z2 after its landing.

## 9. The review tiers

The spec review: opus, round 1 (A6; re-check rounds on sonnet). The code
review: sonnet, a fresh context (product code: a component's keydown),
by mutation (A9). The UI review: opus (rule 2's tier for UX), in
parallel on one commit (A10), on a live server with a long and a short
saved filter: the walk from the landing at 1440 in both themes (Tab on
the block, ArrowDown, Edit expression to Remove from query, out) and at
390 with a fine pointer; Shift+Tab and Escape from the landing; a click
on the words then Tab; the shortcut on the landing; the landing's ring
(the two shots of THE MEASURE as the BEFORE pair, the same look after).

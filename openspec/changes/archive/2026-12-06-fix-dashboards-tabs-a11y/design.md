# Design: fix-dashboards-tabs-a11y

## 0. The words, and the three rulings

THE OWNER'S STANDING WORDS (verbatim): "I still see many issues."

The defect and its reproduction are the proposal's ("Why") and
`evidence.md`. The rulings, carried as this change's law:

- **R1, the tablist owns tabs only.** The strip row `.dtabs` carries
  `data-testid="dashboard-tabs"` and NO role. Inside it the scroller
  (`.dtabs-list`, a `div`: `flex: 1`, `min-width: 0`, the overflow and
  the narrow scroll-fades, `ref="listEl"`) holds the tablist and the ⋯;
  the right cluster (`.right`: ⟳, ⛶, More, Edit) stays the scroller's
  sibling, outside any tablist, as the DOM already has it.
- **R2, the ⋯ stays on the active tab, outside the tablist.** The
  tablist is `display: contents`, so its tabs are flex items of the
  scroller; the ⋯ is the tablist's NEXT SIBLING, a flex item too,
  placed after the active tab by `order`. Every box is identical to
  the tip's (measured, design 2). One ruled visual delta: the active
  underline ends at the tab's right edge.
- **R3, the compact More trigger's name holds its visible text.** The
  label opens with the visible "More N".

What binds and does not move (DESIGN.md "The tabs law", the spec's
requirevement): the collapse law, the More popover, the roving tabindex
and the keys, the Alt+arrow and drag reorder, the context menu
vocabulary, the right cluster, the compact chips strip.

## 1. The mechanism, by symbol

All in `DashboardTabs.vue` unless named. The axe functions are axe-core
4.14.1's (`web/node_modules/.pnpm/axe-core@4.14.1`, the bundle's names).

**The tablist owns nothing it may own (`aria-required-children`).**
`ariaRequiredChildrenEvaluate` takes the owned children through
`getOwnedRoles`: `getOwnedVirtual` yields the DOM children, and a child
is flattened only when `getRole(vNode, { noPresentational: true })` is
null AND it carries no global ARIA attribute AND is not focusable. The
`ul.dtabs-list` has the implicit role `list`, so it is never flattened
and is unallowed; `.right` (a role-less `div`) IS flattened, and its
children surface one by one: the ⟳ button (`aria-haspopup`), the ⛶
button (`aria-label`), the More trigger (focusable), Edit. Hence
"ul, button[aria-haspopup], button[aria-label], button". The tabs sit
UNDER the `ul` and are never visited.

**The tabs have no tablist above them (`aria-required-parent`).**
`ariaRequiredParentEvaluate` calls `getMissingContext`, which walks up
from the tab's parent through `getRole(vNode, { noPresentational: true })`:
the `li[role=presentation]` is skipped, the `ul` answers `list`, which is
not in `tab`'s required context, so `[tablist]` is reported missing. The
strip row's `role=tablist` is two role-bearing steps too far away.

**The list has no list items (`list`).** The rule selects `ul, ol`
through `no-role-matches` (no explicit role); `onlyListitemsEvaluate`
reads each child's role: the `li`s are `presentation`, not `listitem`,
so `atLeastOneListitem` never turns true and the children are reported:
"[role=presentation]".

**The hidden fourth.** Move `role=tablist` onto the `ul` and nothing
else: the `li`s flatten (presentation, no attribute, not focusable) and
their children are visited: the tab, AND the active tab's ⋯
(`button.dtab-menu`, `aria-label="Actions for …"`), unallowed. The live
simulation A reports exactly that (`button[aria-label]`). Any fix that
leaves the ⋯ under the tablist fails the gate; any fix that moves the
⋯ off the active tab breaks the tabs law ("the ⋯ on the active tab").

**The compact trigger (`label-content-name-mismatch`, 390).** The check
requires the accessible name to contain the visible text ("more 1" on
the demo); the label "Open more dashboard tools (boards, auto-refresh,
fullscreen)" does not. The wide trigger has no `aria-label` and its name
IS its content, so it passes.

## 2. The structure, before and after

```
BEFORE (wide + narrow, the tip)                  AFTER (ruled)
div.dtabs role=tablist aria-label  #dashboard-tabs   div.dtabs  #dashboard-tabs   (no role)
  ul.dtabs-list                                      div.dtabs-list                    (the scroller: div)
    li.dtab-slot role=presentation                     ul.dtabs-tablist role=tablist aria-label="Project dashboards"
      a role=tab                                         li.dtab-slot role=presentation  (order: 2i)
      button.dtab-menu  (the active tab's ⋯)               a role=tab
    …                                                  button.dtab-menu  (order: 2·i(active)+1; sibling of the tablist)
  div.right  (⟳ ⛶ More Edit)                        div.right  (⟳ ⛶ More Edit)
```

- The scroller keeps every rule of `.dtabs-list` (the gap of 4 px, the
  `overflow: hidden`, the narrow `.scroll` with its masks and
  `data-scroll`); only its element changes, `ul` to `div`. The tablist
  is the APG's anchor-tabs shape (`ul[role=tablist] > li[role=presentation]
> a[role=tab]`, WAI-ARIA Authoring Practices, "Tabs"), `display:
  contents` so the `li`s are the scroller's flex items with the same
  gap and the same `flex: none` slots.
- The ⋯ (`v-if` the active tab and a board route, as today) renders
  once, after the tablist, with `order: 2·i(active)+1` against the
  slots' `order: 2i`, and `margin-left: -3px`: a flex item, it would
  sit the gap (4 px) after the tab; today it sits 1 px after it inside
  the slot, and the compensation keeps that box (measured: the tab at
  x 244, the ⋯ at x 425, before and after). DOM order of the tabs is
  unchanged, so `tabAnchors`, `targetIndexAt`, `focusTabId` and
  `scrollActiveIntoView` read the same list; the ⋯ follows every tab in
  DOM order, which is where the active tab's ⋯ sat in the tab sequence
  anyway (the roving stop IS the active tab).
- The slot keeps `position: relative`, the `active`, `default` and
  `drop-before` classes and the drag transform's anchor: `.dtab-slot`
  pins stay. THE RULED DELTA: the underline is the anchor's `::after`
  (left 0, right 0) inside the slot's box, and the box no longer holds
  the ⋯, so the 2 px bar ends at the tab's right edge instead of 25 px
  further, under the ⋯. Kept: the ⋯ is a separate control outside the
  tablist, and the law's "FULL underline" is the tab's own width; the
  extension was an accident of the box, never a ruling.
- The strip row's `role` and `aria-label` move to the tablist; the
  `data-testid="dashboard-tabs"` stays on the row (the suites read it:
  "one Edit, in the strip" wants Edit INSIDE it; the journey's
  visibility check needs a box; the strip-stays-mounted pin needs the
  same element across routes).
- R3: the compact trigger's `aria-label` is `More N: open the dashboard
  tools (boards, auto-refresh, fullscreen)` closed and `More N: close
  the dashboard tools` open (sentence case, no em dash; N the total
  boards, as the visible count).

Rejected, with the why: (a) `role=tablist` on the `ul` alone: the ⋯
surfaces (simulation A); (b) the ⋯ relocated to the right cluster: a
design-law change ("the ⋯ on the active tab") and a ⋮ beside "More";
(c) the ⋯ absolutely positioned onto the active tab from JavaScript: a
layout coupling with a frame of misplacement, where CSS `order` has
none; (d) `aria-owns` re-parenting the tabs: a last resort that
reorders the a11y tree against the DOM.

## 3. The pins and their mutants

What the tests pin (the mechanics are the implementer's, A4). Every
mutant is run on a scratch copy and is RED where the table says.

| # | The pin | Mutant | Red on |
|---|---|---|---|
| P1 | The tablist owns tabs only (wide mount): the element with `role=tablist` lies INSIDE `[data-testid=dashboard-tabs]`, is not the strip row, and every element under it is a tab or a `role=presentation` wrapper whose only element child is a tab; no `button` lies under it; `.right`, `dashboard-more-trigger`, `board-refresh`, `board-fullscreen` and `dashboard-edit` lie outside it | the role and label moved back onto the strip row | P1, P2 |
| | | the ⋯ rendered inside its slot (under the tablist) | P1 (a button under the tablist) |
| | | the More trigger rendered inside the tablist | P1 |
| P2 | Every tab's nearest role ancestor is the tablist: walking up from each `[role=tab]`, skipping `presentation`/`none` and role-less elements, the first role met is `tablist`. The walk reads a role as the accessibility tree does: the explicit `role` attribute, else the implicit role (`ul`/`ol` → `list`, `li` → `listitem`, `nav` → `navigation`, `button` → `button`, `a[href]` → `link`, `main` → `main`); `div` and `span` have none. A bare `ul` is a role met, never skipped: on the tip the walk meets `list` at the scroller, which is the red | the tablist without `role=tablist` (a bare `ul`) | P2, P3 |
| P3 | No bare list in the strip: every `ul`/`ol` under the strip carries an explicit role | the scroller a `ul` again | P3 |
| P4 | The ⋯ is the active tab's, outside the tablist: on a board route exactly one `tab-menu-*` renders (the active board's) and it lies outside the tablist, its inline `order` reading `2·i(active)+1` over the VISIBLE index (the unit tier, the appended-active world of the overflow pin included); in the browser its left edge is 1 px right of the active tab's right edge, its centre line is the tab's, and it lies inside the strip row, READ ON A STRIP OF TWO TABS OR MORE WHOSE ACTIVE TAB IS NOT THE FIRST (the journey tier; the demo and the journey fixture carry ONE board, and on a one-tab strip, or with the active tab first, `order: 0` ties the first slot and lands on the ruled box: the mutant is invisible there, measured) | the ⋯ without its `order` (order 0: it ties the first slot and lands AFTER the first tab, before the active one when that is not the first) | the order pin; the geometry pin on a non-first active tab |
| | | the ⋯ inside the tablist | P1 |
| P5 | The compact trigger's name holds its visible text: at compact the trigger's accessible name contains "more N" (N the total boards), closed and open (the unit tier, and the 390 cell of the scoped scan) | the former label ("Open more dashboard tools …") | P5 |
| P6 | The strip scans clean: a scoped axe scan of the strip (the row and the compact row) reads zero serious or critical at 1440, 800 and 390 (the journey tier); the gate's `key-board-light` scan stays green with no known entry (the visual tier) | any mutant above | P6 |
| P7 | The law's behaviour kept: the strip's suites green as they are (arrows, Home and End; the three Alt+arrow pins; the three More pins; the five context-menu pins; the right cluster; the narrow mode; the strip stays mounted; "one menu, in the strip" at every tier) | no new mutant: these suites ARE the net | any regression |

The one moved pin: "renders role=tablist > role=tab with aria-selected
ONLY on the active board" read `role` on the strip row; it reads the
inner tablist. The collapse law has no unit pin today (jsdom lays
nothing out; `recomputeOverflow` shows everything) and gains none: the
code review reads the diff (`recomputeOverflow`, `visibleRows`,
`fullIndexOf`, `moveTab`, `focusTab`, `focusTabId`, `onTabKeydown`,
`onPointerDown`, `targetIndexAt` untouched), and the overflow reorder
pin ("Alt+Arrow on an OVERFLOWED (appended) tab moves the RIGHT board")
stays green.

## 4. Keyboard, focus, copy, motion

- DOM order of the tabs is unchanged, and the ⋯ follows them: Tab walks
  the roving tab stop, then the ⋯ (the active tab's), then ⟳, ⛶, More,
  Edit. One recorded nuance, no suite pins it: with focus on a tab AFTER the
  active one (reached by the arrows), Tab used to skip the ⋯, which sat
  before the focused tab in DOM; it now reaches it from every tab.
  Arrows, Home and End, Enter, Alt+arrows: as today (P7).
- Focus (L14): the tabs keep `tor-ring-inset`; the ⋯ keeps the global
  outline ring and its `:focus-visible` background, as on the tip
  (measured: `outline: solid 1px <ring> offset 2px` on keyboard focus).
  No new ring, no raw value.
- Copy: the compact label is sentence case, no em dash, "boards" plural.
- Motion: nothing new animates (L10, L11); the scroll-fades and their
  reduced-motion rule stay on the scroller. No new breakpoint (L8).

## 5. The UI review's oracle (opus, on the pairs; sonnet for the component check)

The basis is cited: DESIGN.md "The tabs law" (the strip's look is the
oracle; Allure has no dashboard tabs, so there is no parity pair) and
the APG tabs pattern for the structure. The cells: 1440 light and dark,
800 light, 390 light, on the demo's board (`Audit showcase board`,
`dsh_c8c380c24601975fc139186b7a11101c`; the `mobile` project has no
board on the demo and this change creates none), a fresh context per
shot, localStorage cleared, reduced motion (the clock not frozen: the
board's "updated …s ago" line differs between BEFORE and AFTER and is not
read); BEFORE on
the tip, AFTER on the fix. The states per cell: fresh; the More popover
open (wide and narrow) and the ⋯'s menu open; a tab focused; the More
sheet open (compact). The reading: AFTER equals BEFORE on every cell
except the ruled delta (the active bar ends at the tab's edge), the ⋯
at the same box (x 425 on the demo's board, 1 px after the tab), the
hit areas unchanged (24 px and up), the 390 label change invisible.

## 6. Zones and the order

One lane, one zone: `DashboardTabs.vue` (sole owner),
`web/tests/dashboardTabs.spec.ts`, `web/tests/journey/dashboards.e2e.ts`,
this change's directory. Read-only neighbours: `a11y.vis.ts`,
`a11y-known.json` (no entry for the board; nothing shrinks),
`designSystemLaw.spec.ts`, `DESIGN.md` (the law's text stays true),
`boardAnatomy.spec.ts`, `dashboardNarrowMode.spec.ts`,
`dashboardShellRoutes.spec.ts` (their selectors hold),
`improve-dashboards` (names the file untouched). The baselines that show the active bar (the `board` keyView pair,
`board-light-linux.png` and `board-dark-linux.png`) are regenerated once on the
fix's tree; the pair is SHARED BY CLASS with `improve-dashboards` (its zone
map: each change refreshes them once, on its own tree): whichever lands
second refreshes it once more on its own tree and reads the ruled delta
(the bar 25 px shorter) by eye at that refresh; neither adds a mask. ORDER:
the code depends on nobody's edit to the file (both changes name it
untouched; unify cites `recomputeOverflow` by symbol, and the symbol keeps
its name and its law); the delta's requirement is MODIFIED by this change
alone (improve-dashboards' delta ADDs nine requirements, none of them this
one). Reviews (A5,
A9, A10): spec opus, two rounds at most; code sonnet (product code), by
mutation; UI opus on the pairs, in parallel with the code review on one
commit;
implementers never commit.

## 7. Risks

- [`display: contents` on a role carrier] Known and bounded: Chrome 89,
  Firefox 62 and Safari 15.4 keep the element in the accessibility
  tree; axe and Playwright's role engine read the DOM. The tablist
  needs no box (no test measures it; the `dashboard-tabs` testid stays
  on the row). A `display: contents` box is all
  zeros: Playwright's `toBeVisible` on the tablist is false by construction
  (its test is a non-empty bounding box); the pins read the tablist's
  attributes and the tabs' and the ⋯'s boxes. If a browser review names a regression, the fallback is
  (c) of design 2, and it is a fix round, not a redesign.
- [The ⋯ on the appended active tab] When the active tab overflowed
  and `visibleRows` appends it, it is last: its ⋯ is last too, as
  today. The `order` derives from the visible index, which the appended
  row already has.
- [A future control inside the tablist] P1 reds on it; the error is
  the same one this change fixes.

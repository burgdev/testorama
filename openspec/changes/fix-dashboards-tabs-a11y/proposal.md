# Fix the dashboards tab strip's ARIA structure: the tablist owns tabs only

## Why

THE OWNER'S STANDING WORDS (verbatim): "I still see many issues."

THE DEFECT (the visual gate's a11y scan on the committed tree, the board
at 1440 light: `web/tests/visual/a11y.vis.ts`, the `key-board-light`
scan, axe over `#main`): the dashboards' tab strip
(`web/src/components/dashboards/DashboardTabs.vue`) fails with three
serious or critical violations, read from the gate's own evidence
(`_work/a11y/key-board-light.json`):

- `aria-required-children` (critical) on `.dtabs`: "Element has children
  which are not allowed: ul, button[aria-haspopup], button[aria-label],
  button".
- `aria-required-parent` (critical) on the active tab: "Required ARIA
  parent role not present: tablist".
- `list` (serious) on `.dtabs-list`: "List element has direct children
  that are not allowed: [role=presentation]".

Reproduced on the demo (`http://127.0.0.1:8670`, GETs only, a fresh
context per scan; `evidence.md`): the same three at 1440 AND at 800
(narrow shares the template) and on the manage route; a FOURTH finding
at 390, where the gate does not scan: the compact More trigger fails
`label-content-name-mismatch` (serious), its `aria-label` ("Open more
dashboard tools (boards, auto-refresh, fullscreen)") holding neither the
visible "More" count pair.

The mechanism, in two lines. The strip row `.dtabs` wears
`role=tablist`, but owns a `ul` (an implicit `list`, never flattened by
axe's `getOwnedRoles`), the right cluster's four buttons, and, hidden
behind the `ul`, the active tab's ⋯ button: none is a tab, so the
tablist owns no tab and every tab's nearest role ancestor is a list,
while the `li`s carry `role=presentation` where `onlyListitemsEvaluate`
demands `listitem`. Moving the role onto the `ul` alone is NOT the fix:
the live simulation then reports the ⋯ button as the next unallowed
child (`button[aria-label]`), because a tablist may own tabs and nothing
else.

## What Changes

- **Ruling 1: the tablist owns tabs only.** The strip row carries no
  role; its scroller is a `div`; the tablist is the APG's anchor-tabs
  shape inside it: `ul[role=tablist] > li[role=presentation] > a[role=tab]`;
  the right cluster (⟳, ⛶, More, Edit) is the scroller's sibling, as it
  already is in the DOM, now outside any tablist.
- **Ruling 2: the ⋯ stays ON the active tab, outside the tablist.** It
  is a sibling of the tablist inside the scroller, placed after the
  active tab by flex `order` (the tablist is `display: contents`, so
  the tabs and the ⋯ share the scroller's flex row). Measured in the
  live page: every box identical before and after (the tab, the ⋯, the
  right cluster, the strip). ONE ruled visual delta: the active
  underline ends at the tab's right edge; it ran 25 px under the ⋯
  before, by the accident of the slot's box (design 2 records the why).
- **Ruling 3: the compact More trigger's name holds its visible text.**
  Its `aria-label` opens with "More N" (N the total boards), closed and
  open. Assistive-tech only: no pixel moves.
- **Unchanged, by ruling:** the collapse law (`recomputeOverflow`,
  `visibleRows`: the measured prefix, the active tab always kept, the
  More trigger's count the TOTAL), the More popover and its sections,
  the keyboard (arrows, Home and End, Enter, Alt+arrows reorder), the
  drag reorder and its drop cursor, the context menu vocabulary, the
  right cluster, the narrow scroll-fades, the compact chips strip
  (`nav[role=tablist] > a[role=tab]`, already valid) and its More sheet.
- **One unit pin moves its selector:** "renders role=tablist > role=tab
  with aria-selected ONLY on the active board" read the role on the
  strip row; it reads the inner tablist now. Every other pin of the
  strip's suites keeps its selectors (`.dtab-slot` stays).

## Capabilities

### New Capabilities

(none)

### Modified Capabilities

- `web-ui-dashboards`: ONE requirement is MODIFIED, "Quick access is a
  tab strip" (the home of the strip's ARIA contract, where the tablist
  law is stated). The delta adds the structure law: the tablist owns
  tabs only, the scroller and the right cluster live outside it, the ⋯
  is the active tab's sibling, the compact trigger's name holds its
  visible text, and the board scans clean. **Why this capability and
  neither of the two candidates the brief named:** `design-system`
  mentions the strip only as a non-row list under L30 ("the tab strip
  its own `<li>`s"), which stays true (the `<li>`s stay, presentational);
  `web-ui-shell`'s "Tab strips scroll with an overflow affordance" is
  the report's summary strip. Neither states the tablist contract; the
  contract that this fix repairs is `web-ui-dashboards`' own paragraph.

## Impact

- `web/src/components/dashboards/DashboardTabs.vue`: the template of
  the wide and narrow strip (the scroller, the tablist, the ⋯'s
  position and `order`, the strip row's two attributes), the ⋯'s
  `margin-left` compensation and the tablist's `display: contents` rule,
  the compact More trigger's label; its head comment. Sole owner: this
  lane. `improve-dashboards` names the file "untouched by name".
- `web/tests/dashboardTabs.spec.ts`: the pins; the one moved pin.
- `web/tests/journey/dashboards.e2e.ts`: the ⋯'s geometry pin and the
  scoped axe scan of the strip (the journey tier, so a lane's run sees
  it without the visual tier).
- `web/tests/visual/a11y.vis.ts`: unchanged (the `key-board-light` scan
  already gates the board; `a11y-known.json` has no entry for it:
  nothing shrinks).
- The visual baselines that show the strip's active underline
  (the ruled delta): regenerated once, on the fix's tree.
- `openspec/changes/fix-dashboards-tabs-a11y/` and its
  `specs/web-ui-dashboards/spec.md`; the ledger line at the landing.
- Not touched: the store, the API, the More popover's content, `ui/**`,
  the report's tab strips, the compact chips strip's markup.
- Review tiers: spec opus (two rounds at most, A5); code sonnet
  (product code: a component of the web UI), by mutation (A9); UI opus
  on the pairs (A10, in parallel with the code review), the component
  check by sonnet (the design skill's tier for a layout and state
  check).

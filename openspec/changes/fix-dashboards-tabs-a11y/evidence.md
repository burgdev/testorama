# Evidence: the reproduction (fix-dashboards-tabs-a11y)

The diagnosis's reproduction on the demo (`http://127.0.0.1:8670`,
served from the tip; GETs only, every non-GET request aborted and
logged; a fresh context per cell, light theme, reduced motion; axe
through `@axe-core/playwright` over `#main`, the gate's own scope).
The script is transient (`$HOME/.tmp-ci/tabs-a11y/evidence.mjs`, the
`.parity/` class); this log is the record. The gate's evidence of the
committed tree (`_work/a11y/key-board-light.json`, 2026-12-06 13:32)
reads the same three at 1440.

Readings:

- §1 is the defect. §4: narrow shares the template, the same three.
  §7: the manage route, the same three (no ⟳/⛶/Edit there).
- §2 is the hidden fourth finding: with `role=tablist` on the `ul`
  alone, the ⋯ button surfaces as the tablist's unallowed child.
- §3 is the ruled structure (design 2), patched into the live DOM: the
  scroller a `div` (the scoped attribute copied), an inner
  `ul[role=tablist]` with `display: contents`, the ⋯ a sibling placed
  by `order` with `margin-left: -3px`. Every box identical to §1
  (tab x 244, ⋯ x 425, right cluster, strip); the slot shrinks 205 to
  180: the ruled delta, the active underline ends at the tab's edge
  (25 px). Zero serious or critical.
- §5 and §6: the compact More trigger's `label-content-name-mismatch`
  (its label holds neither the visible "More" nor the count), on the
  board route (the chips yield there, E2) and on the manage route
  (where the chip tablist renders and itself passes).
- §8 (the round-1 spec review's probe, the same GET-only class): the compact
  trigger's two ruled labels patched into the live DOM at 390 on the board
  route, 0 serious/critical each (the tip: 1); the `order` tie measured: one
  tab, or the active tab first, `order: 0` lands on the ruled box (⋯ x 425);
  the active tab second, `order: 0` lands after the first tab (x 422) where
  the ruled `order: 3` sits at x 512; the ⋯ keeps its 24 px box in an
  over-full scroller (with `min-width: 0` it shrinks to 12).
- The one non-GET request the pages attempted is the board's widget
  data batch (a POST by design), aborted: the strip renders without it.

```
demo board: dsh_c8c380c24601975fc139186b7a11101c "Audit showcase board" (project demo; project mobile has no board on the demo)

## 1. The tip, 1440 light, the board route (the gate's key-board-light cell)
tab [244,72,180,34] slot [244,72,205,34] menu [425,77,24,24] right [1171,75,245,28] strip [244,72,1172,36]
### 1440 light, board: 3 serious/critical, 23 passes
- critical aria-required-children [".dtabs"] :: Element has children which are not allowed: ul, button[aria-haspopup], button[aria-label], button
- critical aria-required-parent [".tor-ring-inset"] :: Required ARIA parent role not present: tablist
- serious list [".dtabs-list"] :: List element has direct children that are not allowed: [role=presentation]

## 2. Simulation A: role=tablist moved onto the ul alone, the ⋯ left inside the slot
### A: 1 serious/critical, 24 passes
- critical aria-required-children [".dtabs-list"] :: Element has children which are not allowed: button[aria-label]

## 3. Simulation B: the ruled structure (design 2), in the live DOM
tab [244,72,180,34] slot [244,72,180,34] menu [425,77,24,24] right [1171,75,245,28] strip [244,72,1172,36]
### B: 0 serious/critical, 26 passes

## 4. The tip, 800 light (narrow), the board route
### 800 light, board: 3 serious/critical, 23 passes
- critical aria-required-children [".dtabs"] :: Element has children which are not allowed: ul, button[aria-haspopup], button[aria-label], button
- critical aria-required-parent [".tor-ring-inset"] :: Required ARIA parent role not present: tablist
- serious list [".dtabs-list"] :: List element has direct children that are not allowed: [role=presentation]

## 5. The tip, 390 light (compact), the board route (the chips yield: E2; dashboard-tabs count = 0)
### 390 light, board: 1 serious/critical, 19 passes
- serious label-content-name-mismatch [".more-trigger"] :: Text inside the element is not included in the accessible name

## 6. The tip, 390 light (compact), the manage route (the chip tablist renders)
### 390 light, manage: 1 serious/critical, 27 passes
- serious label-content-name-mismatch [".more-trigger"] :: Text inside the element is not included in the accessible name

## 7. The tip, 1440 light, the manage route
### 1440 light, manage: 3 serious/critical, 26 passes
- critical aria-required-children [".dtabs"] :: Element has children which are not allowed: ul, button
- critical aria-required-parent ["a[role=\"tab\"]"] :: Required ARIA parent role not present: tablist
- serious list [".dtabs-list"] :: List element has direct children that are not allowed: [role=presentation]

non-GET requests the pages attempted (all aborted): POST /api/v1/projects/demo/dashboards/data
```

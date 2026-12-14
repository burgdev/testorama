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

## The implementation's evidence (the lane, 2026-12-06)

The lane's own build on its own scratch server (`just _journey-serve` on
port 8947, the clone's `.journey/`; never the demo on 8670): BEFORE is the
tip's `DashboardTabs.vue` built into the bundle, AFTER the fix. Two boards
seeded on `demo` through the API for the shots ("Last test runs", "Release
health"; the second active: the strip of two whose active tab is not the
first), deleted after. A fresh context per cell, localStorage cleared,
reduced motion; GETs and the widget-data read batch only. The scripts and
the PNGs are transient (`$HOME/.tmp-ci/tabs-a11y-tmp/`, the `.parity/`
class); the cells covered are 1440 and 390, light and dark (the 800 cell
is the journey's scan, below, and §4 above for the tip).

```
before-1440-light: tab [389,72,134,34] slot [389,72,159,34] menu [524,77,24,24] right [1171,75,245,28] strip [244,72,1172,36] underline 159px
after-1440-light:  tab [389,72,134,34] slot [389,72,134,34] menu [524,77,24,24] right [1171,75,245,28] strip [244,72,1172,36] underline 134px
(dark: the same boxes, both runs)
before 1440 light/dark, strip scope: 3 serious/critical (aria-required-children .dtabs; aria-required-parent on both tabs; list .dtabs-list)
after  1440 light/dark, strip scope: 0
before 390 light/dark: label "Open more dashboard tools (boards, auto-refresh, fullscreen)", 1 serious (label-content-name-mismatch .more-trigger)
after  390 light/dark: label "More 2: open the dashboard tools (boards, auto-refresh, fullscreen)", 0
```

The ruled delta, and only it: the ⋯ at the same box (x 524, 1 px after the
tab), the active underline 25 px shorter (159 to 134, the tab's width).

The mutants of design 3 (each applied to the fix, the source restored and
its checksum logged, `8442b649…` every time). Unit tier
(`dashboardTabs.spec.ts`): the tip reds P1, P2, P3, the three P4 pins and
the two P5 pins (8 red, 27 green); M1 the role back on the row: P1, P2 (and
P3, P4); M2 the ⋯ in its slot: P1, P4; M3 the More trigger in the tablist:
P1; M4 a bare `ul`: P2, P3 (and P1, P4, the moved pin); M5 the scroller a
`ul`: P3 (and P1); M6 no `order`: the three P4 order pins; M7 the ⋯ in the
tablist: P1, P4; M8 the former label: both P5 pins. Journey tier (each
mutant built into the bundle, the server restarted): M6 reds the geometry
pin alone (the ⋯ after the first tab); M1, M2, M3, M4, M5, M7 red P6's scan
(the named rules) and M1, M2, M4, M7 the P4 pin too; M8 reds P5 and P6 at
390 (label-content-name-mismatch); the fix: both green.

The `board` keyView pair, regenerated on the fix's tree (`--update-snapshots=all`:
the delta, about 50 px, is under the suite's 0.1% threshold, so a plain
update leaves the files alone): tip-built vs fix-built, 26 px differ, x 386
to 411 at y 105, the bar's end, read by eye. The committed baseline also
differs from the tip's own rebuild by 30 px at x 1338 to 1345, y 84 to 92
(the More count's digit): pre-existing drift, in the pair either way. The
a11y gate's `key-board-light` cell green on the fix with its known entry
`[]`.

## The resumed lane's re-run (GLM, 2026-12-06, the owner's word)

The opus lane fell to its limit with the seven files uncommitted and its
`dev lint` never run (an empty log). This lane resumed its tree and re-ran
every claim above on ITS OWN build, on a fresh port (8958; the clone's own
`.journey/`, the shared demo on 8670 untouched; the UI is embedded at
go-build time, so each step rebuilt the bundle AND the binary through the
machine-wide compile slot). Scripts, logs and PNGs under
`$HOME/.tmp-ci/tabs-a11y-tmp/resume/` (`scripts/`, `logs/`, `evidence/`).

- Unit tier, `dashboardTabs.spec.ts` by file, two workers: the fix 35
  green; the tip 8 red, 27 green (P1, P2, P3, the three P4 pins, the two
  P5 pins); M1 6 red (P1, P2, P3, P4); M2 4 red (P1, P4); M3 1 red (P1);
  M4 7 red (P1, P2, P3, P4 and the moved pin); M5 2 red (P1, P3); M6 3 red
  (the three P4 order pins: `''` read for `1` and for `3`); M7 4 red (P1,
  P4); M8 2 red (the two P5 pins). The source restored after each,
  `8442b649…` every time (`logs/unit-summary.txt`, `logs/unit-*.log`).
- Journey tier, each mutant built into the bundle, embedded and served
  (`logs/mutants-journey.txt`, `logs/jm-M*.log`): M6 reds the geometry pin
  ALONE, the scan green: `menu.x - (tab.x + tab.width)` reads -196 for 1,
  the ⋯ after the FIRST tab of the two-tab strip (the F1 case); M3, M5 and
  M8 red the scan alone, P4 green (aria-required-children on the More
  trigger under the tablist; `list` on the scroller a `ul`;
  label-content-name-mismatch at 390); M1, M2, M4 and M7 red both
  (aria-required-children, aria-required-parent, `list`; "the strip row
  carries no role", "the ⋯ sits 1 px after the active tab", the DOM
  facts). The fix: both green, 12.5 s (`logs/jm-FIX.log`).
- The strip's slice by file at two workers (`logs/slice.json`): 207 green,
  1 skipped (pre-existing, `designSystemLaw.spec.ts`):
  `dashboardTabs` 35, `dashboardNarrowMode` 18, `dashboardShellRoutes` 13,
  `boardAnatomy` 17, `boardFullscreen` 16, `dashboardsUxOverhaul` 11,
  `designSystemLaw` 97; the law's growth check passed, 0 licences pending.
  `vue-tsc -b` over src AND tests clean, 117 s (`logs/typecheck.log`; the
  predecessor's builds ran `vite build` alone, so nothing had type-checked
  the pins); the zone's eslint clean; the vocabulary gate green (3046
  files); no forbidden word in the added lines; em dashes in comments only.
- The `board` pair, regenerated on THIS tree (`--update-snapshots=all`),
  then green with NO update and no mask (`logs/visual-board-*.log`).
  Tip-built vs fix-built: LIGHT 26 px, x 386 to 411 at y 105, the bar's end
  (this lane's file is byte-identical to the predecessor's fix-built one);
  DARK 90 px = the same 26 + 64 pixels of raster rounding (|Δ| ≤ 2 on one
  to three channels: 37 single-channel, 27 two to three) scattered on icon
  and card edges (x 1173 to 1176, 1259 to 1262, 1413 to 1415, 244 to 245; y
  75 to 464): not the change. Proof: the SAME
  64 pixels differ between the predecessor's fix-built dark baseline and
  this lane's, one source. Committed (HEAD) vs fix-built: light 56 px (the
  26 + the More count's digit, x 1338 to 1345, y 84 to 92: the scratch
  base's board count, pre-existing drift), dark 120 px (the same + the 64).
- The a11y gate's board cell green on the fix: `_work/a11y/key-board-light.json`
  in the clone reads `"violations": [], "passes": 28`; the known list's
  entry for the board is `[]`.
- The cells, BEFORE (the tip built) and AFTER (the fix), two boards seeded
  on `demo` ("Last test runs", "Release health": the strip of two whose
  active tab is not the first), a fresh context per cell, localStorage
  cleared, reduced motion, GETs and the widget-data read batch only
  (`evidence/before.log`, `evidence/after.log`, the PNGs beside them):

```
before 1440 light/dark: tab [389,72,134,34] slot [389,72,159,34] menu [524,77,24,24] right [1171,75,245,28] strip [244,72,1172,36] underline 159px
after  1440 light/dark: tab [389,72,134,34] slot [389,72,134,34] menu [524,77,24,24] right [1171,75,245,28] strip [244,72,1172,36] underline 134px
before 1440 light/dark, strip scope: 3 serious/critical (aria-required-children .dtabs; aria-required-parent on BOTH tabs; list .dtabs-list)
after  1440 light/dark, strip scope: 0
before 800 light/dark (narrow, data-scroll none): tab [217,91,134,34] slot [217,91,159,34] menu [352,96,24,24] right [539,94,245,28] strip [72,91,712,36] underline 159px
after  800 light/dark (narrow, data-scroll none): tab [217,91,134,34] slot [217,91,134,34] menu [352,96,24,24] right [539,94,245,28] strip [72,91,712,36] underline 134px
before 800 light/dark, strip scope: 3 serious/critical (the same three)
after  800 light/dark, strip scope: 0
before 390 light/dark: label "Open more dashboard tools (boards, auto-refresh, fullscreen)", 1 serious (label-content-name-mismatch .more-trigger)
after  390 light/dark: label "More 2: open the dashboard tools (boards, auto-refresh, fullscreen)", 0
```

- Read by eye (`evidence/pair-*.png`: BEFORE above AFTER, or left of it):
  the strip fresh, a tab focused (the inset ring), the ⋯'s menu open and
  the More popover open at 1440; the strip and the More popover at 800; the
  compact row and the More sheet at 390; and the `board` pair's bar, 4x.
  AFTER equals BEFORE on every cell but the ruled delta: the bar ends at
  the tab's right edge, flush with the focus ring's (it ran 25 px further,
  under the ⋯, before); the ⋯ at the same box in every cell; the hit areas
  unchanged (the ⋯ 24 by 24). The 390 label change is invisible.

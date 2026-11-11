# Design notes - fix-status-contrast (lane B)

## The measured baseline (the audit's sweep + live probes)

All numbers from the sweep harness method (text color vs the nearest
OPAQUE ancestor - translucent tints are walked past; that is how a
subtle chip passes the gate) and from true-composite measurement
(text on the tint composited over the surface) for honesty.

| Surface | Light before | Dark before |
|---|---|---|
| rp-badge failed (report/compare status row) | 3.74 | 3.12 |
| rp-badge broken | 4.16 | 2.58 |
| TreeStatusBar item failed (run tree, 11px) | 3.74 | 3.12 |
| TreeStatusBar item broken (11px) | 4.16 | 2.58 |
| Compare Counter failed + StatusLabel "Failed" | 3.74 / 3.74 | 3.12 / 3.12 |
| chipbadge open (defect registry) | 3.74 | 3.12 |
| chipbadge queue/suggested (violet) | 2.96 | - |
| Defect state pill "Open" (broken-bg, white word) | 4.49 | ok |
| "Auto" live pill (spring-500 on control-bg) | 1.80 | - |
| cases "-" placeholder (border-strong) | 1.97 | 2.33 |
| case "passed" label (= passed-text on canvas) | 4.25 | ok |

## Why two token nudges (and not per-chip overrides)

The tinted-chip grammar alone leaves the light theme failing HONESTLY
even where the sweep would pass (the sweep walks past the translucent
tint and measures the word on the pane):

- failed `-text` #dc2626 on the tint composited over primary: 4.18
  (4.09 on canvas) - the sweep sees 4.53/4.09, true WCAG sees 4.18.
- passed `-text` #15803d on canvas: 4.25 - the sweep sees it too
  (minor 3).

Both lift one step inside Allure's own ramp (lightness-only, hue
never moves - the exact pattern of the shipped `text-muted`,
`skipped-text` and dark `text-secondary` AA nudges):

- `--color-status-failed-text`: `--palette-red-day-darken-4` ->
  `--palette-red-day-darken-5` (#b50f21). Tinted pair now 5.4+ on
  every surface, composited included.
- `--color-status-passed-text`: `--palette-green-day-darken-5` ->
  `--palette-green-day-darken-6` (#006f2d). 4.9+ everywhere.

Dark needs no nudge: every tinted pair measures 6.0-13.6.

## The seam overrides (never a fork)

Allure's components keep their DOM and CSS; brand.css rebinds at the
seam, hash-robustly:

- `StatusLabel` exposes `--status-label-bg/-fg` on its own root -
  rebind per status to `-bg-subtle`/`-text`.
- `Counter` (`[class*='styles_counter__'][class*='styles_status-*__']`)
  and the `TreeStatusBar` item
  (`[class*='styles_tree-status-bar-item__'][class*='styles_status-*__']`)
  take direct `background-color`/`color` rebinds - attribute
  selectors survive the package's hash churn at the pinned version.
- The tree bar's `font-size` (package `--font-size-xs` = 11px) lifts
  to `var(--tor-text-min, 12px)` - a count is content.

The same blocks re-copy into `internal/reports/assets/brand.css` (the
sync law printed in that file's header) so the embedded awesome viewer
wears the identical grammar.

## Decisions where the audit was silent

- The defect state pill (DefectStatusGlyph) keeps its PILL anatomy
  (disc + word, the owner ruling) but its five status tones read the
  tinted pairs like every other chip this lane touches; `unstable`
  and `muted` keep their derived fills (already AA: 4.71 / 8.2
  light).
- M2's glyph prefix uses Allure's own status icon set through the
  existing PreactIsland grammar (the icon law: never hand-rolled
  approximations) - the TUI's `check12 cross2 burst1 skip1` intent,
  the web's icon vocabulary.
- The dashboard verdict chart keeps the legend (default-on) + fixed
  stack order - the audit's chart fix ("ordering plus a legend");
  canvas glyphs are not added.
- The `rp-btn.danger` confirm-dialog button (white on failed-bg,
  3.74) is NOT touched: the dialog never opens during the sweep and
  interactive-control labels ride a different WCAG reading; filed for
  the minors sweep lane.

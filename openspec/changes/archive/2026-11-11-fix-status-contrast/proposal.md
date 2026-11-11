# Fix: status contrast and glyphs (the UX audit's lane B)

## Why

The full-product UX audit (`redo-docs/evidence/ux-architecture-audit.md`)
measured the status-count chips failing WCAG AA in BOTH themes, counters
that tell failed from broken by hue alone, invisible keyboard focus on
the most-used navigation controls, and hit targets under the 24px
minimum. This lane is the audit's fix order item 2 ("status contrast
and glyphs"), gated by re-running the audit's own sweep harness
(`redo-docs/evidence/sweep/audit.mjs`) - acceptance is `lowContrast: []`
and `NOFOCUS: 0` for the fixed surfaces.

## What changes (per measured finding)

### M1 - status counts in white on a coloured fill fail AA

Measured: tree-group counters 3.74 light / 3.12 dark (white on the
failed fill), broken 4.16 light / **2.58** dark (dark salmon on salmon),
the defect-registry Open/Suggested badges 3.74 / 2.96 light, the compare
"Failed" chip 3.74 light / 3.12 dark, the defect-detail "Open" state
pill 4.49 light. Many render at 11px - below the 12px content floor
(a count is content, not auxiliary metadata).

Fix (the audit's own, with the run header's failed pill -
`.ov-verdict` - as the in-repo precedent):

- Status count chips and status label pills read the TINTED CHIP
  grammar: `--color-status-*-bg-subtle` fill + `-text` word.
- Our own chip families: `.rp-badge` (report/compare status row,
  `detail-chrome.css`), `.chipbadge` (defect registry, RegistryLane),
  the defect state pill (DefectStatusGlyph).
- Allure's own components are NEVER forked - they are rebound through
  the brand seam (`web/src/styles/brand.css` + the synced embedded-viewer
  copy `internal/reports/assets/brand.css`): the `Counter` pill, the
  `StatusLabel` pair chip (its own `--status-label-bg/-fg` custom
  properties), and the `TreeStatusBar` item (hash-robust
  `[class*='styles_…']` attribute selectors; no forked class names).
- The tree counters' font lifts to `--tor-text-min` (12px; a count is
  content).
- Two light-theme token nudges (lightness-only, Allure's own darker
  ramp steps, the documented AA-nudge pattern of `text-muted`/
  `skipped`): `--color-status-failed-text` red-day-darken-4 ->
  darken-5, `--color-status-passed-text` green-day-darken-5 ->
  darken-6. Measured: the tinted failed pair was 4.18 on the tint
  (4.09 on canvas) and passed 4.25 on canvas - both now >= 4.5 on
  every surface AND on the composited tint. The passed nudge also
  fixes minor 3 at its root.
- `statusPalette.ts` (the Naive/seemly hex feeds) mirrors both nudges.

### M2 - compact counters are hue-only digits

The runs-list compact counter reads `12 . 2 . 1 . 1` - four coloured
digits, red 2 beside salmon 1, no label or glyph (DESIGN.md: "never
hue-only"). Fix: every compact count gains its STATUS GLYPH prefix
(Allure's own status icons via the PreactIsland grammar - a check,
cross, alert, arrow per status), aria-hidden (the CounterBar's
`role="img"` aria-label already carries the full labeled summary) with
the title tooltip kept. The dashboard verdict bar keeps its legend +
fixed stack order (the audit's "ordering plus a legend" fix for
charts); the CounterBar instances on dashboards share the same
component.

### M11 - no visible focus on the breadcrumb switchers

The project/dashboard/scope `n-select`s take focus with no ring on
every page (the audit's tab-walk: `!NOFOCUS div:demo`, `div:Trends`,
`div:Select project`). Fix: a global `:focus-visible` ring
(`--color-focus-ring`, 2px offset) on `.n-base-selection` in the
Naive theme override block (App.vue's unscoped style, where the other
portaled Naive rules live).

### M12 - hit targets under 24px

The audit's named icon-button families get a 24x24 minimum hit area
via padding/positioning (never visual growth): the dashboard tab
`⋮` menu (22px), the defect hit/miss dot strip links (14px), the
compare pair prev/next pager buttons (22px), and the compare filter
clear button (20px). Text links and table-cell links stay lane C/D
scope.

### Minors 1-3

1. The "Auto" live toggle reads 1.80 light (spring-500 on control-bg):
   the ON word reads `--color-intent-primary-text` (teal-700 light /
   spring-500 dark - AA in both), the pulsing spring DOT stays.
2. The test-cases empty-cell placeholder "-" (border-strong, 1.97 /
   2.33): reads `--color-text-muted`.
3. The test-case `passed` label 4.25 at 13px: fixed at the token root
   by the M1 passed-text nudge (it already read `-text`).

## Impact

Files: `web/src/styles/brand.css` (+ the synced viewer copy), the
status chip/count CSS (detail-chrome.css, RegistryLane,
DefectStatusGlyph, CounterBar, base.css owner-none), the Naive theme
focus ring (App.vue), hit areas in DashboardTabs / DefectHeader /
PairHeader / CompareFilterBar, `statusPalette.ts`. Parity: screenshot
pairs (ours vs the vendored awesome report, same run, light+dark,
1440) filed with the lane report; the seam overrides apply to the
embedded viewer identically.

Non-goals (other lanes): the `Select project` placeholder (M10/lane
C), chart axis labels (M7/lane E), table-cell link targets (lane D),
the `rp-btn.danger` dialog button (dialog not swept; noted for the
minors sweep).

/**
 * Status palette for consumers that cannot resolve CSS vars — Naive UI's
 * themeOverrides feed colors through seemly's rgba() parser, which cannot
 * evaluate var() chains.
 *
 * Values are the @allurereport/web-components palette hexes that layer 2
 * (index.css) binds --color-status-*-text to, per scheme, EXCEPT broken:
 * the decided v2 override rebinds broken to reddish salmon (#a23b38 light /
 * #e68a80 dark — brand.css owns the CSS side; these are the same values).
 * Sourced from their :root palette ramps — do NOT hand-adjust the rest:
 * statuses are the shared language of reports and must stay Allure-true 1:1
 * (DESIGN.md). broken is lightness-distinct from failed, never hue-only.
 *
 * failed  light --palette-red-day-darken-5    dark --palette-red-night-base
 * broken  light OVERRIDE #a23b38              dark OVERRIDE #e68a80
 * passed  light --palette-green-day-darken-6  dark --palette-green-night-base
 * skipped light --palette-slate-day-darken-3  dark --palette-gray-neutral-300
 *
 * failed/passed light are one step DOWN the package's own ramp
 * (fix-status-contrast M1 AA nudges, lightness-only — same values
 * brand.css binds): the tinted chip pairs measured 4.18/4.25 light
 * and now read >= 4.9 on every surface and on the composited tint.
 *
 * FILLED GRAMMAR (fix-status-styles, owner round 2026-11-11; the ink
 * law fix-b2-tokens B2-01, FABLE-DECIDED): the count/badge capsules
 * read the per-status -bg + -on-bg pair from brand.css; the numeral
 * takes whichever ink (near-white or dark) clears 4.5 on that fill.
 * failed/broken/skipped/unknown bind the nearest AA-with-near-white
 * step of Allure's own ramps (measured vs #f8fbfa): light failed
 * red-day-darken-4 #dc2626 [4.64] · broken #a23b38 [6.27] · skipped
 * slate-day-darken-4 #596a81 [5.30] · unknown violet-day-darken-4
 * #7855d0 [5.03]; dark failed red-night-darken-6 #cc2028 [5.30] ·
 * broken #8f4a44 [6.24] · skipped gray-neutral-550 #5d6876 [5.44] ·
 * unknown purple-night-darken-7 #873ba4 [6.32]. PASSED keeps the RAW
 * awesome green (the owner's a47085c/cdc1fdf Allure-parity call) and
 * takes the DARK ink --tor-status-on-fill-dark #15201f: light
 * green-day-darken-2 #3bc95d [7.71 with #15201f; the near-white
 * measured 2.08] · dark green-night-darken-3 #49cb68 [7.97; near-white
 * 2.01]. Allure's own report prints dark ink (gray-950) on the same
 * green. Gated by web/tests/statusContrast.spec.ts (every pair, both
 * themes). These hexes live in brand.css (the CSS seam) — this file
 * feeds TEXT/chart consumers only; charts keep the values below
 * (data, never the badge grammar).
 */
export type Scheme = 'light' | 'dark'

export interface StatusPalette {
  failed: string
  broken: string
  passed: string
  skipped: string
  unknown: string
  /** NOT an Allure status: the flaky/unstable family (DESIGN.md law —
   * amber, never a status hue). Same hexes brand.css binds to
   * --tor-status-unstable-text per scheme. */
  unstable: string
}

export const STATUS_PALETTE: Record<Scheme, StatusPalette> = {
  light: {
    failed: '#b50f21',
    broken: '#a23b38',
    passed: '#006f2d',
    skipped: '#64748b',
    unknown: '#7e22ce',
    // re-stepped with brand.css (add-design-system S1b): the mirror
    // contract above — the old #b45309 measured 4.25:1 as TEXT on the
    // light canvas; #a04a06 clears AA everywhere (5.11:1 on canvas)
    unstable: '#a04a06',
  },
  dark: {
    failed: '#ffaca5',
    broken: '#e68a80',
    passed: '#8ef2a0',
    skipped: '#c3cbd4',
    unknown: '#efbcff',
    unstable: '#f59e0b',
  },
}

/**
 * THE CHART-STATUS RULING (the owner, 2026-11-22 — "In the light theme
 * the color of the echart donut and bars for status is wrong (mainly
 * passed) … Use for both the one we have in the dark theme"): the CHART
 * MARKS — the status donut, the status count bars, every status series
 * in a chart — paint the DARK entries in BOTH schemes. ONE fixed
 * chart-status palette, never scheme-keyed: the light entries above
 * are the AA TEXT steps (fix-status-contrast M1 — tuned as chip/row
 * ink, not as marks) and read wrong painted on canvas, while the dark
 * entries are the raw palette values that hold as marks on light
 * surfaces too. Chart code reads THIS map (dashboardCharts' statusColor,
 * StatusDonut) — never STATUS_PALETTE; the per-scheme text/fill grammar
 * elsewhere (chips, rows, the AA-tuned tokens) is untouched and
 * STATUS_PALETTE stays the two-scheme seam for TEXT consumers only
 * (App.vue's Naive themeOverrides feed). Pinned scheme-invariant by
 * web/tests/statusContrast.spec.ts (every entry === the dark binding).
 */
export const CHART_STATUS_PALETTE: StatusPalette = { ...STATUS_PALETTE.dark }

/**
 * THE CATEGORICAL CHART RAMP (DESIGN.md "Charts: categorical ramp 1-8 =
 * spring, teal, amber, violet, rose, sky, slate, lime — brand-led, then
 * complementary"; implemented fix-b2-tokens B2-05, FABLE-DECIDED after
 * the declared ramp existed only on paper): the palette NON-status
 * series paint from — multi-series metric lines, state-timeline lanes,
 * non-status count bars, attachment charts. Status series keep
 * STATUS_PALETTE (status hues only for status data — the
 * color-semantics law; this ramp deliberately repeats no status
 * binding).
 *
 * Sourcing (the STATUS_PALETTE pattern — real hexes for consumers
 * canvas/ECharts cannot resolve through var()):
 *   - spring/teal are OUR brand ramp (brand.css — spring-600 light /
 *   spring-500 dark; teal-600 light / teal-400 dark);
 *   - amber/violet/rose/sky/slate mirror the package's own categorical
 *     steps (its light ramp paints `*-day-darken-1`, its dark ramp
 *     `*-night-darken-5` — @allurereport/web-components index.css);
 *   - lime is the docs brand pair (docs/assets/brand.css: olive-600
 *     light / lime-400 dark).
 *
 * Wired as the REGISTERED ECharts theme's `color` array
 * (lib/echartsCore.ts — closes the ECharts default-palette leak for
 * every chart at once); series without an explicit color take these
 * in declaration order.
 */
export const CATEGORICAL_PALETTE: Record<Scheme, string[]> = {
  light: [
    '#1fa96c', // 1 spring-600 (brand-led)
    '#046c73', // 2 teal-600 (brand)
    '#ffe04a', // 3 amber-day-darken-1
    '#a181ff', // 4 violet-day-darken-1
    '#f46386', // 5 rose-day-darken-1
    '#54a8ed', // 6 sky-day-darken-1
    '#91a3bc', // 7 slate-day-darken-1
    '#86b709', // 8 olive-600 (lime, docs brand)
  ],
  dark: [
    '#27ca85', // 1 spring-500 (brand-led)
    '#2f989c', // 2 teal-400 (brand)
    '#c99f00', // 3 amber-night-darken-5
    '#8764e0', // 4 violet-night-darken-5
    '#d4456b', // 5 rose-night-darken-5
    '#358ccf', // 6 sky-night-darken-5
    '#6a7c93', // 7 slate-night-darken-5
    '#bdf62e', // 8 lime-400 (docs brand)
  ],
}

/**
 * THE one status label map (add-design-system S1, DESIGN.md §2.3 —
 * task 1.4): the word every status/verdict surface renders, read by
 * StatusChip AND StatusLabel (the two maps had already drifted: the
 * chip lacked `unstable`). An unknown status keeps its raw string —
 * never a blank label. State WORDS (New, Open, Fixed, verifying…) are
 * a different vocabulary and stay in defects/workflow.ts's stateLabel.
 */
export const STATUS_LABEL: Record<string, string> = {
  failed: 'failed',
  broken: 'broken',
  passed: 'passed',
  skipped: 'skipped',
  unknown: 'unknown',
  unstable: 'unstable', // Testorama-derived verdict: fails exist AND every fail links to an open defect
  'no-results': 'no results', // Testorama-derived verdict (fix-honest-verdicts, audit C1): neutral — never a status hue
}

/** the label a status surface renders: the vocabulary word, or the raw
 *  status string when it is unknown (fallback, never blank). */
export function statusLabel(status: string): string {
  return STATUS_LABEL[status] ?? status
}


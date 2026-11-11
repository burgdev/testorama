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
 * FILLED GRAMMAR (fix-status-styles, owner round 2026-11-11): the
 * count/badge capsules print WHITE on the status fills; brand.css
 * binds --color-status-*-bg to the nearest AA-with-white step of
 * Allure's own ramps (measured vs #f8fbfa): light failed
 * red-day-darken-4 #dc2626 [4.64] · broken #a23b38 [6.27] · passed
 * green-day-darken-5 #15803d [4.82] · skipped slate-day-darken-4
 * #596a81 [5.30 — darken-3 passed at 4.57 but the critic round read
 * it lighter than the oracle's capsule; one step deeper buys parity
 * AND margin] · unknown violet-day-darken-4 #7855d0 [5.03]; dark
 * failed red-night-darken-6 #cc2028 [5.30] · broken #8f4a44 [6.24] ·
 * passed green-night-darken-7 #008033 [4.88] · skipped
 * gray-neutral-550 #5d6876 [5.44] · unknown purple-night-darken-7
 * #873ba4 [6.32]. These hexes live in brand.css (the CSS seam) —
 * this file feeds TEXT/chart consumers only; charts keep the values
 * below (data, never the badge grammar).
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
    unstable: '#b45309',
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

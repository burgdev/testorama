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

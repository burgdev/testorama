/**
 * Status palette for consumers that cannot resolve CSS vars — Naive UI's
 * themeOverrides feed colors through seemly's rgba() parser, which cannot
 * evaluate var() chains.
 *
 * Values are the @allurereport/web-components palette hexes that layer 2
 * (index.css) binds --color-status-*-text to, per scheme. Sourced from
 * their :root palette ramps — do NOT hand-adjust: statuses are the shared
 * language of reports and must stay Allure-true 1:1 (DESIGN.md).
 *
 * failed  light --palette-red-day-darken-4    dark --palette-red-night-base
 * broken  light --palette-orange-day-darken-5 dark --palette-amber-night-base
 * passed  light --palette-green-day-darken-5  dark --palette-green-night-base
 * skipped light --palette-slate-day-darken-3  dark --palette-gray-neutral-300
 */
export type Scheme = 'light' | 'dark'

export interface StatusPalette {
  failed: string
  broken: string
  passed: string
  skipped: string
  unknown: string
}

export const STATUS_PALETTE: Record<Scheme, StatusPalette> = {
  light: {
    failed: '#dc2626',
    broken: '#c2410c',
    passed: '#15803d',
    skipped: '#64748b',
    unknown: '#7e22ce',
  },
  dark: {
    failed: '#ffaca5',
    broken: '#fff5b3',
    passed: '#8ef2a0',
    skipped: '#c3cbd4',
    unknown: '#efbcff',
  },
}

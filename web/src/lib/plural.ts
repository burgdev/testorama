/**
 * pluralize(n, noun): the ONE count-line helper (add-ui-page-anatomy,
 * task 1.1, design 2): the headers' `count` prop renders "n noun"
 * through here, so "7 test runs", "1 milestone" and "0 test runs" are
 * spelled one way on every surface. Before it, every list pluralized
 * inline (`{{ n }} test run{{ n === 1 ? '' : 's' }}`), one copy per view.
 *
 * THE FIGURE rides toLocaleString(), the house count law (STYLEGUIDE.md,
 * the copy laws: "Counts use .tor-nums + toLocaleString()"): the
 * thousands separators follow the reader's locale, as every count in the
 * app already does. THE NOUN is the singular ("test run", "milestone",
 * "widget"): English adds "s" for every count but one, and the sign
 * never matters (-1 test run: the plural follows the magnitude).
 *
 * Domain-free (lib/, below T1): no Vue, no store, no route, so `ui/`
 * may import it under L5 (ui/ imports `@/lib/*` and nothing above).
 */
export interface CountSpec {
  /** the figure */
  n: number
  /** the SINGULAR noun: "test run", "milestone", "widget" */
  noun: string
}

export function pluralize(n: number, noun: string): string {
  const word = Math.abs(n) === 1 ? noun : `${noun}s`
  return `${n.toLocaleString()} ${word}`
}

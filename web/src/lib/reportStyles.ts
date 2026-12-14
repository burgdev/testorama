/**
 * Report style URL helpers (openspec add-ui-refactor D0.4): the
 * /report/{style}/ namespace lives SERVER-side (routes_reports.go) — these
 * are the single source of truth for every URL the SPA builds toward it,
 * so the dialog chrome, the pane's expand target, the compare page and the
 * docs can never drift from the served routes.
 *
 * Styles are short nouns, additive route segments:
 *   testorama — OUR composed view (the DEFAULT: the base path serves it
 *               directly, no redirect)
 *   awesome   — the vendored web-awesome app (always available)
 *   compare-awesome-testorama — the dev-only parity page (two frames,
 *               same hash). 'compare' ALONE is a reserved segment for
 *               future comparison features (user decision, D0.4).
 */

/** the style namespace root under a testrun's report mount */
export const styleMount = (testrunId: string, style: string): string =>
  `/testruns/${encodeURIComponent(testrunId)}/report/${style}/`

/** the testorama style mount — SPA visits here REDIRECT onto the
 *  project-scoped report route (ReportRedirectView preserves #rid) */
export const testoramaStyleUrl = (testrunId: string): string => styleMount(testrunId, 'testorama')

/** the vendored awesome app */
export const awesomeStyleUrl = (testrunId: string): string => styleMount(testrunId, 'awesome')

/** the style segment of the dev-only parity page (compare is reserved) */
export const COMPARE_STYLE = 'compare-awesome-testorama'

/** the dev-only parity page — both frames carry the SAME #rid */
export const compareStyleUrl = (testrunId: string, resultId?: string): string =>
  styleMount(testrunId, COMPARE_STYLE) + (resultId ? `#${encodeURIComponent(resultId)}` : '')

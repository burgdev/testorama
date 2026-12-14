/**
 * Report URL helpers (openspec add-ui-refactor → add-report-redesign):
 * the canonical report URL and the per-result deep-link derive from ONE
 * place so every surface that links a report can never drift.
 *
 * add-report-redesign URL law: the report is the project-scoped SPA
 * route /projects/{p}/testruns/{id}/report/ — the selection is the
 * route's own #<result-hash> semantic. The legacy /testruns/{id}/report/
 * mount stays SERVER-side only (the vendored awesome viewer + its data
 * files + artifact negotiation); SPA visits there redirect to this
 * route (ReportRedirectView).
 *
 * add-static-ui: mount URLs carry reportBase() (runtime env, empty =
 * same-origin — the embedded default). Split deployments link report
 * pages on the API origin without a rebuild.
 */
import { reportBase } from '@/lib/runtimeEnv'
import { GENERAL_SPACE } from '@/lib/spaceNav'

/** the app's report route path (SPA router truth) — use through
 *  router.push/resolve, or this helper when a plain href is needed
 *  (share links, window.open). add-spaces-first-class: the space
 *  segment rides the path like every project URL; the default is the
 *  reserved general segment (callers with a known space pass it). */
export const reportRoutePath = (project: string, testrunId: string, spaceId = GENERAL_SPACE): string =>
  `/spaces/${encodeURIComponent(spaceId)}/projects/${encodeURIComponent(project)}/testruns/${encodeURIComponent(testrunId)}/report`

/** per-result deep-link on the report route: the #<result-hash> IS the
 *  selection (the view resolves it against the run, fetch-by-id when the
 *  rid sits beyond the loaded list). */
export const resultReportPath = (project: string, testrunId: string, resultId: string, spaceId = GENERAL_SPACE): string =>
  `${reportRoutePath(project, testrunId, spaceId)}#${encodeURIComponent(resultId)}`

/** the chrome-free standalone single-test page (open-external target) */
export const externalResultPath = (project: string, testrunId: string, resultId: string, spaceId = GENERAL_SPACE): string =>
  `${reportRoutePath(project, testrunId, spaceId)}/external/${encodeURIComponent(resultId)}`

/**
 * LEGACY SERVER MOUNT (kept deliberately): /testruns/{id}/report/ is the
 * server's report namespace — the vendored awesome viewer, synthesized
 * data files and artifact negotiation (spec 06) answer there. SPA visits
 * redirect to the project-scoped route; this URL remains the canonical
 * SERVER mount for open-in-Allure targets and artifact downloads.
 */
export const canonicalServerReportUrl = (testrunId: string): string =>
  `${reportBase()}/testruns/${encodeURIComponent(testrunId)}/report/`

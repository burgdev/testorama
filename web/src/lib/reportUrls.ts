/**
 * Report URL helpers (openspec add-ui-refactor, review finding 6): the
 * canonical standalone report URL and the per-result viewer deep-link are
 * derived from ONE place — TestRunDetailView's dialog chrome and the
 * result pane's expand target must never drift apart.
 *
 * add-static-ui: mount URLs carry reportBase() (runtime env, empty =
 * same-origin — the embedded default). Split deployments link report
 * pages on the API origin without a rebuild.
 */
import { reportBase } from '@/lib/runtimeEnv'

/** canonical standalone report mount (spec: negotiation may serve the
 *  uploaded artifact here instead — the URL stays stable either way) */
export const canonicalReportUrl = (testrunId: string): string =>
  `${reportBase()}/testruns/${encodeURIComponent(testrunId)}/report/`

/** per-result viewer deep-link (the wrapped viewer's native single-test
 *  route on that mount) */
export const resultReportUrl = (testrunId: string, resultId: string): string =>
  `${canonicalReportUrl(testrunId)}#${encodeURIComponent(resultId)}`

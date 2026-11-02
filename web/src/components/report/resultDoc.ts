/**
 * Synthesized per-result doc (openspec add-ui-refactor, web slice 2): the
 * ONE fetch the composed detail pane makes per selection — the same
 * dataset the vendored viewer renders, straight from the per-result
 * viewer mount (internal/reports/synthesize_result.go is the shape's
 * source of truth; verified against a live doc).
 *
 * URL choice: the PER-RESULT mount (`/testruns/{l}/results/{r}/report/`),
 * never the run mount (`/testruns/{l}/report/`) — the run mount is
 * NEGOTIATED (D8: a `report_snapshot` artifact takes it over and its
 * data paths 404), while the per-result mount always synthesizes. The
 * mount's viewerGuard accepts Bearer auth, so the shared api() client
 * works keyed or anonymous.
 *
 * The doc carries (JSON keys as synthesized):
 *   status/name/fullName/start/stop/duration, labels[] + groupedLabels{},
 *   parameters[], links[], error{message,trace} (failed/broken only),
 *   steps[] (recursive; attachment children ride `steps` with
 *   type:'attachment' + link{id,…}), attachments[] ({used, link{…}}),
 *   retries[], history[], breadcrumbs[][], and the `testorama` block
 *   {project, caseId, metrics[]} the sparkline slot reads.
 */
import { api } from '@/api/client'
import type { ResultDetail } from '@/api/types'

/** the per-result viewer mount root (never negotiated — see header) */
export const resultMountBase = (testrunId: string, resultId: string): string =>
  `/testruns/${encodeURIComponent(testrunId)}/results/${encodeURIComponent(resultId)}/report`

/** the ONE doc fetch URL: the synthesized single-result dataset */
export const resultDocUrl = (testrunId: string, resultId: string): string =>
  `${resultMountBase(testrunId, resultId)}/data/test-results/${encodeURIComponent(resultId)}.json`

/**
 * Attachment bytes URL: bare blob hash under the per-result mount (the
 * server serves exactly this shape — the vendored build's
 * `data/attachments/{hash}.png?attachment` variant is the viewer-open bug
 * we fix by composing: OUR urls are always bare-hash).
 */
export const attachmentUrl = (testrunId: string, resultId: string, hash: string): string =>
  `${resultMountBase(testrunId, resultId)}/data/attachments/${encodeURIComponent(hash)}`

/** fetch the doc (throws ApiError — the pane renders error/retry states) */
export function fetchResultDoc(testrunId: string, resultId: string): Promise<ResultDetail> {
  return api<ResultDetail>(resultDocUrl(testrunId, resultId))
}

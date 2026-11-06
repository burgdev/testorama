/**
 * Synthesized per-result doc (openspec add-ui-refactor, web slice 2;
 * re-pointed at the canonical v1 document endpoint by add-offline-report
 * task 3): the ONE fetch the composed detail pane makes per selection
 * — the same dataset the vendored viewer renders (internal/reports/
 * synthesize_result.go is the shape's source of truth; verified against
 * a live doc; the API route serves those bytes byte-identically).
 *
 * URL choice (add-offline-report task 3): the public v1 API route
 * /api/v1/projects/{p}/testruns/{run}/results/{rid}/document — OUR
 * canonical surface (scope results:read, project isolation), which
 * also carries the synthesis ETag + Cache-Control: a revisit within the
 * cache window is served from the browser HTTP cache, and after it the
 * revalidation is a free 304 (If-None-Match) — the lazy-fetch gain. The
 * shared api() client works keyed or anonymous exactly like every
 * other v1 call. The per-result MOUNT routes below stay for ELEMENT
 * urls (img src, download href) and the vendored shell — additive, not
 * replaced.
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
import { reportBase } from '@/lib/runtimeEnv'
import type { ResultDetail } from '@/api/types'

/** the RELATIVE per-result mount path — the ELEMENT-url core (img src,
 *  download href). api() and apiBlob() prepend their own base, so these
 *  MUST stay relative (a reportBase()-prefixed string would
 *  double-prefix through them). The doc FETCH no longer rides this
 *  mount (the v1 document endpoint above owns it) — it remains the
 *  byte stream + shell surface the vendored viewer needs. */
const resultMountPath = (testrunId: string, resultId: string): string =>
  `/testruns/${encodeURIComponent(testrunId)}/results/${encodeURIComponent(resultId)}/report`

/** the per-result viewer mount root for ELEMENT use (img src, download
 *  href) — ABSOLUTE-ORIGIN-SAFE through reportBase() (openspec
 *  add-static-ui, static-UI review finding 2): in split deployments the
 *  static host serves the SPA while the REPORT mounts live on the
 *  Testorama origin — relative element URLs would hit the static host
 *  and return index.html. Never feed this to api()/apiBlob(). */
export const resultMountBase = (testrunId: string, resultId: string): string =>
  `${reportBase()}${resultMountPath(testrunId, resultId)}`

/** the ONE doc fetch URL: the canonical v1 per-result document endpoint
 *  — byte-identical to the mount's data/test-results/{rid}.json, with
 *  the synthesis ETag (If-None-Match 304 on revisit) */
export const resultDocUrl = (project: string, testrunId: string, resultId: string): string =>
  `/api/v1/projects/${encodeURIComponent(project)}/testruns/${encodeURIComponent(testrunId)}/results/${encodeURIComponent(resultId)}/document`

/**
 * Attachment bytes URL: bare blob hash under the per-result mount (the
 * server serves exactly this shape — the vendored build's
 * `data/attachments/{hash}.png?attachment` variant is the viewer-open bug
 * we fix by composing: OUR urls are always bare-hash). FETCH path —
 * relative (apiBlob prefixes its base); for element src/href use
 * resultMountBase + this path suffix or the blob objectURL.
 */
export const attachmentUrl = (testrunId: string, resultId: string, hash: string): string =>
  `${resultMountPath(testrunId, resultId)}/data/attachments/${encodeURIComponent(hash)}`

/** fetch the doc (throws ApiError — the pane renders error/retry states) */
export function fetchResultDoc(project: string, testrunId: string, resultId: string): Promise<ResultDetail> {
  return api<ResultDetail>(resultDocUrl(project, testrunId, resultId))
}

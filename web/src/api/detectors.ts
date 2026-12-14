/**
 * The JS detector authoring API (openspec add-js-detector-runtime, Zone F:
 * the typed client behind the Settings > Detectors surface). The eight
 * routes under the VANTAGE project (design.md, the HTTP contract record):
 *
 *   GET    /api/v1/projects/{project}/detectors                 list + capabilities
 *   POST   /api/v1/projects/{project}/detectors                 create: meta + the first draft (201)
 *   GET    /api/v1/projects/{project}/detectors/{id}            the row + the generations trail
 *   PATCH   /api/v1/projects/{project}/detectors/{id}            meta update
 *   DELETE /api/v1/projects/{project}/detectors/{id}            soft delete (204)
 *   POST   /api/v1/projects/{project}/detectors/{id}/drafts     a new generation (201)
 *   POST   /api/v1/projects/{project}/detectors/{id}/preview    200 | 422 | 429
 *   POST   /api/v1/projects/{project}/detectors/{id}/activate   200
 *
 * THE PREVIEW IS THE ONE VERB THAT NEEDS THE RAW RESPONSE: its refusals
 * carry what the generic client's ApiError drops — the 422's report body
 * (`preview` beside the code) and the 429's `Retry-After` header. The
 * preview verb reads them here and normalizes everything else exactly as
 * `client.ts` does (the same code/message/guidance triple, the same 401
 * event, the same network fallback); the other seven ride `api()`.
 *
 * THE ERROR CODES the surface keys on (each rendered in product words by
 * the components, never shown raw): js_detectors_off (409, the kill
 * switch), detector_preview_nondeterministic (422),
 * detector_preview_rate_limited (429), forbidden (403, authorship),
 * detector-not-found (404), detector-taken (409, a duplicate key),
 * detector_registry_unavailable (503), js_runtime_unavailable (503).
 */
import { ApiError, api, buildUrl, storedKey } from './client'
import type {
  Detector,
  DetectorActivationResponse,
  DetectorCreateInput,
  DetectorGeneration,
  DetectorListResponse,
  DetectorMetaInput,
  DetectorPreview,
} from './types'

const listPath = (project: string): string => `/api/v1/projects/${encodeURIComponent(project)}/detectors`
const rowPath = (project: string, id: string): string => `${listPath(project)}/${encodeURIComponent(id)}`

/** the tier-scoped list: what the caller could author + the tiers they may */
export async function listDetectors(project: string, tier?: string): Promise<DetectorListResponse> {
  return api<DetectorListResponse>(listPath(project), { params: { tier } })
}

/** the row with its generations trail (oldest first; the stored code on each) */
export async function getDetector(project: string, id: string): Promise<Detector> {
  const out = await api<{ data: Detector }>(rowPath(project, id))
  return out.data
}

/** create: the meta and the first draft generation in one transaction */
export async function createDetector(project: string, input: DetectorCreateInput): Promise<Detector> {
  const out = await api<{ data: Detector }>(listPath(project), { method: 'POST', body: input })
  return out.data
}

/** patch the meta (name, description, config schema) */
export async function updateDetectorMeta(project: string, id: string, input: DetectorMetaInput): Promise<Detector> {
  const out = await api<{ data: Detector }>(rowPath(project, id), { method: 'PATCH', body: input })
  return out.data
}

/** soft delete: the key frees, the trail survives as the audit record */
export async function deleteDetector(project: string, id: string): Promise<void> {
  await api<void>(rowPath(project, id), { method: 'DELETE' })
}

/** mint a new generation (the previous draft retires in the same transaction) */
export async function saveDetectorDraft(project: string, id: string, code: string): Promise<DetectorGeneration> {
  const out = await api<{ data: DetectorGeneration }>(`${rowPath(project, id)}/drafts`, { method: 'POST', body: { code } })
  return out.data
}

/** activate the current draft (or the named generation): the authorship
 *  re-check, the audit row and the org admins' notification land here */
export async function activateDetector(project: string, id: string, generationId = ''): Promise<DetectorActivationResponse> {
  return api<DetectorActivationResponse>(`${rowPath(project, id)}/activate`, { method: 'POST', body: { generationId } })
}

/** the preview's three lawful answers: it ran, the two passes disagreed
 *  (422, the report rides along), or the org's one preview slot is taken
 *  (429, the retry interval in whole seconds). Every other status throws
 *  the client's ApiError. */
export type DetectorPreviewAnswer =
  | { kind: 'ok'; preview: DetectorPreview }
  | { kind: 'nondeterministic'; preview: DetectorPreview | null; message: string; guidance?: string }
  | { kind: 'rate-limited'; retryAfter: number }

export async function previewDetector(project: string, id: string, generationId = ''): Promise<DetectorPreviewAnswer> {
  const resp = await previewRequest(`${rowPath(project, id)}/preview`, { generationId })
  if (resp.status === 200) {
    const out = (await resp.json()) as { data: DetectorPreview }
    return { kind: 'ok', preview: out.data }
  }
  if (resp.status === 422) {
    // THE 422's body: the code, the message, the guidance and the REPORT
    // (the two differing keys) under `preview`
    const body = (await resp.json().catch(() => null)) as (Record<string, unknown> & { preview?: DetectorPreview }) | null
    return {
      kind: 'nondeterministic',
      preview: body?.preview ?? null,
      message: typeof body?.message === 'string' ? body.message : '',
      guidance: typeof body?.guidance === 'string' ? body.guidance : undefined,
    }
  }
  if (resp.status === 429) {
    const header = Number(resp.headers.get('Retry-After'))
    return { kind: 'rate-limited', retryAfter: Number.isFinite(header) && header > 0 ? Math.ceil(header) : 1 }
  }
  throw await toApiError(resp)
}

/** the preview verb's own fetch: the client's request shape (the Bearer
 *  slot, the cookie session, the network fallback) without its ok-check */
async function previewRequest(path: string, body: unknown): Promise<Response> {
  const headers: Record<string, string> = { 'Content-Type': 'application/json' }
  const key = storedKey()
  if (key) headers.Authorization = `Bearer ${key}`
  try {
    return await fetch(buildUrl(path), {
      method: 'POST',
      headers,
      body: JSON.stringify(body),
      credentials: 'include',
    })
  } catch (err) {
    if ((err as Error).name === 'AbortError') throw err
    throw new ApiError(0, 'network', 'Testorama is unreachable', 'Check the server is running and reload.')
  }
}

/** the client's error normalization, mirrored (client.ts owns the
 *  original; this is the one verb that reads the response itself) */
async function toApiError(resp: Response): Promise<ApiError> {
  let body: { error?: string; message?: string; guidance?: string } | undefined
  try {
    body = (await resp.json()) as typeof body
  } catch {
    /* non-JSON error body */
  }
  if (resp.status === 401) window.dispatchEvent(new CustomEvent('tor:unauthorized'))
  return new ApiError(
    resp.status,
    body?.error ?? `http-${resp.status}`,
    body?.message ?? `Request failed with status ${resp.status}`,
    body?.guidance,
  )
}

/** the kill switch's 409 (create/draft/preview/activate while the runtime is off) */
export function isRuntimeOff(err: unknown): boolean {
  return typeof err === 'object' && err !== null && (err as { code?: unknown }).code === 'js_detectors_off'
}

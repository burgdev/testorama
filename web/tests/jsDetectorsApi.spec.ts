/**
 * The JS detector authoring client (openspec add-js-detector-runtime, Zone
 * F): web/src/api/detectors.ts against the WIRE.
 *
 * Seven verbs ride the generic client; the eighth, the preview, reads the
 * raw response itself because its refusals carry what the generic client
 * drops: the 422's report body and the 429's Retry-After header. These
 * tests pin the exact paths, methods and bodies the server's routes
 * expect (internal/server/routes_detectors.go) and the three lawful
 * answers of the preview.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

const apiMock = vi.hoisted(() => vi.fn())
vi.mock('@/api/client', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@/api/client')>()
  // the real ApiError / buildUrl / storedKey: only the request is a mock
  return { ...actual, api: apiMock }
})

const { ApiError } = await import('@/api/client')
const {
  activateDetector,
  createDetector,
  deleteDetector,
  getDetector,
  isRuntimeOff,
  listDetectors,
  previewDetector,
  saveDetectorDraft,
  updateDetectorMeta,
} = await import('@/api/detectors')

const fetchMock = vi.fn()
const json = (status: number, body: unknown, headers: Record<string, string> = {}): Response =>
  new Response(JSON.stringify(body), { status, headers: { 'content-type': 'application/json', ...headers } })

const PREVIEW = { detectorId: 'det_1', generationId: 'dgn_1', n: 3, baseline: 'none', mergeCount: 2, splitCount: 0, samples: [], mismatched: false }

beforeEach(() => {
  apiMock.mockReset()
  fetchMock.mockReset()
  vi.stubGlobal('fetch', fetchMock)
})
afterEach(() => vi.unstubAllGlobals())

describe('the seven verbs ride the generic client with the exact contract', () => {
  it('list: the vantage project, ?tier= narrows', async () => {
    apiMock.mockResolvedValue({ data: [], capabilities: { org: false, space: false, project: true } })
    expect(await listDetectors('checkout', 'org')).toEqual({ data: [], capabilities: { org: false, space: false, project: true } })
    expect(apiMock).toHaveBeenCalledWith('/api/v1/projects/checkout/detectors', { params: { tier: 'org' } })
  })

  it('get, update, delete: {id} unwrapped; the delete is the 204 no-body', async () => {
    apiMock.mockResolvedValueOnce({ data: { id: 'det_1' } }).mockResolvedValueOnce({ data: { id: 'det_1', name: 'x' } }).mockResolvedValueOnce(undefined)
    expect(await getDetector('checkout', 'det_1')).toEqual({ id: 'det_1' })
    expect(await updateDetectorMeta('checkout', 'det_1', { name: 'x' })).toEqual({ id: 'det_1', name: 'x' })
    await deleteDetector('checkout', 'det_1')
    expect(apiMock).toHaveBeenNthCalledWith(1, '/api/v1/projects/checkout/detectors/det_1')
    expect(apiMock).toHaveBeenNthCalledWith(2, '/api/v1/projects/checkout/detectors/det_1', { method: 'PATCH', body: { name: 'x' } })
    expect(apiMock).toHaveBeenNthCalledWith(3, '/api/v1/projects/checkout/detectors/det_1', { method: 'DELETE' })
  })

  it('create and draft post the stored bytes; the {id} segment is URL-encoded', async () => {
    apiMock.mockResolvedValue({ data: { id: 'det_1' } })
    await createDetector('checkout', { tier: 'project', slug: 'a', name: 'A', description: '', configSchema: '', code: 'function key(r) { return r }\n' })
    await saveDetectorDraft('checkout', 'DET-1/x', 'x')
    await activateDetector('checkout', 'det_1', 'dgn_9')
    expect(apiMock).toHaveBeenNthCalledWith(1, '/api/v1/projects/checkout/detectors', {
      method: 'POST',
      body: { tier: 'project', slug: 'a', name: 'A', description: '', configSchema: '', code: 'function key(r) { return r }\n' },
    })
    expect(apiMock).toHaveBeenNthCalledWith(2, '/api/v1/projects/checkout/detectors/DET-1%2Fx/drafts', { method: 'POST', body: { code: 'x' } })
    expect(apiMock).toHaveBeenNthCalledWith(3, '/api/v1/projects/checkout/detectors/det_1/activate', { method: 'POST', body: { generationId: 'dgn_9' } })
  })
})

describe('the preview reads the raw response: its three lawful answers', () => {
  it('200: the report under {data}', async () => {
    fetchMock.mockResolvedValue(json(200, { data: PREVIEW }))
    expect(await previewDetector('checkout', 'det_1')).toEqual({ kind: 'ok', preview: PREVIEW })
    const [url, init] = fetchMock.mock.calls[0] as unknown as [URL, RequestInit]
    expect(url.href).toContain('/api/v1/projects/checkout/detectors/det_1/preview')
    expect(init.method).toBe('POST')
    expect(init.body).toBe('{"generationId":""}')
    expect(init.credentials).toBe('include')
  })

  it("422: the code, the message, the guidance AND the report (the two keys)", async () => {
    const report = { ...PREVIEW, mismatched: true, mismatch: { resultId: 'res_1', orderedKey: 'a', shuffledKey: 'b' } }
    fetchMock.mockResolvedValue(
      json(422, { status: 422, error: 'detector_preview_nondeterministic', message: 'the shuffled pass disagreed', guidance: 'fix it', preview: report }),
    )
    expect(await previewDetector('checkout', 'det_1')).toEqual({
      kind: 'nondeterministic',
      preview: report,
      message: 'the shuffled pass disagreed',
      guidance: 'fix it',
    })
  })

  it('422 without a JSON body: still the nondeterministic answer, the report absent', async () => {
    fetchMock.mockResolvedValue(new Response('<html>', { status: 422 }))
    expect(await previewDetector('checkout', 'det_1')).toEqual({ kind: 'nondeterministic', preview: null, message: '', guidance: undefined })
  })

  it('429: the Retry-After header in whole seconds; a missing or odd header reads as 1s', async () => {
    fetchMock.mockResolvedValueOnce(json(429, { error: 'detector_preview_rate_limited' }, { 'Retry-After': '7' }))
    expect(await previewDetector('checkout', 'det_1')).toEqual({ kind: 'rate-limited', retryAfter: 7 })
    fetchMock.mockResolvedValueOnce(json(429, { error: 'detector_preview_rate_limited' }))
    expect(await previewDetector('checkout', 'det_1')).toEqual({ kind: 'rate-limited', retryAfter: 1 })
    fetchMock.mockResolvedValueOnce(json(429, {}, { 'Retry-After': '2.4' }))
    expect(await previewDetector('checkout', 'det_1')).toEqual({ kind: 'rate-limited', retryAfter: 3 })
  })
})

describe('every other preview status throws the client error, normalized the same way', () => {
  it('409 js_detectors_off: the code the surface keys on', async () => {
    fetchMock.mockResolvedValue(json(409, { status: 409, error: 'js_detectors_off', message: 'the JS detector runtime is off', guidance: 'an operator flips it' }))
    const err = await previewDetector('checkout', 'det_1').catch((e: unknown) => e)
    expect(err).toBeInstanceOf(ApiError)
    expect(err).toMatchObject({ status: 409, code: 'js_detectors_off', message: 'the JS detector runtime is off', guidance: 'an operator flips it' })
    expect(isRuntimeOff(err)).toBe(true)
    expect(isRuntimeOff(null)).toBe(false)
    expect(isRuntimeOff({ code: 'forbidden' })).toBe(false)
  })

  it('401: the unauthorized window event, then the error', async () => {
    fetchMock.mockResolvedValue(json(401, { status: 401, error: 'unauthorized', message: 'no' }))
    const seen: unknown[] = []
    window.addEventListener('tor:unauthorized', (ev) => seen.push(ev))
    await expect(previewDetector('checkout', 'det_1')).rejects.toMatchObject({ status: 401, code: 'unauthorized' })
    expect(seen).toHaveLength(1)
  })

  it('a server the browser cannot reach: the network fallback', async () => {
    fetchMock.mockRejectedValue(new TypeError('fetch failed'))
    await expect(previewDetector('checkout', 'det_1')).rejects.toMatchObject({ status: 0, code: 'network' })
  })

  it('a non-JSON error body still names the status', async () => {
    fetchMock.mockResolvedValue(new Response('nope', { status: 503 }))
    await expect(previewDetector('checkout', 'det_1')).rejects.toMatchObject({ status: 503, code: 'http-503' })
  })
})

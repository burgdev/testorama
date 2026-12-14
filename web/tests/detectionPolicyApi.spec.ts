/**
 * The detection policy typed client (openspec add-policy-picker, task 7;
 * design.md §3): the two project-scoped reads pin their exact paths (the
 * effective read, the candidates read with plane=project) and the client's
 * error normalization rides through untouched (a refusal keeps its code,
 * message and guidance; a dead server is the `network` error).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ApiError } from '@/api/client'
import { getDetectionPolicy, listPolicyCandidates } from '@/api/detectionPolicy'

const fetchMock = vi.fn()
beforeEach(() => {
  fetchMock.mockReset()
  vi.stubGlobal('fetch', fetchMock)
})
afterEach(() => {
  vi.unstubAllGlobals()
})

const ok = (body: unknown): Response => new Response(JSON.stringify({ data: body }), { status: 200, headers: { 'Content-Type': 'application/json' } })

describe('the two reads', () => {
  it('the effective read: GET /api/v1/projects/<id>/detection-policy, the envelope unwrapped', async () => {
    fetchMock.mockResolvedValue(ok({ plane: 'project', fields: {}, layers: [], ignored: [], vocabulary: { types: [], fallbacks: [], jsFamily: { role: 'primary', confidence: 'high' } }, limits: { enabledMax: 16, asyncMax: 8, valueBytesMax: 4096 }, rewrite: null }))
    const out = await getDetectionPolicy('checkout')
    expect(out.plane).toBe('project')
    expect(fetchMock).toHaveBeenCalledTimes(1)
    const [url, init] = fetchMock.mock.calls[0]! as [URL, RequestInit]
    expect(String(url)).toBe('http://localhost:3000/api/v1/projects/checkout/detection-policy')
    expect(init.method).toBe('GET')
  })

  it('the project id is encoded, never spliced', async () => {
    fetchMock.mockResolvedValue(ok({ plane: 'project' }))
    await getDetectionPolicy('a/b c')
    expect(String((fetchMock.mock.calls[0]! as [URL])[0])).toBe('http://localhost:3000/api/v1/projects/a%2Fb%20c/detection-policy')
  })

  it('the candidates read: GET …/detection-policy/candidates?plane=project', async () => {
    fetchMock.mockResolvedValue(
      new Response(JSON.stringify({ data: [{ id: 'det_1', type: 'js:p.x' }], plane: 'project', runtime: false }), { status: 200, headers: { 'Content-Type': 'application/json' } }),
    )
    const out = await listPolicyCandidates('checkout')
    expect(out.data[0]!.type).toBe('js:p.x')
    expect(out.runtime).toBe(false)
    const url = (fetchMock.mock.calls[0]! as [URL])[0]
    expect(url.pathname).toBe('/api/v1/projects/checkout/detection-policy/candidates')
    expect(url.search).toBe('?plane=project')
  })
})

describe('the error normalization rides through', () => {
  it('a refusal keeps the server code, message and guidance', async () => {
    fetchMock.mockResolvedValue(
      new Response(JSON.stringify({ error: 'project-not-found', message: 'no such project', guidance: 'Pick a project that exists.' }), { status: 404, headers: { 'Content-Type': 'application/json' } }),
    )
    const err = await getDetectionPolicy('nope').catch((e: unknown) => e)
    expect(err).toBeInstanceOf(ApiError)
    expect((err as ApiError).status).toBe(404)
    expect((err as ApiError).code).toBe('project-not-found')
    expect((err as ApiError).message).toBe('no such project')
    expect((err as ApiError).guidance).toBe('Pick a project that exists.')
  })

  it('the honest 400 of another plane surfaces as bad-plane', async () => {
    fetchMock.mockResolvedValue(
      new Response(JSON.stringify({ error: 'bad-plane', message: 'plane space is not served' }), { status: 400, headers: { 'Content-Type': 'application/json' } }),
    )
    const err = await listPolicyCandidates('checkout', 'project').catch((e: unknown) => e)
    expect((err as ApiError).code).toBe('bad-plane')
  })

  it('an unreachable server is the client\'s network error', async () => {
    fetchMock.mockRejectedValue(new TypeError('Failed to fetch'))
    const err = await getDetectionPolicy('checkout').catch((e: unknown) => e)
    expect(err).toBeInstanceOf(ApiError)
    expect((err as ApiError).status).toBe(0)
    expect((err as ApiError).code).toBe('network')
  })
})

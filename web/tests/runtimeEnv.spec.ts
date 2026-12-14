/**
 * Runtime env reader spec (openspec: add-static-ui).
 *
 * The contract under test is the spec's safety clause: EMPTY values
 * mean same-origin — identical URLs to the embedded-binary UI — while a
 * rewritten /env.js retargets the API client and report links without a
 * rebuild. Everything that is not a clean absolute http(s) base must
 * degrade to same-origin, including the unrewritten @@…@@ placeholders
 * an embedded deployment serves verbatim.
 */
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { api, storeKey } from '@/api/client'
import { apiBase, readRuntimeEnv, reportBase } from '@/lib/runtimeEnv'
import { canonicalServerReportUrl, externalResultPath, reportRoutePath, resultReportPath } from '@/lib/reportUrls'

type Env = { apiUrl?: unknown; reportUrl?: unknown }

function setEnv(env: Env | undefined): void {
  if (env === undefined) delete window.__TESTORAMA_RUNTIME_ENV__
  else window.__TESTORAMA_RUNTIME_ENV__ = env
}

/** the same resolution the API client performs (client.ts request()) */
function resolve(path: string): string {
  return new URL(apiBase() + path, window.location.origin).href
}

beforeEach(() => {
  setEnv(undefined)
})

describe('readRuntimeEnv sanitization', () => {
  it('missing env file / global → all-empty (embedded default)', () => {
    expect(readRuntimeEnv()).toEqual({ apiUrl: '', reportUrl: '' })
  })

  it('accepts absolute http(s) bases and strips trailing slashes', () => {
    setEnv({ apiUrl: 'https://api.example.test', reportUrl: 'http://reports.example.test///' })
    expect(readRuntimeEnv()).toEqual({
      apiUrl: 'https://api.example.test',
      reportUrl: 'http://reports.example.test',
    })
  })

  it('unrewritten @@placeholders@@ degrade to same-origin', () => {
    // what an embedded binary or a static host serves verbatim
    setEnv({ apiUrl: '@@TESTORAMA_API_URL@@', reportUrl: '@@TESTORAMA_REPORT_URL@@' })
    expect(readRuntimeEnv()).toEqual({ apiUrl: '', reportUrl: '' })
  })

  it('rejects everything that is not an absolute http(s) base', () => {
    for (const bad of ['', '   ', 'ftp://api.example.test', 'api.example.test', '/api', 42, null, {}, true]) {
      setEnv({ apiUrl: bad, reportUrl: bad })
      expect(readRuntimeEnv(), `value ${JSON.stringify(bad)}`).toEqual({ apiUrl: '', reportUrl: '' })
    }
  })
})

describe('reportBase fallback', () => {
  it('falls back to apiBase (the mounts live on the API server)', () => {
    setEnv({ apiUrl: 'https://api.example.test' })
    expect(reportBase()).toBe('https://api.example.test')
  })

  it('an explicit reportUrl wins over apiBase', () => {
    setEnv({ apiUrl: 'https://api.example.test', reportUrl: 'https://reports.example.test' })
    expect(reportBase()).toBe('https://reports.example.test')
  })
})

describe('same-origin URLs are byte-identical to the embedded UI', () => {
  it('API paths resolve against the page origin', () => {
    expect(resolve('/api/v1/projects')).toBe(`${window.location.origin}/api/v1/projects`)
  })

  it('report links stay the bare mount paths; SPA routes are pure paths (the static host owns them)', () => {
    expect(canonicalServerReportUrl('run 1')).toBe('/testruns/run%201/report/')
    expect(reportRoutePath('p', 'r')).toBe('/spaces/general/projects/p/testruns/r/report')
    expect(resultReportPath('p', 'r', 'c')).toBe('/spaces/general/projects/p/testruns/r/report#c')
    expect(externalResultPath('p', 'r', 'c')).toBe('/spaces/general/projects/p/testruns/r/report/external/c')
  })
})

describe('split deployment URLs', () => {
  it('API paths resolve against the configured API origin', () => {
    setEnv({ apiUrl: 'https://api.example.test' })
    expect(resolve('/api/v1/projects')).toBe('https://api.example.test/api/v1/projects')
  })

  it('report links carry the report base (apiUrl fallback included); SPA routes never do', () => {
    setEnv({ apiUrl: 'https://api.example.test' })
    expect(canonicalServerReportUrl('r')).toBe('https://api.example.test/testruns/r/report/')
    setEnv({ apiUrl: 'https://api.example.test', reportUrl: 'https://reports.example.test' })
    expect(canonicalServerReportUrl('r')).toBe('https://reports.example.test/testruns/r/report/')
    expect(reportRoutePath('p', 'r')).toBe('/spaces/general/projects/p/testruns/r/report')
  })
})

describe('API client routes through apiBase', () => {
  it('fetches the configured origin with the bearer key', async () => {
    setEnv({ apiUrl: 'https://api.example.test' })
    storeKey('k-test')
    const fetchMock = vi.fn().mockResolvedValue(
      new Response(JSON.stringify({ data: [] }), { status: 200 }),
    )
    vi.stubGlobal('fetch', fetchMock)
    try {
      await api('/api/v1/projects/p/testruns')
      expect(fetchMock).toHaveBeenCalledExactlyOnceWith(
        new URL('https://api.example.test/api/v1/projects/p/testruns'),
        expect.objectContaining({ headers: { Authorization: 'Bearer k-test' } }),
      )
    } finally {
      vi.unstubAllGlobals()
      storeKey('')
    }
  })

  it('same-origin default hits the page origin', async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      new Response(JSON.stringify({ data: [] }), { status: 200 }),
    )
    vi.stubGlobal('fetch', fetchMock)
    try {
      await api('/api/v1/projects')
      const called = fetchMock.mock.calls[0]![0] as URL
      expect(called.href).toBe(`${window.location.origin}/api/v1/projects`)
    } finally {
      vi.unstubAllGlobals()
    }
  })
})

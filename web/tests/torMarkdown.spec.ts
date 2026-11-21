/**
 * TorMarkdown component specs (openspec fix-case-view task 1): the
 * resolver chips (unique → router link with the full id in the title;
 * ambiguous → the ambiguous chip; unresolved → a plain chip), the
 * attachment image resolution through the blob lane (with the honest
 * missing chip), and the internal routing of entity links.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

const apiMock = vi.fn()
const apiBlobMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  apiBlob: (...a: unknown[]) => apiBlobMock(...a),
  storedKey: () => '',
}))

const pushMock = vi.fn()
const resolveMock = vi.fn()
const { routeState } = vi.hoisted(() => ({
  routeState: {
    params: { project: 'demo', spaceId: 'general' } as Record<string, string>,
    query: {} as Record<string, string>,
  },
}))
vi.mock('vue-router', () => ({
  useRoute: () => routeState,
  useRouter: () => ({
    push: pushMock,
    replace: vi.fn(),
    // the resolved-href binding (fix #1 of the review): the mock must
    // answer resolve() or TorMarkdown's href binding throws and the
    // suite exits 1 on unhandled rejections
    resolve: resolveMock,
  }),
}))

import TorMarkdown from '@/components/markdown/TorMarkdown.vue'
import { resetRefCacheForTests } from '@/lib/markdown/resolve'
import type { CommentAttachment } from '@/api/types'

function att(name: string, hash: string, over: Partial<CommentAttachment> = {}): CommentAttachment {
  return { name, hash, size: 10, mime: 'image/png', ref: `blobs/${hash}`, ...over }
}

beforeEach(() => {
  setActivePinia(createPinia())
  resetRefCacheForTests()
  apiMock.mockReset()
  apiBlobMock.mockReset()
  pushMock.mockReset()
  resolveMock.mockReset()
  resolveMock.mockImplementation((t: unknown) => ({
    href: `#resolved:${JSON.stringify(t)}`,
  }))
})

afterEach(() => {
  vi.restoreAllMocks()
})

describe('the autolink chips resolve through the batch resolver', () => {
  it('a unique token becomes a router link titled with the full id', async () => {
    apiMock.mockResolvedValue({
      data: { refs: { 'RUN-AAAAAAA': { id: 'run_01M6VZA2NM02VB4BP69AAAAAAA', count: 1 } } },
    })
    const w = mount(TorMarkdown, {
      props: { body: 'see RUN-AAAAAAA', project: 'demo' },
    })
    await flushPromises()
    expect(apiMock).toHaveBeenCalledTimes(1)
    const url = apiMock.mock.calls[0][0] as string
    expect(url).toContain('/api/v1/projects/demo/resolve')
    const a = w.element.querySelector('a[data-ref]') as HTMLAnchorElement
    expect(a.dataset.state).toBe('resolved')
    expect(a.title).toBe('run_01M6VZA2NM02VB4BP69AAAAAAA')
    expect(a.dataset.paramsId).toBe('run_01M6VZA2NM02VB4BP69AAAAAAA')
  })

  it('an ambiguous token renders the ambiguous chip, no href', async () => {
    apiMock.mockResolvedValue({
      data: { refs: { 'DFC-BBBBBBB': { id: '', count: 2 } } },
    })
    const w = mount(TorMarkdown, { props: { body: 'which DFC-BBBBBBB?', project: 'demo' } })
    await flushPromises()
    const a = w.element.querySelector('a[data-ref]') as HTMLAnchorElement
    expect(a.dataset.state).toBe('ambiguous')
    expect(a.getAttribute('href')).toBeNull()
    expect(a.title).toContain('matches 2')
  })

  it('an unresolved token stays a plain chip', async () => {
    apiMock.mockResolvedValue({ data: { refs: {} } })
    const w = mount(TorMarkdown, { props: { body: 'mystery RUN-ZZZZZZZ', project: 'demo' } })
    await flushPromises()
    const a = w.element.querySelector('a[data-ref]') as HTMLAnchorElement
    expect(a.dataset.state).toBe('unresolved')
    expect(a.getAttribute('href')).toBeNull()
  })

  it('a resolver outage degrades to plain chips (no error surface)', async () => {
    apiMock.mockRejectedValue(new Error('boom'))
    const w = mount(TorMarkdown, { props: { body: 'RUN-QQQQQQQ', project: 'demo' } })
    await flushPromises()
    const a = w.element.querySelector('a[data-ref]') as HTMLAnchorElement
    expect(a.dataset.state).toBe('unresolved')
  })

  it('repeat tokens in one page resolve once (the batch cache)', async () => {
    apiMock.mockResolvedValue({ data: { refs: {} } })
    mount(TorMarkdown, { props: { body: 'RUN-AAAAAAA', project: 'demo' } })
    mount(TorMarkdown, { props: { body: 'RUN-AAAAAAA again', project: 'demo' } })
    await flushPromises()
    expect(apiMock).toHaveBeenCalledTimes(1)
  })
})

describe('attachment images', () => {
  it('resolve through apiBlob with the comment context', async () => {
    apiBlobMock.mockResolvedValue(new Blob(['x'], { type: 'image/png' }))
    const w = mount(TorMarkdown, {
      props: {
        body: '![shot](attachment:shot.png)',
        project: 'demo',
        caseId: 'c1',
        commentId: 'm1',
        attachments: [att('shot.png', 'a'.repeat(64))],
      },
    })
    await flushPromises()
    expect(apiBlobMock).toHaveBeenCalledWith(
      `/api/v1/projects/demo/testcases/c1/comments/m1/attachments/${'a'.repeat(64)}`,
    )
    const img = w.element.querySelector('img[data-att]') as HTMLImageElement
    expect(img.src).toMatch(/^blob:/)
  })

  it('a missing blob degrades to the honest chip', async () => {
    const w = mount(TorMarkdown, {
      props: {
        body: '![gone](attachment:gone.png)',
        project: 'demo',
        caseId: 'c1',
        commentId: 'm1',
        attachments: [att('gone.png', 'b'.repeat(64), { missing: true, ref: '' })],
      },
    })
    await flushPromises()
    expect(w.element.querySelector('img')).toBeNull()
    expect(w.element.textContent).toContain('gone.png (attachment missing)')
  })

  it('the editor preview resolves from the local files (no upload)', async () => {
    const file = new File(['x'], 'draft.png', { type: 'image/png' })
    const w = mount(TorMarkdown, {
      props: {
        body: '![draft](attachment:draft.png)',
        project: 'demo',
        localFiles: new Map([['draft.png', file]]),
      },
    })
    await flushPromises()
    expect(apiBlobMock).not.toHaveBeenCalled()
    const img = w.element.querySelector('img[data-att]') as HTMLImageElement
    expect(img.src).toMatch(/^blob:/)
  })
})

describe('internal routing', () => {
  it('a shortened run URL routes through the SPA router with the hash', async () => {
    const url = 'http://127.0.0.1:8670/spaces/general/projects/demo/testruns/run_01M7XG2H46V3W4RHHX8RPCXF0G/report#res_01M7XG2H52HA6C7BVDYRT0F4T2'
    const w = mount(TorMarkdown, { props: { body: `see ${url}`, project: 'demo' } })
    await flushPromises()
    const a = w.element.querySelector('a[data-tor-link="internal"]') as HTMLAnchorElement
    expect(a.textContent).toContain('RUN-RPCXF0G')
    await a.click()
    expect(pushMock).toHaveBeenCalledWith({
      name: 'testrun-report',
      params: { spaceId: 'general', project: 'demo', testrunId: 'run_01M7XG2H46V3W4RHHX8RPCXF0G' },
      hash: '#res_01M7XG2H52HA6C7BVDYRT0F4T2',
    })
  })

  it('a resolved chip routes on click', async () => {
    apiMock.mockResolvedValue({
      data: { refs: { 'CASE-B29BC54': { id: 'ce00372f83b629e2cdb29bc54', count: 1 } } },
    })
    const w = mount(TorMarkdown, { props: { body: 'CASE-B29BC54', project: 'demo' } })
    await flushPromises()
    const a = w.element.querySelector('a[data-ref]') as HTMLAnchorElement
    await a.click()
    expect(pushMock).toHaveBeenCalledWith({
      name: 'case-detail',
      params: { spaceId: 'general', project: 'demo', caseId: 'ce00372f83b629e2cdb29bc54' },
    })
  })

  it('a foreign-origin badge hrefs the INTERNAL route, never the foreign origin (fix 4a)', async () => {
    const url = 'https://evil.example.net/spaces/general/projects/demo/testruns/run_01M7XG2H46V3W4RHHX8RPCXF0G/report'
    const w = mount(TorMarkdown, { props: { body: `see ${url}`, project: 'demo' } })
    await flushPromises()
    const a = w.element.querySelector('a[data-tor-link="internal"]') as HTMLAnchorElement
    // the title keeps the full foreign URL (the transparency law)…
    expect(a.title).toBe(url)
    // …but the href is the app's own resolved route, never the origin
    expect(a.getAttribute('href')).not.toContain('evil.example.net')
    expect(resolveMock).toHaveBeenCalled()
  })

  it('a cross-project link routes into ITS project, not the current one (fix 4b)', async () => {
    const url = 'http://127.0.0.1:8670/spaces/other-space/projects/other-proj/testruns/run_01M7XG2H46V3W4RHHX8RPCXF0G'
    const w = mount(TorMarkdown, { props: { body: url, project: 'demo' } })
    await flushPromises()
    const a = w.element.querySelector('a[data-tor-link="internal"]') as HTMLAnchorElement
    await a.click()
    expect(pushMock).toHaveBeenCalledWith(
      expect.objectContaining({
        name: 'testrun-report',
        params: expect.objectContaining({ spaceId: 'other-space', project: 'other-proj' }),
      }),
    )
  })

  it('a resolved SUG chip selects the queue row via ?s=, never a fabricated defect-detail id (fix 5)', async () => {
    apiMock.mockResolvedValue({
      data: { refs: { 'SUG-AAAAAAA': { id: 'sug_01M7XG2H46V3W4RHHX8RAAAAAAA', count: 1 } } },
    })
    const w = mount(TorMarkdown, { props: { body: 'SUG-AAAAAAA', project: 'demo' } })
    await flushPromises()
    const a = w.element.querySelector('a[data-ref]') as HTMLAnchorElement
    await a.click()
    expect(pushMock).toHaveBeenCalledWith({
      name: 'defects',
      params: { spaceId: 'general', project: 'demo' },
      query: { s: 'sug_01M7XG2H46V3W4RHHX8RAAAAAAA' },
    })
  })

  it('external links keep default navigation', async () => {
    const w = mount(TorMarkdown, { props: { body: 'https://example.dev/docs', project: 'demo' } })
    await flushPromises()
    const a = w.element.querySelector('a[data-tor-link="external"]') as HTMLAnchorElement
    expect(a).toBeTruthy()
    // no router push target on a plain external link
    expect(a.dataset.route).toBeUndefined()
  })
})

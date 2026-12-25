/**
 * The bare attachment page (openspec improve-test-view-steps-attachments,
 * R11; pin P24's component half — a live server answers the address in the
 * journey): the page reads the mount that answers, shows text as text, keeps
 * the sandboxed frame for HTML with every script blocked, and says a failed
 * read with Retry only where asking again can help.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

vi.mock('@/api/client', async () => {
  const actual = await vi.importActual<typeof import('@/api/client')>('@/api/client')
  return { ...actual, apiBlob: vi.fn() }
})
vi.mock('vue-router', () => ({
  useRoute: () => ({ params: { testrunId: 'run_1', hash: 'abc123' }, path: '/', query: {}, hash: '' }),
  useRouter: () => ({ push: vi.fn(), replace: vi.fn(), back: vi.fn() }),
}))
vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

const { ApiError, apiBlob } = await import('@/api/client')
const reads = vi.mocked(apiBlob)
const BareAttachmentView = (await import('@/views/BareAttachmentView.vue')).default
const AttachmentChip = (await import('@/components/report/AttachmentChip.vue')).default

/** an answer of one type: the DOM here has no Blob.text() of its own */
const answer = (text: string, type: string): Blob => {
  const blob = new Blob([text], { type })
  const part = (b: Blob, t: string) => Object.assign(b, { text: () => Promise.resolve(t) })
  return Object.assign(part(blob, text), { slice: (a: number, z: number) => part(new Blob(), text.slice(a, z)) })
}

async function page() {
  const w = mount(BareAttachmentView)
  await flushPromises()
  return w
}

beforeEach(() => {
  reads.mockReset()
  URL.createObjectURL = vi.fn(() => 'blob:x')
  URL.revokeObjectURL = vi.fn()
})
afterEach(() => {
  document.body.innerHTML = ''
})

describe('the bare page (P24)', () => {
  it('reads the mount that answers, and shows a text as text with its download', async () => {
    reads.mockResolvedValue(answer('10:00 GET /orders 200\n', 'text/plain'))
    const w = await page()
    expect(reads).toHaveBeenCalledWith('/testruns/run_1/report/testorama/data/attachments/abc123')
    expect(w.find('[data-testid="bare-text"]').text()).toBe('10:00 GET /orders 200')
    expect(w.find('a[download]').exists()).toBe(true)
    w.unmount()
  })

  it('offers a text past the inline cap as a download alone', async () => {
    reads.mockResolvedValue(answer('x'.repeat(512 * 1024 + 1), 'text/plain'))
    const w = await page()
    expect(w.find('[data-testid="bare-text"]').exists()).toBe(false)
    expect(w.find('a[download]').exists()).toBe(true)
    w.unmount()
  })

  it('renders an HTML document in a frame that runs nothing', async () => {
    reads.mockResolvedValue(answer('<!doctype html><h1>x</h1><script>1</script>', 'text/plain'))
    const w = await page()
    expect(w.find('iframe').attributes('sandbox')).toBe('')
    expect(w.find('[data-testid="bare-text"]').exists()).toBe(false)
    w.unmount()
  })

  it('shows the server\'s message with Retry after a failed read, and asks again', async () => {
    reads.mockRejectedValueOnce(new ApiError(503, 'storage-slow', 'the object storage did not answer'))
      .mockResolvedValue(answer('ok\n', 'text/plain'))
    const w = await page()
    expect(w.find('[role="alert"]').text()).toContain('the object storage did not answer')
    await w.find('[role="alert"] button').trigger('click')
    await flushPromises()
    expect(reads).toHaveBeenCalledTimes(2)
    expect(w.find('[data-testid="bare-text"]').text()).toBe('ok')
    w.unmount()
  })

  it('says bytes that are gone, with no Retry', async () => {
    reads.mockRejectedValue(new ApiError(404, 'report-attachment-unavailable', 'the attachment blob is pruned or missing from storage'))
    const w = await page()
    expect(w.find('[role="alert"]').text()).toContain('pruned or missing')
    expect(w.find('button').exists()).toBe(false)
    w.unmount()
  })
})

describe('"Open in a new tab" on the row (P24)', () => {
  const link = { id: 'abc123', name: 'server.log', contentType: 'text/plain', contentLength: 3 }
  const chip = (props: Record<string, unknown> = {}) =>
    mount(AttachmentChip, { props: { testrunId: 'run_1', resultId: 'r1', link, ...props } })
  const offer = (w: ReturnType<typeof chip>) => w.find('[data-testid="att-open-tab"]')

  it.each([
    ['a text', link],
    ['a download kind', { ...link, name: 'trace.zip', contentType: 'application/zip' }],
  ])('is a link to the bare page on %s', (_kind, l) => {
    const w = chip({ link: l })
    expect(offer(w).attributes()).toMatchObject({
      href: '/testruns/run_1/attachments/abc123', target: '_blank', rel: 'noopener',
      'aria-label': `Open ${l.name} in a new tab`,
    })
    w.unmount()
  })

  it('is not offered for a file of the test run itself, nor for bytes that are gone', () => {
    const own = chip({ resultId: '', hrefOverride: '/testruns/run_1/artifacts/a1' })
    const gone = chip({ link: { ...link, missed: true } })
    expect(offer(own).exists()).toBe(false)
    expect(offer(gone).exists()).toBe(false)
    own.unmount()
    gone.unmount()
  })
})

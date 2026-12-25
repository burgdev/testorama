/**
 * attachmentReadCopy spec (openspec fix-attachment-read-failure-distinction,
 * W1; the web-ui-reports letter's scenario "The app's attachment views say
 * the server's words by kind"):
 *
 * The report's attachment read answers by the CAUSE of a failure on the
 * server — a storage that did not answer is the one error writer's 503
 * storage-slow; an object the storage does not have is the placeholder 404
 * report-attachment-unavailable — and NO client code changes: the chip's
 * line is its standing one ("Failed to load attachment: ") over the thrown
 * ApiError's own message, so the two answers read differently the moment the
 * server's words differ. This pin guards that contract: each kind's line is
 * the standing line over ITS message, exact (never a literal that would
 * read the same under both answers, never the other kind's words).
 *
 * The ApiError is the client's own class (apiBlob throws it off the server's
 * envelope: the status, the code, the message, the guidance): the two
 * answers here are the server's own envelopes, verbatim.
 *
 * Mutant: the chip's line replaced by a literal reds both legs.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

// The client's REAL ApiError (the class apiBlob throws); the network alone is mocked.
vi.mock('@/api/client', async () => {
  const actual = await vi.importActual<typeof import('@/api/client')>('@/api/client')
  return { ...actual, api: vi.fn(), apiBlob: vi.fn() }
})

// AttachmentChip's tree calls useOverlayRoute() (useRoute + useRouter): the
// stub is a tiny stateful router (attachmentHtmlRender.spec's shape).
vi.mock('vue-router', async () => {
  const { reactive } = await import('vue')
  const route = reactive({
    params: { testrunId: 't1', hash: 'h1' },
    path: '/testruns/t1/attachments/h1',
    query: {} as Record<string, string>,
    hash: '',
  })
  const go = (to: { query?: Record<string, string>; hash?: string }) => {
    route.query = { ...(to.query ?? {}) }
    route.hash = to.hash ?? ''
    return Promise.resolve()
  }
  const router = { push: go, replace: go, back: () => { route.query = {} } }
  return { useRoute: () => route, useRouter: () => router }
})

vi.spyOn(console, 'error').mockImplementation(() => {})

const { apiBlobMock } = { apiBlobMock: vi.mocked((await import('@/api/client')).apiBlob) }
const { ApiError } = await import('@/api/client')
const AttachmentChip = (await import('@/components/report/AttachmentChip.vue')).default
const { ImageDiff } = await import('@allurereport/web-components/core')
const { PreactIsland } = await import('@/lib/preactIsland')
import type { ViewerAttachmentLink } from '@/api/types'

/** the server's two answers, verbatim (the writer's envelope; the placeholder's four keys) */
const SLOW = new ApiError(
  503,
  'storage-slow',
  'the object storage did not answer within its budget (server); the request was not served',
  'retry shortly with the same request (uploads are idempotent); the testo CLI waits the Retry-After automatically',
)
const PLACEHOLDER = new ApiError(
  404,
  'report-attachment-unavailable',
  'the attachment blob is pruned or missing from storage',
  'report data references it as a placeholder (missed); retention removed the underlying object',
)

const link: ViewerAttachmentLink = {
  id: 'hash1',
  name: 'log.html',
  originalFileName: 'log.html',
  ext: '.html',
  contentType: 'text/html',
  contentLength: 64,
}

function mountChip() {
  return mount(AttachmentChip, { props: { testrunId: 't1', resultId: 'r1', link }, attachTo: document.body })
}

/** open the inline preview (the chip's main button) and let the load settle */
async function openChip(w: ReturnType<typeof mountChip>) {
  await w.find('[data-testid="att-chip-html"]').trigger('click')
  await flushPromises()
  await flushPromises()
}

beforeEach(() => {
  apiBlobMock.mockReset()
  localStorage.clear()
})
afterEach(() => {
  document.body.innerHTML = ''
})

describe('the attachment chip\'s line by kind', () => {
  it.each([
    ['a 503 storage-slow (a storage that did not answer)', SLOW, 'Failed to load attachment: the object storage did not answer within its budget (server); the request was not served'],
    ['the placeholder 404 report-attachment-unavailable (an absent object)', PLACEHOLDER, 'Failed to load attachment: the attachment blob is pruned or missing from storage'],
  ])('reads the standing line over the server\'s own message under %s', async (_kind, thrown, line) => {
    apiBlobMock.mockRejectedValue(thrown)
    const w = mountChip()
    await openChip(w)
    const alert = w.find('[data-testid="att-preview-html"] .att-text-err')
    expect(alert.exists(), 'the failed load renders the error state, never a blank frame').toBe(true)
    expect(alert.attributes('role')).toBe('alert')
    // EXACT: the standing line over the server's message by kind — never a literal
    expect(alert.text()).toBe(line)
    // the two kinds are told apart by the server's words alone
    expect(alert.text()).not.toBe(thrown === SLOW ? 'Failed to load attachment: the attachment blob is pruned or missing from storage' : 'Failed to load attachment: the object storage did not answer within its budget (server); the request was not served')
    w.unmount()
  })
})

// ── openspec improve-test-view-steps-attachments (R10): a failed read is
// asked again, and the image comparison opens. ──────────────────────────

const log: ViewerAttachmentLink = { id: 'hash2', name: 'server.log', contentType: 'text/plain', contentLength: 6 }
const receipt: ViewerAttachmentLink = { id: 'hash3', name: 'receipt.imagediff', contentType: 'application/vnd.allure.image.diff', contentLength: 200 }
const shot = 'data:image/png;base64,iVBORw0KGgo='
/** a text answer: the DOM here has no Blob.text() of its own */
const textBlob = (text: string): Blob => Object.assign(new Blob([text]), { text: () => Promise.resolve(text) })

async function chipFor(l: ViewerAttachmentLink) {
  const w = mount(AttachmentChip, { props: { testrunId: 't1', resultId: 'r1', link: l }, attachTo: document.body })
  return w
}
async function press(w: Awaited<ReturnType<typeof chipFor>>, selector: string) {
  await w.find(selector).trigger('click')
  await flushPromises()
  await flushPromises()
}
const retryButton = (w: Awaited<ReturnType<typeof chipFor>>) => w.find('[data-testid="att-retry"]')

describe('a failed read is asked again (P23)', () => {
  it('Retry asks again after a 503 and shows the attachment', async () => {
    apiBlobMock.mockRejectedValueOnce(SLOW).mockResolvedValue(textBlob('hello\n'))
    const w = await chipFor(log)
    await press(w, '[data-testid="att-chip-text"]')
    expect(w.find('[role="alert"]').text()).toContain(SLOW.message)
    await press(w, '[data-testid="att-retry"]')
    expect(apiBlobMock).toHaveBeenCalledTimes(2)
    expect(w.find('[role="alert"]').exists()).toBe(false)
    expect(w.text()).toContain('hello')
    w.unmount()
  })

  it('closing and reopening the row asks again', async () => {
    apiBlobMock.mockRejectedValue(SLOW)
    const w = await chipFor(log)
    await press(w, '[data-testid="att-chip-text"]')
    await press(w, '[data-testid="att-chip-text"]')
    await press(w, '[data-testid="att-chip-text"]')
    expect(apiBlobMock).toHaveBeenCalledTimes(2)
    w.unmount()
  })

  it('bytes that are gone offer no Retry', async () => {
    apiBlobMock.mockRejectedValue(PLACEHOLDER)
    const w = await chipFor(log)
    await press(w, '[data-testid="att-chip-text"]')
    expect(w.find('[role="alert"]').text()).toContain(PLACEHOLDER.message)
    expect(retryButton(w).exists()).toBe(false)
    w.unmount()
  })

  it('a download that fails says so and offers Retry', async () => {
    apiBlobMock.mockRejectedValue(SLOW)
    const w = await chipFor({ id: 'hash4', name: 'trace.zip', contentType: 'application/zip', contentLength: 9 })
    await press(w, '[data-testid="att-download"]')
    expect(w.find('[role="alert"]').text()).toContain(SLOW.message)
    await press(w, '[data-testid="att-retry"]')
    expect(apiBlobMock).toHaveBeenCalledTimes(2)
    w.unmount()
  })

  it('a failed download says so in the run file pane, where the row is mounted open', async () => {
    apiBlobMock.mockRejectedValue(SLOW)
    const zip: ViewerAttachmentLink = { id: 'hash4', name: 'trace.zip', contentType: 'application/zip', contentLength: 9 }
    const w = mount(AttachmentChip, { props: { testrunId: 't1', link: zip, hrefOverride: '/globals/hash4', expanded: true }, attachTo: document.body })
    await press(w, '[data-testid="att-download"]')
    expect(w.find('[role="alert"]').text()).toContain(SLOW.message)
    w.unmount()
  })

  it('a preview that failed fullscreen over a closed row closes with it', async () => {
    const { useRouter } = await import('vue-router')
    apiBlobMock.mockRejectedValue(SLOW)
    const w = await chipFor({ id: 'hash5', name: 'shot.png', contentType: 'image/png', contentLength: 9 })
    await press(w, '[aria-label="Open shot.png fullscreen"]')
    useRouter().back()
    await flushPromises()
    expect(retryButton(w).exists()).toBe(false)
    w.unmount()
  })

  it('Retry in the run file pane downloads again: that row has no preview to load', async () => {
    apiBlobMock.mockRejectedValue(SLOW)
    const zip: ViewerAttachmentLink = { id: 'hash4', name: 'trace.zip', contentType: 'application/zip', contentLength: 9 }
    const w = mount(AttachmentChip, { props: { testrunId: 't1', link: zip, hrefOverride: '/globals/hash4', expanded: true }, attachTo: document.body })
    await press(w, '[data-testid="att-download"]')
    await press(w, '[data-testid="att-retry"]')
    expect(apiBlobMock).toHaveBeenCalledTimes(2)
    expect(w.find('[role="alert"]').text()).toContain(SLOW.message)
    w.unmount()
  })

  it('Retry downloads again under a preview too large to show', async () => {
    apiBlobMock.mockRejectedValue(SLOW)
    const w = await chipFor({ id: 'hash6', name: 'build.log', contentType: 'text/plain', contentLength: 900_000 })
    await press(w, '[data-testid="att-chip-text"]')
    await press(w, '[aria-label^="Download build.log"]')
    await press(w, '[data-testid="att-retry"]')
    expect(apiBlobMock).toHaveBeenCalledTimes(2)
    expect(w.find('[role="alert"]').text()).toContain(SLOW.message)
    w.unmount()
  })

  it.each([
    ['the row', async (w: Awaited<ReturnType<typeof chipFor>>) => {
      await press(w, '[data-testid="att-chip-image"]')
      await press(w, '[data-testid="att-chip-image"]')
    }],
    ['the fullscreen', async (w: Awaited<ReturnType<typeof chipFor>>) => {
      const { useRouter } = await import('vue-router')
      await press(w, '[aria-label="Open shot.png fullscreen"]')
      useRouter().back()
      await flushPromises()
    }],
    ['the text row', async (w: Awaited<ReturnType<typeof chipFor>>) => {
      await press(w, '[data-testid="att-chip-text"]')
      await press(w, '[data-testid="att-chip-text"]')
    }, log],
  ])('a read that fails after %s was closed leaves no Retry behind', async (_where, openAndClose, l = { id: 'hash5', name: 'shot.png', contentType: 'image/png', contentLength: 9 }) => {
    let fail = () => {}
    apiBlobMock.mockImplementation(() => new Promise((_answer, reject) => { fail = () => reject(SLOW) }))
    const w = await chipFor(l)
    await openAndClose(w)
    fail()
    await flushPromises()
    expect(retryButton(w).exists()).toBe(false)
    w.unmount()
  })

  // the button leaves with the error: the keyboard reader stays on the row
  it.each([
    ['the preview\'s, answered', log, '[data-testid="att-chip-text"]', true],
    ['the preview\'s, failed again', log, '[data-testid="att-chip-text"]', false],
    ['a download\'s', { id: 'hash4', name: 'trace.zip', contentType: 'application/zip', contentLength: 9 }, '[data-testid="att-download"]', false],
  ])('Retry keeps the focus on the row: %s', async (_kind, l, asked, answers) => {
    apiBlobMock.mockRejectedValue(SLOW)
    const w = await chipFor(l)
    await press(w, asked)
    ;(retryButton(w).element as HTMLButtonElement).focus()
    if (answers) apiBlobMock.mockResolvedValue(textBlob('hello\n'))
    await press(w, '[data-testid="att-retry"]')
    expect(document.activeElement).toBe(w.find('button.att-main').element)
    w.unmount()
  })
})

describe('the image comparison (P22)', () => {
  const serve = (body: string) => apiBlobMock.mockResolvedValue(textBlob(body))

  it('opens as the package\'s comparison of the two images', async () => {
    serve(JSON.stringify({ expected: shot, actual: shot, diff: shot }))
    const w = await chipFor(receipt)
    await press(w, '[data-testid="att-chip-imagediff"]')
    // the component's own tabs appear when the pictures have loaded, which
    // no DOM here does: the journey reads them; here, what it is handed
    const island = w.findAllComponents(PreactIsland).find((c) => c.props('comp') === ImageDiff)!
    expect(island.props('islandProps')).toEqual({ diff: { name: 'receipt.imagediff', expected: shot, actual: shot, diff: shot } })
    w.unmount()
  })

  it('names each picture the package draws by the side it shows', async () => {
    const before = `${shot}AAAA`
    serve(JSON.stringify({ expected: before, actual: shot }))
    const w = await chipFor(receipt)
    await press(w, '[data-testid="att-chip-imagediff"]')
    // a picture the package adds after its own load
    const drawn = [before, shot, 'data:image/png;base64,ZGlmZg=='].map((src) => {
      const img = document.createElement('img')
      img.setAttribute('src', src)
      w.find('.att-diff').element.appendChild(img)
      return img
    })
    await flushPromises()
    expect(drawn.map((img) => img.alt)).toEqual(['receipt.imagediff: expected', 'receipt.imagediff: actual', 'receipt.imagediff: difference'])
    w.unmount()
  })

  it.each([
    ['text that is no JSON', '{this is not the comparison'],
    ['one image alone', JSON.stringify({ actual: shot })],
    ['an address that is not image data', JSON.stringify({ expected: 'https://example.org/a.png', actual: shot })],
  ])('says it cannot be shown and offers the download: %s', async (_kind, body) => {
    serve(body)
    const w = await chipFor(receipt)
    await press(w, '[data-testid="att-chip-imagediff"]')
    expect(w.find('[data-testid="att-preview-imagediff"]').text()).toContain('cannot be shown')
    expect(w.find('[aria-label^="Download receipt.imagediff"]').exists()).toBe(true)
    expect(w.find('img').exists()).toBe(false)
    w.unmount()
  })
})

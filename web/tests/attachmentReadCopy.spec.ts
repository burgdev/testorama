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
 *
 * THE COLD STORAGE AWAY (openspec fix-cold-read-503, W1; the web-ui-reports
 * letter's scenario "The app's attachment view while the cold storage is
 * away"): a third kind, the one error writer's 503 storage-cold-unavailable
 * (no Retry-After), in the same table, and its own leg: the line exact, the
 * Retry offered and working once the root is back. Still no client code
 * change. Mutants: the line made a literal; Retry hidden for a 503.
 */
import { afterEach, beforeAll, beforeEach, describe, expect, it, onTestFinished, vi } from 'vitest'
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

// the chart needs a canvas: a mark stands for it
vi.mock('@/lib/echartsCore', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/lib/echartsCore')>()),
  VChart: { name: 'VChart', template: '<div data-testid="vchart" />' },
}))

vi.spyOn(console, 'error').mockImplementation(() => {})

const { apiBlobMock } = { apiBlobMock: vi.mocked((await import('@/api/client')).apiBlob) }
const { ApiError } = await import('@/api/client')
const AttachmentChip = (await import('@/components/report/AttachmentChip.vue')).default
const { ImageDiff } = await import('@allurereport/web-components/core')
const { PreactIsland } = await import('@/lib/preactIsland')
import type { ApiError as ApiErrorT } from '@/api/client'
import type { ViewerAttachmentLink } from '@/api/types'
import { LateAttachmentChart } from '@/components/late/parts'

// these cells read the part as a second visit does, its code already here
// (the held and failed frames are latePart.spec's and the journey's)
beforeAll(async () => {
  await LateAttachmentChart.preload()
})

/** the server's answers, verbatim (the writer's envelopes; the placeholder's four keys) */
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
/** the cold root away (openspec fix-cold-read-503, R3): the one error writer's own envelope, no Retry-After */
const COLD = new ApiError(
  503,
  'storage-cold-unavailable',
  'the cold storage that holds older files is not available right now; the request was not served',
  'try again once it is back; if this lasts, tell whoever runs this Testorama: the cold storage is unset, not mounted or wrong',
)
const BY_KIND: ReadonlyArray<[string, ApiErrorT]> = [
  ['a 503 storage-slow (a storage that did not answer)', SLOW],
  ['the placeholder 404 report-attachment-unavailable (an absent object)', PLACEHOLDER],
  ['a 503 storage-cold-unavailable (the cold storage away)', COLD],
]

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
  it.each(BY_KIND)('reads the standing line over the server\'s own message under %s', async (_kind, thrown) => {
    apiBlobMock.mockRejectedValue(thrown)
    const w = mountChip()
    await openChip(w)
    const alert = w.find('[data-testid="att-preview-html"] .att-text-err')
    expect(alert.exists(), 'the failed load renders the error state, never a blank frame').toBe(true)
    expect(alert.attributes('role')).toBe('alert')
    // EXACT: the standing line over the server's message by kind — never a literal
    expect(alert.text()).toBe('Failed to load attachment: ' + thrown.message)
    // the kinds are told apart by the server's words alone: no other kind's message reads here
    for (const [, other] of BY_KIND) {
      if (other !== thrown) expect(alert.text()).not.toContain(other.message)
    }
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

describe('the cold storage away (W1, openspec fix-cold-read-503)', () => {

  // W1 (openspec fix-cold-read-503, R8; the web-ui-reports letter's
  // scenario "The app's attachment view while the cold storage is away"): NO client code
  // changes — the chip's line is the standing one over the 503's message, and Retry is
  // offered for it (every status but 404) and works once the root is back. Mutants: the
  // line made a literal (reds the leg above and this one's exact line); Retry hidden for
  // a 503 (reds the Retry leg).
  it('under the 503 storage-cold-unavailable the line is exact and Retry asks again and shows the file (W1)', async () => {
    // the text chip: one read per press (the html chip reads twice: its text and its frame)
    apiBlobMock.mockRejectedValueOnce(COLD).mockResolvedValue(textBlob('the file, once the cold root is back\n'))
    const w = await chipFor(log)
    await press(w, '[data-testid="att-chip-text"]')
    const alert = w.find('[data-testid="att-preview-text"] .att-text-err')
    expect(alert.exists(), 'the failed load renders the error state').toBe(true)
    expect(alert.attributes('role')).toBe('alert')
    expect(alert.text()).toBe('Failed to load attachment: the cold storage that holds older files is not available right now; the request was not served')
    expect(alert.text()).not.toContain('pruned or missing')
    expect(retryButton(w).exists(), 'Retry is offered under the cold 503').toBe(true)
    await press(w, '[data-testid="att-retry"]')
    expect(apiBlobMock, 'Retry asks again').toHaveBeenCalledTimes(2)
    expect(w.find('[data-testid="att-preview-text"] .att-text-err').exists(), 'the line is gone once the file answered').toBe(false)
    expect(w.find('[data-testid="att-preview-text"]').text(), 'the file shows').toContain('the file, once the cold root is back')
    w.unmount()
  })
})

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

  it('Retry after a download failed over a failed preview saves the file and shows the preview', async () => {
    const save = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})
    onTestFinished(() => save.mockRestore())
    apiBlobMock.mockRejectedValue(SLOW)
    const w = await chipFor(log)
    await press(w, '[data-testid="att-chip-text"]')
    await press(w, '[aria-label^="Download server.log"]')
    apiBlobMock.mockResolvedValue(textBlob('hello\n'))
    await press(w, '[data-testid="att-retry"]')
    expect(save).toHaveBeenCalledTimes(1)
    expect(w.find('[data-testid="att-preview-text"]').text()).toContain('hello')
    w.unmount()
  })

  it('a download under way outlives opening and closing the row: its failure is said, and Retry saves', async () => {
    const save = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})
    onTestFinished(() => save.mockRestore())
    const fails: (() => void)[] = []
    apiBlobMock.mockImplementation(() => new Promise((_answer, reject) => { fails.push(() => reject(SLOW)) }))
    const w = await chipFor({ id: 'hash5', name: 'shot.png', contentType: 'image/png', contentLength: 9 })
    await press(w, '[aria-label^="Download shot.png"]')
    await press(w, '[data-testid="att-chip-image"]')
    await press(w, '[data-testid="att-chip-image"]')
    fails.forEach((fail) => fail())
    await flushPromises()
    expect(w.find('[role="alert"]').text()).toContain(SLOW.message)
    apiBlobMock.mockResolvedValue(textBlob('bytes'))
    await press(w, '[data-testid="att-retry"]')
    expect(save).toHaveBeenCalledTimes(1)
    w.unmount()
  })

  it('another attachment in the row loads although the first read never answered', async () => {
    apiBlobMock.mockImplementation(() => new Promise(() => {}))
    const w = await chipFor({ id: 'hash5', name: 'shot.png', contentType: 'image/png', contentLength: 9 })
    await press(w, '[data-testid="att-chip-image"]')
    await w.setProps({ link: { id: 'hash7', name: 'next.png', contentType: 'image/png', contentLength: 9 } })
    await press(w, '[data-testid="att-chip-image"]')
    expect(apiBlobMock).toHaveBeenCalledTimes(2)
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

// ── the path table (the code reviews of rounds 2 and 3): Retry and Download
// over every state of the chip they depend on. The expected outcome is the
// spec's (R10, "a failed read is asked again"; R10, "bytes that are gone get
// no Retry"; a download's failure is said), never the chip's code.
//
// A row is kind | where | what failed | what is pending | the storage's next
// answer. The reader's act: a pending read is answered; else Retry under a
// failure (a closed row that lost its preview's failure is reopened); else
// Download. The two failures have their own words: a preview's read fails with
// SLOW, the download's with REFUSED, so a row says whose failure stands. An HTML
// preview reads twice, so it alone can be half failed: one read failed, the
// other still waiting.

const WHERE = ['open row', 'fullscreen', 'expanded', 'run pane', 'closed row', 'closed fullscreen'] as const
const FAILED = ['nothing', 'preview', 'download', 'both'] as const
const PENDING = ['nothing', 'preview read', 'byte read', 'download'] as const
const NEXT = ['ok', '503', '404'] as const
type Read = 'text' | 'bytes'
interface Kind {
  name: string
  type: string
  body: string
  /** what opening the preview reads, in the order asked */
  reads: Read[]
  shows: (preview: Element) => boolean
  size?: number
}
const says = (preview: Element) => preview.textContent!.includes('hello')
const holds = (selector: string) => (preview: Element) => preview.querySelector(selector) !== null
const KINDS: Record<string, Kind> = {
  text: { name: 'server.log', type: 'text/plain', body: 'hello', reads: ['text'], shows: says },
  code: { name: 'run.py', type: 'text/x-python', body: 'hello', reads: ['text'], shows: says },
  // the package draws the rendered view in a frame, in the row and in the dialog
  markdown: { name: 'notes.md', type: 'text/markdown', body: 'hello', reads: ['text'], shows: (preview) => says(preview) || holds('iframe[srcdoc*="hello"]')(preview) },
  csv: { name: 'rows.csv', type: 'text/csv', body: 'a,hello', reads: ['text'], shows: says },
  html: { name: 'page.html', type: 'text/html', body: '<p>hello</p>', reads: ['text', 'bytes'], shows: holds('iframe') },
  image: { name: 'shot.png', type: 'image/png', body: 'png', reads: ['bytes'], shows: holds('img[src]') },
  video: { name: 'run.webm', type: 'video/webm', body: 'webm', reads: ['bytes'], shows: holds('video[src]') },
  echarts: { name: 'load.echarts.json', type: 'application/json', body: '{"xAxis":{},"yAxis":{},"series":[]}', reads: ['text'], shows: holds('[data-testid="vchart"]') },
  imagediff: { name: 'receipt.imagediff', type: 'application/vnd.allure.image.diff', body: JSON.stringify({ expected: shot, actual: shot }), reads: ['text'], shows: holds('.att-diff') },
  download: { name: 'trace.zip', type: 'application/zip', body: 'zip', reads: [], shows: () => false },
  'too large': { name: 'build.log', type: 'text/plain', body: 'hello', reads: [], shows: () => false, size: 900_000 },
}

interface Row {
  kind: string
  where: (typeof WHERE)[number]
  failed: (typeof FAILED)[number]
  pending: (typeof PENDING)[number]
  next: (typeof NEXT)[number]
}
const key = (r: Row) => [r.kind, r.where, r.failed, r.pending, r.next].join(' | ')
const isClosed = (r: Row) => r.where.startsWith('closed')
const previewRead = (r: Row) => r.pending === 'preview read' || r.pending === 'byte read'
/** the act on a closed row that forgot its preview's failure: open it again */
const reopens = (r: Row) => isClosed(r) && r.failed === 'preview' && r.pending === 'nothing'

/** why no reader can be in this state ('' when one can) */
function unreachable(r: Row): string {
  const { reads } = KINDS[r.kind]!
  if (r.kind === 'download' && ['open row', 'fullscreen', 'closed fullscreen'].includes(r.where)) return 'a download-only row has no preview to open'
  if ((r.failed === 'preview' || r.failed === 'both') && !reads.length) return 'no preview read to fail'
  if (r.pending === 'preview read' && !reads.includes('text')) return 'no text read'
  if (r.pending === 'byte read' && !reads.includes('bytes')) return 'no byte read'
  if (r.where === 'closed fullscreen' && r.failed === 'download' && r.pending === 'nothing' && reads.includes('bytes')) return 'the fullscreen\'s bytes serve the download: nothing is asked'
  if (r.failed === 'nothing' || r.pending === 'nothing') return ''
  if (r.failed === 'preview' && r.pending === 'download') return ''
  if (r.failed === 'download' && r.pending === 'preview read') return ''
  if (r.failed === 'download' && r.pending === 'byte read') return 'the download\'s read takes the byte read over'
  if (reads.length > 1 && previewRead(r)) return r.pending === 'byte read' && r.failed === 'both' ? 'the download\'s read takes the byte read over' : ''
  return 'a new read takes the failure off the screen: the row with nothing failed'
}

interface Seen {
  /** the server's message on screen ('' none) */
  message: string
  retry: boolean
  /** files saved by the act */
  saved: number
  /** the attachment shown; absent where the spec does not say */
  preview?: boolean
}
const ANSWER = { '503': SLOW, '404': PLACEHOLDER }
const REFUSED = new ApiError(503, 'storage-slow', 'the file did not arrive within its budget (server)')
/** what a read is answered with when the storage fails it: bytes that are gone
 *  say the same whoever asks */
const refusal = (next: '503' | '404', read: Read | 'download') => (next === '503' && read === 'download' ? REFUSED : ANSWER[next])
const failure = (next: '503' | '404', read: Read | 'download' = 'text'): Seen =>
  ({ message: refusal(next, read).message, retry: next === '503', saved: 0, preview: false })
const quiet = (preview: boolean, saved = 0): Seen => ({ message: '', retry: false, saved, preview })

function expected(r: Row): Seen {
  const { reads } = KINDS[r.kind]!
  const inView = !isClosed(r) || reopens(r)
  const shown = inView && reads.length > 0
  if (previewRead(r)) {
    if (r.failed === 'download' || r.failed === 'both') {
      // the download's failure was the reader's to hear: it stands behind a
      // closed row, and in view until a read fails after it; bytes that are
      // gone get no Retry, whichever read learns it
      if (!inView || r.next === 'ok') return { message: REFUSED.message, retry: true, saved: 0 }
      return failure(r.next)
    }
    // a preview closed before its read failed leaves nothing
    if (!inView) return quiet(false)
    // half failed (HTML): the failed read's words stand whatever the other
    // brings, and bytes it finds gone take the Retry away
    if (r.failed === 'preview') return failure(r.next === '404' ? '404' : '503')
    return r.next === 'ok' ? quiet(shown) : failure(r.next)
  }
  // a shown preview's bytes serve the download: nothing is asked
  if (r.pending === 'nothing' && r.failed === 'nothing' && r.where !== 'closed row' && reads.includes('bytes')) return quiet(inView, 1)
  // Retry or reopening under a preview's failure asks for the preview; every
  // other act waits on the download's read
  if (r.next !== 'ok') return failure(r.next, r.failed === 'preview' && r.pending === 'nothing' ? 'text' : 'download')
  // Retry or reopening under a preview's failure asks for the preview alone
  return quiet(shown, r.failed === 'preview' && r.pending === 'nothing' ? 0 : 1)
}

const ALL: Row[] = Object.keys(KINDS).flatMap((kind) => WHERE.flatMap((where) => FAILED.flatMap((failed) =>
  PENDING.flatMap((pending) => NEXT.map((next) => ({ kind, where, failed, pending, next }))))))
const REACHED = ALL.filter((r) => !unreachable(r))

/** the reader on one row: the state, the act, and what is then on screen */
async function walk(r: Row) {
  const kind = KINDS[r.kind]!
  const calls: { read: Read | 'download'; done: boolean; give: (b: Blob) => void; fail: (e: Error) => void }[] = []
  let asking: 'open' | 'download' = 'open'
  let opened = 0
  apiBlobMock.mockImplementation(() => new Promise((give, fail) => {
    calls.push({ read: asking === 'download' ? 'download' : kind.reads[opened++]!, done: false, give, fail })
  }))
  const saves = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})
  const { useRouter } = await import('vue-router')

  const link = { id: 'hash9', name: kind.name, contentType: kind.type, contentLength: kind.size ?? 9 }
  const mountedOpen = r.where === 'expanded' || r.where === 'run pane'
  const w = mount(AttachmentChip, {
    props: {
      testrunId: 't1', resultId: 'r1', link,
      expanded: mountedOpen,
      hrefOverride: r.where === 'run pane' ? '/globals/hash9' : undefined,
    },
    attachTo: document.body,
  })
  onTestFinished(async () => {
    useRouter().back()
    w.unmount()
    saves.mockRestore()
  })

  const flush = async () => {
    await flushPromises()
    await flushPromises()
  }
  const click = async (el: Element | null) => {
    ;(el as HTMLElement).click()
    await flush()
  }
  /** answer the waiting reads, and those the answers lead to */
  const settle = async (answer: (read: Read | 'download') => (typeof NEXT)[number] | 'hold') => {
    await flush()
    for (let i = 0; i < calls.length; i++) {
      const c = calls[i]!
      const a = c.done ? 'hold' : answer(c.read)
      if (a === 'hold') continue
      c.done = true
      if (a === 'ok') c.give(textBlob(kind.body))
      else c.fail(refusal(a, c.read))
      await flush()
    }
  }
  const inFullscreen = r.where.endsWith('fullscreen')
  const openIt = () => click(w.element.querySelector(inFullscreen ? `[aria-label="Open ${kind.name} fullscreen"]` : 'button.att-main'))
  const closeIt = async () => {
    if (inFullscreen) useRouter().back()
    else await openIt()
    await flush()
  }
  const modal = () => document.querySelector('[data-testid="att-modal"]')!
  const pressDownload = async () => {
    asking = 'download'
    await click(r.where === 'fullscreen'
      ? document.querySelector(`[aria-label="Download ${kind.name}"]`)
      : w.element.querySelector(r.kind === 'download' ? '[data-testid="att-download"]' : `[aria-label^="Download ${kind.name} ("]`))
    asking = 'open'
  }

  const previewFailed = r.failed === 'preview' || r.failed === 'both'
  const downloadFailed = r.failed === 'download' || r.failed === 'both'
  const held = r.pending === 'preview read' ? 'text' : r.pending === 'byte read' ? 'bytes' : ''
  // on a closed row a waiting download is pressed first, the row then opened and closed (N4)
  const downloadFirst = isClosed(r) && !previewFailed && (r.pending === 'download' || (r.failed === 'download' && r.pending === 'preview read'))
  if (downloadFirst) await pressDownload()
  const opens = r.kind !== 'download' && (r.where !== 'closed row' || previewFailed || held !== '' || downloadFirst)
  if (opens && !mountedOpen) await openIt()
  await settle((read) => {
    if (read === 'download') return 'hold'
    if (previewFailed) return read === held ? 'hold' : '503'
    // a download pressed while the shown preview loads takes its byte read over
    const takenOver = read === 'bytes' && (r.pending === 'download' || (!isClosed(r) && r.failed === 'download'))
    return read === held || takenOver ? 'hold' : 'ok'
  })
  if (isClosed(r) && opens) await closeIt()
  if ((r.pending === 'download' || downloadFailed) && !downloadFirst) await pressDownload()
  if (downloadFailed) await settle((read) => (read === 'download' ? '503' : 'hold'))
  // the row is in the state it names: a read it never made would pass it empty
  const reached = (read: Read | 'download', done: boolean) => calls.some((c) => c.read === read && c.done === done)
  if (previewFailed) expect(kind.reads.some((read) => reached(read, true)), 'the preview failed').toBe(true)
  if (downloadFailed) expect(reached('download', true), 'the download failed').toBe(true)
  if (r.pending === 'download') expect(reached('download', false), 'a download waits').toBe(true)
  if (held) expect(reached(held, false), 'the preview read waits').toBe(true)

  if (r.pending === 'nothing') {
    if (r.failed === 'nothing') await pressDownload()
    else if (reopens(r)) await openIt()
    else {
      // the Retry of a failed download asks for the file
      if (downloadFailed) asking = 'download'
      await click((r.where === 'fullscreen' ? modal() : w.element).querySelector('.att-retry-btn'))
      asking = 'open'
    }
  }
  await settle(() => r.next)

  const see = (inModal: boolean): Required<Seen> => {
    const root = inModal ? modal() : w.element
    const message = root.querySelector('[role="alert"]')?.textContent ?? ''
    const preview = inModal ? root : root.querySelector('.att-preview')
    return {
      message,
      retry: root.querySelector('.att-retry-btn') !== null,
      saved: saves.mock.calls.length,
      preview: message === '' && preview !== null && kind.shows(preview),
    }
  }
  return {
    seen: see(r.where === 'fullscreen' || (r.where === 'closed fullscreen' && reopens(r))),
    /** open it again with the storage back */
    again: async () => {
      await openIt()
      await settle(() => 'ok')
      return see(inFullscreen)
    },
  }
}

describe('Retry and Download, path by path', () => {
  it.each(REACHED.map((r) => [key(r), r] as const))('%s', async (_key, r) => {
    const want = expected(r)
    const { seen, again } = await walk(r)
    // every kind's failure is said by the one standing line, the Markdown preview's too
    if (seen.message) expect(seen.message.trim()).toMatch(/^Failed to load attachment: /)
    expect({ ...seen, message: seen.message.replace('Failed to load attachment:', '').trim() }).toMatchObject({ ...want })
    // a read that failed, or answered, behind a closed row: reopening shows it (R10)
    if (isClosed(r) && previewRead(r) && r.failed === 'nothing') expect(await again()).toMatchObject(quiet(true))
  })

  // the reader closed what said it: the question is withdrawn, a download's too
  it.each(['the row', 'the fullscreen'])('a download failed in %s: closing it leaves nothing', async (where) => {
    const full = where === 'the fullscreen'
    apiBlobMock.mockResolvedValue(textBlob('hello'))
    const w = await chipFor(log)
    await press(w, full ? '[aria-label="Open server.log fullscreen"]' : '[data-testid="att-chip-text"]')
    apiBlobMock.mockRejectedValue(SLOW)
    ;(full ? document.querySelector<HTMLElement>('[aria-label="Download server.log"]')! : w.find<HTMLElement>('[aria-label^="Download server.log ("]').element).click()
    await flushPromises()
    expect(document.querySelector('[role="alert"]')!.textContent).toContain(SLOW.message)
    if (full) (await import('vue-router')).useRouter().back()
    else await press(w, '[data-testid="att-chip-text"]')
    await flushPromises()
    expect(document.querySelector('[role="alert"]')).toBeNull()
    expect(retryButton(w).exists()).toBe(false)
    w.unmount()
  })

  // Q3: a download failed, then the pending preview failed. The later failure
  // is the one said, and Retry asks for what the message is about: the preview.
  // The file is asked for by Download
  it.each(['the row', 'the fullscreen'])('a download failed in %s, then the pending preview: Retry asks the preview alone', async (where) => {
    const full = where === 'the fullscreen'
    const asked: { give: (b: Blob) => void; fail: (e: Error) => void }[] = []
    apiBlobMock.mockImplementation(() => new Promise((give, fail) => { asked.push({ give, fail }) }))
    const saves = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})
    const w = await chipFor(log)
    await press(w, full ? '[aria-label="Open server.log fullscreen"]' : '[data-testid="att-chip-text"]')
    ;(full ? document.querySelector<HTMLElement>('[aria-label="Download server.log"]')! : w.find<HTMLElement>('[aria-label^="Download server.log ("]').element).click()
    await flushPromises()
    asked[1]!.fail(REFUSED)
    await flushPromises()
    asked[0]!.fail(SLOW)
    await flushPromises()
    const shown = () => (full ? document.querySelector('[data-testid="att-modal"]')! : w.element)
    expect(shown().querySelector('[role="alert"]')!.textContent).toContain(SLOW.message)
    saves.mockClear()
    ;(shown().querySelector('.att-retry-btn') as HTMLElement).click()
    await flushPromises()
    expect(asked).toHaveLength(3)
    asked[2]!.give(textBlob('hello'))
    await flushPromises()
    await flushPromises()
    expect(shown().querySelector('[role="alert"]')).toBeNull()
    expect(shown().textContent).toContain('hello')
    expect(saves).not.toHaveBeenCalled()
    saves.mockRestore()
    if (full) (await import('vue-router')).useRouter().back()
    w.unmount()
  })

  it('holds every path of the round 3 record', () => {
    expect(REACHED.map(key)).toEqual(expect.arrayContaining([
      'text | open row | preview | nothing | ok',
      'text | fullscreen | preview | nothing | ok',
      'text | closed row | download | nothing | ok',
      'download | run pane | download | nothing | ok',
      'download | expanded | download | nothing | 503',
      'too large | open row | download | nothing | ok',
      'text | open row | download | nothing | ok',
      'image | closed row | nothing | byte read | 503',
      'image | closed fullscreen | nothing | byte read | 503',
      'text | closed row | nothing | preview read | 503',
      'text | open row | both | nothing | ok',
      'image | closed row | nothing | download | 503',
      'html | open row | preview | byte read | ok',
      'html | fullscreen | preview | preview read | 404',
      'html | open row | both | preview read | ok',
      'html | closed row | preview | byte read | 503',
    ]))
  })
})

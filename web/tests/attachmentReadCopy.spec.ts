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

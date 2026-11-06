/**
 * The compare primitive's VIEW spec (openspec add-report-v3, C1):
 *
 *   TextCompare   Allure's TestResultDiff anatomy rebuilt on jsdiff —
 *                 unified default + lines default, the exact toolbar
 *                 (View mode / Compare by: chars words lines), tinted
 *                 chunks with +/- glyphs, side-by-side columns
 *   OnionSkin     the blend slider (the ONE custom image mode)
 *   PairView      image pairs reuse the upstream ImageDiff island
 *                 (its tabs relabeled Base/Current, the pin lands on
 *                 side-by-side, tab clicks persist per kind); text
 *                 pairs default to the synced CodeViewer pair and
 *                 switch to the diff view (persisted); the 512KB cap
 *                 degrades to downloads; other kinds render their
 *                 natural elements side-by-side
 *   AttachmentCompare  the list primitive: pairs in, rows out
 *
 * jsdom has no canvas: imagePixelDiffUrl is mocked for the diff-image
 * test and its honest null path (no diff tab + the degradation note)
 * is asserted un-mocked. Image loading is stubbed so ImageDiff's
 * internal loads resolve and its tab row renders.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { nextTick } from 'vue'

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

vi.mock('@/api/client', async () => ({
  api: vi.fn(),
  apiBlob: vi.fn(),
  storedKey: () => '',
  storeKey: () => {},
  downloadUrl: vi.fn(),
  ApiError: class extends Error {},
}))

vi.mock('@/components/report/compare/imagePixelDiff', async (importOriginal) => {
  const orig = await importOriginal<typeof import('@/components/report/compare/imagePixelDiff')>()
  return { ...orig, imagePixelDiffUrl: vi.fn(async () => null) }
})

vi.spyOn(console, 'error').mockImplementation(() => {})

import type { ViewerAttachmentLink } from '@/api/types'
import { apiBlob } from '@/api/client'
import { imagePixelDiffUrl } from '@/components/report/compare/imagePixelDiff'
import { pairAttachments, type AttachmentPair, type AttachmentSide } from '@/components/report/compare/attachmentPairing'
import { resetCompareModes, saveImageMode } from '@/components/report/compare/compareModePrefs'
import TextCompare from '@/components/report/compare/TextCompare.vue'
import OnionSkin from '@/components/report/compare/OnionSkin.vue'
import AttachmentPairView from '@/components/report/compare/AttachmentPairView.vue'
import AttachmentCompare from '@/components/report/compare/AttachmentCompare.vue'

const apiBlobMock = vi.mocked(apiBlob)
const pixelDiffMock = vi.mocked(imagePixelDiffUrl)

// -- jsdom shims ---------------------------------------------------------

let blobSeq = 0
const createObjectURL = vi.fn(() => `blob:mock-${++blobSeq}`)
const revokeObjectURL = vi.fn()
Object.assign(URL, { createObjectURL, revokeObjectURL })

/** jsdom's Blob lacks .text() — the house mock pattern (see the chip
 *  specs): fake blob objects carrying text()/size */
const fakeBlob = (body: string): Blob =>
  ({ text: () => Promise.resolve(body), size: body.length, type: 'text/plain' }) as unknown as Blob

/** ImageDiff loads images through new Image() + onload — jsdom never
 *  fires it, so hand it an auto-resolving stub with sane dimensions */
class StubImage {
  onload: (() => void) | null = null
  onerror: (() => void) | null = null
  naturalWidth = 40
  naturalHeight = 30
  private _src = ''
  set src(v: string) {
    this._src = v
    queueMicrotask(() => this.onload?.())
  }
  get src() {
    return this._src
  }
}

// -- fixtures ------------------------------------------------------------

const link = (over: Partial<ViewerAttachmentLink> & { id: string; name: string }): ViewerAttachmentLink =>
  ({ contentType: 'application/octet-stream', ...over })

const RUN = { base: 'run-base', current: 'run-cur' }
const side = (l: ViewerAttachmentLink, which: 'base' | 'current', res = 'res-1'): AttachmentSide =>
  ({ testrunId: RUN[which], resultId: res, link: l })

const imgPair = (): AttachmentPair =>
  pairAttachments(
    [side(link({ id: 'h-base', name: 'checkout.png', contentType: 'image/png' }), 'base')],
    [side(link({ id: 'h-cur', name: 'checkout.png', contentType: 'image/png' }), 'current')],
  )[0]!

const textPair = (): AttachmentPair =>
  pairAttachments(
    [side(link({ id: 't-base', name: 'trace.log', contentType: 'text/plain' }), 'base')],
    [side(link({ id: 't-cur', name: 'trace.log', contentType: 'text/plain' }), 'current')],
  )[0]!

function mockBlobs(map: Record<string, string>) {
  apiBlobMock.mockReset()
  blobSeq = 0
  apiBlobMock.mockImplementation(async (path: string | URL) => {
    const p = String(path)
    for (const [hash, body] of Object.entries(map)) {
      if (p.includes(encodeURIComponent(hash))) return fakeBlob(body)
    }
    throw new Error('not found: ' + p)
  })
}

beforeEach(() => {
  vi.stubGlobal('Image', StubImage)
  createObjectURL.mockClear()
  revokeObjectURL.mockClear()
  pixelDiffMock.mockClear()
  pixelDiffMock.mockResolvedValue({ url: 'blob:diff', changed: 7 })
})

afterEach(() => {
  vi.unstubAllGlobals()
  resetCompareModes()
  document.body.innerHTML = ''
})

describe('TextCompare — Allure TestResultDiff anatomy on jsdiff', () => {
  it('defaults to unified + lines with the exact toolbar', () => {
    const w = mount(TextCompare, { props: { base: 'a\nb', current: 'a\nc' } })
    expect(w.find('[data-testid="text-compare-mode-unified"]').attributes('aria-pressed')).toBe('true')
    expect(w.find('[data-testid="text-compare-by-lines"]').attributes('aria-pressed')).toBe('true')
    expect(w.text()).toContain('View mode')
    expect(w.text()).toContain('Compare by')
    expect(w.text()).toContain('chars')
    expect(w.text()).toContain('words')
    expect(w.text()).toContain('lines')
  })

  it('tints removed and added chunks with their glyphs (lines default)', async () => {
    const w = mount(TextCompare, { props: { base: 'step one ok\nstep two ok', current: 'step one ok\nstep two FAILED' } })
    await flushPromises()
    const added = w.findAll('.tc-added')
    const removed = w.findAll('.tc-removed')
    expect(removed.map((r) => r.text())).toEqual(['- step two ok'])
    expect(added.map((r) => r.text())).toEqual(['+ step two FAILED'])
  })

  it('chars granularity re-chunks inline', async () => {
    const w = mount(TextCompare, { props: { base: 'foobar', current: 'foobaz' } })
    await w.find('[data-testid="text-compare-by-chars"]').trigger('click')
    await flushPromises()
    expect(w.findAll('.tc-added').map((r) => r.text())).toEqual(['+ z'])
    expect(w.findAll('.tc-removed').map((r) => r.text())).toEqual(['- r'])
  })

  it('side-by-side mode renders the Base plain column and the Current chunk column', async () => {
    const w = mount(TextCompare, { props: { base: 'same\ndiff-base', current: 'same\ndiff-cur' } })
    await w.find('[data-testid="text-compare-mode-side-by-side"]').trigger('click')
    await flushPromises()
    const labels = w.findAll('.tc-col-label').map((l) => l.text())
    expect(labels).toEqual(['Base', 'Current'])
    expect(w.text()).toContain('diff-base')
    expect(w.findAll('.tc-removed').length).toBe(1)
    expect(w.findAll('.tc-added').length).toBe(1)
  })

  it('identical texts say identical and tint nothing', async () => {
    const w = mount(TextCompare, { props: { base: 'same', current: 'same' } })
    await flushPromises()
    expect(w.text()).toContain('identical')
    expect(w.findAll('.tc-added, .tc-removed').length).toBe(0)
  })
})

describe('OnionSkin — the one custom image mode', () => {
  it('renders both screenshots stacked with a labeled blend slider', () => {
    const w = mount(OnionSkin, { props: { baseUrl: 'blob:b', currentUrl: 'blob:c' } })
    const imgs = w.findAll('img')
    expect(imgs.map((i) => i.attributes('src'))).toEqual(['blob:b', 'blob:c'])
    const range = w.find('[data-testid="onion-skin-blend"]')
    expect(range.exists()).toBe(true)
    expect(range.attributes('aria-label')).toContain('base and current')
    expect(w.text()).toContain('Base')
    expect(w.text()).toContain('Current')
  })

  it('the blend drives the cross-fade and emits for persistence', async () => {
    const w = mount(OnionSkin, { props: { baseUrl: 'blob:b', currentUrl: 'blob:c', blend: 25 } })
    expect((w.find('.onion-img.current').element as HTMLImageElement).style.opacity).toBe('0.25')
    expect((w.find('.onion-img.base').element as HTMLImageElement).style.opacity).toBe('0.75')
    await w.find('[data-testid="onion-skin-blend"]').setValue('60')
    expect(w.emitted('update:blend')).toEqual([[60]])
  })
})

describe('AttachmentPairView — image pairs (the upstream island reused)', () => {
  it('pairs by name, flags content-differs, and relabels the sides Base/Current', async () => {
    mockBlobs({ 'h-base': 'x', 'h-cur': 'y' })
    const w = mount(AttachmentPairView, { props: { pair: imgPair() } })
    await flushPromises()
    await nextTick()
    expect(w.find('.pair-name').text()).toBe('checkout.png')
    expect(w.find('.pair-flag').text()).toBe('content differs')
    // the upstream tabs rendered and speak our vocabulary
    expect(w.find('[data-testid="tab-expected"]').text()).toBe('Base')
    expect(w.find('[data-testid="tab-actual"]').text()).toBe('Current')
    expect(w.find('[data-testid="tab-side-by-side"]').exists()).toBe(true)
    expect(w.find('[data-testid="tab-overlay"]').exists()).toBe(true)
    expect(w.find('[data-testid="tab-diff"]').exists()).toBe(true)
  })

  it('pins side-by-side by default (upstream lacks initialMode)', async () => {
    mockBlobs({ 'h-base': 'x', 'h-cur': 'y' })
    const w = mount(AttachmentPairView, { props: { pair: imgPair() } })
    await flushPromises()
    await nextTick()
    await flushPromises()
    expect(w.find('[data-testid="tab-side-by-side"]').attributes('aria-current')).toBe('true')
    expect(w.find('[data-testid="tab-actual"]').attributes('aria-current')).toBeUndefined()
  })

  it('a persisted mode is the pin (the mode persists per kind)', async () => {
    saveImageMode('overlay')
    mockBlobs({ 'h-base': 'x', 'h-cur': 'y' })
    const w = mount(AttachmentPairView, { props: { pair: imgPair() } })
    await flushPromises()
    await nextTick()
    await flushPromises()
    expect(w.find('[data-testid="tab-overlay"]').attributes('aria-current')).toBe('true')
  })

  it('clicking an upstream tab persists the mode for the next pair', async () => {
    mockBlobs({ 'h-base': 'x', 'h-cur': 'y' })
    const w = mount(AttachmentPairView, { props: { pair: imgPair() } })
    await flushPromises()
    await nextTick()
    await flushPromises()
    await w.find('[data-testid="tab-diff"]').trigger('click')
    await nextTick()
    expect(localStorage.getItem('tor.compare-mode.image')).toBe('diff')
    expect(w.find('[data-testid="tab-diff"]').attributes('aria-current')).toBe('true')
    w.unmount()
    // the NEXT pair opens on the persisted mode
    const w2 = mount(AttachmentPairView, { props: { pair: imgPair() } })
    await flushPromises()
    await nextTick()
    await flushPromises()
    expect(w2.find('[data-testid="tab-diff"]').attributes('aria-current')).toBe('true')
    w2.unmount()
  })

  it('the canvas diff feeds the diff mode; identical-under-tolerance says so', async () => {
    pixelDiffMock.mockResolvedValue({ url: 'blob:diff', changed: 0 })
    mockBlobs({ 'h-base': 'x', 'h-cur': 'y' })
    const w = mount(AttachmentPairView, { props: { pair: imgPair() } })
    await flushPromises()
    await nextTick()
    await flushPromises()
    expect(pixelDiffMock).toHaveBeenCalledWith('blob:mock-1', 'blob:mock-2')
    expect(w.text()).toContain('Pixels identical under tolerance')
  })

  it('when the diff image cannot be computed, the modes degrade honestly (no diff tab, note shown)', async () => {
    pixelDiffMock.mockResolvedValue(null)
    mockBlobs({ 'h-base': 'x', 'h-cur': 'y' })
    const w = mount(AttachmentPairView, { props: { pair: imgPair() } })
    await flushPromises()
    await nextTick()
    await flushPromises()
    expect(w.find('[data-testid="tab-diff"]').exists()).toBe(false)
    expect(w.text()).toContain('Diff image unavailable')
  })

  it('the onion toggle swaps the island for the blend view (and back)', async () => {
    mockBlobs({ 'h-base': 'x', 'h-cur': 'y' })
    const w = mount(AttachmentPairView, { props: { pair: imgPair() } })
    await flushPromises()
    const toggle = w.find('[data-testid="pair-onion-toggle"]')
    expect(toggle.attributes('aria-pressed')).toBe('false')
    await toggle.trigger('click')
    await nextTick()
    expect(w.find('[data-testid="onion-skin"]').exists()).toBe(true)
    expect(w.find('[data-testid="image-compare"]').exists()).toBe(false)
    expect(toggle.attributes('aria-pressed')).toBe('true')
    expect(localStorage.getItem('tor.compare-mode.image')).toBe('onion')
    // and back: the island returns pinned on side-by-side
    await toggle.trigger('click')
    await flushPromises()
    await nextTick()
    await flushPromises()
    expect(w.find('[data-testid="image-compare"]').exists()).toBe(true)
    expect(w.find('[data-testid="tab-side-by-side"]').attributes('aria-current')).toBe('true')
  })

  it('an identical pair (same blob hash) flags identical', () => {
    const pair = pairAttachments(
      [side(link({ id: 'same', name: 'shot.png', contentType: 'image/png' }), 'base')],
      [side(link({ id: 'same', name: 'shot.png', contentType: 'image/png' }), 'current')],
    )[0]!
    const w = mount(AttachmentPairView, { props: { pair } })
    expect(w.find('.pair-flag').text()).toBe('identical')
    w.unmount()
  })
})

describe('AttachmentPairView — text pairs', () => {
  it('defaults to the synced CodeViewer pair with both sides loaded', async () => {
    mockBlobs({ 't-base': 'line A\nline B', 't-cur': 'line A\nline B2' })
    const w = mount(AttachmentPairView, { props: { pair: textPair() } })
    await flushPromises()
    const synced = w.find('[data-testid="text-pair-synced"]')
    expect(synced.exists()).toBe(true)
    expect(synced.text()).toContain('line A')
    expect(synced.text()).toContain('line B2')
    expect(w.findAll('.pair-col-label').map((l) => l.text())).toEqual(['Base', 'Current'])
  })

  it('switching to Diff mounts TextCompare and persists the choice', async () => {
    mockBlobs({ 't-base': 'a', 't-cur': 'b' })
    const w = mount(AttachmentPairView, { props: { pair: textPair() } })
    await flushPromises()
    await w.find('[data-testid="pair-text-diff"]').trigger('click')
    await nextTick()
    expect(w.find('[data-testid="text-compare"]').exists()).toBe(true)
    expect(localStorage.getItem('tor.compare-mode.text')).toBe('diff')
    w.unmount()
    // the next text pair opens in diff mode (per-kind persistence)
    const w2 = mount(AttachmentPairView, { props: { pair: textPair() } })
    await flushPromises()
    expect(w2.find('[data-testid="text-compare"]').exists()).toBe(true)
    w2.unmount()
  })

  it('a side over the 512KB cap degrades to the download note (no silent truncation)', async () => {
    const pair = pairAttachments(
      [side(link({ id: 't-big', name: 'huge.log', contentType: 'text/plain', contentLength: 600 * 1024 }), 'base')],
      [side(link({ id: 't-cur', name: 'huge.log', contentType: 'text/plain' }), 'current')],
    )[0]!
    mockBlobs({ 't-cur': 'small' })
    const w = mount(AttachmentPairView, { props: { pair } })
    await flushPromises()
    expect(w.text()).toContain('too large')
    expect(w.find('[data-testid="text-pair-synced"]').exists()).toBe(false)
    expect(w.text()).toContain('Download base')
  })
})

describe('AttachmentPairView — other families and one-sided rows', () => {
  it('a video pair renders both players side-by-side', async () => {
    const pair = pairAttachments(
      [side(link({ id: 'v1', name: 'cast.mp4', contentType: 'video/mp4' }), 'base')],
      [side(link({ id: 'v2', name: 'cast.mp4', contentType: 'video/mp4' }), 'current')],
    )[0]!
    expect(pair.family).toBe('other')
    mockBlobs({ v1: 'v', v2: 'v' })
    const w = mount(AttachmentPairView, { props: { pair } })
    await flushPromises()
    const vids = w.findAll('video')
    expect(vids).toHaveLength(2)
    expect(vids.every((v) => v.attributes('controls') !== undefined)).toBe(true)
  })

  it('a base-only download-kind row shows the single side honestly', async () => {
    const pair = pairAttachments(
      [side(link({ id: 'd1', name: 'dump.bin', contentType: 'application/octet-stream', contentLength: 2048 }), 'base')],
      [],
    )[0]!
    expect(pair.onlyBase).toBe(true)
    mockBlobs({ d1: 'bin' })
    const w = mount(AttachmentPairView, { props: { pair } })
    await flushPromises()
    expect(w.find('.pair-flag').text()).toBe('base only')
    expect(w.text()).toContain('Download (2.0 KiB)')
    expect(w.text()).toContain('Not on this side')
  })

  it('a missed side says so, never a broken player', async () => {
    const pair = pairAttachments(
      [],
      [side(link({ id: 'm1', name: 'gone.png', contentType: 'image/png', missed: true }), 'current')],
    )[0]!
    mockBlobs({})
    const w = mount(AttachmentPairView, { props: { pair } })
    await flushPromises()
    expect(w.text()).toContain('Missed attachment')
    expect(w.find('img').exists()).toBe(false)
    // the missed side never fetched (no bytes exist to fetch)
    expect(apiBlobMock).not.toHaveBeenCalled()
  })
})

describe('AttachmentCompare — the list primitive', () => {
  it('renders the paired rows and the empty state', () => {
    const pairs = pairAttachments(
      [side(link({ id: 'h1', name: 'a.png', contentType: 'image/png' }), 'base')],
      [side(link({ id: 'h2', name: 'a.png', contentType: 'image/png' }), 'current')],
    )
    const w = mount(AttachmentCompare, { props: { pairs } })
    expect(w.findAll('[data-testid^="att-pair-"]')).toHaveLength(1)
    w.unmount()
    const empty = mount(AttachmentCompare, { props: { pairs: [] } })
    expect(empty.text()).toContain('No attachments on either side.')
  })
})

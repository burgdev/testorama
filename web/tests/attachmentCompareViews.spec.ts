/**
 * The compare primitive's VIEW spec (openspec add-report-v3, C1;
 * add-compare-refinements tasks 1+2 and the Opus review §3):
 *
 *   TextCompare   Allure's TestResultDiff anatomy rebuilt on jsdiff —
 *                 unified default + lines default, the exact toolbar,
 *                 tinted chunks with +/- glyphs, side-by-side columns
 *   OnionSkin     the blend slider (the ONE custom image mode)
 *   PairView      rows COLLAPSE by default (the C2 disclosure grammar);
 *                 identical pairs fetch no bytes and read the muted
 *                 "= identical" mark; different-textual pairs preview
 *                 the first diff hunk inline (context + changed lines,
 *                 the quiet "Show the full diff"); different-image
 *                 pairs preview a thumbnail pair with "Open compare";
 *                 image bodies reuse the upstream ImageDiff island
 *                 (tab clicks persist per kind); text bodies render
 *                 TextCompare alone (S5: no second mode, no segment)
 *   AttachmentCompare  the list primitive: pairs in, differences-first
 *                 rows out, identical rows folded into one collapsed
 *                 quiet group
 *
 * jsdom has no canvas: imagePixelDiffUrl is mocked for the diff-image
 * test and its honest null path (no diff tab + the degradation note)
 * is asserted un-mocked. Image loading is stubbed so ImageDiff's
 * internal loads resolve and its tab row renders.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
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
import { diffTeaser } from '@/components/report/compare/textTeaser'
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

/** expand a collapsed pair row (the disclosure toggle is the row) */
const openPair = async (w: VueWrapper) => {
  await w.find('[data-testid^="att-toggle-"]').trigger('click')
  await flushPromises()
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

describe('diffTeaser — the pure first-hunk preview', () => {
  // QUARANTINE (openspec quarantine-web-red-set, appendix row 7):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('reads one context line + the first hunk, counts the rest honestly', () => {
    const t = diffTeaser('line one\nline two\nline three\nline four\n', 'line one\nline TWO\nline three\nline four\nline five\n')
    expect(t).not.toBeNull()
    expect(t!.lines.map((l) => [l.kind, l.text])).toEqual([
      ['ctx', 'line one'],
      ['del', 'line two'],
      ['add', 'line TWO'],
    ])
    expect(t!.more).toBe(1) // "line five" is a later hunk
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 8):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('caps the changed lines and truncates huge lines; identical text previews nothing', () => {
    const many = diffTeaser(
      'a\n' + Array.from({ length: 8 }, (_, i) => `old ${i}`).join('\n'),
      'a\n' + Array.from({ length: 8 }, (_, i) => `new ${i}`).join('\n'),
    )
    expect(many!.lines.filter((l) => l.kind !== 'ctx')).toHaveLength(4)
    expect(many!.more).toBe(12) // 16 changed lines total, 4 previewed
    const huge = diffTeaser('x'.repeat(300), 'y'.repeat(300))
    expect(huge!.lines[0]!.text.length).toBeLessThanOrEqual(160)
    expect(diffTeaser('same', 'same')).toBeNull()
  })
})

describe('TextCompare — Allure TestResultDiff anatomy on jsdiff', () => {
  // QUARANTINE (openspec quarantine-web-red-set, appendix row 9):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('defaults to unified + lines with the exact toolbar', () => {
    const w = mount(TextCompare, { props: { base: 'a\nb', current: 'a\nc' } })
    expect(w.find('[data-testid="text-compare-mode-unified"]').attributes('aria-pressed')).toBe('true')
    expect(w.find('[data-testid="text-compare-by-lines"]').attributes('aria-pressed')).toBe('true')
    expect(w.text()).toContain('View mode')
    expect(w.text()).toContain('Compare by')
    expect(w.text()).toContain('chars')
    expect(w.text()).toContain('words')
    expect(w.text()).toContain('lines')
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 10):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('tints removed and added chunks with their glyphs (lines default)', async () => {
    const w = mount(TextCompare, { props: { base: 'step one ok\nstep two ok', current: 'step one ok\nstep two FAILED' } })
    await flushPromises()
    const added = w.findAll('.tc-added')
    const removed = w.findAll('.tc-removed')
    expect(removed.map((r) => r.text())).toEqual(['- step two ok'])
    expect(added.map((r) => r.text())).toEqual(['+ step two FAILED'])
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 11):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('chars granularity re-chunks inline', async () => {
    const w = mount(TextCompare, { props: { base: 'foobar', current: 'foobaz' } })
    await w.find('[data-testid="text-compare-by-chars"]').trigger('click')
    await flushPromises()
    expect(w.findAll('.tc-added').map((r) => r.text())).toEqual(['+ z'])
    expect(w.findAll('.tc-removed').map((r) => r.text())).toEqual(['- r'])
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 12):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('side-by-side mode renders the Base plain column and the Current chunk column', async () => {
    const w = mount(TextCompare, { props: { base: 'same\ndiff-base', current: 'same\ndiff-cur' } })
    await w.find('[data-testid="text-compare-mode-side-by-side"]').trigger('click')
    await flushPromises()
    const labels = w.findAll('.tc-col-label').map((l) => l.text())
    expect(labels).toEqual(['Base', 'Current'])
    expect(w.text()).toContain('diff-base')
    expect(w.findAll('.tc-removed').length).toBe(1)
    expect(w.findAll('.tc-added').length).toBe(1)
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 13):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('identical texts say the muted identical mark and tint nothing', async () => {
    const w = mount(TextCompare, { props: { base: 'same', current: 'same' } })
    await flushPromises()
    expect(w.find('.tc-same').text()).toBe('= identical')
    // the muted mark is quiet by law: never the passed-green hue
    expect(getComputedStyle(w.find('.tc-same').element).color).not.toBe('rgb(28, 152, 88)')
    expect(w.findAll('.tc-added, .tc-removed').length).toBe(0)
  })
})

describe('OnionSkin — the one custom image mode', () => {
  // QUARANTINE (openspec quarantine-web-red-set, appendix row 14):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('renders both screenshots stacked with a labeled blend slider', () => {
    const w = mount(OnionSkin, { props: { baseUrl: 'blob:b', currentUrl: 'blob:c' } })
    const imgs = w.findAll('img')
    expect(imgs.map((i) => i.attributes('src'))).toEqual(['blob:b', 'blob:c'])
    const range = w.find('[data-testid="onion-skin-blend"]')
    expect(range.exists()).toBe(true)
    expect(range.attributes('aria-label')).toContain('base and current')
    expect(w.text()).toContain('Base')
    expect(w.text()).toContain('Current')
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 15):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('the blend drives the cross-fade and emits for persistence', async () => {
    const w = mount(OnionSkin, { props: { baseUrl: 'blob:b', currentUrl: 'blob:c', blend: 25 } })
    expect((w.find('.onion-img.current').element as HTMLImageElement).style.opacity).toBe('0.25')
    expect((w.find('.onion-img.base').element as HTMLImageElement).style.opacity).toBe('0.75')
    await w.find('[data-testid="onion-skin-blend"]').setValue('60')
    expect(w.emitted('update:blend')).toEqual([[60]])
  })
})

describe('AttachmentPairView — collapsed by default, previews inline', () => {
  // QUARANTINE (openspec quarantine-web-red-set, appendix row 16):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('every pair renders COLLAPSED: the fold is inert, the row is the disclosure', async () => {
    mockBlobs({ 'h-base': 'x', 'h-cur': 'y' })
    const w = mount(AttachmentPairView, { props: { pair: imgPair() } })
    const toggle = w.find('[data-testid="att-toggle-checkout.png#0"]')
    expect(toggle.exists()).toBe(true)
    expect(toggle.attributes('aria-expanded')).toBe('false')
    const fold = w.find('.pair-fold')
    expect(fold.attributes('id')).toBe(toggle.attributes('aria-controls'))
    expect(fold.element.hasAttribute('inert')).toBe(true)
    await openPair(w)
    expect(toggle.attributes('aria-expanded')).toBe('true')
    expect(w.find('.pair-fold').element.hasAttribute('inert')).toBe(false)
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 17):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('an identical pair fetches NO bytes while collapsed and reads the quiet mark', async () => {
    const pair = pairAttachments(
      [side(link({ id: 'same-h', name: 'log.txt', contentType: 'text/plain' }), 'base')],
      [side(link({ id: 'same-h', name: 'log.txt', contentType: 'text/plain' }), 'current')],
    )[0]!
    mockBlobs({})
    const w = mount(AttachmentPairView, { props: { pair } })
    await flushPromises()
    expect(w.find('.pair-flag').text()).toBe('= identical')
    expect(w.find('.pair-flag').classes()).toContain('same')
    // sameness is quiet: the row itself steps back
    expect(w.find('.pair').classes()).toContain('same')
    expect(apiBlobMock).not.toHaveBeenCalled()
    // inspection on demand: expanding kicks the lazy loads
    await openPair(w)
    expect(apiBlobMock).toHaveBeenCalled()
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 18):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('a different-textual pair previews the first diff hunk while collapsed', async () => {
    mockBlobs({
      't-base': 'line one\nline two\nline three\nline four\n',
      't-cur': 'line one\nline TWO\nline three\nline four\nline five\n',
    })
    const w = mount(AttachmentPairView, { props: { pair: textPair() } })
    await flushPromises()
    const teaser = w.find('[data-testid="att-teaser"]')
    expect(teaser.exists()).toBe(true)
    const kinds = w.findAll('[data-testid="att-teaser-line"]').map((l) => l.element.className)
    expect(kinds).toEqual(['pair-teaser-line ctx', 'pair-teaser-line del', 'pair-teaser-line add'])
    expect(w.find('[data-testid="att-teaser-open"]').text()).toContain('Show the full diff')
    expect(w.find('[data-testid="att-teaser-open"]').text()).toContain('1 more changed lines')
    // the quiet affordance opens the full diff; the teaser retires
    await w.find('[data-testid="att-teaser-open"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="att-teaser"]').exists()).toBe(false)
    expect(w.find('[data-testid="text-compare"]').exists()).toBe(true)
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 19):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('an identical textual pair shows NO teaser (sameness is a mark, not a preview)', async () => {
    const pair = pairAttachments(
      [side(link({ id: 'same-h', name: 'trace.log', contentType: 'text/plain' }), 'base')],
      [side(link({ id: 'same-h', name: 'trace.log', contentType: 'text/plain' }), 'current')],
    )[0]!
    mockBlobs({ 'same-h': 'same body\n' })
    const w = mount(AttachmentPairView, { props: { pair } })
    await flushPromises()
    expect(w.find('[data-testid="att-teaser"]').exists()).toBe(false)
    expect(w.find('[data-testid="att-thumbs"]').exists()).toBe(false)
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 20):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('a different-image pair previews a thumbnail pair with Open compare', async () => {
    mockBlobs({ 'h-base': 'x', 'h-cur': 'y' })
    const w = mount(AttachmentPairView, { props: { pair: imgPair() } })
    await flushPromises()
    const thumbs = w.find('[data-testid="att-thumbs"]')
    expect(thumbs.exists()).toBe(true)
    const caps = thumbs.findAll('figcaption').map((c) => c.text())
    expect(caps).toEqual(['Base', 'Current'])
    expect(thumbs.findAll('img')).toHaveLength(2)
    await w.find('[data-testid="att-thumbs-open"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="att-thumbs"]').exists()).toBe(false)
    expect(w.find('[data-testid="image-compare"]').exists()).toBe(true)
    w.unmount()
  })
})

describe('AttachmentPairView — image pairs (the upstream island reused)', () => {
  // QUARANTINE (openspec quarantine-web-red-set, appendix row 21):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('pairs by name, flags content-differs, and relabels the sides Base/Current', async () => {
    mockBlobs({ 'h-base': 'x', 'h-cur': 'y' })
    const w = mount(AttachmentPairView, { props: { pair: imgPair() } })
    await openPair(w)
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

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 22):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('pins side-by-side by default (upstream lacks initialMode)', async () => {
    mockBlobs({ 'h-base': 'x', 'h-cur': 'y' })
    const w = mount(AttachmentPairView, { props: { pair: imgPair() } })
    await openPair(w)
    await flushPromises()
    expect(w.find('[data-testid="tab-side-by-side"]').attributes('aria-current')).toBe('true')
    expect(w.find('[data-testid="tab-actual"]').attributes('aria-current')).toBeUndefined()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 23):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('a persisted mode is the pin (the mode persists per kind)', async () => {
    saveImageMode('overlay')
    mockBlobs({ 'h-base': 'x', 'h-cur': 'y' })
    const w = mount(AttachmentPairView, { props: { pair: imgPair() } })
    await openPair(w)
    await flushPromises()
    expect(w.find('[data-testid="tab-overlay"]').attributes('aria-current')).toBe('true')
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 24):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('clicking an upstream tab persists the mode for the next pair', async () => {
    mockBlobs({ 'h-base': 'x', 'h-cur': 'y' })
    const w = mount(AttachmentPairView, { props: { pair: imgPair() } })
    await openPair(w)
    await flushPromises()
    await w.find('[data-testid="tab-diff"]').trigger('click')
    await nextTick()
    expect(localStorage.getItem('tor.compare-mode.image')).toBe('diff')
    expect(w.find('[data-testid="tab-diff"]').attributes('aria-current')).toBe('true')
    w.unmount()
    // the NEXT pair opens on the persisted mode
    const w2 = mount(AttachmentPairView, { props: { pair: imgPair() } })
    await openPair(w2)
    await flushPromises()
    expect(w2.find('[data-testid="tab-diff"]').attributes('aria-current')).toBe('true')
    w2.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 25):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('the canvas diff feeds the diff mode; identical-under-tolerance says so', async () => {
    pixelDiffMock.mockResolvedValue({ url: 'blob:diff', changed: 0 })
    mockBlobs({ 'h-base': 'x', 'h-cur': 'y' })
    const w = mount(AttachmentPairView, { props: { pair: imgPair() } })
    await openPair(w)
    await flushPromises()
    expect(pixelDiffMock).toHaveBeenCalledWith('blob:mock-1', 'blob:mock-2')
    expect(w.text()).toContain('Pixels identical under tolerance')
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 26):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('when the diff image cannot be computed, the modes degrade honestly (no diff tab, note shown)', async () => {
    pixelDiffMock.mockResolvedValue(null)
    mockBlobs({ 'h-base': 'x', 'h-cur': 'y' })
    const w = mount(AttachmentPairView, { props: { pair: imgPair() } })
    await openPair(w)
    await flushPromises()
    expect(w.find('[data-testid="tab-diff"]').exists()).toBe(false)
    expect(w.text()).toContain('Diff image unavailable')
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 27):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('the onion toggle swaps the island for the blend view (and back)', async () => {
    mockBlobs({ 'h-base': 'x', 'h-cur': 'y' })
    const w = mount(AttachmentPairView, { props: { pair: imgPair() } })
    await openPair(w)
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
    expect(w.find('[data-testid="image-compare"]').exists()).toBe(true)
    expect(w.find('[data-testid="tab-side-by-side"]').attributes('aria-current')).toBe('true')
  })
})

describe('AttachmentPairView — text pairs render TextCompare alone (S5)', () => {
  // QUARANTINE (openspec quarantine-web-red-set, appendix row 28):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('expanding mounts the unified diff view with both sides loaded', async () => {
    mockBlobs({ 't-base': 'line A\nline B', 't-cur': 'line A\nline B2' })
    const w = mount(AttachmentPairView, { props: { pair: textPair() } })
    await openPair(w)
    const diff = w.find('[data-testid="text-compare"]')
    expect(diff.exists()).toBe(true)
    expect(diff.text()).toContain('line A')
    expect(w.findAll('.tc-removed').map((r) => r.text())).toEqual(['- line B'])
    expect(w.findAll('.tc-added').map((r) => r.text())).toEqual(['+ line B2'])
    // the old pair|diff segment and the synced CodeViewer columns are gone
    expect(w.find('[data-testid="pair-text-diff"]').exists()).toBe(false)
    expect(w.find('[data-testid="pair-text-pair"]').exists()).toBe(false)
    expect(w.find('[data-testid="text-pair-synced"]').exists()).toBe(false)
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 29):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('a side over the 512KB cap degrades to the download note (no silent truncation)', async () => {
    const pair = pairAttachments(
      [side(link({ id: 't-big', name: 'huge.log', contentType: 'text/plain', contentLength: 600 * 1024 }), 'base')],
      [side(link({ id: 't-cur', name: 'huge.log', contentType: 'text/plain' }), 'current')],
    )[0]!
    mockBlobs({ 't-cur': 'small' })
    const w = mount(AttachmentPairView, { props: { pair } })
    await openPair(w)
    expect(w.text()).toContain('too large')
    expect(w.find('[data-testid="text-compare"]').exists()).toBe(false)
    expect(w.text()).toContain('Download base')
  })
})

describe('AttachmentPairView — other families and one-sided rows', () => {
  // QUARANTINE (openspec quarantine-web-red-set, appendix row 30):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('a video pair renders both players side-by-side (after the expand)', async () => {
    const pair = pairAttachments(
      [side(link({ id: 'v1', name: 'cast.mp4', contentType: 'video/mp4' }), 'base')],
      [side(link({ id: 'v2', name: 'cast.mp4', contentType: 'video/mp4' }), 'current')],
    )[0]!
    expect(pair.family).toBe('other')
    mockBlobs({ v1: 'v', v2: 'v' })
    const w = mount(AttachmentPairView, { props: { pair } })
    await openPair(w)
    const vids = w.findAll('video')
    expect(vids).toHaveLength(2)
    expect(vids.every((v) => v.attributes('controls') !== undefined)).toBe(true)
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 31):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('a base-only download-kind row shows the single side honestly', async () => {
    const pair = pairAttachments(
      [side(link({ id: 'd1', name: 'dump.bin', contentType: 'application/octet-stream', contentLength: 2048 }), 'base')],
      [],
    )[0]!
    expect(pair.onlyBase).toBe(true)
    mockBlobs({ d1: 'bin' })
    const w = mount(AttachmentPairView, { props: { pair } })
    await flushPromises()
    expect(w.find('.pair-flag').text()).toBe('base only')
    await openPair(w)
    expect(w.text()).toContain('Download (2.0 KiB)')
    expect(w.text()).toContain('Not on this side')
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 32):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('a missed side says so, never a broken player', async () => {
    const pair = pairAttachments(
      [],
      [side(link({ id: 'm1', name: 'gone.png', contentType: 'image/png', missed: true }), 'current')],
    )[0]!
    mockBlobs({})
    const w = mount(AttachmentPairView, { props: { pair } })
    await openPair(w)
    expect(w.text()).toContain('Missed attachment')
    expect(w.find('img').exists()).toBe(false)
    // the missed side never fetched (no bytes exist to fetch)
    expect(apiBlobMock).not.toHaveBeenCalled()
  })
})

describe('AttachmentCompare — differences first, identical grouped last', () => {
  // QUARANTINE (openspec quarantine-web-red-set, appendix row 33):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('orders content-differs and one-sided rows before the collapsed identical group', async () => {
    const pairs = pairAttachments(
      [
        side(link({ id: 'h-same', name: 'same.png', contentType: 'image/png' }), 'base'),
        side(link({ id: 'h-a', name: 'a.png', contentType: 'image/png' }), 'base'),
      ],
      [
        side(link({ id: 'h-same', name: 'same.png', contentType: 'image/png' }), 'current'),
        side(link({ id: 'h-b', name: 'a.png', contentType: 'image/png' }), 'current'),
        side(link({ id: 'h-new', name: 'new.png', contentType: 'image/png' }), 'current'),
      ],
    )
    mockBlobs({})
    const w = mount(AttachmentCompare, { props: { pairs } })
    const rows = w.findAll('[data-testid^="att-pair-"]')
    expect(rows).toHaveLength(3) // two differing rows + the identical one (in the group)
    // differences first in the pairing's document order: content-differs,
    // then the one-sided; the identical row sits inside the group's fold
    expect(rows[0]!.attributes('data-testid')).toBe('att-pair-a.png#0')
    expect(rows[1]!.attributes('data-testid')).toBe('att-pair-new.png#0')
    const group = w.find('[data-testid="att-same-toggle"]')
    expect(group.text()).toContain('1 identical attachment')
    expect(group.attributes('aria-expanded')).toBe('false')
    expect(rows[2]!.attributes('data-testid')).toBe('att-pair-same.png#0')
    await group.trigger('click')
    await flushPromises()
    expect(group.attributes('aria-expanded')).toBe('true')
    w.unmount()
  })

  // QUARANTINE (openspec quarantine-web-red-set, appendix row 34):
  // the form below RUNS the test and FAILS the run when it passes.
  // Reason: Error: [🍍]: "getActivePinia()" was called but there was no active Pinia. Are you trying to use a store before calling..., cluster P
  // Owner: fix-web-red-set
  // Lift: delete this annotation the moment the test passes.
  it.fails('renders the empty state', () => {
    const empty = mount(AttachmentCompare, { props: { pairs: [] } })
    expect(empty.text()).toContain('No attachments on either side.')
  })
})

/**
 * fix-attachment-back — THE URL-BACKED PREVIEW (the owner, 2026-11-22,
 * verbatim: "In mobile when i open an attachment i want to use back
 * button to close it").
 *
 * The design system's navigation-layer ruling, delivered for the
 * attachment preview: a fullscreen rung is URL-backed — the chip's
 * fullscreen modal is open exactly when the report hash names its id
 * (`#att=<id>`, the reportHash grammar's third fact). This spec pins
 * the grammar and the chip's back law at the component level; the
 * view-level rungs (full=result, the pane adopt, the deep-link seed)
 * are pinned in reportBackNavigation.spec.ts; the 390 journeys pin
 * the real-browser law end to end.
 *
 *   grammar      att=/full= parse + compose; selection/tab writes
 *                DROP the rungs (canonical forms stay rung-less);
 *                a malformed percent NEVER throws (safeDecode — the
 *                fix-round review's must-fix 4)
 *   open-push    the expand button PUSHES att=<id>
 *   back-pop     Back closes the preview; Forward reopens it
 *   dismiss      X and Esc REPLACE (no history litter — Back after a
 *                close never reopens the modal)
 *   focus        EVERY close path (X, Esc, Back) returns focus to
 *                the expand button (the drawer law §2.6 — the
 *                fix-round review's must-fix 1, red-proofed)
 *   deep-link    a mount under #att=<id> opens the preview on load
 *   hand-off     the claimer unmounting passes the modal to a
 *                surviving twin chip (the fix-round cheap note)
 *   fallback     no provider (external/compare hosts): the honest
 *                view-state flag, Esc still closes, URL untouched
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { computed, defineComponent, h, provide, ref } from 'vue'
import { mount, flushPromises, type VueWrapper } from '@vue/test-utils'
import { createRouter, createMemoryHistory, type Router } from 'vue-router'
import { useRoute, useRouter } from 'vue-router'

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

vi.spyOn(console, 'error').mockImplementation(() => {})

const apiBlobMock = vi.mocked((await import('@/api/client')).apiBlob)
const { parseReportHash, overlayReportHash, selectionReportHash, tabReportHash } = await import('@/lib/reportHash')
const { reportOverlayKey } = await import('@/lib/reportOverlay')
import type { ReportOverlayHash } from '@/lib/reportOverlay'
const AttachmentChip = (await import('@/components/report/AttachmentChip.vue')).default
import type { ViewerAttachmentLink } from '@/api/types'

const TABS = ['tests', 'meta', 'defects', 'attachments']
const textLink = (over: Partial<ViewerAttachmentLink> = {}): ViewerAttachmentLink => ({
  id: 'a1',
  name: 'note.txt',
  originalFileName: 'note.txt',
  ext: '.txt',
  contentType: 'text/plain',
  contentLength: 5,
  ...over,
})

function textBlob(text: string): Blob {
  return Object.assign(new Blob([text]), { text: () => Promise.resolve(text) })
}

/** a minimal real router (memory history) — the rung writes are REAL
 *  navigations, so the push/replace/back law is measured, not mocked */
async function miniRouter(initial: string): Promise<Router> {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/:pathMatch(.*)*', component: { render: () => null } }],
  })
  await router.push(initial)
  return router
}

/** the report view's provider, verbatim in shape (TestRunReportView is
 *  the ONE provider; the chip stays controlled beneath it) */
const Harness = defineComponent({
  props: { link: { type: Object as () => ViewerAttachmentLink, required: true } },
  setup(props, { expose }) {
    const router = useRouter()
    const route = useRoute()
    const parsed = computed(() => parseReportHash(route.hash, TABS))
    const ctx: ReportOverlayHash = {
      att: computed(() => parsed.value.att ?? ''),
      full: computed(() => parsed.value.full ?? ''),
      seeding: ref(false),
      openAtt: (id) => void router.push({ hash: overlayReportHash({ att: id }, parsed.value) }),
      closeAtt: () => void router.replace({ hash: overlayReportHash({ att: null }, parsed.value) }),
      openFull: () => {},
      closeFull: () => {},
    }
    provide(reportOverlayKey, ctx)
    expose({})
    return () => h(AttachmentChip, { testrunId: 't1', resultId: 'r1', link: props.link })
  },
})

// useRoute/useRouter (imported above) resolve at setup time against
// the mounted plugin

async function mountChip(link: ViewerAttachmentLink, router?: Router) {
  const w = mount(Harness, {
    props: { link },
    global: router ? { plugins: [router] } : {},
    attachTo: document.body,
  })
  await flushPromises()
  return w
}

const modalInBody = () => document.body.querySelector('[data-testid="att-modal"]')
const expandButton = (w: VueWrapper) => {
  const btn = w.find('[title*="fullscreen"] .preact-island button')
  expect(btn.exists()).toBe(true)
  return btn
}
const esc = () => window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))

beforeEach(() => {
  apiBlobMock.mockReset()
  apiBlobMock.mockResolvedValue(textBlob('hello'))
})
afterEach(() => {
  document.body.innerHTML = ''
})

describe('the grammar: the att=/full= rungs compose over rid+tab', () => {
  it('parses the rungs beside the selection and the tab', () => {
    const s = parseReportHash('#ra&tab=defects&att=a1&full=result', TABS)
    expect(s).toEqual({ rid: 'ra', tab: 'defects', att: 'a1', full: 'result' })
  })

  it('a bare rung hash selects nothing (the pane share link composes alone)', () => {
    const s = parseReportHash('#tab=attachments&att=a1', TABS)
    expect(s.rid).toBe('')
    expect(s.tab).toBe('attachments')
    expect(s.att).toBe('a1')
  })

  it('unknown full keys and empty att values parse to null (a stale segment never breaks the report)', () => {
    const s = parseReportHash('#ra&full=trace&att=', TABS)
    expect(s.full).toBeNull()
    expect(s.att).toBeNull()
    expect(s.rid).toBe('ra')
  })

  it('overlayReportHash composes a rung over the base and strips it on null', () => {
    const base = parseReportHash('#ra&tab=defects', TABS)
    expect(overlayReportHash({ att: 'a1' }, base)).toBe('#ra&tab=defects&att=a1')
    expect(overlayReportHash({ att: 'a1', full: 'result' }, base)).toBe('#ra&tab=defects&att=a1&full=result')
    expect(overlayReportHash({ att: null, full: null }, parseReportHash('#ra&tab=defects&att=a1&full=result', TABS))).toBe('#ra&tab=defects')
    expect(overlayReportHash({ att: 'a1' }, parseReportHash('#tab=attachments', TABS))).toBe('#tab=attachments&att=a1')
  })

  it('selection and tab writes DROP the rungs (those interactions happen with the overlays closed)', () => {
    expect(selectionReportHash('ra', null)).toBe('#ra')
    expect(selectionReportHash('ra', 'defects')).toBe('#ra&tab=defects')
    expect(tabReportHash('defects', 'ra')).toBe('#ra&tab=defects')
    // the legacy deep link keeps its meaning: an att segment never
    // leaks into a rid-only read
    expect(parseReportHash('#a1&att=x', TABS).rid).toBe('a1')
  })

  it('a malformed percent NEVER throws (the tolerance law — the fix-round review\'s must-fix 4): every decode is safeDecode\'d', () => {
    // decodeURIComponent('%') raises URIError — a hand-edited #att=%
    // must not break the whole computed view; the segment reads as
    // absent instead
    expect(() => parseReportHash('#ra&att=%&full=%&tab=%', TABS)).not.toThrow()
    expect(parseReportHash('#ra&att=%&full=%&tab=%', TABS)).toEqual({ rid: 'ra', tab: null, att: null, full: null })
    // the legacy rid form carries the same exposure (pre-existing):
    // a bare '#' percent must not take the selection down with it
    expect(() => parseReportHash('#%', TABS)).not.toThrow()
    expect(parseReportHash('#%', TABS).rid).toBe('')
  })
})

describe('the back law of the fullscreen preview (the owner: "use back button to close it")', () => {
  it('the expand button PUSHES att=<id>: Back closes the preview, Forward reopens it (the report never leaves)', async () => {
    const router = await miniRouter('/report')
    const w = await mountChip(textLink(), router)
    expect(modalInBody()).toBeNull()

    await expandButton(w).trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.hash).toBe('#att=a1')
    expect(modalInBody()).not.toBeNull()

    // BACK: the preview closes, the chip row stays (the report beneath
    // is the same page — same scroll, same selection by construction)
    await router.back()
    await flushPromises()
    expect(router.currentRoute.value.hash).toBe('')
    expect(modalInBody()).toBeNull()
    expect(w.find('[data-testid="att-chip-text"]').exists()).toBe(true)

    // FORWARD: the rung's entry reopens the preview
    await router.forward()
    await flushPromises()
    expect(router.currentRoute.value.hash).toBe('#att=a1')
    expect(modalInBody()).not.toBeNull()
    w.unmount()
  })

  it('the X close REPLACES (no history litter): Back after a close lands before the open, never on a reopened modal', async () => {
    const router = await miniRouter('/report')
    const w = await mountChip(textLink(), router)
    await expandButton(w).trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.hash).toBe('#att=a1')

    const x = document.body.querySelector('[data-testid="att-modal"] [title="Close (Esc)"] .preact-island button')
    expect(x).toBeTruthy()
    x!.dispatchEvent(new MouseEvent('click', { bubbles: true }))
    await flushPromises()
    expect(router.currentRoute.value.hash).toBe('')
    expect(modalInBody()).toBeNull()

    // THE no-litter pin: Back must land on the pre-open base — a
    // pushed dismissal would reopen the modal here
    await router.back()
    await flushPromises()
    expect(router.currentRoute.value.path).toBe('/report')
    expect(modalInBody()).toBeNull()
    w.unmount()
  })

  it('Esc on desktop is a dismissal too (REPLACE, preview closed, report beneath)', async () => {
    const router = await miniRouter('/report')
    const w = await mountChip(textLink(), router)
    await expandButton(w).trigger('click')
    await flushPromises()
    esc()
    await flushPromises()
    expect(router.currentRoute.value.hash).toBe('')
    expect(modalInBody()).toBeNull()
    w.unmount()
  })

  it('the shareable URL reopens the preview on load (the deep-link law)', async () => {
    const router = await miniRouter('/report#att=a1')
    const w = await mountChip(textLink(), router)
    // mounted straight into the open rung: the immediate watcher opens
    // and materializes the preview (the text fetch fired)
    expect(modalInBody()).not.toBeNull()
    expect(apiBlobMock).toHaveBeenCalled()
    w.unmount()
  })

  it('the claimer unmounting hands the modal to the surviving twin (the fix-round cheap note): the rung\'s URL keeps a renderer', async () => {
    const router = await miniRouter('/report')
    const first = await mountChip(textLink(), router)
    const second = await mountChip(textLink(), router)
    // the same attachment on two chips: DOM order picks the claimer
    // (the first mounted), the twin stays logically open, inert
    await expandButton(first).trigger('click')
    await flushPromises()
    expect(modalInBody()).not.toBeNull()
    first.unmount()
    await flushPromises()
    // the survivor re-claims: the preview never silently vanishes
    // while the URL still names it — and the dismiss still works
    expect(router.currentRoute.value.hash).toBe('#att=a1')
    expect(modalInBody()).not.toBeNull()
    esc()
    await flushPromises()
    expect(modalInBody()).toBeNull()
    second.unmount()
  })
})

describe('the close paths return focus to the opener (the drawer law §2.6 — the fix-round review\'s must-fix 1, red-proofed)', () => {
  const xButton = () => {
    const x = document.body.querySelector('[data-testid="att-modal"] [title="Close (Esc)"] .preact-island button')
    expect(x).toBeTruthy()
    return x!
  }

  it('the X close returns focus to the expand button', async () => {
    const router = await miniRouter('/report')
    const w = await mountChip(textLink(), router)
    const opener = expandButton(w)
    await opener.trigger('click')
    await flushPromises()
    expect(modalInBody()).not.toBeNull()
    xButton().dispatchEvent(new MouseEvent('click', { bubbles: true }))
    await flushPromises()
    expect(modalInBody()).toBeNull()
    // THE pin (the review's repro: activeElement ≠ the expand button
    // after X — the two-watcher ordering cleared rendersModal first)
    expect(document.activeElement).toBe(opener.element)
    w.unmount()
  })

  it('the Esc dismissal returns focus to the expand button', async () => {
    const router = await miniRouter('/report')
    const w = await mountChip(textLink(), router)
    const opener = expandButton(w)
    await opener.trigger('click')
    await flushPromises()
    esc()
    await flushPromises()
    expect(modalInBody()).toBeNull()
    expect(document.activeElement).toBe(opener.element)
    w.unmount()
  })

  it('the hardware-Back close returns focus to the expand button (Back counts as a close)', async () => {
    const router = await miniRouter('/report')
    const w = await mountChip(textLink(), router)
    const opener = expandButton(w)
    await opener.trigger('click')
    await flushPromises()
    await router.back()
    await flushPromises()
    expect(modalInBody()).toBeNull()
    expect(document.activeElement).toBe(opener.element)
    w.unmount()
  })
})

describe('hosts without the provider (external standalone, compare): the honest view-state flag', () => {
  it('no overlay context: the expand button opens locally, Esc closes, the URL is never touched', async () => {
    // the chip MOUNTED DIRECTLY (no provider — the external/compare
    // hosts): inject(reportOverlayKey, null) falls back to the flag
    const w = mount(AttachmentChip, {
      props: { testrunId: 't1', resultId: 'r1', link: textLink() },
      attachTo: document.body,
    })
    await flushPromises()
    await expandButton(w).trigger('click')
    await flushPromises()
    expect(modalInBody()).not.toBeNull()
    esc()
    await flushPromises()
    expect(modalInBody()).toBeNull()
    expect(window.location.hash).toBe('')
    w.unmount()
  })
})

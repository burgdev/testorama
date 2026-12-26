/**
 * fix-attachment-back → S6 — THE URL-BACKED PREVIEW (the owner,
 * 2026-11-22, verbatim: "In mobile when i open an attachment i want
 * to use back button to close it").
 *
 * The design system's navigation-layer ruling, delivered for the
 * attachment preview: a fullscreen rung is URL-backed. S6 moved the
 * rung from the report hash (`#att=<id>`, fix-attachment-back) onto
 * the GLOBAL `?fs=att:<id>` query grammar (useOverlayRoute +
 * TorFullscreen, DESIGN §7.4/§7.8): the chip's fullscreen preview is
 * open exactly when the route's `?fs=` names its id — on EVERY host
 * (the report, the compare surfaces, the external standalone view);
 * the provide/inject contract it replaces was the report route's own.
 * The view-level rungs (`?fs=result:`, the pane adopt, the deep-link
 * seed) are pinned in reportBackNavigation.spec.ts; the 390 journeys
 * pin the real-browser law end to end.
 *
 *   grammar      parseFs + the summary rung compose; selection/tab
 *                writes DROP the `?fs=` flag; a malformed percent
 *                NEVER throws (safeDecode — the fix-round must-fix 4)
 *   open-push    the expand button PUSHES ?fs=att:<id>
 *   back-pop     Back closes the preview; Forward reopens it
 *   dismiss      X and Esc drop the flag (no history litter — Back
 *                after a close never reopens the preview)
 *   focus        EVERY close path (X, Esc, Back) returns focus to
 *                the expand button (the drawer law §2.6 — the layer
 *                stack's opener return)
 *   deep-link    a mount under ?fs=att:<id> opens the preview on load
 *   hand-off     the claimer unmounting passes the preview to a
 *                surviving twin chip (the fix-round cheap note)
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount, flushPromises, type VueWrapper } from '@vue/test-utils'
import { createRouter, createMemoryHistory, createWebHistory, type Router } from 'vue-router'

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
const { parseReportHash, selectionReportHash, summaryReportHash, tabReportHash } = await import('@/lib/reportHash')
const { parseFs, useOverlayRoute } = await import('@/composables/useOverlayRoute')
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

/** the chip mounts DIRECTLY (S6: it owns its rung on every host —
 *  there is no provider to fake anymore) */
async function mountChip(link: ViewerAttachmentLink, router?: Router) {
  const w = mount(AttachmentChip, {
    props: { testrunId: 't1', resultId: 'r1', link },
    global: router ? { plugins: [router] } : {},
    attachTo: document.body,
  })
  await flushPromises()
  return w
}

const modalInBody = () => document.body.querySelector('[data-testid="att-modal"]')
const expandButton = (w: VueWrapper) => {
  // fix-narrow-tier-overflow, item 3: the verb carries its own name (the wrapper's title is gone)
  const btn = w.find('.preact-island button[title*="fullscreen"]')
  expect(btn.exists()).toBe(true)
  return btn
}
const esc = () => window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))

/** TorFullscreen's exit SHRINK runs 320ms before its layer pops — a
 *  close assertion must let the leave finish (the real browser waits
 *  for hidden; jsdom needs the wall clock) */
const settleClose = async () => {
  await flushPromises()
  await new Promise((r) => setTimeout(r, 400))
  await flushPromises()
}

beforeEach(() => {
  apiBlobMock.mockReset()
  apiBlobMock.mockResolvedValue(textBlob('hello'))
})
afterEach(() => {
  document.body.innerHTML = ''
})

describe('the grammar: the ?fs= rung + the summary segment', () => {
  it('parseFs reads <kind>:<key>; malformed values select nothing (the URL is the truth)', () => {
    expect(parseFs('att:a1')).toEqual({ kind: 'att', key: 'a1' })
    expect(parseFs('result:res_01H8')).toEqual({ kind: 'result', key: 'res_01H8' })
    expect(parseFs('trace:')).toBeNull()
    expect(parseFs(':a1')).toBeNull()
    expect(parseFs('nonsense')).toBeNull()
    expect(parseFs(undefined)).toBeNull()
    expect(parseFs('BadKind:x')).toBeNull()
  })

  it('the report hash keeps its own two facts + the summary rung (S6: the att=/full= segments moved to ?fs=)', () => {
    const s = parseReportHash('#ra&tab=defects', TABS)
    expect(s).toEqual({ rid: 'ra', tab: 'defects', summary: false })
    expect(parseReportHash('#summary', TABS)).toEqual({ rid: '', tab: null, summary: true })
    expect(parseReportHash('#ra&summary', TABS).summary).toBe(true)
    // the old rung segments read as unknown segments: tolerated, inert
    expect(parseReportHash('#ra&att=a1&full=result', TABS)).toEqual({ rid: 'ra', tab: null, summary: false })
  })

  it('summaryReportHash composes the rung over rid+tab and strips it on false (canonical order: rid, tab, summary)', () => {
    const base = parseReportHash('#ra&tab=defects', TABS)
    expect(summaryReportHash(true, base)).toBe('#ra&tab=defects&summary')
    expect(summaryReportHash(true, parseReportHash('#tab=attachments', TABS))).toBe('#tab=attachments&summary')
    expect(summaryReportHash(false, parseReportHash('#ra&tab=defects&summary', TABS))).toBe('#ra&tab=defects')
    expect(summaryReportHash(false, parseReportHash('#summary', TABS))).toBe('')
  })

  it('selection and tab writes DROP the summary rung (a selection takes the sheet over)', () => {
    expect(selectionReportHash('ra', null)).toBe('#ra')
    expect(selectionReportHash('ra', 'defects')).toBe('#ra&tab=defects')
    expect(tabReportHash('defects', 'ra')).toBe('#ra&tab=defects')
    // the legacy deep link keeps its meaning: a summary segment never
    // leaks into a rid-only read
    expect(parseReportHash('#a1&summary', TABS).rid).toBe('a1')
  })

  it('a malformed percent NEVER throws (the tolerance law — the fix-round review\'s must-fix 4): every decode is safeDecode\'d', () => {
    // decodeURIComponent('%') raises URIError — a hand-edited hash
    // must not break the whole computed view; the segment reads as
    // absent instead
    expect(() => parseReportHash('#ra&tab=%&summary=%', TABS)).not.toThrow()
    // the legacy rid form carries the same exposure (pre-existing):
    // a bare '#' percent must not take the selection down with it
    expect(() => parseReportHash('#%', TABS)).not.toThrow()
    expect(parseReportHash('#%', TABS).rid).toBe('')
  })
})

describe('the back law of the fullscreen preview (the owner: "use back button to close it")', () => {
  it('the expand button PUSHES ?fs=att:<id>: Back closes the preview, Forward reopens it (the surface never leaves)', async () => {
    const router = await miniRouter('/report')
    const w = await mountChip(textLink(), router)
    expect(modalInBody()).toBeNull()

    await expandButton(w).trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query.fs).toBe('att:a1')
    expect(modalInBody()).not.toBeNull()

    // BACK: the preview closes, the chip row stays (the surface
    // beneath is the same page — same scroll, same selection)
    router.back()
    await settleClose()
    expect(router.currentRoute.value.query.fs).toBeUndefined()
    expect(modalInBody()).toBeNull()
    expect(w.find('[data-testid="att-chip-text"]').exists()).toBe(true)

    // FORWARD: the rung's entry reopens the preview
    router.forward()
    await flushPromises()
    expect(router.currentRoute.value.query.fs).toBe('att:a1')
    expect(modalInBody()).not.toBeNull()
    w.unmount()
  })

  it('the X close drops the flag (no history litter): Back after a close lands before the open, never on a reopened preview', async () => {
    const router = await miniRouter('/report')
    const w = await mountChip(textLink(), router)
    await expandButton(w).trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query.fs).toBe('att:a1')

    const x = document.body.querySelector('[data-testid="tor-fullscreen-close"]')
    expect(x).toBeTruthy()
    x!.dispatchEvent(new MouseEvent('click', { bubbles: true }))
    await settleClose()
    expect(router.currentRoute.value.query.fs).toBeUndefined()
    expect(modalInBody()).toBeNull()

    // THE no-litter pin: Back must land on the pre-open base — a
    // pushed dismissal would reopen the preview here
    router.back()
    await flushPromises()
    expect(router.currentRoute.value.path).toBe('/report')
    expect(modalInBody()).toBeNull()
    w.unmount()
  })

  it('Esc on desktop is a dismissal too (the layer stack consumes it; the flag drops, the surface beneath stays)', async () => {
    const router = await miniRouter('/report')
    const w = await mountChip(textLink(), router)
    await expandButton(w).trigger('click')
    await flushPromises()
    esc()
    await settleClose()
    expect(router.currentRoute.value.query.fs).toBeUndefined()
    expect(modalInBody()).toBeNull()
    w.unmount()
  })

  it('the shareable URL reopens the preview on load (the deep-link law)', async () => {
    const router = await miniRouter('/report?fs=att:a1')
    const w = await mountChip(textLink(), router)
    // mounted straight into the open rung: the immediate watcher opens
    // and materializes the preview (the text fetch fired)
    expect(modalInBody()).not.toBeNull()
    expect(apiBlobMock).toHaveBeenCalled()
    w.unmount()
  })

  it('the claimer unmounting hands the preview to the surviving twin (the fix-round cheap note): the rung\'s URL keeps a renderer', async () => {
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
    expect(router.currentRoute.value.query.fs).toBe('att:a1')
    expect(modalInBody()).not.toBeNull()
    esc()
    await settleClose()
    expect(modalInBody()).toBeNull()
    second.unmount()
  })
})

describe('the close paths return focus to the opener (the drawer law §2.6 — the layer stack\'s opener return)', () => {
  /** jsdom's synthetic click does not FOCUS the button (a real
   *  pointer click does) — focus it first so the layer's opener is
   *  the expand button, exactly like the browser */
  const clickFocused = async (btn: { element: Element; trigger: (e: string) => Promise<void> }) => {
    ;(btn.element as HTMLElement).focus()
    await btn.trigger('click')
  }

  it('the X close returns focus to the expand button', async () => {
    const router = await miniRouter('/report')
    const w = await mountChip(textLink(), router)
    const opener = expandButton(w)
    await clickFocused(opener)
    await flushPromises()
    expect(modalInBody()).not.toBeNull()
    const x = document.body.querySelector('[data-testid="tor-fullscreen-close"]')
    expect(x).toBeTruthy()
    x!.dispatchEvent(new MouseEvent('click', { bubbles: true }))
    await settleClose()
    expect(modalInBody()).toBeNull()
    expect(document.activeElement).toBe(opener.element)
    w.unmount()
  })

  it('the Esc dismissal returns focus to the expand button', async () => {
    const router = await miniRouter('/report')
    const w = await mountChip(textLink(), router)
    const opener = expandButton(w)
    await clickFocused(opener)
    await flushPromises()
    esc()
    await settleClose()
    expect(modalInBody()).toBeNull()
    expect(document.activeElement).toBe(opener.element)
    w.unmount()
  })

  it('the hardware-Back close returns focus to the expand button (Back counts as a close)', async () => {
    const router = await miniRouter('/report')
    const w = await mountChip(textLink(), router)
    const opener = expandButton(w)
    await clickFocused(opener)
    await flushPromises()
    router.back()
    await settleClose()
    expect(modalInBody()).toBeNull()
    expect(document.activeElement).toBe(opener.element)
    w.unmount()
  })
})

// ── openspec fix-attachment-viewer-ux (R1; P2): closing puts `fs` back as it
// was. The entry before is this page apart from `fs`, whatever its `fs` was:
// Back. THE MUTANT M2: closing drops `fs` although the entry before it is
// this page with another artifact. A web history: the memory one keeps no
// `history.state.back` to read.
describe('closing goes back to the artifact beneath', () => {
  const settle = () => new Promise((r) => setTimeout(r, 50))
  async function overlayOn(path: string) {
    window.history.replaceState(null, '', path)
    const router = createRouter({
      history: createWebHistory(),
      routes: [{ path: '/:pathMatch(.*)*', component: { render: () => null } }],
    })
    let overlay!: ReturnType<typeof useOverlayRoute>
    const w = mount({ setup() { overlay = useOverlayRoute(); return () => null } }, { global: { plugins: [router] } })
    await router.push(path)
    return { router, overlay, w }
  }

  it.each([
    ['the full-size result', 'fs=result%3Ar1', 'result:r1'],
    ['nothing', '', undefined],
  ])('an attachment opened over %s closes back to it', async (_over, fs, want) => {
    const { router, overlay, w } = await overlayOn(`/testruns/t1/report?q=1${fs ? `&${fs}` : ''}#r1`)
    const before = window.history.length
    overlay.openOverlay('att', 'h9')
    await settle()
    expect(router.currentRoute.value.query).toEqual({ q: '1', fs: 'att:h9' })
    await overlay.closeOverlay()
    await settle()
    expect(router.currentRoute.value.query.fs).toBe(want)
    expect(router.currentRoute.value.hash).toBe('#r1')
    // gone back, not written over: Forward reopens the attachment
    expect(window.history.length).toBe(before + 1)
    router.forward()
    await settle()
    expect(router.currentRoute.value.query.fs).toBe('att:h9')
    w.unmount()
  })

  // a report's own address may end in a slash; the pushed one does not
  it('an address ending in a slash is gone back to, and stands as it was', async () => {
    const { router, overlay, w } = await overlayOn('/testruns/t1/report/#r1')
    const before = window.history.length
    overlay.openOverlay('att', 'h9')
    await settle()
    // the case this pins: the route has lost the slash the entry before keeps
    await router.replace({ path: '/testruns/t1/report', query: router.currentRoute.value.query, hash: '#r1' })
    await overlay.closeOverlay()
    await settle()
    expect(window.location.pathname + window.location.hash).toBe('/testruns/t1/report/#r1')
    expect(window.history.length).toBe(before + 1)
    w.unmount()
  })

  it('an entry that differs beyond `fs` is not gone back to', async () => {
    const { router, overlay, w } = await overlayOn('/testruns/t1/report?fs=result%3Ar1')
    overlay.openOverlay('att', 'h9')
    await settle()
    await router.replace({ query: { fs: 'att:h9', tab: 'attachments' } })
    await overlay.closeOverlay()
    await settle()
    expect(router.currentRoute.value.query).toEqual({ tab: 'attachments' })
    w.unmount()
  })
})

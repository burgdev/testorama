/**
 * ReportViewer spec (openspec add-ui-refactor): the ONE wrapped viewer —
 * an iframe of the server-vendored web-awesome mount (the spike outcome,
 * recorded in the change's design.md) — plus the theme-sync contract
 * (viewerTheme.ts): the app's resolved scheme reaches the viewer document
 * on load and on change, so dark/light parity holds on both surfaces.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  const resolved = ref<'light' | 'dark'>('light')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved, set: vi.fn(), cycle: vi.fn() }) }
})

const { applyViewerTheme, applyViewerBrand } = await import('@/components/report/viewerTheme')
const ReportViewer = (await import('@/components/report/ReportViewer.vue')).default

beforeEach(() => {
  document.body.innerHTML = ''
})
afterEach(() => vi.restoreAllMocks())

describe('applyViewerTheme', () => {
  it('writes the scheme onto the viewer document root', () => {
    const doc = document.implementation.createHTMLDocument('viewer')
    expect(applyViewerTheme(doc, 'dark')).toBe(true)
    expect(doc.documentElement.getAttribute('data-theme')).toBe('dark')
    expect(applyViewerTheme(doc, 'light')).toBe(true)
    expect(doc.documentElement.getAttribute('data-theme')).toBe('light')
  })

  it('a missing/blank frame is a safe no-op, never a throw', () => {
    expect(applyViewerTheme(null, 'dark')).toBe(false)
    expect(applyViewerTheme(undefined, 'light')).toBe(false)
  })

  it('a cross-origin frame (contentDocument access throws) fails closed', () => {
    const evil = {
      get documentElement(): string {
        throw new DOMException('cross-origin')
      },
    } as unknown as Document
    expect(applyViewerTheme(evil, 'dark')).toBe(false)
  })
})

describe('applyViewerBrand (teal replaces Allure indigo)', () => {
  it('writes the app accent slots as inline custom properties on the viewer root', () => {
    const doc = document.implementation.createHTMLDocument('viewer')
    const ok = applyViewerBrand(doc, {
      '--tor-teal-600': '#046c73',
      '--color-link-text': 'var(--tor-teal-600)',
      '--color-nav-item-bg-active': 'color-mix(in oklab, var(--tor-teal-600) 16%, transparent)',
    })
    expect(ok).toBe(true)
    const s = doc.documentElement.style
    expect(s.getPropertyValue('--tor-teal-600')).toBe('#046c73')
    expect(s.getPropertyValue('--color-link-text')).toBe('var(--tor-teal-600)')
    // inline on <html>: beats every stylesheet rule in the viewer, both schemes
    expect(s.getPropertyValue('--color-nav-item-bg-active')).toContain('color-mix')
  })

  it('never touches status colors (Allure-true stays 1:1)', () => {
    const doc = document.implementation.createHTMLDocument('viewer')
    applyViewerBrand(doc, { '--color-link-text': '#046c73' })
    const carried = [...Array.from(doc.documentElement.style)]
    expect(carried.some((v) => v.includes('status'))).toBe(false)
  })

  it('an unreachable frame is a safe no-op', () => {
    expect(applyViewerBrand(null, {})).toBe(false)
    expect(applyViewerBrand(undefined, {})).toBe(false)
  })
})

describe('ReportViewer (the wrapped viewer)', () => {
  it('renders the same-origin viewer frame with src + accessible title', () => {
    const w = mount(ReportViewer, {
      props: { src: '/testruns/l1/report/', title: 'Report — demo run' },
    })
    const frame = w.find('iframe')
    expect(frame.exists()).toBe(true)
    expect(frame.attributes('src')).toBe('/testruns/l1/report/')
    expect(frame.attributes('title')).toBe('Report — demo run')
    // lazy: the frame must not block the pane paint
    expect(frame.attributes('loading')).toBe('lazy')
    w.unmount()
  })

  it('shows the loading state until the frame loads, then clears it', async () => {
    const w = mount(ReportViewer, {
      props: { src: '/testruns/l1/report/', title: 'R' },
    })
    const loading = w.find('.viewer-loading')
    expect(loading.exists()).toBe(true)
    expect(loading.attributes('aria-busy')).toBe('true')
    await w.find('iframe').trigger('load')
    expect(w.find('.viewer-loading').exists()).toBe(false)
    w.unmount()
  })

  it('syncs the app scheme AND brand accents into the frame document on load', async () => {
    const vt = await import('@/components/report/viewerTheme')
    const themeSpy = vi.spyOn(vt, 'applyViewerTheme')
    const brandSpy = vi.spyOn(vt, 'applyViewerBrand')
    const w = mount(ReportViewer, {
      props: { src: '/testruns/l1/report/', title: 'R' },
    })
    await w.find('iframe').trigger('load')
    expect(themeSpy).toHaveBeenCalled()
    expect(brandSpy).toHaveBeenCalled()
    w.unmount()
  })
})

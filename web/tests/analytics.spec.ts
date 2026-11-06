/**
 * The analytics shim (openspec add-pluggable-analytics): native-adapter
 * dispatch over the injected globals, the ROUTE-NAME law (never the
 * resolved path), the settings-section composition and the minimal
 * event set. The module resolves its adapter AT IMPORT TIME (it mirrors
 * the browser reality: the provider global exists before the bundle
 * runs), so each case re-imports the module fresh.
 */
import { describe, it, expect, vi, beforeEach } from 'vitest'
import type { Analytics } from '@/lib/analytics'

async function loadShim(): Promise<typeof import('@/lib/analytics')> {
  vi.resetModules()
  return await import('@/lib/analytics')
}

describe('analytics shim (lib/analytics.ts)', () => {
  beforeEach(() => {
    delete (window as { umami?: unknown }).umami
    delete (window as { plausible?: unknown }).plausible
  })

  it('speaks umami: pageView → track({url: route}), event → track(name, props)', async () => {
    const track = vi.fn()
    window.umami = { track }
    const { analytics } = await loadShim()
    analytics.pageView('testrun-report')
    analytics.event('compare_mode', { mode: 'dual' })
    expect(track).toHaveBeenCalledWith({ url: 'testrun-report' })
    expect(track).toHaveBeenCalledWith('compare_mode', { mode: 'dual' })
  })

  it('speaks plausible: pageView → pageview {u}, event → {props}', async () => {
    const plausible = vi.fn()
    window.plausible = plausible
    const { analytics } = await loadShim()
    analytics.pageView('settings')
    analytics.event('grouping_used', { grouping: 'flat' })
    expect(plausible).toHaveBeenCalledWith('pageview', { u: 'settings' })
    expect(plausible).toHaveBeenCalledWith('grouping_used', { props: { grouping: 'flat' } })
  })

  it('is a compiled-in no-op when no provider global exists (zero telemetry)', async () => {
    const { analytics } = await loadShim()
    expect(() => {
      analytics.pageView('dashboards')
      analytics.event('export_used', { format: 'static' })
    }).not.toThrow()
  })

  it('pageViewRoute sends the ROUTE NAME, never the resolved path', async () => {
    const track = vi.fn()
    window.umami = { track }
    const { pageViewRoute } = await loadShim()
    pageViewRoute({ name: 'testrun-report', fullPath: '/projects/acme/testruns/123/report' })
    expect(track).toHaveBeenCalledWith({ url: 'testrun-report' })
    expect(track).not.toHaveBeenCalledWith(expect.stringContaining('acme'))
  })

  it('settings carries the section', async () => {
    const plausible = vi.fn()
    window.plausible = plausible
    const { pageViewRoute } = await loadShim()
    pageViewRoute({ name: 'settings', query: { section: 'labels' } })
    pageViewRoute({ name: 'settings' })
    expect(plausible).toHaveBeenNthCalledWith(1, 'pageview', { u: 'settings:labels' })
    expect(plausible).toHaveBeenNthCalledWith(2, 'pageview', { u: 'settings' })
  })

  it('unknown/missing route names degrade to "unknown", never leak paths', async () => {
    const track = vi.fn()
    window.umami = { track }
    const { pageViewRoute } = await loadShim()
    pageViewRoute({ name: undefined, fullPath: '/projects/secret-project/testruns/9' })
    expect(track).toHaveBeenCalledWith({ url: 'unknown' })
    expect(track).not.toHaveBeenCalledWith(expect.objectContaining({ url: expect.stringContaining('secret') }))
  })

  it('the minimal event set carries feature variants only', async () => {
    const seen: Array<[string, Record<string, unknown> | undefined]> = []
    window.umami = { track: (n, p) => seen.push([n as string, p]) }
    const m = await loadShim()
    m.trackCompareMode('diff')
    m.trackFilterApplied('flaky')
    m.trackExportUsed('static')
    m.trackGroupingUsed('behaviors')
    expect(seen).toEqual([
      ['compare_mode', { mode: 'diff' }],
      ['filter_applied', { type: 'flaky' }],
      ['export_used', { format: 'static' }],
      ['grouping_used', { grouping: 'behaviors' }],
    ])
  })
})

// The Analytics interface shape is the contract the (out-of-lane)
// component call-sites will consume — pin it compiles with the shim's
// structural type.
it('satisfies the exported Analytics interface', async () => {
  window.umami = { track: vi.fn() }
  const { analytics } = await loadShim()
  const a: Analytics = analytics
  expect(a).toBeTruthy()
})

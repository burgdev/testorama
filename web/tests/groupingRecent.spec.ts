/**
 * useGroupingRecent (improve-dashboards design 1): the account
 * preference `grouping_recent` — the last five distinct groupings applied
 * in the project, most recent first, trimmed under the server's cap (pin
 * 5's "likewise") — and the scenario "A grouping applied by URL is
 * remembered": the level control writes it whenever a grouping becomes
 * active, and the picker's Recent section lists it first.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { GROUPING_RECENT_MAX, PREF_REGISTRY, PREF_VALUE_MAX_BYTES, prefValueBytes } from '@/lib/prefs/registry'
import { rememberGrouping } from '@/composables/useGroupingRecent'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

const bucket = (): Record<string, string[]> =>
  ((JSON.parse(localStorage.getItem('testorama.prefs.v1:local') ?? '{"values":{}}').values as Record<string, unknown>).grouping_recent as Record<string, string[]>) ?? {}

beforeEach(() => {
  setActivePinia(createPinia())
  localStorage.clear()
  document.body.innerHTML = ''
  apiMock.mockReset()
  apiMock.mockImplementation(async () => ({ data: [] }))
  window.matchMedia = ((query: string) => ({
    matches: false,
    media: query,
    onchange: null,
    addListener: () => {},
    removeListener: () => {},
    addEventListener: () => {},
    removeEventListener: () => {},
    dispatchEvent: () => false,
  })) as unknown as typeof window.matchMedia
})
afterEach(() => {
  document.body.innerHTML = ''
  localStorage.clear()
})

describe('the writer', () => {
  it('the newest first, distinct, at most five; the same value already first writes nothing', () => {
    let v = rememberGrouping(undefined, 'demo', 'verdict')
    v = rememberGrouping(v, 'demo', 'env.os,lifecycle')
    v = rememberGrouping(v, 'demo', 'verdict') // a repeat moves to the front, never duplicates
    expect(v.demo).toEqual(['verdict', 'env.os,lifecycle'])
    for (let i = 0; i < 6; i++) v = rememberGrouping(v, 'demo', `k${i}`)
    expect(v.demo).toHaveLength(GROUPING_RECENT_MAX)
    expect(v.demo[0]).toBe('k5')
    expect(v.demo).not.toContain('verdict')
    // already first: the same reference (the caller skips the write)
    expect(rememberGrouping(v, 'demo', 'k5')).toBe(v)
    // empty never writes; other projects stay
    expect(rememberGrouping(v, 'demo', '  ')).toBe(v)
    expect(rememberGrouping({ other: ['x'] }, 'demo', 'a').other).toEqual(['x'])
  })

  it('pin 5, likewise: the value is account-synced, a projectMap, and trims under the server’s cap', () => {
    expect(PREF_REGISTRY.grouping_recent.sync).toBe('account')
    expect(PREF_REGISTRY.grouping_recent.projectMap).toBe(true)
    let v: Record<string, string[]> = {}
    for (let p = 0; p < 400; p++) v = rememberGrouping(v, `project-${p}`, 'a'.repeat(120)) as Record<string, string[]>
    expect(prefValueBytes(v)).toBeLessThanOrEqual(PREF_VALUE_MAX_BYTES)
    expect(v['project-399']).toEqual(['a'.repeat(120)]) // the entry just written survives
    expect(Object.keys(v)[0]).not.toBe('project-0') // the coldest project lost entries first
  })
})

describe('a grouping applied by URL is remembered (the delta’s scenario)', () => {
  it('the level control writes its value on mount; the picker’s Recent lists it first, with level labels', async () => {
    const { default: TorGroupLevels } = await import('@/components/filter/TorGroupLevels.vue')
    const w = mount(TorGroupLevels, { attachTo: document.body, props: { modelValue: 'lifecycle', project: 'demo', context: 'testruns', testid: 'gl' } })
    await flushPromises()
    expect(bucket().demo).toEqual(['lifecycle'])
    // a URL change to a new grouping is written too
    await w.setProps({ modelValue: 'verdict,external_ref' })
    await flushPromises()
    expect(bucket().demo).toEqual(['verdict,external_ref', 'lifecycle'])
    // the picker's Recent section lists it first
    await w.find('[data-testid="gl-add"]').trigger('click')
    await flushPromises()
    const first = document.querySelector<HTMLElement>('[data-testid="gl-add-recent-0"]')
    expect(first?.textContent).toContain('verdict › run ref')
    // one click re-applies it
    first!.click()
    await flushPromises()
    expect(w.emitted('update:modelValue')?.at(-1)).toEqual(['verdict,external_ref'])
    w.unmount()
  })
})

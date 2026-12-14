/**
 * THE PICKER HIDING (fix-dashboards-grouping): "in properties setting
 * make label hide for filters and grouping. Same for envs and
 * executor." A hidden property key / label kind vanishes from the
 * FILTER pickers and the GROUPING pickers — picker visibility only:
 * the data stays, a URL referencing the hidden key still filters and
 * groups (graceful, never an error).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  storedKey: () => '',
  storeKey: () => {},
}))

import { clearFieldRegistries, loadFieldRegistries, pickerGroups } from '@/lib/filterContexts'
import { groupDims } from '@/lib/groupDims'
import { composeWidgetQuery, selectionFromQuery } from '@/lib/dashboardFilters'
import type { DashboardDoc } from '@/api/types'

const DOC: DashboardDoc = { version: 2, name: 'B', widgets: [], filters: {} }

beforeEach(() => {
  setActivePinia(createPinia())
  clearFieldRegistries()
  apiMock.mockReset()
  apiMock.mockImplementation(async () => ({ data: [] }))
  window.history.replaceState({}, '', '/')
})
afterEach(() => {
  clearFieldRegistries()
  document.body.innerHTML = ''
})

describe('loadFieldRegistries: hidden rows leave the picker feed', () => {
  it('a hidden property key and a hidden label kind are filtered out', async () => {
    apiMock.mockImplementation(async (path: string) => {
      if (String(path).includes('/settings/label-kinds')) {
        return { data: [
          { kind: 'severity', displayName: '', position: 0, useTree: true, useMetadata: true, useFacet: true, hidden: false, status: 'confirmed' },
          { kind: 'fluff', displayName: '', position: 1, useTree: true, useMetadata: true, useFacet: true, hidden: true, status: 'confirmed' },
        ] }
      }
      if (String(path).includes('/property-keys')) {
        return { data: [
          { key: 'env.region', type: 'text', status: 'confirmed', valuesSeen: 1, valuesMatching: 1, distinctValues: 1, enumSuggested: false, firstSeenAt: 1, updatedAt: 1, updatedBy: '', hidden: true },
          { key: 'env.zone', type: 'text', status: 'confirmed', valuesSeen: 1, valuesMatching: 1, distinctValues: 1, enumSuggested: false, firstSeenAt: 1, updatedAt: 1, updatedBy: '', hidden: false },
          { key: 'executor.node', type: 'text', status: 'confirmed', valuesSeen: 1, valuesMatching: 1, distinctValues: 1, enumSuggested: false, firstSeenAt: 1, updatedAt: 1, updatedBy: '', hidden: false },
        ] }
      }
      return { data: [] }
    })
    const reg = await loadFieldRegistries('demo')
    expect(reg.propertyKeys.map((k) => k.key).sort()).toEqual(['env.zone', 'executor.node'])
    expect(reg.labelKinds.map((k) => k.kind)).toEqual(['severity'])
  })
})

describe('the pickers: a hidden dimension vanishes from BOTH vocabularies', () => {
  // the classification law: BARE property keys are the Env group's
  // fields (build.* → Build, executor.* → Executor, label.<kind> → Label)
  const REG = {
    labelKinds: [
      { kind: 'severity', displayName: '', position: 0, useTree: true, useMetadata: true, useFacet: true, useCase: true, hidden: false, status: 'confirmed' as const },
      { kind: 'fluff', displayName: '', position: 1, useTree: true, useMetadata: true, useFacet: true, useCase: false, hidden: true, status: 'confirmed' as const },
    ],
    propertyKeys: [
      { key: 'dut_secret', type: 'text', status: 'confirmed' as const, valuesSeen: 1, valuesMatching: 1, distinctValues: 1, enumSuggested: false, firstSeenAt: 1, updatedAt: 1, updatedBy: '', hidden: true },
      { key: 'dut_name', type: 'text', status: 'confirmed' as const, valuesSeen: 1, valuesMatching: 1, distinctValues: 1, enumSuggested: false, firstSeenAt: 1, updatedAt: 1, updatedBy: '', hidden: false },
      { key: 'executor.node', type: 'text', status: 'confirmed' as const, valuesSeen: 1, valuesMatching: 1, distinctValues: 1, enumSuggested: false, firstSeenAt: 1, updatedAt: 1, updatedBy: '', hidden: false },
    ],
  }

  it('the FILTER picker groups omit the hidden property and label kind', () => {
    const groups = pickerGroups('testruns', REG)
    const keys = new Set(groups.flatMap((g) => g.fields.map((f) => f.key)))
    expect(keys.has('dut_secret')).toBe(false)
    expect(keys.has('dut_name')).toBe(true)
    expect(keys.has('executor.node')).toBe(true)
    // the Label group lives on label-bearing contexts (the testruns
    // filter context hides it by law — no "any result with label"
    // predicate); there the hidden kind is gone and the visible one stays
    const labelKeys = new Set(pickerGroups('dashboard-results', REG).flatMap((g) => g.fields.map((f) => f.key)))
    expect(labelKeys.has('label.fluff')).toBe(false)
    expect(labelKeys.has('label.severity')).toBe(true)
  })

  it('the GROUPING picker dims omit them too (the Label group builds from the visible registry)', () => {
    const dims = groupDims('testruns', REG)
    const keys = new Set(dims.flatMap((g) => g.fields.map((f) => f.key)))
    expect(keys.has('dut_secret')).toBe(false)
    expect(keys.has('label.fluff')).toBe(false)
    expect(keys.has('dut_name')).toBe(true)
    expect(keys.has('label.severity')).toBe(true)
  })
})

describe('the graceful saved URL (hiding is picker visibility only)', () => {
  it('a URL filtering and grouping on a hidden key still composes', () => {
    const sel = selectionFromQuery({ filter: 'env.region==eu', group_by: 'env.region' }, DOC)
    expect(sel.adhoc).toBe('env.region==eu')
    expect(sel.groupBy).toBe('env.region')
    const w = { id: 'w1', type: 'counts-bar', title: 'X', gridPos: { x: 0, y: 0, w: 6, h: 4 }, query: { source: 'runs', groupBy: 'verdict' } } as never
    const q = composeWidgetQuery(w, DOC, sel)
    // the hidden key still filters and still re-points the grouping —
    // no error, no silent drop (the server compiles it like any property)
    expect(q.filters).toContain('env.region==eu')
    expect(q.groupBy).toBe('env.region')
  })
})

describe('the settings surface: the hide toggle', () => {
  it('PropertyTypeRegistry offers a hide control per property row and PUTs visibility', async () => {
    apiMock.mockImplementation(async (path: string) => {
      if (String(path).includes('/property-keys')) {
        return { data: [
          { key: 'env.region', type: 'text', status: 'confirmed', valuesSeen: 1, valuesMatching: 1, distinctValues: 1, enumSuggested: false, firstSeenAt: 1, updatedAt: 1, updatedBy: '', hidden: false },
        ] }
      }
      if (String(path).includes('/settings/label-kinds')) {
        return { data: [
          { kind: 'severity', displayName: '', position: 0, useTree: true, useMetadata: true, useFacet: true, hidden: false, status: 'confirmed' },
          { kind: 'fluff', displayName: '', position: 1, useTree: true, useMetadata: true, useFacet: true, hidden: true, status: 'confirmed' },
        ] }
      }
      return { data: [] }
    })
    const { default: PropertyTypeRegistry } = await import('@/components/settings/PropertyTypeRegistry.vue')
    const wrapper = mount(PropertyTypeRegistry, {
      attachTo: document.body,
      props: { project: 'demo' },
      global: { stubs: { teleport: true } },
    })
    await flushPromises()
    // the property row carries a hide control
    const hideBtn = wrapper.find('[data-testid="pk-env.region-hide"]')
    expect(hideBtn.exists()).toBe(true)
    await hideBtn.trigger('click')
    await flushPromises()
    const call = apiMock.mock.calls.find((c) => String(c[0]).includes('/property-keys/env.region/visibility'))
    expect(call).toBeTruthy()
    expect((call![1] as { method?: string }).method).toBe('PUT')
    expect((call![1] as { body: unknown }).body).toEqual({ hidden: true })
    wrapper.unmount()
  })

  it('hidden label kinds stay listed in the value-types table (manageable, never lost)', async () => {
    apiMock.mockImplementation(async (path: string) => {
      if (String(path).includes('/settings/label-kinds')) {
        return { data: [
          { kind: 'severity', displayName: '', position: 0, useTree: true, useMetadata: true, useFacet: true, hidden: false, status: 'confirmed' },
          { kind: 'fluff', displayName: '', position: 1, useTree: true, useMetadata: true, useFacet: true, hidden: true, status: 'confirmed' },
        ] }
      }
      return { data: [] }
    })
    const { default: PropertyTypeRegistry } = await import('@/components/settings/PropertyTypeRegistry.vue')
    const wrapper = mount(PropertyTypeRegistry, {
      attachTo: document.body,
      props: { project: 'demo' },
      global: { stubs: { teleport: true } },
    })
    await flushPromises()
    // the hidden fluff kind is STILL in the table (with its hidden
    // state visible) — the old behavior silently dropped it
    expect(wrapper.text()).toContain('fluff')
    wrapper.unmount()
  })
})

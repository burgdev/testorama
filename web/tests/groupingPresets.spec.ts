/**
 * THE GROUPING FAVORITES + TEMPLATES (fix-dashboards-grouping): the
 * TorFilter saved-favorites precedent applied to the dimension picker —
 *  - the presets lib: CRUD against the store, the built-in template
 *    gallery derived from the project's LIVE registries
 *  - the picker gallery: FAVORITES (the viewer's starred presets) and
 *    TEMPLATES (project presets + built-ins) above the field list;
 *    one click applies; the current grouping is starrable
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

import type { FieldRegistries } from '@/lib/filterContexts'
import {
  builtinGroupingTemplates,
  fetchGroupingPresets,
  saveGroupingPreset,
  setGroupingPresetFavorite,
} from '@/lib/groupingPresets'

const REG: FieldRegistries = {
  labelKinds: [
    { kind: 'severity', displayName: '', position: 0, useTree: true, useMetadata: true, useFacet: true, useCase: true, hidden: false, status: 'confirmed' },
    { kind: 'env', displayName: 'environment', position: 1, useTree: true, useMetadata: true, useFacet: true, useCase: false, hidden: false, status: 'confirmed' },
  ],
  propertyKeys: [
    { key: 'platform', type: 'text', status: 'confirmed', valuesSeen: 10, valuesMatching: 10, distinctValues: 2, enumSuggested: false, firstSeenAt: 1, updatedAt: 1, updatedBy: '', hidden: false },
    { key: 'branch', type: 'text', status: 'confirmed', valuesSeen: 10, valuesMatching: 10, distinctValues: 3, enumSuggested: false, firstSeenAt: 1, updatedAt: 1, updatedBy: '', hidden: false },
    { key: 'env.region', type: 'text', status: 'confirmed', valuesSeen: 10, valuesMatching: 10, distinctValues: 2, enumSuggested: false, firstSeenAt: 1, updatedAt: 1, updatedBy: '', hidden: false },
  ],
}

beforeEach(() => {
  setActivePinia(createPinia())
  apiMock.mockReset()
  apiMock.mockImplementation(async () => ({ data: [] }))
  window.history.replaceState({}, '', '/')
})
afterEach(() => {
  document.body.innerHTML = ''
})

describe('the presets lib', () => {
  it('fetchGroupingPresets hits the store with the context filter', async () => {
    apiMock.mockResolvedValueOnce({ data: [{ id: 'gp1', name: 'by platform', context: 'dashboard', groupBy: 'platform', scope: 'personal', favorite: true, position: 0, createdAt: 1, updatedAt: 1, projectId: 'demo' }] })
    const rows = await fetchGroupingPresets('demo', 'dashboard')
    expect(rows.length).toBe(1)
    expect(rows[0].groupBy).toBe('platform')
    expect(apiMock.mock.calls[0][0]).toContain('/api/v1/projects/demo/grouping-presets')
    expect(String(apiMock.mock.calls[0][0])).toContain('context=dashboard')
  })

  it('saveGroupingPreset posts the named grouping', async () => {
    await saveGroupingPreset('demo', { name: 'by env', context: 'testruns', groupBy: 'env', favorite: true })
    const [path, init] = apiMock.mock.calls[0]
    expect(path).toContain('/grouping-presets')
    expect(init.method).toBe('POST')
    expect(init.body).toEqual({ name: 'by env', context: 'testruns', groupBy: 'env', scope: 'personal', favorite: true, position: 0 })
  })

  it('setGroupingPresetFavorite patches the star', async () => {
    await setGroupingPresetFavorite('demo', 'gp1', false)
    const [path, init] = apiMock.mock.calls[0]
    expect(path).toContain('/grouping-presets/gp1')
    expect(init.method).toBe('PATCH')
    expect(init.body).toEqual({ favorite: false })
  })
})

describe('builtinGroupingTemplates: the gallery derives from the live registries', () => {
  it('offers by verdict always, by platform + branch when both exist', () => {
    const t = builtinGroupingTemplates(REG)
    const names = t.map((x) => x.name)
    expect(names).toContain('by verdict')
    expect(names).toContain('by platform + branch')
    expect(t.find((x) => x.name === 'by platform + branch')?.groupBy).toBe('platform,branch')
    expect(t.every((x) => x.builtin)).toBe(true)
  })

  it('no platform or branch key: the composite template does not appear', () => {
    const bare: FieldRegistries = { labelKinds: [], propertyKeys: [REG.propertyKeys[2]] }
    const t = builtinGroupingTemplates(bare)
    expect(t.some((x) => x.name === 'by platform + branch')).toBe(false)
  })

  it('the first env property becomes by environment', () => {
    const t = builtinGroupingTemplates(REG)
    const env = t.find((x) => x.name === 'by environment')
    expect(env?.groupBy).toBe('env.region')
  })
})

describe('the picker gallery (TorGroupByPicker)', () => {
  async function mountPicker(modelValue = '') {
    const { default: TorGroupByPicker } = await import('@/components/filter/TorGroupByPicker.vue')
    const wrapper = mount(TorGroupByPicker, {
      attachTo: document.body,
      props: { project: 'demo', context: 'testruns', modelValue, testid: 'gp' },
    })
    await flushPromises()
    return wrapper
  }

  // S6b: the picker rides TorPopover — the panel teleports to the layer
  // container (a body child); the popover reads go through the document
  const bodyQ = <T extends HTMLElement>(sel: string): T => document.querySelector<T>(sel)!

  it('FAVORITES render and one click applies the preset', async () => {
    apiMock.mockImplementation(async (path: string) => {
      if (String(path).includes('/grouping-presets')) {
        return { data: [
          { id: 'gp1', projectId: 'demo', name: 'by platform', context: 'testruns', groupBy: 'platform', scope: 'personal', favorite: true, position: 0, createdAt: 1, updatedAt: 1 },
          { id: 'gp2', projectId: 'demo', name: 'shared verdict', context: 'testruns', groupBy: 'verdict', scope: 'project', favorite: false, position: 0, createdAt: 1, updatedAt: 1 },
        ] }
      }
      return { data: [] }
    })
    const wrapper = await mountPicker()
    await wrapper.find('[data-testid="gp"]').trigger('click')
    await flushPromises()
    expect(!!document.querySelector('[data-testid="gp-preset-gp1"]')).toBe(true)
    expect(document.querySelector('[data-testid="gp-preset-gp1"]')!.textContent).toContain('by platform')
    // one click applies (the URL state is the HOST's job — the picker emits)
    bodyQ('[data-testid="gp-preset-gp1"]').click()
    const emitted = wrapper.emitted('update:modelValue')
    expect(emitted?.at(-1)).toEqual(['platform'])
    wrapper.unmount()
  })

  it('TEMPLATES carry project presets and the built-ins', async () => {
    apiMock.mockImplementation(async (path: string) => {
      if (String(path).includes('/grouping-presets')) {
        return { data: [
          { id: 'gp2', projectId: 'demo', name: 'shared verdict', context: 'testruns', groupBy: 'verdict', scope: 'project', favorite: false, position: 0, createdAt: 1, updatedAt: 1 },
        ] }
      }
      if (String(path).includes('/property-keys')) {
        return { data: REG.propertyKeys }
      }
      if (String(path).includes('/settings/label-kinds')) {
        return { data: REG.labelKinds }
      }
      return { data: [] }
    })
    const wrapper = await mountPicker()
    await wrapper.find('[data-testid="gp"]').trigger('click')
    await flushPromises()
    expect(!!document.querySelector('[data-testid="gp-preset-gp2"]')).toBe(true)
    expect(document.querySelector('[data-testid="gp-preset-gp2"]')!.textContent).toContain('template')
    expect(!!document.querySelector('[data-testid="gp-builtin-by-verdict"]')).toBe(true)
    wrapper.unmount()
  })

  it('starring the current grouping saves a named preset', async () => {
    apiMock.mockImplementation(async (path: string) => {
      if (String(path).includes('/grouping-presets')) {
        return { data: [] }
      }
      return { data: [] }
    })
    const wrapper = await mountPicker('verdict')
    await wrapper.find('[data-testid="gp"]').trigger('click')
    await flushPromises()
    expect(!!document.querySelector('[data-testid="gp-star"]')).toBe(true)
    bodyQ('[data-testid="gp-star"]').click()
    await flushPromises()
    const nameInput = document.querySelector<HTMLInputElement>('[data-testid="gp-star-name"]')
    expect(nameInput).toBeTruthy()
    nameInput!.value = 'my verdict view'
    nameInput!.dispatchEvent(new Event('input'))
    await flushPromises() // let :disabled re-render before the click
    bodyQ('[data-testid="gp-star-save"]').click()
    await flushPromises()
    const saveCall = apiMock.mock.calls.find((c) => String(c[0]).includes('/grouping-presets') && (c[1] as { method?: string })?.method === 'POST')
    expect(saveCall).toBeTruthy()
    expect((saveCall![1] as { body: unknown }).body).toMatchObject({ name: 'my verdict view', context: 'testruns', groupBy: 'verdict' })
    wrapper.unmount()
  })
})

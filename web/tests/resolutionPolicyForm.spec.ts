/**
 * ResolutionPolicyForm spec (add-resolution-policies): the settings-plane
 * editor — the project scope shows the Inherit/Manual selector with the
 * resolution chain, every change writes the PARTIAL KV through the project
 * settings route at once (add-ui-page-anatomy task 4.F, design 10: the
 * owner's "Autosave"; no Save button, no unsaved note), inherit resets by
 * DELETE; the global scope edits the admin row the same way; the effective
 * line names the answering plane.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia, type Pinia } from 'pinia'
import { drainToasts, toastsOf } from './helpers/stableFact'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
}))

const ResolutionPolicyForm = (await import('@/components/settings/ResolutionPolicyForm.vue')).default

let pinia: Pinia
const mountedWrappers: VueWrapper[] = []

beforeEach(() => {
  pinia = createPinia()
  setActivePinia(pinia)
  vi.clearAllMocks()
})
afterEach(() => {
  for (const w of mountedWrappers.splice(0).reverse()) {
    try { w.unmount() } catch { /* already unmounted */ }
  }
  drainToasts(pinia)
  document.body.innerHTML = ''
  vi.restoreAllMocks()
})

const EFFECTIVE = {
  data: {
    policy: { mode: 'occurrence', n: 3, withinDays: null },
    source: 'default',
    fields: { mode: 'default', n: 'default', withinDays: 'default' },
    layers: {},
  },
}
const GLOBAL_UNSET = { data: { set: false, policy: {}, default: { mode: 'occurrence', n: 3 } } }
const GLOBAL_SET = {
  data: { set: true, policy: { mode: 'quietWindow', withinDays: 9 }, default: { mode: 'occurrence', n: 3 } },
}

function mockApi(handlers: Record<string, unknown>) {
  apiMock.mockImplementation((path: string) => {
    for (const [k, v] of Object.entries(handlers)) {
      if (path === k) return Promise.resolve(v)
    }
    return Promise.resolve({})
  })
}

async function mountForm(props: { scope: 'global' | 'project'; project?: string }) {
  const w = mount(ResolutionPolicyForm, { props, global: { plugins: [pinia] } })
  mountedWrappers.push(w)
  await flushPromises()
  return w
}

describe('ResolutionPolicyForm — project scope', () => {
  beforeEach(() => {
    mockApi({
      '/api/v1/projects/acme/defects/resolution-policy': EFFECTIVE,
      '/api/v1/admin/triage/resolution-policy': GLOBAL_UNSET,
    })
  })

  it('shows the inherit selector when no project layer is stored', async () => {
    const w = await mountForm({ scope: 'project', project: 'acme' })
    expect(w.find('[data-testid="inherit-mode-resolution_policy"]').exists()).toBe(true)
    // the effective preview names the default plane's answer
    expect(w.text()).toContain('Occurrence · N=3 · unbounded')
  })

  it('a stored project layer renders Manual and the editor', async () => {
    mockApi({
      '/api/v1/projects/acme/defects/resolution-policy': {
        data: {
          policy: { mode: 'manual' },
          source: 'project',
          fields: { mode: 'project', n: 'default', withinDays: 'default' },
          layers: { project: { mode: 'manual' } },
        },
      },
      '/api/v1/admin/triage/resolution-policy': GLOBAL_UNSET,
    })
    const w = await mountForm({ scope: 'project', project: 'acme' })
    expect(w.find('[data-testid="manual-mode-resolution_policy"]').attributes('aria-checked')).toBe('true')
    expect(w.find('[data-testid="resolution-mode-manual"]').attributes('aria-checked')).toBe('true')
  })

  it('autosaves (design 10): Manual persists on the switch (seeded from the effective value), a mode pick writes the partial policy; no Save, no unsaved note', async () => {
    const w = await mountForm({ scope: 'project', project: 'acme' })
    // the pending-state grammar is gone
    expect(w.find('[data-testid="resolution-save"]').exists()).toBe(false)
    expect(w.text()).not.toContain('unsaved changes')
    expect(w.text()).not.toMatch(/\bSave\b/)
    // the Manual switch is a change: it writes the effective value at once (never a draft)
    await w.find('[data-testid="manual-mode-resolution_policy"]').trigger('click')
    await flushPromises()
    const puts = () => apiMock.mock.calls.filter((c) => c[0] === '/api/v1/projects/acme/settings') as unknown as Array<[string, { method: string; body: { values: Record<string, unknown> } }]>
    expect(puts()).toHaveLength(1)
    expect(puts()[0]![1]).toEqual({ method: 'PUT', body: { values: { resolution_policy: { mode: 'occurrence', n: 3 } } } })
    // a committed number writes too (the native change of the field; N shows under Occurrence)
    await w.find('[data-testid="resolution-n"]').setValue('5')
    await flushPromises()
    expect(puts()).toHaveLength(2)
    expect(puts()[1]![1]).toEqual({ method: 'PUT', body: { values: { resolution_policy: { mode: 'occurrence', n: 5 } } } })
    // the mode radio's pick is a change: written at once, no Save click (N rides along as set)
    await w.find('[data-testid="resolution-mode-manual"]').trigger('click')
    await flushPromises()
    expect(puts()).toHaveLength(3)
    expect(puts()[2]![1]).toEqual({ method: 'PUT', body: { values: { resolution_policy: { mode: 'manual', n: 5 } } } })
    // silent on success
    expect(toastsOf(w).map((t) => t.text)).toEqual([])
  })

  it('inherit reset deletes the project KV key', async () => {
    mockApi({
      '/api/v1/projects/acme/defects/resolution-policy': {
        data: {
          policy: { mode: 'manual' },
          source: 'project',
          fields: { mode: 'project', n: 'default', withinDays: 'default' },
          layers: { project: { mode: 'manual' } },
        },
      },
      '/api/v1/admin/triage/resolution-policy': GLOBAL_UNSET,
    })
    const w = await mountForm({ scope: 'project', project: 'acme' })
    await w.find('[data-testid="inherit-mode-resolution_policy"]').trigger('click')
    await flushPromises()
    const call = apiMock.mock.calls.find(
      (c) => c[0] === '/api/v1/projects/acme/settings/resolution_policy',
    ) as unknown[]
    expect(call).toBeTruthy()
    expect((call![1] as { method: string }).method).toBe('DELETE')
  })
})

describe('ResolutionPolicyForm — global scope', () => {
  it('edits the root plane (no selector) and PUTs the admin row', async () => {
    mockApi({ '/api/v1/admin/triage/resolution-policy': GLOBAL_UNSET })
    const w = await mountForm({ scope: 'global' })
    expect(w.find('[data-testid="inherit-mode-resolution_policy"]').exists()).toBe(false)
    // tighten N: the commit writes the PARTIAL row at once (untouched fields
    // stay unset — the built-in default keeps answering for them); no Save
    expect(w.find('[data-testid="resolution-save"]').exists()).toBe(false)
    await w.find('[data-testid="resolution-n"]').setValue('5')
    await flushPromises()
    const call = apiMock.mock.calls.find(
      (c) => c[0] === '/api/v1/admin/triage/resolution-policy' && (c[1] as { method?: string })?.method === 'PUT',
    ) as unknown[]
    expect(call).toBeTruthy()
    const opts = call![1] as { body: Record<string, unknown> }
    expect(opts.body).toEqual({ n: 5 })
  })

  it('seeds the editor from the stored global row', async () => {
    mockApi({ '/api/v1/admin/triage/resolution-policy': GLOBAL_SET })
    const w = await mountForm({ scope: 'global' })
    expect(w.find('[data-testid="resolution-mode-quietWindow"]').attributes('aria-checked')).toBe('true')
    expect((w.find('[data-testid="resolution-within-days"]').element as HTMLInputElement).value).toBe('9')
  })
})

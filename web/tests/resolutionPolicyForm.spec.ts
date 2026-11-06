/**
 * ResolutionPolicyForm spec (add-resolution-policies): the settings-plane
 * editor — the project scope shows the Inherit/Manual selector with the
 * resolution chain, saving writes the PARTIAL KV through the project
 * settings route, inherit resets by DELETE; the global scope edits the
 * admin row; the effective line names the answering plane.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
}))

const ResolutionPolicyForm = (await import('@/components/settings/ResolutionPolicyForm.vue')).default

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
})
afterEach(() => {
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
  const w = mount(ResolutionPolicyForm, { props })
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

  it('saving writes the partial policy through the project settings KV', async () => {
    const w = await mountForm({ scope: 'project', project: 'acme' })
    // the selector IS the state: Manual opens the editor (a draft),
    // then the mode radios live inside it
    await w.find('[data-testid="manual-mode-resolution_policy"]').trigger('click')
    await w.find('[data-testid="resolution-mode-manual"]').trigger('click')
    await w.find('[data-testid="resolution-save"]').trigger('click')
    await flushPromises()
    const call = apiMock.mock.calls.find(
      (c) => c[0] === '/api/v1/projects/acme/settings',
    ) as unknown[]
    expect(call).toBeTruthy()
    const opts = call![1] as { method: string; body: { values: Record<string, unknown> } }
    expect(opts.method).toBe('PUT')
    expect(opts.body.values.resolution_policy).toEqual({ mode: 'manual' })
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
    // tighten N and save: a PARTIAL write (untouched fields stay unset —
    // the built-in default keeps answering for them)
    await w.find('[data-testid="resolution-n"]').setValue('5')
    await w.find('[data-testid="resolution-save"]').trigger('click')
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

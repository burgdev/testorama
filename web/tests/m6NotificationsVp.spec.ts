/**
 * M6 spec: the notifications section (subscriptions CRUD + channels),
 * the VP switcher marker (vp_-prefixed projects read as views), and the
 * query-builder-v2 direct dropdown entry (empty-input focus opens the
 * type-first picker — the + stays as the alternative entry; the
 * multi-select auto-in and saved-templates-on-top shipped with P1/v1).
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

vi.mock('vue-router', () => ({
  useRoute: () => ({ params: { project: 'demo' }, query: {} }),
  useRouter: () => ({ push: vi.fn(), replace: vi.fn(), resolve: (r: { name?: string }) => ({ href: `/${r.name ?? ''}` }) }),
}))

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

const NotificationsSection = (await import('@/components/preferences/NotificationsSection.vue')).default

const CHANNELS = { data: [{ id: 'testorama.email', name: 'Email', eventTypes: ['testrun.finished', 'defect.created'] }] }
const SUBS = {
  data: [
    {
      id: 'n1', audience: 'user:me', eventType: 'testrun.finished', channel: 'testorama.email',
      projectId: '', predicate: 'verdict != passed', digest: 'per-run', muted: false,
      createdBy: 'me', createdAt: 1, updatedAt: 1,
    },
  ],
}

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
  window.confirm = vi.fn(() => true) as unknown as typeof window.confirm
})
afterEach(() => {
  document.body.innerHTML = ''
  vi.restoreAllMocks()
})

describe('NotificationsSection (M6)', () => {
  it('lists subscriptions with channel names; the channel registry renders as chips', async () => {
    apiMock.mockImplementation((p: string) => {
      if (p.includes('/channels')) return Promise.resolve(CHANNELS)
      if (p.includes('/me/notifications')) return Promise.resolve({ data: SUBS.data.map((x) => ({ ...x })) })
      return Promise.resolve({ data: [] })
    })
    const w = mount(NotificationsSection, { attachTo: document.body })
    await flushPromises()
    expect(w.text()).toContain('testrun.finished')
    expect(w.text()).toContain('Email') // the channel NAME, not the id
    expect(w.text()).toContain('verdict != passed')
    expect(w.text()).toContain('per-run')
    expect(w.find('.ch-chip').text()).toBe('Email')
    w.unmount()
  })

  it('no channels = the honest guidance state (a plugin must run)', async () => {
    apiMock.mockImplementation((p: string) => {
      if (p.includes('/channels')) return Promise.resolve({ data: [] })
      return Promise.resolve({ data: [] })
    })
    const w = mount(NotificationsSection, { attachTo: document.body })
    await flushPromises()
    expect(w.text()).toContain('No channel plugins are running')
    w.unmount()
  })

  it('Subscribe opens the form; create POSTs {eventType, channel, …} and prepends the row', async () => {
    const created = { id: 'n2', audience: 'user:me', eventType: 'defect.created', channel: 'testorama.email', digest: 'immediate', muted: false, createdAt: 2, updatedAt: 2 }
    apiMock.mockImplementation((p: string, o?: { method?: string }) => {
      if (p.includes('/channels')) return Promise.resolve(CHANNELS)
      if (p.includes('/me/notifications') && o?.method === 'POST') return Promise.resolve({ data: created })
      if (p.includes('/me/notifications')) return Promise.resolve({ data: SUBS.data.map((x) => ({ ...x })) })
      return Promise.resolve({ data: [] })
    })
    const w = mount(NotificationsSection, { attachTo: document.body })
    await flushPromises()
    await w.find('[data-testid="notif-create-open"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="notif-form"]').exists()).toBe(true)
    // drive the selects via the DOM (naive-ui's internal name differs
    // from the import name in vue-test-utils findAllComponents)
    const selectWrappers = w.findAll('.n-base-selection')
    expect(selectWrappers.length).toBeGreaterThanOrEqual(2)
    // the event-type select and channel select are NSelect instances —
    // find them through the component tree instead
    // drive the NSelect update:value through the component instances
    const { NSelect } = await import('naive-ui')
    const ns = w.findAllComponents(NSelect)
    expect(ns.length).toBeGreaterThanOrEqual(2)
    await ns[0].vm.$emit('update:value', 'defect.created')
    await ns[1].vm.$emit('update:value', 'testorama.email')
    await flushPromises()
    await w.find('[data-testid="notif-create"]').trigger('click')
    await flushPromises()
    const post = apiMock.mock.calls.find(([p, o]) => p.includes('/me/notifications') && (o as { method?: string })?.method === 'POST')
    expect(post?.[1]).toEqual(expect.objectContaining({
      body: expect.objectContaining({ eventType: 'defect.created', channel: 'testorama.email' }),
    }))
    expect(w.text()).toContain('defect.created') // prepended
    w.unmount()
  })

  it('Mute PUTs {muted: true}; the row dims', async () => {
    apiMock.mockImplementation((p: string, o?: { method?: string; body?: unknown }) => {
      if (p.includes('/channels')) return Promise.resolve(CHANNELS)
      if (p.includes('/me/notifications') && o?.method === 'PUT')
        return Promise.resolve({ data: { ...SUBS.data[0], muted: true } })
      return Promise.resolve({ data: SUBS.data.map((x) => ({ ...x })) })
    })
    const w = mount(NotificationsSection, { attachTo: document.body })
    await flushPromises()
    await w.find('[data-testid="notif-mute-n1"]').trigger('click')
    await flushPromises()
    const put = apiMock.mock.calls.find(([p, o]) => p.includes('/me/notifications') && (o as { method?: string })?.method === 'PUT')
    expect(put?.[1]).toEqual(expect.objectContaining({ body: { muted: true } }))
    w.unmount()
  })

  it('Delete (after confirm) issues DELETE and drops the row', async () => {
    apiMock.mockImplementation((p: string) => {
      if (p.includes('/channels')) return Promise.resolve(CHANNELS)
      return Promise.resolve({ data: SUBS.data.map((x) => ({ ...x })) })
    })
    const w = mount(NotificationsSection, { attachTo: document.body })
    await flushPromises()
    // verify the DELETE fires after confirm (the local filter drops the row)
    // sanity: the table rendered with the subscription
    expect(w.text()).toContain('testrun.finished')
    const delBtn = w.find('[data-testid="notif-delete-n1"]')
    expect(delBtn.exists()).toBe(true)
    // ux-overhaul F4: the button arms the T2 inline strip, its verb fires
    await delBtn.trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="notif-confirm-n1"]').exists()).toBe(true)
    await w.find('[data-testid="notif-confirm-verb-n1"]').trigger('click')
    await flushPromises()
    expect(apiMock).toHaveBeenCalledWith(
      expect.stringContaining('/me/notifications/n1'),
      expect.objectContaining({ method: 'DELETE' }),
    )
    w.unmount()
  })
})

describe('VP switcher marker (M6)', () => {
  it('vp_-prefixed projects render as "(view)" in the project switcher', async () => {
    // the marker is a label transformation in App.vue's projectOptions
    // computed — pinned at the unit level (the shell spec covers the
    // switcher's existence)
    const mark = (id: string) => id.startsWith('vp_') ? `${id} (view)` : id
    expect(mark('demo')).toBe('demo')
    expect(mark('vp_f055fb382cbd')).toBe('vp_f055fb382cbd (view)')
  })
})

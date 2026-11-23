/**
 * LinkTypesEditor specs (openspec add-defect-typed-links task 2): the
 * load → edit → PUT full-replace write model, the drag order, the
 * icon picker (the LINK_ICONS palette), the builtin issue protections
 * (key locked, lifecycle locked, never removable), and the in-use 409
 * guidance surfacing.
 */
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import LinkTypesEditor from '@/components/settings/LinkTypesEditor.vue'
import { LINK_ICONS } from '@/lib/linkIcons'
import TorIcon from '@/components/ui/TorIcon.vue'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({ api: (...a: unknown[]) => apiMock(...a) }))

const SEED = {
  data: {
    types: [
      { key: 'issue', label: 'Issue', icon: 'bug', hasState: true, builtin: true, position: 0 },
      { key: 'requirement', label: 'Requirement', icon: 'clipboard-check', hasState: false, builtin: false, position: 1 },
      { key: 'other', label: 'Other', icon: 'link', hasState: false, builtin: false, position: 2 },
    ],
  },
}

function mountEditor() {
  return mount(LinkTypesEditor, { global: { plugins: [createPinia()] } })
}

beforeEach(() => {
  setActivePinia(createPinia())
  apiMock.mockReset()
  apiMock.mockResolvedValue(SEED)
})

describe('LinkTypesEditor: load + write model', () => {
  it('loads the registry in render order', async () => {
    const w = mountEditor()
    await flushPromises()
    const rows = w.findAll('[data-testid^="link-type-row-"]')
    expect(rows).toHaveLength(3)
    expect(w.find('[data-testid="link-type-row-issue"]').exists()).toBe(true)
    expect(w.find('[data-testid="link-types-save"]').attributes('disabled')).toBeDefined()
    w.unmount()
  })

  it('an edit dirties the editor; Save PUTs the full ordered list', async () => {
    const w = mountEditor()
    await flushPromises()
    await w.find('[data-testid="link-type-label-issue"]').setValue('Ticket')
    expect(w.find('[data-testid="link-types-dirty"]').exists()).toBe(true)
    expect(w.find('[data-testid="link-types-save"]').attributes('disabled')).toBeUndefined()
    apiMock.mockResolvedValueOnce({ data: { types: SEED.data.types } })
    await w.find('[data-testid="link-types-save"]').trigger('click')
    await flushPromises()
    const put = apiMock.mock.calls.find((c) => (c[1] as { method?: string } | undefined)?.method === 'PUT')
    expect(put).toBeTruthy()
    const body = (put![1] as { body: { types: { key: string; label: string; icon: string }[] } }).body
    expect(body.types.map((t) => t.key)).toEqual(['issue', 'requirement', 'other'])
    expect(body.types[0]!.label).toBe('Ticket')
    // the builtin's hasState stays locked: the PUT omits it (server keeps true)
    expect(body.types[0]!).not.toHaveProperty('hasState')
    expect(body.types[1]).toHaveProperty('hasState', false)
    w.unmount()
  })

  it('the in-use 409 surfaces with its guidance (which types keep rows)', async () => {
    const w = mountEditor()
    await flushPromises()
    await w.find('[data-testid="link-type-remove-requirement"]').trigger('click')
    apiMock.mockRejectedValueOnce(
      Object.assign(new Error('cannot drop link types still in use: requirement (1 link)'), {
        guidance: 'remove their links first, or keep the types in the registry',
      }),
    )
    await w.find('[data-testid="link-types-save"]').trigger('click')
    await flushPromises()
    const err = w.find('[data-testid="link-types-save-error"]')
    expect(err.text()).toContain('requirement (1 link)')
    expect(err.text()).toContain('Remove their links first')
    w.unmount()
  })
})

describe('LinkTypesEditor: the builtin issue protections', () => {
  it('the builtin key is locked, its lifecycle locked, its row never removable', async () => {
    const w = mountEditor()
    await flushPromises()
    const key = w.find('[data-testid="link-type-key-issue"]')
    expect(key.attributes('readonly')).toBeDefined()
    const stateToggle = w.find('[data-testid="link-type-state-issue"]')
    expect(stateToggle.attributes('disabled')).toBeDefined()
    const remove = w.find('[data-testid="link-type-remove-issue"]')
    expect(remove.attributes('disabled')).toBeDefined()
    w.unmount()
  })
})

describe('the LINK_ICONS palette law', () => {
  it('every palette name renders a real TorIcon glyph (no missing-glyph fallback)', () => {
    for (const name of LINK_ICONS) {
      const w = mount(TorIcon, { props: { name } })
      expect(w.find('.tor-icon-missing').exists(), `palette name ${name} has no glyph`).toBe(false)
      w.unmount()
    }
  })
})

describe('LinkTypesEditor: ordering + icons', () => {
  it('the arrow buttons reorder and the PUT carries the new order', async () => {
    const w = mountEditor()
    await flushPromises()
    // move requirement (row 2) up above issue
    await w.findAll('[data-testid^="link-type-row-"]')[1]!.find('button[aria-label^="Move"]').trigger('click')
    apiMock.mockResolvedValueOnce({ data: { types: SEED.data.types } })
    await w.find('[data-testid="link-types-save"]').trigger('click')
    await flushPromises()
    const put = apiMock.mock.calls.find((c) => (c[1] as { method?: string } | undefined)?.method === 'PUT')
    const body = (put![1] as { body: { types: { key: string }[] } }).body
    expect(body.types.map((t) => t.key)).toEqual(['requirement', 'issue', 'other'])
    w.unmount()
  })

  it('the icon picker opens the LINK_ICONS palette grid and picks write the row', async () => {
    const w = mountEditor()
    await flushPromises()
    await w.find('[data-testid="link-type-icon-other"]').trigger('click')
    const picker = w.find('[data-testid="link-type-iconpicker-other"]')
    expect(picker.exists()).toBe(true)
    // every palette entry renders
    expect(picker.findAll('button')).toHaveLength(LINK_ICONS.length)
    await picker.findAll('button')[LINK_ICONS.indexOf('target')]!.trigger('click')
    expect(w.find('[data-testid="link-type-icon-other"]').attributes('title')).toBe('Icon: target')
    w.unmount()
  })

  it('Add type appends an editable row whose key and hasState ride the PUT', async () => {
    const w = mountEditor()
    await flushPromises()
    await w.find('[data-testid="link-types-add"]').trigger('click')
    await w.find('[data-testid="link-type-label-type-4"]').setValue('Spec')
    await w.find('[data-testid="link-type-state-type-4"]').trigger('change')
    apiMock.mockResolvedValueOnce({ data: { types: SEED.data.types } })
    await w.find('[data-testid="link-types-save"]').trigger('click')
    await flushPromises()
    const put = apiMock.mock.calls.find((c) => (c[1] as { method?: string } | undefined)?.method === 'PUT')
    const body = (put![1] as { body: { types: { key: string; hasState?: boolean }[] } }).body
    expect(body.types.map((t) => t.key)).toContain('type-4')
    expect(body.types.find((t) => t.key === 'type-4')).toMatchObject({ label: 'Spec', hasState: true })
    w.unmount()
  })
})

/**
 * LinkTypesEditor specs (openspec add-defect-typed-links task 2): the
 * load → edit → PUT full-replace write model, the drag order, the
 * icon picker (the LINK_ICONS palette), the builtin issue protections
 * (key locked, lifecycle locked, never removable), and the in-use 409
 * guidance surfacing.
 *
 * AUTOSAVE (add-ui-page-anatomy task 4.F, design 10: the owner's
 * "Autosave"): every act is a change that PUTs the full list at once (a
 * label or key commit on its change, a state toggle, a reorder, an icon
 * pick, an add, a remove); no Save button, no dirty note. A blank label
 * or key is never written (the error at the field); the in-use 409 shows
 * its guidance, the refused removal undone (the server's list is the
 * truth) and the other rows keeping the user's text.
 *
 * The sonnet code review of round 1, item 2 (fix round 2): a write held
 * behind one in flight composes its body when it RUNS, so a blank label
 * committed meanwhile was carried by the held write. The write re-checks
 * the gate inside the callback; pinned with the held round trip.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia, type Pinia } from 'pinia'
import LinkTypesEditor from '@/components/settings/LinkTypesEditor.vue'
import { LINK_ICONS } from '@/lib/linkIcons'
import TorIcon from '@/components/ui/TorIcon.vue'
import { drainToasts, toastsOf } from './helpers/stableFact'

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

let pinia: Pinia
const mountedWrappers: VueWrapper[] = []

function mountEditor() {
  const w = mount(LinkTypesEditor, { global: { plugins: [pinia] } })
  mountedWrappers.push(w)
  return w
}

type Call = [string, { method: 'PUT'; body: { types: { key: string; label: string; icon: string; hasState?: boolean }[] } }]
const puts = (): Call[] => apiMock.mock.calls.filter(([, o]) => (o as { method?: string } | undefined)?.method === 'PUT') as Call[]
/** the server's own answer to a PUT: the list it was sent (the read echoes it) */
const echo = () => apiMock.mockImplementation(async (_p: string, init?: { method?: string; body?: { types: unknown[] } }) =>
  init?.method === 'PUT' ? { data: { types: init.body?.types } } : SEED)

beforeEach(() => {
  pinia = createPinia()
  setActivePinia(pinia)
  apiMock.mockReset()
  apiMock.mockResolvedValue(SEED)
})
afterEach(() => {
  for (const w of mountedWrappers.splice(0).reverse()) {
    try { w.unmount() } catch { /* already unmounted */ }
  }
  drainToasts(pinia)
  document.body.innerHTML = ''
})

describe('LinkTypesEditor: load + write model', () => {
  it('loads the registry in render order', async () => {
    const w = mountEditor()
    await flushPromises()
    const rows = w.findAll('[data-testid^="link-type-row-"]')
    expect(rows).toHaveLength(3)
    expect(w.find('[data-testid="link-type-row-issue"]').exists()).toBe(true)
    // the pending-state grammar is gone (autosave): no Save, no dirty note
    expect(w.find('[data-testid="link-types-save"]').exists()).toBe(false)
    expect(w.find('[data-testid="link-types-dirty"]').exists()).toBe(false)
    expect(w.text()).not.toMatch(/\bSave\b|Unsaved/)
    w.unmount()
  })

  it('a committed label PUTs the full ordered list at once; typing alone never writes', async () => {
    echo()
    const w = mountEditor()
    await flushPromises()
    const label = w.find('[data-testid="link-type-label-issue"]')
    ;(label.element as HTMLInputElement).value = 'Tick'
    await label.trigger('input')
    await flushPromises()
    expect(puts()).toHaveLength(0)
    // setValue fires input + change: the native commit (blur or Enter)
    await label.setValue('Ticket')
    await flushPromises()
    expect(puts()).toHaveLength(1)
    const body = puts()[0]![1].body
    expect(body.types.map((t) => t.key)).toEqual(['issue', 'requirement', 'other'])
    expect(body.types[0]!.label).toBe('Ticket')
    // the builtin's hasState stays locked: the PUT omits it (server keeps true)
    expect(body.types[0]).not.toHaveProperty('hasState')
    expect(body.types[1]).toHaveProperty('hasState', false)
    w.unmount()
  })

  it('a blank label is never written: the error at the field, the last saved list standing; the refilled label writes', async () => {
    echo()
    const w = mountEditor()
    await flushPromises()
    const label = w.find('[data-testid="link-type-label-other"]')
    await label.setValue('')
    await flushPromises()
    expect(puts()).toHaveLength(0)
    expect(label.attributes('aria-invalid')).toBe('true')
    expect(w.find('[data-testid="link-type-error-other"]').text()).toContain('label')
    // a toggle on another row while a label is blank writes nothing either (the gate)
    await w.find('[data-testid="link-type-state-requirement"]').trigger('change')
    await flushPromises()
    expect(puts()).toHaveLength(0)
    // the field keeps the user's text; the refilled commit writes both held changes
    expect((label.element as HTMLInputElement).value).toBe('')
    await label.setValue('Misc')
    await flushPromises()
    expect(puts()).toHaveLength(1)
    const body = puts()[0]![1].body
    expect(body.types.filter((t) => t.key === 'other')[0]!.label).toBe('Misc')
    expect(body.types.filter((t) => t.key === 'requirement')[0]).toHaveProperty('hasState', true)
    expect(w.find('[data-testid="link-type-error-other"]').exists()).toBe(false)
    w.unmount()
  })

  it('a blank label committed while another row\'s edit is held behind a write in flight never reaches the wire (the code review, item 2)', async () => {
    const pending: Array<() => void> = []
    const bodies: Array<{ types: { key: string; label: string }[] }> = []
    apiMock.mockImplementation((_p: string, init?: { method?: string; body?: { types: { key: string; label: string }[] } }) => {
      if (init?.method === 'PUT') {
        bodies.push(init.body!)
        return new Promise((resolve) => pending.push(() => resolve({ data: { types: init.body?.types } })))
      }
      return Promise.resolve(SEED)
    })
    const w = mountEditor()
    await flushPromises()
    // `other`'s label commits: PUT 1 in flight
    await w.find('[data-testid="link-type-label-other"]').setValue('Misc')
    await flushPromises()
    expect(bodies).toHaveLength(1)
    // `requirement`'s label commits: held behind PUT 1
    await w.find('[data-testid="link-type-label-requirement"]').setValue('Spec')
    await flushPromises()
    expect(bodies).toHaveLength(1)
    // the built-in's label is cleared and blurred: the gate refuses it, nothing is enqueued
    await w.find('[data-testid="link-type-label-issue"]').setValue('')
    await flushPromises()
    expect(bodies).toHaveLength(1)
    expect(w.find('[data-testid="link-type-label-issue"]').attributes('aria-invalid')).toBe('true')
    // PUT 1 lands; the held write runs: no PUT carries the blank label
    pending.shift()?.()
    await flushPromises()
    expect(bodies.map((b) => b.types.find((t) => t.key === 'issue')?.label), 'the blank label never reaches the wire').not.toContain('')
    // the field keeps the user's text
    expect((w.find('[data-testid="link-type-label-issue"]').element as HTMLInputElement).value).toBe('')
    w.unmount()
  })

  it('the in-use 409 surfaces with its guidance (which types keep rows); the rows keep the edit', async () => {
    echo()
    const w = mountEditor()
    await flushPromises()
    apiMock.mockRejectedValueOnce(
      Object.assign(new Error('cannot drop link types still in use: requirement (1 link)'), {
        guidance: 'remove their links first, or keep the types in the registry',
      }),
    )
    // the remove is the write: the refusal answers it
    await w.find('[data-testid="link-type-remove-requirement"]').trigger('click')
    await flushPromises()
    expect(puts()).toHaveLength(1)
    const err = w.find('[data-testid="link-types-save-error"]')
    expect(err.text()).toContain('requirement (1 link)')
    expect(err.text()).toContain('Remove their links first')
    // the refused removal is undone: the type is still on the server, so its row returns (the
    // server's list is the truth); the text edits of the other rows stay; the error can be dismissed
    expect(w.find('[data-testid="link-type-row-requirement"]').exists()).toBe(true)
    await err.find('button.dismiss').trigger('click')
    expect(w.find('[data-testid="link-types-save-error"]').exists()).toBe(false)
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
  it('the arrow buttons reorder and the PUT carries the new order at once', async () => {
    echo()
    const w = mountEditor()
    await flushPromises()
    // move requirement (row 2) up above issue: the move is the write
    await w.findAll('[data-testid^="link-type-row-"]')[1]!.find('button[aria-label^="Move"]').trigger('click')
    await flushPromises()
    expect(puts()).toHaveLength(1)
    const body = puts()[0]![1].body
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

  it('Add type is the write (the fresh row rides the PUT at once); its key stays editable and its label and hasState each write', async () => {
    echo()
    const w = mountEditor()
    await flushPromises()
    await w.find('[data-testid="link-types-add"]').trigger('click')
    await flushPromises()
    // the add is the write: the fresh row with its placeholder label
    expect(puts()).toHaveLength(1)
    expect(puts()[0]![1].body.types.map((t) => t.key)).toContain('type-4')
    expect(puts()[0]![1].body.types).toEqual(expect.arrayContaining([expect.objectContaining({ key: 'type-4', label: 'Type 4', hasState: false })]))
    // the fresh row's key stays editable across the write (the session's own row)
    expect(w.find('[data-testid="link-type-key-type-4"]').attributes('readonly')).toBeUndefined()
    // the key's commit writes (a fresh key is a rename through the full replace)
    await w.find('[data-testid="link-type-key-type-4"]').setValue('spec')
    await flushPromises()
    expect(puts()).toHaveLength(2)
    expect(puts()[1]![1].body.types.map((t) => t.key)).toContain('spec')
    expect(puts()[1]![1].body.types.map((t) => t.key)).not.toContain('type-4')
    await w.find('[data-testid="link-type-label-spec"]').setValue('Spec')
    await w.find('[data-testid="link-type-state-spec"]').trigger('change')
    await flushPromises()
    const body = puts().at(-1)![1].body
    expect(body.types).toEqual(expect.arrayContaining([expect.objectContaining({ key: 'spec', label: 'Spec', hasState: true })]))
    // silent on success
    expect(toastsOf(w).map((t) => t.text)).toEqual([])
    w.unmount()
  })
})

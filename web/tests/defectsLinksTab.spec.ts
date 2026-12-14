/**
 * LinksTab component specs (openspec add-defect-typed-links task 4b):
 * the grouping law (registry order, unknown keys → the trailing Other),
 * the count law's inputs, the closed-button lifecycle (stateful manual
 * rows only — tracker rows read-only), the type picker (buttons when
 * the registry is small), and the LNK- display law on the meta line.
 */
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import LinksTab from '@/components/defects/tabs/LinksTab.vue'
import type { DefectLinkView, LinkTypeView } from '@/components/defects/links'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({ api: (...a: unknown[]) => apiMock(...a) }))

const now = Date.now()

const TYPES: LinkTypeView[] = [
  { key: 'issue', label: 'Issue', icon: 'bug', hasState: true, builtin: true, position: 0 },
  { key: 'requirement', label: 'Requirement', icon: 'clipboard-check', hasState: false, builtin: false, position: 1 },
  { key: 'other', label: 'Other', icon: 'link', hasState: false, builtin: false, position: 2 },
]

function link(over: Partial<DefectLinkView>): DefectLinkView {
  return {
    id: 'lnk_01M6VZA2NM02VB4BP69STV7QT7',
    typeKey: 'issue',
    url: 'https://x.example/1',
    tracker: '',
    ref: '',
    title: null,
    state: '',
    stateAt: 0,
    stateBy: '',
    source: 'manual',
    readOnly: false,
    addedBy: '',
    addedAt: now - 1000,
    ...over,
  }
}

function mountTab(links: DefectLinkView[], types = TYPES) {
  return mount(LinksTab, {
    props: {
      project: 'p1',
      defectId: 'd1',
      links,
      types,
      trackerNames: [],
    },
    global: { plugins: [createPinia()] },
    // attached to the real document: the form's submit-on-click
    // activation (jsdom) only fires for attached trees — the V2
    // suite's mountView uses the same posture
    attachTo: document.body,
  })
}

beforeEach(() => {
  setActivePinia(createPinia())
  apiMock.mockReset()
  apiMock.mockResolvedValue({ data: {} })
})

describe('LinksTab: grouping', () => {
  it('groups by type in registry order and collects unknown keys into the trailing Other', () => {
    const w = mountTab([
      link({ id: 'lnk_a', typeKey: 'requirement', url: 'https://x.example/r' }),
      link({ id: 'lnk_b', typeKey: 'issue', url: 'https://github.com/a/b/issues/1', tracker: 'github', ref: 'a/b#1' }),
      link({ id: 'lnk_c', typeKey: 'ghost-type', url: 'https://x.example/g' }),
    ])
    const groups = w.findAll('[data-testid^="links-group-"]')
    expect(groups.map((g) => g.attributes('data-testid'))).toEqual([
      'links-group-issue',
      'links-group-requirement',
      'links-group-other',
    ])
    // the Other fallback group carries the ghost row (its type has no
    // registry row — the row never vanishes because its group did)
    expect(w.find('[data-testid="link-row-lnk_c"]').exists()).toBe(true)
    w.unmount()
  })

  it('empty groups never render; the empty state teaches', () => {
    const w = mountTab([])
    expect(w.find('[data-testid="links-list"]').exists()).toBe(false)
    expect(w.find('[data-testid="links-empty"]').text()).toContain('No links yet')
    w.unmount()
  })
})

describe('LinksTab: the closed-button lifecycle', () => {
  it('stateful manual rows carry close; closed rows stay visible, dimmed, with reopen', async () => {
    const w = mountTab([
      link({ id: 'lnk_open', typeKey: 'issue', state: 'open' }),
      link({ id: 'lnk_closed', typeKey: 'issue', state: 'closed' }),
      link({ id: 'lnk_req', typeKey: 'requirement' }),
    ])
    // open issue row: close button, no reopen
    expect(w.find('[data-testid="link-close-lnk_open"]').exists()).toBe(true)
    expect(w.find('[data-testid="link-reopen-lnk_open"]').exists()).toBe(false)
    // closed row: dimmed but visible, reopen instead of close
    const closedRow = w.find('[data-testid="link-row-lnk_closed"]')
    expect(closedRow.classes()).toContain('closed')
    expect(w.find('[data-testid="link-reopen-lnk_closed"]').exists()).toBe(true)
    expect(w.find('[data-testid="link-close-lnk_closed"]').exists()).toBe(false)
    // stateless type: no lifecycle buttons at all
    expect(w.find('[data-testid="link-close-lnk_req"]').exists()).toBe(false)
    w.unmount()
  })

  it('the close flip PATCHes and emits changed; the spec scenario (closed stays, defect unaffected)', async () => {
    const w = mountTab([link({ id: 'lnk_open', typeKey: 'issue', state: 'open' })])
    await w.find('[data-testid="link-close-lnk_open"]').trigger('click')
    await flushPromises()
    expect(apiMock).toHaveBeenCalledTimes(1)
    const [path, opts] = apiMock.mock.calls[0]! as [string, { method: string; body: { state: string } }]
    expect(path).toContain('/defects/d1/extlinks/lnk_open')
    expect(opts.method).toBe('PATCH')
    expect(opts.body.state).toBe('closed')
    expect(w.emitted('changed')).toHaveLength(1)
    w.unmount()
  })

  it('tracker rows are read-only: no lifecycle buttons even on the stateful issue type', () => {
    const w = mountTab([
      link({ id: 'lnk_trk', typeKey: 'issue', source: 'tracker', readOnly: true, state: 'open', tracker: 'gh', ref: 'a/b#9' }),
    ])
    expect(w.find('[data-testid="link-close-lnk_trk"]').exists()).toBe(false)
    expect(w.find('[data-testid="link-reopen-lnk_trk"]').exists()).toBe(false)
    expect(w.find('[data-testid="link-row-lnk_trk"]').text()).toContain('synced')
    w.unmount()
  })
})

describe('LinksTab: the add bar', () => {
  it('the type picker renders buttons for a small registry, defaults to issue, and the add POSTs the picked type', async () => {
    const w = mountTab([])
    expect(w.find('[data-testid="links-type-buttons"]').exists()).toBe(true)
    expect(w.find('[data-testid="links-type-issue"]').attributes('aria-pressed')).toBe('true')
    await w.find('[data-testid="links-type-requirement"]').trigger('click')
    await w.find('[data-testid="links-url-input"]').setValue('https://spec.example/REQ-1')
    await w.find('[data-testid="links-url-add"]').trigger('click')
    await flushPromises()
    const [path, opts] = apiMock.mock.calls[0]! as [string, { method: string; body: { url: string; type: string } }]
    expect(path).toContain('/defects/d1/extlinks')
    expect(opts.method).toBe('POST')
    expect(opts.body).toEqual({ url: 'https://spec.example/REQ-1', type: 'requirement' })
    w.unmount()
  })

  it('a grown registry (> 5) swaps the buttons for the NSelect picker', async () => {
    const grown: LinkTypeView[] = TYPES.concat(
      ['spec', 'doc', 'chat', 'ticket'].map((key, i) => ({
        key, label: key, icon: 'link', hasState: false, builtin: false, position: 3 + i,
      })),
    )
    const w = mountTab([], grown)
    expect(w.find('[data-testid="links-type-buttons"]').exists()).toBe(false)
    expect(w.find('[data-testid="links-type-select"]').exists()).toBe(true)
    w.unmount()
  })
})

describe('LinksTab: the row grammar', () => {
  it('the LNK- display law rides the meta line (last 7, uppercase, full id in title)', () => {
    const w = mountTab([link({ id: 'lnk_01M6VZA2NM02VB4BP69STV7QT7' })])
    const row = w.find('[data-testid="link-row-lnk_01M6VZA2NM02VB4BP69STV7QT7"]')
    expect(row.text()).toContain('LNK-STV7QT7')
    expect(row.attributes('title')).toBe('lnk_01M6VZA2NM02VB4BP69STV7QT7')
    w.unmount()
  })

  it('the tracker glyph rides beside the type icon on parsed issue rows', () => {
    const w = mountTab([
      link({ id: 'lnk_gh', typeKey: 'issue', tracker: 'github', ref: 'a/b#1', url: 'https://github.com/a/b/issues/1' }),
    ])
    expect(w.find('.lks-trackerglyph').exists()).toBe(true)
    w.unmount()
  })
})

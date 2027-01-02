/**
 * TorFilter component tests (fix-filter-unification tasks 1.3, 2.x, 3.1):
 * - the picker flow: + → group nav → field → value step → ONE
 *   update:filter carrying the RSQL (the URL round-trip contract);
 * - multi-select promotes to =in=; No value emits key=='';
 * - raw RSQL typing still works (Enter commits, parsed chains join);
 * - the connector pill toggles and/or (chain split/merge);
 * - named tokens: applying a saved filter adds (expr) + the ?saved=
 *   annotation; a DEAD annotation degrades to plain tokens while the
 *   expression still applies (the shared-link scenario, spec law);
 * - the annotation is the link's (fix-saved-deep-link-annotation-race,
 *   pins 1 to 6): nothing is dropped before the saved list answers and
 *   the annotation watch only subtracts (a held, answered or failed
 *   list the cell owns);
 * - the quick chips: Linux + Windows join with or (the owner's case,
 *   same key set), a pressed chip removes itself, 6-cap + More popover;
 * - text mode: the 32px shell emits update:filter on input;
 * - the expand dialog edits a DRAFT (nothing emits until Apply).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { DOMWrapper, flushPromises } from '@vue/test-utils'
import { createTrackedMount } from './helpers/trackedMount'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { createPinia, setActivePinia } from 'pinia'
import { useFilterEditStore } from '@/stores/filterEdit'
import { createMemoryHistory, createRouter } from 'vue-router'
import TorFilter from '@/components/filter/TorFilter.vue'
import TorFilterValueStep from '@/components/filter/TorFilterValueStep.vue'
import TorFilterQuickChips from '@/components/filter/TorFilterQuickChips.vue'
import TorPopover from '@/components/ui/TorPopover.vue'
import TorDialog from '@/components/ui/TorDialog.vue'
import { closeTransient, openLayers, popLayer } from '@/components/ui/layers'
import { filterContains, pickerGroups, joinConnector, filterKeySet, type FieldRegistries } from '@/lib/filterContexts'
import { highlightRsql } from '@/lib/rsql'
import type { SavedFilter } from '@/api/types'

/** the card rides the popover engine: its panels live in a layer container on the body, read through the document */
const doc = () => new DOMWrapper(document.body)

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({ api: (...a: unknown[]) => apiMock(...a) }))

function router() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', name: 'root', component: { template: '<div />' } },
      { path: '/spaces/:spaceId/projects/:project/testruns', name: 'testruns', component: { template: '<div />' } },
    ],
  })
}

const REGISTRIES: FieldRegistries = {
  labelKinds: [
    { kind: 'platform', displayName: 'Platform', position: 0, useTree: true, useMetadata: true, useFacet: true, useCase: false, hidden: false, status: 'confirmed' },
    { kind: 'draftkind', displayName: 'Draft', position: 1, useTree: false, useMetadata: false, useFacet: false, useCase: false, hidden: false, status: 'draft' },
  ],
  propertyKeys: [
    { key: 'os', type: 'text', status: 'confirmed', valuesSeen: 9, valuesMatching: 9, distinctValues: 3, enumSuggested: false, firstSeenAt: 0, updatedAt: 0, updatedBy: '' },
    { key: 'browser', type: 'enum', status: 'confirmed', valuesSeen: 9, valuesMatching: 9, distinctValues: 2, enumSuggested: true, firstSeenAt: 0, updatedAt: 0, updatedBy: '' },
    { key: 'build.name', type: 'text', status: 'confirmed', valuesSeen: 9, valuesMatching: 9, distinctValues: 2, enumSuggested: false, firstSeenAt: 0, updatedAt: 0, updatedBy: '' },
    { key: 'executor.type', type: 'text', status: 'confirmed', valuesSeen: 9, valuesMatching: 9, distinctValues: 1, enumSuggested: false, firstSeenAt: 0, updatedAt: 0, updatedBy: '' },
  ] as FieldRegistries['propertyKeys'],
}
/** seen at ingest but NOT registered in property_keys — never offered */
const UNREGISTERED = 'unregistered_seen_key'

const SAVED: SavedFilter[] = [
  { id: 'sf-1', projectId: 'p1', name: 'Linux', filter: 'os==linux', favorite: true, scope: 'personal', createdAt: 1, updatedAt: 1 },
  { id: 'sf-2', projectId: 'p1', name: 'Windows', filter: 'os==windows', favorite: true, scope: 'personal', createdAt: 1, updatedAt: 1 },
  { id: 'sf-3', projectId: 'p1', name: 'Nightly', filter: 'build.name==nightly', favorite: true, scope: 'personal', createdAt: 1, updatedAt: 1 },
  { id: 'sf-4', projectId: 'p1', name: 'Old dead one', filter: 'removed==yes', favorite: false, scope: 'personal', createdAt: 1, updatedAt: 1 },
]
/** sf-9, sf-1's TWIN: the same expression under another name, listed
 *  BEFORE it (fix-saved-deep-link-annotation-race): with no annotation
 *  claiming the token the lens reads the list's order */
const SF_TWIN: SavedFilter = { id: 'sf-9', projectId: 'p1', name: 'Linux twin', filter: 'os==linux', favorite: false, scope: 'personal', createdAt: 1, updatedAt: 1 }
const TWIN_FIRST: SavedFilter[] = [SF_TWIN, ...SAVED]

/** a HELD saved list (the race's cells): the cell owns the project's
 *  answer, a promise it resolves or rejects when it chooses; null, the
 *  mock answers SAVED at once */
let heldList: Promise<{ data: SavedFilter[] }> | null = null
function holdList() {
  let resolve!: (value: { data: SavedFilter[] }) => void
  let reject!: (reason: unknown) => void
  heldList = new Promise<{ data: SavedFilter[] }>((res, rej) => {
    resolve = res
    reject = rej
  })
  return { resolve, reject }
}

async function mountFilter(filter = '', props: Record<string, unknown> = {}) {
  const pinia = createPinia()
  setActivePinia(pinia)
  const r = router()
  r.push('/spaces/general/projects/p1/testruns')
  await r.isReady()
  const wrapper = mount(TorFilter, {
    props: { filter, context: 'testruns', ...props },
    attachTo: document.body,
    global: { plugins: [pinia, r] },
  })
  await flushPromises()
  return wrapper
}

async function openPicker(w: Awaited<ReturnType<typeof mountFilter>>) {
  await w.get('[data-testid="filter-add"]').trigger('click')
  await flushPromises()
  return doc().get('[data-testid="filter-picker"]')
}

/** pick a field through the nav + click (the keyboard path is separate) */
async function pickField(w: Awaited<ReturnType<typeof mountFilter>>, nav: string, fieldKey: string) {
  await openPicker(w)
  await doc().get(`[data-testid="filter-picker-nav-${nav}"]`).trigger('click')
  await doc().get(`[data-testid="filter-picker-field-${fieldKey}"]`).trigger('click')
  await flushPromises()
}

beforeEach(() => {
  Element.prototype.scrollTo = () => {}
  apiMock.mockReset()
  apiMock.mockImplementation((path: string, opts?: { params?: { q?: string } }) => {
    if (path === '/api/v1/query/suggest') {
      const q = opts?.params?.q ?? ''
      if (q === 'verdict==') {
        return Promise.resolve({ data: { suggestions: [
          { kind: 'value', value: 'failed', count: 3 },
          { kind: 'value', value: 'broken', count: 2 },
        ] } })
      }
      return Promise.resolve({ data: { suggestions: [] } })
    }
    if (path.endsWith('/filters')) return heldList ?? Promise.resolve({ data: SAVED })
    if (path.includes('/settings')) return Promise.resolve({ data: [] })
    return Promise.resolve({ data: {} })
  })
  heldList = null
  // registries: the module caches per project; seed the cache through
  // the same loader the component uses
  vi.resetModules()
})

afterEach(() => {
  document.body.innerHTML = ''
})
const mount = createTrackedMount()

describe('the focus law (fix-b2-tokens B2-07): editing is distinguishable from hover', () => {
  // source-level regression guard for the probe's P3 finding: the
  // editing bar painted border-strong, IDENTICAL to :hover — the app's
  // most-used input had no distinguishable keyboard focus (WCAG 2.4.7).
  const src = readFileSync(join(import.meta.dirname, '..', 'src', 'components', 'filter', 'TorFilter.vue'), 'utf8')
  const ruleOf = (sel: string): string => {
    const m = src.match(new RegExp(`${sel}\\s*\\{([^}]*)\\}`))
    return m?.[1] ?? ''
  }

  it('.torf-bar.editing takes the focus-ring border (the app-input focus grammar)', () => {
    const editing = ruleOf('.torf-bar.editing')
    expect(editing).toContain('border-color: var(--color-focus-ring)')
    expect(editing).not.toContain('border-strong')
  })

  it('.torf-bar:hover stays border-strong — hover and focus read DIFFERENT tokens', () => {
    const hover = ruleOf('.torf-bar:hover')
    expect(hover).toContain('border-color: var(--color-border-strong)')
  })
})

describe('TorFilter chip flows', () => {
  it('the picker flow emits ONE update:filter with the RSQL', async () => {
    const w = await mountFilter()
    await pickField(w, 'status', 'verdict')
    // the value step: check failed, then commit
    const rows = doc().findAll('.vstep-check').filter((r) => r.text().includes('failed'))
    expect(rows.length).toBe(1)
    await rows[0]!.find('input').setValue(true)
    await doc().get('[data-testid="filter-value-commit"]').trigger('click')
    const emitted = w.emitted('update:filter')
    expect(emitted).toBeTruthy()
    expect(emitted!.at(-1)).toEqual(['verdict==failed'])
  })

  it('multi-select promotes the operator to =in=', async () => {
    const w = await mountFilter()
    await pickField(w, 'status', 'verdict')
    await doc().findAll('.vstep-check').find((r) => r.text().includes('failed'))!.find('input').setValue(true)
    await doc().findAll('.vstep-check').find((r) => r.text().includes('broken'))!.find('input').setValue(true)
    await doc().get('[data-testid="filter-value-commit"]').trigger('click')
    expect(w.emitted('update:filter')!.at(-1)).toEqual(['verdict=in=(failed,broken)'])
  })

  it('No value emits the empty predicate', async () => {
    const w = await mountFilter()
    await pickField(w, 'status', 'verdict')
    await doc().get('[data-testid="filter-no-value"]').setValue(true)
    await doc().get('[data-testid="filter-value-commit"]').trigger('click')
    expect(w.emitted('update:filter')!.at(-1)).toEqual(["verdict==''"])
  })

  it('a double-quoted value typed in is committed without its quote marks (fix-filter-and-tree-addresses)', async () => {
    const w = await mountFilter('')
    const input = w.get('[data-testid="filter-input"]')
    await input.setValue('name=="x"')
    await input.trigger('keydown', { key: 'Enter' })
    expect(w.emitted('update:filter')).toEqual([['name==x']])
  })

  it('raw RSQL typing still works (Enter commits, chains join)', async () => {
    const w = await mountFilter('verdict==failed')
    const input = w.get('[data-testid="filter-input"]')
    await input.setValue('os==linux;browser==ff')
    await input.trigger('keydown', { key: 'Enter' })
    expect(w.emitted('update:filter')!.at(-1)).toEqual(['verdict==failed;os==linux;browser==ff'])
  })

  it('the connector pill toggles and to or (chain split)', async () => {
    const w = await mountFilter('verdict==failed;os==linux')
    const conn = w.get('[data-testid="filter-conn-0"]')
    expect(conn.text()).toBe('and')
    await conn.trigger('click')
    expect(w.emitted('update:filter')!.at(-1)).toEqual(['verdict==failed,os==linux'])
  })

  it('Backspace on the empty input removes the last token', async () => {
    const w = await mountFilter('verdict==failed')
    const input = w.get('[data-testid="filter-input"]')
    await input.trigger('keydown', { key: 'Backspace' })
    // first Backspace focuses the token; second removes
    await input.trigger('keydown', { key: 'Backspace' })
    expect(w.emitted('update:filter')!.at(-1)).toEqual([''])
  })
})

describe('named tokens (§3)', () => {
  it('applying a saved filter adds the parenthesized group + the annotation', async () => {
    const w = await mountFilter('verdict==failed')
    await openPicker(w)
    const savedRow = doc().findAll('[data-testid="filter-picker-saved"] .tfp-row').find((r) => r.text().includes('Linux'))
    expect(savedRow).toBeTruthy()
    await savedRow!.trigger('click')
    // a single-predicate template lands as a bare chip (the parse
    // no-op law drops its redundant parens); the annotation still rides
    expect(w.emitted('update:filter')!.at(-1)).toEqual(['verdict==failed;os==linux'])
    expect(w.emitted('update:saved')!.at(-1)).toEqual(['sf-1'])
  })

  it('a matching saved filter renders as ONE named token', async () => {
    const w = await mountFilter('(os==linux)', { saved: 'sf-1' })
    expect(w.findAll('[data-testid="filter-named-token"]').length).toBe(1)
    const named = w.get('[data-testid="filter-named-token"]')
    expect(named.text()).toContain('Linux')
    expect(named.text()).not.toContain('os==linux')
  })

  it('a DEAD annotation degrades to plain tokens, the expression still applies (shared-link law)', async () => {
    // sf-4's filter does not match the URL's expression; ?saved names
    // it anyway — the link must keep working as plain tokens
    const w = await mountFilter('custom==value', { saved: 'sf-4' })
    expect(w.findAll('[data-testid="filter-named-token"]').length).toBe(0)
    expect(w.text()).toContain('custom')
    // the dead annotation drops out of the saved list
    expect(w.emitted('update:saved')!.at(-1)).toEqual([''])
  })

  it('x on the named token removes its group and its annotation', async () => {
    const w = await mountFilter('verdict==failed;(os==linux)', { saved: 'sf-1' })
    await w.get(`[data-testid="filter-named-x-sf-1"]`).trigger('click')
    expect(w.emitted('update:filter')!.at(-1)).toEqual(['verdict==failed'])
    // the x's filter reaches the bar as the page binds it (TestRunsView
    // reads `:filter` off the route the x's edit just patched): the
    // annotation follows, once, as the subtraction of the id whose filter
    // no longer covers the query (fix-saved-deep-link-annotation-race:
    // its `['']` used to be the mount-time drop, never the x's)
    await w.setProps({ filter: 'verdict==failed' })
    expect(w.emitted('update:saved')!.at(-1)).toEqual([''])
  })

  it('the save flow posts the query and annotates it', async () => {
    const w = await mountFilter('os==linux')
    await w.get('[data-testid="filter-save"]').trigger('click')
    await flushPromises()
    await doc().get('[data-testid="filter-save-name"]').setValue('My linux')
    await doc().get('[data-testid="filter-save-commit"]').trigger('click')
    await flushPromises()
    const post = apiMock.mock.calls.find((c) => c[1]?.method === 'POST' && String(c[0]).endsWith('/filters'))
    expect(post).toBeTruthy()
    expect(post![1].body).toMatchObject({ name: 'My linux', filter: 'os==linux', favorite: true, scope: 'personal' })
  })

  it('the Save title carries no em dash, and no disabled Save stands without a filter', async () => {
    const w = await mountFilter('')
    expect(w.find('[data-testid="filter-save"]').exists()).toBe(false)
    await w.setProps({ filter: 'os==linux' })
    const save = w.get('[data-testid="filter-save"]')
    expect(save.attributes('title')).toBe('Save this query as a named filter')
    expect(save.attributes('disabled')).toBeUndefined()
  })
})

type FilterWrapper = Awaited<ReturnType<typeof mountFilter>>
/** every `update:saved` the bar emitted so far, in order: one entry per
 *  emission, its one argument (the trail a cell reads at its end: on
 *  the tip the whole oracle shows in one diff) */
const savedTrail = (w: FilterWrapper) => (w.emitted('update:saved') ?? []).map((e) => e[0])
/** THE HOST'S BINDING (TestRunsView: `:saved="savedId"`, and
 *  `@update:saved` through patchQuery back into the route): what the
 *  bar emitted last is in its prop again before the next step, as it is
 *  in the app */
async function boundLikeTheHost(w: FilterWrapper) {
  const last = savedTrail(w).at(-1)
  if (typeof last === 'string') await w.setProps({ saved: last })
}
const namedName = (w: FilterWrapper) => w.get('[data-testid="filter-named-token"] .named-name').text()

describe("the annotation is the link's (fix-saved-deep-link-annotation-race, design 4: pins 1 to 6)", () => {
  it('pin 1, THE MOUNT DOOR: a link that arrives with its query emits nothing before the saved list answers, nor after', async () => {
    const held = holdList()
    const w = await mountFilter('(os==linux)', { saved: 'sf-1' })
    await boundLikeTheHost(w)
    held.resolve({ data: SAVED })
    await flushPromises()
    // tip: ['', 'sf-1']; with Law A's early return dropped: ['']
    expect(savedTrail(w), `no update:saved at any point: the link keeps its annotation (the token reads "${namedName(w)}")`).toEqual([])
    expect(namedName(w)).toBe('Linux')
  })

  it('pin 2, THE RACE DOOR, THE SIBLING FIRST: the RSQL landing before the saved list drops nothing, and the annotation names the token over a same-text twin listed first', async () => {
    const held = holdList()
    const w = await mountFilter('', { saved: 'sf-1' })
    await boundLikeTheHost(w)
    await w.setProps({ filter: 'os==linux' })
    await boundLikeTheHost(w)
    held.resolve({ data: TWIN_FIRST })
    await flushPromises()
    // tip: ['', 'sf-9']; with the annotated-first order dropped: ['']
    expect(savedTrail(w), `no update:saved at any point: the link keeps its annotation (the token reads "${namedName(w)}")`).toEqual([])
    // with the annotated-first order dropped: 'Linux twin'
    expect(namedName(w)).toBe('Linux')
  })

  it("pin 3, THE BARE QUERY: a query equal to a saved filter's expression lends the token its name and never gains an annotation", async () => {
    const w = await mountFilter('os==linux')
    await flushPromises()
    // tip: ['sf-1']; with the watch's addition kept: ['sf-1']
    expect(savedTrail(w), `the lens stays, the URL is not rewritten for it (the token reads "${namedName(w)}")`).toEqual([])
    expect(namedName(w)).toBe('Linux')
  })

  it('pin 4, THE DEAD ANNOTATION BESIDE ITS TWIN: the dead id leaves once the list says so, and no id enters in its place', async () => {
    const held = holdList()
    const w = await mountFilter('os==linux', { saved: 'sf-4' })
    // nothing before the list answers (Law A). Soft: the final trail is the
    // same [''] with Law A's early return dropped, only emitted at the
    // mount instead, and the tip's whole figure is read at the end
    expect.soft(savedTrail(w), 'nothing before the list answers').toEqual([])
    await boundLikeTheHost(w)
    held.resolve({ data: TWIN_FIRST })
    await flushPromises()
    // tip: ['', 'sf-9']; with the watch's addition kept: ['', 'sf-9']
    expect(savedTrail(w), 'the dead id leaves, alone').toEqual([''])
  })

  it('pin 5, THE UNANSWERED LIST: a failed list is no verdict: the annotation stays and the terms render as plain chips', async () => {
    const held = holdList()
    const w = await mountFilter('(os==linux)', { saved: 'sf-1' })
    held.reject(new Error('the API did not answer'))
    await flushPromises()
    // tip: ['', ''] (the mount drop, then the catch's empty list re-firing the watch); with the failure read as an empty list: ['']
    expect(savedTrail(w), 'no update:saved: every annotation stays').toEqual([])
    expect(w.findAll('[data-testid="filter-named-token"]'), 'no named token').toHaveLength(0)
    expect(w.findAll('.tok.field .fieldkey').map((t) => t.text())).toEqual(['os'])
    expect(w.findAll('.tok.value .tok-text').map((t) => t.text())).toEqual(['linux'])
  })

  it("pin 6, THE SUBTRACTION'S SHAPE: an edit that outlives one of two annotations subtracts that one alone, once", async () => {
    const w = await mountFilter('build.name==nightly;os==linux', { saved: 'sf-3,sf-1' })
    await flushPromises()
    await boundLikeTheHost(w)
    await w.setProps({ filter: 'os==linux' })
    await flushPromises()
    // green on the tip too
    expect(savedTrail(w).at(-1), 'the last emission').toBe('sf-1')
    // tip: three emissions, ['', 'sf-3,sf-1', 'sf-1']; with any dead id dropping the whole annotation: ['']
    expect(savedTrail(w), 'exactly one emission, the annotated ids that still cover').toEqual(['sf-1'])
    expect(w.findAll('[data-testid="filter-named-token"] .named-name').map((t) => t.text()), 'one named token, the surviving annotation').toEqual(['Linux'])
  })

  it("pin 2b, THE FOLD'S LETTER: of two annotations naming ONE token, the one written first in the URL is kept and names the token, whatever the list's order", async () => {
    // the list writes sf-1 FIRST, the URL sf-9 first (design 4's fold)
    const held = holdList()
    held.resolve({ data: [...SAVED, SF_TWIN] })
    const w = await mountFilter('os==linux', { saved: 'sf-9,sf-1' })
    await flushPromises()
    // tip: ['', 'sf-9']; with the annotated-first order dropped: ['sf-1'], the token 'Linux'
    expect(savedTrail(w), `the URL's first annotation alone survives (the token reads "${namedName(w)}")`).toEqual(['sf-9'])
    expect(namedName(w)).toBe('Linux twin')
  })

  it("pin 6b, THE EMISSION'S ORDER: two annotations naming two tokens, the URL's order unlike the tokens': nothing is emitted", async () => {
    const w = await mountFilter('build.name==nightly;os==linux', { saved: 'sf-1,sf-3' })
    await flushPromises()
    // tip: ['', 'sf-3,sf-1']; with the kept ids in the tokens' order: ['sf-3,sf-1']
    expect(savedTrail(w), 'the URL keeps its own order: no navigation').toEqual([])
    expect(w.findAll('[data-testid="filter-named-token"] .named-name').map((t) => t.text())).toEqual(['Nightly', 'Linux'])
  })
})

describe('quick chips (§4)', () => {
  async function mountChips(filter = '', saved = '') {
    const pinia = createPinia()
    setActivePinia(pinia)
    const r = router()
    r.push('/spaces/general/projects/p1/testruns')
    await r.isReady()
    const wrapper = mount(TorFilterQuickChips, {
      props: { context: 'testruns', filter, saved },
      attachTo: document.body,
      global: { plugins: [pinia, r] },
    })
    await flushPromises()
    return wrapper
  }

  it('Linux then Windows join with or (the same key set)', async () => {
    const w = await mountChips()
    await w.get('[data-testid="quick-chip-sf-1"]').trigger('click')
    // single-predicate parens splice on the round trip (the
    // fix-filter-blocks no-op law): the canonical form is bare
    expect(w.emitted('update:filter')!.at(-1)).toEqual(['os==linux'])
    const w2 = await mountChips('os==linux', 'sf-1')
    await w2.get('[data-testid="quick-chip-sf-2"]').trigger('click')
    expect(w2.emitted('update:filter')!.at(-1)).toEqual(['os==linux,os==windows'])
    // pressed state reads on both
    const w3 = await mountChips('os==linux,os==windows', 'sf-1,sf-2')
    expect(w3.get('[data-testid="quick-chip-sf-1"]').attributes('aria-pressed')).toBe('true')
    expect(w3.get('[data-testid="quick-chip-sf-2"]').attributes('aria-pressed')).toBe('true')
  })

  it('a different key set joins with and', async () => {
    const w = await mountChips('os==linux', 'sf-1')
    await w.get('[data-testid="quick-chip-sf-3"]').trigger('click')
    expect(w.emitted('update:filter')!.at(-1)).toEqual(['os==linux;build.name==nightly'])
  })

  it('a pressed chip removes itself and its annotation', async () => {
    const w = await mountChips('(os==linux)', 'sf-1')
    await w.get('[data-testid="quick-chip-sf-1"]').trigger('click')
    expect(w.emitted('update:filter')!.at(-1)).toEqual([''])
    expect(w.emitted('update:saved')!.at(-1)).toEqual([''])
  })

  it('caps at 6 visible with a searchable More popover', async () => {
    const many: SavedFilter[] = Array.from({ length: 9 }, (_v, i) => ({
      id: `sf-${i}`, projectId: 'p1', name: `Filter ${i}`, filter: `k${i}==v`, favorite: true, scope: 'personal', createdAt: 1, updatedAt: 1,
    }))
    apiMock.mockImplementation((path: string) =>
      path.endsWith('/filters') ? Promise.resolve({ data: many }) : path.includes('/settings') ? Promise.resolve({ data: [] }) : Promise.resolve({ data: {} }),
    )
    const w = await mountChips()
    const chips = w.findAll('.tqc-chip').filter((c) => c.classes().includes('tqc-chip') && !c.classes().includes('more'))
    expect(chips.length).toBe(6)
    expect(w.find('[data-testid="quick-chips-more"]').exists()).toBe(true)
    await w.get('[data-testid="quick-chips-more"]').trigger('click')
    // S6b: the More popover rides TorPopover — the panel teleports to
    // the layer container (a body child); it reads through the document
    expect(!!document.querySelector('[data-testid="quick-chips-popover"]')).toBe(true)
    const search = document.querySelector<HTMLInputElement>('[data-testid="quick-chips-search"]')!
    search.value = 'Filter 8'
    search.dispatchEvent(new Event('input'))
    await flushPromises()
    expect(document.querySelectorAll('.tqc-rowbtn').length).toBe(1)
  })
})

describe('the context matrix (§5) — settings-defined fields only', () => {
  it('testruns hides Label (no silent-empty trap) and offers the registries', () => {
    const groups = pickerGroups('testruns', REGISTRIES)
    const keys = groups.map((g) => g.key)
    expect(keys).not.toContain('label')
    expect(keys).toEqual(['status', 'run', 'milestone', 'build', 'executor', 'env'])
    const env = groups.find((g) => g.key === 'env')!
    expect(env.fields.map((f) => f.key).sort()).toEqual(['browser', 'os'])
    const build = groups.find((g) => g.key === 'build')!
    expect(build.fields.map((f) => f.key)).toEqual(['build.name'])
    // a seen-but-unregistered key is never offered
    expect(groups.some((g) => g.fields.some((f) => f.key === UNREGISTERED))).toBe(false)
  })

  it('run-results (inside a testrun) hides Status/Run/Milestone/Build/Executor/Env', () => {
    const keys = pickerGroups('run-results', REGISTRIES).map((g) => g.key)
    expect(keys).toEqual(['label', 'result', 'text'])
  })

  it('cases offers Case + People from the pinned registry', () => {
    const keys = pickerGroups('cases', REGISTRIES).map((g) => g.key)
    expect(keys).toEqual(['milestone', 'case', 'people'])
    const people = pickerGroups('cases', REGISTRIES).find((g) => g.key === 'people')!
    expect(people.fields.map((f) => f.key)).toContain('owner')
  })

  it('label kinds come from the registry, drafts tagged', () => {
    const label = pickerGroups('run-results', REGISTRIES).find((g) => g.key === 'label')!
    const platform = label.fields.find((f) => f.key === 'label.platform')!
    expect(platform.name).toBe('Platform')
    expect(platform.prefix).toBe('label.')
    expect(label.fields.find((f) => f.key === 'label.draftkind')!.draft).toBe(true)
  })

  it('case-history prefixes testrun groups with the real testrun. prefix', () => {
    const groups = pickerGroups('case-history', REGISTRIES)
    const build = groups.find((g) => g.key === 'build')!
    expect(build.fields[0]!.key).toBe('testrun.build.name')
    expect(build.fields[0]!.prefix).toBe('testrun.')
  })

  it('the connector rule: identical key sets join or, everything else and', () => {
    expect(joinConnector('os==linux', 'os==windows')).toBe('or')
    expect(joinConnector('os==linux', 'build.name==n')).toBe('and')
    expect(joinConnector('os==linux;browser==ff', 'os==linux;browser==edge')).toBe('or')
    expect(filterKeySet('(os==linux);browser==ff').size).toBe(2)
  })

  it('filterContains (fix 5): the cover check — whole, chain, paren group, bare term', () => {
    expect(filterContains('os==linux', 'os==linux')).toBe(true)
    expect(filterContains('verdict==failed;(os==linux)', 'os==linux')).toBe(true)
    expect(filterContains('verdict==failed;os==linux', 'os==linux')).toBe(true)
    expect(filterContains('(os==linux),(os==windows)', 'os==windows')).toBe(true)
    expect(filterContains('verdict==failed', 'os==linux')).toBe(false)
    expect(filterContains('', 'os==linux')).toBe(false)
    expect(filterContains('os==linux', '')).toBe(false)
    // quoting drift never duplicates (normalized, not string, equality)
    expect(filterContains("title=='a b'", "title==a b")).toBe(true)
  })

  it('highlightRsql (fix 3): key/op/value spans, quoted values whole', () => {
    const spans = highlightRsql("verdict==failed;(os=='linux mac',message~='timeout')")
    const text = (k: string) => spans.filter((s) => s.kind === k).map((s) => s.text)
    expect(text('key')).toEqual(['verdict', 'os', 'message'])
    expect(text('op')).toEqual(['==', '==', '~='])
    expect(text('val')).toContain('failed')
    expect(text('val')).toContain("'linux mac'")
    expect(text('val')).toContain("'timeout'")
    // the layer always paints EXACTLY the source (round-trip)
    expect(spans.map((s) => s.text).join('')).toBe("verdict==failed;(os=='linux mac',message~='timeout')")
  })
})

describe('layouts and modes', () => {
  it('text mode: the 32px shell emits update:filter on input, Escape clears', async () => {
    const w = await mountFilter('', { mode: 'text', placeholder: 'Search defects' })
    const input = w.get('[data-testid="tor-filter-input"]')
    expect(input.attributes('placeholder')).toBe('Search defects')
    await input.setValue('crash on save')
    expect(w.emitted('update:filter')!.at(-1)).toEqual(['crash on save'])
    const w2 = await mountFilter('crash on save', { mode: 'text', placeholder: 'Search defects' })
    await w2.get('[data-testid="tor-filter-input"]').trigger('keydown', { key: 'Escape' })
    expect(w2.emitted('update:filter')!.at(-1)).toEqual([''])
  })

  it('block layout wraps in flow (no overlay slot, no +N)', async () => {
    const w = await mountFilter('a==1,b==2,c==3', { layout: 'block' })
    expect(w.find('.torf-slot').exists()).toBe(false)
    expect(w.get('[data-testid="tor-filter-bar"]').classes()).toContain('block')
    expect(w.find('[data-testid="filter-overflow"]').exists()).toBe(false)
  })

  it('the expand dialog edits a DRAFT: nothing emits until Apply', async () => {
    const w = await mountFilter('verdict==failed')
    await w.get('[data-testid="filter-expand"]').trigger('click')
    // EXPERT MODE (fix 3): the RSQL lane is hidden by default; the
    // labeled switch reveals it
    expect(document.querySelector('[data-testid="filter-dialog-rsql"]')).toBeNull()
    const expert = document.querySelector<HTMLInputElement>('[data-testid="filter-dialog-expert"]')!
    expect(expert).toBeTruthy()
    expert.checked = true
    expert.dispatchEvent(new Event('change'))
    await flushPromises()
    // the dialog teleports to body — query the document
    const lane = document.querySelector<HTMLTextAreaElement>('[data-testid="filter-dialog-rsql"]')
    expect(lane).toBeTruthy()
    lane!.value = 'verdict==broken;os==linux'
    lane!.dispatchEvent(new Event('input'))
    await flushPromises()
    // the dialog is open, the model untouched
    expect(w.emitted('update:filter')).toBeUndefined()
    document.querySelector<HTMLButtonElement>('[data-testid="filter-dialog-apply"]')!.click()
    await flushPromises()
    expect(w.emitted('update:filter')!.at(-1)).toEqual(['verdict==broken;os==linux'])
  })

  it('unknown keys typed raw render with the warning glyph, never offered', async () => {
    const w = await mountFilter('labl.os==x')
    const field = w.findAll('.tok.field').find((t) => t.text().includes('labl.os'))
    expect(field).toBeTruthy()
    expect(field!.classes()).toContain('unknown')
    expect(field!.attributes('title')).toBe('Not defined in project settings')
  })
})

describe('fix-filter-round-2 laws', () => {
  it('THE COMBINE LAW: applying a template beside an active filter keeps both; an already-active expression is never duplicated', async () => {
    // beside an active filter: the (expr) group joins, never replaces
    const w = await mountFilter('verdict==failed')
    await openPicker(w)
    const savedRow = doc().findAll('[data-testid="filter-picker-saved"] .tfp-row').find((r) => r.text().includes('Linux'))
    await savedRow!.trigger('click')
    // a single-predicate template lands as a bare chip (the parse
    // no-op law drops its redundant parens); the annotation still rides
    expect(w.emitted('update:filter')!.at(-1)).toEqual(['verdict==failed;os==linux'])
    // the first bar is done: its picker fades 120ms and its rows stay
    // first in the document, so the second half's click must not find
    // them (it used to land there, and the second bar's `['sf-1']` on the
    // tip was the watch's own addition on a bare match: Law B removes it)
    w.unmount()
    // the same template applied while its expression is ALREADY active
    // (bare, e.g. after a resolved deep link): annotation only — the
    // owner's duplication bug (image 3) cannot recur
    const w2 = await mountFilter('verdict==failed;os==linux')
    await openPicker(w2)
    const savedRow2 = doc().findAll('[data-testid="filter-picker-saved"] .tfp-row').find((r) => r.text().includes('Linux'))
    expect(savedRow2, "the second bar's own picker lists Linux").toBeTruthy()
    await savedRow2!.trigger('click')
    expect(w2.emitted('update:filter')).toBeUndefined()
    expect(w2.emitted('update:saved')!.at(-1)).toEqual(['sf-1'])
    w2.unmount()
  })

  it('NAME-ONLY render: the named chip carries the RSQL in its tooltip; the raw group never renders beside it', async () => {
    const w = await mountFilter('verdict==failed;(os==linux)', { saved: 'sf-1' })
    await flushPromises()
    const named = w.findAll('[data-testid="filter-named-token"]')
    expect(named.length).toBe(1)
    // hover tooltip: name + scope words + the template's RSQL
    expect(named[0]!.attributes('title')).toBe('Linux, personal filter: os==linux')
    // the covered group renders ONCE (as the named chip), never as raw
    expect(w.findAll('.tok.raw').filter((r) => r.text().includes('os==linux')).length).toBe(0)
    // the OTHER condition stays a plain chip
    expect(w.findAll('.tok.field').some((t) => t.text().includes('verdict'))).toBe(true)

    // THE BARE-CHIP COVER (the combine law's other half): a single-
    // predicate template typed beside other conditions
    // (os==linux;verdict==failed) keeps its named chip — once the
    // saved list is loaded and the cover matches, the annotation is
    // NOT dropped (no post-settle update:saved emission)
    const w2 = await mountFilter('os==linux;verdict==failed', { saved: 'sf-1' })
    const settled = (w2.emitted('update:saved') ?? []).length
    await flushPromises()
    expect(w2.findAll('[data-testid="filter-named-token"]').length).toBe(1)
    expect((w2.emitted('update:saved') ?? []).length).toBe(settled)
    // the covered term renders ONLY as the named chip
    // the covered term renders ONLY as the named chip
    expect(w2.findAll('.tok.field').filter((t) => t.text().includes('os')).length).toBe(0)
    expect(w2.findAll('.tok.field').some((t) => t.text().includes('verdict'))).toBe(true)
    w2.unmount()
  })

  it('THE FOCUS LAW: an in-bar token interaction keeps the editing overlay open through the blur (the +N regression)', async () => {
    const w = await mountFilter('verdict==failed;os==linux')
    const bar = w.get('[data-testid="tor-filter-bar"]')
    const input = w.get('[data-testid="filter-input"]')
    // editing starts (focus-within the root)
    await input.trigger('focusin')
    expect(bar.classes()).toContain('editing')
    // the browser sequence on a token click: pointerdown → input blur
    // (Safari does not focus buttons) → click opens the value step.
    // The overlay must NOT collapse in between (pointer guard).
    const token = w.findAll('.tok.field')[0]!
    await token.trigger('pointerdown')
    await input.trigger('focusout')
    await token.trigger('click')
    await flushPromises()
    expect(bar.classes()).toContain('editing')
    expect(doc().find('[data-testid="filter-popover"]').exists()).toBe(true)
    // blur OUTSIDE (no popover, no pointer): collapses after the guard. The engine moved focus onto
    // its panel on the open: the blur takes it out of the bar's reach first, as a tap elsewhere would
    ;(document.activeElement as HTMLElement | null)?.blur()
    await input.trigger('keydown', { key: 'Escape' }) // closes the popover
    await flushPromises()
    await new Promise((r) => setTimeout(r, 480))
    expect(bar.classes()).not.toContain('editing')
    w.unmount()
  })

  it('fix-registry-key-race: the bar yields its keys the moment the focus leaves it; only its editing state keeps the 160 ms grace', async () => {
    const w = await mountFilter('verdict==failed')
    const input = w.get('[data-testid="filter-input"]')
    const store = useFilterEditStore()
    expect(store.hasKeys, "at rest the keys are the page's").toBe(false)
    await input.trigger('focusin')
    expect(store.editing, 'the focused bar is editing').toBe(true)
    expect(store.hasKeys, 'and has the keys').toBe(true)
    // Escape's road, as the browser reports it: the input blurs and the
    // focus falls to the page (focusout with no destination). The keys go
    // with it AT ONCE; the editing state alone lingers the grace
    await input.trigger('focusout')
    expect(store.hasKeys, "the keys are the page's at once").toBe(false)
    expect(store.editing, 'the editing state lingers the grace').toBe(true)
    await new Promise((r) => setTimeout(r, 200))
    expect(store.editing, 'and rests after it').toBe(false)

    // a panel of the bar keeps the keys with the focus in ITS DOM, which
    // lies outside the root: the fact is not the focus alone
    await input.trigger('focusin')
    await openPicker(w)
    const panel = doc().get('[data-testid="filter-picker"]')
    expect(w.element.contains(panel.element)).toBe(false)
    input.element.dispatchEvent(new FocusEvent('focusout', { bubbles: true, relatedTarget: panel.element }))
    await flushPromises()
    expect(store.hasKeys, 'an open panel has the keys').toBe(true)
    expect(store.editing).toBe(true)
    w.unmount()
  })

  it('the EXPERT lane: syntax-highlighted key/op/value spans under the switch', async () => {
    const w = await mountFilter('verdict==failed')
    await w.get('[data-testid="filter-expand"]').trigger('click')
    const expert = document.querySelector<HTMLInputElement>('[data-testid="filter-dialog-expert"]')!
    expert.checked = true
    expert.dispatchEvent(new Event('change'))
    await flushPromises()
    const laneWrap = document.querySelector('[data-testid="filter-dialog-rsql-lane"]')!
    expect(laneWrap).toBeTruthy()
    const cls = (k: string) => Array.from(laneWrap.querySelectorAll(`.${k}`)).map((e) => e.textContent)
    expect(cls('hl-key')).toContain('verdict')
    expect(cls('hl-op')).toContain('==')
    expect(cls('hl-val')).toContain('failed')
    // the 12px floor on the lane (the min text law)
    const lane = laneWrap.querySelector<HTMLTextAreaElement>('[data-testid="filter-dialog-rsql"]')!
    expect(lane).toBeTruthy()
  })

  it('the DIALOG picker is contained: inline, never absolute, inside the dialog body', async () => {
    const w = await mountFilter('verdict==failed')
    await w.get('[data-testid="filter-expand"]').trigger('click')
    // the dialog teleports to body: drive the NESTED block bar's +
    // through the document-scoped dialog element (fix 4)
    const dialog = document.querySelector<HTMLElement>('[data-testid="filter-dialog"]')
    expect(dialog).toBeTruthy()
    const add = dialog!.querySelector<HTMLButtonElement>('[data-testid="filter-add"]')
    expect(add).toBeTruthy()
    add!.click()
    await flushPromises()
    const pop = dialog!.querySelector<HTMLElement>('[data-testid="filter-popover"]')
    expect(pop).toBeTruthy()
    // in-flow (fix 4): the picker lives INSIDE the dialog element —
    // the dialog's scroll pane owns it, it cannot cover the footer
    expect(pop!.classList.contains('inline')).toBe(true)
    expect(dialog!.contains(pop!)).toBe(true)
  })
})

// [fix-group-by-picker-body-inset P3] the filter picker wears the grouping picker's roles: ONE listbox
// whose options are the row buttons; every list item, section head and note is presentational
describe('the filter picker listbox shape (fix-group-by-picker-body-inset P3)', () => {
  it('#tfp-list is the "Fields" listbox the search controls; its options are the row buttons inside presentational list items', async () => {
    const w = await mountFilter()
    const picker = await openPicker(w)
    // the picker opens on the Saved pane (the list is absent there)
    await picker.get('[data-testid="filter-picker-nav-status"]').trigger('click')
    await flushPromises()
    const list = picker.get('#tfp-list').element as HTMLElement
    expect(list.getAttribute('role')).toBe('listbox')
    expect(list.getAttribute('aria-label')).toBe('Fields')
    expect(picker.get('[data-testid="filter-picker-search"]').attributes('aria-controls')).toBe('tfp-list')
    expect(document.getElementById('tfp-list')).toBe(list)

    const rows = Array.from(list.querySelectorAll<HTMLElement>('[data-testid^="filter-picker-field-"]'))
    expect(rows.length).toBeGreaterThan(2)
    rows.forEach((row, i) => {
      expect(row.tagName, `row ${i}`).toBe('BUTTON')
      expect(row.getAttribute('role'), `row ${i}`).toBe('option')
      expect(row.getAttribute('aria-selected'), `row ${i}`).toMatch(/^(true|false)$/)
      expect(row.id, `row ${i}`).toMatch(/^tfp-row-\d+$/)
      expect(row.parentElement!.tagName).toBe('LI')
      expect(row.parentElement!.getAttribute('role')).toBe('presentation')
    })
    // no list item under the listbox takes a role of its own beyond presentation
    for (const li of Array.from(list.querySelectorAll('li'))) {
      expect(li.getAttribute('role'), 'a list item').toBe('presentation')
      expect(li.getAttribute('role')).not.toBe('group')
      expect(li.getAttribute('role')).not.toBe('option')
    }
    // the section head: presentational item, no aria-labelledby, its p without an id
    const head = list.querySelector('.tfp-sechead')!
    expect(head.getAttribute('id')).toBeNull()
    expect(head.closest('li')!.getAttribute('role')).toBe('presentation')
    expect(head.closest('li')!.hasAttribute('aria-labelledby')).toBe(false)
    // an option holds no focusable child
    for (const opt of Array.from(list.querySelectorAll('[role="option"]'))) {
      expect(opt.querySelector('button, a, input, [tabindex]'), 'an option holds no focusable child').toBeNull()
    }
  })

  // [fix-filter-picker-empty-listbox P1a] an empty search: a plain list, its note in a bare item
  it('a search that matches nothing leaves a plain list with its note in a bare item, the search collapsed', async () => {
    const w = await mountFilter()
    const picker = await openPicker(w)
    await picker.get('[data-testid="filter-picker-nav-status"]').trigger('click')
    await flushPromises()
    const search = picker.get('[data-testid="filter-picker-search"]')
    await search.setValue('zzzz-no-such-field')
    await flushPromises()
    const list = picker.get('#tfp-list').element as HTMLElement
    expect(list.hasAttribute('role'), 'no listbox role without an option').toBe(false)
    expect(list.getAttribute('aria-label')).toBe('Fields')
    const note = picker.get('#tfp-list .tfp-note').element
    expect(note.closest('li')!.hasAttribute('role'), 'a bare item').toBe(false)
    expect(picker.findAll('[role="option"], [aria-selected], [id^="tfp-row-"]')).toHaveLength(0)
    expect(search.attributes('aria-expanded')).toBe('false')
    expect(search.attributes('aria-controls')).toBe('tfp-list')
    expect(document.getElementById('tfp-list')).toBe(list)
    for (const nav of picker.findAll('.tfp-navrow')) expect(nav.attributes('aria-controls')).toBeUndefined()
    for (const key of ['Enter', 'ArrowDown', 'ArrowUp']) {
      await search.trigger('keydown', { key })
      await flushPromises()
      expect(doc().find('[data-testid="filter-picker-search"]').exists(), key).toBe(true)
      expect(doc().find('[data-testid="filter-value-commit"]').exists(), key).toBe(false)
    }
    await search.trigger('keydown', { key: 'PageDown' })
    await flushPromises()
    expect((search.element as HTMLInputElement).value).toBe('')
    expect(picker.get('[data-testid="filter-picker-nav-saved"]').attributes('aria-current')).toBe('true')
  })

  // [fix-filter-picker-empty-listbox P1b] a group's list at rest: a listbox, the search expanded, the nav referencing it
  it('a group\'s list at rest is the listbox, the search expanded, every nav row referencing it', async () => {
    const w = await mountFilter()
    const picker = await openPicker(w)
    await picker.get('[data-testid="filter-picker-nav-status"]').trigger('click')
    await flushPromises()
    const list = picker.get('#tfp-list').element as HTMLElement
    expect(list.getAttribute('role')).toBe('listbox')
    expect(list.getAttribute('aria-label')).toBe('Fields')
    expect(picker.get('[data-testid="filter-picker-search"]').attributes('aria-expanded')).toBe('true')
    const navs = picker.findAll('.tfp-navrow')
    expect(navs.length).toBeGreaterThan(1)
    for (const nav of navs) {
      expect(nav.attributes('aria-controls')).toBe('tfp-list')
      expect(document.getElementById(nav.attributes('aria-controls')!)).toBe(list)
    }
  })

  // [fix-filter-picker-empty-listbox P1c] the Saved pane owns no row of the walk
  it('the Saved pane has no list: the search collapsed, no nav reference, the keys act on nothing, PageDown shows the listbox', async () => {
    const w = await mountFilter()
    const picker = await openPicker(w)
    const search = picker.get('[data-testid="filter-picker-search"]')
    ;(search.element as HTMLInputElement).focus()
    expect(picker.find('[data-testid="filter-picker-saved"]').exists()).toBe(true)
    expect(document.getElementById('tfp-list')).toBeNull()
    expect(search.attributes('aria-expanded')).toBe('false')
    expect(search.attributes('aria-controls')).toBe('tfp-list')
    for (const nav of picker.findAll('.tfp-navrow')) expect(nav.attributes('aria-controls')).toBeUndefined()
    for (const key of ['Enter', 'ArrowDown', 'ArrowUp']) {
      await search.trigger('keydown', { key })
      await flushPromises()
      expect(doc().find('[data-testid="filter-value-commit"]').exists(), key).toBe(false)
      expect(document.activeElement, key).toBe(search.element)
      expect(picker.find('[data-testid="filter-picker-saved"]').exists(), key).toBe(true)
    }
    await search.trigger('keydown', { key: 'PageDown' })
    await flushPromises()
    expect(picker.get('#tfp-list').attributes('role')).toBe('listbox')
    expect(search.attributes('aria-expanded')).toBe('true')
    expect(picker.findAll('[aria-selected="true"]')).toHaveLength(1)
  })

  it('Enter on the search with the cursor on a row opens that row\'s value step', async () => {
    const w = await mountFilter()
    const picker = await openPicker(w)
    const search = picker.get('[data-testid="filter-picker-search"]')
    await search.setValue('verdict')
    await flushPromises()
    await search.trigger('keydown', { key: 'Enter' })
    await flushPromises()
    expect(doc().find('[data-testid="filter-picker-search"]').exists(), 'the field list gave way to the value step').toBe(false)
    expect(doc().find('[data-testid="filter-value-commit"]').exists()).toBe(true)
  })
})

// [fix-run-view-filter-card-clipped] THE CARD RIDES THE POPOVER ENGINE: the panel is the engine's `.tor-pop` in a
// layer container on the body (it escapes a scroll container's clip), the root is its trigger and no control, the
// bar's focus is guarded in the component's zone, the exit fades with its content in place, a panel takes another's
// place under the one card, and the landings outlive the engine's own focus move. jsdom lays nothing out: every
// cell reads the DOM, the engine's state and focus, never a box or a Tab walk.
describe('the filter card on the popover engine (fix-run-view-filter-card-clipped)', () => {
  const mounted: Awaited<ReturnType<typeof mountFilter>>[] = []
  async function mountCard(filter = '', props: Record<string, unknown> = {}) {
    const w = await mountFilter(filter, props)
    mounted.push(w)
    return w
  }
  // earlier cells of the file leave their layers in the module's stack: every count here starts from none
  const layerCount = () => openLayers().length
  beforeEach(() => {
    for (const l of [...openLayers()]) popLayer(l)
  })
  afterEach(() => {
    while (mounted.length) mounted.pop()!.unmount()
  })
  const sleep = (ms: number) => new Promise<void>((r) => setTimeout(r, ms))
  /** past the exit fade (120 ms) and the landings' task */
  async function settle(ms = 220) {
    await flushPromises()
    await sleep(ms)
    await flushPromises()
  }
  const pop = () => document.querySelector<HTMLElement>('[data-testid="filter-popover"]')
  const panelOf = (el: Element | null) => el?.closest<HTMLElement>('.tor-pop') ?? null
  const layerOfEl = (el: Element | null) => el?.closest<HTMLElement>('[data-tor-layer]') ?? null
  const active = () => document.activeElement as HTMLElement | null
  const searchEl = () => document.querySelector<HTMLElement>('[data-testid="filter-picker-search"]')!
  const esc = (from: Element) => from.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }))
  const focusout = (from: Element, to: Element | null) => from.dispatchEvent(new FocusEvent('focusout', { bubbles: true, relatedTarget: to }))
  const barRow = (w: Awaited<ReturnType<typeof mountFilter>>) => w.get('.torf-linerow').element as HTMLElement
  const barTabbables = (w: Awaited<ReturnType<typeof mountFilter>>) =>
    Array.from(barRow(w).querySelectorAll<HTMLElement>('a[href], button, input, select, textarea, [tabindex]')).filter(
      (el) => el.getAttribute('tabindex') !== '-1' && !el.matches(':disabled') && !el.closest('[inert], [hidden]'),
    )
  async function openKind(w: Awaited<ReturnType<typeof mountFilter>>, kind: 'picker' | 'cond' | 'save' | 'named') {
    if (kind === 'picker') await w.get('[data-testid="filter-add"]').trigger('click')
    else if (kind === 'cond') await w.findAll('.tok.field')[0]!.trigger('click')
    else if (kind === 'save') await w.get('[data-testid="filter-save"]').trigger('click')
    else await w.get('[data-testid="filter-named-token"]').trigger('click')
    await settle(60)
  }
  const mountFor = (kind: 'picker' | 'cond' | 'save' | 'named') =>
    kind === 'named' ? mountCard('(os==linux)', { saved: 'sf-1' }) : mountCard('verdict==failed')

  // pin 2
  const NAMES = { picker: 'Add filter condition', cond: 'Edit condition verdict ==', save: 'Save this query', named: 'Linux' } as const
  for (const kind of ['picker', 'cond', 'save', 'named'] as const) {
    it(`the ${kind} panel is a named dialog in a layer container on the body, no descendant of the root, one layer in the stack`, async () => {
      const w = await mountFor(kind)
      await openKind(w, kind)
      const content = kind === 'save' ? document.querySelector<HTMLElement>('[data-testid="filter-save-popover"]') : kind === 'named' ? document.querySelector<HTMLElement>('[data-testid="filter-named-card"]') : pop()
      expect(content, 'the content is in the document').toBeTruthy()
      const panel = panelOf(content)
      expect(panel, 'the engine panel holds the content').toBeTruthy()
      expect(panel!.getAttribute('role')).toBe('dialog')
      expect(panel!.getAttribute('aria-label')).toBe(NAMES[kind])
      const layer = layerOfEl(content)
      expect(layer, 'a layer container holds it').toBeTruthy()
      expect(document.body.contains(layer!)).toBe(true)
      expect(w.element.contains(content), 'no descendant of the root').toBe(false)
      expect(layerCount(), 'one layer in the stack').toBe(1)
      // the root is the engine's trigger element and no control: no state attribute lands on it
      const root = w.get('[data-testid="tor-filter"]').element
      for (const attr of ['aria-haspopup', 'aria-expanded', 'aria-controls']) expect(root.hasAttribute(attr), `the root carries no ${attr}`).toBe(false)
      const engine = w.findComponent(TorPopover)
      expect(engine.exists()).toBe(true)
      expect(engine.props('shiftIntoView')).toBe(false)
      expect(engine.props('trigger')).toBe('manual')
      expect(engine.props('kind')).toBe('dialog')
    })
  }

  it('the INLINE variant: the panel in flow under the root, no engine, no layer', async () => {
    const w = await mountCard('verdict==failed', { pickersInline: true })
    await w.get('[data-testid="filter-add"]').trigger('click')
    await settle(60)
    const content = pop()
    expect(content).toBeTruthy()
    expect(content!.classList.contains('inline')).toBe(true)
    expect(w.element.contains(content), 'in flow inside the root').toBe(true)
    expect(panelOf(content)).toBeNull()
    expect(layerOfEl(content)).toBeNull()
    expect(w.findComponent(TorPopover).exists()).toBe(false)
    expect(layerCount()).toBe(0)
  })

  // C1 (the code review's fix round): task 2.7 moved the wrapper's surface off the base `.torf-pop` rule onto
  // `.torf-pop.inline`, so in this variant EVERY panel must wear `inline`, the save form and the named card
  // included (both are reachable in the expand dialog's nested bar); with either binding dropped that panel
  // renders bare in the dialog's body. jsdom lays nothing out: the class is the read.
  it('the INLINE variant: the save form and the named card wear the inline surface too, in flow under the root', async () => {
    const w = await mountCard('verdict==failed', { pickersInline: true, layout: 'block', embedded: true })
    await w.get('[data-testid="filter-save"]').trigger('click')
    await settle(60)
    const form = document.querySelector<HTMLElement>('[data-testid="filter-save-popover"]')
    expect(form, 'the save form is up').toBeTruthy()
    expect(form!.classList.contains('save'), 'the save form keeps its own class').toBe(true)
    expect.soft(form!.classList.contains('inline'), 'the save form wears the inline surface').toBe(true)
    expect(w.element.contains(form!), 'the save form in flow inside the root').toBe(true)
    expect(layerOfEl(form!), 'no layer holds the save form').toBeNull()
    const w2 = await mountCard('(os==linux)', { pickersInline: true, layout: 'block', embedded: true, saved: 'sf-1' })
    await w2.get('[data-testid="filter-named-token"]').trigger('click')
    await settle(60)
    const card = document.querySelector<HTMLElement>('[data-testid="filter-named-card"]')
    expect(card, 'the named card is up').toBeTruthy()
    expect(card!.classList.contains('named'), 'the named card keeps its own class').toBe(true)
    expect.soft(card!.classList.contains('inline'), 'the named card wears the inline surface').toBe(true)
    expect(w2.element.contains(card!), 'the named card in flow inside the root').toBe(true)
    expect(layerOfEl(card!), 'no layer holds the named card').toBeNull()
    expect(w.findComponent(TorPopover).exists() || w2.findComponent(TorPopover).exists(), 'no engine in the inline variant').toBe(false)
  })

  // pin 3: every close path leaves the layer through the fade with the content in place, then gone; focus on the input
  const CLOSES: [string, (w: Awaited<ReturnType<typeof mountFilter>>) => Promise<void> | void][] = [
    ['an outside pointerdown', () => void document.body.dispatchEvent(new MouseEvent('pointerdown', { bubbles: true }))],
    ['Escape in the card', () => void esc(searchEl())],
    ['a focus move out', () => void focusout(searchEl(), document.body.appendChild(Object.assign(document.createElement('button'), { id: 'elsewhere' })))],
    ['a confirmed route change', () => void closeTransient()],
  ]
  for (const [name, close] of CLOSES) {
    it(`${name}: the layer stays through the fade with the content in place, gone after`, async () => {
      const w = await mountCard('verdict==failed')
      await openKind(w, 'picker')
      expect(layerCount()).toBe(1)
      await close(w)
      await flushPromises()
      expect(layerCount(), 'the layer is in the stack through the fade').toBe(1)
      expect(pop(), 'the content stays in place through the fade').toBeTruthy()
      expect(pop()!.querySelector('[data-testid="filter-picker"]'), 'the picker is whole, not emptied').toBeTruthy()
      expect(panelOf(pop())!.classList.contains('tor-pop-closing')).toBe(true)
      await settle(200)
      expect(layerCount()).toBe(0)
      expect(pop()).toBeNull()
    })
  }

  it('the component\'s own close (the save toggle) fades with its content, then focus returns to the input where it was orphaned', async () => {
    const w = await mountCard('verdict==failed')
    await openKind(w, 'save')
    expect(active()!.getAttribute('data-testid')).toBe('filter-save-name')
    await w.get('[data-testid="filter-save"]').trigger('click')
    await flushPromises()
    expect(document.querySelector('[data-testid="filter-save-popover"]'), 'the form stays through the fade').toBeTruthy()
    await settle(220)
    expect(document.querySelector('[data-testid="filter-save-popover"]')).toBeNull()
  })

  it('Escape from the card: focus back on the input and the overlay stays open', async () => {
    const w = await mountCard('verdict==failed')
    await openKind(w, 'picker')
    esc(searchEl())
    await settle(260)
    expect(pop()).toBeNull()
    expect(active(), 'focus is on the input').toBe(w.get('[data-testid="filter-input"]').element)
    expect(w.get('[data-testid="tor-filter-bar"]').classes()).toContain('editing')
  })

  it('the bar\'s focus guard: a focus move from the card to the bar keeps the card open (from a content control and from the engine panel itself)', async () => {
    const w = await mountCard('verdict==failed')
    await openKind(w, 'picker')
    const input = w.get('[data-testid="filter-input"]').element
    focusout(searchEl(), input)
    await settle(200)
    expect(pop(), 'a move from a content control to the input keeps it open').toBeTruthy()
    expect(layerCount()).toBe(1)
    focusout(panelOf(pop())!, input)
    await settle(200)
    expect(pop(), 'a move from the engine panel itself to the input keeps it open').toBeTruthy()
    // a move between two bar controls (the input, then the + action) is no leave either
    focusout(input, w.get('[data-testid="filter-add"]').element)
    await settle(200)
    expect(pop(), 'a move between two bar controls keeps it open').toBeTruthy()
  })

  it('a Tab on a bar control walks the bar; the last control\'s Tab enters the card, as today', async () => {
    const w = await mountCard('verdict==failed')
    await openKind(w, 'picker')
    const list = barTabbables(w)
    expect(list.length).toBeGreaterThan(2)
    for (const ctl of list.slice(0, -1)) {
      ctl.focus()
      const ev = new KeyboardEvent('keydown', { key: 'Tab', bubbles: true, cancelable: true })
      ctl.dispatchEvent(ev)
      expect(ev.defaultPrevented, `a Tab on ${ctl.getAttribute('data-testid') ?? ctl.tagName} is left to the browser's walk`).toBe(false)
      expect(panelOf(pop())!.contains(active()), 'focus never entered the card').toBe(false)
    }
    const last = list.at(-1)!
    last.focus()
    const ev = new KeyboardEvent('keydown', { key: 'Tab', bubbles: true, cancelable: true })
    last.dispatchEvent(ev)
    expect(ev.defaultPrevented, 'the last control\'s Tab is the engine\'s K5').toBe(true)
    expect(panelOf(pop())!.contains(active()), 'focus entered the card').toBe(true)
  })

  // pin 4: the switch, one layer throughout, the new panel's landing held
  it('picker to the value step from a token with focus in the search: the card stays open with the new content', async () => {
    const w = await mountCard('verdict==failed')
    await openKind(w, 'picker')
    expect(active()).toBe(searchEl())
    await w.findAll('.tok.field')[0]!.trigger('click')
    await flushPromises()
    expect(layerCount()).toBe(1)
    await settle(300)
    expect(pop(), 'the card is open after the fade\'s span').toBeTruthy()
    expect(pop()!.querySelector('[data-testid="filter-value-step"]')).toBeTruthy()
    expect(pop()!.querySelector('[data-testid="filter-picker"]')).toBeNull()
    expect(layerCount()).toBe(1)
    expect(w.get('[data-testid="tor-filter-bar"]').classes()).toContain('editing')
  })

  // C14 (fix-reader-visible-defects, R18): a panel holds the keys until its close begins; from then on, through
  // the fade, only while the focus is still in it
  const fading = () => panelOf(pop())?.classList.contains('tor-pop-closing') ?? false
  const tapOutside = () => {
    // the browser's order: the engine closes at the pointer's press, the focus leaves the panel after it
    document.body.dispatchEvent(new MouseEvent('pointerdown', { bubbles: true }))
    active()!.blur()
  }
  async function openedPicker() {
    const w = await mountCard('verdict==failed')
    await openKind(w, 'picker')
    expect(active(), 'the focus sits in the panel').toBe(searchEl())
    const store = useFilterEditStore()
    expect(store.hasKeys, 'an open panel has the keys').toBe(true)
    return { w, store }
  }

  it('C14: closing with the focus out, the panel holds no keys; the editing state is as it was', async () => {
    const { store } = await openedPicker()
    tapOutside()
    await flushPromises()
    expect(fading(), 'the panel is still fading').toBe(true)
    expect(store.hasKeys, "the keys are the page's from the close's start").toBe(false)
    expect(store.editing, 'the editing state has not moved').toBe(true)
  })

  it('C14: closing with the focus in it, the panel holds the keys until the focus leaves it', async () => {
    const { store } = await openedPicker()
    esc(searchEl())
    await flushPromises()
    expect(fading()).toBe(true)
    expect(active(), 'Escape leaves the focus in the field').toBe(searchEl())
    expect(store.hasKeys, 'a letter now is the field\'s').toBe(true)
    searchEl().blur()
    await flushPromises()
    expect(fading()).toBe(true)
    expect(store.hasKeys, 'the focus gone, the fading panel holds nothing').toBe(false)
  })

  it('C14: open with the focus on dead ground, the panel holds the keys', async () => {
    const { store } = await openedPicker()
    searchEl().blur()
    await flushPromises()
    expect(fading()).toBe(false)
    expect(store.hasKeys).toBe(true)
  })

  it('C14: a close taken back, the panel holds the keys again, the focus on dead ground too', async () => {
    const { w, store } = await openedPicker()
    tapOutside()
    await flushPromises()
    expect(store.hasKeys).toBe(false)
    await w.findAll('.tok.field')[0]!.trigger('click')
    await settle(320)
    expect(pop()!.querySelector('[data-testid="filter-value-step"]'), 'the card is back').toBeTruthy()
    expect(fading()).toBe(false)
    active()?.blur()
    await flushPromises()
    expect(store.hasKeys, 'an open panel has the keys').toBe(true)
  })

  it('a token clicked inside an Escape close\'s fade retakes the exit: the card stays with the new content', async () => {
    const w = await mountCard('verdict==failed')
    await openKind(w, 'picker')
    esc(searchEl())
    await w.findAll('.tok.field')[0]!.trigger('click')
    await flushPromises()
    await settle(320)
    expect(pop(), 'the card stays open').toBeTruthy()
    expect(pop()!.querySelector('[data-testid="filter-value-step"]')).toBeTruthy()
    expect(layerCount()).toBe(1)
  })

  it('the value step to the picker and to the save form: one layer, the new panel\'s landing holds', async () => {
    const w = await mountCard('verdict==failed')
    await openKind(w, 'cond')
    expect(pop()!.querySelector('[data-testid="filter-value-step"]')).toBeTruthy()
    await w.get('[data-testid="filter-add"]').trigger('click')
    await settle(320)
    expect(pop()!.querySelector('[data-testid="filter-picker"]'), 'the picker is up').toBeTruthy()
    expect(layerCount()).toBe(1)
    expect(active(), 'focus holds the picker\'s search').toBe(searchEl())
    await w.get('[data-testid="filter-save"]').trigger('click')
    await settle(320)
    expect(document.querySelector('[data-testid="filter-save-popover"]'), 'the save form is up').toBeTruthy()
    expect(layerCount()).toBe(1)
    expect(active()!.getAttribute('data-testid'), 'focus holds the name field').toBe('filter-save-name')
  })

  // pin 5: the landings
  it('opening lands focus on the picker\'s search, the named card\'s root and the save form\'s name field', async () => {
    const w = await mountCard('verdict==failed')
    await openKind(w, 'picker')
    expect(active()).toBe(searchEl())
    const w2 = await mountCard('verdict==failed')
    await openKind(w2, 'save')
    expect(active()!.getAttribute('data-testid')).toBe('filter-save-name')
    const w3 = await mountCard('(os==linux)', { saved: 'sf-1' })
    await openKind(w3, 'named')
    expect(active()).toBe(document.querySelector('[data-testid="filter-named-card"]'))
  })

  // [fix-named-card-keyboard-walk] pin 5: the named card is no menu: a forward Tab on a non-control part of the card is
  // the browser's own walk. jsdom walks no Tab: the keydown is dispatched ON the element and the cells read REACH (a
  // listener on the engine's panel, added after the engine's own), `defaultPrevented` and the card after the fade.
  describe('the named card\'s keyboard walk (fix-named-card-keyboard-walk)', () => {
    const tab = (shiftKey = false) => new KeyboardEvent('keydown', { key: 'Tab', shiftKey, bubbles: true, cancelable: true })
    async function reach(open: () => Promise<Element>, from: (card: Element) => Element, shift = false) {
      const card = await open()
      const panel = panelOf(card)!
      let heard = 0
      panel.addEventListener('keydown', () => heard++)
      const ev = tab(shift)
      from(card).dispatchEvent(ev)
      await settle(260)
      return { heard, ev }
    }
    const namedCard = () => document.querySelector<HTMLElement>('[data-testid="filter-named-card"]')!
    const openNamed = async () => {
      const w = await mountFor('named')
      await openKind(w, 'named')
      return namedCard()
    }

    const cells = { 'the wrapper': (c: Element) => c, 'the expression block': (c: Element) => c.querySelector('.named-rsql')! }
    for (const [name, from] of Object.entries(cells)) {
      it(`a Tab on ${name} reaches no panel, is not prevented and the card stays up`, async () => {
        const { heard, ev } = await reach(openNamed, from)
        expect(heard, 'the engine\'s panel hears nothing').toBe(0)
        expect(ev.defaultPrevented, 'the browser\'s walk is left alone').toBe(false)
        expect(document.querySelector('[data-testid="filter-named-card"]'), 'the card is up after the fade').toBeTruthy()
        expect(layerCount(), 'one layer').toBe(1)
      })
    }

    it('Shift+Tab on the wrapper reaches the panel and closes the card', async () => {
      const { heard } = await reach(openNamed, (c) => c, true)
      expect(heard).toBeGreaterThan(0)
      expect(document.querySelector('[data-testid="filter-named-card"]'), 'the card is gone').toBeNull()
    })

    it('a Tab on Remove from query reaches the panel and closes the card', async () => {
      const { heard } = await reach(openNamed, (c) => c.querySelector('[data-testid="filter-named-remove"]')!)
      expect(heard).toBeGreaterThan(0)
      expect(document.querySelector('[data-testid="filter-named-card"]'), 'the card is gone').toBeNull()
    })

    it('a Tab on the picker\'s content wrapper reaches the panel and closes the card', async () => {
      const open = async () => {
        const w = await mountFor('picker')
        await openKind(w, 'picker')
        return pop()!
      }
      const { heard } = await reach(open, (c) => c)
      expect(heard).toBeGreaterThan(0)
      expect(pop(), 'the card is gone').toBeNull()
    })

    it('Ctrl+Shift+F dispatched on the named card\'s landing opens the expand dialog and the card closes with it', async () => {
      const card = await openNamed()
      expect(active()).toBe(card)
      card.dispatchEvent(new KeyboardEvent('keydown', { key: 'F', ctrlKey: true, shiftKey: true, bubbles: true, cancelable: true }))
      await settle(260)
      expect(document.querySelector('[data-testid="filter-dialog"]'), 'the expand dialog opens').toBeTruthy()
      expect(document.querySelector('[data-testid="filter-named-card"]'), 'the card closed with it').toBeNull()
    })
  })

  // pin 8: the expand shortcut from inside the card
  it('Ctrl+Shift+F with focus in the card opens the expand dialog and the card closes with it', async () => {
    const w = await mountCard('verdict==failed')
    await openKind(w, 'picker')
    searchEl().dispatchEvent(new KeyboardEvent('keydown', { key: 'F', ctrlKey: true, shiftKey: true, bubbles: true, cancelable: true }))
    await settle(260)
    expect(document.querySelector('[data-testid="filter-dialog"]'), 'the expand dialog opens').toBeTruthy()
    expect(pop(), 'the card closed with it').toBeNull()
  })
})

// ── fix-house-picker-models-2 (design 3 and 6; pins 6, 7, 8, 9, 19, 21, 22): ESCAPE IS THE ENGINE's ALONE in
// the bar's own panels; the kept text entries' guards; the expand dialog's dirty contract; the group scope's
// reason ──────────────────────────────────────────────────────────────────────────────────────────────────────
// THE CONTRACT (design-system "The popover keyboard contract"): Escape closes through the layer stack's one
// capture-phase listener, "never a local Escape handler". On the tip the four panel roots wore
// `@keydown.esc="closePopovers()"` and the rename field `@keydown.esc="renaming = false"`: dead under a REAL key
// (the stack consumes it first) and LIVE under an IME's (the stack's own guard leaves `isComposing` to the IME),
// where they closed the save form with its typed name and collapsed the rename form (measured: design 3, the sixth
// class). The eleventh site, the bar input's panel-closing branch, closed a panel by its own hand under a dirty
// dialog's ask. All STRUCK. THE KEPT ACTS (R1's ruling): the bar input's blur (the spec'd road that collapses the
// editing overlay where no layer stands), the value edit's cancel and the text-mode clear are no layer closes: they
// stay, behind the stack's own guards (`isComposing` on all three; `defaultPrevented` on the blur too: a consumed key
// closed the top layer already). THE DIRTY CONTRACT (design 3b): the expand dialog holds unsaved input and declares
// it now (the draft drifted from the applied filter, NORMALIZED as `namedDrifted` does; a nested panel's typed
// value: the save form's name, the named card's rename or edited expression) under a label naming what is lost; a
// dirty dialog's first Escape shows the inline ask and closes nothing, a clean one closes. jsdom carries the
// stack's listener (a dispatched cancelable keydown reaches it; the round-4 review's note: an uncancelable key
// cannot carry the stack's mark). THE GROUP SCOPE (design 6): the server refuses `group` without a group id and the
// web reads no group list, so the option is disabled with its reason, the house's own pattern for `project`.
describe('fix-house-picker-models-2: Escape is the engine\'s alone; the text entries\' guards; the dialog\'s dirty contract; the group scope (pins 6, 7, 8, 9, 19, 21, 22)', () => {
  const mounted: Awaited<ReturnType<typeof mountFilter>>[] = []
  async function mountCard(filter = '', props: Record<string, unknown> = {}) {
    const w = await mountFilter(filter, props)
    mounted.push(w)
    return w
  }
  // earlier cells of the file leave their layers in the module's stack: every count here starts from none
  const layerCount = () => openLayers().length
  beforeEach(() => {
    for (const l of [...openLayers()]) popLayer(l)
  })
  afterEach(() => {
    while (mounted.length) mounted.pop()!.unmount()
  })
  const sleep = (ms: number) => new Promise<void>((r) => setTimeout(r, ms))
  /** past the exit fade (120 ms), the collapse timer (160 ms) and the landings' task */
  async function settle(ms = 320) {
    await flushPromises()
    await sleep(ms)
    await flushPromises()
  }
  const q = <T extends Element>(sel: string): T | null => document.querySelector<T>(sel)
  const pop = () => q<HTMLElement>('[data-testid="filter-popover"]')
  const contentOf = (kind: 'picker' | 'cond' | 'save' | 'named'): HTMLElement | null =>
    kind === 'save' ? q<HTMLElement>('[data-testid="filter-save-popover"]') : kind === 'named' ? q<HTMLElement>('[data-testid="filter-named-card"]') : pop()
  const esc = (from: Element, init: KeyboardEventInit = {}) => from.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true, ...init }))
  const imeEsc = (from: Element) => esc(from, { isComposing: true })
  /** every element under a root, the root first: a handler restored anywhere in the panel hears one of these */
  const within = (root: Element): Element[] => [root, ...Array.from(root.querySelectorAll('*'))]
  async function openKind(w: Awaited<ReturnType<typeof mountFilter>>, kind: 'picker' | 'cond' | 'save' | 'named') {
    if (kind === 'picker') await w.get('[data-testid="filter-add"]').trigger('click')
    else if (kind === 'cond') await w.findAll('.tok.field')[0]!.trigger('click')
    else if (kind === 'save') await w.get('[data-testid="filter-save"]').trigger('click')
    else await w.get('[data-testid="filter-named-token"]').trigger('click')
    await settle(60)
  }
  const mountFor = (kind: 'picker' | 'cond' | 'save' | 'named') =>
    kind === 'named' ? mountCard('(os==linux)', { saved: 'sf-1' }) : mountCard('verdict==failed')
  /** the panel STANDS past the engine's exit fade: its content in the document on a panel that is not closing */
  async function stands(kind: 'picker' | 'cond' | 'save' | 'named', at: string): Promise<HTMLElement> {
    await settle(320)
    const c = contentOf(kind)
    expect.soft(!!c, `${at}: the panel's content is in the document past the fade (a local Escape handler restored reds here)`).toBe(true)
    expect.soft(c?.closest('.tor-pop')?.classList.contains('tor-pop-closing') ?? false, `${at}: its panel is not closing`).toBe(false)
    return c!
  }
  const typeInto = async (sel: string, value: string) => {
    const el = q<HTMLInputElement>(sel)!
    expect(el, `${sel} renders`).toBeTruthy()
    await doc().get(sel).setValue(value)
    await flushPromises()
  }
  const openRename = async (rootSel: string) => {
    const btn = Array.from(q<HTMLElement>(rootSel)!.querySelectorAll<HTMLElement>('button')).find((b) => b.textContent?.trim() === 'Rename')!
    expect(btn, 'the card\'s Rename verb').toBeTruthy()
    btn.click()
    await flushPromises()
    await typeInto(`${rootSel} [data-testid="filter-named-rename"]`, 'my rename')
  }

  describe('PIN 22, the source law: no picker of the zones declares a keydown Escape handler outside its comments; no panel of the bar answers an IME\'s Escape by its own hand', () => {
    /** the source with its comments struck (block, HTML and line comments: the line form never inside a URL's `://`) */
    const codeOf = (file: string): string =>
      readFileSync(join(import.meta.dirname, '..', file), 'utf8')
        .replace(/\/\*[\s\S]*?\*\//g, '')
        .replace(/<!--[\s\S]*?-->/g, '')
        .replace(/(^|[^:'"`])\/\/[^\n]*/g, '$1')
    const PICKERS = ['filter/TorGroupByPicker.vue', 'filter/TorFilterPicker.vue', 'report/RunSwitcher.vue', 'milestones/MilestoneCombobox.vue', 'defects/ResultDefectLinks.vue']
    /** the key's name in code: a script comparison, a template modifier (`@keydown.esc`, `.esc.prevent`), Vue's `withKeys` spelling, the numeric key code */
    const HANDLER = /['"]Escape['"]|keydown\.esc\b|\.esc\b|['"]esc['"]|keyCode\s*===?\s*27\b/g
    for (const file of PICKERS) {
      it(`${file} names no keydown Escape handler outside its comments (RED on the tip for the four pickers with one; the milestone picker the model; one handler put back reds here)`, () => {
        const hits = codeOf(`src/components/${file}`).match(HANDLER)
        expect(hits, `${file}: a local Escape handler stands in code`).toBeNull()
      })
    }
    it('no panel root of TorFilter.vue carries an Escape listener (the four torf-pop roots: a source read; RED on the tip: `@keydown.esc="closePopovers()"` on each)', () => {
      const vue = readFileSync(join(import.meta.dirname, '..', 'src/components/filter/TorFilter.vue'), 'utf8')
      const tpl = vue.slice(vue.indexOf('<template>'), vue.lastIndexOf('</template>')).replace(/<!--[\s\S]*?-->/g, '')
      const roots = Array.from(tpl.matchAll(/<div\b[^>]*class="torf-pop\b[^>]*>/g)).map((m) => m[0])
      expect(roots.length, 'the four panel roots (the picker, the condition step, the save form, the named card)').toBe(4)
      for (const root of roots) expect(root, `a panel root declares no Escape handler: ${root.slice(0, 60)}…`).not.toMatch(/keydown\.esc/)
      // the rename field's either (struck with the ten): its own opening tag names no Escape handler (the value edit's
      // `@keydown.esc.stop.prevent` is a KEPT act, R1's ruling, and stands elsewhere in the template)
      const renameTag = tpl.match(/<input\b[^>]*data-testid="filter-named-rename"[^>]*>/)?.[0]
      expect(renameTag, 'the rename field renders').toBeTruthy()
      expect(renameTag, 'the named card\'s rename field declares no Escape handler').not.toMatch(/\.esc\b/)
    })

    for (const kind of ['picker', 'save', 'named'] as const) {
      it(`an isComposing Escape dispatched on the ${kind} panel's root and on EVERY element of it, on the page mount, leaves it standing with its typed values (RED on the tip: the root's handler closed it under the IME's key)`, async () => {
        const w = await mountFor(kind)
        await openKind(w, kind)
        const root = contentOf(kind)!
        expect(root, 'the panel is up').toBeTruthy()
        if (kind === 'picker') await typeInto('[data-testid="filter-picker-search"]', 'ver')
        if (kind === 'save') await typeInto('[data-testid="filter-save-name"]', 'my saved query')
        if (kind === 'named') await openRename('[data-testid="filter-named-card"]')
        const n = within(root).length
        expect(n, 'the panel holds elements to dispatch on').toBeGreaterThan(3)
        for (const el of within(root)) imeEsc(el)
        const after = await stands(kind, `the ${kind} panel`)
        if (kind === 'picker') expect(q<HTMLInputElement>('[data-testid="filter-picker-search"]')?.value, 'the typed search kept').toBe('ver')
        if (kind === 'save') expect(q<HTMLInputElement>('[data-testid="filter-save-name"]')?.value, 'the typed name kept').toBe('my saved query')
        if (kind === 'named') {
          expect(q('[data-testid="filter-named-rename"]'), 'the rename form stands (the rename field\'s handler restored collapses it: red)').toBeTruthy()
          expect(q<HTMLInputElement>('[data-testid="filter-named-rename"]')?.value, 'the typed rename kept').toBe('my rename')
        }
        expect(after.contains(q('[data-testid="filter-named-rename"]') ?? q('[data-testid="filter-save-name"]') ?? q('[data-testid="filter-picker-search"]')), 'the typed control is still inside the panel').toBe(true)
      })
    }

    for (const kind of ['save', 'named'] as const) {
      it(`an isComposing Escape dispatched on the ${kind} panel's root and on every element of it, INLINE in the expand dialog, leaves it standing with its typed values (RED on the tip)`, async () => {
        const w = await mountFor(kind)
        await w.get('[data-testid="filter-expand"]').trigger('click')
        await settle(200)
        const dlg = q<HTMLElement>('[data-testid="filter-dialog"]')
        expect(dlg, 'the expand dialog is up').toBeTruthy()
        if (kind === 'save') {
          const verb = Array.from(dlg!.querySelectorAll<HTMLElement>('[data-testid="filter-save"]'))[0]!
          expect(verb, 'the nested bar\'s save verb').toBeTruthy()
          verb.click()
          await settle(200)
          await typeInto('[data-testid="filter-dialog"] [data-testid="filter-save-name"]', 'my saved query')
        } else {
          // the named token collapses on normalized equality with a saved filter of the list: the draft '(os==linux)' reads sf-1
          const token = q<HTMLElement>('[data-testid="filter-dialog"] [data-testid="filter-named-token"]')
          expect(token, 'the nested bar shows the saved filter as a named token').toBeTruthy()
          token!.click()
          await settle(200)
          await openRename('[data-testid="filter-dialog"] [data-testid="filter-named-card"]')
        }
        const root = q<HTMLElement>(`[data-testid="filter-dialog"] ${kind === 'save' ? '[data-testid="filter-save-popover"]' : '[data-testid="filter-named-card"]'}`)!
        expect(root, 'the panel stands in flow inside the dialog').toBeTruthy()
        for (const el of within(root)) imeEsc(el)
        await settle(320)
        expect(q('[data-testid="filter-dialog"]'), 'the dialog stands under the IME\'s key').toBeTruthy()
        expect(q(`[data-testid="filter-dialog"] ${kind === 'save' ? '[data-testid="filter-save-popover"]' : '[data-testid="filter-named-card"]'}`), `the ${kind} panel stands inside it (a local handler restored reds here)`).toBeTruthy()
        expect(q<HTMLInputElement>(kind === 'save' ? '[data-testid="filter-save-name"]' : '[data-testid="filter-named-rename"]')?.value, 'its typed value kept').toBe(kind === 'save' ? 'my saved query' : 'my rename')
      })
    }

    it('the bar\'s text entries stand an isComposing Escape too: the input\'s blur (no panel: the focus and the overlay stay), the value edit\'s cancel (the edit and its value stay), the text-mode clear (the filter stays); a REAL key still takes each road (RED on the tip: all three fired)', async () => {
      // the blur
      const w = await mountCard('title == pkm')
      const input = w.get('[data-testid="filter-input"]').element as HTMLInputElement
      input.focus()
      await w.get('[data-testid="tor-filter-bar"]').trigger('focusin')
      expect(w.get('[data-testid="tor-filter-bar"]').classes(), 'the overlay is editing').toContain('editing')
      imeEsc(input)
      await settle(320)
      expect.soft(document.activeElement, 'the bar input keeps focus under the IME\'s key (the blur\'s guard dropped reds here)').toBe(input)
      expect.soft(w.get('[data-testid="tor-filter-bar"]').classes(), 'the overlay stands').toContain('editing')
      // the value edit's cancel
      await w.get('.tok-editbtn').trigger('click')
      await settle(60)
      await typeInto('[data-testid="filter-value-edit"]', 'pro')
      const edit = q<HTMLInputElement>('[data-testid="filter-value-edit"]')!
      imeEsc(edit)
      await settle(320)
      expect.soft(q<HTMLInputElement>('[data-testid="filter-value-edit"]')?.value, 'the value edit stands with its value (its guard dropped reds here)').toBe('pro')
      // the real roads (tip-green): Escape cancels the edit; Escape on the focused input blurs and collapses
      q('[data-testid="filter-value-edit"]')?.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }))
      await settle(320)
      expect(q('[data-testid="filter-value-edit"]'), 'a REAL Escape cancels the edit').toBeNull()
      const input2 = w.get('[data-testid="filter-input"]').element as HTMLInputElement
      input2.focus()
      await w.get('[data-testid="tor-filter-bar"]').trigger('focusin')
      esc(input2)
      await settle(400)
      expect.soft(document.activeElement, 'a REAL Escape on the input blurs it (the spec\'d road)').not.toBe(input2)
      expect.soft(w.get('[data-testid="tor-filter-bar"]').classes(), 'and collapses the overlay').not.toContain('editing')
      // the text mode
      const w2 = await mountCard('Elara', { mode: 'text' })
      const tinp = w2.get('[data-testid="tor-filter-input"]').element as HTMLInputElement
      imeEsc(tinp)
      await flushPromises()
      expect.soft(w2.emitted('update:filter') ?? [], 'the text-mode filter stands under the IME\'s key (the clear\'s guard dropped reds here)').toEqual([])
      esc(tinp)
      await flushPromises()
      expect(w2.emitted('update:filter'), 'a REAL Escape clears it (the standing cell\'s road)').toEqual([['']])
    })

    it('the eleventh site: with a panel open, an isComposing Escape dispatched on the BAR INPUT closes no panel (RED on the tip: the input\'s first branch closed it by its own hand)', async () => {
      const w = await mountCard('verdict==failed')
      await openKind(w, 'save')
      expect(q('[data-testid="filter-save-popover"]'), 'the save form is up').toBeTruthy()
      const input = w.get('[data-testid="filter-input"]').element as HTMLInputElement
      input.focus()
      imeEsc(input)
      const after = await stands('save', 'the save form')
      expect(after, 'the save form stands under the IME\'s key').toBeTruthy()
      expect(layerCount(), 'its layer stands').toBe(1)
    })
  })

  it('PIN 7 (task 0.2\'s unit guard): the bar input\'s blur stands down under a CONSUMED key: the save form\'s popover open, the input focused, a REAL Escape dispatched on it: the stack consumes the key and closes the popover, and the input KEEPS focus (GREEN on the tip, where the first branch stood and the blur sat in its else; RED with the first branch struck and the blur left bare: the round-3 review\'s measure; green behind both guards)', async () => {
    const w = await mountCard('verdict==failed')
    await openKind(w, 'save')
    expect(q('[data-testid="filter-save-popover"]'), 'the save form is up').toBeTruthy()
    const input = w.get('[data-testid="filter-input"]').element as HTMLInputElement
    input.focus()
    expect(document.activeElement, 'the input holds focus').toBe(input)
    const ev = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true })
    input.dispatchEvent(ev)
    expect(ev.defaultPrevented, 'the stack consumed the key (its mark is the contract with every bubbling handler)').toBe(true)
    await settle(320)
    expect(q('[data-testid="filter-save-popover"]'), 'the popover closed through the stack').toBeNull()
    expect(layerCount(), 'no layer left').toBe(0)
    expect.soft(document.activeElement, 'the input keeps focus: the blur stood down under the consumed key (the blur behind isComposing alone reds here: the focus fell to the body)').toBe(input)
    expect.soft(w.get('[data-testid="tor-filter-bar"]').classes(), 'the editing overlay stands').toContain('editing')
  })

  describe('PIN 8 and 9: the expand dialog DECLARES its dirty state (the house\'s dirty law reaches it)', () => {
    const dialogDirty = (w: Awaited<ReturnType<typeof mountFilter>>): boolean | undefined => {
      const dlg = w.findComponent(TorDialog)
      expect(dlg.exists(), 'the expand dialog is mounted').toBe(true)
      const predicate = dlg.props('dirty')
      return predicate?.()
    }
    const openDialog = async (w: Awaited<ReturnType<typeof mountFilter>>) => {
      await w.get('[data-testid="filter-expand"]').trigger('click')
      await settle(200)
      expect(q('[data-testid="filter-dialog"]'), 'the expand dialog is up').toBeTruthy()
    }
    const ask = () => q('[data-testid="tor-dialog-ask"]')

    it('CLEAN, the dialog reads dirty false, and its first REAL Escape closes it (tip-green: the guard)', async () => {
      const w = await mountCard('verdict==failed')
      await openDialog(w)
      expect(dialogDirty(w), 'a fresh dialog holds no unsaved input').toBe(false)
      // the key dispatched on the dialog's own panel (a real key bubbles from wherever the focus rests to the stack's listener)
      esc(q('[data-testid="filter-dialog"]')!)
      await settle(400)
      expect(q('[data-testid="filter-dialog"]'), 'the clean dialog closed on its first Escape').toBeNull()
      expect(ask(), 'no ask showed').toBeNull()
    })

    it('the draft DRIFTED from the applied filter (a chip typed into the nested bar): dirty true; the first Escape shows the inline ask and closes nothing; the label names what is lost; the draft typed back to the applied filter reads false again (RED on the tip: never true)', async () => {
      const w = await mountCard('verdict==failed')
      await openDialog(w)
      const nested = q<HTMLInputElement>('[data-testid="filter-dialog"] [data-testid="filter-input"]')!
      nested.focus()
      await doc().get('[data-testid="filter-dialog"] [data-testid="filter-input"]').setValue('env == prod')
      await doc().get('[data-testid="filter-dialog"] [data-testid="filter-input"]').trigger('keydown', { key: 'Enter' })
      await flushPromises()
      expect(dialogDirty(w), 'the draft drifted: dirty (the predicate never true reds here)').toBe(true)
      // the ask on the first REAL Escape
      esc(q('[data-testid="filter-dialog"]')!)
      await settle(200)
      expect(ask(), 'the dirty dialog\'s first Escape shows the inline ask').toBeTruthy()
      expect(q('[data-testid="filter-dialog"]'), 'and closes nothing: the dialog stays').toBeTruthy()
      expect(ask()?.getAttribute('aria-label'), 'the ask names what is lost').toMatch(/unsaved filter/i)
      // the draft back to the applied filter: clean again (NORMALIZED: the chip that drifted it removed by the keyboard's own road)
      const chip = Array.from(q('[data-testid="filter-dialog"]')!.querySelectorAll<HTMLElement>('.tok.field')).find((el) => el.textContent?.includes('env'))
      expect(chip, 'the drifted chip is on the nested bar (a fact)').toBeTruthy()
      chip!.focus()
      chip!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Backspace', bubbles: true, cancelable: true }))
      await flushPromises()
      expect(dialogDirty(w), 'the draft back to the applied filter: clean again (read after the chip left)').toBe(false)
    })

    it('the save form\'s NAME typed inside the dialog: dirty true (RED on the tip: the predicate blind to the name reds here); the name cleared reads false', async () => {
      const w = await mountCard('verdict==failed')
      await openDialog(w)
      const verb = q<HTMLElement>('[data-testid="filter-dialog"] [data-testid="filter-save"]')
      expect(verb, 'the nested bar\'s save verb').toBeTruthy()
      verb!.click()
      await settle(200)
      expect(q('[data-testid="filter-dialog"] [data-testid="filter-save-name"]'), 'the save form stands in flow').toBeTruthy()
      expect(dialogDirty(w), 'the form open with no name typed: clean').toBe(false)
      await typeInto('[data-testid="filter-dialog"] [data-testid="filter-save-name"]', 'my saved query')
      expect(dialogDirty(w), 'a name typed: dirty').toBe(true)
      await doc().get('[data-testid="filter-dialog"] [data-testid="filter-save-name"]').setValue('')
      await flushPromises()
      expect(dialogDirty(w), 'the name cleared: clean again').toBe(false)
    })

    it('the named card\'s RENAME typed inside the dialog over a clean draft: dirty true (RED on the tip: the predicate blind to the typed rename reds here)', async () => {
      const list = holdList()
      const w = await mountCard('verdict==failed')
      list.resolve({ data: [{ id: 'sf-v', projectId: 'p1', name: 'Verdict failed', filter: 'verdict==failed', favorite: true, scope: 'personal', createdAt: 1, updatedAt: 1 }] })
      await openDialog(w)
      await settle(200)
      const token = q<HTMLElement>('[data-testid="filter-dialog"] [data-testid="filter-named-token"]')
      expect(token, 'the nested bar shows the saved filter as a named token').toBeTruthy()
      token!.click()
      await settle(200)
      expect(dialogDirty(w), 'the card open, nothing typed: clean').toBe(false)
      await openRename('[data-testid="filter-dialog"] [data-testid="filter-named-card"]')
      expect(dialogDirty(w), 'a rename typed: dirty').toBe(true)
    })
  })

  describe('PIN 19 and 21: the group scope waits for its chooser (the option disabled with its reason, both surfaces reading the one list)', () => {
    const REASON = 'Needs an owning group, which this form cannot choose yet'
    const segOf = (rootSel: string) => Array.from(q<HTMLElement>(rootSel)!.querySelectorAll<HTMLButtonElement>('.pop-segbtn')).map((b) => ({ value: b.textContent?.trim(), disabled: b.disabled, title: b.getAttribute('title') }))
    const GROUP: SavedFilter = { id: 'sf-g', projectId: 'p1', name: 'Team linux', filter: 'os==linux', favorite: true, scope: 'group', createdAt: 1, updatedAt: 1 }

    it('the save form: `group` is disabled with its reason as its title; `personal` and `project` unchanged (RED on the tip: enabled, no reason)', async () => {
      const w = await mountCard('verdict==failed')
      await openKind(w, 'save')
      const seg = segOf('[data-testid="filter-save-popover"]')
      expect(seg.map((s) => s.value), 'the three scopes (facts)').toEqual(['personal', 'group', 'project'])
      expect(seg[1]!.disabled, 'group is disabled (`disabled: false` restored reds here)').toBe(true)
      expect(seg[1]!.title, 'its reason rides the title, the house\'s own pattern').toBe(REASON)
      expect(seg[0], 'personal unchanged: enabled, no reason').toEqual({ value: 'personal', disabled: false, title: null })
      expect(seg[2]!.value, 'project unchanged').toBe('project')
      expect(seg[2]!.title, 'project keeps its own reason or none by the maintainer law').not.toBe(REASON)
    })

    it('the named card: the same list; the group button disabled with its reason; the card\'s scope buttons read the one list (RED on the tip)', async () => {
      const w = await mountFor('named')
      await openKind(w, 'named')
      const seg = segOf('[data-testid="filter-named-card"]')
      expect(seg[1]!.disabled, 'group is disabled').toBe(true)
      expect(seg[1]!.title, 'its reason').toBe(REASON)
      expect(seg[0], 'personal unchanged').toEqual({ value: 'personal', disabled: false, title: null })
    })

    it('PIN 21 (guard, tip-green): an existing group-scoped filter\'s card reads its scope words, and its PUT to personal carries the scope (the disabled option is no wall: the card moves to either enabled scope)', async () => {
      // the saved list answers the group-scoped filter AT ONCE (the collapse reads the list as it lands)
      const base = apiMock.getMockImplementation()!
      apiMock.mockImplementation((path: string, opts?: { params?: { q?: string } }) => (path.endsWith('/filters') ? Promise.resolve({ data: [GROUP] }) : base(path, opts)))
      const w = await mountCard('(os==linux)', { saved: GROUP.id })
      await openKind(w, 'named')
      expect(q('[data-testid="filter-named-card"] .named-scope')?.textContent?.trim(), 'the card reads its scope words').toBe('group filter')
      const personal = segOf('[data-testid="filter-named-card"]').find((s) => s.value === 'personal')!
      expect(personal.disabled, 'personal is enabled on the card').toBe(false)
      ;(Array.from(q('[data-testid="filter-named-card"]')!.querySelectorAll<HTMLButtonElement>('.pop-segbtn')).find((b) => b.textContent?.trim() === 'personal')!).click()
      await flushPromises()
      const put = apiMock.mock.calls.find(([p, o]) => (o as { method?: string } | undefined)?.method === 'PUT' && String(p).endsWith(`/filters/${GROUP.id}`))
      expect(put, 'the card\'s PUT went to the wire').toBeTruthy()
      expect((put![1] as { body?: unknown }).body, 'and carries the scope').toEqual({ scope: 'personal' })
    })
  })
})

// ── THE FIX ROUND (the code review's F1, measured on the landing): THE VALUE EDIT's CANCEL UNDER A DIRTY DIALOG's ASK.
// The expand dialog DIRTY (a chip typed into the nested bar), a TEXT chip's value edit open with a value typed, a REAL
// Escape: the stack's capture listener consumes the key (the ask shows), and the SAME key cancelled the edit by its own
// hand (the handler stood behind `isComposing` alone) and pulled the focus to the bar's input: the typed value lost,
// the focus off Keep editing. THE FIX: the binding drops `.prevent` (the modifier marks the key BEFORE the handler
// reads it, so a guard on `defaultPrevented` behind it would never fire) and the handler reads the stack's two marks
// first, then preventDefault, then the cancel. Under the ask the edit's blur road (Enter/blur commit) carries the
// typed value into the draft the ask guards. The twin in `TorFilterLane.vue` (a bracket group's lane, rendered in the
// dialog's nested bar too: the same class) takes the same two tokens.
describe('the fix round: the value edit\'s cancel stands down under a dirty dialog\'s ask (the code review\'s F1)', () => {
  const mounted: Awaited<ReturnType<typeof mountFilter>>[] = []
  const q = <T extends Element>(sel: string): T | null => document.querySelector<T>(sel)
  const DLG = '[data-testid="filter-dialog"]'
  beforeEach(() => {
    for (const l of [...openLayers()]) popLayer(l)
  })
  afterEach(() => {
    while (mounted.length) mounted.pop()!.unmount()
  })
  const sleep = (ms: number) => new Promise<void>((r) => setTimeout(r, ms))
  async function settle(ms = 320) {
    await flushPromises()
    await sleep(ms)
    await flushPromises()
  }
  async function mountCard(filter = '', props: Record<string, unknown> = {}) {
    const w = await mountFilter(filter, props)
    mounted.push(w)
    return w
  }
  /** the dialog open, its draft DRIFTED by a chip typed into the nested bar (the save form's road to dirty, without a panel) */
  async function dirtyDialog(filter: string) {
    const w = await mountCard(filter)
    await w.get('[data-testid="filter-expand"]').trigger('click')
    await settle(250)
    const nested = doc().get(`${DLG} [data-testid="filter-input"]`)
    await nested.setValue('env == prod')
    await nested.trigger('keydown', { key: 'Enter' })
    await flushPromises()
    expect(q(DLG), 'the expand dialog is up').toBeTruthy()
    return w
  }
  const chipTexts = () => Array.from(q(DLG)!.querySelectorAll<HTMLElement>('.tok.value .tok-text')).map((el) => el.textContent?.trim() ?? '')
  const state = () => ({
    ask: !!q(`${DLG} [data-testid="tor-dialog-ask"]`),
    dialog: !!q(DLG),
    edit: q<HTMLInputElement>(`${DLG} [data-testid="filter-value-edit"]`)?.value ?? null,
    chips: chipTexts(),
    focus: document.activeElement?.hasAttribute('data-ask-keep') ? 'keep' : (document.activeElement?.getAttribute('data-testid') ?? document.activeElement?.tagName.toLowerCase()),
  })

  it('F1: a REAL Escape on the typed value edit under the ask: the ask shows, the dialog stands, the typed value KEPT (the edit\'s blur road commits it into the draft), focus on Keep editing; Keep editing keeps the ask off, the dialog and the chip (RED on the landing: the edit cancelled, the value lost, the focus off Keep editing)', async () => {
    const w = await dirtyDialog('title == pkm')
    const verb = q<HTMLElement>(`${DLG} .tok-editbtn`)
    expect(verb, 'the title chip\'s value verb').toBeTruthy()
    verb!.click()
    await settle(60)
    const edit = q<HTMLInputElement>(`${DLG} [data-testid="filter-value-edit"]`)
    expect(edit, 'the value edit is open').toBeTruthy()
    expect(document.activeElement, 'the edit holds focus').toBe(edit)
    await doc().get(`${DLG} [data-testid="filter-value-edit"]`).setValue('pkm2')
    await flushPromises()
    const ev = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true })
    edit!.dispatchEvent(ev)
    expect(ev.defaultPrevented, 'the stack consumed the key (the ask is its consumption)').toBe(true)
    await settle(250)
    let s = state()
    console.log(`F1: after the REAL Escape: ${JSON.stringify(s)}`)
    expect.soft(s.ask, 'the ask shows').toBe(true)
    expect.soft(s.dialog, 'the dialog stands').toBe(true)
    expect.soft(s.chips.some((t) => t === 'pkm2'), `the typed value KEPT in the draft (the chip carries it: ${JSON.stringify(s.chips)})`).toBe(true)
    expect.soft(s.focus, 'focus on Keep editing (the cancel\'s own focus pull is gone)').toBe('keep')
    await doc().get(`${DLG} [data-ask-keep]`).trigger('click')
    await settle(250)
    s = state()
    console.log(`F1: after Keep editing: ${JSON.stringify(s)}`)
    expect.soft(s.ask, 'the ask gone').toBe(false)
    expect.soft(s.dialog, 'the dialog kept').toBe(true)
    expect.soft(s.chips.some((t) => t === 'pkm2'), 'and the chip with its typed value kept').toBe(true)
    void w
  })

  it('F1, the twin (TorFilterLane): a bracket group\'s lane value edit under the ask alike (RED on the landing)', async () => {
    await dirtyDialog('(title == pkm, env == prod)')
    expect(q(`${DLG} .grp-bracket`), 'a bracket group renders its lane in the dialog\'s bar (a fact)').toBeTruthy()
    const verbs = Array.from(q(DLG)!.querySelectorAll<HTMLElement>('.tok-editbtn'))
    expect(verbs.length, 'the lane\'s value verbs').toBeGreaterThan(0)
    verbs[0]!.click()
    await settle(60)
    const edit = q<HTMLInputElement>(`${DLG} [data-testid="filter-value-edit"]`)
    expect(edit, 'the lane\'s value edit is open').toBeTruthy()
    await doc().get(`${DLG} [data-testid="filter-value-edit"]`).setValue('pkm2')
    await flushPromises()
    const ev = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true })
    edit!.dispatchEvent(ev)
    expect(ev.defaultPrevented, 'the stack consumed the key').toBe(true)
    await settle(250)
    const s = state()
    console.log(`F1 (the lane): after the REAL Escape: ${JSON.stringify(s)}`)
    expect.soft(s.ask, 'the ask shows').toBe(true)
    expect.soft(s.dialog, 'the dialog stands').toBe(true)
    expect.soft(s.chips.some((t) => t === 'pkm2'), `the typed value KEPT (the lane's chip carries it: ${JSON.stringify(s.chips)})`).toBe(true)
    expect.soft(s.focus, 'focus on Keep editing').toBe('keep')
  })
})

describe('TorFilter inline cancel guards (fix-inline-cancels-composition-guard, P13)', () => {
  const mounted: Awaited<ReturnType<typeof mountFilter>>[] = []
  beforeEach(() => {
    for (const l of [...openLayers()]) popLayer(l)
  })
  afterEach(() => {
    while (mounted.length) mounted.pop()!.unmount()
    for (const l of [...openLayers()]) popLayer(l)
  })

  it('P13(a): onInputKeydown blurs on real unconsumed Escape AND sets defaultPrevented: true, while standing down on isComposing and defaultPrevented', async () => {
    const w = await mountFilter('title == pkm')
    mounted.push(w)
    const input = w.get('[data-testid="filter-input"]').element as HTMLInputElement
    input.focus()
    expect(document.activeElement).toBe(input)

    // guard: isComposing stands down and leaves event unprevented
    const imeEv = new KeyboardEvent('keydown', { key: 'Escape', isComposing: true, bubbles: true, cancelable: true })
    input.dispatchEvent(imeEv)
    await flushPromises()
    expect.soft(imeEv.defaultPrevented, 'isComposing Escape stays unprevented').toBe(false)
    expect.soft(document.activeElement, 'isComposing Escape keeps focus on bar input').toBe(input)

    // guard: already defaultPrevented stands down
    const consumedEv = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true })
    consumedEv.preventDefault()
    input.dispatchEvent(consumedEv)
    await flushPromises()
    expect.soft(document.activeElement, 'defaultPrevented Escape keeps focus on bar input').toBe(input)

    // RED on tip: real unconsumed Escape blurs AND sets defaultPrevented: true
    const realEv = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true })
    input.dispatchEvent(realEv)
    await flushPromises()
    expect(realEv.defaultPrevented, 'real unconsumed Escape on bar input marks defaultPrevented').toBe(true)
    expect(document.activeElement, 'real unconsumed Escape blurs bar input').not.toBe(input)
  })

  it('P13(b): onTextKeydown ignores isComposing and defaultPrevented, clears non-empty filter with defaultPrevented: true, and leaves empty filter unprevented per the filter law', async () => {
    const w = await mountFilter('Elara', { mode: 'text' })
    mounted.push(w)
    const input = w.get('[data-testid="tor-filter-input"]').element as HTMLInputElement

    // guard: isComposing emits nothing and leaves event unprevented
    const imeEv = new KeyboardEvent('keydown', { key: 'Escape', isComposing: true, bubbles: true, cancelable: true })
    input.dispatchEvent(imeEv)
    await flushPromises()
    expect.soft(imeEv.defaultPrevented, 'isComposing Escape stays unprevented').toBe(false)
    expect.soft(w.emitted('update:filter') ?? [], 'isComposing Escape emits nothing').toEqual([])

    // RED on tip: already defaultPrevented emits nothing
    const consumedEv = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true })
    consumedEv.preventDefault()
    input.dispatchEvent(consumedEv)
    await flushPromises()
    expect.soft(w.emitted('update:filter') ?? [], 'defaultPrevented Escape emits nothing').toEqual([])

    // RED on tip: non-empty real unconsumed Escape emits '' AND marks defaultPrevented
    const realEv = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true })
    input.dispatchEvent(realEv)
    await flushPromises()
    expect.soft(realEv.defaultPrevented, 'non-empty real Escape marks defaultPrevented').toBe(true)
    expect.soft(w.emitted('update:filter') ?? [], 'non-empty real Escape clears filter once').toEqual([['']])

    // guard (the filter law): empty text-mode filter passes Escape unprevented
    const wEmpty = await mountFilter('', { mode: 'text' })
    mounted.push(wEmpty)
    const emptyInput = wEmpty.get('[data-testid="tor-filter-input"]').element as HTMLInputElement
    const emptyEv = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true })
    emptyInput.dispatchEvent(emptyEv)
    await flushPromises()
    expect(emptyEv.defaultPrevented, 'empty text-mode filter leaves Escape unprevented per the filter law').toBe(false)
    expect(wEmpty.emitted('update:filter') ?? [], 'empty text-mode filter emits nothing').toEqual([])
  })

  it('P15 (fix-product-follow-ups-batch-3, item 4): TorFilter (onInputKeydown, filter-value-edit, filter-save-name, filter-named-rename) & TorFilterLane (filter-value-edit) ignore isComposing, keyCode 229, and defaultPrevented Enter; real Enter commits and marks defaultPrevented', async () => {
    const dispatchGuardedEnters = async (el: HTMLInputElement, label: string) => {
      const imeEv = new KeyboardEvent('keydown', { key: 'Enter', isComposing: true, bubbles: true, cancelable: true })
      el.dispatchEvent(imeEv)
      await flushPromises()
      expect.soft(imeEv.defaultPrevented, `${label}: isComposing Enter stays unprevented`).toBe(false)

      const wkEv = new KeyboardEvent('keydown', { key: 'Enter', isComposing: false, bubbles: true, cancelable: true })
      Object.defineProperty(wkEv, 'keyCode', { value: 229 })
      el.dispatchEvent(wkEv)
      await flushPromises()
      expect.soft(wkEv.defaultPrevented, `${label}: keyCode 229 Enter stays unprevented`).toBe(false)

      const consumedEv = new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true })
      consumedEv.preventDefault()
      el.dispatchEvent(consumedEv)
      await flushPromises()
    }

    // 1. TorFilter raw input (onInputKeydown)
    {
      const w = await mountFilter('')
      mounted.push(w)
      const inp = w.get('[data-testid="filter-input"]')
      await inp.setValue('title == pkm')
      await dispatchGuardedEnters(inp.element as HTMLInputElement, 'TorFilter.onInputKeydown')
      expect.soft(w.emitted('update:filter') ?? [], 'onInputKeydown: 0 emits under guarded Enters').toEqual([])

      const realEv = new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true })
      inp.element.dispatchEvent(realEv)
      await flushPromises()
      expect(realEv.defaultPrevented, 'onInputKeydown: real Enter marks defaultPrevented').toBe(true)
      expect((w.emitted('update:filter') ?? []).length, 'onInputKeydown: real Enter commits').toBeGreaterThan(0)
    }

    // 2. TorFilter chip value edit (filter-value-edit)
    {
      const w = await mountFilter('title == pkm')
      mounted.push(w)
      await w.get('.tok-editbtn').trigger('click')
      await flushPromises()
      const edit = w.get('[data-testid="filter-value-edit"]')
      await edit.setValue('pkm2')
      await dispatchGuardedEnters(edit.element as HTMLInputElement, 'TorFilter.valueEdit')
      expect.soft(w.find('[data-testid="filter-value-edit"]').exists(), 'TorFilter.valueEdit stays open under guarded Enters').toBe(true)

      const realEv = new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true })
      edit.element.dispatchEvent(realEv)
      await flushPromises()
      expect(realEv.defaultPrevented, 'TorFilter.valueEdit: real Enter marks defaultPrevented').toBe(true)
      expect(w.find('[data-testid="filter-value-edit"]').exists(), 'TorFilter.valueEdit closes on real Enter').toBe(false)
    }

    // 3. TorFilter save-filter name (filter-save-name)
    {
      const w = await mountFilter('os==linux')
      mounted.push(w)
      await w.get('[data-testid="filter-save"]').trigger('click')
      await flushPromises()
      const saveInp = doc().get('[data-testid="filter-save-name"]')
      await saveInp.setValue('ImeSaved')
      apiMock.mockClear()
      await dispatchGuardedEnters(saveInp.element as HTMLInputElement, 'TorFilter.saveName')
      const postsAfterGuarded = apiMock.mock.calls.filter((c) => c[1]?.method === 'POST' && String(c[0]).endsWith('/filters'))
      expect.soft(postsAfterGuarded, 'saveName: 0 POSTs under guarded Enters').toHaveLength(0)

      const realEv = new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true })
      saveInp.element.dispatchEvent(realEv)
      await flushPromises()
      expect(realEv.defaultPrevented, 'saveName: real Enter marks defaultPrevented').toBe(true)
      const postsAfterReal = apiMock.mock.calls.filter((c) => c[1]?.method === 'POST' && String(c[0]).endsWith('/filters'))
      expect(postsAfterReal, 'saveName: real Enter posts once').toHaveLength(1)
    }

    // 4. TorFilter named-filter rename (filter-named-rename)
    {
      const w = await mountFilter('os==linux', { saved: 'sf-1' })
      mounted.push(w)
      await w.get('[data-testid="filter-named-token"]').trigger('click')
      await flushPromises()
      const renameBtn = Array.from(document.querySelectorAll<HTMLButtonElement>('.torf-pop.named button')).find(
        (b) => b.textContent?.trim() === 'Rename',
      )!
      expect(renameBtn, 'named card Rename button').toBeTruthy()
      renameBtn.click()
      await flushPromises()
      const renInp = doc().get('[data-testid="filter-named-rename"]')
      await renInp.setValue('Linux-renamed')
      apiMock.mockClear()
      await dispatchGuardedEnters(renInp.element as HTMLInputElement, 'TorFilter.namedRename')
      const putsAfterGuarded = apiMock.mock.calls.filter((c) => c[1]?.method === 'PUT')
      expect.soft(putsAfterGuarded, 'namedRename: 0 PUTs under guarded Enters').toHaveLength(0)

      const realEv = new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true })
      renInp.element.dispatchEvent(realEv)
      await flushPromises()
      expect(realEv.defaultPrevented, 'namedRename: real Enter marks defaultPrevented').toBe(true)
      const putsAfterReal = apiMock.mock.calls.filter((c) => c[1]?.method === 'PUT')
      expect(putsAfterReal, 'namedRename: real Enter puts once').toHaveLength(1)
    }

    // 5. TorFilterLane chip value edit (inside bracket group)
    {
      const w = await mountFilter('(title == pkm, env == prod)', { layout: 'block' })
      mounted.push(w)
      expect(w.find('[data-testid="filter-group"]').exists(), 'bracket group mounts TorFilterLane').toBe(true)
      await w.get('[data-testid="filter-group"] .tok-editbtn').trigger('click')
      await flushPromises()
      const laneEdit = w.get('[data-testid="filter-group"] [data-testid="filter-value-edit"]')
      await laneEdit.setValue('pkm3')
      await dispatchGuardedEnters(laneEdit.element as HTMLInputElement, 'TorFilterLane.valueEdit')
      expect.soft(w.find('[data-testid="filter-group"] [data-testid="filter-value-edit"]').exists(), 'TorFilterLane.valueEdit stays open under guarded Enters').toBe(true)

      const realEv = new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true })
      laneEdit.element.dispatchEvent(realEv)
      await flushPromises()
      expect(realEv.defaultPrevented, 'TorFilterLane.valueEdit: real Enter marks defaultPrevented').toBe(true)
      expect(w.find('[data-testid="filter-group"] [data-testid="filter-value-edit"]').exists(), 'TorFilterLane.valueEdit closes on real Enter').toBe(false)
    }
  })
})

describe('simplify-filter-field: the icons, the words, the ring, the landings', () => {
  const q = <T extends Element = HTMLElement>(sel: string) => document.querySelector<T>(sel)
  /** the dialog's exit (120 ms) and the landing that follows it */
  const afterExit = async () => {
    await new Promise((resolve) => setTimeout(resolve, 300))
    await flushPromises()
  }

  it('P12: Save and Expand are in the document only with an applied filter (blank text is none), and reserve no room otherwise', async () => {
    const w = await mountFilter('')
    for (const filter of ['', '   ']) {
      await w.setProps({ filter })
      expect(w.find('[data-testid="filter-save"]').exists(), `no Save for '${filter}'`).toBe(false)
      expect(w.find('[data-testid="filter-expand"]').exists(), `no Expand for '${filter}'`).toBe(false)
      expect(w.find('.torf-actions').exists(), `no reserved room for '${filter}'`).toBe(false)
    }
    // words typed and not yet applied are no filter
    await w.get('[data-testid="filter-input"]').setValue('verdict==failed')
    expect(w.find('[data-testid="filter-save"]').exists(), 'typed words alone').toBe(false)
    await w.setProps({ filter: 'verdict==failed' })
    expect(w.find('[data-testid="filter-save"]').exists(), 'Save with a filter').toBe(true)
    expect(w.find('[data-testid="filter-expand"]').exists(), 'Expand with a filter').toBe(true)
    expect(w.find('[data-testid="filter-help"]').exists(), 'no help verb in the bar').toBe(false)
  })

  it('P12: the bar nested in a dialog keeps Save under the same rule and never an Expand', async () => {
    const w = await mountFilter('', { embedded: true, pickersInline: true, layout: 'block' })
    expect(w.find('[data-testid="filter-save"]').exists()).toBe(false)
    await w.setProps({ filter: 'verdict==failed' })
    expect(w.find('[data-testid="filter-save"]').exists()).toBe(true)
    expect(w.find('[data-testid="filter-expand"]').exists()).toBe(false)
  })

  it('P12: the expand shortcut works on an empty field', async () => {
    const w = await mountFilter('')
    await w.get('[data-testid="filter-input"]').trigger('keydown', { key: 'F', ctrlKey: true, shiftKey: true })
    await flushPromises()
    expect(q('[data-testid="filter-dialog"]'), 'Ctrl+Shift+F opens the expand dialog').toBeTruthy()
  })

  it('P15: a filter emptied in the dialog takes its button along; focus lands on the input once the layer has left', async () => {
    const w = await mountFilter('verdict==failed')
    await w.setProps({ 'onUpdate:filter': (v: string) => void w.setProps({ filter: v }) })
    const expand = w.get('[data-testid="filter-expand"]').element as HTMLButtonElement
    expand.focus()
    await w.get('[data-testid="filter-expand"]').trigger('click')
    await flushPromises()
    const dialog = q('[data-testid="filter-dialog"]')!
    dialog.querySelector<HTMLButtonElement>('[aria-label="Remove value failed from verdict"]')!.click()
    await flushPromises()
    dialog.querySelector<HTMLButtonElement>('[data-testid="filter-dialog-apply"]')!.click()
    await flushPromises()
    await afterExit()
    expect(q('[data-testid="filter-dialog"]'), 'the dialog closed').toBeNull()
    expect(w.find('[data-testid="filter-expand"]').exists(), 'the opener is gone').toBe(false)
    expect((document.activeElement as HTMLElement | null)?.dataset.testid, 'focus on the input').toBe('filter-input')
  })

  it('P16: one accessible name at rest, focused, empty and filled; no placeholder beside a condition at rest', async () => {
    const w = await mountFilter('', { label: 'Search test cases', placeholder: 'Search: words, milestone:v1.2' })
    const input = () => w.get('[data-testid="filter-input"]')
    const names: (string | undefined)[] = [input().attributes('aria-label')]
    expect(input().attributes('placeholder')).toBe('Search: words, milestone:v1.2')
    await input().trigger('focusin')
    names.push(input().attributes('aria-label'))
    await w.setProps({ filter: 'verdict==failed' })
    names.push(input().attributes('aria-label'))
    const rest = await mountFilter('verdict==failed', { label: 'Search test cases', placeholder: 'Search: words, milestone:v1.2' })
    names.push(rest.get('[data-testid="filter-input"]').attributes('aria-label'))
    expect(rest.get('[data-testid="filter-input"]').attributes('placeholder') ?? '', 'no placeholder beside a condition at rest').toBe('')
    expect(names).toEqual(['Search test cases', 'Search test cases', 'Search test cases', 'Search test cases'])
  })

  it('P16: the name falls back to the placeholder, then to "Filter" and the noun', async () => {
    const withPlaceholder = await mountFilter('', { placeholder: 'Search defects' })
    expect(withPlaceholder.get('[data-testid="filter-input"]').attributes('aria-label')).toBe('Search defects')
    const bare = await mountFilter('')
    expect(bare.get('[data-testid="filter-input"]').attributes('aria-label')).toBe('Filter test runs')
  })

  it('P5: the field input wears the one-ring class, its exemption and forced-colours fallback live in base.css, never a focus rule in the component', async () => {
    const w = await mountFilter('')
    expect(w.get('[data-testid="filter-input"]').classes()).toContain('tor-ring-framed')
    const base = readFileSync(join(import.meta.dirname, '..', 'src', 'styles', 'base.css'), 'utf8')
    expect(base).toMatch(/\.tor-ring-framed:focus-visible[^{]*\{\s*outline:\s*none;\s*\}/)
    const forced = base.slice(base.indexOf('@media (forced-colors: active)'))
    expect(forced.slice(0, forced.indexOf('::selection'))).toMatch(/\.tor-ring-framed\.tor-ring-framed:focus-visible[^{]*\{\s*outline:\s*2px solid Highlight;/)
  })

  it('P13: "Filter syntax" stands in the foot of a page picker, lands the input, closes the picker and opens the help', async () => {
    const w = await mountFilter('')
    await openPicker(w)
    const verb = q<HTMLButtonElement>('[data-testid="filter-picker-help"]')!
    expect(verb?.textContent?.trim()).toBe('Filter syntax')
    verb.focus()
    verb.click()
    await flushPromises()
    await afterExit()
    expect(q('[data-testid="filter-popover"]'), 'the picker closed').toBeNull()
    const help = q('[data-testid="filter-help-dialog"]')!
    expect(help, 'the help dialog is open').toBeTruthy()
    // the dialog's opener is the input: its close returns there
    popLayer(openLayers()[openLayers().length - 1]!)
    await flushPromises()
    expect((document.activeElement as HTMLElement | null)?.dataset.testid).toBe('filter-input')
  })

  it('P13: no syntax verb in the value step, nor in the picker nested in a dialog', async () => {
    const w = await mountFilter('')
    await pickField(w, 'status', 'verdict')
    expect(q('[data-testid="filter-value-commit"]'), 'the value step is up').toBeTruthy()
    expect(q('[data-testid="filter-picker-help"]')).toBeNull()
    const nested = await mountFilter('', { embedded: true, pickersInline: true, layout: 'block' })
    await nested.get('[data-testid="filter-add"]').trigger('click')
    await flushPromises()
    expect(nested.find('[data-testid="filter-picker-search"]').exists(), 'the inline picker is up').toBe(true)
    expect(nested.find('[data-testid="filter-picker-help"]').exists()).toBe(false)
  })
})

describe('simplify-filter-field: the inline refusal line (P11)', () => {
  const REFUSAL = 'malformed filter: invalid value "nope" for field "status" (want one of new|known) near "nope" at position 1'
  const click = async (el: Element, detail: number) => {
    el.dispatchEvent(new MouseEvent('click', { bubbles: true, cancelable: true, detail }))
    await flushPromises()
  }
  const verb = (w: Awaited<ReturnType<typeof mountFilter>>, name: string) =>
    w.findAll('[data-testid="filter-error"] button').find((b) => b.text() === name)!

  it('reads the title and the server\'s reason by the lists\' words, with both verbs', async () => {
    const w = await mountFilter('status==nope', { context: 'defects', error: REFUSAL })
    const line = w.get('[data-testid="filter-error"]')
    expect(line.text().replace(/\s+/g, ' ')).toContain('This filter cannot be read. Invalid value "nope" for field "status" (want one of new|known) near "nope"')
    expect(line.text()).not.toContain('at position')
    expect(line.text()).not.toContain('malformed filter')
    expect(line.findAll('button').map((b) => b.text())).toEqual(['Edit filter', 'Clear filter'])
    expect(w.get('[data-testid="tor-filter"]').classes(), 'the line and the edited field stand in the flow').toContain('refused')
  })

  it('an error that is no filter refusal keeps its own words and carries no verbs', async () => {
    const w = await mountFilter('status==open', { context: 'defects', error: 'invalid filter' })
    const line = w.get('[data-testid="filter-error"]')
    expect(line.text().trim()).toBe('invalid filter')
    expect(line.findAll('button')).toHaveLength(0)
    expect(w.get('[data-testid="tor-filter"]').classes()).not.toContain('refused')
  })

  it('a press on either verb does not move focus', async () => {
    const w = await mountFilter('status==nope', { context: 'defects', error: REFUSAL })
    for (const name of ['Edit filter', 'Clear filter']) {
      const press = new Event('pointerdown', { bubbles: true, cancelable: true })
      verb(w, name).element.dispatchEvent(press)
      expect(press.defaultPrevented, `${name}: the press is kept from moving focus`).toBe(true)
    }
  })

  it('Edit focuses the input; Clear removes the filter and the annotation, and lands on the input by keyboard only', async () => {
    const w = await mountFilter('status==nope', { context: 'defects', error: REFUSAL, saved: 'sf-1' })
    await click(verb(w, 'Edit filter').element, 1)
    expect((document.activeElement as HTMLElement).dataset.testid).toBe('filter-input')
    expect(w.emitted('update:filter'), 'Edit changes nothing').toBeUndefined()
    ;(document.activeElement as HTMLElement).blur()

    // the mount drops the dead annotation by its own watch: count from here
    const annotations = w.emitted('update:saved')?.length ?? 0
    await click(verb(w, 'Clear filter').element, 1)
    expect(w.emitted('update:filter')).toEqual([['']])
    expect(w.emitted('update:saved')?.slice(annotations)).toEqual([['']])
    expect((document.activeElement as HTMLElement | null)?.dataset.testid, 'a pointer Clear focuses nothing').toBeUndefined()

    await click(verb(w, 'Clear filter').element, 0)
    expect((document.activeElement as HTMLElement).dataset.testid, 'a keyboard Clear lands on the input').toBe('filter-input')
  })
})

describe("fix-touch-floors-rest, lot 3: the condition's card removes (R6; the owner's ruling Q1: under a finger the crosses are not drawn, and removing takes two taps)", () => {
  const step = () => document.querySelector<HTMLElement>('[data-testid="filter-value-step"]')
  const verb = () => document.querySelector<HTMLElement>('[data-testid="filter-cond-remove"]')

  it("the condition's card offers Remove condition: one update:filter with the condition out, the card closed, the focus on the input", async () => {
    const w = await mountFilter('verdict==failed;branch==main')
    await w.findAll('.tok.field')[0]!.trigger('click')
    await flushPromises()
    expect(step(), 'the card is open').toBeTruthy()
    expect(verb()?.textContent?.trim(), 'the card draws the verb with its words').toBe('Remove condition')
    verb()!.click()
    await flushPromises()
    expect(w.emitted('update:filter'), 'one update: the condition out, the other kept whole').toEqual([['branch==main']])
    expect((document.activeElement as HTMLElement | null)?.dataset.testid, 'focus lands on the filter input').toBe('filter-input')
    // the card closes by the Back button's road: the engine fades, then its content goes
    await new Promise((r) => setTimeout(r, 400))
    await flushPromises()
    expect(step(), 'the card is closed').toBeNull()
    expect(w.emitted('update:filter')?.length, 'no second update').toBe(1)
    w.unmount()
  })

  it('the card of a condition inside a group removes it at its own address', async () => {
    const w = await mountFilter('verdict==failed;(branch==main,branch==dev)', { layout: 'block' })
    await w.get('[data-tok="0:1/0:0"]').trigger('click')
    await flushPromises()
    expect(step(), 'the inner condition opens its card').toBeTruthy()
    verb()!.click()
    await flushPromises()
    // the group's second chain alone is a bracket round one condition: the no-op law unwraps it
    expect(w.emitted('update:filter'), 'the inner condition out at its own address').toEqual([['verdict==failed;branch==dev']])
    w.unmount()
  })

  /** a value's checkbox in the open card, by its word */
  const box = (value: string) =>
    Array.from(step()?.querySelectorAll<HTMLInputElement>('input[type="checkbox"]') ?? []).find((i) => i.closest('label')?.textContent?.includes(value))

  it("unticking a condition's only value closes its card: the card never comes to name the next condition", async () => {
    // the expand dialog's bar: inline, its draft applied at once, no route to close the card
    const w = await mountFilter('verdict==failed;branch==main', { layout: 'block', pickersInline: true })
    await w.findAll('.tok.field')[0]!.trigger('click')
    await flushPromises()
    box('failed')!.click()
    await flushPromises()
    await w.setProps({ filter: 'branch==main' })
    await flushPromises()
    expect(verb(), 'no card, so no verb over the neighbour').toBeNull()
    expect(w.emitted('update:filter'), 'one update: the condition out').toEqual([['branch==main']])
    w.unmount()
  })

  it('a popover card still fading takes its taps and writes nothing more: the address names the next condition by then', async () => {
    // the board's Filter sheet: a popover card (it fades), a draft applied at once
    const w = await mountFilter('verdict==failed;branch==main', { layout: 'block' })
    await w.findAll('.tok.field')[0]!.trigger('click')
    await flushPromises()
    box('failed')!.click()
    await flushPromises()
    await w.setProps({ filter: 'branch==main' })
    expect(verb(), 'the card still stands, fading').toBeTruthy()
    expect(w.findAll('.tok.field').map((f) => f.attributes('aria-expanded')), 'the condition left is not the open one').toEqual(['false'])
    document.querySelector<HTMLInputElement>('[data-testid="filter-no-value"]')!.click()
    verb()!.click()
    await flushPromises()
    expect(w.emitted('update:filter'), 'the neighbour is neither overwritten nor removed').toEqual([['branch==main']])
    w.unmount()
  })

  it("the picker's value step builds a new condition and offers no such verb", async () => {
    const w = await mountFilter('verdict==failed')
    await pickField(w, 'status', 'verdict')
    expect(step(), "the picker's value step is up").toBeTruthy()
    expect(verb(), 'no Remove condition in the picker').toBeNull()
    w.unmount()
  })

  it('a chip wears the band class and the lane keeps its own: tor-hit on the names, the values, the connectors, the +N pill and the grips; never a ::before of its own (touchFloors.spec.ts reads the rest)', () => {
    const SFC = readFileSync(join(import.meta.dirname, '../src/components/filter/TorFilter.vue'), 'utf-8')
    const LANE = readFileSync(join(import.meta.dirname, '../src/components/filter/TorFilterLane.vue'), 'utf-8')
    for (const [name, css] of [['TorFilter', SFC], ['TorFilterLane', LANE]] as const) {
      for (const cls of ['tok field tor-hit', 'tok-editbtn tor-ring-inset tor-hit', 'tok-grip tor-hit']) {
        expect(css, `${name}: ${cls} wears the band`).toContain(`class="${cls}"`)
      }
      // the crosses inside a condition's chips are not drawn under a finger: by the media blocks alone
      const blocks = [...css.matchAll(/@media \(pointer: coarse\) \{([\s\S]*?)\n\}/g)].map((m) => m[1] ?? '')
      const coarse = blocks.join('\n')
      expect(blocks.length, `${name}: its coarse block`).toBeGreaterThan(0)
      expect(coarse).toMatch(/\.tok\.value > \.tok-xbtn[^{]*\{[^}]*display:\s*none/)
      expect(coarse).toMatch(/\.torf-bar:not\(\.block\) \.tok-grip\s*\{[^}]*display:\s*none/)
      expect(coarse).toMatch(/\.torf-bar\.block \.tok-grip\s*\{[^}]*touch-action:\s*none[^}]*\}/)
      expect(coarse).toMatch(/\.torf-bar\.block \.tok-grip\s*\{[^}]*min-width:\s*44px/)
      // never outside it
      const fine = css.replace(/@media \(pointer: coarse\) \{[\s\S]*?\n\}/g, '')
      expect(fine, `${name}: no cross or grip is hidden on a fine pointer`).not.toMatch(/\.tok\.value > \.tok-xbtn[^{]*\{[^}]*display:\s*none/)
      expect(fine, `${name}: the grip is drawn in a block field on a fine pointer, by its hover`).not.toMatch(/\.tok-grip\s*\{[^}]*display:\s*none/)
    }
    for (const cls of ['tok named tor-hit', 'tok conn tor-hit', 'tok conn next tor-hit', 'tok more tor-hit', 'pop-segbtn tor-hit', 'pop-primary tor-hit', 'named-btn tor-hit primary', 'tok-xbtn grp-act tor-hit', 'tok-xbtn tor-hit', 'torf-clear tor-hit']) {
      expect(SFC, `${cls} wears the band`).toContain(`class="${cls}"`)
    }
  })
})

// fix-filter-card-and-chrome-rest item 1 (C1 to C4): the condition card follows its condition. A host that
// holds a draft (the expand dialog's own bar): the card stays up while the bar is edited beside it
describe('the condition card follows its condition (fix-filter-card-and-chrome-rest, R1 to R3)', () => {
  type Wrapper = Awaited<ReturnType<typeof mountFilter>>
  async function draftHost(filter: string) {
    const emitted: string[] = []
    const w: Wrapper = await mountFilter(filter, {
      layout: 'block',
      pickersInline: true,
      embedded: true,
      'onUpdate:filter': (v: string) => {
        emitted.push(v)
        void w.setProps({ filter: v })
      },
    })
    return { w, emitted }
  }
  const card = (w: Wrapper) => w.find('[data-testid="filter-popover"]')
  const fields = (w: Wrapper) => w.findAll('.tok.field')
  async function openCard(w: Wrapper, n: number) {
    await fields(w)[n]!.trigger('click')
    await flushPromises()
    expect(card(w).exists(), 'the card is open').toBe(true)
  }
  /** the opened chips, each by its place among the field names and the text of its condition */
  const expanded = (w: Wrapper) =>
    fields(w).flatMap((f, n) => (f.attributes('aria-expanded') === 'true' ? [`${n} ${f.element.parentElement!.textContent!.replace(/\s+/g, '')}`] : []))
  async function press(w: Wrapper, selector: string, init: Record<string, unknown> = {}) {
    await w.get(selector).trigger('click', init)
    await flushPromises()
  }
  const verb = (w: Wrapper) => press(w, '[data-testid="filter-cond-remove"]')
  const ticked = (w: Wrapper) =>
    card(w).findAll<HTMLInputElement>('.vstep-check input').filter((i) => i.element.checked)
      .map((i) => i.element.parentElement!.querySelector('.tor-mono')!.textContent!)
  async function addFree(w: Wrapper, value: string) {
    await card(w).get('[data-testid="filter-value-search"]').setValue(value)
    await card(w).get('[data-testid="filter-value-search"]').trigger('keydown', { key: 'Enter' })
    await flushPromises()
  }
  async function grip(w: Wrapper, text: string, key: string) {
    for (const k of [' ', key]) {
      await w.get(`[data-grip][data-rsql="${text}"]`).trigger('keydown', { key: k })
      await flushPromises()
    }
  }

  const THREE = 'verdict==failed,branch==main,branch==dev'

  it('C1 a connector: the verb takes the card\'s own condition, and the opened chip is that one', async () => {
    const { w, emitted } = await draftHost(THREE)
    await openCard(w, 1)
    await press(w, '[data-testid="filter-conn-0"]')
    expect(expanded(w)).toEqual(['1 branch=main'])
    await verb(w)
    expect(emitted.at(-1)).toBe('verdict==failed,branch==dev')
  })

  it('C1 a connector inside a group', async () => {
    const { w, emitted } = await draftHost('verdict==failed;(branch==main,branch==dev,branch==qa)')
    await openCard(w, 2)
    await press(w, '[data-testid="filter-group"] .tok.conn')
    expect(expanded(w)).toEqual(['2 branch=dev'])
    await verb(w)
    expect(emitted.at(-1)).not.toContain('branch==dev')
    expect(emitted.at(-1)).toContain('branch==qa')
  })

  it('C1 a grip\'s move', async () => {
    const { w, emitted } = await draftHost('verdict==failed;branch==main;branch==dev')
    await openCard(w, 1)
    await grip(w, 'branch==dev', 'ArrowLeft')
    expect(emitted.at(-1), 'the move').toBe('verdict==failed;branch==dev;branch==main')
    expect(expanded(w)).toEqual(['2 branch=main'])
    await verb(w)
    expect(emitted.at(-1)).toBe('verdict==failed;branch==dev')
  })

  it('C1 Ungroup of a group before it', async () => {
    const { w, emitted } = await draftHost('(verdict==failed,verdict==broken),branch==dev,os==linux')
    await openCard(w, 2)
    await press(w, '[data-testid="filter-ungroup"]')
    expect(expanded(w)).toEqual(['2 branch=dev'])
    await verb(w)
    expect(emitted.at(-1)).toBe('verdict==failed,verdict==broken,os==linux')
  })

  it('C1 another condition\'s cross', async () => {
    const { w, emitted } = await draftHost(THREE)
    await openCard(w, 1)
    await press(w, '[aria-label="Remove value failed from verdict"]')
    expect(expanded(w)).toEqual(['0 branch=main'])
    await verb(w)
    expect(emitted.at(-1)).toBe('branch==dev')
  })

  it('C1 Group of two others: the card follows', async () => {
    const { w, emitted } = await draftHost(THREE)
    await openCard(w, 2)
    await fields(w)[0]!.trigger('click', { shiftKey: true })
    await fields(w)[1]!.trigger('click', { shiftKey: true })
    await press(w, '[data-testid="filter-group-wrap"]')
    expect(emitted.at(-1), 'the group').toContain('(')
    expect(card(w).exists(), 'the card stays').toBe(true)
    expect(expanded(w)).toEqual(['2 branch=dev'])
    await verb(w)
    expect(emitted.at(-1)).not.toContain('branch==dev')
    expect(emitted.at(-1)).toContain('branch==main')
  })

  it('C1 after a write of its own that leaves the text as it was, the card still follows', async () => {
    const { w } = await draftHost('verdict==failed,branch=in=(main,dev),branch==qa')
    await openCard(w, 1)
    // "=" over two ticks is written as "in" again
    w.findComponent(TorFilterValueStep).vm.$emit('set-op', '==')
    await flushPromises()
    await press(w, '[data-testid="filter-conn-0"]')
    expect(card(w).exists(), 'the card stays').toBe(true)
    expect(expanded(w)).toEqual(['1 branchinmaindev'])
  })

  it('C2 of two equal conditions the card keeps its own, through an edit beside it and after the first is removed', async () => {
    const { w, emitted } = await draftHost('branch==main;verdict==failed,branch==main;os==linux')
    await openCard(w, 2)
    await press(w, '[data-testid="filter-conn-1"]')
    expect(expanded(w), 'found again by what it is, never by its text').toEqual(['2 branch=main'])
    await w.findAll('[aria-label="Remove value main from branch"]')[0]!.trigger('click')
    await flushPromises()
    expect(expanded(w)).toEqual(['1 branch=main'])
    await verb(w)
    expect(emitted.at(-1)).toBe('verdict==failed;os==linux')
  })

  it('C3 a value crossed out under its own card: the tick follows, and the next tick does not bring it back', async () => {
    const { w, emitted } = await draftHost('branch=in=(main,dev)')
    await openCard(w, 0)
    expect(ticked(w)).toEqual(['main', 'dev'])
    await press(w, '[aria-label="Remove value main from branch"]')
    expect(ticked(w)).toEqual(['dev'])
    await addFree(w, 'x')
    expect(emitted.at(-1)).toBe('branch=in=(dev,x)')
  })

  it('C3 a value edited in place under its own card', async () => {
    const { w, emitted } = await draftHost('branch==main')
    await openCard(w, 0)
    await press(w, '[aria-label="Edit value main of branch"]')
    const input = w.get('[data-testid="filter-value-edit"]')
    await input.setValue('qa')
    await input.trigger('keydown', { key: 'Enter' })
    await flushPromises()
    expect(ticked(w)).toEqual(['qa'])
    await addFree(w, 'x')
    expect(emitted.at(-1)).toBe('branch=in=(qa,x)')
  })

  it('C4 the condition removed by its own cross: the card closes and writes nothing more', async () => {
    const { w, emitted } = await draftHost(THREE)
    await openCard(w, 1)
    await press(w, '[aria-label="Remove value main from branch"]')
    expect(card(w).exists(), 'no card without its condition').toBe(false)
    expect(emitted).toEqual(['verdict==failed,branch==dev'])
  })

  it('C4 the condition removed by its group\'s cross', async () => {
    const { w, emitted } = await draftHost('(branch==main,branch==dev),os==linux,os==mac')
    await openCard(w, 0)
    await press(w, '[aria-label^="Remove group"]')
    expect(card(w).exists(), 'no card without its condition').toBe(false)
    expect(emitted).toEqual(['os==linux,os==mac'])
  })

  it('C4 the filter replaced by the host: the card closes and writes nothing', async () => {
    const { w, emitted } = await draftHost(THREE)
    await openCard(w, 1)
    await w.setProps({ filter: 'os==linux,os==mac' })
    await flushPromises()
    expect(card(w).exists(), 'no card without its condition').toBe(false)
    expect(emitted).toEqual([])
    expect(expanded(w)).toEqual([])
  })
})

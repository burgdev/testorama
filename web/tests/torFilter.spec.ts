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
 * - the quick chips: Linux + Windows join with or (the owner's case,
 *   same key set), a pressed chip removes itself, 6-cap + More popover;
 * - text mode: the 32px shell emits update:filter on input;
 * - the expand dialog edits a DRAFT (nothing emits until Apply).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import TorFilter from '@/components/filter/TorFilter.vue'
import TorFilterQuickChips from '@/components/filter/TorFilterQuickChips.vue'
import { filterContains, pickerGroups, joinConnector, filterKeySet, type FieldRegistries } from '@/lib/filterContexts'
import { highlightRsql } from '@/lib/rsql'
import type { SavedFilter } from '@/api/types'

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
  return w.get('[data-testid="filter-picker"]')
}

/** pick a field through the nav + click (the keyboard path is separate) */
async function pickField(w: Awaited<ReturnType<typeof mountFilter>>, nav: string, fieldKey: string) {
  await openPicker(w)
  await w.get(`[data-testid="filter-picker-nav-${nav}"]`).trigger('click')
  await w.get(`[data-testid="filter-picker-field-${fieldKey}"]`).trigger('click')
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
    if (path.endsWith('/filters')) return Promise.resolve({ data: SAVED })
    if (path.includes('/settings')) return Promise.resolve({ data: [] })
    return Promise.resolve({ data: {} })
  })
  // registries: the module caches per project; seed the cache through
  // the same loader the component uses
  vi.resetModules()
})

afterEach(() => {
  document.body.innerHTML = ''
})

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
    const rows = w.findAll('.vstep-check').filter((r) => r.text().includes('failed'))
    expect(rows.length).toBe(1)
    await rows[0]!.find('input').setValue(true)
    await w.get('[data-testid="filter-value-commit"]').trigger('click')
    const emitted = w.emitted('update:filter')
    expect(emitted).toBeTruthy()
    expect(emitted!.at(-1)).toEqual(['verdict==failed'])
  })

  it('multi-select promotes the operator to =in=', async () => {
    const w = await mountFilter()
    await pickField(w, 'status', 'verdict')
    await w.findAll('.vstep-check').find((r) => r.text().includes('failed'))!.find('input').setValue(true)
    await w.findAll('.vstep-check').find((r) => r.text().includes('broken'))!.find('input').setValue(true)
    await w.get('[data-testid="filter-value-commit"]').trigger('click')
    expect(w.emitted('update:filter')!.at(-1)).toEqual(['verdict=in=(failed,broken)'])
  })

  it('No value emits the empty predicate', async () => {
    const w = await mountFilter()
    await pickField(w, 'status', 'verdict')
    await w.get('[data-testid="filter-no-value"]').setValue(true)
    await w.get('[data-testid="filter-value-commit"]').trigger('click')
    expect(w.emitted('update:filter')!.at(-1)).toEqual(["verdict==''"])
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
    const savedRow = w.findAll('[data-testid="filter-picker-saved"] .tfp-row').find((r) => r.text().includes('Linux'))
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
    expect(w.emitted('update:saved')!.at(-1)).toEqual([''])
  })

  it('the save flow posts the query and annotates it', async () => {
    const w = await mountFilter('os==linux')
    await w.get('[data-testid="filter-save"]').trigger('click')
    await flushPromises()
    await w.get('[data-testid="filter-save-name"]').setValue('My linux')
    await w.get('[data-testid="filter-save-commit"]').trigger('click')
    await flushPromises()
    const post = apiMock.mock.calls.find((c) => c[1]?.method === 'POST' && String(c[0]).endsWith('/filters'))
    expect(post).toBeTruthy()
    expect(post![1].body).toMatchObject({ name: 'My linux', filter: 'os==linux', favorite: true, scope: 'personal' })
  })

  it('the disabled Save title carries no em dash', async () => {
    const w = await mountFilter('')
    expect(w.get('[data-testid="filter-save"]').attributes('title')).toBe('Build a query first to save it')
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
    const savedRow = w.findAll('[data-testid="filter-picker-saved"] .tfp-row').find((r) => r.text().includes('Linux'))
    await savedRow!.trigger('click')
    // a single-predicate template lands as a bare chip (the parse
    // no-op law drops its redundant parens); the annotation still rides
    expect(w.emitted('update:filter')!.at(-1)).toEqual(['verdict==failed;os==linux'])
    // the same template applied while its expression is ALREADY active
    // (bare, e.g. after a resolved deep link): annotation only — the
    // owner's duplication bug (image 3) cannot recur
    const w2 = await mountFilter('verdict==failed;os==linux')
    await openPicker(w2)
    const savedRow2 = w2.findAll('[data-testid="filter-picker-saved"] .tfp-row').find((r) => r.text().includes('Linux'))
    await savedRow2!.trigger('click')
    expect(w2.emitted('update:filter')).toBeUndefined()
    expect(w2.emitted('update:saved')!.at(-1)).toEqual(['sf-1'])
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
    expect(w.find('[data-testid="filter-popover"]').exists()).toBe(true)
    // blur OUTSIDE (no popover, no pointer): collapses after the guard
    await input.trigger('keydown', { key: 'Escape' }) // closes the popover
    await flushPromises()
    await new Promise((r) => setTimeout(r, 480))
    expect(bar.classes()).not.toContain('editing')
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

  it('a search that matches nothing keeps its note inside a presentational list item', async () => {
    const w = await mountFilter()
    const picker = await openPicker(w)
    await picker.get('[data-testid="filter-picker-search"]').setValue('zzzz-no-such-field')
    await flushPromises()
    const note = picker.get('#tfp-list .tfp-note').element
    expect(note.closest('li')!.getAttribute('role')).toBe('presentation')
    expect(picker.findAll('[role="option"]')).toHaveLength(0)
  })

  it('Enter on the search with the cursor on a row opens that row\'s value step', async () => {
    const w = await mountFilter()
    const picker = await openPicker(w)
    const search = picker.get('[data-testid="filter-picker-search"]')
    await search.setValue('verdict')
    await flushPromises()
    await search.trigger('keydown', { key: 'Enter' })
    await flushPromises()
    expect(w.find('[data-testid="filter-picker-search"]').exists(), 'the field list gave way to the value step').toBe(false)
    expect(w.find('[data-testid="filter-value-commit"]').exists()).toBe(true)
  })
})

/**
 * PropertyTypeRegistry spec (add-analytics-foundations §4 item 2): the
 * settings value-type section — inferred rows with their confidence
 * (values_seen / matching / distinct), the confirm override
 * (SetPropertyKeyType contract), the derived-group regex editor with
 * the semver preset, per-type badges, and the label-kind type select
 * riding the routed label-kinds PUT (with the honest reload — the
 * server may keep its own type on the non-text path).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia, type Pinia } from 'pinia'
import { NSelect } from 'naive-ui'
import { drainToasts, toastsOf } from './helpers/stableFact'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  ApiError: class extends Error {},
}))

const PropertyTypeRegistry = (await import('@/components/settings/PropertyTypeRegistry.vue')).default
import type { LabelKind, PropertyKeyItem } from '@/api/types'

const pkRow = (over: Partial<PropertyKeyItem> = {}): PropertyKeyItem => ({
  key: 'version',
  parentKey: '',
  type: 'semver',
  regex: '',
  status: 'inferred',
  valuesSeen: 47,
  valuesMatching: 47,
  distinctValues: 12,
  enumSuggested: false,
  firstSeenAt: 1,
  updatedAt: 2,
  updatedBy: '',
  ...over,
})

const kind = (k: Partial<LabelKind> = {}): LabelKind => ({
  kind: 'env',
  position: 3,
  useTree: false,
  useMetadata: true,
  useFacet: true,
  useCase: false,
  hidden: false,
  status: 'draft',
  type: 'text',
  ...k,
})

type ApiOpts = { body?: unknown; method?: string }
type RouteHandler = (url: string, opts?: ApiOpts) => unknown

function stubApi(routes: Record<string, RouteHandler | unknown>) {
  apiMock.mockImplementation((url: string, opts?: ApiOpts) => {
    // longest key first: 'property-keys/version/type' must win over '/property-keys'
    const keys = Object.keys(routes).sort((a, b) => b.length - a.length)
    for (const k of keys) {
      if (url.includes(k)) {
        const out = typeof routes[k] === 'function' ? (routes[k] as RouteHandler)(url, opts) : routes[k]
        return Promise.resolve(out)
      }
    }
    return Promise.resolve({ data: [] })
  })
}

let pinia: Pinia
const mountedWrappers: VueWrapper[] = []

const mountRegistry = () => {
  const w = mount(PropertyTypeRegistry, { props: { project: 'demo' }, attachTo: document.body, global: { plugins: [pinia] } })
  mountedWrappers.push(w)
  return w
}

beforeEach(() => {
  pinia = createPinia()
  setActivePinia(pinia)
  vi.clearAllMocks()
  Element.prototype.scrollTo = () => {}
})
afterEach(() => {
  for (const w of mountedWrappers.splice(0).reverse()) {
    try { w.unmount() } catch { /* already unmounted */ }
  }
  drainToasts(pinia)
  document.body.innerHTML = ''
  vi.restoreAllMocks()
})

describe('PropertyTypeRegistry', () => {
  it('renders inferred rows with the confidence line, type badge and derived groups', async () => {
    stubApi({
      '/property-keys': {
        data: [
          pkRow(),
          pkRow({ key: 'version.major', parentKey: 'version', type: 'int', valuesSeen: 0, valuesMatching: 0, distinctValues: 0 }),
          pkRow({ key: 'git.commit', type: 'commit', status: 'confirmed', updatedBy: 'qa@x', valuesSeen: 90, valuesMatching: 90, distinctValues: 90, enumSuggested: true }),
          pkRow({ key: 'browser', type: 'text', distinctValues: 3, enumSuggested: true }),
        ],
      },
      'label-kinds': { data: [kind()] },
    })
    const w = mountRegistry()
    await flushPromises()
    const registry = w.find('[data-testid="pt-registry"]')
    expect(registry.exists()).toBe(true)
    // base key + its derived group row
    expect(w.find('[data-testid="pt-type-version"]').text()).toContain('semver')
    expect(w.find('[data-testid="pt-confidence-version"]').text()).toBe('seen 47 values, all match, 12 distinct')
    expect(registry.text()).toContain('version.major')
    expect(registry.text()).toContain('confirmed by qa@x')
    // enum suggestion (never auto-committed) — but NEVER on a confirmed
    // row, even one whose stale scan flag still says enumSuggested
    expect(registry.text()).toContain('3 distinct values so far: suggest enum')
    const cellOf = (testid: string) => w.find(`[data-testid="${testid}"]`).element.closest('td')?.textContent ?? ''
    expect(cellOf('pt-confidence-browser')).toContain('suggest enum')
    expect(cellOf('pt-confidence-git.commit')).not.toContain('suggest enum')
    // label half: routed GET
    expect(w.find('[data-testid="pt-kind-type-env"]').exists()).toBe(true)
  })

  it('degrades honestly when the property-keys routes are not mounted (404) but keeps the label half', async () => {
    stubApi({
      '/property-keys': () => {
        throw Object.assign(new Error('not found'), { status: 404 })
      },
      'label-kinds': { data: [kind()] },
    })
    const w = mountRegistry()
    await flushPromises()
    expect(w.find('[data-testid="pt-unavailable"]').text()).toContain('not mounted')
    expect(w.find('[data-testid="pt-labels"]').exists()).toBe(true)
  })

  it('confirms a type through the editor: PUT type+regex, registry replaced by the response', async () => {
    const puts: { url: string; body: Record<string, unknown> }[] = []
    stubApi({
      '/property-keys': { data: [pkRow()] },
      'property-keys/version/type': (url: string, opts?: { method?: string; body?: unknown }) => {
        if (opts?.method === 'PUT') {
          puts.push({ url, body: (opts?.body ?? {}) as Record<string, unknown> })
          return {
            data: [
              pkRow({ status: 'confirmed', type: 'semver', regex: '(?P<major>\\d+)\\.(?P<minor>\\d+)', updatedBy: 'qa@x' }),
            ],
          }
        }
        return { data: [pkRow()] }
      },
      'label-kinds': { data: [] },
    })
    const w = mountRegistry()
    await flushPromises()
    await w.find('[data-testid="pt-edit-version"]').trigger('click')
    // semver + a named-group regex: the derived groups preview live
    await w.find('[data-testid="pt-editor-regex-on"]').setValue(true)
    await w.find('[data-testid="pt-editor-regex"]').setValue('^(?P<major>\\d+)\\.(?P<minor>\\d+)')
    expect(w.find('[data-testid="pt-editor"]').text()).toContain('version.major')
    await w.find('[data-testid="pt-editor-save"]').trigger('click')
    await flushPromises()
    expect(puts).toHaveLength(1)
    expect(puts[0]!.url).toContain('/api/v1/projects/demo/property-keys/version/type')
    expect(puts[0]!.body.type).toBe('semver')
    expect(puts[0]!.body.regex).toContain('(?P<major>')
    // the registry re-renders from the PUT's answer
    expect(w.find('[data-testid="pt-confidence-version"]').text()).toContain('confirmed')
  })

  it('offers the semver preset in the regex editor', async () => {
    stubApi({
      '/property-keys': { data: [pkRow({ type: 'text' })] },
      'label-kinds': { data: [] },
    })
    const w = mountRegistry()
    await flushPromises()
    await w.find('[data-testid="pt-edit-version"]').trigger('click')
    const typeSelect = w.findAllComponents(NSelect).find((c) => c.attributes('data-testid') === 'pt-editor-type')
    if (!typeSelect) throw new Error('editor type select missing')
    typeSelect.vm.$emit('update:value', 'semver')
    await w.find('[data-testid="pt-editor-regex-on"]').trigger('click')
    await w.find('[data-testid="pt-editor-semver"]').trigger('click')
    expect((w.find('[data-testid="pt-editor-regex"]').element as HTMLInputElement).value).toContain('(?P<major>')
    // the preset preview shows all three groups
    expect(w.find('[data-testid="pt-editor"]').text()).toContain('version.minor')
    expect(w.find('[data-testid="pt-editor"]').text()).toContain('version.patch')
  })

  it('changes a label kind value type through the routed full-row PUT and reloads (truth over echo)', async () => {
    const puts: { kind: string; body: Record<string, unknown> }[] = []
    let kindRow = kind({ type: 'text' })
    stubApi({
      'settings/label-kinds/env': (_url: string, opts?: { method?: string; body?: unknown }) => {
        if (opts?.method === 'PUT') {
          puts.push({ kind: 'env', body: (opts?.body ?? {}) as Record<string, unknown> })
          kindRow = { ...kindRow, type: (opts?.body as { type: string }).type }
        }
        return { data: kindRow }
      },
      'label-kinds': () => ({ data: [kindRow] }),
      '/property-keys': { data: [] },
    })
    const w = mountRegistry()
    await flushPromises()
    const sel = () => w.findAllComponents(NSelect).find((c) => c.attributes('data-testid') === 'pt-kind-type-env')
    if (!sel()) throw new Error('label type select missing')
    sel()!.vm.$emit('update:value', 'enum')
    await flushPromises()
    expect(puts).toHaveLength(1)
    expect(puts[0]!.body.type).toBe('enum')
    expect(puts[0]!.body.useMetadata).toBe(true)
    // the reload reflected the server row
    expect(sel()!.props('value')).toBe('enum')
  })

  it('surfaces a 409 from the type override with its guidance and keeps the editor open', async () => {
    stubApi({
      '/property-keys': { data: [pkRow()] },
      'property-keys/version/type': () => {
        throw Object.assign(new Error('type conflict: derived fields already registered'), {
          status: 409,
          guidance: 'drop the regex groups or confirm them as the same type first',
        })
      },
      'label-kinds': { data: [] },
    })
    const w = mountRegistry()
    await flushPromises()
    await w.find('[data-testid="pt-edit-version"]').trigger('click')
    await w.find('[data-testid="pt-editor-save"]').trigger('click')
    await flushPromises()
    const err = w.find('[data-testid="pt-editor-error"]')
    expect(err.exists()).toBe(true)
    // fix-round MUST 1: the guidance joins through errorLine — it opens
    // its own sentence, so its first letter capitalizes
    expect(err.text()).toContain('type conflict: derived fields already registered. Drop the regex groups or confirm them as the same type first.')
    // the editor stays open — the operator fixes the input, not restarts
    expect(w.find('[data-testid="pt-editor"]').exists()).toBe(true)
  })

  it('shows a distinct ERROR with retry when the label kinds fail (never a silent empty)', async () => {
    let kindsDown = true
    stubApi({
      '/property-keys': { data: [pkRow()] },
      'label-kinds': () => {
        if (kindsDown) throw Object.assign(new Error('label kinds down'), { status: 500 })
        return { data: [kind()] }
      },
    })
    const w = mountRegistry()
    await flushPromises()
    const err = w.find('[data-testid="pt-labels-error"]')
    expect(err.exists()).toBe(true)
    expect(err.text()).toContain('label kinds down')
    // a live surface never degrades to the "No label kinds yet" empty state
    expect(w.text()).not.toContain('No label kinds yet')
    kindsDown = false
    await w.find('[data-testid="pt-labels-retry"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="pt-labels-error"]').exists()).toBe(false)
    expect(w.find('[data-testid="pt-kind-type-env"]').exists()).toBe(true)
  })

  it('detects the silent non-stick retype and says so (server keeps its type)', async () => {
    let calls = 0
    stubApi({
      'settings/label-kinds/env': (_url: string, opts?: { method?: string; body?: unknown }) => {
        if (opts?.method === 'PUT') calls++
        // the non-text path: the DB keeps 'int' whatever the PUT says
        return { data: kind({ type: 'int' }) }
      },
      'label-kinds': () => ({ data: [kind({ type: 'int' })] }),
      '/property-keys': { data: [] },
    })
    const w = mountRegistry()
    await flushPromises()
    const sel = w.findAllComponents(NSelect).find((c) => c.attributes('data-testid') === 'pt-kind-type-env')
    if (!sel) throw new Error('label type select missing')
    sel.vm.$emit('update:value', 'commit')
    await flushPromises()
    expect(calls).toBe(1)
    expect(toastsOf(w).some((t) => t.text.includes('kept its inferred type'))).toBe(true)
  })
})

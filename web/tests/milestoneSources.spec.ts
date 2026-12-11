/**
 * Milestone source-rules spec (openspec add-analytics-foundations §4
 * item 2): the pure view models (walk order, validation mirroring
 * model.ValidateMilestoneSourceRule, the name-template preview, the
 * auto-create vocabulary) + the MilestoneSourcesCard wiring (effective
 * list, the 404 not-mounted degradation, create/edit/hide/delete/
 * reorder, the auto-create setting over the LIVE project-settings KV,
 * the global plane).
 */
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'
import { createTrackedMount } from './helpers/trackedMount'
import { createPinia, setActivePinia } from 'pinia'
import { NSelect } from 'naive-ui'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  ApiError: class extends Error {},
}))

const toastMock = { success: vi.fn(), error: vi.fn() }
vi.mock('@/stores/toast', () => ({
  useToastStore: () => toastMock,
}))

const {
  AUTO_CREATE_DEFAULT,
  AUTO_CREATE_KEY,
  AUTO_CREATE_OPTIONS,
  derivePreview,
  effectiveRuleOrder,
  groupsOf,
  normalizeAutoCreate,
  renderNameTemplate,
  ruleInputError,
  ruleSummary,
  validPropertyKey,
} = await import('@/components/analytics/milestoneSources')
import type { MilestoneSourceRow } from '@/components/analytics/milestoneSources'
const MilestoneSourcesCard = (await import('@/components/analytics/MilestoneSourcesCard.vue')).default

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
  vi.spyOn(window, 'confirm').mockReturnValue(true)
})
afterEach(() => {
  document.body.innerHTML = ''
  vi.restoreAllMocks()
})
const mount = createTrackedMount()

// ── pure view models ─────────────────────────────────────────────────────────

const input = (over: Partial<Parameters<typeof ruleInputError>[0]> = {}) => ({
  name: 'Milestone',
  propertyKey: 'milestone',
  keyPattern: '',
  nameTemplate: '',
  kind: 'milestone',
  ...over,
})

describe('pure: validPropertyKey (the label-as-source refusal)', () => {
  it('accepts plain and dotted run-property keys, refuses label addressing and junk', () => {
    expect(validPropertyKey('milestone')).toBe(true)
    expect(validPropertyKey('env.VERSION')).toBe(true)
    expect(validPropertyKey('label.story')).toBe(false)
    expect(validPropertyKey('label:story')).toBe(false)
    expect(validPropertyKey('has space')).toBe(false)
    expect(validPropertyKey('')).toBe(false)
  })
})

describe('pure: ruleInputError mirrors the server guards', () => {
  it('wants a name and a valid property key', () => {
    expect(ruleInputError(input({ name: '  ' }))).toContain('name')
    expect(ruleInputError(input({ propertyKey: 'label.x' }))).toContain('not a run property key')
  })
  it('refuses a pattern that does not compile, with the compile error', () => {
    expect(ruleInputError(input({ keyPattern: '(unclosed' }))).toContain('does not compile')
  })
  it('refuses templates that are not {gN} tokens + literal text', () => {
    expect(ruleInputError(input({ nameTemplate: '{major}' }))).toContain('group var')
    expect(ruleInputError(input({ nameTemplate: '{g1' }))).toContain("unterminated '{'")
    expect(ruleInputError(input({ nameTemplate: 'release-{g1}' }))).toBe('')
  })
  it('refuses kinds outside milestone | iteration', () => {
    expect(ruleInputError(input({ kind: 'sprint' }))).toContain('milestone | iteration')
  })
})

describe('pure: the template render + derivation preview', () => {
  it('renders {g0} = whole match, {g1..} = groups; out-of-range groups render empty', () => {
    expect(renderNameTemplate('release-{g1}', ['v1.4.0', '1.4.0'])).toBe('release-1.4.0')
    expect(renderNameTemplate('{g0}={g2}', ['v1.4.0', '1.4.0'])).toBe('v1.4.0=')
  })
  it('derives the whole value when there is no pattern', () => {
    expect(derivePreview({ keyPattern: '', nameTemplate: '' }, ' v1.4.0 ')).toEqual({ name: 'v1.4.0', reason: '' })
  })
  it('derives group 1 when the pattern has groups, else the whole match', () => {
    expect(derivePreview({ keyPattern: 'v(\\d+\\.\\d+)', nameTemplate: '' }, 'v1.4').name).toBe('1.4')
    expect(derivePreview({ keyPattern: '\\d+\\.\\d+', nameTemplate: '' }, 'v1.4').name).toBe('1.4')
  })
  it('the template overrides; no-match and empty-name say why', () => {
    expect(derivePreview({ keyPattern: 'v(.+)', nameTemplate: 'rel-{g1}' }, 'v2.0').name).toBe('rel-2.0')
    expect(derivePreview({ keyPattern: '^x', nameTemplate: '' }, 'v2.0').reason).toBe('no-match')
    expect(derivePreview({ keyPattern: 'v()', nameTemplate: '' }, 'v1').reason).toBe('empty-name')
  })
  it('mirrors the Go engine for named groups, multiple refs and non-participating groups (review fix)', () => {
    // RE2 (?P<name>) translates; named groups still count by position
    expect(derivePreview({ keyPattern: 'v(?P<maj>\\d+)\\.(?P<min>\\d+)', nameTemplate: '{g1}-{g2}-{g1}' }, 'v3.9').name).toBe('3-9-3')
    // a non-participating group 1 is "" in Go: the rule does NOT match
    // (it must never fall back to the whole match)
    expect(derivePreview({ keyPattern: 'v(\\d+)|(rc)', nameTemplate: '' }, 'rc')).toEqual({ name: '', reason: 'empty-name' })
    // ...and renders empty inside a template, never "undefined"
    expect(derivePreview({ keyPattern: 'v(\\d+)|(rc)', nameTemplate: 'x{g1}y{g2}' }, 'rc').name).toBe('xyrc')
    // nested groups count by opening paren
    expect(derivePreview({ keyPattern: '((\\d+)\\.(\\d+))', nameTemplate: '{g2}/{g3}' }, '1.4').name).toBe('1/4')
  })
  it('lifts RE2 leading inline flags onto RegExp flags instead of blocking an RE2-legal rule (review fix)', () => {
    expect(ruleInputError(input({ keyPattern: '(?i)v(\\d+)' }))).toBe('')
    expect(derivePreview({ keyPattern: '(?i)v(\\d+)', nameTemplate: '' }, 'V12').name).toBe('12')
    // the s lift crossing a newline lands a control char INSIDE the
    // derived name: the mirrored name guard refuses it (without the
    // lift the pattern would read as a compile error instead)
    expect(derivePreview({ keyPattern: '(?s)(.+)', nameTemplate: '' }, 'a\nb').reason).toBe('invalid-name')
    expect(ruleInputError(input({ keyPattern: '(?i)(?s)v(\\d+)' }))).toBe('')
  })

  it('refuses lookaround and backreferences up front: JS accepts them, the server will not (review fix 4)', () => {
    for (const p of ['(?=a)', '(?!a)', '(?<=a)', '(?<!a)', 'a(?=b)', '(a)\\1', '(a)\\2b']) {
      expect(ruleInputError(input({ keyPattern: p }))).toContain('does not compile on the server')
    }
    expect(ruleInputError(input({ keyPattern: '(a)\\1' }))).toContain('backreference')
    expect(ruleInputError(input({ keyPattern: 'x(?=y)' }))).toContain('lookaround')
    // \1 alone: Go refuses it, JS treats it as a backreference or octal
    expect(ruleInputError(input({ keyPattern: '\\1' }))).toContain('backreference')
  })

  it('marks Go-valid/JS-divergent constructs preview-unavailable instead of blocking (review fix 4)', () => {
    for (const p of ['\\pL', '\\p{Greek}', '\\PL', '[[:alpha:]]', 'v\\z', '^\\A v', 'a(?i)b', '(?i:a)', '(?-i)a', '(?U)a+', '(?P<1a>x)', '(?<1a>x)', '\\Q.\\E', '\\x{41}']) {
      // saveable: the server accepts every one of these (probed against
      // Go's engine); only the browser preview degrades
      expect(ruleInputError(input({ keyPattern: p }))).toBe('')
      expect(derivePreview({ keyPattern: p, nameTemplate: '' }, 'x')).toEqual({ name: '', reason: 'unavailable' })
    }
    // a multi-digit \NN stays previewable when the browser agrees (too
    // few groups for a backreference: octal on both sides)
    expect(derivePreview({ keyPattern: '(a)\\12', nameTemplate: '' }, 'a').reason).not.toBe('unavailable')
    // ...and turns unavailable when that many groups exist (browser
    // backreference vs server octal): 12 capturing groups make \12 a
    // real backreference in the browser while the server reads octal
    const many = `${'('.repeat(11)}(a)\\12`
    expect(derivePreview({ keyPattern: many, nameTemplate: '' }, 'x').reason).toBe('unavailable')
  })

  it('mirrors the server\u2019s milestone-name guard: over 256 bytes or control chars do not match (review fix 4)', () => {
    expect(derivePreview({ keyPattern: '', nameTemplate: 'x'.repeat(257) }, 'v')).toEqual({ name: '', reason: 'invalid-name' })
    expect(derivePreview({ keyPattern: '', nameTemplate: 'ok' }, 'v').reason).toBe('')
    // bytes, not chars: 200 two-byte chars stay under the 256-BYTE bound
    expect(derivePreview({ keyPattern: '', nameTemplate: 'é'.repeat(120) }, 'v').reason).toBe('')
    expect(derivePreview({ keyPattern: '', nameTemplate: 'é'.repeat(130) }, 'v').reason).toBe('invalid-name')
    expect(derivePreview({ keyPattern: '', nameTemplate: 'bad\u0007name' }, 'v').reason).toBe('invalid-name')
  })
  it('the walk order is global first, then project adds, each by position', () => {
    const row = (over: Partial<MilestoneSourceRow>): MilestoneSourceRow => ({
      id: 'x',
      name: 'r',
      propertyKey: 'milestone',
      keyPattern: '',
      nameTemplate: '',
      kind: 'milestone',
      enabled: true,
      position: 0,
      origin: 'project',
      updatedAt: 0,
      updatedBy: '',
      ...over,
    })
    const ordered = effectiveRuleOrder([
      row({ id: 'p2', origin: 'project', position: 2 }),
      row({ id: 'g2', origin: 'global', position: 5 }),
      row({ id: 'p1', origin: 'project', position: 1 }),
      row({ id: 'g1', origin: 'global', position: 1 }),
    ])
    expect(ordered.map((r) => r.id)).toEqual(['g1', 'g2', 'p1', 'p2'])
  })
  it('the rule summary reads in words', () => {
    expect(ruleSummary({ propertyKey: 'milestone', keyPattern: '', nameTemplate: '' })).toBe('property milestone · whole value')
    expect(ruleSummary({ propertyKey: 'version', keyPattern: 'v(?P<v>.+)', nameTemplate: 'rel-{g1}' })).toBe(
      'property version · pattern v(?P<v>.+) · name rel-{g1}',
    )
  })
  it('groupsOf is re-exported and the auto-create vocabulary degrades to the default', () => {
    expect(groupsOf('(?P<major>\\d+)')).toEqual(['major'])
    expect(normalizeAutoCreate('off')).toBe('off')
    expect(normalizeAutoCreate('garbage')).toBe(AUTO_CREATE_DEFAULT)
    expect(AUTO_CREATE_OPTIONS.map((o) => o.value)).toEqual(['auto', 'tracker_only', 'off'])
  })
})

// ── the card ────────────────────────────────────────────────────────────────

type ApiOpts = { body?: unknown; method?: string }
type RouteHandler = (url: string, opts?: ApiOpts) => unknown

function stubApi(routes: Record<string, RouteHandler | unknown>) {
  apiMock.mockImplementation((url: string, opts?: ApiOpts) => {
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

const row = (over: Partial<MilestoneSourceRow> = {}): MilestoneSourceRow => ({
  id: 'mst_src_1',
  name: 'Milestone',
  propertyKey: 'milestone',
  keyPattern: '',
  nameTemplate: '',
  kind: 'milestone',
  enabled: true,
  position: 0,
  origin: 'global',
  updatedAt: 5,
  updatedBy: 'admin',
  ...over,
})

const NOT_FOUND = Object.assign(new Error('not found'), { status: 404 })

function mountCard(scope: 'project' | 'global' = 'project') {
  return mount(MilestoneSourcesCard, {
    props: { project: 'demo', scope },
    global: { components: { NSelect } },
    attachTo: document.body,
  })
}

describe('MilestoneSourcesCard (project scope)', () => {
  it('renders the effective list in walk order with origin chips and summaries', async () => {
    stubApi({
      '/milestones/sources': { data: [row({ id: 'p1', name: 'Version', origin: 'project', position: 2, propertyKey: 'version', keyPattern: 'v(.+)' }), row({ id: 'g1', origin: 'global', position: 1 })] },
      '/settings': { data: [] },
    })
    const w = mountCard()
    await flushPromises()
    const rows = w.findAll('[data-testid^="ms-row-"]')
    expect(rows).toHaveLength(2)
    expect(rows[0]!.attributes('data-testid')).toBe('ms-row-g1') // global first
    expect(rows[1]!.text()).toContain('property version · pattern v(.+)')
    expect(rows[1]!.find('.origin-chip').text()).toBe('project')
  })

  it('degrades honestly on 404 (routes not mounted) and keeps the auto-create block live', async () => {
    stubApi({ '/milestones/sources': () => Promise.reject(NOT_FOUND), '/settings': { data: [] } })
    const w = mountCard()
    await flushPromises()
    // operator copy only: no process jargon, no lane talk (review fix 3)
    const copy = w.find('[data-testid="ms-unavailable"]').text()
    expect(copy).toContain('This server does not expose milestone source rules yet')
    expect(copy).not.toContain('lane')
    expect(copy).not.toContain('mounted')
    expect(w.find('[data-testid="ms-auto"]').exists()).toBe(true)
    expect(w.find('[data-testid="ms-table"]').exists()).toBe(false)
  })

  it('surfaces a load error with retry (never a silent empty state)', async () => {
    stubApi({ '/milestones/sources': () => Promise.reject(Object.assign(new Error('boom'), { status: 500 })) })
    const w = mountCard()
    await flushPromises()
    expect(w.find('[data-testid="ms-error"]').text()).toContain('boom')
    expect(w.find('[data-testid="ms-retry"]').exists()).toBe(true)
  })

  it('validates the add form live and refuses to save an invalid rule', async () => {
    stubApi({ '/milestones/sources': { data: [row()] }, '/settings': { data: [] } })
    const w = mountCard()
    await flushPromises()
    await w.find('[data-testid="ms-add"]').trigger('click')
    const name = w.find('[data-testid="ms-name"]')
    await name.setValue('Milestone')
    await w.find('[data-testid="ms-key"]').setValue('label.epic')
    expect(w.find('[data-testid="ms-form-error"]').text()).toContain('not a run property key')
    expect(w.find('[data-testid="ms-save"]').attributes('disabled')).toBeDefined()
    expect(apiMock.mock.calls.some((c) => String(c[1]?.method) === 'POST')).toBe(false)
  })

  it('creates a rule: POST with the trimmed body, then reloads', async () => {
    stubApi({
      '/milestones/sources': { data: [row()] },
      '/settings': { data: [] },
    })
    const w = mountCard()
    await flushPromises()
    await w.find('[data-testid="ms-add"]').trigger('click')
    await w.find('[data-testid="ms-name"]').setValue('Version')
    await w.find('[data-testid="ms-key"]').setValue('version')
    await w.find('[data-testid="ms-pattern"]').setValue('v(.+)')
    await w.find('[data-testid="ms-save"]').trigger('click')
    await flushPromises()
    const call = apiMock.mock.calls.find((c) => String(c[1]?.method) === 'POST' && String(c[0]).includes('/milestones/sources'))
    expect(call?.[1]?.body).toEqual({ name: 'Version', propertyKey: 'version', keyPattern: 'v(.+)', nameTemplate: '', kind: 'milestone' })
    expect(toastMock.success).toHaveBeenCalled()
  })

  it('previews the derivation live against a sample value', async () => {
    stubApi({ '/milestones/sources': { data: [row()] }, '/settings': { data: [] } })
    const w = mountCard()
    await flushPromises()
    await w.find('[data-testid="ms-add"]').trigger('click')
    await w.find('[data-testid="ms-pattern"]').setValue('v(?P<ver>\\d+\\.\\d+)')
    expect(w.find('[data-testid="ms-groups"]').text()).toContain('ver')
    await w.find('[data-testid="ms-sample"]').setValue('v1.4')
    await flushPromises()
    expect(w.find('[data-testid="ms-preview"]').text()).toContain('1.4')
  })

  it('keeps the no-match preview through unrelated form errors; only a pattern compile error hides it (review fix 9)', async () => {
    stubApi({ '/milestones/sources': { data: [row()] }, '/settings': { data: [] } })
    const w = mountCard()
    await flushPromises()
    await w.find('[data-testid="ms-add"]').trigger('click')
    await w.find('[data-testid="ms-pattern"]').setValue('^x')
    await w.find('[data-testid="ms-sample"]').setValue('v1.4')
    await flushPromises()
    // an EMPTY NAME is a form error, but it must not blank the preview
    expect(w.find('[data-testid="ms-form-error"]').text()).toContain('name')
    expect(w.find('[data-testid="ms-preview"]').text()).toContain('no match')

    // a compile error is the one thing that hides the line
    await w.find('[data-testid="ms-name"]').setValue('V')
    await w.find('[data-testid="ms-pattern"]').setValue('(unclosed')
    await flushPromises()
    expect(w.find('[data-testid="ms-preview"]').text()).not.toContain('no match')

    // a divergent-but-saveable pattern says why there is no preview
    await w.find('[data-testid="ms-pattern"]').setValue('\\pL+')
    await flushPromises()
    expect(w.find('[data-testid="ms-form-error"]').exists()).toBe(false)
    expect(w.find('[data-testid="ms-preview"]').text()).toContain('Preview unavailable')
  })

  it('toggles enabled, edits, deletes with a consequence-first confirm, and reorders by position swap', async () => {
    const handlers: Record<string, RouteHandler | unknown> = {
      '/milestones/sources': { data: [row({ id: 'p1', origin: 'project', position: 1 }), row({ id: 'p2', name: 'Second', origin: 'project', position: 2 })] },
      '/settings': { data: [] },
    }
    stubApi(handlers)
    const w = mountCard()
    await flushPromises()

    await w.find('[data-testid="ms-toggle-p1"]').trigger('click')
    await flushPromises()
    const patch = apiMock.mock.calls.find((c) => String(c[0]).includes('/milestones/sources/p1') && String(c[1]?.method) === 'PATCH')
    expect(patch?.[1]?.body).toEqual({ enabled: false })

    await w.find('[data-testid="ms-edit-p1"]').trigger('click')
    await w.find('[data-testid="ms-name"]').setValue('Renamed')
    await w.find('[data-testid="ms-save"]').trigger('click')
    await flushPromises()
    const edit = apiMock.mock.calls.filter((c) => String(c[1]?.method) === 'PATCH' && String(c[0]).includes('/milestones/sources/p1'))
    expect(edit.at(-1)?.[1]?.body).toMatchObject({ name: 'Renamed' })

    await w.find('[data-testid="ms-delete-p1"]').trigger('click')
    await flushPromises()
    // S5 (§7.8 rung 4): the ask is TorDialog — the consequence copy in
    // the DIALOG, never the native confirm; Delete confirms, the
    // request fires
    expect(window.confirm).not.toHaveBeenCalled()
    expect(document.querySelector('[data-testid="ms-delete-ask"]')).toBeTruthy()
    expect(document.querySelector('.ms-ask-copy')?.textContent ?? '').toContain('Existing testrun assignments stay')
    document.querySelector('[data-testid="ms-delete-confirm"]')!.dispatchEvent(new MouseEvent('click', { bubbles: true }))
    await flushPromises()
    expect(apiMock.mock.calls.some((c) => String(c[0]).includes('/milestones/sources/p1') && String(c[1]?.method) === 'DELETE')).toBe(true)

    await w.find('[data-testid="ms-down-p1"]').trigger('click')
    await flushPromises()
    const patches = apiMock.mock.calls
      .filter((c) => String(c[1]?.method) === 'PATCH' && String(c[0]).includes('/milestones/sources/p'))
      .map((c) => c[1]?.body)
    expect(patches).toContainEqual({ position: 2 })
    expect(patches).toContainEqual({ position: 1 })
  })

  it('hides a global rule and offers unhide (the requirement-sources pattern)', async () => {
    stubApi({
      '/milestones/sources': { data: [row({ id: 'g1', origin: 'global' }), row({ id: 'g2', name: 'Other', origin: 'global', hidden: true })] },
      '/settings': { data: [] },
    })
    const w = mountCard()
    await flushPromises()
    expect(w.findAll('[data-testid^="ms-row-"]')).toHaveLength(1)
    expect(w.find('[data-testid="ms-hidden"]').text()).toContain('Other')
    await w.find('[data-testid="ms-hide-g1"]').trigger('click')
    await flushPromises()
    const hide = apiMock.mock.calls.find((c) => String(c[0]).includes('/milestones/sources/g1/hide'))
    expect(hide?.[1]?.method).toBe('POST')
  })
})

describe('MilestoneSourcesCard: the auto-create setting (the LIVE KV)', () => {
  it('reads the stored override; absent reads the default with no stored mark', async () => {
    stubApi({
      '/milestones/sources': { data: [row()] },
      '/settings': { data: [{ key: AUTO_CREATE_KEY, value: 'tracker_only' }] },
    })
    const w = mountCard()
    await flushPromises()
    const on = w.find('[data-testid="ms-auto-tracker_only"]')
    expect((on.element as HTMLInputElement).checked).toBe(true)
    expect(w.find('.auto-label').text()).not.toContain('(default)')

    stubApi({ '/milestones/sources': { data: [row()] }, '/settings': { data: [] } })
    const w2 = mountCard()
    await flushPromises()
    expect((w2.find('[data-testid="ms-auto-auto"]').element as HTMLInputElement).checked).toBe(true)
    expect(w2.find('[data-testid="ms-auto"]').text()).toContain('(default)')
  })

  it('writes the KV key on change (optimistic, rolled back on failure)', async () => {
    stubApi({ '/milestones/sources': { data: [row()] }, '/settings': { data: [] } })
    const w = mountCard()
    await flushPromises()
    await w.find('[data-testid="ms-auto-off"]').setValue()
    await flushPromises()
    const put = apiMock.mock.calls.find((c) => String(c[1]?.method) === 'PUT' && String(c[0]).endsWith('/settings'))
    expect(put?.[1]?.body).toEqual({ values: { [AUTO_CREATE_KEY]: 'off' } })

    apiMock.mockImplementationOnce(() => Promise.reject(new Error('nope')))
    await w.find('[data-testid="ms-auto-tracker_only"]').setValue()
    await flushPromises()
    expect(toastMock.error).toHaveBeenCalledWith(expect.stringContaining('nope'))
    expect((w.find('[data-testid="ms-auto-off"]').element as HTMLInputElement).checked).toBe(true)
  })

  it('an unrecognized stored value never claims a stored override, and auto is pinnable while nothing valid is stored (review fix 10)', async () => {
    stubApi({ '/milestones/sources': { data: [row()] }, '/settings': { data: [{ key: AUTO_CREATE_KEY, value: 'tracker_only' }] } })
    const w = mountCard()
    await flushPromises()
    // a VALID stored row: no pin affordance, no default mark
    expect(w.find('[data-testid="ms-auto-pin"]').exists()).toBe(false)
    expect(w.find('[data-testid="ms-auto"]').text()).not.toContain('(default)')
    w.unmount()

    stubApi({ '/milestones/sources': { data: [row()] }, '/settings': { data: [{ key: AUTO_CREATE_KEY, value: 'garbage' }] } })
    const w2 = mountCard()
    await flushPromises()
    // the degraded row is SHOWN, not hidden, and reads as the default
    expect((w2.find('[data-testid="ms-auto-auto"]').element as HTMLInputElement).checked).toBe(true)
    expect(w2.find('[data-testid="ms-auto"]').text()).toContain('(default)')
    expect(w2.text()).toContain('"garbage" is not a recognized choice')

    // pinning writes the default as an explicit stored choice
    await w2.find('[data-testid="ms-auto-pin"]').trigger('click')
    await flushPromises()
    const put = apiMock.mock.calls.find((c) => String(c[1]?.method) === 'PUT' && String(c[0]).endsWith('/settings'))
    expect(put?.[1]?.body).toEqual({ values: { [AUTO_CREATE_KEY]: 'auto' } })
    expect(w2.find('[data-testid="ms-auto"]').text()).not.toContain('(default)')
    expect(w2.text()).not.toContain('not a recognized choice')

    // and the absent-row case pins the same way (never a dead button)
    stubApi({ '/milestones/sources': { data: [row()] }, '/settings': { data: [] } })
    const w3 = mountCard()
    await flushPromises()
    expect(w3.find('[data-testid="ms-auto-pin"]').exists()).toBe(true)
    await w3.find('[data-testid="ms-auto-pin"]').trigger('click')
    await flushPromises()
    expect(apiMock.mock.calls.at(-1)?.[1]?.body).toEqual({ values: { [AUTO_CREATE_KEY]: 'auto' } })
  })
})

describe('MilestoneSourcesCard (global scope)', () => {
  it('manages the global base list over /config/milestone-sources: no hides, no auto-create', async () => {
    stubApi({
      '/config/milestone-sources': { data: [row({ id: 'g1' }), row({ id: 'g2', name: 'Other' })] },
    })
    const w = mountCard('global')
    await flushPromises()
    expect(apiMock.mock.calls.some((c) => String(c[0]).includes('/config/milestone-sources'))).toBe(true)
    expect(w.findAll('[data-testid^="ms-row-"]')).toHaveLength(2)
    expect(w.find('[data-testid="ms-hide-g1"]').exists()).toBe(false)
    expect(w.find('[data-testid="ms-auto"]').exists()).toBe(false)
    expect(w.find('h2').text()).toBe('Global milestone sources')
  })
})

// ── fix-l21-muted-words-on-class-fills: the muted-on-fill law (design-system's
// L21) at a site its landed scanner cannot see (the row's fill arrives through a
// :class binding, beyond its template arm). THE SOURCE LAW, the contrast gate's
// `ruleDecl` reading of the file's own style: the step-up names the secondary
// token, the plain rule keeps the muted one ───────────────────────────────────

/** the file's style text: every <style> block, comments blanked (a token
 *  quoted in a comment is never read as a declaration) */
function styleText(rel: string): string {
  return [...readFileSync(join(import.meta.dirname, '..', rel), 'utf8').matchAll(/<style\b[^>]*>([\s\S]*?)<\/style>/g)]
    .map((m) => m[1]!.replace(/\/\*[\s\S]*?\*\//g, ''))
    .join('\n')
}

/** the LAST `color` of the rule `selector { … }`: the selector stands alone
 *  or on its own line of a comma group (the first and the last line too); a
 *  later rule of the same selector wins, as in the cascade; null when no rule
 *  of that selector declares the property */
function ruleColor(style: string, selector: string): string | null {
  const esc = (s: string) => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
  const ruleRe = new RegExp(`(^|[{};\\n])[ \\t]*${esc(selector)}\\s*(,[^{]*)?\\{([^}]*)\\}`, 'g')
  let value: string | null = null
  for (const rule of style.matchAll(ruleRe)) {
    for (const d of rule[3]!.matchAll(/(?:^|[;\n])\s*color\s*:\s*([^;\n]+)/g)) value = d[1]!.trim()
  }
  return value
}

describe('the chosen auto-create row steps its hint to the secondary tier (fix-l21-muted-words-on-class-fills, the muted-on-fill law L21)', () => {
  const FILE = 'src/components/analytics/MilestoneSourcesCard.vue'
  it('the step-up rule names --color-text-secondary on the hover row and on the chosen row; the plain .auto-hint keeps --color-text-muted', () => {
    const css = styleText(FILE)
    expect(ruleColor(css, '.auto-row.on .auto-hint'), 'the chosen row (at rest)').toBe('var(--color-text-secondary)')
    expect(ruleColor(css, '.auto-row:hover .auto-hint'), 'the hover row').toBe('var(--color-text-secondary)')
    expect(ruleColor(css, '.auto-hint'), 'the plain row keeps the muted token').toBe('var(--color-text-muted)')
  })
  it('the step-up is ONE rule: the hover part leads on its own line, the at-rest part closes the group (the scanner change reads the at-rest part alone)', () => {
    const raw = readFileSync(join(import.meta.dirname, '..', FILE), 'utf8').replace(/\/\*[\s\S]*?\*\//g, '')
    expect(raw).toMatch(/^\.auto-row:hover \.auto-hint,\n\.auto-row\.on \.auto-hint \{/m)
  })
})

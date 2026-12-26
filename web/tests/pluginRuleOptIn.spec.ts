/**
 * The plugin auto-merge switch (openspec add-plugin-supplied-rules, task
 * 6; design R-R6; the web-ui-defects delta "The custom-patterns surface
 * carries plugin proposals and the opt-in"): the project admin's switch,
 * one per plugin, inside the custom-patterns section. The laws pinned:
 *
 * - THE GRAMMAR: the settings archetype's boolean control
 *   (LabelKindRegistry.vue: a button role="switch" with aria-checked and
 *   the WORD inside, so the state is never color alone) inside a
 *   TorSection, the count at the heading.
 * - THE CONSEQUENCE BEFORE THE FLIP: "N proposals waiting, about to be
 *   merged", the count at the last read (design R-R6, REVIEW ROUND 1,
 *   A1: no expected-count precondition); the answer's TRUE merged,
 *   superseded and skipped counts after it.
 * - THE SAVE MODEL (design 10 of add-ui-page-anatomy, the owner's
 *   "Autosave"): the switch writes on its change, the per-write success
 *   toast is gone, a refusal shows at the switch and the last saved
 *   state stands.
 * - THE DISABLED REASON: a reader without plugins:write on this project
 *   sees the switch disabled WITH its reason, and the click never
 *   reaches the wire.
 * - THE FIVE GUARDS VISIBLE: the block's note names the switch's law
 *   (guard 4) and the cap (100 live or waiting rules per plugin per
 *   project, R-R8).
 * - THE VOCABULARY: the six audit actions carry product labels in the
 *   client half (patternAuditLabel), the activity feed's words.
 * - FIX ROUND 4 (the opus UI review of record, round 3): the switch keeps
 *   keyboard focus through its flip (P1-3: aria-disabled and aria-busy in
 *   flight, never `disabled`); a disabled switch's title is its reason and
 *   the switch is described by its consequence and reason (P2-7).
 */
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia, type Pinia } from 'pinia'
import { useAuthStore } from '@/stores/auth'
import { drainToasts, toastsOf } from './helpers/stableFact'
import CustomPatternsSection from '@/components/defects/CustomPatternsSection.vue'
import {
  PATTERN_AUDIT_LABELS,
  canFlipPluginRules,
  patternAuditLabel,
  type CustomPattern,
  type PluginRuleOptIn,
} from '@/components/defects/customPatterns'
import { ApiError } from '@/api/client'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  ApiError: class extends Error {
    readonly status: number
    readonly code: string
    constructor(status: number, code: string, message: string) {
      super(message)
      this.status = status
      this.code = code
    }
  },
}))

const now = Date.now()

function row(over: Partial<CustomPattern> = {}): CustomPattern {
  return {
    id: 'cpt_01TEST0000000000000000000',
    projectId: 'p1',
    messageRe: '(?i)card_declined',
    traceRe: '',
    targetDefectId: '',
    targetTitle: '',
    targetState: '',
    priority: 0,
    mode: 'replace',
    autoMerge: true,
    standalone: true,
    matchCount: 0,
    createdBy: 'tester',
    createdAt: now - 10_000,
    updatedAt: now - 10_000,
    active: true,
    lifecycle: 'authored',
    ...over,
  }
}

function optIn(over: Partial<PluginRuleOptIn> = {}): PluginRuleOptIn {
  return { pluginId: 'rules.demo', autoMerge: false, setBy: '', setAt: 0, waiting: 0, merged: 0, ...over }
}

/** three proposals of rules.demo, a different key each */
function proposals(n = 3): CustomPattern[] {
  return Array.from({ length: n }, (_, i) =>
    row({
      id: `cpt_01PROP000000000000000000${i}`,
      messageRe: `^timeout in step ${i + 1}$`,
      traceRe: `at step-${i + 1}`,
      mode: 'supplement',
      autoMerge: false,
      active: false,
      createdBy: 'plugin:rules.demo',
      lifecycle: 'proposed',
      proposedBy: 'plugin:rules.demo',
      ruleKey: `rule-${i + 1}`,
      contentHash: `hash-${i + 1}`,
    }),
  )
}

function calls() {
  return apiMock.mock.calls.map((c) => ({
    path: String(c[0]),
    method: (c[1] as { method?: string } | undefined)?.method ?? 'GET',
    body: (c[1] as { body?: unknown } | undefined)?.body,
  }))
}

const mountedWrappers: VueWrapper[] = []
const mountedPinias: Pinia[] = []

beforeEach(() => {
  vi.clearAllMocks()
})

afterEach(() => {
  for (const w of mountedWrappers.splice(0).reverse()) {
    try { w.unmount() } catch { /* already unmounted */ }
  }
  for (const p of mountedPinias.splice(0).reverse()) drainToasts(p)
  document.body.innerHTML = ''
})

function mountSection(opts: {
  rows?: CustomPattern[]
  optIns?: PluginRuleOptIn[]
  profile?: Record<string, unknown>
  flip?: (on: boolean) => unknown
}) {
  const pinia = createPinia()
  mountedPinias.push(pinia)
  setActivePinia(pinia)
  const auth = useAuthStore(pinia)
  auth.profile = (opts.profile ?? { kind: 'anonymous' }) as never
  // the server's state as the mock holds it: a flip changes what the
  // next read answers (the switch re-reads its own word)
  const switches = (opts.optIns ?? []).map((o) => ({ ...o }))
  apiMock.mockImplementation((path: string, o?: { method?: string; body?: { autoMerge?: boolean } }) => {
    const method = o?.method ?? 'GET'
    if (path.endsWith('/custom-patterns/plugin-opt-ins') && method === 'GET')
      return Promise.resolve({ data: switches.map((s) => ({ ...s })) })
    if (/\/custom-patterns\/plugin-opt-ins\/[^/]+$/.test(path) && method === 'PUT') {
      const on = !!o?.body?.autoMerge
      const entry = switches.find((s) => path.endsWith(`/${s.pluginId}`))
      if (entry) {
        entry.autoMerge = on
        entry.setBy = 'me'
        entry.setAt = Date.now()
        if (!on) entry.merged = 0
      }
      return Promise.resolve({ data: opts.flip ? opts.flip(on) : {} })
    }
    if (path.endsWith('/custom-patterns') && method === 'GET')
      return Promise.resolve({ data: opts.rows ?? [] })
    if (/\/custom-patterns\/[^/]+\/backfill$/.test(path) && method === 'GET')
      return Promise.resolve({ data: { state: 'idle', total: 0, scanned: 0, attached: 0, customLinks: 0, startedAt: 0, finishedAt: 0 } })
    return Promise.resolve({ data: {} })
  })
  const w = mount(CustomPatternsSection, {
    props: { project: 'p1' },
    global: { plugins: [pinia] },
    attachTo: document.body,
  })
  mountedWrappers.push(w)
  return flushPromises()
    // a project with nothing to show has no section until the lane's menu
    // opens it (openspec simplify-defects-list, R6)
    .then(() => {
      const toggle = w.find('[data-testid="custom-patterns-toggle"]')
      return toggle.exists() ? toggle.trigger('click') : (w.vm as unknown as { reveal: () => Promise<void> }).reveal()
    })
    .then(() => flushPromises())
    .then(() => w)
}

const sw = (w: Awaited<ReturnType<typeof mountSection>>, id = 'rules.demo') =>
  w.find(`[data-testid="plugin-opt-in-switch-${id}"]`)

describe('the opt-in switch block (R-R6, the project admin\u2019s switch)', () => {
  it('renders one switch per plugin inside its section, the WORD inside the control (status never color alone)', async () => {
    const w = await mountSection({ optIns: [optIn({ waiting: 3 })] })
    const section = w.find('[data-testid="plugin-opt-ins"]')
    expect(section.exists()).toBe(true)
    expect(section.element.tagName).toBe('SECTION')
    expect(section.text()).toContain('Plugin auto-merge')
    const s = sw(w)
    expect(s.exists()).toBe(true)
    expect(s.element.tagName).toBe('BUTTON')
    expect(s.attributes('type')).toBe('button')
    expect(s.attributes('role')).toBe('switch')
    expect(s.attributes('aria-checked')).toBe('false')
    expect(s.text()).toBe('off')
    // FIX ROUND 1, item 4 (ruling b): the archetype's 36x20 visual, the
    // house 44px coarse hit through .tor-hit (the sibling auto-merge
    // control's own class)
    expect(s.classes()).toContain('tor-hit')
    // the row's facts: the plugin id, who waits, who merged
    const r = w.find('[data-testid="plugin-opt-in-rules.demo"]')
    expect(r.text()).toContain('rules.demo')
    expect(r.text()).toContain('3 waiting')
    expect(r.text()).toContain('0 merged')
  })

  it('the consequence BEFORE the flip: "Turning it on: N proposals waiting, about to be merged" (the count at the last read; FIX ROUND 1, item 3: under OFF the line names the flip, never an imminent merge)', async () => {
    const w = await mountSection({ optIns: [optIn({ waiting: 3 })] })
    expect(w.find('[data-testid="plugin-opt-in-consequence-rules.demo"]').text()).toBe(
      'Turning it on: 3 proposals waiting, about to be merged.',
    )
  })

  it('one waiting proposal reads in the singular; none waiting says so honestly', async () => {
    const w = await mountSection({ optIns: [optIn({ waiting: 1 }), optIn({ pluginId: 'rules.quiet', waiting: 0 })] })
    expect(w.find('[data-testid="plugin-opt-in-consequence-rules.demo"]').text()).toBe('Turning it on: 1 proposal waiting, about to be merged.')
    expect(w.find('[data-testid="plugin-opt-in-consequence-rules.quiet"]').text()).toContain('No proposal waits')
  })

  it('ON: the switch reads on, and the consequence names what turning it off does (guard 4 in words)', async () => {
    const w = await mountSection({ optIns: [optIn({ autoMerge: true, merged: 2, setBy: 'user:u1', setAt: now - 60_000 })] })
    expect(sw(w)!.attributes('aria-checked')).toBe('true')
    expect(sw(w)!.text()).toBe('on')
    const c = w.find('[data-testid="plugin-opt-in-consequence-rules.demo"]').text()
    expect(c).toContain('new proposals merge at once')
    expect(c).toContain('Turning it off revokes all 2 auto-merged rules at once')
    // who set it and when
    const r = w.find('[data-testid="plugin-opt-in-rules.demo"]').text()
    expect(r).toContain('set by user:u1')
    expect(r).toContain('1m ago')
  })

  it('never set reads off by default (the absence of a row is OFF)', async () => {
    const w = await mountSection({ optIns: [optIn()] })
    expect(sw(w)!.attributes('aria-checked')).toBe('false')
    expect(w.find('[data-testid="plugin-opt-in-rules.demo"]').text()).toContain('never set')
  })

  it('the block\u2019s note states the switch\u2019s law and the cap (the guards visible: 100 live or waiting rules per plugin per project)', async () => {
    const w = await mountSection({ optIns: [optIn()] })
    const note = w.find('[data-testid="plugin-opt-ins-note"]').text()
    expect(note).toContain('Off is the default')
    expect(note).toContain('revokes every auto-merged rule of the plugin at once')
    expect(note).toContain('at most 100')
  })

  it('the block is absent when no plugin holds rules or an opt-in row (nothing to switch)', async () => {
    const w = await mountSection({ optIns: [] })
    expect(w.find('[data-testid="plugin-opt-ins"]').exists()).toBe(false)
  })

  it('the read failed: the block says so BY FAILURE KIND over the plugins that hold rows, and the next read retries (P2, fix-error-copy-by-kind-everywhere)', async () => {
    // the switches' state reads the landed table under its what (the thrown value
    // kept through the read's own catch — R4: the inverted literal is gone): a 500
    // with the shared sentence reads "server error (500)", shows the id whole, never
    // the API key hint; the three other kinds below read their own cells
    const pinia = createPinia()
    mountedPinias.push(pinia)
    setActivePinia(pinia)
    const auth = useAuthStore(pinia)
    auth.profile = { kind: 'anonymous' } as never
    let fail = true
    apiMock.mockImplementation((path: string, o?: { method?: string }) => {
      if (path.endsWith('/custom-patterns/plugin-opt-ins') && (o?.method ?? 'GET') === 'GET') {
        if (fail) return Promise.reject(Object.assign(new ApiError(500, 'internal', `internal error; quote correlation id ${EC_ID} when reporting this`), { status: 500 }))
        return Promise.resolve({ data: [optIn({ waiting: 3 })] })
      }
      if (path.endsWith('/custom-patterns') && (o?.method ?? 'GET') === 'GET') return Promise.resolve({ data: proposals() })
      return Promise.resolve({ data: {} })
    })
    const w = mount(CustomPatternsSection, { props: { project: 'p1' }, global: { plugins: [pinia] }, attachTo: document.body })
    await flushPromises()
    await w.find('[data-testid="custom-patterns-toggle"]').trigger('click')
    await flushPromises()
    const err = w.find('[data-testid="plugin-opt-ins-error"]')
    expect(err.attributes('role')).toBe('alert')
    expect(err.find('.state-title').text()).toBe('Plugin switches unavailable: server error (500)')
    expect(err.find('code.state-id').text()).toBe(EC_ID)
    expect(err.find('.state-hint').text()).toBe(QUOTE_ID_HINT)
    expect(err.text()).not.toContain('API key')
    expect(err.text()).not.toContain('could not be loaded')
    expect(sw(w).exists()).toBe(false)
    fail = false
    await w.find('[data-testid="plugin-opt-ins-error"] button').trigger('click')
    await flushPromises()
    expect(sw(w).exists()).toBe(true)
    w.unmount()
  })
})

describe('FIX ROUND 1 (the UI review): the switch and its plugin id on one line, the facts on their own', () => {
  /** the section's style rules, the way defectsCustomPatterns reads them */
  function bodiesOf(selector: string): string {
    const src = readFileSync(join(import.meta.dirname, '..', 'src', 'components', 'defects', 'CustomPatternsSection.vue'), 'utf8')
    const style = src.slice(src.indexOf('<style'), src.indexOf('</style>')).replace(/\/\*[\s\S]*?\*\//g, '')
    return [...style.matchAll(/([^{}]+)\{([^{}]*)\}/g)]
      .map((m) => ({ sel: m[1]!.split(',').map((x) => x.trim()), body: m[2]! }))
      .filter((r) => r.sel.includes(selector)).map((r) => r.body).join('\n')
  }

  it('the head holds the switch and the id only; the id carries its whole self on the title; the facts are a line of their own', async () => {
    const w = await mountSection({ optIns: [optIn({ waiting: 3 })] })
    const head = w.find('[data-testid="plugin-opt-in-rules.demo"] .cps-optin-head')
    expect(head.exists()).toBe(true)
    expect(head.element.children).toHaveLength(2)
    expect(head.element.children[0]!.tagName).toBe('BUTTON')
    const id = head.find('.cps-optin-id')
    expect(id.exists()).toBe(true)
    expect(id.attributes('title')).toBe('rules.demo')
    expect(head.find('.cps-optin-facts').exists()).toBe(false)
    const facts = w.find('[data-testid="plugin-opt-in-rules.demo"] .cps-optin-facts')
    expect(facts.exists()).toBe(true)
    expect(facts.element.tagName).toBe('P')
    expect(facts.text()).toContain('3 waiting · 0 merged · never set (off by default)')
    expect(w.find('[data-testid="plugin-opt-in-rules.demo"]').text()).not.toContain('set by')
  })

  it('the stylesheet: the id takes the line\u2019s rest and ellipsizes (never a mid-token break); the facts line wraps nowhere', () => {
    const id = bodiesOf('.cps-optin-id')
    expect(id).toMatch(/flex:\s*1 1 0/)
    expect(id).toMatch(/min-width:\s*0/)
    expect(id).toMatch(/overflow:\s*hidden/)
    expect(id).toMatch(/text-overflow:\s*ellipsis/)
    expect(id).toMatch(/white-space:\s*nowrap/)
    expect(id).not.toMatch(/word-break/)
  })
})

describe('the flip writes at once (design 10: the autosave model; the success toast goes)', () => {
  it('ON: one PUT carries the flag, the answer\u2019s TRUE counts read in words, the list re-reads, no success toast', async () => {
    const w = await mountSection({
      rows: proposals(3),
      optIns: [optIn({ waiting: 3 })],
      flip: (on) => ({ autoMerge: on, merged: 2, superseded: 0, skipped: 1, revoked: 0 }),
    })
    // the component's own store: read through the mount's own Pinia
    await sw(w)!.trigger('click')
    await flushPromises()
    const put = calls().find((c) => c.method === 'PUT')
    expect(put).toBeTruthy()
    expect(put!.path).toBe('/api/v1/projects/p1/custom-patterns/plugin-opt-ins/rules.demo')
    expect(put!.body).toEqual({ autoMerge: true })
    // the answer's counts, never the count at the last read
    const result = w.find('[data-testid="plugin-opt-in-result-rules.demo"]')
    expect(result.text()).toContain('Merged 2, superseded 0, skipped 1')
    expect(result.text()).toContain('held by an active rule')
    // the list re-read after the flip (the rows and the switches)
    const gets = calls().filter((c) => c.method === 'GET' && c.path.endsWith('/custom-patterns/plugin-opt-ins'))
    expect(gets.length).toBeGreaterThanOrEqual(2)
    // the per-write success toast is gone
    expect(toastsOf(w)).toEqual([])
    // the switch shows the word for its new state once the read lands
    expect(sw(w)!.text()).toBe('on')
  })

  it('OFF: the answer\u2019s revoked count reads in words, with the suggestions\u2019 release named', async () => {
    const w = await mountSection({
      optIns: [optIn({ autoMerge: true, merged: 3 })],
      flip: (on) => ({ autoMerge: on, merged: 0, superseded: 0, skipped: 0, revoked: 3 }),
    })
    await sw(w)!.trigger('click')
    await flushPromises()
    expect(calls().find((c) => c.method === 'PUT')!.body).toEqual({ autoMerge: false })
    const result = w.find('[data-testid="plugin-opt-in-result-rules.demo"]')
    expect(result.text()).toContain('Revoked 3 auto-merged rules')
    expect(result.text()).toContain('stay in the queue')
    expect(sw(w)!.text()).toBe('off')
  })

  it('nothing to revoke says so (never "Revoked 0")', async () => {
    const w = await mountSection({
      optIns: [optIn({ autoMerge: true })],
      flip: (on) => ({ autoMerge: on, merged: 0, superseded: 0, skipped: 0, revoked: 0 }),
    })
    await sw(w)!.trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="plugin-opt-in-result-rules.demo"]').text()).toContain('Nothing to revoke')
  })

  it('a refused flip shows its error AT the switch and the last saved state stands', async () => {
    const pinia = createPinia()
    mountedPinias.push(pinia)
    setActivePinia(pinia)
    const auth = useAuthStore(pinia)
    auth.profile = { kind: 'anonymous' } as never
    apiMock.mockImplementation((path: string, o?: { method?: string }) => {
      if (path.endsWith('/custom-patterns/plugin-opt-ins') && (o?.method ?? 'GET') === 'GET')
        return Promise.resolve({ data: [optIn({ waiting: 2 })] })
      if (/\/custom-patterns\/plugin-opt-ins\/[^/]+$/.test(path) && o?.method === 'PUT')
        return Promise.reject(new ApiError(403, 'forbidden', 'missing scope plugins:write'))
      if (path.endsWith('/custom-patterns')) return Promise.resolve({ data: [] })
      return Promise.resolve({ data: {} })
    })
    const w = mount(CustomPatternsSection, { props: { project: 'p1' }, global: { plugins: [pinia] }, attachTo: document.body })
    await flushPromises()
    await w.find('[data-testid="custom-patterns-toggle"]').trigger('click')
    await flushPromises()
    await sw(w)!.trigger('click')
    await flushPromises()
    const err = w.find('[data-testid="plugin-opt-in-error-rules.demo"]')
    expect(err.exists()).toBe(true)
    expect(err.text()).toContain('Switch not flipped')
    expect(err.text()).toContain('missing scope plugins:write')
    // the server's state stands: still off, no result line
    expect(sw(w)!.attributes('aria-checked')).toBe('false')
    expect(sw(w)!.text()).toBe('off')
    expect(w.find('[data-testid="plugin-opt-in-result-rules.demo"]').exists()).toBe(false)
    w.unmount()
  })

  /** a section over a PUT that waits: the flip is in flight until the
   *  test calls resolvePut (the switch's in-flight state is the subject) */
  function deferredFlip(entry: PluginRuleOptIn) {
    let resolvePut: (v: unknown) => void = () => {}
    const pinia = createPinia()
    mountedPinias.push(pinia)
    setActivePinia(pinia)
    const auth = useAuthStore(pinia)
    auth.profile = { kind: 'anonymous' } as never
    // the server's state as the mock holds it: the PUT moves the switch
    const switches = [{ ...entry }]
    apiMock.mockImplementation((path: string, o?: { method?: string; body?: { autoMerge?: boolean } }) => {
      if (path.endsWith('/custom-patterns/plugin-opt-ins') && (o?.method ?? 'GET') === 'GET')
        return Promise.resolve({ data: switches.map((x) => ({ ...x })) })
      if (/\/custom-patterns\/plugin-opt-ins\/[^/]+$/.test(path) && o?.method === 'PUT') {
        switches[0]!.autoMerge = !!o?.body?.autoMerge
        return new Promise((r) => {
          resolvePut = r
        })
      }
      if (path.endsWith('/custom-patterns')) return Promise.resolve({ data: [] })
      return Promise.resolve({ data: {} })
    })
    const w = mount(CustomPatternsSection, { props: { project: 'p1' }, global: { plugins: [pinia] }, attachTo: document.body })
    mountedWrappers.push(w)
    return flushPromises()
      .then(() => w.find('[data-testid="custom-patterns-toggle"]').trigger('click'))
      .then(() => flushPromises())
      .then(() => ({ w, resolvePut: (v: unknown) => resolvePut(v) }))
  }

  it('a second click never races the first (the switch reads busy until the answer lands: aria-disabled and aria-busy, never disabled)', async () => {
    const { w, resolvePut } = await deferredFlip(optIn({ waiting: 1 }))
    await sw(w)!.trigger('click')
    await sw(w)!.trigger('click')
    await flushPromises()
    expect(calls().filter((c) => c.method === 'PUT')).toHaveLength(1)
    expect(sw(w)!.attributes('aria-disabled')).toBe('true')
    expect(sw(w)!.attributes('aria-busy')).toBe('true')
    resolvePut({ data: { autoMerge: true, merged: 1, superseded: 0, skipped: 0, revoked: 0 } })
    await flushPromises()
    expect(sw(w)!.attributes('aria-disabled')).toBeUndefined()
    expect(sw(w)!.attributes('aria-busy')).toBeUndefined()
    w.unmount()
  })

  it('FIX ROUND 4 (P1-3): the switch KEEPS keyboard focus through its flip. A disabled button drops focus to the body (the browser\u2019s focus fixup), so while the PUT is in flight the switch is NEVER disabled: it reads aria-disabled and aria-busy, the flip refuses the re-entry itself, and focus stands on it before, during and after', async () => {
    const { w, resolvePut } = await deferredFlip(optIn({ waiting: 1 }))
    const el = sw(w)!.element as HTMLButtonElement
    el.focus()
    expect(document.activeElement).toBe(el)
    await sw(w)!.trigger('click')
    await flushPromises()
    // in flight: busy for assistive tech, focusable, and still the focused element
    expect(el.disabled).toBe(false)
    expect(sw(w)!.attributes('aria-disabled')).toBe('true')
    expect(sw(w)!.attributes('aria-busy')).toBe('true')
    expect(document.activeElement).toBe(el)
    // the re-entry is refused by the flip itself: still one PUT
    await sw(w)!.trigger('click')
    await flushPromises()
    expect(calls().filter((c) => c.method === 'PUT')).toHaveLength(1)
    expect(document.activeElement).toBe(el)
    resolvePut({ data: { autoMerge: true, merged: 1, superseded: 0, skipped: 0, revoked: 0 } })
    await flushPromises()
    // answered: idle again, the word for its new state, and focus never left it
    expect(el.disabled).toBe(false)
    expect(sw(w)!.attributes('aria-disabled')).toBeUndefined()
    expect(sw(w)!.attributes('aria-busy')).toBeUndefined()
    expect(sw(w)!.text()).toBe('on')
    expect(document.activeElement).toBe(el)
    w.unmount()
  })
})

describe('a reader who cannot flip it (defects:read shows the switch, plugins:write flips it)', () => {
  it('FIX ROUND 4 (P2-7): the disabled switch\u2019s title is the REASON (never the action it cannot take), and aria-describedby links the consequence and the reason', async () => {
    const w = await mountSection({
      optIns: [optIn({ waiting: 2 })],
      profile: { kind: 'key', name: 'viewer-key', scopes: ['read:*'], projects: [] },
    })
    const s = sw(w)!
    expect(s.attributes('title')).toBe('Only a project admin can turn a plugin\u2019s switch.')
    expect(s.attributes('title')).not.toContain('Turn on')
    const ids = (s.attributes('aria-describedby') ?? '').split(' ').filter(Boolean)
    expect(ids).toHaveLength(2)
    expect(document.getElementById(ids[0]!)?.getAttribute('data-testid')).toBe('plugin-opt-in-consequence-rules.demo')
    expect(document.getElementById(ids[1]!)?.getAttribute('data-testid')).toBe('plugin-opt-in-reason-rules.demo')
    w.unmount()
    document.body.innerHTML = ''
  })

  it('an admin\u2019s switch is described by its consequence alone, and its title is the consequence (FIX ROUND 4, P2-7\u2019s other half)', async () => {
    const w = await mountSection({ optIns: [optIn({ waiting: 2 })] })
    const s = sw(w)!
    expect(s.attributes('title')).toBe('Turn on: the waiting proposals of this plugin merge at once')
    const ids = (s.attributes('aria-describedby') ?? '').split(' ').filter(Boolean)
    expect(ids).toHaveLength(1)
    expect(document.getElementById(ids[0]!)?.getAttribute('data-testid')).toBe('plugin-opt-in-consequence-rules.demo')
    w.unmount()
    document.body.innerHTML = ''
  })
  it('a viewer sees the switch disabled WITH its reason; the click never reaches the wire', async () => {
    const w = await mountSection({
      optIns: [optIn({ waiting: 2 })],
      profile: { kind: 'key', name: 'viewer-key', scopes: ['read:*'], projects: [] },
    })
    const s = sw(w)!
    expect((s.element as HTMLButtonElement).disabled).toBe(true)
    expect(s.attributes('aria-disabled')).toBe('true')
    const reason = w.find('[data-testid="plugin-opt-in-reason-rules.demo"]')
    expect(reason.exists()).toBe(true)
    expect(reason.text()).toBe('Only a project admin can turn a plugin\u2019s switch.')
    // the consequence still reads (the reader learns what the switch does)
    expect(w.find('[data-testid="plugin-opt-in-consequence-rules.demo"]').text()).toContain('2 proposals waiting')
    await s.trigger('click')
    await flushPromises()
    expect(calls().some((c) => c.method === 'PUT')).toBe(false)
  })

  it('the predicate mirrors plugins:write at the project plane (the admin\u2019s wildcard, the org owner\u2019s; never defects:write alone)', () => {
    expect(canFlipPluginRules({ kind: 'anonymous' } as never, 'p1')).toBe(true)
    expect(canFlipPluginRules({ kind: 'admin' } as never, 'p1')).toBe(true)
    // a project admin: the role expands to the flat wildcard on the project row
    expect(
      canFlipPluginRules({ kind: 'key', scopes: [], projects: [{ project: 'p1', roles: ['admin'], scopes: ['*'] }] } as never, 'p1'),
    ).toBe(true)
    // a maintainer carries project-settings:write and defects:write: never plugins:write
    expect(
      canFlipPluginRules(
        { kind: 'key', scopes: [], projects: [{ project: 'p1', roles: ['maintainer'], scopes: ['defects:write', 'project-settings:write'] }] } as never,
        'p1',
      ),
    ).toBe(false)
    // the explicit scope on the project row
    expect(
      canFlipPluginRules({ kind: 'key', scopes: [], projects: [{ project: 'p1', roles: [], scopes: ['plugins:write'] }] } as never, 'p1'),
    ).toBe(true)
    // the same scope on ANOTHER project grants nothing here
    expect(
      canFlipPluginRules({ kind: 'key', scopes: [], projects: [{ project: 'p2', roles: [], scopes: ['plugins:write'] }] } as never, 'p1'),
    ).toBe(false)
    // the content-blind org admin: named admin resources, no wildcard
    expect(canFlipPluginRules({ kind: 'key', scopes: ['keys:*', 'settings:*', 'users:*'], projects: [] } as never, 'p1')).toBe(false)
    expect(canFlipPluginRules(null, 'p1')).toBe(false)
  })
})

describe('the activity feed\u2019s labels (the six audit actions, product words)', () => {
  it('every action of design R-R7 carries a sentence-case label; an unknown action reads as itself', () => {
    expect(Object.keys(PATTERN_AUDIT_LABELS).sort()).toEqual([
      'pattern.accept',
      'pattern.auto_merge',
      'pattern.opt_in',
      'pattern.propose',
      'pattern.revoke',
      'plugin.rules_rejected',
    ])
    for (const [action, label] of Object.entries(PATTERN_AUDIT_LABELS)) {
      expect(label.length).toBeGreaterThan(0)
      expect(label).not.toContain('—')
      // sentence case: the first letter may be a capital, no ALL CAPS word
      expect(label).toBe(label.charAt(0).toUpperCase() + label.slice(1))
      expect(label).not.toBe(label.toUpperCase())
      expect(patternAuditLabel(action)).toBe(label)
    }
    expect(patternAuditLabel('something.else')).toBe('something.else')
  })
})

// ── the error copy by kind (openspec fix-error-copy-by-kind-everywhere, P2) ──
// The plugin switches' state reads its failure by KIND through the landed table
// under its what (the thrown value kept through the read's own catch): a network
// failure and a 401 keep the reachability hint; a 404 keeps the server's message
// and guidance. Mutants: M1 (the kind test inverted) and M2 (the hint restored on
// 5xx) red the 500 cell above; M3 (the read flattening its error to a message)
// reds its id line.
const { QUOTE_ID_HINT, REACHABILITY_HINT } = await import('@/lib/errorText')
const EC_ID = '4895250ed57b'

describe('the opt-in read\'s error state: the other kinds (fix-error-copy-by-kind-everywhere, P2)', () => {
  const KINDS: [string, unknown, { title: string; hint: string }][] = [
    ['a network failure', Object.assign(new ApiError(0, 'network', 'Testorama is unreachable'), { status: 0 }), { title: 'Testorama is unreachable', hint: REACHABILITY_HINT }],
    ['a 401', Object.assign(new ApiError(401, 'unauthorized', 'missing bearer'), { status: 401 }), { title: 'missing bearer', hint: REACHABILITY_HINT }],
    ['a 404', Object.assign(new ApiError(404, 'not-found', 'no such project "p1"'), { status: 404, guidance: 'create it first' }), { title: 'no such project "p1"', hint: 'create it first' }],
  ]
  for (const [kind, err, want] of KINDS) {
    it(`under ${kind} the switches' state reads the table's copy under its what`, async () => {
      const pinia = createPinia()
      mountedPinias.push(pinia)
      setActivePinia(pinia)
      useAuthStore(pinia).profile = { kind: 'anonymous' } as never
      apiMock.mockImplementation((path: string, o?: { method?: string }) => {
        if (path.endsWith('/custom-patterns/plugin-opt-ins') && (o?.method ?? 'GET') === 'GET') return Promise.reject(err)
        if (path.endsWith('/custom-patterns') && (o?.method ?? 'GET') === 'GET') return Promise.resolve({ data: proposals() })
        return Promise.resolve({ data: {} })
      })
      const w = mount(CustomPatternsSection, { props: { project: 'p1' }, global: { plugins: [pinia] }, attachTo: document.body })
      await flushPromises()
      await w.find('[data-testid="custom-patterns-toggle"]').trigger('click')
      await flushPromises()
      const box = w.find('[data-testid="plugin-opt-ins-error"]')
      expect(box.find('.state-title').text()).toBe(`Plugin switches unavailable: ${want.title}`)
      expect(box.find('.state-hint').text()).toBe(want.hint)
      expect(box.find('code.state-id').exists()).toBe(false)
      expect(box.text()).not.toContain('could not be loaded')
      w.unmount()
    })
  }
})

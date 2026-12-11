/**
 * MilestoneCombobox spec (add-analytics-foundations §4 item 3): the
 * combobox semantics on the run detail —
 *
 *   lazy       ZERO milestone fetches until the dropdown opens (the
 *              report page fires no extra request on mount)
 *   pick       POSTs the manual assignment (manual always wins)
 *   create     creates + assigns in one flow; a create that lands but
 *              fails to assign leaves the created milestone PICKABLE
 *              (cache updated) — retry never re-creates (409)
 *   clear      assigns '' — the server re-derives from the rules
 *   source     the badge shows manual | source; ABSENT milestone block
 *              (server detail without the field) renders the NEUTRAL
 *              "Milestone" placeholder — never "Unassigned" (the run
 *              may have a milestone we cannot see); explicit null is
 *              the only Unassigned
 *   409        an archived/iteration target keeps the dropdown open and
 *              shows the server's guidance
 *   degraded   a 404 (routes not mounted) states that plainly
 *   keys       THE KEYBOARD MODEL (fix-milestone-picker-keyboard-model, the
 *              last section: pins 1 to 8 with their mutants)
 */
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount as mountRaw } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  ApiError: class extends Error {},
}))

const MilestoneCombobox = (await import('@/components/milestones/MilestoneCombobox.vue')).default
import type { MilestoneItem, TestRunMilestone } from '@/api/types'
import TorPopover from '@/components/ui/TorPopover.vue'

const mst = (over: Partial<MilestoneItem> = {}): MilestoneItem => ({
  id: 'mst_open',
  projectId: 'demo',
  name: '1.4.0',
  kind: 'milestone',
  status: 'open',
  origin: 'manual',
  createdAt: 1,
  updatedAt: 1,
  runCount: 0,
  aliasCount: 0,
  openDefects: 0,
  verdict: '',
  verdictAt: 0,
  caseTotal: 0,
  caseFailed: 0,
  caseBroken: 0,
  caseKnown: 0,
  caseUnknown: 0,
  casePassed: 0,
  ...over,
})

function stubList(extra: MilestoneItem[] = []) {
  apiMock.mockImplementation(async (url: string, opts?: { method?: string; body?: unknown }) => {
    if (String(url).endsWith('/milestones') && (!opts?.method || opts.method === 'GET')) {
      return {
        data: [
          mst(),
          mst({ id: 'mst_arch', name: '1.0.0', status: 'archived' }),
          mst({ id: 'mst_iter', name: 'Sprint 12', kind: 'iteration' }),
          ...extra,
        ],
      }
    }
    return {}
  })
}

// every mount is unmounted at the test's end: a TorPopover closing mid-test holds
// its exit timer (TorPopover.vue:324 `exitTimer`, cleared on unmount at :404-407), and
// a wrapper that outlived the file let the timer fire after the environment was torn
// down (ReferenceError: document is not defined at layers.ts popInternal, the whole
// slice's 1 error attributed to this file)
const mounted: ReturnType<typeof mountRaw>[] = []
const mount = ((...a: Parameters<typeof mountRaw>) => {
  const w = mountRaw(...a)
  mounted.push(w)
  return w
}) as typeof mountRaw

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
  Element.prototype.scrollTo = () => {}
  Element.prototype.scrollIntoView = () => {}
})
afterEach(() => {
  for (const w of mounted.splice(0)) w.unmount()
  document.body.innerHTML = ''
})

async function openBox(w: ReturnType<typeof mount>) {
  await w.find('[data-testid="milestone-trigger"]').trigger('click')
  await flushPromises()
}

// S5: the dropdown rides TorPopover — its panel teleports to the
// layer container at the document level, so panel-content queries go
// through the DOCUMENT (the component root only holds the trigger)
const popEl = (sel: string) => document.querySelector(sel)
const popAll = (sel: string) => Array.from(document.querySelectorAll(sel))
const popText = (sel: string) => popEl(sel)?.textContent ?? ''
const popClick = (sel: string) => {
  popEl(sel)?.dispatchEvent(new MouseEvent('click', { bubbles: true, cancelable: true }))
}
/** typing into the teleported search input the native way */
async function typeInto(sel: string, value: string) {
  const input = popEl(sel) as HTMLInputElement | null
  if (!input) return
  input.value = value
  input.dispatchEvent(new Event('input', { bubbles: true }))
  await flushPromises()
}

describe('MilestoneCombobox', () => {
  it('fires ZERO milestone fetches on mount (lazy: the report page stays quiet)', async () => {
    stubList()
    mount(MilestoneCombobox, { props: { project: 'demo', testrunId: 'l1' }, attachTo: document.body })
    await flushPromises()
    expect(apiMock).not.toHaveBeenCalled()
  })

  it('shows the current name + source badge; the neutral unknown vs the explicit null', () => {
    const manual = mount(MilestoneCombobox, {
      props: { project: 'demo', testrunId: 'l1', milestone: { id: 'mst_open', name: '1.4.0', source: 'manual' } },
    })
    expect(manual.find('[data-testid="milestone-trigger"]').text()).toContain('1.4.0')
    expect(manual.find('.mst-src').text()).toBe('manual')
    const derived = mount(MilestoneCombobox, {
      props: { project: 'demo', testrunId: 'l1', milestone: { id: 'mst_open', name: '1.4.0', source: 'source' } },
    })
    expect(derived.find('.mst-src').text()).toBe('source')

    // ABSENT block (undefined: the server detail does not carry the
    // field) = UNKNOWN — never "Unassigned": a run that HAS a milestone
    // must not look unassignable-and-reassignable
    const bare = mount(MilestoneCombobox, { props: { project: 'demo', testrunId: 'l1' } })
    expect(bare.find('[data-testid="milestone-trigger"]').text()).toContain('Milestone')
    expect(bare.find('[data-testid="milestone-trigger"]').text()).not.toContain('Unassigned')
    expect(bare.find('.mst-src').exists()).toBe(false)

    // explicit null = known unassigned
    const none = mount(MilestoneCombobox, { props: { project: 'demo', testrunId: 'l1', milestone: null } })
    expect(none.find('[data-testid="milestone-trigger"]').text()).toContain('Unassigned')
    expect(none.find('.mst-src').exists()).toBe(false)
  })

  it('lists only assignable milestones (no iterations, no archived)', async () => {
    stubList()
    const w = mount(MilestoneCombobox, { props: { project: 'demo', testrunId: 'l1' }, attachTo: document.body })
    await openBox(w)
    const opts = popAll('[data-testid="mst-opt-milestone"]')
    expect(opts).toHaveLength(1)
    expect(opts[0]!.textContent ?? '').toContain('1.4.0')
  })

  it('picks a milestone: POSTs the manual assignment and emits', async () => {
    stubList()
    const posts: { url: string; body: Record<string, unknown> }[] = []
    apiMock.mockImplementation(async (url: string, opts?: { method?: string; body?: unknown }) => {
      if (String(url).endsWith('/milestones') && (!opts?.method || opts.method === 'GET')) {
        return { data: [mst()] }
      }
      if (opts?.method === 'POST') {
        posts.push({ url, body: (opts?.body ?? {}) as Record<string, unknown> })
        return {}
      }
      return {}
    })
    const w = mount(MilestoneCombobox, { props: { project: 'demo', testrunId: 'l1' }, attachTo: document.body })
    await openBox(w)
    popClick('[data-testid="mst-opt-milestone"]')
    await flushPromises()
    expect(posts).toHaveLength(1)
    expect(posts[0]!.url).toContain('/testruns/l1/milestone')
    expect(posts[0]!.body).toEqual({ milestoneId: 'mst_open' })
    expect(w.emitted('assigned')).toEqual([['mst_open']])
    // the panel leaves through TorPopover's 120ms exit fade — the OPEN
    // panel is what must be gone
    expect(document.querySelector('.tor-pop:not(.tor-pop-closing) [data-testid="milestone-pop"]')).toBeNull()
  })

  it('creates a new milestone and assigns it (one flow)', async () => {
    apiMock.mockImplementation(async (url: string, opts?: { method?: string; body?: unknown }) => {
      if (String(url).endsWith('/milestones') && opts?.method === 'POST') {
        return { data: mst({ id: 'mst_new', name: (opts?.body as { name: string }).name }) }
      }
      if (String(url).endsWith('/milestones')) return { data: [] }
      return {}
    })
    const w = mount(MilestoneCombobox, { props: { project: 'demo', testrunId: 'l1' }, attachTo: document.body })
    await openBox(w)
    await typeInto('[data-testid="milestone-search"]', '1.6.0')
    const create = popEl('[data-testid="mst-opt-create"]')
    expect(create?.textContent ?? '').toContain('1.6.0')
    popClick('[data-testid="mst-opt-create"]')
    await flushPromises()
    const post = apiMock.mock.calls.find((c) => (c[1] as { method?: string })?.method === 'POST')
    expect(String(post?.[0])).toContain('/milestones')
    expect(w.emitted('assigned')).toEqual([['mst_new']])
  })

  it('keeps a created-but-unassigned milestone pickable: the retry assigns, it never re-creates (no duplicate 409)', async () => {
    let created = 0
    let assignAttempts = 0
    let assignFails = true
    apiMock.mockImplementation(async (url: string, opts?: { method?: string; body?: unknown }) => {
      if (String(url).endsWith('/milestones') && opts?.method === 'POST' && !String(url).includes('/testruns/')) {
        created++
        return { data: mst({ id: 'mst_new', name: '1.6.0' }) }
      }
      if (String(url).includes('/testruns/l1/milestone')) {
        assignAttempts++
        if (assignFails) {
          throw Object.assign(new Error('write conflict, retry'), { status: 409, guidance: 'the assignment did not land; pick the milestone again' })
        }
        return {}
      }
      if (String(url).endsWith('/milestones')) return { data: [] } // the list cache starts EMPTY
      return {}
    })
    const w = mount(MilestoneCombobox, { props: { project: 'demo', testrunId: 'l1' }, attachTo: document.body })
    await openBox(w)
    await typeInto('[data-testid="milestone-search"]', '1.6.0')
    await flushPromises()
    popClick('[data-testid="mst-opt-create"]')
    await flushPromises()
    // create landed, assign failed: dropdown open, guidance visible
    expect(created).toBe(1)
    expect(popEl('[data-testid="milestone-pop"]')).toBeTruthy()
    expect(popText('[data-testid="milestone-action-error"]')).toContain('pick the milestone again')
    // the created milestone is now cached and pickable under its name
    await typeInto('[data-testid="milestone-search"]', '1.6.0')
    await flushPromises()
    expect(popEl('[data-testid="mst-opt-create"]')).toBeNull()
    const opt = popEl('[data-testid="mst-opt-milestone"]')
    expect(opt?.textContent ?? '').toContain('1.6.0')
    // the retry ASSIGNS the created id — no second create POST
    assignFails = false
    popClick('[data-testid="mst-opt-milestone"]')
    await flushPromises()
    expect(created).toBe(1)
    expect(assignAttempts).toBe(2)
    expect(w.emitted('assigned')).toEqual([['mst_new']])
  })

  it('clears: assigns "" (the server re-derives) and emits the empty id', async () => {
    apiMock.mockImplementation(async (url: string, opts?: { method?: string; body?: unknown }) => {
      if (String(url).endsWith('/milestones')) return { data: [mst()] }
      if (opts?.method === 'POST') return {}
      return {}
    })
    const w = mount(MilestoneCombobox, {
      props: { project: 'demo', testrunId: 'l1', milestone: { id: 'mst_open', name: '1.4.0', source: 'manual' } },
      attachTo: document.body,
    })
    await openBox(w)
    popClick('[data-testid="mst-opt-clear"]')
    await flushPromises()
    const assign = apiMock.mock.calls.find((c) => String(c[0]).includes('/testruns/l1/milestone'))
    expect(assign?.[1]?.body).toEqual({ milestoneId: '' })
    expect(w.emitted('assigned')).toEqual([['']])
  })

  it('keeps the dropdown open with the guidance on a 409 (archived target)', async () => {
    apiMock.mockImplementation(async (url: string, opts?: { method?: string }) => {
      if (String(url).endsWith('/milestones')) return { data: [mst()] }
      if (opts?.method === 'POST') {
        throw Object.assign(new Error('milestone mst_open is archived'), {
          status: 409,
          guidance: 'archived milestones take no new assignments; merge runs into an open/released milestone instead',
        })
      }
      return {}
    })
    const w = mount(MilestoneCombobox, { props: { project: 'demo', testrunId: 'l1' }, attachTo: document.body })
    await openBox(w)
    popClick('[data-testid="mst-opt-milestone"]')
    await flushPromises()
    expect(popEl('[data-testid="milestone-pop"]')).toBeTruthy()
    expect(popText('[data-testid="milestone-action-error"]')).toContain('merge runs into')
    expect(w.emitted('assigned')).toBeUndefined()
  })

  it('states the unmounted-API case plainly on a 404 (degraded, never a dead spinner)', async () => {
    apiMock.mockRejectedValue(Object.assign(new Error('not found'), { status: 404 }))
    const w = mount(MilestoneCombobox, { props: { project: 'demo', testrunId: 'l1' }, attachTo: document.body })
    await openBox(w)
    expect(popText('[data-testid="milestone-load-error"]')).toContain('not mounted')
  })

  it('navigates by keyboard and commits on Enter', async () => {
    stubList()
    apiMock.mockImplementation(async (url: string, opts?: { method?: string; body?: unknown }) => {
      if (String(url).endsWith('/milestones')) return { data: [mst()] }
      if (opts?.method === 'POST') return {}
      return {}
    })
    const w = mount(MilestoneCombobox, { props: { project: 'demo', testrunId: 'l1' }, attachTo: document.body })
    await openBox(w)
    const search = popEl('[data-testid="milestone-search"]')
    search?.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowDown', bubbles: true }))
    search?.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
    await flushPromises()
    expect(w.emitted('assigned')).toEqual([['mst_open']])
  })

  it('the panel is a dialog over ONE named listbox of presentational items; a Tab on the trigger enters the filter field (fix-listbox-hosts-kind)', async () => {
    stubList()
    const w = mount(MilestoneCombobox, { props: { project: 'demo', testrunId: 'l1' }, attachTo: document.body })
    await openBox(w)
    const trigger = w.find('[data-testid="milestone-trigger"]')
    // the panel by its own class: the field carries a role of its own since the
    // keyboard model (role="combobox"), so `closest('[role]')` stops there
    const panel = popEl('[data-testid="milestone-search"]')!.closest('.tor-pop') as HTMLElement
    expect(panel.getAttribute('role')).toBe('dialog')
    expect(panel.getAttribute('aria-label')).toBe('Milestone')
    expect(trigger.attributes('aria-haspopup')).toBe('dialog')
    const lists = panel.querySelectorAll('[role="listbox"]')
    expect(lists).toHaveLength(1)
    expect(lists[0]!.tagName).toBe('UL')
    expect(lists[0]!.getAttribute('aria-label')).toBe('Milestones')
    const opts = Array.from(panel.querySelectorAll('[role="option"]'))
    expect(opts.length).toBeGreaterThan(0)
    for (const o of opts) expect(o.closest('[role="listbox"]')).toBe(lists[0])
    const lis = Array.from(panel.querySelectorAll('li'))
    expect(lis.length).toBeGreaterThan(0)
    for (const li of lis) expect(li.getAttribute('role')).toBe('presentation')
    ;(trigger.element as HTMLElement).focus()
    const ev = new KeyboardEvent('keydown', { key: 'Tab', bubbles: true, cancelable: true })
    trigger.element.dispatchEvent(ev)
    await flushPromises()
    expect(ev.defaultPrevented).toBe(true)
    expect(document.activeElement).toBe(popEl('[data-testid="milestone-search"]'))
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

describe('the cursor\'s option steps its meta to the secondary tier (fix-l21-muted-words-on-class-fills, the muted-on-fill law L21)', () => {
  const FILE = 'src/components/milestones/MilestoneCombobox.vue'
  it('the step-up rule .mst-opt.hi .mst-opt-meta names --color-text-secondary; the plain .mst-opt-meta keeps --color-text-muted (no hover part: the cursor\'s row IS the hover)', () => {
    const css = styleText(FILE)
    expect(ruleColor(css, '.mst-opt.hi .mst-opt-meta'), 'the cursor\'s row').toBe('var(--color-text-secondary)')
    expect(ruleColor(css, '.mst-opt-meta'), 'a plain option keeps the muted token').toBe('var(--color-text-muted)')
  })
  it('the step-up stands alone as one rule of one selector (the scanner\'s step-up shape)', () => {
    const raw = readFileSync(join(import.meta.dirname, '..', FILE), 'utf8').replace(/\/\*[\s\S]*?\*\//g, '')
    expect(raw).toMatch(/^\.mst-opt\.hi \.mst-opt-meta \{/m)
  })
})

// ── fix-milestone-picker-keyboard-model (design 5: pins 1 to 8 and the
// mutants that red them; pin 9's guards are the standing cells above,
// unedited): THE FIELD HOLDS FOCUS, THE ARROWS WALK THE OPTIONS AND THE FIELD
// NAMES ITS CURSOR. THE JSdom FORM (the design's hazard 1): jsdom walks no
// Tab, so the cells dispatch the keydown ON the field and read
// `defaultPrevented` and the trigger after the fade; the landing cell reads
// `document.activeElement` after the click (the outcome, never the order).
// The descendant is compared with the selected option's id (a relation),
// never a literal index: the row ids are the options' own (hazard 4). The
// lazy answer is DEFERRED until after the open (hazard 2); the repeated Enter
// is DISPATCHED with `repeat: true` (hazard 8). ON THE TIP (`bf3202af`), RED:
// the landing (the panel holds focus after the click), the Tab reach (a Tab on
// the field is not intercepted: the options are tabbable), the combobox's set,
// home, the settle, the held Enter and the press. ───────────────────────────

const K_FIELD = '[data-testid="milestone-search"]'
const K_PANEL = '.tor-pop'
const K_LIST = '[role="listbox"]'
const kField = () => popEl(K_FIELD) as HTMLInputElement | null
const kPanel = () => popEl(K_PANEL) as HTMLElement | null
const kOptions = () => popAll('[role="option"]') as HTMLElement[]
const kNames = () => kOptions().map((o) => (o.querySelector('.mst-opt-name')?.textContent ?? '').trim())
const kTriggerExpanded = (w: ReturnType<typeof mount>) => w.find('[data-testid="milestone-trigger"]').attributes('aria-expanded')
/** the exit fade of the engine's close, and a margin */
const kFade = () => new Promise((r) => setTimeout(r, 200))

const K_ROWS: MilestoneItem[] = [
  mst(),
  mst({ id: 'mst_s43', name: 'Sprint 43' }),
  mst({ id: 'mst_s44', name: 'Sprint 44' }),
  mst({ id: 'mst_r15', name: 'Release 1.5' }),
]
const K_ASSIGNED = { id: 'mst_open', name: '1.4.0', source: 'manual' } satisfies TestRunMilestone

type KWrite = { url: string; body: Record<string, unknown> }
/** the list answers what `list` returns (a deferred promise while a cell
 *  holds the lazy answer back: hazard 2); every write is recorded; a create
 *  answers `mst_created` under the name it was asked for */
function kApi(list: () => Promise<MilestoneItem[]>, onList?: () => void) {
  const writes: KWrite[] = []
  let lists = 0
  apiMock.mockImplementation(async (url: string, opts?: { method?: string; body?: unknown }) => {
    const u = String(url)
    if (opts?.method === 'POST') {
      const body = (opts?.body ?? {}) as Record<string, unknown>
      writes.push({ url: u, body })
      if (u.endsWith('/milestones')) return { data: mst({ id: 'mst_created', name: String(body.name) }) }
      return {}
    }
    if (u.endsWith('/milestones')) {
      lists++
      onList?.()
      return { data: await list() }
    }
    return {}
  })
  return {
    writes,
    lists: () => lists,
    assigns: () => writes.filter((w) => w.url.includes('/testruns/')).map((w) => w.body),
    creates: () => writes.filter((w) => w.url.endsWith('/milestones')).map((w) => w.body),
  }
}

function kDeferred() {
  let release!: (rows: MilestoneItem[]) => void
  let reject!: (err: Error) => void
  const promise = new Promise<MilestoneItem[]>((res, rej) => {
    release = res
    reject = rej
  })
  return { promise, release, reject }
}

type KFact = {
  role: string | null
  autocomplete: string | null
  controls: string | null
  expanded: string | null
  descendant: string | null
  list: boolean
  listId: string | null
  /** the ids of the options reading aria-selected="true" */
  selected: string[]
  options: { id: string; name: string; kind: string; tabindex: string | null; selected: boolean }[]
  focus: 'field' | 'panel' | 'other'
}

/** the picker's state as facts, read from the document (the panel teleports) */
function kFacts(): KFact {
  const f = kField()
  const sel = kOptions().filter((o) => o.getAttribute('aria-selected') === 'true').map((o) => o.id)
  return {
    role: f?.getAttribute('role') ?? null,
    autocomplete: f?.getAttribute('aria-autocomplete') ?? null,
    controls: f?.getAttribute('aria-controls') ?? null,
    expanded: f?.getAttribute('aria-expanded') ?? null,
    descendant: f?.getAttribute('aria-activedescendant') ?? null,
    list: !!popEl(K_LIST),
    listId: popEl(K_LIST)?.id ?? null,
    selected: sel,
    options: kOptions().map((o) => ({
      id: o.id,
      name: (o.querySelector('.mst-opt-name')?.textContent ?? '').trim(),
      kind: o.dataset.testid ?? '',
      tabindex: o.getAttribute('tabindex'),
      selected: o.getAttribute('aria-selected') === 'true',
    })),
    focus: document.activeElement === f ? 'field' : document.activeElement === kPanel() ? 'panel' : 'other',
  }
}
const kDesc = (f: KFact): string =>
  `rows [${f.options.map((o) => `${o.name}${o.selected ? '*' : ''}`).join(' | ')}] descendant ${JSON.stringify(f.descendant)} selected ${JSON.stringify(f.selected)} expanded ${JSON.stringify(f.expanded)} list ${f.list}`

/** the field is the combobox: its role, its autocomplete, the listbox it controls */
function expectCombobox(at: string, expanded: boolean): void {
  const f = kFacts()
  expect.soft(f.role, `${at}: the field reads role="combobox"`).toBe('combobox')
  expect.soft(f.autocomplete, `${at}: the field reads aria-autocomplete="list"`).toBe('list')
  expect.soft(f.controls, `${at}: the field names the listbox it controls`).toBeTruthy()
  if (f.list) expect.soft(f.controls, `${at}: aria-controls is the listbox's own id`).toBe(f.listId)
  expect.soft(f.expanded, `${at}: aria-expanded reads ${expanded ? 'true (the listbox is under the panel)' : 'false (no listbox is under the panel)'}`).toBe(expanded ? 'true' : 'false')
}

/** THE RELATION (hazard 4): the cursor rests on the option named `name`:
 *  exactly one option reads aria-selected="true", it is that option, and the
 *  field's aria-activedescendant is THAT option's id */
function expectCursorOn(name: string, at: string): void {
  const f = kFacts()
  expect.soft(f.list, `${at}: the listbox is under the panel (${kDesc(f)})`).toBe(true)
  expect.soft(f.options.map((o) => o.name), `${at}: the listed options`).toContain(name)
  const sel = f.options.filter((o) => o.selected)
  expect.soft(f.selected, `${at}: exactly one option reads aria-selected="true" (${kDesc(f)})`).toHaveLength(1)
  expect.soft(sel[0]?.name ?? null, `${at}: the selected option is "${name}" (${kDesc(f)})`).toBe(name)
  expect.soft(f.descendant, `${at}: the field names the selected option's id (${kDesc(f)})`).toBe(sel[0]?.id ?? '__nothing selected__')
}

/** the cursor rests nowhere: the field names nothing and no option is selected */
function expectCursorNowhere(at: string): void {
  const f = kFacts()
  expect.soft(f.descendant, `${at}: the field names no descendant (${kDesc(f)})`).toBeNull()
  expect.soft(f.selected, `${at}: no option reads selected (${kDesc(f)})`).toEqual([])
}

/** a keydown dispatched ON the field (where the landing put focus) */
function kKey(key: string, init: KeyboardEventInit = {}): KeyboardEvent {
  const ev = new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true, ...init })
  kField()?.dispatchEvent(ev)
  return ev
}
/** a search typed up to `value` (a letter at a time: each call one letter more) */
async function kType(value: string): Promise<void> {
  await typeInto(K_FIELD, value)
}
/** close through the trigger's own click, past the exit fade */
async function kClose(w: ReturnType<typeof mount>): Promise<void> {
  await w.find('[data-testid="milestone-trigger"]').trigger('click')
  await kFade()
}

describe('the keyboard model: the field holds focus, the arrows walk the options, the field names its cursor (fix-milestone-picker-keyboard-model, pins 1 to 8)', () => {
  it('pin 1: the open lands on the filter field (a click: focus rests on the field; on the tip the engine panel took it back)', async () => {
    kApi(async () => K_ROWS)
    const w = mount(MilestoneCombobox, { props: { project: 'demo', testrunId: 'l1' }, attachTo: document.body })
    await openBox(w)
    expect(kPanel(), 'the panel is up').toBeTruthy()
    // the outcome, never the order (hazard 1)
    expect(kFacts().focus, 'focus rests on the filter field').toBe('field')
  })

  it('pin 2: the options are no tab stops: every row carries tabindex -1 and an id of its own, the list none; a Tab on the field is intercepted (K3: the field is the panel one tabbable) and the panel is gone after the fade', async () => {
    kApi(async () => K_ROWS)
    const w = mount(MilestoneCombobox, { props: { project: 'demo', testrunId: 'l1', milestone: K_ASSIGNED }, attachTo: document.body })
    await openBox(w)
    // the facts first: an assigned run lists the clear row and the four milestones
    expect(kNames()).toEqual(['Unassigned', '1.4.0', 'Sprint 43', 'Sprint 44', 'Release 1.5'])
    for (const o of kOptions()) {
      expect.soft(o.getAttribute('tabindex'), `the row "${(o.querySelector('.mst-opt-name')?.textContent ?? '').trim()}" is no tab stop`).toBe('-1')
      expect.soft(o.id, 'every row carries an id the field can name').not.toBe('')
    }
    expect.soft(new Set(kOptions().map((o) => o.id)).size, 'no two rows share an id').toBe(kOptions().length)
    expect.soft(popEl(K_LIST)?.hasAttribute('tabindex'), 'the list carries no tabindex').toBe(false)
    // the engine's own reader, mirrored: the tabbable candidates under the panel
    const tabbables = Array.from(kPanel()!.querySelectorAll<HTMLElement>('a[href], button, input, select, textarea, [tabindex]')).filter((el) => el.getAttribute('tabindex') !== '-1' && !el.matches(':disabled'))
    expect.soft(tabbables, 'the field is the panel one tabbable control').toEqual([kField()])
    kField()!.focus()
    const tab = kKey('Tab')
    expect.soft(tab.defaultPrevented, 'a Tab on the field is intercepted: the field is the panel last tabbable, so K3 closes').toBe(true)
    await kFade()
    expect.soft(kTriggerExpanded(w), 'the panel is gone after the fade').toBe('false')
  })

  it('pin 3: the field is the combobox that names its cursor: the descendant equals the one selected option id, moves with the arrows and the hover, and is absent with the cursor nowhere', async () => {
    kApi(async () => K_ROWS)
    const w = mount(MilestoneCombobox, { props: { project: 'demo', testrunId: 'l1' }, attachTo: document.body })
    await openBox(w)
    expect(kNames(), 'the listed options').toEqual(['1.4.0', 'Sprint 43', 'Sprint 44', 'Release 1.5'])
    expectCombobox('at open', true)
    expectCursorNowhere('at open (an unassigned run: the cursor rests nowhere)')
    // the reference is kept while the listbox is away: the list appears, and the field controls IT
    const controls = kFacts().controls
    kKey('ArrowDown')
    await flushPromises()
    expectCursorOn('1.4.0', 'ArrowDown from nowhere takes the first')
    kKey('ArrowDown')
    await flushPromises()
    expectCursorOn('Sprint 43', 'ArrowDown again')
    // the pointer's hover moves the cursor to the option under it (the fourth listed)
    kOptions()[3]!.dispatchEvent(new MouseEvent('mouseenter'))
    await flushPromises()
    expectCursorOn('Release 1.5', 'the pointer enters its row')
    expect.soft(kFacts().controls, 'aria-controls keeps naming the listbox').toBe(controls)
    // a search drops the hovered row: the descendant follows the cursor onto a row that IS under the panel (a stale reference reds axe critical)
    await kType('1.4')
    expect(kNames(), 'the search lists its match and the create option (the name is no exact match)').toEqual(['1.4.0', '1.4'])
    expectCursorOn('1.4.0', 'after a search that dropped the hovered row: the first milestone matched')
    const named = kFacts().descendant
    expect.soft(named ? document.getElementById(named) : null, 'the descendant resolves to an element under the document').toBeTruthy()
  })

  it('pin 4: an assigned run FIRST open (the lazy answer deferred until after the open): nowhere while the list loads, then the cursor on the current row, named and selected; Enter writes that same milestone and closes', async () => {
    const d = kDeferred()
    const api = kApi(() => d.promise)
    const w = mount(MilestoneCombobox, { props: { project: 'demo', testrunId: 'l1', milestone: K_ASSIGNED }, attachTo: document.body })
    await openBox(w)
    expect(api.lists(), 'the lazy load is asked once at the open').toBe(1)
    expectCursorNowhere('the first open, the list still to load')
    kKey('Enter')
    await flushPromises()
    expect.soft(api.writes, 'Enter is quiet while nothing is named').toEqual([])
    expect.soft(kTriggerExpanded(w), 'the picker stays open').toBe('true')
    d.release(K_ROWS)
    await flushPromises()
    expect(kNames(), 'the answer lists the clear row and the four milestones').toEqual(['Unassigned', '1.4.0', 'Sprint 43', 'Sprint 44', 'Release 1.5'])
    expectCombobox('the lazy answer landed', true)
    expectCursorOn('1.4.0', 'the lazy answer landed: the cursor on the current assignment option')
    kKey('Enter')
    await flushPromises()
    expect(api.assigns(), 'Enter writes the current milestone (the manual source: a pick, the current option alike)').toEqual([{ milestoneId: 'mst_open' }])
    expect(w.emitted('assigned')).toEqual([['mst_open']])
    // the panel leaves through the engine 120ms exit fade: the OPEN panel is what must be gone
    expect(document.querySelector('.tor-pop:not(.tor-pop-closing) [data-testid="milestone-pop"]')).toBeNull()
  })

  it('pin 4: an unassigned run opens with its rows cached (a second open): nothing named, no option selected, Enter is quiet and the run stays unassigned', async () => {
    const api = kApi(async () => K_ROWS)
    const w = mount(MilestoneCombobox, { props: { project: 'demo', testrunId: 'l1' }, attachTo: document.body })
    await openBox(w)
    expectCursorNowhere('the first open of an unassigned run')
    await kClose(w)
    await openBox(w)
    expect(api.lists(), 'the second open reads the cached rows (no second fetch)').toBe(1)
    expectCombobox('the second open (the rows cached)', true)
    expectCursorNowhere('the second open of an unassigned run: the cursor rests nowhere')
    kKey('Enter')
    await flushPromises()
    expect.soft(api.writes, 'Enter is quiet: nothing is written').toEqual([])
    expect.soft(kTriggerExpanded(w), 'the picker stays open').toBe('true')
  })

  it('pin 4 (the master ruling on round 3 second gap): the home runs on a CACHED open too: an assigned run second open names its own row at once, though the cursor stood on another row when the picker closed', async () => {
    const api = kApi(async () => K_ROWS)
    const w = mount(MilestoneCombobox, { props: { project: 'demo', testrunId: 'l1', milestone: K_ASSIGNED }, attachTo: document.body })
    await openBox(w)
    expectCursorOn('1.4.0', 'the first open, the answer landed')
    kKey('ArrowDown')
    await flushPromises()
    expectCursorOn('Sprint 43', 'the cursor walked off the run own row')
    await kClose(w)
    await openBox(w)
    expect(api.lists(), 'the second open reads the cached rows').toBe(1)
    expectCursorOn('1.4.0', 'the second open (the rows cached): the run own row, at once')
    kKey('Enter')
    await flushPromises()
    expect(api.assigns(), 'Enter writes the run own milestone').toEqual([{ milestoneId: 'mst_open' }])
  })

  it('pin 5: the cursor belongs to an option across a search, typed and cleared a letter at a time: its option while matched (at its new place), else the first milestone matched, else the create option (Enter creates and assigns); never the clear option by the search hand', async () => {
    const api = kApi(async () => K_ROWS)
    const w = mount(MilestoneCombobox, { props: { project: 'demo', testrunId: 'l1', milestone: K_ASSIGNED }, attachTo: document.body })
    await openBox(w)
    expectCursorOn('1.4.0', 'at open (home)')
    const neverClear = (at: string): void => {
      const f = kFacts()
      expect.soft(f.options.filter((o) => o.selected).map((o) => o.kind), `${at}: never the clear option by the search own hand`).not.toContain('mst-opt-clear')
    }
    // "4" matches 1.4.0, Sprint 43 and Sprint 44: its option is matched, at its new place (the clear row left with the search)
    await kType('4')
    expect(kNames(), '"4" lists the three matches and the create option').toEqual(['1.4.0', 'Sprint 43', 'Sprint 44', '4'])
    expectCursorOn('1.4.0', '"4": its option while matched')
    neverClear('"4"')
    // "43" matches Sprint 43 alone: its option left the list, the cursor rests on the first milestone matched
    await kType('43')
    expect(kNames(), '"43" lists its match and the create option').toEqual(['Sprint 43', '43'])
    expectCursorOn('Sprint 43', '"43": the first milestone matched, not the create option')
    neverClear('"43"')
    // cleared a letter at a time: "4" keeps Sprint 43 matched; "" is home or nowhere for a listed option: the cursor stays on its option, never the clear row
    await kType('4')
    expectCursorOn('Sprint 43', 'cleared to "4": its option while matched')
    await kType('')
    expect(kNames(), 'cleared: the list at rest').toEqual(['Unassigned', '1.4.0', 'Sprint 43', 'Sprint 44', 'Release 1.5'])
    expectCursorOn('Sprint 43', 'cleared: its option is still listed')
    neverClear('cleared')
    // a name matching no milestone, a letter at a time: the create option, a new one at each letter
    for (const typed of ['z', 'zz', 'zzz']) {
      await kType(typed)
      expect(kNames(), `"${typed}" lists the create option alone`).toEqual([typed])
      expectCursorOn(typed, `"${typed}": the create option`)
    }
    kKey('Enter')
    await flushPromises()
    expect(api.creates(), 'Enter on the create option creates the milestone').toEqual([{ name: 'zzz' }])
    expect(api.assigns(), '... and assigns it').toEqual([{ milestoneId: 'mst_created' }])
    expect(w.emitted('assigned')).toEqual([['mst_created']])
  })

  it('pin 6: the arrows walk every listed option: from nowhere ArrowDown takes the first and ArrowUp the last; the walk wraps; the cursor row is scrolled into view; a REPEATED arrow still walks', async () => {
    kApi(async () => K_ROWS)
    const w = mount(MilestoneCombobox, { props: { project: 'demo', testrunId: 'l1' }, attachTo: document.body })
    await openBox(w)
    const names = kNames()
    expect(names).toEqual(['1.4.0', 'Sprint 43', 'Sprint 44', 'Release 1.5'])
    const n = names.length
    expectCursorNowhere('at open')
    const scrolled: Element[] = []
    const scroll = vi.spyOn(Element.prototype, 'scrollIntoView').mockImplementation(function (this: Element) {
      scrolled.push(this)
    })
    try {
      kKey('ArrowDown')
      await flushPromises()
      expectCursorOn(names[0]!, 'ArrowDown from nowhere takes the first')
      expect.soft(scrolled, 'the cursor row is scrolled into view').toEqual([kOptions()[0]!.closest('li')])
      for (let i = 1; i < n; i++) kKey('ArrowDown')
      await flushPromises()
      expectCursorOn(names[n - 1]!, 'the walk reaches the last option')
      expect.soft(scrolled[scrolled.length - 1], 'the last row scrolled into view').toBe(kOptions()[n - 1]!.closest('li'))
      kKey('ArrowDown')
      await flushPromises()
      expectCursorOn(names[0]!, 'the walk wraps from the last to the first')
      kKey('ArrowUp')
      await flushPromises()
      expectCursorOn(names[n - 1]!, 'the walk wraps from the first to the last')
      // a REPEATED ArrowDown (the key held) still walks: the repeat guard reads Enter alone
      kKey('ArrowUp', { repeat: true })
      await flushPromises()
      expectCursorOn(names[n - 2]!, 'a repeated ArrowUp still walks (the arrows keep their repeat)')
    } finally {
      scroll.mockRestore()
    }
    // ArrowUp from nowhere takes the LAST (the run switcher shape): a fresh open rests the cursor nowhere
    await kClose(w)
    await openBox(w)
    expectCursorNowhere('a fresh open (the rows cached)')
    kKey('ArrowUp')
    await flushPromises()
    expectCursorOn(names[n - 1]!, 'ArrowUp from nowhere takes the last')
  })

  it('pin 6: a repeated Enter keydown (Enter held from the trigger own activation) commits nothing; the Enter that follows commits the cursor option', async () => {
    const api = kApi(async () => K_ROWS)
    const w = mount(MilestoneCombobox, { props: { project: 'demo', testrunId: 'l1' }, attachTo: document.body })
    await openBox(w)
    kKey('ArrowDown')
    await flushPromises()
    expectCursorOn('1.4.0', 'the cursor on a row')
    kKey('Enter', { repeat: true })
    await flushPromises()
    expect.soft(api.writes, 'the held Enter commits nothing').toEqual([])
    expect.soft(kTriggerExpanded(w), 'the picker stays open').toBe('true')
    expectCursorOn('1.4.0', 'the cursor is where it was')
    kKey('Enter')
    await flushPromises()
    expect(api.assigns(), 'the Enter that follows commits the cursor option').toEqual([{ milestoneId: 'mst_open' }])
  })

  it('pin 7: a pointer press on the picker content but the field keeps the field focus: a cancelled mousedown on the list own box and on the content own padding beside it; the field own press keeps its default; a row press commits as Enter does', async () => {
    const api = kApi(async () => K_ROWS)
    const w = mount(MilestoneCombobox, { props: { project: 'demo', testrunId: 'l1' }, attachTo: document.body })
    await openBox(w)
    expect(kNames()).toEqual(['1.4.0', 'Sprint 43', 'Sprint 44', 'Release 1.5'])
    const press = (el: Element): boolean => {
      const ev = new MouseEvent('mousedown', { bubbles: true, cancelable: true })
      el.dispatchEvent(ev)
      return ev.defaultPrevented
    }
    // the default of a mousedown is the focus move (to the scroller, to the engine panel): cancelled on the content, kept on the field
    expect.soft(press(popEl(K_LIST)!), 'a press on the list own box (the gap between two rows is its) keeps the field focus').toBe(true)
    expect.soft(press(popEl('[data-testid="milestone-pop"]')!), 'a press on the content own padding beside the list keeps the field focus').toBe(true)
    expect.soft(press(kField()!), 'the field own press keeps its default (the caret, the selection)').toBe(false)
    expect.soft(kFacts().focus, 'focus is still on the field').toBe('field')
    // a row press: the focus move cancelled, the click still commits
    expect.soft(press(kOptions()[0]!), 'a press on a row does not move focus off the field').toBe(true)
    popClick('[data-testid="mst-opt-milestone"]')
    await flushPromises()
    expect(api.assigns(), 'the row press commits it as Enter does').toEqual([{ milestoneId: 'mst_open' }])
  })

  it('pin 8: no listbox under the panel while the list loads (an assigned run first load: the clear option held, no row): expanded false, nothing named, the arrows and Enter quiet; a name typed during the load names nothing until the listbox appears', async () => {
    const d = kDeferred()
    const api = kApi(() => d.promise)
    const w = mount(MilestoneCombobox, { props: { project: 'demo', testrunId: 'l1', milestone: K_ASSIGNED }, attachTo: document.body })
    await openBox(w)
    expect.soft(kFacts().list, 'no listbox is under the panel').toBe(false)
    expect.soft(popEl('[data-testid="mst-opt-clear"]'), 'the clear option the picker holds renders no row').toBeNull()
    expectCombobox('during the load', false)
    expectCursorNowhere('during the load')
    kKey('ArrowDown')
    kKey('Enter')
    await flushPromises()
    expectCursorNowhere('ArrowDown and Enter during the load')
    expect.soft(api.writes, 'nothing is written: the assignment untouched').toEqual([])
    expect.soft(kTriggerExpanded(w), 'the picker stays open').toBe('true')
    await kType('43')
    expect.soft(popEl('[data-testid="mst-opt-create"]'), 'a name typed during the load: the create option held renders no row').toBeNull()
    expectCombobox('a name typed during the load', false)
    expectCursorNowhere('a name typed during the load')
    d.release(K_ROWS)
    await flushPromises()
    expect(kNames(), 'the answer landed under the search').toEqual(['Sprint 43', '43'])
    expectCombobox('the answer landed', true)
    expectCursorOn('Sprint 43', 'the answer landed under the search: the first milestone matched')
  })

  it('pin 8: a failed load (an assigned run): the error note, expanded false, nothing named; ArrowDown, a typed name and Enter leave the cursor nowhere and the assignment untouched; a reopen retries the load and the answer hands the cursor home', async () => {
    let failing = true
    const api = kApi(async () => {
      if (failing) throw Object.assign(new Error('the list is away'), { status: 500 })
      return K_ROWS
    })
    const w = mount(MilestoneCombobox, { props: { project: 'demo', testrunId: 'l1', milestone: K_ASSIGNED }, attachTo: document.body })
    await openBox(w)
    expect(popEl('[data-testid="milestone-load-error"]'), 'the error note').toBeTruthy()
    expectCombobox('after a failed load', false)
    expectCursorNowhere('after a failed load (the clear option held, no row)')
    kKey('ArrowDown')
    expectCursorNowhere('ArrowDown after a failed load')
    await kType('zzz')
    expect.soft(popEl('[data-testid="mst-opt-create"]'), 'a name typed after a failed load renders no row').toBeNull()
    expectCombobox('a name typed after a failed load', false)
    expectCursorNowhere('a name typed after a failed load')
    kKey('Enter')
    await flushPromises()
    expect.soft(api.writes, 'nothing is written: no blind create, the assignment untouched').toEqual([])
    expect.soft(kTriggerExpanded(w), 'the picker stays open').toBe('true')
    // the reopen retries the load (ensureLoaded) and the answer hands the cursor home
    await kClose(w)
    failing = false
    await openBox(w)
    expect(api.lists(), 'the reopen asked the list again').toBe(2)
    expectCombobox('the reopen: the answer landed', true)
    expectCursorOn('1.4.0', 'the reopen: the answer hands the cursor home')
  })

  it('pin 8: a project without an assignable milestone (an unassigned run): the empty note, expanded false, nothing named, the arrows and Enter quiet; a name typed on the empty note raises the listbox with the create option alone: named, the one selected, Enter creates and assigns; the letter removed, the listbox falls', async () => {
    const api = kApi(async () => [])
    const w = mount(MilestoneCombobox, { props: { project: 'demo', testrunId: 'l1' }, attachTo: document.body })
    await openBox(w)
    expect(popText('.mst-note'), 'the empty note').toContain('No milestones yet')
    expectCombobox('the empty note', false)
    expectCursorNowhere('the empty note')
    kKey('ArrowDown')
    kKey('ArrowUp')
    kKey('Enter')
    await flushPromises()
    expectCursorNowhere('the arrows and Enter on the empty note')
    expect.soft(api.writes, 'nothing is written').toEqual([])
    await kType('first')
    expect(kNames(), 'the create row raised on the empty note').toEqual(['first'])
    expectCombobox('the create row raised', true)
    expectCursorOn('first', 'the create row raised on the empty note: named, the one selected')
    // the reverse edge: the letter removed, the listbox falls with it ("listed exactly while its row is rendered")
    await kType('')
    expectCombobox('the name removed', false)
    expectCursorNowhere('the name removed')
    await kType('first')
    expectCursorOn('first', 'the create row raised again')
    kKey('Enter')
    await flushPromises()
    expect(api.creates(), 'Enter creates the milestone').toEqual([{ name: 'first' }])
    expect(api.assigns(), '... and assigns it').toEqual([{ milestoneId: 'mst_created' }])
    expect(w.emitted('assigned')).toEqual([['mst_created']])
  })

  it('pin 8 (round 3 precision): a run assigned a milestone that is not listed (archived): the clear-only LISTBOX is under the panel, expanded true, the cursor nowhere by home, Enter quiet; the walk alone reaches the clear option', async () => {
    const api = kApi(async () => [mst({ status: 'archived' })])
    const w = mount(MilestoneCombobox, { props: { project: 'demo', testrunId: 'l1', milestone: K_ASSIGNED }, attachTo: document.body })
    await openBox(w)
    expect(kNames(), 'the clear row alone').toEqual(['Unassigned'])
    expectCombobox('the clear-only listbox', true)
    expectCursorNowhere('a run whose milestone is not listed: the cursor rests nowhere')
    kKey('Enter')
    await flushPromises()
    expect.soft(api.writes, 'Enter is quiet').toEqual([])
    kKey('ArrowDown')
    await flushPromises()
    expectCursorOn('Unassigned', 'the walk alone reaches the clear option')
  })
})

// ── THE HOST PASSES THE ENGINE's SHIFT (openspec fix-phone-tier-report-and-
//    picker-defects, item 5 / design 5; the design-system mobile panel widths
//    law: "the prop is the host's to pass") ──────────────────────────────────
//
// THE FINDING (measured on the tip, cont/item5-audit-panels): at 390, both
// themes, the report head's milestone combobox's panel read [72, 422] — 32px
// past the RIGHT edge — and the document widened to 422 (three report
// surfaces). The engine's shift is its documented opt-in; this host passed
// none. The journey (audit-phone-panels.e2e.ts) reads the panel's box.
describe('the milestone combobox passes the popover engine\'s shiftIntoView (Law L38\'s edge clause)', () => {
  it('the host\'s TorPopover reads shiftIntoView true', () => {
    stubList()
    const w = mount(MilestoneCombobox, { props: { project: 'demo', testrunId: 'l1' }, attachTo: document.body })
    const pop = w.findComponent(TorPopover)
    expect(pop.exists(), 'the combobox rides TorPopover').toBe(true)
    expect(pop.props('shiftIntoView')).toBe(true)
    // AND a stable width: the engine measures once, at the card's first placed
    // frame (measured frame by frame: this card 306 wide at 70ms, 350 at 88ms
    // as its rows land — the shift read the inside box and the growth
    // overhung); the width it settles at today, given by the host, makes the
    // one measure read the box the card keeps
    expect(pop.props('width')).toBe(350)
  })
})


// ── fix-house-picker-models-2 in the milestone picker (design 3 and 4; pins 6, 15): THE MODEL under an IME's key
// (the picker names the key in no code: the guard, tip-green) and THE SETTLE's SCROLL (openspec design-system "The
// cursor's row is seen wherever the cursor settles": the milestone picker's own block ties the scroll to the arrows
// and stands as written; the new requirement widens it to the open's home and every settle of the listed rows, never
// to the cursor's state: the hover writes it). jsdom lays nothing out: the scroll is read as the stubbed
// `scrollIntoView`'s call on the cursor's row, once per settle, AFTER its row renders (hazard 4: the lazy first open
// scrolls when the answer LANDS, never in the open's watcher; a call moved ahead of the rows reads no element).
describe('fix-house-picker-models-2: the model under an IME\'s key; the settle\'s scroll (pins 6, 15)', () => {
  it('PIN 6 (unit, the model; tip-green): an isComposing Escape dispatched on the field leaves the picker OPEN, its typed text kept and its cursor unmoved; a REAL Escape closes it', async () => {
    kApi(async () => K_ROWS)
    const w = mount(MilestoneCombobox, { props: { project: 'demo', testrunId: 'l1', milestone: K_ASSIGNED }, attachTo: document.body })
    await openBox(w)
    await kType('s')
    expectCursorOn('Sprint 43', '"s" typed: the cursor on the first milestone matched')
    const before = kFacts()
    kKey('Escape', { isComposing: true })
    await flushPromises()
    await kFade()
    expect(kPanel(), 'the picker stands under the IME\'s Escape, past the fade (the model: no local handler)').toBeTruthy()
    expect(kField()?.value, 'its typed text kept').toBe('s')
    expect(kFacts().descendant, 'its cursor unmoved').toBe(before.descendant)
    kKey('Escape')
    await flushPromises()
    await kFade()
    expect(kPanel(), 'a REAL Escape closes the picker (the stack\'s own listener)').toBeNull()
  })

  it('PIN 15 (unit): the lazy answer landing on an ASSIGNED run scrolls the run\'s own row into view ONCE, after the rows exist (never before: the first load stubs no call until the rows land); a search typed and cleared alike, once per settle', async () => {
    const d = kDeferred()
    kApi(() => d.promise)
    const scrolled: Element[] = []
    const scroll = vi.spyOn(Element.prototype, 'scrollIntoView').mockImplementation(function (this: Element) {
      scrolled.push(this)
    })
    try {
      const w = mount(MilestoneCombobox, { props: { project: 'demo', testrunId: 'l1', milestone: K_ASSIGNED }, attachTo: document.body })
      await openBox(w)
      expect(kFacts().list, 'no listbox under the panel while the list loads').toBe(false)
      expect(scrolled, 'nothing scrolled before the rows exist (the scroll run in the open\'s watcher or before the lazy rows render reads nothing)').toEqual([])
      d.release(K_ROWS)
      await flushPromises()
      expectCursorOn('1.4.0', 'the answer landed: the cursor on the run\'s own row (its home)')
      expect(scrolled.length, 'one call for the settle that landed the rows (the settle\'s scroll dropped reds here)').toBe(1)
      const own = kOptions().find((o) => o.getAttribute('aria-selected') === 'true')!
      expect(scrolled[0], 'on the cursor\'s row: the list item of the run\'s own option, rendered (the assigned run lists its clear option first: the cursor\'s row is read, never counted)').toBe(own.closest('li'))
      expect(scrolled[0]?.isConnected, 'the row is in the document').toBe(true)
      await kType('s')
      expectCursorOn('Sprint 43', '"s" typed: the cursor on the first milestone matched')
      expect(scrolled.length, 'one call for that settle').toBe(2)
      expect(scrolled[1], 'on the row the settle rests on').toBe(kOptions().find((o) => o.getAttribute('aria-selected') === 'true')!.closest('li'))
      await kType('')
      expectCursorOn('Sprint 43', 'cleared: the cursor stays on its option while that one is still listed (the run switcher\'s law)')
      expect(scrolled.length, 'one call for the cleared search').toBe(3)
      expect(scrolled[2], 'on the row the cursor rests on').toBe(kOptions().find((o) => o.getAttribute('aria-selected') === 'true')!.closest('li'))
    } finally {
      scroll.mockRestore()
    }
  })
})

// ── fix-narrow-tier-overflow, item 2 (design 1.2, P2.1): THE MILESTONE ROW
// CARRIES ITS WHOLE NAME IN TITLE. THE FINDING (design 0, item 2): a
// 97-character name showed 236 px of 614 at 1440 and at 390, and neither the
// row nor its name span carried a title (the trigger's was whole):
// `.mst-opt-name` is ellipsized and the option row never took one. THE RULING:
// each milestone row carries `:title="opt.name"` (the house's pattern for an
// ellipsis: the table's name cell, the trigger, the id's full id); the create
// and clear rows carry none (their text is the reader's typed name or
// "Unassigned": never cut). The accessible name is already the row's text:
// the title serves the sighted pointer. THE MUTANTS: m2-a the title dropped;
// m2-b the title bound on the name span (the row's is the one tooltip).
// ──────────────────────────────────────────────────────────────────────
describe('the milestone row carries its whole name in title (fix-narrow-tier-overflow, item 2; P2.1)', () => {
  it('P2.1: a long and a short milestone listed: each milestone ROW\'s title is its name and its name span carries none; the create and clear rows carry no title', async () => {
    const LONG = 'Release 2.0 the platform migration with the rebuilt ingestion pipeline and the new report anatomy'
    expect(LONG.length, 'the fixture\'s long name is 97 characters').toBe(97)
    stubList([mst({ id: 'mst_long', name: LONG })])
    // an assigned run: the clear row stands on the list at the open
    const w = mount(MilestoneCombobox, { props: { project: 'demo', testrunId: 'l1', milestone: { id: 'mst_open', name: '1.4.0', source: 'manual' } }, attachTo: document.body })
    await openBox(w)
    const milestoneRows = popAll('[data-testid="mst-opt-milestone"]')
    expect(milestoneRows.map((r) => r.querySelector('.mst-opt-name')?.textContent?.trim()), 'the short and the long milestone are listed').toEqual(['1.4.0', LONG])
    for (const r of milestoneRows) {
      const name = r.querySelector('.mst-opt-name')?.textContent?.trim()
      expect(r.getAttribute('title'), `the ROW's title is the whole name (${name?.slice(0, 24)}…)`).toBe(name)
      expect(r.querySelector('.mst-opt-name')?.hasAttribute('title'), 'the name span carries no title of its own: the row\'s is the one tooltip (m2-b binds it here)').toBe(false)
    }
    const clear = popEl('[data-testid="mst-opt-clear"]')
    expect(clear, 'the clear row stands on an assigned run\'s list').toBeTruthy()
    expect(clear!.hasAttribute('title'), 'the clear row carries no title (its text, "Unassigned", is never cut)').toBe(false)
    // the create row: a typed name no milestone matches
    await typeInto('[data-testid="milestone-search"]', 'zzz brand-new')
    const create = popEl('[data-testid="mst-opt-create"]')
    expect(create?.textContent ?? '', 'the create row is raised').toContain('zzz brand-new')
    expect(create!.hasAttribute('title'), 'the create row carries no title (its text is the reader\'s own typed name)').toBe(false)
  })
})

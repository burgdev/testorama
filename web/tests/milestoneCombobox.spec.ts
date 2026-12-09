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
import type { MilestoneItem } from '@/api/types'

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
    const panel = popEl('[data-testid="milestone-search"]')!.closest('[role]') as HTMLElement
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

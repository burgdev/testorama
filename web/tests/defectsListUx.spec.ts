/**
 * defectsListUx (openspec fix-defect-list-ux — the owner's six asks,
 * 2026-11-21): the registry row anatomy, the ONE shared list-active
 * style, the group-by rail, the merge-stray title law, and the
 * test-cases badges.
 *
 *   ask 1  THE ROW: line 1 the [DFC-XXYYZZ] badge chip + the facts,
 *          line 2 the title (the owner's own order)
 *   ask 2  THE ACTIVE STATE: the selected row wears the ONE shared
 *          .tor-row-on class (base.css — the test-selection law) with
 *          the row's own status accent bound inline
 *   ask 3  GROUP BY: a button rail when space allows (the tree-rail
 *          pattern); the dropdown stays as the narrow fallback
 *   ask 4  THE MERGE-STRAY: a suggestion's title derives from the
 *          occurrence's message head (trace head standing in), NEVER
 *          a bare id hash — the repro is the owner's own report: a
 *          post-merge suggestion titled `6922e4af09851e6435cf5b12`
 *          (the raw 32-hex suggestion id cut to 24)
 *   ask 5  TEST CASES UNDER A DEFECT: the CASE- short badge + the
 *          case name + the hierarchy path, never a bare 26-char id
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({ api: (...a: unknown[]) => apiMock(...a) }))

const routerPush = vi.fn()
const routerReplace = vi.fn()
vi.mock('vue-router', async (importOriginal) => {
  const real = await importOriginal<typeof import('vue-router')>()
  return {
    ...real,
    useRoute: () => ({ params: { project: 'p1' }, query: {} }),
    useRouter: () => ({ push: routerPush, replace: routerReplace }),
  }
})

import DefectsView from '@/views/DefectsView.vue'
import type { Mute } from '@/api/types'
import type { SignatureDefect, SignatureSuggestion } from '@/components/defects/signature'
import { suggestionTitle } from '@/components/defects/registryRows'

/** source text of the shared stylesheet (vitest stubs CSS imports —
 *  read the bytes straight off disk, the defectsFrameV3/scrollLaw
 *  `src()` precedent) */
function src(rel: string): string {
  return readFileSync(fileURLToPath(new URL(rel, import.meta.url)), 'utf8')
}
const baseCss = src('../src/styles/base.css')

const now = Date.now()

function defect(id: string, title: string, state: string, over: Partial<SignatureDefect> = {}): SignatureDefect {
  return {
    id,
    projectId: 'p1',
    title,
    state,
    category: 'assert',
    createdBy: 'tester',
    createdAt: now - 100_000,
    updatedAt: now - 10_000,
    occurrences: 4,
    lastOccurrenceAt: now - 20_000,
    caseCount: 2,
    ...over,
  } as SignatureDefect
}

/** the owner's merge-stray shapes: the suggestion minted from a
 *  broken, message-less failure (the exact post-merge census row) */
const suggestions: SignatureSuggestion[] = [
  {
    // empty message, a trace that carries the shape: the TRACE head
    // is the title (this row titled itself 6922e4af… before the fix)
    id: '6922e4af09851e6435cf5b12aaabbbcccddd',
    projectId: 'p1',
    kind: 'fingerprint',
    caseId: 'ce00372f83b629e2cdb29bc54',
    resultId: 'r-broken',
    category: 'product',
    state: 'open',
    sampleStatus: 'broken',
    sampleMessage: '',
    sampleTrace: 'at loginflow.submit (/build/flows/login.ts:42:7)\n    at runner.js:100',
    occurrences: 1,
    firstSeenAt: now - 3_600_000,
    lastSeenAt: now - 60_000,
  } as SignatureSuggestion,
  {
    // leading blank lines: the first NON-EMPTY line is the head
    id: 'sug-blankhead',
    projectId: 'p1',
    kind: 'fingerprint',
    caseId: 'case-1',
    resultId: 'r-blank',
    category: 'assert',
    state: 'open',
    sampleStatus: 'failed',
    sampleMessage: '\n\nTimeoutError: waiting for selector button',
    sampleTrace: '',
    occurrences: 2,
    firstSeenAt: now - 3_600_000,
    lastSeenAt: now - 60_000,
  } as SignatureSuggestion,
  {
    // nothing at all: the honest floor names the shape
    id: 'sug-bare',
    projectId: 'p1',
    kind: 'fingerprint',
    caseId: 'case-2',
    resultId: 'r-bare',
    category: 'product',
    state: 'open',
    sampleStatus: 'broken',
    sampleMessage: '',
    sampleTrace: '',
    occurrences: 1,
    firstSeenAt: now - 3_600_000,
    lastSeenAt: now - 60_000,
  } as SignatureSuggestion,
]

const mutes: Mute[] = [
  {
    id: 'mu-1',
    projectId: 'p1',
    caseId: 'ce00372f83b629e2cdb29bc54',
    caseName: 'ui/smoke',
    reason: 'known flake',
    createdBy: 'tester',
    createdAt: now - 500_000,
  } as Mute,
]

const openDefects: SignatureDefect[] = [
  defect('dfc_01AAAAAAAAAAAAAAAAA1', 'login 500s', 'known', { matchSource: 'computed' }),
]
const closedDefects: SignatureDefect[] = [defect('dfc_01BBBBBBBBBBBBBBBBBB2', 'old assert', 'verified')]

function env<T>(data: T[], total: number) {
  return { data, page: { limit: data.length, offset: 0, total } }
}

/** the detail body with the owner's exact case-link shapes: a
 *  broken-result case (name only, no dotted full name — the row that
 *  used to render its bare 26-char id) and a dotted-hierarchy case */
function detailBody(d: SignatureDefect) {
  return {
    data: {
      defect: d,
      links: [
        { caseId: 'ce00372f83b629e2cdb29bc54', fullName: '', name: 'ui/smoke', createdAt: now - 40_000 },
        {
          caseId: 'cd9b26cfd2ecadd0ecea31afa',
          fullName: 'com.demo.api.LoginTimeoutTest.loginTimeout',
          name: 'api/login/timeout',
          createdAt: now - 30_000,
        },
      ],
      occurrences: [],
      resolutionPolicy: { policy: { mode: 'occurrence', n: 3, withinDays: 0 }, source: 'default', fields: {} },
    },
  }
}

beforeEach(() => {
  document.body.innerHTML = ''
  Element.prototype.scrollTo = () => {}
  apiMock.mockReset()
  apiMock.mockImplementation((path: string, opts?: { method?: string; params?: Record<string, string> }) => {
    const method = opts?.method ?? 'GET'
    const state = opts?.params?.state
    if (path.endsWith('/triage/queue') && method === 'GET') return Promise.resolve(env(suggestions, 3))
    if (path.endsWith('/defects') && method === 'GET') {
      if (state === 'closed') return Promise.resolve(env(closedDefects, 1))
      return Promise.resolve(env(openDefects, 1))
    }
    if (path.endsWith('/mutes') && method === 'GET') return Promise.resolve(env(mutes, 1))
    if (path.endsWith('/defects/timeline') && method === 'GET') return Promise.resolve({ data: {} })
    const m = /\/defects\/([^/]+)$/.exec(path)
    if (m && method === 'GET') {
      const d = [...openDefects, ...closedDefects].find((x) => x.id === m![1])
      return Promise.resolve(detailBody(d ?? openDefects[0]!))
    }
    return Promise.reject(new Error(`unmocked ${method} ${path}`))
  })
})

async function mountDefects() {
  const pinia = createPinia()
  setActivePinia(pinia)
  const wrapper = mount(DefectsView, {
    global: {
      plugins: [pinia],
      components: { RouterLink: { props: ['to'], template: '<a><slot /></a>' } },
    },
    attachTo: document.body,
  })
  await flushPromises()
  return wrapper
}

afterEach(() => {
  document.body.innerHTML = ''
})

// ── ask 4: the merge-stray title law (red-first: the hash repro) ─────────────

describe('ask 4: a suggestion titles from its message head, never a bare hash', () => {
  it('the pure law: message head, trace head standing in, the honest floor', () => {
    // the owner's exact report: an empty-message broken result
    expect(suggestionTitle({ sampleMessage: '', sampleTrace: 'at x.go:1', sampleStatus: 'broken' })).toBe('at x.go:1')
    // leading blank lines are not a title
    expect(suggestionTitle({ sampleMessage: '\n\nboom', sampleStatus: 'failed' })).toBe('boom')
    // nothing at all: the shape is named (sentence case), a hash
    // never is; the CASE badge form appends so two empty-message
    // strays never collide on one title (review fix round 2)
    expect(suggestionTitle({ sampleMessage: '', sampleTrace: '', sampleStatus: 'broken' })).toBe(
      'Broken result with no message',
    )
    expect(suggestionTitle({ sampleMessage: '', sampleTrace: '', sampleStatus: 'failed', caseId: 'ce00372f83b629e2cdb29bc54' })).toBe(
      'Failed result with no message · CASE-B29BC54',
    )
  })

  it('the registry row: the empty-message suggestion renders its trace head, not the 24-hex id', async () => {
    const w = await mountDefects()
    const row = w.find('[data-suggestion="6922e4af09851e6435cf5b12aaabbbcccddd"]')
    expect(row.exists()).toBe(true)
    const title = row.find('.dname').text()
    expect(title).toContain('at loginflow.submit')
    // never the bare hash the owner stared at
    expect(title).not.toContain('6922e4af')
    // the honest floor rides the nothing-at-all row (sentence case +
    // the CASE badge, so colliding strays stay tellable-apart)
    const bare = w.find('[data-suggestion="sug-bare"] .dname').text()
    expect(bare).toBe('Broken result with no message · case-2')
    w.unmount()
  })

  it('the search covers the trace head (a trace-titled suggestion is findable)', async () => {
    const w = await mountDefects()
    // the ONE bar: the word commits as its own title~= chip, and the
    // client pass keeps a suggestion whose TRACE holds it
    const input = w.find('[data-testid="filter-input"]')
    await input.setValue('loginflow.submit')
    await input.trigger('keydown', { key: 'Enter' })
    await flushPromises()
    expect(w.find('[data-suggestion="6922e4af09851e6435cf5b12aaabbbcccddd"]').exists()).toBe(true)
    expect(w.find('[data-suggestion="sug-bare"]').exists()).toBe(false)
    w.unmount()
  })
})

// ── ask 1: the row anatomy ────────────────────────────────────────────────────

describe('ask 1: the row (badge chip + facts line 1, title line 2)', () => {
  it('line 1 carries the DFC badge chip and the facts; line 2 the title', async () => {
    const w = await mountDefects()
    const row = w.find('[data-defect="dfc_01AAAAAAAAAAAAAAAAA1"]')
    // the row is TorListRow's (add-ui-page-anatomy task 2.B): two lines
    // by the host's recipe (status · id · meta · counts, then title)
    expect(row.classes()).toContain('tor-list-row')
    expect(row.classes()).toContain('tor-list-row-tall')
    const lines = row.findAll('.tor-list-row-line')
    expect(lines).toHaveLength(2)
    const line1 = lines[0]!
    const line2 = lines[1]!
    // the badge chip: the ULID display law's short form + the full id
    // in the title (never raw text, never a wrapping id)
    const chip = line1.find('.idc')
    expect(chip.text()).toBe('DFC-AAAAAA1')
    expect(chip.attributes('title')).toBe('dfc_01AAAAAAAAAAAAAAAAA1')
    // the facts ride line 1 with the badge
    const facts = line1.find('.facts').text()
    expect(facts).toContain('Open')
    expect(facts).toContain('4×')
    expect(facts).toContain('last seen')
    // the title is line 2's reading line
    expect(line2.find('.dname').text()).toBe('login 500s')
    w.unmount()
  })

  it('a suggestion carries its SUG- chip as the line-1 identity mark (the ULID law)', async () => {
    const w = await mountDefects()
    const line1 = w.find('[data-suggestion="sug-bare"] .tor-list-row-line')
    // fix-suggestion-lifecycle S2: queue rows mint sug_ ids; the chip is
    // prefix + last 7, the full id rides the title
    expect(line1.find('.idc').exists()).toBe(true)
    // and no kind chip beside it: a plain suggestion's confirm creates a
    // defect (openspec simplify-defects-list, R1)
    expect(line1.find('.kind').exists()).toBe(false)
    w.unmount()
  })

  it('a nameless mute reads its CASE badge as the title (the ULID law, never twice)', async () => {
    const w = await mountDefects()
    const row = w.find('[data-mute="mu-1"]')
    // mu-1 HAS a case name: the badge leads line 1, the name line 2
    expect(row.findAll('.tor-list-row-line')[0]!.find('.idc').text()).toBe('CASE-B29BC54')
    expect(row.findAll('.tor-list-row-line')[1]!.find('.dname').text()).toBe('ui/smoke')
    w.unmount()
  })
})

// ── ask 2: the ONE shared list-active style ───────────────────────────────────

describe('ask 2: the selected row wears the shared list-active style', () => {
  it('opening a row adds .tor-row-on with the row-status accent bound inline', async () => {
    const w = await mountDefects()
    const row = w.find('[data-defect="dfc_01AAAAAAAAAAAAAAAAA1"]')
    expect(row.classes()).not.toContain('tor-row-on')
    await row.find('.dopen').trigger('click')
    await flushPromises()
    const sel = w.find('[data-defect="dfc_01AAAAAAAAAAAAAAAAA1"]')
    expect(sel.classes()).toContain('tor-row-on')
    // the known state's own tone colors the accent (the tree's law);
    // fix-defect-icon-system §2a: the Open lane rides the FAILED tone
    // (one lane, one red) — never the salmon broken of result statuses
    expect(sel.attributes('style')).toContain('--tor-row-accent')
    expect(sel.attributes('style')).toContain('var(--color-status-failed-bg)')
    expect(sel.attributes('style')).not.toContain('var(--color-status-broken-bg)')
    w.unmount()
  })

  it("the law outranks scoped rules (the review fix round): the band ships at 0,3,0 and the selected-hover at 0,4,0 — Vue's [data-v] attribute puts every consumer's single class at 0,2,0 and its :hover at 0,3,0, and a 0,2,0 tie loses on injection order", () => {
    // the band rides the TRIPLE class (0,3,0: above scoped background
    // resets like ChangeList's / ReportCompareView's)
    expect(baseCss).toContain('.tor-row-on.tor-row-on.tor-row-on {')
    expect(baseCss).toContain('background: var(--color-row-bg-selected)')
    // the accent bar is now a LAYER (add-design-system S1b, §5.1.7 the
    // composition law): --tor-row-mark is declared on .tor-row-on
    // (tokens.css) and painted by the ONE composed box-shadow rule,
    // whose row arm carries the SAME TRIPLE class (0,3,0) — a focused
    // selected row composes ring + bar instead of the ring erasing
    // the bar (the old single-declaration pin, superseded by DESIGN.md
    // §5.1.7). THE LAYER ORDER (S1b fix round, review finding 2):
    // box-shadow paints the FIRST layer on top, so the order is
    // row-mark, ring, elev — the selection bar stays visible above
    // the inset ring's left 2px on a focused selected row
    expect(baseCss).toContain(
      'box-shadow: var(--tor-row-mark, 0 0 #0000), var(--tor-ring, 0 0 #0000), var(--tor-elev, 0 0 #0000)',
    )
    expect(baseCss).toMatch(/:focus-visible,\n\.tor-elev,\n\.tor-row-on\.tor-row-on\.tor-row-on\s*\{/)
    // the selected row's hover reads the family's selected-hover (0,4,0:
    // above scoped hovers — a selected row never falls back to the
    // plain hover tint under the cursor)
    expect(baseCss).toContain('.tor-row-on.tor-row-on.tor-row-on:hover {')
    expect(baseCss).toContain('background: var(--color-row-bg-selected-hover)')
    // the losing plain forms are gone (0,1,0/0,2,0 lost the cascade;
    // line-anchored so the triple form's tail does not match)
    expect(baseCss).not.toMatch(/^\.tor-row-on:hover\s*\{/m)
    expect(baseCss).not.toMatch(/^\.tor-row-on\s*\{/m)
  })
})

// ── ask 3: the group-by control (one trigger in the quick slot, D9) ───────────

describe('ask 3: the Group by control (unify-defects-runs-anatomy, D9)', () => {
  it('the quick slot holds one control reading "Group by: None"; its picker lists the three keys and No grouping; a pick regroups (unify-defects-runs-look, Q2)', async () => {
    const w = await mountDefects()
    expect(w.find('[data-testid="registry-group-rail"]').exists()).toBe(false)
    const ctl = w.find('.tor-filter-bar-quick [data-testid="registry-group"]')
    expect(ctl.exists()).toBe(true)
    expect(ctl.attributes('aria-label')).toBe('Group by: None')
    await w.find('[data-testid="registry-group-add"]').trigger('click')
    await flushPromises()
    const labels = [...document.querySelectorAll('[data-testid="registry-group-add-list"] .tgp-name')].map((n) => n.textContent)
    expect(labels).toEqual(['No grouping', 'Status', 'Category', 'Test case'])
    ;(document.querySelector('[data-testid="registry-group-add-field-status"]') as HTMLElement).click()
    await flushPromises()
    await new Promise((r) => setTimeout(r, 180)) // the panel's 120ms exit fade
    await flushPromises()
    expect(w.find('[data-group="suggested"]').exists()).toBe(true)
    expect(w.find('[data-testid="registry-group"]').attributes('aria-label')).toBe('Group by: Status')
    w.unmount()
  })
})

// ── ask 5: the test-cases badges under a defect ───────────────────────────────

describe('ask 5: the defect test cases carry the CASE badge, name and hierarchy', () => {
  it('the cases tab: CASE- badge + name (the broken-result shape) and dotted hierarchy', async () => {
    const w = await mountDefects()
    await w.find('[data-defect="dfc_01AAAAAAAAAAAAAAAAA1"] .dopen').trigger('click')
    await flushPromises()
    await w.find('[data-testid="detail-tab-testcases"]').trigger('click')
    await flushPromises()
    const tab = w.find('[data-testid="cases-tab"]')
    // the owner's exact case: ce00372f83b629e2cdb29bc54 rendered bare
    // before; now the badge chip + the case's own name
    const bare = tab.find('[data-case="ce00372f83b629e2cdb29bc54"]')
    expect(bare.exists()).toBe(true)
    expect(bare.find('.cid').text()).toBe('CASE-B29BC54')
    expect(bare.find('.cid').attributes('title')).toBe('ce00372f83b629e2cdb29bc54')
    expect(bare.find('.dname-case').text()).toBe('ui/smoke')
    // a slash name reads WHOLE (no fragmented path)
    expect(bare.find('.cpath').exists()).toBe(false)
    // the dotted full name splits leaf / hierarchy path
    const dotted = tab.find('[data-case="cd9b26cfd2ecadd0ecea31afa"]')
    expect(dotted.find('.dname-case').text()).toBe('loginTimeout')
    expect(dotted.find('.cpath').text()).toBe('com.demo.api.LoginTimeoutTest')
    w.unmount()
  })

  it('P20 (fix-product-follow-ups-batch-3, item 6): base.css .tor-row-on.tor-row-on.tor-row-on:hover sits inside @media (hover: hover) while base .tor-row-on sits outside', () => {
    const css = baseCss.replace(/\/\*[\s\S]*?\*\//g, '')
    const hoverBlocks: string[] = []
    let outside = ''
    let i = 0
    while (i < css.length) {
      const m = /@media\s*\(hover:\s*hover\)\s*\{/g
      m.lastIndex = i
      const hit = m.exec(css)
      if (!hit) {
        outside += css.slice(i)
        break
      }
      outside += css.slice(i, hit.index)
      let depth = 1
      let j = hit.index + hit[0].length
      while (j < css.length && depth > 0) {
        if (css[j] === '{') depth++
        else if (css[j] === '}') depth--
        j++
      }
      hoverBlocks.push(css.slice(hit.index + hit[0].length, j - 1))
      i = j
    }
    const inside = hoverBlocks.join('\n')
    expect(inside, '.tor-row-on.tor-row-on.tor-row-on:hover sits inside @media (hover: hover)').toContain(
      '.tor-row-on.tor-row-on.tor-row-on:hover {',
    )
    expect(outside, 'no bare .tor-row-on...:hover outside @media (hover: hover)').not.toContain(
      '.tor-row-on.tor-row-on.tor-row-on:hover',
    )
    expect(outside, 'base .tor-row-on sits outside @media (hover: hover)').toContain(
      '.tor-row-on.tor-row-on.tor-row-on {',
    )
    expect(inside, 'base .tor-row-on must not sit inside @media (hover: hover)').not.toContain(
      '.tor-row-on.tor-row-on.tor-row-on {',
    )
  })
})

// ── the error copy by kind (openspec fix-error-copy-by-kind-everywhere, P2) ──
// The registry's load error reads its failure by KIND through the landed table
// (the thrown value kept, the copy derived — `useErrorCopy`): a 500 with the
// shared sentence reads "Defects unavailable: server error (500)", shows the id
// whole, never the opaque sentence nor the API key hint; a network failure and
// a 401 keep the reachability hint; a 404 keeps the server's message and
// guidance. The filter-parse 400 stays inline in the filter bar, as before.
// Mutants: M1 (the kind test inverted) and M2 (the hint restored on 5xx) red the
// 500 leg; M3 (a host flattening its message) reds the id line.
const { QUOTE_ID_HINT, REACHABILITY_HINT } = await import('@/lib/errorText')
const EC_ID = '4895250ed57b'
const EC_SENTENCE = `internal error; quote correlation id ${EC_ID} when reporting this`
/** a thrown value the kind table reads: the status duck-typed on an Error */
const ecThrown = (status: number, message: string, guidance?: string) =>
  Object.assign(new Error(message), { status, code: 'x', ...(guidance ? { guidance } : {}) })
const EC_KINDS: [string, unknown, { title: string; hint: string; id?: string }][] = [
  ['a 500 with the shared sentence', ecThrown(500, EC_SENTENCE), { title: 'server error (500)', hint: QUOTE_ID_HINT, id: EC_ID }],
  ['a network failure', ecThrown(0, 'Testorama is unreachable'), { title: 'Testorama is unreachable', hint: REACHABILITY_HINT }],
  ['a 401', ecThrown(401, 'missing bearer'), { title: 'missing bearer', hint: REACHABILITY_HINT }],
  ['a 404', ecThrown(404, 'no such project "x"', 'create it first'), { title: 'no such project "x"', hint: 'create it first' }],
]
/** the alert's copy under the host's `what`: the title, the id line whole, the hint, the API key named under no kind but network and auth */
function ecExpectByKind(w: ReturnType<typeof mountDefects> extends Promise<infer R> ? R : never, what: string, want: { title: string; hint: string; id?: string }) {
  const alert = w.find('.state[role="alert"]')
  expect(alert.exists(), 'the error state renders').toBe(true)
  expect(alert.find('.state-title').text()).toBe(`${what}: ${want.title}`)
  expect(alert.find('.state-hint').text()).toBe(want.hint)
  const id = alert.find('code.state-id')
  if (want.id) {
    expect(id.exists(), 'the id line').toBe(true)
    expect(id.text()).toBe(want.id)
    expect(id.attributes('title')).toBe(want.id)
    expect(alert.find('.state-ref').text().replace(/\s+/g, ' ').trim()).toBe(`Correlation id ${want.id}`)
  } else {
    expect(id.exists(), 'no id line under this kind').toBe(false)
  }
  if (want.hint !== REACHABILITY_HINT) expect(alert.text()).not.toContain('API key')
  expect(alert.text()).not.toContain('internal error;')
  expect(alert.find('button.retry').exists()).toBe(true)
}

describe('DefectsView: the error copy by kind (fix-error-copy-by-kind-everywhere, P2)', () => {
  for (const [kind, err, want] of EC_KINDS) {
    it(`the registry under ${kind} reads the table's copy under its what`, async () => {
      const base = apiMock.getMockImplementation()!
      apiMock.mockImplementation((path: string, opts?: { method?: string; params?: Record<string, string> }) =>
        path.endsWith('/triage/queue') && (opts?.method ?? 'GET') === 'GET' ? Promise.reject(err) : base(path, opts),
      )
      const w = await mountDefects()
      ecExpectByKind(w, 'Defects unavailable', want)
      w.unmount()
    })
  }
})

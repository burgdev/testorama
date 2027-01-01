/**
 * The Opus sweep's POLISH WAVE (openspec add-defect-view-refactoring,
 * "Registry polish wave: M10 + m1-m11"): the follow-up minors the
 * owner ruled DO, not ledger. One spec per law so a regression names
 * its finding:
 *
 *   M10  duplicate rows indistinguishable — flat rows that share a
 *        title prefix (a suggestion next to its defect twin) render
 *        the KIND as an auxiliary suffix chip, ALWAYS on suggestions
 *        (the dispatch's ruling over the sweep's collision-only
 *        alternative), and the treeitem's accessible name IS its
 *        visible text (it read "SuggestedFailed: ... 9x"; the comma form
 *        this wave pinned on it was an aria-label that TorListRow's parts
 *        list outranked: fix-registry-row-name-mismatch re-cut the pin to
 *        the name's source, the row's own parts by aria-labelledby).
 *   m1   the overview plot: bars capped ~24px wide (no 350px red
 *        slabs), the damped --tor-seg-failed (theme-bound, existing),
 *        ONE short caption sentence.
 *   m2   the latest-defects sparkline sits IN the row's own grid next
 *        to the meta (right-aligned cluster), never a lone glyph at
 *        the pane's far edge.
 *   m3   the stat tiles became ONE inline facts line (the banned
 *        identical-card-grid pattern).
 *   m4   the Muted badge is NEUTRAL (muted is never a status hue),
 *        dimming with its disabled chip at whole-set 0.
 *   m5   the chip row never orphans "Muted 0": Total drops its word
 *        under the squeezed filter cluster (aria-label keeps the name).
 *   m6   the Sort trigger ALWAYS shows its "Sort: Updated" text (it
 *        read icon-only exactly at wide viewports, whose split panes
 *        are narrow).
 *   m7   the ? sheet's sections share ONE grid template (Everywhere's
 *        description column no longer starts ~50px left of the rest).
 *   m9   the Closes-when select binds '' (its own "Use project
 *        default" option) and carries the real "Pick a rule"
 *        placeholder; Naive's "Please Select" is gone.
 *   m10  one-column mode (the NARROW tier, 641–1023 — Block 0 R1
 *        moved the line off the ad-hoc 980): selecting a row scrolls
 *        the detail into view (motion-safe; the report's narrow
 *        precedent serves details from a dedicated page, which the
 *        defect registry has no twin of; at compact the R6 sheet owns
 *        the detail, so the scroll is narrow-only).
 *   m11  a SELECTED row's label stays neutral under hover and focus:
 *        the link hue is spring green on dark, and a green label on a
 *        selected failed row reads "passed" (DESIGN.md's law).
 *
 * m8 (em-dashes) is verified by defectsFloorsFx's comment-stripped
 * zone scan; it landed at e49079b and this wave adds no new copy.
 *
 * jsdom cannot lay out, so geometry laws ride source scans (the
 * defectsFrameV3/defectsFloorsFx precedent); the mounted tests pin
 * DOM structure and behavior.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type DOMWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { nextTick, ref } from 'vue'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { NSelect } from 'naive-ui'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({ api: (...a: unknown[]) => apiMock(...a) }))

const routerPush = vi.fn()
const routerReplace = vi.fn()
/** the route's query, per cell (the M10 group cell walks in with ?group_by=status) */
const routeQuery = ref<Record<string, string>>({})
vi.mock('vue-router', async (importOriginal) => {
  const real = await importOriginal<typeof import('vue-router')>()
  return {
    ...real,
    useRoute: () => ({ params: { project: 'p1' }, query: routeQuery.value }),
    useRouter: () => ({ push: routerPush, replace: routerReplace }),
  }
})

import DefectsView from '@/views/DefectsView.vue'
import DefectBars from '@/components/defects/overview/DefectBars.vue'
import OverviewTab from '@/components/defects/tabs/OverviewTab.vue'
import type { Defect, Mute, TriageSuggestion } from '@/api/types'
import type { SignatureDefect } from '@/components/defects/signature'

const WEB = join(import.meta.dirname, '..')
const src = (p: string) => readFileSync(join(WEB, 'src', p), 'utf8')
const now = Date.now()

/** axe's tokenizer in this file's words (axe-core 4.14.1, `label-content-name-mismatch`): NFKD, then whitespace and every punctuation or symbol run separate words */
const tokensOf = (s: string) => s.normalize('NFKD').split(/[\s\p{P}\p{S}]+/u).filter(Boolean)

/** the texts of the elements a treeitem's aria-labelledby names, in its order (every id resolves inside the view); the RAW text, never trimmed: a trailing space is a separator the rule's reader counts */
function nameTexts(w: Awaited<ReturnType<typeof mountDefects>>, row: DOMWrapper<Element>): string[] {
  const ids = (row.attributes('aria-labelledby') ?? '').split(/\s+/).filter(Boolean)
  expect(ids.length, 'the treeitem carries a non-empty aria-labelledby').toBeGreaterThan(0)
  return ids.map((id) => {
    const el = w.find(`[id="${id}"]`)
    expect(el.exists(), `the aria-labelledby id "${id}" names an element in the view`).toBe(true)
    return el.element.textContent ?? ''
  })
}

// --- the fixtures: a suggestion of every kind + the defect twin --------

function defect(id: string, title: string, state: string, over: Partial<Defect> = {}): SignatureDefect {
  return {
    id,
    projectId: 'p1',
    title,
    state,
    category: 'assert',
    createdBy: 'tester',
    createdAt: now - 100_000,
    updatedAt: now - 10_000,
    occurrences: 2,
    lastOccurrenceAt: now - 20_000,
    caseCount: 1,
    ...over,
  }
}

const openDefects = [
  // the defect TWIN: same message prefix as sug-plain (the M10 pair)
  defect('d1', 'expected 200, got 500', 'new'),
  defect('d2', 'login 500s', 'known', { createdAt: now - 12 * 86_400_000 }),
]
const closedDefects = [defect('d9', 'old ssl issue', 'invalid')]

const suggestions: TriageSuggestion[] = [
  { id: 'sug-plain', projectId: 'p1', kind: 'fingerprint', caseId: 'case-1', resultId: 'r1', category: 'assert', state: 'open', sampleStatus: 'failed', sampleMessage: 'expected 200, got 500', occurrences: 9, firstSeenAt: now - 3_600_000, lastSeenAt: now - 60_000 } as unknown as TriageSuggestion,
  { id: 'sug-merge', projectId: 'p1', kind: 'fingerprint', confidence: 'medium', defectId: 'd-new', caseId: 'case-9', resultId: 'r2', category: 'product', state: 'open', sampleStatus: 'failed', sampleMessage: "expected 'OK' got 'CARD_DECLINED'", occurrences: 2, firstSeenAt: now - 3_600_000, lastSeenAt: now - 60_000 } as unknown as TriageSuggestion,
  { id: 'sug-scope', projectId: 'p1', kind: 'scope', defectId: 'd-known', caseId: 'case-7', resultId: 'r3', category: 'infra', state: 'open', sampleStatus: 'broken', sampleMessage: 'conn refused', occurrences: 5, firstSeenAt: now - 7_200_000, lastSeenAt: now - 30_000 } as unknown as TriageSuggestion,
  { id: 'sug-verify', projectId: 'p1', kind: 'verify', defectId: 'd-fixed', caseId: 'case-2', resultId: 'r4', category: 'product', state: 'open', sampleStatus: 'failed', sampleMessage: 'login 500s again', occurrences: 1, firstSeenAt: now - 500_000, lastSeenAt: now - 40_000 } as unknown as TriageSuggestion,
]

const mutes: Mute[] = [
  { id: 'mute-1', projectId: 'p1', caseId: 'case-3', caseName: 'Checkout flow', reason: 'flaky', createdAt: now - 60_000, createdBy: 'tester' } as unknown as Mute,
]

function env<T>(data: T[], total = data.length) {
  return { data, page: { limit: data.length, offset: 0, total } }
}

function detailBody(d: Defect) {
  return {
    data: {
      defect: d,
      links: [],
      occurrences: [
        { resultId: 'r1', caseId: 'case-1', testrunId: 'run-1', status: 'failed', createdAt: now - 50_000 },
      ],
    },
  }
}

const timelineBody = {
  data: {
    d1: [
      { at: now - 300_000, testrunId: 'run-1', runTitle: 'nightly #21', occurrences: 2, evidence: false },
      { at: now - 200_000, testrunId: 'run-2', runTitle: 'nightly #22', occurrences: 5, evidence: false },
    ],
    d2: [{ at: now - 200_000, testrunId: 'run-2', runTitle: 'nightly #22', occurrences: 3, evidence: false }],
  },
}

function mockApi(opts?: { mutesTotal?: number }) {
  apiMock.mockImplementation((path: string, o?: { method?: string; params?: Record<string, string>; body?: { ids?: string[] } }) => {
    const method = o?.method ?? 'GET'
    const state = o?.params?.state
    if (path.endsWith('/triage/queue') && method === 'GET') return Promise.resolve(env(suggestions))
    if (path.endsWith('/defects/timeline') && method === 'GET') {
      const fed = new Set(String(o?.params?.ids ?? '').split(','))
      const data = Object.fromEntries(
        Object.entries(timelineBody.data).filter(([id]) => fed.has(id)),
      )
      return Promise.resolve({ data })
    }
    if (path.endsWith('/defects') && method === 'GET') {
      if (state === 'closed') return Promise.resolve(env(closedDefects))
      return Promise.resolve(env(openDefects))
    }
    if (path.endsWith('/defects/bulk') && method === 'POST')
      return Promise.resolve({ data: { applied: o?.body?.ids?.length ?? 0, failed: 0 } })
    if (path.endsWith('/mutes') && method === 'GET')
      return Promise.resolve(env(mutes, opts?.mutesTotal))
    const m = /\/defects\/([a-z0-9-]+)$/.exec(path)
    if (m && method === 'GET') {
      const d = [...openDefects, ...closedDefects].find((x) => x.id === m![1])
      if (d) return Promise.resolve(detailBody(d))
    }
    if (/\/testruns\/run-\d$/.test(path) && method === 'GET')
      return Promise.resolve({ data: { id: 'run-1', counters: { passed: 7, failed: 2, broken: 0, skipped: 0, unknown: 0, total: 9, flaky: 0 } } })
    return Promise.reject(new Error(`unmocked ${method} ${path} ${JSON.stringify(o?.params ?? {})}`))
  })
}

/** matchMedia stub with per-query answers (the setup.ts stub answers
 * false for everything; m10 needs narrow + reduced-motion truths) */
function stubMatchMedia(answers: Record<string, boolean>) {
  const original = window.matchMedia
  window.matchMedia = ((query: string) => ({
    matches: answers[query] ?? false,
    media: query,
    onchange: null,
    addListener: () => {},
    removeListener: () => {},
    addEventListener: () => {},
    removeEventListener: () => {},
    dispatchEvent: () => false,
  })) as unknown as typeof window.matchMedia
  return () => {
    window.matchMedia = original
  }
}

beforeEach(() => {
  Element.prototype.scrollTo = () => {}
  routeQuery.value = {}
  apiMock.mockReset()
  mockApi()
})

afterEach(() => {
  document.body.innerHTML = ''
  localStorage.clear()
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
  await nextTick()
  return wrapper
}

// ── M10: the kind suffix chip + the treeitem's separated name ─────────

describe('M10: rows teach their kind (the suffix chip + the separated aria name)', () => {
  it('a SUGGESTION row whose confirm does not create a defect renders its kind chip, one word (openspec simplify-defects-list, R1: no collision detector)', async () => {
    const w = await mountDefects()
    const kind = (id: string) => w.find(`[data-suggestion="${id}"] .kind`)
    expect(kind('sug-plain').exists(), 'a plain suggestion creates a defect: no chip').toBe(false)
    expect(kind('sug-merge').text()).toBe('merge candidate')
    expect(kind('sug-scope').text()).toBe('scope')
    expect(kind('sug-verify').text()).toBe('verify')
    // the defect twin (same title prefix) carries NO chip: a defect's
    // kind IS its state glyph; a mute's is its glyph word
    expect(w.find('[data-defect="d1"] .kind').exists()).toBe(false)
    expect(w.find('[data-mute="mute-1"] .kind').exists()).toBe(false)
    w.unmount()
  })

  it("the kind chip reads the content floor (unify-defects-runs-anatomy, Q1: the registry carries no parity scale, so the sweep's 11px license has nothing left to license)", () => {
    const css = src('components/defects/RegistryRow.vue')
    const i = css.indexOf('.kind {')
    expect(i).toBeGreaterThan(-1)
    const block = css.slice(i, css.indexOf('}', i))
    expect(block).toContain('var(--tor-text-min)')
    expect(block).not.toContain('var(--tor-text-2xs)')
  })

  it("the treeitem's accessible name is its visible text: the row's own parts by aria-labelledby, in order (it read 'SuggestedFailed: ... 9x', then a dead aria-label)", async () => {
    const w = await mountDefects()
    const row = w.find('[data-suggestion="sug-plain"]')
    expect(row.attributes('role')).toBe('treeitem')
    // THE NAME'S SOURCE (fix-registry-row-name-mismatch: web-ui-defects
    // "The registry row's name is its visible text"): the row's own text
    // parts by aria-labelledby, in DOM order — the badge chip leads (it is
    // the first visible thing; the SUG- chip is the suggestion's identity
    // mark since queue rows mint sug_ ids, fix-suggestion-lifecycle S2),
    // then the kind chip where one renders (none on this plain one), the
    // facts, the title. The comma form was the
    // treeitem's aria-label until TorListRow's parts list outranked it (the
    // name read "Select <title> Suggested SUG-… …"): it is the OPEN VERB's
    // name now (a verb has no visible text), and the treeitem carries no
    // aria-label at all
    expect(row.attributes('aria-label'), 'the treeitem carries no aria-label (dead under a labelledby)').toBeUndefined()
    // the relative times are matched by shape, never typed
    expect(nameTexts(w, row)).toEqual([
      'sug-plain',
      expect.stringMatching(/^Suggested9×seen .+ agoassert$/),
      'expected 200, got 500',
    ])
    expect(row.find('button.dopen').attributes('aria-label')).toBe(
      'sug-plain, Suggested, 9×, expected 200, got 500',
    )
    // the defect twin's name leads with its DFC chip id and carries no kind chip
    const twin = w.find('[data-defect="d1"]')
    expect(twin.attributes('aria-label')).toBeUndefined()
    expect(nameTexts(w, twin)).toEqual([
      'd1',
      expect.stringMatching(/^New2×last seen .+ ago1 caseassert$/),
      'expected 200, got 500',
    ])
    expect(twin.find('button.dopen').attributes('aria-label')).toBe('d1, New, 2×, expected 200, got 500')
    w.unmount()
  })

  it('the group row: the label and the count never glue (its name is its content, as the tip reads it)', async () => {
    // the group treeitem is named by its content through the primitive's
    // parts (the title toggle and the meta count); axe's reader concatenates
    // text nodes, so "Suggested" + "4 defects" must carry a whitespace
    // between them or the rule reads "Suggested4"
    routeQuery.value = { group_by: 'status' }
    const w = await mountDefects()
    const group = w.find('[data-testid="registry-list"] > li[data-group="suggested"]')
    expect(group.exists(), 'the status grouping renders the Suggested group head').toBe(true)
    expect(group.attributes('role')).toBe('treeitem')
    const [title, meta] = nameTexts(w, group)
    expect(tokensOf(title + meta), 'the label and the count as one text: two words apart').toEqual([
      ...tokensOf(title),
      ...tokensOf(meta),
    ])
    w.unmount()
  })
})

// ── m1: the overview plot's caps ──────────────────────────────────────

describe('m1: the overview plot caps its bars and keeps one caption sentence', () => {
  it('DefectBars caps the strip width at n x (cap + gap) so bars never become slabs', async () => {
    const w = mount(DefectBars, {
      props: {
        points: [
          { v: 1, label: 'run one' },
          { v: 1, label: 'run two' },
        ],
        aria: 'plot',
        interactive: true,
        maxBarWidth: 24,
      },
    })
    // jsdom's CSSOM cannot serialize min() (it drops the declaration),
    // so the CAP law is pinned at its source: the width style composes
    // min(100%, n x (cap + gap)px) — 2 points x 26px stop the strip at
    // 52px however wide the pane is, and a bar can never exceed ~24px
    const css = src('components/defects/overview/DefectBars.vue')
    expect(css).toContain('return `min(100%, ${props.points.length * (props.maxBarWidth + 2)}px)`')
    expect(css).toContain('if (props.maxBarWidth > 0 && props.points.length)')
    w.unmount()
    // without a cap the plot stretches with its pane (the old law)
    const w2 = mount(DefectBars, {
      props: { points: [{ v: 3 }], aria: 'spark' },
    })
    expect(w2.find('svg.bars').attributes('style')).toContain('width: 60px')
    w2.unmount()
  })

  it('the caption is ONE sentence: the counted set + "runs that fired", no teaching tail', async () => {
    const w = await mountDefects()
    const cap = w.find('[data-testid="ov-plot-cap"]')
    expect(cap.text()).toBe(
      'Occurrences in the 2 most recent runs that fired, across 2 open defects.',
    )
    // the old run-on's pieces are gone
    expect(cap.text()).not.toContain('never appear')
    expect(cap.text()).not.toContain('Open a bar')
    w.unmount()
  })

  it('the overview plot passes the 24px cap and the bars stay on the damped failed token', () => {
    const overview = src('components/defects/overview/DefectsOverview.vue')
    expect(overview).toContain(':max-bar-width="24"')
    const bars = src('components/defects/overview/DefectBars.vue')
    const i = bars.indexOf('rect {')
    expect(bars.slice(i, bars.indexOf('}', i))).toContain('var(--tor-seg-failed)')
  })
})

// ── m2 + m3: the overview's rows and facts line ───────────────────────

describe('m2/m3: the overview rows and the inline facts line', () => {
  it('the sparkline rides INSIDE the row, right-aligned next to the meta (no orphan glyph)', async () => {
    const w = await mountDefects()
    const row = w.find('[data-testid="ov-defect-d1"]')
    expect(row.exists()).toBe(true)
    // the spark is a child of the meta line l2, never a sibling of the
    // row button (the orphaned 160px-away glyph)
    expect(row.find('.l2 .ov-spark').exists()).toBe(true)
    expect(row.find('.ov-spark').element.parentElement?.classList.contains('l2')).toBe(true)
    const css = src('components/defects/overview/DefectsOverview.vue')
    const i = css.indexOf('.l2 {')
    expect(css.slice(i, css.indexOf('}', i))).toContain('justify-content: flex-end')
    w.unmount()
  })

  it('the stat tiles became ONE inline facts line (the banned card grid is gone)', async () => {
    const w = await mountDefects()
    expect(w.find('.ov-stats').exists()).toBe(false)
    expect(w.find('.ov-stat').exists()).toBe(false)
    const facts = w.find('.ov-facts')
    expect(facts.exists()).toBe(true)
    expect(facts.attributes('role')).toBe('group')
    // every fact keeps its testid, its number and its click target;
    // the separators are quiet dots (counted BEFORE the click — the
    // click opens the full-width table and unmounts the overview)
    expect(w.find('[data-testid="ov-open"]').text()).toContain('2')
    expect(w.findAll('.fsep').length).toBe(4)
    await w.find('[data-testid="ov-open"]').trigger('click')
    await flushPromises()
    expect(routerReplace).toHaveBeenCalled()
    w.unmount()
  })
})

// ── m4 + m5 + m6: the chip row and the sort trigger ───────────────────

describe('m4/m5/m6: the registry controls', () => {
  it('m4: the Muted badge is NEUTRAL (muted is never a status hue)', async () => {
    const w = await mountDefects()
    const muted = w.find('[data-testid="status-muted"] .chipbadge')
    expect(muted.exists()).toBe(true)
    const css = src('components/defects/RegistryLane.vue')
    const i = css.indexOf('.chipbtn.muted .chipbadge {')
    const block = css.slice(i, css.indexOf('}', i))
    expect(block).toContain('var(--color-control-bg)')
    expect(block).not.toContain('status-broken')
    expect(block).not.toContain('status-failed')
    w.unmount()
  })

  it('m5: Total drops only its WORD under the squeeze; the name survives (source law)', () => {
    const css = src('components/defects/RegistryLane.vue')
    // the drop lives INSIDE the squeezed-panes container query
    const q = css.indexOf('@container (width < 430px)')
    expect(q).toBeGreaterThan(-1)
    const body = css.slice(q, css.indexOf('}', css.indexOf('.chipbtn.total .chip-word', q)))
    expect(body).toContain('.chipbtn.total .chip-word')
    expect(body).toContain('display: none')
    // the button's accessible name never depended on the word: it is
    // bound to the count and carries the VISIBLE text ("Total 10": the
    // word and the badge, as "Open 2" reads beside it), so it holds with
    // the word dropped and passes the label-in-name law (openspec
    // unify-defects-runs-anatomy: the finding left the a11y known list)
    const tmpl = css.slice(css.indexOf('<template>'))
    // … and before the count is read it says so, or "Total" after a failed
    // read (fix-loading-states R1): never a 0
    expect(tmpl).toContain(`:aria-label="pending ? 'Total, loading' : unread ? 'Total' : \`Total \${totalCount}\`"`)
  })

  it('m6: the sort trigger always shows its label (never icon-only at wide viewports)', async () => {
    const w = await mountDefects()
    const btn = w.find('[data-testid="registry-sort"]')
    expect(btn.text()).toContain('Sort: Updated')
    // D8 (unify-defects-runs-anatomy): the List's grammar — the name
    // carries the direction in words, the arrow is the eye's cue
    expect(btn.attributes('aria-label')).toBe('Sort: Updated, descending')
    expect(btn.find('.sortctl-dir').exists()).toBe(true) // the direction cue stays visible
    const css = src('components/defects/RegistryLane.vue')
    // the collapse rule is gone: the label never display:nones
    expect(css).not.toContain('.sortbtn .sort-text')
    expect(css).not.toContain('.sortbtn {') // the link-style trigger retired (D8)
    w.unmount()
  })
})

// ── m7: the ? sheet's shared grid ─────────────────────────────────────

describe('m7: the ? sheet aligns every section on one grid template', () => {
  it('the dl grids share a FIXED first track (Everywhere no longer indents its own way)', () => {
    const css = src('components/defects/KeyboardHelp.vue')
    const i = css.indexOf('.khelp-sec dl {')
    expect(i).toBeGreaterThan(-1)
    const block = css.slice(i, css.indexOf('}', i))
    expect(block).toContain('grid-template-columns: 3.75rem 1fr')
    expect(block).not.toContain('auto 1fr')
  })
})

// ── m9: the Closes-when placeholder ───────────────────────────────────

describe('m9: the Closes-when select binds the project default option', () => {
  it("a defect on the project default shows 'Use project default', never 'Please Select'", async () => {
    const pinia = createPinia()
    setActivePinia(pinia)
    const w = mount(OverviewTab, {
      props: {
        project: 'p1',
        defect: defect('d1', 'login 500s', 'new'),
        occurrences: [],
        mutes: [],
        resolutionPolicy: {
          policy: { mode: 'occurrence', n: 3, withinDays: 0 },
          source: 'default',
          fields: { mode: 'occurrence', n: '3', withinDays: '0' },
        },
      },
      global: { plugins: [pinia], components: { RouterLink: { props: ['to'], template: '<a><slot /></a>' } } },
      attachTo: document.body,
    })
    await flushPromises()
    await w.find('[data-testid="closes-when-edit"]').trigger('click')
    const sel = w.findComponent(NSelect)
    expect(sel.exists()).toBe(true)
    // '' is a REAL option's value: the select shows "Use project
    // default" instead of Naive's dead-end "Please Select" placeholder
    expect(sel.props('value')).toBe('')
    expect(sel.props('placeholder')).toBe('Pick a rule')
    w.unmount()
  })
})

// ── m10 RETIRED (openspec add-ui-page-anatomy R-U1): the one-column
//    stack of the detail at the narrow tier is gone; the detail is the
//    sheet over the list at every tier below 1024, so no scroll-into-view
//    of a stacked detail pane fires. The compact-sheet spec carries the
//    sheet's own laws (defectsCompactSheet.spec.ts, "NARROW opens the
//    SHEET over the list"). ─────────────────────────────────────────

describe('m10 retired: no scroll-into-view of a detail at any tier (R-U1)', () => {
  beforeEach(() => {
    // jsdom has no scrollIntoView; the feature check would find it
    Element.prototype.scrollIntoView = vi.fn()
  })

  it('a fresh selection at the NARROW tier (641–1023) opens the sheet and never scrolls a pane', async () => {
    const restore = stubMatchMedia({ '(min-width: 641px) and (max-width: 1023px)': true })
    const w = await mountDefects()
    const scroll = Element.prototype.scrollIntoView as ReturnType<typeof vi.fn>
    scroll.mockClear()
    await w.find('[data-defect="d1"] .dopen').trigger('click')
    await flushPromises()
    await nextTick()
    expect(scroll).not.toHaveBeenCalled()
    // the detail is the sheet's payload, never a stacked pane
    expect(w.find('[data-testid="defect-right"] [data-testid="defect-view"]').exists()).toBe(false)
    w.unmount()
    restore()
  })

  it('reduced motion and wide viewports never scroll either', async () => {
    const restore = stubMatchMedia({
      '(min-width: 641px) and (max-width: 1023px)': false,
      '(prefers-reduced-motion: reduce)': true,
    })
    const w = await mountDefects()
    const scroll = Element.prototype.scrollIntoView as ReturnType<typeof vi.fn>
    scroll.mockClear()
    await w.find('[data-defect="d1"] .dopen').trigger('click')
    await flushPromises()
    await nextTick()
    expect(scroll).not.toHaveBeenCalled()
    w.unmount()
    restore()

    // wide viewport: the panes sit side by side; no scroll happens
    const w2 = await mountDefects()
    const scroll2 = Element.prototype.scrollIntoView as ReturnType<typeof vi.fn>
    scroll2.mockClear()
    await w2.find('[data-defect="d1"] .dopen').trigger('click')
    await flushPromises()
    await nextTick()
    expect(scroll2).not.toHaveBeenCalled()
    w2.unmount()
  })
})

// ── m11: the selected row's label stays neutral ───────────────────────

describe('m11: selection stays neutral (a green label on a failed row reads passed)', () => {
  it('the selected row pins its label to text-primary under hover and focus (both anatomies)', () => {
    const css = src('components/defects/RegistryRow.vue')
    // the list row is TorListRow's (add-ui-page-anatomy task 2.B): the
    // open verb is stretched over the row, so the selected row's
    // neutral label is ONE rule on the row, hover and focus alike
    expect(css).toContain('.reg-row.on .dname')
    expect(css).toContain('.reg tbody tr.on .dopen:hover .dname')
    // every one of those guards resolves to the neutral primary text
    for (const sel of [
      '.reg-row.on .dname',
      '.reg tbody tr.on .dopen:hover .dname',
    ]) {
      const i = css.indexOf(sel)
      expect(i, sel).toBeGreaterThan(-1)
      const block = css.slice(i, css.indexOf('}', i))
      expect(block, sel).toContain('color: var(--color-text-primary)')
      expect(block, sel).not.toContain('link-text')
    }
  })
})

// ── the anatomy fix round (add-ui-page-anatomy task 2.B, the UI review's
//    P1-6 and the P2s): source laws jsdom cannot see ────────────────────

describe('the fix round: the bar\\u2019s promise and the two P2 geometry pins', () => {
  it('P1-6 (amended by unify-defects-runs-anatomy, D7): the placeholder is the Cases form, ONE short line that keeps the promise; the full label keeps the whole promise (source law)', () => {
    const tmpl = src('components/defects/RegistryLane.vue').split('<template>')[1]!
    const at = tmpl.indexOf('placeholder="Search:')
    const line = tmpl.slice(at, tmpl.indexOf('\n', at))
    // the old line was clipped at 1440 and at 390; the Cases-form line with
    // two token examples (360px) was cut at 390, at 360 and in the 1440
    // split (the UI review's P1): one line that FITS keeps the promise
    expect(line).toBe('placeholder="Search: words, status==open"')
    const text = line.slice('placeholder="'.length, -1)
    // the words lead (they match titles, messages and test cases: the
    // label says so); no `field:value` form the hook would map to a
    // title term; the two token examples are field forms the bar accepts
    expect(text.startsWith('Search: words, ')).toBe(true)
    expect(line).not.toMatch(/\w+:\w/)
    expect(text).toContain('status==open')
    // the second token example lives in the whole promise, the label
    // the full label keeps the whole promise
    expect(tmpl).toContain('label="Search defects (words match titles, messages and test cases; tokens match the defect fields)"')
  })

  it('P2-2: the two Overview verbs hug their text at the section\\u2019s left edge (align-self, source law)', () => {
    const css = src('components/defects/tabs/OverviewTab.vue')
    const i = css.indexOf('.ov-signature-link {')
    expect(i).toBeGreaterThan(-1)
    const block = css.slice(i, css.indexOf('}', i))
    expect(block).toContain('align-self: flex-start')
    // the section body is a block (TorSection's), never a stretching flex column
    expect(css).not.toMatch(/\.ov-sec \{[^}]*flex-direction:\s*column/)
  })

  it('P2-1: the right pane\\u2019s h2 sits at the pane\\u2019s content edge by the primitive\\u2019s own inset="edge", flush with the body (source law; task 5 retired the negative-margin hang)', () => {
    const css = src('components/defects/overview/DefectsOverview.vue')
    const pane = css.slice(css.indexOf('.ov {'), css.indexOf('}', css.indexOf('.ov {')))
    expect(pane).toContain('padding: var(--tor-space-4) var(--tor-space-5) var(--tor-space-6)')
    const head = /<TorPaneHeader[^>]*>/.exec(css)?.[0] ?? ''
    expect(head).toMatch(/inset="edge"/)
    // no host compensation: neither the hang's negative margin nor a reach into the primitive's rows
    expect(css).not.toContain('.ov-head {')
    expect(css).not.toMatch(/margin-inline:\s*calc\(-1 \* var\(--tor-space-3\)\)/)
    expect(css).not.toContain('tor-pane-header-titlerow')
  })

  it('P1-3: the Overview owns no empty state of its own (source law)', () => {
    const sfc = src('components/defects/overview/DefectsOverview.vue')
    expect(sfc).not.toContain('TorEmptyState')
    const tmpl = sfc.slice(sfc.indexOf('<template>'))
    expect(tmpl).not.toContain('No defects yet')
    expect(tmpl).not.toContain('watermark')
  })
})

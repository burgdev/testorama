/**
 * The V3-A FRAME + LIST laws (DESIGN-DETAIL-V3 §1, R1 to R8 + R13, the
 * advisor round's corrections): the defect registry adopts the report's
 * frame —
 *
 *   - R1 the pane owns the header (rp-head grammar: crumb row, title
 *     block, ONE count line); the canvas h1 + 3-line subtitle are GONE
 *     (the explainer lives in the empty state + the ? sheet)
 *   - R2 flush panes (the report grid, no cards); R4's .tor-type-v1 on
 *     the defects root RETIRED (openspec unify-defects-runs-anatomy, Q1:
 *     the registry reads the app scale)
 *   - R3 the px split model (the device pref `split.defects`; the legacy
 *     key `tor.defects.listWidth` is swept once at import,
 *     `prefs.ts:235`, and read by no product code)
 *   - R6 the report filter ORDER: search → quick row (Category ▾ ·
 *     Override · Sort) → chips; the Queue chip reads "Suggested" (X2)
 *   - R7 Group by (None default per the advisor's Q3 ruling; Status
 *     grouping drops the chips AND the row state icon — one control
 *     per dimension; Category / Test case; root leaves never
 *     "Unknown", the parity law)
 *   - R8 the List|Table toggle lives in the ⋯ menu
 *   - R13 the selected row = the report's band + inset ring + 600
 *   - the advisor's fit mitigations: no 40px count minimum, the
 *     sparkline hidden below a 420px pane, the title slot keeps its
 *     width (asserted against the SFC CSS — jsdom cannot lay out)
 *
 * FX-3 (the Opus sweep's M1/M11, the report-parity frame law):
 *   - M1 the defect view IS the report frame: the routes UNCAPPED
 *     (no .content canvas gutter, no 1440 cap), the .dview detail a
 *     FLUSH pane (no radius/border/shadow, the 40px bar the pane's
 *     first row, spanning it edge to edge), the narrow view owning
 *     its own scroll
 *   - M11 flat rows (Group by None) keep the 8px indent: the bulk
 *     checkbox is an OVERLAY on the icon slot (hover/focus-within/
 *     checked), never a reserved leading column; grouped rows keep it
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { nextTick } from 'vue'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({ api: (...a: unknown[]) => apiMock(...a) }))

const routerPush = vi.fn()
const routerReplace = vi.fn()
/** the deep-link fixture (the review round's MUST 3): a test presets
 *  `routeQuery.value = { status: 'open' }` before mount and the view
 *  reads ?status= exactly as a real arrival would */
const routeQuery = { value: {} as Record<string, unknown> }
/** the mocked route's name (undefined by default — pre-S4 mocks had
 *  none); the S4 fix round's R1 case needs a REAL route name: the
 *  zen reader (chromeOf) only folds `?zen=1` on a named ZEN route */
const routeName = { value: undefined as string | undefined }
vi.mock('vue-router', async (importOriginal) => {
  const real = await importOriginal<typeof import('vue-router')>()
  return {
    ...real,
    useRoute: () => ({ params: { project: 'p1' }, name: routeName.value, query: routeQuery.value }),
    useRouter: () => ({ push: routerPush, replace: routerReplace }),
  }
})

import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import DefectsView from '@/views/DefectsView.vue'
import TorPaneHeader from '@/components/ui/TorPaneHeader.vue'
import { routes } from '@/router/routes'
import { usePrefsStore } from '@/stores/prefs'
import type { Mute } from '@/api/types'
import type { SignatureDefect, SignatureSuggestion } from '@/components/defects/signature'

/** source text of a component (vitest stubs SFC styles and `?raw`
 *  returns empty — read the bytes straight off disk instead, the
 *  scrollLaw.spec precedent) */
function src(rel: string): string {
  return readFileSync(fileURLToPath(new URL(rel, import.meta.url)), 'utf8')
}
const DefectsViewRaw = src('../src/views/DefectsView.vue')
const DefectViewRaw = src('../src/components/defects/DefectView.vue')
const RegistryRowRaw = src('../src/components/defects/RegistryRow.vue')
const RegistryLaneRaw = src('../src/components/defects/RegistryLane.vue')
const TorListRowRaw = src('../src/components/ui/TorListRow.vue')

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

const openDefects = [
  defect('d-new', 'login 500s', 'new'),
  defect('d-known', 'checkout flake', 'known', { updatedAt: now - 5_000, lastOccurrenceAt: now - 5_000 }),
]
const closedDefects = [
  defect('d-fixed', 'old ssl issue', 'fixed'),
  defect('d-verified', 'null deref', 'verified'),
  defect('d-invalid', 'timeout storm', 'invalid'),
]
const suggestions: SignatureSuggestion[] = [
  { id: 'sug-plain', projectId: 'p1', kind: 'fingerprint', caseId: 'case-1', resultId: 'r1', category: 'assert', state: 'open', sampleStatus: 'failed', sampleMessage: 'expected 200, got 500', occurrences: 1, firstSeenAt: now - 3_600_000, lastSeenAt: now - 60_000 } as SignatureSuggestion,
  { id: 'sug-merge', projectId: 'p1', kind: 'fingerprint', confidence: 'medium', defectId: 'd-new', caseId: 'case-9', resultId: 'r2', category: 'product', state: 'open', sampleStatus: 'failed', sampleMessage: "expected 'OK' got 'CARD_DECLINED'", occurrences: 2, firstSeenAt: now - 3_600_000, lastSeenAt: now - 60_000 } as SignatureSuggestion,
  { id: 'sug-scope', projectId: 'p1', kind: 'scope', defectId: 'd-known', caseId: 'case-7', resultId: 'r3', category: 'infra', state: 'open', sampleStatus: 'broken', sampleMessage: 'conn refused', occurrences: 5, firstSeenAt: now - 7_200_000, lastSeenAt: now - 30_000 } as SignatureSuggestion,
  { id: 'sug-verify', projectId: 'p1', kind: 'verify', defectId: 'd-fixed', caseId: 'case-2', resultId: 'r4', category: 'product', state: 'open', sampleStatus: 'failed', sampleMessage: 'login 500s again', occurrences: 1, firstSeenAt: now - 500_000, lastSeenAt: now - 40_000 } as SignatureSuggestion,
]
const mutes: Mute[] = [
  { id: 'mu-driven', projectId: 'p1', caseId: 'case-1', caseName: 'Login flow', reason: 'Known defect: login 500s', createdBy: 'system', createdAt: now - 90_000, defectId: 'd-new' },
  { id: 'mu-manual', projectId: 'p1', caseId: 'case-3', caseName: 'Flaky search', reason: 'flaky infra', createdBy: 'tester', createdAt: now - 80_000, until: now + 500_000 },
]

function env<T>(data: T[], total = data.length) {
  return { data, page: { limit: data.length, offset: 0, total } }
}

function mockApi(opts?: { open?: SignatureDefect[]; closed?: SignatureDefect[]; queue?: SignatureSuggestion[]; mutes?: Mute[] }) {
  const open = opts?.open ?? openDefects
  const closed = opts?.closed ?? closedDefects
  const queue = opts?.queue ?? suggestions
  const mu = opts?.mutes ?? mutes
  apiMock.mockImplementation((path: string, o?: { method?: string; params?: Record<string, string> }) => {
    const method = o?.method ?? 'GET'
    const state = o?.params?.state
    if (path.endsWith('/triage/queue') && method === 'GET')
      // the server's queue endpoint answers state=dismissed with the
      // DISMISSED set only (fix-suggestion-lifecycle S3's second feed);
      // answering the full queue here double-counted every suggestion
      // in the unified registry
      return Promise.resolve(env(state === 'dismissed' ? [] : queue))
    if (path.endsWith('/defects') && method === 'GET') {
      if (state === 'closed') return Promise.resolve(env(closed))
      return Promise.resolve(env(open))
    }
    if (path.endsWith('/mutes') && method === 'GET') return Promise.resolve(env(mu))
    if (path.endsWith('/defects/timeline') && method === 'GET') return Promise.resolve({ data: {} })
    if (/\/defects\/d-[a-z]+$/i.test(path) && method === 'GET')
      return Promise.resolve({
        data: {
          defect: [...open, ...closed].find((d) => d.id === path.split('/').pop()) ?? open[0],
          links: [{ caseId: 'case-1', fullName: 'Login flow', createdAt: now }],
          occurrences: [{ resultId: 'r1', caseId: 'case-1', testrunId: 'run-1', status: 'failed', createdAt: now - 50_000 }],
          resolutionPolicy: { policy: { mode: 'occurrence', n: 3, withinDays: 0 }, source: 'default', fields: {} },
        },
      })
    if (/\/triage\/queue\/[^/]+\/(confirm|dismiss)$/.test(path) && method === 'POST')
      return Promise.resolve({ data: { suggestionId: 'x', defectId: 'd-9', attached: false } })
    return Promise.reject(new Error(`unmocked ${method} ${path}`))
  })
}

beforeEach(() => {
  Element.prototype.scrollTo = () => {}
  apiMock.mockReset()
  routerPush.mockReset()
  routerReplace.mockReset()
  routeQuery.value = {}
  routeName.value = undefined
  mockApi()
})

afterEach(() => {
  document.body.innerHTML = ''
  localStorage.clear()
  sessionStorage.clear()
  // L1 (add-test-strategy design section 3): a spy a FAILED test never
  // reached its mockRestore() for must not survive it. The R3 tests
  // spy HTMLElement.clientWidth; a red before the restore leaked the
  // 700px pane into the NEXT test (its drag clamped at 700 - 280 =
  // 420 instead of its own 424), a red manufacturing the next red
  vi.restoreAllMocks()
})


/** the registry's stored list width: the DEVICE pref `split.defects`
 *  in the device bucket (add-settings-redesign R1: useSplitWidth.ts
 *  maps the surface's legacy key onto the registry entry at :55 and
 *  reads the pick through prefs.read at :107; the bucket is
 *  `testorama.prefs.v1:device`, prefs.ts:9 and :76). The legacy
 *  `tor.defects.listWidth` localStorage key is only the one-time
 *  migration's INPUT (prefs.ts:169): the product never writes it, so
 *  a drag that writes it would be a second source of truth.
 *  undefined: nothing written; null: the default, written through the
 *  normal path by resetKey (prefs.ts:593, LWW, never a DELETE) */
function storedPick(): unknown {
  const bucket = JSON.parse(localStorage.getItem('testorama.prefs.v1:device') ?? '{}') as { values?: Record<string, unknown> }
  return bucket.values?.['split.defects']
}

/** the Category menu teleports to body (fix-defects-surfaces task 4):
 *  its items live in the document, outside the wrapper tree */
function catItem(id: string): HTMLElement {
  const el = document.querySelector(`[data-testid="registry-cat-${id}"]`)
  if (!(el instanceof HTMLElement)) throw new Error(`category item ${id} not open`)
  return el
}

async function mountDefects() {
  const pinia = createPinia()
  setActivePinia(pinia)
  // the prefs engine's boot snapshot froze at import (prefs.ts:238);
  // re-point the store at THIS test's prepared localStorage world
  // (prefs.ts:399, reboot: "tests re-point the engine at a prepared
  // world through this"), so a stored pick seeded above is read
  usePrefsStore().reboot()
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

/** R7 / D9 (openspec unify-defects-runs-anatomy): the Group by control
 *  is ONE trigger in the filter bar's quick slot (`registry-group`,
 *  reading "Group by: <value>") opening a menu whose items are
 *  `registry-group-<value>` (menuitemradio). The menu teleports to
 *  body: its items live in the document, outside the wrapper tree */
async function pickGroup(w: Awaited<ReturnType<typeof mountDefects>>, value: string) {
  // THE ONE CONTROL (openspec unify-defects-runs-look, Q2): TorGroupLevels
  // on the registry's dimensions. A single-level pick: "none" removes every
  // level through its chips' x; a key takes level 1 (the first chip's
  // picker when a level is set, the add picker else). The pickers teleport
  // to body
  if (value === 'none') {
    while (w.find('[data-testid="registry-group-remove-0"]').exists()) {
      await w.find('[data-testid="registry-group-remove-0"]').trigger('click')
      await flushPromises()
    }
    return
  }
  const id = w.find('[data-testid="registry-group-0"]').exists() ? 'registry-group-0' : 'registry-group-add'
  await w.find(`[data-testid="${id}"]`).trigger('click')
  await flushPromises()
  const item = document.querySelector(`[data-testid="${id}-field-${value}"]`)
  if (!(item instanceof HTMLElement)) throw new Error(`group item ${value} not open`)
  item.click()
  await flushPromises()
  // the panel rides its 120ms exit fade (TorPopover's closeNow): a
  // trigger click inside it is the engine's retake, which since
  // fix-popover-engine-retake (item 2) reports to a host-driven close
  // too — the path is consistent; a second pick still waits the fade
  // out (a clean reopen on a fresh layer)
  await new Promise((r) => setTimeout(r, 180))
  await flushPromises()
}

/** D15: the group rows as "<label>: <count>" (the TorListRow group
 *  row's title and meta slots) */
function groupTexts(w: Awaited<ReturnType<typeof mountDefects>>): string[] {
  return w
    .findAll('[data-testid="registry-list"] > li[data-group]')
    .map((g) => `${g.find('.ghead-label').text()}: ${g.find('.ghead-count').text()}`)
}
/** the query of the LAST router.replace (the URL the picks write) */
function replacedQuery(): Record<string, string> {
  const call = routerReplace.mock.calls.at(-1)?.[0] as { query?: Record<string, string> } | undefined
  return call?.query ?? {}
}

/** jsdom: vue-test-utils cannot ASSIGN clientX onto its synthesized
 *  pointer events (getter-only on MouseEvent) — dispatch real events
 *  with the coordinate in the init dict (the composedResultDetail
 *  pointerdown precedent) */
function pointer(el: Element, type: 'pointerdown' | 'pointermove', clientX: number) {
  el.dispatchEvent(new MouseEvent(type, { bubbles: true, clientX }))
}

// ── R1: the pane owns the header ─────────────────────────────────────────────

describe('R1: the left pane head (the canvas h1 is gone)', () => {
  it('the head carries the title block and ONE count line; the crumb row is the BARE mount\'s only (M4)', async () => {
    const w = await mountDefects()
    // ONE SHELL (fix-one-shell M4): with the app shell present the
    // trail lives in the top bar (Projects › project › Defects) — the
    // pane head carries NO second breadcrumb
    expect(w.find('[data-testid="defects-breadcrumb"]').exists()).toBe(false)
    // the pane head is TorPaneHeader level 1 (add-ui-page-anatomy task
    // 2.B): the h1 "Defects" at the primitive's md/600 rule (L27: no hand
    // .rl-title rule), the two rows (top row, then the title row)
    const head = w.findComponent(TorPaneHeader)
    expect(head.exists()).toBe(true)
    expect(head.props('level')).toBe(1)
    expect(head.find('h1.tor-pane-header-title').text()).toBe('Defects')
    expect(w.find('.rl-title').exists()).toBe(false)
    expect(head.find('.tor-pane-header-top').exists()).toBe(true)
    expect(head.find('.tor-pane-header-titlerow').exists()).toBe(true)
    // the count line: the total first, then the non-zero segments in
    // lifecycle order (design 5), through the header's count and meta
    // (L34); TorMetaLine's separators are elements, the text has no room
    const line = w.find('[data-testid="tor-pane-header-count"]')
    // the lane breakdown LEFT the line (unify-defects-runs-look, H2): the
    // chips are that breakdown
    expect(line.text()).toBe('11 defects')
    // the canvas h1 + subtitle are GONE (the page starts at the pane)
    expect(w.find('.def-head').exists()).toBe(false)
    expect(w.text()).not.toContain('One registry: defects, triage suggestions and mutes')
    w.unmount()

    // the ZEN registry (S4's successor to the old bare mount — the
    // §7.4 table retired `?nav=0` on the registry route): with the
    // shell's chrome hidden the pane trail is the registry's only
    // navigation context, so the crumb row stays through the ONE
    // crumb component, ending in the aria-current leaf "Defects"
    routeName.value = 'defects'
    routeQuery.value = { zen: '1' }
    const bare = await mountDefects()
    const crumb = bare.find('[data-testid="defects-breadcrumb"]')
    expect(crumb.exists()).toBe(true)
    expect(crumb.find('[aria-current="page"]').text()).toBe('Defects')
    bare.unmount()
    routeQuery.value = {}
    routeName.value = undefined
  })

  it('the explainer moved: the empty state is ONE guidance sentence; the explainer itself lives in the ? sheet (D12: TorEmptyState, L35)', async () => {
    mockApi({ open: [], closed: [], queue: [], mutes: [] })
    const w = await mountDefects()
    // ONE TorEmptyState per page (the lane's), no prose empty paragraph
    const state = w.find('[data-testid="defect-lane-empty"]')
    expect(state.exists()).toBe(true)
    expect(state.find('img.watermark').exists()).toBe(true)
    expect(w.find('[data-testid="defect-lane-explainer"]').exists()).toBe(false)
    expect(w.find('p.lane-explainer').exists()).toBe(false)
    // the copy ruling: "No defects yet" (design 5); the hint is the ONE
    // guidance sentence (the TorEmptyState chapter: what to DO next,
    // once; the UI review's P1-3: the three-sentence explainer ran six
    // lines at 390 and rides the ? sheet alone)
    // fix-web-followups 5: the Defects page passes NO host copy, so the
    // registry's own words stay here while the report's Defects tab says
    // what is true of its test run
    expect(state.find('.state-title').text()).toBe('No defects yet')
    const hint = state.find('.state-hint').text()
    expect(hint).toBe('Defects appear when a suggestion is confirmed, mutes when cases are muted.')
    expect(hint.match(/[.?!](\s|$)/g)).toHaveLength(1)
    expect(w.text()).not.toContain('One registry: defects, triage suggestions and mutes')
    expect(w.text()).not.toContain('Nothing here yet')
    w.unmount()
  })

  it('a filtered MISS is never titled like an empty registry: "No defects match this filter" with "Clear the filters" under a search, a filter, a category or the override toggle (P1-3; D20, openspec unify-defects-runs-anatomy)', async () => {
    mockApi({ open: [], closed: [], queue: [], mutes: [] })
    for (const query of [
      { q: 'card' },
      { filter: 'title~=card' },
      { cat: 'product' },
      { match: 'override' },
    ]) {
      routeQuery.value = { ...query }
      const w = await mountDefects()
      const state = w.find('[data-testid="defect-lane-empty"]')
      expect(state.exists(), JSON.stringify(query)).toBe(true)
      // one noun: the reference's title for every filtered miss (the old
      // "No matching rows" / "No rows match <via>." retired)
      expect(state.find('.state-title').text(), JSON.stringify(query)).toBe('No defects match this filter')
      expect(state.find('.state-hint').exists(), JSON.stringify(query)).toBe(false)
      expect(state.find('[data-testid="registry-clear-filters"]').text()).toBe('Clear the filters')
      w.unmount()
    }
    routeQuery.value = {}
  })

  it('the right pane\'s Overview is SILENT while the registry is empty: its head and facts line only, no second empty state (P1-3)', async () => {
    mockApi({ open: [], closed: [], queue: [], mutes: [] })
    const w = await mountDefects()
    const overview = w.find('[data-testid="defects-overview"]')
    expect(overview.exists()).toBe(true)
    // the pane head (TorPaneHeader level 2) and the facts line stay
    expect(overview.find('h2.tor-pane-header-title').text()).toBe('Overview')
    expect(overview.find('[aria-label="Defect counts"]').exists()).toBe(true)
    // no watermark, no "No defects yet" under the lane's own state, no sections
    expect(overview.find('img.watermark').exists()).toBe(false)
    expect(overview.text()).not.toContain('No defects yet')
    expect(overview.findAllComponents({ name: 'TorEmptyState' })).toHaveLength(0)
    expect(overview.findAll('.tor-section')).toHaveLength(0)
    // the page holds exactly ONE empty state: the lane's
    expect(w.findAll('[data-testid="defect-lane-empty"]')).toHaveLength(1)
    expect(w.findAll('img.watermark')).toHaveLength(1)
    w.unmount()
  })

  it('a failed load shows NO Overview: all zeros under an outage read as a registry with nothing in it (P1-4)', async () => {
    // the list feeds fail; every other call answers as usual (the
    // view's other fetchers are not this test's subject)
    const healthy = apiMock.getMockImplementation()!
    apiMock.mockImplementation((path: string, o?: { method?: string }) => {
      const method = o?.method ?? 'GET'
      if (method === 'GET' && /\/(defects|triage\/queue|mutes)$/.test(path))
        return Promise.reject(new Error('server unreachable'))
      return healthy(path, o)
    })
    const w = await mountDefects()
    // the lane shows the error state with its Retry; the right pane
    // holds no Overview (it used to render zeros and "No defects yet"
    // whatever the error)
    expect(w.find('[data-testid="defect-lane-empty"]').exists()).toBe(false)
    expect(w.find('[data-testid="defects-overview"]').exists()).toBe(false)
    expect(w.find('[data-testid="defect-detail-scroll"]').exists()).toBe(false)
    expect(w.text()).not.toContain('No defects yet')
    w.unmount()
  })

  it('the ? sheet carries the explainer too (X11)', async () => {
    const w = await mountDefects()
    try {
      window.dispatchEvent(new KeyboardEvent('keydown', { key: '?' }))
      await nextTick()
      // S4: the sheet is a TorDialog — it renders in its layer container
      // at BODY level (outside the wrapper tree), generated from the
      // key registry
      const sheet = document.querySelector<HTMLElement>('[data-testid="keyboard-help"]')
      expect(sheet).not.toBeNull()
      expect(sheet!.textContent).toContain('One list: defects, triage suggestions and mutes') // D24: one noun
      // the c key documents itself (the generated rows are the
      // registered bindings' own labels)
      expect(sheet!.textContent).toContain('confirm the suggestion under the cursor')
    } finally {
      // NEVER leak the help modal into later tests (a leaked top modal
      // makes the registry yield every surface binding)
      w.unmount()
    }
  })
})

// ── R2 + R4: flush panes on the report grid; the registry reads the app scale ──

describe('R2/R4: flush panes; no parity scale on the root (CSS-pinned: jsdom cannot lay out)', () => {
  it('the root carries NO .tor-type-v1 (openspec unify-defects-runs-anatomy, Q1: the registry reads the app scale, md 16, the chips 12)', async () => {
    const w = await mountDefects()
    expect(w.find('[data-testid="defect-list"]').classes()).not.toContain('tor-type-v1')
    w.unmount()
  })

  it('the DefectsView CSS: px grid columns, no header row, no card chrome', () => {
    const css = DefectsViewRaw.slice(DefectsViewRaw.indexOf('<style'))
    // R2: the report grid — left px + the split track + the detail
    expect(css).toContain('v-bind(defectsColumns)')
    expect(css).toContain('grid-template-rows: minmax(0, 1fr)') // full-height panes only
    // the canvas header row is gone
    expect(css).not.toContain('grid-template-rows: auto minmax(0, 1fr)')
    // no card chrome on either pane (the report's flush law)
    expect(css).not.toContain('radius-pane')
    expect(css).not.toContain('shadow-sm')
    // one column at the NARROW tier (the report's rule — Block 0 R1:
    // the tier line from @/lib/viewport.ts, was 980px)
    expect(css).toContain('@media (max-width: 1023px)')
  })

  it('the lane CSS: a flush bg-raised pane, never a card', () => {
    const css = RegistryLaneRaw.slice(RegistryLaneRaw.indexOf('<style'))
    expect(css).toContain('background: var(--color-bg-raised)')
    // no card chrome on the pane (the report's flush law)
    expect(css).not.toContain('radius-pane')
    expect(css).not.toContain('shadow-sm')
    expect(css).not.toContain('shadow-md')
  })
})

// ── FX-3 (Opus sweep M1): the defect frame IS the report frame ────────────

describe('FX-3 M1: the flush frame (the parity pair is the gate)', () => {
  it('the defects routes are UNCAPPED like the report: no .content canvas gutter, no 1440 cap', () => {
    // the sweep measured a ~30px canvas gutter on all four sides with
    // the report flush beside it: that gutter is the shell's .content
    // padding + its 1440 cap, and meta.uncapped is the report's own
    // mechanism for removing both (testRunReport.spec pins its route
    // the same way)
    for (const name of ['defects', 'defect-detail']) {
      expect(routes.find((r) => r.name === name)?.meta?.uncapped).toBe(true)
    }
  })

  it('the DefectsView root keeps the .rp grid verbatim and owns the narrow scroll', () => {
    const css = DefectsViewRaw.slice(DefectsViewRaw.indexOf('<style'))
    // the report grid verbatim: full height, the flat bg-primary root
    expect(css).toMatch(/\.defects \{[^}]*height: 100%;/s)
    expect(css).toMatch(/\.defects \{[^}]*background: var\(--color-bg-primary\);/s)
    // FX-3: under the uncapped shell .content no longer scrolls
    // (overflow: hidden), so at the narrow tier (<=1023, Block 0 R1)
    // the VIEW owns the scroll: the stacked list-above-detail posture
    // stays reachable
    const narrow = css.slice(css.indexOf('@media (max-width: 1023px)'))
    expect(narrow).toMatch(/\.defects \{[^}]*height: 100%;[^}]*overflow-y: auto;/s)
  })

  it('the DefectView frame: a flush pane, no card chrome, the 40px bar spans it', () => {
    const css = DefectViewRaw.slice(DefectViewRaw.indexOf('<style scoped>'))
    const dview = css.slice(css.indexOf('.dview {'), css.indexOf('}', css.indexOf('.dview {')))
    // the card is gone: no radius, no border, no shadow, and no
    // top/bottom padding (the bar is the pane's first row, at the
    // pane top like the report's rp-rightbar)
    expect(dview).not.toContain('radius-pane')
    expect(dview).not.toContain('border:')
    expect(dview).not.toContain('shadow')
    expect(dview).toContain('padding: 0 var(--tor-space-4)')
    // the bar bleeds past the side inset to span the pane edge to
    // edge (the shared chrome's flush rp-rightbar)
    expect(css).toMatch(/\.rp-rightbar \{[^}]*margin: 0 calc\(-1 \* var\(--tor-space-4\)\);/s)
  })
})

// ── FX-3 (Opus sweep M11): flat rows waste no leading column ────────────────

describe('FX-3 M11: flat rows keep the 8px indent, the checkbox is an overlay', () => {
  it('the row CSS: the flat mark is an absolute 20px overlay; grouped rows keep the reserved slot', () => {
    // the row root is TorListRow's (add-ui-page-anatomy task 2.B): the
    // host's class on it is .reg-row
    const css = RegistryRowRaw.slice(RegistryRowRaw.indexOf('<style'))
    // the overlay: the mark reserves nothing at depth 0 (left matches
    // the 8px depth-0 inline padding, the icon slot's start)
    expect(css).toMatch(/\.reg-row\.flat \.mark \{[^}]*position: absolute;/s)
    expect(css).toMatch(/\.reg-row\.flat \.mark \{[^}]*width: 20px;/s)
    // the reserved 22px column stays for grouped rows: their titles
    // align under the group heads
    expect(css).toMatch(/\.mark \{[^}]*width: 22px;/s)
    // the icon hides only while ITS overlay checkbox shows (a mute's
    // icon never disappears)
    expect(css).toMatch(/\.reg-row\.flat\.pick:hover \.sicon,[^}]*visibility: hidden;/s)
  })

  it('flat rows carry the overlay classes; rows under a group keep the reserved anatomy', async () => {
    const w = await mountDefects()
    const flat = w.find('[data-defect="d-new"]')
    expect(flat.classes()).toContain('flat')
    // a selectable flat row arms the overlay; a mute (not selectable)
    // does not: its icon can never disappear
    expect(flat.classes()).toContain('pick')
    expect(w.find('[data-mute="mu-driven"]').classes()).toContain('flat')
    expect(w.find('[data-mute="mu-driven"]').classes()).not.toContain('pick')
    await pickGroup(w, 'status')
    // grouped rows (depth 1) never take the overlay
    expect(w.find('[data-defect="d-known"]').classes()).not.toContain('flat')
    w.unmount()
  })

  it('the flat checkbox still selects: the overlay reveals, the bulk bar answers', async () => {
    const w = await mountDefects()
    const box = w.find('[data-defect="d-new"] .mark .checkbox')
    expect(box.exists()).toBe(true)
    await box.setValue(true)
    await nextTick()
    expect(w.find('[data-testid="bulk-bar"]').exists()).toBe(true)
    // once any row is checked, every flat row's icon slot shows its
    // box (bulkon hides the icon under the revealed checkbox)
    expect(w.find('[data-defect="d-known"]').classes()).toContain('bulkon')
    w.unmount()
  })
})

// ── R6: the filter order + the quick row ────────────────────────────────────

describe('R6: the report filter order (search → quick row → chips)', () => {
  it('the DOM order is search, quick row, then the chips; the Queue chip reads Suggested (X2)', async () => {
    const w = await mountDefects()
    // the cluster is TorFilterBar: the search slot (the ONE TorFilter),
    // then the quick slot, then the status slot (the report's order)
    const controls = w.find('.rl-controls')
    // (the `tor-filter-bar` testid is TorFilter's own inner bar; the
    // TorFilterBar primitive carries no testid: the lane's class finds it)
    const bar = controls.find('.rl-filterbar')
    expect(bar.exists()).toBe(true)
    expect(bar.find('[role="search"] [data-testid="tor-filter"]').exists()).toBe(true)
    expect(bar.find('.tor-filter-bar-quick .rl-quick').exists()).toBe(true)
    expect(bar.find('.tor-filter-bar-status .chiprow').exists()).toBe(true)
    const html = controls.element.innerHTML
    const searchAt = html.indexOf('tor-filter-bar-search')
    const quickAt = html.indexOf('tor-filter-bar-quick')
    const chipsAt = html.indexOf('tor-filter-bar-status')
    expect(searchAt).toBeGreaterThanOrEqual(0)
    expect(searchAt).toBeLessThan(quickAt)
    expect(quickAt).toBeLessThan(chipsAt)
    // X2: the chip names what the triager acts on (the URL key stays queue)
    expect(w.find('[data-testid="status-queue"]').text()).toContain('Suggested')
    expect(w.find('[data-testid="status-queue"]').text()).not.toContain('Queue')
    w.unmount()
  })

  it('Category ▾ filters the loaded rows and writes ?cat=', async () => {
    const w = await mountDefects()
    await w.find('[data-testid="registry-category"]').trigger('click')
    await nextTick()
    catItem('product').click()
    await flushPromises()
    // only the two product-category suggestions match
    const shown = w.findAll('[data-testid="registry-list"] > li')
    expect(shown).toHaveLength(2)
    expect(w.find('[data-suggestion="sug-merge"]').exists()).toBe(true)
    expect(w.find('[data-suggestion="sug-verify"]').exists()).toBe(true)
    expect(w.find('[data-defect="d-new"]').exists()).toBe(false)
    // URL state: links reproduce the view
    const call = routerReplace.mock.calls.at(-1)![0] as { query: Record<string, string> }
    expect(call.query.cat).toBe('product')
    // All categories clears it (the pick's close rides the engine's
    // 120ms exit fade — settle before the reopen)
    await new Promise((r) => setTimeout(r, 170))
    await w.find('[data-testid="registry-category"]').trigger('click')
    await nextTick()
    catItem('all').click()
    await flushPromises()
    expect(w.findAll('[data-testid="registry-list"] > li').length).toBe(11)
    w.unmount()
  })

  it('Override filters to override-matched defects and writes ?match=override', async () => {
    mockApi({ open: [defect('d-ovr', 'session cookie', 'known', { matchSource: 'override' }), ...openDefects] })
    const w = await mountDefects()
    await w.find('[data-testid="registry-override"]').trigger('click')
    await flushPromises()
    const shown = w.findAll('[data-testid="registry-list"] > li')
    expect(shown).toHaveLength(1)
    expect(w.find('[data-defect="d-ovr"]').exists()).toBe(true)
    const call = routerReplace.mock.calls.at(-1)![0] as { query: Record<string, string> }
    expect(call.query.match).toBe('override')
    w.unmount()
  })

  it('a quick filter never moves a chip badge (the whole-set law, owner round 2026-11-10)', async () => {
    const w = await mountDefects()
    expect(w.find('[data-testid="status-open"] .chipbadge').text()).toBe('2') // envelope
    await w.find('[data-testid="registry-category"]').trigger('click')
    await nextTick()
    catItem('product').click()
    await flushPromises()
    // the category filter narrows the LIST only: every badge keeps its
    // whole-set number (counts do not change when another chip, the
    // search, Category or Override activates — the owner's item 4)
    expect(w.find('[data-testid="status-open"] .chipbadge').text()).toBe('2')
    expect(w.find('[data-testid="status-closed"] .chipbadge').text()).toBe('3')
    expect(w.find('[data-testid="status-queue"] .chipbadge').text()).toBe('4')
    w.unmount()
  })
})

// ── R7: Group by ─────────────────────────────────────────────────────────────

describe('R7: Group by (default flat, one control per dimension)', () => {
  it('the default is FLAT with the chips (the advisor Q3 ruling); the control reads "Group by: None" and its menu marks None', async () => {
    const w = await mountDefects()
    // D9: the control is ONE trigger in the quick slot (the rail and
    // its session key are retired); the menu marks exactly one key
    expect(w.find('[data-testid="registry-group-rail"]').exists()).toBe(false)
    const ctl = w.find('[data-testid="registry-group"]')
    expect(ctl.exists()).toBe(true)
    expect(ctl.attributes('aria-label')).toBe('Group by: None')
    expect(w.find('[data-testid="group-levels-none"]').exists()).toBe(true)
    expect(w.find('[data-testid="registry-chips"]').exists()).toBe(true)
    // flat: every row is a root leaf, no group headers
    expect(w.findAll('[data-testid="registry-list"] > li[data-group]').length).toBe(0)
    w.unmount()
  })

  it('Status grouping: lifecycle order, chips DROP, row state icons DROP, Suggested+Open expanded', async () => {
    const w = await mountDefects()
    await pickGroup(w, 'status')
    // one control per dimension: the chips are gone
    expect(w.find('[data-testid="registry-chips"]').exists()).toBe(false)
    // the lifecycle groups in order, with their counts
    const groups = w.findAll('[data-testid="registry-list"] > li[data-group]')
    // one lane per status group: the pluralized count alone (D15)
    expect(groups.map((g) => `${g.find('.ghead-label').text()}: ${g.find('.ghead-count').text()}`)).toEqual([
      'Suggested: 4 defects',
      'New: 1 defect',
      'Open: 1 defect',
      'Verifying: 1 defect',
      'Closed: 2 defects',
      'Muted: 2 defects',
    ])
    // expanded by default: Suggested + Open; the rest collapsed (the
    // state lives on the TREEITEM li — MUST 4 — not the button)
    const groupItem = (key: string) => w.find(`li[data-group="${key}"]`)
    expect(groupItem('suggested').attributes('aria-expanded')).toBe('true')
    expect(groupItem('open').attributes('aria-expanded')).toBe('true')
    expect(groupItem('verifying').attributes('aria-expanded')).toBe('false')
    // the rows under a status group carry NO state icon (the header
    // names the state; the advisor's fit ruling)
    expect(w.find('[data-testid="registry-list"] [data-glyph]').exists()).toBe(false)
    // collapsing works
    await w.find('[data-testid="registry-group-row-suggested"]').trigger('click')
    expect(groupItem('suggested').attributes('aria-expanded')).toBe('false')
    // the choice is the URL's (D9): ?group_by=status, replace-written;
    // no session key holds it any more
    expect(replacedQuery().group_by).toBe('status')
    expect(sessionStorage.getItem('tor.defects.groupBy:p1')).toBeNull()
    w.unmount()
  })

  it('Category grouping: label-sorted groups; mutes are ROOT leaves, never "Unknown"', async () => {
    const w = await mountDefects()
    await pickGroup(w, 'category')
    // D15: a category group MIXES lanes, so the count carries the lane
    // breakdown in the head's own grammar
    const groups = groupTexts(w)
    expect(groups.map((t) => t.split(' · ')[0])).toEqual(['Assert: 6 defects', 'Infra: 1 defect', 'Product: 2 defects'])
    expect(groups[0]!.split(' · ').slice(1)).toEqual(['2 open', '3 closed', '1 suggested'])
    // the mutes carry no category: flat leaves after the groups
    expect(w.find('[data-mute="mu-driven"]').exists()).toBe(true)
    // the parity law: no synthesized "Unknown" node anywhere
    expect(w.find('[data-testid="registry-list"]').text()).not.toContain('Unknown')
    w.unmount()
  })

  it('Test case grouping: case-keyed groups; defects (no case key on the wire) stay root leaves', async () => {
    const w = await mountDefects()
    await pickGroup(w, 'case')
    // case-1 holds both the plain suggestion and the driven mute — the
    // label is the FIRST member's honest name (an id, when no row
    // carries a display name: never a guess)
    const texts = groupTexts(w)
    expect(texts.some((t) => t.startsWith('case-1: 2 defects · 1 suggested · 1 muted'))).toBe(true)
    expect(texts).toContain('case-9: 1 defect')
    expect(texts).toContain('Flaky search: 1 defect')
    // every defect is a root leaf (defect list rows carry no case ids)
    for (const id of ['d-new', 'd-known', 'd-fixed', 'd-verified', 'd-invalid']) {
      expect(w.find(`[data-defect="${id}"]`).exists()).toBe(true)
    }
    expect(w.find('[data-testid="registry-list"]').text()).not.toContain('Unknown')
    w.unmount()
  })

  it('back to None restores the chips and the flat list, and drops the key from the URL', async () => {
    const w = await mountDefects()
    await pickGroup(w, 'status')
    await pickGroup(w, 'none')
    expect(replacedQuery().group_by).toBeUndefined()
    expect(w.find('[data-testid="registry-group"]').attributes('aria-label')).toBe('Group by: None')
    expect(w.find('[data-testid="registry-chips"]').exists()).toBe(true)
    expect(w.findAll('[data-testid="registry-list"] > li[data-group]').length).toBe(0)
    expect(w.findAll('[data-testid="registry-list"] [data-glyph]').length).toBe(11)
    w.unmount()
  })
})

// ── R8: the ⋯ menu ───────────────────────────────────────────────────────────

describe('R8: the List|Table toggle lives in the ⋯ menu', () => {
  it('the toolbar carries no segmented toggle; the ⋯ menu answers it', async () => {
    const w = await mountDefects()
    // closed: only the ⋯ trigger shows (never a naked toggle button)
    expect(w.find('.segmented').exists()).toBe(false)
    expect(w.find('[data-testid="view-table"]').exists()).toBe(false)
    await w.find('[data-testid="registry-menu"]').trigger('click')
    await nextTick()
    // S4: the menu rides TorPopover — the panel renders at body level
    const viewTable = () => document.querySelector<HTMLElement>('[data-testid="view-table"]')
    expect(viewTable()).not.toBeNull()
    viewTable()!.click()
    await nextTick()
    expect(w.find('[data-testid="registry-table"]').exists()).toBe(true)
    // and the menu now offers the way back (body-level panel; the
    // pick's close rides the exit fade — settle before the reopen)
    await new Promise((r) => setTimeout(r, 170))
    await w.find('[data-testid="registry-menu"]').trigger('click')
    await nextTick()
    expect(document.querySelector('[data-testid="view-list"]')).not.toBeNull()
    w.unmount()
  })
})

// ── R5 + R13 + the advisor's fit mitigations (CSS-pinned) ───────────────────

describe("R5/R13: the two-line row anatomy (fix-defect-list-ux: the owner's asks 1+2)", () => {
  it('the row height is the primitive\'s tall variant (52px, 44px at 640), the host sets none, the title slot keeps its width, no 40px count minimum', () => {
    const css = RegistryRowRaw.slice(RegistryRowRaw.indexOf('<style'))
    // the two-lane anatomy (the owner's ask 1) on TorListRow: the host
    // binds the tall variant and declares NO height of its own (the
    // task's grep: a min-height in RegistryRow.vue finds nothing; L30's
    // CSS arm); the PRIMITIVE owns 52px and 44px at 640 and below
    expect(RegistryRowRaw).toContain('variant="tall"')
    expect(RegistryRowRaw).not.toContain('min-height')
    const prim = TorListRowRaw.slice(TorListRowRaw.indexOf('<style'))
    expect(prim).toMatch(/\.tor-list-row\.tor-list-row-tall \{[^}]*min-height: 52px;/s)
    const compactPrim = prim.indexOf('@media (max-width: 640px)')
    expect(compactPrim).toBeGreaterThan(0)
    expect(prim.slice(compactPrim)).toMatch(/\.tor-list-row\.tor-list-row-tall \{[^}]*min-height: 44px;/s)
    // the clamp is COMPACT-ONLY (≤640: titles wrap to 2 lines there);
    // the desktop anatomy stays a single unclamped line — assert it
    // by cutting the css at the compact tier block
    const compactAt = css.indexOf('@media (max-width: 640px)')
    expect(compactAt).toBeGreaterThan(0)
    expect(css.slice(0, compactAt)).not.toContain('-webkit-line-clamp')
    expect(css.slice(compactAt)).toContain('-webkit-line-clamp: 2')
    // the facts are line 1's flexible element through the host's :deep
    // on the primitive's meta part; M7 (unify-defects-runs-anatomy, the
    // reference's minimum-then-wrap) gives it ONE minimum, its first two
    // facts (min-content of the unbreakable .facts-min), and line 1 wraps
    // whole parts: nothing else claims a minimum width
    expect(css).toMatch(/\.reg-row :deep\(\.tor-list-row-meta\) \{[^}]*flex: 1 1 auto;\n {2}width: min-content;\n {2}min-width: min-content;/s)
    expect(css).toMatch(/\.reg-row :deep\(\.tor-list-row-line:has\(> \.tor-list-row-meta\)\) \{[^}]*flex-wrap: wrap;/s)
    expect(css).not.toContain('min-width: 40px')
    // the selected row wears the ONE shared list-activation class
    // through the primitive's `selected` prop (the owner's ask 2: the
    // test-selection law; the band lives once, base.css, painted by
    // ui/TorListRow): the private band + ring variant is GONE here
    expect(RegistryRowRaw).toContain(':selected="current"')
    // (the comments may name the band; no RULE does)
    expect(css.replace(/\/\*[\s\S]*?\*\//g, '')).not.toContain('tor-row-on')
    expect(css).not.toContain('--tor-row-selected')
    expect(css).not.toContain('inset 0 0 0 1.5px')
    // NO selection weight bump (review fix round 2): the law's source
    // (the tree) keeps its label at 400; the band + accent alone mark
    // selection (a weight shift also moves the ellipsis)
    expect(css).not.toContain('font-weight: 600')
  })

  it('the sparkline hides below a 420px pane (the advisor correction, not 300px)', () => {
    const css = RegistryRowRaw.slice(RegistryRowRaw.indexOf('<style'))
    expect(css).toContain('@container (width < 420px)')
    expect(css).not.toContain('@container (width < 300px)')
  })

  it('the selected row wears the band + ring classes; the cursor mark stays distinct', async () => {
    const w = await mountDefects()
    await w.find('[data-defect="d-new"] .dopen').trigger('click')
    await flushPromises()
    const row = w.find('[data-defect="d-new"]')
    expect(row.classes()).toContain('on')
    expect(row.attributes('aria-selected')).toBe('true')
    // the kind summary + title ride the tooltip together
    expect(row.find('.dopen').attributes('title')).toContain('login 500s · 4×')
    w.unmount()
  })

  it('the bulk checkboxes stay in the DOM (hover-revealed visually, never gone)', async () => {
    const w = await mountDefects()
    const boxes = w.findAll('[data-testid="registry-list"] input[type="checkbox"]')
    // 11 rows, 9 selectable (the 2 mutes are not) — all in the a11y tree
    expect(boxes).toHaveLength(9)
    await boxes[0]!.setValue(true)
    await nextTick()
    expect(w.find('[data-testid="bulk-bar"]').exists()).toBe(true)
    w.unmount()
  })
})

// ── the c key (V3-A: the row verbs left the rows) ────────────────────────────

describe('the c key', () => {
  it('c on a defect row is inert (suggestions only, no accidental action)', async () => {
    const w = await mountDefects()
    await w.find('[data-defect="d-new"] .dopen').trigger('focus')
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'c' }))
    await flushPromises()
    expect(apiMock.mock.calls.some((c) => String(c[0]).includes('/confirm'))).toBe(false)
    expect(routerPush).not.toHaveBeenCalled()
    w.unmount()
  })
})

// ── MUST 1 + MUST 2 (the review round): the split width model ───────────

describe('R3 fix round: the default follows the pane until a pick exists (MUST 1)', () => {
  it('on a 1600px pane the list opens at 460px, not the setup-time 360', async () => {
    // the setup fallback model is 1200px (splitEl is null at setup):
    // MUST 1 says the default is RECOMPUTED on mount against the real
    // pane — 30% of 1600 = 480, clamped to the 460 ceiling
    const cw = vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(1600)
    const w = await mountDefects()
    expect(w.find('[data-testid="defects-split"]').attributes('aria-valuenow')).toBe('460')
    cw.mockRestore()
    w.unmount()
  })

  it('with no pick, a resize recomputes the default up AND down; nothing is written', async () => {
    const w = await mountDefects()
    // fix-case-view-parity P0-3: the shared model seeds from the
    // WINDOW (jsdom 1024 → 30% = 307 → the 340 floor)
    expect(w.find('[data-testid="defects-split"]').attributes('aria-valuenow')).toBe('340')
    const cw = vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get')
    // the window grows: the default follows it up (460 = the ceiling)
    cw.mockReturnValue(1600)
    window.dispatchEvent(new Event('resize'))
    await nextTick()
    expect(w.find('[data-testid="defects-split"]').attributes('aria-valuenow')).toBe('460')
    // the window shrinks: the default follows it down (30% of 800 =
    // 240, lifted to the 340 floor)
    cw.mockReturnValue(800)
    window.dispatchEvent(new Event('resize'))
    await nextTick()
    expect(w.find('[data-testid="defects-split"]').attributes('aria-valuenow')).toBe('340')
    // following the pane never writes a pick (the device bucket holds
    // none; the legacy key is the migration's input only)
    expect(storedPick()).toBeUndefined()
    cw.mockRestore()
    w.unmount()
  })

  it('after a reset (double-click) the default follows the pane again', async () => {
    const w = await mountDefects()
    pointer(w.find('[data-testid="defects-split"]').element, 'pointerdown', 420)
    await w.find('[data-testid="defects-split"]').trigger('pointerup')
    expect(storedPick()).toBe(420)
    // reset: the pick is forgotten. resetKey WRITES the default through
    // the normal path (prefs.ts:593: LWW, a per-key DELETE would
    // resurrect on the next server-wins hydration), so the bucket reads
    // null, and the legacy key is never touched
    await w.find('[data-testid="defects-split"]').trigger('dblclick')
    expect(storedPick()).toBeNull()
    expect(localStorage.getItem('tor.defects.listWidth')).toBe(null)
    expect(w.find('[data-testid="defects-split"]').attributes('aria-valuenow')).toBe('340')
    // and the default tracks the pane again — the old law was false,
    // resize only re-clamped DOWN
    const cw = vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(1600)
    window.dispatchEvent(new Event('resize'))
    await nextTick()
    expect(w.find('[data-testid="defects-split"]').attributes('aria-valuenow')).toBe('460')
    expect(localStorage.getItem('tor.defects.listWidth')).toBe(null)
    cw.mockRestore()
    w.unmount()
  })

  it("a stored pick re-clamps into today's bounds (the 280px detail floor)", async () => {
    // 500px was savable at a wider pane; on a 700px pane the detail
    // floor caps the list at 700 - 280 = 420. The pick is seeded the
    // way the product stores it: the device bucket's `split.defects`
    // (useSplitWidth.ts:107 reads it; mountDefects' reboot re-points
    // the store at it)
    localStorage.setItem('testorama.prefs.v1:device', JSON.stringify({ v: 1, values: { 'split.defects': 500 }, pending: {} }))
    const cw = vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(700)
    const w = await mountDefects()
    expect(w.find('[data-testid="defects-split"]').attributes('aria-valuenow')).toBe('420')
    // the pick survives the big window again (re-clamp, never re-default)
    cw.mockReturnValue(1600)
    window.dispatchEvent(new Event('resize'))
    await nextTick()
    expect(w.find('[data-testid="defects-split"]').attributes('aria-valuenow')).toBe('420')
    cw.mockRestore()
    w.unmount()
  })
})

describe('R3 fix round: persistence timing (MUST 2)', () => {
  it('a drag writes NOTHING per move and exactly once on release', async () => {
    const w = await mountDefects()
    const split = w.find('[data-testid="defects-split"]')
    pointer(split.element, 'pointerdown', 400)
    pointer(split.element, 'pointermove', 412)
    pointer(split.element, 'pointermove', 424)
    await nextTick()
    // the width follows the pointer live (jsdom: left = 0, so clientX
    // IS the px width), but nothing is persisted yet
    expect(split.attributes('aria-valuenow')).toBe('424')
    expect(storedPick()).toBeUndefined()
    await split.trigger('pointerup')
    expect(storedPick()).toBe(424)
    w.unmount()
  })

  it('a second drag overwrites the pick: one release, one write, last value', async () => {
    const w = await mountDefects()
    const split = w.find('[data-testid="defects-split"]')
    pointer(split.element, 'pointerdown', 300)
    await split.trigger('pointerup')
    expect(storedPick()).toBe(300)
    pointer(split.element, 'pointerdown', 380)
    await split.trigger('pointerup')
    expect(storedPick()).toBe(380)
    w.unmount()
  })

  it('the arrow keys step 32px, clamp at 240/560, and persist per press (discrete law)', async () => {
    const w = await mountDefects()
    const split = w.find('[data-testid="defects-split"]')
    // one press = one committed 32px step, persisted immediately
    // (fix-case-view-parity P0-3: the shared model's jsdom default is
    // 340 — the window-seeded pane, not the old 1200 fallback)
    await split.trigger('keydown', { key: 'ArrowRight' })
    expect(split.attributes('aria-valuenow')).toBe('372') // 340 + 32
    expect(storedPick()).toBe(372)
    // the floor: repeated left presses stop at 240 (LIST_MIN_PX)
    for (let i = 0; i < 8; i++) await split.trigger('keydown', { key: 'ArrowLeft' })
    expect(split.attributes('aria-valuenow')).toBe('240')
    // the cap: repeated right presses stop at 560 (the jsdom fallback
    // model's LIST_MAX_PX — pane 1200 minus the 280 floor is 920,
    // so the 560 cap binds first)
    for (let i = 0; i < 16; i++) await split.trigger('keydown', { key: 'ArrowRight' })
    expect(split.attributes('aria-valuenow')).toBe('560')
    w.unmount()
  })
})

// ── MUST 3: the hidden filter under Status grouping ─────────────────────

describe('R7 fix round: an active chip never goes invisible under Status grouping (MUST 3)', () => {
  it('a chip picked before grouping keeps filtering visibly, with a Clear way out', async () => {
    const w = await mountDefects()
    // the chip narrows the list while it is still visible
    await w.find('[data-testid="status-open"]').trigger('click')
    await flushPromises()
    // entering Status grouping drops the chip row: the filter must not
    // go silent — one quiet line names it
    await pickGroup(w, 'status')
    expect(w.find('[data-testid="registry-chips"]').exists()).toBe(false)
    const note = w.find('[data-testid="registry-filter-note"]')
    expect(note.exists()).toBe(true)
    expect(note.text()).toContain('Filtered: open.')
    // the filtering is real: only the New + Open groups' rows remain
    expect(groupTexts(w)).toEqual(['New: 1 defect', 'Open: 1 defect'])
    // Clear is the visible way out: the note goes, every group returns
    await w.find('[data-testid="registry-filter-clear"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="registry-filter-note"]').exists()).toBe(false)
    expect(w.findAll('[data-testid="registry-list"] > li[data-group]').length).toBe(6)
    const call = routerReplace.mock.calls.at(-1)![0] as { query: Record<string, string> }
    expect(call.query.status).toBeUndefined()
    w.unmount()
  })

  it('a ?status= deep link into a Status-grouped session shows the note on arrival', async () => {
    // the deep-link case clearing-on-entry can never cover: the URL
    // carries the filter AND the URL carries the grouping (D9)
    routeQuery.value = { status: 'open', group_by: 'status' }
    const w = await mountDefects()
    const note = w.find('[data-testid="registry-filter-note"]')
    expect(note.exists()).toBe(true)
    expect(note.text()).toContain('Filtered: open.')
    await w.find('[data-testid="registry-filter-clear"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="registry-filter-note"]').exists()).toBe(false)
    w.unmount()
  })

  it('a composed deep link names every dimension: "Filtered: open + suggested." (the OR-set URL grammar)', async () => {
    // owner round 3, item 6: a multi-chip set is the URL/deep-link
    // grammar (the chips are single-select) — under Status grouping
    // the note still names every dimension the set carries
    routeQuery.value = { status: 'open,queue' }
    const w = await mountDefects()
    await pickGroup(w, 'status')
    expect(w.find('[data-testid="registry-filter-note"]').text()).toContain('Filtered: open + suggested.')
    w.unmount()
  })
})

// ── MUST 4: the tree ARIA structure ────────────────────────────────────

describe('R7 fix round: the tree ARIA structure (MUST 4)', () => {
  it('the list is a tree; a group treeitem carries level 1 + expanded; rows carry depth + 1', async () => {
    const w = await mountDefects()
    expect(w.find('[data-testid="registry-list"]').attributes('role')).toBe('tree')
    await pickGroup(w, 'status')
    // the GROUP treeitem: aria-level 1 and aria-expanded ON THE li —
    // never on the inner button (the activation target only)
    const group = w.find('li[data-group="suggested"]')
    expect(group.attributes('role')).toBe('treeitem')
    expect(group.attributes('aria-level')).toBe('1')
    expect(group.attributes('aria-expanded')).toBe('true')
    expect(w.find('[data-testid="registry-group-row-suggested"]').attributes('aria-expanded'))
      .toBeUndefined()
    // a row UNDER a group renders at level 2 (depth 1)
    expect(w.find('[data-suggestion="sug-plain"]').attributes('aria-level')).toBe('2')
    // a collapsed group exposes aria-expanded="false" (not absence)
    expect(w.find('li[data-group="verifying"]').attributes('aria-expanded')).toBe('false')
    w.unmount()
  })

  it('flat rows are level-1 treeitems (the depth+1 law holds at the root)', async () => {
    const w = await mountDefects()
    expect(w.find('[data-defect="d-new"]').attributes('role')).toBe('treeitem')
    expect(w.find('[data-defect="d-new"]').attributes('aria-level')).toBe('1')
    w.unmount()
  })
})

// ── the review leftovers, verified ─────────────────────────────────────

describe('the review leftovers: j/k roving focus (verified BROKEN, now fixed)', () => {
  it('j in the FLAT list focuses the row open button (data-row-id targeting)', async () => {
    const w = await mountDefects()
    // the default sort (updated desc) puts d-known first, d-fixed second
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'j' }))
    await nextTick()
    expect(document.activeElement).toBe(w.find('[data-defect="d-fixed"] .dopen').element)
    w.unmount()
  })

  it('j into a COLLAPSED group expands it and focuses the row', async () => {
    const w = await mountDefects()
    await pickGroup(w, 'status')
    // Suggested + Open expand by default; Verifying stays collapsed.
    // One j lands on d-fixed (index 1 under updated desc): the group
    // must EXPAND (never toggle) and the row must take focus
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'j' }))
    await nextTick()
    await nextTick()
    const verifying = w.find('li[data-group="verifying"]')
    expect(verifying.attributes('aria-expanded')).toBe('true')
    expect(document.activeElement).toBe(w.find('[data-defect="d-fixed"] .dopen').element)
    w.unmount()
  })

  // refine-shell-and-tables R14: from a shown row the walk goes on into the
  // next group although it is closed, and the focus opens it
  it('j from a shown row crosses into a closed group and opens it', async () => {
    const w = await mountDefects()
    await pickGroup(w, 'status')
    const openRows = w.findAll('[data-testid="registry-list"] > li[data-defect] .dopen')
    const last = openRows[openRows.length - 1]!.element as HTMLElement
    last.focus()
    await nextTick()
    expect(w.find('li[data-group="verifying"]').attributes('aria-expanded')).toBe('false')
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'j' }))
    await nextTick()
    await nextTick()
    expect(w.find('li[data-group="verifying"]').attributes('aria-expanded')).toBe('true')
    expect(document.activeElement).toBe(w.find('[data-defect="d-fixed"] .dopen').element)
    w.unmount()
  })

  it('k back into an EXPANDED group never collapses it', async () => {
    const w = await mountDefects()
    await pickGroup(w, 'status')
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'j' }))
    await nextTick()
    await nextTick()
    // k returns to d-known (index 0, the EXPANDED Open group's row):
    // its group must stay open
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'k' }))
    await nextTick()
    expect(document.activeElement).toBe(w.find('[data-defect="d-known"] .dopen').element)
    expect(w.find('li[data-group="open"]').attributes('aria-expanded')).toBe('true')
    w.unmount()
  })
})

describe('the review leftovers: a stale quick filter keeps a visible way out', () => {
  it('an active Category filter shows ON the trigger and All categories clears it', async () => {
    const w = await mountDefects()
    await w.find('[data-testid="registry-category"]').trigger('click')
    await nextTick()
    catItem('product').click()
    await flushPromises()
    const btn = w.find('[data-testid="registry-category"]')
    expect(btn.classes()).toContain('on')
    expect(btn.attributes('title')).toBe('Category: product')
    // the way out stays visible: the menu's All categories item (the
    // TorPopover panel renders at body level; the close rides the
    // engine's 120ms exit fade before a reopen is honest)
    await new Promise((r) => setTimeout(r, 170))
    await btn.trigger('click')
    await nextTick()
    expect(catItem('all')).toBeTruthy()
    w.unmount()
  })

  it('an active Override filter is pressed-on on the trigger and toggles back off', async () => {
    const w = await mountDefects()
    const btn = w.find('[data-testid="registry-override"]')
    await btn.trigger('click')
    await flushPromises()
    expect(btn.attributes('aria-pressed')).toBe('true')
    expect(btn.classes()).toContain('on')
    await btn.trigger('click')
    await flushPromises()
    expect(btn.attributes('aria-pressed')).toBe('false')
    w.unmount()
  })
})

// ── the cheap minors, folded ─────────────────────────────────────

describe('the cheap minors (folded)', () => {
  it('groups landing AFTER mount follow the default-expansion law (the reload path)', async () => {
    // the URL names Status grouping; the feeds land after mount —
    // the Suggested + Open defaults must still apply
    routeQuery.value = { group_by: 'status' }
    const w = await mountDefects()
    await flushPromises()
    await nextTick()
    expect(w.find('li[data-group="suggested"]').attributes('aria-expanded')).toBe('true')
    expect(w.find('li[data-group="open"]').attributes('aria-expanded')).toBe('true')
    expect(w.find('li[data-group="verifying"]').attributes('aria-expanded')).toBe('false')
    w.unmount()
  })

  it('a user collapse survives a data reload; a group returning stays collapsed', async () => {
    routeQuery.value = { group_by: 'status' }
    const w = await mountDefects()
    await flushPromises()
    // collapse Suggested by hand
    await w.find('[data-testid="registry-group-row-suggested"]').trigger('click')
    expect(w.find('li[data-group="suggested"]').attributes('aria-expanded')).toBe('false')
    // a search fires a reload; 'expected' keeps the two fingerprint
    // suggestions (the Suggested group returns with 2 rows)
    vi.useFakeTimers()
    const input = w.find('[data-testid="filter-input"]')
    await input.setValue('expected')
    await input.trigger('keydown', { key: 'Enter' })
    vi.advanceTimersByTime(300)
    await flushPromises()
    vi.useRealTimers()
    await nextTick()
    const suggested = w.find('li[data-group="suggested"]')
    expect(suggested.exists()).toBe(true)
    expect(suggested.find('.ghead-count').text()).toBe('2 defects')
    expect(suggested.attributes('aria-expanded')).toBe('false') // held
    w.unmount()
  })

  it('the .sicon slot positions its clipped glyph label inside itself (CSS-pinned)', () => {
    // the label is position:absolute — without a positioned ancestor
    // it escapes the row's 20px slot (the review round's minor)
    expect(RegistryRowRaw).toMatch(/\.sicon \{[^}]*position: relative/s)
  })
})

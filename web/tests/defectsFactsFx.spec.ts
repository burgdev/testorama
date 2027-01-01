/**
 * FX-2 truthful facts (openspec add-defect-view-refactoring, the Opus
 * full-UI sweep's M2/M3/M4): the defect detail's facts never lie,
 * never disagree and never leak the wire words.
 *
 *   M2  the header's last-10 hit/miss dots: filled failed/passed
 *       tones for outcomes the wire can name, a HOLLOW NEUTRAL ring
 *       for the nopass run (a linked case ran, none passed — the wire
 *       cannot say why), no connecting line, never the violet unknown
 *       status hue, never a "no failure recorded" claim where a case
 *       may have failed under another signature
 *   M3  the numbers agree: the Test runs tab badge counts the runs
 *       the tab lists (occurrence runs), the Overview strip head reads
 *       "Last N runs, H with this defect" off the same feed
 *   M4  the old words are gone (the registry Overview chip reads
 *       stateLabel, the stat tile reads Suggested, the ? sheet's verbs
 *       come from the verb table and Shift+C is listed) and the
 *       Compare button is a SPLIT button whose caret opens the picker
 *
 * Source-scan gates follow the defectsHeaderFx precedent (jsdom cannot
 * lay out): the connector line and the violet tone are CSS laws.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { reactive } from 'vue'
import DefectView from '@/components/defects/DefectView.vue'
import DefectsOverview from '@/components/defects/overview/DefectsOverview.vue'
import { DEFECTS_KEY_ROWS } from '@/components/defects/keymap'
import { stateLabel } from '@/components/defects/workflow'
import type { Mute } from '@/api/types'
import type { SignatureDefect } from '@/components/defects/signature'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({ api: (...a: unknown[]) => apiMock(...a) }))

const routeState = reactive({
  params: { project: 'p1' } as Record<string, string>,
  query: {} as Record<string, string>,
})
const routerReplace = vi.fn()
const routerPush = vi.fn()
vi.mock('vue-router', () => ({
  useRoute: () => routeState,
  useRouter: () => ({ replace: routerReplace, push: routerPush }),
}))

const now = Date.now()

function defect(over: Partial<SignatureDefect> = {}): SignatureDefect {
  return {
    id: 'd1',
    projectId: 'p1',
    title: 'login 500s',
    state: 'known',
    category: 'product',
    createdBy: 'tester',
    createdAt: now - 100_000,
    updatedAt: now - 10_000,
    occurrences: 3,
    lastOccurrenceAt: now - 20_000,
    caseCount: 2,
    ...over,
  } as SignatureDefect
}

/** the newest-first timeline feed (server order) */
function timeline(ticks: Partial<{ at: number; occurrences: number; evidence: boolean }>[]) {
  return ticks.map((t, i) => ({
    testrunId: `run-${i}`,
    runTitle: `nightly #${i}`,
    branch: 'main',
    at: t.at ?? now - 10_000 * (i + 1),
    occurrences: t.occurrences ?? 0,
    evidence: t.evidence ?? false,
  }))
}

/**
 * The mounted detail. The served timeline carries all three dot
 * states (newest first): a hit, a green miss, a hit, a nopass run —
 * the sweep's own scenario (a case failing under ANOTHER signature
 * reads nopass on this wire, and the header may never claim it as
 * "no failure recorded").
 */
const FEED = timeline([
  { occurrences: 2, evidence: false }, // run-0: this defect fired
  { occurrences: 0, evidence: true }, // run-1: a linked case passed
  { occurrences: 1, evidence: false }, // run-2: this defect fired
  { occurrences: 0, evidence: false }, // run-3: ran, nothing passed
])

async function mountDetail(feed: ReturnType<typeof timeline> = FEED, ends: object[] = []) {
  apiMock.mockImplementation((path: string, opts?: { method?: string }) => {
    const method = opts?.method ?? 'GET'
    if (/\/defects\/d\d+\/occurrences$/.test(path)) return Promise.resolve({ data: ends })
    if (/\/defects\/d\d+$/.test(path) && method === 'GET')
      return Promise.resolve({
        data: {
          defect: defect(),
          links: [{ caseId: 'case-1', fullName: 'Login flow', createdAt: now }],
          occurrences: [] as unknown[],
          mutes: [] as Mute[],
          resolutionPolicy: {
            policy: { mode: 'occurrence', n: 3, withinDays: 0 },
            source: 'project',
            fields: {},
          },
        },
      })
    if (/\/defects\/d\d+\/timeline$/.test(path)) return Promise.resolve({ data: feed })
    if (path.endsWith('/activity')) return Promise.resolve({ data: [], page: { total: 0 } })
    if (/\/results\/[^/]+\/document$/.test(path))
      return Promise.resolve({ error: { message: 'expected 200, got 500', trace: 'at app.ts:42' } })
    return Promise.resolve({ data: {}, page: { total: 0 } })
  })
  const pinia = createPinia()
  setActivePinia(pinia)
  const w = mount(DefectView, {
    props: {
      project: 'p1',
      defectId: 'd1',
      rows: [defect()],
      full: false,
      pagerText: '1 / 1',
      pagerIndex: 0,
      rowCount: 1,
    },
    global: {
      plugins: [pinia],
      components: {
        RouterLink: {
          props: ['to'],
          template:
            '<a :href="typeof to === \'string\' ? to : \'#\'" :data-to="JSON.stringify(to)"><slot /></a>',
        },
      },
    },
    attachTo: document.body,
  })
  await flushPromises()
  await flushPromises()
  return w
}

beforeEach(() => {
  apiMock.mockReset()
  routerReplace.mockReset()
  routerPush.mockReset()
  routeState.params = { project: 'p1' }
  routeState.query = {}
})

afterEach(() => {
  document.body.innerHTML = ''
  sessionStorage.clear()
})

/** one rule body from a component's scoped styles; `from` anchors a
 * later block when an earlier rule shares the selector prefix */
function rule(src: string, sel: string, from = 0): string {
  const at = src.indexOf(sel, from)
  expect(at, `the rule ${sel} exists`).toBeGreaterThanOrEqual(0)
  const end = src.indexOf('}', at)
  return src.slice(at, end)
}

const HeaderRaw = readFileSync(
  join(import.meta.dirname, '..', 'src', 'components', 'defects', 'DefectHeader.vue'),
  'utf8',
)
const PickerRaw = readFileSync(
  join(import.meta.dirname, '..', 'src', 'components', 'defects', 'compare', 'DefectComparePicker.vue'),
  'utf8',
)
const OverviewTabRaw = readFileSync(
  join(import.meta.dirname, '..', 'src', 'components', 'defects', 'tabs', 'OverviewTab.vue'),
  'utf8',
)

// ══ M2: the honest dot grammar ══════════════════════════════════════

describe('M2: the header dots state what the wire knows', () => {
  it('three states: filled failed, filled passed, hollow neutral — never violet', async () => {
    const w = await mountDetail()
    // oldest to newest: run-3, run-2, run-1, run-0. `current` rides
    // the newest ITEM (the link), the tone + hollow ride the dot
    const dots = w.findAll('[data-testid="defect-hit-dots"] .info-history-dot')
    const items = w.findAll('[data-testid="defect-hit-dots"] .info-history-item')
    expect(dots).toHaveLength(4)
    expect(dots[0]!.classes()).toEqual(expect.arrayContaining(['hist-nopass', 'hollow']))
    expect(dots[1]!.classes()).toEqual(expect.arrayContaining(['hist-status-failed']))
    expect(dots[1]!.classes()).not.toContain('hollow')
    expect(dots[2]!.classes()).toEqual(expect.arrayContaining(['hist-status-passed']))
    expect(dots[2]!.classes()).not.toContain('hollow')
    expect(dots[3]!.classes()).toEqual(expect.arrayContaining(['hist-status-failed']))
    expect(items[3]!.classes()).toContain('current')
    expect(items[0]!.classes()).not.toContain('current')
    w.unmount()
  })

  it('every dot names its outcome honestly; the nopass run never reads "no failure recorded"', async () => {
    const w = await mountDetail()
    const items = w.findAll('[data-testid="defect-hit-dots"] .info-history-item')
    expect(items[0]!.attributes('aria-label')).toContain('no failure of this defect; no linked case passed')
    expect(items[2]!.attributes('aria-label')).toContain('a linked case passed')
    expect(items[1]!.attributes('aria-label')).toContain('1 failure of this defect')
    expect(items[3]!.attributes('aria-label')).toContain('2 failures of this defect')
    const all = items.map((i) => i.attributes('aria-label') ?? '').join(' ')
    expect(all).not.toContain('no failure recorded')
    // the wire words for signature claims never appear either: the
    // wire cannot say WHY nothing passed
    expect(all).not.toContain('different signature')
    w.unmount()
  })

  it('source gates: no connecting line, no unknown status hue, the hollow ring is neutral', () => {
    // the connector read as a stepper (the owner-rejected thing): the
    // padding-gap rule and its :before line are gone, dots sit at a
    // plain 6px gap (the DOTS block's rule, not the container-query
    // hide above it)
    const dotsAt = HeaderRaw.indexOf('the hit/miss dots (FX-2')
    expect(dotsAt).toBeGreaterThanOrEqual(0)
    expect(HeaderRaw).not.toContain('.info-history-item:not(:first-child)')
    expect(rule(HeaderRaw, '.info-history {', dotsAt)).toContain('gap: 6px')
    expect(HeaderRaw).not.toContain('hist-status-unknown')
    expect(rule(HeaderRaw, '.info-history-dot.hollow::after {')).toContain('content: none')
    expect(rule(HeaderRaw, '.hist-nopass {')).toContain('var(--color-text-muted)')
    expect(rule(HeaderRaw, '.hist-nopass {')).not.toMatch(/--color-status-/)
  })

  it('the picker quick-pick dots ride the same grammar (the header dots\' twin)', () => {
    // M2's law is shared: no line, no violet unknown tone, hollow nopass
    expect(PickerRaw).not.toContain('.cpick-dot:not(:first-child)')
    expect(PickerRaw).not.toContain('tone-unknown')
    expect(rule(PickerRaw, '.cpick-dot.tone-nopass {')).toContain('var(--color-text-muted)')
    expect(rule(PickerRaw, '.cpick-dot-core.hollow {')).toContain('background: transparent')
  })
})

// ══ M3: the numbers agree ═══════════════════════════════════════════

describe('M3: one feed, one story — the counts agree', () => {
  it('the Test runs tab badge counts occurrence runs, not timeline runs', async () => {
    const w = await mountDetail()
    // FEED: 4 runs touched the cases, 2 carry this defect
    const tab = w.find('[data-testid="detail-tab-testruns"]')
    const badge = tab.findAll('.preact-island').find((i) => /\d/.test(i.text()))
    expect(badge, 'the Counter island renders').toBeTruthy()
    expect(badge!.text()).toContain('2')
    expect(badge!.text()).not.toContain('4')
    w.unmount()
  })

  it('the Overview strip head reads "Last N runs, H with this defect"', async () => {
    const w = await mountDetail()
    // the head is TorSection's own heading (D7, the fix round): the
    // section's title is the sentence, no host h3
    const head = w.find('[data-testid="overview-timeline"] .tor-section-title')
    expect(head.text()).toBe('Last 4 runs, 2 with this defect')
    expect(w.find('[data-testid="overview-timeline"] h3.tor-section-title').exists()).toBe(true)
    expect(w.find('[data-testid="overview-timeline"] .ov-h').exists()).toBe(false)
    // the section is named by its heading (aria-labelledby to the h3)
    const section = w.find('[data-testid="overview-timeline"]')
    expect(section.attributes('aria-labelledby')).toBe(head.attributes('id'))
    // the strip's aria name carries the same two numbers
    expect(w.find('[data-testid="overview-timeline"] .ov-strip').attributes('aria-label')).toBe(
      'Last 4 runs, 2 with this defect',
    )
    w.unmount()
  })

  it('singular feeds read "Last 1 run"; an empty feed keeps the plain label beside failures, and gives way to "Failures" without any', async () => {
    const one = await mountDetail(timeline([{ occurrences: 1 }]))
    expect(one.find('[data-testid="overview-timeline"] .tor-section-title').text()).toBe('Last 1 run, 1 with this defect')
    one.unmount()
    const none = await mountDetail([], [{ resultId: 'r1', testrunId: 'run-1', createdAt: now - 50_000 }])
    expect(none.find('[data-testid="overview-timeline"] .tor-section-title').text()).toBe('Occurrences by run')
    none.unmount()
    // openspec simplify-defects-list, R7: an empty feed AND no occurrence
    // is one section, so the empty strip and its label are not there
    const bare = await mountDetail([])
    expect(bare.find('[data-testid="overview-timeline"]').exists()).toBe(false)
    expect(bare.find('[data-testid="overview-failures"]').text()).toContain('No failures kept for this defect yet.')
    bare.unmount()
  })

  it('an all-zero strip draws no tick; a strip with a hit keeps every tick, each titled (unify-defects-runs-anatomy M14)', async () => {
    const zero = await mountDetail(timeline([{ occurrences: 0 }, { occurrences: 0 }, { occurrences: 0, evidence: true }]))
    const sec = zero.find('[data-testid="overview-timeline"]')
    // the head already says it: "0 with this defect"
    expect(sec.find('.tor-section-title').text()).toBe('Last 3 runs, 0 with this defect')
    expect(sec.find('.ov-strip').exists()).toBe(false)
    expect(sec.findAll('.ov-tick')).toHaveLength(0)
    // and never the "no recent runs" note: runs DID exercise the cases
    expect(sec.text()).not.toContain('No recent runs')
    zero.unmount()
    const hit = await mountDetail(timeline([{ occurrences: 0 }, { occurrences: 2 }, { occurrences: 0 }]))
    const ticks = hit.findAll('[data-testid="overview-timeline"] .ov-tick')
    expect(ticks).toHaveLength(3)
    expect(ticks.every((t) => !!t.attributes('title'))).toBe(true)
    hit.unmount()
  })

  it('F4 (fix-grouping-control-and-defect-head): one law for both — the detail header\u2019s lead-in equals the Overview head\u2019s words on one feed, past ten runs too', async () => {
    // the header's lead-in fact and the Overview strip's head read the
    // same sentence off the same feed: the master's ruling (one law for
    // both). THIRTY runs: the old lead-in counted its ten dots against the
    // Overview's thirty ticks — the pin bites at the width where they split
    const feed = timeline(Array.from({ length: 30 }, (_, i) => ({ occurrences: i % 3 === 0 ? 1 : 0, evidence: i % 3 !== 0 })))
    const w = await mountDetail(feed)
    const head = w.find('[data-testid="overview-timeline"] .tor-section-title').text()
    expect(head).toBe('Last 30 runs, 10 with this defect')
    const lead = w.find('.dhead-info[data-testid="tor-meta"]').text()
    expect(lead, 'the header\u2019s lead-in carries the Overview head\u2019s sentence').toContain(head)
    expect(lead).not.toContain('Last 10 runs')
    w.unmount()
    // the served fixture alike (four runs, two carrying the defect)
    const w4 = await mountDetail()
    expect(w4.find('.dhead-info[data-testid="tor-meta"]').text()).toContain(w4.find('[data-testid="overview-timeline"] .tor-section-title').text())
    w4.unmount()
  })

  it('source gate: the head owns both numbers (no Counter beside them)', () => {
    // a third number on the head re-opened the 11-vs-2 disagreement
    const testid = OverviewTabRaw.indexOf('data-testid="overview-timeline"')
    const at = OverviewTabRaw.lastIndexOf('<TorSection', testid)
    const section = OverviewTabRaw.slice(at, OverviewTabRaw.indexOf('</TorSection>', testid))
    expect(section).toContain(':title="stripHead"')
    expect(section).not.toContain('Counter')
    expect(section).not.toContain(':count=')
  })
})

// ══ M4: plain words + the split Compare button ══════════════════════

describe('M4: no wire words, every surface has a visible entry', () => {
  it('the Compare action is a SPLIT button: the word links, the caret opens the picker', async () => {
    const w = await mountDetail()
    const link = w.find('[data-testid="action-compare"]')
    expect(link.exists()).toBe(true)
    expect(JSON.parse(link.attributes('data-to') ?? '')).toMatchObject({ name: 'defect-compare' })
    // the picker has NO visible entry point without the caret (X11):
    // the caret IS the entry, aria-expanded mirrors the picker
    const caret = w.find('[data-testid="action-compare-picker"]')
    expect(caret.exists()).toBe(true)
    expect(caret.attributes('aria-label')).toBe('Pick what to compare')
    expect(caret.attributes('aria-expanded')).toBe('false')
    await caret.trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="defect-compare-picker"]').exists()).toBe(true)
    expect(w.find('[data-testid="action-compare-picker"]').attributes('aria-expanded')).toBe('true')
    w.unmount()
  })

  it('the ? sheet lists Shift+C and speaks the verb table, never the wire verbs', () => {
    const rows = Object.fromEntries(DEFECTS_KEY_ROWS.map(({ key: k, label }) => [k, label]))
    expect(rows['C']).toBe('pick what to compare')
    expect(rows['v']).toBe('close as fixed')
    expect(rows['i']).toBe('close as not a defect (opens the strip)')
    expect(rows['a']).toBe('acknowledge')
    expect(rows['f']).toBe('mark fixed')
    // the wire words never ride the sheet
    const sheet = DEFECTS_KEY_ROWS.map(({ label }) => label).join(' ')
    expect(sheet).not.toMatch(/\bverify\b/)
    expect(sheet).not.toMatch(/\binvalidate\b/)
  })

  it('the registry Overview chip reads stateLabel and the facts line reads Suggested', () => {
    const pinia = createPinia()
    setActivePinia(pinia)
    const w = mount(DefectsOverview, {
      props: {
        rows: [defect({ id: 'da', state: 'known' }), defect({ id: 'db', state: 'verified' })],
        openRows: [defect({ id: 'da', state: 'known' })],
        lifecycle: 'open',
        openTotal: 1,
        closedTotal: 1,
        queueTotal: 2,
        mutesTotal: 0,
        timelines: {},
      },
      global: { plugins: [pinia] },
    })
    expect(w.find('[data-testid="ov-queue"] .fk').text()).toBe('Suggested')
    expect(w.find('[data-testid="ov-queue"] .fk').text()).not.toBe('Queue')
    // the row-mark grammar (fix-defect-icon-system §2a.6): the retired
    // fourth badge grammar (.state-chip, a neutral outlined word) is
    // gone — the latest-defects list renders DefectStatusGlyph, the
    // same glyph + tinted word every other defect surface wears
    const chip = w.find('[data-testid="ov-defect-da"] .glyph')
    expect(chip.text()).toBe(stateLabel('known'))
    expect(chip.attributes('data-glyph')).toBe('known') // the wire value stays addressable
    expect(chip.text()).not.toBe('known')
    expect(chip.classes()).toContain('failed') // the Open lane's one red
    // the copy never sends anyone to "the Queue" (the lane is retired)
    expect(w.text()).not.toContain('Queue')
    w.unmount()
  })
})

// ══ the Overview under a term (openspec fix-reader-visible-defects,
//    R7 to R9) ═══════════════════════════════════════════════════════

describe('the Overview never reads a narrowed list as the whole', () => {
  const one = defect({ id: 'da' })
  function overview(over: Record<string, unknown> = {}) {
    const pinia = createPinia()
    setActivePinia(pinia)
    return mount(DefectsOverview, {
      props: {
        rows: [one],
        openRows: [one],
        lifecycle: 'open' as 'open' | 'closed',
        openTotal: 4,
        closedTotal: 2,
        queueTotal: 0,
        mutesTotal: 0,
        timelines: {},
        ...over,
      },
      global: { plugins: [pinia] },
    })
  }
  const note = '[data-testid="ov-page-note"]'
  const oldest = '[data-testid="ov-oldest"]'
  const empty = '[data-testid="ov-latest-empty"]'

  it('with no term it reads as before: the page note and the oldest open fact', () => {
    const w = overview()
    expect(w.find(note).text()).toBe('showing the 1 most recent of 4 open defects.')
    expect(w.find(oldest).exists()).toBe(true)
    w.unmount()
  })

  it('a hit under a term: no "most recent of" note and no oldest open; the counts stay', () => {
    const w = overview({ narrowed: true })
    expect(w.find('[data-testid="ov-defect-da"]').exists()).toBe(true)
    expect(w.find(note).exists()).toBe(false)
    expect(w.find(oldest).exists()).toBe(false)
    expect(w.find('[data-testid="ov-open"]').text()).toBe('Open 4')
    expect(w.find('[data-testid="ov-closed"]').text()).toBe('Closed 2')
    w.unmount()
  })

  it('a miss under a term says that nothing matches, open and closed', () => {
    const open = overview({ narrowed: true, rows: [], openRows: [] })
    expect(open.find(empty).text()).toBe('No open defect matches.')
    expect(open.find(note).exists()).toBe(false)
    expect(open.find(oldest).exists()).toBe(false)
    open.unmount()
    const closed = overview({ narrowed: true, rows: [], openRows: [], lifecycle: 'closed' })
    expect(closed.find(empty).text()).toBe('No closed defect matches.')
    closed.unmount()
  })

  // openspec fix-false-claims-rest, R3 and R4: the caption and the bars'
  // label name one set in one set of words
  it.each([
    ['one', false, ['da'], ['da'], '1 open defect'],
    ['one, under a term', true, ['da'], ['da'], '1 matching open defect'],
    ['many', false, ['da', 'db'], ['da', 'db'], '2 open defects'],
    ['many, under a term', true, ['da', 'db'], ['da', 'db'], '2 matching open defects'],
    ['some of them', false, ['da', 'db'], ['da'], '1 of 2 open defects'],
    ['some of them, under a term', true, ['da', 'db'], ['da'], '1 of 2 matching open defects'],
  ])('the caption and the bars\u2019 label name the same set: %s', (_name, narrowed, ids, read, set) => {
    const rows = ids.map((id) => defect({ id }))
    const ticks = timeline([{ occurrences: 1 }, { occurrences: 1 }, { occurrences: 1 }])
    const w = overview({
      narrowed,
      rows,
      openRows: rows,
      timelines: Object.fromEntries(read.map((id) => [id, ticks])),
      timelineIds: read,
      matching: narrowed,
    })
    expect(w.find('[data-testid="ov-plot-cap"]').text()).toBe(
      `Occurrences in the 3 most recent runs that fired, across ${set}.`,
    )
    expect(w.find('[data-testid="defect-bars-plot"]').attributes('aria-label')).toBe(
      `Occurrences in each of the 3 most recent runs that fired, across ${set}`,
    )
    w.unmount()
  })
})

/**
 * The Test runs tab's match dimension + the retry law (openspec
 * add-defect-view-refactoring, owner round 2026-11-10, items 1+2+3+5):
 *
 *   full name    the test's full name is the row's PRIMARY label, the
 *                res_ id rides as auxiliary mono (item 2: "it is more
 *                important than the res_ id")
 *   match badge  every row states its honest derivation: matched
 *                (filled, failure family, dot glyph) / ran (hollow
 *                neutral, no glyph) / passed (filled, passed family,
 *                check) — shape plus tone, never color alone
 *   match chips  Match / No match / No passed over the runs scope,
 *                whole-set counts that never move under an active chip
 *   retries      attempts of one (case, run) pair NEVER render as peer
 *                rows: the latest attempt is the row, the count rides
 *                as an icon+number affordance, the full attempt list
 *                (each attempt with its own match flag) lives in the
 *                collapsible under the row
 *   header dots  the same wire's timeline fields refine the dots: the
 *                newest attempt's outcome governs (latestOccurrences),
 *                the aria name mentions retries, and ranNoMatch
 *                replaces the FX-2 nopass hedge with the honest
 *                failed-without-matching fact
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import RunsSurface from '@/components/defects/runs/RunsSurface.vue'
import DefectView from '@/components/defects/DefectView.vue'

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

const now = Date.now()

/** the three-run fixture (newest first):
 *  run B: case-1 matched with a retry behind it, case-2 ran (failed,
 *         no match), case-3 matched (the vs-live leg)
 *  run A: case-1 passed, case-3 matched + bodyDiffers
 *  run C: case-1 passed on the LATEST attempt after a matched attempt
 *         (the flaky story: the row is passed, attempt 1 matched) */
const RUN_B = 'run_01M6VZA2NM02VB4BP69STV7QT7'
const RUN_A = 'run_01M6VZA2NM02VB4BP69AAAAAAA'
const RUN_C = 'run_01M6VZA2NM02VB4BP69ZZZZZZZ'

function runsRow(over: Record<string, unknown>) {
  return {
    resultId: '',
    testrunId: RUN_B,
    caseId: 'case-1',
    caseName: 'test_login_fails',
    caseFullName: 'tests.LoginTests.test_login_fails',
    resultFullName: 'tests.LoginTests.test_login_fails[chrome]',
    runTitle: 'Python demo suite #31',
    branch: 'main',
    status: 'failed',
    messageFirstLine: 'expected 200, got 500',
    bodyDiffers: false,
    durationMs: 900,
    createdAt: now - 10_000,
    runTotal: 412,
    matchState: 'matched',
    retries: 0,
    attempts: [],
    ...over,
  }
}

const PAGE = {
  data: [
    runsRow({
      resultId: 'res_b1latest0000000000000000',
      retries: 1,
      attempts: [
        {
          resultId: 'res_b1first00000000000000000',
          status: 'failed',
          matched: true,
          durationMs: 800,
          at: now - 12_000,
          attemptNo: 1,
        },
        {
          resultId: 'res_b1latest0000000000000000',
          status: 'failed',
          matched: true,
          durationMs: 900,
          at: now - 10_000,
          attemptNo: 2,
        },
      ],
    }),
    runsRow({
      resultId: 'res_b2ran0000000000000000000',
      caseId: 'case-2',
      caseName: 'test_checkout_total',
      caseFullName: 'tests.CheckoutTests.test_checkout_total',
      resultFullName: 'tests.CheckoutTests.test_checkout_total',
      matchState: 'ran',
      messageFirstLine: 'timeout waiting for the card form',
    }),
    runsRow({
      resultId: 'res_b3matched00000000000000000',
      caseId: 'case-3',
      caseName: 'test_refund',
      caseFullName: 'tests.RefundTests.test_refund',
      resultFullName: 'tests.RefundTests.test_refund',
      matchState: 'matched',
      createdAt: now - 9_000,
    }),
    runsRow({
      resultId: 'res_a1passed00000000000000000',
      testrunId: RUN_A,
      runTitle: 'Python demo suite #25',
      caseId: 'case-1',
      caseName: 'test_login_fails',
      caseFullName: 'tests.LoginTests.test_login_fails',
      resultFullName: 'tests.LoginTests.test_login_fails[chrome]',
      status: 'passed',
      matchState: 'passed',
      messageFirstLine: '',
      createdAt: now - 300_000,
    }),
    runsRow({
      resultId: 'res_a3matched00000000000000000',
      testrunId: RUN_A,
      runTitle: 'Python demo suite #25',
      caseId: 'case-3',
      caseName: 'test_refund',
      caseFullName: 'tests.RefundTests.test_refund',
      resultFullName: 'tests.RefundTests.test_refund',
      matchState: 'matched',
      bodyDiffers: true,
      createdAt: now - 290_000,
    }),
    runsRow({
      resultId: 'res_c1passed00000000000000000',
      testrunId: RUN_C,
      runTitle: 'Python demo suite #19',
      caseId: 'case-1',
      caseName: 'test_login_fails',
      caseFullName: 'tests.LoginTests.test_login_fails',
      resultFullName: 'tests.LoginTests.test_login_fails[chrome]',
      status: 'passed',
      matchState: 'passed',
      messageFirstLine: '',
      retries: 1,
      attempts: [
        {
          resultId: 'res_c1failed0000000000000000',
          status: 'failed',
          matched: true,
          durationMs: 950,
          at: now - 502_000,
          attemptNo: 1,
        },
        {
          resultId: 'res_c1passed00000000000000000',
          status: 'passed',
          matched: false,
          durationMs: 400,
          at: now - 500_000,
          attemptNo: 2,
        },
      ],
      createdAt: now - 500_000,
    }),
  ],
  links: { next: '' },
}

function mountTab(page: unknown = PAGE) {
  apiMock.mockReset()
  apiMock.mockImplementation(() => Promise.resolve(page))
  const pinia = createPinia()
  setActivePinia(pinia)
  const wrapper = mount(RunsSurface, {
    props: { project: 'p1', subjectKind: 'defect', subjectId: 'd1' },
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
  return flushPromises().then(() => wrapper)
}

beforeEach(() => {
  vi.clearAllMocks()
})

afterEach(() => {
  document.body.innerHTML = ''
})

const byTid = (w: Awaited<ReturnType<typeof mountTab>>, tid: string) =>
  w.find(`[data-testid="${tid}"]`)

// ── item 2: the full name is the label; the res_ id rides the panel ────────

describe('the row label anatomy (owner item 2 + fix-ui-polish item 2)', () => {
  it('the case full name is the primary label; the res_ id lives in the expanded panel, never at list level', async () => {
    const w = await mountTab()
    const row = byTid(w, 'runs-row-res_b1latest0000000000000000')
    const main = row.find('.r-main')
    expect(main.text()).toContain('tests.LoginTests.test_login_fails')
    // fix-ui-polish item 2: the id was noise at list level — the row
    // strip carries NO res_ text; the full id rides the anchor's title
    expect(main.text()).not.toContain('res_b1lates')
    expect(row.text()).not.toContain('res_b1lates')
    expect(main.attributes('title')).toContain('res_b1latest0000000000000000')
    // the expanded panel carries the FULL id (mono, titled)
    await byTid(w, 'runs-expand-res_b1latest0000000000000000').trigger('click')
    await flushPromises()
    const rid = byTid(w, 'runs-rid-res_b1latest0000000000000000')
    expect(rid.exists()).toBe(true)
    expect(rid.text()).toBe('res_b1latest0000000000000000')
    expect(rid.classes()).toContain('tor-mono')
    expect(rid.attributes('title')).toBe('res_b1latest0000000000000000')
    w.unmount()
  })

  it('the status word is gone from the row; the shape-coded icon carries it in title/aria (fix-ui-polish item 1)', async () => {
    const w = await mountTab()
    // no visible status word anywhere in the list
    expect(w.findAll('.r-status-word')).toHaveLength(0)
    const row = byTid(w, 'runs-row-res_b1latest0000000000000000')
    expect(row.text()).not.toMatch(/\bfailed\b/)
    // the word rides the status icon's title + aria-label
    // openspec unify-defects-runs-anatomy (D25): the icon rides the
    // row's STATUS slot on the TorListRow (beside the disclosure gutter),
    // no longer inside the result link; its title/aria carry the word
    const icon = row.find('.r-status')
    expect(icon.attributes('title')).toBe('Failed')
    expect(icon.attributes('aria-label')).toBe('Failed')
    expect(icon.attributes('role')).toBe('img')
    w.unmount()
  })
})

// ── items 1+3: the match badge, honest and never color alone ─────────────────

describe('the match badge (the honest derivations)', () => {
  it('matched fills in the failure family with a glyph; ran is hollow neutral; passed carries the check', async () => {
    const w = await mountTab()
    const matched = byTid(w, 'runs-match-res_b1latest0000000000000000')
    expect(matched.classes()).toContain('matched')
    expect(matched.classes()).not.toContain('ran')
    expect(matched.text()).toContain('match')
    expect(matched.find('svg').exists()).toBe(true)
    const ran = byTid(w, 'runs-match-res_b2ran0000000000000000000')
    expect(ran.classes()).toContain('ran')
    expect(ran.text()).toContain('no match')
    expect(ran.find('svg').exists()).toBe(false) // shape difference: no glyph
    const passed = byTid(w, 'runs-match-res_a1passed00000000000000000')
    expect(passed.classes()).toContain('passed')
    expect(passed.text()).toContain('passed')
    expect(passed.find('svg').exists()).toBe(true)
    w.unmount()
  })

  it('the run group count reads the MATCHED rows; a green run honestly reads 0', async () => {
    const w = await mountTab()
    // opus 1.6: the count reads the tree-group anatomy — Counter
    // island + muted 'of N'; the FULL sentence rides title/aria
    const cb = byTid(w, `runs-count-${RUN_B}`)
    expect(cb.attributes('title')).toBe('2 of 412 failed with this defect')
    expect(cb.text()).toContain('of 412')
    const cc = byTid(w, `runs-count-${RUN_C}`)
    expect(cc.attributes('title')).toBe('0 of 412 failed with this defect')
    expect(cc.text()).toContain('of 412')
    w.unmount()
  })
})

// ── item 3: the match chips, whole-set counts that never move ────────────────

describe('the match chips (Match / No match / the Passed inclusion toggle)', () => {
  it('carry whole-set counts over the loaded rows', async () => {
    const w = await mountTab()
    expect(byTid(w, 'runs-chip-match').text()).toContain('3') // b1, b3, a3
    expect(byTid(w, 'runs-chip-nomatch').text()).toContain('1') // b2
    // the Passed toggle counts the passed rows (the toggled set)
    expect(byTid(w, 'runs-chip-passed').text()).toContain('2') // a1 + c1
    w.unmount()
  })

  it('filter the match dimension; the counts never move under an active chip', async () => {
    const w = await mountTab()
    await byTid(w, 'runs-chip-match').trigger('click')
    expect(byTid(w, 'runs-row-res_b1latest0000000000000000').exists()).toBe(true)
    expect(byTid(w, 'runs-row-res_b2ran0000000000000000000').exists()).toBe(false)
    expect(byTid(w, 'runs-row-res_a1passed00000000000000000').exists()).toBe(false)
    // the owner's chip law (item 4's runs-tab precedent): whole-set
    // numbers stay put while the filter narrows the view
    expect(byTid(w, 'runs-chip-match').text()).toContain('3')
    expect(byTid(w, 'runs-chip-nomatch').text()).toContain('1')
    expect(byTid(w, 'runs-chip-passed').text()).toContain('2')
    // Passed is an INCLUSION toggle (owner ruling 2026-11-11): ON by
    // default (passed rows visible); OFF hides exactly the green rows
    await byTid(w, 'runs-chip-match').trigger('click')
    await byTid(w, 'runs-chip-passed').trigger('click')
    expect(byTid(w, 'runs-row-res_b1latest0000000000000000').exists()).toBe(true)
    expect(byTid(w, 'runs-row-res_b2ran0000000000000000000').exists()).toBe(true)
    expect(byTid(w, 'runs-row-res_a1passed00000000000000000').exists()).toBe(false)
    w.unmount()
  })
})

// ── item 5: the retry law, never peer rows ───────────────────────────────────

describe('the retry law (attempts are not peer rows)', () => {
  it('the retry count rides as an affordance; the attempt list lives in the collapsible', async () => {
    const w = await mountTab()
    const retry = byTid(w, 'runs-retry-res_b1latest0000000000000000')
    expect(retry.text()).toContain('1')
    expect(retry.find('svg').exists()).toBe(true) // icon + number, never color alone
    expect(retry.attributes('aria-expanded')).toBe('false')
    // the earlier attempt is NOT a peer row
    expect(byTid(w, 'runs-row-res_b1first00000000000000000').exists()).toBe(false)
    await retry.trigger('click')
    expect(byTid(w, 'runs-retry-res_b1latest0000000000000000').attributes('aria-expanded')).toBe('true')
    const list = byTid(w, 'runs-attempts-res_b1latest0000000000000000')
    expect(list.findAll('li')).toHaveLength(2)
    const texts = list.findAll('li').map((li) => li.text())
    expect(texts[0]).toContain('attempt 1')
    expect(texts[1]).toContain('attempt 2')
    expect(texts[1]).toContain('latest')
    // per-attempt match flags (the last attempt is the row's state)
    expect(texts[0]).toContain('match')
    expect(list.findAll('li')[1].find('.r-match').classes()).toContain('matched')
    w.unmount()
  })

  it('the flaky story: a matched earlier attempt under a PASSED row keeps its history in the collapsible', async () => {
    const w = await mountTab()
    // the row reads the newest attempt's outcome: passed
    expect(byTid(w, 'runs-match-res_c1passed00000000000000000').classes()).toContain('passed')
    expect(byTid(w, 'runs-retry-res_c1passed00000000000000000').text()).toContain('1')
    await byTid(w, 'runs-retry-res_c1passed00000000000000000').trigger('click')
    const list = byTid(w, 'runs-attempts-res_c1passed00000000000000000')
    const first = list.findAll('li')[0]
    expect(first.text()).toContain('attempt 1')
    expect(first.find('.r-match').classes()).toContain('matched') // it fired, then passed
    w.unmount()
  })
})

// ── the vs verb rides failure rows only ──────────────────────────────────────

describe('the vs verb under the wider row set', () => {
  it('failure rows pair with the same case in the base run; passed rows carry no vs at all', async () => {
    const w = await mountTab()
    // case-3 matched in both runs: a live compare entry (M6: the
    // first-cell icon button)
    expect(byTid(w, 'runs-compare-res_b3matched00000000000000000').exists()).toBe(true)
    // ran rows keep the honest degrade with its reason (no case-2
    // occurrence in the base) — the muted glyph carries the reason
    expect(byTid(w, 'runs-compare-dead-res_b2ran0000000000000000000').exists()).toBe(true)
    expect(
      byTid(w, 'runs-compare-dead-res_b2ran0000000000000000000').attributes('aria-label'),
    ).toContain('no occurrence of this defect in')
    // passed rows: no compare entry at all (nothing to diff), never a
    // dead control
    expect(byTid(w, 'runs-compare-res_c1passed00000000000000000').exists()).toBe(false)
    expect(byTid(w, 'runs-compare-dead-res_c1passed00000000000000000').exists()).toBe(false)
    w.unmount()
  })
})

// ── the header dots over the same wire's timeline fields ─────────────────────

const dotDefect = () =>
  ({
    id: 'd1',
    projectId: 'p1',
    title: 'login 500s',
    state: 'known',
    category: 'product',
    createdBy: 'tester',
    createdAt: now - 100_000,
    updatedAt: now - 1_000,
    occurrences: 9,
    lastOccurrenceAt: now - 1_000,
    caseCount: 1,
  }) as never

async function mountDetail(feed: unknown[]) {
  apiMock.mockReset()
  apiMock.mockImplementation((path: string, opts?: { method?: string }) => {
    const method = opts?.method ?? 'GET'
    if (/\/defects\/d\d+$/.test(path) && method === 'GET')
      return Promise.resolve({
        data: {
          defect: dotDefect(),
          links: [{ caseId: 'case-1', fullName: 'Login flow', createdAt: now }],
          occurrences: [] as unknown[],
          mutes: [],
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
      rows: [dotDefect()],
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
          template: '<a :href="typeof to === \'string\' ? to : \'#\'"><slot /></a>',
        },
      },
    },
    attachTo: document.body,
  })
  await flushPromises()
  return w
}

describe('the header dots (the retry law + the ranNoMatch fact)', () => {
  it('the newest attempt governs: a matched retry under a passed latest reads PASS, the aria names the retries', async () => {
    const w = await mountDetail([
      { testrunId: 'run-0', runTitle: 'nightly #9', branch: 'main', at: now - 1_000,
        occurrences: 1, evidence: true, latestOccurrences: 0, ranNoMatch: 0, retries: 2 },
    ])
    const items = w.findAll('[data-testid="defect-hit-dots"] .info-history-item')
    const dots = w.findAll('[data-testid="defect-hit-dots"] .info-history-dot')
    expect(dots[0]!.classes()).toEqual(expect.arrayContaining(['hist-status-passed']))
    expect(items[0]!.attributes('aria-label')).toContain('a linked case passed')
    expect(items[0]!.attributes('aria-label')).toContain('2 retries in this run')
    w.unmount()
  })

  it('a latest-attempt match is the hit; an older feed without the fields degrades to the FX-2 law', async () => {
    const w = await mountDetail([
      { testrunId: 'run-1', runTitle: 'nightly #8', branch: 'main', at: now - 9_000,
        occurrences: 1, evidence: false }, // legacy feed shape (rendered first: oldest)
      { testrunId: 'run-0', runTitle: 'nightly #9', branch: 'main', at: now - 1_000,
        occurrences: 3, evidence: false, latestOccurrences: 2, ranNoMatch: 0, retries: 1 },
    ])
    const items = w.findAll('[data-testid="defect-hit-dots"] .info-history-item')
    const dots = w.findAll('[data-testid="defect-hit-dots"] .info-history-dot')
    expect(dots[0]!.classes()).toEqual(expect.arrayContaining(['hist-status-failed']))
    expect(items[0]!.attributes('aria-label')).toContain('2 failures of this defect on the latest attempt')
    // the legacy tick (no latestOccurrences) falls back to occurrences
    expect(dots[1]!.classes()).toEqual(expect.arrayContaining(['hist-status-failed']))
    expect(items[1]!.attributes('aria-label')).toContain('1 failure of this defect on the latest attempt')
    w.unmount()
  })

  it('ranNoMatch replaces the nopass hedge: the dot names the failed-without-matching fact', async () => {
    const w = await mountDetail([
      { testrunId: 'run-0', runTitle: 'nightly #9', branch: 'main', at: now - 1_000,
        occurrences: 0, evidence: false, latestOccurrences: 0, ranNoMatch: 2, retries: 0 },
    ])
    const items = w.findAll('[data-testid="defect-hit-dots"] .info-history-item')
    const dots = w.findAll('[data-testid="defect-hit-dots"] .info-history-dot')
    expect(dots[0]!.classes()).toEqual(expect.arrayContaining(['hist-nopass', 'hollow']))
    expect(items[0]!.attributes('aria-label')).toContain(
      '2 linked cases failed without matching this defect',
    )
    w.unmount()
  })
})

/**
 * Storage view spec (openspec add-storage-analytics-retention): the
 * org totals strip carries the label laws (union bytes, pinned, DB
 * method), the per-project table renders non-additive figures with
 * estimate labels, the quota bar appears only when a quota exists, the
 * 403 admin-plane state guides instead of blanking, and trend sparklines
 * ride the snapshot points.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  ApiError: class ApiError extends Error {
    status: number
    code: string
    guidance?: string
    constructor(status: number, code: string, message: string, guidance?: string) {
      super(message)
      this.status = status
      this.code = code
      this.guidance = guidance
    }
  },
  storedKey: () => '',
  storeKey: () => {},
}))

const StorageView = (await import('@/views/StorageView.vue')).default
import type { UsageView } from '@/api/usage'

function view(over: Partial<UsageView> = {}): UsageView {
  return {
    scope: 'org',
    org_id: null,
    generated_at: 1730000000000,
    as_of: Date.now() - 5 * 60_000,
    blob_bytes: 400,
    blob_bytes_additive: false,
    pinned_blob_bytes: 100,
    db_bytes: 8192,
    db_bytes_method: 'page_count*page_size',
    result_rows: 12,
    attachment_count: 3,
    quota: { bytes: 0, used: 400, pct: null, soft_pct: 0.8, over_soft: false, quota_unreachable: false },
    retention: {
      attachments_large_days: 7, attachments_days: 30, raw_passed_days: 14,
      raw_failed_days: 180, result_grace_days: 30, testrun_days: 365,
      access_grace_days: 14, override: false, rules: 0,
    },
    projects: [
      {
        id: 'pa', blob_bytes: 400, pinned_blob_bytes: 100, db_bytes: 4096, db_bytes_estimate: true,
        db_bytes_method: 'row-proportional-estimate', result_rows: 6, attachment_count: 2,
        quota: null,
        retention: {
          attachments_large_days: 7, attachments_days: 5, raw_passed_days: 14,
          raw_failed_days: 180, result_grace_days: 30, testrun_days: 365,
          access_grace_days: 7, override: true, rules: 1,
        },
        trend: [
          { day: '2026-11-01', blob_bytes: 300, db_bytes: 3800, result_rows: 5, attachment_count: 2, pinned_blob_bytes: 0 },
          { day: '2026-11-02', blob_bytes: 400, db_bytes: 4096, result_rows: 6, attachment_count: 2, pinned_blob_bytes: 100 },
        ],
      },
      {
        id: 'pb', blob_bytes: 400, pinned_blob_bytes: 0, db_bytes: 2048, db_bytes_estimate: true,
        db_bytes_method: 'row-proportional-estimate', result_rows: 6, attachment_count: 1,
        quota: null,
        retention: {
          attachments_large_days: 7, attachments_days: 30, raw_passed_days: 14,
          raw_failed_days: 180, result_grace_days: 30, testrun_days: 365,
          access_grace_days: 0, override: false, rules: 0,
        },
        trend: [],
      },
    ],
    trend: [
      { day: '2026-11-02', blob_bytes: 400, db_bytes: 8192, result_rows: 12, attachment_count: 3, pinned_blob_bytes: 100 },
    ],
    next_sweep: { estimate: true, at: new Date(Date.now() + 3600_000).toISOString(), interval: '24h0m0s', anchor: '02:00', last_run_at: 0, last_outcome: '' },
    ...over,
  }
}

describe('StorageView', () => {
  beforeEach(() => {
    apiMock.mockReset()
  })
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('renders the four figures in the reader\'s words, the method and the exact bytes in the tooltips', async () => {
    apiMock.mockResolvedValue({ data: view() })
    const w = mount(StorageView)
    await flushPromises()
    const figures = w.findAll('.stat').map((f) => [
      f.find('.tor-eyebrow').text(),
      f.find('.stat-note').text(),
      f.attributes('title'),
    ])
    expect(figures).toEqual([
      ['Attachments', 'each file counted once', `${(400).toLocaleString()} bytes. Includes run artifacts, comment attachments and space icons.`],
      ['Pinned', 'kept forever, counts toward the quota', undefined],
      ['Database', 'the whole database', `${(8192).toLocaleString()} bytes, measured by page_count*page_size`],
      ['Test results', 'with 3 attachments', undefined],
    ])
    // the probe's name, the blobs, the ledger and the rollup are nowhere in
    // the VISIBLE text (w.text() reads no attribute)
    const text = w.text()
    expect(text).not.toMatch(/page_count|row-proportional|blob|ledger|rollup|dedupe|\bDB\b|NOT additive/i)
    expect(text).toContain('What is stored, in total and per project. Updated hourly.')
    expect(w.find('.stamp').attributes('title')).toBe('When these figures were last updated')
    expect(apiMock).toHaveBeenCalledWith('/api/v1/admin/usage', expect.objectContaining({
      params: expect.objectContaining({ scope: 'org', days: 14 }),
    }))
    w.unmount()
  })

  it('says what the project rows are: they do not add up, and the database sizes are estimates', async () => {
    apiMock.mockResolvedValue({ data: view() })
    const w = mount(StorageView)
    await flushPromises()
    expect(w.find('.table-note').text().replace(/\s+/g, ' ')).toBe(
      'A file used by two projects counts in both, so the rows do not add up to the total. Database sizes per project are estimates.',
    )
    expect(w.findAll('thead th').map((h) => h.text())).toEqual([
      'Project', 'Attachments', 'Trend (14d)', 'Pinned', 'Database (estimate)', 'Test results', 'Quota', 'Retention',
    ])
    expect(w.findComponent({ name: 'MetricSparkline' }).props('name')).toBe('pa attachments')
    w.unmount()
  })

  it('the pinned stat with an absent value wears EMPTY_VALUE, never a bare hyphen (STO-1, fix-micro-2026-12-07)', async () => {
    const { EMPTY_VALUE } = await import('@/lib/format')
    apiMock.mockResolvedValue({ data: view({ pinned_blob_bytes: 0 }) })
    const w = mount(StorageView)
    await flushPromises()
    const stat = w.findAll('.stat').find((s) => s.find('.tor-eyebrow').text() === 'Pinned')!
    expect(stat.exists()).toBe(true)
    // the absent-value glyph law (@/lib/format): the em dash, not '-'
    expect(stat.find('.stat-value').text()).toBe(EMPTY_VALUE)
    w.unmount()
  })

  it('renders per-project rows: override markers, sparkline only with points', async () => {
    apiMock.mockResolvedValue({ data: view() })
    const w = mount(StorageView)
    await flushPromises()
    const rows = w.findAll('tbody tr')
    expect(rows).toHaveLength(2)
    expect(rows[0]!.text()).toContain('pa')
    expect(rows[0]!.text()).toContain('shortened')
    expect(rows[1]!.findAll('td').at(-1)!.text()).toBe('default')
    expect(rows[1]!.text()).toContain('no snapshots yet')
    w.unmount()
  })

  it('shows the quota bar only when a quota is configured, in its three states', async () => {
    apiMock.mockResolvedValue({ data: view({ quota: { bytes: 1000, used: 400, pct: 0.4, soft_pct: 0.8, over_soft: false, quota_unreachable: false } }) })
    const w = mount(StorageView)
    await flushPromises()
    expect(w.find('.bar').attributes('aria-label')).toBe('Quota used: 400 B of 1000 B · 40%')
    expect(w.find('.quota-text').text()).toContain('400 B')
    expect(w.find('.flag').exists()).toBe(false)
    w.unmount()

    apiMock.mockResolvedValue({ data: view({ quota: { bytes: 100, used: 400, pct: 4, soft_pct: 0.8, over_soft: true, quota_unreachable: true } }) })
    const over = mount(StorageView)
    await flushPromises()
    expect(over.find('.flag').exists()).toBe(true)
    over.unmount()

    apiMock.mockResolvedValue({ data: view() })
    const w2 = mount(StorageView)
    await flushPromises()
    expect(w2.find('.bar').exists()).toBe(false)
    expect(w2.find('.quota-text').text()).toBe('No quota set')
    w2.unmount()
  })

  it('over quota with a live run\'s data left: the sentence names the run in progress (Q1: the walk never touches a live run)', async () => {
    apiMock.mockResolvedValue({ data: view({ quota: { bytes: 100, used: 400, pct: 4, soft_pct: 0.8, over_soft: true, quota_unreachable: true } }) })
    const w = mount(StorageView)
    await flushPromises()
    expect(w.find('.flag').text()).toBe(
      'Over quota: everything deletable is pinned or protected by a keep rule, or belongs to a run still in progress.',
    )
    expect(w.text()).not.toContain('everything left is pinned')
    w.unmount()
  })

  it('the figure\'s note counts its attachments in the singular at 1, in the plural at 2 (D1)', async () => {
    for (const [n, note] of [[1, 'with 1 attachment'], [2, 'with 2 attachments']] as const) {
      apiMock.mockResolvedValue({ data: view({ attachment_count: n }) })
      const w = mount(StorageView)
      await flushPromises()
      const stat = w.findAll('.stat').find((s) => s.find('.tor-eyebrow').text() === 'Test results')!
      expect(stat.find('.stat-note').text()).toBe(note)
      w.unmount()
    }
  })

  it('the phone row counts its test results in the singular at 1, in the plural at 2 (D1)', async () => {
    // the narrow tier: the two-line rows render instead of the wide table
    vi.stubGlobal('matchMedia', (q: string) => ({ matches: /min-width: 641px/.test(q), media: q, addEventListener: () => {}, removeEventListener: () => {} }))
    try {
      const counted = view()
      counted.projects![0] = { ...counted.projects![0]!, result_rows: 1 }
      counted.projects![1] = { ...counted.projects![1]!, result_rows: 2 }
      apiMock.mockResolvedValue({ data: counted })
      const w = mount(StorageView)
      await flushPromises()
      const spans = (id: string) => w.find(`[data-testid="storage-row-${id}"]`).findAll('span').map((s) => s.text())
      expect(spans('pa')).toContain('1 test result')
      expect(spans('pa')).not.toContain('1 test results')
      expect(spans('pb')).toContain('2 test results')
      w.unmount()
    } finally {
      vi.unstubAllGlobals()
    }
  })

  it('P6: degrades a 403 into the admin-plane guidance state — the surface\'s own credential sentence stands (R3, fix-error-copy-by-kind-everywhere)', async () => {
    const { ApiError } = await import('@/api/client')
    apiMock.mockRejectedValue(new ApiError(403, 'forbidden', 'missing scope: usage:read'))
    const w = mount(StorageView)
    await flushPromises()
    const alert = w.find('.state[role="alert"]')
    expect(alert.exists()).toBe(true)
    expect(alert.find('.state-title').text()).toBe('Storage analytics are on the admin plane')
    expect(alert.find('.state-hint').text()).toBe('use an admin key, or ask for a key with the usage:read grant')
    expect(alert.text()).not.toContain('API key')
    expect(w.find('table').exists()).toBe(false)
    w.unmount()
  })

  it('P6: a 401 keeps the admin-plane pair verbatim too (M6: the table\'s reachability hint replacing it reds)', async () => {
    const { ApiError } = await import('@/api/client')
    apiMock.mockRejectedValue(new ApiError(401, 'unauthorized', 'missing bearer'))
    const w = mount(StorageView)
    await flushPromises()
    const alert = w.find('.state[role="alert"]')
    expect(alert.find('.state-title').text()).toBe('Storage analytics are on the admin plane')
    expect(alert.find('.state-hint').text()).toBe('use an admin key, or ask for a key with the usage:read grant')
    w.unmount()
  })

  /** the value of one line of the retention band, by its term */
  const bandLine = (w: ReturnType<typeof mount>, term: string): string =>
    w.findAll('.ladder-row').find((r) => r.find('dt').text() === term)!.find('dd').text()

  /** every rung as [its tooltip, its text], in order */
  const rungs = (w: ReturnType<typeof mount>): [string | undefined, string][] =>
    w.findAll('.ladder dd [title]').map((r) => [r.attributes('title'), r.text()])

  it('reads "Kept for": every rung with its number, its stored key in the tooltip', async () => {
    apiMock.mockResolvedValue({ data: view() })
    const w = mount(StorageView)
    await flushPromises()
    expect(rungs(w)).toEqual([
      ['attachments_large_days', '7d large attachments'],
      ['attachments_days', '30d attachments'],
      ['raw_passed_days', '14d raw files of passed tests'],
      ['raw_failed_days', '180d raw files of failed tests'],
      ['result_grace_days', '30d more for test results'],
      ['testrun_days', '365d test runs'],
      ['access_grace_days', '14d after the last view'],
    ])
    // the line as it reads, separators and all
    expect(bandLine(w, 'Kept for')).toBe(rungs(w).map(([, t]) => t).join(' · '))
    expect(w.text()).not.toMatch(/Retention ladder|run rows|result grace|access grace|_days/)
    w.unmount()
  })

  it("renders the access grace's 0 as words (never a bare rung)", async () => {
    apiMock.mockResolvedValue({ data: view({ retention: { ...view().retention!, access_grace_days: 0 } }) })
    const w = mount(StorageView)
    await flushPromises()
    expect(rungs(w).at(-1)).toEqual(['access_grace_days', 'no extra time after a view'])
    expect(bandLine(w, 'Kept for')).not.toContain('0d after the last view')
    w.unmount()
  })

  it('names the next cleanup: ahead, past due, and without a fixed time (TESTORAMA_GC_AT=off)', async () => {
    const sweep = (offset: number, anchor: string) => ({
      estimate: true, at: new Date(Date.now() + offset).toISOString(), interval: '24h0m0s', anchor, last_run_at: 0, last_outcome: '',
    })
    const CASES: [number, string, string][] = [
      [3600_000, '02:00', 'in about 1 h, daily at 02:00 server time'],
      [-60_000, '02:00', 'due now, daily at 02:00 server time'],
      [24 * 3600_000, '', 'in about 24 h'],
      [-60_000, '', 'due now'],
    ]
    for (const [offset, anchor, want] of CASES) {
      apiMock.mockResolvedValue({ data: view({ next_sweep: sweep(offset, anchor) }) })
      const w = mount(StorageView)
      await flushPromises()
      expect(bandLine(w, 'Next cleanup')).toBe(want)
      w.unmount()
    }
  })

  it('survives a null trend on a project card (mid-first-upload shape)', async () => {
    // Owner crash: fresh DB + active upload — no usage_snapshots exist
    // yet and the server once marshaled the nil trend as null; the
    // view must render "no snapshots yet", never throw reading .map
    const broken = view()
    for (const p of broken.projects!) {
      // @ts-expect-error deliberately malformed payload (server bug shape)
      p.trend = null
    }
    // @ts-expect-error deliberately malformed payload (server bug shape)
    broken.trend = null
    apiMock.mockResolvedValue({ data: broken })
    const w = mount(StorageView)
    await flushPromises()
    expect(w.text()).toContain('no snapshots yet')
    expect(w.text()).toContain('pa')
    expect(w.text()).toContain('pb')
    w.unmount()
  })

  it('the narrow two-line rows say an empty figure in words (the UI review of anatomy lane F, round 1, item 4): never "- pinned", the way the quota already says "no quota"', async () => {
    // the narrow tier (820): matchMedia steered (the viewport.spec pattern); the
    // two-line TorListRow form renders instead of the wide table
    vi.stubGlobal('matchMedia', (q: string) => ({ matches: /min-width: 641px/.test(q), media: q, addEventListener: () => {}, removeEventListener: () => {} }))
    try {
      apiMock.mockResolvedValue({ data: view() })
      const w = mount(StorageView)
      await flushPromises()
      const rows = w.find('[data-testid="storage-rows"]')
      expect(rows.exists(), 'the narrow form is the <ul> of two-line rows').toBe(true)
      expect(w.find('table').exists()).toBe(false)
      // pa carries its figures; pb has 0 pinned bytes: the words, never the dash
      const pa = w.find('[data-testid="storage-row-pa"]').text()
      expect(pa).toContain('400 B attachments')
      expect(pa).toContain('100 B pinned')
      expect(pa).toContain('4.0 KiB database')
      expect(pa).toContain('6 test results')
      expect(pa).toContain('shortened retention')
      expect(w.find('[data-testid="storage-row-pb"]').text()).toContain('none pinned')
      expect(w.find('[data-testid="storage-row-pb"]').text()).toContain('default retention')
      expect(rows.text()).not.toMatch(/- attachments|- pinned|- database/)
      w.unmount()

      // a project that holds nothing says so, and names no blob, DB or row
      const empty = view()
      empty.projects![1] = { ...empty.projects![1]!, blob_bytes: 0, db_bytes: 0 }
      apiMock.mockResolvedValue({ data: empty })
      const w2 = mount(StorageView)
      await flushPromises()
      const pb = w2.find('[data-testid="storage-row-pb"]').text()
      expect(pb).toContain('no attachments')
      expect(pb).toContain('no database size')
      expect(pb).not.toMatch(/blob|\bDB\b|\brows\b|org /)
      w2.unmount()
    } finally {
      vi.unstubAllGlobals()
    }
  })

  it('renders the as-of stamp and states the rollup delta policy (the simulated clock: both sides of midnight)', async () => {
    // THE SIMULATED CLOCK (fix-test-mechanics-batch-10, item 2): the
    // fixture's relative stamp (now − 5 min) meets asOfLabel's same-day
    // comparison — a whole-suite run inside the first five minutes after
    // local midnight landed the stamp on the previous day and red the
    // time-only regex (the recorded red: the error-copy round 2 record, §4).
    // The cell fixes the clock instead and drives both sides of a midnight
    // it owns; vitest fakes Date itself, so the fixture's Date.now() and
    // the view's new Date() follow the same simulated clock — the cell
    // reads the real clock never and is green at every real wall-clock
    // time by construction. shouldAdvanceTime (the prefsStore.spec shape)
    // keeps flushPromises' setImmediate scheduler firing under the fake.
    vi.useFakeTimers({ shouldAdvanceTime: true })
    try {
      // 23:59 local: the fresh fixture (the simulated now − 5 min) shares
      // the stamp's calendar day — the time-only form, the standing
      // expectation; the rollup-delta copy rides this leg.
      vi.setSystemTime(new Date(2026, 11, 19, 23, 59, 0).getTime())
      apiMock.mockResolvedValue({ data: view() })
      const w = mount(StorageView)
      await flushPromises()
      // the freshness law: the stamp names the data's age, the copy says
      // how often it changes
      expect(w.find('.stamp').text()).toMatch(/^as of \d{1,2}:\d{2}/)
      expect(w.text()).toContain('Updated hourly.')
      w.unmount()

      // 00:01 the next day, the fresh fixture REBUILT from the same
      // simulated now: the stamp lands on the PREVIOUS day — the dated
      // form, its expectation built with the same comparison and the same
      // formatter the view runs (the sibling cell's precedent, never a
      // hard-coded string). M2-a (the comparison removed → always
      // time-only) reds here; M2-b (the comparison inverted → always
      // dated) reds at the 23:59 leg above; M2-c (the clock control
      // removed) is the standing defect back — its red rate is the
      // five-minute window itself, a red under repetition being evidence,
      // never the oracle.
      vi.setSystemTime(new Date(2026, 11, 20, 0, 1, 0).getTime())
      const envelope = view()
      apiMock.mockResolvedValue({ data: envelope })
      const w2 = mount(StorageView)
      await flushPromises()
      const stampOf = (v: UsageView): string => {
        const at = new Date(v.as_of)
        const sameDay = new Date(v.as_of).toDateString() === new Date().toDateString()
        const hm = at.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
        return sameDay ? `as of ${hm}` : `as of ${at.toLocaleDateString([], { month: 'short', day: 'numeric' })}, ${hm}`
      }
      expect(w2.find('.stamp').text()).toBe(stampOf(envelope))
      w2.unmount()
    } finally {
      vi.useRealTimers()
    }
  })

  it('renders a stale stamp with its date, and the live label on the fallback', async () => {
    // older than today → the date rides along; the time renders in the
    // RUNNER's locale, so the expectation is built with the same
    // formatter the view uses (never a hard-coded 24h string)
    const old = new Date()
    old.setDate(old.getDate() - 3)
    old.setHours(23, 45, 0, 0)
    apiMock.mockResolvedValue({ data: view({ as_of: old.getTime() }) })
    const w = mount(StorageView)
    await flushPromises()
    const hm = old.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
    const stamp = w.find('.stamp').text()
    expect(stamp).toMatch(/^as of [A-Za-z]{3} \d{1,2}, /)
    expect(stamp).toContain(hm)
    w.unmount()

    // as_of = 0: the no-rollup-yet fallback answered live
    apiMock.mockResolvedValue({ data: view({ as_of: 0 }) })
    const w2 = mount(StorageView)
    await flushPromises()
    expect(w2.find('.stamp').text()).toBe('live figures')
    expect(w2.find('.stamp').attributes('title')).toBe('Counted just now')
    w2.unmount()
  })

  it('refresh recomputes on demand and swaps the fresh envelope in', async () => {
    apiMock.mockResolvedValueOnce({ data: view() })
    const fresh = view({ as_of: Date.now(), blob_bytes: 900, pinned_blob_bytes: 250 })
    apiMock.mockResolvedValueOnce({ data: fresh })
    const w = mount(StorageView)
    await flushPromises()
    expect(w.find('.stat-value').text()).toContain('400 B')
    await w.find('[data-testid="storage-refresh"]').trigger('click')
    await flushPromises()
    // the verb POSTs the refresh endpoint with the same query shape
    expect(apiMock).toHaveBeenLastCalledWith('/api/v1/admin/usage/refresh', expect.objectContaining({
      method: 'POST',
      params: expect.objectContaining({ scope: 'org', days: 14 }),
    }))
    // the fresh envelope swapped in without a remount
    const stats = w.findAll('.stat-value').map(s => s.text())
    expect(stats[0]).toContain('900 B')
    expect(stats[1]).toContain('250 B')
    w.unmount()
  })

  it('keeps the rendered figures when a refresh fails', async () => {
    apiMock.mockResolvedValueOnce({ data: view() })
    apiMock.mockRejectedValueOnce(new Error('ledger busy'))
    const w = mount(StorageView)
    await flushPromises()
    await w.find('[data-testid="storage-refresh"]').trigger('click')
    await flushPromises()
    // the failure line (failText's sentence: what happened, then what to do)
    expect(w.text()).toContain('Refresh failed: ledger busy')
    // the previously rendered figures stay on the page
    expect(w.find('.stat-value').text()).toContain('400 B')
    expect(w.find('table').exists()).toBe(true)
    w.unmount()
  })
})

// ── the error copy by kind (openspec fix-error-copy-by-kind-everywhere, P2 + P6) ──
// Outside the auth kind the storage view follows the landed table (the thrown
// value kept, the copy derived — `useErrorCopy`): a 500 with the shared sentence
// reads "Storage analytics unavailable: server error (500)", shows the id whole,
// never the opaque sentence nor the API key hint nor the local "retry is safe"
// fallback (R3); a network failure keeps the reachability hint; a 404 keeps the
// server's message and guidance. Mutants: M1 (the kind test inverted) and M2 (the
// hint restored on 5xx) red the 500 leg; M3 (a host flattening its message) reds
// the id line; M6 (the view routed through the table on 401/403) reds the two
// cells above.
const { QUOTE_ID_HINT, REACHABILITY_HINT } = await import('@/lib/errorText')
const EC_ID = '4895250ed57b'
const EC_SENTENCE = `internal error; quote correlation id ${EC_ID} when reporting this`

describe('StorageView: the error copy by kind outside the auth kind (fix-error-copy-by-kind-everywhere, P2)', () => {
  const KINDS: [string, [number, string, string, string?], { title: string; hint: string; id?: string }][] = [
    ['a 500 with the shared sentence', [500, 'internal', EC_SENTENCE], { title: 'server error (500)', hint: QUOTE_ID_HINT, id: EC_ID }],
    ['a network failure', [0, 'network', 'Testorama is unreachable'], { title: 'Testorama is unreachable', hint: REACHABILITY_HINT }],
    ['a 404', [404, 'not-found', 'no such project "x"', 'create it first'], { title: 'no such project "x"', hint: 'create it first' }],
  ]
  for (const [kind, [status, code, message, guidance], want] of KINDS) {
    it(`under ${kind} the page reads the table's copy under its what, no local fallback`, async () => {
      const { ApiError } = await import('@/api/client')
      apiMock.mockRejectedValue(new ApiError(status, code, message, guidance))
      const w = mount(StorageView)
      await flushPromises()
      const alert = w.find('.state[role="alert"]')
      expect(alert.exists(), 'the error state renders').toBe(true)
      expect(alert.find('.state-title').text()).toBe(`Storage analytics unavailable: ${want.title}`)
      expect(alert.find('.state-hint').text()).toBe(want.hint)
      const id = alert.find('code.state-id')
      if (want.id) {
        expect(id.text()).toBe(want.id)
        expect(id.attributes('title')).toBe(want.id)
        expect(alert.find('.state-ref').text().replace(/\s+/g, ' ').trim()).toBe(`Correlation id ${want.id}`)
      } else {
        expect(id.exists()).toBe(false)
      }
      expect(alert.text()).not.toContain('retry is safe')
      expect(alert.text()).not.toContain('internal error;')
      expect(alert.text()).not.toContain('admin plane')
      if (want.hint !== REACHABILITY_HINT) expect(alert.text()).not.toContain('API key')
      expect(alert.find('button.retry').exists()).toBe(true)
      w.unmount()
    })
  }
})

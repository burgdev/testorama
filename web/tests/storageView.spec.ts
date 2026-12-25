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

  it('renders the org totals with the label laws', async () => {
    apiMock.mockResolvedValue({ data: view() })
    const w = mount(StorageView)
    await flushPromises()
    const text = w.text()
    expect(text).toContain('Org blobs')
    expect(text).toContain('union of distinct blobs')
    expect(text).toContain('Pinned')
    expect(text).toContain('page_count*page_size')
    // the non-additive label law ships as copy, not a tooltip
    expect(text).toContain('NOT additive')
    expect(apiMock).toHaveBeenCalledWith('/api/v1/admin/usage', expect.objectContaining({
      params: expect.objectContaining({ scope: 'org', days: 14 }),
    }))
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

  it('renders per-project rows: estimate labels, override markers, sparkline only with points', async () => {
    apiMock.mockResolvedValue({ data: view() })
    const w = mount(StorageView)
    await flushPromises()
    const rows = w.findAll('tbody tr')
    expect(rows).toHaveLength(2)
    expect(rows[0]!.text()).toContain('pa')
    expect(rows[0]!.text()).toContain('shortened')
    expect(rows[1]!.text()).toContain('org default')
    expect(rows[1]!.text()).toContain('no snapshots yet')
    // the estimate note names the method
    expect(w.find('.table-note').text()).toContain('row-proportional')
    w.unmount()
  })

  it('shows the quota bar only when a quota is configured', async () => {
    apiMock.mockResolvedValue({ data: view({ quota: { bytes: 1000, used: 400, pct: 0.4, soft_pct: 0.8, over_soft: false, quota_unreachable: false } }) })
    const w = mount(StorageView)
    await flushPromises()
    expect(w.find('.bar').exists()).toBe(true)
    expect(w.find('.quota-text').text()).toContain('400 B')
    w.unmount()

    apiMock.mockResolvedValue({ data: view() })
    const w2 = mount(StorageView)
    await flushPromises()
    expect(w2.find('.bar').exists()).toBe(false)
    expect(w2.find('.quota-text').text()).toContain('no quota configured')
    w2.unmount()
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

  it('renders the retention ladder with day numbers (never bare d)', async () => {
    apiMock.mockResolvedValue({ data: view() })
    const w = mount(StorageView)
    await flushPromises()
    const ladder = w.find('.ladder dd').text()
    // the ladder renders every rung with its NUMBER — the owner saw
    // "d large attachments" (missing keys render empty in Vue)
    expect(ladder).toContain('7d large attachments')
    expect(ladder).toContain('30d attachments')
    expect(ladder).toContain('14d raw, passed')
    expect(ladder).toContain('180d raw, failed')
    expect(ladder).toContain('30d result grace')
    expect(ladder).toContain('365d run rows')
    // the access grace's rung (add-access-aware-retention): its day
    // number beside its label, exactly the ladder's shape
    expect(ladder).toContain('14d access grace')
    expect(ladder).not.toMatch(/(^|· )d /)
    w.unmount()
  })

  it("renders the access grace's 0 as the off value (never a bare rung)", async () => {
    // The storage delta's scenario: 0 renders as the off value — the
    // age-only ladder — never an empty-number rung.
    apiMock.mockResolvedValue({ data: view({ retention: { ...view().retention!, access_grace_days: 0 } }) })
    const w = mount(StorageView)
    await flushPromises()
    const ladder = w.find('.ladder dd').text()
    expect(ladder).toContain('off access grace')
    expect(ladder).not.toContain('0d access grace')
    expect(ladder).not.toMatch(/(^|· )d /)
    w.unmount()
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
      expect(w.find('[data-testid="storage-row-pa"]').text()).toContain('400 B blobs')
      expect(w.find('[data-testid="storage-row-pa"]').text()).toContain('100 B pinned')
      expect(w.find('[data-testid="storage-row-pb"]').text()).toContain('none pinned')
      expect(rows.text()).not.toMatch(/- blobs|- pinned|- DB/)
      w.unmount()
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
      // where the figures come from (the rollup, not a live aggregation)
      expect(w.find('.stamp').text()).toMatch(/^as of \d{1,2}:\d{2}/)
      expect(w.text()).toContain('hourly usage rollup')
      expect(w.text()).toContain('never by aggregating the ledger live')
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

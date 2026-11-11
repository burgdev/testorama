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
      raw_failed_days: 180, result_grace_days: 30, testrun_days: 365, override: false, rules: 0,
    },
    projects: [
      {
        id: 'pa', blob_bytes: 400, pinned_blob_bytes: 100, db_bytes: 4096, db_bytes_estimate: true,
        db_bytes_method: 'row-proportional-estimate', result_rows: 6, attachment_count: 2,
        quota: null,
        retention: {
          attachments_large_days: 7, attachments_days: 5, raw_passed_days: 14,
          raw_failed_days: 180, result_grace_days: 30, testrun_days: 365, override: true, rules: 1,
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
          raw_failed_days: 180, result_grace_days: 30, testrun_days: 365, override: false, rules: 0,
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

  it('degrades a 403 into the admin-plane guidance state', async () => {
    const { ApiError } = await import('@/api/client')
    apiMock.mockRejectedValue(new ApiError(403, 'forbidden', 'missing scope: usage:read'))
    const w = mount(StorageView)
    await flushPromises()
    expect(w.text()).toContain('Storage analytics are on the admin plane')
    expect(w.text()).toContain('usage:read')
    expect(w.find('table').exists()).toBe(false)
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
})

/**
 * Storage usage analytics types + fetch (openspec
 * add-storage-analytics-retention A7/A8): the admin usage read over
 * GET /api/v1/admin/usage. Label laws carried by the types: the org
 * blob_bytes is the UNION of distinct hashes (per-project figures are
 * non-additive — blob_bytes_additive stays false), per-project db_bytes
 * are row-proportional ESTIMATES (db_bytes_estimate), and next_sweep is
 * an estimate from the gc window anchor.
 */
import { api } from './client'

export interface UsageTrendPoint {
  day: string
  blob_bytes: number
  db_bytes: number
  result_rows: number
  attachment_count: number
  pinned_blob_bytes: number
}

export interface UsageQuota {
  bytes: number
  used: number
  pct: number | null
  soft_pct: number
  over_soft: boolean
  quota_unreachable: boolean
}

export interface UsageRetention {
  attachments_large_days: number
  attachments_days: number
  raw_passed_days: number
  raw_failed_days: number
  result_grace_days: number
  testrun_days: number
  /** the delete grace's rung (add-access-aware-retention): 0 = off */
  access_grace_days: number
  large_size_mb?: number
  override: boolean
  rules: number
}

export interface UsageProjectCard {
  id: string
  blob_bytes: number
  pinned_blob_bytes: number
  db_bytes: number
  db_bytes_estimate: boolean
  db_bytes_method: string
  result_rows: number
  attachment_count: number
  quota: UsageQuota | null
  retention: UsageRetention
  trend: UsageTrendPoint[]
}

export interface UsageNextSweep {
  estimate: boolean
  at: string
  interval: string
  anchor: string
  last_run_at: number
  last_outcome: string
}

export interface UsageView {
  scope: 'org' | 'project'
  org_id: string | null
  generated_at: number
  /** the usage rollup's last-write stamp (epoch ms) — the data's
   * freshness; 0 = no rollup exists yet and the figures answered live
   * (add-usage-precompute) */
  as_of: number
  blob_bytes: number
  blob_bytes_additive: boolean
  pinned_blob_bytes: number
  db_bytes: number
  db_bytes_method: string
  result_rows: number
  attachment_count: number
  quota: UsageQuota
  retention: UsageRetention
  projects?: UsageProjectCard[]
  trend: UsageTrendPoint[]
  next_sweep?: UsageNextSweep
}

export async function fetchUsage(opts: { scope?: 'org' | 'project'; project?: string; days?: number } = {}): Promise<UsageView> {
  const params: Record<string, string | number> = { scope: opts.scope ?? 'org' }
  if (opts.project) params.project = opts.project
  if (opts.days) params.days = opts.days
  const out = await api<{ data: UsageView }>('/api/v1/admin/usage', { params })
  return out.data
}

/** The freshness verb (add-usage-precompute): recompute the usage rollup
 * from the live ledger now (the maintenance cost, seconds at ref-heavy
 * shapes) and answer the SAME envelope — swap the payload in, one round
 * trip. Derived data only: it rides the same usage:read grant as the read. */
export async function refreshUsage(opts: { scope?: 'org' | 'project'; project?: string; days?: number } = {}): Promise<UsageView> {
  const params: Record<string, string | number> = { scope: opts.scope ?? 'org' }
  if (opts.project) params.project = opts.project
  if (opts.days) params.days = opts.days
  const out = await api<{ data: UsageView }>('/api/v1/admin/usage/refresh', { method: 'POST', params })
  return out.data
}

/**
 * Milestones API wiring (add-analytics-foundations §4, wave 1).
 *
 * CONTRACT NOTE (flagged for the D0/server lane): the §1/§2 service
 * methods are committed (internal/query/milestones.go — CRUD, merge,
 * assign, Re-derive, ListMilestoneCases, the typed-dimension registry)
 * but their HTTP routes are NOT mounted in internal/server yet. These
 * fetchers speak the shape those routes will serve, mirroring the
 * service JSON structs and the repo's envelope conventions ({data: …}
 * for reads/writes, 204 for deletes):
 *
 *   GET    /api/v1/projects/{p}/milestones?status=&kind=&includeArchived=1
 *          → {data: MilestoneItem[]}
 *   POST   /api/v1/projects/{p}/milestones {name,kind,startsAt,endsAt,
 *          description} → {data: MilestoneItem}
 *   GET    /api/v1/projects/{p}/milestones/{id} → {data: MilestoneItem,
 *          aliases: string[]}
 *   PATCH  /api/v1/projects/{p}/milestones/{id} {name?,status?,kind?,
 *          description?,startsAt?,endsAt?} → {data: MilestoneItem}
 *   DELETE /api/v1/projects/{p}/milestones/{id} → 204
 *   POST   /api/v1/projects/{p}/milestones/{id}/merge {into} → {data: MilestoneItem}
 *   GET    /api/v1/projects/{p}/milestones/{id}/cases?status=&limit=&offset=
 *          → {data: MilestoneCaseItem[], page?}
 *   POST   /api/v1/projects/{p}/milestones/re-derive/preview → {data: ReDeriveReport}
 *   POST   /api/v1/projects/{p}/milestones/re-derive {limit} → {data: ReDeriveReport}
 *   POST   /api/v1/projects/{p}/testruns/{testrunId}/milestone
 *          {milestoneId: ''|id} → 204  ('' = clear + re-derive)
 *   GET    /api/v1/projects/{p}/property-keys → {data: PropertyKeyItem[]}
 *   POST   /api/v1/projects/{p}/property-keys/scan → {data: …samples}
 *   PUT    /api/v1/projects/{p}/property-keys/{key}/type {type, regex}
 *          → {data: PropertyKeyItem[]}
 *
 * The label-type override rides the EXISTING routed surface first
 * (PUT …/settings/label-kinds/{kind} carries `type` since §1) and
 * falls back to nothing else: SetLabelKindType's own route is the
 * server lane's to mount; the full-row PUT persists a type while the
 * stored one is 'text' (the inferred default), which covers the
 * confirm-an-inferred-type flow today.
 */
import { api } from '@/api/client'
import type {
  ListEnvelope,
  MilestoneCaseItem,
  MilestoneItem,
  MilestoneStatus,
  PropertyKeyItem,
  PropertyValueType,
  ReDeriveReport,
  TestRunItem,
} from '@/api/types'

function p(project: string): string {
  return `/api/v1/projects/${encodeURIComponent(project)}`
}

// ── entity CRUD ──────────────────────────────────────────────────────────────

export interface MilestoneCreateInput {
  name: string
  kind?: string
  startsAt?: number
  endsAt?: number
  description?: string
}

export interface MilestonePatchInput {
  name?: string
  status?: MilestoneStatus
  kind?: string
  description?: string
  startsAt?: number
  endsAt?: number
}

export async function fetchMilestones(
  project: string,
  opts: { status?: string; kind?: string; includeArchived?: boolean; signal?: AbortSignal } = {},
): Promise<MilestoneItem[]> {
  const env = await api<{ data: MilestoneItem[] }>(`${p(project)}/milestones`, {
    params: {
      status: opts.status,
      kind: opts.kind,
      includeArchived: opts.includeArchived ? 1 : undefined,
    },
    signal: opts.signal,
  })
  return env.data ?? []
}

export async function fetchMilestone(project: string, id: string): Promise<{ data: MilestoneItem; aliases: string[] }> {
  return api<{ data: MilestoneItem; aliases: string[] }>(`${p(project)}/milestones/${encodeURIComponent(id)}`)
}

export async function createMilestone(project: string, input: MilestoneCreateInput): Promise<MilestoneItem> {
  const env = await api<{ data: MilestoneItem }>(`${p(project)}/milestones`, { method: 'POST', body: input })
  return env.data
}

export async function patchMilestone(project: string, id: string, patch: MilestonePatchInput): Promise<MilestoneItem> {
  const env = await api<{ data: MilestoneItem }>(`${p(project)}/milestones/${encodeURIComponent(id)}`, {
    method: 'PATCH',
    body: patch,
  })
  return env.data
}

export async function deleteMilestone(project: string, id: string): Promise<void> {
  await api(`${p(project)}/milestones/${encodeURIComponent(id)}`, { method: 'DELETE' })
}

export async function mergeMilestones(project: string, from: string, into: string): Promise<MilestoneItem> {
  const env = await api<{ data: MilestoneItem }>(`${p(project)}/milestones/${encodeURIComponent(from)}/merge`, {
    method: 'POST',
    body: { into },
  })
  return env.data
}

// ── the case census ──────────────────────────────────────────────────────────

export async function fetchMilestoneCases(
  project: string,
  milestoneId: string,
  opts: { status?: string; limit?: number; offset?: number; signal?: AbortSignal } = {},
): Promise<ListEnvelope<MilestoneCaseItem>> {
  return api<ListEnvelope<MilestoneCaseItem>>(`${p(project)}/milestones/${encodeURIComponent(milestoneId)}/cases`, {
    params: { status: opts.status, limit: opts.limit, offset: opts.offset },
    signal: opts.signal,
  })
}

// ── assignment (manual always wins) ─────────────────────────────────────────

/** assign or clear a run's milestone; milestoneId '' clears AND
 *  re-derives from the current rules (the Opus law) */
export async function assignRunMilestone(project: string, testrunId: string, milestoneId: string): Promise<void> {
  await api(`${p(project)}/testruns/${encodeURIComponent(testrunId)}/milestone`, {
    method: 'POST',
    body: { milestoneId },
  })
}

// ── Re-derive (dry-run preview + bounded audited apply) ─────────────────────

export async function reDerivePreview(project: string): Promise<ReDeriveReport> {
  const env = await api<{ data: ReDeriveReport }>(`${p(project)}/milestones/re-derive/preview`, { method: 'POST' })
  return env.data
}

export async function reDeriveApply(project: string, limit?: number): Promise<ReDeriveReport> {
  const env = await api<{ data: ReDeriveReport }>(`${p(project)}/milestones/re-derive`, {
    method: 'POST',
    body: { limit },
  })
  return env.data
}

// ── the unassigned bucket (RSQL: milestone.isnull=true — routed today) ──────

export const UNASSIGNED_FILTER = 'milestone=isnull=true'

export async function fetchUnassignedRuns(
  project: string,
  opts: { limit?: number; signal?: AbortSignal } = {},
): Promise<ListEnvelope<TestRunItem>> {
  return api<ListEnvelope<TestRunItem>>(`${p(project)}/testruns`, {
    params: { filter: UNASSIGNED_FILTER, limit: opts.limit ?? 50, order: 'created:desc' },
    signal: opts.signal,
  })
}

// ── typed-dimension registry ────────────────────────────────────────────────

export async function fetchPropertyKeys(project: string): Promise<PropertyKeyItem[]> {
  const env = await api<{ data: PropertyKeyItem[] }>(`${p(project)}/property-keys`)
  return env.data ?? []
}

/** kick the inference scan (windowed; confirmed rows never re-inferred) */
export async function scanPropertyTypes(project: string): Promise<void> {
  await api(`${p(project)}/property-keys/scan`, { method: 'POST' })
}

/** the settings override: confirm a base key's type (+ optional
 *  named-group regex; semver implies the preset server-side). Returns
 *  the refreshed registry. */
export async function setPropertyKeyType(
  project: string,
  key: string,
  type: PropertyValueType,
  regex?: string,
): Promise<PropertyKeyItem[]> {
  const env = await api<{ data: PropertyKeyItem[] }>(`${p(project)}/property-keys/${encodeURIComponent(key)}/type`, {
    method: 'PUT',
    body: { type, regex },
  })
  return env.data ?? []
}

/** picker visibility only (fix-dashboards-grouping): a hidden key
 *  leaves the filter/grouping pickers and the suggest feed; the data
 *  stays and queries on it still answer. Returns the refreshed
 *  registry. */
export async function setPropertyKeyHidden(
  project: string,
  key: string,
  hidden: boolean,
): Promise<PropertyKeyItem[]> {
  const env = await api<{ data: PropertyKeyItem[] }>(`${p(project)}/property-keys/${encodeURIComponent(key)}/visibility`, {
    method: 'PUT',
    body: { hidden },
  })
  return env.data ?? []
}

/** the label-side override rides the routed full-row PUT (type persists
 *  while the stored type is 'text'; a non-text retype needs
 *  SetLabelKindType's own route — flagged for the server lane). The
 *  response row is TRUSTED ONLY via refetch: on the silent-keep path
 *  the handler echoes the requested type while the DB keeps its own. */
export async function setLabelKindType(
  project: string,
  kind: string,
  type: PropertyValueType,
  currentRow: Record<string, unknown>,
): Promise<void> {
  await api(`${p(project)}/settings/label-kinds/${encodeURIComponent(kind)}`, {
    method: 'PUT',
    body: { ...currentRow, type },
  })
}

/**
 * API types mirroring api/openapi-v1.json shapes (camelCase wire format).
 * Only what the UI consumes; keep in sync with the Go structs.
 */

export interface Counts {
  passed: number
  failed: number
  broken: number
  skipped: number
  unknown: number
  total: number
  flaky: number
}

export type Verdict = 'failed' | 'broken' | 'unknown' | 'passed' | 'skipped'
export type Status = Verdict
export type Lifecycle = 'live' | 'finished' | 'closed'

export interface LaunchItem {
  id: string
  projectId: string
  externalRef?: string
  title?: string
  lifecycle: Lifecycle
  verdict?: Verdict
  finishReason?: string
  createdAt: number
  startedAt?: number
  endedAt?: number
  finishedAt?: number
  counters: Counts
  resultSeq: number
}

export interface LaunchGroup {
  group: Record<string, string>
  launches: number
  counters: Counts
  successRatio: number
}

export interface LaunchDetail extends LaunchItem {
  properties: Record<string, string>
  reportRef?: { name?: string; url?: string }
}

export interface ResultItem {
  id: string
  caseId: string
  stableKey: string
  status: Status
  name?: string
  fullName?: string
  stage?: string
  message?: string
  duration: number
  startMs: number
  stopMs: number
  retryOf?: string
  isLatest: boolean
  flaky: boolean
  flakyHint: boolean
  seq: number
  filename?: string
  createdAt: number
}

export interface ProjectItem {
  id: string
  name: string
  description?: string
  createdAt: number
  launches: number
  lastLaunchAt?: number
}

export interface PropKeyInfo {
  key: string
  distinct: number
  launches: number
  topValues: { value: string; count: number }[]
}

export interface FacetValue {
  value: string
  count: number
}

export interface SavedFilter {
  id: string
  projectId: string
  name: string
  filter: string
  description?: string
  favorite: boolean
  createdAt: number
  updatedAt: number
}

export interface Suggestion {
  kind: 'key' | 'operator' | 'value' | 'saved-filter'
  value: string
  label?: string
  count?: number
}

/** GET /api/v1/projects/{p}/launches/{l}/report */
export interface ReportStatus {
  mode: 'embedded' | 'link'
  available: boolean
  synthesis_ok: string
  vendored_version?: string
  viewer?: string
  url?: string
  history_policy?: string
}

export interface PageInfo {
  limit: number
  offset?: number
  total: number
}

export interface ListEnvelope<T> {
  data: T[]
  page?: PageInfo
  links?: { next?: string }
  groupBy?: string[]
  columns?: { key: string; display_name?: string }[]
}

export interface ApiErrorBody {
  status: number
  error: string
  message: string
  guidance?: string
}

/** SSE frames (spec 05): canonical events carry {type, project?, launch?, …payload}. */
export interface LiveEvent {
  id?: string
  event: string
  /** parsed data payload */
  data: Record<string, unknown>
}

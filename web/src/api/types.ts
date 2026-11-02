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

export interface TestRunItem {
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

export interface TestRunGroup {
  group: Record<string, string>
  testruns: number
  counters: Counts
  successRatio: number
}

export interface TestRunDetail extends TestRunItem {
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
  testruns: number
  lastTestRunAt?: number
}

export interface PropKeyInfo {
  key: string
  distinct: number
  testruns: number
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

/** GET /api/v1/projects/{p}/testruns/{l}/results/tree (add-ui-refactor
 * D0.4: the server-side grouped tree — one lazy level per request). */
export interface TreeNode {
  type: 'group' | 'result'
  key: string
  name: string
  /** expansion token for ?node= (opaque escaped path) */
  path: string
  counters: { total: number; passed: number; failed: number; broken: number; skipped: number; unknown: number; flaky?: number }
  expandable: boolean
  result?: ResultItem
}

export interface TreeResult {
  groupBy: string
  levels: string[]
  node: string
  nodeName?: string
  children: TreeNode[]
  truncated: boolean
  totalChildren: number
  results: number
}

/** One tree level's cap state (from TreeResult.truncated/totalChildren):
 *  what the API returned vs how many children exist. A >limit-children
 *  level truncates — both surfaces (the sidebar tree and the style view's
 *  results list) show a "showing N of M" indicator with a load-more
 *  affordance (a higher ?limit= refetch, server-capped), never silent
 *  truncation. */
export interface TreeLevelCap {
  loaded: number
  total: number
  limit: number
}

/** GET /api/v1/projects/{p}/testruns/{l}/report */
export interface ReportStatus {
  mode: 'embedded' | 'link'
  available: boolean
  synthesis_ok: string
  vendored_version?: string
  viewer?: string
  url?: string
  history_policy?: string
}

/** GET /api/v1/projects/{p}/testruns/{l}/results/{r}/attachments (add-ui-complete) */
export interface AttachmentInfo {
  name: string
  mime: string
  size: number
  hash: string
  missed: boolean
  /** viewer attachment URL (strict inline allowlist; active types download) */
  url: string
}

/** the synthesized per-result viewer detail (testruns/…/report/data/test-results/{id}.json)
 *  — the dataset the single-test pane renders (add-ui-complete review). */
export interface ViewerAttachmentLink {
  id: string
  name: string
  originalFileName?: string
  ext?: string
  contentType?: string
  contentLength?: number
  missed?: boolean
}

export interface ViewerStep {
  stepId?: string
  name: string
  status?: string
  type?: string
  parameters?: { name: string; value: unknown }[]
  steps?: ViewerStep[]
  /** attachment children ride the same steps array with type 'attachment' */
  link?: ViewerAttachmentLink
}

export interface ViewerLabel {
  name: string
  value: string
}

export interface ViewerLink {
  name?: string
  url: string
  type?: string
}

export interface ResultDetail {
  id: string
  name: string
  fullName?: string
  status: string
  start: number
  stop: number
  duration: number
  historyId?: string
  flaky?: boolean
  muted?: boolean
  known?: boolean
  isRetry?: boolean
  retry?: boolean
  retriesCount?: number
  labels: ViewerLabel[]
  groupedLabels: Record<string, string[]>
  parameters?: { name: string; value: unknown }[]
  links?: ViewerLink[]
  steps: ViewerStep[]
  /** fixture setup stages (the staged carrier, docs/how-to/report-styles.md) */
  setup?: ViewerStep[]
  /** fixture teardown stages */
  teardown?: ViewerStep[]
  error: { message?: string; trace?: string }
  testCase?: { id: string; name?: string; fullName?: string }
  history: { id: string; name?: string; status: string; timestamp: number; duration: number }[]
  retries: { id: string; name?: string; status: string; start: number; duration: number }[]
  breadcrumbs: string[][]
  attachments: { used?: boolean; link: ViewerAttachmentLink }[]
  /** Testorama annotation (add-metric-history slice 2): metric refs for
   *  THIS result from the metrics table — survives attachment pruning. */
  testorama?: TestoramaBlock
}

/** metric registry items — GET /api/v1/projects/{p}/metrics (add-metric-history) */
export interface RegistryItem {
  name: string
  type: string
  units?: string[] | null
  quarantined: number
  unitConflict: boolean
  cases: number
  points: number
  dense: boolean
  scalar: boolean
  earliestAt: number
  latestAt: number
}

export interface SeriesPoint {
  capturedAt: number
  value?: number
  valueStr?: string
  unit?: string
  quarantine?: boolean
  caseId: string
  testrunId: string
  resultId: string
  dims?: Record<string, string>
}

export interface SeriesGroup {
  group: string
  points: SeriesPoint[]
}

export interface RunSummary {
  testrunId: string
  caseId: string
  name: string
  unit?: string
  count: number
  min?: number
  max?: number
  mean?: number
  p95?: number
  firstAt: number
  lastAt: number
}

/** GET /api/v1/projects/{p}/metrics/series — one filtered series query */
export interface SeriesResult {
  metric: RegistryItem
  groupBy?: string
  series: SeriesGroup[] | null
  runs: RunSummary[] | null
  total: number
}

export interface ChartQuery {
  group_by?: string
  filters?: Record<string, string>
}

export interface ChartPref {
  query: ChartQuery
  /** ECharts option JSON — JSON-safe subset, NOT HTML-safe (see lib/metricCharts) */
  option: unknown
}

/** GET /api/v1/projects/{p}/metrics/{name}/chart — stored/default/effective */
export interface ChartView {
  name: string
  type: string
  scalar: boolean
  stored?: ChartPref
  invalid?: boolean
  effective: ChartPref
  default: ChartPref
}

/** one extracted metric ref (the testorama block on viewer result details) */
export interface MetricRef {
  name: string
  unit?: string
  type: string
}

export interface TestoramaBlock {
  project: string
  caseId: string
  metrics: MetricRef[]
}

/** GET /api/v1/projects/{p}/testcases items */
export interface CaseItem {
  id: string
  stableKey: string
  keyKind: string
  name?: string
  fullName?: string
  firstSeenTestRunId?: string
  firstSeen: number
  currentStatus?: Status
  lastSeen?: number
  runs: number
  flaky: boolean
  /** trailing-window flaky share 0..1 (maintained case aggregate) */
  flakyPct?: number
  muted: boolean
  durationP50?: number
  durationP95?: number
}

/** GET /api/v1/projects/{p}/testcases/{c}/results items (history timeline) */
export interface HistoryItem extends ResultItem {
  testrun: {
    id: string
    externalRef?: string
    title?: string
    lifecycle: Lifecycle
    verdict?: Verdict
    createdAt: number
  }
}

export interface MetricHistoryPoint {
  capturedAt: number
  value: number
  state?: string
  current?: boolean
}

/** triage surface (spec 12) */
export interface TriageSuggestion {
  id: string
  projectId: string
  kind: 'fingerprint' | 'scope'
  fingerprint?: string
  defectId?: string
  caseId: string
  resultId: string
  category: string
  state: string
  sampleStatus?: string
  sampleMessage?: string
  sampleTrace?: string
  occurrences: number
  firstSeenAt: number
  lastSeenAt: number
  resolvedAt?: number
  resolvedBy?: string
}

export interface Defect {
  id: string
  projectId: string
  title: string
  state: string
  category: string
  fingerprint?: string
  message?: string
  createdBy: string
  createdAt: number
  updatedAt: number
  fixedAt?: number
  verifiedAt?: number
  occurrences: number
  lastOccurrenceAt?: number
  caseCount?: number
  scopeCount?: number
}

/** GET defects/{id} detail members (provenance + affected-cases facts) */
export interface DefectLink {
  caseId: string
  fullName: string
  createdAt: number
}

export interface DefectOccurrence {
  resultId: string
  caseId: string
  testrunId: string
  status: string
  createdAt: number
}

export interface Mute {
  id: string
  projectId: string
  caseId: string
  caseName?: string
  scope?: string
  reason: string
  until?: number
  defectId?: string
  createdBy: string
  createdAt: number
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

/** SSE frames (spec 05): canonical events carry {type, project?, testrun?, …payload}. */
export interface LiveEvent {
  id?: string
  event: string
  /** parsed data payload */
  data: Record<string, unknown>
}

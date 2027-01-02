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
  /** server-sent quality metrics (the verdict derivation inputs) */
  knownFails?: number
  newFails?: number
}

export type Verdict = 'failed' | 'broken' | 'unknown' | 'passed' | 'skipped'
export type Status = Verdict
export type Lifecycle = 'live' | 'finished' | 'closed'
/** The DERIVED testrun verdict vocabulary (the wire's presented value —
 *  fix-honest-verdicts, audit C1): never a per-result status; unstable
 *  and no-results are Testorama derivations (all fails linked to open
 *  defects; a finished run that uploaded nothing). no-results renders
 *  NEUTRAL on every surface — an empty run is an observation, not a
 *  green read. */
export type RunVerdict = 'failed' | 'unstable' | 'passed' | 'no-results'

/** Hidden-state block every entity carries (add-deletion-hiding):
 *  hidden is always present; the rest ride only on hidden rows. */
export interface HiddenState {
  hidden: boolean
  hiddenBy?: string
  hiddenAt?: number
  hiddenReason?: string
  purge?: boolean
}

export interface TestRunItem {
  id: string
  projectId: string
  externalRef?: string
  title?: string
  lifecycle: Lifecycle
  verdict?: RunVerdict
  finishReason?: string
  createdAt: number
  startedAt?: number
  endedAt?: number
  finishedAt?: number
  counters: Counts
  resultSeq: number
  /** upload lease (add-upload-lease): server-derived — live AND the
   * lease was refreshed within the grace window; replaces the live word
   * and the ended? guess on these rows */
  uploading?: boolean
  /** the lease's last refresh (epoch ms; absent when never leased) */
  leaseRefreshedAt?: number
  hidden?: HiddenState
  /** flattened flag-block fields as the API ships them */
  hiddenBy?: string
  hiddenAt?: number
  hiddenReason?: string
  purge?: boolean
  /** retention pin (add-pin-to-cli-and-ui): the ladder's exemption flag
   *  — the server populates it on every run row (the hidden block's own
   *  law); the report's Keep-forever control and tag and the runs row's
   *  pinned chip read it; grouped rows carry none */
  pinned?: boolean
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
  /** milestone assignment (add-analytics-foundations): additive and
   *  ABSENT until the server detail carries it — the report header's
   *  combobox reads it for the current value + source badge and
   *  degrades to a neutral state when missing */
  milestone?: TestRunMilestone
  /** rendered links (add-link-templates): the effective templates plus
   *  the project repository's built links (add-project-git-link, design
   *  §5.1) — the built links alone carry `value` (the run's own value
   *  the URL was built from; a template link carries none) */
  links?: RunLink[]
}

/** One rendered link on a test run (add-project-git-link): the server
 *  renders, the view only binds. `value` rides the repository links
 *  alone; `label` falls back to the name server-side. */
export interface RunLink {
  name: string
  label?: string
  icon?: string
  url: string
  value?: string
}

/** One run-level global (openspec add-run-artifacts): an error, a
 *  stdout/stderr capture, or a run-scoped attachment. `body` is the
 *  CAPPED preview (4 KiB) the listing and the detail envelope carry;
 *  the full body serves from /testruns/{r}/artifacts/{id}. */
export interface RunArtifactView {
  id: string
  kind: 'stdout' | 'stderr' | 'error' | 'attachment'
  name: string
  mime?: string
  size: number
  hash?: string
  pending?: boolean
  missed?: boolean
  body?: string
  truncated?: boolean
  environment?: string
  source: string
  createdAt: number
}

/** The globals block the run detail/summary envelopes carry (their own
 *  top-level `globals` key, ABSENT for a run with no globals): per-kind
 *  counts plus the capped preview of every row. */
export interface RunGlobalsSection {
  counts: { errors: number; attachments: number; stdout: number; stderr: number; total: number }
  artifacts: RunArtifactView[]
}

/** The run detail envelope (add-run-artifacts): the run row rides
 *  `data`; the run's globals section rides `globals` and stays absent
 *  when the run carries none (every optional section's law). */
export interface TestRunDetailEnvelope {
  data: TestRunDetail
  globals?: RunGlobalsSection
}

export interface ResultItem {
  id: string
  caseId: string
  hidden?: boolean
  hiddenBy?: string
  hiddenAt?: number
  hiddenReason?: string
  purge?: boolean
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
  /** the result's parameter pairs — ONLY under the list's
   *  ?fields=parameters opt-in (fix-compare-unified M3: the matrix
   *  compare rail's variant table; absent otherwise) */
  parameters?: { name: string; value: string }[]
}

export interface ProjectItem {
  id: string
  name: string
  description?: string
  createdAt: number
  testruns: number
  lastTestRunAt?: number
  /** the repository pair (add-project-git-link, design §4): the
   *  normalized web address and its provider, ABSENT when the project
   *  has none (optional, never null) */
  repo?: { url: string; provider: string }
  /** kind 'virtual' marks read-only view entries (M6) */
  kind?: string
  members?: number
  position?: number
  /** space membership (add-spaces): "" = ungrouped */
  spaceId?: string
  spaceName?: string
  /** the space's icon URL (fix-nav-selectors); absent = the letter
   *  fallback answers in the selectors */
  spaceIcon?: string
}

/** A space record (add-spaces): single-level project container. */
export interface SpaceRecord {
  id: string
  name: string
  description: string
  position: number
  createdAt: number
  project_count?: number
  /** the icon's serve URL (fix-nav-selectors); absent = no icon */
  iconUrl?: string
  members?: { project_id: string; name: string }[]
  roles?: SpaceRoleEntry[]
}

/** One space-grant assignment (group or user lane). */
export interface SpaceRoleEntry {
  kind: 'group' | 'user' | 'space'
  principal_id: string
  role: string
  standing_filter?: string
  updated_at: number
  updated_by?: string
}

export interface SpaceListEnvelope {
  data: SpaceRecord[]
}

export interface SettingEntryListEnvelope {
  data: { key: string; value: unknown; updatedAt: number; updatedBy?: string }[]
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
  /** builder templates (add-query-builder-v2): the group NAME the
   *  filter belongs to (saved_filters.group_name; '' = ungrouped) */
  group?: string
  groupOrder?: number
  scope?: string
  /** audit actor string for personal-scoped filters (matches myActor) */
  owner?: string
  /** RBAC group id for group-scoped filters (never the display group name) */
  groupId?: string
  createdAt: number
  updatedAt: number
}

// FilterGroup (the named, ordered template buckets) is declared further
// down in this file with the settings-plane shapes (projectId optional).

export interface Suggestion {
  kind: 'key' | 'operator' | 'value' | 'saved-filter'
  value: string
  label?: string
  count?: number
  /** saved-filter suggestions carry their group (the builder groups
   *  templates by it) */
  group?: string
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
  /** rendered links merged server-side after the run's own declared
   *  links (add-link-templates: commit → tracker, ticket, log); the
   *  repository-built links carry `value` (add-project-git-link) */
  links?: { label: string; url: string; value?: string }[]
  knownFailsResolvedSince?: number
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

/** the synthesized per-result viewer detail (GET /api/v1/projects/…/testruns/…/results/{id}/document
 *  — byte-identical to the report mount's data/test-results/{id}.json)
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
  /** the step's own failure (allure statusDetails — message + trace;
   *   carried by the synthesized doc once the reports lane lands the
   *   pickup; until then step errors stay dark) */
  statusDetails?: { message?: string; trace?: string }
  /** attachment children ride the same steps array with type 'attachment' */
  link?: ViewerAttachmentLink
  /** timing carried by the synthesis (stepTimes in synthesize.go):
   *  allure2's `time` object spread top-level. allure-pytest writes
   *  bare start/stop; the duration is derived (stop-start, clamped)
   *  when absent. Both missing = untimed (the honest "unknown"). */
  start?: number
  stop?: number
  duration?: number
  /** SHARED FIXTURE MARK (fix-report-steps, set by the synthesis): the
   *  stage's one-time window is re-listed verbatim by ≥2 DISTINCT
   *  results of the run, this result is NOT the window's owner (the
   *  earliest-start witness for befores / latest-stop for afters —
   *  the one that actually ran it), and the window lies entirely
   *  outside THIS result's own window — a session/class fixture that
   *  was not re-run in this test. The UI fades it; its window never
   *  counts toward the stage span (stageTiming's non-shared law). */
  shared?: boolean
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
  /** fixture setup stages (the staged carrier, docs/guides/testruns.md) */
  setup?: ViewerStep[]
  /** fixture teardown stages */
  teardown?: ViewerStep[]
  error: { message?: string; trace?: string }
  /** allure description field — free markdown (report-UX slice 3; the
   * synthesized doc carries it once the reports lane lands the pickup) */
  description?: string
  /** the run's environment name ("default" in synthesized docs) — the
   *  Environment tab's data (add-report-refinements item 13) */
  environment?: string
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

/** a promoted case-level label: kind + value (openspec
 *  add-case-descriptions-versions — only the use_case-curated kinds
 *  promote from the case's latest result) */
export interface CaseLabel {
  /** the label kind */
  name: string
  value: string
}

/** GET /api/v1/projects/{p}/testcases/{c}/description data: the case's
 *  description block — markdown synced from the last result until a
 *  manual edit pins it (reset un-pins), plus the promoted label set */
export interface CaseDescription {
  caseId: string
  /** raw markdown; the case view renders it through the shared
   *  foundation (TorMarkdown), never a second renderer */
  description: string
  /** true = a manual edit owns the description; later results stop
   *  overwriting until reset */
  pinned: boolean
  /** result time the synced value came from (0/absent = manual/never) */
  sourceAt?: number
  /** the promoted case-level set (kind asc, value asc) */
  labels?: CaseLabel[]
  revisionCount: number
}

/** one manual case revision (description edit / pin reset); ids are
 *  crev_-prefixed — display follows the ULID law (CREV- + last 7) */
export interface CaseRevision {
  id: string
  /** per-case increment, 1-based */
  number: number
  kind: 'description' | 'labels' | 'pin'
  /** the cases.version_label value captured at edit time ('' = untagged) */
  tag?: string
  author: string
  /** the new value (bounded) */
  value?: string
  createdAt: number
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
  /** removed-tests facet (add-deletion-hiding): not seen within the project's stale_after_days window */
  stale?: boolean
  hidden?: boolean
  hiddenBy?: string
  hiddenAt?: number
  hiddenReason?: string
  purge?: boolean
  /** collaboration seam (add-case-collaboration): the case's owner
   *  member, enriched per list page; absent when the case has no owner
   *  (the empty state stays empty) */
  ownerId?: string
  ownerName?: string
}

/** GET /api/v1/projects/{p}/testcases/{c}/results items (history timeline) */
export interface HistoryItem extends ResultItem {
  testrun: {
    id: string
    externalRef?: string
    title?: string
    lifecycle: Lifecycle
    verdict?: RunVerdict
    createdAt: number
    /** the owning run's PUBLIC properties (key→value, last source wins,
     *  `_-prefixed internal keys stripped — report-v3 2.1: the union
     *  picker's property half; runs without properties carry an empty
     *  object, never undefined) */
    properties?: Record<string, string>
  }
  /** per-entry label pairs ({name, value} — name is the label kind) —
   *  report-v3 2.1 put them on the wire; the picker's label half */
  labels?: ViewerLabel[]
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
  kind: 'fingerprint' | 'scope' | 'verify'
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
  /** the fixed_at a verify row surfaced (kind 'verify' only) */
  anchorAt?: number
  /** the run-scoped queue feed's own count (?testrun=): how many of
   *  THAT run's failed/broken results ride this suggestion. Absent on
   *  the plain listing (fix-suggestions-surface). */
  runOccurrences?: number
  /** 'medium' = message-only tier: a merge candidate, never
   *  auto-attached (mirrors SuggestionPatternFields in the defects
   *  signature layer — the queue envelope's own wire field) */
  confidence?: string
  // --- the lifecycle surface (fix-suggestion-lifecycle) ---
  /** how a terminal row ended (confirm | confirm-into | merge-candidate |
   *  pattern-absorb | recompute-absorb | recompute-fold | retriage |
   *  dismiss); '' on live rows */
  resolution?: string
  /** a recompute-fold tombstone's redirect: the surviving suggestion id
   *  (the UI redirects old deep links instead of 404ing) */
  absorbedInto?: string
  /** the editable pre-confirm title ('' = derive from the message head) */
  title?: string
  note?: string
  /** pinned rows sort first in the queue (the PATCH verb) */
  pinned?: boolean
  /** the persisted draft signature pair (retires the client-only draft) */
  draftPattern?: { message: string; trace: string; updatedBy?: string; updatedAt?: number }
  /** dismissed + NULL = indefinite (until a human reopen); a set date
   *  resurfaces the row on the failure that arrives past it */
  dismissedUntil?: number
  /** occurrences counted while dismissed (the silent bump): "N quiet
   *  failures since dismissal" stays visible */
  dismissedSeen?: number
  /** the this-run hide: the row stays open, hidden from exactly this
   *  run's scoped feed */
  dismissedRunId?: string
  /** a pattern-narrowing mint's lineage ("split from DFC-...") */
  splitFromDefect?: string
}

/** one resolution-policy layer: absent fields inherit the next plane */
export interface ResolutionPolicy {
  mode?: 'manual' | 'occurrence' | 'quietWindow'
  n?: number | null
  withinDays?: number | null
}

/** GET defects/resolution-policy — the effective policy + provenance */
export interface EffectiveResolution {
  policy: { mode: string; n?: number | null; withinDays?: number | null }
  source: 'override' | 'project' | 'global' | 'default'
  fields: Record<'mode' | 'n' | 'withinDays', string>
  override?: ResolutionPolicy
  exempt?: boolean
  layers?: Partial<Record<'global' | 'project', ResolutionPolicy>>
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
  /** per-defect resolution-policy override (nil = inherit the planes) */
  resolutionOverride?: ResolutionPolicy
  /** a human reopened: automation never auto-verifies this lifetime */
  verifyExempt?: boolean
}

/** GET defects/{id} detail members (provenance + affected-cases facts) */
export interface DefectLink {
  caseId: string
  /** the dotted full name; the case's own name when the case carries none */
  fullName: string
  /** the case's own name (e.g. "ui/smoke") — additive, fix-defect-list-ux */
  name?: string
  createdAt: number
}

export interface DefectOccurrence {
  resultId: string
  caseId: string
  testrunId: string
  status: string
  createdAt: number
}

/** GET defects/{id}/occurrences row (the Runs tab source, redesign
 *  A7): the enriched, paged shape — run title/branch, case name,
 *  duration, message first line, and the differs mark vs the first
 *  occurrence. `runTotal` is the D0 lane's ADDITIVE field (the run's
 *  total result count, one join): absent until D0 lands, so the Runs
 *  tab degrades to the red-only count when it is missing. */
export interface DefectOccurrenceView {
  resultId: string
  testrunId: string
  caseId: string
  caseName: string
  runTitle: string
  branch: string
  status: string
  messageFirstLine: string
  bodyDiffers: boolean
  durationMs: number
  createdAt: number
  runTotal?: number | null
}

/** GET defects/{id}/case-runs (redesign B3/D0, the grouped compare
 * rail): one run that executed the case — the latest attempt per
 * (case, run), whether that run carried THIS defect's failure, and
 * (matches only) the body-difference class vs the base occurrence. */
export interface CaseRunRow {
  rid: string
  testrunId: string
  runTitle: string
  at: number
  status: string
  match: boolean
  /** same | message | trace | other (matches only; null otherwise) */
  body?: 'same' | 'message' | 'trace' | 'other' | null
}

/** one case's rail group: its last N runs, newest first, plus the
 * match count (the group header's "(n) = matches" pill) */
export interface CaseRunGroup {
  caseId: string
  caseName: string
  matches: number
  runs: CaseRunRow[]
}

/** the case-runs envelope strip over the WHOLE set (B1 chip counts —
 * never just the page) */
export interface CaseRunDelta {
  matches: number
  failed: number
  broken: number
  passed: number
  skipped: number
  unknown: number
  cases: number
  runs: number
}

/** GET defects/{id}/case-runs envelope: groups + the whole-set delta +
 * the RESOLVED base (explicit | oldest — the endpoint stays
 * authoritative, the view never derives a base client-side) + the
 * keyset next link (which pins ?base= on page 2+, so a later page
 * answers "explicit") */
export interface CaseRunsEnvelope {
  data: CaseRunGroup[]
  delta: CaseRunDelta
  /** the base named in full, whether or not a row of the walk is it: its
   * testrun, the run's title and creation, its own status and its test.
   * With no visible occurrence `rid` is '' and the six are '' and 0 */
  base: {
    rid: string
    resolved: string
    testrunId: string
    runTitle: string
    at: number
    status: string
    caseId: string
    caseName: string
  }
  page?: { limit: number; total: number }
  links?: { next?: string }
}

/** GET defects/{id}/activity row (the Activity tab feed, S0): the
 *  triage action log — who did what, when, newest first */
export interface DefectActivityEntry {
  id: string
  actor: string
  note: string
  resultId?: string
  createdAt: number
}

/** GET defects/{id}/timeline tick (the Overview's compact strip): one
 *  run that exercised the defect's cases */
export interface DefectTimelineTick {
  testrunId: string
  runTitle: string
  branch: string
  at: number
  occurrences: number
  evidence: boolean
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
  /** the refusal's correlation id (the viewer mounts' 401s, the 5xx
   *  writer): quoted whole on the refused-session state, never
   *  re-cast or invented (openspec fix-report-viewer-session-cookie) */
  correlation_id?: string
}

/** SSE frames (spec 05): canonical events carry {type, project?, testrun?, …payload}. */
export interface LiveEvent {
  id?: string
  event: string
  /** parsed data payload */
  data: Record<string, unknown>
}

// ── Settings planes (M1 three-plane settings surface) ─────────────────────────
// Wire shapes mirror the Go structs EXACTLY — including the deliberate
// casing split: label kinds / KV entries / report settings are camelCase,
// requirements config / PAT records / global runtime settings are snake.

/** GET /projects/{p}/settings/label-kinds — the property registry */
export type LabelKindStatus = 'default' | 'draft' | 'confirmed'

export interface LabelKind {
  kind: string
  displayName?: string
  position: number
  useTree: boolean
  useMetadata: boolean
  useFacet: boolean
  /** promoted to case-level labels (openspec add-case-descriptions-
   *  versions): this kind's values ride the case detail's label chips;
   *  the five stable Allure kinds default on */
  useCase: boolean
  hidden: boolean
  status: LabelKindStatus
  firstSeenAt?: number
  /** value type (add-analytics-foundations): ''/'text' = untyped, else
   *  the shared type enum — one type system with property keys */
  type?: string
}

/** PUT body for one registry entry (kind rides the URL) */
export interface LabelKindPatch {
  displayName?: string
  position?: number
  status?: 'draft' | 'confirmed'
  useTree?: boolean
  useMetadata?: boolean
  useFacet?: boolean
  useCase?: boolean
  hidden?: boolean
  /** PLANNED (API gap flagged): per-kind regex hiding matching values
   *  from pickers/lists + collapsing to pattern entries in suggest. The
   *  server's LabelKind model does not carry this field yet. */
  valuePattern?: string
}

/** GET/POST/PATCH /projects/{p}/settings/filter-groups */
export interface FilterGroup {
  id: string
  projectId?: string
  name: string
  position: number
  createdAt: number
  updatedAt: number
}

/** GET/PUT /projects/{p}/requirements/config (snake per the Go struct) */
export interface RequirementsConfig {
  label_name?: string
  link_type?: string
  key_pattern?: string
  url_template?: string
}

/** GET/PUT /projects/{p}/report/settings */
export interface ReportSettings {
  projectId?: string
  defaultGroupBy?: string
  updatedAt?: number
  updatedBy?: string
}

/** GET/PUT /projects/{p}/metrics/settings */
export interface MetricsSettings {
  mode?: 'off' | 'auto' | 'strict'
  dims?: { key: string; class: 'identity' | 'breakdown' }[]
}

/** KV entries — project plane and user prefs share the shape */
export interface SettingsEntry {
  key: string
  value?: unknown
  updatedAt?: number
  updatedBy?: string
}

/** the five overlapping keys the effective endpoint resolves */
export type SettingsPlane = 'user' | 'project' | 'global' | 'default'

export interface EffectiveEntry {
  key: string
  value?: unknown
  source?: SettingsPlane
}

/** the schema-versioned export document (all three planes, one shape) */
export interface SettingsExportDoc {
  schema_version?: number
  plane?: 'project' | 'global' | 'user'
  project?: string
  settings?: Record<string, unknown>
  label_kinds?: LabelKind[]
  filter_groups?: FilterGroup[]
  vars?: { name: string; value: string; description?: string }[]
  requirements_config?: RequirementsConfig
  metrics_settings?: MetricsSettings
}

/** import preview / apply result ("{data": diff} envelope) */
export interface ImportChange {
  section?: 'settings' | 'label_kinds' | 'filter_groups' | 'vars' | 'requirements_config' | 'metrics_settings'
  key?: string
  op?: 'add' | 'update'
  before?: unknown
  after?: unknown
}

export interface ImportDiff {
  plane?: string
  apply?: boolean
  changes?: ImportChange[]
  /** FLAT dotted keys: "settings.add", "settings.update", "settings.keep", … */
  counts?: Record<string, number>
  warnings?: string[]
}

/** GET/PUT /api/v1/settings — global runtime settings (snake wire) */
export interface GlobalSettingEntry {
  name: string
  secret: boolean
  has_value: boolean
  value?: string
  updated_at?: number
  updated_by?: string
}

/** GET/PUT /api/v1/config/vars — template vars */
export interface TemplateVar {
  name: string
  value: string
  locked: boolean
  description?: string
}

export interface TemplateVarsDoc {
  vars: TemplateVar[]
  env: string[]
  vars_file_error?: string
}

/** GET/POST /api/v1/me/tokens — personal access tokens */
export interface PatToken {
  id: string
  name: string
  prefix: string
  projects: string[]
  scopes: string[]
  pinned_api_version?: string
  expires_at?: number
  revoked: boolean
  created_by: string
  created_at: number
  last_used_at?: number
  key_version: number
}

/** POST /api/v1/me/tokens → {data: rec + token, token}: the record under
 *  `data` with its one-time token beside it as `data.token`, the same value
 *  at the top level for older clients (deprecated, removed in the first
 *  release cut on or after 2027-02-15) — read `data.token` */
export interface PatMintResult {
  data: PatToken & { token: string }
  token: string
}

// ── Auth plane (M2): login sessions + whoami ─────────────────────────────

export interface MeUser {
  id: string
  login: string
  display_name: string
  email: string
  disabled?: boolean
  is_admin: boolean
  created_at: number
}

/** one imposed row-visibility predicate (group:<id> | user sources) */
export interface StandingFilter {
  source: string
  predicate: string
}

/** effective access in ONE project (the whoami project rows) */
export interface MeProject {
  project: string
  roles: string[]
  scopes: string[]
  bypasses_standing_filters: boolean
  standing_filters?: StandingFilter[]
}

/** flat principal summary — the /me shape for key | admin | anonymous */
export interface MePrincipal {
  kind: 'user' | 'key' | 'admin' | 'anonymous'
  id: string
  name: string
  scopes: string[]
  projects: string[]
}

/**
 * GET /api/v1/me — TWO shapes by principal (the handler builds them
 * separately): a login session answers the full profile (user + groups +
 * effective projects, NO kind field); every other principal answers the
 * flat summary. The store derives which landed from the `user` field.
 */
export interface MeProfile {
  user?: MeUser
  global_admin?: boolean
  groups?: {
    id: string
    name: string
    description?: string
    member_count?: number
    roles?: { project_id: string; role: string; standing_filter?: string }[]
  }[]
  projects?: MeProject[]
  /** flat-summary fields (absent on the login-session shape) */
  kind?: MePrincipal['kind']
  id?: string
  name?: string
  scopes?: string[]
}

/** POST /api/v1/auth/login 200 — the token exists exactly once */
export interface LoginResponse {
  /** present in bearer mode only (CLI lane + TESTORAMA_BEARER_MODE):
   *  cookie-mode logins (add-security-gates 8.8) deliver the session
   *  via the httpOnly __Host-session cookie and NEVER put the token in
   *  the body. */
  token?: string
  /** delivery mode: 'cookie' | 'bearer' */
  mode?: 'cookie' | 'bearer'
  expires_at?: number
  user?: MeUser
}

/** GET /api/v1/auth/sessions rows */
export interface SessionInfo {
  id: string
  name?: string
  user_id?: string
  created_at?: number
  expires_at?: number
  last_used_at?: number
}

// ── Dashboards (M5 — the archived add-dashboards web slice) ───────────────

export type WidgetType =
  | 'verdict-trend'
  | 'counts-bar'
  | 'verdict-pie'
  | 'metric-line'
  | 'quality-stack'
  | 'kpi'

export type WidgetSource = 'runs' | 'results' | 'metrics'

export interface WidgetWindow {
  from?: number
  to?: number
  limit?: number
}

/** the guided query (mirrors internal/query/dashboards.go WidgetQuery) */
export interface WidgetQuery {
  source: WidgetSource
  filters?: string
  groupBy?: string
  metric?: string
  dims?: Record<string, string>
  window?: WidgetWindow
  /** doc v2 (design 4.2): per-widget opt-out of the dashboard filter
   * layers — 'pinned' can never be opted out of (it defines the board) */
  ignoreDashboardFilters?: ('vars' | 'adhoc' | 'time')[]
}

export interface GridPos {
  x: number
  y: number
  w: number
  h: number
}

/** doc v2 (design 3.4): per-widget display preferences, stored on the
 * widget and read by the chart builders */
export interface WidgetDisplay {
  /** x-axis label mode: auto | horizontal | angled | vertical */
  xLabels?: 'auto' | 'horizontal' | 'angled' | 'vertical'
  /** run label mode (trend widgets): auto | name | short-name (#N tail,
   *  else short id) | short-id (RUN-…) | sequence (buildOrder, else #N
   *  tail) | date — legacy stored values title/title+date still load
   *  (normalized to name / name+date at render) */
  runLabel?: 'auto' | 'name' | 'short-name' | 'short-id' | 'sequence' | 'date' | 'title' | 'title+date'
  /** compose the run label with its date/time ("#25 · Nov 8",
   *  "RUN-STV7QT7 · 14:02") — two-line rich under the full name */
  runLabelDate?: boolean
  /** legend mode: auto | show | hide */
  legend?: 'auto' | 'show' | 'hide'
  /** the AUTHOR's default chart form (improve-dashboards design 3);
   *  which forms a widget offers depends on its family and axis
   *  (lib/chartForms.ts); the viewer's switch is the chart_forms
   *  preference and wins over this */
  form?: ChartForm
}

/** the chart-form vocabulary (improve-dashboards design 3; mirrors the
 *  server's validChartForms). bars = the stacked forms' stacked bars and
 *  the counts bar's plain bars; percent = 100% stacked; the table is a
 *  real <table>, never an ECharts option. */
export type ChartForm =
  | 'bars'
  | 'horizontal-bars'
  | 'lines'
  | 'area'
  | 'steps'
  | 'percent'
  | 'donut'
  | 'table'

export interface Widget {
  id: string
  type: WidgetType
  title?: string
  gridPos: GridPos
  query: WidgetQuery
  option?: unknown
  display?: WidgetDisplay
}

/** one author-declared quick-filter menu (design 4.1): values come
 * from the facets query scoped by the pinned filter; ≤ 6 per board */
export interface DashboardFilterVar {
  /** a facets key (testRun registry key or property key) */
  key: string
  label?: string
  default?: string
  multi?: boolean
}

/** dashboard-wide time range (design 4.1): null = each widget's own
 * window. A named preset or a custom epoch-ms range. */
export type DashboardTimePreset = '24h' | '7d' | '30d' | '90d' | 'all'

export interface DashboardFilters {
  /** author-fixed RSQL over the testRun grammar (the lock chips) */
  pinned?: string
  /** author-declared quick-filter menus, ≤ 6 */
  vars?: DashboardFilterVar[]
  /** the board's default time range */
  time?: { preset?: DashboardTimePreset; from?: number; to?: number }
}

/** the Grafana-model stored doc (v2: 24×40 grid + filters, design 3.1/4) */
export interface DashboardDoc {
  version: number
  name: string
  widgets: Widget[]
  filters?: DashboardFilters
  /** auto-refresh default in seconds (0/undefined = off; slice D reads) */
  refresh?: number
  /** the board's own default grouping (improve-dashboards design 1): the
   *  `?group_by=` grammar, one to three comma-joined levels; a non-empty
   *  URL ?group_by= wins and Reset returns to it */
  groupBy?: string
}

export interface Dashboard {
  id: string
  projectId?: string
  name: string
  scope: 'project' | 'personal'
  owner?: string
  position: number
  doc?: DashboardDoc
  createdAt: number
  updatedAt: number
}

export interface DashboardTemplate {
  key: string
  name: string
  description: string
  doc: DashboardDoc
}

// widget-data shapes (POST /dashboards/data, results aligned by ref)
export interface TrendPoint {
  testrunId: string
  title?: string
  /** the run's reference — the list row's own grammar reads it first
   *  (external ref, else title, else the RUN- short id) */
  externalRef?: string
  createdAt: number
  counts: Counts
  /** the executor's build.order property when the server sends it
   *  (sequence labels prefer it; today titles carry the #N tail) */
  buildOrder?: number
}

export interface QualityPoint {
  testrunId: string
  title?: string
  externalRef?: string
  createdAt: number
  /** the executor's build.order property when the server sends it */
  buildOrder?: number
  knownFails: number
  newFails: number
  flaky: number
}

export interface LatestRun {
  testrunId: string
  title?: string
  externalRef?: string
  createdAt: number
  counts: Counts
}

export interface KpiValue {
  kpi: string
  value: number
  unit: 'ratio' | 'count'
  testrunId: string
  createdAt: number
}

export interface CountBucket {
  key: string
  /** one value per group_by level under two or more levels (the level-1
   *  band first); absent under one level, where `key` IS the level */
  parts?: string[]
  testRuns?: number
  results?: number
  counts?: Counts
}

export interface CountsBarData {
  source: WidgetSource
  groupBy: string
  buckets: CountBucket[]
}

export interface WidgetDataResult {
  ref: string
  type: WidgetType
  data?: TrendPoint[] | QualityPoint[] | LatestRun | KpiValue | CountsBarData | { series?: unknown }
  error?: { code: string; message: string }
}

/** the KPI vocabulary (server kpiMetrics) */
export type KpiMetric = 'pass_rate' | 'new_fails' | 'known_fails' | 'flaky' | 'total' | 'passed' | 'failed'

// ── Case collaboration (add-case-collaboration) ────────────────────────

/** one attachment ref on a comment (bytes live in the blob plane) */
export interface CommentAttachment {
  name: string
  mime?: string
  size: number
  hash: string
  ref?: string
  missing?: boolean
}

/** GET /projects/{p}/testcases/{c}/comments items — a soft-deleted row
 *  renders as the honest placeholder (body withheld, attachments gone).
 *  parentId names the thread ROOT (absent = a root comment): threads
 *  are GitLab-style one level — replies of a root, never deeper
 *  (fix-case-view task 2). */
export interface CommentItem {
  id: string
  caseId: string
  parentId?: string
  author: string
  authorName: string
  body: string
  createdAt: number
  editedAt?: number
  edited: boolean
  deleted: boolean
  deletedAt?: number
  deletedBy?: string
  attachments: CommentAttachment[]
}

export type CaseMemberRole = 'owner' | 'reviewer' | 'watcher'

/** GET /projects/{p}/testcases/{c}/members items (display name captured
 *  at write; login resolves at read when the user still exists) */
export interface CaseMemberItem {
  caseId: string
  userId: string
  role: CaseMemberRole
  displayName: string
  login?: string
  addedAt: number
  addedBy: string
  updatedAt?: number
  updatedBy?: string
}

/** one audit row rendered as a per-case changelog entry (before/after
 *  are raw JSON snapshots: usually objects, occasionally strings) */
export interface ChangelogEntry {
  id: string
  actor: string
  action: string
  before?: unknown
  after?: unknown
  sourceIp?: string
  createdAt: number
}

// ── Notifications + virtual projects (M6) ─────────────────────────────────

export type NotificationEventType =
  | 'testrun.finished'
  | 'defect.created'
  | 'defect.updated'
  | 'defect.state_changed'
  | 'schedule.failed'
  | 'gate.outcome'
  | 'case.comment.created'
  | 'case.comment.edited'
  | 'case.comment.deleted'
  | '*'

export type DigestMode = 'immediate' | 'per-run' | 'daily'

export interface NotificationSubscription {
  id: string
  audience: string
  projectId?: string
  eventType: NotificationEventType
  channel: string
  recipient?: string
  predicate?: string
  digest?: DigestMode
  quietStart?: number
  quietEnd?: number
  muted?: boolean
  createdBy?: string
  createdAt?: number
  updatedAt?: number
}

export interface NotificationChannel {
  id: string
  name?: string
  eventTypes?: string[]
}

export interface VirtualProject {
  id: string
  name: string
  predicate?: string
  position: number
  members: string[]
  createdAt?: number
  updatedAt?: number
  createdBy?: string
}

// ── Milestones + typed dimensions (openspec add-analytics-foundations
//    §1/§2 — the UI wave; shapes mirror the Go service surface in
//    internal/query/milestones.go EXACTLY) ───────────────────────────

export type MilestoneStatus = 'open' | 'released' | 'archived'
export type MilestoneKind = 'milestone' | 'iteration'
export type MilestoneOrigin = 'manual' | 'ingest' | 'tracker'
/** testruns.milestone_source: 'manual' = operator (always wins over
 *  derivation), 'source' = rule-derived (Re-derive may rewrite it) */
export type MilestoneAssignmentSource = 'manual' | 'source'

/** one milestones-list row (model.Milestone + the list census: run,
 *  alias and open-defect counts, the §2 verdict, and the case-census
 *  readiness counters the verdict rule orders by) */
export interface MilestoneItem {
  id: string
  projectId: string
  name: string
  kind: MilestoneKind
  status: MilestoneStatus
  origin: MilestoneOrigin
  trackerRef?: string
  startsAt?: number
  endsAt?: number
  releasedAt?: number
  description?: string
  createdAt: number
  updatedAt: number
  updatedBy?: string
  runCount: number
  aliasCount: number
  openDefects: number
  /** '' = no case stamps yet (no data, no verdict) */
  verdict: string
  verdictAt: number
  caseTotal: number
  caseFailed: number
  caseBroken: number
  caseKnown: number
  /** unknown + skipped (the not-run bucket) */
  caseUnknown: number
  casePassed: number
}

/** one milestone_cases row — the "what was in X" census (survives run
 *  purge: testrunId may no longer resolve) */
export interface MilestoneCaseItem {
  caseId: string
  fullName?: string
  status: string
  known: boolean
  testrunId: string
  updatedAt: number
}

/** the Re-derive dry-run / apply report (ReDerivePreviewResult):
 *  wouldMove = would be assigned/moved, wouldUnassign = would lose
 *  their assignment; truncated = the walk stopped at a bound with rows
 *  remaining (re-run; every run makes progress) */
export interface ReDeriveReport {
  examined: number
  wouldMove: number
  wouldUnassign: number
  capped: number
  skipped: number
  truncated: boolean
  milestonesFilled?: number
}

/** one typed-dimension registry row (property_keys): status 'inferred'
 *  rows carry the scan confidence (valuesSeen/valuesMatching/
 *  distinctValues); 'confirmed' rows are operator truth, never
 *  re-inferred over. parentKey != '' marks a derived named-group field
 *  (version.major of version). */
export interface PropertyKeyItem {
  key: string
  parentKey?: string
  type: string
  regex?: string
  status: 'inferred' | 'confirmed'
  valuesSeen: number
  valuesMatching: number
  distinctValues: number
  enumSuggested: boolean
  firstSeenAt: number
  updatedAt: number
  updatedBy: string
  /** picker visibility only (fix-dashboards-grouping): hidden keys
   * leave the filter/grouping pickers and the suggest feed; the data
   * stays and URLs referencing the key still work */
  hidden?: boolean
}

/** one stored grouping preset (fix-dashboards-grouping): the
 *  saved-filter pattern applied to the dimension picker — personal =
 *  the viewer's favorites, project = maintainer-published templates */
export interface GroupingPreset {
  id: string
  projectId?: string
  name: string
  context: 'testruns' | 'dashboard'
  groupBy: string
  scope: 'personal' | 'project'
  owner?: string
  favorite: boolean
  position: number
  createdAt: number
  updatedAt: number
}

/** POST /projects/{p}/grouping-presets */
export interface GroupingPresetInput {
  name: string
  context: 'testruns' | 'dashboard'
  groupBy: string
  scope?: 'personal' | 'project'
  favorite?: boolean
  position?: number
}

/** the typed-dimension value-type enum (shared by property keys and
 *  label kinds — one type system) */
export type PropertyValueType = 'text' | 'int' | 'float' | 'semver' | 'date' | 'enum' | 'commit'

/** the run's milestone assignment block (additive on the run detail:
 *  ABSENT until the server ships the field — the combobox degrades to
 *  a neutral unassigned state and hides the source badge) */
export interface TestRunMilestone {
  id: string
  name: string
  source: MilestoneAssignmentSource
}

// ── JS detectors (openspec add-js-detector-runtime, Zone F: the authoring
//    GUI). The shapes mirror internal/jsdetector's port types EXACTLY — the
//    handlers render them under {data} (routes_detectors.go). ────────────

/** the lookup plane of js:<g|s|p>.<slug> */
export type DetectorTier = 'org' | 'space' | 'project'
/** a code generation's lifecycle (immutable rows: draft → active → retired) */
export type DetectorGenerationState = 'draft' | 'active' | 'retired'

/** which tiers the caller may author from the vantage project — the
 *  listing's `capabilities` (the New button's and the tier picker's gate) */
export interface DetectorCapabilities {
  org: boolean
  space: boolean
  project: boolean
  /** the kill switch AS THE LISTING SAW IT (triage.js_detectors). false =
   *  the runtime is OFF: create, draft, preview and activate answer 409
   *  js_detectors_off until an operator flips the switch, so the section
   *  shows its off note from the start and waits with the reason. A listing
   *  that carries no `runtime` at all (an older server) reads as unknown:
   *  the first write's 409 is still the fallback. */
  runtime?: boolean
}

/** one registry row (the list item AND the detail envelope; the detail
 *  adds `generations`) */
export interface Detector {
  /** det_ + ULID (the full id; DET-<last7> is `displayId`) */
  id: string
  displayId: string
  tier: DetectorTier
  /** the org itself | a space id | a project id */
  ownerId: string
  /** js:<g|s|p>.<slug> */
  type: string
  slug: string
  name: string
  description: string
  /** stored text (the config JSON Schema, authored as text; never parsed here) */
  configSchema: string
  activeGenerationId?: string
  draftGenerationId?: string
  /** the ACTIVE version's identity, what production keys under right now:
   *  the sha256 hex of the active code (the composite fingerprint's code
   *  segment) and the engine that computes it. Both ride the LIST rows and
   *  the detail alike (one batched read per page: the listing never needs a
   *  detail read per row to show them); both are absent when no version is
   *  active (a draft-only row keys nothing). */
  activeCodeHash?: string
  engineVersion?: string
  /** the trail, oldest first (the detail read fills it) */
  generations?: DetectorGeneration[]
  createdBy: string
  createdAt: number
  updatedBy?: string
  updatedAt: number
}

/** one immutable code generation of the trail */
export interface DetectorGeneration {
  /** dgn_ + ULID (internal: DET- names detectors only) */
  id: string
  codeHash: string
  /** the codeGen's short form */
  codeHashPrefix: string
  state: DetectorGenerationState
  createdBy: string
  createdAt: number
  activatedAt?: number
  activatedBy?: string
  retiredAt?: number
  retiredBy?: string
  /** the activation's authorship re-check record (raw JSON) */
  aclRecheck?: unknown
  /** the stored bytes as UNTRUSTED TEXT ("" on list rows; the detail fills it) */
  code?: string
  codeBytes: number
}

/** POST /detectors: the meta + the first draft's code */
export interface DetectorCreateInput {
  tier: DetectorTier
  slug: string
  name: string
  description: string
  configSchema: string
  code: string
}

/** PATCH /detectors/{id} (absent fields keep the stored value) */
export interface DetectorMetaInput {
  name?: string
  description?: string
  configSchema?: string
}

/** one preview group: the host key (readable), its size, a few member results */
export interface DetectorSampleGroup {
  key: string
  count: number
  pass: 'ordered' | 'shuffled'
  merge?: boolean
  split?: boolean
  items: DetectorSampleItem[]
}

/** one member of a sample group. A result id alone is only citable; every
 *  result route hangs off its testrun, so the chip that LINKS needs all
 *  three (the same ids the author can already read). */
export interface DetectorSampleItem {
  /** the window result's id (res_…) */
  resultId: string
  /** its testrun (the result routes' parent) */
  testrunId: string
  /** its testcase */
  caseId: string
}

/** the shuffled second pass's differing pair — the result named by the
 *  same three ids a sample item carries (the chip links) */
export interface DetectorMismatch extends DetectorSampleItem {
  orderedKey: string
  shuffledKey: string
  detail?: string
}

/** a draft that does not compile: the engine's message and WHERE,
 *  1-based (never 0 on the wire: an engine that reports no position
 *  defaults to the first character, so the editor's marker always lands
 *  somewhere real) */
export interface DetectorCompileError {
  message: string
  line: number
  column: number
}

/** the preview's answer: the window it ran over, the merge/split counts
 *  against the baseline, sample groups of both passes and the verdict */
export interface DetectorPreview {
  detectorId: string
  displayId: string
  generationId: string
  /** the window's project (the vantage) */
  projectId: string
  /** the count it ran over (≤ 200) */
  n: number
  window: string
  /** "active" (the detector's active generation) or "none" (each result its own group) */
  baseline: 'active' | 'none'
  mergeCount: number
  splitCount: number
  samples: DetectorSampleGroup[]
  mismatch?: DetectorMismatch
  mismatched: boolean
  /** THE THREE ZERO CAUSES READ APART. Every one of the `n` window results
   *  ends exactly one of three ways in the ordered pass: it answers a key,
   *  it is lawfully declined (key() returned nothing), or it errors (the
   *  script threw, or breached its budget). A preview whose merge/split
   *  counts are all 0 is therefore one of three different drafts, and the
   *  counters name which:
   *
   *      keyed = n - errorCount - declinedCount
   *
   *  `compileError` is set when the draft does not compile: nothing ran
   *  (errorCount = n, the counts 0) and the author's pointer is the
   *  position. Never a bare 200 with zero counts. */
  compileError?: DetectorCompileError
  /** the window results whose ordered-pass answer was an error */
  errorCount: number
  /** the window results key() lawfully declined */
  declinedCount: number
  /** the ordered pass's first error text (the throwing script's
   *  exception, a breach's reason; absent when none errored) */
  firstError?: string
}

/** GET /detectors: the tier-scoped list + what the caller may author */
export interface DetectorListResponse {
  data: Detector[]
  capabilities: DetectorCapabilities
}

/** POST /detectors/{id}/activate: the row + the seed obligation */
export interface DetectorActivationResponse {
  data: Detector
  reseedProjects: number
  message: string
}

// ── The detection policy reads (openspec add-policy-picker, design.md §3).
// Two project-scoped reads behind project-settings:read: the effective
// policy with per-field provenance, and the candidates a plane may name.
// The shapes are the wire contract of design.md §3 (contract-first: the
// server lane builds to the same text; a drift is reconciled here). ────

/** the plane that answered a field (the innermost plane that spelled
 *  it; `boot` is the triage.yaml layer, `default` the built-in rule) */
export type DetectionPolicyPlane = 'project' | 'space' | 'org' | 'instance' | 'boot' | 'default'

/** how a stored layer is spelled: the detection dialect, the legacy
 *  dialect (match_type / plugin_types / case_scoped / signature_anchor),
 *  or a row that parses as neither */
export type DetectionDialect = 'detection' | 'legacy' | 'invalid'

/** one field's provenance: the effective value and the plane that
 *  answered it, plus the answer with the project's own layer removed
 *  (the Inherit preview; the resolver's walk, never a client walk) */
export interface DetectionFieldProvenance<T> {
  effective: T
  source: DetectionPolicyPlane
  inherited: T
  inheritedSource: DetectionPolicyPlane
}

/** the active set's two halves as the resolver splits them: the builtin
 *  windows and the async names (plugin: | js:). The two halves may
 *  answer from different planes (the legacy plugin_types moves only the
 *  async half), so one blended source would lie */
export interface DetectionEnabledProvenance extends DetectionFieldProvenance<string[]> {
  windows: DetectionFieldProvenance<string[]>
  async: DetectionFieldProvenance<string[]>
}

/** the seven stored knobs (`primary` covers the legacy `match_type`,
 *  `enabled` the legacy `plugin_types`) */
export interface DetectionPolicyFields {
  case_scoped: DetectionFieldProvenance<boolean>
  signature_anchor: DetectionFieldProvenance<string>
  primary: DetectionFieldProvenance<string>
  fallback: DetectionFieldProvenance<string>
  suggest: DetectionFieldProvenance<string[]>
  enabled: DetectionEnabledProvenance
  detectors: DetectionFieldProvenance<Record<string, unknown>>
}

/** one plane's stored layer the resolver applied (outermost first) */
export interface DetectionPolicyLayerEntry {
  plane: DetectionPolicyPlane
  dialect: DetectionDialect
  layer: Record<string, unknown>
}

/** a corrupt plane the resolver ignored, with its reason (a bad row
 *  must not silently read as not set); a role-law skip names its
 *  `field` (`primary` or `match_type`) and the plane stays applied for
 *  its other fields (design.md §3.3 item 3) */
export interface DetectionPolicyIgnored {
  plane: DetectionPolicyPlane
  reason: string
  field?: string
}

/** the registry's own metadata for one type (the assertion_strict
 *  warning is the pinned string read once from the registry) */
export interface DetectionTypeVocab {
  name: string
  role: string
  confidence: string
  strictness: string
  refines?: string[]
  warning?: string
}

/** what a rewrite drops from this project: the knob's value today and
 *  what answers after the rewrite (value + plane) */
export interface DetectionPolicyDrop {
  field: string
  before: unknown
  after: unknown
  afterSource: DetectionPolicyPlane
}

/** what a rewrite PINS onto this project: one entry at most (`enabled`,
 *  the one list that replaces both halves), the inherited list it
 *  replaces and the list the layer writes */
export interface DetectionPolicyPin {
  field: string
  before: string[]
  after: string[]
  beforeSource: DetectionPolicyPlane
}

/** the server-computed recipe for a legacy project layer: the MINIMAL
 *  rewrite (design.md §3.1, §3.3 item 1). `primary` is the legacy
 *  `match_type`; `enabled` is omitted unless the legacy layer forces it,
 *  so a legacy matching type alone keeps the active types inherited;
 *  `drops` and `pins` are always arrays */
export interface DetectionPolicyRewrite {
  layer: Record<string, unknown>
  drops: DetectionPolicyDrop[]
  pins: DetectionPolicyPin[]
}

/** the recipe would not save: the server's reason, the lists still arrays */
export interface DetectionPolicyRewriteBlocked {
  blocked: string
  drops: DetectionPolicyDrop[]
  pins: DetectionPolicyPin[]
}

/** GET /api/v1/projects/{project}/detection-policy */
export interface DetectionPolicyRead {
  plane: 'project'
  /** absent when the project stores no layer; an invalid row adds
   *  `error` (the parse's own text) */
  stored?: { dialect: DetectionDialect; layer: Record<string, unknown>; error?: string }
  fields: DetectionPolicyFields
  /** outermost-first, ONLY the planes whose stored layer the resolver applied */
  layers: DetectionPolicyLayerEntry[]
  ignored: DetectionPolicyIgnored[]
  vocabulary: {
    types: DetectionTypeVocab[]
    fallbacks: string[]
    jsFamily: { role: string; confidence: string }
  }
  limits: { enabledMax: number; asyncMax: number; valueBytesMax: number }
  /** null unless the stored dialect is legacy with a mappable field;
   *  `blocked` carries the server's reason when the recipe would not save */
  rewrite: DetectionPolicyRewrite | DetectionPolicyRewriteBlocked | null
}

/** one live detectors row a plane may name (the List wire shape minus
 *  configSchema and generations: metadata only, never the code) */
export interface PolicyCandidate {
  id: string
  displayId: string
  /** js:<g|s|p>.<slug> */
  type: string
  slug: string
  name: string
  description: string
  tier: DetectorTier
  ownerId: string
  /** empty when the row has no active version (draft-only) */
  activeGenerationId: string
  draftGenerationId: string
  /** the plane grammar's answer AND vantage membership */
  nameable: boolean
  /** the grammar's sentence when not nameable */
  reason: string
}

/** the plugin host's state of a plugin type (openspec
 *  add-detector-plugin-protocol, design section 2.1's table). `starting`,
 *  `down` and `unavailable` are transient (they heal by themselves);
 *  `disabled` and `conflict` stay until someone acts. A type no loaded
 *  plugin declares is ABSENT from the read: the client renders it
 *  `unregistered` itself (the table's last row) */
export type PluginState = 'running' | 'starting' | 'down' | 'disabled' | 'conflict' | 'unavailable'

/** one registered plugin type as the candidates read lists it (design
 *  section 6): metadata only. Never the plugin's directory, digest,
 *  environment, stderr or config schema text. `name`, `description` and
 *  `warning` are the plugin's own single-line text, rendered as text
 *  and never as markup */
export interface PluginPolicyCandidate {
  /** plugin:<slug>, the name a policy spells */
  type: string
  pluginId: string
  detectorId: string
  /** the plugin's display name for the detector ('' until the plugin has answered) */
  name: string
  description: string
  /** `primary` or `suggest`, declared when the plugin's manifest loads */
  role: string
  /** `high` or `medium`; unknown until the plugin has answered */
  confidence: string
  strictness: string
  /** untrusted text, at most 400 bytes, often empty */
  warning: string
  generation: string
  state: PluginState
  /** the derived `p-` + 16 hex key the detector's config is stored under */
  configKey: string
  /** always true at the project plane (the flag is the generic row law) */
  nameable: boolean
  reason: string
}

/** the customs kind as the candidates read describes it (design section
 *  7): the tier-0 pass as a READ-ONLY view in the plugin descriptor's
 *  shape. It is never a policy type; it states that customs run before
 *  the policy and outrank it */
export interface Tier0Descriptor {
  /** `custom-patterns` */
  id: string
  /** `custom` */
  kind: string
  /** `host`: the server evaluates the kind itself, no process is called */
  evaluation: string
  /** always empty: a custom pattern is never a policy type */
  types: never[]
  /** the project's active custom patterns */
  active: number
  /** the highest priority among the active patterns (0 when none is active) */
  highestPriority: number
}

/** GET /api/v1/projects/{project}/detection-policy/candidates?plane=project */
export interface DetectionCandidatesRead {
  data: PolicyCandidate[]
  plane: 'project'
  /** the kill switch as this read saw it (triage.js_detectors) */
  runtime: boolean
  /** every registered plugin type, whatever its state (design section
   *  6). Absent on a server built before add-detector-plugin-protocol */
  plugins?: PluginPolicyCandidate[]
  /** the customs kind's descriptor. Absent on the same older servers */
  tier0?: Tier0Descriptor
}

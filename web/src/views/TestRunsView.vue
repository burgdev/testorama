<script setup lang="ts">
/**
 * Test runs: the core query view (spec 04 UX).
 * URL state (shareable deep links): ?filter= &order= &group_by= &top= &saved=
 *
 * Live table (add-ui-complete): rides the live store's shared SSE
 * connection as a project.<id> consumer — progress/finished frames patch
 * rows IN PLACE (counters tick, lifecycle/verdict flip, duration settles),
 * arrivals (testrun.started) and any grouping go through a 1.5s debounced
 * refetch (inserts would break group buckets). Auto pauses on hidden tabs
 * and while the filter input has focus (no churn under the cursor); the
 * manual refresh button always works.
 */
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { RouterLink } from 'vue-router'
import { NSelect } from 'naive-ui'
import { api, downloadUrl, storedKey } from '@/api/client'
import type { TestRunGroup, TestRunItem, ListEnvelope, PropKeyInfo, SavedFilter } from '@/api/types'
import { quoteValue } from '@/lib/rsql'
import { useSpaceNav } from '@/lib/spaceNav'
import { humanDuration, passRatePct, relTime } from '@/lib/format'
import { useToastStore } from '@/stores/toast'
import { useLiveStore } from '@/stores/live'
import { useFilterEditStore } from '@/stores/filterEdit'
import { useAuthStore } from '@/stores/auth'
import { useViewport } from '@/lib/viewport'
import { apiBase } from '@/lib/runtimeEnv'
import { DOCS_LINKS } from '@/docs-links'
import TorFilterQuickChips from '@/components/filter/TorFilterQuickChips.vue'
import { filterContains } from '@/lib/filterContexts'
import TestRunTable, { stabilityTags, windowMedianMs, type StabilityTag } from '@/components/TestRunTable.vue'
import ToolbarMore, { type ToolbarMoreItem } from '@/components/ToolbarMore.vue'
import LoadingSkeleton from '@/components/LoadingSkeleton.vue'
import ErrorState from '@/components/ErrorState.vue'
import RefreshStaleNote from '@/components/RefreshStaleNote.vue'
import EmptyState from '@/components/EmptyState.vue'
import StatusLabel from '@/components/StatusLabel.vue'
import CounterBar from '@/components/CounterBar.vue'
import TorIcon from '@/components/TorIcon.vue'
import { PreactIsland } from '@/lib/preactIsland'
import { SvgIcon, allureIcons } from '@allurereport/web-components/core'

const route = useRoute()
const router = useRouter()
const { projectParams } = useSpaceNav()
const toast = useToastStore()

// the tier (Block 0 §2.1): compact collapses the toolbar's secondary
// actions behind the ⋯ More (R5 §2.4) — Auto + refresh (the live
// heartbeat, §2.5's always-visible law) and the grouping select stay
// inline; narrow/wide keep the full toolbar
const { compact } = useViewport()

const project = computed(() => (route.params.project as string) ?? '')

// --- URL-synced state -------------------------------------------------------
const filter = computed(() => (route.query.filter as string) ?? '')
const order = computed(() => (route.query.order as string) ?? 'created:desc')
const groupBy = computed(() => (route.query.group_by as string) ?? '')
const topN = computed(() => (route.query.top as string) ?? '10')
const savedId = computed(() => (route.query.saved as string) ?? '')
/** ?show=hidden — the maintainer's hidden-runs view (add-deletion-hiding):
 *  the server role-gates the flag; everyone else just gets the ordinary view. */
const showHidden = computed(() => (route.query.show as string) === 'hidden')
const setShowHidden = (v: boolean) => patchQuery({ show: v ? 'hidden' : undefined })
/** ?latest_per_group=1 — collapse each group to its newest row (the
 *  “just the last for each group” ask); composes with the filter, and
 *  the CSV export carries the flag through. */
const latestPerGroup = computed(() => route.query.latest_per_group === '1')
const setLatestPerGroup = (v: boolean) =>
  patchQuery({ latest_per_group: v && groupBy.value ? '1' : undefined })

function patchQuery(patch: Record<string, string | undefined>) {
  const q: Record<string, string> = {}
  for (const [k, v] of Object.entries({ ...route.query, ...patch })) {
    if (v !== undefined && v !== '') q[k] = String(v)
  }
  // replace (not push) is deliberate: filter edits are refinements of the
  // same view — the back button must not replay every keystroke; the
  // testruns<->detail transition stays a push, so back still works there.
  router.replace({ query: q })
}
// (filter edits themselves now flow through the topbar builder — App.vue's
// setFilter clears the saved pill in the same single navigation)
const setOrder = (v: string) => patchQuery({ order: v === 'created:desc' ? undefined : v })
const setGroupBy = (v: string) =>
  patchQuery({
    group_by: v || undefined,
    // latest-per-group only reads under an active grouping
    latest_per_group: v && latestPerGroup.value ? '1' : undefined,
  })

/** Applying a saved filter is ONE navigation (filter + saved id
 *  together) — the quick chips emit both synchronously, so a
 *  setTimeout(0) coalescer keeps the single-navigation contract. */
const quickPatch: { filter?: string; saved?: string } = {}
let quickTimer: ReturnType<typeof setTimeout> | null = null
function onQuickPatch(patch: { filter?: string; saved?: string }) {
  if ('filter' in patch) quickPatch.filter = patch.filter
  if ('saved' in patch) quickPatch.saved = patch.saved
  if (quickTimer) return
  quickTimer = setTimeout(() => {
    quickTimer = null
    const hasFilter = 'filter' in quickPatch
    const hasSaved = 'saved' in quickPatch
    const { filter: f, saved: s } = quickPatch
    delete quickPatch.filter
    delete quickPatch.saved
    const next: Record<string, string | undefined> = {}
    if (hasFilter) next.filter = f || undefined
    if (hasSaved) next.saved = s || undefined
    patchQuery(next)
  })
}

// --- ?saved=<id> deep links -------------------------------------------
// A shared URL carries the saved-filter id, not (only) its RSQL — the id
// is the durable handle; the RSQL resolves here so deep links behave like
// an in-session apply (pill + matching filter), even when ?filter is absent.
const savedDefs = ref<SavedFilter[] | null>(null)
let savedSeq = 0

watch(
  savedId,
  async (id) => {
    if (!id) return
    if (savedDefs.value) {
      const f = savedDefs.value.find((x) => x.id === id)
      // THE COMBINE LAW (fix-filter-round-2): resolving ?saved= must
      // never REPLACE a query that already carries the template
      // (applied in-session beside other conditions) — the resolver
      // is for deep links whose ?filter= is absent or foreign
      if (f && !filterContains(filter.value, f.filter)) patchQuery({ filter: f.filter })
      return
    }
    const mySeq = ++savedSeq
    try {
      const env = await api<{ data: SavedFilter[] }>(`/api/v1/projects/${project.value}/filters`)
      if (mySeq !== savedSeq) return
      savedDefs.value = env.data
      const f = env.data.find((x) => x.id === id)
      if (f && !filterContains(filter.value, f.filter)) patchQuery({ filter: f.filter })
    } catch {
      /* deep link with a dead/unknown saved id: leave the query untouched;
                 the pill still shows and the user can clear it. */
    }
  },
  { immediate: true },
)
watch(project, () => {
  savedDefs.value = null
})

// --- data -------------------------------------------------------------------
const items = ref<TestRunItem[]>([])
const groups = ref<TestRunGroup[] | null>(null)
const groupKeys = ref<string[]>([])
const total = ref(0)
const loading = ref(false)
const error = ref<Error | null>(null)
const propKeys = ref<PropKeyInfo[]>([])
const loadingMore = ref(false)
const exporting = ref(false)
let loadSeq = 0
/** the project the loaded list/groups belong to (blocker #2 ownership) */
let loadedProject = ''

async function fetchTestruns(append = false) {
  const mySeq = ++loadSeq
  if (!append) loading.value = true
  else loadingMore.value = true
  error.value = null
  try {
    const params: Record<string, string | number | undefined> = {
      limit: 50,
      order: order.value,
    }
    if (filter.value) params.filter = filter.value
    if (showHidden.value) params.show = 'hidden'
    if (groupBy.value) {
      params.group_by = groupBy.value
      params.top = topN.value
    }
    if (append && items.value.length && !groupBy.value) params.offset = items.value.length
    const env = await api<ListEnvelope<TestRunItem | TestRunGroup>>(
      `/api/v1/projects/${project.value}/testruns`,
      { params },
    )
    if (mySeq !== loadSeq) return
    loadedProject = project.value
    total.value = env.page?.total ?? env.data.length
    if (groupBy.value) {
      groups.value = env.data as TestRunGroup[]
      groupKeys.value = env.groupBy ?? groupBy.value.split(',')
      items.value = []
      // result grouping v2 + ux-overhaul blocker #2: a refresh (live
      // settle, poll fallback, manual) KEEPS the cached group rows —
      // wiping groupRows here made every expanded group flash to
      // "loading runs…" every 3s. The cache belongs to the grouping
      // INPUTS: resetGroupState() (their watcher) is the only owner of
      // a wipe; vanished groups' entries are simply never rendered.
      // Open groups + latest mode refetch in place (stale rows stay
      // visible until their fetch lands); collapsed groups fetch again
      // on expand.
      if (singleKeyGroup.value) {
        groups.value.forEach((g, idx) => {
          const key = groupKey(g)
          if ((latestPerGroup.value && idx < 30) || expandedGroups.value.has(key))
            void fetchGroupRows(g, latestPerGroup.value && !expandedGroups.value.has(key))
        })
      }
    } else {
      items.value = append ? [...items.value, ...(env.data as TestRunItem[])] : (env.data as TestRunItem[])
      groups.value = null
    }
  } catch (err) {
    if (mySeq !== loadSeq) return
    // blocker #2: a failed refresh keeps THIS project's loaded list; a
    // list another project owns (a project switch whose fetch failed)
    // is dropped — project A's runs never sit under project B's URL
    if (loadedProject !== project.value) {
      items.value = []
      groups.value = null
      total.value = 0
    }
    error.value = err as Error
  } finally {
    if (mySeq === loadSeq) {
      loading.value = false
      loadingMore.value = false
    }
  }
}

async function fetchProps() {
  try {
    const env = await api<{ data: PropKeyInfo[] }>(`/api/v1/projects/${project.value}/properties`)
    propKeys.value = env.data
  } catch {
    /* property suggestions are enhancement; silent degrade */
  }
}

function loadMore() {
  void fetchTestruns(true)
}

async function exportCsv() {
  exporting.value = true
  try {
    const params = new URLSearchParams({ format: 'csv', order: order.value })
    if (filter.value) params.set('filter', filter.value)
    if (showHidden.value) params.set('show', 'hidden')
    if (groupBy.value) {
      params.set('group_by', groupBy.value)
      params.set('top', topN.value)
    }
    // latest-per-group rides the export (the flag collapses each group
    // to its newest row server-side when the query plane picks it up)
    if (groupBy.value && latestPerGroup.value) params.set('latest_per_group', '1')
    await downloadUrl(`/api/v1/projects/${project.value}/testruns?${params}`, `testruns-${project.value}.csv`)
    toast.success('CSV download started')
  } catch (err) {
    toast.error(`CSV export failed: ${(err as Error).message}`)
  } finally {
    exporting.value = false
  }
}

const groupOptions = computed(() => {
  const builtin = ['branch', 'lifecycle', 'verdict', 'build_name']
  const propNames = propKeys.value.map((p) => p.key)
  const labelKinds = labelKindRows.value.map((k) => `label.${k.kind}`)
  const all = [...new Set([...builtin, ...labelKinds, ...propNames])]
  return [
    { label: 'No grouping', value: '' },
    ...all.map((k) => ({ label: k, value: k })),
  ]
})

/** non-hidden label kinds (the project registry): group_by over
 *  label.<kind> — “one row per device serial, per platform” */
const labelKindRows = ref<{ kind: string; displayName?: string; hidden?: boolean }[]>([])

async function fetchLabelKinds() {
  try {
    const env = await api<{ data: typeof labelKindRows.value }>(
      `/api/v1/projects/${project.value}/settings/label-kinds`,
    )
    labelKindRows.value = Array.isArray(env.data) ? env.data.filter((k) => !k.hidden) : []
  } catch {
    labelKindRows.value = []
  }
}

// --- result grouping v2 (add-query-builder-v2) --------------------------------
//
// Single-key group_by renders COLLAPSIBLE group headers (value +
// per-group count + the aggregate counters) with the group's runs a
// fetch away: expanding composes the active filter with kind==value
// (parenthesized so a filter's OR chains keep their grouping) and asks
// the plain list endpoint. latest_per_group=1 collapses every group to
// its newest row. Multi-key group_by keeps the aggregate table.

const singleKeyGroup = computed(() => !!groupBy.value && !groupBy.value.includes(','))

const expandedGroups = ref<Set<string>>(new Set())
const groupRows = ref<Record<string, TestRunItem[]>>({})
const groupLoading = ref<Record<string, boolean>>({})
/** groups whose row fetch FAILED with nothing cached (ux-overhaul
 * blocker #2): a never-loaded group gets the honest retry note (not
 * silence, not a lying "no testruns match"); a group with cached rows
 * keeps them on failure instead */
const groupFailed = ref<Set<string>>(new Set())
let groupRowsSeq = 0

/** the group's header value for display (missing value reads as no value) */
function groupValue(g: TestRunGroup): string {
  return g.group[groupBy.value] ?? ''
}

function groupKey(g: TestRunGroup): string {
  return groupValue(g)
}

/** the composed filter for one group's rows: (active);kind==value — the
 *  parens keep the active filter's top-level OR chains intact. */
function groupFilter(g: TestRunGroup): string {
  const pred = `${groupBy.value}==${quoteValue(groupValue(g))}`
  return filter.value ? `(${filter.value});${pred}` : pred
}

async function fetchGroupRows(g: TestRunGroup, latest: boolean) {
  const key = groupKey(g)
  const mySeq = groupRowsSeq
  groupLoading.value = { ...groupLoading.value, [key]: true }
  if (groupFailed.value.has(key)) {
    const next = new Set(groupFailed.value)
    next.delete(key)
    groupFailed.value = next
  }
  try {
    const params: Record<string, string | number> = latest
      ? { limit: 1, order: 'created:desc' }
      : { limit: 50, order: order.value }
    params.filter = groupFilter(g)
    if (showHidden.value) params.show = 'hidden'
    const env = await api<ListEnvelope<TestRunItem>>(
      `/api/v1/projects/${project.value}/testruns`,
      { params },
    )
    if (mySeq !== groupRowsSeq) return
    groupRows.value = { ...groupRows.value, [key]: env.data ?? [] }
  } catch {
    // blocker #2: a failed fetch keeps whatever is loaded — cached rows
    // stay on screen (never swapped for an empty lie); a never-loaded
    // group flips to the honest retry note
    if (mySeq === groupRowsSeq && !(key in groupRows.value)) {
      groupFailed.value = new Set(groupFailed.value).add(key)
    }
  } finally {
    if (mySeq === groupRowsSeq) groupLoading.value = { ...groupLoading.value, [key]: false }
  }
}

function toggleGroup(g: TestRunGroup) {
  const key = groupKey(g)
  const next = new Set(expandedGroups.value)
  if (next.has(key)) {
    next.delete(key)
  } else {
    next.add(key)
    // EVERY expand refetches (blocker #2: refreshes keep the group-row
    // cache, and collapsed groups are not refetched by a refresh — so a
    // cached set may be arbitrarily old). Cached rows stay visible while
    // the fetch lands (visibleGroupRows !== null); a latest-mode group
    // swaps its 1-row snapshot for the full list the same way.
    void fetchGroupRows(g, false)
  }
  expandedGroups.value = next
}

/** rows to render for one group: null = NOT LOADED (groups past the
 *  eager fetch cap — no empty state, activation loads); latest mode
 *  keeps exactly the newest row (slice(0, 1)) until the group is
 *  expanded, whatever the cache holds */
function visibleGroupRows(g: TestRunGroup): TestRunItem[] | null {
  const key = groupKey(g)
  if (!(key in groupRows.value)) return null
  const rows = groupRows.value[key] ?? []
  if (latestPerGroup.value && !expandedGroups.value.has(key)) return rows.slice(0, 1)
  return rows
}

/** any group state reset when the grouping inputs change */
function resetGroupState() {
  groupRowsSeq++
  expandedGroups.value = new Set()
  groupRows.value = {}
  groupLoading.value = {}
  groupFailed.value = new Set()
}

// ── stability tags in the grouped rows (§4): the same smart tags as the
// main grid — counters chips always; the duration-deviation chip rides
// the median of every finished run LOADED in view (all cached groups'
// rows — a single 1-row group never judges alone, the title says so)
const groupedMedian = computed(() => windowMedianMs(Object.values(groupRows.value).flat()))

const TAG_ICON: Record<StabilityTag['kind'], string> = {
  'new-fails': allureIcons.lineAlertsNew,
  flaky: allureIcons.lineIconBomb2,
  slow: allureIcons.lineTimeClockStopwatch,
}

function tagsOf(l: TestRunItem): StabilityTag[] {
  return stabilityTags(l, groupedMedian.value ?? undefined)
}

// --- live testruns table (add-ui-complete) -----------------------------------
const live = useLiveStore()
/** Auto pill: default ON — patches/refetches pause when the tab hides or
 *  the topbar filter builder has focus (row churn under the cursor is
 *  worse than a stale counter for the moment it takes to blur); the user
 *  can also toggle it off. */
const auto = ref(true)
const filterEdit = useFilterEditStore()
const docHidden = ref(typeof document !== 'undefined' && document.hidden)
let liveUnsub: (() => void) | null = null
let arrivalsTimer: ReturnType<typeof setTimeout> | null = null
let singleSettle: ReturnType<typeof setTimeout> | null = null
let disposed = false // set on unmount: the debounced settle fetch must not write rows after

/** Live patches apply only when Auto is on, the tab visible, and the
 *  filter not being edited. */
const liveActive = computed(() => auto.value && !docHidden.value && !filterEdit.editing)

/** LIVE-PATCH FLASH (ux-overhaul P2): per-run patch sequence — every
 *  in-place progress patch bumps the run's counter; the row's counters
 *  cell keys on it and pulses once (purposeful motion: the tick you
 *  just watched IS this row changing). */
const flashSeq = ref<Record<string, number>>({})
function flashRun(testrunId: string) {
  flashSeq.value = { ...flashSeq.value, [testrunId]: (flashSeq.value[testrunId] ?? 0) + 1 }
}

/** Arrivals + grouping changes insert/remove rows — a refetch under the
 *  CURRENT RSQL is the only honest answer (non-matching testruns simply
 *  don't appear; no client-side guessing). Debounced 1.5s so a burst of
 *  starts costs one fetch. */
function scheduleRefetch() {
  if (!liveActive.value) return
  if (arrivalsTimer) return
  arrivalsTimer = setTimeout(() => {
    arrivalsTimer = null
    void fetchTestruns()
  }, 1500)
}

/** testrun.progress: patch the row in place — counters tick (full counter
 *  set rides the frame), nothing moves position. */
function patchProgress(testrunId: string, data: Record<string, unknown>) {
  if (!liveActive.value || groupBy.value) return // grouped rows aggregate; refetch instead
  const row = items.value.find((l) => l.id === testrunId)
  if (!row || row.lifecycle !== 'live') return
  const c = row.counters
  const n = (k: string): number | undefined => {
    const v = data[k]
    return typeof v === 'number' ? v : undefined
  }
  let touched = false
  for (const k of ['total', 'passed', 'failed', 'broken', 'skipped', 'unknown'] as const) {
    const v = n(k)
    if (v !== undefined && c[k] !== v) {
      c[k] = v
      touched = true
    }
  }
  if (touched) {
    row.resultSeq = typeof data.seq === 'number' ? data.seq : row.resultSeq
    flashRun(testrunId)
  }
}

/** testrun.upload_started (add-upload-lease): an uploader session
 *  began on a run — flip the row to uploading in place; a run not yet
 *  in view arrives through the next refetch (same shape as
 *  testrun.started). */
function onUploadStarted(testrunId: string) {
  if (!liveActive.value || groupBy.value) return
  const row = items.value.find((l) => l.id === testrunId)
  if (row && row.lifecycle === 'live') {
    row.uploading = true
    row.leaseRefreshedAt = Date.now()
    flashRun(testrunId)
    return
  }
  scheduleRefetch()
}

/** testrun.finished: flip lifecycle in place immediately, then settle
 *  verdict/counters/duration from one single-testrun fetch (bounded: one
 *  request per finished testrun). */
function onFinished(testrunId: string, data: Record<string, unknown>) {
  if (!liveActive.value) return
  if (groupBy.value) {
    scheduleRefetch()
    return
  }
  const row = items.value.find((l) => l.id === testrunId)
  if (!row || row.lifecycle !== 'live') return
  row.lifecycle = 'finished'
  row.uploading = false // a finished run is not in flight (add-upload-lease)
  if (typeof data.reason === 'string' && data.reason) row.finishReason = data.reason
  // settle: debounce 800ms so a finish+final-counters burst costs one call.
  // Clear any pending timer first — testrun.finished can fire more than once
  // (finish + heartbeat race) and the overwritten timer leaked live.
  if (singleSettle) clearTimeout(singleSettle)
  singleSettle = setTimeout(() => {
    singleSettle = null
    void settleRow(testrunId)
  }, 800)
}

async function settleRow(testrunId: string) {
  if (disposed) return
  try {
    const env = await api<{ data: TestRunItem }>(`/api/v1/projects/${project.value}/testruns/${testrunId}`)
    if (disposed) return // unmounted while the fetch was in flight
    const row = items.value.find((l) => l.id === testrunId)
    if (row && env.data.lifecycle === 'finished') {
      row.verdict = env.data.verdict
      row.counters = env.data.counters
      row.endedAt = env.data.endedAt
      row.finishedAt = env.data.finishedAt
      row.finishReason = env.data.finishReason
      flashRun(testrunId)
    }
  } catch {
    /* the debounced arrivals refetch will true the row up */
  }
}

function onVisibility() {
  docHidden.value = document.hidden
  if (!docHidden.value) {
    // returning to the tab: true up whatever happened while hidden
    void fetchTestruns()
  }
}

function liveConsumer(p: string) {
  return {
    topics: [`project.${p}`],
    onEvent: (ev: { event: string; data: Record<string, unknown> }) => {
      const testrunId = typeof ev.data.testrun === 'string' ? ev.data.testrun : ''
      if (!testrunId) return
      if (ev.event === 'testrun.progress') patchProgress(testrunId, ev.data)
      else if (ev.event === 'testrun.finished') onFinished(testrunId, ev.data)
      else if (ev.event === 'testrun.upload_started') onUploadStarted(testrunId)
      else if (ev.event === 'testrun.started') scheduleRefetch()
    },
    onResume: scheduleRefetch, // connect established / polling fallback / resume:reset
  }
}

onMounted(() => {
  document.addEventListener('visibilitychange', onVisibility)
  liveUnsub = live.subscribe(liveConsumer(project.value), { apiKey: () => storedKey() })
})
onBeforeUnmount(() => {
  disposed = true
  liveUnsub?.()
  liveUnsub = null
  if (arrivalsTimer) clearTimeout(arrivalsTimer)
  if (singleSettle) clearTimeout(singleSettle)
  document.removeEventListener('visibilitychange', onVisibility)
  loadSeq++
})
// project switches re-scope the consumer (different topic set).
watch(project, (p, old) => {
  if (p === old || !liveUnsub) return
  liveUnsub()
  liveUnsub = live.subscribe(liveConsumer(p), { apiKey: () => storedKey() })
})

watch(
  () => [project.value, filter.value, order.value, groupBy.value, topN.value, showHidden.value, latestPerGroup.value],
  () => {
    resetGroupState()
    void fetchTestruns()
  },
  { immediate: true },
)
watch(project, fetchProps, { immediate: true })
watch(project, fetchLabelKinds, { immediate: true })

const hasAny = computed(() => total.value > 0)
const filteredEmpty = computed(() => !loading.value && !error.value && !groupBy.value && items.value.length === 0)

// --- the first-upload on-ramp (B1A-14 / B1AR2-03, fix-b1a-14) --------
// The truly-empty project's hardest journey step, answered with the
// exact command: the round-1 FABLE finding's "simplicity bar's biggest
// win for a new user". The shape mirrors the docs' own example
// (docs/send-results/cli.md): the testorama binary (the naming law —
// the UI never assumes the testo alias), the server the web client
// itself talks to (env.js apiBase, else this origin — the MyTokens
// MCP-row precedent), and the route's project segment (the same
// segment this page's own API calls carry; the server resolves id or
// slug interchangeably). local#1 is the quick start's first-run ref.
const auth = useAuthStore()
const uploadServerUrl = computed(() => apiBase() || window.location.origin)
const uploadCommand = computed(
  () =>
    `testorama upload --api-url ${uploadServerUrl.value} --project ${project.value}` +
    ' --testrun-ref local#1 --results-dir allure-results',
)
const uploadCopied = ref(false)
async function copyUploadCommand() {
  try {
    await navigator.clipboard.writeText(uploadCommand.value)
    uploadCopied.value = true
    setTimeout(() => (uploadCopied.value = false), 2000)
  } catch {
    /* clipboard unavailable (insecure context) — the slab stays selectable */
  }
}
/** the honest login note (the command adapts to the server it names):
 *  a server that is not auth=none rejects the bare command, so one
 *  line names the step. 'anonymous' is auth=none; 'loading' is the
 *  brief pre-probe window the app shell resolves before views bind. */
const needsLogin = computed(() => auth.status !== 'anonymous' && auth.status !== 'loading')

// the compact ⋯ menu (R5 §2.4): the toolbar's secondary actions —
// Show hidden, Latest per group (grouping only), CSV. Toggles carry
// their live state as the check glyph; CSV keeps its disabled law.
const toolbarMore = computed<ToolbarMoreItem[]>(() => [
  {
    key: 'show-hidden',
    label: showHidden.value ? 'Showing hidden' : 'Show hidden',
    icon: 'eye',
    on: showHidden.value,
    title:
      'Hidden runs stay out of every list and statistic; maintainers can list them here to unhide or inspect (the server role-gates the view)',
    testid: 'more-show-hidden',
    action: () => setShowHidden(!showHidden.value),
  },
  ...(singleKeyGroup.value
    ? [
        {
          key: 'latest-per-group',
          label: 'Latest per group',
          icon: 'layers',
          on: latestPerGroup.value,
          title: 'Show only the newest run in every group',
          testid: 'more-latest-per-group',
          action: () => setLatestPerGroup(!latestPerGroup.value),
        },
      ]
    : []),
  {
    key: 'csv',
    label: 'CSV',
    icon: 'download',
    disabled: exporting.value || (!hasAny.value && !groupBy.value),
    testid: 'more-csv',
    action: () => void exportCsv(),
  },
])

onBeforeUnmount(() => loadSeq++)
</script>

<template>
  <section class="testruns">
    <header class="head">
      <div>
        <h1 class="title">
          Test runs
        </h1>
        <p
          v-if="hasAny"
          class="subtitle tor-nums"
        >
          {{ total.toLocaleString() }} test run{{ total === 1 ? '' : 's' }}<template v-if="filter">
            matching
          </template>
        </p>
      </div>
      <!-- Toolbar clusters (DESIGN.md control tokens): one height/radius/
           padding for every control; thin dividers between the clusters
           [live/refresh | saved/grouping | export]. -->
      <div
        class="actions"
        role="toolbar"
        aria-label="Test runs toolbar"
      >
        <div class="cluster">
          <button
            class="live-pill"
            :class="{ on: auto && liveActive, paused: !liveActive }"
            type="button"
            :aria-pressed="auto"
            :title="
              auto
                ? 'Live updates on: rows patch in place as results stream in (pauses while the tab is hidden or the filter is focused)'
                : 'Live updates paused: press to resume'
            "
            data-testid="live-auto"
            @click="auto = !auto"
          >
            <span
              class="live-dot"
              :class="liveActive ? 'tor-live-dot' : 'off'"
              aria-hidden="true"
            />
            Auto
          </button>
          <button
            class="refresh"
            type="button"
            title="Refresh now (always available, even with Auto off)"
            data-testid="manual-refresh"
            @click="fetchTestruns()"
          >
            <TorIcon
              name="refresh"
              :size="13"
            />
            <span class="tor-sr">Refresh testruns</span>
          </button>
          <button
            v-if="!compact"
            class="live-pill"
            :class="{ on: showHidden }"
            type="button"
            :aria-pressed="showHidden"
            title="Hidden runs stay out of every list and statistic; maintainers can list them here to unhide or inspect (the server role-gates the view)"
            data-testid="show-hidden"
            @click="setShowHidden(!showHidden)"
          >
            {{ showHidden ? 'Showing hidden' : 'Show hidden' }}
          </button>
        </div>
        <span
          class="cluster-sep"
          aria-hidden="true"
        />
        <div class="cluster">
          <!-- quick favorite chips OUTSIDE the input (design §4.1): they
               replace the SavedFiltersMenu slot — one click from the table -->
          <TorFilterQuickChips
            context="testruns"
            :filter="filter"
            :saved="savedId"
            @update:filter="(v) => onQuickPatch({ filter: v })"
            @update:saved="(v) => onQuickPatch({ saved: v })"
          />
          <div class="groupby">
            <span
              id="group-by-label"
              class="tor-sr"
            >Group by</span>
            <NSelect
              :value="groupBy"
              :options="groupOptions"
              size="small"
              :consistent-menu-width="false"
              style="width: 168px"
              aria-labelledby="group-by-label"
              data-testid="group-by"
              @update:value="setGroupBy"
            />
          </div>
          <button
            v-if="singleKeyGroup && !compact"
            class="live-pill"
            :class="{ on: latestPerGroup }"
            type="button"
            :aria-pressed="latestPerGroup"
            :title="
              latestPerGroup
                ? 'Latest per group on: every group shows only its newest run'
                : 'Show only the newest run in every group'
            "
            data-testid="latest-per-group"
            @click="setLatestPerGroup(!latestPerGroup)"
          >
            Latest per group
          </button>
        </div>
        <span
          class="cluster-sep"
          aria-hidden="true"
        />
        <div class="cluster">
          <button
            v-if="!compact"
            class="csv"
            type="button"
            :disabled="exporting || (!hasAny && !groupBy)"
            @click="exportCsv"
          >
            <TorIcon
              name="download"
              :size="13"
            />
            <span>CSV</span>
          </button>
          <!-- compact (R5 §2.4): the secondary actions collapse behind
               the ⋯ More — the shell's grammar; Auto + refresh (the live
               state, §2.5) and the grouping select stay inline -->
          <ToolbarMore
            v-if="compact"
            label="Test runs toolbar, more actions"
            testid="testruns-toolbar-more"
            :items="toolbarMore"
          />
        </div>
      </div>
    </header>

    <!-- the filter itself lives in the topbar (direction doc §3): the
         one TorFilter surface; saved filters read as named tokens there
         and the quick chips above are the fast path. -->

    <!-- ux-overhaul blocker #2: a failed refresh KEEPS the loaded
         table/groups; the stale note rides above them (ErrorState only
         when NOTHING is loaded) -->
    <RefreshStaleNote
      v-if="error && (items.length || groups)"
      subject="the testrun list"
      :reason="error.message"
      @retry="fetchTestruns()"
    />
    <LoadingSkeleton v-if="loading && !items.length && !groups" />
    <ErrorState
      v-else-if="error && !items.length && !groups"
      :message="error.message"
      :guidance="error instanceof Error && 'guidance' in error ? String((error as Error & { guidance?: string }).guidance) : undefined"
      @retry="fetchTestruns()"
    />
    <EmptyState
      v-else-if="filteredEmpty"
      :title="filter ? 'No testruns match this filter' : 'No testruns yet'"
      :hint="filter ? 'Loosen the filter or clear it to see everything.' : 'Upload results for this project and testruns appear here.'"
    >
      <button
        v-if="filter"
        class="tor-verb"
        type="button"
        @click="patchQuery({ filter: undefined, saved: undefined })"
      >
        Clear the filter
      </button>
      <!-- B1A-14: the first-upload on-ramp rides ONLY the truly-empty
           project — a filter that matches nothing keeps the filter
           shape above (the project may hold runs under a looser one) -->
      <div
        v-else
        class="upload-cmd"
        data-testid="testruns-empty-upload"
      >
        <div class="cmd-row">
          <code
            class="tor-mono cmd"
            data-testid="testruns-empty-upload-command"
          >{{ uploadCommand }}</code>
          <button
            class="tor-btn ghost small"
            type="button"
            aria-label="Copy the upload command"
            data-testid="testruns-empty-copy"
            @click="copyUploadCommand"
          >
            {{ uploadCopied ? 'Copied' : 'Copy' }}
          </button>
        </div>
        <p
          v-if="needsLogin"
          class="cmd-note"
        >
          This server has a login. Run <code class="tor-mono">testorama login</code>
          once first, or use <code class="tor-mono">TESTORAMA_API_KEY</code> in CI.
        </p>
        <a
          class="tor-verb"
          :href="DOCS_LINKS.sendResultsCli"
        >See the upload guide</a>
      </div>
    </EmptyState>
    <!-- result grouping v2: single-key group_by renders collapsible
         group headers (value, count, aggregate counters) with the
         group's runs one fetch away; latest-per-group keeps just the
         newest row of each group open -->
    <div
      v-else-if="singleKeyGroup && groups"
      class="grouplist"
      data-testid="grouped-runs"
    >
      <section
        v-for="g in groups"
        :key="groupKey(g) || '(no value)'"
        class="gsection"
      >
        <button
          class="ghead"
          type="button"
          :aria-expanded="expandedGroups.has(groupKey(g))"
          :data-group="groupKey(g)"
          @click="toggleGroup(g)"
        >
          <TorIcon
            :name="expandedGroups.has(groupKey(g)) ? 'chevron-down' : 'chevron-right'"
            :size="13"
            class="gchev"
          />
          <span class="gval tor-mono">{{ groupValue(g) || 'no value' }}</span>
          <span class="gcount tor-nums">{{ g.testruns }} test run{{ g.testruns === 1 ? '' : 's' }}</span>
          <CounterBar
            :counts="g.counters"
            class="gbar"
          />
          <span class="grate tor-nums">{{
            g.successRatio === null || g.successRatio === undefined ? '—' : `${Math.round(g.successRatio * 100)}%`
          }}</span>
        </button>
        <div
          v-if="latestPerGroup || expandedGroups.has(groupKey(g))"
          class="grows"
        >
          <p
            v-if="groupLoading[groupKey(g)] && visibleGroupRows(g) === null"
            class="gnote"
          >
            loading runs…
          </p>
          <!-- not loaded (groups past the eager cap): NOTHING — an empty
               state here would lie (the header count is the truth);
               activating the group loads its rows. A FAILED first load
               (nothing cached) gets the honest retry note instead. -->
          <template v-else-if="visibleGroupRows(g) !== null">
            <p
              v-if="!visibleGroupRows(g)!.length"
              class="gnote"
            >
              no testruns match in this group
            </p>
            <RouterLink
              v-for="l in visibleGroupRows(g)!"
              :key="l.id"
              class="grow"
              :to="{ name: 'testrun-report', params: { ...projectParams(project), testrunId: l.id }, query: l.hidden ? { show: 'hidden' } : undefined }"
            >
              <StatusLabel :status="l.verdict || 'unknown'" />
              <span class="grow-ref tor-mono">{{ l.externalRef || l.title || l.id }}</span>
              <span class="grow-life">{{ l.lifecycle }}</span>
              <span
                v-for="t in tagsOf(l)"
                :key="t.kind"
                class="stag"
                :class="t.kind"
                :title="t.title"
                :data-testid="`gstag-${t.kind}-${l.id}`"
              ><PreactIsland
                :comp="SvgIcon"
                :island-props="{ id: TAG_ICON[t.kind], size: 'xs' }"
              /><span class="stag-label tor-nums">{{ t.label }}</span></span>
              <span class="grow-start tor-nums">{{ l.startedAt ? relTime(l.startedAt) : '—' }}</span>
              <span class="grow-dur tor-nums">{{ l.startedAt ? humanDuration((l.endedAt ?? Date.now()) - l.startedAt) : '—' }}</span>
              <CounterBar :counts="l.counters" />
              <span class="grow-rate tor-nums">{{
                passRatePct(l.counters) === null ? '—' : `${passRatePct(l.counters)}%`
              }}</span>
            </RouterLink>
          </template>
          <p
            v-else-if="groupFailed.has(groupKey(g))"
            class="gnote"
            data-testid="group-load-failed"
          >
            could not load this group's runs
            <button
              type="button"
              class="tor-verb"
              @click="fetchGroupRows(g, latestPerGroup && !expandedGroups.has(groupKey(g)))"
            >
              Retry
            </button>
          </p>
          <p
            v-if="latestPerGroup && !expandedGroups.has(groupKey(g)) && g.testruns > 1"
            class="gnote more"
          >
            <button
              type="button"
              class="tor-verb"
              @click="toggleGroup(g)"
            >
              Show all {{ g.testruns }} in this group
            </button>
          </p>
        </div>
      </section>
      <p
        v-if="groups.length < total"
        class="gnote"
      >
        Showing the top {{ groups.length }} of {{ total }} groups (raise the ?top= parameter for more).
      </p>
    </div>
    <TestRunTable
      v-else
      :project="project"
      :items="items"
      :groups="groups"
      :group-keys="groupKeys"
      :order="order"
      :total="total"
      :loading-more="loadingMore"
      :flash-seq="flashSeq"
      @update:order="setOrder"
      @open="(id) => router.push({ name: 'testrun-report', params: { ...projectParams(project), testrunId: id } })"
      @load-more="loadMore"
    />
  </section>
</template>

<style scoped>
/* result grouping v2: one collapsible section per group; the header
 * carries value, count, the aggregate bar + pass rate (the old
 * aggregate table row, promoted to a header) */
.grouplist {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}
.gsection {
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-raised);
  overflow: hidden;
}
.ghead {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  width: 100%;
  padding: 7px 12px;
  border: 0;
  background: none;
  color: var(--color-text-primary);
  font: inherit;
  cursor: pointer;
  text-align: left;
}
.ghead:hover {
  background: var(--color-row-bg-hover);
}
.ghead:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.gchev {
  color: var(--color-text-muted);
}
.gval {
  min-width: 90px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.gcount {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  flex: none;
}
.gbar {
  flex: 1;
  min-width: 80px;
  max-width: 260px;
}
.grate {
  color: var(--color-text-secondary);
  font-size: var(--tor-text-sm);
  flex: none;
  width: 42px;
  text-align: right;
}
.grows {
  display: flex;
  flex-direction: column;
  border-top: 1px solid var(--color-border-subtle);
  animation: grow-in 120ms cubic-bezier(0.25, 1, 0.5, 1);
}
@keyframes grow-in {
  from {
    opacity: 0;
    transform: translateY(-2px);
  }
  to {
    opacity: 1;
    transform: none;
  }
}
@media (prefers-reduced-motion: reduce) {
  .grows {
    animation: none;
  }
}
.grow {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  padding: 5px 12px 5px 30px;
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  border-bottom: 1px solid var(--color-border-subtle);
}
/* ── narrow + compact (Block 0 R5): the grouped section rows wrap
 * instead of pushing the document wide (measured docSW 716 at 390 —
 * a flex row of nowrap chips/bars overflows its box). The 2-line
 * fold is the compact row vocabulary (§2.4); no data hides. */
@media (max-width: 1023px) {
  .grow {
    flex-wrap: wrap;
    row-gap: 2px;
  }
  .grow-ref {
    flex: 1 1 120px;
  }
}
.grow:last-of-type {
  border-bottom: 0;
}
.grow:hover {
  background: var(--color-row-bg-hover);
}
.grow:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.grow-ref {
  flex: 1;
  min-width: 120px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--color-link-text);
}
.grow-life,
.grow-start,
.grow-dur {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  flex: none;
}
.grow-dur,
.grow-rate {
  width: 64px;
  text-align: right;
}
/* stability tags (§4): the main grid's chip family, shared verbatim */
.stag {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  flex: none;
  padding: 0 6px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-2xs);
  color: var(--color-text-secondary);
  white-space: nowrap;
}
.stag :deep(svg) {
  display: inline-flex;
  flex: none;
}
.stag-label {
  line-height: 1;
}
.stag.flaky {
  border-color: var(--tor-status-unstable-border);
  background: var(--tor-status-unstable-bg-subtle);
  color: var(--tor-status-unstable-text);
}
.stag.new-fails {
  border-color: var(--color-status-failed-border);
  background: var(--color-status-failed-bg-subtle);
  color: var(--color-status-failed-text);
}
.grow :deep(.counterbar) {
  max-width: 220px;
}
.gnote {
  margin: 0;
  padding: 6px 12px 6px 30px;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.gnote.more {
  padding-bottom: 10px;
}

.testruns {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-4);
}
.head {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: var(--tor-space-4);
  flex-wrap: wrap;
}
.title {
  margin: 0;
  font-size: var(--tor-text-xl);
  font-weight: 600;
  letter-spacing: -0.01em;
}
.subtitle {
  margin: 2px 0 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.actions {
  display: flex;
  align-items: center;
  gap: var(--tor-control-gap);
  /* QA5: at 375px the toolbar (Auto / refresh / Saved / grouping / CSV)
   * wraps to a second line instead of clipping off the viewport edge. */
  flex-wrap: wrap;
  justify-content: flex-end;
}
/* Control clusters: thin dividers separate [live/refresh | saved/grouping |
 * export]; every control shares --tor-control-h/--tor-radius-control and
 * padding 0 12px (DESIGN.md control tokens, review D1). */
.cluster {
  display: flex;
  align-items: center;
  gap: var(--tor-control-gap);
}
.cluster-sep {
  width: 1px;
  height: 20px;
  background: var(--color-border-default);
}
.live-pill {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  height: var(--tor-control-h);
  padding: 0 var(--tor-control-pad-x);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
/* minor 1 (fix-status-contrast): the ON word read 1.80 light
 * (spring-500 on control-bg) — the word rides the accent TEXT pair
 * (teal-700 light / spring-500 dark, AA in both themes); the pulsing
 * spring DOT stays the live brand moment */
.live-pill.on {
  color: var(--color-intent-primary-text);
  border-color: var(--color-border-default);
}
.live-pill.paused {
  color: var(--color-text-muted);
}
.live-pill:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
}
.live-dot.off {
  background: var(--color-border-strong);
  animation: none;
}
.refresh {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: var(--tor-control-h);
  height: var(--tor-control-h);
  padding: 0;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  cursor: pointer;
}
.refresh:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.groupby {
  display: inline-flex;
  align-items: center;
}
/* the grouping select matches the cluster's 32px height (naive small is
 * 28px — one geometry for every toolbar control) */
.groupby :deep(.n-base-selection) {
  --n-height: var(--tor-control-h) !important;
  border-radius: var(--tor-radius-control);
}
.csv {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: var(--tor-control-h);
  padding: 0 var(--tor-control-pad-x);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.csv:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.csv:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}
/* ── B1A-14: the first-upload on-ramp (fix-b1a-14) — the empty
   project's copyable command slab. The empty state's law holds: muted
   copy over the watermark, ONE teal verb (the docs link); the copy
   control is the quiet ghost of the button law, and the slab wraps
   (overflow-wrap) so long server URLs never clip at compact ── */
.upload-cmd {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: var(--tor-space-2);
  max-width: 100%;
}
.cmd-row {
  display: flex;
  align-items: center;
  justify-content: center;
  flex-wrap: wrap;
  gap: var(--tor-space-1);
  max-width: 100%;
}
.upload-cmd .cmd {
  padding: 5px 10px;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font-size: var(--tor-text-xs);
  overflow-wrap: anywhere;
  text-align: left;
}
.cmd-note {
  margin: 0;
  max-width: 52ch;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
}
.cmd-note code {
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
}
</style>

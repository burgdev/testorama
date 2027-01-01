<script setup lang="ts">
/**
 * Test runs: the core query view (spec 04 UX), THE LIST MASTER of the
 * page anatomy (add-ui-page-anatomy, design 1 and 4): TorPageHeader
 * (the title, the count line through `count` and its facts through
 * `meta`, the toolbar in `actions` with the one TorToolbarMore at
 * compact), then TorFilterBar (the search row, the quick chips under
 * it), then the body: the virtualized table at 1024 and up, the
 * two-line rows below it (TestRunTable's tier switch), or the cards.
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
import { api, downloadUrl, storedKey } from '@/api/client'
import type { TestRunGroup, TestRunItem, ListEnvelope, PropKeyInfo, SavedFilter } from '@/api/types'
import { quoteKey, quoteValue } from '@/lib/rsql'
import { groupLevelKind, noValuePredicate } from '@/lib/groupLevelKind'
import { useSpaceNav } from '@/lib/spaceNav'
import { isSafeQueryKey } from '@/lib/chromeFlags'
import { relTime } from '@/lib/format'
import { copyText } from '@/lib/clipboard'
import { useToastStore } from '@/stores/toast'
import { useLiveStore } from '@/stores/live'
import { useFilterEditStore } from '@/stores/filterEdit'
import { useAuthStore } from '@/stores/auth'
import { useViewport } from '@/lib/viewport'
import { useUserPref } from '@/composables/useUserPref'
import { useVirtualList, isTailAppend } from '@/lib/virtualList'
import { useLiveList } from '@/composables/useLiveList'
import TorNewItemsPill from '@/components/ui/TorNewItemsPill.vue'
import TorLiveDot from '@/components/ui/TorLiveDot.vue'
import TorFilterBar from '@/components/ui/TorFilterBar.vue'
import TorPageHeader from '@/components/ui/TorPageHeader.vue'
import type { MetaLineItem } from '@/components/ui/torPageHeader.types'
import { apiBase } from '@/lib/runtimeEnv'
import { docsHref } from '@/docs-links'
import TorFilterQuickChips from '@/components/filter/TorFilterQuickChips.vue'
import RunSortMenu from '@/components/runs/RunSortMenu.vue'
import { useScrollFades } from '@/composables/useScrollFades'
import { useWheelSideways } from '@/composables/useWheelSideways'
import TorFilter from '@/components/filter/TorFilter.vue'
import TorGroupLevels from '@/components/filter/TorGroupLevels.vue'
import TestRunGroupedList from '@/components/runs/TestRunGroupedList.vue'
import { buildGroupTree, flattenTree, EXPAND_PAGE, type GroupNode } from '@/components/runs/testRunGroupedList.model'
import TestRunCard from '@/components/TestRunCard.vue'
import { filterContains } from '@/lib/filterContexts'
import TestRunTable from '@/components/TestRunTable.vue'
import { windowMedianMs } from '@/lib/runStability'
import TorToolbarMore from '@/components/ui/TorToolbarMore.vue'
import type { TorToolbarMoreItem } from '@/components/ui/torToolbarMore.types'
import TorSkeleton from '@/components/ui/TorSkeleton.vue'
import TorErrorState from '@/components/ui/TorErrorState.vue'
import RefreshStaleNote from '@/components/RefreshStaleNote.vue'
import { errorText, failureKind } from '@/lib/errorText'
import { useErrorCopy } from '@/composables/useErrorCopy'
import TorEmptyState from '@/components/ui/TorEmptyState.vue'
import TorIcon from '@/components/ui/TorIcon.vue'

const route = useRoute()
const router = useRouter()
const { projectParams } = useSpaceNav()
const toast = useToastStore()

// the tier (Block 0 §2.1): compact collapses the toolbar's secondary
// actions behind the ⋯ More (R5 §2.4) — Auto + refresh (the live
// heartbeat, §2.5's always-visible law) and the grouping select stay
// inline; narrow/wide keep the full toolbar
const { compact, wide } = useViewport()

const project = computed(() => (route.params.project as string) ?? '')

// --- URL-synced state -------------------------------------------------------
const filter = computed(() => (route.query.filter as string) ?? '')
const order = computed(() => (route.query.order as string) ?? 'created:desc')
const groupBy = computed(() => (route.query.group_by as string) ?? '')
/** `?top=` is sent ONLY when the URL carries it (improve-dashboards
 *  design 4, R4.4: whole groups by default — "10 test runs in 1 group"
 *  over 42 rows was the topped counters; the server keeps top's meaning
 *  for a caller who asks) */
const topN = computed(() => (route.query.top as string) ?? '')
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
  const q = new Map<string, string>()
  for (const [k, v] of Object.entries({ ...route.query, ...patch })) {
    if (v !== undefined && v !== '' && isSafeQueryKey(k)) q.set(k, String(v))
  }
  // replace (not push) is deliberate: filter edits are refinements of the
  // same view — the back button must not replay every keystroke; the
  // testruns<->detail transition stays a push, so back still works there.
  router.replace({ query: Object.fromEntries(q) })
}
// (filter edits themselves flow through the page's TorFilterBar (D1) and
// the quick chips: onQuickPatch clears the saved pill in the same single
// navigation)
const setOrder = (v: string) => patchQuery({ order: v === 'created:desc' ? undefined : v })

const setGroupBy = (v: string) =>
  patchQuery({
    group_by: v || undefined,
    // latest-per-group only reads under an active grouping
    latest_per_group: v && latestPerGroup.value ? '1' : undefined,
  })

// THE QUICK ROW (simplify-phone-lists R2, R3): its parts in the tier's
// order. Below 1024 Sort leads, and leaves under a grouping
type QuickPart = 'sort' | 'chips' | 'sep' | 'group'
const quickParts = computed<QuickPart[]>(() => {
  if (wide.value) return ['chips', 'sep', 'group']
  const lead: QuickPart[] = groupBy.value ? [] : ['sort']
  return [...lead, 'group', 'sep', 'chips']
})
const quickRowEl = ref<HTMLElement | null>(null)
const quickFade = useScrollFades(quickRowEl)
useWheelSideways(quickRowEl)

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
/** THE FETCH-ALL WALK (openspec add-web-scale): page one paints, the
 *  keyset cursor pulls the rest — rows append while you scroll, the
 *  Load-more button is dead, the scrollbar is the interface (the
 *  grouped/hierarchy view already scaled and stays as-is).
 *  THE REFRESH LAW (the opus fix round): a fetch that REPLACES the
 *  inputs paints page one at once, but a fetch over an already-walked
 *  list builds the new walk into a LOCAL array and swaps once at the
 *  end — the old 10k rows stay on screen (scroll position intact)
 *  instead of clobbering back to page one and re-walking every page;
 *  live arrivals don't walk at all (mergeArrivals merges page one). */
const walking = ref(false)
/** the walk ended INCOMPLETE (a failed page, a dead cursor): the meta
 *  line keeps the partial count honest (opus minor — the note used to
 *  clear and the list sat quietly short of the total) */
const walkFailedAt = ref<{ loaded: number; total: number } | null>(null)
/** the load failure, kept as THROWN (an ApiError carries its status): the
 *  error state's copy is derived BY FAILURE KIND (`errorCopy`, the landed
 *  table through `useErrorCopy` — fix-error-copy-by-kind-everywhere); the
 *  stale note above kept rows reads the server's message alone (R5) */
const { failure: error, copy: errorCopy } = useErrorCopy('Test runs unavailable')
/** THE SERVER REFUSES THE FILTER TEXT (openspec simplify-filter-field, R5):
 *  asking again cures nothing, so the state offers Edit and Clear, old rows
 *  never stand under the new filter as its answer, and a live event asks
 *  nothing */
const refused = computed(() => failureKind(error.value) === 'filter')
const filterField = ref<InstanceType<typeof TorFilter> | null>(null)
function editFilter() {
  filterField.value?.focus()
}
/** the verbs leave with the state: by keyboard focus lands on the field's
 *  input; a pointer Clear focuses nothing (a phone would open its keyboard
 *  over the rows the reader asked for) */
function clearFilter(e: MouseEvent) {
  if (e.detail === 0) filterField.value?.focus()
  patchQuery({ filter: undefined, saved: undefined })
}
/** the stale note's reason: the server's message, exactly what `.message` gave */
const staleReason = computed(() => (error.value === null || error.value === '' ? '' : errorText(error.value).message))
const propKeys = ref<PropKeyInfo[]>([])
const exporting = ref(false)
let loadSeq = 0
/** the project the loaded list/groups belong to (blocker #2 ownership);
 *  '' = none has answered yet */
const loadedProject = ref('')
/** nothing on screen answers for THIS project: no rows and no groups, or
 *  only those of the project the reader switched away from (openspec
 *  fix-loading-states, R1) */
const blank = computed(() => loadedProject.value !== project.value || (!items.value.length && !groups.value))

/** the walk's page size: the server's MaxLimit */
const WALK_PAGE = 1000

/** the keyset cursor from the envelope's links.next (deep-paging safe) */
function cursorOf(env: ListEnvelope<TestRunItem | TestRunGroup>): string | undefined {
  const next = env.links?.next
  if (!next) return undefined
  try {
    return (
      new URLSearchParams(new URL(next, window.location.origin).search).get('after') ?? undefined
    )
  } catch {
    return undefined
  }
}

async function fetchTestruns(keep = false) {
  const mySeq = ++loadSeq
  loading.value = true
  walking.value = false
  error.value = null
  walkFailedAt.value = null
  // a full load replaces the list the pill's held rows belong to — the
  // walk IS the truth-sync (input change or manual refresh); anything
  // held is stale by construction
  liveList.clear()
  try {
    const params: Record<string, string | number | undefined> = {
      limit: groupBy.value ? 50 : WALK_PAGE,
      order: order.value,
    }
    if (filter.value) params.filter = filter.value
    if (showHidden.value) params.show = 'hidden'
    if (groupBy.value) {
      params.group_by = groupBy.value
      if (topN.value) params.top = topN.value
    }
    let env = await api<ListEnvelope<TestRunItem | TestRunGroup>>(
      `/api/v1/projects/${project.value}/testruns`,
      { params },
    )
    if (mySeq !== loadSeq) return
    // R1 (unify-defects-runs-anatomy, P13): an unknown ?group_by= answers
    // `data: null` (the server names no such key). Assigned unchecked it
    // threw the page into TorErrorState at every tier; the lawful answer is
    // the ungrouped list, and the key leaves the URL. The token moves first
    // so this fetch's own settle touches nothing: the route watcher's
    // ungrouped fetch owns the page from here
    if (groupBy.value && !Array.isArray(env.data)) {
      loadSeq++
      setGroupBy('')
      return
    }
    loadedProject.value = project.value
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
      // open leaves and latest mode refetch in place, the leaves in
      // reading order (the eager cap keeps the first 30 under latest)
      if (latestPerGroup.value || expandedGroups.value.size) {
        let idx = 0
        for (const node of flattenTree(tree.value)) {
          if (!node.leaf) continue
          const open = expandedGroups.value.has(node.key)
          if ((latestPerGroup.value && idx < 30) || open) void fetchGroupRows(node, latestPerGroup.value && !open)
          idx++
        }
      }
    } else {
      groups.value = null
      // THE WALK (the opus fix round): pages accumulate into a LOCAL
      // array; the reactive list swaps only at the controlled points —
      // an input change paints page one at once and appends as pages
      // land, a REFRESH (keep) holds the OLD walked list until the
      // fresh walk completes (one swap, no clobber, no scroll snap).
      // Any input change bumps loadSeq and the walk dies mid-flight; an
      // empty page or a dead cursor must never spin the loop.
      const keepLoaded = keep && items.value.length > 0
      const local = env.data as TestRunItem[]
      items.value = keepLoaded ? items.value : [...local]
      walking.value = true
      let after = cursorOf(env)
      while (after && mySeq === loadSeq && local.length < total.value) {
        params.after = after
        env = await api<ListEnvelope<TestRunItem | TestRunGroup>>(
          `/api/v1/projects/${project.value}/testruns`,
          { params },
        )
        if (mySeq !== loadSeq) return
        if (!env.data?.length) break
        local.push(...(env.data as TestRunItem[]))
        total.value = env.page?.total ?? local.length
        if (!keepLoaded) items.value = [...local]
        after = cursorOf(env)
      }
      if (mySeq === loadSeq) {
        if (keepLoaded) items.value = local
        // the walk ended short of the total (empty page, dead cursor):
        // the meta line keeps the partial count honest
        if (local.length < total.value)
          walkFailedAt.value = { loaded: items.value.length, total: total.value }
      }
    }
  } catch (err) {
    if (mySeq !== loadSeq) return
    // blocker #2: a failed refresh keeps THIS project's loaded list; a
    // list another project owns (a project switch whose fetch failed)
    // is dropped — project A's runs never sit under project B's URL
    // a refused filter drops them too: they answer another filter
    if (loadedProject.value !== project.value || failureKind(err) === 'filter') {
      items.value = []
      groups.value = null
      total.value = 0
    }
    if (!groupBy.value && items.value.length < total.value)
      walkFailedAt.value = { loaded: items.value.length, total: total.value }
    error.value = err
  } finally {
    if (mySeq === loadSeq) {
      loading.value = false
      walking.value = false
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

async function exportCsv() {
  exporting.value = true
  try {
    const params = new URLSearchParams({ format: 'csv', order: order.value })
    if (filter.value) params.set('filter', filter.value)
    if (showHidden.value) params.set('show', 'hidden')
    if (groupBy.value) {
      params.set('group_by', groupBy.value)
      if (topN.value) params.set('top', topN.value)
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

// --- result grouping v2 → THE NESTED LEVELS (improve-dashboards design 1) ---
// One collapsible header per level (TestRunGroupedList builds and renders
// the tree from the server's leaf groups): expanding a LEAF composes the
// active filter with EVERY ancestor level's predicate (parenthesized so a
// filter's OR chains keep their grouping) and asks the plain list
// endpoint. The expand renders its first EXPAND_PAGE rows and walks on
// through "Show n more" (design 2). latest_per_group=1 keeps every LEAF's
// newest row open. A collapsed leaf's header prefetches its rows after a
// 120 ms dwell or at once on focus, one request in flight at a time; the
// answer stays in the cache, so the expand finds the rows already there
// (the expand still refetches in place: blocker #2's freshness law).

const tree = computed<GroupNode[]>(() => buildGroupTree(groups.value ?? [], groupKeys.value))

const expandedGroups = ref<Set<string>>(new Set())
const groupRows = ref<Record<string, TestRunItem[]>>({})
const groupLoading = ref<Record<string, boolean>>({})
/** rows each expanded leaf shows (the expand bound walks by EXPAND_PAGE) */
const groupShown = ref<Record<string, number>>({})
/** leaves whose walk came back short: nothing more to reveal */
const groupExhausted = ref<Set<string>>(new Set())
/** groups whose row fetch FAILED with nothing cached (ux-overhaul
 * blocker #2): a never-loaded group gets the honest retry note (not
 * silence, not a lying "no testruns match"); a group with cached rows
 * keeps them on failure instead */
const groupFailed = ref<Set<string>>(new Set())
let groupRowsSeq = 0
/** THE PREFETCH's single slot (design 2): one request in flight at a
 *  time — a sweep of the pointer down the headers never becomes a sweep
 *  of the server */
let prefetchInFlight = false

/** the composed filter for one LEAF: EVERY ancestor level's predicate
 *  (kind==value per level, joined AND) beside the active filter — the
 *  parens keep the active filter's top-level OR chains intact */
function leafFilter(leaf: TestRunGroup): string {
  // the no value group of a PROPERTY level is the OR of the empty and the
  // key-absent compare (add-no-value-groups D4); a label level and a column
  // level speak the plain compare (a label's empty literal is its whole no
  // value group server-side), the key quoted when outside the field grammar
  // (fix-label-leaf-expansion D5)
  const preds = groupKeys.value.map((k) => {
    const v = leaf.group[k] ?? ''
    return v === '' && groupLevelKind(k) === 'property' ? noValuePredicate(k) : `${quoteKey(k)}==${quoteValue(v)}`
  })
  const joined = preds.join(';')
  if (!filter.value) return joined
  // the active filter's top-level OR chains keep their grouping: a
  // multi-level predicate is parenthesized beside it (the single-level
  // form stays the shipped `(active);kind==value`)
  return preds.length > 1 ? `(${filter.value});(${joined})` : `(${filter.value});${joined}`
}

async function fetchGroupRows(node: GroupNode, latest: boolean, append = false) {
  const leaf = node.leaf
  if (!leaf) return
  const key = node.key
  const mySeq = groupRowsSeq
  groupLoading.value = { ...groupLoading.value, [key]: true }
  if (groupFailed.value.has(key)) {
    const next = new Set(groupFailed.value)
    next.delete(key)
    groupFailed.value = next
  }
  try {
    const base = groupRows.value[key] ?? []
    const params: Record<string, string | number> = latest
      ? { limit: 1, order: 'created:desc' }
      : { limit: EXPAND_PAGE * 5, order: order.value }
    // the walk ("Show n more" past the loaded rows): the next page after
    // what the cache holds
    if (append && base.length) params.offset = base.length
    params.filter = leafFilter(leaf)
    if (showHidden.value) params.show = 'hidden'
    const env = await api<ListEnvelope<TestRunItem>>(
      `/api/v1/projects/${project.value}/testruns`,
      { params },
    )
    if (mySeq !== groupRowsSeq) return
    const data = env.data ?? []
    groupRows.value = { ...groupRows.value, [key]: append ? [...base, ...data] : data }
    // the walk ended short of the header's count: nothing more to reveal
    if (append && data.length === 0) groupExhausted.value = new Set(groupExhausted.value).add(key)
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

/** the no value head's link: narrow the list to the group's runs (one
 *  replace, like every filter refinement) */
function narrowToNoValue(node: GroupNode) {
  const key = groupKeys.value[node.depth]
  if (!key) return
  const pred = noValuePredicate(key)
  patchQuery({ filter: filter.value ? `(${filter.value});${pred}` : pred })
}

/** every press that opens a run (the table's rows, the grouped rows, the
 *  cards) opens the address the run's link carries (openspec
 *  fix-false-claims-rest, R6): `?show=hidden` for a hidden run, whose report
 *  is "not found" without it, and no query for any other, whatever the list's
 *  own `show` says */
function openRun(id: string) {
  const run = [items.value, ...Object.values(groupRows.value)].flat().find((r) => r.id === id)
  void router.push({
    name: 'testrun-report',
    params: { ...projectParams(project.value), testrunId: id },
    query: run?.hidden ? { show: 'hidden' } : undefined,
  })
}

function toggleGroup(node: GroupNode) {
  const key = node.key
  const next = new Set(expandedGroups.value)
  if (next.has(key)) {
    next.delete(key)
  } else {
    next.add(key)
    if (node.leaf) {
      // THE EXPAND BOUND (design 2): the first EXPAND_PAGE rows render
      groupShown.value = { ...groupShown.value, [key]: EXPAND_PAGE }
      // EVERY expand refetches (blocker #2: refreshes keep the group-row
      // cache, and a cached set may be arbitrarily old — never trusted as
      // fresh); a prefetched cache shows its rows at once while that
      // refetch lands in place
      void fetchGroupRows(node, false)
    }
  }
  expandedGroups.value = next
}

/** "Show n more" (design 2): reveal loaded rows first; when they run
 *  out, walk the next page, then reveal */
async function showMore(node: GroupNode) {
  const key = node.key
  if (!node.leaf || groupLoading.value[key]) return
  const shown = groupShown.value[key] ?? EXPAND_PAGE
  const loaded = (groupRows.value[key] ?? []).length
  if (shown >= loaded) await fetchGroupRows(node, false, true)
  const after = (groupRows.value[key] ?? []).length
  if (after > shown) groupShown.value = { ...groupShown.value, [key]: Math.min(shown + EXPAND_PAGE, after) }
}

/** THE PREFETCH (design 2): the header's 120 ms dwell or its focus
 *  starts the leaf's row fetch; one in flight at a time; the answer
 *  stays in the cache for the expand */
async function prefetchGroup(node: GroupNode) {
  const key = node.key
  if (!node.leaf || prefetchInFlight || key in groupRows.value || groupLoading.value[key]) return
  prefetchInFlight = true
  try {
    await fetchGroupRows(node, false)
  } finally {
    prefetchInFlight = false
  }
}

/** any group state reset when the grouping inputs change */
function resetGroupState() {
  groupRowsSeq++
  expandedGroups.value = new Set()
  groupRows.value = {}
  groupLoading.value = {}
  groupShown.value = {}
  groupExhausted.value = new Set()
  groupFailed.value = new Set()
}

// ── stability tags in the grouped rows (§4): the same smart tags as the
// main grid — counters chips always; the duration-deviation chip rides
// the median of every finished run LOADED in view (all cached groups'
// rows — a single 1-row group never judges alone, the title says so)
const groupedMedian = computed(() => windowMedianMs(Object.values(groupRows.value).flat()))

// --- live testruns table (add-ui-complete) -----------------------------------
const live = useLiveStore()
/** Auto pill: default ON — patches/refetches pause when the tab hides or
 *  the page's filter bar has focus (row churn under the cursor is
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

/** ── THE LIVE LIST (S5, DESIGN §8.5 row 2 — the runs list adopts
 *  the shared where-is-the-user decision): arrivals from a background
 *  refresh NEVER shift rows under the user. At the top of a
 *  newest-first order with the pointer clear they land (the row's
 *  flash); anywhere else they wait in the TorNewItemsPill until the
 *  user asks. The transport stays this view's own (the SSE store +
 *  mergeArrivals' page-one merge) — useLiveList owns only the
 *  land/hold verdict so the runs list, the defects registry, the
 *  cases list and the report cannot drift. */
const liveList = useLiveList<TestRunItem>({
  keyOf: (r) => r.id,
  newestFirst: () => /:desc$/.test(order.value),
})

/** Arrivals + grouping changes insert/remove rows — a refetch under the
 *  CURRENT RSQL is the only honest answer (non-matching testruns simply
 *  don't appear; no client-side guessing). Debounced 1.5s so a burst of
 *  starts costs one fetch. */
function scheduleRefetch() {
  if (!liveActive.value) return
  if (arrivalsTimer) return
  arrivalsTimer = setTimeout(() => {
    arrivalsTimer = null
    void mergeArrivals()
  }, 1500)
}

/** LIVE ARRIVALS (the opus fix round): the debounced refetch fetches
 *  PAGE ONE ONLY and merges by id — the walked 10k list stays put (no
 *  snap-back to page one, no 10-page re-walk per arrival). Rows the
 *  page already knows settle to the fresh snapshot in place; unseen
 *  rows are arrivals and land where the current order puts the top of
 *  the list (front under :desc, end under :asc — the manual refresh is
 *  the full truth-sync). A walk in flight owns the list: the merge
 *  re-arms and lands right after it. */
async function mergeArrivals() {
  if (refused.value) return // the same filter gets the same refusal
  if (groupBy.value) {
    void fetchTestruns() // grouped aggregates need the group plane
    return
  }
  // a full load in flight owns the list: a merge taking its sequence here
  // would drop its answer, a refusal included, and leave the rows of the
  // filter before on screen
  if (loading.value) {
    scheduleRefetch()
    return
  }
  if (!items.value.length) {
    void fetchTestruns() // nothing to merge into — the full load
    return
  }
  const mySeq = ++loadSeq
  const params: Record<string, string | number | undefined> = {
    limit: WALK_PAGE,
    order: order.value,
  }
  if (filter.value) params.filter = filter.value
  if (showHidden.value) params.show = 'hidden'
  try {
    const env = await api<ListEnvelope<TestRunItem>>(
      `/api/v1/projects/${project.value}/testruns`,
      { params },
    )
    if (mySeq !== loadSeq) return
    loadedProject.value = project.value
    const page = env.data ?? []
    // THE LIVE VERDICT (§8.5 rows 1–2): useLiveList classifies the page
    // against the rendered list — known ids settle in place (row 1:
    // counters tick, nothing moves); arrivals land ONLY at the top of a
    // newest-first order with the pointer clear, everything else waits
    // in the pill (row 2: never shift rows under the user)
    const verdict = liveList.classify(page, items.value)
    const at = new Map(items.value.map((r, i) => [r.id, i] as const))
    const next = items.value.slice()
    for (const row of verdict.updates) {
      const i = at.get(row.id)
      if (i !== undefined) next[i] = row
    }
    if (verdict.land.length)
      items.value = /:asc$/.test(order.value) ? [...next, ...verdict.land] : [...verdict.land, ...next]
    else items.value = next
    total.value = env.page?.total ?? next.length
    if (walkFailedAt.value)
      walkFailedAt.value = { loaded: items.value.length, total: total.value }
  } catch {
    /* the debounced next arrival (or the manual refresh) retries; the
       stale-note pattern only matters for full fetches */
  }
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

/** testrun.pinned / testrun.unpinned (add-pin-to-cli-and-ui, ruling
 *  4.3): the row's pinned state flips IN PLACE from the event's
 *  payload (the frame carries the run id and the boolean) — the badge
 *  appears or leaves, no refetch (the consumer's own grammar: a
 *  boolean field patch is the cheapest honest form). Grouped rows
 *  carry no badge (a group's pinned membership is not a statistic),
 *  so the grouped view takes no action at all. */
function onPinFlipped(testrunId: string, data: Record<string, unknown>) {
  if (!liveActive.value || groupBy.value) return
  const row = items.value.find((l) => l.id === testrunId)
  if (!row) return
  const pinned = typeof data.pinned === 'boolean' ? data.pinned : !row.pinned
  if (row.pinned === pinned) return
  row.pinned = pinned
  flashRun(testrunId)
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

/** the pill's click (§8.5 row 2): merge the drained rows where the
 *  current order puts them — newest-first prepends at the top, an asc
 *  order appends at the end — and let useLiveList scroll to the
 *  arrival anchor */
function onRevealPending() {
  const rows = liveList.reveal()
  const known = new Set(items.value.map((r) => r.id))
  const fresh = rows.filter((r) => !known.has(r.id))
  if (!fresh.length) return
  items.value = /:asc$/.test(order.value) ? [...items.value, ...fresh] : [...fresh, ...items.value]
}

function onVisibility() {
  docHidden.value = document.hidden
  if (!docHidden.value) {
    // returning to the tab: true up whatever happened while hidden —
    // page one merges into the walked list (the opus fix round: the
    // tab-return refetch must not throw the walked 10k away either)
    void mergeArrivals()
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
      else if (ev.event === 'testrun.pinned' || ev.event === 'testrun.unpinned') onPinFlipped(testrunId, ev.data)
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

const hasAny = computed(() => total.value > 0)
const filteredEmpty = computed(() => !loading.value && !error.value && !groupBy.value && items.value.length === 0)

// --- THE VIEW OPTIONS (overhaul-grouping task 3): card + table, persisted
// per user on the existing user-pref seam (the same plane the nav
// collapse and label badges ride). The card view is the run summary
// tile; the table stays today's grid.
type RunsView = 'table' | 'cards'
const { value: view, set: setView } = useUserPref<RunsView>('testruns_view', 'table')

// ── THE CARD GRID'S VIRTUAL WINDOW (add-web-scale): the fetch-all walk
// can leave 10k runs loaded — the grid mounts only the card ROWS inside
// the pane's viewport. perRow derives from the grid's own clientWidth
// (auto-fill minmax(280px,1fr) → floor((w+gap)/(280+gap))); rows of cards
// are the window's units, spacer divs pad above and below the <ul>.
const cardsEl = ref<HTMLElement | null>(null)
const CARDS_GAP = 12 // var(--tor-space-3) — the grid's gap
const cardsPerRow = ref(1)
const cardsVlist = useVirtualList({
  container: cardsEl,
  count: computed(() =>
    view.value === 'cards' && !groupBy.value ? Math.ceil(items.value.length / cardsPerRow.value) : 0,
  ),
  // the PITCH is card height + the 12px row gap (the opus fix round:
  // offsets built from offsetHeight alone drifted a gap per row —
  // ~30,000px of spacer short at 10k runs, 4 per row)
  estimate: 170 + CARDS_GAP, // a summary card's resting height + gap; measured rows replace it
  gap: CARDS_GAP,
  // 4 rows of overscan (~730px at the 182px pitch) — the 8-row default
  // holds ~1.5 screens of full card components beyond the fold on a
  // grid whose row unit is 4-5 TestRunCard mounts; 4 rows still buys
  // >5 frames of fling lookahead at the probe's 8k px/s
  overscan: 4,
})
// STALE-HEIGHT GUARD (opus minor): a non-tail change to the loaded list
// (a live merge prepending arrivals, a filter's replacement) reindexes
// rows under the height cache — reset it; the walk's tail appends and
// the refresh's whole-list swap keep indexes stable and keep the cache
let cardsPrev: TestRunItem[] = []
watch(items, (rows) => {
  const tail = isTailAppend(cardsPrev, rows, (r) => r.id)
  cardsPrev = rows
  if (!tail) cardsVlist.reset()
})
/** the card rows that actually mount: [start,end) grid rows of perRow cards */
const windowedCards = computed(() => {
  if (view.value !== 'cards' || groupBy.value) return []
  const per = cardsPerRow.value
  const from = cardsVlist.start.value * per
  const to = cardsVlist.end.value * per
  return items.value.slice(from, to).map((l, i) => ({ run: l, idx: from + i }))
})
/** re-derive cards-per-row on width changes (ResizeObserver on the grid) */
watch(cardsEl, (el) => {
  if (!el || typeof ResizeObserver === 'undefined') return
  const ro = new ResizeObserver(() => {
    const per = Math.max(1, Math.floor((el.clientWidth + CARDS_GAP) / (280 + CARDS_GAP)))
    if (per !== cardsPerRow.value) {
      cardsPerRow.value = per
      cardsVlist.reset()
    }
  })
  ro.observe(el)
  onBeforeUnmount(() => ro.disconnect())
})

// ── THE LIVE PROBES' SCROLL HOST (§8.5): the element that ACTUALLY
// scrolls the runs list owns the at-top/hover verdict. The per-pane
// law scrolls the SHELL MAIN, not the table (the table's .tscroll is
// horizontal-only), so the host is resolved by walking up from the
// mounted surface to the first vertically-scrollable ancestor; a
// short list scrolls nothing (null = at top, arrivals land)
const runTableEl = ref<{ scrollEl: HTMLElement | null } | null>(null)

/** the first ancestor (or the element itself) that scrolls VERTICALLY */
function verticalScrollHost(el: HTMLElement | null): HTMLElement | null {
  let node: HTMLElement | null = el
  while (node) {
    const oy = getComputedStyle(node).overflowY
    if ((oy === 'auto' || oy === 'scroll') && node.scrollHeight > node.clientHeight) return node
    node = node.parentElement
  }
  return null
}

function rebindLiveHost(): void {
  const surface =
    view.value === 'table' && !groupBy.value
      ? (runTableEl.value?.scrollEl ?? null)
      : (cardsEl.value ?? null)
  // a list still filling its pane resolves null — that IS the truth
  // (nothing to scroll = the reader is at the top); re-resolve as the
  // walk grows the list (the length watch below)
  liveList.container.value = verticalScrollHost(surface) ?? surface
}
watch(
  () =>
    view.value === 'table' && !groupBy.value
      ? (runTableEl.value?.scrollEl ?? null)
      : (cardsEl.value ?? null),
  () => rebindLiveHost(),
)
// rows landing change WHO scrolls (main gains overflow once the list
// outgrows the pane) — the host follows the loaded length
watch(() => items.value.length, () => rebindLiveHost())

// --- THE HONEST COUNT LINE (overhaul-grouping task 2 + 4; the anatomy's
// count prop, design 5): counts RUNS, never groups-as-runs; the total
// first ("7 test runs", "7 matching test runs"), then the facts through
// the header's meta (TorMetaLine: a separator only between two present
// facts). Under latest-per-group the count and the last-run recency
// describe the SELECTED runs only (spec ui-shell: latest-per-group
// drives the statistics).
const count = computed(() => {
  if (groupBy.value && groups.value) {
    const match = filter.value ? 'matching ' : ''
    if (latestPerGroup.value) {
      // every leaf shows its newest run: the selected runs, one per
      // group; past the top-N window the scope narrows to the groups shown
      return groups.value.length >= total.value
        ? { n: groups.value.length, noun: `${match}test run` }
        : { n: total.value, noun: `${match}group` }
    }
    // ANY grouping counts RUNS, never groups as runs (the second fix
    // round's P1-B): the envelope's total is the GROUP count under a
    // group_by (the top-N window's denominator), so the multi-key form
    // used to read it as test runs ("4 test runs" over sixteen runs in
    // four groups); the runs are the shown groups' own sums, the single-
    // key form's rule since task 2
    const runsSum = groups.value.reduce((n, g) => n + g.testruns, 0)
    return { n: runsSum, noun: `${match}test run` }
  }
  return { n: total.value, noun: filter.value ? 'matching test run' : 'test run' }
})

/** THE COUNT WAITS FOR THE FIRST LOAD (the opus UI review's P1-5): the
 *  count always fed `total`, so the header claimed "0 test runs" while
 *  the first fetch was still in flight (a regression the anatomy
 *  introduced: the hand count line read nothing until the list landed).
 *  No count until the first load resolves: the skeleton's and the
 *  error state's header carry none; "0 test runs" is the EMPTY state's
 *  sentence alone. A refresh over a loaded list keeps its count. */
const countPending = computed(() => blank.value && (loading.value || !!error.value))
const headerCount = computed(() => (countPending.value ? undefined : count.value))
/** while that load runs the count line's place is held by a block, and a
 *  failed one holds it empty (openspec fix-loading-states, R2) */
const counting = computed(() => countPending.value && loading.value)
const unread = computed(() => countPending.value && !loading.value)

/** the facts after the count: the walk's honesty (add-web-scale: while
 *  the fetch-all walk still pulls pages, the line says so; a walk that
 *  ended SHORT keeps the partial count visible, the opus fix round),
 *  the grouping scope, the latest-per-group recency */
const meta = computed<MetaLineItem[]>(() => {
  const out: MetaLineItem[] = []
  if (!groupBy.value || !groups.value) {
    if (walking.value && items.value.length < total.value)
      out.push(`loading ${items.value.length.toLocaleString()} of ${total.value.toLocaleString()}`)
    else if (walkFailedAt.value) {
      out.push(`loaded ${walkFailedAt.value.loaded.toLocaleString()} of ${walkFailedAt.value.total.toLocaleString()}`)
      out.push('load interrupted')
    }
    return out
  }
  const rendered = groups.value.length
  const allShown = rendered >= total.value
  // the latest-per-group facts (the toggle is offered at every level
  // count since improve-dashboards: it applies at the leaf)
  if (latestPerGroup.value) {
    if (allShown) out.push('latest per group')
    else out.push(`latest run of the top ${rendered.toLocaleString()}`)
    const last = globalLastStart.value
    if (last) out.push(`last run ${relTime(last)}`)
    return out
  }
  out.push(
    allShown
      ? `in ${total.value.toLocaleString()} ${total.value === 1 ? 'group' : 'groups'}`
      : `in the top ${rendered.toLocaleString()} of ${total.value.toLocaleString()} groups`,
  )
  return out
})

/** the newest START among the groups' loaded newest rows — the
 *  latest-per-group global recency (task 4's "including when the last
 *  run was"); undefined until the first group row lands */
const globalLastStart = computed(() => {
  let best = 0
  for (const rows of Object.values(groupRows.value)) {
    const t = rows[0]?.startedAt ?? 0
    if (t > best) best = t
  }
  return best || undefined
})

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
  // copyText (L3's one helper): the insecure-context fallback lives
  // there — the slab stays selectable either way
  const ok = await copyText(uploadCommand.value)
  if (ok) {
    uploadCopied.value = true
    setTimeout(() => (uploadCopied.value = false), 2000)
  }
}
/** the honest login note (the command adapts to the server it names):
 *  a server that is not auth=none rejects the bare command, so one
 *  line names the step. 'anonymous' is auth=none; 'loading' is the
 *  brief pre-probe window the app shell resolves before views bind. */
const needsLogin = computed(() => auth.status !== 'anonymous' && auth.status !== 'loading')

// the compact ⋯ menu (R5 §2.4): the toolbar's secondary actions —
// Show hidden, the view (cards/table), Latest per group (grouping
// only), CSV. Toggles carry their live state as the check glyph; CSV
// keeps its disabled law.
const toolbarMore = computed<TorToolbarMoreItem[]>(() => [
  {
    key: 'view',
    label: view.value === 'cards' ? 'Table view' : 'Card view',
    icon: view.value === 'cards' ? 'rows' : 'grid',
    title: 'Switch between the table grid and the run summary cards',
    testid: 'more-view',
    action: () => setView(view.value === 'cards' ? 'table' : 'cards'),
  },
  {
    // the copy ruling (design 5): "Show hidden", sentence case, ONE toggle
    // shape; the state rides `on` (the check glyph), never the label
    key: 'show-hidden',
    label: 'Show hidden',
    icon: 'eye',
    on: showHidden.value,
    title:
      'Hidden runs stay out of every list and statistic; maintainers can list them here to unhide or inspect (the server role-gates the view)',
    testid: 'more-show-hidden',
    action: () => setShowHidden(!showHidden.value),
  },
  ...(groupBy.value
    ? [
        {
          key: 'latest-per-group',
          label: 'Latest per group',
          // fix-defect-icon-system §2b.2: grouping reads `rows`, never
          // the Test cases entity glyph `layers`
          icon: 'rows',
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
    disabled: exporting.value || refused.value || (!hasAny.value && !groupBy.value),
    testid: 'more-csv',
    action: () => void exportCsv(),
  },
])

onBeforeUnmount(() => loadSeq++)
</script>

<template>
  <section class="testruns">
    <!-- THE LIST MASTER's header (design 1 and 4): TorPageHeader owns the
         title, the count line (the count through `count`, its facts
         through `meta`: L34) and the spacing under it; the toolbar is
         the `actions` slot (the primary controls first, the one
         TorToolbarMore at compact: L33). Below 1024 the title and the
         actions share one row, the count under both (`one-row`,
         simplify-phone-lists R1). -->
    <TorPageHeader
      title="Test runs"
      :count="headerCount"
      :counting="counting"
      :unread="unread"
      :meta="meta"
      one-row
    >
      <template #actions>
        <!-- Toolbar clusters (DESIGN.md control tokens): one height/radius/
             padding for every control; thin dividers between the clusters
             [live/refresh | grouping | view/export]. -->
        <div class="cluster">
          <button
            class="live-pill tor-hit"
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
            <!-- THE ONE LIVE DOT (S5, §8.5): the SSE connection's state —
                 spring pulse = live, muted = retrying; the pill's own
                 word carries the Auto toggle (the user's pause), the dot
                 never duplicates it -->
            <TorLiveDot
              :state="live.conn"
              testid="runs-live-dot"
            />
            Auto
          </button>
          <button
            class="refresh tor-hit"
            type="button"
            title="Refresh now (always available, even with Auto off)"
            data-testid="manual-refresh"
            @click="fetchTestruns(true)"
          >
            <TorIcon
              name="refresh"
              :size="14"
            />
            <span class="tor-sr">Refresh test runs</span>
          </button>
          <!-- the hidden-runs toggle (design 5): "Show hidden", sentence
               case, one aria-pressed shape; the state is the button's -->
          <button
            v-if="!compact"
            class="live-pill tor-hit"
            :class="{ on: showHidden }"
            type="button"
            :aria-pressed="showHidden"
            title="Hidden runs stay out of every list and statistic; maintainers can list them here to unhide or inspect (the server role-gates the view)"
            data-testid="show-hidden"
            @click="setShowHidden(!showHidden)"
          >
            Show hidden
          </button>
          <span
            v-if="!compact"
            class="cluster-sep"
            aria-hidden="true"
          />
        </div>
        <!-- THE LATEST-PER-GROUP toggle (overhaul-grouping task 4): the
             grouping itself moved to the filter bar's quick slot
             (improve-dashboards design 1: the level chips, as on the
             board); the toggle is offered at every level count and
             applies at the leaf -->
        <div
          v-if="groupBy && !compact"
          class="cluster"
        >
          <button
            class="live-pill tor-hit"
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
          v-if="groupBy && !compact"
          class="cluster-sep"
          aria-hidden="true"
        />
        <div class="cluster">
          <!-- THE VIEW TOGGLE (task 3): table (the default) or cards (the
               run summary tiles), persisted per user. From 1024 up the
               toggle rides; below it the body is the two-line rows
               whatever the choice (R-U6) -->
          <div
            v-if="!groupBy && !compact"
            class="viewtoggle"
            role="group"
            aria-label="Test runs view"
            data-testid="runs-view-toggle"
          >
            <button
              type="button"
              class="vt-btn tor-hit"
              :class="{ on: view === 'table' }"
              :aria-pressed="view === 'table'"
              title="Table view"
              data-testid="runs-view-table"
              @click="setView('table')"
            >
              <TorIcon
                name="rows"
                :size="16"
              />
              <span class="tor-sr">Table view</span>
            </button>
            <button
              type="button"
              class="vt-btn tor-hit"
              :class="{ on: view === 'cards' }"
              :aria-pressed="view === 'cards'"
              title="Card view"
              data-testid="runs-view-cards"
              @click="setView('cards')"
            >
              <TorIcon
                name="grid"
                :size="16"
              />
              <span class="tor-sr">Card view</span>
            </button>
          </div>
          <button
            v-if="!compact"
            class="csv tor-hit"
            type="button"
            data-testid="export-csv"
            :disabled="exporting || refused || (!hasAny && !groupBy)"
            @click="exportCsv"
          >
            <TorIcon
              name="download"
              :size="14"
            />
            <span>CSV</span>
          </button>
          <!-- compact (R5 §2.4): the secondary actions collapse behind
               the ⋯ More — the shell's grammar; Auto + refresh (the live
               state, §2.5) and the grouping select stay inline. The ONE
               TorToolbarMore of this header (L33) -->
          <TorToolbarMore
            v-if="compact"
            label="Test runs toolbar, more actions"
            testid="testruns-toolbar-more"
            :items="toolbarMore"
          />
        </div>
      </template>
    </TorPageHeader>

    <!-- the filter is the page's own (add-ui-page-anatomy D1, the List
         archetype, design 1): the first row under the header, the one
         TorFilter in the bar's search slot (L29), bound to ?filter= and
         ?saved= through the view's patchQuery (onQuickPatch coalesces a
         filter edit and a saved-annotation edit into one navigation);
         the quick chips are the bar's second row (its quick slot: the
         List order search, quick, status) -->
    <TorFilterBar label="Test runs filters">
      <template #search>
        <TorFilter
          ref="filterField"
          :filter="filter"
          :saved="savedId"
          context="testruns"
          @update:filter="(v) => onQuickPatch({ filter: v })"
          @update:saved="(v) => onQuickPatch({ saved: v })"
        />
      </template>
      <template #quick>
        <!-- THE QUICK ROW'S PARTS, one set, ordered by the tier (the order
             is the DOM's, so Tab follows what the eye reads):
             from 1024 up the quick favorite chips, the hairline, the
             grouping; below it Sort, the grouping, the hairline, the chips
             (simplify-phone-lists R2). From 1024 up the wrapper is no box
             (display: contents) and the parts are the bar's own items;
             below it the wrapper is the one scrolling line. The parts are
             keyed, so a change of tier moves them and remounts none -->
        <div
          ref="quickRowEl"
          class="quick-row"
          :data-scroll="quickFade"
          data-testid="list-quick-row"
        >
          <template
            v-for="part in quickParts"
            :key="part"
          >
            <!-- Sort stands wherever the list can be ordered: with rows,
                 while it loads, empty and refused; a grouped list is
                 ordered by its levels, so it leaves then (R3) -->
            <RunSortMenu
              v-if="part === 'sort'"
              :order="order"
              @update:order="setOrder"
            />
            <!-- quick favorite chips OUTSIDE the input (design §4.1): they
                 replace the SavedFiltersMenu slot: one click from the
                 table -->
            <TorFilterQuickChips
              v-else-if="part === 'chips'"
              context="testruns"
              :filter="filter"
              :saved="savedId"
              @update:filter="(v) => onQuickPatch({ filter: v })"
              @update:saved="(v) => onQuickPatch({ saved: v })"
            />
            <!-- the hairline between the chips and the grouping -->
            <span
              v-else-if="part === 'sep'"
              class="quick-sep"
              aria-hidden="true"
            />
            <!-- THE GROUPING (improve-dashboards design 1; the web-ui-shell
                 delta): the level chips in the quick slot — the same
                 TorGroupLevels the board's filter bar carries -->
            <TorGroupLevels
              v-else
              :model-value="groupBy"
              context="testruns"
              :project="project"
              testid="group-by"
              :compact="compact"
              @update:model-value="setGroupBy"
            />
          </template>
        </div>
      </template>
    </TorFilterBar>

    <!-- ux-overhaul blocker #2: a failed refresh KEEPS the loaded
         table/groups; the stale note rides above them (TorErrorState only
         when NOTHING is loaded) -->
    <RefreshStaleNote
      v-if="errorCopy && !blank"
      subject="the test run list"
      :reason="staleReason"
      @retry="fetchTestruns(true)"
    />
    <TorSkeleton v-if="loading && blank" />
    <TorErrorState
      v-else-if="errorCopy && blank"
      :message="errorCopy.message"
      :guidance="errorCopy.guidance"
      :correlation-id="errorCopy.correlationId"
      @retry="fetchTestruns(true)"
    >
      <template
        v-if="refused"
        #actions
      >
        <button
          class="tor-btn ghost tor-hit"
          type="button"
          @click="editFilter"
        >
          Edit filter
        </button>
        <button
          class="tor-btn ghost tor-hit"
          type="button"
          @click="clearFilter"
        >
          Clear filter
        </button>
      </template>
    </TorErrorState>
    <TorEmptyState
      v-else-if="filteredEmpty"
      :title="filter ? 'No test runs match this filter' : 'No test runs yet'"
      :hint="filter ? 'Loosen the filter or clear it to see everything.' : 'Upload results for this project and test runs appear here.'"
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
          :href="docsHref('sendResultsCli')"
          target="_blank"
          rel="noopener noreferrer"
        >See the upload guide</a>
      </div>
    </TorEmptyState>
    <!-- THE GROUPED GRID (overhaul-grouping task 2): the group summary
         ON the row columns, labeled columns, fixed badge slots, sums
         that reconcile (groupRatePct) — TestRunGroupedList owns the
         table; this view owns the fetching -->
    <TestRunGroupedList
      v-else-if="groups"
      :project="project"
      :tree="tree"
      :levels="groupKeys"
      :latest="latestPerGroup"
      :expanded="expandedGroups"
      :rows="groupRows"
      :shown="groupShown"
      :loading="groupLoading"
      :failed="groupFailed"
      :exhausted="groupExhausted"
      :median-window="groupedMedian ?? undefined"
      :total="total"
      @toggle="toggleGroup"
      @narrow="narrowToNoValue"
      @retry="(node: GroupNode) => fetchGroupRows(node, latestPerGroup && !expandedGroups.has(node.key))"
      @more="showMore"
      @prefetch="prefetchGroup"
      @open="openRun"
    />
    <!-- THE CARD VIEW (task 3): the run summary tiles — the persisted
         per-user presentation choice; the table stays the default.
         THE VIRTUAL WINDOW (add-web-scale): only the card ROWS inside
         the viewport mount (spacer divs pad the rest) — the fetch-all
         walk's 10k runs browse at O(viewport) DOM cost; the cards'
         Load-more button is dead like the table's -->
    <template v-else-if="view === 'cards'">
      <div
        ref="cardsEl"
        data-testid="runs-cards-window"
        :data-vstart="cardsVlist.start.value"
        :data-vend="cardsVlist.end.value"
      >
        <!-- THE NEW-ITEMS PILL (§8.5 row 2): sticky at the scroller's top —
             arrivals wait here while the reader is anywhere but the top
             of a newest-first order; Show merges + scrolls to them -->
        <TorNewItemsPill
          :count="liveList.pendingCount.value"
          noun="test runs"
          noun-singular="test run"
          testid="runs-new-items"
          @reveal="onRevealPending"
        />
        <div
          v-if="cardsVlist.padTop.value > 0"
          :style="{ height: `${cardsVlist.padTop.value}px` }"
          aria-hidden="true"
        />
        <ul
          class="runcards"
          data-testid="runs-cards"
        >
          <li
            v-for="c in windowedCards"
            :key="c.run.id"
            :ref="(el) => cardsVlist.measure(Math.floor(c.idx / cardsPerRow), el as HTMLElement | null)"
          >
            <TestRunCard
              :testrun="c.run"
              @open="openRun"
            />
          </li>
        </ul>
        <div
          v-if="cardsVlist.padBottom.value > 0"
          :style="{ height: `${cardsVlist.padBottom.value}px` }"
          aria-hidden="true"
        />
        <p
          v-if="walking && items.length < total"
          class="cards-walk tor-nums"
          aria-busy="true"
        >
          loading {{ items.length.toLocaleString() }} of {{ total.toLocaleString() }} runs…
        </p>
      </div>
    </template>
    <TestRunTable
      v-else
      ref="runTableEl"
      :project="project"
      :items="items"
      :order="order"
      :total="total"
      :walking="walking"
      :flash-seq="flashSeq"
      :pending-count="liveList.pendingCount.value"
      @update:order="setOrder"
      @reveal="onRevealPending"
      @open="openRun"
    />
  </section>
</template>

<style scoped>
.testruns {
  display: flex;
  flex-direction: column;
  /* the page's one rhythm: the header's spacing under it is the page's
   * gap (TorPageHeader's chapter: a page that stacks its rows with a
   * gap sets none between the header and the row under it), so the
   * primitive's margin is zeroed here and the gap is the one space */
  gap: var(--tor-space-4);
}
.testruns > .tor-page-header {
  margin-block-end: 0;
}
/* THE QUICK ROW always renders (improve-dashboards design 1): the
   grouping's level chips are its tenant beside the quick favorite chips.
   An empty chips root (no chip for this project and viewer) takes no
   room, and the hairline that would dangle beside the grouping hides
   with it — the row itself never does. (The old rule hid the whole row
   on an empty root; the grouping moved in.) */
.testruns > .tor-filter-bar > :deep(.tor-filter-bar-quick > .quick-row:has(> .tqc:empty)) > .quick-sep {
  display: none;
}
/* from 1024 up the wrapper is no box: its parts are the bar's own items */
.quick-row {
  display: contents;
}
/* BELOW 1024 ONE LINE (simplify-phone-lists R2): Sort, Group by and the
   quick filters scroll sideways together, the registry's strip grammar
   (the hidden scrollbar, the contained overscroll, the fades keyed on the
   live position). The padding, given back by the margin, is the room the
   focus rings draw in: a scroller clips what leaves its box */
@media (max-width: 1023px) {
  .quick-row {
    display: flex;
    flex: 1 1 auto;
    flex-wrap: nowrap;
    align-items: center;
    gap: var(--tor-space-2);
    min-width: 0;
    margin: calc(var(--tor-space-1) * -1);
    padding: var(--tor-space-1);
    overflow-x: auto;
    overscroll-behavior-x: contain;
    scrollbar-width: none;
    scroll-padding-inline: var(--tor-space-6);
  }
  .quick-row > * {
    flex: none;
  }
  .quick-row > .tqc {
    flex-wrap: nowrap;
  }
  .quick-row > .tqc:empty {
    display: none;
  }
  .quick-row[data-scroll='start'] {
    mask-image: linear-gradient(to left, transparent, black var(--tor-space-6));
  }
  .quick-row[data-scroll='end'] {
    mask-image: linear-gradient(to right, transparent, black var(--tor-space-6));
  }
  .quick-row[data-scroll='middle'] {
    mask-image: linear-gradient(
      to right,
      transparent,
      black var(--tor-space-6),
      black calc(100% - var(--tor-space-6)),
      transparent
    );
  }
}
/* the saved chips keep their 28px look; on a touch screen each takes a
   44px band, inside the row the grouping already holds at 44 */
@media (pointer: coarse) and (max-width: 1023px) {
  .quick-row :deep(.tqc-chip) {
    position: relative;
  }
  .quick-row :deep(.tqc-chip)::before {
    content: '';
    position: absolute;
    inset: calc(50% - 22px) 0;
  }
}

/* ── THE CARD VIEW (overhaul-grouping task 3): the run summary tiles —
 * auto-fill on a 280px floor (the projects landing's grid rhythm); the
 * virtual window's spacer divs pad the unloaded rows (add-web-scale)
 * and the walk note replaces the dead Load-more row */
.runcards {
  list-style: none;
  margin: 0;
  padding: 0;
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: var(--tor-space-3);
}
.cards-walk {
  margin: 0;
  padding: var(--tor-space-3);
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  text-align: center;
}

/* the view toggle: the projects landing's segmented-control vocabulary
 * (rows/grid glyphs, one aria-pressed ON state, quiet accent tint) */
.viewtoggle {
  display: inline-flex;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  overflow: hidden;
  background: var(--color-bg-primary);
}
.vt-btn {
  display: inline-flex;
  align-items: center;
  padding: 5px 9px;
  border: 0;
  background: none;
  color: var(--color-text-secondary);
  cursor: pointer;
}
.vt-btn + .vt-btn {
  border-left: 1px solid var(--color-border-subtle);
}
.vt-btn:hover {
  background: var(--color-row-bg-hover);
  color: var(--color-text-primary);
}
.vt-btn.on {
  background: var(--color-accent-bg-subtle);
  color: var(--color-nav-item-text-active);
}/* Control clusters: thin dividers separate [live/refresh | saved/grouping |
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
  color: var(--color-text-secondary);
}
.live-pill:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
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
/* THE FLOOR (unify-defects-runs-anatomy, zone R: P13; the 44px touch floor
 * is a law for every control): the hit pseudo is as wide as the control, and
 * the refresh is a 32px square; on a coarse pointer it stands 44 wide */
@media (pointer: coarse) {
  .refresh {
    min-width: 44px;
  }
}
.refresh:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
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
/* THE GROUPING in the quick slot (improve-dashboards design 1): the
   hairline between the quick favorite chips and the level chips — the
   board's filter bar's own separator grammar */
.quick-sep {
  flex: none;
  width: 1px;
  height: 16px;
  background: var(--color-border-subtle);
}
/* fix-touch-floors, lot 3 */
@media (pointer: coarse) {
  /* the table and cards switch: its frame cut the bands, and each icon
   * stands 44 wide */
  .viewtoggle {
    overflow: visible;
  }
  .vt-btn {
    min-width: 44px;
    justify-content: center;
  }
  .vt-btn:first-child {
    border-radius: var(--tor-radius-control) 0 0 var(--tor-radius-control);
  }
  .vt-btn:last-child {
    border-radius: 0 var(--tor-radius-control) var(--tor-radius-control) 0;
  }
}
</style>

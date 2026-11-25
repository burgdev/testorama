<script setup lang="ts">
/**
 * Cases (fix-case-view task 3, REBASED by fix-case-view-parity): the
 * RUN EXPERIENCE'S SHELL, not a cousin — the owner's verdict, verbatim
 * (2026-11-21): "Should have same style as test run view. Overview
 * when nothing is selected, exact the same splitter (use component or
 * at least same css). Tests only on the left (more or less exact the
 * same). Also filters and stuff (maybe different ones?)"
 *
 * The shell laws (openspec fix-case-view-parity):
 *  - THE SPLIT: the report's width model VERBATIM (px bounds
 *    240..560 with a DETAIL_MIN-aware max, ±32px keys, per-user
 *    localStorage, release-persist, reset-forgets) on the shared
 *    TorSplitDivider; the grid columns are the report's own expression.
 *  - OVERVIEW WHEN NOTHING SELECTED: the right pane is NEVER blank —
 *    CaseOverview wears RunOverviewView's card language; the
 *    Overview button (the report's headrow verb) clears the
 *    selection at wide, opens the overview sheet below wide.
 *  - TESTS ON THE LEFT: the case rows wear the report tree's leaf
 *    anatomy (TreeItemIcon + TorStatusLetter, the two-line name/mono
 *    subtitle, .tor-row-on selection with the status accent, markers
 *    for flaky/muted/stale — never color alone).
 *  - FILTERS: the report's cluster patterns — TorFilter (the same
 *    bar), the quick row with the touch-scroll law, the status row
 *    in the shared rp-sbtn/rp-badge family — with CASE fields
 *    (current_status, flaky, muted over the RSQL grammar).
 *
 * Narrow (<1024): the list owns the viewport (the report's narrow
 * posture); a selection NAVIGATES to the standalone case route (the
 * mobile pattern), the Overview button opens the sheet.
 */
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api, storedKey } from '@/api/client'
import type { CaseItem, Counts, ListEnvelope } from '@/api/types'
import { relTime } from '@/lib/format'
import { useSpaceNav } from '@/lib/spaceNav'
import { errorText } from '@/lib/errorText'
import { flakyShare, healthRank } from '@/lib/caseHealth'
import { useViewport } from '@/lib/viewport'
import { useVirtualList, isTailAppend } from '@/lib/virtualList'
import { useScrollFades } from '@/composables/useScrollFades'
import { useSplitWidth } from '@/composables/useSplitWidth'
import { PreactIsland } from '@/lib/preactIsland'
import { SvgIcon, TreeItemIcon, allureIcons } from '@allurereport/web-components/core'
import TorStatusLetter from '@/components/ui/TorStatusLetter.vue'
import RefreshStaleNote from '@/components/RefreshStaleNote.vue'
import TorSkeleton from '@/components/ui/TorSkeleton.vue'
import TorFilter from '@/components/filter/TorFilter.vue'
import TorFilterQuickChips from '@/components/filter/TorFilterQuickChips.vue'
import TorErrorState from '@/components/ui/TorErrorState.vue'
import TorEmptyState from '@/components/ui/TorEmptyState.vue'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorSheet from '@/components/ui/TorSheet.vue'
import TorSplitDivider from '@/components/ui/TorSplitDivider.vue'
import CaseOverview from '@/components/case/CaseOverview.vue'
import TorStatusCount from '@/components/ui/TorStatusCount.vue'
import TorStatusCounts from '@/components/ui/TorStatusCounts.vue'
import CaseDetailView from '@/views/CaseDetailView.vue'
import TorToolbarMore, { type TorToolbarMoreItem } from '@/components/ui/TorToolbarMore.vue'
import TorPopover from '@/components/ui/TorPopover.vue'
import TorLiveDot from '@/components/ui/TorLiveDot.vue'
import TorNewItemsPill from '@/components/ui/TorNewItemsPill.vue'
import TorFullscreen from '@/components/ui/TorFullscreen.vue'
import { useOverlayRoute } from '@/composables/useOverlayRoute'
import { useLiveList } from '@/composables/useLiveList'
import { useLiveStore } from '@/stores/live'

const route = useRoute()
const router = useRouter()
const { projectParams } = useSpaceNav()

const { compact, wide } = useViewport()

// ── URL state ────────────────────────────────────────────────────────────

const project = computed(() => (route.params.project as string) ?? '')
const filter = computed(() => (route.query.filter as string) ?? '')
const order = computed(() => (route.query.order as string) ?? 'last_seen:desc')
const selectedCase = computed(() => (route.query.case as string) ?? '')
const showHidden = computed(() => (route.query.show as string) === 'hidden')
const tree = computed(() => (route.query.view as string) === 'tree')

function patchQuery(patch: Record<string, string | undefined>) {
  const q: Record<string, string> = {}
  for (const [k, v] of Object.entries({ ...route.query, ...patch })) {
    if (v !== undefined && v !== '') q[k] = String(v)
  }
  router.replace({ query: q })
}

function setShowHidden(v: boolean) {
  patchQuery({ show: v ? 'hidden' : undefined })
}
function setTree(v: boolean) {
  patchQuery({ view: v ? 'tree' : undefined })
}

/** select a case in the split (wide) or navigate (narrow: the standalone
 *  case route owns the whole viewport — the mobile pattern) */
function openCase(id: string) {
  overviewOpen.value = false
  if (wide.value) patchQuery({ case: id })
  else router.push({ name: 'case-detail', params: { ...projectParams(project.value), caseId: id } })
}

/** the headrow's Overview verb (the report's law): wide clears the
 *  selection (the pane IS the overview), narrow opens the sheet */
function onOverviewButton() {
  if (!wide.value) {
    overviewOpen.value = true
    return
  }
  patchQuery({ case: undefined })
}

// ── the split: the report's width model, VERBATIM ────────────────────────
// (fix-case-view-parity P0-3 + the sonnet review's A3): the SHARED
// useSplitWidth composable — the same law the report and the defects
// registry wear (240..560 px bounds with the 280 detail floor, ±32px
// keys, per-user localStorage, release-persist, reset-forgets) with a
// PANE-TRUE width source (the split element's clientWidth at mount +
// a ResizeObserver, the window event only as the no-observer
// fallback): beside the app shell's sidebar rail window.innerWidth
// overcounts forever and the ≥280 detail bound could breach.
const splitEl = ref<HTMLElement | null>(null)
const {
  width: listWidth,
  splitMax,
  min: SPLIT_MIN,
  onResize: onSplitResize,
  onKeyStep: onSplitKeyStep,
  onBound: onSplitBound,
  persist: persistSplit,
  reset: resetSplit,
} = useSplitWidth('tor.case.listWidth', splitEl)

/** the grid: LEFT pane | the separator track | the detail (fills) —
 *  the report's rpColumns expression; the ≤1023px media query
 *  overrides the whole template (single column, divider hidden) */
const caseColumns = computed(() =>
  wide.value
    ? `${listWidth.value}px var(--tor-split-track) minmax(0, 1fr)`
    : 'minmax(0, 1fr)',
)

// ── the list data: THE FETCH-ALL WALK (openspec add-web-scale) ───────────
// The owner's 2026-11-22 ask: "Is it not possible to load it virtual,
// maybe even all?" — the fully-expanded 10k tree proved the data
// envelope, so the flat list loads the WHOLE match set at open: page
// one paints, the walk appends the rest following the server's keyset
// cursor (rows land as you scroll — scroll-loading DURING the walk),
// and the Load-more button is dead. The scrollbar is the interface.

const cases = ref<CaseItem[]>([])
const total = ref(0)
const loading = ref(false)
/** the append walk is still pulling pages (the meta line's honesty window) */
const walking = ref(false)
const error = ref<ReturnType<typeof errorText> | null>(null)
const staleDays = ref(30)
let seq = 0
let loadedProject = ''

/** the walk's page size: the server's MaxLimit — 10k cases = 10 pages */
const WALK_PAGE = 1000

/** the keyset cursor from the envelope's links.next (deep-paging safe) */
function cursorOf(env: ListEnvelope<CaseItem>): string | undefined {
  const next = env.links?.next
  if (!next) return undefined
  try {
    return (
      new URLSearchParams(new URL(next, window.location.origin).search).get('after') ??
      undefined
    )
  } catch {
    return undefined
  }
}

async function fetchCases() {
  const mySeq = ++seq
  loading.value = true
  walking.value = false
  error.value = null
  // a full load replaces the list the pill's held rows belong to —
  // input changes and manual loads invalidate them by construction
  liveList.clear()
  const params: Record<string, string | number | undefined> = {
    limit: WALK_PAGE,
    order: order.value,
  }
  if (effectiveFilter.value) params.filter = effectiveFilter.value
  if (showHidden.value) params.show = 'hidden'
  try {
    let env = await api<ListEnvelope<CaseItem>>(`/api/v1/projects/${project.value}/testcases`, {
      params,
    })
    if (mySeq !== seq) return
    loadedProject = project.value
    cases.value = env.data ?? []
    total.value = env.page?.total ?? cases.value.length
    staleDays.value =
      (env.page as { stale_after_days?: number } | undefined)?.stale_after_days ?? 30
    // THE WALK: keep pulling until the whole match set is loaded. Any
    // input change bumps seq and the walk dies mid-flight (its next
    // page lands into the guard and returns); an empty page or a dead
    // cursor must never spin the loop.
    walking.value = true
    let after = cursorOf(env)
    while (after && mySeq === seq && cases.value.length < total.value) {
      params.after = after
      env = await api<ListEnvelope<CaseItem>>(`/api/v1/projects/${project.value}/testcases`, {
        params,
      })
      if (mySeq !== seq) return
      if (!env.data?.length) break
      cases.value = cases.value.concat(env.data)
      total.value = env.page?.total ?? cases.value.length
      after = cursorOf(env)
    }
  } catch (err) {
    if (mySeq !== seq) return
    // a failed walk keeps every page already landed (the stale-note
    // pattern); a walk another project owns is dropped
    if (loadedProject !== project.value) {
      cases.value = []
      total.value = 0
    }
    error.value = errorText(err)
  } finally {
    if (mySeq === seq) {
      loading.value = false
      walking.value = false
    }
  }
}

/** the raw loaded rows (the walk's progress denominator) */
const rawRows = computed(() => cases.value)

const healthSorted = computed(() => {
  if (route.query.order) return cases.value
  return [...cases.value].sort(
    (a, b) => healthRank(a) - healthRank(b) || (b.lastSeen ?? 0) - (a.lastSeen ?? 0),
  )
})

const hasMore = computed(() => rawRows.value.length < total.value)

/** ── THE LIVE LIST (S5, DESIGN §8.5 row 2): declared BEFORE the fetch
 *  chain — fetchCases clears it (the walk is the truth-sync). The
 *  DEFAULT view is the HEALTH sort (not time-ordered): arrivals would
 *  land mid-list — held, always. An explicit time order lands them
 *  only at the top of a newest-first one. */
const liveList = useLiveList<CaseItem>({
  keyOf: (r) => r.id,
  newestFirst: () => !!route.query.order && /:desc$/.test(order.value),
})

// ── the hierarchy view (full-name path tree over the loaded window) ─────

interface HierarchyNode {
  name: string
  path: string
  children: Map<string, HierarchyNode>
  /** every case whose fullName ends at this node (a LIST: parameterized
   *  cases share fullName — one slot would drop them) */
  leaves: CaseItem[]
}

const foldedGroups = ref<Set<string>>(new Set())
// a fold toggle REINDEXES the tree's rendered rows — the window's
// measured heights die with the old indexes (the vlist's reset)
watch([tree, foldedGroups], () => vReset())
function toggleFold(path: string) {
  const next = new Set(foldedGroups.value)
  if (next.has(path)) next.delete(path)
  else next.add(path)
  foldedGroups.value = next
}

const hierarchy = computed<HierarchyNode[]>(() => {
  const root: HierarchyNode = { name: '', path: '', children: new Map(), leaves: [] }
  for (const c of healthSorted.value) {
    // P1-7 (the opus UX review): the hierarchy comes from the PACKAGE
    // PATH — the structured fullName beyond the display label — NEVER
    // from the label's own dots (a name like "v1.2 renders ok", or a
    // fullName that IS the label, must not grow bogus groups); with no
    // structured path the case rides as ONE segment and every leaf
    // keeps flat mode's label source (caseLabel — see leafRows)
    const path =
      c.fullName && c.fullName.includes('.') && c.fullName !== caseLabel(c) ? c.fullName : ''
    const segs = path ? path.split('.') : [caseLabel(c)]
    let node = root
    for (let i = 0; i < segs.length; i++) {
      const seg = segs[i]!
      const p = segs.slice(0, i + 1).join('.')
      let child = node.children.get(seg)
      if (!child) {
        child = { name: seg, path: p, children: new Map(), leaves: [] }
        node.children.set(seg, child)
      }
      if (i === segs.length - 1) child.leaves.push(c)
      node = child
    }
  }
  return [...root.children.values()]
})

/** flattened render rows for the tree view */
interface TreeRow {
  kind: 'group' | 'case'
  depth: number
  name: string
  path: string
  leaf?: CaseItem
}

const treeRows = computed<TreeRow[]>(() => {
  const out: TreeRow[] = []
  /** every leaf of a node renders its own case row (a shared fullName
   *  never collapses to one); the leaf's label is FLAT MODE'S SOURCE —
   * caseLabel (P1-7: the groups carry the ancestry, the leaf carries
   * its own name, exactly the run tree's law) */
  const leafRows = (node: HierarchyNode, depth: number) => {
    for (const leaf of node.leaves) {
      out.push({
        kind: 'case',
        depth,
        name:
          node.leaves.length === 1
            ? caseLabel(leaf)
            : `${caseLabel(leaf)} [${leaf.stableKey.slice(-4)}]`,
        path: node.path,
        leaf,
      })
    }
  }
  const walk = (nodes: HierarchyNode[], depth: number) => {
    for (const n of nodes) {
      const kids = [...n.children.values()]
      if (n.leaves.length === 0 && kids.length === 0) continue

      // single-child chains collapse: com → other → Edge renders ONE
      // group row labeled com.other (a lone case at the chain's end
      // renders through leafRows — its own label, P1-7)
      if (n.leaves.length === 0 && kids.length === 1) {
        let end = kids[0]!
        const parts = [n.name, end.name]
        while (end.leaves.length === 0 && end.children.size === 1) {
          end = [...end.children.values()][0]!
          parts.push(end.name)
        }
        const label = parts.join('.')
        if (end.leaves.length > 0 && end.children.size === 0) {
          leafRows(end, depth)
          continue
        }
        out.push({ kind: 'group', depth, name: label, path: end.path })
        if (!foldedGroups.value.has(end.path)) walk([...end.children.values()], depth + 1)
        continue
      }

      if (n.leaves.length > 0 && kids.length === 0) {
        leafRows(n, depth)
        continue
      }
      // a node with its own leaves AND children: the case rows, then the group
      leafRows(n, depth)
      out.push({ kind: 'group', depth, name: n.name, path: n.path })
      if (!foldedGroups.value.has(n.path)) walk(kids, depth + 1)
    }
  }
  walk(hierarchy.value, 0)
  return out
})

// ── THE VIRTUAL WINDOW (openspec add-web-scale): the flat list mounts
// only the rows inside the scroll viewport (+ overscan); two spacer
// divs stand in for everything above and below, so 10,000 loaded rows
// browse at O(viewport) DOM cost. THE TREE WINDOWS TOO (the owner's
// mid-flight ruling, 2026-11-22: "In flat make it a proper infinity
// list, but dont load all into dom… Same for hierarchy with many
// tests" — a fully-expanded 10k-row hierarchy must not put 10k nodes
// in the DOM; one vlist serves both modes, the count follows the
// rendered row set)
const listScrollEl = ref<HTMLElement | null>(null)
const {
    start: vStart,
    end: vEnd,
    padTop: vPadTop,
    padBottom: vPadBottom,
    measure: vMeasure,
    reset: vReset,
    scrollToIndex: vScrollToIndex,
    isVisible: vIsVisible,
} = useVirtualList({
    container: listScrollEl,
    count: computed(() => (tree.value ? treeRows.value.length : healthSorted.value.length)),
    // the .crow/.group row PITCH as measured on the 1440px journey
    // viewport (the two-line .crow is 38px; the old 34 estimate made
    // deep-scroll windows drift ~12% ahead of the true row — coverage
    // held, the ordinals ran long into unmeasured rows); measured rows
    // replace the estimate as they mount
    estimate: 38,
})

/** the flat list's windowed slice — the rows that actually mount */
const windowedRows = computed(() => healthSorted.value.slice(vStart.value, vEnd.value))
// STALE-HEIGHT GUARD (opus minor): healthSorted re-sorts on the client
// as walk pages land (a newly-failing case jumps the queue) — a non-tail
// change reindexes rows under the per-index height cache, so it resets;
// pure tail appends (indexes stable) keep the cache. The tree/fold
// watcher above owns the tree's reindexes
let prevSorted: CaseItem[] = []
watch(healthSorted, (rows) => {
  const tail = isTailAppend(prevSorted, rows, (c) => c.id)
  prevSorted = rows
  if (!tail) vReset()
})
/** the tree's windowed slice (groups + leaves — the flattened rows) */
const windowedTreeRows = computed(() => treeRows.value.slice(vStart.value, vEnd.value))

/** a selection that jumps outside the mounted window (the pager's ←/→
  *  step can leap further than overscan) scrolls the row into view —
  *  full-DOM scrolled natively, the window must be told. In tree mode
  *  the row's index is its slot in the flattened tree rows */
watch(selectedCase, (id) => {
    if (!id) return
    if (!tree.value) {
        const idx = healthSorted.value.findIndex((c) => c.id === id)
        if (idx >= 0 && !vIsVisible(idx)) vScrollToIndex(idx)
        return
    }
    const tidx = treeRows.value.findIndex((r) => r.kind === 'case' && r.leaf!.id === id)
    if (tidx >= 0 && !vIsVisible(tidx)) vScrollToIndex(tidx)
})
interface QuickFilter {
  key: string
  label: string
  /** TorIcon concept name (the house registry) when the icon lives
   *  there; else `iconId` carries an allureIcons id rendered through
   *  the package's own SvgIcon (P1-4: the run's toolbar vocabulary —
   *  flaky is the bomb glyph, failing the alert — never a close ×) */
  icon?: string
  iconId?: string
  pred: string
  title: string
}

const QUICK_FILTERS: QuickFilter[] = [
  {
    key: 'failing',
    label: 'failing',
    iconId: allureIcons.lineAlertsAlertCircle,
    pred: 'current_status=in=(failed,broken)',
    title: 'cases whose latest run failed or broke (the last-fails ask)',
  },
  { key: 'flaky', label: 'flaky', iconId: allureIcons.lineIconBomb2, pred: 'flaky==true', title: 'cases that ever disagreed in the trailing window' },
  { key: 'muted', label: 'muted', icon: 'bell-off', pred: 'muted==true', title: 'cases with an active mute' },
]

// THE PILL LAW (the review's fix #6): the pills are SEPARATE STRUCTURED
// terms — ?failing=1&flaky=1&muted=1 — ANDed onto the base filter at
// fetch time. Never string surgery on ?filter=: substring deletes
// produced invalid RSQL under toggling, and a typed predicate could
// collide with a pill's own text. The base filter stays the builder's.
function pillOn(key: string): boolean {
  return route.query[key] === '1'
}
function togglePill(key: string) {
  patchQuery({ [key]: pillOn(key) ? undefined : '1' })
}

// ── the status row: the report's rp-sbtn family, case fields ────────────
// current_status quick chips — one structured ?status= key (the pill
// law's grammar), ANDed into the fetch filter like the pills
const STATUS_KEYS = ['failed', 'broken', 'passed', 'skipped'] as const
type StatusKey = (typeof STATUS_KEYS)[number]
const STATUS_BUTTONS: { key: StatusKey; label: string }[] = [
  { key: 'failed', label: 'Failed' },
  { key: 'broken', label: 'Broken' },
  { key: 'passed', label: 'Passed' },
  { key: 'skipped', label: 'Skipped' },
]

const statusSet = computed(() => {
  const raw = ((route.query.status as string) ?? '').split(',')
  return new Set(raw.filter((s): s is StatusKey => (STATUS_KEYS as readonly string[]).includes(s)))
})
function toggleStatus(s: StatusKey) {
  const next = new Set(statusSet.value)
  if (next.has(s)) next.delete(s)
  else next.add(s)
  patchQuery({ status: next.size ? [...next].join(',') : undefined })
}
function clearStatus() {
  if (statusSet.value.size) patchQuery({ status: undefined })
}

/** TRUE STATUS TOTALS (openspec add-web-scale): the counts row reads
 *  the SERVER-SIDE histogram over the whole match set — the run view's
 *  counters law ("Show actual numbers in the status, like on testrun",
 *  the owner 2026-11-22), never the loaded window's sums. The counts
 *  fetch carries base+pills WITHOUT the status quick-pick (the badges
 *  stay meaningful while a status is selected); until it lands, the
 *  loaded window's tally is the honest fallback. */
const serverCounts = ref<Record<string, number> | null>(null)
let countsSeq = 0

async function fetchStatusCounts() {
  const mySeq = ++countsSeq
  try {
    const params: Record<string, string | undefined> = {}
    if (countsFilter.value) params.filter = countsFilter.value
    if (showHidden.value) params.show = 'hidden'
    const env = await api<{ data: Record<string, number> }>(
      `/api/v1/projects/${project.value}/testcases/counters`,
      { params },
    )
    if (mySeq !== countsSeq) return
    // shape guard: only a counters OBJECT with a numeric total counts
    // (a degraded/mock envelope answering something else keeps the
    // loaded-window fallback — never a bogus histogram)
    const d = env.data as unknown
    if (
      d &&
      typeof d === 'object' &&
      !Array.isArray(d) &&
      typeof (d as { total?: unknown }).total === 'number'
    ) {
      serverCounts.value = d as Record<string, number>
    }
  } catch {
    // the honest degrade: keep the loaded-window tally (the badges'
    // titles say which world they describe)
  }
}

/** per-status counts: the server's true totals once they land, the
 *  loaded window's tally before (and on a counts-fetch failure) */
const statusCounts = computed(() => {
  if (serverCounts.value) return serverCounts.value
  const c: Record<string, number> = { failed: 0, broken: 0, passed: 0, skipped: 0, unknown: 0 }
  for (const r of rawRows.value) {
    const k = r.currentStatus ?? 'unknown'
    c[k] = (c[k] ?? 0) + 1
  }
  return c
})

/** the counts row's group counts: the row's TorStatusCounts drives
 *  its name ladder off this — the same numbers the buttons render
 *  (the server's true totals once they land, the loaded window's
 *  tally before) */
const groupCounts = computed<Counts>(() => {
  const c = statusCounts.value
  return {
    failed: c.failed ?? 0,
    broken: c.broken ?? 0,
    passed: c.passed ?? 0,
    skipped: c.skipped ?? 0,
    unknown: c.unknown ?? 0,
    total: serverCounts.value?.total ?? total.value,
    flaky: 0,
  }
})

/** the composed fetch filter: (base);pill terms [;status term] — parens
 *  keep the base's top-level OR chains intact under the composition.
 *  THE STATUS LIST WEARS ITS OWN PARENS (A1, the sonnet review): the
 *  grammar parses a bare `=in=a,b` at the TOP level as OR — the
 *  second word is no value, the server 400s on 2+ statuses; inside
 *  the parens the comma is a list separator (the pill's own pred
 *  has always carried them). The COUNTS fetch composes the same way
 *  WITHOUT the status term (the badges keep their meaning while a
 *  status is picked). */
function composeFilter(withStatus: boolean): string {
  const terms = QUICK_FILTERS.filter((f) => pillOn(f.key)).map((f) => f.pred)
  if (withStatus && statusSet.value.size)
    terms.push(`current_status=in=(${[...STATUS_KEYS].filter((s) => statusSet.value.has(s)).join(',')})`)
  if (!terms.length) return filter.value
  if (!filter.value) return terms.join(';')
  return `(${filter.value});${terms.join(';')}`
}

/** the list's filter (base + pills + status quick-pick) */
const effectiveFilter = computed(() => composeFilter(true))
/** the counts histogram's filter (base + pills — the run view's counters
 *  law: the numbers describe the match set, not the picked status) */
const countsFilter = computed(() => composeFilter(false))

watch(
  () => [project.value, filter.value, order.value, showHidden.value, effectiveFilter.value],
  () => {
    // a replaced array reindexes every row — the virtual window's
    // measured heights die with it (appends keep indexes stable)
    vReset()
    void fetchCases()  },
  { immediate: true },
)
watch(
  () => [project.value, countsFilter.value, showHidden.value],
  () => void fetchStatusCounts(),
  { immediate: true },
)
onBeforeUnmount(() => seq++)

// ── THE LIVE LAYER (S5, DESIGN §8.5 — the cases list adopts it) ──────
//
// The transport is the SSE store's shared connection on the project
// topic (the case panels already ride it for their own rows): the
// LIST cares about testcase.* frames only — first_seen (an arrival,
// §8.5 row 2) and status_changed/hidden/unhidden/resurrected (row
// membership/updates, row 1). comment/member/description frames
// change nothing the list shows; the detail panels own those. The
// where-is-the-user decision is useLiveList's: arrivals NEVER shift
// rows under the reader — at the top of a newest-first order with
// the pointer clear they land, anywhere else they wait in the
// TorNewItemsPill (sticky at the list scroller's top) until asked.
const live = useLiveStore()
let liveUnsub: (() => void) | null = null
let liveMergeTimer: ReturnType<typeof setTimeout> | null = null

/** a testcase.* frame means the list changed server-side: true-up
 *  through ONE debounced page-one merge (a burst of first_seen frames is
 *  one fetch; the classify decides what lands and what waits) */
function scheduleLiveMerge() {
  if (liveMergeTimer) return
  liveMergeTimer = setTimeout(() => {
    liveMergeTimer = null
    void mergeCaseArrivals()
  }, 1500)
}

/** LIVE ARRIVALS + SETTLES (the runs view's merge law, §8.5): fetch
 *  PAGE ONE ONLY and merge by id — the walked list stays put (no snap
 *  back, no re-walk); known rows take the fresh snapshot in place and
 *  arrivals follow the where-is-the-user verdict (land vs pill). The
 *  manual reload stays the full truth-sync. */
async function mergeCaseArrivals() {
  if (!cases.value.length || walking.value || loading.value) {
    if (cases.value.length) scheduleLiveMerge() // retry once the walk/load lands
    return
  }
  const mySeq = ++seq
  const params: Record<string, string | number | undefined> = {
    limit: WALK_PAGE,
    order: order.value,
  }
  if (effectiveFilter.value) params.filter = effectiveFilter.value
  if (showHidden.value) params.show = 'hidden'
  try {
    const env = await api<ListEnvelope<CaseItem>>(
      `/api/v1/projects/${project.value}/testcases`,
      { params },
    )
    if (mySeq !== seq) return
    const page = env.data ?? []
    const verdict = liveList.classify(page, cases.value)
    const at = new Map(cases.value.map((r, i) => [r.id, i] as const))
    const next = cases.value.slice()
    for (const row of verdict.updates) {
      const i = at.get(row.id)
      if (i !== undefined) next[i] = row
    }
    if (verdict.land.length) cases.value = [...verdict.land, ...next]
    else cases.value = next
    total.value = env.page?.total ?? next.length
    staleDays.value =
      (env.page as { stale_after_days?: number } | undefined)?.stale_after_days ?? staleDays.value
  } catch {
    /* the debounced next frame (or the manual reload) retries */
  }
}

/** the pill's Show: merge the drained rows at the top (a health sort
 *  re-derives their position anyway — but merging first means the
 *  reveal is one paint) and let useLiveList scroll to the anchor */
function onRevealPending() {
  const rows = liveList.reveal()
  const known = new Set(cases.value.map((r) => r.id))
  const fresh = rows.filter((r) => !known.has(r.id))
  if (fresh.length) cases.value = [...fresh, ...cases.value]
}

function liveConsumer(p: string) {
  return {
    topics: [`project.${p}`],
    onEvent: (ev: { event: string; data: Record<string, unknown> }) => {
      if (!ev.event.startsWith('testcase.')) return
      scheduleLiveMerge()
    },
    onResume: scheduleLiveMerge, // connect established / polling fallback: true up
  }
}

onMounted(() => {
  liveUnsub = live.subscribe(liveConsumer(project.value), { apiKey: () => storedKey() })
})
onBeforeUnmount(() => {
  liveUnsub?.()
  liveUnsub = null
  if (liveMergeTimer) clearTimeout(liveMergeTimer)
})
// project switches re-scope the consumer (a different topic set)
watch(project, (p, old) => {
  if (p === old || !liveUnsub) return
  liveUnsub()
  liveUnsub = live.subscribe(liveConsumer(p), { apiKey: () => storedKey() })
  liveList.clear()
})

// ── the filter bar: TorFilter + quick chips + pills (one cluster) ───────

/** quick favorite chips + the pills patch in ONE coalesced navigation
 *  (the established pattern) */
const savedId = computed(() => (route.query.saved as string) ?? '')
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

const mutedCount = computed(() => cases.value.filter((c) => c.muted).length)
const staleCount = computed(() => cases.value.filter((c) => c.stale).length)

/** any filter term active (typed, saved, pills, status)? — the quick
 *  row's Clear verb appears only then (the report's rp-qclear law) */
const anyFilterActive = computed(() =>
  !!filter.value || !!savedId.value || QUICK_FILTERS.some((f) => pillOn(f.key)) || statusSet.value.size > 0,
)
function clearAllFilters() {
  patchQuery({
    filter: undefined,
    saved: undefined,
    failing: undefined,
    flaky: undefined,
    muted: undefined,
    status: undefined,
  })
}

const toolbarMore = computed<TorToolbarMoreItem[]>(() => [
  {
    key: 'view',
    label: tree.value ? 'Flat' : 'By package',
    icon: tree.value ? 'rows' : 'sitemap',
    title: 'Flat list, or group the names by their package path (the suite tree)',
    testid: 'more-tree-toggle',
    action: () => setTree(!tree.value),
  },
  {
    key: 'show-hidden',
    label: showHidden.value ? 'Showing hidden' : 'Show hidden',
    icon: 'eye',
    on: showHidden.value,
    title: 'Hidden cases stay out of the list and their stats; maintainers can list them here (the server role-gates the view)',
    testid: 'more-show-hidden',
    action: () => setShowHidden(!showHidden.value),
  },
])

function share(c: CaseItem): number {
  return flakyShare(c)
}

// ── the grouping select (P1-4, the opus UX review): the run's own
// 'Flat ▾' control — the tree-menu-btn pattern the report's sidebar
// ships (the current pick + caret + menu), options Flat / By package
const groupMenuOpen = ref(false)
function setGrouping(v: 'flat' | 'tree') {
  setTree(v === 'tree')
  groupMenuOpen.value = false
}

// ── the full-size rung (P1-5 → S5, §7.8 rung 5): the report's ⤢ verb.
// A DIALOG FOR READING is the wrong rung (the RunGlobalsFold ruling):
// TorFullscreen — its open state IS the `?fs=case:<id>` query rung
// (useOverlayRoute): open PUSHES (Back closes it, staying on the
// split), a shared URL reopens it over the selection, and the panel
// GROWS from the ⤢ button's rect (§7.5's spatial motion). Gated on a
// selection like its button always was.
const overlay = useOverlayRoute()
const fullSize = computed(
  () =>
    overlay.overlay.value?.kind === 'case' &&
    overlay.overlay.value.key === selectedCase.value &&
    !!selectedCase.value,
)
/** the fullscreen's title: the selected case's label (flat mode's source) */
const fullSizeTitle = computed(() => {
  const c = rawRows.value.find((r) => r.id === selectedCase.value)
  return c ? caseLabel(c) : 'Case details'
})
function openFullSize(anchor?: Element | null) {
  if (selectedCase.value) overlay.openOverlay('case', selectedCase.value, anchor)
}

function caseLabel(c: CaseItem): string {
  return c.name || c.fullName || c.stableKey
}

/** the two-line law's second line: the mono full identity (the run
 *  view's flat rows show the full ID the same way) */
function caseSubtitle(c: CaseItem): string {
  const label = caseLabel(c)
  if (c.fullName && c.fullName !== label) return c.fullName
  return c.stableKey
}

// ── the right pane's pager (the report's rightbar law) ───────────────────

/** the display order the pager walks: the flat list or the tree's
 *  leaf order — whatever the left pane currently shows */
const displayRows = computed(() =>
  tree.value
    ? treeRows.value.filter((r) => r.kind === 'case').map((r) => r.leaf!)
    : healthSorted.value,
)

const pagerContext = computed(() => {
  const list = displayRows.value
  const index = list.findIndex((c) => c.id === selectedCase.value)
  return { list, index, total: list.length, prev: index - 1 >= 0, next: index + 1 < list.length }
})

/** stepping never piles entries (the report's goNeighbor law) */
function goCaseNeighbor(dir: -1 | 1) {
  const { list, index } = pagerContext.value
  const target = list[index + dir]
  if (target) patchQuery({ case: target.id })
}

/** keyboard: ←/→ prev/next case while the detail pane holds focus (the
 *  report reader's hands stay home); fields and tab strips own their
 *  arrows first */
function onPanelKeydown(e: KeyboardEvent) {
  if (!selectedCase.value) return
  const t = e.target as HTMLElement | null
  if (t?.closest('input, textarea, select, [contenteditable], [role="tab"], [role="tablist"]')) return
  if (e.key === 'ArrowLeft') goCaseNeighbor(-1)
  else if (e.key === 'ArrowRight') goCaseNeighbor(1)
}

// ── the narrow tier's overview sheet (the report's DetailSheet posture) ──

const overviewOpen = ref(false)

// ── scroll fades (the touch-scroll law's edge affordances) ───────────────

const listFade = useScrollFades(listScrollEl)
const quickRowEl = ref<HTMLElement | null>(null)
const quickFade = useScrollFades(quickRowEl)
/* THE STATUS ROW IS THE GROUP (fix-report-overview §5.3): the
 * scroller is the group element — the fade composable reads the
 * group's exposed el */
const statusGroup = ref<InstanceType<typeof TorStatusCounts> | null>(null)
const statusFade = useScrollFades(computed(() => statusGroup.value?.rowEl ?? null))
</script>

<template>
  <section
    ref="splitEl"
    class="cases tor-type-v1"
    :data-split="wide ? 'on' : undefined"
  >
    <!-- ── the LEFT pane: the tests, in the run view's anatomy ─────── -->
    <aside class="pane list">
      <header class="head">
        <div class="headrow">
          <button
            type="button"
            class="ovbtn"
            data-testid="cases-overview-btn"
            title="Show the cases overview"
            @click="onOverviewButton"
          >
            <span>Overview</span>
          </button>
          <span class="head-spacer" />
          <!-- THE ONE LIVE DOT (S5, §8.5): the SSE connection's state on
               the list pane's head — spring pulse = live, muted =
               retrying; no second dot anywhere on the surface -->
          <TorLiveDot
            :state="live.conn"
            testid="cases-live-dot"
          />
          <TorToolbarMore
            v-if="compact"
            label="Test cases toolbar, more actions"
            testid="cases-toolbar-more"
            :items="toolbarMore"
          />
          <div
            v-else
            class="head-actions"
          >
            <!-- THE GROUPING SELECT (P1-4): the run's 'Flat ▾' control —
                 the tree-menu-btn pattern the report's sidebar ships,
                 options Flat / By package -->
            <TorPopover
              v-model:open="groupMenuOpen"
              kind="menu"
              label="Group the list"
              placement="bottom-start"
            >
              <template #trigger="{ props: tp }">
                <button
                  v-bind="tp"
                  type="button"
                  class="groupsel-btn"
                  title="Group the list"
                  data-testid="cases-grouping"
                >
                  <span class="groupsel-label">{{ tree ? 'By package' : 'Flat' }}</span>
                  <span
                    class="groupsel-caret"
                    :class="{ open: groupMenuOpen }"
                    aria-hidden="true"
                  >▾</span>
                </button>
              </template>
              <div class="groupsel-pop">
                <button
                  type="button"
                  class="groupsel-item"
                  role="menuitem"
                  :class="{ active: !tree }"
                  data-testid="cases-group-flat"
                  @click="setGrouping('flat')"
                >
                  <TorIcon
                    name="rows"
                    :size="13"
                    class="groupsel-item-icon"
                  />
                  <span class="groupsel-item-label">Flat</span>
                  <span
                    v-if="!tree"
                    class="groupsel-check"
                    aria-hidden="true"
                  >✓</span>
                </button>
                <button
                  type="button"
                  class="groupsel-item"
                  role="menuitem"
                  :class="{ active: tree }"
                  data-testid="cases-group-package"
                  @click="setGrouping('tree')"
                >
                  <TorIcon
                    name="sitemap"
                    :size="13"
                    class="groupsel-item-icon"
                  />
                  <span class="groupsel-item-label">By package</span>
                  <span
                    v-if="tree"
                    class="groupsel-check"
                    aria-hidden="true"
                  >✓</span>
                </button>
              </div>
            </TorPopover>

            <button
              class="quiet-toggle"
              :class="{ on: showHidden }"
              type="button"
              :aria-pressed="showHidden"
              title="Hidden cases stay out of the list and their stats; maintainers can list them here (the server role-gates the view)"
              data-testid="cases-show-hidden"
              @click="setShowHidden(!showHidden)"
            >
              <TorIcon
                name="eye"
                :size="13"
              />
              {{ showHidden ? 'showing hidden' : 'show hidden' }}
            </button>
          </div>
        </div>
        <!-- THE TITLE BLOCK (P1-3): the run's own header anatomy — the
             title at the report's rp-title size/weight (the parity
             scale's md), the counts riding the meta line below -->
        <div class="titleblock">
          <h1 class="title">
            Test cases
          </h1>
          <p
            v-if="total"
            class="subtitle tor-nums"
            data-testid="cases-subtitle"
          >
            {{ total.toLocaleString() }} case{{ total === 1 ? '' : 's' }}<template v-if="mutedCount">
              · {{ mutedCount.toLocaleString() }} muted
            </template><template v-if="staleCount">
              · {{ staleCount.toLocaleString() }} not seen in {{ staleDays }}d
            </template><!-- THE WALK HONESTY (add-web-scale): the "N of M"
                 progress rides the META LINE while pages still land — the
                 counts row stays server-true, the Load-more button is dead
                 --><template v-if="walking && hasMore">
              · loading {{ rawRows.length.toLocaleString() }} of {{ total.toLocaleString() }}
            </template>
          </p>
        </div>
      </header>

      <!-- THE FILTER CLUSTER (the report's rp-controls pattern): the
           unified TorFilter bar, the quick row with the touch-scroll
           law, the status row — same components, case fields -->
      <div class="controls">
        <div class="search">
          <TorFilter
            class="torfilter"
            context="cases"
            :filter="filter"
            placeholder="Search cases: words, milestone:v1.2, owner:u-alice"
            label="Search test cases (words match names; key:value tokens match the case fields)"
            @update:filter="(v) => onQuickPatch({ filter: v })"
          />
        </div>
        <div class="quick">
          <div
            ref="quickRowEl"
            class="quick-scroll"
            :data-scroll="quickFade"
          >
            <TorFilterQuickChips
              context="cases"
              :filter="filter"
              :saved="savedId"
              @update:filter="(v) => onQuickPatch({ filter: v })"
              @update:saved="(v) => onQuickPatch({ saved: v })"
            />
            <span
              class="quick-sep"
              aria-hidden="true"
            />
            <button
              v-for="f in QUICK_FILTERS"
              :key="f.key"
              class="rp-qbtn"
              type="button"
              :class="{ on: pillOn(f.key) }"
              :aria-pressed="pillOn(f.key)"
              :title="f.title"
              :data-testid="`pill-${f.key}`"
              @click="togglePill(f.key)"
            >
              <!-- P1-4: the run's toolbar icon vocabulary — the status
                   glyph (alert/bomb), never a close × on a toggle -->
              <PreactIsland
                v-if="f.iconId"
                :comp="SvgIcon"
                :island-props="{ id: f.iconId, size: 'xs' }"
              />
              <TorIcon
                v-else-if="f.icon"
                :name="f.icon"
                :size="12"
              />
              <span class="rp-qbtn-text">{{ f.label }}</span>
            </button>
          </div>
          <button
            v-if="anyFilterActive"
            type="button"
            class="rp-qclear"
            data-testid="cases-clear-filters"
            @click="clearAllFilters"
          >
            Clear
          </button>
        </div>
        <!-- THE STATUS ROW IS THE GROUP (fix-report-overview §5.3):
             TorStatusCounts with the measured name ladder — each
             .rp-sbtn hosts a TorStatusCount chip (quiet name + the
             capsule with icon + count; Total gains its Σ); the .on /
             disabled states stay on the BUTTON, never the count -->
        <TorStatusCounts
          ref="statusGroup"
          class="rp-statusrow"
          role="group"
          aria-label="Filter by current status"
          :data-scroll="statusFade"
          :counts="groupCounts"
          :statuses="['failed', 'broken', 'passed', 'skipped']"
          variant="chip"
          name="auto"
          zero="show"
          overflow="scroll"
        >
          <button
            type="button"
            class="rp-sbtn rp-sbtn-total"
            :class="{ on: !statusSet.size }"
            :aria-pressed="!statusSet.size"
            :title="`${(serverCounts?.total ?? total).toLocaleString()} cases in this match set${anyFilterActive ? ' (under the active filters)' : ''}`"
            data-testid="case-status-total"
            @click="clearStatus"
          >
            <TorStatusCount
              status="total"
              :count="serverCounts?.total ?? total"
            />
          </button>
          <button
            v-for="s in STATUS_BUTTONS"
            :key="s.key"
            type="button"
            class="rp-sbtn"
            :class="[s.key, { on: statusSet.has(s.key) }]"
            :aria-pressed="statusSet.has(s.key)"
            :disabled="!statusCounts[s.key]"
            :title="`${statusCounts[s.key].toLocaleString()} case${statusCounts[s.key] === 1 ? '' : 's'} currently ${s.label.toLowerCase()}${serverCounts ? '' : ' — counting the loaded rows so far'}`"
            :data-testid="`case-status-${s.key}`"
            @click="toggleStatus(s.key)"
          >
            <TorStatusCount
              :status="s.key"
              :count="statusCounts[s.key]"
            />
          </button>
        </TorStatusCounts>
      </div>

      <RefreshStaleNote
        v-if="error && cases.length"
        subject="the case list"
        :reason="error.message"
        @retry="fetchCases()"
      />

      <!-- the list surface: rows directly on the pane (the report's
           browser law — no card wrapper), per-pane scroll -->
      <TorSkeleton v-if="loading && !cases.length" />
      <TorErrorState
        v-else-if="error && !cases.length"
        :message="error.message"
        :guidance="error.guidance"
        @retry="fetchCases()"
      />
      <TorEmptyState
        v-else-if="!healthSorted.length"
        :title="anyFilterActive ? 'No cases match these filters' : 'No cases yet'"
        :hint="anyFilterActive ? 'Loosen the filters or clear them to see everything.' : 'Upload results and the stable cases appear here.'"
      >
        <button
          v-if="anyFilterActive"
          class="tor-verb"
          type="button"
          @click="clearAllFilters"
        >
          Clear the filters
        </button>
      </TorEmptyState>

      <div
        v-else
        ref="listScrollEl"
        class="lscroll"
        :data-scroll="listFade"
        data-testid="cases-list"
        :data-loaded="rawRows.length"
        :data-total="total"
        :data-vstart="vStart"
        :data-vend="vEnd"
      >
        <!-- THE NEW-ITEMS PILL (S5, §8.5 row 2): sticky at the scroller's
             top — arrivals from a live true-up wait here while the
             reader is anywhere but the top of a newest-first order;
             Show merges + scrolls to them -->
        <TorNewItemsPill
          :count="liveList.pendingCount.value"
          noun="cases"
          testid="cases-new-items"
          @reveal="onRevealPending"
        />
        <!-- THE VIRTUAL WINDOW (add-web-scale): the flat list mounts only
             the rows inside the viewport (+ overscan) — two spacer divs
             stand in for the loaded-but-unmounted rows so 10,000 rows
             browse at O(viewport) DOM cost. Row anatomy unchanged (the
             run view's leaf: status icon + letter, two-line name/mono
             identity, markers, numbers). The spacers sit OUTSIDE the
             <ul> (its children are li's only). -->
        <template v-if="!tree">
          <div
            class="vpad"
            :style="{ height: `${vPadTop}px` }"
            aria-hidden="true"
          />
          <ul class="rows">
            <li
              v-for="(c, wi) in windowedRows"
              :key="c.id"
              :ref="(el) => vMeasure(vStart + wi, el as HTMLElement | null)"
            >
              <button
                class="crow tor-ring-inset"
                type="button"
                :class="{ 'tor-row-on': c.id === selectedCase }"
                :style="{ '--tor-row-accent': `var(--color-status-${c.currentStatus || 'unknown'}-text)` }"
                :data-case-row="c.id"
                :title="`${caseLabel(c)} · ${c.fullName || c.stableKey}`"
                @click="openCase(c.id)"
              >
                <span class="sicon">
                  <PreactIsland
                    class="sicon-svg"
                    :comp="TreeItemIcon"
                    :island-props="{ status: c.currentStatus || 'unknown' }"
                  />
                  <TorStatusLetter :status="c.currentStatus || 'unknown'" />
                </span>
                <span
                  class="ord tor-nums"
                  aria-hidden="true"
                >{{ vStart + wi + 1 }}</span>
                <span
                  v-if="c.flaky"
                  class="leaf-marker flaky"
                  :title="`Flaky (retries disagreed in the trailing window: ${Math.round(share(c) * 100)}%)`"
                >
                  <PreactIsland
                    :comp="SvgIcon"
                    :island-props="{ id: allureIcons.lineIconBomb2, size: 'xs' }"
                  />
                </span>
                <span class="crow-main">
                  <span class="label"><span class="end-bidi">{{ caseLabel(c) }}</span></span>
                  <span
                    class="crow-sub tor-mono"
                    :title="c.fullName || c.stableKey"
                  ><span class="end-bidi">{{ caseSubtitle(c) }}</span></span>
                </span>
                <span
                  v-if="c.muted"
                  class="row-badge"
                  title="An active mute suppresses this case's failures"
                ><TorIcon
                  name="bell-off"
                  :size="11"
                /> muted</span>
                <span
                  v-if="c.stale"
                  class="row-badge stale"
                  :title="`Not seen in a run within the project's stale window (${staleDays} days)`"
                >{{ staleDays }}d</span>
                <span class="crow-meta tor-nums">{{ c.runs }} run{{ c.runs === 1 ? '' : 's' }}<template v-if="c.lastSeen"> · {{ relTime(c.lastSeen) }}</template></span>
              </button>
            </li>
          </ul>
          <div
            class="vpad"
            :style="{ height: `${vPadBottom}px` }"
            aria-hidden="true"
          />
        </template>

        <!-- THE HIERARCHY TREE — WINDOWED TOO (the owner's mid-flight
             ruling: "Same for hierarchy with many tests" — a
             fully-expanded 10k-row tree must not put 10k nodes in the
             DOM; the same virtual window mounts groups+leaves inside
             the viewport, spacers stand in for the rest) -->
        <template v-else-if="tree">
          <div
            class="vpad"
            :style="{ height: `${vPadTop}px` }"
            aria-hidden="true"
          />
          <ul
            class="rows tree"
            data-testid="cases-tree"
          >
            <!-- STABLE KEYS (the window's slide cost): leaves key by
                 their case id, groups by their path — an index in the
                 key would remount EVERY mounted row each frame the
                 window moves (measured: Δ41ms/frame vs Δ4 for the
                 flat list's stable ids) -->
            <li
              v-for="(r, i) in windowedTreeRows"
              :key="r.kind === 'case' ? r.leaf!.id : r.path"
              :ref="(el) => vMeasure(vStart + i, el as HTMLElement | null)"
            >
              <button
                v-if="r.kind === 'group'"
                class="row group tor-ring-inset"
                type="button"
                :style="{ paddingLeft: `calc(${r.depth} * var(--tor-tree-indent, 24px) + 8px)` }"
                :aria-expanded="!foldedGroups.has(r.path)"
                @click="toggleFold(r.path)"
              >
                <TorIcon
                  name="chevron-down"
                  :size="13"
                  :class="{ folded: foldedGroups.has(r.path) }"
                />
                <span class="row-name">{{ r.name }}</span>
              </button>
              <button
                v-else
                class="crow tor-ring-inset"
                type="button"
                :class="{ 'tor-row-on': r.leaf!.id === selectedCase }"
                :style="{
                  '--tor-row-accent': `var(--color-status-${r.leaf!.currentStatus || 'unknown'}-text)`,
                  paddingLeft: `calc(${r.depth} * var(--tor-tree-indent, 24px) + 8px)`,
                }"
                :data-case-row="r.leaf!.id"
                :title="r.leaf!.fullName || r.leaf!.stableKey"
                @click="openCase(r.leaf!.id)"
              >
                <span class="sicon">
                  <PreactIsland
                    class="sicon-svg"
                    :comp="TreeItemIcon"
                    :island-props="{ status: r.leaf!.currentStatus || 'unknown' }"
                  />
                  <TorStatusLetter :status="r.leaf!.currentStatus || 'unknown'" />
                </span>
                <span class="crow-main">
                  <span class="label"><span class="end-bidi">{{ r.name }}</span></span>
                  <span
                    class="crow-sub tor-mono"
                    :title="r.leaf!.fullName || r.leaf!.stableKey"
                  ><span class="end-bidi">{{ caseSubtitle(r.leaf!) }}</span></span>
                </span>
                <span
                  v-if="r.leaf!.flaky"
                  class="leaf-marker flaky"
                  title="Flaky (retries disagreed in the trailing window)"
                >
                  <PreactIsland
                    :comp="SvgIcon"
                    :island-props="{ id: allureIcons.lineIconBomb2, size: 'xs' }"
                  />
                </span>
                <span class="crow-meta tor-nums">{{ r.leaf!.runs }} run{{ r.leaf!.runs === 1 ? '' : 's' }}<template v-if="r.leaf!.lastSeen"> · {{ relTime(r.leaf!.lastSeen) }}</template></span>
              </button>
            </li>
          </ul>
          <div
            class="vpad"
            :style="{ height: `${vPadBottom}px` }"
            aria-hidden="true"
          />
        </template>
        <!-- THE WALK NOTE (both modes): pages still landing — the meta
             line carries the N-of-M; this is the in-list affordance. It
             rides the container OUTSIDE the flat/tree branches so tree
             mode reports walk progress too (its rows stream in the same
             walk) -->
        <p
          v-if="walking && hasMore"
          class="walk-note tor-nums"
          data-testid="cases-walk-note"
          aria-busy="true"
        >
          loading {{ rawRows.length.toLocaleString() }} of {{ total.toLocaleString() }} cases…
        </p>
      </div>
    </aside>

    <!-- ── the DRAGGABLE SPLIT: the shared TorSplitDivider, the report's
         width model (§ the split section above) ─────────────────────── -->
    <TorSplitDivider
      v-if="wide"
      label="Resize the case list pane"
      :min="SPLIT_MIN"
      :max="splitMax"
      :now="listWidth"
      testid="cases-split"
      @resize="onSplitResize"
      @key="onSplitKeyStep"
      @bound="onSplitBound"
      @dragend="persistSplit"
      @reset="resetSplit"
    />

    <!-- ── the RIGHT pane: the detail, or the OVERVIEW (never blank) ── -->
    <section
      v-if="wide"
      class="pane right"
      aria-label="Case details"
      @keydown="onPanelKeydown"
    >
      <div class="rp-rightbar">
        <span class="rightbar-spacer" />
        <!-- the pager hides until a case is picked (the report's law:
             with nothing selected, "N cases" beside dead arrows was
             noise — the overview already says it) -->
        <template v-if="selectedCase">
          <span
            class="pager-pos tor-nums"
            :style="{ minWidth: `${String(pagerContext.total).length * 2 + 3}ch` }"
            data-testid="cases-pager-pos"
          >{{ pagerContext.index >= 0 ? `${pagerContext.index + 1} / ${pagerContext.total}` : `${pagerContext.total} cases` }}</span>
          <button
            type="button"
            class="rp-iconbtn"
            :disabled="!pagerContext.prev"
            title="Previous case (←)"
            aria-label="Previous case"
            data-testid="cases-prev"
            @click="goCaseNeighbor(-1)"
          >
            <TorIcon
              name="chevron-up"
              :size="15"
            />
          </button>
          <button
            type="button"
            class="rp-iconbtn"
            :disabled="!pagerContext.next"
            title="Next case (→)"
            aria-label="Next case"
            data-testid="cases-next"
            @click="goCaseNeighbor(1)"
          >
            <TorIcon
              name="chevron-down"
              :size="15"
            />
          </button>
          <span class="rightbar-sep" />
        </template>
        <!-- P1-5 (the opus UX review): ⤢ + ⧉ stay in BOTH states —
             disabled while nothing is selected (the report's own
             rightbar law), never an empty strip over the overview -->
        <button
          type="button"
          class="rp-iconbtn"
          :disabled="!selectedCase"
          title="Full size: the case detail alone, fullscreen"
          aria-label="Full size case details"
          data-testid="cases-fullsize"
          @click="openFullSize($event.currentTarget as Element)"
        >
          <TorIcon
            name="fullscreen"
            :size="14"
          />
        </button>
        <button
          type="button"
          class="rp-iconbtn"
          :disabled="!selectedCase"
          title="Open this case standalone (chrome-free, shareable)"
          aria-label="Open external"
          data-testid="cases-external"
          @click="selectedCase && router.push({ name: 'case-detail', params: { ...projectParams(project), caseId: selectedCase } })"
        >
          <TorIcon
            name="external"
            :size="14"
          />
        </button>
        <button
          v-if="selectedCase"
          type="button"
          class="rp-iconbtn"
          title="Close the selection"
          aria-label="Close selection"
          data-testid="cases-close-selection"
          @click="patchQuery({ case: undefined })"
        >
          <TorIcon
            name="x"
            :size="14"
          />
        </button>
      </div>
      <div class="rightbody">
        <CaseDetailView
          v-if="selectedCase"
          :key="selectedCase"
          :embedded="true"
        />
        <!-- OVERVIEW WHEN NOTHING SELECTED (the owner's ask): the run
             view's summary-card language — never a blank pane; the
             FILTERED flag (A5) qualifies the ring's window honestly
             when the filters narrow the list -->
        <CaseOverview
          v-else
          :cases="healthSorted"
          :total="total"
          :stale-days="staleDays"
          :filtered="anyFilterActive"
          @select="openCase"
        />
      </div>
    </section>

    <!-- the narrow tier: the list owns the viewport; the overview rides
         the DETAIL SHEET (the report's non-wide posture) — titled
         Overview (P2): the sheet IS the overview, the list header
         already names the section -->
    <!-- eslint-disable-next-line vue/max-attributes-per-line --><!-- L19: route-bound rides the tag line (the sheet's open state rides the URL/navigation, never a URL key of its own) -->
    <TorSheet v-else route-bound :open="overviewOpen" title="Overview" label="Case overview" @close="overviewOpen = false">
      <CaseOverview
        :cases="healthSorted"
        :total="total"
        :stale-days="staleDays"
        :filtered="anyFilterActive"
        @select="openCase"
      />
    </TorSheet>

    <!-- P1-5 → S5 (§7.8 rung 5): full size — the case detail alone in a
         TorFullscreen ARTIFACT: its open state IS the `?fs=case:<id>`
         query rung (Back closes it staying on the split, a shared URL
         reopens it), the panel grows from the ⤢ button, and Esc/outside
         are the layer stack's -->
    <!-- eslint-disable-next-line vue/max-attributes-per-line, vue/first-attribute-linebreak --> <!-- L19: the marker rides the tag line -->
    <TorFullscreen url-key="fs" :open="fullSize"
                   :title="fullSizeTitle"
                   subtitle="Full-size case details"
                   @close="overlay.closeOverlay()"
    >
      <div class="case-fullsize-body">
        <CaseDetailView
          v-if="selectedCase"
          :key="selectedCase"
          :embedded="true"
        />
      </div>
    </TorFullscreen>
  </section>
</template>

<style scoped src="../styles/detail-chrome.css"></style>

<style scoped>
/* ══ THE SHELL = THE RUN SHELL: .rp's grid law, verbatim ═════════════ */
.cases {
  display: grid;
  grid-template-columns: v-bind(caseColumns);
  height: 100%;
  min-height: 0;
  background: var(--color-bg-primary);
}
/* THE NARROW TIER (≤1023, the tier line): single column, the list owns
 * the viewport, the split + right pane leave the grid (the report's
 * own override; the JS split is v-if=wide, this is the pre-mount
 * frame belt) */
@media (max-width: 1023px) {
  .cases {
    grid-template-columns: minmax(0, 1fr);
  }
  .cases :deep(.tor-split) {
    display: none;
  }
  .cases .pane.right {
    display: none;
  }
}

/* ── the LEFT pane (rp-left's law) ─────────────────────────────────── */
.pane.list {
  display: flex;
  flex-direction: column;
  min-width: 0;
  min-height: 0;
  background: var(--color-bg-raised);
}
.head {
  flex: none;
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-raised);
}
.headrow {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  min-height: 44px;
  padding: var(--tor-space-1) var(--tor-space-2);
}
.head-spacer {
  flex: 1;
}
.ovbtn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  min-height: 30px;
  padding: 2px 12px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
  font-weight: 500;
  cursor: pointer;
}
.ovbtn:hover,
.ovbtn:focus-visible {
  background: var(--color-control-bg-hover);
}/* THE TITLE BLOCK (P1-3): the run's own rp-titleblock/rp-title
 * anatomy — the parity scale's md, semibold, the 2-line clamp; the
 * counts ride the meta line below (the run's rp-sub posture) */
.titleblock {
  padding: var(--tor-space-1) var(--tor-space-3) var(--tor-space-2);
}
.title {
  margin: 0 0 4px;
  font-size: var(--tor-text-md);
  font-weight: 600;
  line-height: 1.3;
  color: var(--color-text-primary);
  overflow: hidden;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
}
.subtitle {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.head-actions {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
}
/* THE GROUPING SELECT (P1-4): the run's 'Flat ▾' — the report
 * sidebar's tree-menu family (button + caret + popover menu, the
 * house popover law) */
.groupsel {
  position: relative;
  display: inline-flex;
}
.groupsel-btn {
  display: flex;
  align-items: center;
  gap: 8px;
  min-height: 30px;
  padding: 2px 8px 2px 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
  font-weight: 500;
  cursor: pointer;
}
.groupsel-btn:hover {
  background: var(--color-control-bg-hover);
}
.groupsel-label {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.groupsel-caret {
  flex: none;
  /* fix-audit-cluster-3, finding 11: a TEXT glyph, not an icon —
   * reads the 12px content floor (the sweep's minFont 11 '▾') */
  font-size: var(--tor-text-min);
  color: var(--color-text-muted);
  transition: transform var(--tor-motion-fast) var(--tor-ease-out);
}
.groupsel-caret.open {
  transform: rotate(180deg);
}
/* fix-audit-cluster-3, finding 6 (the ghost anchor): this block was
 * the pre-TorPopover hand-rolled placement (position:absolute;
 * top:calc(100%+4px); right:0) — inside the teleported .tor-pop panel
 * it ripped itself out of the popover's box, leaving a 26×26
 * padding-only ghost aligned to the trigger while the menu landed
 * ~140px left / ~38px low against the teleport ancestor. TorPopover
 * owns surface + anchor now: this is plain content (the .tor-pop
 * panel paints bg/border/radius/shadow and pads it). */
.groupsel-pop {
  display: flex;
  flex-direction: column;
  min-width: 160px;
}
.groupsel-item {
  display: flex;
  align-items: center;
  gap: 8px;
  border: 0;
  background: none;
  border-radius: var(--tor-radius-control);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
  text-align: left;
  padding: 6px 10px;
  cursor: pointer;
}
.groupsel-item:hover,
.groupsel-item:focus-visible {
  background: var(--color-control-bg-hover);
}
.groupsel-item.active {
  color: var(--color-intent-primary-text);
  background: var(--color-accent-bg-subtle);
}
.groupsel-item-icon {
  flex: none;
  color: var(--color-text-muted);
}
.groupsel-item.active .groupsel-item-icon {
  color: var(--color-intent-primary-text);
}
.groupsel-item-label {
  flex: 1;
}
.groupsel-check {
  flex: none;
  color: var(--color-intent-primary-text);
}
.quiet-toggle {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: var(--tor-control-h);
  padding: 0 12px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  /* S-C3 #10 (audit cluster 2, R0-a): a filled control — secondary is
   * the fill tier (L21); muted on a fill measured 3.95 dark */
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
  white-space: nowrap;
}
.quiet-toggle.on {
  color: var(--color-nav-item-text-active);
  background: var(--color-nav-item-bg-active);
}

/* ── THE FILTER CLUSTER (rp-controls' law, sticky against the list) ── */
.controls {
  position: sticky;
  top: 0;
  z-index: 10;
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  padding: var(--tor-space-2);
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-raised);
  container-type: inline-size;
}
.search {
  display: flex;
  align-items: center;
  gap: 6px;
  min-height: 32px;
}
.torfilter {
  flex: 1;
  min-width: 0;
  max-width: none;
}

/* the quick row + its touch-scroll law (rp-quick/rp-quick-scroll,
 * copied verbatim from the report's cluster — the chips row and the
 * pills share one scroller; Clear pins at the right end) */
.quick {
  display: flex;
  flex-wrap: nowrap;
  align-items: center;
  gap: 6px;
  min-width: 0;
}
/* THE FADE LAW (fix-report-overview, the owner: "Transisiton is only
 * needed when I can scroll it (only on mobile or with touch)"):
 * fine-pointer desktop WRAPS — every chip reachable, no
 * hidden-scrollbar trap, no decorative transparency; the touch
 * strip + fades live under (pointer: coarse) or the ≤640 tier, and
 * fade the edge that HOLDS MORE ('start' fades the RIGHT edge — the
 * old pair pointed the wrong way and dissolved the first chip). */
.quick-scroll {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  flex: 1 1 auto;
  min-width: 0;
}
@media (pointer: coarse), (max-width: 640px) {
  .quick-scroll {
    flex-wrap: nowrap;
    overflow-x: auto;
    scrollbar-width: none;
    scroll-snap-type: x proximity;
    -webkit-overflow-scrolling: touch;
    overscroll-behavior-x: contain;
    scroll-padding-left: 4px;
    scroll-padding-right: 24px;
  }
  .quick-scroll::-webkit-scrollbar {
    display: none;
  }
  .quick-scroll > * {
    scroll-snap-align: start;
  }
  .quick-scroll[data-scroll='start'] {
    mask-image: linear-gradient(to left, transparent 0, #fff 24px);
  }
  .quick-scroll[data-scroll='end'] {
    mask-image: linear-gradient(to right, transparent 0, #fff 24px);
  }
  .quick-scroll[data-scroll='middle'] {
    mask-image:
      linear-gradient(to right, transparent 0, #fff 24px),
      linear-gradient(to left, transparent 0, #fff 24px);
    mask-composite: intersect;
    -webkit-mask-composite: source-in;
  }
}
.quick-sep {
  flex: none;
  width: 1px;
  height: 18px;
  background: var(--color-border-subtle);
}
.rp-qbtn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 26px;
  padding: 1px 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  font-weight: 500;
  white-space: nowrap;
  flex: none;
  cursor: pointer;
}
.rp-qbtn:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.rp-qbtn.on {
  color: var(--color-intent-primary-text);
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
}
.rp-qclear {
  margin-left: auto;
  border: 0;
  background: none;
  color: var(--color-link-text);
  font: inherit;
  font-size: var(--tor-text-xs);
  white-space: nowrap;
  flex: none;
  cursor: pointer;
}
.rp-qclear:hover {
  text-decoration: underline;
}
/* the status row (the report's rp-statusrow): the row is the
 * TorStatusCounts scroll-host group now — nowrap + the scroller
 * come from the component's own rules (the ladder maxes at the
 * compact rung; scroll hosts never wrap); the fades live in the
 * coarse/640 block at the bottom (THE FADE LAW) */
.rp-statusrow {
  position: relative;
  display: flex;
  align-items: center;
  gap: 2px;
}

/* ── the list surface (rp-browser's law: rows on the pane, per-pane
 *     scroll, no card wrapper) ─────────────────────────────────────── */
.lscroll {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  overflow-x: hidden;
  overscroll-behavior: contain;
  scrollbar-width: thin;
}
.rows {
  list-style: none;
  margin: 0;
  padding: 4px 0;
}

/* THE CASE ROW = the report tree's leaf anatomy (TreeNodeRow's law):
 * status icon + letter at the arrow's x, markers, the two-line
 * main (name + mono identity), spacer, the numbers cluster; flat,
 * ~36px, no dividers; selection = the shared .tor-row-on band +
 * the status accent via --tor-row-accent (never color alone: the
 * icon shape and the letter both carry the status) */
.crow {
  display: flex;
  align-items: center;
  gap: 6px;
  min-height: 36px;
  width: 100%;
  padding: 0 12px 0 8px;
  border: 0;
  background: none;
  font: inherit;
  font-size: var(--tor-text-sm);
  color: var(--color-text-primary);
  text-align: left;
  cursor: pointer;
  user-select: none;
  min-width: 0;
  outline: none;
}
.crow:hover {
  background: var(--color-row-bg-hover);
}
/* the focus ring is .tor-ring-inset (tokens.css): the 1px inset ring
 * composes with the .tor-row-on selection bar in the shared layered
 * box-shadow — no local ring rule */
.sicon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: none;
  width: 18px;
  height: 18px;
}
.sicon-svg {
  display: inline-flex;
}
.ord {
  flex: none;
  min-width: 16px;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  text-align: center;
}
.leaf-marker {
  display: inline-flex;
  align-items: center;
  flex: none;
  margin-left: -2px;
  color: var(--color-text-muted);
}
.leaf-marker.flaky {
  /* flaky is the amber unstable family — never a broken-red (P1-4) */
  color: var(--tor-status-unstable-text);
}
.leaf-marker :deep(svg) {
  display: inline-flex;
}
.crow-main {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  /* fix round 2 P2 (the UX re-check): the name↔mono-identity gap
   * read as nearly touching on the desktop rows — one more step */
  gap: 2px;
}
.crow .label {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.crow-sub {
  color: var(--color-text-muted);
  /* fix-audit-cluster-3, finding 11 (the 12px floor, L13): the row's
   * full-identity subtitle is READING text (the case's fn:/id line —
   * the two-line law's second line), not auxiliary metadata — it
   * reads --tor-text-min, which stays 12px inside .tor-type-v1 too */
  font-size: var(--tor-text-min);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.row-badge {
  flex: none;
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 0 7px;
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-2xs);
  /* audit cluster 2 (R0-a): the badge chip paints the control-hover
   * fill — secondary is the fill tier (L21) */
  color: var(--color-text-secondary);
  background: var(--color-control-bg-hover);
  white-space: nowrap;
}
.row-badge.stale {
  color: var(--color-status-failed-text);
  border: 1px dashed var(--color-status-failed-border);
}
.crow-meta {
  flex: none;
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
  white-space: nowrap;
}

/* the tree's group rows (chevron + label; the run tree's branch law) */
.row.group {
  display: flex;
  align-items: center;
  gap: 4px;
  width: 100%;
  min-height: 36px;
  padding: 0 12px 0 8px;
  border: 0;
  background: none;
  font: inherit;
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
  font-weight: 500;
  text-align: left;
  cursor: pointer;
}
.row.group:hover {
  background: var(--color-row-bg-hover);
}
/* the group row's ring: the same .tor-ring-inset carrier */
.row-name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
:deep(.folded) {
  transform: rotate(-90deg);
}

/* ── THE VIRTUAL WINDOW's chrome (add-web-scale): the spacers are
 * inert height boxes (no content, no pointer events); the walk note
 * rides under the windowed rows while pages land — the scrollbar is
 * the interface, the Load-more button is dead */
.vpad {
  flex: none;
  pointer-events: none;
}
.walk-note {
  margin: 0;
  padding: var(--tor-space-2) 12px var(--tor-space-3);
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  text-align: center;
}

/* ── the RIGHT pane (rp-right's law: the bar, then the scrolling
 *     payload — detail or overview) ────────────────────────────────── */
.pane.right {
  display: flex;
  flex-direction: column;
  min-width: 0;
  min-height: 0;
  background: var(--color-bg-primary);
}
.rightbar-spacer {
  flex: 1;
}
.rightbar-sep {
  flex: none;
  width: 1px;
  height: 18px;
  margin: 0 2px;
  background: var(--color-border-subtle);
}
.pager-pos {
  min-width: 4ch;
  text-align: right;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.rightbody {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  overscroll-behavior: contain;
  scrollbar-width: thin;
}
/* the embedded detail wears the report detail body's own air (the
 * payload keeps its markup; the pane owns the chrome) */
.rightbody :deep(.cdetail) {
  padding: var(--tor-space-3) var(--tor-space-4) var(--tor-space-6);
}
/* the overview centers like the report's overview pane (a reading-
 * friendly cap, a dashboard — never a full-bleed table) */
.rightbody :deep(.overview) {
  max-width: 1080px;
  margin: 0 auto;
  padding: var(--tor-space-4) var(--tor-space-5) var(--tor-space-6);
}

/* P1-5 → S5: the full-size rung is TorFullscreen — the primitive owns
 * the panel anatomy (surface, header, close); only the CONTENT's
 * scrolling column stays here */
.case-fullsize-body {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  overscroll-behavior: contain;
}
.case-fullsize-body :deep(.cdetail) {
  padding: var(--tor-space-3) var(--tor-space-4) var(--tor-space-6);
}

/* ══ THE COMPACT TIER (≤640 — the report's phone laws) ═══════════════ */
@media (max-width: 640px) {
  /* the owner's density + letter + end-truncation laws (the report
   * tree's compact block, the same three trades): rows 36 → 30px, the
   * icon island hides (TorStatusLetter's letter is the glyph), long
   * names clip the FRONT (direction rtl + a plaintext child keeps
   * the tail visible — the full name stays in the title) */
  .crow {
    min-height: 30px;
    padding-right: 8px;
  }
  .crow .sicon {
    width: 16px;
  }
  .crow .sicon :deep(.preact-island) {
    display: none; /* the letter is the glyph on this tier */
  }
  .crow .ord {
    min-width: 14px;
  }
  .crow .label,
  .crow .crow-sub {
    direction: rtl;
    text-align: left;
  }
  .crow .end-bidi {
    unicode-bidi: plaintext;
  }
  .row.group {
    min-height: 30px;
    padding-right: 8px;
  }
  .headrow {
    min-height: 40px;
    padding: 2px var(--tor-space-1);
    gap: var(--tor-space-1);
  }
  .ovbtn {
    min-height: 36px;
    padding: 2px 8px;
  }
  .title {
    font-size: var(--tor-text-sm);
  }
  .subtitle {
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .controls {
    padding: var(--tor-space-1) var(--tor-space-2);
    gap: var(--tor-space-1);
  }
  /* the status row's tier law: swipe padding only — the scroll
   * geometry comes from the group component; the FADES live in the
   * coarse/640 block below (THE FADE LAW) */
  .rp-statusrow {
    scroll-padding-right: 24px;
  }
}

/* THE STATUS ROW'S FADE LAW (fix-report-overview): the fades mark
 * the edge with more ONLY where a finger can actually swipe
 * ((pointer: coarse) or the ≤640 tier); fine-pointer desktop gets no
 * decorative transparency. The pair fades the edge that HOLDS MORE
 * ('start' fades the RIGHT edge — the old pair pointed the wrong
 * way and dissolved the row's first chip at scroll-0). */
@media (pointer: coarse), (max-width: 640px) {
  .rp-statusrow {
    scroll-snap-type: x proximity;
  }
  .rp-statusrow > * {
    scroll-snap-align: start;
  }
  .rp-statusrow[data-scroll='start'] {
    mask-image: linear-gradient(to left, transparent 0, #fff 20px);
  }
  .rp-statusrow[data-scroll='end'] {
    mask-image: linear-gradient(to right, transparent 0, #fff 20px);
  }
  .rp-statusrow[data-scroll='middle'] {
    mask-image:
      linear-gradient(to right, transparent 0, #fff 20px),
      linear-gradient(to left, transparent 0, #fff 20px);
    mask-composite: intersect;
    -webkit-mask-composite: source-in;
  }
}
</style>

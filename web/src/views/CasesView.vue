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
 *    anatomy (TreeItemIcon, the two-line name/mono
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
 *
 * THE PAGE ANATOMY (add-ui-page-anatomy task 3.A2): the pane head is
 * TorPaneHeader level 1 (the two rows: the Overview verb, the live
 * dot, the Show hidden toggle or its ⋯; the h1 with its count and
 * meta), the filter cluster is TorFilterBar (search, quick with the
 * Group by control at its right end, status), and both windows' rows are
 * TorListRow (the case recipe: status, index, title over meta and
 * counts). The hand rules those replaced are gone (L27, L28, L30,
 * L34 over this file's reach).
 *
 * THE LIST IS ONE TAB STOP (openspec refine-shell-and-tables, UX34; the
 * walk is lib/listWalk), flat or tree: the stop is the open verb of the row
 * last focused, else of the first; the arrows, Home and End walk the loaded
 * rows, mounted or not, a tree's branch heads among them; on a head right
 * opens and left closes. Left and right on a case row do nothing: the pane
 * pages its own cases.
 */
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api, storedKey } from '@/api/client'
import type { CaseItem, Counts, ListEnvelope } from '@/api/types'
import { relTime } from '@/lib/format'
import { useSpaceNav } from '@/lib/spaceNav'
import { isSafeQueryKey } from '@/lib/chromeFlags'
import { errorText, failureKind } from '@/lib/errorText'
import { useErrorCopy } from '@/composables/useErrorCopy'
import { flakyShare, healthRank } from '@/lib/caseHealth'
import { useViewport } from '@/lib/viewport'
import { useVirtualList, isTailAppend } from '@/lib/virtualList'
import { focusWalkKey, headArrow, useListWalk, walkMove, walkTarget, windowParts } from '@/lib/listWalk'
import { useScrollFades } from '@/composables/useScrollFades'
import { useWheelSideways } from '@/composables/useWheelSideways'
import { useSplitWidth } from '@/composables/useSplitWidth'
import { PreactIsland } from '@/lib/preactIsland'
import { TreeItemIcon } from '@allurereport/web-components/core'
import RefreshStaleNote from '@/components/RefreshStaleNote.vue'
import TorSkeleton from '@/components/ui/TorSkeleton.vue'
import TorFilter from '@/components/filter/TorFilter.vue'
import TorFilterQuickChips from '@/components/filter/TorFilterQuickChips.vue'
import TorErrorState from '@/components/ui/TorErrorState.vue'
import TorEmptyState from '@/components/ui/TorEmptyState.vue'
import TorIcon from '@/components/ui/TorIcon.vue'
import type { PickerGroup } from '@/lib/filterContexts'
import { parseLevels } from '@/lib/groupDims'
import TorSheet from '@/components/ui/TorSheet.vue'
import TorSplitDivider from '@/components/ui/TorSplitDivider.vue'
import CaseOverview from '@/components/case/CaseOverview.vue'
import TorStatusCount from '@/components/ui/TorStatusCount.vue'
import TorStatusCounts from '@/components/ui/TorStatusCounts.vue'
import CaseDetailView from '@/views/CaseDetailView.vue'
import TorToolbarMore from '@/components/ui/TorToolbarMore.vue'
import type { TorToolbarMoreItem } from '@/components/ui/torToolbarMore.types'
import TorGroupLevels from '@/components/filter/TorGroupLevels.vue'
import TorLiveDot from '@/components/ui/TorLiveDot.vue'
import TorNewItemsPill from '@/components/ui/TorNewItemsPill.vue'
import TorFullscreen from '@/components/ui/TorFullscreen.vue'
import TorPaneHeader from '@/components/ui/TorPaneHeader.vue'
import TorFilterBar from '@/components/ui/TorFilterBar.vue'
import TorListRow from '@/components/ui/TorListRow.vue'
import type { TorListRowSlot } from '@/components/ui/torListRow.types'
import type { MetaLineItem } from '@/components/ui/torPageHeader.types'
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
  const q = new Map<string, string>()
  for (const [k, v] of Object.entries({ ...route.query, ...patch })) {
    if (v !== undefined && v !== '' && isSafeQueryKey(k)) q.set(k, String(v))
  }
  router.replace({ query: Object.fromEntries(q) })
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
/** the load failure, kept as THROWN (an ApiError carries its status): the
 *  error state's copy is derived BY FAILURE KIND (`errorCopy`, the landed
 *  table through `useErrorCopy` — fix-error-copy-by-kind-everywhere); the
 *  stale note over kept rows reads the server's message alone (R5) */
const { failure: error, copy: errorCopy } = useErrorCopy('Test cases unavailable')
/** THE SERVER REFUSES THE FILTER TEXT (openspec simplify-filter-field, R5):
 *  asking again cures nothing, so the state offers Edit and Clear, and
 *  nothing that answers another filter stays beside it: rows, the count, the
 *  status counts, the overview. A live event asks nothing already: the merge
 *  needs loaded rows */
const refused = computed(() => failureKind(error.value) === 'filter')
const filterField = ref<InstanceType<typeof TorFilter> | null>(null)
function editFilter() {
  filterField.value?.focus()
}
/** the verbs leave with the state: by keyboard focus lands on the field's
 *  input; a pointer Clear focuses nothing (a phone would open its keyboard
 *  over the rows the reader asked for). The quick filters, the status picks
 *  and the grouping stand under other keys and stay */
function clearFilter(e: MouseEvent) {
  if (e.detail === 0) filterField.value?.focus()
  patchQuery({ filter: undefined, saved: undefined })
}
/** the stale note's reason: the server's message, exactly what `.message` gave */
const staleReason = computed(() => (error.value === null || error.value === '' ? '' : errorText(error.value).message))
const staleDays = ref(30)
let seq = 0
let loadedProject = ''
/** the project whose list has answered once ('' = none, or its rows were
 *  dropped): until then no number and no sentence stands for the list
 *  (openspec fix-loading-states, R1) */
const answeredFor = ref('')
const answered = computed(() => answeredFor.value === project.value)
/** unread and still being read; a failed first read is the error state's */
const counting = computed(() => !answered.value && !error.value)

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
    answeredFor.value = project.value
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
    // pattern); a walk another project owns is dropped, and so are the rows
    // under a refused filter: they answer another one
    if (loadedProject !== project.value || failureKind(err) === 'filter') {
      cases.value = []
      total.value = 0
      answeredFor.value = ''
    }
    error.value = err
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
// the pointer, asked once (`matches` follows the device), as TestRunTable's
const coarsePointer = typeof window === 'undefined' ? undefined : window.matchMedia?.('(pointer: coarse)')
const {
    start: vStart,
    end: vEnd,
    measure: vMeasure,
    reset: vReset,
    scrollToIndex: vScrollToIndex,
    isVisible: vIsVisible,
    slots: vSlots,
} = useVirtualList({
    container: listScrollEl,
    count: computed(() => (tree.value ? treeRows.value.length : healthSorted.value.length)),
    // the .crow/.group row PITCH as measured on the journey viewports at
    // 390, 820 and 1440 (the hanging two-line .crow is 43.73px: its two
    // lines at the table's leading plus TorListRow's 4px inset above and
    // below, the fix round's P1-1; the hand row measured 38, and the old
    // 34 estimate made deep-scroll windows drift ~12% ahead of the true
    // row — coverage held, the ordinals ran long into unmeasured rows);
    // measured rows replace the estimate as they mount. Under a coarse
    // pointer TorListRow stands 45 (openspec fix-touch-rest, R7)
    estimate: () => (coarsePointer?.matches ? 45 : 44),
})

// ── THE WALK (refine-shell-and-tables R10 to R13) ────────────────────────
/** one key per row in reading order: a case's id (flat and tree alike, so
 *  the row last focused holds across the two), a branch head's path */
const treeKey = (r: TreeRow) => (r.kind === 'group' ? `g:${r.path}` : r.leaf!.id)
const walkKeys = computed(() =>
  tree.value ? treeRows.value.map(treeKey) : healthSorted.value.map((c) => c.id),
)
const { stop: tabStop, remember } = useListWalk(() => `cases:${project.value}`, () => walkKeys.value)

/** what renders: the room above, the window's rows (and the stop's row
 *  outside it, a gap between: Tab enters at it wherever the list is
 *  scrolled, and the window never takes the focus away with its row), the
 *  room below */
const windowed = computed(() =>
  windowParts(vSlots(tabStop.value === null ? [] : [walkKeys.value.indexOf(tabStop.value)])),
)
const windowedRows = computed(() =>
  windowed.value.body.map((s) =>
    s.pad !== undefined
      ? { key: s.pad, height: s.height, index: -1, c: undefined }
      : { key: healthSorted.value[s.index]!.id, height: 0, index: s.index, c: healthSorted.value[s.index]! },
  ),
)

/** the heads of the branches a tree row stands in, nearest first */
function headsOf(index: number): string[] {
  if (!tree.value) return []
  const heads: string[] = []
  let depth = treeRows.value[index]?.depth ?? 0
  for (let i = index - 1; i >= 0 && depth > 0; i--) {
    const r = treeRows.value[i]!
    if (r.kind === 'group' && r.depth < depth) {
      heads.push(treeKey(r))
      depth = r.depth
    }
  }
  return heads
}

function rememberRow(index: number) {
  const key = walkKeys.value[index]
  if (key !== undefined) remember(key, headsOf(index))
}

/** the walk reaches a row: it becomes the stop, so it is mounted, then
 *  focused (the browser brings it into view) */
async function walkTo(key: string) {
  remember(key, headsOf(walkKeys.value.indexOf(key)))
  await nextTick()
  focusWalkKey(listScrollEl.value, key)
}

/** the arrows, Home and End on a row; on a branch head right and left too.
 *  Enter and Space stay the open verb's own (a button's click) */
function onRowKeydown(e: KeyboardEvent, index: number) {
  const r = tree.value ? treeRows.value[index] : undefined
  if (r?.kind === 'group') {
    const arrow = headArrow(e, !foldedGroups.value.has(r.path))
    if (arrow) {
      e.preventDefault()
      if (arrow === 'toggle') toggleFold(r.path)
      return
    }
  }
  const move = walkMove(e)
  if (!move) return
  e.preventDefault()
  const to = walkTarget(walkKeys.value, walkKeys.value[index]!, move)
  if (to !== null) void walkTo(to)
}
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
/** the tree's windowed rows (groups + leaves — the flattened rows) */
const windowedTreeRows = computed(() =>
  windowed.value.body.map((s) =>
    s.pad !== undefined
      ? { key: s.pad, height: s.height, index: -1, r: undefined }
      : { key: treeKey(treeRows.value[s.index]!), height: 0, index: s.index, r: treeRows.value[s.index]! },
  ),
)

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
  /** TorIcon registry name (P1-4: the run's toolbar vocabulary —
   *  flaky is Allure's bomb mark, failing the alert ring — never a
   *  close ×; fix-icon-consistency 2.5: one path, the pill's icon is
   *  always a registry name, never a raw icon id) */
  icon?: string
  pred: string
  title: string
}

const QUICK_FILTERS: QuickFilter[] = [
  {
    key: 'failing',
    // design 5: a quick filter is a BUTTON LABEL in sentence case, and
    // takes the report's word where the concept is shared: the report's
    // "Failures" is the exact {failed, broken} status set, which is
    // this pill's predicate on the case's latest status
    label: 'Failures',
    icon: 'alert',
    pred: 'current_status=in=(failed,broken)',
    title: 'cases whose latest run failed or broke (the last-fails ask)',
  },
  { key: 'flaky', label: 'Flaky', icon: 'flaky', pred: 'flaky==true', title: 'cases that ever disagreed in the trailing window' },
  { key: 'muted', label: 'Muted', icon: 'bell-off', pred: 'muted==true', title: 'cases with an active mute' },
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
/** the histogram and the project it counts: after a switch the former
 *  project's numbers are not this one's */
const counted = ref<{ project: string; data: Record<string, number> } | null>(null)
const serverCounts = computed(() => (counted.value?.project === project.value ? counted.value.data : null))
let countsSeq = 0

async function fetchStatusCounts() {
  const mySeq = ++countsSeq
  const asked = project.value
  try {
    const params: Record<string, string | undefined> = {}
    if (countsFilter.value) params.filter = countsFilter.value
    if (showHidden.value) params.show = 'hidden'
    const env = await api<{ data: Record<string, number> }>(
      `/api/v1/projects/${asked}/testcases/counters`,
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
      counted.value = { project: asked, data: d as Record<string, number> }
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

/** the pills state a number once the server's counters or the list has
 *  answered; a read that failed leaves them without one */
const countsKnown = computed(() => !!serverCounts.value || answered.value)
const countsUnread = computed(() => !countsKnown.value && !!error.value)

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

/** the top row's ⋯ at the compact tier (L33: the one TorToolbarMore
 *  of this header). The Group by control lives in the filter bar's
 *  quick slot at EVERY tier (design 2), so the menu holds the one
 *  toggle the top row carries when wide (design 5: sentence case, one
 *  aria-pressed shape: THE LABEL NEVER FLIPS, the state rides `on`
 *  alone, the Test runs precedent, TestRunsView.vue:955) */
const toolbarMore = computed<TorToolbarMoreItem[]>(() => [
  {
    key: 'show-hidden',
    label: 'Show hidden',
    icon: 'eye',
    on: showHidden.value,
    title: 'Hidden cases stay out of the list and their stats; maintainers can list them here (the server role-gates the view)',
    testid: 'more-show-hidden',
    action: () => setShowHidden(!showHidden.value),
  },
])

/** THE COUNT LINE (add-ui-page-anatomy task 3.A2, design 5 and L34):
 *  the total through the header's `count` ("42 test cases", the
 *  two-word copy law, pluralize's), then the breakdown as the header's
 *  `meta` facts: the muted count, the stale count, and THE WALK
 *  HONESTY (add-web-scale): the "N of M" progress rides the meta line
 *  while pages still land. The count row stays server-true; the
 *  Load-more button is dead */
const countMeta = computed<MetaLineItem[]>(() => [
  mutedCount.value ? `${mutedCount.value.toLocaleString()} muted` : false,
  staleCount.value ? `${staleCount.value.toLocaleString()} not seen in ${staleDays.value}d` : false,
  walking.value && hasMore.value ? `loading ${rawRows.value.length.toLocaleString()} of ${total.value.toLocaleString()}` : false,
])

/** THE ROW RECIPE (TorListRow's `lines`, the chapter's binding): the
 *  status letter, the index and the name on line 1; the fn: line with
 *  the counts on line 2. The case order kept (the run tree's leaf
 *  anatomy): status, index, title, meta; the name over the fn: line at
 *  every tier, the host's two-line assignment (design 2) */
const CASE_LINES: readonly (readonly TorListRowSlot[])[] = [['status', 'id', 'title'], ['meta', 'counts']]
/** the package tree's branch row: the chevron and the name, one line */
const GROUP_LINES: readonly (readonly TorListRowSlot[])[] = [['title']]

/** the window's measure ref lands on the TorListRow INSTANCE (a
 *  component root); the virtual list measures the element (A1's
 *  TestRunTable does the same unwrap) */
function rowNode(el: unknown): HTMLElement | null {
  const node = (el as { $el?: unknown } | null)?.$el ?? el
  return node instanceof HTMLElement ? node : null
}

function share(c: CaseItem): number {
  return flakyShare(c)
}

// ── THE ONE GROUP BY CONTROL (openspec unify-defects-runs-look, task 3.3,
// Q2): TorGroupLevels on the surface's own dimension — Test case: Package,
// the ceiling one level — mapping the levels grammar onto the view's OWN
// URL law (?view=tree, which every deep link and pin keeps): zero levels
// read the flat list, one level the package tree. The hand popover
// (span.groupsel, its menu and groupMenuOpen) retires with it
const CASE_GROUPS: PickerGroup[] = [
  {
    key: 'testcase',
    label: 'Test case',
    fields: [{ key: 'package', name: 'Package', kind: 'enum' }],
  },
]
function onGroupLevels(v: string) {
  setTree(parseLevels(v).length > 0)
}

/* THE COMPACT TIER (unify-defects-runs-look, design 5, N10; the UI
 * pre-review's F1): the control's compact form (the None chip kept, the
 * add button's WORD dropped alone) while the view's root is under 640px
 * — MEASURED, as the registry's host does: at 390 and 360 the phone
 * reads "Group by: None [+]", never the word */
const casesCompact = ref(false)
/** the one grouping control's props: it stands in one of two places by
 *  the tier (leading the quick row below 1024, trailing it from 1024 up) */
const grouping = computed(() => ({
  modelValue: tree.value ? 'package' : '',
  groups: CASE_GROUPS,
  maxLevels: 1,
  compact: casesCompact.value,
  quickChips: false,
  testid: 'cases-grouping',
}))
let casesRo: ResizeObserver | undefined
onMounted(() => {
  const node = splitEl.value
  if (!node) return
  casesCompact.value = node.clientWidth > 0 && node.clientWidth < 640
  if (typeof ResizeObserver === 'undefined') return
  casesRo = new ResizeObserver(() => {
    casesCompact.value = node.clientWidth > 0 && node.clientWidth < 640
  })
  casesRo.observe(node)
})
onBeforeUnmount(() => casesRo?.disconnect())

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
useWheelSideways(quickRowEl)
/** the strip's fade width: what is revealed stands clear of it */
const QUICK_FADE_PX = 24
/** bring the span from `first` to `last` clear of the strip's fades. The
 *  strip alone moves (PaneTabStrip's reveal), never the page */
function revealInQuick(first: Element, last: Element) {
  const strip = quickRowEl.value
  if (wide.value || !strip || strip.scrollWidth <= strip.clientWidth) return
  const box = strip.getBoundingClientRect()
  const start = first.getBoundingClientRect().left - box.left - QUICK_FADE_PX
  const end = last.getBoundingClientRect().right - box.right + QUICK_FADE_PX
  const past = end > 0 ? Math.min(end, start) : Math.min(0, start)
  if (past !== 0) strip.scrollBy?.({ left: past, behavior: 'instant' })
}
/** the filter control last clicked in the strip, and whether the address
 *  still stands as that press left it. Heard natively: a template handler
 *  would stamp the event, and under a frozen clock Vue then drops the
 *  control's own */
let clicked: Element | null = null
let clickedLast = false
let ownChange = false
function onQuickClick(e: Event) {
  clicked = (e.target as Element).closest('button[aria-pressed]')
  clickedLast = ownChange = true
  // two turns: a saved chip writes the address one turn after its click, and
  // the tap's blur may commit a value being edited in the field in the same
  setTimeout(() => setTimeout(() => (ownChange = false)))
}
// a change in those turns is the press's own; a later one, by any road (a
// tap, a key, Back), is another's
watch(() => route.fullPath, () => {
  clickedLast = ownChange
})
/** AN ACTIVE QUICK FILTER STAYS IN SIGHT (simplify-phone-lists R2). Below
 *  1024 the grouping leads the strip and Clear narrows it, so the chip the
 *  reader pressed would stand under the fade, and nothing else on the page
 *  names it. With no filter on the strip opens at its start */
function revealActiveQuick() {
  const row = quickRowEl.value
  // a press moves nothing from under the finger: the filter control last
  // clicked in the strip is followed alone, while it is on, or just pressed
  // off beside another filter. Turned off from elsewhere (Clear, the field),
  // or once the page changes by another road, it is let go
  const follow = clickedLast || clicked?.getAttribute('aria-pressed') === 'true'
  if (clicked && follow && anyFilterActive.value && row?.contains(clicked)) return revealInQuick(clicked, clicked)
  // the pills first: nothing else on the page names them. Else a pressed
  // saved chip: on a phone the field folds its condition away
  let on = row?.querySelectorAll('.rp-qbtn.on')
  if (!on?.length) on = row?.querySelectorAll('.tqc-chip.pressed')
  const first = on?.[0]
  const last = on?.[on.length - 1]
  if (first && last) revealInQuick(first, last)
}
/** a control the KEYBOARD reaches is revealed whole (the browser leaves one
 *  that shows about 32px where it is); a press moves nothing under the
 *  finger */
function onQuickFocus(e: FocusEvent) {
  const at = e.target as HTMLElement
  if (at.matches(':focus-visible')) revealInQuick(at, at)
}
// Clear arriving narrows the strip and the saved chips widen it, so the
// sizes are watched beside the filters
let quickRo: ResizeObserver | undefined
onMounted(() => {
  quickRowEl.value?.addEventListener('click', onQuickClick, true)
  if (typeof ResizeObserver !== 'undefined' && quickRowEl.value) {
    quickRo = new ResizeObserver(revealActiveQuick)
    quickRo.observe(quickRowEl.value)
    for (const child of quickRowEl.value.children) quickRo.observe(child)
  }
  revealActiveQuick()
})
onBeforeUnmount(() => quickRo?.disconnect())
watch(() => [filter.value, ...QUICK_FILTERS.map((f) => pillOn(f.key))].join(), revealActiveQuick, { flush: 'post' })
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
    data-testid="cases-view"
    :data-split="wide ? 'on' : undefined"
  >
    <!-- ── the LEFT pane: the tests, in the run view's anatomy ─────── -->
    <aside class="pane list">
      <!-- THE PANE HEAD on TorPaneHeader level 1 (add-ui-page-anatomy
           task 3.A2; design 2's TWO ROWS, the master's form): the TOP
           row holds the Overview verb in `nav` at the left, the one
           live dot and the controls at the right; the TITLE row beneath
           holds the h1 with its count ("42 test cases") and the
           breakdown as meta facts (L34: no hand count line). The
           "Show hidden" toggle stays on the top row at the wide tiers
           and is the one item of the top row's TorToolbarMore at the
           compact tier (design 2); the Group by control rides the
           filter bar's quick slot at every tier. The surface's chrome
           (the raised background, the rule under the head) is the
           host's: this wrapper. -->
      <div class="head">
        <TorPaneHeader
          :level="1"
          title="Test cases"
          :count="refused || !answered ? undefined : { n: total, noun: 'test case' }"
          :counting="counting"
          :unread="!answered && !!error"
          :meta="countMeta"
          data-testid="cases-head"
        >
          <template #nav>
            <button
              type="button"
              class="tor-pane-header-verb tor-hit"
              data-testid="cases-overview-btn"
              title="Show the cases overview"
              @click="onOverviewButton"
            >
              <span>Overview</span>
            </button>
          </template>
          <template #actions>
            <!-- THE ONE LIVE DOT (S5, §8.5): the SSE connection's state
                 on the list pane's head: spring pulse = live, muted =
                 retrying; no second dot anywhere on the surface. The
                 primitive's `live` prop is a boolean; the connection
                 is the store's five states, so the dot rides the
                 actions slot with its own state (the registry's
                 precedent, ledgered for the primitive's owner) -->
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
            <button
              v-else
              class="quiet-toggle tor-hit"
              :class="{ on: showHidden }"
              type="button"
              :aria-pressed="showHidden"
              :title="showHidden ? 'Hidden cases are in the list and their stats' : 'Hidden cases stay out of the list and their stats; maintainers can list them here (the server role-gates the view)'"
              data-testid="cases-show-hidden"
              @click="setShowHidden(!showHidden)"
            >
              <TorIcon
                name="eye"
                :size="14"
              />
              Show hidden
            </button>
          </template>
        </TorPaneHeader>
      </div>

      <!-- THE FILTER BAR on TorFilterBar (add-ui-page-anatomy task 3.A2,
           R-U2; the report's order: SEARCH, then QUICK, then STATUS),
           sticky against the list. The chrome (the raised surface, the
           rule, the sticky posture, the container query) is the host's:
           this wrapper. The Group by control rides `quick` ("Group by:
           Flat", design 5) at every tier, at the row's right end. -->
      <div class="controls">
        <TorFilterBar label="Filter test cases">
          <template #search>
            <TorFilter
              ref="filterField"
              class="torfilter"
              context="cases"
              :filter="filter"
              placeholder="Search: words, milestone:v1.2"
              label="Search test cases (words match names; key:value tokens match the case fields)"
              @update:filter="(v) => onQuickPatch({ filter: v })"
            />
          </template>
          <template #quick>
            <!-- the quick chips and the pills share one scroller with the
                 touch-scroll law; Clear pins at the right end. Below 1024
                 the grouping leads inside it (simplify-phone-lists R2) -->
            <div
              ref="quickRowEl"
              class="quick-scroll"
              :data-scroll="quickFade"
              data-testid="list-quick-row"
              @focusin="onQuickFocus"
            >
              <TorGroupLevels
                v-if="!wide"
                v-bind="grouping"
                @update:model-value="onGroupLevels"
              />
              <TorFilterQuickChips
                context="cases"
                :filter="filter"
                :saved="savedId"
                @update:filter="(v) => onQuickPatch({ filter: v })"
                @update:saved="(v) => onQuickPatch({ saved: v })"
              />
              <button
                v-for="f in QUICK_FILTERS"
                :key="f.key"
                class="rp-qbtn tor-hit"
                type="button"
                :class="{ on: pillOn(f.key) }"
                :aria-pressed="pillOn(f.key)"
                :title="f.title"
                :data-testid="`pill-${f.key}`"
                @click="togglePill(f.key)"
              >
                <!-- P1-4: the run's toolbar icon vocabulary — the status
                     glyph (alert/bomb), never a close × on a toggle -->
                <TorIcon
                  v-if="f.icon"
                  :name="f.icon"
                  :size="12"
                />
                <span class="rp-qbtn-text">{{ f.label }}</span>
              </button>
            </div>
            <button
              v-if="anyFilterActive"
              type="button"
              class="rp-qclear tor-hit"
              data-testid="cases-clear-filters"
              @click="clearAllFilters"
            >
              Clear
            </button>
            <!-- THE ONE GROUP BY CONTROL (openspec unify-defects-runs-look,
                 task 3.3, Q2): TorGroupLevels on the surface's own
                 dimension (Test case: Package, the ceiling one level),
                 the grammar mapped onto ?view=tree — zero levels the flat
                 list, one level the package tree. The hand popover
                 retires. From 1024 up it trails the row, here; below it
                 leads the scroller above -->
            <TorGroupLevels
              v-if="wide"
              v-bind="grouping"
              @update:model-value="onGroupLevels"
            />
          </template>
          <template
            v-if="!refused"
            #status
          >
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
                class="rp-sbtn rp-sbtn-total tor-hit"
                :class="{ on: !statusSet.size }"
                :aria-pressed="!statusSet.size"
                :disabled="!countsKnown"
                :title="!countsKnown ? (countsUnread ? 'Total' : 'Total, loading') : `${(serverCounts?.total ?? total).toLocaleString()} test cases in this match set${anyFilterActive ? ' (under the active filters)' : ''}`"
                data-testid="case-status-total"
                @click="clearStatus"
              >
                <TorStatusCount
                  status="total"
                  :count="countsKnown ? serverCounts?.total ?? total : undefined"
                  :unread="countsUnread"
                />
              </button>
              <button
                v-for="s in STATUS_BUTTONS"
                :key="s.key"
                type="button"
                class="rp-sbtn tor-hit"
                :class="[s.key, { on: statusSet.has(s.key) }]"
                :aria-pressed="statusSet.has(s.key)"
                :disabled="!countsKnown || !statusCounts[s.key]"
                :title="!countsKnown ? (countsUnread ? s.label : `${s.label}, loading`) : `${statusCounts[s.key].toLocaleString()} test case${statusCounts[s.key] === 1 ? '' : 's'} currently ${s.label.toLowerCase()}${serverCounts ? '' : ': counting the loaded rows so far'}`"
                :data-testid="`case-status-${s.key}`"
                @click="toggleStatus(s.key)"
              >
                <TorStatusCount
                  :status="s.key"
                  :count="countsKnown ? statusCounts[s.key] : undefined"
                  :unread="countsUnread"
                />
              </button>
            </TorStatusCounts>
          </template>
        </TorFilterBar>
      </div>

      <RefreshStaleNote
        v-if="errorCopy && cases.length"
        subject="the case list"
        :reason="staleReason"
        @retry="fetchCases()"
      />

      <!-- the list surface: rows directly on the pane (the report's
           browser law — no card wrapper), per-pane scroll -->
      <TorSkeleton
        v-if="loading && (!cases.length || !answered)"
        shape="rows"
      />
      <TorErrorState
        v-else-if="errorCopy && !cases.length"
        :message="errorCopy.message"
        :guidance="errorCopy.guidance"
        :correlation-id="errorCopy.correlationId"
        @retry="fetchCases()"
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
        v-else-if="!healthSorted.length"
        :title="anyFilterActive ? 'No test cases match these filters' : 'No test cases yet'"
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
             run view's leaf: status icon, two-line name/mono
             identity, markers, numbers). The spacers sit OUTSIDE the
             <ul> (its children are li's only). -->
        <template v-if="!tree">
          <div
            class="vpad"
            :style="{ height: `${windowed.lead}px` }"
            aria-hidden="true"
          />
          <ul class="rows">
            <!-- THE CASE ROW on TorListRow (add-ui-page-anatomy task 3.A2,
                 D5; L30): the status letter, the index and the name on
                 line 1, the fn: line with the counts on line 2 (the
                 chapter's binding, CASE_LINES); the row HANGS
                 (TorListRow's `hang`, the fix round's P1-1): the
                 status and the index form a lead column over both
                 lines, so the fn: line starts under the name and the
                 status column reads down the list; the pitch is the
                 primitive's (38px floor and its inset). The selection
                 is the primitive's (the shared .tor-row-on band + the
                 status accent through the --tor-row-accent custom
                 property, never colour alone:
                 the icon shape and the status name both carry the
                 status). THE OPEN VERB: one stretched button covers
                 both lines (one click target, one inset ring); it sits
                 in the TITLE part (line 1, after the name) and is not
                 clipped by it: the title part has overflow: hidden but
                 no position, so the absolutely positioned button's
                 containing block is the row (position: relative), and
                 an overflow clips only descendants whose containing
                 block it is or lies inside; the click rides the row
                 root beneath it (a click anywhere on the row, the
                 button's included, opens the case: the shell's
                 push-or-replace route law, never a static href, the
                 registry's precedent). THE FLAKY GLYPH rides the
                 COUNTS, never the lead (the second fix round's P1):
                 the lead is a per-row `auto` grid column, so a glyph
                 in it shifts that row's index and name about 14px
                 right of the column; in the counts it is the first
                 child beside "N runs · ago", our TreeItemInfo
                 (Allure's trailing info, flaky before the duration) -->
            <template
              v-for="{ key, height, index, c } in windowedRows"
              :key="key"
            >
              <li
                v-if="!c"
                aria-hidden="true"
                :style="{ height: `${height}px` }"
              />
              <TorListRow
                v-else
                :ref="(el) => vMeasure(index, rowNode(el))"
                class="crow"
                :selected="c.id === selectedCase"
                :lines="CASE_LINES"
                hang
                :style="{ '--tor-row-accent': `var(--color-status-${c.currentStatus || 'unknown'}-text)` }"
                :data-case-row="c.id"
                :title="`${caseLabel(c)} · ${c.fullName || c.stableKey}${c.muted ? ' · muted' : ''}${c.stale ? ` · not seen in ${staleDays} days` : ''}`"
                @click="openCase(c.id)"
                @keydown="onRowKeydown($event, index)"
                @focusin="rememberRow(index)"
              >
                <template #status>
                  <span class="sicon">
                    <PreactIsland
                      class="sicon-svg"
                      :comp="TreeItemIcon"
                      :island-props="{ status: c.currentStatus || 'unknown' }"
                    />
                  </span>
                </template>
                <template #id>
                  <!-- the index is the eye's place-keeper, not a fact of
                       the case: out of the row's accessible name (the
                       hand row's aria-hidden on its ordinal, kept) -->
                  <span
                    class="ord tor-nums"
                    aria-hidden="true"
                  >{{ index + 1 }}</span>
                </template>
                <template #title>
                  <span class="label"><span class="end-bidi">{{ caseLabel(c) }}</span></span>
                  <button
                    class="crow-open tor-ring-inset"
                    type="button"
                    :aria-label="`Open ${caseLabel(c)}`"
                    :tabindex="tabStop === c.id ? 0 : -1"
                    :data-walk="c.id"
                  />
                </template>
                <template #meta>
                  <span
                    class="crow-sub tor-mono"
                    :title="c.fullName || c.stableKey"
                  ><span class="end-bidi">{{ caseSubtitle(c) }}</span></span>
                  <span
                    v-if="c.muted"
                    class="row-badge"
                    title="An active mute suppresses this case's failures"
                  ><TorIcon
                    name="bell-off"
                    :size="12"
                  /> muted</span>
                  <span
                    v-if="c.stale"
                    class="row-badge stale"
                    :title="`Not seen in a run within the project's stale window (${staleDays} days)`"
                  >{{ staleDays }}d</span>
                </template>
                <template #counts>
                  <!-- the flaky glyph leads the counts (TreeItemInfo's
                       order: flaky, then the duration); the lead is the
                       status and the index alone -->
                  <span
                    v-if="c.flaky"
                    class="leaf-marker flaky"
                    :title="`Flaky (retries disagreed in the trailing window: ${Math.round(share(c) * 100)}%)`"
                  >
                    <TorIcon
                      name="flaky"
                      :size="12"
                    />
                  </span>
                  <span class="crow-meta tor-nums">{{ c.runs }} run{{ c.runs === 1 ? '' : 's' }}<template v-if="c.lastSeen"> · {{ relTime(c.lastSeen) }}</template></span>
                </template>
              </TorListRow>
            </template>
          </ul>
          <div
            class="vpad"
            :style="{ height: `${windowed.tail}px` }"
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
            :style="{ height: `${windowed.lead}px` }"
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
                 flat list's stable ids). Every row, branch or leaf, is
                 a TorListRow (L30): the branch wears the one-line
                 recipe (chevron + name), the leaf the case recipe,
                 indented by its depth through the row's own padding;
                 the leaf hangs (its status is the lead column over
                 both lines, the fn: line under the name), the branch
                 has no second line and does not -->
            <template
              v-for="{ key, height, index, r } in windowedTreeRows"
              :key="key"
            >
              <li
                v-if="!r"
                aria-hidden="true"
                :style="{ height: `${height}px` }"
              />
              <TorListRow
                v-else
                :ref="(el) => vMeasure(index, rowNode(el))"
                class="crow"
                :class="{ group: r.kind === 'group' }"
                :selected="r.kind === 'case' && r.leaf!.id === selectedCase"
                :lines="r.kind === 'group' ? GROUP_LINES : CASE_LINES"
                :hang="r.kind === 'case'"
                :style="{
                  '--tor-row-accent': r.kind === 'case' ? `var(--color-status-${r.leaf!.currentStatus || 'unknown'}-text)` : undefined,
                  paddingLeft: `calc(${r.depth} * var(--tor-tree-indent, 24px) + 8px)`,
                }"
                :data-case-row="r.kind === 'case' ? r.leaf!.id : undefined"
                :title="r.kind === 'case' ? r.leaf!.fullName || r.leaf!.stableKey : `Group ${r.name}`"
                @click="r.kind === 'group' ? toggleFold(r.path) : openCase(r.leaf!.id)"
                @keydown="onRowKeydown($event, index)"
                @focusin="rememberRow(index)"
              >
                <!-- the leaf: the case recipe, no index (the depth is
                     its place); the flaky glyph rides the counts, as in
                     the flat window -->
                <template
                  v-if="r.kind === 'case'"
                  #status
                >
                  <span class="sicon">
                    <PreactIsland
                      class="sicon-svg"
                      :comp="TreeItemIcon"
                      :island-props="{ status: r.leaf!.currentStatus || 'unknown' }"
                    />
                  </span>
                </template>
                <!-- the title slot: the branch (the fold toggle, one stretched
                     verb over the row) or the leaf's name and its open verb -->
                <template #title>
                  <template v-if="r.kind === 'group'">
                    <!-- the fold caret on a REAL box: chevron-down is an
                         Allure icon, whose TorIcon root is display:
                         contents, so a rotation on the icon root is dead
                         (fix-icon-consistency B1's law; the grouping
                         caret wears the same wrapper). Pre-existing on
                         the branch caret, found in the fix round's
                         tree pair: a folded branch's chevron never
                         turned -->
                    <span
                      class="row-caret"
                      :class="{ folded: foldedGroups.has(r.path) }"
                      aria-hidden="true"
                    >
                      <TorIcon
                        name="chevron-down"
                        :size="12"
                      />
                    </span>
                    <span class="row-name">{{ r.name }}</span>
                    <button
                      class="crow-open tor-ring-inset"
                      type="button"
                      :aria-expanded="!foldedGroups.has(r.path)"
                      :tabindex="tabStop === treeKey(r) ? 0 : -1"
                      :data-walk="treeKey(r)"
                      :aria-label="`${foldedGroups.has(r.path) ? 'Expand' : 'Collapse'} ${r.name}`"
                    />
                  </template>
                  <template v-else>
                    <span class="label"><span class="end-bidi">{{ r.name }}</span></span>
                    <button
                      class="crow-open tor-ring-inset"
                      type="button"
                      :aria-label="`Open ${r.name}`"
                      :tabindex="tabStop === treeKey(r) ? 0 : -1"
                      :data-walk="treeKey(r)"
                    />
                  </template>
                </template>
                <template
                  v-if="r.kind === 'case'"
                  #meta
                >
                  <span
                    class="crow-sub tor-mono"
                    :title="r.leaf!.fullName || r.leaf!.stableKey"
                  ><span class="end-bidi">{{ caseSubtitle(r.leaf!) }}</span></span>
                </template>
                <template
                  v-if="r.kind === 'case'"
                  #counts
                >
                  <span
                    v-if="r.leaf!.flaky"
                    class="leaf-marker flaky"
                    title="Flaky (retries disagreed in the trailing window)"
                  >
                    <TorIcon
                      name="flaky"
                      :size="12"
                    />
                  </span>
                  <span class="crow-meta tor-nums">{{ r.leaf!.runs }} run{{ r.leaf!.runs === 1 ? '' : 's' }}<template v-if="r.leaf!.lastSeen"> · {{ relTime(r.leaf!.lastSeen) }}</template></span>
                </template>
              </TorListRow>
            </template>
          </ul>
          <div
            class="vpad"
            :style="{ height: `${windowed.tail}px` }"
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
            v-if="!refused && answered"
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
              :size="16"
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
              :size="16"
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
        <div
          v-else-if="refused"
          data-testid="case-overview-refused"
        >
          <TorEmptyState
            title="No overview for this filter"
            hint="It returns when the filter can be read."
          />
        </div>
        <div
          v-else-if="!answered && error"
          data-testid="case-overview-unread"
        >
          <TorEmptyState
            title="No overview"
            hint="It returns when the test cases can be read."
          />
        </div>
        <CaseOverview
          v-else
          :pending="!answered"
          :cases="answered ? healthSorted : []"
          :total="answered ? total : 0"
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
      <div
        v-if="refused"
        data-testid="case-overview-refused"
      >
        <TorEmptyState
          title="No overview for this filter"
          hint="It returns when the filter can be read."
        />
      </div>
      <div
        v-else-if="!answered && error"
        data-testid="case-overview-unread"
      >
        <TorEmptyState
          title="No overview"
          hint="It returns when the test cases can be read."
        />
      </div>
      <CaseOverview
        v-else
        :pending="!answered"
        :cases="answered ? healthSorted : []"
        :total="answered ? total : 0"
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
/* THE GROUPING SELECT retired (openspec unify-defects-runs-look, task 3.3):
 * the hand popover (span.groupsel and its menu) is TorGroupLevels in the
 * quick slot — cases-grouping — on the surface's own dimension. */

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
.torfilter {
  flex: 1;
  min-width: 0;
  max-width: none;
}

/* the quick row's members (the row itself is TorFilterBar's `quick`
 * slot): the touch-scroll law of the report's cluster (rp-quick-scroll,
 * copied verbatim — the chips row and the pills share one scroller;
 * the Group by control TRAILS at the right end, Clear before it) */
/* THE FADE LAW (fix-report-overview, the owner: "Transisiton is only
 * needed when I can scroll it (only on mobile or with touch)"):
 * fine-pointer desktop WRAPS — every chip reachable, no
 * hidden-scrollbar trap, no decorative transparency; the
 * strip + fades live under (pointer: coarse) or below 1024, where the
 * grouping shares the line (simplify-phone-lists R2), and
 * fade the edge that HOLDS MORE ('start' fades the RIGHT edge — the
 * old pair pointed the wrong way and dissolved the first chip). */
/* the chips area fills the row (flex 1), so Clear (and from 1024 up the
 * Group by control) trails it at the right end; on a fine pointer at 1024
 * and up it WRAPS, on a coarse pointer or below 1024 it scrolls sideways
 * (THE FADE LAW below).
 * The gap is the bar's own (the filter gap): at the default split width
 * the three pills keep their line beside the Group by control */
.quick-scroll {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--tor-filter-gap);
  flex: 1 1 auto;
  min-width: 0;
}
/* THE QUICK ROW WRAPS AT THE WIDE TIER TOO (the second fix round's
 * P2-3): the primitive keeps its quick row on one line at 1024 and up
 * (filter/TorFilterBar), so a trailing control wider than the room
 * ("By package" for "Flat") shrank the chips area and SPLIT its pills
 * ("Muted" alone on line 2, the control centred between them). With
 * the row wrapping, the chips area's hypothetical size is its content
 * (the pills on one line), so the control drops WHOLE to its own
 * right-aligned line (its margin-left: auto), as it already does at
 * 390, and the pills never split for it; when everything fits, one
 * line as before. INTERIM for P (filter/TorFilterBar): the quick row
 * should wrap at every tier, the rule below is the host's copy of the
 * primitive's own narrow-tier rule */
.controls :deep(.tor-filter-bar-quick) {
  flex-wrap: wrap;
  row-gap: var(--tor-filter-gap);
}
/* an EMPTY quick-chips toolbar (no saved filter in this context) is a
 * zero-width flex item that still took a gap of the row's: the three
 * pills wrapped at the default 368px pane once their labels grew to
 * sentence case (the fix round's P1-2). The row ignores it; the
 * primitive's own fix (render nothing when empty: an empty toolbar is
 * an empty landmark too) is ledgered for P (filter/TorFilterQuickChips) */
.quick-scroll > .tqc:empty {
  display: none;
}
@media (pointer: coarse), (max-width: 1023px) {
  .quick-scroll {
    flex-wrap: nowrap;
    gap: 6px;
    overflow-x: auto;
    scrollbar-width: none;
    -webkit-overflow-scrolling: touch;
    overscroll-behavior-x: contain;
    scroll-padding-left: 4px;
    scroll-padding-right: 24px;
    /* the 44px hit pseudo of a .tor-hit child reaches 9px past a 26px
     * chip; an overflow scroller clips it, so the strip owns that
     * reach as padding (cancelled by the negative margin: no layout) */
    padding-block: 9px;
    margin-block: -9px;
    /* and the focus ring's room at the ends */
    padding-inline: var(--tor-space-1);
    margin-inline: calc(var(--tor-space-1) * -1);
  }
  .quick-scroll::-webkit-scrollbar {
    display: none;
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
/* THE SNAP IS A WIDE TOUCH SCREEN'S ALONE, as it was there. Below 1024
 * the strip does not snap (simplify-phone-lists R2): the saved chips
 * arrive after the first paint, the browser re-snaps to the part it had
 * snapped, and the strip opened scrolled past its leading Group by */
/* FROM 1024 UP THE STRIP KEEPS LESS OF ITS REACH (openspec
   fix-touch-floors-rest, lot 5): the grouping wraps under the pills there
   (its 44 px box took the lowest 5 px of Muted's band) and the field's own
   44 px box met the strip's top (3 px of the field and of the add verb
   under the pills' bands); the strip stands 3 px less above its line and 5
   less below it, the quick row 8 taller, and every band is whole */
@media (pointer: coarse) and (min-width: 1024px) {
  .quick-scroll {
    margin-block: -6px -4px;
    scroll-snap-type: x proximity;
  }
  .quick-scroll > * {
    scroll-snap-align: start;
  }
}
/* BELOW 1024 the bar's quick row is ONE line: the scroller, then Clear
 * pinned at its right end */
@media (max-width: 1023px) {
  .controls :deep(.tor-filter-bar-quick) {
    flex-wrap: nowrap;
  }
  .quick-scroll > * {
    flex: none;
  }
  .quick-scroll > .tqc {
    flex-wrap: nowrap;
  }
}
/* the saved chips keep their 28px look; on a touch screen below 1024 each
 * takes a 44px band, inside the strip's own padding */
@media (pointer: coarse) and (max-width: 1023px) {
  .quick-scroll :deep(.tqc-chip) {
    position: relative;
  }
  .quick-scroll :deep(.tqc-chip)::before {
    content: '';
    position: absolute;
    inset: calc(50% - 22px) 0;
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
  border: 1px solid transparent;
  border-radius: var(--tor-radius-control);
  background: transparent;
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

/* THE CASE ROW's box, height, hover and selection are TorListRow's
 * (add-ui-page-anatomy task 3.A2, D5: the report tree's leaf anatomy,
 * the two-line master; the shared .tor-row-on band + the status accent
 * through --tor-row-accent, never colour alone: the icon shape and the
 * status name both carry the status). What follows is the row's PARTS.
 * The host sets no height (L30's CSS arm) and paints no hover. */
.crow {
  font-size: var(--tor-text-sm);
  user-select: none;
}
/* THE STRETCHED OPEN VERB: one button covers both lines (one click
 * target, one inset ring: tor-ring-inset, composes with the .tor-row-on
 * band in the shared layered box-shadow, no local ring rule). It sits
 * in the TITLE part, after the name (the fix round's P1-4: an earlier
 * comment said the status part; the code never did), and it is NOT
 * clipped by that part's overflow: hidden, because the part carries no
 * position: the absolutely positioned button's containing block is the
 * row itself (position: relative), and an overflow clips only a
 * descendant whose containing block it is or lies inside it. So it
 * spans the whole row; the markers and badges rise above it to keep
 * their own titles */
.crow-open {
  position: absolute;
  inset: 0;
  border: 0;
  padding: 0;
  background: none;
  font: inherit;
  cursor: pointer;
}
/* the fn: line is line 2's flexible member (the primitive's meta part
 * is `flex: none`; a full name must ellipsize, never push the counts
 * off the row: the registry row's same override) */
.crow :deep(.tor-list-row-meta) {
  flex: 1 1 auto;
  min-width: 0;
}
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
/* the flaky glyph: the FIRST child of the counts part (Allure's
 * TreeItemInfo order, the second fix round's P1), so it never widens
 * the lead column and the name column stays straight on every row.
 * It rises above the stretched open verb to keep its own title (the
 * badges' law above); the counts part's own gap spaces it from the
 * "N runs" text */
.leaf-marker {
  position: relative;
  z-index: 1;
  display: inline-flex;
  align-items: center;
  flex: none;
  color: var(--color-text-muted);
}
.leaf-marker.flaky {
  /* flaky is the amber unstable family — never a broken-red (P1-4) */
  color: var(--tor-status-unstable-text);
}
.leaf-marker :deep(svg) {
  display: inline-flex;
}
/* the name: line 1's reading text, ellipsizing at the tail (the
 * front-clipping compact law lives in the 640 block below) */
.crow .label {
  flex: 1 1 auto;
  min-width: 0;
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
  position: relative;
  z-index: 1;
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

/* the tree's branch rows (chevron + label; the run tree's branch law):
 * the same TorListRow box, the secondary ink at weight 500 */
.crow.group {
  color: var(--color-text-secondary);
  font-weight: 500;
}
.crow.group :deep(.tor-list-row-title) {
  gap: 4px;
}
.row-name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
/* THE FOLD CARET: a real inline-flex box (the icon root is display:
 * contents), turned with the motion token when the branch folds;
 * reduced motion is the global rule */
.row-caret {
  display: inline-flex;
  flex: none;
  color: var(--color-text-muted);
  transition: transform var(--tor-motion-fast) var(--tor-ease-out);
}
.row-caret.folded {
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
  /* the owner's end-truncation laws (the report tree's compact block;
   * the letter swap is retired — the status icon stays the glyph):
   * long names clip the FRONT (direction rtl + a plaintext child keeps
   * the tail visible — the full name stays in the open verb's title).
   * The HEIGHT is the primitive's (the two-line floor; the hand 30px
   * minimum was below the two lines' own height and changed nothing) */
  .crow {
    padding-right: 8px;
  }
  .crow .sicon {
    width: 16px;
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
/* THE COARSE FLOOR (fix-a11y-floors-and-popovers, design 5): the status
 * chips (.rp-sbtn, 26px) wear the shared .tor-hit inset (base.css: a 44px
 * band on a coarse pointer, no visual height), and the row — a sideways
 * SCROLLER (TorStatusCounts' overflow-x) that clips its children's
 * inset — owns the 9px reach as padding under the coarse rule, cancelled
 * by a negative margin (the quick strip's own technique above; the
 * report's status row carries the same rule). No layout change. */
@media (pointer: coarse) {
  .rp-statusrow {
    padding-block: 9px;
    margin-block: -9px;
  }
}
/* fix-touch-floors, lot 3 */
@media (pointer: coarse) and (max-width: 640px) {
  /* the head's verbs stand 20px under the top bar and 21px over the count
   * line's end: their row stands over that line and their bands hang from
   * the bar. Nothing moves (the first test case keeps its place) */
  .head :deep(.tor-pane-header-top) {
    position: relative;
    z-index: 1;
  }
  .head :deep(.tor-pane-header-verb)::before,
  .head :deep(.tmore-btn)::before {
    top: calc(50% - 20px);
    bottom: calc(50% - 24px);
  }
  /* the quick row's scroller reaches 9px up for its chips' bands: it
   * starts 3px lower, clear of the search field, and gives the 3px back */
  .controls :deep(.tor-filter-bar-quick) {
    margin-block: 3px -3px;
  }
}
</style>

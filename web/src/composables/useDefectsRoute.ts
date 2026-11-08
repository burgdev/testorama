/**
 * useDefectsRoute (openspec add-defect-view-refactoring §2.2, slice S1):
 * the typed URL <-> state sync for every defects-surface query key —
 * tab / life / q / sort / cat / s / m on the defects route, plus
 * occ / sec on defect-detail — and the replace-vs-push URL law:
 *
 *   selection + filter changes  router.replace (never history spam)
 *   opening a defect (list -> detail)  router.push (Back closes it)
 *   switching defects inside the detail  router.replace (a selection
 *   change, not a new place)
 *   the detail pane's tab (?tab=, D2)  router.replace; on the
 *   defect-detail route the key holds the DETAIL tab (its value set
 *   is disjoint from the lane tabs), everywhere else the lane tab
 *   opening compare  router.push
 *
 * State is the source the view reads (refs, initialized from a deep
 * link once at setup); every write mirrors into the query, keeping the
 * other non-empty keys and dropping empties — the tab semantics the
 * monolithic DefectsView already had, generalized to every key. The
 * route's :defectId param is watched back into the selection so deep
 * links and Back/Forward drive the pane. S3 builds the scroll/restore
 * half of the law on top of this.
 */
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter, type RouteLocationRaw } from 'vue-router'

export type DefectsTab = 'defects' | 'queue' | 'mutes'
export type DefectsLifecycle = 'open' | 'closed'
export type RegistrySortKey =
  | 'title'
  | 'category'
  | 'occurrences'
  | 'cases'
  | 'age'
  | 'lastFound'
  | 'updated'
export type RegistrySortDir = 'asc' | 'desc'
/** the detail pane's tab set (D2's tab bar rides ?tab= on the
 *  defect-detail route — the values are DISJOINT from the lane tabs,
 *  so one key carries both meanings unambiguously) */
export type DefectsDetailTab = 'overview' | 'runs' | 'cases' | 'pattern' | 'activity'

const TABS: readonly DefectsTab[] = ['defects', 'queue', 'mutes']
const DETAIL_TABS: readonly DefectsDetailTab[] = ['overview', 'runs', 'cases', 'pattern', 'activity']
const SORT_KEYS: readonly RegistrySortKey[] = [
  'title',
  'category',
  'occurrences',
  'cases',
  'age',
  'lastFound',
  'updated',
]

/** `sort=<key>:<dir>` — anything malformed falls back to the default */
function parseSort(raw: unknown): { key: RegistrySortKey; dir: RegistrySortDir } | null {
  if (typeof raw !== 'string' || !raw.includes(':')) return null
  const [key, dir] = raw.split(':')
  if (!SORT_KEYS.includes(key as RegistrySortKey)) return null
  if (dir !== 'asc' && dir !== 'desc') return null
  return { key: key as RegistrySortKey, dir }
}

export function useDefectsRoute() {
  // NOTE (D1 → D2): every useDefectsRoute() call is its own instance —
  // the view that renders the detail tab bar should hold the ONE
  // instance (its own or provided) and pass detailTab/setDetailTab
  // down, so ?tab= never forks between two refs.
  const route = useRoute()
  const router = useRouter()

  const project = computed(() => (route.params.project as string) ?? '')

  // --- initial state: a deep link wins (read once, like the old view) --
  const tabFromUrl = TABS.includes(route.query.tab as DefectsTab) && route.query.tab !== 'defects'
  const tab = ref<DefectsTab>(tabFromUrl ? (route.query.tab as DefectsTab) : 'defects')
  const life = ref<DefectsLifecycle>(route.query.life === 'closed' ? 'closed' : 'open')
  const q = ref(typeof route.query.q === 'string' ? route.query.q : '')
  const initialSort = parseSort(route.query.sort)
  const sortKey = ref<RegistrySortKey>(initialSort?.key ?? 'updated')
  const sortDir = ref<RegistrySortDir>(initialSort?.dir ?? 'desc')
  /** the detail pane's tab (D2 consumes; ?tab= replace-writes). Parsed
   *  from the same key as the lane tab — the value sets are disjoint,
   *  so 'runs' can only mean a detail tab and 'queue' only a lane */
  const detailTab = ref<DefectsDetailTab>(
    DETAIL_TABS.includes(route.query.tab as DefectsDetailTab)
      ? (route.query.tab as DefectsDetailTab)
      : 'overview',
  )
  /** registry category filter (no producer yet — S2/S3 lanes write it) */
  const cat = ref(typeof route.query.cat === 'string' ? route.query.cat : '')
  /** the queue lane's selected suggestion */
  const s = ref(typeof route.query.s === 'string' ? route.query.s : '')
  /** the mutes lane's selected mute (no producer yet) */
  const m = ref(typeof route.query.m === 'string' ? route.query.m : '')
  /** the detail's selected occurrence (S3's OccurrenceTable writes it) */
  const occ = ref(typeof route.query.occ === 'string' ? route.query.occ : '')
  /** the detail's scroll-target section (S3) */
  const sec = ref(typeof route.query.sec === 'string' ? route.query.sec : '')

  /** the selected defect: state-first (the pane renders even under a
   *  stubbed router), mirrored to the :defectId param and back */
  const defectId = ref(typeof route.params.defectId === 'string' ? route.params.defectId : '')

  // --- the URL write: relative replace, other non-empty keys kept ------
  /** patch entries with a falsy value are REMOVED from the query */
  function writeQuery(patch: Record<string, string | undefined>) {
    const next: Record<string, string> = {}
    for (const [k, v] of Object.entries(route.query)) {
      if (v !== undefined && v !== '' && !(k in patch)) next[k] = String(v)
    }
    for (const [k, v] of Object.entries(patch)) {
      if (v) next[k] = v
    }
    void router.replace({ query: next })
  }

  /** push with a graceful degrade to replace for replace-only router
   *  stubs (the defect specs mount the view without a real router);
   *  a production vue-router always carries both */
  function go(to: RouteLocationRaw, mode: 'push' | 'replace') {
    if (mode === 'push' && typeof router.push === 'function') void router.push(to)
    else void router.replace(to)
  }

  /** the shared keys every defects route carries (§2.2: defect-detail
   *  reads "query as above plus occ/sec"). On the defect-detail route
   *  ?tab= holds the DETAIL tab (A3: switching defects keeps it), so it
   *  travels; everywhere else it is the lane tab and drops */
  function carriedQuery(): Record<string, string> {
    const query: Record<string, string> = {}
    const keepTab = route.name === 'defect-detail'
    for (const [k, v] of Object.entries(route.query)) {
      if (v !== undefined && v !== '' && k !== 'occ' && k !== 'sec' && (keepTab || k !== 'tab')) {
        query[k] = String(v)
      }
    }
    return query
  }

  // --- setters: one state change, one URL write, no history spam -------

  function setTab(t: DefectsTab) {
    if (tab.value === t) return
    tab.value = t
    // returning to the defects lane drops ?tab= from the query — the
    // detail tab follows the URL (the truth), back to its default
    if (t === 'defects') detailTab.value = 'overview'
    writeQuery({ tab: t !== 'defects' ? t : undefined })
  }

  /** the detail pane's tab: a selection change, REPLACE-written into
   *  ?tab= (A1/A3); 'overview' is the default and is never written */
  function setDetailTab(t: DefectsDetailTab) {
    if (detailTab.value === t) return
    detailTab.value = t
    writeQuery({ tab: t !== 'overview' ? t : undefined })
  }

  function setLife(l: DefectsLifecycle) {
    if (life.value === l) return
    life.value = l
    writeQuery({ life: l !== 'open' ? l : undefined })
  }

  function setQ(v: string) {
    if (q.value === v) return
    q.value = v
    writeQuery({ q: v || undefined })
  }

  /** the column-header / sort-menu toggle, verbatim semantics from the
   *  old view; 'age' sorts by createdAt with oldest-first its natural
   *  default (the triage-debt view), like Title's A→Z */
  function toggleSort(k: RegistrySortKey) {
    if (sortKey.value === k) {
      sortDir.value = sortDir.value === 'asc' ? 'desc' : 'asc'
    } else {
      sortKey.value = k
      sortDir.value = k === 'title' || k === 'age' ? 'asc' : 'desc'
    }
    writeQuery({
      sort:
        sortKey.value === 'updated' && sortDir.value === 'desc'
          ? undefined
          : `${sortKey.value}:${sortDir.value}`,
    })
  }

  function setS(id: string) {
    if (s.value === id) return
    s.value = id
    writeQuery({ s: id || undefined })
  }

  function setOcc(id: string) {
    if (occ.value === id) return
    occ.value = id
    writeQuery({ occ: id || undefined })
  }

  function setSec(v: string) {
    if (sec.value === v) return
    sec.value = v
    writeQuery({ sec: v || undefined })
  }

  // --- the URL law: what pushes, what replaces -------------------------

  /** open a defect: from the list this PUSHES (Back closes the detail);
   *  switching defects inside the detail REPLACES (a selection change) */
  function openDefect(id: string) {
    if (!id) return
    tab.value = 'defects'
    defectId.value = id
    if (route.name === 'defect-detail' && route.params.defectId === id) return
    go(
      {
        name: 'defect-detail',
        params: { project: project.value, defectId: id },
        query: carriedQuery(),
      },
      route.name === 'defect-detail' ? 'replace' : 'push',
    )
  }

  /** open the defect compare (S4's surface): always a push */
  function openCompare(id: string) {
    if (!id) return
    defectId.value = id
    go(
      {
        name: 'defect-compare',
        params: { project: project.value, defectId: id },
        query: carriedQuery(),
      },
      'push',
    )
  }

  /** close the detail (§2.5 Esc): behaves like Back — the bare registry
   *  route with the carried query; the param watcher clears the
   *  selection, and Forward can still return. The DETAIL tab dies with
   *  the detail: on the bare registry ?tab= is lane-tab space again */
  function closeDetail() {
    if (!defectId.value) return
    const q = carriedQuery()
    delete q.tab
    go(
      {
        name: 'defects',
        params: { project: project.value },
        query: q,
      },
      'push',
    )
  }

  // deep links + Back/Forward into the detail drive the selection; the
  // selection is KEPT when the param goes away (leaving the detail is
  // not a close — the list pane keeps its context, like today)
  watch(
    () => route.params.defectId,
    (id) => {
      const v = typeof id === 'string' ? id : ''
      if (v) defectId.value = v
      // Back/Forward closing the detail (the bare registry route, empty
      // param) CLEARS the selection - the URL is the truth and the pane
      // must follow it (review fix: the old ignore-empty behavior left
      // the pane open after Back, a URL/pane mismatch)
      else if (route.name === 'defects') defectId.value = ''
    },
  )

  return {
    project,
    tab,
    tabFromUrl,
    life,
    q,
    sortKey,
    sortDir,
    cat,
    s,
    m,
    occ,
    sec,
    defectId,
    detailTab,
    setTab,
    setDetailTab,
    setLife,
    setQ,
    toggleSort,
    setS,
    setOcc,
    setSec,
    openDefect,
    openCompare,
    closeDetail,
  }
}

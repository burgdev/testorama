/**
 * useDefectsRoute (openspec add-defect-view-refactoring §2.2, slices
 * S1 + U1): the typed URL <-> state sync for every defects-surface
 * query key — status / filter / sort / cat / s / m on the defects route,
 * plus occ / sec on defect-detail — and the replace-vs-push URL law:
 *
 *   selection + filter changes  router.replace (never history spam)
 *   opening a row from the registry (list -> detail)  router.push
 *   (Back closes it; any row kind — defect, suggestion, mute)
 *   switching rows INSIDE a detail  router.replace (a selection
 *   change, not a new place)
 *   the detail pane's tab (?tab=, D2)  router.replace; since U1 the
 *   key holds ONLY the detail tab — the lane-tab values retired with
 *   the lanes (one registry now)
 *
 * AN OLD LINK'S ?q= (openspec fix-reader-visible-defects, item 4) is no
 * key of the view's own: it is read as one term of the filter
 * (`withLinkWord`), and the first write of the filter drops it.
 *
 * OWNER RULING 2 retired the Defects/Queue/Mutes tabs and the
 * open/closed pill: their URL meaning moved into ?status= — a comma
 * set over open|closed|queue|muted in canonical order, Total = the
 * empty set (never written). Legacy deep links still land honestly:
 * ?life=closed reads as status=closed, ?tab=queue|mutes as the
 * matching chip, and are replaced by ?status= on the next write.
 *
 * OWNER ROUND 3 (2026-11-10, item 6): the comma set is the OR
 * grammar of the URL — ?status=open,queue shows BOTH sets (the
 * chip-alone rows union; see registryRows.matchesChips). The CHIPS
 * stay single-select (clicking a chip sets its one status; clicking
 * the sole active chip untoggles back to Total), so a multi-chip
 * state is reachable only as a deep link — where every chip the list
 * names renders pressed (the honest mirror of the URL truth; "none
 * pressed" would read Total over a filtered list).
 *
 * State is the source the view reads (refs, initialized from a deep
 * link at setup; the LIST's keys are read from the address again when
 * the project changes, since the view is kept and the switcher drops the
 * query); every write mirrors into the query, keeping the other non-empty
 * keys and dropping empties.
 *
 * S4 (add-design-system): the composable ADOPTS the shared law —
 * `useSelectionRoute` owns the ?s=/?m= side-row channels (its
 * selected/open/step/close state machines; §7.1's Select verb), and
 * EVERY query write goes through `withFlags` (§7.4's preservation
 * contract: the session flags zen/tv/fs/embed/nav/navcol/show survive
 * every step, and the '1'/'0' literals live only in chromeFlags —
 * L20). The defectId channel stays bespoke BY DESIGN: it is a PATH
 * param on the defect-detail route (§7.1's table), not a query key,
 * and its three-channel exclusivity (defect | suggestion | mute) is
 * this surface's own law — the shared composable models one key. The route's :defectId
 * param is watched back into the selection so deep links and
 * Back/Forward drive the pane.
 */
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter, type RouteLocationRaw } from 'vue-router'
import { useSpaceNav } from '@/lib/spaceNav'
import { useSelectionRoute } from '@/composables/useSelectionRoute'
import { withFlags, flagValue, isSafeQueryKey } from '@/lib/chromeFlags'
import { quoteValue, splitTopLevel } from '@/lib/rsql'
import { parseRegistryLevels } from '@/components/defects/registryRows'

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
/** the defect view's tab set (detail v2: Overview · Test runs · Test
 *  cases · Issues · Signature · Activity — the Pattern tab folded into
 *  Signature per ruling Q3, Issues new per F5). Deep links carrying a
 *  v1 tab name migrate on read, never guessed away */
export type DefectsDetailTab =
  | 'overview'
  | 'testruns'
  | 'testcases'
  | 'links'
  | 'signature'
  | 'activity'

const DETAIL_TABS: readonly DefectsDetailTab[] = [
  'overview',
  'testruns',
  'testcases',
  'links',
  'signature',
  'activity',
]

/** v1 detail-tab names → their v2 home (Runs → Test runs, Cases →
 *  Test cases, Pattern → Signature per Q3; Issues → Links per
 *  add-defect-typed-links — the tab generalizes the issue chips to the
 *  typed registry). Unknown values drop to Overview. Exported for the
 *  route specs. */
const LEGACY_DETAIL_TABS: Record<string, DefectsDetailTab> = {
  runs: 'testruns',
  cases: 'testcases',
  pattern: 'signature',
  issues: 'links',
}

export function migrateDetailTab(raw: unknown): DefectsDetailTab {
  if (typeof raw !== 'string') return 'overview'
  if ((DETAIL_TABS as readonly string[]).includes(raw)) return raw as DefectsDetailTab
  return LEGACY_DETAIL_TABS[raw] ?? 'overview'
}
const SORT_KEYS: readonly RegistrySortKey[] = [
  'title',
  'category',
  'occurrences',
  'cases',
  'age',
  'lastFound',
  'updated',
]
/** the filter chips (U1); imported as a type-only shape here so the
 *  composable never depends on the component layer's runtime */
export type StatusChip = 'open' | 'closed' | 'queue' | 'dismissed' | 'muted'
const STATUS_CHIPS: readonly StatusChip[] = ['open', 'closed', 'queue', 'dismissed', 'muted']

/** `sort=<key>:<dir>` — anything malformed falls back to the default */
function parseSort(raw: unknown): { key: RegistrySortKey; dir: RegistrySortDir } | null {
  if (typeof raw !== 'string' || !raw.includes(':')) return null
  const [key, dir] = raw.split(':')
  if (!SORT_KEYS.includes(key as RegistrySortKey)) return null
  if (dir !== 'asc' && dir !== 'desc') return null
  return { key: key as RegistrySortKey, dir }
}

/** `?group_by=` (openspec unify-defects-runs-anatomy, D9; the LEVELS
 *  GRAMMAR since unify-defects-runs-look, Q2): the registry's grouping is
 *  the HOST's state and the URL is its home on the Defects page (the
 *  reference's law: Test runs reads `route.query.group_by`). The value is
 *  the levels grammar: up to three of the registry's own dimensions
 *  (status, category, case), comma-joined, in order, level 1 the outer
 *  group; a lone key reads as it always did. An unknown key drops, an
 *  absent or empty value reads None ('' ) (never an error state, never a
 *  guess); the session-storage key the lane used to keep is retired
 *  everywhere. The result is the normalized grammar string */
export function parseGroupBy(raw: unknown): string {
  return parseRegistryLevels(raw).join(',')
}

/** `?status=open,queue` — canonical order, unknown values dropped;
 *  the set is the deep-link OR grammar (owner round 3, item 6): every
 *  named status' rows union, one value or many */
function parseStatus(raw: unknown): Set<StatusChip> {
  const out = new Set<StatusChip>()
  if (typeof raw !== 'string') return out
  for (const v of raw.split(',')) {
    if ((STATUS_CHIPS as readonly string[]).includes(v)) out.add(v as StatusChip)
  }
  return out
}

/** AN OLD LINK'S `?q=` (openspec fix-reader-visible-defects, R10): nothing
 *  writes the key any more and no control showed it, so it is read as one
 *  term of the bar's filter: `title~=` with the whole value as its one
 *  phrase, after the address's filter, which is bracketed when it holds a
 *  top-level or. A blank word adds nothing. The server gives `?q=` and
 *  `title~=` the same LIKE; `%` and `_` are letters in a term */
function withLinkWord(filter: string, word: unknown): string {
  if (typeof word !== 'string' || !word.trim()) return filter
  const term = `title~=${quoteValue(word)}`
  if (!filter.trim()) return term
  const bound = splitTopLevel(filter, ',').length > 1 ? `(${filter})` : filter
  return `${bound};${term}`
}

export function useDefectsRoute() {
  // NOTE (D1 → D2): every useDefectsRoute() call is its own instance —
  // the view that renders the detail tab bar should hold the ONE
  // instance (its own or provided) and pass detailTab/setDetailTab
  // down, so ?tab= never forks between two refs.
  const route = useRoute()
  const router = useRouter()
  const { projectParams } = useSpaceNav()

  const project = computed(() => (route.params.project as string) ?? '')

  // --- the list's keys, as the address names them ----------------------
  const chips = ref<Set<StatusChip>>(new Set())
  /** the structured filter (fix-defects-surfaces task 2): ?filter=
   * speaks the defect grammar (lib/filterContexts' defects context,
   * the /defects list's RSQL registry) — replace-written, a filter
   * change is not a new place. Read with an old link's ?q= folded in */
  const filter = ref('')
  const sortKey = ref<RegistrySortKey>('updated')
  const sortDir = ref<RegistrySortDir>('desc')
  /** the registry's grouping (D9): the URL's, replace-written like a
   *  filter change; None (the default) drops the key, so a reload keeps
   *  the grouping and a cleared one leaves no stale value */
  const groupBy = ref('')
  /** the detail pane's tab (the view consumes; ?tab= replace-writes).
   *  Since U1 the key means ONLY this: a legacy lane value never selects
   *  a detail tab (it migrated into the chips above) and a v1 detail
   *  value migrates to its v2 home */
  const detailTab = ref<DefectsDetailTab>(migrateDetailTab(route.query.tab))
  /** registry category filter (R6's quick row: Category ▾ writes
   *  ?cat=; the client-side pass over the loaded rows — suggestions
   *  carry a category too, mutes honestly drop out) */
  const cat = ref('')
  /** the Override quick filter (R6): ?match=override narrows the list
   *  to rows matching through a human pattern override — the ONLY
   *  value the key carries (absent/anything else = off) */
  const match = ref('')

  /** every list key from the address: a deep link wins at setup, and at a
   *  project switch the new project's address does (the selection keys and
   *  the detail tab follow the route on their own). The LEGACY
   *  lane/lifecycle keys migrate into the chip set */
  function readListKeys() {
    const next = parseStatus(route.query.status)
    if (!next.size) {
      // legacy ?life=closed (the retired open/closed pill)
      if (route.query.life === 'closed') next.add('closed')
      // legacy ?tab=queue|mutes (the retired lanes)
      else if (route.query.tab === 'queue') next.add('queue')
      else if (route.query.tab === 'mutes') next.add('muted')
    }
    chips.value = next
    filter.value = withLinkWord(
      typeof route.query.filter === 'string' ? route.query.filter : '',
      route.query.q,
    )
    const sort = parseSort(route.query.sort)
    sortKey.value = sort?.key ?? 'updated'
    sortDir.value = sort?.dir ?? 'desc'
    groupBy.value = parseGroupBy(route.query.group_by)
    cat.value = typeof route.query.cat === 'string' ? route.query.cat : ''
    match.value = route.query.match === 'override' ? 'override' : ''
  }
  readListKeys()
  // made before the view's own project watcher, so it runs first: the new
  // project is read under the keys its address shows
  watch(project, (p) => {
    if (p) readListKeys()
  })
  /** the view's width (detail v2 F2): ?full=1 = the in-place expand
   *  (list hidden, shell kept — ruling Q1). Written with replace,
   *  survives selection changes, drops on close. The session's last
   *  width is remembered (Q2): outside entries re-open full when the
   *  triager last chose full in this tab session */
  const FULL_SESSION_KEY = 'tor.defects-full'
  const full = ref(route.query.full === '1')

  function sessionFull(): string | null {
    try {
      return sessionStorage.getItem(FULL_SESSION_KEY)
    } catch {
      return null
    }
  }

  /** ?full=1 / off — one state change, one URL write, one memory write */
  function setFull(v: boolean) {
    if (full.value === v && route.query.full === (v ? '1' : undefined)) return
    full.value = v
    try {
      sessionStorage.setItem(FULL_SESSION_KEY, v ? '1' : '0')
    } catch {
      /* no storage: the width still works for this session */
    }
    writeQuery({ full: flagValue(v) })
  }
  /** the selected queue row (the unified registry's suggestion
   *  channel): a local optimistic mirror over the query — the LAW is
   *  useSelectionRoute's (§7.1's Select verb: its open PUSHES from the
   *  overview, its step REPLACEs, Back returns to the overview); the
   *  ref stays because the three channels are EXCLUSIVE (defect |
   *  suggestion | mute) and this surface's own orchestration clears
   * the others on every write — a single-key composable cannot model
   * that, so the channels ride its law, not its state */
  const sideS = useSelectionRoute({ key: 's' })
  const sideM = useSelectionRoute({ key: 'm' })
  const s = ref(typeof route.query.s === 'string' ? route.query.s : '')
  const m = ref(typeof route.query.m === 'string' ? route.query.m : '')
  /** the detail's selected occurrence (S3's OccurrenceTable writes it) */
  const occ = ref(typeof route.query.occ === 'string' ? route.query.occ : '')
  /** the detail's scroll-target section (S3) */
  const sec = ref(typeof route.query.sec === 'string' ? route.query.sec : '')

  /** the selected defect: state-first (the pane renders even under a
   *  stubbed router), mirrored to the :defectId param and back */
  const defectId = ref(typeof route.params.defectId === 'string' ? route.params.defectId : '')

  // --- the URL write: relative replace, other non-empty keys kept ------
  /** patch entries with a falsy value are REMOVED from the query;
   *  withFlags starts from the current query (§7.4: the session flags
   *  ride every step) */
  function writeQuery(patch: Record<string, string | undefined>) {
    void router.replace({ query: withFlags(route, patch) })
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
   *  travels; on the registry route the detail tab is not a place and
   *  drops. */
  function carriedQuery(): Record<string, string> {
    const query = new Map<string, string>()
    // v2 (F3): the tab is a PREFERENCE that outlives kinds, so it also
    // travels off a side-row (?s=/?m=) detail on the registry route:
    // the Q9 confirm transform and every kind hop keep it
    const keepTab =
      route.name === 'defect-detail' || route.query.s !== undefined || route.query.m !== undefined
    for (const [k, v] of Object.entries(route.query)) {
      // s/m are the registry's side-row selection channels: a defect
      // (or compare) route never carries them, or a later side-row open
      // would resurrect the stale channel and show the wrong pane
      if (
        v === undefined ||
        v === '' ||
        !isSafeQueryKey(k) ||
        k === 'occ' ||
        k === 'sec' ||
        k === 's' ||
        k === 'm' ||
        (!keepTab && k === 'tab')
      )
        continue
      // THE ALIAS TRANSLATION (S4, §7.4's one-flag-one-meaning): the
      // zen alias `nav=0` lives ONLY on defect-detail — every internal
      // write that carries the query forward translates it to the
      // route-appropriate `zen=1` (identical meaning on the detail,
      // the live spelling on the registry), so the dead flag never
      // lands on a route where it means nothing
      if (k === 'nav' && String(v) === '0') {
        query.set('zen', flagValue(true)!)
        continue
      }
      query.set(k, String(v))
    }
    return Object.fromEntries(query)
  }

  // --- setters: one state change, one URL write, no history spam -------

  /** the filter chip set (U1): a whole-set write so ?status= stays in
   *  canonical order with one source of truth; the empty set (Total)
   *  drops the key. The retired keys (life, lane tabs) drop with it. */
  function setChips(next: ReadonlySet<StatusChip>) {
    const canon = STATUS_CHIPS.filter((c) => next.has(c))
    const key = canon.join(',')
    chips.value = new Set(canon)
    // only a LEGACY lane value of ?tab= retires here; a real detail tab
    // (defect-detail, or carried on the registry route) must keep
    // agreeing with detailTab
    const t = route.query.tab
    const keepTab = typeof t === 'string' && (DETAIL_TABS as readonly string[]).includes(t)
    writeQuery({
      status: key || undefined,
      life: undefined,
      tab: keepTab ? (t as string) : undefined,
    })
  }

  /** OWNER ROUND 3, item 6: the chips are SINGLE-SELECT — clicking a
   *  chip sets its one status (a multi-chip set is the URL/deep-link
   *  grammar, never a click away); clicking the SOLE active chip
   *  untoggles back to Total, the report's chip law. A deep-link list
   *  collapses to the clicked chip on the first interaction. */
  function toggleChip(chip: StatusChip) {
    if (chips.value.size === 1 && chips.value.has(chip)) setChips(new Set())
    else setChips(new Set([chip]))
  }

  /** the detail pane's tab: a selection change, REPLACE-written into
   *  ?tab= (A1/A3); 'overview' is the default and is never written */
  function setDetailTab(t: DefectsDetailTab) {
    if (detailTab.value === t) return
    detailTab.value = t
    writeQuery({ tab: t !== 'overview' ? t : undefined })
  }

  /** the structured filter: '' drops the key (the unfiltered registry).
   *  A link's ?q= is in `v` by now, or was taken off: it drops too, so a
   *  reload never brings the word back (R11) */
  function setFilter(v: string) {
    if (filter.value === v) return
    filter.value = v
    writeQuery({ filter: v.trim() || undefined, q: undefined })
  }

  /** R6: the quick row's Category ▾ — '' (All categories) drops the key */
  function setCat(v: string) {
    if (cat.value === v) return
    cat.value = v
    writeQuery({ cat: v || undefined })
  }

  /** R6: the Override toggle — on writes ?match=override, off drops it */
  function setMatchOverride(on: boolean) {
    const v = on ? 'override' : ''
    if (match.value === v) return
    match.value = v
    writeQuery({ match: v || undefined })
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

  /** the Group by pick (D9; the levels grammar): one state change, one
   *  URL write; None ('' or an unknown key) drops the key */
  function setGroupBy(raw: string) {
    const v = parseGroupBy(raw)
    if (groupBy.value === v) return
    groupBy.value = v
    writeQuery({ group_by: v || undefined })
  }

  /** what the right pane shows a detail for, if anything ('' = none) */
  const selectionId = computed(() => defectId.value || s.value || m.value)

  function setS(id: string) {
    if (s.value === id) return
    s.value = id
    writeQuery({ s: id || undefined })
  }

  function setM(id: string) {
    if (m.value === id) return
    m.value = id
    writeQuery({ m: id || undefined })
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
 *  switching subjects inside the detail REPLACES (a selection change —
 *  also the Q9 confirm transform: ?s= becomes /defects/:id in place,
 *  no Open toast, the view never unmounts). The session's remembered
 *  width rides a fresh open (Q2). */
  function openDefect(id: string) {
    if (!id) return
    const wasSelected = !!selectionId.value
    const fromOutside = !wasSelected && route.name !== 'defect-detail'
    defectId.value = id
    s.value = ''
    m.value = ''
    if (route.name === 'defect-detail' && route.params.defectId === id) return
    const query = carriedQuery()
    // Q2: an outside entry lands full when this session last chose full
    if (fromOutside && route.query.full === undefined && sessionFull() === '1') {
      const rememberedFull = flagValue(true)
      if (rememberedFull) query.full = rememberedFull
      full.value = true
    }
    go(
      {
        name: 'defect-detail',
        params: { ...projectParams(project.value), defectId: id },
        query,
      },
      wasSelected || route.name === 'defect-detail' ? 'replace' : 'push',
    )
  }

  /** open a queue/mute row's detail (U1: every row kind opens the right
   *  pane). The LAW is useSelectionRoute's (§7.1's Select verb):
   *  - a FRESH open from the overview delegates to the channel's
   *    composable (its open PUSHES, its withFlags keeps the session
   *    flags — one implementation for report, defects and cases);
   *  - switching channels, or switching out of a defect detail, is a
   *    selection CHANGE and REPLACEs (the shared single-key model
   *    cannot express the exclusive three-channel switch, so that
   *    orchestration stays here). */
  function openSideRow(key: 's' | 'm', id: string) {
    if (!id) return
    const wasSelected = !!selectionId.value
    if (key === 's') {
      s.value = id
      m.value = ''
    } else {
      m.value = id
      s.value = ''
    }
    if (route.name === 'defect-detail') {
      // a defect detail is open: switching to a side row is a selection
      // change back onto the registry route — replace, like any switch
      const query = carriedQuery()
      query[key] = id
      go({ name: 'defects', params: projectParams(project.value), query }, 'replace')
      return
    }
    const patch: Record<string, string | undefined> = {
      s: key === 's' ? id : undefined,
      m: key === 'm' ? id : undefined,
    }
    if (wasSelected) writeQuery(patch)
    else if (typeof router.push === 'function')
      // the shared composable's open PUSHES (§7.1) with withFlags;
      // the stub-safe fallback below keeps the replace-only router
      // mocks the component specs mount with honest behavior
      (key === 's' ? sideS : sideM).open(id)
    else
      go(
        {
          name: 'defects',
          params: projectParams(project.value),
          query: { ...carriedQuery(), ...patch },
        },
        'push',
      )
  }

  /** open the defect compare (S4's surface): always a push */
  function openCompare(id: string) {
    if (!id) return
    defectId.value = id
    s.value = ''
    m.value = ''
    go(
      {
        name: 'defect-compare',
        params: { ...projectParams(project.value), defectId: id },
        query: carriedQuery(),
      },
      'push',
    )
  }

  /** close whatever detail is open (§2.5 Esc): behaves like Back — the
   *  bare registry with the carried query (the selection keys drop);
   *  Forward can still return. The DETAIL tab and the WIDTH die with
   *  the detail (v2 F2: both drop on close) */
  function closeDetail() {
    if (!selectionId.value) return
    const query = carriedQuery()
    delete query.tab
    delete query.s
    delete query.m
    delete query.full
    defectId.value = ''
    s.value = ''
    m.value = ''
    full.value = false
    go(
      {
        name: 'defects',
        params: projectParams(project.value),
        query,
      },
      'push',
    )
  }

  // deep links + Back/Forward into the detail drive the selection; the
  // selection is KEPT when the param goes away (leaving the detail is
  // not a close — the list pane keeps its context, like today). The
  // width key mirrors back the same way (Back out of ?full=1 lands in
  // the split), and a REMEMBERED full width (Q2) applies to a deep link
  // that carries no key of its own — one replace, never a loop.
  watch(
    () => [route.params.defectId, route.query.s, route.query.m, route.query.full, route.query.group_by] as const,
    ([id, sQ, mQ, fullQ, groupQ]) => {
      const v = typeof id === 'string' ? id : ''
      // the grouping mirrors the query the same way (Back/Forward
      // between two groupings, a foreign write): an unknown value reads None
      groupBy.value = parseGroupBy(groupQ)
      if (v) defectId.value = v
      // Back/Forward closing the detail (the bare registry route, empty
      // param) CLEARS the selection - the URL is the truth and the pane
      // must follow it (review fix: the old ignore-empty behavior left
      // the pane open after Back, a URL/pane mismatch)
      else if (route.name === 'defects') defectId.value = ''
      // the side channels mirror the query the same way: Back from a
      // queue/mute detail clears it, Forward restores it (the local
      // writes above already agree with the query, so this is a no-op
      // for them — only Back/Forward and foreign writes land here)
      s.value = typeof sQ === 'string' ? sQ : ''
      m.value = typeof mQ === 'string' ? mQ : ''
      full.value = fullQ === '1'
      // Q2 session memory: a fresh deep link with no width key of its
      // own adopts the session's last width (a written key, whatever
      // it says, always wins)
      if (selectionId.value && fullQ === undefined && sessionFull() === '1' && !full.value) {
        full.value = true
        writeQuery({ full: flagValue(true) })
      }
    },
  )

  return {
    project,
    chips,
    filter,
    sortKey,
    sortDir,
    cat,
    match,
    s,
    m,
    occ,
    sec,
    defectId,
    selectionId,
    detailTab,
    full,
    setChips,
    toggleChip,
    setDetailTab,
    setFull,
    setFilter,
    setCat,
    setMatchOverride,
    toggleSort,
    groupBy,
    setGroupBy,
    setS,
    setM,
    setOcc,
    setSec,
    openDefect,
    openSideRow,
    openCompare,
    closeDetail,
  }
}

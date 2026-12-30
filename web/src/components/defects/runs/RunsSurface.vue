<script setup lang="ts">
/**
 * RunsSurface (openspec fix-defect-runs-parity, opus 4.3): the ONE
 * Test runs tab — the same component family for every subject kind.
 * The owner's law, verbatim: "it is only like this in a confirmed
 * defect, why is it different for a suggestion? They should use
 * exactly the same." A suggestion is a defect that is not confirmed
 * yet; a mute suppresses a case — all three mount THIS surface:
 *
 *   defect      GET /defects/{id}/occurrences?scope=runs
 *               (the linked ∪ affected universe, the owner-round wire)
 *   suggestion  GET /triage/queue/{id}/occurrences?scope=runs
 *               (the same walk over the suggestion's shape — same
 *               matchState grammar, same retry law, same props fold)
 *   mute        GET /testcases/{caseId}/results (the query plane's
 *               case history, adapted client-side: the mute's universe
 *               IS its case's results; matched renders the bell-off
 *               muted chip)
 *
 * THE TOOL ROW (opus 3.1/3.2): line 1 = the Group-by segmented control
 * (a REAL radiogroup — one bordered container at control height,
 * joined segments, arrow keys — owner ruling 2026-11-11: the labels
 * read 'By test run' | 'By test name') + the loaded summary at the
 * right; line 2 = the shared CompareFilterBar. The 'Passed' chip is an
 * INCLUSION toggle (owner ruling 2): ON (default) shows passed rows,
 * OFF hides them — never a 'not passed' filter.
 *
 * The row grammar, the grouping toggle with its persisted preference
 * (tor.defects.runsGroupBy), the vs pairing and the pager are
 * RunsTab's laws, carried unchanged (see RunsRow/RunsGroupHeader for
 * the row and band anatomy).
 *
 * THE TAB FOLLOWS ITS PANE (openspec fix-touch-floors-rest, R2): the
 * tab lies in a sheet on a phone and in a split pane on a tablet or a
 * laptop, so the window's width says nothing. `.runs` is the container
 * `runs-pane`; at 767px or less the tool line wraps here, and a row and
 * a run's head take their lines (RunsRow, RunsGroupHeader), with a
 * mouse as with a finger.
 */
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { api } from '@/api/client'
import type { DefectOccurrenceView, HistoryItem, ResultDetail } from '@/api/types'
import { errorText } from '@/lib/errorText'
import { useSpaceNav } from '@/lib/spaceNav'
import { shortId as runShortId } from '@/lib/entityId'
import { fetchResultDoc } from '@/components/report/resultDoc'
import CompareFilterBar from '../compare/CompareFilterBar.vue'
import type { FilterChip } from '../compare/compareFilterBar.types'
import { rowVsSides, vsCompareTarget } from '../compare/comparePicker'
import RunsRow from './RunsRow.vue'
import { hasRowDisclosure, type RunsRowData, type RunsRowDoc } from './runsRow.model'
import RunsGroupHeader from './RunsGroupHeader.vue'
import type { RunsGroupData } from './runsGroupHeader.types'
import { useHistoryPrefs, parseHistoryColumnKey } from '@/stores/historyPrefs'
import { radioKeyNav } from '@/components/settings/rovingRadio'
import type { RunsSubjectKind } from './runsSurface.types'

/** compat re-export (fix-micro-2026-12-06 item 14): the type lives in
 *  ./runsSurface.types, where every language tool resolves it */
export type { RunsSubjectKind } from './runsSurface.types'

const props = defineProps<{
  project: string
  subjectKind: RunsSubjectKind
  /** the defect/suggestion/mute id */
  subjectId: string
  /** the mute's case (the query-plane feed's key) */
  subjectCaseId?: string
  /** the just-attached occurrence (Q9's merge-tier landing): the row
   *  carries a transient amber 'attached' mark — defects only */
  attachedResultId?: string
}>()

const { projectParams } = useSpaceNav()

// --- the wire: one row shape for every subject -----------------------------------

type MatchState = 'matched' | 'ran' | 'passed' | 'skipped'

/** the shared wire row: the triage feed's OccurrenceView widened by
 *  the match dimension (the runs scope carries it) */
interface RunsFeedRow extends DefectOccurrenceView {
  matchState?: MatchState
  caseFullName?: string
  resultFullName?: string
  retries?: number
  attempts?: {
    resultId: string
    status: string
    matched: boolean
    durationMs: number
    at: number
    attemptNo: number
  }[]
  runProperties?: Record<string, string>
}

/** the row's match state; a row without the wire field is an
 *  occurrence (the plain feed's law: every row matched) */
function stateOf(r: RunsFeedRow): MatchState {
  return r.matchState ?? 'matched'
}

interface RunGroup {
  testrunId: string
  runTitle: string
  branch: string
  lastAt: number
  runTotal: number | null
  runProperties: Record<string, string> | null
  rows: RunsFeedRow[]
}

const groups = ref<RunGroup[]>([])
const cursor = ref('')
const loading = ref(false)
const error = ref('')

// --- the Group-by toggle (owner round 3 item 7; labels + ARIA per the
//     2026-11-11 owner ruling; segmented control per opus 3.1/3.2) ----

type RunsGroupBy = 'runs' | 'tests'
const RUNS_GROUP_SESSION_KEY = 'tor.defects.runsGroupBy'

function loadRunsGroupBy(): RunsGroupBy {
  try {
    return sessionStorage.getItem(RUNS_GROUP_SESSION_KEY) === 'tests' ? 'tests' : 'runs'
  } catch {
    return 'runs' // no storage: the landing grouping stands
  }
}

const groupBy = ref<RunsGroupBy>(loadRunsGroupBy())
const segEl = ref<HTMLElement | null>(null)

function pickGroupBy(v: RunsGroupBy) {
  if (groupBy.value === v) return
  groupBy.value = v
  try {
    sessionStorage.setItem(RUNS_GROUP_SESSION_KEY, v)
  } catch {
    /* no storage: the choice still holds for this session */
  }
  reseedExpanded()
}

/** the radiogroup's arrow keys (opus 3.2): ←/→ walk the two options,
 *  Home/End land on the ends; focus follows the roving tabindex */
function onSegKeydown(e: KeyboardEvent) {
  if (!['ArrowLeft', 'ArrowRight', 'Home', 'End'].includes(e.key)) return
  const next = radioKeyNav(
    e.key,
    [
      { value: 'runs', disabled: false },
      { value: 'tests', disabled: false },
    ],
    groupBy.value,
  )
  if (!next) return
  e.preventDefault()
  pickGroupBy(next as RunsGroupBy)
  void nextTickThen(() => {
    segEl.value
      ?.querySelector<HTMLButtonElement>(`[data-testid="runs-groupby-${next}"]`)
      ?.focus()
  })
}

function nextTickThen(fn: () => void) {
  // nextTick without importing it twice: the surface's own scheduler
  requestAnimationFrame(fn)
}

/** the expansion seed keys of the ACTIVE grouping: the first three
 *  groups of the UNFILTERED feed (a filter never decides expansion) */
function seedKeys(): string[] {
  if (groupBy.value === 'runs') return groups.value.slice(0, 3).map((g) => g.testrunId)
  const seen = new Set<string>()
  const keys: string[] = []
  for (const g of groups.value)
    for (const r of g.rows) {
      if (!seen.has(r.caseId)) {
        seen.add(r.caseId)
        keys.push(r.caseId)
      }
    }
  return keys.slice(0, 3)
}

/** resultIds already placed: a keyset page overlap must not duplicate
 *  rows — a result belongs to exactly one run */
const placed = new Set<string>()

/** which groups are expanded (the first three by default, A7) */
const expanded = ref<ReadonlySet<string>>(new Set())

function reseedExpanded() {
  expanded.value = new Set(seedKeys())
}

// --- the feeds --------------------------------------------------------------------

let seq = 0
let rawHistory: HistoryItem[] = []

/** the subject's feed URL + params (the defect/suggestion triage feeds
 *  carry the runs scope; the mute rides the query plane's case
 *  history — its universe IS its case's results) */
function feedUrl(cursorVal: string): { path: string; params: Record<string, string | number> } {
  if (props.subjectKind === 'mute') {
    return {
      path: `/api/v1/projects/${props.project}/testcases/${props.subjectCaseId ?? ''}/results`,
      params: { limit: 200, order: 'created:desc', ...(cursorVal ? { after: cursorVal } : {}) },
    }
  }
  const base =
    props.subjectKind === 'defect'
      ? `/api/v1/projects/${props.project}/defects/${props.subjectId}/occurrences`
      : `/api/v1/projects/${props.project}/triage/queue/${props.subjectId}/occurrences`
  return { path: base, params: { limit: 50, scope: 'runs', ...(cursorVal ? { cursor: cursorVal } : {}) } }
}

/** the mute's adapter: the case history folded into the shared row
 *  shape — latest attempt per (case, run) is the row, the rest ride
 *  its attempt list (the retry law, client-side); a failure IS the
 *  mute's subject (matched), passes and skips derive honestly */
function adaptHistory(items: HistoryItem[]): RunGroup[] {
  const byPair = new Map<string, HistoryItem[]>()
  for (const h of items) {
    const key = `${h.caseId}\x00${h.testrun?.id ?? ''}`
    const list = byPair.get(key)
    if (list) list.push(h)
    else byPair.set(key, [h])
  }
  const out: RunGroup[] = []
  for (const [key, list] of byPair) {
    const [caseId, testrunId] = key.split('\x00')
    const sorted = [...list].sort((a, b) => (a.startMs ?? 0) - (b.startMs ?? 0))
    // the LATEST attempt is the row (the retry law): the newest
    // isLatest wins; the fallback is the newest by start time
    const latest = [...sorted].reverse().find((h) => h.isLatest) ?? sorted[sorted.length - 1]!
    const runProps: Record<string, string> = {}
    for (const [k, v] of Object.entries(h0(sorted).testrun?.properties ?? {})) {
      if (!k.startsWith('_')) runProps[k] = v
    }
    const attempts = sorted.map((h, i) => ({
      resultId: h.id,
      status: h.status,
      matched: h.status === 'failed' || h.status === 'broken',
      durationMs: h.duration ?? 0,
      at: h.startMs ?? 0,
      attemptNo: i + 1,
    }))
    const state: MatchState =
      latest.status === 'failed' || latest.status === 'broken'
        ? 'matched'
        : latest.status === 'passed'
          ? 'passed'
          : 'skipped'
    const row: RunsFeedRow = {
      resultId: latest.id,
      caseId: caseId ?? '',
      caseName: latest.fullName ?? caseId ?? '',
      caseFullName: latest.fullName ?? caseId ?? '',
      testrunId,
      runTitle: h0(sorted).testrun?.title ?? '',
      branch: runProps['branch'] ?? '',
      status: latest.status,
      durationMs: latest.duration ?? 0,
      messageFirstLine: latest.message ?? '',
      bodyDiffers: false,
      createdAt: latest.createdAt ?? latest.startMs ?? 0,
      runTotal: 0,
      matchState: state,
      retries: Math.max(0, sorted.length - 1),
      attempts,
      runProperties: runProps,
    }
    const g = out.find((x) => x.testrunId === testrunId)
    if (g) {
      g.rows.push(row)
      g.lastAt = Math.max(g.lastAt, row.createdAt)
    } else {
      out.push({
        testrunId,
        runTitle: row.runTitle,
        branch: row.branch,
        lastAt: row.createdAt,
        runTotal: null,
        runProperties: runProps,
        rows: [row],
      })
    }
  }
  return out
}

function h0(list: HistoryItem[]): HistoryItem {
  return list[0]!
}

async function load(reset: boolean) {
  const mySeq = ++seq
  if (reset) {
    groups.value = []
    cursor.value = ''
    expanded.value = new Set()
    placed.clear()
  }
  loading.value = true
  error.value = ''
  try {
    const feed = feedUrl(cursor.value)
    if (props.subjectKind === 'mute') {
      const env = await api<{ data: HistoryItem[]; links?: { next?: string } }>(feed.path, { params: feed.params })
      if (mySeq !== seq) return
      // the history pages by an `after` cursor riding links.next — a case
      // with more results than one page keeps its whole universe reachable
      // (never a silent cap): accumulate raw rows, re-fold the groups
      if (reset) rawHistory = []
      rawHistory = [...rawHistory, ...env.data]
      groups.value = adaptHistory(rawHistory)
      const nx = env.links?.next ?? ''
      cursor.value = nx ? (new URLSearchParams(nx.split('?')[1] ?? '').get('after') ?? '') : ''
    } else {
      const res = await api<{
        data: RunsFeedRow[]
        links: { next?: string }
      }>(feed.path, { params: feed.params })
      if (mySeq !== seq) return
      const merged = reset ? [] : [...groups.value]
      for (const r of res.data) {
        if (placed.has(r.resultId)) continue
        placed.add(r.resultId)
        const g = merged.find((x) => x.testrunId === r.testrunId)
        if (g) {
          g.rows.push(r)
          g.lastAt = Math.max(g.lastAt, r.createdAt)
        } else {
          merged.push({
            testrunId: r.testrunId,
            runTitle: r.runTitle,
            branch: r.branch,
            lastAt: r.createdAt,
            runTotal: r.runTotal ?? null,
            runProperties: r.runProperties ?? null,
            rows: [r],
          })
        }
      }
      groups.value = merged
      cursor.value = res.links?.next ?? ''
    }
    if (reset) reseedExpanded()
  } catch (err) {
    // guidance rides along (errorText): the tab's inline error line
    if (mySeq === seq) {
      const { message, guidance } = errorText(err)
      error.value = guidance ? `${message} ${guidance}` : message
    }
  } finally {
    if (mySeq === seq) loading.value = false
  }
}

watch(
  () => [props.project, props.subjectKind, props.subjectId, props.subjectCaseId] as const,
  () => void load(true),
  { immediate: true },
)

function toggleKey(key: string) {
  const next = new Set(expanded.value)
  if (next.has(key)) next.delete(key)
  else next.add(key)
  expanded.value = next
}

// --- Expand all / Collapse all (fix-ui-polish item 6: quiet buttons
//     on the tool row's first line; they act on the VISIBLE groups) ---

function expandAll() {
  expanded.value = new Set(displayGroups.value.map((g) => g.key))
}

function collapseAll() {
  expanded.value = new Set()
}

const allExpanded = computed(
  () =>
    displayGroups.value.length > 0 &&
    displayGroups.value.every((g) => expanded.value.has(g.key)),
)
const noneExpanded = computed(
  () => displayGroups.value.length === 0 || displayGroups.value.every((g) => !expanded.value.has(g.key)),
)

// --- the count sentences (opus 1.6: the visible anatomy is Counter +
//     'of N'; the FULL sentence rides title/aria) ----------------------------------

const subjectNoun = computed(() => {
  if (props.subjectKind === 'suggestion') return 'this suggestion'
  if (props.subjectKind === 'mute') return 'the muted case'
  return 'this defect'
})

/** the visible count tail after the Counter island: run groups show
 *  'of N' (the full sentence rides title/aria, opus 1.6); case groups
 *  keep their words — 'of N runs matched' is the group's meaning */
function countTail(m: number | null, kind: 'run' | 'case'): string {
  if (kind === 'case') return ` of ${m ?? 0} runs ${props.subjectKind === 'mute' ? 'muted' : 'matched'}`
  return m !== null ? ` of ${m}` : ' failures'
}

/** the run group's sentence: "3 of 412 failed with this defect" */
function groupSentence(g: RunGroup): { n: number; m: number | null; sentence: string } {
  const n = g.rows.filter((r) => stateOf(r) === 'matched').length
  const m = g.runTotal !== null && g.runTotal > 0 ? g.runTotal : null
  const tail = m !== null ? ` of ${m}` : ''
  const verb =
    props.subjectKind === 'mute'
      ? ` failed in ${subjectNoun.value}`
      : props.subjectKind === 'suggestion'
        ? ' failed matching this suggestion'
        : ' failed with this defect'
  return { n, m, sentence: `${n}${tail}${verb}` }
}

/** the case group's sentence: "2 of 3 runs matched" (a mute's runs
 *  read 'muted' — its match dimension IS the mute) */
function caseSentence(caseId: string): { n: number; m: number; sentence: string } {
  let m = 0
  let n = 0
  for (const g of groups.value) {
    for (const r of g.rows) {
      if (r.caseId !== caseId) continue
      m++
      if (stateOf(r) === 'matched') n++
    }
  }
  const word = props.subjectKind === 'mute' ? 'muted' : 'matched'
  return { n, m, sentence: `${n} of ${m} runs ${word}` }
}

// --- the run properties surface (owner round 3, item 8; opus 1.2 rides
//     the line inside the band block) ----------------------------------------------

const historyPrefs = useHistoryPrefs()
onMounted(() => void historyPrefs.load())

/** the user's chosen property keys for this project, chosen order */
const chosenPropKeys = computed(() =>
  historyPrefs
    .columnsFor(props.project)
    .map(parseHistoryColumnKey)
    .filter((p): p is { lane: 'prop'; key: string } => p !== null && p.lane === 'prop')
    .map((p) => p.key),
)

/** one run's properties in display order: chosen-first (the
 *  settings-defined subset, this run's values only — absent keys
 *  render nothing, the history law), then the ad-hoc rest key-ASC.
 *  withBranch=false drops `branch` (the surface beside the line
 *  already carries it as its own chip) */
function orderedRunProps(
  p: Record<string, string> | null | undefined,
  withBranch: boolean,
): [string, string][] {
  if (!p) return []
  const out: [string, string][] = []
  const seen = new Set<string>()
  for (const k of chosenPropKeys.value) {
    if (k === 'branch') {
      seen.add(k)
      continue
    }
    if (k in p) {
      out.push([k, p[k]!])
      seen.add(k)
    }
  }
  for (const k of Object.keys(p).sort()) {
    if (seen.has(k) || k === 'branch') continue
    out.push([k, p[k]!])
  }
  if (withBranch && 'branch' in p) out.push(['branch', p['branch']!])
  return out
}

const PROP_LINE_CAP = 4
const PROP_ROW_CAP = 2

function linePropsOf(g: RunGroup): [string, string][] {
  return orderedRunProps(g.runProperties, false).slice(0, PROP_LINE_CAP)
}

function hiddenPropsOf(g: RunGroup): [string, string][] {
  const line = new Set(linePropsOf(g).map(([k]) => k))
  return orderedRunProps(g.runProperties, false).filter(([k]) => !line.has(k))
}

function rowPropChips(r: RunsFeedRow): [string, string][] {
  return orderedRunProps(r.runProperties, false).slice(0, PROP_ROW_CAP)
}

const loadedAll = computed(() => !cursor.value)

// --- the in-tab filters: the match dimension + the M8 compare bar's
//     dimensions + the Passed INCLUSION toggle (owner ruling 2) --------

type ChipKey = 'match' | 'nomatch' | 'passed' | 'failed' | 'broken' | 'changed' | 'branch'

const filterText = ref('')
/** the pressed chips; 'passed' starts PRESSED — the inclusion default
 *  (passed rows visible, exactly the pre-ruling behavior) */
const pressedChips = ref<ReadonlySet<ChipKey>>(new Set(['passed']))

function resetFilter() {
  filterText.value = ''
  pressedChips.value = new Set(['passed'])
}

/** every LOADED row: counts read the whole set; filters only decide
 *  VISIBILITY, never the counts */
const allRows = computed(() => groups.value.flatMap((g) => g.rows))

/** the branch of the subject's newest occurrence (the current-run
 *  context); '' = no branch dimension in the feed */
const currentBranch = computed(() => {
  let newest: RunsFeedRow | null = null
  for (const r of allRows.value)
    if (!newest || r.createdAt > newest.createdAt) newest = r
  return newest?.branch ?? ''
})

const chipCounts = computed(() => {
  let match = 0
  let nomatch = 0
  let passed = 0
  let failed = 0
  let broken = 0
  let changed = 0
  let branch = 0
  for (const r of allRows.value) {
    if (stateOf(r) === 'matched') match++
    else if (stateOf(r) === 'ran') nomatch++
    if (stateOf(r) === 'passed') passed++
    if (r.status === 'failed') failed++
    else if (r.status === 'broken') broken++
    if (r.bodyDiffers) changed++
    if (currentBranch.value && r.branch === currentBranch.value) branch++
  }
  return { match, nomatch, passed, failed, broken, changed, branch }
})

const chips = computed<FilterChip[]>(() => {
  const c = chipCounts.value
  const b = currentBranch.value
  const noun = subjectNoun.value
  const out: FilterChip[] = []
  // the match dimension: hidden for a mute (its dimension IS the mute;
  // the bell-off chip says it on every failure row)
  if (props.subjectKind !== 'mute') {
    out.push(
      {
        key: 'match',
        label: 'Match',
        count: c.match,
        tone: 'failed',
        pressed: pressedChips.value.has('match'),
        disabled: c.match === 0,
        testid: 'runs-chip-match',
        title: `Rows where ${noun} matched the failure`,
      },
      {
        key: 'nomatch',
        label: 'No match',
        count: c.nomatch,
        pressed: pressedChips.value.has('nomatch'),
        disabled: c.nomatch === 0,
        testid: 'runs-chip-nomatch',
        title: `Rows where the case ran, ${noun} did not match, and it did not pass`,
      },
    )
  }
  // the Passed INCLUSION toggle (owner ruling 2026-11-11): ON = passed
  // rows included (the default), OFF = hidden; same chip grammar
  out.push({
    key: 'passed',
    label: 'Passed',
    count: c.passed,
    pressed: pressedChips.value.has('passed'),
    disabled: c.passed === 0,
    testid: 'runs-chip-passed',
    title: 'Include passed results',
    // the bar renders aria-pressed; the inclusion reading is the title
  })
  out.push(
    {
      key: 'failed',
      label: 'Failed',
      count: c.failed,
      tone: 'failed',
      pressed: pressedChips.value.has('failed'),
      disabled: c.failed === 0,
      testid: 'runs-chip-failed',
    },
    {
      key: 'broken',
      label: 'Broken',
      count: c.broken,
      tone: 'broken',
      pressed: pressedChips.value.has('broken'),
      disabled: c.broken === 0,
      testid: 'runs-chip-broken',
    },
    {
      key: 'changed',
      label: 'Changed',
      count: c.changed,
      toneClass: 'diff',
      pressed: pressedChips.value.has('changed'),
      disabled: c.changed === 0,
      testid: 'runs-chip-changed',
      title:
        'Occurrences whose failure body differs from the first occurrence of the subject',
    },
    {
      key: 'branch',
      label: 'This branch',
      count: c.branch,
      pressed: pressedChips.value.has('branch'),
      disabled: c.branch === 0,
      testid: 'runs-chip-branch',
      title: b
        ? `Only occurrences on branch ${b}`
        : 'No branch on the runs of this subject',
    },
  )
  return out
})

function onChip(key: string) {
  const k = key as ChipKey
  const next = new Set(pressedChips.value)
  if (next.has(k)) next.delete(k)
  else next.add(k)
  pressedChips.value = next
}

/** the text predicate: the test's names (case full name, the attempt's
 *  own, the legacy name), run (title, RUN- short id, tail) or branch
 *  carry the needle */
function rowTextHits(r: RunsFeedRow): boolean {
  const needle = filterText.value.trim().toLowerCase()
  if (!needle) return true
  const primary = r.caseFullName || r.resultFullName || r.caseName || r.resultId
  return (
    primary.toLowerCase().includes(needle) ||
    r.caseName.toLowerCase().includes(needle) ||
    r.runTitle.toLowerCase().includes(needle) ||
    (r.testrunId || '').toLowerCase().includes(needle) ||
    r.branch.toLowerCase().includes(needle)
  )
}

/** the chip predicate: the match chips OR within their dimension, the
 *  status chips OR within theirs, Changed and This branch AND with
 *  everything, and the Passed toggle HIDES passed rows when OFF */
function rowPassesChips(r: RunsFeedRow): boolean {
  const p = pressedChips.value
  if (!p.has('passed') && stateOf(r) === 'passed') return false
  let matchWanted = false
  let matchHit = false
  for (const k of p) {
    if (k !== 'match' && k !== 'nomatch') continue
    matchWanted = true
    if (k === 'match' && stateOf(r) === 'matched') matchHit = true
    if (k === 'nomatch' && stateOf(r) === 'ran') matchHit = true
  }
  if (matchWanted && !matchHit) return false
  let statusWanted = false
  let statusHit = false
  for (const k of p) {
    if (k !== 'failed' && k !== 'broken') continue
    statusWanted = true
    if (r.status === k) statusHit = true
  }
  if (statusWanted && !statusHit) return false
  if (p.has('changed') && !r.bodyDiffers) return false
  if (
    p.has('branch') &&
    !(currentBranch.value !== '' && r.branch === currentBranch.value)
  )
    return false
  return true
}

// --- the per-row vs grammar (M8) ---------------------------------------------------

/** the base run of each loaded run: its next-older neighbor in the
 *  loaded feed; null = no older run loaded */
const baseRunOf = computed(() => {
  const m = new Map<string, RunGroup | null>()
  const list = groups.value
  for (let i = 0; i < list.length; i++)
    m.set(list[i]!.testrunId, list[i + 1] ?? null)
  return m
})

/** the visible rows with their vs pairing resolved */
const visibleGroups = computed(() => {
  const out: (RunGroup & { rows: RunsRowData[] })[] = []
  for (const g of groups.value) {
    const base = baseRunOf.value.get(g.testrunId) ?? null
    const baseOccs = base
      ? base.rows.filter((r) => stateOf(r) === 'matched')
      : []
    const rows: RunsRowData[] = []
    for (const r of g.rows) {
      if (!rowTextHits(r) || !rowPassesChips(r)) continue
      const showVs = stateOf(r) === 'matched' || stateOf(r) === 'ran'
      const sides =
        base && showVs ? rowVsSides(r, baseOccs) : { base: null, current: r }
      const vs = showVs ? vsCompareTarget(props.project, sides, projectParams(props.project).spaceId) : null
      rows.push({
        resultId: r.resultId,
        caseId: r.caseId,
        caseName: r.caseName,
        testrunId: r.testrunId,
        runTitle: r.runTitle,
        branch: r.branch,
        status: r.status,
        durationMs: r.durationMs,
        messageFirstLine: r.messageFirstLine,
        bodyDiffers: r.bodyDiffers,
        createdAt: r.createdAt,
        matchState: stateOf(r),
        caseFullName: r.caseFullName,
        resultFullName: r.resultFullName,
        retries: r.retries ?? 0,
        attempts: r.attempts ?? [],
        rowProps: rowPropChips(r),
        vs,
        showVs,
        vsReason: vs
          ? ''
          : base
            ? `This case has no occurrence of ${subjectNoun.value} in ${shortId(base.testrunId)} to compare with.`
            : `No older run of ${subjectNoun.value} is loaded to compare with.`,
        vsBase: vs && base ? shortId(base.testrunId) : '',
        // M6: no older run is loaded — this compare-capable row anchors
        // the timeline (the Base glyph in its compare cell)
        baseline: showVs && !base,
      })
    }
    if (rows.length > 0) out.push({ ...g, rows })
  }
  return out
})

/** the run id's display form, through the ONE entity law (S4): the
 *  old private formatter retired — shortId('run', …) owns prefix + the
 *  last-7 tail + passthrough for foreign shapes */
function shortId(id: string): string {
  return runShortId('run', id)
}

// --- the By-test-name grouping (owner round 3, item 7) -----------------------------

interface CaseGroup {
  caseId: string
  label: string
  lastAt: number
  rows: RunsRowData[]
}

const visibleCaseGroups = computed<CaseGroup[]>(() => {
  if (groupBy.value !== 'tests') return []
  const byCase = new Map<string, CaseGroup>()
  for (const g of visibleGroups.value) {
    for (const r of g.rows) {
      let c = byCase.get(r.caseId)
      if (!c) {
        c = {
          caseId: r.caseId,
          label: r.caseFullName || r.resultFullName || r.caseName || r.resultId,
          lastAt: r.createdAt,
          rows: [],
        }
        byCase.set(r.caseId, c)
      }
      c.rows.push(r)
      c.lastAt = Math.max(c.lastAt, r.createdAt)
    }
  }
  return [...byCase.values()]
})

/** the display groups: run bands under 'runs', case bands under 'tests' */
const displayGroups = computed<(RunsGroupData & { rows: RunsRowData[] })[]>(() => {
  if (groupBy.value === 'tests')
    return visibleCaseGroups.value.map((c) => {
      const s = caseSentence(c.caseId)
      return {
        kind: 'case' as const,
        key: c.caseId,
        countMatched: s.n,
        countTotal: s.m,
        countSentence: s.sentence,
        countTailText: countTail(s.m, 'case'),
        lastAt: c.lastAt,
        runTitle: '',
        branch: '',
        lineProps: [],
        hiddenProps: [],
        allProps: [],
        label: c.label,
        rows: c.rows,
      }
    })
  return visibleGroups.value.map((g) => {
    const s = groupSentence(g)
    return {
      kind: 'run' as const,
      key: g.testrunId,
      countMatched: s.n,
      countTotal: s.m,
      countSentence: s.sentence,
      countTailText: countTail(s.m, 'run'),
      lastAt: g.lastAt,
      runTitle: g.runTitle,
      branch: g.branch,
      lineProps: linePropsOf(g),
      hiddenProps: hiddenPropsOf(g),
      allProps: orderedRunProps(g.runProperties, true),
      label: '',
      rows: g.rows,
    }
  })
})

/** the tool row's loaded summary (fix-ui-polish item 5): the honest
 *  universe line 'N test runs · N tests', stating 'loaded so far'
 *  when a page is still behind the pager */
const summaryLine = computed(() => {
  const runs = groups.value.length
  const tests = new Set(allRows.value.map((r) => r.caseId)).size
  const base = `${runs} test run${runs === 1 ? '' : 's'} · ${tests} test${tests === 1 ? '' : 's'}`
  return loadedAll.value ? base : `${base} loaded so far`
})

// --- the keyboard tree walk (fix-ui-polish item 8; the CaseRunGroups
//     grammar): the surface is a role=tree — group bands are level-1
//     treeitems, rows level 2; ↑/↓ walk the visible stops, →/←
//     expand/collapse, Home/End land on the ends, Enter OPENS (a group
//     toggles, a row follows its result link) --------------------------

const treeEl = ref<HTMLElement | null>(null)
const focusKey = ref('')

interface TreeStop {
  key: string
  kind: 'group' | 'row'
  /** the stop's group (a row's parent band) */
  groupKey: string
}

/** the VISIBLE flat list (collapsed groups' rows are not stops) */
const treeStops = computed<TreeStop[]>(() => {
  const out: TreeStop[] = []
  for (const g of displayGroups.value) {
    out.push({ key: g.key, kind: 'group', groupKey: g.key })
    if (expanded.value.has(g.key))
      for (const r of g.rows) out.push({ key: r.resultId, kind: 'row', groupKey: g.key })
  }
  return out
})

/** the ONE tab stop: the focused stop while it stays visible, else
 *  the first stop (a collapsed group releases the walk's stop) */
const treeTabstop = computed(() => {
  const stops = treeStops.value
  return stops.some((s) => s.key === focusKey.value) ? focusKey.value : (stops[0]?.key ?? '')
})

watch(treeStops, (stops) => {
  if (!stops.some((s) => s.key === focusKey.value)) focusKey.value = stops[0]?.key ?? ''
})

function stopTabIndex(key: string): 0 | -1 {
  return treeTabstop.value === key ? 0 : -1
}

/** attribute-selector escape: jsdom may lack CSS.escape — a minimal
 *  quotes/backslash escape covers the key grammar we emit */
function selEscape(s: string): string {
  if (typeof CSS !== 'undefined' && typeof CSS.escape === 'function') return CSS.escape(s)
  return s.replace(/["\\]/g, '\\$&')
}

function focusStop(key: string) {
  focusKey.value = key
  void nextTick(() => {
    treeEl.value?.querySelector<HTMLElement>(`[data-tree-key="${selEscape(key)}"]`)?.focus()
  })
}

function findRow(key: string): RunsRowData | undefined {
  for (const g of displayGroups.value)
    for (const r of g.rows) if (r.resultId === key) return r
  return undefined
}

function onTreeKeydown(e: KeyboardEvent) {
  const t = e.target as HTMLElement
  const key = t.dataset.treeKey ?? ''
  if (!key) return // only the tree's own stops carry keys
  if (e.ctrlKey || e.metaKey || e.altKey) return
  const stops = treeStops.value
  const idx = stops.findIndex((s) => s.key === key)
  const stop = stops[idx]
  if (!stop) return
  const stopEvent = () => {
    e.preventDefault()
    e.stopPropagation()
  }
  switch (e.key) {
    case 'ArrowDown': {
      stopEvent()
      const next = stops[idx + 1]
      if (next) focusStop(next.key)
      break
    }
    case 'ArrowUp': {
      stopEvent()
      const prev = stops[idx - 1]
      if (prev) focusStop(prev.key)
      break
    }
    case 'Home': {
      stopEvent()
      if (stops[0]) focusStop(stops[0]!.key)
      break
    }
    case 'End': {
      stopEvent()
      const last = stops[stops.length - 1]
      if (last) focusStop(last.key)
      break
    }
    case 'ArrowRight': {
      if (stop.kind === 'group') {
        stopEvent()
        if (!expanded.value.has(stop.key)) toggleKey(stop.key)
        else {
          const firstRow = stops[idx + 1]
          if (firstRow && firstRow.kind === 'row') focusStop(firstRow.key)
        }
      } else {
        const row = findRow(key)
        if (row && hasRowDisclosure(row) && !isRowExpanded(row)) {
          stopEvent()
          toggleRow(row)
        }
      }
      break
    }
    case 'ArrowLeft': {
      if (stop.kind === 'group') {
        if (expanded.value.has(stop.key)) {
          stopEvent()
          toggleKey(stop.key)
        }
      } else {
        stopEvent()
        const row = findRow(key)
        if (row && isRowExpanded(row)) toggleRow(row)
        else focusStop(stop.groupKey)
      }
      break
    }
    case 'Enter':
    case ' ': {
      stopEvent()
      if (stop.kind === 'group') toggleKey(stop.key)
      else {
        // Enter OPENS: the row's primary action is its result link
        const el = treeEl.value?.querySelector<HTMLElement>(`[data-tree-key="${selEscape(key)}"]`)
        el?.querySelector<HTMLAnchorElement>('a.r-main')?.click()
      }
      break
    }
  }
}

// --- the row docs (fetch once per row on first expand) -----------------------------

const expandedRows = ref<ReadonlySet<string>>(new Set())
const rowDocs = ref<Map<string, RunsRowDoc | 'loading'>>(new Map())

watch(
  () => [props.project, props.subjectKind, props.subjectId] as const,
  () => {
    expandedRows.value = new Set()
    rowDocs.value = new Map()
    resetFilter()
  },
)

function isRowExpanded(r: RunsRowData): boolean {
  return expandedRows.value.has(r.resultId)
}

function toggleRow(r: RunsRowData) {
  const next = new Set(expandedRows.value)
  if (next.has(r.resultId)) {
    next.delete(r.resultId)
    expandedRows.value = next
    return
  }
  next.add(r.resultId)
  expandedRows.value = next
  const failure = r.status === 'failed' || r.status === 'broken' || r.status === 'unknown'
  if (failure) void ensureRowDoc(r)
}

async function ensureRowDoc(r: RunsRowData) {
  if (rowDocs.value.has(r.resultId)) return
  rowDocs.value.set(r.resultId, 'loading')
  try {
    const doc: ResultDetail = await fetchResultDoc(
      props.project,
      r.testrunId,
      r.resultId,
    )
    rowDocs.value.set(r.resultId, {
      status: doc.status || r.status || 'failed',
      message: doc.error?.message ?? r.messageFirstLine ?? '',
      trace: doc.error?.trace ?? '',
    })
  } catch {
    // retention-pruned or hidden: the feed's own line rides the SAME
    // block (trace empty hides the copy/download/fullscreen verbs)
    rowDocs.value.set(r.resultId, {
      status: r.status || 'failed',
      message: r.messageFirstLine ?? '',
      trace: '',
    })
  }
}

/** the transient attached mark: the just-attached occurrence rides the
 *  row even when it is an earlier attempt inside the collapsible */
function carriesAttached(r: RunsRowData): boolean {
  return (
    r.resultId === props.attachedResultId ||
    (props.attachedResultId
      ? r.attempts.some((a) => a.resultId === props.attachedResultId)
      : false)
  )
}

const emptyCopy = computed(() => {
  if (props.subjectKind === 'suggestion')
    return 'No retained runs exercised this suggestion\u2019s test cases.'
  if (props.subjectKind === 'mute')
    return 'No retained runs exercised the muted test case.'
  return 'No retained runs exercised this defect\u2019s test cases.'
})
</script>

<template>
  <div
    class="runs"
    data-testid="runs-tab"
  >
    <p
      v-if="loading && !groups.length"
      class="r-note"
      aria-busy="true"
    >
      Loading test runs…
    </p>
    <p
      v-else-if="error"
      class="r-note r-err"
    >
      Test runs did not load: {{ error }}
      <button
        class="r-retry tor-hit"
        type="button"
        @click="load(true)"
      >
        Retry
      </button>
    </p>
    <p
      v-else-if="!groups.length"
      class="r-note"
    >
      {{ emptyCopy }}
    </p>
    <template v-else>
      <!-- opus 3.1/3.2: the tool row is TWO lines — line 1 the Group-by
           segmented control (a real radiogroup, control height, joined
           segments, arrow keys; labels per the owner ruling) with the
           loaded summary at the right; line 2 the shared compare bar -->
      <div class="r-tools">
        <div class="r-tools-line">
          <div
            class="r-groupby"
            data-testid="runs-groupby"
          >
            <span
              id="runs-groupby-label"
              class="r-groupby-word"
            >Group by</span>
            <div
              ref="segEl"
              class="r-seg"
              role="radiogroup"
              aria-labelledby="runs-groupby-label"
              @keydown="onSegKeydown"
            >
              <button
                type="button"
                role="radio"
                class="r-seg-btn tor-ring-inset tor-hit"
                :class="{ on: groupBy === 'runs' }"
                :aria-checked="groupBy === 'runs'"
                :tabindex="groupBy === 'runs' ? 0 : -1"
                data-testid="runs-groupby-runs"
                title="One group per test run, its tests listed under it"
                @click="pickGroupBy('runs')"
              >
                By test run
              </button>
              <button
                type="button"
                role="radio"
                class="r-seg-btn tor-ring-inset tor-hit"
                :class="{ on: groupBy === 'tests' }"
                :aria-checked="groupBy === 'tests'"
                :tabindex="groupBy === 'tests' ? 0 : -1"
                data-testid="runs-groupby-tests"
                title="One group per test name, its runs listed under it"
                @click="pickGroupBy('tests')"
              >
                By test name
              </button>
            </div>
          </div>
          <!-- fix-ui-polish item 6: the quiet list verbs — expand and
               collapse every visible group; disabled when there is
               nothing left to do (an honest quiet state) -->
          <button
            class="r-quiet tor-hit"
            type="button"
            data-testid="runs-expand-all"
            :disabled="allExpanded"
            title="Expand every group"
            @click="expandAll"
          >
            Expand all
          </button>
          <button
            class="r-quiet tor-hit"
            type="button"
            data-testid="runs-collapse-all"
            :disabled="noneExpanded"
            title="Collapse every group"
            @click="collapseAll"
          >
            Collapse all
          </button>
          <span class="r-fill" />
          <span
            class="r-summary tor-nums"
            data-testid="runs-summary"
          >{{ summaryLine }}</span>
        </div>
        <CompareFilterBar
          v-model:filter="filterText"
          class="cfb"
          :chips="chips"
          filter-placeholder="Filter tests, runs, branches…"
          filter-label="Filter rows by test, run or branch"
          aria-label="Filter the subject's test runs"
          @chip="onChip"
        />
      </div>
      <p
        v-if="!displayGroups.length"
        class="r-note"
        data-testid="runs-filter-empty"
      >
        No rows match the current filter.
        <button
          class="r-retry tor-hit"
          type="button"
          data-testid="runs-filter-clear"
          @click="resetFilter"
        >
          Clear filter
        </button>
      </p>
      <template v-else>
        <!-- fix-ui-polish item 8: the list is a TREE — group bands at
             level 1, rows at level 2, ONE roving tab stop; the keys
             walk, expand and open (see onTreeKeydown) -->
        <div
          ref="treeEl"
          class="r-tree"
          role="tree"
          :aria-label="`Test runs of ${subjectNoun}`"
          data-testid="runs-tree"
          @keydown="onTreeKeydown"
        >
          <section
            v-for="g in displayGroups"
            :key="g.key"
            class="r-group"
            :data-testid="g.kind === 'run' ? `runs-group-${g.key}` : `runs-case-${g.key}`"
          >
            <RunsGroupHeader
              :project="project"
              :group="g"
              :expanded="expanded.has(g.key)"
              :tree-tabindex="stopTabIndex(g.key)"
              @toggle="toggleKey(g.key)"
            />
            <div
              v-if="expanded.has(g.key)"
              :id="`runs-group-rows-${g.key}`"
              role="group"
            >
              <RunsRow
                v-for="r in g.rows"
                :key="r.resultId"
                :project="project"
                :row="r"
                :group-by="groupBy"
                :subject-kind="subjectKind"
                :expanded="isRowExpanded(r)"
                :doc="rowDocs.get(r.resultId)"
                :attached="subjectKind === 'defect' && carriesAttached(r)"
                :tree-tabindex="stopTabIndex(r.resultId)"
                @toggle="toggleRow(r)"
              />
            </div>
          </section>
        </div>
      </template>
      <!-- the pager stays reachable under an active filter: a later
           page may hold the matches the current one lacks -->
      <!-- S4 (the recorded ruling): this feed pages by cursor with NO
           honest total, so TorLoadMore's "x of y" count cannot live
           here — the pager adopts the shared ghost-button anatomy
           instead (the label STAYS while loading, a 12px spinner fades
           in, §5.2 minus the impossible count) -->
      <p
        v-if="!loadedAll"
        class="r-more"
      >
        <button
          class="tor-btn ghost small r-retry"
          type="button"
          :disabled="loading"
          :aria-busy="loading || undefined"
          data-testid="runs-load-more"
          @click="load(false)"
        >
          <TorIcon
            v-if="loading"
            class="tor-spin"
            name="refresh"
            :size="12"
            aria-hidden="true"
          />
          Load more
        </button>
      </p>
    </template>
  </div>
</template>

<style scoped>
.runs {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
  container: runs-pane / inline-size;
}
.r-note {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.r-err {
  color: var(--color-text-primary);
}
.r-retry {
  margin-left: 6px;
  padding: 1px 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.r-retry:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
}
.r-retry:disabled {
  opacity: 0.55;
  cursor: default;
}
.r-group {
  min-width: 0;
}
/* ══ opus 3.1/3.2: the TWO-LINE tool row */
.r-tools {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  min-width: 0;
  margin: 0 0 var(--tor-space-2);
}
.r-tools-line {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  min-height: var(--tor-control-h);
}
.r-tools .cfb {
  margin: 0;
}
.r-groupby {
  flex: none;
  display: inline-flex;
  align-items: center;
  gap: 6px;
}
.r-groupby-word {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
/* the segmented control: ONE bordered container at control height,
 * joined segments (the border between them, never around each) */
.r-seg {
  display: inline-flex;
  align-items: stretch;
  height: var(--tor-control-h);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  overflow: hidden;
}
.r-seg-btn {
  display: inline-flex;
  align-items: center;
  padding: 0 12px;
  border: 0;
  border-left: 1px solid var(--color-border-subtle);
  background: transparent;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.r-seg-btn:first-child {
  border-left: 0;
}
.r-seg-btn:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.r-seg-btn[aria-checked='true'] {
  background: var(--color-accent-bg-subtle);
  color: var(--color-text-primary);
  font-weight: 600;
}
/* the loaded summary, right-aligned on line 1 */
.r-summary {
  flex: none;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  white-space: nowrap;
}
/* the quiet list verbs (fix-ui-polish item 6): the r-retry chip
 * grammar — bordered, control height, quiet until hovered */
.r-quiet {
  flex: none;
  padding: 1px 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.r-quiet:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.r-quiet:disabled {
  opacity: 0.55;
  cursor: default;
}
.r-fill {
  flex: 1;
}
.r-more {
  margin: var(--tor-space-2) 0 0;
}
/* a narrow pane: the grouping switch, then the two verbs, the summary at
 * the right, on as many lines as they need */
@container runs-pane (max-width: 767px) {
  .r-tools-line {
    flex-wrap: wrap;
    row-gap: var(--tor-space-2);
  }
  .r-fill {
    display: none;
  }
  .r-summary {
    margin-left: auto;
  }
}
/* THE FLOOR (openspec fix-touch-floors-rest): the verbs wear the band,
 * so their lines stand apart by its reach: 20px between the tool lines,
 * 18 over the filter field, 10 round the line of Retry and Clear filter.
 * The switch lets its segments' bands through: its end segments carry
 * the corners the clip drew */
@media (pointer: coarse) {
  .r-seg {
    overflow: visible;
  }
  .r-seg-btn:first-child {
    border-radius: var(--tor-radius-control) 0 0 var(--tor-radius-control);
  }
  .r-seg-btn:last-child {
    border-radius: 0 var(--tor-radius-control) var(--tor-radius-control) 0;
  }
  .r-tools {
    gap: 18px;
  }
  .r-tools-line {
    row-gap: 20px;
  }
  .r-note:has(.r-retry) {
    padding-block: 10px;
  }
}
</style>

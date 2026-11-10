<script setup lang="ts">
/**
 * RunsTab (openspec add-defect-view-refactoring, redesign A7 → V3-C,
 * owner round 2026-11-10 items 1+2+3+5): the defect's exercise universe
 * grouped by run — the paged keyset GET /defects/{id}/occurrences
 * ?scope=runs (newest first) with "Load more".
 *
 * THE ROW SET (the owner's item 3): one row per (case, run) pair —
 * linked and affected cases × their LATEST attempt in every run that
 * executed them. A row is not only a match: matchState says honestly
 * which of the three derivations holds (matched this signature / ran
 * this case without a match / passed in this run), derived on the wire
 * from what the DB knows. The owner: "I need clearly to see if it
 * matches the signature."
 *
 * THE LABEL (item 2): the test's FULL NAME is the primary label; the
 * res_ id rides as auxiliary mono ("it is more important than the
 * res_ id").
 *
 * RETRIES (item 5): attempts of one (case, run) pair NEVER render as
 * peer rows. The LAST attempt is the row; the retry count rides as an
 * icon+number affordance on it; the full attempt list (each with its
 * own match flag) lives in the collapsible under the row.
 *
 * MATCH CHIPS (item 3): Match / No match / No passed over the match
 * dimension, client-side, whole-set counts (the M8 chip law). "Bottom
 * match" is not derivable from the wire (an occurrence is binary: this
 * signature matched or it did not); it collapses into Match until a
 * signature-window tier exists on the wire.
 *
 * M8 keeps its laws: the shared CompareFilterBar mounts as a consumer
 * (Failed/Broken/Changed/This branch chips join the match dimension);
 * the run header is a disclosure button with the run link as its
 * SIBLING — no interactive element ever nests inside another; every
 * failure row carries the per-row vs verb pairing this row with the
 * SAME CASE's newest occurrence in the base run (a passed row carries
 * none: there is no failure to diff).
 *
 * V3 §2: an EXPANDED failure renders through the report's ONE error
 * renderer (ResultErrorBlock), fetched once per row on first expand.
 *
 * OWNER ROUND 3 (2026-11-10, items 7+8): the tab gains a GROUP-BY
 * toggle — Test runs (the landing grouping) or TESTS (the same rows
 * regrouped by test case: the group carries the case's full name and
 * its match summary, the runs listed under it with their per-run
 * match badges) — remembered in sessionStorage
 * (tor.defects.runsGroupBy). The RUN GROUP HEADERS carry the run's
 * PROPERTIES ("similar to the history"): the wire's runProperties
 * (the run detail's own fold: last source wins, _-prefixed internal
 * keys stripped) render as a compact props line under the run title
 * — the history view's chosen property subset first (the
 * settings-defined set, historyPrefs), the ad-hoc keys after — with
 * the FULL set one popover away (values are never tooltip-only; the
 * line shows the top properties, the popover shows all, branch
 * included). Under the Tests grouping each row carries its run's
 * CHOSEN prop chips (the history row grammar) and the run identity as
 * its context label — no new wire: the same rows, regrouped.
 */
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import type { RouteLocationRaw } from 'vue-router'
import { PreactIsland } from '@/lib/preactIsland'
import { TreeItemIcon } from '@allurereport/web-components/core'
import { api } from '@/api/client'
import type { DefectOccurrenceView, ResultDetail } from '@/api/types'
import { errorText } from '@/lib/errorText'
import { humanDuration, relTime } from '@/lib/format'
import { resultReportPath } from '@/lib/reportUrls'
import { runNameTail, shortRunId } from '@/lib/runIdentity'
import { useHistoryPrefs, parseHistoryColumnKey } from '@/stores/historyPrefs'
import TorIcon from '@/components/TorIcon.vue'
import ResultErrorBlock from '@/components/report/ResultErrorBlock.vue'
import { fetchResultDoc } from '@/components/report/resultDoc'
import CompareFilterBar, {
  type FilterChip,
} from '../compare/CompareFilterBar.vue'
import { rowVsSides, vsCompareTarget } from '../compare/comparePicker'

const props = defineProps<{
  project: string
  defectId: string
  /** the just-attached occurrence (Q9's merge-tier landing): the row
   *  carries a transient amber 'attached' mark — emphasis for the
   *  triager's eye, gone on the next selection */
  attachedResultId?: string
}>()

/** one attempt of a (case, run) pair on the wire (the retry law) */
interface AttemptRow {
  resultId: string
  status: string
  matched: boolean
  durationMs: number
  at: number
  attemptNo: number
}

/** the runs-scope wire row: the occurrence shape widened by the match
 *  dimension (scope=runs carries it; plain feeds degrade to matched) */
interface RunsRow extends DefectOccurrenceView {
  matchState?: 'matched' | 'ran' | 'passed' | 'skipped'
  caseFullName?: string
  resultFullName?: string
  retries?: number
  attempts?: AttemptRow[]
  /** the row's testrun's public properties (owner round 3, item 8):
   *  every row of one run carries the same map — the group header's
   *  props line + popover, and the tests-mode row chips */
  runProperties?: Record<string, string>
}

type MatchState = 'matched' | 'ran' | 'passed' | 'skipped'

/** the row's match state; a row without the wire field is an
 *  occurrence (the plain feed's law: every row matched) */
function stateOf(r: RunsRow): MatchState {
  return r.matchState ?? 'matched'
}

/** the primary label: the case's full name first, the attempt's own
 *  full name as the honest fallback, the legacy case name last */
function primaryLabel(r: RunsRow): string {
  return r.caseFullName || r.resultFullName || r.caseName || r.resultId
}

/** the auxiliary mono id (res_ + 7; the full id rides the title) */
function ridShort(rid: string): string {
  return rid.slice(0, 11)
}

function isFailureRow(r: RunsRow): boolean {
  const s = r.status || 'failed'
  return s === 'failed' || s === 'broken' || s === 'unknown'
}

/** does the row have anything to disclose? (attempts beyond the first,
 *  or a failure body to render — a plain passed row has neither) */
function hasDisclosure(r: RunsRow): boolean {
  return (r.retries ?? 0) > 0 || isFailureRow(r)
}

interface RunGroup {
  testrunId: string
  runTitle: string
  branch: string
  lastAt: number
  /** the run's total result count when D0's field is present */
  runTotal: number | null
  /** the run's public properties (item 8; first row's map — every row
   *  of the run carries the same one by construction) */
  runProperties: Record<string, string> | null
  rows: RunsRow[]
}

const groups = ref<RunGroup[]>([])
const cursor = ref('')
const loading = ref(false)
const error = ref('')

// --- OWNER ROUND 3, item 7: the Group-by toggle (runs | tests) -----------
// Session-remembered like the registry's Group by (the dispatch's own
// key, tor.defects.runsGroupBy); the choice survives defect switches —
// it is the triager's posture for this tab, not a per-defect pick.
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

/** resultIds already placed: a keyset page overlap (the feed shifted
 *  between fetches) must not duplicate rows — a result belongs to
 *  exactly one run, so one per-defect set covers every group */
const placed = new Set<string>()

/** which groups are expanded (the first three by default, A7); the
 *  keys are the ACTIVE grouping's (testrunId under runs, caseId under
 *  tests) */
const expanded = ref<ReadonlySet<string>>(new Set())

function reseedExpanded() {
  expanded.value = new Set(seedKeys())
}

let seq = 0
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
    const res = await api<{
      data: RunsRow[]
      links: { next?: string }
    }>(
      `/api/v1/projects/${props.project}/defects/${props.defectId}/occurrences`,
      {
        params: {
          limit: 50,
          scope: 'runs',
          ...(cursor.value ? { cursor: cursor.value } : {}),
        },
      },
    )
    if (mySeq !== seq) return
    const page = res.data
    const merged = reset ? [] : [...groups.value]
    for (const r of page) {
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
    if (reset) reseedExpanded()
    cursor.value = res.links?.next ?? ''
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
  () => [props.project, props.defectId] as const,
  () => void load(true),
  { immediate: true },
)

/** the disclosure toggle of EITHER grouping's group (the key is the
 *  testrunId under runs, the caseId under tests); the template reads
 *  expanded.has(key) for the aria state */
function toggleKey(key: string) {
  const next = new Set(expanded.value)
  if (next.has(key)) next.delete(key)
  else next.add(key)
  expanded.value = next
}
function groupTail(g: RunGroup): string {
  return runNameTail(g.runTitle) ?? g.runTitle ?? ''
}

/** "3 of 412 failed with this defect" — the group's MATCHED rows; a
 *  group can honestly read 0 (the run exercised the cases, this defect
 *  did not fire on their latest attempts) */
function groupCount(g: RunGroup): string {
  const n = g.rows.filter((r) => stateOf(r) === 'matched').length
  if (g.runTotal !== null && g.runTotal > 0)
    return `${n} of ${g.runTotal} failed with this defect`
  return `${n} failed with this defect`
}

// --- OWNER ROUND 3, item 8: the run properties surface ----------------------
//
// The history view's law, applied to the run group headers: the CHOSEN
// property subset first (historyPrefs' prop.* tokens — the
// settings-defined set, per user per project), then the remaining
// ad-hoc keys in key order. The popover carries the FULL set (branch
// included); the header line and the tests-mode row chips never
// duplicate the branch chip that already rides beside them.

const historyPrefs = useHistoryPrefs()
// the prefs load is fire-and-forget: until it lands (or when prefs are
// unreadable — no auth/embed) the honest fallback is the plain
// chosen-less order (ad-hoc keys, key ASC)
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
 *  withBranch=false drops `branch` from the answer (the surface beside
 *  the line already carries it as its own chip) */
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

/** the header line's cap: the top properties stay visible, the rest
 *  ride the popover (the popover law: values never tooltip-only) */
const PROP_LINE_CAP = 4
/** the tests-mode row chips carry fewer (the row is dense; the full
 *  set stays one popover away in the runs grouping) */
const PROP_ROW_CAP = 2

function lineProps(g: RunGroup): [string, string][] {
  return orderedRunProps(g.runProperties, false).slice(0, PROP_LINE_CAP)
}

/** the properties the line hides (branch excluded — it is deliberately
 *  not duplicated, so it never earns a "+N" button alone) */
function hiddenProps(g: RunGroup): [string, string][] {
  const line = new Set(lineProps(g).map(([k]) => k))
  return orderedRunProps(g.runProperties, false).filter(([k]) => !line.has(k))
}

function rowPropChips(r: RunsRow): [string, string][] {
  return orderedRunProps(r.runProperties, false).slice(0, PROP_ROW_CAP)
}

/** which run's property popover is open ('' = none; opening one closes
 *  the previous — one popover at a time) */
const propsOpenRun = ref('')

function toggleProps(runId: string) {
  propsOpenRun.value = propsOpenRun.value === runId ? '' : runId
}

function onDocClick(e: MouseEvent) {
  if (!propsOpenRun.value) return
  const t = e.target as HTMLElement | null
  if (t?.closest?.('.r-propwrap')) return
  propsOpenRun.value = ''
}

function onDocKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape' && propsOpenRun.value) propsOpenRun.value = ''
}

onMounted(() => {
  document.addEventListener('click', onDocClick)
  document.addEventListener('keydown', onDocKeydown)
})
onBeforeUnmount(() => {
  document.removeEventListener('click', onDocClick)
  document.removeEventListener('keydown', onDocKeydown)
})

const loadedAll = computed(() => !cursor.value)

// --- the in-tab filters: the match dimension + the M8 compare bar's dimensions --------

type ChipKey = 'match' | 'nomatch' | 'nopassed' | 'failed' | 'broken' | 'changed' | 'branch'

/** the bar's state: the text needle + the pressed chips (Match / No
 *  match / No passed OR together like the statuses; Changed and This
 *  branch AND with them — the compare bar's multi-toggle grammar, the
 *  host owns the semantics) */
const filterText = ref('')
const pressedChips = ref<ReadonlySet<ChipKey>>(new Set())

/** every LOADED row: counts read the whole set; filters only decide
 *  VISIBILITY, never the counts */
const allRows = computed(() => groups.value.flatMap((g) => g.rows))

/** the branch of the defect's newest occurrence (the current-run
 *  context); '' = no branch dimension in the feed */
const currentBranch = computed(() => {
  let newest: RunsRow | null = null
  for (const r of allRows.value)
    if (!newest || r.createdAt > newest.createdAt) newest = r
  return newest?.branch ?? ''
})

const chipCounts = computed(() => {
  let match = 0
  let nomatch = 0
  let nopassed = 0
  let failed = 0
  let broken = 0
  let changed = 0
  let branch = 0
  for (const r of allRows.value) {
    if (stateOf(r) === 'matched') match++
    else if (stateOf(r) === 'ran') nomatch++
    if (stateOf(r) !== 'passed') nopassed++
    if (r.status === 'failed') failed++
    else if (r.status === 'broken') broken++
    if (r.bodyDiffers) changed++
    if (currentBranch.value && r.branch === currentBranch.value) branch++
  }
  return { match, nomatch, nopassed, failed, broken, changed, branch }
})

const chips = computed<FilterChip[]>(() => {
  const c = chipCounts.value
  const b = currentBranch.value
  return [
    {
      key: 'match',
      label: 'Match',
      count: c.match,
      tone: 'failed',
      pressed: pressedChips.value.has('match'),
      disabled: c.match === 0,
      testid: 'runs-chip-match',
      title: 'Rows where this defect matched the failure',
    },
    {
      key: 'nomatch',
      label: 'No match',
      count: c.nomatch,
      pressed: pressedChips.value.has('nomatch'),
      disabled: c.nomatch === 0,
      testid: 'runs-chip-nomatch',
      title:
        'Rows where the case ran, this defect did not match, and it did not pass',
    },
    {
      key: 'nopassed',
      label: 'No passed',
      count: c.nopassed,
      pressed: pressedChips.value.has('nopassed'),
      disabled: c.nopassed === 0,
      testid: 'runs-chip-nopassed',
      title:
        'Rows where the case did not pass: matches and no-matches together',
    },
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
        'Occurrences whose failure body differs from the first occurrence of the defect',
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
        : 'No branch on the runs of this defect',
    },
  ]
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
function rowTextHits(r: RunsRow): boolean {
  const needle = filterText.value.trim().toLowerCase()
  if (!needle) return true
  return (
    primaryLabel(r).toLowerCase().includes(needle) ||
    r.caseName.toLowerCase().includes(needle) ||
    r.runTitle.toLowerCase().includes(needle) ||
    shortRunId(r.testrunId).toLowerCase().includes(needle) ||
    (runNameTail(r.runTitle) ?? '').toLowerCase().includes(needle) ||
    r.branch.toLowerCase().includes(needle)
  )
}

/** the chip predicate: the match chips and the status chips each OR
 *  within their dimension (the two dimensions AND); Changed and This
 *  branch AND with everything */
function rowPassesChips(r: RunsRow): boolean {
  const p = pressedChips.value
  let matchWanted = false
  let matchHit = false
  for (const k of p) {
    if (k !== 'match' && k !== 'nomatch' && k !== 'nopassed') continue
    matchWanted = true
    if (k === 'match' && stateOf(r) === 'matched') matchHit = true
    if (k === 'nomatch' && stateOf(r) === 'ran') matchHit = true
    if (k === 'nopassed' && stateOf(r) !== 'passed') matchHit = true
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

function clearFilter() {
  filterText.value = ''
  pressedChips.value = new Set()
}

// --- the per-row vs grammar (M8): this row vs the same case's occurrence in the base run ---------------

/** the base run of each loaded run: its next-older neighbor in the
 *  loaded feed (the groups load newest-first; the previous run is the
 *  run-pairing page's own default base resolution). null = no older
 *  run in the loaded feed */
const baseRunOf = computed(() => {
  const m = new Map<string, RunGroup | null>()
  const list = groups.value
  for (let i = 0; i < list.length; i++)
    m.set(list[i]!.testrunId, list[i + 1] ?? null)
  return m
})

/** one visible row with its vs pairing resolved: vs = the link target
 *  (null = no pair), vsReason = the honest degrade reason, vsBase =
 *  the base run's RUN- short id when a pair exists. A PASSED row
 *  carries no vs at all: its case passed, there is no failure to
 *  diff (never a dead control for a subject that does not exist) */
interface VisibleRow extends RunsRow {
  vs: RouteLocationRaw | null
  vsReason: string
  vsBase: string
  showVs: boolean
}

const visibleGroups = computed(() => {
  const out: (RunGroup & { rows: VisibleRow[] })[] = []
  for (const g of groups.value) {
    const base = baseRunOf.value.get(g.testrunId) ?? null
    const baseOccs = base
      ? base.rows.filter((r) => stateOf(r) === 'matched')
      : []
    const rows: VisibleRow[] = []
    for (const r of g.rows) {
      if (!rowTextHits(r) || !rowPassesChips(r)) continue
      const showVs = stateOf(r) === 'matched' || stateOf(r) === 'ran'
      const sides =
        base && showVs ? rowVsSides(r, baseOccs) : { base: null, current: r }
      const vs = showVs ? vsCompareTarget(props.project, sides) : null
      rows.push({
        ...r,
        vs,
        showVs,
        vsReason: vs
          ? ''
          : base
            ? `This case has no occurrence of this defect in ${shortRunId(base.testrunId)} to compare with.`
            : 'No older run of this defect is loaded to compare with.',
        vsBase: vs && base ? shortRunId(base.testrunId) : '',
      })
    }
    if (rows.length > 0) out.push({ ...g, rows })
  }
  return out
})

// --- OWNER ROUND 3, item 7: the tests grouping -------------------------------
//
// The SAME visible rows regrouped by test case — no new wire, no
// refetch: the groups arrive by walking the run groups (newest run
// first), so a case group first appears at its newest run and its rows
// stay newest-run-first inside it.

interface CaseGroup {
  caseId: string
  /** the case's FULL NAME (the owner's item-2 law, now the group
   *  header's label under the tests grouping) */
  label: string
  /** the case's newest row time (the group's when) */
  lastAt: number
  rows: VisibleRow[]
}

const visibleCaseGroups = computed<CaseGroup[]>(() => {
  if (groupBy.value !== 'tests') return []
  const byCase = new Map<string, CaseGroup>()
  for (const g of visibleGroups.value) {
    for (const r of g.rows) {
      let c = byCase.get(r.caseId)
      if (!c) {
        c = { caseId: r.caseId, label: primaryLabel(r), lastAt: r.createdAt, rows: [] }
        byCase.set(r.caseId, c)
      }
      c.rows.push(r)
      c.lastAt = Math.max(c.lastAt, r.createdAt)
    }
  }
  return [...byCase.values()]
})

/** the case group's match summary ("2 of 3 runs matched" - the group
 *  header's count sentence under the tests grouping; a case the defect
 *  never matched honestly reads 0). The denominator counts the
 *  UNFILTERED loaded rows for that case (the review must): a filter
 *  must never shrink the "of m" - only the visible rows below it. */
function caseCount(c: CaseGroup): string {
  let m = 0
  let n = 0
  for (const g of groups.value) {
    for (const r of g.rows) {
      if (r.caseId !== c.caseId) continue
      m++
      if (stateOf(r) === 'matched') n++
    }
  }
  return `${n} of ${m} runs matched`
}

/** the ONE header shape both groupings render: the disclosure, the
 *  label cluster, the count sentence and the rows list are shared; the
 *  run-only facts (the run link, the branch chip, the props line +
 *  popover) render under kind 'run' alone */
interface DisplayGroup {
  kind: 'run' | 'case'
  /** the expansion key: testrunId under runs, caseId under tests */
  key: string
  summary: string
  lastAt: number
  rows: VisibleRow[]
  /** kind 'run': the run header's facts */
  run?: RunGroup & { rows: VisibleRow[] }
  /** kind 'case': the case's full-name label */
  label?: string
}

const displayGroups = computed<DisplayGroup[]>(() => {
  if (groupBy.value === 'tests')
    return visibleCaseGroups.value.map((c) => ({
      kind: 'case' as const,
      key: c.caseId,
      label: c.label,
      summary: caseCount(c),
      lastAt: c.lastAt,
      rows: c.rows,
    }))
  return visibleGroups.value.map((g) => ({
    kind: 'run' as const,
    key: g.testrunId,
    summary: groupCount(g),
    lastAt: g.lastAt,
    rows: g.rows,
    run: g,
  }))
})

/** the row's disclosure/aria label (the run context under tests, the
 *  case's full name under runs) */
function rowLabel(r: RunsRow): string {
  if (groupBy.value !== 'tests') return primaryLabel(r)
  return `${shortRunId(r.testrunId)} ${runNameTail(r.runTitle) ?? r.runTitle ?? ''}`.trim()
}

// --- the row's disclosure: the attempt list + the ONE failure renderer ---------------

/** one failure's text, once fetched */
interface RowDoc {
  status: string
  message: string
  trace: string
}

/** which rows are expanded (their attempt list + failure block show) */
const expandedRows = ref<ReadonlySet<string>>(new Set())
/** the per-result documents, fetched once on first expand; a pruned
 *  document degrades to the feed's own message line */
const rowDocs = ref<Map<string, RowDoc | 'loading'>>(new Map())

watch(
  () => [props.project, props.defectId] as const,
  () => {
    expandedRows.value = new Set()
    rowDocs.value = new Map()
    filterText.value = ''
    pressedChips.value = new Set()
    propsOpenRun.value = ''
  },
)

function isRowExpanded(r: RunsRow): boolean {
  return expandedRows.value.has(r.resultId)
}

function toggleRow(r: RunsRow) {
  const next = new Set(expandedRows.value)
  if (next.has(r.resultId)) {
    next.delete(r.resultId)
    expandedRows.value = next
    return
  }
  next.add(r.resultId)
  expandedRows.value = next
  if (isFailureRow(r)) void ensureRowDoc(r)
}

async function ensureRowDoc(r: RunsRow) {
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
function carriesAttached(r: RunsRow): boolean {
  return (
    r.resultId === props.attachedResultId ||
    (props.attachedResultId
      ? (r.attempts ?? []).some((a) => a.resultId === props.attachedResultId)
      : false)
  )
}
</script>


<template>
  <div
    class="runs"
    data-testid="runs-tab"
  >
    <p
      v-if="loading && !groups.length"
      class="r-note"
    >
      loading test runs…
    </p>
    <p
      v-else-if="error"
      class="r-note r-err"
    >
      Test runs did not load: {{ error }}
      <button
        class="r-retry"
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
      No retained runs exercised this defect's test cases.
    </p>
    <template v-else>
      <!-- the tab's tool row: the shared compare filter bar (a consumer
           mount, never a second style) + the owner round 3 Group-by
           toggle (runs | tests; session-remembered) -->
      <div class="r-tools">
        <CompareFilterBar
          v-model:filter="filterText"
          :chips="chips"
          filter-placeholder="Filter tests, runs, branches…"
          filter-label="Filter rows by test, run or branch"
          aria-label="Filter the defect's test runs"
          @chip="onChip"
        />
        <div
          class="r-groupby"
          data-testid="runs-groupby"
        >
          <span
            id="runs-groupby-label"
            class="r-groupby-word"
          >Group by</span>
          <div
            class="r-seg"
            role="group"
            aria-labelledby="runs-groupby-label"
          >
            <button
              type="button"
              class="r-seg-btn"
              :class="{ on: groupBy === 'runs' }"
              :aria-pressed="groupBy === 'runs'"
              data-testid="runs-groupby-runs"
              title="One group per test run, its tests listed under it"
              @click="pickGroupBy('runs')"
            >Test runs</button>
            <button
              type="button"
              class="r-seg-btn"
              :class="{ on: groupBy === 'tests' }"
              :aria-pressed="groupBy === 'tests'"
              data-testid="runs-groupby-tests"
              title="One group per test case, its runs listed under it"
              @click="pickGroupBy('tests')"
            >Tests</button>
          </div>
        </div>
      </div>
      <p
        v-if="!displayGroups.length"
        class="r-note"
        data-testid="runs-filter-empty"
      >
        No rows match the current filter.
        <button
          class="r-retry"
          type="button"
          data-testid="runs-filter-clear"
          @click="clearFilter"
        >
          Clear filter
        </button>
      </p>
      <template v-else>
        <section
          v-for="g in displayGroups"
          :key="g.key"
          class="r-group"
          :data-testid="g.kind === 'run' ? `runs-group-${g.key}` : `runs-case-${g.key}`"
        >
          <!-- the group header: a disclosure button with the label
               cluster as its SIBLINGS (the M8 nesting law: no
               interactive element ever nests inside another, never a
               link inside a button). Under the tests grouping the label
               is the case's full name (plain text, its own group); under
               runs it is the run identity: the mono RUN- link + tail +
               branch chip -->
          <div class="r-group-row">
            <button
              class="r-gtoggle"
              type="button"
              :aria-expanded="expanded.has(g.key)"
              :aria-controls="`runs-group-rows-${g.key}`"
              :data-testid="g.kind === 'run' ? `runs-toggle-${g.key}` : `runs-case-toggle-${g.key}`"
              :title="
                expanded.has(g.key)
                  ? g.kind === 'run'
                    ? `Hide the tests in run ${g.key}`
                    : `Hide the runs of ${g.label}`
                  : g.kind === 'run'
                    ? `Show the tests in run ${g.key}`
                    : `Show the runs of ${g.label}`
              "
              :aria-label="
                expanded.has(g.key)
                  ? g.kind === 'run'
                    ? `Hide the tests in run ${g.key}`
                    : `Hide the runs of ${g.label}`
                  : g.kind === 'run'
                    ? `Show the tests in run ${g.key}`
                    : `Show the runs of ${g.label}`
              "
              @click="toggleKey(g.key)"
            >
              <span
                class="r-caret"
                :class="{ open: expanded.has(g.key) }"
                aria-hidden="true"
              ><TorIcon
                name="chevron-down"
                :size="12"
              /></span>
            </button>
            <template v-if="g.kind === 'run'">
              <router-link
                class="r-run tor-mono"
                :to="{
                  name: 'testrun-report',
                  params: { project: project, testrunId: g.key },
                }"
                :title="`open test run ${g.key}`"
              >{{ shortRunId(g.key) }}</router-link>
              <span
                class="r-title"
                :title="g.run!.runTitle"
              >{{ groupTail(g.run!) }}</span>
              <span
                v-if="g.run!.branch"
                class="r-branch"
                :title="`branch ${g.run!.branch}`"
              >{{ g.run!.branch }}</span>
            </template>
            <span
              v-else
              class="r-case-name"
              :title="g.label"
            >{{ g.label }}</span>
            <span class="r-fill" />
            <span class="r-count tor-nums">{{ g.summary }}</span>
            <span
              class="r-when"
              :title="String(g.lastAt)"
            >{{ relTime(g.lastAt) }}</span>
          </div>
          <!-- OWNER ROUND 3, item 8: the run's properties — a compact
               line under the run title (the history view's chosen subset
               first, the ad-hoc keys after; branch rides its own chip
               above, never duplicated here), the FULL set one popover
               away (values are never tooltip-only). The line stays
               visible when the group's rows are collapsed: it is header
               metadata, not row content -->
          <div
            v-if="g.kind === 'run' && lineProps(g.run!).length"
            class="r-propwrap"
          >
            <div
              class="r-propline"
              :data-testid="`runs-props-${g.key}`"
            >
              <span
                v-for="[k, v] in lineProps(g.run!)"
                :key="k"
                class="r-prop"
                :title="`${k} = ${v}`"
              >{{ k }}={{ v }}</span>
              <button
                v-if="hiddenProps(g.run!).length"
                class="r-props-more"
                type="button"
                :aria-expanded="propsOpenRun === g.key"
                :aria-controls="`runs-propop-${g.key}`"
                :data-testid="`runs-props-more-${g.key}`"
                :title="`Show every property of run ${g.key}`"
                @click="toggleProps(g.key)"
              >+{{ hiddenProps(g.run!).length }}</button>
            </div>
            <div
              v-if="propsOpenRun === g.key"
              class="r-propop"
              :id="`runs-propop-${g.key}`"
              role="dialog"
              :aria-label="`Properties of test run ${g.run!.runTitle || g.key}`"
              :data-testid="`runs-propop-${g.key}`"
            >
              <dl class="r-propop-grid">
                <template
                  v-for="[k, v] in orderedRunProps(g.run!.runProperties, true)"
                  :key="k"
                >
                  <dt class="tor-mono">{{ k }}</dt>
                  <dd>{{ v }}</dd>
                </template>
              </dl>
            </div>
          </div>
          <div
            v-if="expanded.has(g.key)"
            :id="`runs-group-rows-${g.key}`"
          >
            <div
              v-for="r in g.rows"
              :key="r.resultId"
              class="r-rowwrap"
              :data-testid="`runs-row-${r.resultId}`"
            >
              <div class="r-row">
                <button
                  v-if="hasDisclosure(r)"
                  class="r-expand"
                  type="button"
                  :aria-expanded="isRowExpanded(r)"
                  :aria-controls="`runs-row-doc-${r.resultId}`"
                  :data-testid="`runs-expand-${r.resultId}`"
                  :title="
                    isRowExpanded(r)
                      ? `Hide ${rowLabel(r)}'s attempts and failure`
                      : `Show ${rowLabel(r)}'s attempts and failure`
                  "
                  :aria-label="
                    isRowExpanded(r)
                      ? `Hide the attempts and failure of ${rowLabel(r)}`
                      : `Show the attempts and failure of ${rowLabel(r)}`
                  "
                  @click="toggleRow(r)"
                >
                  <span
                    class="r-caret sm"
                    :class="{ open: isRowExpanded(r) }"
                    aria-hidden="true"
                  ><TorIcon
                    name="chevron-down"
                    :size="12"
                  /></span>
                </button>
                <router-link
                  class="r-main"
                  :to="resultReportPath(project, r.testrunId, r.resultId)"
                  :title="`open ${primaryLabel(r)} (${r.resultId}) in its run report`"
                >
                  <PreactIsland
                    class="r-status"
                    :comp="TreeItemIcon"
                    :island-props="{ status: r.status || 'unknown' }"
                  />
                  <!-- the context label: under runs the test's FULL NAME
                       (owner item 2, the res_ id rides auxiliary mono);
                       under tests the case IS the group — the row's label
                       becomes its RUN identity (mono short id + tail) -->
                  <template v-if="groupBy === 'tests'">
                    <span
                      class="r-runctx tor-mono"
                      :title="r.testrunId"
                    >{{ shortRunId(r.testrunId) }}</span>
                    <span
                      class="r-case"
                      :title="r.runTitle"
                    >{{ runNameTail(r.runTitle) ?? r.runTitle }}</span>
                  </template>
                  <span
                    v-else
                    class="r-case"
                  >{{ primaryLabel(r) }}</span>
                  <span
                    class="r-rid tor-mono"
                    :title="r.resultId"
                    :data-testid="`runs-rid-${r.resultId}`"
                  >{{ ridShort(r.resultId) }}</span>
                  <!-- the match badge: tone PLUS shape (filled matched /
                       hollow no-match / check passed), never color alone -->
                  <span
                    class="r-match"
                    :class="stateOf(r)"
                    :data-testid="`runs-match-${r.resultId}`"
                    :title="
                      stateOf(r) === 'matched'
                        ? 'This defect matched this failure'
                        : stateOf(r) === 'ran'
                          ? 'The case ran in this run, this defect did not match, and it did not pass'
                          : stateOf(r) === 'skipped'
                            ? 'The case was skipped in this run'
                            : 'The case passed in this run'
                    "
                  ><TorIcon
                    v-if="stateOf(r) !== 'ran'"
                    :name="stateOf(r) === 'matched' ? 'dot' : stateOf(r) === 'skipped' ? 'minus' : 'check'"
                    :size="11"
                  />{{ stateOf(r) === 'matched' ? 'match' : stateOf(r) === 'ran' ? 'no match' : stateOf(r) === 'skipped' ? 'skipped' : 'passed' }}</span>
                  <span
                    class="r-status-word"
                    :class="`r-${r.status}`"
                  >{{ r.status }}</span>
                  <span class="r-dur tor-nums">{{
                    humanDuration(r.durationMs)
                  }}</span>
                  <!-- item 8 under the tests grouping: the row's run's
                       CHOSEN property chips (the history row grammar;
                       branch rides its own chip in the runs grouping's
                       header, never duplicated here) -->
                  <span
                    v-for="[k, v] in groupBy === 'tests' ? rowPropChips(r) : []"
                    :key="`p-${k}`"
                    class="r-prop"
                    :title="`${k} = ${v}`"
                  >{{ k }}={{ v }}</span>
                  <span
                    v-if="r.messageFirstLine"
                    class="r-msg tor-mono"
                    :title="r.messageFirstLine"
                  >{{ r.messageFirstLine }}</span>
                  <span
                    v-if="r.bodyDiffers"
                    class="r-changed"
                    title="This failure's body differs from the defect's first occurrence"
                  >changed</span>
                  <span
                    v-if="carriesAttached(r)"
                    class="r-changed"
                    data-testid="runs-row-attached"
                    title="Just attached by the confirm you ran"
                  >attached</span>
                </router-link>
                <!-- the retry affordance (item 5): attempts never render
                     as peer rows — the count rides here, the list inside
                     the collapsible; a SIBLING of the row anchor -->
                <button
                  v-if="(r.retries ?? 0) > 0"
                  class="r-retrycount"
                  type="button"
                  :aria-expanded="isRowExpanded(r)"
                  :aria-controls="`runs-row-doc-${r.resultId}`"
                  :data-testid="`runs-retry-${r.resultId}`"
                  :title="`${(r.retries ?? 0) + 1} attempts in this run: ${r.retries} retried before the latest. Show every attempt.`"
                  @click="toggleRow(r)"
                >
                  <TorIcon
                    name="refresh"
                    :size="11"
                  />{{ r.retries }}
                </button>
                <!-- the per-row vs verb (M8): the report's row-compare
                     grammar as a SIBLING of the row anchor; failure rows
                     only (a passed row has no failure to diff); a pair
                     that cannot be built degrades with its reason -->
                <router-link
                  v-if="r.showVs && r.vs"
                  class="r-vs"
                  :to="r.vs"
                  :title="`Compare this row with the same case in ${r.vsBase}`"
                  :data-testid="`runs-vs-${r.resultId}`"
                >vs</router-link>
                <span
                  v-else-if="r.showVs"
                  class="r-vs dead"
                  role="link"
                  aria-disabled="true"
                  :title="r.vsReason"
                  :aria-label="`vs: ${r.vsReason}`"
                  :data-testid="`runs-vs-dead-${r.resultId}`"
                >vs</span>
              </div>
              <!-- the row's collapsible: the attempt list (when retried)
                   + the failure through the report's ONE error renderer
                   (V3 §2); the block IS the anatomy, no in-tab fork -->
              <div
                v-if="isRowExpanded(r)"
                :id="`runs-row-doc-${r.resultId}`"
                class="r-doc"
              >
                <ul
                  v-if="(r.retries ?? 0) > 0"
                  class="r-attempts"
                  :data-testid="`runs-attempts-${r.resultId}`"
                  :aria-label="`Attempts of ${primaryLabel(r)} in this run`"
                >
                  <li
                    v-for="a in r.attempts"
                    :key="a.resultId"
                  >
                    <router-link
                      class="r-attempt"
                      :to="resultReportPath(project, r.testrunId, a.resultId)"
                      :title="`open attempt ${a.attemptNo} (${a.resultId}) in its run report`"
                    >
                      <PreactIsland
                        class="r-status"
                        :comp="TreeItemIcon"
                        :island-props="{ status: a.status || 'unknown' }"
                      />
                      <span class="r-att-no tor-nums">attempt {{ a.attemptNo }}</span>
                      <span
                        v-if="a.resultId === r.resultId"
                        class="r-att-latest"
                      >latest</span>
                      <span
                        class="r-match sm"
                        :class="a.matched ? 'matched' : 'ran'"
                        :title="
                          a.matched
                            ? 'This defect matched this attempt'
                            : 'This defect did not match this attempt'
                        "
                      >{{ a.matched ? 'match' : 'no match' }}</span>
                      <span class="r-dur tor-nums">{{ humanDuration(a.durationMs) }}</span>
                      <span
                        class="r-rid tor-mono"
                        :title="a.resultId"
                      >{{ ridShort(a.resultId) }}</span>
                    </router-link>
                  </li>
                </ul>
                <p
                  v-if="rowDocs.get(r.resultId) === 'loading'"
                  class="r-note"
                >
                  loading the failure text…
                </p>
                <ResultErrorBlock
                  v-else-if="rowDocs.get(r.resultId)"
                  :status="(rowDocs.get(r.resultId) as RowDoc).status"
                  :message="(rowDocs.get(r.resultId) as RowDoc).message"
                  :trace="(rowDocs.get(r.resultId) as RowDoc).trace"
                />
                <p
                  v-else-if="isFailureRow(r)"
                  class="r-note"
                >
                  No failure text retained for this row.
                </p>
              </div>
            </div>
          </div>
        </section>
      </template>
      <!-- the pager stays reachable under an active filter: a later
           page may hold the matches the current one lacks -->
      <p
        v-if="!loadedAll"
        class="r-more"
      >
        <button
          class="r-retry"
          type="button"
          :disabled="loading"
          data-testid="runs-load-more"
          @click="load(false)"
        >
          {{ loading ? "loading…" : "Load more" }}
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
/* the run header row: a LAYOUT row, not a button (the M8 nesting
 * law) — the disclosure button + the run link are SIBLINGS inside it */
.r-group-row {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  width: 100%;
  height: 36px;
  padding: 0 var(--tor-space-1);
  border-bottom: 1px solid var(--color-border-subtle);
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
}
.r-group-row:hover {
  background: var(--color-control-bg-hover);
}
/* the disclosure button: the run group's chevron, its own tab stop
 * (the child rows' .r-expand anatomy) */
.r-gtoggle {
  flex: none;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  align-self: stretch;
  width: 26px;
  border: 0;
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
}
.r-gtoggle:hover {
  color: var(--color-text-primary);
}
.r-gtoggle:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.r-caret {
  color: var(--color-text-muted);
  transition: transform var(--tor-motion-fast) cubic-bezier(0.25, 1, 0.5, 1);
}
.r-caret.open {
  transform: rotate(0deg);
}
.r-caret:not(.open) {
  transform: rotate(-90deg);
}
/* reduced motion: the chevron rotation is instant, never animated */
@media (prefers-reduced-motion: reduce) {
  .r-caret {
    transition: none;
  }
}
.r-run {
  display: inline-flex;
  align-items: center;
  align-self: stretch;
  color: var(--color-link-text);
  text-decoration: none;
  font-size: var(--tor-text-sm);
}
.r-run:hover {
  text-decoration: underline;
}
.r-run:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.r-title {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--color-text-secondary);
}
.r-branch {
  flex: none;
  padding: 1px 8px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-2xs);
  max-width: 160px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.r-fill {
  flex: 1;
}
.r-count {
  flex: none;
  color: var(--color-text-primary);
  font-size: var(--tor-text-xs);
  white-space: nowrap;
}
.r-when {
  flex: none;
  width: 7ch;
  text-align: right;
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
}
/* child rows: 36px, the report's row anatomy. The row is a wrapper
 * (expand button + the result link) so the chevron is never a nested
 * control inside the anchor */
.r-rowwrap {
  min-width: 0;
}
.r-row {
  display: flex;
  align-items: stretch;
  min-width: 0;
}
.r-row:hover {
  background: var(--color-control-bg-hover);
}
.r-expand {
  flex: none;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 26px;
  border: 0;
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
}
.r-expand:hover {
  color: var(--color-text-primary);
}
.r-expand:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
  border-radius: var(--tor-radius-control);
}
.r-caret.sm {
  transition: transform var(--tor-motion-fast) cubic-bezier(0.25, 1, 0.5, 1);
}
.r-caret.sm:not(.open) {
  transform: rotate(-90deg);
}
@media (prefers-reduced-motion: reduce) {
  .r-caret.sm {
    transition: none;
  }
}
.r-main {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  height: 36px;
  padding: 0 var(--tor-space-1) 0 2px;
  border-bottom: 1px solid var(--color-border-subtle);
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  text-decoration: none;
  line-height: var(--tor-lh-table);
}
.r-main:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
/* the row's collapsible: the attempt list + the failure block */
.r-doc {
  padding: var(--tor-space-2) var(--tor-space-2) var(--tor-space-2) 26px;
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-primary);
}
.r-status {
  flex: none;
  display: inline-flex;
}
/* the primary label: the test's full name (owner item 2) — it may
 * take the width the message line leaves it */
.r-case {
  min-width: 0;
  flex: 0 1 auto;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--color-link-text);
}
.r-row:hover .r-case {
  text-decoration: underline;
}
/* the auxiliary res_ id (FX-4's 2xs id license) */
.r-rid {
  flex: none;
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
}
/* the match badge (owner items 1+3): SHAPE plus tone, never color
 * alone — matched fills in the failure family with a dot glyph, a
 * no-match is a HOLLOW neutral chip with no glyph, passed fills in
 * the passed family with a check */
.r-match {
  flex: none;
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 0 8px;
  height: 18px;
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-min);
  white-space: nowrap;
}
.r-match.matched {
  border: 1px solid var(--color-status-failed-border);
  background: var(--color-status-failed-bg-subtle);
  color: var(--color-status-failed-text);
}
.r-match.ran {
  border: 1px dashed var(--color-border-default);
  background: transparent;
  color: var(--color-text-secondary);
}
.r-match.passed {
  border: 1px solid var(--color-status-passed-border);
  background: var(--color-status-passed-bg-subtle);
  color: var(--color-status-passed-text);
}
.r-match.sm {
  height: 16px;
  padding: 0 6px;
  gap: 3px;
}
.r-status-word {
  flex: none;
  color: var(--color-text-muted);
  font-size: var(--tor-text-min);
}
.r-dur {
  flex: none;
  color: var(--color-text-muted);
  font-size: var(--tor-text-min);
}
.r-msg {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-min);
}
/* the "changed" DATA MARK (--tor-diff-*): amber, never a status hue */
.r-changed {
  flex: none;
  padding: 0 7px;
  border: 1px solid var(--tor-diff-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-diff-bg-subtle);
  color: var(--tor-diff-text);
  font-size: var(--tor-text-min);
}
/* the retry affordance (owner item 5): icon + count, the honest
 * "retries happened" signal; opens the attempt list. A SIBLING of
 * the row anchor, never nested inside it */
.r-retrycount {
  flex: none;
  display: inline-flex;
  align-items: center;
  gap: 3px;
  align-self: center;
  margin-right: var(--tor-space-1);
  padding: 0 7px;
  height: 18px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-min);
  cursor: pointer;
}
.r-retrycount:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.r-retrycount:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
/* the attempt list (the retry law's collapsible): one row per
 * attempt, ingest order, the latest marked — never peer rows */
.r-attempts {
  margin: 0 0 var(--tor-space-2);
  padding: 0;
  list-style: none;
}
.r-attempt {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  height: 28px;
  padding: 0 var(--tor-space-1);
  border-radius: var(--tor-radius-control);
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  text-decoration: none;
}
.r-attempt:hover {
  background: var(--color-control-bg-hover);
}
.r-attempt:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.r-att-no {
  flex: none;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-min);
}
.r-att-latest {
  flex: none;
  padding: 0 6px;
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  border: 1px solid var(--tor-chip-border);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-2xs);
}
/* the per-row vs verb (the report's .row-compare anatomy): auxiliary
 * 2xs per the FX-4 ledger, a SIBLING of the row anchor; the dead
 * state carries its reason in title + aria-label */
.r-vs {
  flex: none;
  display: inline-flex;
  align-items: center;
  align-self: stretch;
  padding: 0 10px;
  border-bottom: 1px solid var(--color-border-subtle);
  color: var(--color-link-text);
  font-size: var(--tor-text-2xs);
  text-decoration: none;
}
.r-vs:hover {
  text-decoration: underline;
}
.r-vs:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.r-vs.dead {
  color: var(--color-text-muted);
  opacity: 0.6;
  cursor: default;
}
/* the shared compare filter bar: a consumer mount, spaced off the
 * first group row (the bar's own presentation is the component's) */
.cfb {
  margin: 0 0 var(--tor-space-2);
}
/* the tab's tool row: the filter bar + the Group-by toggle (owner
 * round 3, item 7), wrapping under the bar on narrow panes */
.r-tools {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--tor-space-2);
  flex-wrap: wrap;
  min-width: 0;
  margin: 0 0 var(--tor-space-2);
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
/* the segmented two-option toggle: the chip grammar (the compare
 * bar's own .cfb-chip anatomy), one pressed value at a time */
.r-seg {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}
.r-seg-btn {
  display: inline-flex;
  align-items: center;
  padding: 1px 8px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  line-height: 20px;
  cursor: pointer;
}
.r-seg-btn:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.r-seg-btn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.r-seg-btn[aria-pressed='true'] {
  background: var(--color-accent-bg-subtle);
  border-color: var(--color-accent-border, var(--color-border-default));
  color: var(--color-text-primary);
  font-weight: 600;
}
/* the tests grouping's group label: the case's full name, the primary
 * text color like the run title's slot (a plain label, never a link:
 * the group is a disclosure, the M8 nesting law) */
.r-case-name {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--color-text-primary);
}
/* OWNER ROUND 3, item 8: the run properties line under the run title.
 * The wrap anchors the popover; the line stays visible when the
 * group's rows are collapsed (header metadata, not row content) */
.r-propwrap {
  position: relative;
  min-width: 0;
}
.r-propline {
  display: flex;
  align-items: center;
  gap: 4px;
  flex-wrap: wrap;
  padding: 2px var(--tor-space-1) 2px 26px;
  border-bottom: 1px solid var(--color-border-subtle);
}
/* the quiet prop chip: the history view's key=value grammar, mono,
 * never below the 12px content floor */
.r-prop {
  flex: none;
  display: inline-flex;
  align-items: center;
  max-width: 220px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  padding: 0 6px;
  height: 18px;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  background: transparent;
  color: var(--color-text-muted);
  font-size: var(--tor-text-min);
}
.r-props-more {
  flex: none;
  display: inline-flex;
  align-items: center;
  padding: 0 6px;
  height: 18px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-min);
  cursor: pointer;
}
.r-props-more:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.r-props-more:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
/* the full-set popover: the Labels grid grammar (key 140px left,
 * value right), raised surface, anchored under the line's end */
.r-propop {
  position: absolute;
  top: calc(100% + 2px);
  right: var(--tor-space-1);
  z-index: 30;
  min-width: 280px;
  max-width: min(420px, 100%);
  padding: var(--tor-space-2);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-pane, var(--tor-radius-control));
  background: var(--color-bg-raised);
  box-shadow: var(--tor-shadow-sm, 0 2px 8px rgb(0 0 0 / 0.18));
}
.r-propop-grid {
  display: grid;
  grid-template-columns: 140px minmax(0, 1fr);
  gap: 4px var(--tor-space-2);
  margin: 0;
  font-size: var(--tor-text-sm);
}
.r-propop-grid dt {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--color-text-muted);
  font-size: var(--tor-text-min);
}
.r-propop-grid dd {
  margin: 0;
  min-width: 0;
  overflow-wrap: anywhere;
  color: var(--color-text-primary);
}
/* the tests grouping's row label: the run's mono short id + tail
 * (the case is the group; the row anchors to its result) */
.r-runctx {
  flex: none;
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
}
.r-more {
  margin: var(--tor-space-2) 0 0;
}
</style>

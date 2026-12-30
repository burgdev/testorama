<script setup lang="ts">
/**
 * Case detail (add-ui-complete P4): identity header (status, flaky%,
 * muted, mute/unmute action) and the case's ONE history (openspec
 * simplify-testcase-page): a section "Runs" with the last-runs strip at
 * its head and one row per run under it, the run's earlier attempts
 * opening in place.
 */
import { computed, nextTick, onBeforeUnmount, ref, watch, watchEffect } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '@/api/client'
import type { CaseItem, HistoryItem, ListEnvelope, Mute } from '@/api/types'
import { absTime, humanDuration, relTime } from '@/lib/format'

import { ENTITY_GLYPH } from '@/lib/glyphs'
import { useSpaceNav } from '@/lib/spaceNav'
import { isSafeQueryKey } from '@/lib/chromeFlags'
import { failText } from '@/lib/errorText'
import { useToastStore } from '@/stores/toast'
import { usePageNamesStore } from '@/stores/pageNames'
import { useAuthStore } from '@/stores/auth'
import { canCollabWrite, canModerateCollab, myActor, myUserId } from '@/lib/collab'
import { latestAttempt, runAttempts } from '@/lib/lastRuns'

import TorStatusLabel from '@/components/ui/TorStatusLabel.vue'
import TorSkeleton from '@/components/ui/TorSkeleton.vue'
import TorResourceState from '@/components/ui/TorResourceState.vue'
import TorEmptyState from '@/components/ui/TorEmptyState.vue'
import TorDetailHeader from '@/components/ui/TorDetailHeader.vue'
import TorMetaLine from '@/components/ui/TorMetaLine.vue'
import TorSection from '@/components/ui/TorSection.vue'
import type { MetaLineItem } from '@/components/ui/torPageHeader.types'
import type { TorStatusKey } from '@/components/ui/torStatusCount.types'
import { LateMetricHistoryPanel } from '@/components/late/parts'
import PaneTabStrip from '@/components/report/PaneTabStrip.vue'
import TorToolbarMore from '@/components/ui/TorToolbarMore.vue'
import type { TorToolbarMoreItem } from '@/components/ui/torToolbarMore.types'
import CaseMembersPanel from '@/components/cases/CaseMembersPanel.vue'
import CaseCommentsPanel from '@/components/cases/CaseCommentsPanel.vue'
import CaseChangelogPanel from '@/components/cases/CaseChangelogPanel.vue'
import CaseDescriptionCard from '@/components/cases/CaseDescriptionCard.vue'
import CaseLinksTab from '@/components/cases/CaseLinksTab.vue'
import CaseRequirementsTab from '@/components/cases/CaseRequirementsTab.vue'
import ResultDefectLinks from '@/components/defects/ResultDefectLinks.vue'
import LastRunsStrip from '@/components/analytics/LastRunsStrip.vue'
import TorIcon from '@/components/ui/TorIcon.vue'
import ConsequenceStrip from '@/components/defects/ConsequenceStrip.vue'
import { shortId } from '@/lib/entityId'
import { pluralize } from '@/lib/plural'

const route = useRoute()
const router = useRouter()
const { projectParams } = useSpaceNav()
const toast = useToastStore()

const props = withDefaults(
  defineProps<{
    /** true when rendered as the split view's right pane (fix-case-view
     *  task 3): the case id arrives as ?case= on the LIST route, the
     *  error state hides its back link (the list owns navigation), and
     *  the header is level 2 (an h2 in a pane, the Detail law). */
    embedded?: boolean
  }>(),
  { embedded: false },
)

const project = computed(() => (route.params.project as string) ?? '')
// standalone: the :caseId route param; embedded: the list's ?case= —
// one component, both homes
const caseId = computed(
  () => (route.params.caseId as string) || (route.query.case as string) || '',
)

const detail = ref<CaseItem | null>(null)
// the tab's title names the case (openspec add-page-titles R4), under the
// id of the detail that loaded, never the address's
const pageNames = usePageNamesStore()
watchEffect(() => {
  const d = detail.value
  if (d) pageNames.set(d.id, d.name || d.fullName)
})
const history = ref<HistoryItem[]>([])
/** how many attempts the history HAS (page.total): over the rows read,
 *  the read was cut */
const attemptsTotal = ref(0)
const mutes = ref<Mute[]>([])
/** false until the case, its history and its mutes have all answered
 *  for THIS case: nothing of the page is drawn before (R7) */
const loaded = ref(false)
/** the load error (fix-one-shell C2): the error OBJECT is captured so
 *  the shared TorResourceState derives its mode from the status — a 404
 *  reads "Test case not found" with the way back (retrying a missing
 *  case is pointless), anything else keeps Retry */
const error = ref<unknown>(null)
/** fix-round minor #6: the mutes fetch degrades ALONE — a mutes outage
 *  no longer blanks the case page (the timeline renders; the muted
 *  badge falls back to the case row's own flag, which may be stale) */
const mutesError = ref('')
const muting = ref(false)
const muteOpen = ref(false)
const muteReason = ref('')
const muteDays = ref('')
/** the Comments tab's badge figure (P1-6); 0 = no badge renders */
const commentsTotal = ref(0)
let seq = 0

async function loadAll() {
  const mySeq = ++seq
  error.value = null
  const base = `/api/v1/projects/${project.value}/testcases`
  try {
    // the three reads the header is drawn from, asked at once (R7). Each
    // settles on its own (fix-round minor #6): the timeline is the page,
    // so only a failed history is the page's error; a mutes outage or a
    // failed case read leaves it standing
    const reads = Promise.allSettled([
      api<ListEnvelope<HistoryItem>>(`${base}/${caseId.value}/results`, {
        params: { limit: 100, order: 'created:desc' },
      }),
      api<ListEnvelope<Mute>>(`/api/v1/projects/${project.value}/mutes`, {
        params: { case: caseId.value, all: '1', limit: 10 },
      }),
      // the case, ADDRESSED by id — one row regardless of how old it is
      // (was a last_seen-ordered 200-row scan, which a deep link to an
      // old case could fall off the end of, losing the badges).
      // show=hidden lets a maintainer open a HIDDEN case's view (the
      // server role-gates the flag; everyone else gets the ordinary view).
      api<ListEnvelope<CaseItem>>(base, {
        params: { filter: `id==${caseId.value}`, limit: 1, show: 'hidden' },
      }),
    ])
    void countComments(mySeq)
    const [h, m, c] = await reads
    if (mySeq !== seq) return
    if (h.status === 'rejected') {
      error.value = h.reason
      return
    }
    history.value = h.value.data
    attemptsTotal.value = h.value.page?.total ?? 0
    if (m.status === 'fulfilled') {
      mutes.value = m.value.data
      mutesError.value = ''
    } else {
      mutes.value = []
      mutesError.value = failText('Mute state did not load', m.reason)
    }
    // a failed case read keeps what the page holds: the history stands
    if (c.status === 'fulfilled') detail.value = c.value.data[0] ?? null
    loaded.value = true
  } catch (err) {
    if (mySeq !== seq) return
    error.value = err
  }
}

/** the Comments tab's badge (P1-6): one tiny count read beside the
 *  page's own, waited for by nobody and degraded ALONE — a comments
 *  outage leaves the tab without its badge, never the page without
 *  itself */
async function countComments(mySeq: number) {
  try {
    const env = await api<ListEnvelope<unknown>>(
      `/api/v1/projects/${project.value}/testcases/${caseId.value}/comments`,
      { params: { limit: 1 } },
    )
    if (mySeq !== seq) return
    commentsTotal.value = env.page?.total ?? 0
  } catch {
    if (mySeq === seq) commentsTotal.value = 0
  }
}

// --- hide / unhide / delete (add-deletion-hiding; editor+ server-side) ---
const hideBusy = ref(false)

// --- one history, one count (simplify-testcase-page R1 to R3) ----------------

/** one row per run, newest first: the run's latest attempt and the ones
 *  before it, grouped and picked exactly as the strip groups them */
const runRows = computed(() => runAttempts(history.value).reverse())

/** the history's newest attempt by the start-time rule (ONE rule with the
 *  strip's cells and the report's History: fix-late-answers-and-order
 *  item 1). The header's fallbacks read it; the wire's first row is no
 *  answer (a feed may answer a run's attempts in either order). */
const newestAttempt = computed(() => latestAttempt(history.value))

/** THE ONE COUNT, of runs, never of attempts. Where every attempt was
 *  read it is the runs read: the server's `runs` is a maintained
 *  aggregate that outlives its rows (retention removes runs without
 *  recounting). Where the read was cut it is the server's, or the runs
 *  read where that is larger (the aggregate trails a live run) or the
 *  case's own read failed. */
const runCount = computed(() => {
  const read = runRows.value.length
  if (attemptsTotal.value <= history.value.length) return read
  return Math.max(detail.value?.runs ?? 0, read)
})

/** the runs whose earlier attempts stand open (closed by default, as the
 *  report's History: the owner's ruling of 2026-11-13) */
const openRuns = ref(new Set<string>())
function toggleRun(runId: string) {
  const next = new Set(openRuns.value)
  if (!next.delete(runId)) next.add(runId)
  openRuns.value = next
}
/** the count toggle's sentence: its title, and its name after the shown
 *  "×N" (label in name) */
function toggleSentence(runId: string, earlier: number): string {
  return `${openRuns.value.has(runId) ? 'Hide' : 'Show'} ${pluralize(earlier, 'earlier attempt')}`
}

/** a run's name: its external ref, else its title, else the RUN- id */
function runName(h: HistoryItem): string {
  return h.testrun.externalRef || h.testrun.title || shortId('run', h.testrun.id)
}
/** the report at this exact attempt. The query-keep law (85a3f48): the
 *  deep link carries the session flags (?show=hidden maintainer links
 *  keep their flag across the jump) */
function attemptTo(h: HistoryItem) {
  return {
    name: 'testrun-report',
    params: { ...projectParams(project.value), testrunId: h.testrun.id },
    hash: `#${h.id}`,
    query: { ...route.query },
  }
}
const firstLine = (message: string) => message.split('\n')[0]

/** THE IDENTITY FACT's break opportunities (the fix round's P2-10): the
 *  full name is one word to the line breaker (dots are not breaks), so
 *  at 390 `overflow-wrap: anywhere` cut it wherever the edge fell
 *  ("com / .journey"). A zero-width space after each dot lets it break
 *  at the package boundaries first; the rule stays as the last resort.
 *  The display string alone: titles and the fn: hash elsewhere keep the
 *  name byte-for-byte (ledgered for the primitive's owner: a rich,
 *  wrappable item on TorMetaLine, mono like the fn: line) */
const identityFact = (name: string) => name.replace(/\./g, '.\u200B')
/** the identity as the header's last fact: the full name, else the
 *  stable key, else (the case's own read failed) the newest result's
 *  full name by the start-time rule, else nothing (the id chip above
 *  already names it) */
const identityItem = computed<MetaLineItem>(() => {
  const name = detail.value?.fullName || detail.value?.stableKey || newestAttempt.value?.fullName
  return name ? identityFact(name) : false
})
/** THE HEADER's FACTS (add-ui-page-anatomy task 3.A2, D6 and D13): one
 *  TorMetaLine under the TorDetailHeader's title. The triage facts lead
 *  (the owner, the flaky share, the mute with its reason), then the
 *  case's figures, then the identity (the full name, else the fn: hash):
 *  the id chip above is the entity's, rule 7. No run count: the tab's
 *  and the heading's badge hold it. No duration where no run is left
 *  ("p50 0ms" is not a measurement). The status is the primitive's
 *  inline chip (L36's lowercase word) */
const metaItems = computed<MetaLineItem[]>(() => [
  detail.value?.ownerName ? `owner ${detail.value.ownerName}` : false,
  flakyLabel.value,
  isMuted.value ? (activeMute.value ? `muted: ${activeMute.value.reason}` : 'muted') : false,
  detail.value ? `first seen ${relTime(detail.value.firstSeen)}` : false,
  detail.value && runRows.value.length ? `p50 ${humanDuration(detail.value.durationP50 || 0)}` : false,
  detail.value && runRows.value.length ? `p95 ${humanDuration(detail.value.durationP95 || 0)}` : false,
  identityItem.value,
])
/** the header's status: the case's current status, else the newest
 *  result's (by the start-time rule), else unknown (the chip maps
 *  whatever it reads) */
const statusKey = computed<TorStatusKey>(
  () => (detail.value?.currentStatus || newestAttempt.value?.status || 'unknown') as TorStatusKey,
)
/** the header's title: the name, else the full name, else the newest
 *  result's name (by the start-time rule), else the short id. Never a
 *  full id */
const headTitle = computed(
  () => detail.value?.name || detail.value?.fullName || newestAttempt.value?.name || shortId('case', caseId.value),
)
/** "‹ Test cases" (D13: the plural for an entity list): the standalone
 *  page's back link; the split's right pane has none (the pane's own
 *  close owns the selection) */
const backTo = computed(() =>
  props.embedded ? undefined : { label: 'Test cases', to: { name: 'cases', params: projectParams(project.value) } },
)

/** the strip's consequence sentence (what the delete does) */
const deleteCopy = 'The case is hidden immediately. Once its results have expired through retention, the GC removes the case row; unhide before then to cancel.'
const confirmDelete = ref(false)

// fix-round MUST 3 (the ConsequenceStrip cancel class): the Delete
// trigger v-ifs away while the strip is open, so a cancel dropped focus
// on <body> — capture the trigger and hand focus back after unmount
const deleteTrigger = ref<HTMLButtonElement | null>(null)
function cancelDelete() {
  confirmDelete.value = false
  void nextTick(() => deleteTrigger.value?.focus())
}

async function hideCase(hidden: boolean, purge = false) {
  hideBusy.value = true
  try {
    await api(`/api/v1/projects/${project.value}/testcases/${caseId.value}/${hidden ? 'hide' : 'unhide'}`, {
      method: 'POST',
      body: { reason: purge ? 'deleted from the case view' : 'hidden from the case view', purge },
    })
    toast.success(hidden ? (purge ? 'Case deleted (hidden; purge pending)' : 'Case hidden: a new ingest resurrects it') : 'Case unhidden')
    confirmDelete.value = false
    await loadAll()
  } catch (err) {
    toast.error(failText('The case action failed', err))
  } finally {
    hideBusy.value = false
  }
}

// --- triage: mute / unmute this case (add-ui-complete P3 surface) -----------
const activeMute = computed(
  () =>
    mutes.value.find((m) => !m.until || m.until > Date.now()) ?? null,
)
const isMuted = computed(() => !!activeMute.value || !!detail.value?.muted)

async function applyMute() {
  if (!muteReason.value.trim()) {
    toast.error('A mute needs a reason (auditable triage trail)')
    return
  }
  muting.value = true
  try {
    let until: number | undefined
    if (muteDays.value.trim()) {
      const n = Number(muteDays.value)
      if (!Number.isFinite(n) || n <= 0) throw new Error('until must be a positive number of days')
      until = Date.now() + n * 24 * 3600 * 1000
    }
    await api(`/api/v1/projects/${project.value}/mutes`, {
      method: 'POST',
      body: { caseIds: [caseId.value], reason: muteReason.value.trim(), ...(until ? { until } : {}) },
    })
    toast.success(`Muted ${detail.value?.name || shortId('case', caseId.value)}${until ? ` until ${relTime(until)}` : ' (no expiry)'}`)
    muteOpen.value = false
    muteReason.value = ''
    muteDays.value = ''
    if (detail.value) detail.value.muted = true // optimistic
    void loadAll()
  } catch (err) {
    toast.error(failText('Mute failed', err))
  } finally {
    muting.value = false
  }
}

async function liftMute() {
  if (!activeMute.value) return
  const target = activeMute.value
  muting.value = true
  if (detail.value) detail.value.muted = false // optimistic
  try {
    await api(`/api/v1/projects/${project.value}/mutes/${target.id}`, { method: 'DELETE' })
    toast.success('Mute lifted')
    void loadAll()
  } catch (err) {
    if (detail.value) detail.value.muted = true // rollback
    toast.error(failText('Unmute failed', err))
  } finally {
    muting.value = false
  }
}

// --- the defect-links scope (fix-caseview-verb, the owner's ruling) ----------

/** THE LATEST-FAILURE RULING: the case-level attach targets the case's
 *  newest failed/broken result — the result a triager is looking at
 *  when they say "this is also DFC-X". Newest by the start-time rule
 *  over every failing row of the history (fix-late-answers-and-order
 *  item 1: the wire's first failing row is no answer; the newest run
 *  comes first on a corrected wire, but the rule, not the wire,
 *  decides). A superseded retry still counts: a flake's failure is the
 *  failure. A case with no failing result has no target — the section
 *  stays absent rather than guessing (e.g. attaching to a pass would be
 *  wrong). */
const latestFailure = computed(
  () => latestAttempt(history.value.filter((h) => h.status === 'failed' || h.status === 'broken')) ?? null,
)
/** the scope's run name — the timeline's own vocabulary (externalRef,
 *  else title, else the RUN- short id) */
const latestFailureRun = computed(() => {
  const h = latestFailure.value
  return h ? h.testrun.externalRef || h.testrun.title || shortId('run', h.testrun.id) : ''
})

const flakyLabel = computed(() =>
  detail.value?.flakyPct && detail.value.flakyPct > 0
    ? `flaky ${Math.round(detail.value.flakyPct * 100)}%`
    : detail.value?.flaky
      ? 'flaky'
      : '',
)

// --- tabs: Test Runs | Metrics | Comments | Activity | Links | Requirements
// (openspec fix-case-view task 3/4: the detail mirrors the run view's
// tab grammar; the old Overview's strip + timeline LIVE under Test
// Runs). Metrics hosts the plot panel (deep link: ?tab=metrics; the
// standalone route /testcases/{id}/metrics renders the same panel for
// sharing + the tier-2 iframe). Comments hosts the collaboration
// surface (members panel + the THREADED markdown comments, live via
// SSE). Activity is the changelog view over the audit plane. Links is
// the typed external links surface; Requirements is the structured
// records surface (the ruling: Requirements is its OWN tab — the Links
// tab holds external URL references).
type CaseTab = 'runs' | 'metadata' | 'metrics' | 'comments' | 'activity' | 'links' | 'requirements'
const tab = computed<CaseTab>(() => {
  const t = route.query.tab
  if (t === 'metadata' || t === 'metrics' || t === 'comments' || t === 'activity' || t === 'links' || t === 'requirements') return t
  return 'runs'
})

/** THE TAB DEFS (P1-6, the opus UX review): the run's strip vocabulary
 *  — icon + sentence-case label + Counter badge (hidden when 0), the
 *  shared PaneTabStrip carries the anatomy + WAI-ARIA pattern once.
 *  Icons are TorIcon registry names — Allure's where the set has the
 *  concept (Activity its timeline, Links its link); the message
 *  concept exists ONLY on the Lucide fallback side (the registry's
 *  audit: the ~55-icon allure set has no message glyph) — the house
 *  TorIcon registry is the one vocabulary for it. */
const CASE_TABS = computed(() => [
  // ENTITY GLYPH (fix-defect-icon-system §2b.2): Test runs wears the
  // menu's own play glyph — the stopwatch is a TIME concept, never an
  // entity (the report's History and Set up keep it, this tab does not)
  { key: 'runs', label: 'Test runs', icon: ENTITY_GLYPH.testruns, count: runCount.value },
  // what describes the case stands behind its results, second, as on
  // the test detail (improve-test-view-results-first R13)
  { key: 'metadata', label: 'Metadata', icon: 'info' },
  // FIX-ROUND RULING (opus review P1-2, DESIGN §2e): Metrics wears the
  // GAUGE — a measurement concept. The bar-chart square is the
  // Dashboards ENTITY source (ENTITY_GLYPH.dashboards) and may not
  // double as a tab glyph: metrics ≠ dashboards. No gauge id exists in
  // the pinned allure set (checked: only BarChartSquare + Timeline), so
  // the concept rides the Lucide side of the registry
  { key: 'metrics', label: 'Metrics', icon: 'gauge' },
  { key: 'comments', label: 'Comments', icon: 'message-square', count: commentsTotal.value },
  { key: 'activity', label: 'Activity', icon: 'timeline' },
  { key: 'links', label: 'Links', icon: 'link' },
  { key: 'requirements', label: 'Requirements', icon: 'clipboard-check' },
])

// P0-4 (the opus UX review): the header's case ACTIONS live behind the
// run's ⋮ menu (TorToolbarMore, the house ghost-menu grammar) — the old
// naked .case-hide-btn buttons had NO CSS anywhere and floated unstyled
// in the meta line
const caseMenu = computed<TorToolbarMoreItem[]>(() => [
  ...(isMuted.value
    ? [{
        key: 'unmute',
        label: 'Unmute',
        icon: 'play',
        disabled: muting.value || !activeMute.value,
        title: 'Lift the active mute',
        testid: 'case-unmute',
        action: () => void liftMute(),
      }]
    : [{
        key: 'mute',
        label: 'Mute…',
        icon: 'pause',
        title: 'Mute this case (reason required, auditable)',
        testid: 'case-mute-open',
        action: () => {
          muteOpen.value = !muteOpen.value
        },
      }]),
  ...(detail.value?.hidden
    ? [{
        key: 'unhide',
        label: 'Unhide',
        icon: 'eye',
        disabled: hideBusy.value,
        title: 'Return this case to the list and its stats',
        testid: 'case-unhide',
        action: () => void hideCase(false),
      }]
    : [
        {
          key: 'hide',
          label: 'Hide',
          icon: 'eye-off',
          disabled: hideBusy.value,
          title: 'Hide this case: it exits the cases list and its stats; a NEW ingest resurrects it automatically',
          testid: 'case-hide',
          action: () => void hideCase(true),
        },
        {
          key: 'delete',
          label: 'Delete…',
          icon: 'trash',
          disabled: hideBusy.value,
          title: 'Hide with purge intent: the GC removes the case row once its results have expired',
          testid: 'case-delete-open',
          action: () => {
            confirmDelete.value = true
          },
        },
      ]),
])
function setTab(t: CaseTab) {
  // preserve the sibling query keys (the split view's ?case= selection
  // lives in the same URL; a tab switch is a refinement, never a wipe)
  const q = new Map<string, string>()
  for (const [k, v] of Object.entries(route.query)) {
    if (v !== undefined && v !== '' && isSafeQueryKey(k)) q.set(k, String(v))
  }
  if (t === 'runs') q.delete('tab')
  else q.set('tab', t)
  router.replace({ query: Object.fromEntries(q) })
}

// --- collaboration standing (the server decides; these only keep the
// UI from offering what it would refuse) -------------------------------------
const auth = useAuthStore()
const collabWrite = computed(() => canCollabWrite(auth.profile, project.value))
const moderation = computed(() => canModerateCollab(auth.profile, project.value))
const meActor = computed(() => myActor(auth.profile))
const meUser = computed(() => myUserId(auth.profile))
const meName = computed(
  () => auth.profile?.user?.display_name || auth.profile?.user?.login || auth.profile?.name || meUser.value,
)
const assigning = ref('')

/** the one-click self-assign (the list's old owner column's verb, moved
 *  home to the detail header when the case is owner-less — the 409
 *  guidance arrives verbatim when the race loses) */
async function assignMe() {
  if (!meUser.value || assigning.value) return
  assigning.value = caseId.value
  try {
    await api(`/api/v1/projects/${project.value}/testcases/${caseId.value}/members/${meUser.value}`, {
      method: 'PUT',
      body: { role: 'owner' },
    })
    if (detail.value) {
      detail.value.ownerId = meUser.value
      detail.value.ownerName = meName.value
    }
    toast.success(`You now own ${detail.value?.name || shortId('case', caseId.value)}`)
  } catch (err) {
    toast.error(failText('Ownership not taken', err))
  } finally {
    assigning.value = ''
  }
}

async function onMembersChanged() {
  // owner moves surface in the header badge + the list enrichment
  try {
    const env = await api<ListEnvelope<CaseItem>>(`/api/v1/projects/${project.value}/testcases`, {
      params: { filter: `id==${caseId.value}`, limit: 1 },
    })
    detail.value = env.data[0] ?? detail.value
  } catch {
    /* the badge is enhancement */
  }
}

/** a move to another case in place (a case link in a comment: the
 *  route's component stays) is a first paint: nothing of the last case
 *  stands under the new address. A second read of the same case (after
 *  a mute, a hide) calls loadAll alone and keeps the page drawn. */
watch(
  [project, caseId],
  () => {
    loaded.value = false
    detail.value = null
    history.value = []
    attemptsTotal.value = 0
    mutes.value = []
    mutesError.value = ''
    commentsTotal.value = 0
    muteOpen.value = false
    muteReason.value = ''
    muteDays.value = ''
    confirmDelete.value = false
    openRuns.value = new Set()
    void loadAll()
  },
  { immediate: true },
)
onBeforeUnmount(() => seq++)
</script>

<template>
  <section class="cdetail">
    <!-- ux-overhaul #7: NO view crumb here — the shell topbar trail
         (Projects / project switcher / Test cases) plus this header's
         own h1 carry the context; a second "← Cases" trail read as a
         stacked duplicate of the shell crumb. Section navigation rides
         the nav rail and the browser history. -->
    <TorSkeleton
      v-if="!loaded && !error"
      shape="detail"
    />
    <!-- fix-one-shell C2: the ONE resource state — a missing case reads
         "Test case not found" with the way back to the section list
         (never a Retry: retrying a 404 is pointless); other failures
         keep Retry beside the back link. The state's title is the
         page's h1 (it replaces the page content — the h1 law) -->
    <TorResourceState
      v-else-if="error"
      kind="Test case"
      :error="error"
      :back-label="embedded ? undefined : 'Back to test cases'"
      :back-to="embedded ? undefined : { name: 'cases', params: projectParams(project) }"
      @retry="loadAll()"
    />
    <template v-else>
      <!-- THE DETAIL HEAD on TorDetailHeader (add-ui-page-anatomy task
           3.A2; the Detail master, design 2): "‹ Test cases" (D13: the
           plural for an entity list; none in the split's right pane),
           the name as the h1 (an h2 in the pane: the Detail law), the
           CASE- id chip inline with the full id in its title (D6,
           AGENTS.md rule 7), the status chip inline after the title
           (L36's lowercase word), the facts as ONE TorMetaLine (the
           owner, flaky and muted facts, the case's figures, the full
           name or fn: hash as a fact), the one assign-me verb and the
           one TorToolbarMore in `actions`, the tab strip in `tabs`.
           The inline delete confirm stays under the meta line (the
           house T2 inline confirm, ux-overhaul F4: in place, never an
           overlay). -->
      <TorDetailHeader
        :id="caseId"
        kind="case"
        :title="headTitle"
        :status="{ key: statusKey }"
        :back="backTo"
        :level="embedded ? 2 : 1"
        data-testid="case-head"
      >
        <template #actions>
          <!-- the owner-less header's one-click self-assign (its home
               since the list redesign: the header's own verb) -->
          <button
            v-if="!detail?.ownerName && collabWrite && meUser"
            class="assign-quick tor-hit"
            type="button"
            data-testid="assign-quick"
            :disabled="assigning === caseId"
            title="take ownership of this case"
            @click="assignMe"
          >
            <TorIcon
              name="user"
              :size="12"
            />
            Assign me
          </button>
          <!-- P0-4 (the opus UX review): the case actions (mute/unmute,
               hide/unhide, delete) live behind the ⋮ header menu (the
               one TorToolbarMore of this header, L33) -->
          <TorToolbarMore
            label="Case actions"
            testid="case-actions"
            :items="caseMenu"
          />
        </template>
        <template #meta>
          <TorMetaLine :items="metaItems" />
          <p
            v-if="detail?.hidden"
            class="meta-note"
            :title="`hidden by ${detail.hiddenBy || 'unknown'}${detail.hiddenReason ? `: ${detail.hiddenReason}` : ''}`"
          >
            {{ detail.purge ? 'Deleted: purge pending' : 'Hidden: a new ingest resurrects it' }}. Unhide lives in the ⋮ menu.
          </p>
          <ConsequenceStrip
            v-if="confirmDelete"
            class="case-confirm"
            label="Delete this test case"
            :copy="deleteCopy"
            verb="Delete"
            :busy="hideBusy"
            testid="case-delete-confirm"
            verb-testid="case-delete-confirm-verb"
            @confirm="hideCase(true, true)"
            @cancel="cancelDelete()"
          />
        </template>
        <template #tabs>
          <!-- P1-6 (the opus UX review): THE RUN'S TAB STRIP — the shared
               PaneTabStrip (icon + sentence-case label + Counter badge,
               WAI-ARIA roaming keys, the touch-scroll law + edge fades it
               carried since fix-mobile-defects-comments) wearing the case
               sections; ids keep the pinned case-tab-* names -->
          <PaneTabStrip
            :tabs="CASE_TABS"
            :model-value="tab"
            label="Case sections"
            id-prefix="case-tab"
            @update:model-value="setTab($event as CaseTab)"
          />
        </template>
      </TorDetailHeader>

      <!-- fix-round minor #6: a mutes outage degrades alone — the page
           renders, the note says the badge may be stale -->
      <p
        v-if="mutesError"
        class="meta mutes-note"
        role="status"
        data-testid="mutes-error"
      >
        {{ mutesError }} The muted fact falls back to the case row and may be stale.
      </p>

      <!-- mute form (reason required, optional expiry: spec 12) -->
      <form
        v-if="muteOpen"
        class="muteform"
        data-testid="mute-form"
        @submit.prevent="applyMute"
      >
        <label>
          <span>Reason</span>
          <input
            v-model="muteReason"
            type="text"
            placeholder="why is this case muted? (required, auditable)"
            class="minput"
            data-testid="mute-reason"
          >
        </label>
        <label class="until">
          <span>Until (days, empty = no expiry)</span>
          <input
            v-model="muteDays"
            type="text"
            inputmode="numeric"
            placeholder="7"
            class="minput"
          >
        </label>
        <button
          class="action primary tor-hit"
          type="submit"
          :disabled="muting"
        >
          {{ muting ? 'Muting…' : 'Apply mute' }}
        </button>
      </form>

      <template v-if="tab === 'runs'">
        <!-- the defect-links section (fix-caseview-verb): the LATEST
             FAILING result's links — the section names the run and the
             attach confirm names it again, so the case-level scope is
             never a guess; absent entirely when the case has no failure -->
        <ResultDefectLinks
          v-if="latestFailure"
          :project="project"
          :result-id="latestFailure.id"
          :run-ref="latestFailureRun"
          data-testid="case-defect-links"
        />

        <!-- THE ONE HISTORY (simplify-testcase-page R1): a plain
             TorSection, the tab's subject and no unit beside others. The
             strip heads it, the list follows -->
        <TorSection
          class="runs"
          title="Runs"
          :count="runCount"
          data-testid="case-runs"
        >
          <!-- R6: said once. A case row is made only when a result
               arrives, so "none yet" would be false -->
          <TorEmptyState
            v-if="!runRows.length"
            title="No runs to show"
            hint="Its runs were removed or are hidden. A new result brings the history back."
          />
          <template v-else>
            <!-- the last-10 strip (add-analytics-foundations §4), data-in:
                 no extra fetch. From two runs up: with one, the row says
                 everything the cell does (R4) -->
            <LastRunsStrip
              v-if="runRows.length > 1"
              class="runs-strip"
              :project="project"
              :history="history"
              order-only
              data-testid="case-lastruns"
            />
            <ul
              class="timeline"
              data-testid="case-history"
            >
              <template
                v-for="run in runRows"
                :key="run.latest.testrun.id"
              >
                <li
                  class="trow"
                  :data-result="run.latest.id"
                >
                  <TorStatusLabel :status="run.latest.status" />
                  <div class="tmain">
                    <!-- the name's cut stands on the span: a link that
                         clips itself clips its 44px hit area too (R8) -->
                    <router-link
                      class="ttestrun tor-hit"
                      :to="attemptTo(run.latest)"
                      :title="`Open this exact test in ${run.latest.testrun.title || run.latest.testrun.externalRef || run.latest.testrun.id}`"
                    >
                      <span class="tname">{{ runName(run.latest) }}</span>
                    </router-link>
                    <button
                      v-if="run.earlier.length"
                      type="button"
                      class="ttoggle tor-hit"
                      :aria-expanded="openRuns.has(run.latest.testrun.id)"
                      :aria-label="`×${run.earlier.length + 1}: ${toggleSentence(run.latest.testrun.id, run.earlier.length)}`"
                      :title="toggleSentence(run.latest.testrun.id, run.earlier.length)"
                      data-testid="case-run-toggle"
                      @click="toggleRun(run.latest.testrun.id)"
                    >
                      <span
                        class="ttoggle-caret"
                        :class="{ open: openRuns.has(run.latest.testrun.id) }"
                        aria-hidden="true"
                      >
                        <TorIcon
                          name="chevron-down"
                          :size="12"
                        />
                      </span>
                      <span class="tor-nums">×{{ run.earlier.length + 1 }}</span>
                    </button>
                    <span
                      v-if="run.latest.message"
                      class="tmsg"
                      :title="run.latest.message"
                    >{{ firstLine(run.latest.message) }}</span>
                  </div>
                  <span
                    class="tmeta tor-nums"
                    :title="absTime(run.latest.createdAt)"
                  >
                    {{ humanDuration(run.latest.duration) }} · {{ relTime(run.latest.createdAt) }}<span class="tor-sr">, {{ absTime(run.latest.createdAt) }}</span>
                  </span>
                </li>
                <!-- the run's earlier attempts, newest first, each a link
                     to itself; the ordinal counts from the run's start -->
                <li
                  v-for="(h, i) in openRuns.has(run.latest.testrun.id) ? run.earlier : []"
                  :key="h.id"
                  class="trow sub"
                  :data-result="h.id"
                >
                  <TorStatusLabel :status="h.status" />
                  <div class="tmain">
                    <router-link
                      class="ttestrun tor-hit"
                      :to="attemptTo(h)"
                      title="Open this exact attempt"
                    >
                      <span class="tname">attempt {{ run.earlier.length - i }}</span>
                    </router-link>
                    <span
                      v-if="h.message"
                      class="tmsg"
                      :title="h.message"
                    >{{ firstLine(h.message) }}</span>
                  </div>
                  <span
                    class="tmeta tor-nums"
                    :title="absTime(h.createdAt)"
                  >
                    {{ humanDuration(h.duration) }} · {{ relTime(h.createdAt) }}<span class="tor-sr">, {{ absTime(h.createdAt) }}</span>
                  </span>
                </li>
              </template>
            </ul>
            <p
              v-if="runRows.length < runCount"
              class="runs-cut tor-nums"
              data-testid="case-runs-cut"
            >
              The newest {{ runRows.length.toLocaleString() }} of {{ runCount.toLocaleString() }} runs.
            </p>
          </template>
        </TorSection>
      </template>

      <!-- METADATA: the description block (openspec add-case-
           descriptions-versions): markdown synced from the last result
           until a manual edit pins it, plus the promoted label chips,
           the case's identity document -->
      <template v-else-if="tab === 'metadata'">
        <CaseDescriptionCard
          :project="project"
          :case-id="caseId"
          :can-write="collabWrite"
          data-testid="case-description-card"
        />
      </template>

      <!-- the metrics tab's standalone escape (P1-6): the full-screen
           route for sharing + the tier-2 iframe -->
      <template v-else-if="tab === 'metrics'">
        <p class="metrics-open">
          <router-link
            class="ctab-open tor-hit"
            :to="{ name: 'case-metrics', params: { ...projectParams(project), caseId } }"
          >
            Open standalone <TorIcon
              name="external"
              :size="12"
            />
          </router-link>
        </p>
        <LateMetricHistoryPanel
          :project="project"
          :case-id="caseId"
          data-testid="case-metrics-tab"
        />
      </template>

      <!-- collaboration (add-case-collaboration 2.1): members panel + the
           comment thread; two columns on wide screens, stacked when narrow -->
      <div
        v-else-if="tab === 'comments'"
        class="collab-grid"
        data-testid="case-collab"
      >
        <CaseCommentsPanel
          class="collab-main"
          :project="project"
          :case-id="caseId"
          :can-write="collabWrite"
          :can-moderate="moderation"
          :my-actor="meActor"
        />
        <aside class="collab-side">
          <CaseMembersPanel
            :project="project"
            :case-id="caseId"
            :can-write="collabWrite"
            :my-user-id="meUser"
            @changed="onMembersChanged"
          />
        </aside>
      </div>

      <CaseChangelogPanel
        v-else-if="tab === 'activity'"
        :project="project"
        :case-id="caseId"
        data-testid="case-activity-tab"
      />

      <!-- the typed external links (fix-case-view task 4): the Links tab
           wires to the testcase-owner extlink routes; Requirements is its
           own tab beside it (the ruling) -->
      <CaseLinksTab
        v-else-if="tab === 'links'"
        :project="project"
        :case-id="caseId"
        :can-write="collabWrite"
        data-testid="case-links-panel"
      />

      <CaseRequirementsTab
        v-else-if="tab === 'requirements'"
        :project="project"
        :case-id="caseId"
        data-testid="case-requirements-panel"
      />
    </template>
  </section>
</template>

<style scoped>
.cdetail {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-4);
}
/* ONE --tor-space-4 BETWEEN EVERY BLOCK UNDER THE TABS (the fix round's
 * P2-8): the column's gap is that one space, so the blocks carry no
 * outer margin of their own here. Two primitives bring one: the detail
 * header's margin-block-end (TorDetailHeader's `.tor-detail-header`) and
 * TorSection's rule `.tor-section + .tor-section`, which doubled the
 * gap under the tab strip (33px) and between stacked sections. Both are
 * zeroed IN THIS HOST; INTERIM, for P (the primitives' owner): a
 * primitive that carries an outer margin double-counts inside any
 * flex-gap host, and the margin belongs to the host's column (every
 * column under a TorDetailHeader is one). The rule's centring (the
 * padding-top and border-top of a plain section after a plain one) is
 * not a margin and stays */
.cdetail :deep(.tor-detail-header) {
  margin-block-end: 0;
}
.cdetail :deep(.tor-section + .tor-section) {
  margin-top: 0;
}
/* the detail head is TorDetailHeader's (add-ui-page-anatomy task 3.A2:
 * the back link, the title, the id chip, the status chip, the meta
 * line, the actions and the tabs; no hand .title rule, L27) */
/* THE IDENTITY FACT WRAPS WHOLE AND READS AS CODE (the fix round's
 * P2-10): the meta line's last item is the full name (or the fn:
 * hash), a 100-character string with no space; TorMetaLine's items
 * never wrap (the report's facts are short), so at 390 it ran off
 * the viewport. The LAST item alone is an atomic inline box that may
 * break inside a word: it wraps WHOLE to its own line (an inline box
 * never leaves an orphan at the edge: "c / om.journey"), then breaks
 * at the zero-width opportunities after its dots, `anywhere` staying
 * the last resort (a hash has no dots); and it reads the mono font,
 * as the before's fn: line did: it is code (the registry's facts stay
 * one piece in the text font; ledgered for the primitive's owner: a
 * rich, wrappable, mono item) */
:deep(.tor-detail-header-meta .tor-meta-item:last-child) {
  display: inline-block;
  max-width: 100%;
  font-family: var(--tor-font-mono);
  white-space: normal;
  overflow-wrap: anywhere;
}
/* its separator is atomic too, so it travels WITH the identity: a
 * wrapped identity leads its line with its dot (the separator-before-
 * item convention), and line 1 never ends on a dangling one (measured
 * at 390: the dot sat 7px past the meta box when it was left behind) */
:deep(.tor-detail-header-meta .tor-meta > :nth-last-child(2)) {
  display: inline-block;
}
/* the hidden note under the meta line: a quiet status sentence (the
 * em dash of the old copy is a full stop, the copy law) */
.meta-note {
  margin: var(--tor-space-1) 0 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
  overflow-wrap: anywhere;
}
/* the inline delete confirm (ux-overhaul F4): in place under the
 * header's meta line, never an overlay */
.case-confirm {
  max-width: 72ch;
  margin: var(--tor-space-2) 0 0;
}
.action {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 32px;
  padding: 0 12px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.action:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.action:disabled {
  opacity: 0.5;
  cursor: default;
}
.action.primary {
  background: var(--color-intent-primary-bg);
  border-color: transparent;
  color: var(--color-intent-primary-on-bg);
}
.muteform {
  display: flex;
  gap: var(--tor-space-3);
  align-items: flex-end;
  flex-wrap: wrap;
  padding: var(--tor-space-3) var(--tor-space-4);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
}
.muteform label {
  display: flex;
  flex-direction: column;
  gap: 4px;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.muteform .until {
  min-width: 180px;
}
.minput {
  height: 30px;
  padding: 0 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
}
.muteform label:not(.until) .minput {
  min-width: 320px;
}
/* the tab strip's CSS lives in the SHARED PaneTabStrip (P1-6); the
 * metrics tab's standalone escape keeps the link verb's own style */
.metrics-open {
  margin: 0 0 var(--tor-space-2);
  text-align: right;
}
.ctab-open {
  font-size: var(--tor-text-xs);
  color: var(--color-link-text);
  text-decoration: none;
  white-space: nowrap;
}
.ctab-open:hover {
  text-decoration: underline;
}
/* collaboration layout (slice 2.1): thread reads as the main column,
 * responsibility rides beside it; collapses to stacked under ~900px */
.collab-grid {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 320px;
  gap: var(--tor-space-4);
  align-items: start;
}
.collab-side {
  position: sticky;
  top: var(--tor-space-3);
}
/* the tier line (Block 0 R1, lib/viewport.ts) — was 900px */
@media (max-width: 1023px) {
  .collab-grid {
    grid-template-columns: 1fr;
  }
  .collab-side {
    position: static;
    order: -1; /* who owns the case reads first on narrow screens */
  }
}
/* the mutes-outage note (fix-round minor #6): quiet status, never an
 * error state — the case page is alive */
.meta.mutes-note {
  margin: 0;
  color: var(--color-status-skipped-text);
  font-size: var(--tor-text-sm);
  overflow-wrap: anywhere;
}
/* the owner-less header's one-click self-assign (its new home after the
 * list redesign — quiet until hovered, the header's own verb) */
.assign-quick {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  height: 22px;
  padding: 0 8px;
  border: 1px dashed var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  font: inherit;
  font-size: var(--tor-text-2xs);
  cursor: pointer;
}
.assign-quick:hover:not(:disabled),
.assign-quick:focus-visible {
  border-style: solid;
  border-color: var(--color-accent-border);
  color: var(--color-nav-item-text-active);
  background: var(--color-accent-bg-subtle);
}
.assign-quick:disabled {
  opacity: 0.5;
  cursor: default;
}
/* the one history (simplify-testcase-page): the strip stands at the
 * section's head, on the page, no card; the list under it */
.runs-strip {
  margin-bottom: var(--tor-space-3);
}
.timeline {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
}
.trow {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  padding: 7px 0;
  border-bottom: 1px solid var(--color-border-subtle);
  font-size: var(--tor-text-sm);
}
.trow:last-child {
  border-bottom: 0;
}
/* an opened attempt: under its run, a hairline spine tying them, quieter
 * than the run's row (the report's History grammar) */
.trow.sub {
  margin-left: var(--tor-space-4);
  padding-left: var(--tor-space-2);
  border-left: 2px solid var(--color-border-subtle);
}
.tmain {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
}
/* WHAT GIVES WAY (R8): the message takes the room that is left (basis 0)
 * and is cut first; the name is cut only when it alone is too long. The
 * link never clips (its 44px hit area reaches past its box): the span
 * inside it does. A run's name is a name, not code: the text face */
.ttestrun {
  flex: 0 1 auto;
  min-width: 0;
  font-family: var(--tor-font-ui);
  color: var(--color-text-primary);
  text-decoration: none;
}
.tname {
  display: block;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.ttestrun:hover {
  color: var(--color-link-text);
  text-decoration: underline;
}
.tmsg {
  flex: 1 1 0;
  min-width: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
/* the count toggle: the report's History chip */
.ttoggle {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  flex: none;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  line-height: 18px;
  padding: 0 7px;
  cursor: pointer;
  white-space: nowrap;
}
.ttoggle:hover {
  color: var(--color-text-primary);
  border-color: var(--color-border-strong);
}
.ttoggle-caret {
  display: inline-flex;
  transition: transform var(--tor-motion-fast) var(--tor-ease-out);
}
.ttoggle-caret.open {
  transform: rotate(180deg);
}
.tmeta {
  /* anchors the hidden date (.tor-sr): a title alone names nothing */
  position: relative;
  margin-left: auto;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
  white-space: nowrap;
}
.runs-cut {
  margin: var(--tor-space-2) 0 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
/* under a finger a row is a row's own 44px target: the link's and the
 * toggle's hit areas fill it and never reach into a neighbour's */
@media (pointer: coarse) {
  .trow {
    min-height: 45px;
  }
}
</style>

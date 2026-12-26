<script setup lang="ts">
/**
 * Case detail (add-ui-complete P4): identity header (status, flaky%,
 * muted, mute/unmute action), the cross-testrun history timeline (attempt
 * rows grouped by testrun), and the run strip — one row of status-colored
 * dots in run order (review D3: replaces the 5-row status-category
 * scatter; the domain is clamped to the data — no future padding, no
 * legend; hover/touch a dot for the run's detail).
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
import { runStripPoints } from '@/lib/caseHealth'

import TorStatusLabel from '@/components/ui/TorStatusLabel.vue'
import TorSkeleton from '@/components/ui/TorSkeleton.vue'
import TorResourceState from '@/components/ui/TorResourceState.vue'
import TorEmptyState from '@/components/ui/TorEmptyState.vue'
import TorDetailHeader from '@/components/ui/TorDetailHeader.vue'
import TorMetaLine from '@/components/ui/TorMetaLine.vue'
import TorSection from '@/components/ui/TorSection.vue'
import type { MetaLineItem } from '@/components/ui/torPageHeader.types'
import type { TorStatusKey } from '@/components/ui/torStatusCount.types'
import MetricHistoryPanel from '@/components/MetricHistoryPanel.vue'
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
const mutes = ref<Mute[]>([])
const loading = ref(false)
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
  loading.value = true
  error.value = null
  mutesError.value = ''
  try {
    // mutes ride allSettled-separate from the history (fix-round minor
    // #6): the timeline is the page; triage state is an enhancement —
    // a mutes outage must never blank the case view
    const [h, m] = await Promise.allSettled([
      api<ListEnvelope<HistoryItem>>(`/api/v1/projects/${project.value}/testcases/${caseId.value}/results`, {
        params: { limit: 100, order: 'created:desc' },
      }),
      api<ListEnvelope<Mute>>(`/api/v1/projects/${project.value}/mutes`, {
        params: { case: caseId.value, all: '1', limit: 10 },
      }),
    ])
    if (mySeq !== seq) return
    if (h.status === 'fulfilled') {
      history.value = h.value.data
    } else {
      error.value = h.reason
      loading.value = false
      return
    }
    if (m.status === 'fulfilled') {
      mutes.value = m.value.data
    } else {
      mutes.value = []
      mutesError.value = failText('Mute state did not load', m.reason)
    }
    // the Comments tab's badge (P1-6): one tiny count fetch, degraded
    // ALONE — a comments outage never blanks the case page (the tab
    // renders, just without its badge)
    try {
      const env = await api<ListEnvelope<unknown>>(
        `/api/v1/projects/${project.value}/testcases/${caseId.value}/comments`,
        { params: { limit: 1 } },
      )
      if (mySeq !== seq) return
      commentsTotal.value = env.page?.total ?? 0
    } catch {
      commentsTotal.value = 0
    }
    // the case summary rides on the newest history row's context; fetch it
    // from the cases list ADDRESSED by id — one row regardless of how old
    // the case is (was a last_seen-ordered 200-row scan, which a deep link
    // to an old case could fall off the end of, losing the badges)
    try {
      // show=hidden lets a maintainer open a HIDDEN case's view (the
      // server role-gates the flag; everyone else gets the ordinary view).
      const env = await api<ListEnvelope<CaseItem>>(`/api/v1/projects/${project.value}/testcases`, {
        params: { filter: `id==${caseId.value}`, limit: 1, show: 'hidden' },
      })
      if (mySeq !== seq) return
      detail.value = env.data[0] ?? null
    } catch {
      /* badges are enhancement; the timeline still renders */
    }
  } catch (err) {
    if (mySeq !== seq) return
    error.value = err
  } finally {
    if (mySeq === seq) loading.value = false
  }
}

watch(
  () => [project.value, caseId.value],
  () => void loadAll(),
  { immediate: true },
)
onBeforeUnmount(() => seq++)

// --- hide / unhide / delete (add-deletion-hiding; editor+ server-side) ---
const hideBusy = ref(false)

/** THE HEADER's FACTS (add-ui-page-anatomy task 3.A2, D6 and D13):
 *  one TorMetaLine under the TorDetailHeader's title. The triage facts
 *  lead (the owner, the flaky share, the mute with its reason: the
 *  header's own badges before, facts now), then the strip's figures
 *  (the count is the STRIP's dot count: header and strip must agree,
 *  review B4), then the identity (the full name, else the fn: hash)
 *  as a fact: the id chip above is the entity's, rule 7. The status
 *  is the primitive's inline chip (L36's lowercase word) */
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
 *  stable key, else nothing (the id chip above already names it) while
 *  the case loads; the bare id only before the detail arrives */
const identityItem = computed<MetaLineItem>(() => {
  const d = detail.value
  if (!d) return caseId.value
  const name = d.fullName || d.stableKey
  return name ? identityFact(name) : false
})
const metaItems = computed<MetaLineItem[]>(() => [
  detail.value?.ownerName ? `owner ${detail.value.ownerName}` : false,
  flakyLabel.value,
  isMuted.value ? (activeMute.value ? `muted: ${activeMute.value.reason}` : 'muted') : false,
  detail.value ? `${history.value.length.toLocaleString()} ${history.value.length === 1 ? 'run' : 'runs'}` : false,
  detail.value ? `first seen ${relTime(detail.value.firstSeen)}` : false,
  detail.value ? `p50 ${humanDuration(detail.value.durationP50 || 0)}` : false,
  detail.value ? `p95 ${humanDuration(detail.value.durationP95 || 0)}` : false,
  identityItem.value,
])
/** the header's status: the case's current status, else the newest
 *  result's, else unknown (the chip maps whatever it reads) */
const statusKey = computed<TorStatusKey>(() =>
  (detail.value?.currentStatus || history.value[0]?.status || 'unknown') as TorStatusKey,
)
/** the header's title: the name, else the full name, else the id */
const headTitle = computed(() => detail.value?.name || detail.value?.fullName || caseId.value)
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

// --- run strip (review D3): one row, run order, clamped to the data --------

const strip = computed(() => runStripPoints(history.value))
const hovered = ref<number | null>(null)

// --- the defect-links scope (fix-caseview-verb, the owner's ruling) ----------

/** THE LATEST-FAILURE RULING: the case-level attach targets the case's
 *  newest failed/broken result — the result a triager is looking at
 *  when they say "this is also DFC-X". The history feed is
 *  created:desc, so the FIRST failing row IS it (a superseded retry
 *  still counts: a flake's failure is the failure). A case with no
 *  failing result has no target — the section stays absent rather
 *  than guessing (e.g. attaching to a pass would be wrong). */
const latestFailure = computed(
  () => history.value.find((h) => h.status === 'failed' || h.status === 'broken') ?? null,
)
/** the scope's run name — the timeline's own vocabulary (externalRef,
 *  else title, else the RUN- short id) */
const latestFailureRun = computed(() => {
  const h = latestFailure.value
  return h ? h.testrun.externalRef || h.testrun.title || shortId('run', h.testrun.id) : ''
})

function runTitle(i: number): string {
  const p = strip.value[i]
  if (!p) return ''
  const h = p.run
  const ref = h.testrun.externalRef || h.testrun.title || shortId('run', h.testrun.id)
  return `${ref} · ${h.status} · ${absTime(h.createdAt)} · ${humanDuration(h.duration)}`
}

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
  { key: 'runs', label: 'Test runs', icon: ENTITY_GLYPH.testruns, count: history.value.length },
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
</script>

<template>
  <section class="cdetail">
    <!-- ux-overhaul #7: NO view crumb here — the shell topbar trail
         (Projects / project switcher / Test cases) plus this header's
         own h1 carry the context; a second "← Cases" trail read as a
         stacked duplicate of the shell crumb. Section navigation rides
         the nav rail and the browser history. -->
    <TorSkeleton v-if="loading && !history.length" />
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
           owner, flaky and muted facts, the strip's figures, the full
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
            class="assign-quick"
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
          class="action primary"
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

        <!-- the last-10 history strip (add-analytics-foundations §4):
             data-in mode — the view already loaded the full history, so
             the strip adds ZERO extra fetches; one cell per run, linked.
             Its card frame and eyebrow title are the strip's own
             (analytics/LastRunsStrip.vue, lane C's file: routed) -->
        <div class="chart-card">
          <LastRunsStrip
            :project="project"
            :history="history"
            data-testid="case-lastruns"
          />
        </div>

        <!-- THE SECTIONS on TorSection (add-ui-page-anatomy task 3.A2,
             D7): one heading case (sm/600, sentence case), the count as
             the muted badge after the label (a BARE figure on both, the
             tabs' grammar: design 2's "a muted badge after the label";
             the fix round's P2-11), a card frame only where
             the section is a unit. Runs over time IS one (a chart: the
             strip and its edge dates read as one picture), so `card`;
             the direction note rides the aside (the heading's right) -->
        <TorSection
          class="runstrip-card"
          title="Runs over time"
          :count="history.length"
          card
        >
          <template
            v-if="history.length"
            #aside
          >
            <span class="card-sub">oldest → newest</span>
          </template>
          <p
            v-if="!history.length"
            class="tor-empty-note"
          >
            No retained results yet.
          </p>
          <div
            v-else
            class="runstrip-wrap"
            data-testid="case-run-strip"
          >
            <div
              class="runstrip"
              role="img"
              :aria-label="`${pluralize(history.length, 'run')}, oldest to newest: ${history.map((h) => h.status).join(', ')}`"
            >
              <template
                v-for="(p, i) in strip"
                :key="p.run.id"
              >
                <span
                  class="run-dot"
                  :class="p.run.status"
                  :style="{ left: `${(p.frac * 100).toFixed(2)}%` }"
                  :title="runTitle(i)"
                  :data-status="p.run.status"
                  @mouseenter="hovered = i"
                  @mouseleave="hovered = null"
                />
              </template>
            </div>
            <p class="runstrip-edge tor-nums">
              {{ absTime(strip[0]?.run.createdAt ?? 0) }} · {{ absTime(strip.at(-1)?.run.createdAt ?? 0) }}
            </p>
          </div>
        </TorSection>

        <!-- History is a LIST under its heading, not a unit of its own:
             plain. It follows a CARD, so the primitive's rule (drawn
             plain after plain only) does not appear between them; the
             one --tor-space-4 of the column (.cdetail) separates them,
             as it does every block under the tabs -->
        <TorSection
          class="timeline-card"
          title="History"
          :count="history.length"
        >
          <TorEmptyState
            v-if="!history.length"
            title="No history"
            hint="This case has no retained results."
          />
          <ul
            v-else
            class="timeline"
            data-testid="case-history"
          >
            <li
              v-for="h in history"
              :key="h.id"
              class="trow"
              :data-result="h.id"
            >
              <TorStatusLabel :status="h.status" />
              <div class="tmain">
                <router-link
                  class="ttestrun tor-mono"
                  :to="{
                    name: 'testrun-report',
                    params: { ...projectParams(project), testrunId: h.testrun.id },
                    hash: `#${h.id}`,
                    // the query-keep law (85a3f48): the report deep link
                    // carries the session flags (?show=hidden maintainer
                    // deep links keep their flag across the jump)
                    query: { ...route.query },
                  }"
                  :title="`open this exact test in ${h.testrun.title || h.testrun.externalRef || h.testrun.id}`"
                >{{ h.testrun.externalRef || h.testrun.title || shortId('run', h.testrun.id) }}</router-link>
                <span
                  v-if="h.message"
                  class="tmsg"
                  :title="h.message"
                >{{ h.message }}</span>
                <span
                  v-if="h.retryOf"
                  class="tbadge"
                >retry</span>
                <span
                  v-if="!h.isLatest"
                  class="tbadge"
                >superseded</span>
              </div>
              <span class="tmeta tor-nums">
                {{ humanDuration(h.duration) }} · {{ relTime(h.createdAt) }}
              </span>
            </li>
          </ul>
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
            class="ctab-open"
            :to="{ name: 'case-metrics', params: { ...projectParams(project), caseId } }"
          >
            Open standalone <TorIcon
              name="external"
              :size="12"
            />
          </router-link>
        </p>
        <MetricHistoryPanel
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
 * header's margin-block-end (TorDetailHeader.vue:125) and the rule
 * `.tor-section + .tor-section` (TorSection.vue:142), which doubled the
 * gap under the tab strip (33px) and above History (40px). Both are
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
/* the LastRunsStrip's card frame (the strip's own eyebrow title is
 * analytics/LastRunsStrip.vue's, lane C's); the other two sections are
 * TorSection's (the heading case, the count badge, the card frame
 * through `card`) */
.chart-card {
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
  padding: var(--tor-space-3) var(--tor-space-4);
  box-shadow: var(--tor-shadow-sm);
}
/* the direction note in the section's aside: a quiet caption */
.card-sub {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  white-space: nowrap;
}
/* run strip: ONE row of dots in run order; the time domain is clamped to
 * the data (first dot at 0%, last at 100% — no future padding). Hover/
 * focus a dot for the run's detail; statuses carry their own hues and the
 * dots are duplicated in the aria-label (never color alone). */
.runstrip-wrap {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}
.runstrip {
  position: relative;
  height: 44px;
  border-bottom: 1px solid var(--color-border-subtle);
}
.run-dot {
  position: absolute;
  bottom: -6px;
  width: 12px;
  height: 12px;
  border-radius: 50%;
  border: 2px solid var(--color-bg-primary);
  transform: translateX(-50%);
  cursor: default;
}
.run-dot.passed {
  background: var(--color-status-passed-text);
}
.run-dot.failed {
  background: var(--color-status-failed-text);
}
.run-dot.broken {
  background: var(--color-status-broken-text);
}
.run-dot.skipped {
  background: var(--color-status-skipped-text);
}
.run-dot.unknown {
  background: var(--color-status-unknown-text);
}
.runstrip-edge {
  margin: 0;
  display: flex;
  justify-content: space-between;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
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
.tmain {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: baseline;
  gap: var(--tor-space-2);
}
.ttestrun {
  color: var(--color-text-primary);
  text-decoration: none;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.ttestrun:hover {
  color: var(--color-link-text);
  text-decoration: underline;
}
.tmsg {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: 40%;
}
.tbadge {
  padding: 0 6px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
  white-space: nowrap;
}
.tmeta {
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
  white-space: nowrap;
}
</style>

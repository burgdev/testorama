<script setup lang="ts">
/**
 * DefectView (DETAIL V2 §1, F1-F3): the ONE detail surface for every
 * registry row kind — a subject union (defect | suggestion | mute) in
 * one component, never three. All kinds share the header grammar, the
 * strip slot, the tab bar and the tab bodies; kinds differ only in the
 * primary verb, the stepper's lit step, and which tabs are disabled
 * (each with its one-sentence reason). Grown from DefectDetail.vue;
 * QueueDetail's and MuteDetail's logic MOVED in, not rewritten.
 *
 * Widths (F2): pane and full (?full=1, in-place — the list hides, the
 * shell stays, ruling Q1) are the SAME component; the right bar (pager
 * · sep · Full size · Open standalone · Close) lives here so the
 * standalone width has it too. Esc closes, in order: an open strip or
 * popover, then full width, then the detail (the shell's ladder).
 *
 * Tabs (F3): Overview · Test runs · Test cases · Links · Signature ·
 * Activity — ids identical across kinds, the selected tab PERSISTS
 * across selection and kind changes (falling back to Overview on a
 * kind that lacks it, remembering the preference), Activity is ALWAYS
 * enabled (ruling Q8: an honest empty state for kinds whose feed has
 * not landed, never a disabled tab).
 */
import { computed, inject, nextTick, onBeforeUnmount, onMounted, ref, watch, watchEffect } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { PreactIsland } from '@/lib/preactIsland'
import { Counter } from '@allurereport/web-components/core'
import { radioKeyNav } from '@/components/settings/rovingRadio'
import { api } from '@/api/client'
import DismissSuggestionAsk from '@/components/defects/DismissSuggestionAsk.vue'
import type {
  DefectActivityEntry,
  DefectLink,
  DefectOccurrence,
  DefectTimelineTick,
  EffectiveResolution,
  Mute,
} from '@/api/types'
import { useToastStore } from '@/stores/toast'
import { useLiveStore } from '@/stores/live'
import { usePageNamesStore } from '@/stores/pageNames'
import { useLiveEntity } from '@/composables/useLiveEntity'
import RefreshStaleNote from '@/components/RefreshStaleNote.vue'
import { errorText, failText } from '@/lib/errorText'
import { useSpaceNav } from '@/lib/spaceNav'

import { shortId } from '@/lib/entityId'
import { copyText } from '@/lib/clipboard'
import { withFlags, flagValue } from '@/lib/chromeFlags'
import { ENTITY_GLYPH } from '@/lib/glyphs'
import {
  DEFERRED_ACTION_KEY,
  useDeferredAction,
  type DeferredActionEngine,
} from '@/composables/useDeferredAction'
import { migrateDetailTab } from '@/composables/useDefectsRoute'
import { useScrollFades } from '@/composables/useScrollFades'
import { useTabOverflow } from '@/composables/useTabOverflow'
import { useViewport } from '@/lib/viewport'
import TorPopover from '@/components/ui/TorPopover.vue'
import TorEmptyState from '@/components/ui/TorEmptyState.vue'
import TorResourceState from '@/components/ui/TorResourceState.vue'
import TorSection from '@/components/ui/TorSection.vue'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorSkeleton from '@/components/ui/TorSkeleton.vue'
import DefectHeader from '@/components/defects/DefectHeader.vue'
import DefectComparePicker from '@/components/defects/compare/DefectComparePicker.vue'
import ConsequenceStrip from '@/components/defects/ConsequenceStrip.vue'
import MuteDefectCases from '@/components/defects/MuteDefectCases.vue'
import IssueComposer from '@/components/defects/IssueComposer.vue'
import OverviewTab from '@/components/defects/tabs/OverviewTab.vue'
import RunsSurface from '@/components/defects/runs/RunsSurface.vue'
import CasesTab from '@/components/defects/tabs/CasesTab.vue'
import LinksTab from '@/components/defects/tabs/LinksTab.vue'
import SignatureTab from '@/components/defects/tabs/SignatureTab.vue'
import ActivityTab from '@/components/defects/tabs/ActivityTab.vue'
import SuggestionOverview from '@/components/defects/tabs/SuggestionOverview.vue'
import MuteOverview from '@/components/defects/tabs/MuteOverview.vue'
import { actionTier, transitionAllowed, announcementFor } from '@/components/defects/workflow'
import DefectLifecycleTrack from '@/components/defects/DefectLifecycleTrack.vue'
import type { DefectLinkView, LinkTypeView } from '@/components/defects/links'
import { openIssueCount } from '@/components/defects/links'
import type {
  RootCauseGroupView,
  SignatureDefect,
  SignaturePattern,
  SignatureSuggestion,
  DraftPatternState,
} from '@/components/defects/signature'

const props = defineProps<{
  project: string
  /** the selected defect ('' = a side subject or nothing selected) */
  defectId: string
  /** the selected suggestion (the ?s= channel) */
  suggestion?: SignatureSuggestion | null
  /** the selected mute (the ?m= channel) */
  mute?: Mute | null
  /** the registry's current rows: the merge target picker's feed */
  rows: SignatureDefect[]
  /** the pre-merged pattern a "Broaden pattern" toast handed over */
  patternPrefill?: SignaturePattern | null
  /** the queue's open fingerprint suggestions: the absorb preview feed */
  openSuggestions?: SignatureSuggestion[]
  /** U2: a row-level tiered verb arms the confirm strip on open */
  arm?: 'confirm' | null
  /** the suggestion confirm's carried pattern (add-confirm-with-
   *  pattern): the Signature tab's draft editor edits it, every
   *  confirm path for THAT suggestion reads it — owned by the shell
   * (DefectsView) so the row verb and `c` see it too */
  confirmDraft?: DraftPatternState | null
  /** id of the in-flight action (disables its controls) */
  acting?: string
  /** the just-attached occurrence (Q9's merge-tier landing): the Test
   *  runs tab marks its row, gone on the next selection */
  attachedResultId?: string
  // --- the width chrome (F2) ---
  /** ?full=1 — the in-place expand */
  full: boolean
  /** ?nav=0&full=1 — the bare, shareable standalone width */
  standalone?: boolean
  /** COMPACT (Block 0 R6, §2.4): the view rides inside the shell's
   *  DetailSheet — the pane's right bar drops (the sheet's header owns
   *  Back · title · the pager cluster; Full size and the pane's Close
   *  reduce away: the sheet IS the full size, Back/Esc close it) */
  sheet?: boolean
  /** the pager (walks the FILTERED registry, both widths) */
  pagerText: string
  pagerIndex: number
  rowCount: number
  /** THE HELD PLACE (openspec fix-late-answers-and-order, item 4): the
   *  host's pager sums two reads and one is still out. It states no number
   *  (`pagerText` is empty) and keeps the room of the one it will show, so
   *  the answer moves no arrow. Unset, an empty text is only empty */
  pagerHeld?: boolean
  /** the host's list has not answered: a suggestion or a mute the address
   *  names is not known yet */
  unread?: boolean
  /** the run context (fix-suggestion-lifecycle S3): present when this
   *  detail mounts inside a RUN surface (the report's Defects panel) —
   *  the dismiss ask then offers the this-run answer beside the
   *  future one; unset on the registry (future-only) */
  runId?: string
}>()

const emit = defineEmits<{
  changed: []
  'prefill-consumed': []
  'review-queue': []
  confirm: [s: SignatureSuggestion]
  /** the dismiss ask completed (fix-suggestion-lifecycle S3): the ask
   *  performed its own POST (mode/until/note); the host refetches */
  dismissed: []
  demute: [m: Mute]
  'open-defect': [id: string]
  prev: []
  next: []
  close: []
  'toggle-full': []
  /** the draft editor's live answer, relayed up to the shell's owner */
  'draft-change': [state: DraftPatternState]
}>()

const toast = useToastStore()
const deferred: DeferredActionEngine =
  inject(DEFERRED_ACTION_KEY, null) ?? useDeferredAction()

const route = useRoute()
const router = useRouter()
const { projectParams } = useSpaceNav()

// --- the SUBJECT union (F1) ------------------------------------------------------

const kind = computed<'defect' | 'suggestion' | 'mute'>(() => {
  if (props.defectId) return 'defect'
  if (props.suggestion) return 'suggestion'
  if (props.mute) return 'mute'
  return 'defect'
})
const subjectKey = computed(() => {
  if (kind.value === 'defect') return `defect:${props.defectId}`
  if (kind.value === 'suggestion') return `suggestion:${props.suggestion?.id ?? ''}`
  return `mute:${props.mute?.id ?? ''}`
})

// --- the defect detail (the existing fetch, unchanged shape) ----------------------

const detail = ref<{
  defect: SignatureDefect
  links: DefectLink[]
  occurrences: DefectOccurrence[]
  mutes: Mute[]
  resolutionPolicy?: EffectiveResolution
  /** the shared-by-root-cause group (the fingerprint-scope lane's
   *  feed): which open defects share this defect's raise chain — the
   *  Signature tab's fast-merge surface. undefined = not loaded */
  rootCauseGroup?: RootCauseGroupView | null
} | null>(null)
const detailLoading = ref(false)
/** the detail's load error (fix-one-shell C2): the error OBJECT is
 * captured so the shared TorResourceState derives its mode — a 404
 * renders "Defect not found" + the way back (retrying a missing
 * defect is pointless), anything else keeps Retry. Still never the
 * "Nothing selected" empty state (ux-overhaul #6 — the outage used
 * to read as "pick a defect on the left") */
const detailError = ref<unknown>(null)
let dseq = 0

// the tab's title names the defect (openspec add-page-titles R4)
const pageNames = usePageNamesStore()
watchEffect(() => {
  const d = detail.value?.defect
  if (d) pageNames.set(d.id, d.title)
})

/** the Activity feed's server total once its tab has loaded (per-defect
 *  state — the selection watcher resets it) */
const activityTotal = ref<number | null>(null)

// --- the view-level feeds: links (the typed registry + rows), timeline
//     (runs badge + Overview), trackers — declared BEFORE the selection
//     watcher (it writes them immediately) ------------------------------

const links = ref<DefectLinkView[]>([])
const linkTypes = ref<LinkTypeView[]>([])
const timeline = ref<DefectTimelineTick[]>([])
const timelineLoading = ref(false)
/** the timeline ANSWERED for the open defect with no run (openspec
 *  simplify-defects-list, R7): a failed read and a read that has not
 *  answered once are not an empty one, and a later read of the same
 *  defect keeps this until it answers */
const timelineNone = ref(false)
const trackerNames = ref<string[]>([])

watch(
  () => props.defectId,
  async (id) => {
    activityTotal.value = null
    links.value = []
    linkTypes.value = []
    timeline.value = []
    timelineNone.value = false
    detailError.value = null
    if (!id) {
      detail.value = null
      return
    }
    await loadDetail(id)
    if (!detail.value) return // the error surface owns the pane
    void loadLinks(id, dseq)
    void loadTimeline(id, dseq)
  },
  { immediate: true },
)

/** the ONE detail fetch + its retry (the error surface's Retry verb) */
async function loadDetail(id: string) {
  const mySeq = ++dseq
  detailError.value = null
  detailLoading.value = true
  detail.value = null
  try {
    const res = await fetchDetail(id)
    if (mySeq !== dseq) return
    // normalize at the seam (fix-case-view review round): a payload
    // missing its core (.defect) is NOT a detail — assigning it crashed
    // every downstream read as an unhandled rejection; read it as
    // "nothing loaded" (the error/empty surface owns the pane)
    detail.value = res?.defect ? res : null
  } catch (err) {
    if (mySeq === dseq) detailError.value = err
  } finally {
    if (mySeq === dseq) detailLoading.value = false
  }
}

async function fetchDetail(id: string) {
  const res = await api<{
    data: {
      defect: SignatureDefect
      links: DefectLink[]
      occurrences: DefectOccurrence[]
      mutes?: Mute[]
      resolutionPolicy?: EffectiveResolution
      rootCauseGroup?: RootCauseGroupView | null
    }
  }>(`/api/v1/projects/${props.project}/defects/${id}`)
  return { ...res.data, mutes: res.data.mutes ?? [] }
}

/** the root-cause fast merge (fingerprint-scope addendum 2, MOVED from
 *  the retiring DefectDetail): every listed root-cause twin merges into
 *  THIS defect through the ATOMIC endpoint, sequentially — each merge
 *  carries its occurrences (or re-enters triage with the honest
 *  non-broadened reason), and the broadened pattern keeps them
 *  attached going forward. The survivor is the defect you are looking
 *  at (the context IS the pick). */
const fastMerging = ref(false)

async function fastMergeIntoCurrent(memberIds: string[]) {
  if (!detail.value || !memberIds.length || fastMerging.value) return
  const target = detail.value.defect
  fastMerging.value = true
  let merged = 0
  let notBroadened = 0
  const failedTitles: string[] = []
  for (const id of memberIds) {
    try {
      const res = await api<{ data: { broadened?: boolean } }>(
        `/api/v1/projects/${props.project}/defects/${id}/merge`,
        { method: 'POST', body: { into: target.id, note: `root-cause fast merge into ${target.id}` } },
      )
      merged++
      if (!res.data.broadened) notBroadened++
    } catch (err) {
      // honest per twin: NAME the one that failed and why (guidance
      // rides along — errorText, never a bare message)
      const t = detail.value?.rootCauseGroup?.defects.find((d) => d.id === id)?.title ?? shortId('defect', id)
      const { message, guidance } = errorText(err)
      failedTitles.push(`"${t}" (${guidance ? `${message} ${guidance}` : message})`)
    }
  }
  fastMerging.value = false
  const tail = failedTitles.length ? ` Not merged: ${failedTitles.join('; ')}.` : ''
  if (!merged) {
    toast.error(`Nothing merged into "${target.title}".${tail}`)
  } else if (notBroadened) {
    toast.info(
      `Merged ${merged} defect${merged === 1 ? '' : 's'} into "${target.title}": occurrences carried. ${notBroadened} re-entered triage (no single pattern covers both shapes honestly).${tail}`,
    )
  } else {
    toast.success(
      `Merged ${merged} defect${merged === 1 ? '' : 's'} into "${target.title}": occurrences carried, the pattern keeps them attached.${tail}`,
    )
  }
  await reloadDetail()
}

/** pattern ops (editor save/clear, merge) and title/policy writes swap
 *  the defect in place: refetch the detail + tell the shell to reload */
async function reloadDetail() {
  const id = props.defectId
  if (!id) return
  const mySeq = ++dseq
  try {
    const res = await fetchDetail(id)
    if (mySeq !== dseq) return
    detail.value = res
  } catch {
    /* keep the previous detail; the toasts already said what happened */
  }
  void loadLinks(id, mySeq)
  void loadTimeline(id, mySeq)
  emit('changed')
}

// --- the view-level feed loaders ----------------------------------------------

async function loadLinks(id: string, seq: number) {
  try {
    // ONE fetch serves the tab, the rail line and the badge: the rows
    // plus the registry (grouping order, icons, has_state).
    const res = await api<{ data: { links: DefectLinkView[]; types: LinkTypeView[] } }>(
      `/api/v1/projects/${props.project}/defects/${id}/extlinks`,
    )
    if (seq === dseq) {
      links.value = res.data.links ?? []
      linkTypes.value = res.data.types ?? []
    }
  } catch {
    if (seq === dseq) {
      links.value = []
      linkTypes.value = []
    }
  }
}

async function loadTimeline(id: string, seq: number) {
  timelineLoading.value = true
  try {
    const res = await api<{ data: DefectTimelineTick[] }>(
      `/api/v1/projects/${props.project}/defects/${id}/timeline`,
      { params: { runs: 30 } },
    )
    if (seq === dseq) {
      timeline.value = res.data ?? []
      timelineNone.value = !timeline.value.length
    }
  } catch {
    if (seq === dseq) {
      timeline.value = []
      timelineNone.value = false
    }
  } finally {
    if (seq === dseq) timelineLoading.value = false
  }
}

/** the Create-issue picker's feed: the project's ENABLED trackers (the
 *  create endpoint stays authoritative — a tokenless definition 409s
 *  and its guidance surfaces in the strip slot) */
watch(
  () => [props.project, kind.value] as const,
  ([p, k]) => {
    trackerNames.value = []
    if (!p || k !== 'defect') return
    void (async () => {
      try {
        const res = await api<{
          data: { trackers?: { name?: string; enabled?: boolean }[] }
        }>(`/api/v1/projects/${p}/trackers`)
        trackerNames.value = (res.data.trackers ?? [])
          .filter((t) => t.enabled !== false && !!t.name)
          .map((t) => t.name!)
      } catch {
        trackerNames.value = []
      }
    })()
  },
  { immediate: true },
)

/** the occurrence runs inside the loaded timeline window: the runs
 *  whose dot is a HIT — the rows the Test runs tab lists first and the
 *  number its badge counts (FX-2/M3; agrees with the dots and the
 *  Overview head by construction; one timeline feed serves the dots,
 *  the facts line and the Overview strip) */
const occurrenceRuns = computed(() => timeline.value.filter((t) => t.occurrences > 0).length)

// --- the aria-live region (§3.4, X5): a fired state change is announced
//     in words, with the Undo window for T1 holds

const liveMsg = ref('')

function announce(to: string, from: string) {
  liveMsg.value = announcementFor(
    to,
    actionTier(from, to),
    from,
    detail.value?.resolutionPolicy?.policy ?? null,
  )
}

// --- the merge-source invalid detection (advisor round 3): a merge
//     retires the source with a triage row noting "merged into <id>";
//     the header then shows Merged into + link instead of a reopen

const mergedInto = ref<{ id: string; title: string } | null>(null)
const MERGED_INTO_RE = /\bmerged?\s+into\s+([A-Za-z0-9_-]{2,})/

watch(
  // fix-case-view review round: the optional chain stopped one link
  // short — a detail payload without .defect threw an unhandled
  // rejection from this getter (the suite exits 1 on it)
  () => [props.defectId, detail.value?.defect?.state] as const,
  ([id, state]) => {
    mergedInto.value = null
    if (!id || state !== 'invalid') return
    const seq = dseq
    void (async () => {
      try {
        const res = await api<{ data: DefectActivityEntry[] }>(
          `/api/v1/projects/${props.project}/defects/${id}/activity`,
          { params: { limit: 8 } },
        )
        const target = (res.data ?? [])
          .map((r) => r.note.match(MERGED_INTO_RE)?.[1])
          .find(Boolean)
        if (!target || seq !== dseq) return
        const t = await api<{ data: { defect: { title: string } } }>(
          `/api/v1/projects/${props.project}/defects/${target}`,
        )
        if (seq !== dseq) return
        mergedInto.value = { id: target, title: t.data.defect.title }
      } catch {
        /* a plain hand close: the Restore-style presentation stands */
      }
    })()
  },
  { immediate: true },
)

// ── THE LIVE LAYER (S4, DESIGN §8.5 row 3): the OPEN DEFECT ────────
//
// A defect.updated / defect.state_changed frame for the open subject
// true-ups the detail through useLiveEntity: with NO unsaved state the
// update lands in place (the status capsule crossfades — the header's
// glyph keys on updateSeq) and the quiet "Updated just now" line
// dwells 6s; while a strip/ask/composer is ARMED the update NEVER
// overwrites — the inline conflict banner asks (Reload · Keep
// editing), RefreshStaleNote's conflict variant.
const liveStore = useLiveStore()
const liveEnt = useLiveEntity({
  // the armed surfaces whose copy states a consequence over the data
  // a reload would swap — never silently discarded (§8.5)
  dirty: () =>
    compareOpen.value ||
    composerOpen.value ||
    muteOpen.value ||
    dismissAsk.value ||
    !!strip.value ||
    !!qStrip.value,
})

async function liveTrueUp() {
  const id = props.defectId
  if (!id) return
  try {
    const res = await fetchDetail(id)
    if (id !== props.defectId) return // the subject moved on
    liveEnt.apply(() => {
      detail.value = res
    })
  } catch {
    /* a failed true-up retries on the next frame (or onResume) */
  }
}

let liveUnsub: (() => void) | null = null
onMounted(() => {
  liveUnsub = liveStore.subscribe({
    topics: [`project.${props.project}`],
    onEvent: (ev: { event: string; data: Record<string, unknown> }) => {
      if (ev.event !== 'defect.updated' && ev.event !== 'defect.state_changed') return
      const id = typeof ev.data.defectId === 'string' ? ev.data.defectId : ''
      if (!id || id !== props.defectId) return
      void liveTrueUp()
    },
    onResume: () => void liveTrueUp(),
  })
})
onBeforeUnmount(() => liveUnsub?.())

// --- the side subjects' one-fetch facts (candidate / driver titles) ---------------

const candidateTitle = ref('')
const driverTitle = ref('')

watch(
  [kind, () => props.suggestion?.defectId, () => props.mute?.defectId],
  ([k, sid, mid]) => {
    const id = k === 'suggestion' ? (sid as string | undefined) : k === 'mute' ? (mid as string | undefined) : ''
    candidateTitle.value = ''
    driverTitle.value = ''
    if (!id) return
    void (async () => {
      try {
        const res = await api<{ data: { defect: { title: string } } }>(
          `/api/v1/projects/${props.project}/defects/${id}`,
        )
        if (k === 'suggestion') candidateTitle.value = res.data.defect.title
        else driverTitle.value = res.data.defect.title
      } catch {
        /* the id prefix stands in */
      }
    })()
  },
  { immediate: true },
)

// --- the merge target picker feed off the same rows -------------------------------

const mergeCandidates = computed(() =>
  props.rows.filter(
    (d) => d.id !== detail.value?.defect.id && ['new', 'known', 'fixed'].includes(d.state),
  ),
)

// --- the TAB SET (F3): ids identical across kinds, persisted across kinds ----------

type Tab = 'overview' | 'testruns' | 'testcases' | 'links' | 'signature' | 'activity'
/** R11: an icon per tab, exactly the report's tab strip (the closest
 *  existing icons, never hand-rolled — the icon law). ENTITY tabs read
 *  ENTITY_GLYPH through TorIcon (fix-defect-icon-system §2b.2): Test
 *  runs and Test cases wear the SAME glyphs the main menu and every
 *  other surface draw — the stopwatch is a TIME concept (History, Set
 *  up, duration, slow), never an entity. */
const TABS: readonly { key: Tab; label: string; icon?: string }[] = [
  { key: 'overview', label: 'Overview', icon: 'home' },
  { key: 'testruns', label: 'Test runs', icon: ENTITY_GLYPH.testruns },
  { key: 'testcases', label: 'Test cases', icon: ENTITY_GLYPH.testcases },
  { key: 'links', label: 'Links', icon: 'link' },
  { key: 'signature', label: 'Signature', icon: 'key' },
  { key: 'activity', label: 'Activity', icon: 'list' },
]

/** the PREFERENCE outlives kinds (the v2 law): the subject that lacks
 *  the preferred tab falls back to Overview and the preference waits */
const preferredTab = ref<Tab>(migrateDetailTab(route.query.tab))
const activeTab = computed<Tab>(() =>
  tabAvailable(preferredTab.value) ? preferredTab.value : 'overview',
)

function setTab(t: Tab) {
  if (preferredTab.value === t) return
  preferredTab.value = t
  // §7.4's contract (the S4 fix round's ride-along): every query
  // writer goes through withFlags — the session flags survive the
  // tab step (the hand-built copy kept them, but duplicated the
  // writer law)
  void router.replace({ query: withFlags(route, { tab: t !== 'overview' ? t : undefined }) })
}

/** deep links / Back-Forward drive the tab back from the URL: a
 *  MISSING (or unknown) key means Overview — v1 names migrate */
watch(
  () => route.query.tab,
  (raw) => {
    preferredTab.value = migrateDetailTab(raw)
  },
)

/** a handed-over prefill means the editor: make its tab visible */
watch(
  () => props.patternPrefill,
  (p) => {
    if (p && kind.value === 'defect') setTab('signature')
  },
)

const runsCountOf = computed(() => detail.value?.defect?.occurrences ?? 0)
const casesCount = computed(() => detail.value?.links?.length ?? 0)

function tabCount(key: Tab): number {
  switch (key) {
    case 'testruns':
      // FX-2 (the sweep's M3, the Counter law): the badge counts the
      // rows the tab LISTS, occurrence runs, not every run that
      // touched the defect's cases (the 11-runs feed behind the old
      // badge). Source: the timeline's hit ticks, the same feed the
      // dots and the Overview head read, so every surface agrees; the
      // count is honest for the loaded 30-run window (the keyset feed
      // can hold older runs beyond it)
      return kind.value === 'defect' ? occurrenceRuns.value : 0
    case 'testcases':
      if (kind.value === 'defect') return casesCount.value
      if (kind.value === 'suggestion') return 1
      return 0
    case 'links':
      // the count law (add-defect-typed-links): badges count OPEN
      // issue-type links only — closed and non-issue rows never inflate it
      return kind.value === 'defect' ? openIssueCount(links.value) : 0
    case 'activity':
      return kind.value === 'defect' ? (activityTotal.value ?? 0) : 0
    default:
      return 0
  }
}

/** the per-kind availability law (§4): disabled tabs carry a reason */
function tabReason(key: Tab): string {
  if (kind.value === 'defect') {
    if (key === 'testruns' && runsCountOf.value === 0) return 'No retained occurrences.'
    if (key === 'testcases' && casesCount.value === 0) return 'No linked test cases.'
    return ''
  }
  if (kind.value === 'suggestion') {
    if (key === 'links') return 'Links attach to defects. Confirm first.'
    return ''
  }
  // mute
  if (key === 'testcases') return "The test case is this mute's subject."
  if (key === 'links')
    return driverTitle.value
      ? `Links attach to defects. See "${driverTitle.value}".`
      : 'Links attach to defects.'
  if (key === 'signature') return 'A mute carries no signature: it suppresses a case, not a failure shape.'
  return ''
}

function tabAvailable(key: Tab): boolean {
  // Q8 ruling: Activity is NEVER disabled — every kind shows the tab
  if (key === 'activity') return true
  if (key === 'links') return kind.value === 'defect'
  if (key === 'signature') return kind.value !== 'mute'
  if (key === 'testcases') {
    if (kind.value === 'defect') return casesCount.value > 0
    return kind.value === 'suggestion'
  }
  if (key === 'testruns') {
    if (kind.value === 'defect') return runsCountOf.value > 0
    return true
  }
  return true
}

const disabledTabs = computed(() =>
  TABS.map((t) => ({ ...t, disabled: !tabAvailable(t.key), reason: tabReason(t.key) })),
)

/** the tablist element: arrow-key roving focuses through it */
const tabsEl = ref<HTMLElement | null>(null)

/** the tab strip's overflow affordance (the sweep's C3): the shared
 *  chrome already scrolls the strip horizontally with its bar hidden;
 *  the FADE MASKS are the affordance that says more sits past an edge —
 *  data-scroll lights the overflowing side(s), 'none' when all six
 *  tabs fit. ONE implementation (fix-one-shell M5): the composable
 *  the report's pane tabs share — scroll + resize re-reads, listeners
 *  ride the ref (the strip mounts after the loading branch) */
const tabsScroll = useScrollFades(tabsEl)

/** THE TABS LAW on a phone (openspec unify-defects-runs-anatomy, Q4 /
 *  M12): below 1024 the tabs beyond the measured strip width collapse
 *  into ONE More menu (useTabOverflow measures; DashboardTabs'
 *  recomputeOverflow is the precedent). The strip renders the tabs that
 *  fit, in TABS order; the menu holds the rest, each item its tab's
 *  label and count; the trigger reads the active tab's label while the
 *  active tab is among them. From 1024 every tab renders and the strip
 *  keeps its scroll and fade */
const { wide: wideTier } = useViewport()
const tabsRowEl = ref<HTMLElement | null>(null)
const { visibleCount: tabsFit } = useTabOverflow(tabsRowEl, {
  enabled: computed(() => !wideTier.value),
  signature: () =>
    disabledTabs.value.map((t) => `${t.key}:${t.disabled ? 0 : 1}:${tabCount(t.key)}`).join('|'),
})
const stripTabs = computed(() => disabledTabs.value.slice(0, tabsFit.value))
const moreTabs = computed(() => disabledTabs.value.slice(tabsFit.value))
/** the active tab sits in the More menu: its trigger reads that label */
const activeInMore = computed(() => moreTabs.value.find((t) => t.key === activeTab.value) ?? null)
/** the strip's one tab stop: the active tab, or (the active one in the
 *  menu) the first enabled tab of the strip */
const stripStop = computed(() =>
  activeInMore.value ? (stripTabs.value.find((t) => !t.disabled)?.key ?? null) : activeTab.value,
)
const tabsMoreOpen = ref(false)
const tabsMoreItemEls = ref<HTMLButtonElement[]>([])
watch(tabsMoreOpen, (on) => {
  if (!on) return
  void nextTick(() => {
    const items = tabsMoreItemEls.value.filter((b) => b && !b.disabled)
    const checked = items.find((b) => b.getAttribute('aria-checked') === 'true')
    ;(checked ?? items[0])?.focus({ preventScroll: true })
  })
})
function pickMoreTab(t: Tab) {
  tabsMoreOpen.value = false
  setTab(t)
}
/** arrows rove the menu's items (Esc and the outside close are the
 *  popover engine's) */
function onTabsMoreKey(e: KeyboardEvent) {
  if (e.key !== 'ArrowDown' && e.key !== 'ArrowUp') return
  const list = tabsMoreItemEls.value.filter((b) => b && !b.disabled)
  if (!list.length) return
  e.preventDefault()
  e.stopPropagation()
  const i = list.findIndex((b) => b === document.activeElement)
  const step = e.key === 'ArrowDown' ? 1 : -1
  list[i < 0 ? 0 : (i + step + list.length) % list.length]?.focus()
}

function onTablistKeydown(e: KeyboardEvent) {
  if (!['ArrowLeft', 'ArrowRight', 'Home', 'End'].includes(e.key)) return
  // the strip's arrows rove the strip's own tabs (the menu's are the
  // menu's): with the active tab in the menu, the roving starts at the
  // strip's tab stop
  const next = radioKeyNav(
    e.key,
    stripTabs.value.map((t) => ({ value: t.key, disabled: t.disabled })),
    stripStop.value ?? activeTab.value,
  )
  if (!next) return
  e.preventDefault()
  setTab(next as Tab)
  void nextTick().then(() => {
    tabsEl.value
      ?.querySelector<HTMLButtonElement>(`[data-testid="detail-tab-${next}"]`)
      ?.focus()
  })
}

/* a tab the subject cannot show falls back to Overview (computed). The
 * URL is NOT rewritten: ?tab= is the PREFERENCE that outlives kinds, and
 * stripping it would make the route watcher above forget it */

// --- the strip slot (§2): ONE slot, one strip at a time ---------------------------

/** which T2 strip is armed for defects ('' = none) */
const strip = ref<'' | 'verify' | 'reopen' | 'invalid'>('')
/** the §1.3 #17 mute strip */
const muteOpen = ref(false)
/** the issue-create guidance line (a 409 from the tracker plane) */
const issueNotice = ref('')
/** opens MergeDefects from the header overflow (its openHint prop) */
const mergeHint = ref(0)
/** opens the PatternEditor from the `e` key */
const editorHint = ref(0)
/** opens the inline rename from the `r` key */
const renameHint = ref(0)
const busy = ref(false)
/** the composer dialog (Copy issue text…) */
const composerOpen = ref(false)
/** the compare target picker (V3-D): Shift+C arms it in the strip slot;
 *  the landings are LINKS into the composed compare surfaces */
const compareOpen = ref(false)

/** the picker is subject-bound: a selection or kind switch disarms it
 *  (stale run picks would answer the WRONG defect's compare) */
watch(subjectKey, () => {
  compareOpen.value = false
})

/** the suggestion strips (QueueDetail's tier logic, verbatim) */
const qStrip = ref<'' | 'confirm' | 'merge' | 'dismiss'>('')
const note = ref('')

const queueMerge = computed(() => {
  const s = props.suggestion
  return !!s && s.kind === 'fingerprint' && s.confidence === 'medium' && !!s.defectId
})
const confirmAsNew = computed(() => {
  const s = props.suggestion
  return !!s && s.kind === 'fingerprint' && s.confidence !== 'medium' && !s.defectId
})
const confirmNeedsStrip = computed(
  () => confirmAsNew.value && (props.suggestion?.occurrences ?? 0) > 1,
)

function onConfirmClick() {
  const s = props.suggestion
  if (!s) return
  if (queueMerge.value) {
    qStrip.value = 'merge'
    note.value = ''
    return
  }
  if (confirmNeedsStrip.value) {
    qStrip.value = 'confirm'
    note.value = ''
    return
  }
  emit('confirm', s)
}

/** the dismiss ask (fix-suggestion-lifecycle S3, replacing the old
 *  one-shot strip): the ask states the consequence, asks the scope
 *  (this-run where a run context exists, else future-only) and POSTs
 *  itself — the host refetches on `dismissed`. */
const dismissAsk = ref(false)
function onDismissClick() {
  dismissAsk.value = true
}
function onDismissAskDone() {
  dismissAsk.value = false
  emit('dismissed')
}

function confirmQStrip() {
  const s = props.suggestion
  if (!s) return
  qStrip.value = ''
  emit('confirm', s)
}

/** §1.3 #1: the occurrences count (the across-cases clause needs a
 *  per-suggestion case count the payload does not carry: dropped,
 *  never invented) */
const confirmStripLines = computed(() => {
  const s = props.suggestion
  if (!s) return []
  return [
    `Create defect "${s.sampleMessage?.split('\n')[0]?.slice(0, 60) || shortId('suggestion', s.id)}" from this failure shape.`,
    `• ${s.occurrences} failure${s.occurrences === 1 ? '' : 's'} attach now.`,
    '• Future failures with the same signature attach automatically and skip triage.',
  ]
})

// --- the confirm-carried pattern (add-confirm-with-pattern): the draft
//     editor's answer for THIS suggestion — the strip states what rides,
//     refuses an edit that cannot, and links to the editor -------------

const confirmDraft = computed(() =>
  props.confirmDraft && props.confirmDraft.suggestionId === props.suggestion?.id ? props.confirmDraft : null,
)
const confirmCarriesPattern = computed(() => !!confirmDraft.value?.pattern && !confirmDraft.value.invalid)
const confirmDraftInvalid = computed(() => !!confirmDraft.value?.invalid)

/** §1.3 #2: the old callout's promise, as the strip */
const mergeStripLines = computed(() => {
  const s = props.suggestion
  if (!s) return []
  return [
    `Attach this failure to "${candidateTitle.value || shortId('defect', s.defectId!)}" and link case ${shortId('case', s.caseId || '')}.`,
    "• The defect's pattern does not change: the next failure of this shape arrives as a suggestion again.",
    '• To make this permanent, broaden the pattern on the defect.',
  ]
})

/** a suggestion switch resets the armed strips; a row-verb arm
 *  presents the consequence path for the subject (U2); the ARM is
 *  watched too, so the verb on an ALREADY-OPEN row still arms */
watch(
  () => [props.suggestion?.id, props.arm] as const,
  ([, arm]) => {
    qStrip.value = ''
    note.value = ''
    dismissAsk.value = false
    if (arm === 'confirm' && props.suggestion) onConfirmClick()
  },
  { immediate: true },
)

/** the editor and the merge picker live on the Signature tab: mount it
 *  FIRST, bump the child's hint AFTER (a hint set while unmounted
 *  never fires the child's watch) */
function openPatternSurface(which: 'editor' | 'merge') {
  setTab('signature')
  void nextTick().then(() => {
    if (which === 'editor') editorHint.value++
    else mergeHint.value++
  })
}

const queueOpenSuggestions = computed(
  () => props.openSuggestions?.filter((s) => s.kind === 'fingerprint' && s.state === 'open') ?? [],
)

const defect = computed(() => detail.value?.defect ?? null)
const muteCount = computed(() => detail.value?.mutes.length ?? 0)
/** "its mutes" at 0, "its 2 mutes" otherwise (the design copy's <m>) */
const mutePhrase = computed(() =>
  muteCount.value === 0 ? 'its mutes' : `its ${muteCount.value} mute${muteCount.value === 1 ? '' : 's'}`,
)

/** the verification policy in one sentence (the fix pre-hint, §1.3 #5) */
const policySummary = computed(() => {
  const eff = detail.value?.resolutionPolicy
  if (!eff) return null
  const p = eff.policy
  if (p.mode === 'occurrence') return `after ${p.n ?? 3} green runs (${eff.source} policy)`
  if (p.mode === 'quietWindow')
    return `within ${p.withinDays ?? '?'} days without a failure (${eff.source} policy)`
  return `manual only (${eff.source} policy)`
})

// --- the workflow layer (§1.3, S2) — unchanged tiers, same intents -----------------

/** a T1 transition: optimistic state, 6 s hold, true Undo (§1.2 — a
 *  reverse call would pin verifyExempt and not restore lifted mutes) */
function deferTransition(to: string) {
  const d = defect.value
  if (!d) return
  const from = d.state
  const title = d.title
  const mutes = muteCount.value
  deferred.defer({
    key: `transition-${d.id}-${to}-${Date.now()}`,
    request: {
      method: 'POST',
      path: `/api/v1/projects/${props.project}/defects/${d.id}/transition`,
      body: { to },
    },
    apply: () => {
      d.state = to
    },
    revert: () => {
      d.state = from
    },
    toast: transitionToast(to, title, mutes),
    onDone: () => void reloadDetail(),
  })
  announce(to, from)
}

/** the §1.3 toast copy per target state (the V3 words: closed as
 *  fixed / closed as not a defect; the wire words never render) */
function transitionToast(to: string, title: string, mutes: number): string {
  const q = (s: string) => `"${s}"`
  switch (to) {
    case 'known':
      // the linked-cases-muted clause needs AutoMuteKnown, which the
      // client cannot read; the design drops the clause then
      return `${q(title)} acknowledged.`
    case 'fixed':
      return `${q(title)} marked fixed.${mutes ? ` ${mutes} mute${mutes === 1 ? '' : 's'} lifted.` : ''}`
    case 'verified':
      return `${q(title)} closed as fixed.${mutes ? ` ${mutes} mute${mutes === 1 ? '' : 's'} lifted.` : ''}`
    case 'invalid':
      return `${q(title)} closed as not a defect.${mutes ? ` ${mutes} mute${mutes === 1 ? '' : 's'} lifted.` : ''}`
    case 'new':
      return `${q(title)} reopened as new.`
    default:
      return `${q(title)} state changed to ${to}.`
  }
}

/** a T2 confirmation: the strip said its consequence; send now (no undo) */
async function confirmStrip(to: string) {
  const d = defect.value
  if (!d || busy.value) return
  busy.value = true
  try {
    await api(`/api/v1/projects/${props.project}/defects/${d.id}/transition`, {
      method: 'POST',
      body: { to },
    })
    const from = d.state
    toast.success(transitionToast(to, d.title, muteCount.value).replace(/\.$/, ''))
    announce(to, from)
    strip.value = ''
    await reloadDetail()
  } catch (err) {
    toast.error(failText(transitionToast(to, d.title, muteCount.value).replace(/\.$/, ''), err))
  } finally {
    busy.value = false
  }
}

/** the action bar's single entry point: the tier decides T1 (deferred
 *  + Undo) or T2 (the armed strip) */
function onIntent(to: string) {
  const d = defect.value
  if (!d || to === d.state) return
  if (actionTier(d.state, to) === 't1') {
    deferTransition(to)
    return
  }
  strip.value = to === 'invalid' ? 'invalid' : to === 'verified' ? 'verify' : 'reopen'
}

/** link/unlink (§1.3 #11/#12): T1 both — the 6 s hold, never a reverse
 *  call (re-linking would re-create the mute with a fresh row) */
function linkCase(caseId: string, name: string) {
  const d = defect.value
  if (!d) return
  const links = detail.value?.links ?? []
  const already = links.some((l) => l.caseId === caseId)
  if (already) return
  deferred.defer({
    key: `link-${d.id}-${caseId}-${Date.now()}`,
    request: {
      method: 'POST',
      path: `/api/v1/projects/${props.project}/defects/${d.id}/links`,
      body: { caseIds: [caseId] },
    },
    apply: () => {
      detail.value?.links.push({ caseId, fullName: name, createdAt: Date.now() })
      if (detail.value) detail.value.defect = { ...detail.value.defect, caseCount: (detail.value.defect.caseCount ?? 0) + 1 }
    },
    revert: () => {
      if (!detail.value) return
      detail.value.links = detail.value.links.filter((l) => l.caseId !== caseId)
      detail.value.defect = { ...detail.value.defect, caseCount: Math.max(0, (detail.value.defect.caseCount ?? 1) - 1) }
    },
    toast: `Case ${name} linked.`,
    onDone: () => void reloadDetail(),
  })
}

function unlinkCase(link: DefectLink) {
  const d = defect.value
  if (!d) return
  const name = link.fullName || link.name || shortId('case', link.caseId)
  const links = detail.value?.links ?? []
  const idx = links.findIndex((l) => l.caseId === link.caseId)
  if (idx < 0) return
  const removed = links[idx]
  deferred.defer({
    key: `unlink-${d.id}-${link.caseId}-${Date.now()}`,
    request: {
      method: 'DELETE',
      path: `/api/v1/projects/${props.project}/defects/${d.id}/links/${link.caseId}`,
    },
    apply: () => {
      if (!detail.value) return
      detail.value.links.splice(idx, 1)
      detail.value.defect = { ...detail.value.defect, caseCount: Math.max(0, (detail.value.defect.caseCount ?? 1) - 1) }
    },
    revert: () => {
      detail.value?.links.splice(idx, 0, removed)
      if (detail.value)
        detail.value.defect = { ...detail.value.defect, caseCount: (detail.value.defect.caseCount ?? 0) + 1 }
    },
    toast: `Case ${name} unlinked. Its defect mute lifts.`,
    onDone: () => void reloadDetail(),
  })
}

async function copyLink() {
  // TorCopyButton's engine (S1's layer-aware fallback), no toast for
  // copy ever (§5.2): the polite #tor-live region says "Copied"
  const ok = await copyText(window.location.href)
  if (!ok) toast.info('Copy is unavailable in this context.')
}

// --- the issues actions (F5) -------------------------------------------------------

/** Remove: T1, the 6 s hold, true Undo */
function removeLink(i: DefectLinkView) {
  if (!defect.value) return
  const id = defect.value.id
  const idx = links.value.findIndex((x) => x.id === i.id)
  if (idx < 0) return
  const removed = links.value[idx]!
  const label = removed.ref || removed.title || removed.url
  deferred.defer({
    key: `link-${id}-${removed.id}-${Date.now()}`,
    request: {
      method: 'DELETE',
      path: `/api/v1/projects/${props.project}/defects/${id}/extlinks/${encodeURIComponent(removed.id)}`,
    },
    apply: () => {
      links.value.splice(idx, 1)
    },
    revert: () => {
      links.value.splice(idx, 0, removed)
    },
    toast: `Link ${label} removed.`,
    onDone: () => void loadLinks(id, dseq),
  })
}

const creatingIssue = ref(false)

async function createIssue(tracker: string) {
  const id = defect.value?.id
  if (!id || creatingIssue.value) return
  creatingIssue.value = true
  issueNotice.value = ''
  try {
    const res = await api<{ data: { key?: string; tracker?: string } }>(
      `/api/v1/projects/${props.project}/defects/${id}/issues/create`,
      { method: 'POST', body: { tracker } },
    )
    toast.success(`Issue ${res.data.key ? `${res.data.key} ` : ''}filed in ${tracker}.`)
    await loadLinks(id, dseq)
    emit('changed')
  } catch (err) {
    issueNotice.value = (() => {
      const { message, guidance } = errorText(err)
      return guidance ? `${message} ${guidance}` : message || `Creating in ${tracker} failed.`
    })()
  } finally {
    creatingIssue.value = false
  }
}

// --- the §2.5 detail-context keys (a/f/v/i/m/e/r/s), answered THROUGH
//     the shell's ONE keymap (keymap.ts): the view exposes detailKey
//     and owns NO window listener of its own. Only the machine's
//     allowed moves answer (the 409 law). `s` opens Signature; `e`
//     opens Signature with the editor focused; `r` the inline rename.

const KEY_INTENTS: Record<string, string> = {
  a: 'known',
  f: 'fixed',
  v: 'verified',
  i: 'invalid',
}

/** the shell's dispatcher calls this for the detail-context letters;
 *  true = the key was the map's to consume (even when the machine
 *  guard blocks the move, the press never leaks to the browser) */
function detailKey(e: KeyboardEvent): boolean {
  if (kind.value === 'suggestion') {
    // the suggestion's own detail-context letters: `s` the Signature
    // tab, `e` the DRAFT pattern editor (add-confirm-with-pattern —
    // the same surface the defect carries, adapted to the draft)
    if (e.key === 'e') {
      openPatternSurface('editor')
      return true
    }
    if (e.key === 's') {
      setTab('signature')
      return true
    }
    return false
  }
  if (kind.value !== 'defect' || !defect.value) return false
  const d = defect.value
  const to = KEY_INTENTS[e.key]
  if (to) {
    // verified/invalid are manual overrides allowed from every state;
    // every other letter answers only transitionAllowed moves
    if (to !== d.state && transitionAllowed(d.state, to)) onIntent(to)
    return true
  }
  switch (e.key) {
    case 'm':
      openPatternSurface('merge')
      return true
    case 'e':
      openPatternSurface('editor')
      return true
    case 's':
      setTab('signature')
      return true
    case 'r':
      renameHint.value++
      return true
    case 'C':
      // Shift+C opens the compare target picker (X11; V3-D): the
      // defect's runs, latest two by default, the last-10 dots as
      // quick picks; every landing is a link, never an embedded pane
      if (kind.value === 'defect' && defect.value) compareOpen.value = true
      return true
  }
  return false
}

/** the registry's letter-binding GATE (S4's F-RE-RULING): does the
 *  open subject answer THIS detail letter right now? Mirrors
 *  detailKey's own acceptance, cheaply — `f` with no defect open
 *  stays the GLOBAL zen key instead of a consumed no-op. A LOADING
 *  defect owns its letters too (the fix round's ride-along: the
 *  press consumes without acting instead of leaking to the zen
 *  toggle mid-load — at HEAD it did nothing) */
function detailAccepts(key: string): boolean {
  if (kind.value === 'suggestion') return key === 'e' || key === 's'
  if (kind.value !== 'defect') return false
  return key in KEY_INTENTS || ['m', 'e', 's', 'r', 'C'].includes(key)
}

// --- the Esc ladder's first rung (F2): the view closes its own open
//     things before the shell acts; true = consumed ---------------------

function escClose(): boolean {
  // the compare target picker (V3-D)
  if (compareOpen.value) {
    compareOpen.value = false
    return true
  }
  // the composer dialog owns its own Esc (document-capture) — reported
  // closed here so the shell never falls through under it
  if (composerOpen.value) {
    composerOpen.value = false
    return true
  }
  // an armed strip (any kind)
  if (qStrip.value) {
    qStrip.value = ''
    return true
  }
  if (strip.value) {
    strip.value = ''
    return true
  }
  if (muteOpen.value) {
    muteOpen.value = false
    return true
  }
  if (issueNotice.value) {
    issueNotice.value = ''
    return true
  }
  // a ConsequenceStrip mounted by a TAB (the signature surface's
  // merge, the pattern editor's save/clear confirms): cancel it — its
  // open state lives in the child, the cancel verb is the one honest
  // handle (the strip's own Esc still wins when focus sits inside it)
  const cancel = rootEl.value?.querySelector<HTMLButtonElement>('[data-strip-cancel]')
  if (cancel) {
    cancel.click()
    return true
  }
  // an open disclosure menu (Change state / Create issue / more)
  const open = rootEl.value?.querySelectorAll<HTMLDetailsElement>('details[open]')
  if (open?.length) {
    open.forEach((d) => (d.open = false))
    return true
  }
  return false
}

/** the overlay guard's view half (the escClose contract's twin): any
 *  armed strip, the composer, a notice, an open disclosure menu, or a
 *  ConsequenceStrip a tab mounted — while one is open the shell's
 *  keymap yields (only '?' and Esc stay live) */
function overlayOpen(): boolean {
  if (compareOpen.value) return true
  if (composerOpen.value || muteOpen.value || !!issueNotice.value) return true
  if (strip.value || qStrip.value) return true
  return !!rootEl.value?.querySelector('.cstrip, details[open]')
}

const rootEl = ref<HTMLElement | null>(null)

defineExpose({ escClose, detailKey, detailAccepts, overlayOpen })

/** the standalone URL (the zen writer, S4): defect subjects only —
 *  the registry route is the only home for ?s=/?m=. The chrome-off
 *  spelling is `?zen=1` (§7.4's table); the old `?nav=0&full=1`
 *  links keep working as read-in-place aliases (chromeOf folds them) */
function openStandalone() {
  if (!defect.value) return
  void router.push({
    name: 'defect-detail',
    params: { ...projectParams(props.project), defectId: defect.value.id },
    query: withFlags(route, { zen: flagValue(true), full: flagValue(true) }),
  })
}
</script>

<template>
  <section
    ref="rootEl"
    class="dview"
    :class="{ wide: full }"
    :data-kind="kind"
    data-testid="defect-view"
  >
    <!-- the detail's shape until it is read, and while the list that names
         an address's row is (openspec fix-loading-states, R1 and R6): no
         sentence stands for what was not read -->
    <TorSkeleton
      v-if="detailLoading || (unread && kind === 'defect' && !defectId)"
      shape="detail"
    />
    <!-- the honest load error (ux-overhaul #6, + fix-one-shell C2): a
         failed fetch renders the ONE resource state — a 404 reads
         "Defect not found" with the way back to Defects (never a
         Retry: retrying a missing defect is pointless), anything else
         keeps Retry. Never the "Nothing selected" empty state an
         outage used to disguise itself as -->
    <TorResourceState
      v-else-if="kind === 'defect' && detailError"
      class="dv-detail-error"
      kind="Defect"
      :error="detailError"
      back-label="Back to Defects"
      :back-to="{ name: 'defects', params: projectParams(project) }"
      @retry="() => void loadDetail(defectId)"
    />
    <TorEmptyState
      v-else-if="kind === 'defect' && !detail"
      title="Nothing selected"
      hint="Pick a defect on the left for provenance, affected test runs and test cases."
    />
    <template v-else>
      <!-- the aria-live region (X5): state changes are announced in
           words, never silent to screen readers -->
      <p
        class="sr-live"
        aria-live="polite"
        data-testid="defect-live"
      >
        {{ liveMsg }}
      </p>
      <!-- the right bar (F2 → R9): the report's grammar byte for byte
           (40px bar, bottom rule, xs pager, 30x30 icon buttons, 1x18
           separators) — pager · sep · Full size · Open standalone ·
           Close — built against the report's existing classes; re-point
           to the shared chrome when V3-0 extracts it. In the SHEET the
           bar drops: DetailSheet's header carries Back + the cluster
           (R6) -->
      <div
        v-if="!sheet"
        class="rp-rightbar"
      >
        <span class="rp-right-spacer" />
        <template v-if="kind !== 'defect' || detail">
          <span
            class="rp-pager-pos tor-nums"
            :class="{ 'is-held': pagerHeld }"
            data-testid="defect-pager-pos"
          >{{ pagerText }}</span>
          <button
            type="button"
            class="rp-iconbtn"
            :disabled="pagerIndex <= 0"
            title="Previous row (←)"
            aria-label="Previous row"
            data-testid="defect-prev"
            @click="emit('prev')"
          >
            <TorIcon
              name="chevron-up"
              :size="16"
            />
          </button>
          <button
            type="button"
            class="rp-iconbtn"
            :disabled="pagerIndex < 0 || pagerIndex >= rowCount - 1"
            title="Next row (→)"
            aria-label="Next row"
            data-testid="defect-next"
            @click="emit('next')"
          >
            <TorIcon
              name="chevron-down"
              :size="16"
            />
          </button>
          <span class="rp-right-sep" />
          <button
            type="button"
            class="rp-iconbtn"
            :class="{ on: full }"
            :disabled="standalone"
            title="Full size: the whole content area (Shift+F)"
            aria-label="Full size"
            data-testid="defect-fullsize"
            @click="emit('toggle-full')"
          >
            <TorIcon
              :name="full ? 'exit-fullscreen' : 'fullscreen'"
              :size="14"
            />
          </button>
          <button
            type="button"
            class="rp-iconbtn"
            :disabled="kind !== 'defect' || standalone"
            title="Open standalone (chrome-free, shareable)"
            aria-label="Open standalone"
            data-testid="defect-standalone"
            @click="openStandalone"
          >
            <TorIcon
              name="external"
              :size="14"
            />
          </button>
          <span
            v-if="!standalone"
            class="rp-right-sep"
          />
          <button
            v-if="!standalone"
            type="button"
            class="rp-iconbtn"
            title="Close the detail (Esc)"
            aria-label="Close the detail"
            data-testid="defect-close"
            @click="emit('close')"
          >
            <TorIcon
              name="x"
              :size="14"
            />
          </button>
        </template>
      </div>

      <DefectHeader
        :project="project"
        :sheet="!!sheet"
        :kind="kind"
        :defect="detail?.defect ?? null"
        :suggestion="suggestion ?? null"
        :mute="mute ?? null"
        :candidate-title="candidateTitle"
        :driver-title="driverTitle"
        :mute-count="muteCount"
        :policy-summary="policySummary"
        :resolution-policy="detail?.resolutionPolicy ?? null"
        :timeline="timeline"
        :merged-into="mergedInto"
        :rename-hint="renameHint"
        :tracker-names="trackerNames"
        :compare-open="compareOpen"
        :seq="liveEnt.updateSeq.value"
        @intent="onIntent"
        @mute="muteOpen = true"
        @merge="openPatternSurface('merge')"
        @copy-link="copyLink"
        @close="emit('close')"
        @open-standalone="openStandalone"
        @renamed="() => void reloadDetail()"
        @confirm="onConfirmClick"
        @dismiss="onDismissClick"
        @demute="mute && emit('demute', mute)"
        @create-issue="(t) => createIssue(t)"
        @compose-issues="composerOpen = true"
        @compare-pick="compareOpen = true"
        @open-tab="(t) => setTab(t as Tab)"
        @open-defect="(id) => emit('open-defect', id)"
      />

      <!-- THE LIVE LAYER's two lines (§8.5 row 3): the conflict ask
           (never an overwrite while a strip is armed) and the quiet
           updated line (6s, dismissed by Show changes) -->
      <RefreshStaleNote
        v-if="liveEnt.conflict.value"
        variant="conflict"
        subject="defect"
        @reload="liveEnt.reload"
        @keep-editing="liveEnt.keepEditing"
      />
      <p
        v-if="liveEnt.updatedJustNow.value"
        class="dv-updated tor-nums"
        data-testid="defect-updated-line"
      >
        Updated just now.
        <button
          type="button"
          class="dv-updated-link tor-hit"
          @click="liveEnt.showChanges"
        >
          Show changes
        </button>
      </p>

      <!-- ══ the COMPARE TARGET PICKER (V3-D, Shift+C): the strip slot's
           first resident; every landing is a link into the composed
           compare surfaces ══ -->
      <DefectComparePicker
        v-if="compareOpen && kind === 'defect' && detail?.defect"
        :project="project"
        :defect-id="detail.defect.id"
        :timeline="timeline"
        :timeline-loading="timelineLoading"
        :occurrences="detail.occurrences"
        @close="compareOpen = false"
      />

      <!-- ══ the STRIP SLOT: one slot, one strip at a time (a second arm
           replaces the first) ══ -->
      <template v-if="kind === 'defect' && detail">
        <ConsequenceStrip
          v-if="strip === 'verify'"
          label="Confirm closing as fixed"
          testid="verify-skip-strip"
          :verb="`Close &quot;${detail.defect.title}&quot; as fixed`"
          verb-testid="verify-skip-confirm"
          primary
          :busy="busy"
          @confirm="confirmStrip('verified')"
          @cancel="strip = ''"
        >
          <template #consequence>
            <p class="t2-copy">
              Close without a fix: verification is skipped, the defect closes now and
              {{ mutePhrase }} lift.
            </p>
            <p class="t2-copy">
              If this failure returns, the defect reopens automatically.
            </p>
          </template>
        </ConsequenceStrip>
        <ConsequenceStrip
          v-if="strip === 'reopen'"
          label="Confirm reopening"
          testid="reopen-strip"
          verb="Reopen"
          verb-testid="reopen-confirm"
          primary
          :busy="busy"
          @confirm="confirmStrip('known')"
          @cancel="strip = ''"
        >
          <template #consequence>
            <p class="t2-copy">
              Reopen "{{ detail.defect.title }}". Automatic verification turns off
              for this defect until someone verifies or invalidates it.
            </p>
          </template>
        </ConsequenceStrip>
        <ConsequenceStrip
          v-if="strip === 'invalid'"
          label="Confirm closing as not a defect"
          testid="invalidate-strip"
          verb="Close as not a defect"
          verb-testid="invalidate-confirm"
          primary
          :busy="busy"
          @confirm="confirmStrip('invalid')"
          @cancel="strip = ''"
        >
          <template #consequence>
            <p class="t2-copy">
              Close "{{ detail.defect.title }}" as not a defect. It stops matching
              failures and {{ mutePhrase }} lift.
            </p>
            <p class="t2-copy">
              Its {{ detail.defect.occurrences }} occurrence{{ detail.defect.occurrences === 1 ? '' : 's' }}
              stay in history. Reopen restores it as new.
            </p>
          </template>
        </ConsequenceStrip>
        <!-- the issue-create guidance line (a 409 from the tracker
             plane): one honest line, dismissable -->
        <p
          v-if="issueNotice"
          class="notice"
          data-testid="issue-create-notice"
        >
          {{ issueNotice }}
          <button
            type="button"
            class="notice-x tor-hit-square"
            aria-label="Dismiss the notice"
            @click="issueNotice = ''"
          >
            <TorIcon
              name="x"
              :size="14"
            />
          </button>
        </p>
        <!-- §1.3 #17: Mute affected cases -->
        <MuteDefectCases
          v-if="muteOpen && detail?.defect"
          :project="project"
          :defect-title="detail.defect.title"
          :cases="detail.links.map((l) => ({ caseId: l.caseId, fullName: l.fullName || l.name || shortId('case', l.caseId) }))"
          @done="muteOpen = false; void reloadDetail()"
          @close="muteOpen = false"
        />
      </template>

      <!-- the suggestion strips (§1.3 #1/#2/#3, QueueDetail verbatim) -->
      <template v-else-if="kind === 'suggestion' && suggestion">
        <ConsequenceStrip
          v-if="qStrip === 'confirm'"
          label="Confirm this suggestion as a new defect"
          testid="queue-confirm-strip"
          verb="Create defect"
          verb-testid="queue-confirm-strip-ok"
          primary
          :busy="acting === suggestion.id"
          :verb-disabled="confirmDraftInvalid"
          @confirm="confirmQStrip"
          @cancel="qStrip = ''"
        >
          <template #consequence>
            <p
              v-for="(line, i) in confirmStripLines"
              :key="i"
              class="t2-copy"
            >
              {{ line }}
            </p>
            <!-- the confirm-carried pattern (add-confirm-with-pattern):
                 what rides, what refuses, and where to edit it -->
            <p
              v-if="confirmCarriesPattern"
              class="t2-copy"
              data-testid="queue-confirm-strip-pattern"
            >
              • The edited pattern rides the confirm: the defect is born with it as its pattern override, and its computed fingerprint stays unclaimed.
            </p>
            <p
              v-else-if="confirmDraftInvalid"
              class="t2-copy"
              data-testid="queue-confirm-strip-pattern-invalid"
              role="alert"
            >
              The edited pattern cannot ride this confirm: both sides are empty or the server rejects the syntax. Fix it below before confirming.
            </p>
            <button
              type="button"
              class="strip-link tor-hit"
              data-testid="queue-confirm-strip-edit-pattern"
              @click="openPatternSurface('editor')"
            >
              {{ confirmCarriesPattern || confirmDraftInvalid ? 'Edit the pattern' : 'Edit the pattern before confirming' }}
            </button>
          </template>
        </ConsequenceStrip>
        <ConsequenceStrip
          v-if="qStrip === 'merge'"
          label="Confirm the merge into the candidate defect"
          testid="queue-merge-strip"
          :verb="`Merge into &quot;${candidateTitle || shortId('defect', suggestion.defectId || '')}&quot;`"
          verb-testid="queue-merge-strip-ok"
          primary
          :busy="acting === suggestion.id"
          @confirm="confirmQStrip"
          @cancel="qStrip = ''"
        >
          <template #consequence>
            <p
              v-for="(line, i) in mergeStripLines"
              :key="i"
              class="t2-copy"
            >
              {{ line }}
            </p>
          </template>
        </ConsequenceStrip>
        <DismissSuggestionAsk
          v-if="dismissAsk && suggestion"
          :project="project"
          :suggestion="suggestion"
          :run-id="runId"
          @done="onDismissAskDone"
          @close="dismissAsk = false"
        />
      </template>

      <!-- the tab bar (F3): the ComposedResultDetail rules — disabled
           tabs carry their reason, Counter badges, and the tab KEPT
           across selection AND kind -->
      <div
        ref="tabsRowEl"
        class="dtabs-row"
      >
        <div
          ref="tabsEl"
          class="tabs"
          role="tablist"
          aria-label="Defect sections"
          :data-scroll="tabsScroll"
          @keydown="onTablistKeydown"
        >
          <button
            v-for="t in stripTabs"
            :key="t.key"
            class="tab tor-ring-inset"
            type="button"
            role="tab"
            :aria-selected="activeTab === t.key"
            :tabindex="stripStop === t.key ? 0 : -1"
            :disabled="t.disabled"
            :aria-disabled="t.disabled"
            :data-empty="t.disabled"
            :title="t.reason || undefined"
            :aria-describedby="t.disabled ? `tab-reason-${t.key}` : undefined"
            :data-testid="`detail-tab-${t.key}`"
            @click="setTab(t.key)"
          >
            <!-- R11: the icon + label + Counter grammar, byte for byte the
                 report's tab (the shared chrome carries the CSS) — one
                 path: every tab icon is a TorIcon registry name -->
            <TorIcon
              v-if="t.icon"
              class="tab-icon"
              :name="t.icon"
              :size="12"
            />
            <span class="tab-label">{{ t.label }}</span>
            <!-- X6: the disabled reason is EXPOSED (aria-describedby), not
                 only title (title is not read reliably) -->
            <span
              v-if="t.disabled"
              :id="`tab-reason-${t.key}`"
              class="sr-only"
            >{{ t.reason }}</span>
            <PreactIsland
              v-if="tabCount(t.key) > 0"
              :comp="Counter"
              :island-props="{ count: tabCount(t.key), size: 's' }"
            />
          </button>
        </div>
        <!-- Q4 (unify-defects-runs-anatomy): below 1024 the tabs that do
             not fit ride ONE More menu, a sibling of the tablist (a
             tablist owns tabs only); its trigger reads the active tab's
             label while the active tab is among its items -->
        <TorPopover
          v-if="moreTabs.length"
          v-model:open="tabsMoreOpen"
          kind="menu"
          label="More defect sections"
          placement="bottom-end"
        >
          <template #trigger="{ props: tp }">
            <button
              v-bind="tp"
              type="button"
              class="tab tabs-more tor-ring-inset tor-hit"
              :class="{ 'is-active': !!activeInMore }"
              data-testid="detail-tabs-more"
            >
              <TorIcon
                class="tab-icon"
                :name="activeInMore?.icon ?? 'more'"
                :size="12"
              />
              <span class="tab-label">{{ activeInMore?.label ?? 'More' }}</span>
              <TorIcon
                class="tab-icon"
                name="chevron-down"
                :size="12"
              />
            </button>
          </template>
          <div
            class="tabs-more-items"
            @keydown="onTabsMoreKey"
          >
            <button
              v-for="t in moreTabs"
              :key="t.key"
              ref="tabsMoreItemEls"
              type="button"
              class="tabs-more-item tor-ring-inset"
              role="menuitemradio"
              :aria-checked="activeTab === t.key"
              :disabled="t.disabled"
              :title="t.reason || undefined"
              :aria-describedby="t.disabled ? `tab-reason-${t.key}` : undefined"
              :data-testid="`detail-tab-more-${t.key}`"
              @click="pickMoreTab(t.key)"
            >
              <TorIcon
                v-if="t.icon"
                class="tab-icon"
                :name="t.icon"
                :size="12"
              />
              <span class="tab-label">{{ t.label }}</span>
              <!-- F4 (the code review): a disabled item is not focusable, so the
                   reason is EXPOSED here as the strip's tab exposes it: the
                   same sr-only span's id (a tab is in exactly one of the two) -->
              <span
                v-if="t.disabled"
                :id="`tab-reason-${t.key}`"
                class="sr-only"
              >{{ t.reason }}</span>
              <PreactIsland
                v-if="tabCount(t.key) > 0"
                :comp="Counter"
                :island-props="{ count: tabCount(t.key), size: 's' }"
              />
            </button>
          </div>
        </TorPopover>
      </div>

      <!-- the tab body scrolls itself (A1); the switch crossfades 120ms -->
      <div
        :key="subjectKey + activeTab"
        class="tabpanel tab-body"
        role="tabpanel"
        :data-testid="`detail-tab-panel-${activeTab}`"
      >
        <!-- the read-only Lifecycle track (§3.4): the path can be learned
             without opening a menu; it is never an affordance. On
             TorSection (D7, add-ui-page-anatomy task 2.B): the same one
             heading case as the Overview tab's sections under it -->
        <TorSection
          v-if="activeTab === 'overview' && kind === 'defect' && detail"
          class="ov-lifecycle"
          title="Lifecycle"
        >
          <DefectLifecycleTrack :state="detail.defect?.state ?? ''" />
        </TorSection>
        <OverviewTab
          v-if="activeTab === 'overview' && kind === 'defect' && detail"
          :project="project"
          :defect="detail.defect"
          :occurrences="detail.occurrences"
          :mutes="detail.mutes"
          :resolution-policy="detail.resolutionPolicy"
          :timeline="timeline"
          :timeline-loading="timelineLoading"
          :timeline-none="timelineNone"
          :links="links"
          :link-types="linkTypes"
          @policy-saved="() => void reloadDetail()"
          @open-signature="setTab('signature')"
          @open-links="setTab('links')"
        />
        <SuggestionOverview
          v-else-if="activeTab === 'overview' && kind === 'suggestion' && suggestion"
          :project="project"
          :suggestion="suggestion"
          :candidate-title="candidateTitle"
          @open-defect="(id) => emit('open-defect', id)"
          @open-signature="setTab('signature')"
        />
        <MuteOverview
          v-else-if="activeTab === 'overview' && kind === 'mute' && mute"
          :mute="mute"
          :driver-title="driverTitle"
          @open-defect="(id) => emit('open-defect', id)"
        />

        <!-- fix-defect-runs-parity: the ONE Test runs surface — the same
             component family for every subject kind (a suggestion is a
             defect that is not confirmed yet; a mute suppresses a case:
             all three mount RunsSurface, never three forks) -->
        <RunsSurface
          v-else-if="activeTab === 'testruns' && (kind !== 'defect' || detail)"
          :project="project"
          :subject-kind="kind"
          :subject-id="kind === 'defect' ? (detail?.defect.id ?? '') : kind === 'suggestion' ? (suggestion?.id ?? '') : (mute?.id ?? '')"
          :subject-case-id="kind === 'mute' ? (mute?.caseId ?? '') : undefined"
          :attached-result-id="kind === 'defect' ? attachedResultId : undefined"
        />

        <CasesTab
          v-else-if="activeTab === 'testcases' && kind === 'defect' && detail"
          :project="project"
          :links="detail.links"
          :mutes="detail.mutes"
          @link="linkCase"
          @unlink="unlinkCase"
          @mute="muteOpen = true"
        />
        <!-- a suggestion's test case: the one case this shape lives in -->
        <div
          v-else-if="activeTab === 'testcases' && kind === 'suggestion' && suggestion"
          class="s-case"
          data-testid="cases-tab"
        >
          <p class="s-case-line">
            This suggestion lives in
            <router-link
              class="s-case-link tor-mono"
              :to="{ name: 'case-detail', params: { ...projectParams(project), caseId: suggestion.caseId } }"
              :title="suggestion.caseId"
            >{{ shortId('case', suggestion.caseId) }}</router-link>.
            Confirming links it to the defect.
          </p>
        </div>

        <LinksTab
          v-else-if="activeTab === 'links' && kind === 'defect' && detail"
          :project="project"
          :defect-id="detail.defect.id"
          :links="links"
          :types="linkTypes"
          :tracker-names="trackerNames"
          :acting="acting"
          @changed="() => { void loadLinks(detail!.defect.id, dseq); emit('changed') }"
          @remove="removeLink"
          @create="(t) => createIssue(t)"
          @compose="composerOpen = true"
        />

        <SignatureTab
          v-else-if="activeTab === 'signature' && kind === 'defect' && detail"
          :project="project"
          :defect="detail.defect"
          :occurrences="detail.occurrences"
          :merge-candidates="mergeCandidates"
          :open-suggestions="queueOpenSuggestions"
          :prefill="patternPrefill"
          :root-cause-group="detail.rootCauseGroup"
          :fast-merging="fastMerging"
          :open-hint="editorHint"
          :merge-hint="mergeHint"
          @changed="() => void reloadDetail()"
          @prefill-consumed="emit('prefill-consumed')"
          @review-queue="emit('review-queue')"
          @fast-merge="(ids: string[]) => void fastMergeIntoCurrent(ids)"
        />
        <SignatureTab
          v-else-if="activeTab === 'signature' && kind === 'suggestion' && suggestion"
          :project="project"
          :suggestion="suggestion"
          :occurrences="[]"
          :merge-candidates="[]"
          :open-suggestions="[]"
          :open-hint="editorHint"
          :merge-hint="0"
          @draft-change="(st: DraftPatternState) => emit('draft-change', st)"
          @confirm-merge="onConfirmClick"
        />

        <ActivityTab
          v-else-if="activeTab === 'activity' && kind === 'defect' && detail"
          :project="project"
          :defect-id="detail.defect.id"
          @total="activityTotal = $event"
        />
        <!-- Q8 ruling: NEVER a disabled tab — the kinds whose feed has
             not landed show the honest empty state -->
        <div
          v-else-if="activeTab === 'activity'"
          class="act-empty"
          data-testid="activity-tab"
        >
          <p class="act-note">
            Actions on this row land here with the activity feed round.
            Nothing is recorded yet.
          </p>
        </div>
      </div>
    </template>

    <!-- the copy-issue-text composer (the owner asked for a dialog) -->
    <IssueComposer
      :project="project"
      :defect-id="defectId"
      :defect-title="detail?.defect?.title ?? ''"
      :open="composerOpen"
      @close="composerOpen = false"
    />
  </section>
</template>

<!-- R9-R12 (V3-0 shared detail chrome): the .tabs/.tab/.tabpanel
     families are the SAME sheet the report compiles — imported scoped
     so every rule carries this component's scope id (the consumption
     law in detail-chrome.css); the block below only adapts the bleed
     to this pane's 16px container padding -->
<style scoped src="../../styles/detail-chrome.css"></style>

<style scoped>
/* container queries on the view root, not viewport media (the v2 law):
 * the Overview's two-column rail reads THIS container.
 * FX-3 (Opus sweep M1): the report's FLUSH pane, not a card: no
 * border, no radius, no shadow, no top/bottom padding (the 40px
 * right bar is the pane's first row, flush with the pane top exactly
 * like the report's rp-rightbar); the 16px side inset stays for the
 * head and strips, and the bar + the tab strip bleed past it to span
 * the pane edge to edge */
.dview {
  display: flex;
  flex-direction: column;
  background: var(--color-bg-primary);
  padding: 0 var(--tor-space-4);
  min-width: 0;
  min-height: 0;
  height: 100%;
  overflow: hidden;
  container-type: inline-size;
}
/* the screen-reader-only live region (X5) */
.sr-live {
  position: absolute;
  width: 1px;
  height: 1px;
  margin: -1px;
  overflow: hidden;
  clip-path: inset(50%);
  white-space: nowrap;
}
/* THE QUIET LIVE LINE (§8.5 row 3): one line under the header, 6s */
.dv-updated {
  margin: 0 0 var(--tor-space-2);
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.dv-updated-link {
  border: 0;
  background: none;
  padding: 0;
  color: var(--color-link-text);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.dv-updated-link:hover,
.dv-updated-link:focus-visible {
  text-decoration: underline;
}
/* the right bar: the report's rp-rightbar grammar (R9), 40px bar,
 * bottom rule, xs pager, 30x30 icon buttons, 1x18 separators; re-point
 * to the shared chrome when V3-0 extracts it. FX-3 (M1): only the
 * BLEED is this pane's: the bar spans the pane edge to edge (past
 * the 16px side inset), byte for byte the shared chrome's flush bar */
.rp-rightbar {
  margin: 0 calc(-1 * var(--tor-space-4));
}
.rp-right-spacer {
  flex: 1;
}
.rp-pager-pos {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  margin-right: 4px;
  white-space: nowrap;
}
/* THE HELD PLACE (openspec fix-late-answers-and-order, item 4): while
 * the host's pager sums two reads it states no number and keeps the room
 * of the position it will show, by the position's own glyphs ("0 / 0": a
 * digit a side, tabular) hidden, never a width guessed in ch */
.rp-pager-pos.is-held::before {
  content: '0 / 0';
  visibility: hidden;
}
.rp-iconbtn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 30px;
  height: 30px;
  border: 1px solid transparent;
  border-radius: var(--tor-radius-control);
  background: transparent;
  color: var(--color-text-secondary);
  cursor: pointer;
}
.rp-iconbtn:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.rp-iconbtn:disabled {
  opacity: 0.4;
  cursor: default;
}
.rp-iconbtn.on {
  color: var(--color-intent-primary-text);
  background: var(--color-accent-bg-subtle);
}
.rp-right-sep {
  flex: none;
  width: 1px;
  height: 18px;
  margin: 0 6px;
  background: var(--color-border-subtle);
}
/* the Overview's Lifecycle section (§3.4) is a TorSection (D7: its
 * head and body are the primitive's); the rule under it stays the
 * host's: the track closes above the tab's own sections, and the
 * first of those wears no rule of its own */
.ov-lifecycle {
  padding-bottom: var(--tor-space-3);
  border-bottom: 1px solid var(--color-border-subtle);
}
/* the shared chrome's tab strip bleeds −24px against the report's
 * 24px-padded frame; this pane's container padding is 16px, so the
 * full-bleed underline adapts (the tab anatomy itself is the shared
 * sheet's, byte for byte). The strip's overflow affordance (C3):
 * the chrome scrolls horizontally with the bar hidden, and the fade
 * masks — keyed to data-scroll (readTabsScroll) — mark the edge(s)
 * that hold more tabs; smooth scroll is motion-safe only */
.dtabs-row {
  display: flex;
  align-items: stretch;
  gap: 2px;
  min-width: 0;
  flex: none;
  margin: var(--tor-space-2) calc(-1 * var(--tor-space-4)) 0;
  padding: 0 var(--tor-space-4);
  border-bottom: 1px solid var(--color-border-default);
}
/* the row owns the bleed and the underline; the tablist inside it is
 * the strip (its scroll and its fade from 1024) */
.dtabs-row > .tabs {
  flex: 1 1 auto;
  min-width: 0;
  margin: 0;
  padding: 0;
  border-bottom: 0;
}
/* THE STRIP LETS ITS TAB THROUGH (openspec fix-touch-floors-rest, lot 6;
 * the master's ruling of 2026-12-30): under a finger a tab stands 44 with
 * margin-bottom -1px, so its 44th row, the lower half of its 2px underline,
 * hangs past the scroller's 43px box and is clipped: the strip's own 1px
 * rule answered there, and the tab read 43 (44 only while the quiet
 * "updated" line put the strip on a half pixel). The scroller takes 1px of
 * padding at the bottom and gives it back as margin (the clip law, STYLEGUIDE
 * "A11y floors"): the row's box is the same, the tab's 44 rows are its own.
 * The cost, deliberate: under a finger the active tab's underline is its own
 * 2px accent, where the clip cut it to 1px over the strip's grey. A fine
 * pointer keeps today's strip byte for byte (D1) */
@media (pointer: coarse) {
  .dtabs-row > .tabs {
    padding-bottom: 1px;
    margin-bottom: -1px;
  }
}
/* Q4: the More trigger wears the tab's anatomy; it reads selected while
 * the active tab is among its items */
.tabs-more {
  flex: none;
}
.tabs-more.is-active {
  color: var(--color-intent-primary-text);
  border-bottom-color: var(--color-intent-primary-bg);
}
.tabs-more-items {
  display: flex;
  flex-direction: column;
  gap: 1px;
  min-width: 180px;
}
.tabs-more-item {
  display: flex;
  align-items: center;
  gap: 8px;
  min-height: var(--tor-control-h);
  border: 0;
  background: none;
  border-radius: var(--tor-radius-control);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
  text-align: left;
  padding: 0 8px;
  cursor: pointer;
}
.tabs-more-item:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
}
.tabs-more-item[aria-checked='true'] {
  color: var(--color-intent-primary-text);
  background: var(--color-accent-bg-subtle);
}
.tabs-more-item:disabled {
  color: var(--color-text-muted);
  opacity: 0.55;
  cursor: default;
}
.tabs-more-item .tab-label {
  flex: 1;
}
.tabs[data-scroll='start'] {
  /* the EDGE LAW (fix-mobile-defects-comments, the listsMobile §2.3
   * gate): 'start' = more tabs to the RIGHT, so the gradient points
   * `to left` and the RIGHT edge dissolves */
  mask-image: linear-gradient(to left, transparent 0, #fff 28px);
}
.tabs[data-scroll='end'] {
  mask-image: linear-gradient(to right, transparent 0, #fff 28px);
}
.tabs[data-scroll='middle'] {
  mask-image:
    linear-gradient(to right, transparent 0, #fff 28px),
    linear-gradient(to left, transparent 0, #fff 28px);
  mask-composite: intersect;
  -webkit-mask-composite: source-in;
}
@media (prefers-reduced-motion: no-preference) {
  .tabs {
    scroll-behavior: smooth;
  }
}
/* the tab body owns the pane's scroll (A1: the page never scrolls)
 * over the shared .tabpanel rhythm; the keyed remount crossfades the
 * switch through the SHARED fade preset (token duration + curve; the
 * reduced-motion token block covers it). Sides follow the container
 * (16px) where the report's unpadded frame gives the body its 24px */
.tabpanel.tab-body {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  overflow-x: hidden;
  padding: var(--tor-space-3) var(--tor-space-4) var(--tor-space-6);
  animation: tor-fade-in var(--tor-motion-fast) var(--tor-ease-out);
}
/* X6: the disabled-tab reason rides a visually hidden span */
.sr-only {
  position: absolute;
  width: 1px;
  height: 1px;
  margin: -1px;
  overflow: hidden;
  clip-path: inset(50%);
  white-space: nowrap;
}
.t2-copy {
  margin: 0;
  color: var(--tor-diff-text);
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
}
/* the confirm strip's quiet link to the draft pattern editor
 * (add-confirm-with-pattern): a link-shaped verb, never a second
 * accent button inside the strip */
.strip-link {
  align-self: flex-start;
  margin: 2px 0 0;
  padding: 0;
  border: 0;
  background: none;
  color: var(--color-link-text);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.strip-link:hover,
.strip-link:focus-visible {
  text-decoration: underline;
}
.dn-field {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
}
.dn-field span {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  white-space: nowrap;
}
.dn-field input {
  flex: 1;
  min-width: 180px;
  height: 28px;
  padding: 0 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
}
.notice {
  display: flex;
  align-items: baseline;
  gap: var(--tor-space-2);
  margin: 0;
  padding: var(--tor-space-2) var(--tor-space-3);
  border: 1px solid var(--tor-diff-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-diff-bg-subtle);
  color: var(--tor-diff-text);
  font-size: var(--tor-text-sm);
}
.notice-x {
  margin-left: auto;
  border: 0;
  background: none;
  color: inherit;
  font-size: var(--tor-text-base);
  line-height: 1;
  cursor: pointer;
}
/* the suggestion's test case line */
.s-case-line,
.act-note {
  margin: 0;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-sm);
  line-height: var(--tor-lh-body);
  max-width: 78ch;
}
.s-case-link {
  color: var(--color-link-text);
  text-decoration: none;
}
.s-case-link:hover {
  text-decoration: underline;
}
/* fix-touch-floors, lot 3 */
@media (pointer: coarse) {
  /* "Show changes" stands under the head's More: its band ends below it */
  .dv-updated {
    margin-top: var(--tor-space-3);
  }
  /* the confirm strip's quiet link stands 12 px over the strip's verbs:
   * their bands reached 8 px up into the link's (the fix round, D-5) */
  .strip-link {
    margin-bottom: var(--tor-space-3);
  }
}
</style>

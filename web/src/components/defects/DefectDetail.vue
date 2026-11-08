<script setup lang="ts">
/**
 * DefectDetail (openspec add-defect-view-refactoring §2.3 + §1.3,
 * slice S2 → redesign A1/A3/A4): the registry's right pane — now the
 * run-report anatomy: a sticky defect header (title + read-only
 * stepper + facts + the ACTION BAR), then the TAB BAR, then the tab
 * body which scrolls itself.
 *
 * Tabs (A3): Overview (default) · Runs · Cases · Pattern · Activity —
 * the ComposedResultDetail rules (empty tabs disabled, Counter badges
 * from web-components, `?tab=` with replace) with ONE deliberate
 * difference from the report: selecting another defect KEEPS the tab
 * (triagers compare defects on the same facet).
 *
 * The workflow layer is unchanged: every action-bar and menu entry
 * emits the same intents into the same T1 (useDeferredAction: 6 s
 * hold, true Undo) and T2 (ConsequenceStrip) handlers, with the exact
 * §1.3 copy; the `action-<to>` test ids moved from the stepper into
 * the action bar. The engine is INJECTED (one per view: a second T1
 * anywhere flushes the first); a standalone mount falls back to its
 * own.
 */
import { computed, inject, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { PreactIsland } from '@/lib/preactIsland'
import { Counter } from '@allurereport/web-components/core'
import { radioKeyNav } from '@/components/settings/rovingRadio'
import { api } from '@/api/client'
import type {
  DefectLink,
  DefectOccurrence,
  EffectiveResolution,
  Mute,
} from '@/api/types'
import { useToastStore } from '@/stores/toast'
import {
  DEFERRED_ACTION_KEY,
  useDeferredAction,
  type DeferredActionEngine,
} from '@/composables/useDeferredAction'
import EmptyState from '@/components/EmptyState.vue'
import DefectHeader from '@/components/defects/DefectHeader.vue'
import ConsequenceStrip from '@/components/defects/ConsequenceStrip.vue'
import MuteDefectCases from '@/components/defects/MuteDefectCases.vue'
import OverviewTab from '@/components/defects/tabs/OverviewTab.vue'
import RunsTab from '@/components/defects/tabs/RunsTab.vue'
import CasesTab from '@/components/defects/tabs/CasesTab.vue'
import PatternTab from '@/components/defects/tabs/PatternTab.vue'
import ActivityTab from '@/components/defects/tabs/ActivityTab.vue'
import { actionTier, transitionAllowed } from '@/components/defects/workflow'
import type { SignatureDefect, SignaturePattern, SignatureSuggestion } from '@/components/defects/signature'

const props = defineProps<{
  project: string
  /** the selected defect ('' = nothing selected) */
  defectId: string
  /** the registry's current rows: the merge target picker's feed */
  rows: SignatureDefect[]
  /** the pre-merged pattern a "Broaden pattern" toast handed over (the
   *  queue merge's §1.3 #2 follow-up): the editor opens on it once */
  patternPrefill?: SignaturePattern | null
  /** the queue's open fingerprint suggestions: the absorb preview feed */
  openSuggestions?: SignatureSuggestion[]
}>()

const emit = defineEmits<{
  changed: []
  'prefill-consumed': []
  'review-queue': []
}>()
const toast = useToastStore()
const deferred: DeferredActionEngine =
  inject(DEFERRED_ACTION_KEY, null) ?? useDeferredAction()

const route = useRoute()
const router = useRouter()

// GET defects/{id} → defect + links (affected cases) + occurrences (the
// provenance + run facts) + mutes (the defect-driven set: what a closing
// move lifts). The redesign retired the per-testrun health bars and
// their N+1 counters fetches — the Runs tab's paged occurrence feed
// carries the story now.

const detail = ref<{
  defect: SignatureDefect
  links: DefectLink[]
  occurrences: DefectOccurrence[]
  mutes: Mute[]
  resolutionPolicy?: EffectiveResolution
} | null>(null)
const detailLoading = ref(false)
let dseq = 0

/** the Activity feed's server total once its tab has loaded (0 before:
 *  an unknown count renders no badge, an empty loaded feed disables).
 *  Declared up here because the selection watcher resets it — it is
 *  per-defect state, never cross-selection state */
const activityTotal = ref<number | null>(null)

watch(
  () => props.defectId,
  async (id) => {
    // per-defect tab availability resets WITH the selection: a stale
    // Activity total from the previous defect must never disable (or
    // badge) the next one's tab — null is UNKNOWN again until its own
    // feed answers
    activityTotal.value = null
    if (!id) {
      detail.value = null
      return
    }
    const mySeq = ++dseq
    detailLoading.value = true
    detail.value = null
    try {
      const res = await fetchDetail(id)
      if (mySeq !== dseq) return
      detail.value = res
    } catch {
      if (mySeq === dseq) detail.value = null
    } finally {
      if (mySeq === dseq) detailLoading.value = false
    }
  },
  { immediate: true },
)

async function fetchDetail(id: string) {
  const res = await api<{
    data: {
      defect: SignatureDefect
      links: DefectLink[]
      occurrences: DefectOccurrence[]
      mutes?: Mute[]
      resolutionPolicy?: EffectiveResolution
    }
  }>(`/api/v1/projects/${props.project}/defects/${id}`)
  return { ...res.data, mutes: res.data.mutes ?? [] }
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
  emit('changed')
}

/** the merge target picker feed off the same rows */
const mergeCandidates = computed(() =>
  props.rows.filter(
    (d) => d.id !== detail.value?.defect.id && ['new', 'known', 'fixed'].includes(d.state),
  ),
)

// --- the tabs (A3: ComposedResultDetail rules, kept across selection) ---------

type Tab = 'overview' | 'runs' | 'cases' | 'pattern' | 'activity'
const TABS: readonly { key: Tab; label: string }[] = [
  { key: 'overview', label: 'Overview' },
  { key: 'runs', label: 'Runs' },
  { key: 'cases', label: 'Cases' },
  { key: 'pattern', label: 'Pattern' },
  { key: 'activity', label: 'Activity' },
]
const TAB_KEYS: readonly string[] = TABS.map((t) => t.key)

/** the ?tab= key lives on the defect-detail route (its values are
 *  disjoint from the lane tabs on /defects); initialized once from a
 *  deep link, then written on change — and UNLIKE the report, kept
 *  across defect selection (the triager law) */
const activeTab = ref<Tab>(
  TAB_KEYS.includes(route.query.tab as string) ? (route.query.tab as Tab) : 'overview',
)

function setTab(t: Tab) {
  if (activeTab.value === t) return
  activeTab.value = t
  const next: Record<string, string> = {}
  for (const [k, v] of Object.entries(route.query)) {
    if (v !== undefined && v !== '' && k !== 'tab') next[k] = String(v)
  }
  if (t !== 'overview') next.tab = t
  void router.replace({ query: next })
}

/** deep links / Back-Forward drive the tab back from the URL: a
 *  MISSING (or unknown) key means Overview — Back to a no-tab URL
 *  must leave Overview active, never the stale old tab */
watch(
  () => route.query.tab,
  (raw) => {
    activeTab.value =
      typeof raw === 'string' && TAB_KEYS.includes(raw) ? (raw as Tab) : 'overview'
  },
)

/** a handed-over prefill means the editor: make its tab visible */
watch(
  () => props.patternPrefill,
  (p) => {
    if (p) setTab('pattern')
  },
)

const runsCount = computed(() => detail.value?.defect.occurrences ?? 0)
const casesCount = computed(() => detail.value?.links.length ?? 0)

function tabCount(key: Tab): number {
  switch (key) {
    case 'runs':
      return runsCount.value
    case 'cases':
      return casesCount.value
    case 'activity':
      return activityTotal.value ?? 0
    default:
      return 0
  }
}

function tabEmpty(key: Tab): boolean {
  // a loading/absent detail is UNKNOWN, not empty (the Matrix gate):
  // the reload gap while switching defects must never kick the triager
  // off their tab
  if (!detail.value) return false
  switch (key) {
    case 'runs':
      return runsCount.value === 0
    case 'cases':
      return casesCount.value === 0
    case 'activity':
      return activityTotal.value === 0
    default:
      return false // overview/pattern always have content
  }
}

/** the tablist element: arrow-key roving focuses through it */
const tabsEl = ref<HTMLElement | null>(null)

/** the audit's tabs pattern (automatic activation): Left/Right move
 *  focus AND select — skipping disabled tabs and wrapping — Home/End
 *  jump to the first/last enabled tab. Roving tabindex rides the
 *  template (the selected tab is the one Tab stop). */
function onTablistKeydown(e: KeyboardEvent) {
  if (!['ArrowLeft', 'ArrowRight', 'Home', 'End'].includes(e.key)) return
  const next = radioKeyNav(
    e.key,
    TABS.map((t) => ({ value: t.key, disabled: tabEmpty(t.key) })),
    activeTab.value,
  )
  if (!next) return
  e.preventDefault()
  setTab(next)
  void nextTick().then(() => {
    tabsEl.value
      ?.querySelector<HTMLButtonElement>(`[data-testid="detail-tab-${next}"]`)
      ?.focus()
  })
}

/** the ComposedResultDetail rule: a tab that empties while active
 *  falls back to Overview (a disabled tab can never stay selected) */
watch(
  () => [activeTab.value, tabEmpty(activeTab.value)] as const,
  ([tab, empty]) => {
    if (empty && tab !== 'overview') setTab('overview')
  },
)

// --- the workflow layer (§1.3, S2) — unchanged tiers, same intents -------------

/** which T2 strip is armed ('' = none): verify-skip, reopen, invalidate */
const strip = ref<'' | 'verify' | 'reopen' | 'invalid'>('')
/** the §1.3 #17 mute strip */
const muteOpen = ref(false)
/** opens MergeDefects from the header overflow (its openHint prop) */
const mergeHint = ref(0)
/** opens the PatternEditor from the `e` key */
const editorHint = ref(0)
/** opens the inline rename from the `r` key */
const renameHint = ref(0)
const busy = ref(false)

/** the editor and the merge picker live on the Pattern tab: mount it
 *  FIRST, bump the child's hint AFTER (a hint set while unmounted
 *  never fires the child's watch) */
function openPatternSurface(which: 'editor' | 'merge') {
  setTab('pattern')
  void nextTick().then(() => {
    if (which === 'editor') editorHint.value++
    else mergeHint.value++
  })
}

/** the queue's open fingerprint suggestions (the absorb preview feed):
 *  the shell passes its queue; open + fingerprint only */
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
}

/** the §1.3 toast copy per target state */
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
      return `${q(title)} verified.${mutes ? ` ${mutes} mute${mutes === 1 ? '' : 's'} lifted.` : ''}`
    case 'new':
      return `${q(title)} restored as new.`
    default:
      return `${q(title)} → ${to}.`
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
    toast.success(transitionToast(to, d.title, muteCount.value).replace(/\.$/, ''))
    strip.value = ''
    await reloadDetail()
  } catch (err) {
    toast.error(transitionToast(to, d.title, 0).replace(/\.$/, '') + ` failed: ${(err as Error).message}`)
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
  const name = link.fullName || link.caseId.slice(0, 14)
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
  try {
    await navigator.clipboard.writeText(window.location.href)
    toast.success('Link copied.')
  } catch {
    toast.info('Copy is unavailable in this context.')
  }
}

// --- the §2.5 detail-context keys (a/f/v/i/m/e/r) ------------------------------
// Inert while focus is in an input; only the machine's allowed moves
// answer. `e` opens the Pattern tab's editor; `r` the inline rename.

function inEditable(t: EventTarget | null): boolean {
  return (
    t instanceof HTMLElement &&
    (t.tagName === 'INPUT' || t.tagName === 'TEXTAREA' || t.tagName === 'SELECT' || t.isContentEditable)
  )
}

function onDetailKeydown(e: KeyboardEvent) {
  if (inEditable(e.target) || !defect.value) return
  // browser/OS combos (Ctrl+F, Ctrl+Z, Ctrl+C…) pass through untouched
  if (e.ctrlKey || e.metaKey || e.altKey) return
  const d = defect.value
  switch (e.key) {
    case 'a':
      if (transitionAllowed(d.state, 'known')) onIntent('known')
      e.preventDefault()
      break
    case 'f':
      if (transitionAllowed(d.state, 'fixed')) onIntent('fixed')
      e.preventDefault()
      break
    case 'v':
      onIntent('verified')
      e.preventDefault()
      break
    case 'i':
      onIntent('invalid')
      e.preventDefault()
      break
    case 'm':
      openPatternSurface('merge')
      e.preventDefault()
      break
    case 'e':
      openPatternSurface('editor')
      e.preventDefault()
      break
    case 'r':
      renameHint.value++
      e.preventDefault()
      break
  }
}

onMounted(() => window.addEventListener('keydown', onDetailKeydown))
onBeforeUnmount(() => window.removeEventListener('keydown', onDetailKeydown))
</script>

<template>
  <aside
    class="detail"
    data-testid="defect-detail"
  >
    <p
      v-if="detailLoading"
      class="dnote"
    >
      loading defect…
    </p>
    <EmptyState
      v-else-if="!detail"
      title="Nothing selected"
      hint="Pick a defect on the left for provenance, affected runs, and cases."
    />
    <template v-else>
      <DefectHeader
        :project="project"
        :defect="detail.defect"
        :mute-count="muteCount"
        :policy-summary="policySummary"
        :rename-hint="renameHint"
        @intent="onIntent"
        @mute="muteOpen = true"
        @merge="openPatternSurface('merge')"
        @copy-link="copyLink"
        @renamed="() => void reloadDetail()"
      />

      <!-- the T2 strips (§1.3 #6/#7/#8): in place under the header,
           exact copy, Esc or Cancel aborts, no undo -->
      <ConsequenceStrip
        v-if="strip === 'verify'"
        label="Confirm verifying without a fix"
        testid="verify-skip-strip"
        :verb="`Verify &quot;${detail.defect.title}&quot;`"
        verb-testid="verify-skip-confirm"
        primary
        :busy="busy"
        @confirm="confirmStrip('verified')"
        @cancel="strip = ''"
      >
        <template #consequence>
          <p class="t2-copy">
            Verify without a fix. The defect closes now and {{ mutePhrase }} lift.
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
        label="Confirm invalidating"
        testid="invalidate-strip"
        verb="Invalidate"
        verb-testid="invalidate-confirm"
        primary
        :busy="busy"
        @confirm="confirmStrip('invalid')"
        @cancel="strip = ''"
      >
        <template #consequence>
          <p class="t2-copy">
            Invalidate "{{ detail.defect.title }}". It stops matching failures and
            {{ mutePhrase }} lift.
          </p>
          <p class="t2-copy">
            Its {{ detail.defect.occurrences }} occurrence{{ detail.defect.occurrences === 1 ? '' : 's' }}
            stay in history. Restore brings it back as new.
          </p>
        </template>
      </ConsequenceStrip>

      <!-- §1.3 #17: Mute affected cases (Until-fixed expiry arrives with
           S0's POST /mutes defectId) -->
      <MuteDefectCases
        v-if="muteOpen"
        :project="project"
        :defect-title="detail.defect.title"
        :cases="detail.links.map((l) => ({ caseId: l.caseId, fullName: l.fullName || l.caseId.slice(0, 14) }))"
        @done="muteOpen = false; void reloadDetail()"
        @close="muteOpen = false"
      />

      <!-- the tab bar (A3): the ComposedResultDetail rules — empty tabs
           disabled, Counter badges, and the tab KEPT across selection -->
      <div
        ref="tabsEl"
        class="tabs"
        role="tablist"
        aria-label="Defect sections"
        @keydown="onTablistKeydown"
      >
        <button
          v-for="t in TABS"
          :key="t.key"
          class="tab"
          type="button"
          role="tab"
          :aria-selected="activeTab === t.key"
          :tabindex="activeTab === t.key ? 0 : -1"
          :disabled="tabEmpty(t.key)"
          :aria-disabled="tabEmpty(t.key)"
          :data-empty="tabEmpty(t.key)"
          :data-testid="`detail-tab-${t.key}`"
          @click="setTab(t.key)"
        >
          <span class="tab-label">{{ t.label }}</span>
          <PreactIsland
            v-if="tabCount(t.key) > 0"
            :comp="Counter"
            :island-props="{ count: tabCount(t.key), size: 's' }"
          />
        </button>
      </div>

      <!-- the tab body scrolls itself (A1) -->
      <div
        class="tab-body"
        role="tabpanel"
        :data-testid="`detail-tab-panel-${activeTab}`"
      >
        <OverviewTab
          v-if="activeTab === 'overview'"
          :project="project"
          :defect="detail.defect"
          :occurrences="detail.occurrences"
          :mutes="detail.mutes"
          :resolution-policy="detail.resolutionPolicy"
          @policy-saved="() => void reloadDetail()"
        />
        <RunsTab
          v-else-if="activeTab === 'runs'"
          :project="project"
          :defect-id="detail.defect.id"
        />
        <CasesTab
          v-else-if="activeTab === 'cases'"
          :project="project"
          :links="detail.links"
          :mutes="detail.mutes"
          @link="linkCase"
          @unlink="unlinkCase"
          @mute="muteOpen = true"
        />
        <PatternTab
          v-else-if="activeTab === 'pattern'"
          :project="project"
          :defect="detail.defect"
          :occurrences="detail.occurrences"
          :merge-candidates="mergeCandidates"
          :open-suggestions="queueOpenSuggestions"
          :prefill="patternPrefill"
          :open-hint="editorHint"
          :merge-hint="mergeHint"
          @changed="() => void reloadDetail()"
          @prefill-consumed="emit('prefill-consumed')"
          @review-queue="emit('review-queue')"
        />
        <ActivityTab
          v-else-if="activeTab === 'activity'"
          :project="project"
          :defect-id="detail.defect.id"
          @total="activityTotal = $event"
        />
      </div>
    </template>
  </aside>
</template>

<style scoped>
.detail {
  display: flex;
  flex-direction: column;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-pane);
  background: var(--color-bg-primary);
  padding: var(--tor-space-3) var(--tor-space-4);
  min-width: 0;
  min-height: 0;
  height: 100%;
  box-shadow: var(--tor-shadow-sm);
  overflow: hidden;
}
.dnote {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
/* the tab bar (ComposedResultDetail parity): 2px full underline on the
 * active tab — never a side stripe */
.tabs {
  display: flex;
  gap: 2px;
  border-bottom: 1px solid var(--color-border-default);
  overflow-x: auto;
  scrollbar-width: none;
  flex: none;
  margin: var(--tor-space-3) calc(-1 * var(--tor-space-4)) 0;
  padding: 0 var(--tor-space-4);
}
.tabs::-webkit-scrollbar {
  display: none;
}
.tab {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  border: 0;
  background: none;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  padding: 8px 12px;
  cursor: pointer;
  border-bottom: 2px solid transparent;
  white-space: nowrap;
  margin-bottom: -1px;
}
.tab:hover {
  color: var(--color-text-primary);
}
.tab[aria-selected='true'] {
  color: var(--color-intent-primary-text);
  border-bottom-color: var(--color-intent-primary-bg);
}
.tab:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
/* empty-tab honesty: dimmed + no pointer; native disabled keeps the
 * tab keyboard-skip by construction */
.tab:disabled,
.tab[aria-disabled='true'] {
  color: var(--color-text-muted);
  opacity: 0.55;
  cursor: default;
  border-bottom-color: transparent;
}
.tab:disabled:hover {
  color: var(--color-text-muted);
}
.tab-label {
  min-width: 0;
}
/* the tab body owns the pane's scroll (A1: the page never scrolls) */
.tab-body {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  padding-top: var(--tor-space-3);
}
.t2-copy {
  margin: 0;
  color: var(--tor-diff-text);
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
}
</style>

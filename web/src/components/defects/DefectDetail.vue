<script setup lang="ts">
/**
 * DefectDetail (openspec add-defect-view-refactoring §2.3 + §1.3,
 * slice S2): the registry's right pane — the detail fetch (GET
 * defects/{id}: defect + links + occurrences + mutes + resolution
 * policy), the per-testrun health bars, provenance links, the pattern
 * section (SignaturePopover + PatternEditor + MergeDefects), the
 * verification-policy override, the affected-cases section, and the
 * S2 workflow layer:
 *
 *   - the state stepper's intents, tiered per §1.3 (T1 transitions via
 *     the deferred-action engine: optimistic + 6 s hold + true Undo;
 *     T2 verify-skip / reopen / invalidate as ConsequenceStrips with
 *     the exact design copy);
 *   - link/unlink as T1 actions (the mute-lift copy on unlink);
 *   - "Mute affected cases…" as the §1.3 #17 strip (Until-fixed expiry
 *     hidden until POST /mutes takes defectId, the S0 extension).
 *
 * The engine is INJECTED (one per view: a second T1 anywhere flushes
 * the first); a standalone mount falls back to its own.
 */
import { computed, inject, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { NSelect } from 'naive-ui'
import { api } from '@/api/client'
import type {
  DefectLink,
  DefectOccurrence,
  EffectiveResolution,
  Mute,
  TestRunItem,
} from '@/api/types'
import { relTime } from '@/lib/format'
import { shortRunId } from '@/lib/runIdentity'
import { useToastStore } from '@/stores/toast'
import {
  DEFERRED_ACTION_KEY,
  useDeferredAction,
  type DeferredActionEngine,
} from '@/composables/useDeferredAction'
import EmptyState from '@/components/EmptyState.vue'
import SignaturePopover from '@/components/defects/SignaturePopover.vue'
import PatternEditor from '@/components/defects/PatternEditor.vue'
import MergeDefects from '@/components/defects/MergeDefects.vue'
import DefectHeader from '@/components/defects/DefectHeader.vue'
import DefectCasesSection from '@/components/defects/DefectCasesSection.vue'
import ConsequenceStrip from '@/components/defects/ConsequenceStrip.vue'
import MuteDefectCases from '@/components/defects/MuteDefectCases.vue'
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

// GET defects/{id} → defect + links (affected cases) + occurrences (the
// provenance + per-run facts) + mutes (the defect-driven set: what a
// closing move lifts). Occurrences group by testrun: red = this
// defect's results in that run, green = the run's remaining results
// (run counters fetched per shown run — bounded at 5).

const detail = ref<{
  defect: SignatureDefect
  links: DefectLink[]
  occurrences: DefectOccurrence[]
  mutes: Mute[]
  resolutionPolicy?: EffectiveResolution
} | null>(null)
const detailLoading = ref(false)
let dseq = 0

interface RunHealth {
  testrunId: string
  red: number
  green: number | null
  total: number | null
  lastAt: number
}
const runHealth = ref<RunHealth[]>([])

watch(
  () => props.defectId,
  async (id) => {
    if (!id) {
      detail.value = null
      runHealth.value = []
      return
    }
    const mySeq = ++dseq
    detailLoading.value = true
    detail.value = null
    try {
      const res = await fetchDetail(id)
      if (mySeq !== dseq) return
      detail.value = res
      await loadRunHealth(res.occurrences, mySeq)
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

/** pattern ops (editor save/clear, merge) swap the defect in place: refetch
 *  the detail (occurrences re-shuffled) + tell the shell to reload lanes */
async function reloadDetail() {
  const id = props.defectId
  if (!id) return
  const mySeq = ++dseq
  try {
    const res = await fetchDetail(id)
    if (mySeq !== dseq) return
    detail.value = res
    await loadRunHealth(res.occurrences, mySeq)
  } catch {
    /* keep the previous detail; the toasts already said what happened */
  }
  emit('changed')
}

/** match_source visibility + the merge target picker feed off the same rows */
const isOverridden = computed(() => detail.value?.defect.matchSource === 'override')
const mergeCandidates = computed(() =>
  props.rows.filter(
    (d) => d.id !== detail.value?.defect.id && ['new', 'known', 'fixed'].includes(d.state),
  ),
)

async function loadRunHealth(occs: DefectOccurrence[], mySeq: number) {
  // group by run, newest run first, bounded to the 5 most recent
  const byRun = new Map<string, { red: number; lastAt: number }>()
  for (const o of occs) {
    const cur = byRun.get(o.testrunId) ?? { red: 0, lastAt: 0 }
    cur.red += 1
    cur.lastAt = Math.max(cur.lastAt, o.createdAt)
    byRun.set(o.testrunId, cur)
  }
  const top = [...byRun.entries()]
    .sort((a, b) => b[1].lastAt - a[1].lastAt)
    .slice(0, 5)
  const health: RunHealth[] = top.map(([testrunId, v]) => ({
    testrunId,
    red: v.red,
    green: null,
    total: null,
    lastAt: v.lastAt,
  }))
  runHealth.value = health
  // run totals for the green share (a miss keeps the bar red-only)
  await Promise.allSettled(
    health.map(async (h, i) => {
      try {
        const env = await api<{ data: TestRunItem }>(
          `/api/v1/projects/${props.project}/testruns/${h.testrunId}`,
        )
        if (mySeq !== dseq) return
        const total = env.data.counters.total
        health[i] = { ...h, total, green: Math.max(0, total - h.red) }
        runHealth.value = [...health]
      } catch {
        /* red-only bar: the run may be compacted away */
      }
    }),
  )
}

/** provenance: first + last occurrence, addressed as deep links */
const provenance = computed(() => {
  const occs = detail.value?.occurrences ?? []
  if (!occs.length) return null
  let first = occs[0]
  let last = occs[0]
  for (const o of occs) {
    if (o.createdAt < first.createdAt) first = o
    if (o.createdAt > last.createdAt) last = o
  }
  return { first, last }
})

// --- the workflow layer (§1.3, S2) ---------------------------------------------

/** which T2 strip is armed ('' = none): verify-skip, reopen, invalidate */
const strip = ref<'' | 'verify' | 'reopen' | 'invalid'>('')
/** the §1.3 #17 mute strip */
const muteOpen = ref(false)
/** opens MergeDefects from the header overflow (its openHint prop) */
const mergeHint = ref(0)
/** opens the PatternEditor from the `e` key */
const editorHint = ref(0)
const busy = ref(false)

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

/** the stepper's and the action bar's single entry point: the tier
 *  decides T1 (deferred + Undo) or T2 (the armed strip) */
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
// answer. `r` (rename) needs S0's PATCH /defects/{id}: the title stays
// read-only until then, and the key says so.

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
      mergeHint.value++
      e.preventDefault()
      break
    case 'e':
      editorHint.value++
      e.preventDefault()
      break
    case 'r':
      // REGISTERED but inert: rename needs S0's PATCH /defects/{id},
      // and the feature-check law forbids placeholder noise
      break
  }
}

onMounted(() => window.addEventListener('keydown', onDetailKeydown))
onBeforeUnmount(() => window.removeEventListener('keydown', onDetailKeydown))

// --- resolution policy (add-resolution-policies): badge + override ------

const SOURCE_WORD: Record<string, string> = {
  override: 'this defect',
  project: 'the project policy',
  global: 'the global policy',
  default: 'the built-in default',
}

/** the effective policy in one glance (the provenance badge) */
const resolutionSummary = computed(() => {
  const eff = detail.value?.resolutionPolicy
  if (!eff) return null
  const p = eff.policy
  const bits: string[] = [p.mode]
  if (p.mode === 'occurrence') bits.push(`N=${p.n ?? 3}`)
  const days = p.withinDays ?? 0
  if (p.mode === 'quietWindow') bits.push(`${days || 'config'} day quiet window`)
  else bits.push(days ? `bounded by ${days}d` : 'unbounded')
  return { text: bits.join(' · '), source: SOURCE_WORD[eff.source] ?? eff.source, eff }
})

/** the per-defect override editor (partial; empty = inherit) */
const ovMode = ref<'' | 'manual' | 'occurrence' | 'quietWindow'>('')
const ovN = ref<number | null>(null)
const ovDays = ref<number | null>(null)
const ovSaving = ref(false)

watch(detail, (d) => {
  const ov = d?.defect.resolutionOverride
  ovMode.value = (ov?.mode as typeof ovMode.value) ?? ''
  ovN.value = ov?.n ?? null
  ovDays.value = ov?.withinDays ?? null
})

const ovDirty = computed(() => {
  const ov = detail.value?.defect.resolutionOverride
  return (
    JSON.stringify({ m: ovMode.value, n: ovN.value, d: ovDays.value }) !==
    JSON.stringify({ m: ov?.mode ?? '', n: ov?.n ?? null, d: ov?.withinDays ?? null })
  )
})

async function saveOverride() {
  const d = detail.value?.defect
  if (!d) return
  ovSaving.value = true
  try {
    const body: Record<string, unknown> = {}
    if (ovMode.value) body.mode = ovMode.value
    if (ovN.value !== null) body.n = ovN.value
    if (ovDays.value !== null) body.withinDays = ovDays.value
    await api(`/api/v1/projects/${props.project}/defects/${d.id}/resolution-policy`, {
      method: 'PUT',
      body,
    })
    toast.success('Verification policy set for this defect')
    await reloadDetail()
  } catch (err) {
    toast.error(`Policy not saved: ${(err as Error).message}`)
  } finally {
    ovSaving.value = false
  }
}

async function clearOverride() {
  const d = detail.value?.defect
  if (!d) return
  ovSaving.value = true
  try {
    await api(`/api/v1/projects/${props.project}/defects/${d.id}/resolution-policy`, { method: 'DELETE' })
    toast.success('This defect inherits the project policy again')
    await reloadDetail()
  } catch (err) {
    toast.error(`Policy not cleared: ${(err as Error).message}`)
  } finally {
    ovSaving.value = false
  }
}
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
        :defect="detail.defect"
        :mute-count="muteCount"
        :policy-summary="policySummary"
        @intent="onIntent"
        @mute="muteOpen = true"
        @merge="mergeHint++"
        @copy-link="copyLink"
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

      <!-- provenance: where this defect was born + last seen -->
      <dl
        v-if="provenance"
        class="dfacts"
      >
        <div>
          <dt>Created from</dt>
          <dd>
            <router-link
              class="tor-mono dlink"
              :to="{ name: 'testrun-report', params: { project: project, testrunId: provenance.first.testrunId } }"
              :title="`open the test run that first hit this defect (${provenance.first.testrunId})`"
            >test run {{ shortRunId(provenance.first.testrunId) }}</router-link>
            <span class="dwhen"> · {{ relTime(provenance.first.createdAt) }}</span>
          </dd>
        </div>
        <div>
          <dt>Last found at</dt>
          <dd>
            <router-link
              class="tor-mono dlink"
              :to="{ name: 'testrun-report', params: { project: project, testrunId: provenance.last.testrunId } }"
              :title="`open the most recent test run that hit this defect (${provenance.last.testrunId})`"
            >test run {{ shortRunId(provenance.last.testrunId) }}</router-link>
            <span class="dwhen"> · {{ relTime(provenance.last.createdAt) }}</span>
          </dd>
        </div>
        <div v-if="detail.defect.fingerprint">
          <dt>Fingerprint</dt>
          <dd>
            <!-- FINGERPRINT CHIP (ux-overhaul P2): compact mono chip,
                 truncated by default, full value in the title — never
                 a wall of hash text -->
            <code
              class="fp-chip tor-mono"
              :title="detail.defect.fingerprint"
            >{{ detail.defect.fingerprint }}</code>
          </dd>
        </div>
      </dl>

      <!-- pattern (add-defect-pattern-ui): the signature popover + the
           editor (split preview inside) + merge-two-defects -->
      <section
        class="dpat"
        aria-label="Failure pattern"
        data-testid="defect-pattern"
      >
        <h3>
          Pattern
          <span
            class="pat-chip"
            :class="{ ovr: isOverridden }"
            data-testid="pattern-source-chip"
            :title="isOverridden
              ? 'Human pattern override: overrides match first, computed fingerprints after; the abandoned fingerprint is unclaimed'
              : 'Computed fingerprint matching: message + trace normalized-identical'"
          >{{ isOverridden ? 'override' : 'computed' }}</span>
          <SignaturePopover
            variant="defect"
            :signature="detail.defect.signature"
            :generated="detail.defect.generatedPattern ?? { message: '', trace: '' }"
            :match-source="detail.defect.matchSource"
            :pattern-override="detail.defect.patternOverride"
            :occurrences="detail.occurrences"
            :sample-message="detail.defect.message"
          />
        </h3>
        <PatternEditor
          :project="project"
          :defect="detail.defect"
          :occurrences="detail.occurrences"
          :open-suggestions="queueOpenSuggestions"
          :prefill="patternPrefill"
          :open-hint="editorHint"
          @changed="reloadDetail"
          @prefill-consumed="emit('prefill-consumed')"
          @review-queue="emit('review-queue')"
        />
        <MergeDefects
          :project="project"
          :defect="detail.defect"
          :candidates="mergeCandidates"
          :open-hint="mergeHint"
          @merged="reloadDetail"
        />
      </section>

      <!-- verification: the effective policy badge + per-defect override -->
      <section
        v-if="resolutionSummary"
        class="dres"
        aria-label="Verification policy"
      >
        <h3>
          Verification
          <span
            class="res-badge"
            data-testid="resolution-badge"
            :title="`the effective policy comes from ${resolutionSummary.source}`"
          >{{ resolutionSummary.text }}</span>
          <span class="res-from">via {{ resolutionSummary.source }}</span>
        </h3>
        <p
          v-if="resolutionSummary.eff.exempt"
          class="res-exempt"
          data-testid="resolution-exempt"
        >
          A human reopened this defect: automation never auto-verifies
          it (manual verify or void ends the exemption).
        </p>

        <!-- the per-defect override: partial fields, empty inherits -->
        <div class="res-override">
          <span class="res-ov-label">This defect</span>
          <NSelect
            :value="ovMode || null"
            :options="[
              { label: 'Inherit', value: '' },
              { label: 'Occurrence', value: 'occurrence' },
              { label: 'Manual', value: 'manual' },
              { label: 'Quiet window', value: 'quietWindow' },
            ]"
            size="small"
            style="width: 150px"
            aria-label="Verification mode for this defect"
            data-testid="resolution-override-mode"
            @update:value="(v: string | null) => (ovMode = (v ?? '') as typeof ovMode)"
          />
          <label
            v-if="ovMode !== 'quietWindow' && ovMode !== 'manual'"
            class="res-field"
          >
            N
            <input
              v-model.number="ovN"
              class="res-input tor-nums"
              type="number"
              min="1"
              max="50"
              aria-label="Consecutive green runs for this defect"
            >
          </label>
          <label class="res-field">
            days
            <input
              v-model.number="ovDays"
              class="res-input tor-nums"
              type="number"
              min="0"
              max="3650"
              :aria-label="ovMode === 'quietWindow' ? 'Quiet window days for this defect' : 'Bound in days for this defect (0 = unbounded)'"
            >
          </label>
          <button
            class="btn"
            type="button"
            :disabled="ovSaving || !ovDirty"
            data-testid="resolution-override-save"
            @click="saveOverride"
          >
            Save
          </button>
          <button
            v-if="detail.defect.resolutionOverride"
            class="btn ghost"
            type="button"
            :disabled="ovSaving"
            @click="clearOverride"
          >
            Clear
          </button>
        </div>
      </section>

      <!-- per-testrun health: red = this defect's results, green = the rest -->
      <section
        class="druns"
        aria-label="Affected test runs"
      >
        <h3>
          Test runs
          <span class="tor-nums">{{ runHealth.length }}</span>
          <span
            class="h3-note"
            title="Runs that still retain this defect's occurrences; older ones may have been retention-pruned"
          >recent, retaining</span>
        </h3>
        <p
          v-if="!runHealth.length"
          class="dnote"
        >
          No retained occurrences for this defect.
        </p>
        <ul
          v-else
          class="drun-rows"
        >
          <li
            v-for="h in runHealth"
            :key="h.testrunId"
            class="drun"
          >
            <router-link
              class="tor-mono dlink"
              :to="{ name: 'testrun-report', params: { project: project, testrunId: h.testrunId } }"
              :title="`open test run ${h.testrunId}`"
            >{{ shortRunId(h.testrunId) }}</router-link>
            <span
              class="hbar"
              :title="`${h.red} with this defect${h.total !== null ? ` of ${h.total} results` : ''}`"
            >
              <span
                class="hseg red"
                :style="{ width: h.total ? ((h.red / h.total) * 100).toFixed(1) + '%' : '100%' }"
              />
              <span
                v-if="h.green"
                class="hseg green"
                :style="{ width: h.total ? ((h.green / h.total) * 100).toFixed(1) + '%' : '0%' }"
              />
            </span>
            <span class="tor-nums dcounts">{{ h.red }}<template v-if="h.total !== null">
              / {{ h.total }}
            </template></span>
            <span class="dwhen">{{ relTime(h.lastAt) }}</span>
          </li>
        </ul>
      </section>

      <DefectCasesSection
        :project="project"
        :links="detail.links"
        :mutes="detail.mutes"
        @link="linkCase"
        @unlink="unlinkCase"
      />
    </template>
  </aside>
</template>

<style scoped>
.detail {
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-pane);
  background: var(--color-bg-primary);
  padding: var(--tor-space-3) var(--tor-space-4);
  min-width: 0;
  box-shadow: var(--tor-shadow-sm);
}
.dnote {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.dlink {
  color: var(--color-link-text);
  text-decoration: none;
}
.dlink:hover {
  text-decoration: underline;
}
.dwhen {
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
}
.dfacts {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: var(--tor-space-2) var(--tor-space-4);
  margin: var(--tor-space-3) 0;
  padding: var(--tor-space-3) 0 0;
  border-top: 1px solid var(--color-border-subtle);
}
.dfacts dt {
  font-size: var(--tor-text-2xs);
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--color-text-muted);
  margin-bottom: 2px;
}
.dfacts dd {
  margin: 0;
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  overflow-wrap: anywhere;
}
/* the fingerprint chip (ux-overhaul P2): compact mono chip, truncated */
.fp-chip {
  display: inline-block;
  max-width: 220px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  vertical-align: middle;
  padding: 1px 8px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-2xs);
}
/* the disambiguating note beside the Test runs count */
.h3-note {
  margin-left: 6px;
  font-size: var(--tor-text-2xs);
  font-weight: 400;
  color: var(--color-text-muted);
  cursor: help;
}
.druns {
  border-top: 1px solid var(--color-border-subtle);
  padding-top: var(--tor-space-3);
  margin-top: var(--tor-space-2);
}
/* verification: the effective-policy badge + override row */
.dres {
  border-top: 1px solid var(--color-border-subtle);
  padding-top: var(--tor-space-3);
  margin-top: var(--tor-space-2);
}
/* pattern (add-defect-pattern-ui): the editor + merge section */
.dpat {
  border-top: 1px solid var(--color-border-subtle);
  padding-top: var(--tor-space-3);
  margin-top: var(--tor-space-2);
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}
.dpat h3 {
  margin: 0;
  font-size: var(--tor-text-xs);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--color-text-muted);
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
.pat-chip {
  padding: 1px 8px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-2xs);
  font-family: var(--tor-font-mono);
  text-transform: none;
  letter-spacing: 0;
  white-space: nowrap;
}
.pat-chip.ovr {
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
}
.dres h3 {
  margin: 0 0 var(--tor-space-2);
  font-size: var(--tor-text-xs);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--color-text-muted);
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}
.res-badge {
  padding: 1px 8px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-2xs);
  font-family: var(--tor-font-mono);
  text-transform: none;
  letter-spacing: 0;
  white-space: nowrap;
}
.res-from {
  font-size: var(--tor-text-2xs);
  font-weight: 400;
  text-transform: none;
  letter-spacing: 0;
  color: var(--color-text-muted);
}
.res-exempt {
  margin: 0 0 var(--tor-space-2);
  padding: var(--tor-space-2) var(--tor-space-3);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
}
.res-override {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  flex-wrap: wrap;
  font-size: var(--tor-text-sm);
}
.res-ov-label {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.res-input {
  height: 28px;
  padding: 0 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
}
.res-input:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.res-field {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.res-input {
  width: 64px;
}
.res-override .btn {
  height: 28px;
  padding: 0 12px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.res-override .btn:disabled {
  opacity: 0.55;
  cursor: default;
}
.res-override .btn.ghost {
  background: none;
}
.druns h3 {
  margin: 0 0 var(--tor-space-2);
  font-size: var(--tor-text-xs);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--color-text-muted);
}
.drun-rows {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
}
.drun {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  padding: 5px 0;
  border-bottom: 1px solid var(--color-border-subtle);
  font-size: var(--tor-text-sm);
}
.drun:last-child {
  border-bottom: 0;
}
.hbar {
  flex: 1;
  min-width: 60px;
  height: 6px;
  border-radius: var(--tor-radius-pill);
  background: var(--color-border-subtle);
  display: flex;
  overflow: hidden;
}
.hseg.red {
  background: var(--tor-seg-failed);
}
.hseg.green {
  background: var(--tor-seg-passed);
}
.dcounts {
  color: var(--color-text-primary);
  font-size: var(--tor-text-xs);
  white-space: nowrap;
}
.t2-copy {
  margin: 0;
  color: var(--tor-diff-text);
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
}
</style>

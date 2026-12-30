<script setup lang="ts">
/**
 * DetectionPolicyForm (openspec add-policy-picker, design.md §4): the
 * project's detection policy (`fingerprint_policy`) edited as a form at
 * the project scope of the settings shell, never raw JSON.
 *
 * THE SHAPE: four InheritableSetting rows (Active types, Matching type,
 * Fallback, Suggestions; `pinnable` is never passed: the chain is fixed
 * and no /source write exists for this key), the carried detectors map
 * and the two formula knobs stated (never edited here), the live
 * sentence, and the actions: Stop overriding (the DELETE of the key;
 * the draft sets nothing and a row is stored).
 *
 * AUTOSAVE (add-ui-page-anatomy task 4.F, design 10: the owner's
 * "Autosave"): the policy is a standing setting, so every change
 * persists at once with no pending state (no Save button, no "unsaved
 * changes" note, no Discard). A change the guard blocks is never
 * written (the issue names why) and writes itself once the guard
 * passes; the Manual switch is a change (it seeds from the effective
 * value and writes); Inherit is a change (a PUT without the field, or
 * nothing to PUT when the draft sets nothing: then Stop overriding is
 * the way). A write is silent on success and moves the stored state to
 * what it sent without a reload (the skeleton never flashes on a
 * change); a refusal is the inline alert with focus moved to it, the
 * row it names marked, the draft kept.
 *
 * THE ROUND-TRIP (D2): the layer is COMPOSED field by field from the
 * draft (a field on Inherit is omitted, never sent as null); the stored
 * detectors map rides through unchanged; the guard blocks before the
 * save, naming the entry; a refusal after the read surfaces inline as
 * the alert with focus moved to it and the row it names marked.
 *
 * THE OLDER SPELLING (D2): a legacy project layer renders as a read-only
 * panel with ONE action, the server-computed rewrite behind a dialog
 * that states what carries over and, per dropped knob, what this project
 * sets today and what answers after. An invalid row is read-only with
 * the server's reason and the two ways out.
 *
 * THE INHERIT PREVIEW IS THE SERVER'S WALK (§4.2): every row's layers
 * are built from the read (`fields.<f>.inherited`), the client never
 * resolves the planes.
 *
 * THE PLUGIN TYPES AND THE TIER-0 NOTE (add-detector-plugin-protocol,
 * design sections 6 and 7): the candidates read's `plugins[]` feeds the
 * Active types rows and the three chain rows (their states, their
 * warnings); its `tier0` object is the read-only note that customs run
 * before this policy and outrank it. Both are additive: an older server
 * sends neither, and the note then states that the count is not reported
 * (its line is always there, so the form never shifts when the read lands).
 *
 * UNDER A COARSE POINTER (openspec fix-touch-floors-settings, lot 2): the
 * help link is 20 px tall and keeps its box; it wears the house's band
 * (`tor-hit`). The panels' heads are h3 under the page's h2 (axe's
 * heading-order). Nothing moves under a fine pointer.
 */
import { computed, nextTick, onMounted, ref, toRaw, watch } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { api } from '@/api/client'
import { getDetectionPolicy, listPolicyCandidates } from '@/api/detectionPolicy'
import type { DetectionPolicyPlane, DetectionPolicyRead, PluginPolicyCandidate, PolicyCandidate, Tier0Descriptor } from '@/api/types'
import { POLICY_GUIDE_ANCHOR } from '@/components/detectors/detectorCopy'
import TorDialog from '@/components/ui/TorDialog.vue'
import TorErrorState from '@/components/ui/TorErrorState.vue'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorMetaLine from '@/components/ui/TorMetaLine.vue'
import TorSkeleton from '@/components/ui/TorSkeleton.vue'
import { docsHref } from '@/docs-links'
import { withFlags } from '@/lib/chromeFlags'
import { canMaintainProject } from '@/lib/collab'
import { errorLine, errorText } from '@/lib/errorText'
import { useErrorCopy } from '@/composables/useErrorCopy'
import { useSpaceNav } from '@/lib/spaceNav'
import { useAuthStore } from '@/stores/auth'
import TorPaneHeader from '@/components/ui/TorPaneHeader.vue'
import { useToastStore } from '@/stores/toast'
import { useWriteQueue } from './autosave'
import DetectionPolicyActiveTypes from './DetectionPolicyActiveTypes.vue'
import DetectionPolicyChain from './DetectionPolicyChain.vue'
import DetectionPolicyIssue from './DetectionPolicyIssue.vue'
import DetectionPolicyInheritedPlugins from './DetectionPolicyInheritedPlugins.vue'
import InheritableSetting from './InheritableSetting.vue'
import type { InheritMode } from './inheritable'
import {
  COPY,
  ROWS,
  anchorWords,
  candidatesOf,
  carriedDetectors,
  composeBody,
  draftIsDirty,
  draftSetsAny,
  emptyDraft,
  fieldLayers,
  focusOnInheritWords,
  guardIssues,
  hasActiveTypeRow,
  isWellFormedType,
  guardNotes,
  legacyLines,
  limitsOf,
  planeWord,
  readDetectionLayer,
  readLegacyLayer,
  refusedEntries,
  rewriteCarriesWords,
  rewritePinLines,
  dropLine,
  pluginEntriesOf,
  pluginsOf,
  isPluginType,
  tier0Facts,
  tier0Of,
  viewOf,
  type PluginNoteContexts,
  type GuardIssue,
  type PolicyDraft,
  type PolicyField,
} from './detectionPolicy'

const props = withDefaults(defineProps<{ project: string; focus?: string }>(), { focus: '' })

const auth = useAuthStore()
const toast = useToastStore()

// ── the load ───────────────────────────────────────────────────────────

const loading = ref(true)
/** the read's failure, kept as THROWN (an ApiError carries its status):
 *  the error rung's copy is derived BY FAILURE KIND through `useErrorCopy`
 *  (fix-error-copy-by-kind-everywhere; a 503 with its own guidance keeps the
 *  guidance as the hint) */
const { failure: loadFailure, copy: loadCopy } = useErrorCopy('Detection policy unavailable')
const read = ref<DetectionPolicyRead | null>(null)
const candidates = ref<PolicyCandidate[]>([])
/** the registered plugin types (the same read's `plugins[]`); empty until it answers */
const plugins = ref<PluginPolicyCandidate[]>([])
/** the customs kind's descriptor (the same read's `tier0`); null when the server sends none */
const tier0 = ref<Tier0Descriptor | null>(null)
const candidatesState = ref<'loading' | 'error' | 'ready'>('loading')
const candidatesError = ref('')
/** the kill switch as the candidates read saw it (null while unknown) */
const runtime = ref<boolean | null>(null)

const settingsPath = computed(() => `/api/v1/projects/${encodeURIComponent(props.project)}/settings`)

async function load(): Promise<void> {
  loading.value = true
  loadFailure.value = null
  try {
    read.value = await getDetectionPolicy(props.project)
    seed()
    alertText.value = ''
    refused.value = []
  } catch (err) {
    read.value = null
    loadFailure.value = err
  } finally {
    loading.value = false
  }
}

async function loadCandidates(): Promise<void> {
  candidatesState.value = 'loading'
  try {
    const res = await listPolicyCandidates(props.project, 'project')
    candidates.value = candidatesOf(res)
    plugins.value = pluginsOf(res)
    tier0.value = tier0Of(res)
    runtime.value = typeof res.runtime === 'boolean' ? res.runtime : null
    candidatesState.value = 'ready'
  } catch (err) {
    candidatesError.value = errorLine(err, 'Not loaded.')
    // a list from an earlier read would state states that may have changed: nothing is known
    plugins.value = []
    tier0.value = null
    candidatesState.value = 'error'
  }
}

onMounted(() => {
  void load()
  void loadCandidates()
})
watch(
  () => props.project,
  () => {
    void load()
    void loadCandidates()
  },
)

// ── the draft ──────────────────────────────────────────────────────────

const draft = ref<PolicyDraft>(emptyDraft())
/** the PUT queue: one write at a time; a change during a write is held and composed when it runs */
const queue = useWriteQueue()
const alertText = ref('')
const refused = ref<string[]>([])
const alertEl = ref<HTMLElement | null>(null)

// raw: the body composer deep-copies the carried map with structuredClone, which a reactive proxy refuses
const storedLayer = computed<Record<string, unknown> | undefined>(() => toRaw(read.value?.stored?.layer))
const dialect = computed(() => read.value?.stored?.dialect ?? 'none')

/** the editor seeds from THIS plane's stored layer (the detection spelling) */
function seed(): void {
  const s = read.value?.stored?.dialect === 'detection' ? readDetectionLayer(read.value.stored.layer) : undefined
  draft.value = s
    ? { enabled: s.enabled, primary: s.primary, fallback: s.fallback, suggest: s.suggest }
    : emptyDraft()
}

/** Manual starts from the EFFECTIVE value (the switch never changes
 *  behavior by itself) and is a change: it writes at once */
function goManual(field: PolicyField): void {
  const fields = read.value?.fields
  if (!fields || !canEdit.value) return
  const eff = fields[field].effective as string | string[]
  setField(field, Array.isArray(eff) ? [...eff] : eff)
}
function goInherit(field: PolicyField): void {
  setField(field, undefined)
}
/** every move of the draft is a change (the chain's and the checklist's
 *  emits land here): written when the gate is open, held when not */
function setField(field: PolicyField, value: string | string[] | undefined): void {
  draft.value = { ...draft.value, [field]: value }
  commit()
}
function onMode(field: PolicyField, mode: InheritMode): void {
  if (mode === 'manual') goManual(field)
}

const modeOf = (field: PolicyField): 'inherit' | 'manual' => (draft.value[field] === undefined ? 'inherit' : 'manual')
const rowDef = (field: PolicyField): { key: string; label: string; hint: string } => {
  const r = ROWS.find((x) => x.field === field)!
  return { key: r.key, label: r.label, hint: r.hint }
}

const canEdit = computed(() => canMaintainProject(auth.profile, props.project))
const limits = computed(() => (read.value ? limitsOf(read.value) : { enabledMax: 16, asyncMax: 8, valueBytesMax: 4096 }))
const view = computed(() => (read.value ? viewOf(draft.value, read.value.fields) : { enabled: [], primary: '', fallback: '', suggest: [] }))
const issues = computed(() =>
  read.value ? guardIssues(draft.value, { limits: limits.value, candidates: candidates.value, candidatesState: candidatesState.value }, storedLayer.value) : [],
)
/** the guard's issues AT THE FIELD (the UI review of round 1, item 2; design 10):
 *  an issue about a row renders inside that row, under its control, which
 *  is marked aria-invalid while it has one; the issues about the whole
 *  policy (`field === 'body'`) stay in the foot list */
const issuesFor = (field: PolicyField): GuardIssue[] => issues.value.filter((i) => i.field === field)
const bodyIssues = computed(() => issues.value.filter((i) => i.field === 'body'))
const notes = computed(() => (read.value ? guardNotes(draft.value, read.value.fields) : []))
const dirty = computed(() => (read.value ? draftIsDirty(draft.value, storedLayer.value) : false))
const setsAny = computed(() => draftSetsAny(draft.value))
const rowStored = computed(() => Boolean(read.value?.stored))
const editable = computed(() => dialect.value === 'detection' || dialect.value === 'none')

/** the write's gate: dirty, clean (no issue), something to send (a field
 *  set, or the carried detectors map alone: design.md §10 item 3), and
 *  the caller may write. A change that passes it writes at once; a change
 *  the guard blocks is held in the draft and writes when the gate opens */
const canWrite = computed(
  () => canEdit.value && editable.value && dirty.value && composeBody(draft.value, storedLayer.value) !== null && issues.value.length === 0,
)
/** Stop overriding: the draft sets nothing and a row is stored */
const showStop = computed(() => canEdit.value && rowStored.value && !setsAny.value)

/** one failed read, one Retry: the one beside the blocking issue wins; the
 *  Inherit line and the checklist group render theirs only without it */
const issueRetry = computed(() => issues.value.some((i) => i.retry))

const layersFor = (field: PolicyField) => (read.value ? fieldLayers(field, read.value, draft.value, candidates.value) : [])
const chainLayers = computed(() => ({ primary: layersFor('primary'), fallback: layersFor('fallback'), suggest: layersFor('suggest') }))
const pluginEntries = computed(() => pluginEntriesOf(draft.value))
/** the tier-0 note's fact line: the active custom patterns (and the highest priority among them once any is active) */
const customsFacts = computed(() => tier0Facts(tier0.value, candidatesState.value))

// ── the inherited active types: their plugin types' state (specs/web-ui-settings, "An inherited value states its plugin types' state") ──

/** the plugin types the INHERITED active set names (nothing once the row is Manual: the checklist states them itself) */
const inheritedEnabled = computed(() => (modeOf('enabled') === 'inherit' ? view.value.enabled.filter(isPluginType) : []))
/** an inherited active row's other hats: the same type can be the effective matching type, or sit on the effective suggestions list */
const inheritedHats = (type: string): PluginNoteContexts => ({ matching: view.value.primary === type, suggestion: view.value.suggest.includes(type) })

// ── the customs: where they are managed (the note's one link, the same project) ──

const route = useRoute()
const { projectParams } = useSpaceNav()
const customsTo = computed(() => ({ name: 'defects', params: projectParams(props.project), query: withFlags(route, {}, { name: 'defects' }) }))

// ── the handoff on Inherit (design.md §10 item 1) ──────────────────────

const formEl = ref<HTMLElement | null>(null)
/** a well-formed focus, on an editor that shows the rows (the older
 *  spelling and the invalid row are read-only panels) */
const wellFocus = computed(() => (props.focus && isWellFormedType(props.focus) && editable.value ? props.focus : ''))
/** the row is on Inherit, so no checklist is mounted: the form says so
 *  itself. A JS type waits for the candidates to decide between this
 *  line and the honest miss. The link never flips the row (R6) */
const focusInheritActive = computed(() => {
  const t = wellFocus.value
  if (!t || !read.value || draft.value.enabled !== undefined) return false
  // a viewer cannot tick anything: the state is said for any well-formed
  // focus, never a verdict on the list
  return !canEdit.value || hasActiveTypeRow(t, candidates.value)
})
const focusInheritText = computed(() => (focusInheritActive.value && read.value ? focusOnInheritWords(wellFocus.value, read.value.fields, canEdit.value) : ''))
const focusInheritMiss = computed(() => {
  const t = wellFocus.value
  if (!t || !canEdit.value || !read.value || draft.value.enabled !== undefined || candidatesState.value !== 'ready') return ''
  return hasActiveTypeRow(t, candidates.value) ? '' : COPY.focusMiss.replace('{type}', t)
})
const focusedOnInherit = ref('')
async function arriveOnInherit(): Promise<void> {
  const t = wellFocus.value
  if (!t || !focusInheritActive.value || !canEdit.value || focusedOnInherit.value === t) return
  await nextTick()
  const el = formEl.value?.querySelector<HTMLElement>(`[data-testid="manual-mode-${rowDef('enabled').key}"]`)
  if (!el || (el as HTMLButtonElement).disabled) return
  focusedOnInherit.value = t
  el.scrollIntoView?.({ block: 'nearest' })
  el.focus({ preventScroll: true })
}
watch([wellFocus, focusInheritActive, canEdit], arriveOnInherit, { flush: 'post', immediate: true })

// ── the stated facts (never edited here) ───────────────────────────────

const carried = computed(() => carriedDetectors(storedLayer.value))
const carriedText = computed(() => (carried.value ? COPY.carried(Object.keys(carried.value).length) : ''))

/** the formula knobs: the current spelling has no field for them. Short
 *  items, the source as its OWN fact (once, when both knobs answer from
 *  the same plane): TorMetaLine items never wrap inside themselves, so a
 *  long "(from …)" tail would clip at the phone tier; between items the
 *  line breaks by itself */
const formulaItems = computed(() => {
  const f = read.value?.fields
  if (!f) return []
  const scoping = `Case scoping: ${f.case_scoped.effective ? 'on' : 'off'}`
  const anchor = `Signature anchor: ${anchorWords(f.signature_anchor.effective)}`
  const src = (p: DetectionPolicyPlane | undefined): string[] => (p === undefined ? [] : [`from ${planeWord(p)}`])
  if (f.case_scoped.source === f.signature_anchor.source) return [scoping, anchor, ...src(f.case_scoped.source)]
  return [scoping, ...src(f.case_scoped.source), anchor, ...src(f.signature_anchor.source)]
})

const ignoredText = (ig: { plane: DetectionPolicyPlane; reason: string }): string =>
  COPY.ignored.replace('{plane}', planeWord(ig.plane)).replace('{reason}', ig.reason)

// ── the older spelling ─────────────────────────────────────────────────

const legacy = computed(() => (dialect.value === 'legacy' && read.value?.stored ? readLegacyLayer(read.value.stored.layer) : null))
const legacyRows = computed(() => (legacy.value ? legacyLines(legacy.value) : []))
const rewriteRecipe = computed(() => {
  const r = read.value?.rewrite
  return r && 'layer' in r ? r : null
})
const rewriteBlocked = computed(() => {
  const r = read.value?.rewrite
  return r && 'blocked' in r ? r.blocked : ''
})
const rewriteOpen = ref(false)
const rewriteBusy = ref(false)
const rewriteError = ref('')
const rewriteCarries = computed(() => (rewriteRecipe.value ? rewriteCarriesWords(rewriteRecipe.value.layer) : ''))
const rewriteDropLines = computed(() => (rewriteRecipe.value ? rewriteRecipe.value.drops.map(dropLine) : []))
/** the pin sentence, only when the rewrite forces the active set */
const rewritePinTexts = computed(() => rewritePinLines(rewriteRecipe.value?.pins))
/** a corrupt plane above is stated with its reason; the project's own
 *  invalid row is said by the read-only panel below (design.md §3.3
 *  item 4 lists it under `ignored` too: said once here, not twice) */
const ignoredAbove = computed(() => read.value?.ignored.filter((ig) => !(ig.plane === 'project' && dialect.value === 'invalid')) ?? [])

async function confirmRewrite(): Promise<void> {
  const recipe = rewriteRecipe.value
  if (!recipe || rewriteBusy.value) return
  rewriteBusy.value = true
  rewriteError.value = ''
  try {
    await api(settingsPath.value, { method: 'PUT', body: { values: { fingerprint_policy: recipe.layer } } })
    toast.success(COPY.rewritten)
    rewriteOpen.value = false
    await load()
  } catch (err) {
    rewriteError.value = errorLine(err, COPY.notSaved)
  } finally {
    rewriteBusy.value = false
  }
}

// ── the writes ─────────────────────────────────────────────────────────

/** every type a row can carry (the entries a refusal may name) */
function knownTypes(): string[] {
  const out = new Set<string>()
  for (const f of ['enabled', 'suggest'] as const) for (const t of draft.value[f] ?? []) out.add(t)
  if (draft.value.primary) out.add(draft.value.primary)
  for (const c of candidates.value) out.add(c.type)
  for (const p of plugins.value) if (typeof p?.type === 'string') out.add(p.type)
  return [...out]
}

async function showRefusal(err: unknown, fallback: string): Promise<void> {
  alertText.value = errorLine(err, fallback)
  refused.value = refusedEntries(errorText(err).message, knownTypes())
  await nextTick()
  alertEl.value?.focus()
}

/** the write: the body composed when it RUNS (a held write carries every
 *  change made meanwhile); silent on success; the stored state moves to
 *  what was sent, in place (the read's own fields need no reload: every
 *  row on Manual reads the draft, the Inherit previews the planes above) */
function write(): void {
  queue.run(async () => {
    if (!canWrite.value || !read.value) return
    const body = composeBody(draft.value, storedLayer.value)
    if (!body) return
    alertText.value = ''
    refused.value = []
    try {
      await api(settingsPath.value, { method: 'PUT', body })
      const layer = (body as { values: { fingerprint_policy: Record<string, unknown> } }).values.fingerprint_policy
      read.value = { ...read.value, stored: { ...(read.value.stored ?? { updatedAt: '', updatedBy: '' }), dialect: 'detection', layer } }
    } catch (err) {
      await showRefusal(err, COPY.notSaved)
    }
  })
}

/** a change of the policy: written when the gate is open; held when the
 *  guard blocks it (the write comes when the guard passes: the watch below) */
function commit(): void {
  if (canWrite.value) write()
}

/** the candidates read landing IS a held change's chance to write: a tick
 *  made while the list was unknown (the guard's issue) writes when the
 *  read answers, and after a Retry. The draft's own moves commit through
 *  setField; this watch never doubles a change's write */
watch([candidatesState, candidates, runtime], () => commit())

const stopOpen = ref(false)
/** the per-detector settings the DELETE would take with the key */
const stopDropsText = computed(() => (carried.value ? COPY.stopDropsMap(Object.keys(carried.value).length, Object.keys(carried.value).join(', ')) : ''))
/** Stop overriding: with a carried map the whole key goes, so it asks first */
function askStop(): void {
  if (!canEdit.value || queue.isBusy()) return
  if (carried.value) stopOpen.value = true
  else void stopOverriding()
}

async function stopOverriding(): Promise<void> {
  stopOpen.value = false
  if (!canEdit.value) return
  queue.run(async () => {
    alertText.value = ''
    try {
      await api(`${settingsPath.value}/fingerprint_policy`, { method: 'DELETE' })
      toast.success(COPY.stopped)
      // the stored row is gone: the read answers without it
      await load()
    } catch (err) {
      await showRefusal(err, COPY.notStopped)
    }
  })
}


/** the help: the guide's own section on the docs origin (through the
 *  registry's resolver), a new tab (the docs-link law) */
const helpHref = docsHref('jsDetectors', POLICY_GUIDE_ANCHOR)
</script>

<template>
  <section
    ref="formEl"
    class="card"
    :aria-label="COPY.cardTitle"
    data-testid="detection-policy-form"
  >
    <div class="card-head">
      <TorPaneHeader
        :level="2"
        inset="none"
        :title="COPY.cardTitle"
        class="topic-head"
        data-testid="detection-policy-title"
      />
      <a
        :href="helpHref"
        target="_blank"
        rel="noopener noreferrer"
        class="help tor-hit"
        data-testid="detection-policy-help"
      >{{ COPY.helpLink }} <TorIcon
        name="external"
        :size="12"
      /></a>
    </div>
    <p class="card-sub">
      {{ COPY.cardIntro }} Every change saves at once.
    </p>

    <TorSkeleton
      v-if="loading"
      shape="lines"
    />
    <TorErrorState
      v-else-if="!read && loadCopy"
      :message="loadCopy.message"
      :guidance="loadCopy.guidance"
      :correlation-id="loadCopy.correlationId"
      data-testid="detection-policy-load-error"
      @retry="load"
    />

    <!-- `v-else-if="read"`, not `v-else`: the rung above is `!read && loadCopy`,
         so the bare else no longer narrows `read` to the loaded policy -->
    <template v-else-if="read">
      <p
        v-if="!canEdit"
        class="dp-note"
        data-testid="detection-policy-readonly"
      >
        {{ COPY.readonlyNote }}
      </p>

      <!-- a corrupt plane above is stated with its reason, never shown as not set -->
      <p
        v-for="ig in ignoredAbove"
        :key="ig.plane"
        class="dp-note"
        :data-testid="`detection-policy-ignored-${ig.plane}`"
      >
        {{ ignoredText(ig) }}
      </p>

      <!-- the invalid row: read-only, the server's reason, the two ways out -->
      <div
        v-if="dialect === 'invalid'"
        class="dp-panel"
        data-testid="detection-policy-invalid"
      >
        <h3 class="dp-panel-title">
          {{ COPY.invalidTitle }}
        </h3>
        <p class="dp-panel-intro">
          {{ COPY.invalidIntro }}
        </p>
        <p
          v-if="read.stored?.error"
          class="dp-reason tor-mono"
          data-testid="detection-policy-invalid-reason"
        >
          {{ read.stored.error }}
        </p>
        <p class="dp-panel-intro">
          {{ COPY.invalidWays }}
        </p>
      </div>

      <!-- the older spelling: read-only until the explicit, server-computed rewrite -->
      <div
        v-else-if="dialect === 'legacy'"
        class="dp-panel"
        data-testid="detection-policy-legacy"
      >
        <h3 class="dp-panel-title">
          {{ COPY.legacyTitle }}
        </h3>
        <p class="dp-panel-intro">
          {{ COPY.legacyIntro }}
        </p>
        <dl class="dp-kv">
          <template
            v-for="line in legacyRows"
            :key="line.key"
          >
            <dt class="tor-mono">
              {{ line.key }}
            </dt>
            <dd>{{ line.text }}</dd>
          </template>
        </dl>
        <button
          v-if="rewriteRecipe && canEdit"
          type="button"
          class="tor-btn primary tor-hit"
          data-testid="detection-policy-rewrite"
          @click="rewriteOpen = true"
        >
          {{ COPY.rewrite }}
        </button>
        <p
          v-else-if="rewriteRecipe"
          class="dp-note"
          data-testid="detection-policy-rewrite-viewer"
        >
          {{ COPY.rewriteMaintainer }}
        </p>
        <p
          v-else-if="rewriteBlocked"
          class="dp-note"
          data-testid="detection-policy-rewrite-blocked"
        >
          {{ COPY.rewriteBlocked.replace('{reason}', rewriteBlocked) }}
        </p>
        <p
          v-else
          class="dp-note"
          data-testid="detection-policy-rewrite-nothing"
        >
          {{ COPY.rewriteNothingMaps }}
        </p>
      </div>

      <template v-else>
        <!-- the carried detectors map and the formula knobs: stated, never edited here -->
        <p
          v-if="carriedText"
          class="dp-note"
          data-testid="detection-policy-carried"
        >
          {{ carriedText }}
        </p>
        <TorMetaLine
          :items="formulaItems"
          class="dp-formula"
          data-testid="detection-policy-formula"
        />

        <!-- the customs run first: the read-only tier-0 note (design section 7).
             A custom pattern is never a policy type, so it is stated here and offered nowhere below -->
        <div
          class="dp-t0"
          data-testid="detection-policy-tier0"
        >
          <p class="dp-t0-lead">
            {{ COPY.tier0Lead }}
            <RouterLink
              :to="customsTo"
              class="dp-verb"
              data-testid="detection-policy-customs-link"
            >{{ COPY.tier0Where }}</RouterLink>{{ COPY.tier0NotHere }}
          </p>
          <TorMetaLine
            :items="customsFacts"
            :aria-busy="candidatesState === 'loading' || undefined"
            class="dp-t0-facts"
            data-testid="detection-policy-tier0-facts"
          />
        </div>

        <!-- E2: the candidates read failed. The checklist repeats the error
             with its Retry once the row is Manual; on Inherit the failure
             would be invisible without this line -->
        <div
          v-if="candidatesState === 'error' && draft.enabled === undefined"
          class="dp-note-row"
        >
          <p
            class="dp-note"
            role="alert"
            data-testid="detection-policy-candidates-error"
          >
            {{ COPY.candidatesFailed }} {{ candidatesError }}
          </p>
          <button
            v-if="!issueRetry"
            type="button"
            class="tor-btn small ghost tor-ring-inset tor-hit"
            data-testid="detection-policy-candidates-retry"
            @click="loadCandidates"
          >
            {{ COPY.retry }}
          </button>
        </div>

        <!-- the handoff's focus while the row is on Inherit: said, the row never flipped -->
        <p
          v-if="focusInheritText"
          class="dp-note"
          data-testid="detection-policy-focus-inherit"
        >
          {{ focusInheritText }}
        </p>
        <p
          v-else-if="focusInheritMiss"
          class="dp-note"
          data-testid="detection-policy-focus-miss"
        >
          {{ focusInheritMiss }}
        </p>

        <!-- Active types -->
        <InheritableSetting
          :def="rowDef('enabled')"
          scope="project"
          :mode="modeOf('enabled')"
          :layers="layersFor('enabled')"
          :can-edit="canEdit"
          @update:mode="onMode('enabled', $event)"
          @reset="goInherit('enabled')"
        >
          <!-- the inherited active set: its plugin types' state, read-only, spliced into the provenance line and stated under it -->
          <template
            v-if="modeOf('enabled') === 'inherit'"
            #value="{ text, mono }"
          >
            <DetectionPolicyInheritedPlugins
              part="value"
              :text="text"
              :mono="mono"
              :types="inheritedEnabled"
              context="active"
              :plugins="plugins"
              :candidates-state="candidatesState"
              :hats="inheritedHats"
            />
          </template>
          <template
            v-if="modeOf('enabled') === 'inherit'"
            #notes
          >
            <DetectionPolicyInheritedPlugins
              part="notes"
              :types="inheritedEnabled"
              context="active"
              :plugins="plugins"
              :candidates-state="candidatesState"
              :hats="inheritedHats"
            />
          </template>
          <DetectionPolicyActiveTypes
            v-if="draft.enabled !== undefined"
            :model-value="draft.enabled"
            :candidates="candidates"
            :plugins="plugins"
            :matching-type="view.primary"
            :suggestions="view.suggest"
            :candidates-state="candidatesState"
            :candidates-error="candidatesError"
            :retry-shown="!issueRetry"
            :notes="notes"
            :runtime="runtime"
            :limits="limits"
            :can-edit="canEdit"
            :focus="focus"
            :warning="read.vocabulary.types.find((t) => t.name === 'assertion_strict')?.warning ?? ''"
            :refused="refused"
            :aria-invalid="issuesFor('enabled').length ? 'true' : undefined"
            @update:model-value="setField('enabled', $event)"
            @retry-candidates="loadCandidates"
          />
          <!-- the guard's issues about this row, at the row (item 2) -->
          <DetectionPolicyIssue
            v-for="(issue, i) in issuesFor('enabled')"
            :key="i"
            :issue="issue"
            @retry="loadCandidates"
          />
        </InheritableSetting>

        <!-- Matching type, Fallback, Suggestions, the sentence -->
        <DetectionPolicyChain
          :draft="draft"
          :layers="chainLayers"
          :view="view"
          :candidates="candidates"
          :plugins="plugins"
          :plugin-entries="pluginEntries"
          :vocabulary="read.vocabulary.types"
          :js-family-confidence="read.vocabulary.jsFamily?.confidence ?? ''"
          :can-edit="canEdit"
          :notes="notes"
          :candidates-state="candidatesState"
          :issues="issues"
          @manual="goManual"
          @reset="goInherit"
          @update="setField"
          @retry-candidates="loadCandidates"
        />

        <!-- the guard: what blocks the write about the WHOLE policy (the
             unresolved candidates, the byte cap); an issue about a row
             renders at that row (item 2) -->
        <ul
          v-if="bodyIssues.length"
          class="dp-issues"
          aria-label="What blocks saving"
          data-testid="detection-policy-issues"
        >
          <li
            v-for="(issue, i) in bodyIssues"
            :key="i"
          >
            <DetectionPolicyIssue
              :issue="issue"
              @retry="loadCandidates"
            />
          </li>
        </ul>

        <!-- a refusal after the read: inline, focused, the row it names marked -->
        <p
          v-if="alertText"
          ref="alertEl"
          class="dp-alert"
          role="alert"
          tabindex="-1"
          data-testid="detection-policy-alert"
        >
          {{ alertText }}
        </p>

        <!-- Stop overriding is the one act that is not a standing setting's
             change (the DELETE of the key); the policy's own changes write
             themselves (design 10), so there is no Save, no unsaved note,
             no Discard -->
        <div
          v-if="canEdit && showStop"
          class="actions"
        >
          <button
            type="button"
            class="tor-btn ghost tor-ring-inset tor-hit"
            :disabled="queue.busy.value"
            data-testid="detection-policy-stop"
            @click="askStop"
          >
            {{ COPY.stopOverriding }}
          </button>
        </div>
      </template>

      <!-- the stop button for the read-only states (the invalid row and the legacy layer) -->
      <div
        v-if="(dialect === 'invalid' || dialect === 'legacy') && (showStop || alertText)"
        class="actions"
      >
        <button
          v-if="showStop"
          type="button"
          class="tor-btn ghost tor-ring-inset tor-hit"
          :disabled="queue.busy.value"
          data-testid="detection-policy-stop"
          @click="askStop"
        >
          {{ COPY.stopOverriding }}
        </button>
        <p
          v-if="alertText"
          ref="alertEl"
          class="dp-alert"
          role="alert"
          tabindex="-1"
          data-testid="detection-policy-alert"
        >
          {{ alertText }}
        </p>
      </div>
    </template>

    <!-- Stop overriding with a carried map: the whole key goes, so it names what it drops -->
    <TorDialog
      :open="stopOpen"
      :title="COPY.stopDialogTitle"
      transient
      :width="520"
      data-testid="detection-policy-stop-dialog"
      @update:open="stopOpen = $event"
    >
      <div class="dp-rw">
        <p class="dp-panel-intro">
          {{ COPY.stopDialogLead }}
        </p>
        <p class="dp-panel-intro">
          {{ stopDropsText }}
        </p>
      </div>
      <template #footer>
        <button
          type="button"
          class="tor-btn ghost tor-ring-inset tor-hit"
          data-testid="detection-policy-stop-cancel"
          @click="stopOpen = false"
        >
          {{ COPY.cancel }}
        </button>
        <button
          type="button"
          class="tor-btn primary tor-hit"
          data-testid="detection-policy-stop-ok"
          @click="stopOverriding"
        >
          {{ COPY.stopOverriding }}
        </button>
      </template>
    </TorDialog>

    <!-- the rewrite's confirmation: what carries over, what this project stops setting -->
    <TorDialog
      :open="rewriteOpen"
      :title="COPY.rewriteDialogTitle"
      transient
      :width="560"
      data-testid="detection-policy-rewrite-dialog"
      @update:open="rewriteOpen = $event"
    >
      <div class="dp-rw">
        <p class="dp-panel-intro">
          {{ COPY.rewriteLead }}
        </p>
        <p class="dp-panel-intro">
          {{ COPY.rewriteCarries.replace('{list}', rewriteCarries) }}
        </p>
        <p
          v-for="line in rewritePinTexts"
          :key="line"
          class="dp-panel-intro"
          data-testid="detection-policy-rewrite-pin"
        >
          {{ line }}
        </p>
        <template v-if="rewriteDropLines.length">
          <h3 class="dp-panel-title">
            {{ COPY.rewriteDropsTitle }}
          </h3>
          <ul class="dp-drops">
            <li
              v-for="line in rewriteDropLines"
              :key="line"
            >
              {{ line }}
            </li>
          </ul>
        </template>
        <p
          v-if="rewriteError"
          class="dp-alert"
          role="alert"
          data-testid="detection-policy-rewrite-error"
        >
          {{ rewriteError }}
        </p>
      </div>
      <template #footer>
        <button
          type="button"
          class="tor-btn ghost tor-ring-inset tor-hit"
          :disabled="rewriteBusy"
          data-testid="detection-policy-rewrite-cancel"
          @click="rewriteOpen = false"
        >
          {{ COPY.cancel }}
        </button>
        <button
          type="button"
          class="tor-btn primary tor-hit"
          :disabled="rewriteBusy"
          data-testid="detection-policy-rewrite-ok"
          @click="confirmRewrite"
        >
          {{ COPY.rewriteConfirm }}
        </button>
      </template>
    </TorDialog>
  </section>
</template>

<script lang="ts">
export default { name: 'DetectionPolicyForm' }
</script>

<style scoped>
.card {
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
  padding: var(--tor-space-4);
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
  box-shadow: var(--tor-shadow-sm);
}
.card-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: var(--tor-space-3);
  flex-wrap: wrap;
}
.card-sub {
  margin: 2px 0 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
  max-width: 72ch;
}
.help {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  flex: none;
  font-size: var(--tor-text-xs);
  white-space: nowrap;
}

.dp-note {
  margin: 0;
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
  color: var(--color-text-muted);
  max-width: 72ch;
}
.dp-note-row {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--tor-space-2);
}
.dp-formula {
  display: block;
}
/* the tier-0 note: what runs before this policy. The sentence box's
   grammar (a dashed, recessed fact), so the two bracket the editor:
   what runs before it, and what it does */
.dp-t0 {
  display: flex;
  flex-direction: column;
  gap: 2px;
  max-width: 72ch;
  padding: var(--tor-space-2) var(--tor-space-3);
  border: 1px dashed var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-canvas);
}
.dp-t0-lead {
  margin: 0;
  font-size: var(--tor-text-sm);
  line-height: var(--tor-lh-body);
  color: var(--color-text-primary);
}
/* where the customs are managed: the one link of the note (the empty-state verb's anatomy) */
.dp-t0-lead .dp-verb {
  color: var(--color-link-text);
  text-underline-offset: 3px;
}
/* the fact line holds its one line while the count loads, so the form
   never shifts when the read lands (zero included: it reads zero) */
.dp-t0-facts {
  display: block;
  min-height: calc(var(--tor-text-sm) * var(--tor-lh-body));
}

/* the read-only panels (the older spelling, the invalid row) */
.dp-panel {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: var(--tor-space-2);
  padding: var(--tor-space-3);
  border: 1px dashed var(--color-border-default);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-raised);
}
.dp-panel-title {
  margin: 0;
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-primary);
}
.dp-panel-intro {
  margin: 0;
  font-size: var(--tor-text-sm);
  line-height: var(--tor-lh-body);
  color: var(--color-text-secondary);
  max-width: 68ch;
}
.dp-reason {
  margin: 0;
  padding: var(--tor-space-1) var(--tor-space-2);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font-size: var(--tor-text-xs);
  overflow-wrap: anywhere;
}
.dp-kv {
  margin: 0;
  display: grid;
  grid-template-columns: auto 1fr;
  gap: 2px var(--tor-space-4);
  font-size: var(--tor-text-sm);
}
.dp-kv dt {
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
}
.dp-kv dd {
  margin: 0;
  color: var(--color-text-primary);
}

.dp-issues {
  margin: 0;
  padding-left: 1.25em;
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
  color: var(--color-intent-danger-text);
  max-width: 72ch;
}
/* each issue's line (the text beside its Retry) is DetectionPolicyIssue's
   own; in the list the items carry no gap of their own (the list's pitch) */
.dp-issues .dp-issue {
  margin: 0;
}
.dp-alert {
  margin: 0;
  padding: var(--tor-space-2) var(--tor-space-3);
  border: 1px solid var(--color-intent-danger-border);
  border-radius: var(--tor-radius-control);
  background: var(--color-intent-danger-bg-subtle);
  color: var(--color-intent-danger-text);
  font-size: var(--tor-text-sm);
  line-height: var(--tor-lh-body);
  overflow-wrap: anywhere;
}

.actions {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--tor-space-2);
  border-top: 1px solid var(--color-border-subtle);
  padding-top: var(--tor-space-3);
}

.dp-rw {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}
.dp-drops {
  margin: 0;
  padding-left: 1.25em;
  font-size: var(--tor-text-sm);
  line-height: var(--tor-lh-body);
  color: var(--color-text-primary);
}

@media (max-width: 640px) {
  .card-head {
    flex-direction: column;
  }
  .dp-kv {
    grid-template-columns: 1fr;
  }
  /* the formula facts are longer than TorMetaLine's short-fact contract:
     its spans carry no break opportunity, so at the phone tier the line
     clipped at the pane edge (seen at 390). Under THIS surface's scope
     the items may wrap inside themselves; the separator law stays the
     primitive's (no typed mid-dot here) */
  .dp-formula :deep(.tor-meta-item) {
    white-space: normal;
    overflow-wrap: anywhere;
  }
}
</style>

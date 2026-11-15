<script setup lang="ts">
/**
 * ResolutionPolicyForm (add-resolution-policies): the defect-verification
 * policy editor for the settings plane's Defects topic —
 *
 *   scope=project  one InheritableSetting row: Inherit (the global
 *                  plane answers) vs Manual (a stored project layer);
 *                  the editor writes the PARTIAL resolution_policy KV
 *                  (absent fields keep inheriting).
 *   scope=global   the root plane's editor (no selector): the stored
 *                  triage.resolution row, validated server-side.
 *
 * The effective line states the resolved mode + N + bound with the
 * plane that answered (the provenance badge's settings-side twin).
 */
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { api } from '@/api/client'
import { failText } from '@/lib/errorText'
import { useToastStore } from '@/stores/toast'
import InheritableSetting from './InheritableSetting.vue'
import { radioKeyNav } from './rovingRadio'
import type { EffectiveResolution, ResolutionPolicy } from '@/api/types'
import type { InheritLayer, InheritMode } from './inheritable'

const props = defineProps<{ scope: 'global' | 'project'; project?: string }>()

const toast = useToastStore()
const loading = ref(true)
const saving = ref(false)

/** the editor's working copy (partial; null fields = not overridden here) */
const mode = ref<'manual' | 'occurrence' | 'quietWindow' | ''>('')
const n = ref<number | null>(null)
const withinDays = ref<number | null>(null)
/** what each plane stores + the resolved answer (loaded state) */
const eff = ref<EffectiveResolution | null>(null)
const globalRow = ref<{ set: boolean; policy: ResolutionPolicy } | null>(null)

const MODES: { value: 'manual' | 'occurrence' | 'quietWindow'; label: string; hint: string }[] = [
  { value: 'occurrence', label: 'Occurrence', hint: 'N consecutive green runs (or clean scope-matching runs) after fixed_at verify; the default.' },
  { value: 'manual', label: 'Manual', hint: 'Never auto-verify: fixed to verified needs a human action.' },
  { value: 'quietWindow', label: 'Quiet window', hint: 'The legacy rule: no matching failure for D days verifies (linked cases: all green after fixed_at).' },
]

const isProject = computed(() => props.scope === 'project')

/** does THIS plane store a layer? */
const hasStored = computed(() => {
  if (isProject.value) return Boolean(eff.value?.layers?.project)
  return Boolean(globalRow.value?.set)
})
const groupingMode = computed<InheritMode>(() => (hasStored.value || manualDraft.value ? 'manual' : 'inherit'))
const manualDraft = ref(false)

/** the resolution chain for the InheritableSetting preview */
const layers = computed<InheritLayer[]>(() => {
  const chain: InheritLayer[] = [
    {
      plane: 'default',
      set: true,
      value: 'occurrence',
      display: 'Occurrence · N=3 · unbounded',
    },
  ]
  if (globalRow.value?.set) {
    chain.push({ plane: 'global', set: true, value: '', display: policyText(globalRow.value.policy) })
  } else {
    chain.push({ plane: 'global', set: false, value: '' })
  }
  if (isProject.value) {
    const stored = eff.value?.layers?.project
    chain.push({ plane: 'project', set: Boolean(stored), value: '', display: stored ? policyText(stored) : '' })
  }
  return chain
})

function policyText(p: Partial<ResolutionPolicy>): string {
  const parts: string[] = []
  parts.push(p.mode ?? 'occurrence')
  if (p.mode === undefined || p.mode === 'occurrence') parts.push(`N=${p.n ?? 3}`)
  const days = p.withinDays ?? 0
  if (p.mode === 'quietWindow') parts.push(days > 0 ? `${days} day window` : 'config window')
  else parts.push(days > 0 ? `bounded by ${days} days` : 'unbounded')
  return parts.join(' · ')
}

async function load() {
  loading.value = true
  manualDraft.value = false
  try {
    const [effRes, globRes] = await Promise.all([
      isProject.value && props.project
        ? api<{ data: EffectiveResolution }>(
            `/api/v1/projects/${encodeURIComponent(props.project)}/defects/resolution-policy`,
          )
        : Promise.resolve(null),
      api<{ data: { set: boolean; policy: ResolutionPolicy } }>('/api/v1/admin/triage/resolution-policy').catch(() => null),
    ])
    if (effRes) eff.value = effRes.data
    if (globRes) globalRow.value = globRes.data
    // seed the editor from THIS plane's stored layer
    const stored = isProject.value ? eff.value?.layers?.project : globalRow.value?.set ? globalRow.value.policy : undefined
    mode.value = stored?.mode ?? ''
    n.value = stored?.n ?? null
    withinDays.value = stored?.withinDays ?? null
  } finally {
    loading.value = false
  }
}

onMounted(load)
watch(() => props.project, load)

const dirty = computed(() => {
  const stored = isProject.value ? eff.value?.layers?.project : globalRow.value?.set ? globalRow.value.policy : undefined
  const now = { mode: mode.value, n: n.value, withinDays: withinDays.value }
  const before = { mode: stored?.mode ?? '', n: stored?.n ?? null, withinDays: stored?.withinDays ?? null }
  return JSON.stringify(now) !== JSON.stringify(before)
})

/** the write body: only the fields THIS plane overrides */
function policyBody(): ResolutionPolicy {
  const body: ResolutionPolicy = {}
  if (mode.value) body.mode = mode.value
  if (n.value !== null) body.n = n.value
  if (withinDays.value !== null) body.withinDays = withinDays.value
  return body
}

async function save() {
  saving.value = true
  try {
    if (isProject.value && props.project) {
      await api(`/api/v1/projects/${encodeURIComponent(props.project)}/settings`, {
        method: 'PUT',
        body: { values: { resolution_policy: policyBody() } },
      })
      toast.success('Defect verification policy saved for this project')
    } else {
      await api('/api/v1/admin/triage/resolution-policy', { method: 'PUT', body: policyBody() })
      toast.success('Global defect verification policy saved')
    }
    await load()
  } catch (err) {
    toast.error(failText('Policy not saved', err))
  } finally {
    saving.value = false
  }
}

async function resetToInherit() {
  if (!isProject.value || !props.project) return
  if (!hasStored.value) {
    manualDraft.value = false
    await load()
    return
  }
  saving.value = true
  try {
    await api(`/api/v1/projects/${encodeURIComponent(props.project)}/settings/resolution_policy`, { method: 'DELETE' })
    manualDraft.value = false
    toast.success('This project inherits the global policy again')
    await load()
  } catch (err) {
    toast.error(failText('Policy not reset', err))
  } finally {
    saving.value = false
  }
}

function onMode(m: InheritMode) {
  if (m === 'manual') manualDraft.value = true
}

/** the mode radio's roving keyboard (arrows cycle, Home/End jump) */
const modeRowEl = ref<HTMLElement | null>(null)
const modeValue = computed(() => mode.value || 'occurrence')
function onModeKey(e: KeyboardEvent) {
  const next = radioKeyNav(
    e.key,
    MODES.map((m) => ({ value: m.value })),
    modeValue.value,
  )
  if (next === undefined) return
  e.preventDefault()
  mode.value = next
  nextTick(() => modeRowEl.value?.querySelector<HTMLButtonElement>(`[data-mode="${next}"]`)?.focus())
}

const nInput = ref<HTMLInputElement | null>(null)
function clampN() {
  if (nInput.value) {
    const v = Number(nInput.value.value)
    n.value = Number.isFinite(v) && v >= 1 ? Math.min(50, Math.round(v)) : null
  }
}
const dInput = ref<HTMLInputElement | null>(null)
function clampDays() {
  if (dInput.value) {
    const v = Number(dInput.value.value)
    withinDays.value = Number.isFinite(v) && v > 0 ? Math.min(3650, Math.round(v)) : 0
  }
}

/** the global plane's would-be answer under the editor's current state
 * (the effective line under the root editor) */
const globalEffText = computed(() =>
  policyText({
    mode: mode.value === '' ? undefined : mode.value,
    n: n.value ?? undefined,
    withinDays: withinDays.value ?? undefined,
  }),
)
</script>

<template>
  <section
    class="card"
    aria-label="Defect verification policy"
    data-testid="resolution-policy-form"
  >
    <header class="card-head">
      <div>
        <h3>Defect verification</h3>
        <p class="card-sub">
          How a defect marked fixed reaches verified. Absent fields inherit
          the plane above{{ isProject ? '' : '; the built-in default answers below the global plane' }}.
        </p>
      </div>
    </header>

    <LoadingSkeleton v-if="loading" />
    <template v-else>
      <InheritableSetting
        v-if="isProject"
        :def="{
          key: 'resolution_policy',
          label: 'Verification rule',
          hint: 'occurrence counts N consecutive green runs of the linked cases (scope defects: N clean scope-matching runs) after fixed_at; a withinDays bound surfaces unfinished verifications to the triage queue instead of silently waiting.',
        }"
        :scope="isProject ? 'project' : 'global'"
        :mode="groupingMode"
        :layers="layers"
        @update:mode="onMode"
        @reset="resetToInherit"
      >
        <!-- the per-plane editor (slot) -->
        <div
          ref="modeRowEl"
          class="mode-row"
          role="radiogroup"
          aria-label="Verification mode"
          @keydown="onModeKey"
        >
          <button
            v-for="m in MODES"
            :key="m.value"
            type="button"
            role="radio"
            class="mode"
            :class="{ on: modeValue === m.value, ghost: mode === '' }"
            :aria-checked="modeValue === m.value"
            :tabindex="modeValue === m.value ? 0 : -1"
            :title="m.hint"
            :data-mode="m.value"
            :data-testid="`resolution-mode-${m.value}`"
            @click="mode = m.value"
          >
            {{ m.label }}
          </button>
        </div>
        <p class="mode-hint">
          {{ MODES.find((m) => m.value === modeValue)?.hint }}
        </p>

        <div
          v-if="modeValue === 'occurrence' || mode === ''"
          class="field"
        >
          <label for="resolution-n">Consecutive green runs (N)</label>
          <input
            id="resolution-n"
            ref="nInput"
            class="input tor-nums"
            type="number"
            min="1"
            max="50"
            :value="n ?? 3"
            :aria-label="mode === '' ? 'N when this plane does not override it (inherits)' : 'Consecutive green runs required to verify'"
            data-testid="resolution-n"
            @change="clampN"
          >
        </div>
        <div class="field">
          <label for="resolution-days">{{ modeValue === 'quietWindow' ? 'Quiet window (days)' : 'Bound (days, 0 = unbounded)' }}</label>
          <input
            id="resolution-days"
            ref="dInput"
            class="input tor-nums"
            type="number"
            min="0"
            max="3650"
            :value="withinDays ?? 0"
            :title="modeValue === 'quietWindow' ? 'How long without a matching failure before verified' : 'When the bound passes without N green runs, the defect surfaces in the triage queue for a human decision'"
            data-testid="resolution-within-days"
            @change="clampDays"
          >
        </div>
      </InheritableSetting>

      <!-- global scope: the plain editor (no selector — root plane) -->
      <div
        v-else
        class="global-editor"
      >
        <div
          ref="modeRowEl"
          class="mode-row"
          role="radiogroup"
          aria-label="Verification mode"
          @keydown="onModeKey"
        >
          <button
            v-for="m in MODES"
            :key="m.value"
            type="button"
            role="radio"
            class="mode"
            :class="{ on: modeValue === m.value }"
            :aria-checked="modeValue === m.value"
            :tabindex="modeValue === m.value ? 0 : -1"
            :title="m.hint"
            :data-mode="m.value"
            :data-testid="`resolution-mode-${m.value}`"
            @click="mode = m.value"
          >
            {{ m.label }}
          </button>
        </div>
        <p class="mode-hint">
          {{ MODES.find((m) => m.value === modeValue)?.hint }}
        </p>
        <div class="field">
          <label for="resolution-n">Consecutive green runs (N)</label>
          <input
            id="resolution-n"
            ref="nInput"
            class="input tor-nums"
            type="number"
            min="1"
            max="50"
            :value="n ?? 3"
            data-testid="resolution-n"
            @change="clampN"
          >
        </div>
        <div class="field">
          <label for="resolution-days">{{ modeValue === 'quietWindow' ? 'Quiet window (days)' : 'Bound (days, 0 = unbounded)' }}</label>
          <input
            id="resolution-days"
            ref="dInput"
            class="input tor-nums"
            type="number"
            min="0"
            max="3650"
            :value="withinDays ?? 0"
            data-testid="resolution-within-days"
            @change="clampDays"
          >
        </div>
        <p class="eff-line">
          Effective everywhere without a tighter layer:
          <span class="tor-mono">{{ globalEffText }}</span>
        </p>
      </div>

      <div class="actions">
        <button
          class="btn primary"
          type="button"
          :disabled="saving || !dirty"
          data-testid="resolution-save"
          @click="save"
        >
          {{ saving ? 'Saving…' : 'Save' }}
        </button>
        <span
          v-if="dirty"
          class="dirty-note"
        >unsaved changes</span>
      </div>
    </template>
  </section>
</template>

<script lang="ts">
import LoadingSkeleton from '@/components/LoadingSkeleton.vue'
export default { name: 'ResolutionPolicyForm', components: { LoadingSkeleton } }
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
.card-head h3 {
  margin: 0;
  font-size: var(--tor-text-md);
  font-weight: 600;
}
.card-sub {
  margin: 2px 0 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
  max-width: 72ch;
}

/* the mode segmented control (one shape across the settings plane) */
.mode-row {
  display: inline-flex;
  gap: 2px;
  padding: 2px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  width: fit-content;
}
.mode {
  padding: 3px 12px;
  border: none;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  line-height: 18px;
  cursor: pointer;
  white-space: nowrap;
  transition: background-color var(--tor-motion-fast) var(--tor-ease-out),
    color var(--tor-motion-fast) var(--tor-ease-out);
}
.mode:hover {
  color: var(--color-text-primary);
}
.mode.on {
  background: var(--color-nav-item-bg-active);
  color: var(--color-nav-item-text-active);
  font-weight: 500;
}
/* inherited (not overridden here): the checked state reads hollow */
.mode.ghost.on {
  background: none;
  color: var(--color-text-secondary);
  box-shadow: inset 0 0 0 1px var(--color-border-default);
}
.mode:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.mode-hint {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  max-width: 64ch;
}

.field {
  display: flex;
  flex-direction: column;
  gap: 3px;
  max-width: 320px;
}
.field label {
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
}
.input {
  height: 28px;
  padding: 0 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
}
.input:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}

.global-editor {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
}
.eff-line {
  margin: 0;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.eff-line .tor-mono {
  color: var(--color-text-secondary);
}

.actions {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  border-top: 1px solid var(--color-border-subtle);
  padding-top: var(--tor-space-3);
}
.btn {
  height: 28px;
  padding: 0 14px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.btn.primary {
  background: var(--color-intent-primary-bg);
  border-color: var(--color-intent-primary-bg);
  /* the on-bg ink (fix-b2-tokens B2-02): -text on the fill measured
   * 1.36:1 light / 1.42:1 dark — a near-invisible label on a primary
   * action; every other .primary pairs -bg with -on-bg */
  color: var(--color-intent-primary-on-bg);
}
.btn:disabled {
  opacity: 0.55;
  cursor: default;
}
.btn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.dirty-note {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
</style>

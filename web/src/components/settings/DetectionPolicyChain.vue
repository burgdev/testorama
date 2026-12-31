<script setup lang="ts">
/**
 * DetectionPolicyChain (openspec add-policy-picker, design.md §4.3, D3):
 * the three rows after Active types, each an InheritableSetting row with
 * its own editor, plus the live sentence of what the policy does.
 *
 * THE PER-ROLE VOCABULARIES (D3, the server's law mirrored):
 *  - Matching type (`primary`): auto, the five windows, every JS
 *    candidate (ticked or not), the typed plugin entries. NEVER message.
 *  - Fallback (`fallback`): ONLY the four built-in windows. Never auto,
 *    never assertion_strict, never an async name.
 *  - Suggestions (`suggest`): an ORDERED list of message and plugin
 *    types, moved up and down, removed; the first hit by list order wins.
 *    NEVER a window, NEVER a js type (a JS detector is a matching type).
 *
 * The selects are NSelect (the house law: a native select's popover
 * ignores the app theme). The list is a TransitionGroup over the
 * styleguide's FLIP reorder preset (`tor-move`): a move is seen,
 * transform only, and reduced motion re-steps it. The sentence is
 * composed from the DRAFT (fields on Inherit take the server's inherited
 * answer), announced politely.
 *
 * THE PLUGIN TYPES (add-detector-plugin-protocol, design section 6):
 * every REGISTERED plugin type is offered by its role, whatever its
 * state (the policy names intent and the fallback is declared): the
 * matching type takes the `primary` ones, Suggestions the `suggest`
 * ones with their declared confidence, and the fallback never a plugin
 * type. Each shows its state chip and, while it is not served, the note
 * on what matching does meanwhile; the plugin's own warning renders
 * wherever the type is enabled (untrusted text, escaped). The typed
 * "Add a plugin type" entry stays for names no loaded plugin owns:
 * unregistered once the candidates are in, unresolved until then.
 *
 * THE GUARD'S ISSUES AT THE FIELD (add-ui-page-anatomy task 4.F, the UI
 * review of round 1, item 2; design 10): the form's guard names the
 * field each issue is about; each row renders its own issues inside its
 * InheritableSetting body, directly under its control, and the control
 * is marked aria-invalid while it has one (on the component's root, the
 * element its testid names: these selects are not filterable, so Naive
 * renders no inner input to carry it further). The issues about the whole
 * policy stay in the form's foot list.
 */
import { computed, ref } from 'vue'
import { NSelect, type SelectOption } from 'naive-ui'
import type { DetectionTypeVocab, PluginPolicyCandidate, PolicyCandidate } from '@/api/types'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorInlineForm from '@/components/ui/TorInlineForm.vue'
import DetectionPolicyInheritedPlugins from './DetectionPolicyInheritedPlugins.vue'
import DetectionPolicyIssue from './DetectionPolicyIssue.vue'
import DetectionPolicyStateChip from './DetectionPolicyStateChip.vue'
import InheritableSetting from './InheritableSetting.vue'
import type { InheritLayer } from './inheritable'
import {
  AUTO,
  BUILTIN_WINDOWS,
  COPY,
  FALLBACK_WINDOWS,
  MESSAGE,
  PLUGIN_PREFIX,
  ROWS,
  WORDS,
  isJsType,
  isPluginType,
  pluginConfidence,
  pluginIdProblem,
  pluginProducerId,
  pluginRowOf,
  pluginRowsOf,
  pluginOwnershipNote,
  pluginStateNote,
  pluginTypesOfRole,
  pluginUnresolvedNote,
  pluginWarning,
  declaredConfidence,
  optionLabel,
  policySentence,
  windowWords,
  type ChainField,
  type GuardIssue,
  type GuardNote,
  type PluginRow,
  type PolicyDraft,
  type PolicyView,
} from './detectionPolicy'

const props = withDefaults(
  defineProps<{
    draft: PolicyDraft
    /** the resolution chain per field (the form builds them from the read) */
    layers: Record<ChainField, InheritLayer[]>
    /** the draft-resolved values (the sentence) */
    view: PolicyView
    candidates: PolicyCandidate[]
    /** the typed plugin entries the draft spells (offered by every role that takes them) */
    pluginEntries: string[]
    /** the registered plugin types (the candidates read's `plugins[]`) */
    plugins?: PluginPolicyCandidate[]
    vocabulary: DetectionTypeVocab[] | undefined
    /** the JS family's declared confidence (the read's vocabulary) */
    jsFamilyConfidence: string
    canEdit?: boolean
    /** the notes that never block (§4.4); the async matching type's renders here */
    notes?: GuardNote[]
    /** the candidates read's state: a stored JS matching type is only
     *  called orphaned once the list is in (design.md §10 items 2 and 6) */
    candidatesState?: 'loading' | 'error' | 'ready'
    /** the guard's issues, about the draft as it stands (the form computes
     *  them): each row renders the ones naming its field at its field */
    issues?: GuardIssue[]
  }>(),
  { canEdit: true, notes: () => [], candidatesState: 'ready', plugins: () => [], issues: () => [] },
)

const emit = defineEmits<{
  /** the row flipped to Manual: the form seeds the value from the effective answer */
  manual: [field: ChainField]
  /** the row flipped to Inherit: the form unsets the field in the draft */
  reset: [field: ChainField]
  /** the editor's value changed */
  update: [field: ChainField, value: string | string[]]
  /** the Retry on an issue at one of the rows (the failed candidates read) */
  'retry-candidates': []
}>()

const rowDef = (field: ChainField): { key: string; label: string; hint: string } => {
  const r = ROWS.find((x) => x.field === field)!
  return { key: r.key, label: r.label, hint: r.hint }
}
const modeOf = (field: ChainField): 'inherit' | 'manual' => (props.draft[field] === undefined ? 'inherit' : 'manual')

/** the guard's issues about one row: rendered at the row, under its control */
const issuesFor = (field: ChainField): GuardIssue[] => props.issues.filter((i) => i.field === field)
/** a control with an issue is marked invalid: the mark on the component's
 *  root (the element its testid names) while the row has an issue */
const invalid = (field: ChainField): Record<string, string> | undefined => (issuesFor(field).length ? { 'aria-invalid': 'true' } : undefined)

function onMode(field: ChainField, mode: 'inherit' | 'pinned' | 'manual'): void {
  if (mode === 'manual') emit('manual', field)
}

// ── matching type ──────────────────────────────────────────────────────

/** the registered plugin types, one row each, once the candidates read answered */
const pluginRows = computed(() => pluginRowsOf(props.plugins, props.candidatesState))

/** auto first, then the five windows, the candidates (ticked or not),
 *  the registered plugin types whose role is primary, the typed plugin
 *  entries; a type is offered once whatever lists it */
const primaryOptions = computed<SelectOption[]>(() => {
  const js = props.candidates.map((c) => c.type)
  const registered = pluginTypesOfRole(pluginRows.value, 'primary')
  const types = [...new Set([AUTO, ...BUILTIN_WINDOWS, ...js, ...registered, ...props.pluginEntries])]
  const out = types.map((t) => ({ label: optionLabel(t, props.candidates, pluginRows.value), value: t }))
  // a stored JS matching type no candidate answers keeps ONE named option,
  // right after the candidates, never a raw value (design.md §10 item 6);
  // its words follow the candidates read
  const p = props.draft.primary
  if (p && isJsType(p) && !types.includes(p)) {
    const word = props.candidatesState === 'loading' ? WORDS.checking : props.candidatesState === 'error' ? WORDS.unchecked : WORDS.orphanOption
    out.splice(1 + BUILTIN_WINDOWS.length + js.length, 0, { label: `${p} (${word})`, value: p })
  }
  return out
})

function pickPrimary(v: string | null): void {
  emit('update', 'primary', v ?? '')
}

const asyncPrimaryNote = computed(() => props.notes.find((n) => n.kind === 'async-primary')?.message ?? '')

/** the chosen matching type when it is a plugin type: its state chip,
 *  the note on what matching does meanwhile, and the plugin's own
 *  warning ('' for the windows, auto and the JS types) */
const primaryPlugin = computed<PluginRow | null>(() =>
  props.draft.primary && isPluginType(props.draft.primary) ? pluginRowOf(props.draft.primary, pluginRows.value, props.candidatesState) : null,
)
const primaryPluginNote = computed(() => (primaryPlugin.value ? [pluginStateNote(primaryPlugin.value, 'matching'), pluginOwnershipNote(primaryPlugin.value)].filter((x) => x !== '').join(' ') : ''))
const primaryPluginWarning = computed(() => (primaryPlugin.value ? pluginWarning(primaryPlugin.value) : ''))
/** an unresolved typed entry says it is being checked, never a state */
const primaryPluginChecking = computed(() => (primaryPlugin.value && primaryPlugin.value.state === '' ? pluginUnresolvedNote(props.candidatesState) : ''))

/** the INHERITED matching type's plugin types: while the row is on
 *  Inherit, the provenance line states their chips and notes itself
 *  (read-only: no editor is mounted) */
const inheritedPrimary = computed(() => (isPluginType(props.view.primary) ? [props.view.primary] : []))
/** the inherited suggestions list's plugin types, in list order */
const inheritedSuggest = computed(() => props.view.suggest.filter(isPluginType))

// ── fallback ───────────────────────────────────────────────────────────

const fallbackOptions: SelectOption[] = FALLBACK_WINDOWS.map((w) => ({ label: `${w} (${windowWords(w)})`, value: w }))

function pickFallback(v: string | null): void {
  emit('update', 'fallback', v ?? '')
}

// ── suggestions: the ordered list ──────────────────────────────────────

const suggest = computed(() => props.draft.suggest ?? [])

/** a registered plugin type's own declared confidence; an entry no
 *  plugin registered yet keeps the vocabulary's answer */
function confidenceText(type: string): string {
  const row = isPluginType(type) ? pluginRowOf(type, pluginRows.value, props.candidatesState) : null
  const c = row?.registered ? pluginConfidence(row) : declaredConfidence(type, props.vocabulary, { confidence: props.jsFamilyConfidence })
  return c ? COPY.confidence(c) : COPY.confidenceUndeclared
}

/** one suggestion row's plugin facts: the state chip (with the producer
 *  id in its title), its confidence, the state note and the plugin's own warning */
interface SuggestRow {
  type: string
  state: PluginRow['state']
  producer: string
  confidence: string
  note: string
  warning: string
}
const suggestRows = computed<SuggestRow[]>(() =>
  suggest.value.map((type) => {
    const confidence = confidenceText(type)
    if (!isPluginType(type)) return { type, state: '', producer: '', confidence, note: '', warning: '' }
    const row = pluginRowOf(type, pluginRows.value, props.candidatesState)
    return {
      type,
      state: row.state,
      producer: pluginProducerId(row),
      confidence,
      note: [pluginStateNote(row, 'suggestion'), pluginOwnershipNote(row)].filter((x) => x !== '').join(' '),
      warning: pluginWarning(row),
    }
  }),
)

function move(type: string, delta: -1 | 1): void {
  const list = [...suggest.value]
  const i = list.indexOf(type)
  const j = i + delta
  if (!props.canEdit || i === -1 || j < 0 || j >= list.length) return
  ;[list[i], list[j]] = [list[j]!, list[i]!]
  emit('update', 'suggest', list)
}

function removeSuggestion(type: string): void {
  if (!props.canEdit) return
  emit('update', 'suggest', suggest.value.filter((t) => t !== type))
}

/** message, the registered plugin types whose role is suggest, and the
 *  typed plugin entries; each only while it is not on the list yet */
const suggestAddOptions = computed<SelectOption[]>(() => {
  const present = new Set(suggest.value)
  return [...new Set([MESSAGE, ...pluginTypesOfRole(pluginRows.value, 'suggest'), ...props.pluginEntries])]
    .filter((t) => !present.has(t))
    .map((t) => ({ label: optionLabel(t, props.candidates, pluginRows.value), value: t }))
})

function addSuggestion(v: string | null): void {
  if (!props.canEdit || !v) return
  emit('update', 'suggest', [...suggest.value, v])
}

// the typed plugin entry (design.md §10 item 10): shaped by the plugin type
// grammar; existence is the save-time hook's belt
const pluginId = ref('')
const typedType = computed(() => `${PLUGIN_PREFIX}${pluginId.value.trim()}`)
const pluginProblem = computed(() => {
  const id = pluginId.value.trim()
  if (id === '') return ''
  const problem = pluginIdProblem(id)
  if (problem) return problem
  return suggest.value.includes(typedType.value) ? COPY.pluginDuplicate : ''
})
function addTypedPlugin(): void {
  if (!props.canEdit || pluginProblem.value || pluginId.value.trim() === '') return
  emit('update', 'suggest', [...suggest.value, typedType.value])
  pluginId.value = ''
}

// ── the sentence ───────────────────────────────────────────────────────

// the registered plugin rows name a described plugin type in the sentence,
// the way the select labels it (a never-described type keeps its bare words)
const sentence = computed(() => policySentence(props.view, props.candidates, pluginRows.value))
</script>

<template>
  <div
    class="dpc"
    data-testid="detection-policy-chain"
  >
    <!-- Matching type -->
    <InheritableSetting
      :def="rowDef('primary')"
      scope="project"
      :mode="modeOf('primary')"
      :layers="layers.primary"
      :can-edit="canEdit"
      @update:mode="onMode('primary', $event)"
      @reset="emit('reset', 'primary')"
    >
      <!-- the inherited matching type: its plugin state, read-only, in the provenance line and under it -->
      <template
        v-if="modeOf('primary') === 'inherit'"
        #value="{ text, mono }"
      >
        <DetectionPolicyInheritedPlugins
          part="value"
          :text="text"
          :mono="mono"
          :types="inheritedPrimary"
          context="matching"
          :plugins="plugins"
          :candidates-state="candidatesState"
        />
      </template>
      <template
        v-if="modeOf('primary') === 'inherit'"
        #notes
      >
        <DetectionPolicyInheritedPlugins
          part="notes"
          :types="inheritedPrimary"
          context="matching"
          :plugins="plugins"
          :candidates-state="candidatesState"
        />
      </template>
      <NSelect
        :value="draft.primary || null"
        :options="primaryOptions"
        :disabled="!canEdit"
        :placeholder="COPY.chooseMatching"
        class="dpc-select"
        data-testid="detection-policy-primary"
        v-bind="invalid('primary')"
        @update:value="pickPrimary"
      />
      <!-- the guard's issues about this row, at the row (item 2) -->
      <DetectionPolicyIssue
        v-for="(issue, i) in issuesFor('primary')"
        :key="i"
        :issue="issue"
        @retry="emit('retry-candidates')"
      />
      <p
        v-if="asyncPrimaryNote"
        class="dpc-note"
        data-testid="detection-policy-async-primary-note"
      >
        {{ asyncPrimaryNote }}
      </p>
      <!-- the chosen plugin type: its state chip, what matching does meanwhile, and the plugin's own warning -->
      <p
        v-if="primaryPlugin && primaryPlugin.state"
        class="dpc-plugin"
        data-testid="detection-policy-primary-plugin"
      >
        <DetectionPolicyStateChip
          :state="primaryPlugin.state"
          :producer="pluginProducerId(primaryPlugin)"
        />
        <span v-if="primaryPluginNote">{{ primaryPluginNote }}</span>
      </p>
      <p
        v-else-if="primaryPluginChecking"
        class="dpc-note"
        :aria-busy="candidatesState === 'loading' || undefined"
        data-testid="detection-policy-primary-plugin"
      >
        {{ primaryPluginChecking }}
      </p>
      <p
        v-if="primaryPluginWarning"
        class="dpc-warning"
        data-testid="detection-policy-primary-warning"
      >
        {{ COPY.pluginWarningLead }} {{ primaryPluginWarning }}
      </p>
    </InheritableSetting>

    <!-- Fallback -->
    <InheritableSetting
      :def="rowDef('fallback')"
      scope="project"
      :mode="modeOf('fallback')"
      :layers="layers.fallback"
      :can-edit="canEdit"
      @update:mode="onMode('fallback', $event)"
      @reset="emit('reset', 'fallback')"
    >
      <NSelect
        :value="draft.fallback || null"
        :options="fallbackOptions"
        :disabled="!canEdit"
        :placeholder="COPY.chooseFallback"
        class="dpc-select"
        data-testid="detection-policy-fallback"
        v-bind="invalid('fallback')"
        @update:value="pickFallback"
      />
      <DetectionPolicyIssue
        v-for="(issue, i) in issuesFor('fallback')"
        :key="i"
        :issue="issue"
        @retry="emit('retry-candidates')"
      />
    </InheritableSetting>

    <!-- Suggestions: the ordered list -->
    <InheritableSetting
      :def="rowDef('suggest')"
      scope="project"
      :mode="modeOf('suggest')"
      :layers="layers.suggest"
      :can-edit="canEdit"
      @update:mode="onMode('suggest', $event)"
      @reset="emit('reset', 'suggest')"
    >
      <!-- the inherited list: its plugin types' state, read-only, spliced into the provenance line and stated under it -->
      <template
        v-if="modeOf('suggest') === 'inherit'"
        #value="{ text, mono }"
      >
        <DetectionPolicyInheritedPlugins
          part="value"
          :text="text"
          :mono="mono"
          :types="inheritedSuggest"
          context="suggestion"
          :plugins="plugins"
          :candidates-state="candidatesState"
        />
      </template>
      <template
        v-if="modeOf('suggest') === 'inherit'"
        #notes
      >
        <DetectionPolicyInheritedPlugins
          part="notes"
          :types="inheritedSuggest"
          context="suggestion"
          :plugins="plugins"
          :candidates-state="candidatesState"
        />
      </template>
      <TransitionGroup
        v-if="suggest.length"
        tag="ol"
        name="tor-move"
        class="dpc-list"
        aria-label="Suggestions, in the order they are tried"
        :aria-invalid="issuesFor('suggest').length ? 'true' : undefined"
        data-testid="detection-policy-suggest-list"
      >
        <li
          v-for="(r, i) in suggestRows"
          :key="r.type"
          class="dpc-row"
          :data-testid="`detection-policy-suggest-${r.type}`"
        >
          <span class="dpc-order tor-nums">{{ i + 1 }}</span>
          <span class="tor-mono dpc-type">{{ r.type }}</span>
          <span class="dpc-conf">
            <DetectionPolicyStateChip
              v-if="r.state"
              :state="r.state"
              :producer="r.producer"
            />
            <span class="dpc-conf-text">{{ r.confidence }}</span>
          </span>
          <span
            v-if="r.note"
            class="dpc-plugin-note"
            :data-testid="`detection-policy-suggest-note-${r.type}`"
          >{{ r.note }}</span>
          <span
            v-if="r.warning"
            class="dpc-warning"
            :data-testid="`detection-policy-suggest-warning-${r.type}`"
          >{{ COPY.pluginWarningLead }} {{ r.warning }}</span>
          <span
            v-if="canEdit"
            class="dpc-actions"
          >
            <button
              type="button"
              class="tor-btn small ghost tor-ring-inset tor-hit"
              :disabled="i === 0"
              :aria-label="`${COPY.moveUp}: ${r.type}`"
              :data-testid="`detection-policy-suggest-up-${r.type}`"
              @click="move(r.type, -1)"
            >
              <TorIcon
                name="chevron-up"
                :size="14"
              />
              {{ COPY.moveUp }}
            </button>
            <button
              type="button"
              class="tor-btn small ghost tor-ring-inset tor-hit"
              :disabled="i === suggest.length - 1"
              :aria-label="`${COPY.moveDown}: ${r.type}`"
              :data-testid="`detection-policy-suggest-down-${r.type}`"
              @click="move(r.type, 1)"
            >
              <TorIcon
                name="chevron-down"
                :size="14"
              />
              {{ COPY.moveDown }}
            </button>
            <button
              type="button"
              class="tor-btn small ghost tor-ring-inset tor-hit"
              :aria-label="`${COPY.remove}: ${r.type}`"
              :data-testid="`detection-policy-suggest-remove-${r.type}`"
              @click="removeSuggestion(r.type)"
            >
              <TorIcon
                name="x"
                :size="14"
              />
              {{ COPY.remove }}
            </button>
          </span>
        </li>
      </TransitionGroup>
      <!-- the empty list is the opt-out (D2): it SAYS what it means -->
      <p
        v-else
        class="dpc-note"
        data-testid="detection-policy-suggest-empty"
      >
        Nothing on the list. No type proposes a merge when nothing attaches.
      </p>
      <DetectionPolicyIssue
        v-for="(issue, i) in issuesFor('suggest')"
        :key="i"
        :issue="issue"
        @retry="emit('retry-candidates')"
      />
      <NSelect
        v-if="canEdit"
        :value="null"
        :options="suggestAddOptions"
        :disabled="suggestAddOptions.length === 0"
        :placeholder="COPY.addSuggestion"
        class="dpc-select"
        aria-label="Add a suggestion"
        data-testid="detection-policy-suggest-add"
        @update:value="addSuggestion"
      />
      <TorInlineForm
        v-if="canEdit"
        :title="COPY.addSuggestionPluginTitle"
        data-testid="detection-policy-suggest-plugin-form"
        @submit="addTypedPlugin"
      >
        <label class="tor-iff-field">
          <span>{{ COPY.pluginIdLabel }}</span>
          <input
            v-model="pluginId"
            class="tor-iff-in tor-mono tor-ring-inset"
            type="text"
            :placeholder="COPY.pluginIdPlaceholder"
            spellcheck="false"
            data-testid="detection-policy-suggest-plugin-id"
          >
        </label>
        <template #actions>
          <button
            type="submit"
            class="tor-btn primary tor-hit"
            :disabled="pluginId.trim() === '' || !!pluginProblem"
            data-testid="detection-policy-suggest-plugin-add"
          >
            {{ COPY.addPlugin }}
          </button>
        </template>
      </TorInlineForm>
      <p
        v-if="pluginProblem"
        class="dpc-note dpc-problem"
        role="alert"
        data-testid="detection-policy-suggest-plugin-problem"
      >
        {{ pluginProblem }}
      </p>
    </InheritableSetting>

    <p
      class="dpc-sentence"
      aria-live="polite"
      data-testid="detection-policy-sentence"
    >
      {{ sentence }}
    </p>
  </div>
</template>

<style scoped>
.dpc {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
}
.dpc-select {
  max-width: 360px;
}
.dpc-problem {
  color: var(--color-intent-danger-text);
}
.dpc-note {
  margin: var(--tor-space-1) 0 0;
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
  color: var(--color-text-secondary);
  max-width: 72ch;
}
/* the state notes share the form's note recipe (xs, secondary ink) */
.dpc-note,
.dpc-plugin,
.dpc-plugin-note,
.dpc-warning {
  margin: var(--tor-space-1) 0 0;
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
  color: var(--color-text-secondary);
  max-width: 72ch;
}
/* the chosen plugin type's state line: the chip, then what matching does meanwhile */
.dpc-plugin {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 2px var(--tor-space-2);
}
/* the plugin's own warning, wherever the type is enabled: the warning ink (the lead-in names the speaker) */
.dpc-warning {
  color: var(--color-intent-warning-text);
  overflow-wrap: anywhere;
}

.dpc-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 1px;
  max-width: 560px;
}
.dpc-row {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 2px var(--tor-space-2);
  min-height: 28px;
  padding: 2px var(--tor-space-2);
  border-radius: var(--tor-radius-control);
}
.dpc-row:hover {
  background: var(--color-accent-bg-subtle);
}
.dpc-order {
  flex: none;
  min-width: 1.5ch;
  text-align: right;
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
}
.dpc-type {
  font-size: var(--tor-text-xs);
  color: var(--color-text-primary);
}
.dpc-conf {
  display: inline-flex;
  align-items: center;
  gap: var(--tor-space-2);
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
}
/* a suggestion row's plugin facts: the state note and the plugin's own
   warning, each on its own line under the type */
.dpc-plugin-note,
.dpc-row .dpc-warning {
  flex-basis: 100%;
  margin: 0;
  padding-left: calc(1.5ch + var(--tor-space-2));
}
.dpc-actions {
  display: inline-flex;
  gap: 2px;
}

/* the sentence: what the policy does, in product words */
.dpc-sentence {
  margin: 0;
  padding: var(--tor-space-2) var(--tor-space-3);
  border: 1px dashed var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-canvas);
  font-size: var(--tor-text-sm);
  line-height: var(--tor-lh-body);
  color: var(--color-text-primary);
  max-width: 72ch;
}

/* desktop: a suggestion row is ONE line in four columns (order, type,
   confidence, actions that never wrap), so the action column stays
   aligned however long the id is; the 390 layout below wraps instead */
@media (min-width: 641px) {
  .dpc-list {
    max-width: 840px;
  }
  /* the 1fr column is a real box: a nowrap text longer than it used to spill into the gap and
     touch Move up (measured -1px at 1440 on plugin:long-named-plugin-for-triage), so it clips
     inside its column and the column gap below always holds */
  .dpc-conf {
    white-space: nowrap;
    min-width: 0;
    overflow: hidden;
  }
  .dpc-conf-text {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .dpc-row {
    display: grid;
    grid-template-columns: auto max-content minmax(0, 1fr) auto;
    column-gap: var(--tor-space-3);
  }
  /* every first-line cell is placed by name, so a plugin row's extra
     lines (the state note, the warning) can never displace the actions */
  .dpc-order {
    grid-column: 1;
    grid-row: 1;
  }
  .dpc-type {
    grid-column: 2;
    grid-row: 1;
  }
  .dpc-conf {
    grid-column: 3;
    grid-row: 1;
  }
  .dpc-actions {
    grid-column: 4;
    grid-row: 1;
  }
  /* the plugin's lines sit under the type, from the type's column to the row's end */
  .dpc-plugin-note,
  .dpc-row .dpc-warning {
    grid-column: 2 / -1;
    padding-left: 0;
  }
  .dpc-actions {
    flex-wrap: nowrap;
    white-space: nowrap;
  }
}

@media (max-width: 640px) {
  .dpc-select {
    max-width: 100%;
  }
  /* a suggestion row wraps: its plugin lines line up with the chip and
     the confidence line, which wrapped to the row's own left edge */
  .dpc-plugin-note,
  .dpc-row .dpc-warning {
    padding-left: 0;
  }
  .dpc-actions {
    flex-basis: 100%;
    flex-wrap: wrap;
    /* room for each button's 44px hit band (.tor-hit reaches 10px past the
       24px box): a later sibling would otherwise take the overlap back */
    padding-block: 10px;
    /* the Naive select below wears its own 44px band (base.css): the gap keeps the two apart */
    margin-bottom: var(--tor-space-2);
  }
}
</style>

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
 */
import { computed, ref } from 'vue'
import { NSelect, type SelectOption } from 'naive-ui'
import type { DetectionTypeVocab, PolicyCandidate } from '@/api/types'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorInlineForm from '@/components/ui/TorInlineForm.vue'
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
  pluginIdProblem,
  declaredConfidence,
  optionLabel,
  policySentence,
  windowWords,
  type ChainField,
  type GuardNote,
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
    vocabulary: DetectionTypeVocab[] | undefined
    /** the JS family's declared confidence (the read's vocabulary) */
    jsFamilyConfidence: string
    canEdit?: boolean
    /** the notes that never block (§4.4); the async matching type's renders here */
    notes?: GuardNote[]
    /** the candidates read's state: a stored JS matching type is only
     *  called orphaned once the list is in (design.md §10 items 2 and 6) */
    candidatesState?: 'loading' | 'error' | 'ready'
  }>(),
  { canEdit: true, notes: () => [], candidatesState: 'ready' },
)

const emit = defineEmits<{
  /** the row flipped to Manual: the form seeds the value from the effective answer */
  manual: [field: ChainField]
  /** the row flipped to Inherit: the form unsets the field in the draft */
  reset: [field: ChainField]
  /** the editor's value changed */
  update: [field: ChainField, value: string | string[]]
}>()

const rowDef = (field: ChainField): { key: string; label: string; hint: string } => {
  const r = ROWS.find((x) => x.field === field)!
  return { key: r.key, label: r.label, hint: r.hint }
}
const modeOf = (field: ChainField): 'inherit' | 'manual' => (props.draft[field] === undefined ? 'inherit' : 'manual')

function onMode(field: ChainField, mode: 'inherit' | 'pinned' | 'manual'): void {
  if (mode === 'manual') emit('manual', field)
}

// ── matching type ──────────────────────────────────────────────────────

/** auto first, then the five windows, the candidates (ticked or not), the typed plugin entries */
const primaryOptions = computed<SelectOption[]>(() => {
  const js = props.candidates.map((c) => c.type)
  const types = [AUTO, ...BUILTIN_WINDOWS, ...js, ...props.pluginEntries]
  const out = types.map((t) => ({ label: optionLabel(t, props.candidates), value: t }))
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

// ── fallback ───────────────────────────────────────────────────────────

const fallbackOptions: SelectOption[] = FALLBACK_WINDOWS.map((w) => ({ label: `${w} (${windowWords(w)})`, value: w }))

function pickFallback(v: string | null): void {
  emit('update', 'fallback', v ?? '')
}

// ── suggestions: the ordered list ──────────────────────────────────────

const suggest = computed(() => props.draft.suggest ?? [])

function confidenceText(type: string): string {
  const c = declaredConfidence(type, props.vocabulary, { confidence: props.jsFamilyConfidence })
  return c ? COPY.confidence(c) : COPY.confidenceUndeclared
}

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

/** message and the typed plugin entries not on the list yet */
const suggestAddOptions = computed<SelectOption[]>(() => {
  const present = new Set(suggest.value)
  return [MESSAGE, ...props.pluginEntries]
    .filter((t) => !present.has(t))
    .map((t) => ({ label: optionLabel(t, props.candidates), value: t }))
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

const sentence = computed(() => policySentence(props.view, props.candidates))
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
      <NSelect
        :value="draft.primary || null"
        :options="primaryOptions"
        :disabled="!canEdit"
        :placeholder="COPY.chooseMatching"
        class="dpc-select"
        data-testid="detection-policy-primary"
        @update:value="pickPrimary"
      />
      <p
        v-if="asyncPrimaryNote"
        class="dpc-note"
        data-testid="detection-policy-async-primary-note"
      >
        {{ asyncPrimaryNote }}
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
        @update:value="pickFallback"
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
      <TransitionGroup
        v-if="suggest.length"
        tag="ol"
        name="tor-move"
        class="dpc-list"
        aria-label="Suggestions, in the order they are tried"
        data-testid="detection-policy-suggest-list"
      >
        <li
          v-for="(t, i) in suggest"
          :key="t"
          class="dpc-row"
          :data-testid="`detection-policy-suggest-${t}`"
        >
          <span class="dpc-order tor-nums">{{ i + 1 }}</span>
          <span class="tor-mono dpc-type">{{ t }}</span>
          <span class="dpc-conf">{{ confidenceText(t) }}</span>
          <span
            v-if="canEdit"
            class="dpc-actions"
          >
            <button
              type="button"
              class="tor-btn small ghost tor-ring-inset tor-hit"
              :disabled="i === 0"
              :aria-label="`${COPY.moveUp}: ${t}`"
              :data-testid="`detection-policy-suggest-up-${t}`"
              @click="move(t, -1)"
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
              :aria-label="`${COPY.moveDown}: ${t}`"
              :data-testid="`detection-policy-suggest-down-${t}`"
              @click="move(t, 1)"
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
              :aria-label="`${COPY.remove}: ${t}`"
              :data-testid="`detection-policy-suggest-remove-${t}`"
              @click="removeSuggestion(t)"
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
            class="tor-btn primary tor-ring-inset tor-hit"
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
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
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
    text-overflow: ellipsis;
  }
  .dpc-row {
    display: grid;
    grid-template-columns: auto max-content minmax(0, 1fr) auto;
    column-gap: var(--tor-space-3);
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

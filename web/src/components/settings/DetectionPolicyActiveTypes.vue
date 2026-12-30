<script setup lang="ts">
/**
 * DetectionPolicyActiveTypes (openspec add-policy-picker, design.md §4.3
 * and §5): the Active types row's editor, slotted into the row's Manual
 * mode. A checklist of rows, each a native checkbox in a `.tor-hit`
 * label (the 44px coarse-pointer hit), the type in the mono face, its
 * product words and, for a JS row, the detector's DET- id through
 * TorEntityId.
 *
 * THE ROWS: the five built-in windows, every candidate the project may
 * name (the candidates read), the typed plugin entries, and the
 * stored-but-forbidden entries. `message` and custom patterns never
 * appear (the message identity is the always-on suggest backbone; a
 * custom pattern is a routing rule, not a policy type).
 *
 * THE STATES (§5): S2 a draft-only candidate is tickable and says it
 * keys nothing until a version is activated; S3 the kill switch off keeps
 * every JS row tickable and carries one note (the save-time hook never
 * consults the switch); F1 a stored entry no live detector answers is
 * ticked, disabled, marked, with a Remove action (never dropped
 * silently; the form blocks the save while it stays); F2 a well-formed
 * focus with no row gets the honest note; E1 no candidates, the link to
 * author one; E2 the candidates read failed, the windows still work;
 * N1 a row the plane forbids is disabled with the read's reason; K1 the
 * focused row scrolls into view, flashes once and takes focus.
 *
 * THE PLUGIN TYPES (add-detector-plugin-protocol, design section 6):
 * every REGISTERED plugin type is a row, whatever its state, with its
 * state chip, its note (what matching does meanwhile) and its own
 * warning while it is ticked (untrusted text, escaped); a typed or
 * stored entry no loaded plugin owns is the UNREGISTERED row once the
 * candidates are in, and UNRESOLVED while they are not (never called
 * unregistered before the read answers).
 *
 * THE THREE-WAY LIST (D2): the row lives only in Manual mode; the list
 * is THIS plane's whole value (it replaces the inherited one, never adds
 * to it), and nothing ticked means the default, never all (the R4
 * sentence says so under the list).
 *
 * UNDER A COARSE POINTER (openspec fix-touch-floors-settings, lot 2): a
 * type's row IS the control (the standing "row that is itself the
 * control", design R4) and stands 44 px tall, so the 20 px label's band
 * stays inside its own row: at 820 four labels in a row read 29 and took
 * 5 of each other's 25 points. The groups' heads are h3 under the page's
 * h2 (axe's heading-order). Nothing moves under a fine pointer.
 */
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import type { PluginPolicyCandidate, PolicyCandidate } from '@/api/types'
import TorEntityId from '@/components/ui/TorEntityId.vue'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorInlineForm from '@/components/ui/TorInlineForm.vue'
import { withFlags } from '@/lib/chromeFlags'
import DetectionPolicyStateChip from './DetectionPolicyStateChip.vue'
import {
  BUILTIN_WINDOWS,
  COPY,
  PLUGIN_PREFIX,
  isBuiltinWindow,
  isJsType,
  isPluginType,
  isWellFormedType,
  pluginIdProblem,
  pluginProducerId,
  pluginRowOf,
  pluginRowsOf,
  pluginStateNote,
  pluginOwnershipNote,
  pluginWarning,
  windowWords,
  type GuardNote,
  type Limits,
  type PluginNoteContexts,
  type PluginRow,
  type PluginRowState,
} from './detectionPolicy'

type Group = 'windows' | 'js' | 'plugin' | 'other'

interface Row {
  type: string
  group: Group
  /** the row's product words (a JS row: the detector's name) */
  words: string
  /** a JS row's description, secondary */
  detail: string
  ticked: boolean
  disabled: boolean
  /** F1: stored here, answered by nothing */
  forbidden: boolean
  /** a stored JS entry while the candidates read is pending or failed:
   *  neither answered nor forbidden yet (design.md §10 item 2) */
  unresolved: boolean
  /** N1: a disabled row's reason */
  reason: string
  /** S2: a tickable row's state note */
  note: string
  id: string
  /** a plugin row's state ('' for the windows and the JS rows, and for
   *  a plugin entry the candidates read has not resolved yet) */
  state: PluginRowState | ''
  /** the plugin's own warning, shown while the row is ticked */
  warning: string
  /** a plugin row's state note: what matching does meanwhile */
  stateNote: string
  /** the plugins that declare the same type and lost the ownership */
  ownershipNote: string
  /** the detector's producer id (the chip's title) */
  producer: string
}

/** the fields a window or JS row never carries */
const NO_PLUGIN: Pick<Row, 'state' | 'warning' | 'stateNote' | 'ownershipNote' | 'producer'> = { state: '', warning: '', stateNote: '', ownershipNote: '', producer: '' }

const props = withDefaults(
  defineProps<{
    /** the draft's active set (Manual mode: the list is this plane's whole value) */
    modelValue: string[]
    candidates: PolicyCandidate[]
    candidatesState: 'loading' | 'error' | 'ready'
    /** the candidates read's failure line (E2) */
    candidatesError?: string
    /** the group's own Retry: false when the form already shows the one beside the blocking issue */
    retryShown?: boolean
    /** the coherence notes (design §4.4): the window the matching type or the fallback keeps active */
    notes?: GuardNote[]
    /** the kill switch as the read saw it; null while unknown */
    runtime: boolean | null
    limits: Limits
    canEdit?: boolean
    /** the deep-linked type (?focus=), keyed on the TYPE */
    focus?: string
    /** the registry's pinned warning for assertion_strict */
    warning?: string
    /** the entries a save refusal named (the row is marked) */
    refused?: string[]
    /** the registered plugin types (the candidates read's `plugins[]`) */
    plugins?: PluginPolicyCandidate[]
    /** the policy's effective matching type: an Active types row that is also it says what matching does meanwhile */
    matchingType?: string
    /** the policy's effective suggestions list: a row that is also on it says what the suggestion walk does meanwhile */
    suggestions?: string[]
  }>(),
  { canEdit: true, focus: '', candidatesError: '', retryShown: true, notes: () => [], warning: '', refused: () => [], plugins: () => [], matchingType: '', suggestions: () => [] },
)

const emit = defineEmits<{ 'update:modelValue': [value: string[]]; 'retry-candidates': [] }>()

const route = useRoute()

/** the registered plugin types, one row each, once the candidates read answered */
const pluginRows = computed(() => pluginRowsOf(props.plugins, props.candidatesState))

/** a plugin row's other hats in this policy: the same type can be the
 *  matching type, or sit on the suggestions list; the row's note then
 *  adds that context's sentence to what the ticked type itself does */
const hatsOf = (type: string): PluginNoteContexts => ({ matching: props.matchingType === type, suggestion: props.suggestions.includes(type) })
/** the row's state note: the plugin's own state, read in the ACTIVE context */
const activeNote = (row: PluginRow): string => pluginStateNote(row, 'active', hatsOf(row.type))

/** the checklist in its canonical order: windows, candidates (the read's
 *  order), the plugin types (the registered ones in the read's order,
 *  then the typed or stored entries), then whatever the draft still
 *  spells that nothing answers */
const rows = computed<Row[]>(() => {
  const value = props.modelValue
  const out: Row[] = []
  for (const w of BUILTIN_WINDOWS) {
    out.push({ type: w, group: 'windows', words: windowWords(w), detail: '', ticked: value.includes(w), disabled: !props.canEdit, forbidden: false, unresolved: false, reason: '', note: '', id: '', ...NO_PLUGIN })
  }
  const listed = new Set<string>(BUILTIN_WINDOWS)
  for (const c of props.candidates) {
    listed.add(c.type)
    out.push({
      type: c.type,
      group: 'js',
      words: c.name,
      detail: c.description && c.description !== c.name ? c.description : '',
      ticked: value.includes(c.type),
      disabled: !props.canEdit || !c.nameable,
      forbidden: false,
      unresolved: false,
      reason: c.nameable ? '' : c.reason,
      note: c.activeGenerationId ? '' : COPY.draftOnly,
      id: c.id,
      ...NO_PLUGIN,
    })
  }
  for (const p of pluginRows.value.values()) {
    listed.add(p.type)
    out.push({
      type: p.type,
      group: 'plugin',
      words: p.name,
      detail: p.description && p.description !== p.name ? p.description : '',
      ticked: value.includes(p.type),
      disabled: !props.canEdit || !p.nameable,
      forbidden: false,
      unresolved: false,
      reason: p.nameable ? '' : p.reason,
      note: '',
      id: '',
      state: p.state,
      warning: pluginWarning(p),
      stateNote: activeNote(p),
      ownershipNote: pluginOwnershipNote(p),
      producer: pluginProducerId(p),
    })
  }
  for (const t of value) {
    if (listed.has(t)) continue
    if (isPluginType(t)) {
      // typed in this session or stored, and no registered row answered it:
      // unregistered once the candidates are in, unresolved until then
      const p = pluginRowOf(t, pluginRows.value, props.candidatesState)
      const words = p.state === '' ? (props.candidatesState === 'error' ? COPY.pluginUncheckedRow : COPY.pluginCheckingRow) : ''
      out.push({ type: t, group: 'plugin', words, detail: '', ticked: true, disabled: !props.canEdit, forbidden: false, unresolved: p.state === '', reason: '', note: '', id: '', state: p.state, warning: '', stateNote: activeNote(p), ownershipNote: '', producer: '' })
    } else if (isJsType(t) && props.candidatesState !== 'ready') {
      out.push({
        type: t,
        group: 'js',
        words: props.candidatesState === 'error' ? COPY.uncheckedRow : COPY.checkingRow,
        detail: '',
        ticked: true,
        disabled: true,
        forbidden: false,
        unresolved: true,
        reason: '',
        note: '',
        id: '',
        ...NO_PLUGIN,
      })
    } else {
      out.push({ type: t, group: 'other', words: COPY.forbidden, detail: '', ticked: true, disabled: true, forbidden: true, unresolved: false, reason: '', note: '', id: '', ...NO_PLUGIN })
    }
  }
  return out
})

/** the ids of the notes a row's checkbox describes itself with (the
 *  draft note or the refusal reason, then the plugin's state, who else
 *  declares the type, and the warning) */
function describedBy(row: Row): string | undefined {
  const ids = [
    row.note || row.reason ? `dp-note-${row.type}` : '',
    row.stateNote ? `dp-state-note-${row.type}` : '',
    row.ownershipNote ? `dp-ownership-${row.type}` : '',
    row.ticked && row.warning ? `dp-warning-${row.type}` : '',
  ].filter((x) => x !== '')
  return ids.length ? ids.join(' ') : undefined
}

const groups: ReadonlyArray<{ id: Group; title: string }> = [
  { id: 'windows', title: 'Built-in windows' },
  { id: 'js', title: 'JS detectors' },
  { id: 'plugin', title: 'Plugin types' },
  { id: 'other', title: 'No longer nameable' },
]
const rowsOf = (id: Group): Row[] => rows.value.filter((r) => r.group === id)
const groupTitle = (id: Group): string => groups.find((g) => g.id === id)?.title ?? id
/** the windows and the JS detectors always have something to say (the
 *  JS group carries its loading, failed and empty states); the typed
 *  plugin entries and the no-longer-nameable rows appear only when the
 *  draft spells any: an empty heading is noise */
const visibleGroups = computed(() => groups.filter((g) => g.id === 'windows' || g.id === 'js' || rowsOf(g.id).length > 0))

/** the ticks in row order: the saved list is the checklist's order. A
 *  disabled row (forbidden, or a plane the read forbids) is never
 *  toggled, whatever event reaches it */
function toggle(type: string, ev: Event): void {
  if (!props.canEdit) return
  const row = rows.value.find((r) => r.type === type)
  if (!row || row.disabled) return
  const on = (ev.target as HTMLInputElement | null)?.checked ?? false
  const next = rows.value.filter((r) => (r.type === type ? on : r.ticked)).map((r) => r.type)
  emit('update:modelValue', next)
}

/** F1: the stored-but-forbidden entry leaves the draft by the user's hand */
function remove(type: string): void {
  if (!props.canEdit) return
  emit('update:modelValue', props.modelValue.filter((t) => t !== type))
}

// ── the typed plugin entry (D4): typed, shape-checked, duplicate-refused ──

const pluginId = ref('')
const typedType = computed(() => `${PLUGIN_PREFIX}${pluginId.value.trim()}`)
const pluginProblem = computed(() => {
  const id = pluginId.value.trim()
  if (id === '') return ''
  const problem = pluginIdProblem(id)
  if (problem) return problem
  return props.modelValue.includes(typedType.value) ? 'This plugin type is already on the list.' : ''
})

function addPlugin(): void {
  if (!props.canEdit || pluginProblem.value || pluginId.value.trim() === '') return
  emit('update:modelValue', [...props.modelValue, typedType.value])
  pluginId.value = ''
}

// ── the notes ──────────────────────────────────────────────────────────

/** the coherence note naming a row (the window stays active though unticked) */
const guardOf = (type: string): string =>
  props.notes
    .filter((n) => n.kind !== 'async-primary' && n.entry === type)
    .map((n) => n.message)
    .join(' ')

const nothingTicked = computed(() => props.modelValue.length === 0)
const warningTicked = computed(() => Boolean(props.warning) && props.modelValue.includes('assertion_strict'))

/** the link to author a detector, the same project, the topic kept */
const authorLink = computed(() => ({ name: 'settings', query: withFlags(route, { section: 'detectors' }) }))

// ── the focus arrival (K1) and its honest miss (F2) ─────────────────────

/** well-formed only: a malformed focus never reaches the list (the shell
 *  drops it from the URL) */
const focused = computed(() => (props.focus && isWellFormedType(props.focus) ? props.focus : ''))
const focusMissText = computed(() => {
  const t = focused.value
  if (!t || props.candidatesState !== 'ready') return ''
  return rows.value.some((r) => r.type === t) ? '' : COPY.focusMiss.replace('{type}', t)
})

const listEl = ref<HTMLElement | null>(null)
const flashType = ref('')
const arrived = ref('')

async function arrive(): Promise<void> {
  const type = focused.value
  if (!type || arrived.value === type) return
  // a JS type's row exists only once the candidates read answered
  if (!isBuiltinWindow(type) && !isPluginType(type) && props.candidatesState !== 'ready') return
  await nextTick()
  const el = [...(listEl.value?.querySelectorAll<HTMLElement>('[data-type]') ?? [])].find((n) => n.dataset.type === type)
  if (!el) return
  arrived.value = type
  el.scrollIntoView?.({ block: 'nearest' })
  el.querySelector<HTMLInputElement>('input[type="checkbox"]')?.focus({ preventScroll: true })
  flashType.value = type
}

watch([focused, () => props.candidatesState], arrive, { immediate: true })
onMounted(arrive)
</script>

<template>
  <div
    class="dp-types"
    data-testid="detection-policy-active-types"
  >
    <!-- S3: the kill switch off; the rows stay tickable (the hook never consults it) -->
    <p
      v-if="runtime === false"
      class="dp-note"
      data-testid="detection-policy-runtime-off"
    >
      {{ COPY.killSwitchOff }}
    </p>
    <!-- the registry's pinned warning, verbatim, only while the fifth window is ticked -->
    <p
      v-if="warningTicked"
      class="dp-warn"
      data-testid="detection-policy-assertion-warning"
    >
      {{ warning }}
    </p>
    <!-- F2: the well-formed focus that names no row -->
    <p
      v-if="focusMissText"
      class="dp-note"
      data-testid="detection-policy-focus-miss"
    >
      {{ focusMissText }}
    </p>

    <div
      ref="listEl"
      class="dp-groups"
    >
      <section
        v-for="g in visibleGroups"
        :key="g.id"
        class="dp-group"
        :class="`dp-group-${g.id}`"
        :aria-label="groupTitle(g.id)"
      >
        <h3 class="dp-group-title">
          {{ groupTitle(g.id) }}
        </h3>

        <!-- E2: the candidates read failed; the windows above still work -->
        <div
          v-if="g.id === 'js' && candidatesState === 'error'"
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
            v-if="retryShown"
            type="button"
            class="tor-btn small ghost tor-ring-inset tor-hit"
            data-testid="detection-policy-candidates-retry"
            @click="emit('retry-candidates')"
          >
            {{ COPY.retry }}
          </button>
        </div>
        <p
          v-else-if="g.id === 'js' && candidatesState === 'loading'"
          class="dp-note"
          aria-busy="true"
          data-testid="detection-policy-candidates-loading"
        >
          {{ COPY.candidatesLoading }}
        </p>
        <!-- E1: nothing can be named yet; the way to author one, same project -->
        <p
          v-else-if="g.id === 'js' && candidatesState === 'ready' && rowsOf('js').length === 0"
          class="dp-note dp-empty"
          data-testid="detection-policy-candidates-empty"
        >
          {{ COPY.noCandidates }}
          <RouterLink
            :to="authorLink"
            class="dp-verb"
            data-testid="detection-policy-author-link"
          >{{ COPY.authorOne }}</RouterLink>
        </p>

        <ul
          v-if="rowsOf(g.id).length"
          class="dp-list"
        >
          <li
            v-for="row in rowsOf(g.id)"
            :key="row.type"
            class="dp-row"
            :class="{
              'is-forbidden': row.forbidden,
              'is-unresolved': row.unresolved,
              'is-flash': flashType === row.type,
              'is-refused': !row.forbidden && refused.includes(row.type),
            }"
            :data-type="row.type"
            :data-refused="!row.forbidden && refused.includes(row.type) ? 'true' : undefined"
            :data-testid="`detection-policy-type-${row.type}`"
            @animationend="flashType = ''"
          >
            <label
              class="dp-pick tor-hit"
              :class="{ 'is-disabled': row.disabled }"
            >
              <input
                type="checkbox"
                class="tor-check"
                :checked="row.ticked"
                :disabled="row.disabled"
                :aria-label="row.type"
                :aria-describedby="describedBy(row)"
                :data-testid="`detection-policy-tick-${row.type}`"
                @change="toggle(row.type, $event)"
              >
              <span class="tor-mono dp-type">{{ row.type }}</span>
              <span
                class="dp-words"
                :aria-busy="candidatesState === 'loading' && row.unresolved || undefined"
              >{{ row.words }}</span>
            </label>
            <TorEntityId
              v-if="row.id"
              :id="row.id"
              kind="detector"
              class="dp-id"
            />
            <!-- a plugin row's state: the chip names it, the note says what matching does meanwhile, then who else declares the type -->
            <DetectionPolicyStateChip
              v-if="row.state"
              :state="row.state"
              :producer="row.producer"
              class="dp-state"
            />
            <span
              v-if="row.detail"
              class="dp-detail"
              :data-testid="`detection-policy-detail-${row.type}`"
            >{{ row.detail }}</span>
            <span
              v-if="guardOf(row.type) && !row.ticked"
              class="dp-rownote dp-guard"
              :data-testid="`detection-policy-guard-${row.type}`"
            >{{ guardOf(row.type) }}</span>
            <span
              v-if="row.note || row.reason"
              :id="`dp-note-${row.type}`"
              class="dp-rownote"
              :data-testid="row.note ? `detection-policy-draft-only-${row.type}` : `detection-policy-reason-${row.type}`"
            >{{ row.note || row.reason }}</span>
            <span
              v-if="row.stateNote"
              :id="`dp-state-note-${row.type}`"
              class="dp-rownote"
              :data-testid="`detection-policy-state-note-${row.type}`"
            >{{ row.stateNote }}</span>
            <span
              v-if="row.ownershipNote"
              :id="`dp-ownership-${row.type}`"
              class="dp-rownote"
              :data-testid="`detection-policy-ownership-${row.type}`"
            >{{ row.ownershipNote }}</span>
            <!-- the plugin's own warning, wherever the type is enabled: untrusted text through interpolation, never markup -->
            <span
              v-if="row.ticked && row.warning"
              :id="`dp-warning-${row.type}`"
              class="dp-rownote dp-plugin-warning"
              :data-testid="`detection-policy-warning-${row.type}`"
            >{{ COPY.pluginWarningLead }} {{ row.warning }}</span>
            <button
              v-if="row.forbidden && canEdit"
              type="button"
              class="tor-btn small ghost tor-ring-inset tor-hit dp-remove"
              :aria-label="`${COPY.remove} ${row.type}`"
              :data-testid="`detection-policy-remove-${row.type}`"
              @click="remove(row.type)"
            >
              <TorIcon
                name="x"
                :size="14"
              />
              {{ COPY.remove }}
            </button>
          </li>
        </ul>
      </section>
    </div>

    <!-- R4: nothing ticked means the default, never all -->
    <p
      v-if="nothingTicked"
      class="dp-note"
      data-testid="detection-policy-nothing-ticked"
    >
      {{ COPY.nothingTicked }}
    </p>

    <!-- D4: the typed plugin entry, shape-checked, a duplicate refused -->
    <TorInlineForm
      v-if="canEdit"
      :title="COPY.addPluginTitle"
      class="dp-add"
      data-testid="detection-policy-plugin-form"
      @submit="addPlugin"
    >
      <label class="tor-iff-field">
        <span>{{ COPY.pluginIdLabel }}</span>
        <input
          v-model="pluginId"
          class="tor-iff-in tor-mono tor-ring-inset"
          type="text"
          :placeholder="COPY.pluginIdPlaceholder"
          spellcheck="false"
          data-testid="detection-policy-plugin-id"
        >
      </label>
      <template #actions>
        <button
          type="submit"
          class="tor-btn primary tor-hit"
          :disabled="pluginId.trim() === '' || !!pluginProblem"
          data-testid="detection-policy-plugin-add"
        >
          {{ COPY.addPlugin }}
        </button>
      </template>
    </TorInlineForm>
    <p
      v-if="pluginProblem"
      class="dp-problem"
      role="alert"
      data-testid="detection-policy-plugin-problem"
    >
      {{ pluginProblem }}
    </p>
  </div>
</template>

<style scoped>
.dp-types {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}
.dp-note,
.dp-problem {
  margin: 0;
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
  color: var(--color-text-secondary);
  max-width: 72ch;
}
.dp-problem {
  color: var(--color-intent-danger-text);
}
/* the registry's warning: a warning fill carries the warning ink (L21) */
.dp-warn {
  margin: 0;
  padding: var(--tor-space-2) var(--tor-space-3);
  border: 1px solid var(--color-intent-warning-border);
  border-radius: var(--tor-radius-control);
  background: var(--color-intent-warning-bg-subtle);
  color: var(--color-intent-warning-text);
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
  max-width: 72ch;
}
.dp-empty .dp-verb {
  margin-left: var(--tor-space-2);
  color: var(--color-link-text);
  text-underline-offset: 3px;
}

.dp-groups {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}
.dp-group {
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.dp-group-title {
  margin: 0;
  font-size: var(--tor-text-xs);
  font-weight: 500;
  color: var(--color-text-secondary);
}
.dp-note-row {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--tor-space-2);
}

.dp-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 1px;
}
.dp-row {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 2px var(--tor-space-2);
  min-height: 28px;
  padding: 2px var(--tor-space-2);
  border-radius: var(--tor-radius-control);
  transition: background-color var(--tor-motion-fast) var(--tor-ease-out);
}
/* hover is a background wash only (the list-row pattern) */
.dp-row:hover {
  background: var(--color-accent-bg-subtle);
}
/* fix-entity-id-prefix-on-fill: the row's id prefix steps under the pointer
 * (L21, the muted-on-fill law — a child's word under a host's fill; the
 * per-file scanner cannot see it). THE SHAPE: the step-up stands in the
 * fill's own file and reaches the id's ROOT (`.tor-eid` carries the prefix's
 * ink; the prefix span declares none); a hover-only fill, so no at-rest
 * part. On the accent fill over the card's primary surface the muted tier
 * read 4.98:1 light and 6.24:1 dark (over AA, muted on a fill against the
 * law's letter): the secondary tier reads 6.69:1 and 7.75:1 */
.dp-row:hover .tor-eid {
  color: var(--color-text-secondary);
}
/* F1: a stored-but-forbidden row reads as kept, not offered */
.dp-row.is-forbidden,
.dp-row.is-unresolved {
  background: var(--color-bg-raised);
}
/* the arrival's one flash (base.css's shared keyframe; the draw token
   zeroes under reduced motion) */
.dp-row.is-flash {
  animation: tor-flash var(--tor-motion-draw) var(--tor-ease-out);
}
/* a row a save refusal named: the danger bar (never color alone: the
   alert above names the entry) */
.dp-row.is-refused {
  box-shadow: inset 2px 0 0 var(--color-intent-danger-border);
}

.dp-pick {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  cursor: pointer;
  min-width: 0;
}
.dp-pick.is-disabled {
  cursor: default;
}
.dp-type {
  font-size: var(--tor-text-xs);
  color: var(--color-text-primary);
}
.dp-words {
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
  overflow-wrap: anywhere;
}
.dp-id {
  flex: none;
}
/* the plugin row's state chip: a state column at the row's right edge,
   beside the label (the badge never sits inside the label, so the
   words wrap without it) */
.dp-state {
  margin-left: auto;
}
.dp-detail,
.dp-rownote {
  flex-basis: 100%;
  padding-left: 22px;
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
  color: var(--color-text-secondary);
  overflow-wrap: anywhere;
}
/* the plugin's own warning: the warning ink (a warning text carries the
   warning tone; the lead-in names the speaker) */
.dp-plugin-warning {
  color: var(--color-intent-warning-text);
}
.dp-remove {
  margin-left: auto;
}
.dp-add {
  margin-top: var(--tor-space-2);
}

/* the floor's room (openspec fix-touch-floors-settings, lot 2): the row is
 * the control and stands 44 under a coarse pointer; the label's own band
 * (`tor-hit`, 44 tall on a 20 px label) then reaches no neighbour row */
@media (pointer: coarse) {
  .dp-row {
    min-height: 44px;
  }
}

/* the phone tier: the row is a two-column grid (label | id), the words
   stack in the label's own column (never under the checkbox), the detail
   and notes take the full line below */
@media (max-width: 640px) {
  .dp-row {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    align-items: center;
  }
  .dp-pick {
    display: grid;
    grid-template-columns: auto minmax(0, 1fr);
    column-gap: 6px;
    align-items: start;
  }
  .dp-pick > input {
    grid-row: 1 / span 2;
    margin-top: 2px;
  }
  .dp-type {
    overflow-wrap: anywhere;
  }
  .dp-id {
    white-space: nowrap;
  }
  .dp-state {
    margin-left: 0;
  }
  .dp-detail,
  .dp-rownote {
    grid-column: 1 / -1;
    /* the label column (the checkbox's width and gap), never under the box */
    padding-left: 26px;
  }
}
</style>

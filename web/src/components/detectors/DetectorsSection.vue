<script setup lang="ts">
/**
 * DetectorsSection (openspec add-js-detector-runtime, Zone F): THE
 * AUTHORING SURFACE's list. The project settings' Detectors topic: the
 * tier-scoped list (what the caller may author, seen from this project),
 * the rows' verbs, and the two dialogs (the editor, the activate confirm).
 *
 * THE VANTAGE IS THE PROJECT (design.md's HTTP contract record): every
 * route hangs off /projects/{project}. Org and space detectors have no URL
 * of their own; they are listed here and reached through this project.
 *
 * THE CAPABILITIES GATE (the listing's `capabilities`): they pick the
 * tiers the New button offers and the rows the reader sees. A caller with
 * no authorable tier gets the honest empty state (reads never 403 here:
 * an unauthorable row is simply not listed).
 *
 * THE OFF STATE (the kill switch, triage.js_detectors): the listing
 * carries the switch (`capabilities.runtime`), so the note shows FROM THE
 * START and every write verb waits with the reason; a write's 409
 * js_detectors_off is the fallback for a listing that carried none. What
 * is here stays readable: the row's Edit becomes VIEW, the same dialog
 * with nothing writable (the code, the history).
 *
 * THE ROW FACTS: state (Draft / Active / newer draft waiting), the ACTIVE
 * version's code hash and the last update. The hash rides the list row
 * itself (activeCodeHash, one batched read per page on the server): the
 * listing never needs a detail read per row. The engine that keys under
 * it (engineVersion) rides the fact line's title.
 *
 * THE ROW GRAMMAR (the UX review's fix round): the DET- chip sits in a
 * fixed-width column so every name starts at the same edge; the tier is
 * labelled per row only when more than one tier has rows (one tier has
 * nothing to tell apart), and it reads in the text face, not the mono
 * one (a tier is a word, not an id).
 *
 * THE TWO-STEP DELETE is the inline strip (the house's shared confirm, the
 * CustomPatternsSection grammar): consequence first, then "Delete
 * detector" or "Keep", with the focus law on arm and disarm. The editor
 * loads lazily: CodeMirror is its own chunk.
 */
import { computed, defineAsyncComponent, nextTick, onBeforeUnmount, onMounted, ref, useTemplateRef, watch } from 'vue'
import { deleteDetector, isRuntimeOff, listDetectors } from '@/api/detectors'
import type { Detector, DetectorCapabilities, DetectorTier } from '@/api/types'
import { errorText } from '@/lib/errorText'
import { useErrorCopy } from '@/composables/useErrorCopy'
import { relTime } from '@/lib/format'
import { useToastStore } from '@/stores/toast'
import ConsequenceStrip from '@/components/defects/ConsequenceStrip.vue'
import TorEmptyState from '@/components/ui/TorEmptyState.vue'
import TorEntityId from '@/components/ui/TorEntityId.vue'
import TorErrorState from '@/components/ui/TorErrorState.vue'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorMetaLine from '@/components/ui/TorMetaLine.vue'
import DetectorActivateDialog from './DetectorActivateDialog.vue'
import {
  RUNTIME_OFF_REASON,
  RUNTIME_OFF_SHORT,
  VIEW_WHILE_OFF_TITLE,
  authorableTiers,
  deleteCopy,
  lifecycleLabel,
  lifecycleOf,
  shortHash,
  tierReach,
  TIER_LABEL,
  TIERS,
} from './detectorCopy'

/** LAZY: CodeMirror is its own chunk; a project that never opens the
 *  editor never downloads it */
const DetectorEditor = defineAsyncComponent(() => import('./DetectorEditor.vue'))

const props = defineProps<{
  project: string
}>()

const toast = useToastStore()

// ── the feed ─────────────────────────────────────────────────────────

const rows = ref<Detector[]>([])
const caps = ref<DetectorCapabilities | null>(null)
const loading = ref(false)
/** the listing's failure, kept as THROWN (an ApiError carries its status):
 *  the error state's copy is derived BY FAILURE KIND through `useErrorCopy`
 *  (fix-error-copy-by-kind-everywhere) */
const { failure: loadFailure, copy: loadCopy } = useErrorCopy('Detectors unavailable')
const off = ref(false)
let seq = 0

const authorable = computed(() => authorableTiers(caps.value))

async function load(): Promise<void> {
  const mySeq = ++seq
  loading.value = true
  loadFailure.value = null
  try {
    const out = await listDetectors(props.project)
    if (mySeq !== seq) return
    rows.value = Array.isArray(out.data) ? out.data : []
    caps.value = out.capabilities ?? null
    // THE SWITCH AS THE LISTING SAW IT: off shows from the start; on
    // again (an operator flipped it) reopens the verbs. A listing that
    // carries no `runtime` leaves what a 409 already established.
    if (out.capabilities?.runtime === false) off.value = true
    else if (out.capabilities?.runtime === true) off.value = false
  } catch (err) {
    if (mySeq !== seq) return
    loadFailure.value = err
    rows.value = []
  } finally {
    if (mySeq === seq) loading.value = false
  }
}

watch(() => props.project, () => void load())
onMounted(() => void load())
onBeforeUnmount(() => seq++)

// ── the tier picker ──────────────────────────────────────────────────

const tier = ref<DetectorTier | ''>('')

/** the tiers that have rows here (a filter over what exists) */
const tiersWithRows = computed<DetectorTier[]>(() => TIERS.filter((t) => rows.value.some((r) => r.tier === t)))
const showPicker = computed(() => tiersWithRows.value.length > 1)

const visible = computed(() => rows.value.filter((r) => tier.value === '' || r.tier === tier.value))

function countOf(t: DetectorTier): number {
  return rows.value.filter((r) => r.tier === t).length
}

function pickTier(t: DetectorTier | '', ev?: KeyboardEvent): void {
  tier.value = t
  if (!ev) return
  // the WAI-ARIA radio keyboard: arrows step through the options and
  // selection follows focus (the roving tabindex lives in the template)
  const options: Array<DetectorTier | ''> = ['', ...tiersWithRows.value]
  const i = options.indexOf(t)
  let next: DetectorTier | '' | undefined
  if (ev.key === 'ArrowRight' || ev.key === 'ArrowDown') next = options[(i + 1) % options.length]
  else if (ev.key === 'ArrowLeft' || ev.key === 'ArrowUp') next = options[(i - 1 + options.length) % options.length]
  else if (ev.key === 'Home') next = options[0]
  else if (ev.key === 'End') next = options[options.length - 1]
  if (next === undefined || next === t) return
  ev.preventDefault()
  tier.value = next
  void nextTick(() => pickerEls.value?.find((b) => b.dataset.tier === next)?.focus())
}

const pickerEls = useTemplateRef<HTMLButtonElement[]>('pickerEls')

// a tier that lost its last row falls back to All
watch(tiersWithRows, (list) => {
  if (tier.value !== '' && !list.includes(tier.value)) tier.value = ''
})

// ── the row facts ────────────────────────────────────────────────────

function rowFacts(row: Detector): Array<string | number | false | null | undefined> {
  const hash = shortHash(row.activeCodeHash)
  return [hash ? `Code ${hash}` : false, row.updatedAt ? `updated ${relTime(row.updatedAt)}` : false]
}

/** the fact line's title: the active version's whole identity (the code
 *  hash in full, the engine that keys under it) */
function rowFactsTitle(row: Detector): string {
  if (!row.activeCodeHash) return ''
  return `Code hash ${row.activeCodeHash}${row.engineVersion ? `, engine ${row.engineVersion}` : ''}`
}

function verbTitle(verb: string): string {
  return off.value ? `${verb}: ${RUNTIME_OFF_REASON}` : verb
}

// ── the two-step delete (the inline strip) ───────────────────────────

const deleteArmed = ref('')
const deleting = ref(false)
const deleteBtnEls = useTemplateRef<HTMLButtonElement[]>('deleteBtnEls')
const newBtnEl = useTemplateRef<HTMLButtonElement>('newBtnEl')

/** the armed strip's focus law (the CustomPatternsSection's): arming moves
 *  focus onto the strip's verb (the strip does that itself on mount);
 *  Keep returns it to the row's Delete button; a completed delete lands
 *  on the section's stable landmark (the New button) */
function disarmDelete(): void {
  const prev = deleteArmed.value
  deleteArmed.value = ''
  void nextTick(() => deleteBtnEls.value?.find((b) => b.dataset.row === prev)?.focus({ preventScroll: true }))
}

async function remove(row: Detector): Promise<void> {
  if (deleting.value) return
  deleting.value = true
  const wasArmed = deleteArmed.value === row.id
  deleteArmed.value = ''
  try {
    await deleteDetector(props.project, row.id)
    toast.success('Detector deleted: new failures stop matching it.')
    void load()
    if (wasArmed) void nextTick(() => newBtnEl.value?.focus({ preventScroll: true }))
  } catch (err) {
    if (isRuntimeOff(err)) {
      off.value = true
      toast.error(`Detector not deleted: ${RUNTIME_OFF_SHORT}`)
      return
    }
    const { message, guidance } = errorText(err)
    toast.error(`Detector not deleted: ${guidance ? `${message} ${guidance}` : message}`)
  } finally {
    deleting.value = false
  }
}

// ── the dialogs ──────────────────────────────────────────────────────

const editorOpen = ref(false)
const editorRow = ref<Detector | null>(null)
const editorPreviewOnOpen = ref(false)
/** bumped when an activation changed the trail under an open editor */
const editorRefreshKey = ref(0)
const activateOpen = ref(false)
const activateRow = ref<Detector | null>(null)

function startCreate(): void {
  editorRow.value = null
  editorPreviewOnOpen.value = false
  editorOpen.value = true
}

function startEdit(row: Detector): void {
  editorRow.value = row
  editorPreviewOnOpen.value = false
  editorOpen.value = true
}

function startPreview(row: Detector): void {
  editorRow.value = row
  editorPreviewOnOpen.value = true
  editorOpen.value = true
}

function startActivate(row: Detector): void {
  activateRow.value = row
  activateOpen.value = true
}

/** a create becomes an edit in place: the host swaps the row so the
 *  dialog's prop agrees with what the editor already holds */
function onSaved(row: Detector): void {
  editorRow.value = row
  void load()
}

function onRuntimeOff(): void {
  off.value = true
  editorOpen.value = false
  activateOpen.value = false
}

function onActivated(): void {
  editorRefreshKey.value++
  void load()
}
</script>

<template>
  <section
    class="det"
    :class="{ 'det-one-tier': tiersWithRows.length <= 1 }"
    aria-labelledby="det-h"
    data-testid="detectors-section"
  >
    <header class="det-head">
      <div class="det-head-text">
        <h2 id="det-h">
          JS detectors
        </h2>
        <p class="det-lede">
          Write a detector in JavaScript to group failures the built-in signature leaves apart. The server runs it on each failing result; results that get the same key form one group.
        </p>
      </div>
      <button
        type="button"
        class="tor-btn ghost small tor-ring-inset det-reload"
        title="Reload the detectors"
        data-testid="detectors-reload"
        @click="load()"
      >
        <TorIcon
          name="refresh"
          :size="14"
        />
      </button>
    </header>

    <p
      v-if="loading && !rows.length"
      class="tor-empty-note"
      aria-busy="true"
      data-testid="detectors-loading"
    >
      Loading detectors…
    </p>
    <TorErrorState
      v-else-if="loadCopy"
      :message="loadCopy.message"
      :guidance="loadCopy.guidance"
      :correlation-id="loadCopy.correlationId"
      data-testid="detectors-error"
      @retry="load()"
    />

    <template v-else>
      <!-- THE OFF STATE: readable from the start, every write verb waiting
           with the reason -->
      <div
        v-if="off"
        class="det-off"
        role="status"
        data-testid="detectors-off"
      >
        <TorIcon
          name="info"
          :size="14"
        />
        <p>{{ RUNTIME_OFF_REASON }}</p>
      </div>

      <!-- the toolbar: the tier picker + New -->
      <div
        v-if="rows.length"
        class="det-bar"
      >
        <div
          v-if="showPicker"
          class="det-picker"
          role="radiogroup"
          aria-label="Show detectors that apply to"
          data-testid="detectors-tier-picker"
        >
          <button
            v-for="t in ['', ...tiersWithRows] as Array<DetectorTier | ''>"
            :key="t"
            ref="pickerEls"
            type="button"
            role="radio"
            class="det-pick tor-ring-inset tor-nums tor-hit"
            :class="{ on: tier === t }"
            :aria-checked="tier === t"
            :tabindex="tier === t ? 0 : -1"
            :data-tier="t"
            :data-testid="`detectors-tier-${t || 'all'}`"
            @click="pickTier(t)"
            @keydown="pickTier(t, $event)"
          >
            {{ t === '' ? 'All' : TIER_LABEL[t] }} {{ (t === '' ? rows.length : countOf(t)).toLocaleString() }}
          </button>
        </div>
        <span
          v-else
          class="det-spacer"
        />
        <button
          v-if="authorable.length"
          ref="newBtnEl"
          type="button"
          class="tor-btn ghost small tor-ring-inset"
          :disabled="off"
          :title="verbTitle('New detector')"
          data-testid="detectors-new"
          @click="startCreate()"
        >
          <TorIcon
            name="plus"
            :size="12"
          />
          New detector
        </button>
      </div>

      <!-- THE STATES -->
      <TorEmptyState
        v-if="!rows.length && caps && !authorable.length"
        title="You can't write detectors from this project"
        hint="Org detectors need the org owner, space detectors a space admin who sees every project of the space unfiltered, and project detectors a project maintainer or admin."
        data-testid="detectors-empty-forbidden"
      />

      <TorEmptyState
        v-else-if="!rows.length"
        title="No detectors yet"
        hint="A detector is a small JavaScript function the server runs on each failing result. Results that get the same key form one group."
        data-testid="detectors-empty"
      >
        <button
          v-if="authorable.length"
          ref="newBtnEl"
          type="button"
          class="tor-btn primary"
          :disabled="off"
          data-testid="detectors-new"
          @click="startCreate()"
        >
          <TorIcon
            name="plus"
            :size="12"
          />
          New detector
        </button>
      </TorEmptyState>

      <p
        v-else-if="!visible.length"
        class="tor-empty-note"
        data-testid="detectors-tier-empty"
      >
        No {{ TIER_LABEL[tier as DetectorTier] }} detectors.
      </p>

      <!-- THE ROWS -->
      <ul
        v-else
        class="det-rows"
        data-testid="detectors-rows"
      >
        <li
          v-for="row in visible"
          :key="row.id"
          class="det-row"
          :class="{ armed: deleteArmed === row.id }"
          :data-tier="row.tier"
          :data-testid="`detectors-row-${row.id}`"
        >
          <!-- the tier: labelled only when another tier has rows too -->
          <span
            v-if="showPicker"
            class="det-tier"
            :title="tierReach(row.tier)"
          >{{ TIER_LABEL[row.tier] }}</span>
          <!-- the chip variant: bordered badge for rows (STYLEGUIDE §3.3) -->
          <TorEntityId
            :id="row.id"
            kind="detector"
            variant="chip"
            action="copy"
            class="det-id"
          />
          <span class="det-main">
            <span
              class="det-name"
              :title="row.name"
            >{{ row.name }}</span>
          </span>
          <!-- the second line: the type name and the state together -->
          <span class="det-sub">
            <code class="det-type tor-mono">{{ row.type }}</code>
            <span
              class="det-life-chip"
              :class="{ on: !!row.activeGenerationId }"
              :data-testid="`detectors-lifecycle-${row.id}`"
            >{{ lifecycleLabel(lifecycleOf(row)) }}</span>
          </span>
          <TorMetaLine
            v-if="rowFacts(row).some(Boolean)"
            class="det-facts"
            :items="rowFacts(row)"
            :title="rowFactsTitle(row)"
          />
          <span class="det-verbs">
            <!-- while the runtime is off, Edit is VIEW: the same dialog,
                 read-only (what is here stays readable) -->
            <button
              type="button"
              class="tor-btn ghost small tor-ring-inset"
              :data-mode="off ? 'view' : 'edit'"
              :title="off ? VIEW_WHILE_OFF_TITLE : 'Edit the detector and its code'"
              :data-testid="`detectors-edit-${row.id}`"
              @click="startEdit(row)"
            >
              {{ off ? 'View' : 'Edit' }}
            </button>
            <button
              v-if="row.draftGenerationId"
              type="button"
              class="tor-btn ghost small tor-ring-inset"
              :disabled="off"
              :title="verbTitle('Try the saved draft on recent failures')"
              :data-testid="`detectors-preview-${row.id}`"
              @click="startPreview(row)"
            >
              Preview
            </button>
            <button
              v-if="row.draftGenerationId"
              type="button"
              class="tor-btn ghost small tor-ring-inset"
              :disabled="off"
              :title="verbTitle('Make the saved draft the active version')"
              :data-testid="`detectors-activate-${row.id}`"
              @click="startActivate(row)"
            >
              Activate
            </button>
            <button
              v-if="deleteArmed !== row.id"
              ref="deleteBtnEls"
              type="button"
              class="tor-btn ghost small tor-ring-inset"
              :disabled="off || deleting"
              :data-row="row.id"
              :title="verbTitle('Delete the detector')"
              :data-testid="`detectors-delete-${row.id}`"
              @click="deleteArmed = row.id"
            >
              Delete
            </button>
          </span>
          <!-- the consequence, INLINE: never a native confirm -->
          <ConsequenceStrip
            v-if="deleteArmed === row.id"
            class="det-confirm"
            label="Confirm deleting the detector"
            :testid="`detectors-delete-confirm-${row.id}`"
            :copy="deleteCopy(row)"
            verb="Delete detector"
            :verb-testid="`detectors-delete-confirm-ok-${row.id}`"
            :busy="deleting"
            @confirm="remove(row)"
            @cancel="disarmDelete()"
          />
        </li>
      </ul>
    </template>

    <DetectorEditor
      v-model:open="editorOpen"
      :project="project"
      :row="editorRow"
      :capabilities="caps"
      :preview-on-open="editorPreviewOnOpen"
      :refresh-key="editorRefreshKey"
      :readonly="off"
      @saved="onSaved"
      @deleted="load()"
      @activate="startActivate($event)"
      @runtime-off="onRuntimeOff()"
    />

    <DetectorActivateDialog
      v-model:open="activateOpen"
      :project="project"
      :row="activateRow"
      @activated="onActivated()"
      @runtime-off="onRuntimeOff()"
    />
  </section>
</template>

<style scoped>
.det {
  /* the DET- chip's column: fixed, so every name starts at the same edge —
     TRUE FOR A CONSTANT-WIDTH CHIP ALONE, and only the id grammar's face is
     constant. The chip (the prefix, seven characters and a copy mark) reads
     `.tor-mono .tor-nums` at --tor-text-min since fix-narrow-tier-overflow:
     the interactive reset's `font: inherit` read the row's proportional face
     before it, and the real rows stood 121px and 120px by their glyphs (7
     and 8px spare), a scratch mount 125px (3px). The grammar's chip stands
     107px whatever the characters: 21px spare in the 128px here (115px
     after fix-contrast-sites-3's padding). The fixed track follows the FACE,
     never the id: a host that repainted the chip would outgrow it again */
  --det-id-col: 8rem;
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
}
.det-head {
  display: flex;
  align-items: flex-start;
  gap: var(--tor-space-3);
}
.det-head-text {
  flex: 1 1 auto;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.det-head h2 {
  margin: 0;
  font-size: var(--tor-text-lg);
  font-weight: 600;
  letter-spacing: var(--tor-tracking-tight);
}
.det-lede {
  margin: 0;
  max-width: 75ch;
  font-size: var(--tor-text-sm);
  line-height: var(--tor-lh-body);
  color: var(--color-text-secondary);
}
.det-reload {
  flex: none;
}
/* THE OFF STATE: a quiet note on the canvas step (what happened, what to
   do next); the list below stays readable */
.det-off {
  display: flex;
  align-items: flex-start;
  gap: var(--tor-space-1-5);
  padding: var(--tor-space-2) var(--tor-space-3);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-canvas);
}
.det-off :deep(svg) {
  flex: none;
  margin-top: 3px;
  color: var(--color-text-secondary);
}
.det-off p {
  margin: 0;
  font-size: var(--tor-text-sm);
  line-height: var(--tor-lh-body);
  color: var(--color-text-primary);
}
/* the toolbar: the tier picker (the settings scope switcher's segmented
   grammar) + New */
.det-bar {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  flex-wrap: wrap;
}
.det-spacer {
  flex: 1 1 auto;
}
.det-picker {
  display: inline-flex;
  align-items: center;
}
.det-pick {
  padding: 5px 14px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.det-pick + .det-pick {
  margin-left: -1px;
}
.det-pick:hover:not(.on) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.det-pick.on {
  background: var(--color-nav-item-bg-active);
  border-color: var(--color-accent-border);
  color: var(--color-nav-item-text-active);
  font-weight: 500;
}
/* THE ROWS: hairline separators, no zebra (the list-row pattern) */
.det-rows {
  list-style: none;
  margin: 0;
  padding: 0;
}
.det-row {
  display: grid;
  grid-template-columns: max-content var(--det-id-col) minmax(0, 1fr) max-content;
  grid-template-areas:
    'tier id main verbs'
    '. . sub facts';
  gap: var(--tor-space-1) var(--tor-space-3);
  align-items: center;
  padding: var(--tor-space-2) 0;
  border-bottom: 1px solid var(--color-border-subtle);
  font-size: var(--tor-text-sm);
}
/* ONE TIER: no per-row label (nothing to tell apart) */
.det-one-tier .det-row {
  grid-template-columns: var(--det-id-col) minmax(0, 1fr) max-content;
  grid-template-areas:
    'id main verbs'
    '. sub facts';
}
.det-tier {
  grid-area: tier;
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
}
/* the chip keeps its own width in the grid (a copy button would else
   stretch across its column) */
.det-id {
  grid-area: id;
  justify-self: start;
}
.det-main {
  grid-area: main;
  min-width: 0;
}
.det-name {
  display: block;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-weight: 500;
  color: var(--color-text-primary);
}
.det-sub {
  grid-area: sub;
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  min-width: 0;
}
.det-type {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: var(--tor-text-min);
  color: var(--color-text-secondary);
}
/* the state chip: accent subtle when a version is active, neutral for a
   draft (the text carries the state; color never does it alone) */
.det-life-chip {
  flex: none;
  padding: 0 5px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-min);
  white-space: nowrap;
}
.det-life-chip.on {
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
  color: var(--color-nav-item-text-active);
}
/* the facts (the active code hash, the last update): secondary, under the
   verbs; they wrap rather than clip */
.det-facts {
  grid-area: facts;
  justify-self: end;
  max-width: 100%;
}
.det-verbs {
  grid-area: verbs;
  justify-self: end;
  display: flex;
  align-items: center;
  gap: 4px;
  flex-wrap: wrap;
}
/* the armed strip: a full-row block under the verbs */
.det-confirm {
  grid-column: 1 / -1;
}
/* the narrow tier: the row reads as a stack */
@media (max-width: 640px) {
  .det-row {
    grid-template-columns: max-content minmax(0, 1fr);
    grid-template-areas:
      'tier id'
      'main main'
      'sub sub'
      'facts facts'
      'verbs verbs';
  }
  .det-one-tier .det-row {
    grid-template-areas:
      'id id'
      'main main'
      'sub sub'
      'facts facts'
      'verbs verbs';
  }
  .det-sub {
    flex-wrap: wrap;
  }
  .det-facts,
  .det-verbs {
    justify-self: start;
  }
}
/* THE FLOOR (openspec fix-touch-floors-settings, R3): the room the bands
   need under a finger. The verbs wrap 22px apart; a row's block padding
   keeps its verbs' band off the next row's id chip (14px above its paint);
   the bar's two lines (the tier picker, New detector) and the Reload's 44px
   width follow */
@media (pointer: coarse) {
  .det-reload {
    min-width: 44px;
  }
  .det-bar {
    row-gap: var(--tor-space-4);
  }
  .det-row {
    padding-block: var(--tor-space-5);
  }
  .det-verbs {
    row-gap: 22px;
  }
}
</style>

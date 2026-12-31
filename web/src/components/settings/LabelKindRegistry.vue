<script setup lang="ts">
/**
 * LabelKindRegistry: the project's property registry (M1 Project tab —
 * the "property management" ask). One row per label kind: display name
 * (empty = the kind), status (default | draft | confirmed), the three
 * usage surfaces (metadata · tree · facet), the hidden kill-switch, and
 * ordering.
 *
 * Write model = the API's: PUT /settings/label-kinds/{kind} per change
 * (toggles and order commit immediately; a failed write rolls back by
 * refetching), DELETE resets a custom row to its built-in default and
 * confirms a draft via status=confirmed. Drafts come from ingest
 * discovery (firstSeenAt) — confirming one promotes it to the registry.
 *
 * BELOW 1024 THE TABLE IS ROWS (openspec fix-touch-floors-settings, R1,
 * R2: 732 px wide at 820, its four chips wrapping in a narrow column): the
 * table wears base.css's shared rule in its early tier (`tor-tbl-rows
 * tor-tbl-rows-early`); the order arrows and the kind open the first line,
 * the status stands at the name's right (on the next line, at the right,
 * where the name's lane, 96 at least and 160 while it holds the rename
 * field, leaves it no room), each other column takes a line
 * with its word, and the verbs stand on a last line of their own (the
 * "Actions" head stays a visible word above the tiers, as it was). The
 * roles are WRITTEN here (table, rowgroup, row, columnheader, cell), and
 * each cell says which it is (`tor-cell-name`, `tor-cell-verb`, the fact
 * lines with their words in `data-word`, `tor-cell-verbs`). The offers
 * wrap inside ONE wrapper (`tor-cell-chips`): a second line starts under
 * the first chip, never under the word.
 *
 * FROM 1024 THE TABLE FOLLOWS ITS OWN ROOM (openspec
 * fix-settings-small-defects, R4, R6): the card names the container
 * `tbl-room` (600 px wide in 512 at 1024), base.css's third block draws the
 * phone's rows while it has less than 664 px, and this sheet's tier rules
 * repeat under them; the early tier's block of 641 to 1023 (the offers
 * beside "Hidden") is not repeated there.
 *
 * UNDER A COARSE POINTER (the lot's floors): the arrows, the pencil and
 * Reset stand 44 WIDE with their height kept (W); the kinds' name line
 * takes the shared rule's 44; the offers and "visible" keep their 22 px
 * boxes and wear the house's band (`tor-hit`), two lines of them 22 px
 * apart (the shared rule's room, at every width: from 1024, where the
 * table stays a table, the offers cell is then a real table cell, so its
 * row grows with its lines); Reload stands
 * 44 wide. Nothing moves under a fine pointer.
 */
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { api } from '@/api/client'
import { failText } from '@/lib/errorText'
import { useToastStore } from '@/stores/toast'
import { relTime } from '@/lib/format'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorPaneHeader from '@/components/ui/TorPaneHeader.vue'
import ConsequenceStrip from '@/components/defects/ConsequenceStrip.vue'
import type { LabelKind } from '@/api/types'

const props = defineProps<{ project: string }>()

const toast = useToastStore()
const kinds = ref<LabelKind[]>([])
const loading = ref(false)
const loadError = ref('')
const editingName = ref<string | null>(null)
const nameDraft = ref('')
/** rows with an in-flight write (renders a subtle busy state) */
const busy = ref(new Set<string>())

const sorted = computed(() => [...kinds.value].sort((a, b) => a.position - b.position || a.kind.localeCompare(b.kind)))

async function load() {
  if (!props.project) return
  loading.value = true
  loadError.value = ''
  try {
    const res = await api<{ data: LabelKind[] }>(`/api/v1/projects/${encodeURIComponent(props.project)}/settings/label-kinds`)
    kinds.value = res.data ?? []
  } catch (err) {
    // ux-overhaul F1: message + guidance through the shared helper
    loadError.value = failText('Label kinds did not load', err)
  } finally {
    loading.value = false
  }
}

onMounted(load)
watch(() => props.project, load)

/** one-field PUT; failure → toast + refetch (never a lying local state) */
/**
 * The label-kind PUT is a FULL-DOCUMENT upsert (the Go handler decodes
 * the body as a complete model.LabelKind struct — omitted fields become
 * zero values: `false` for bools, `0` for position). Every write sends
 * the CURRENT row with the delta applied, never a partial body.
 */
async function patch(kind: string, delta: Record<string, unknown>) {
  const current = kinds.value.find((k) => k.kind === kind)
  if (!current) return
  // the full row + the delta, with the server-enforced constraints
  const full: Record<string, unknown> = {
    displayName: current.displayName ?? '',
    position: current.position,
    useTree: current.useTree,
    useMetadata: current.useMetadata,
    useFacet: current.useFacet,
    useCase: current.useCase ?? false,
    hidden: current.hidden,
  }
  // status only for non-default kinds (the server refuses 'default');
  // the DELTA wins (confirming a draft sends 'confirmed', not the current)
  if (current.status && current.status !== 'default') full.status = current.status
  Object.assign(full, delta)
  busy.value.add(kind)
  try {
    // the PUT answers {"data": row} (envelope) — merge the ROW, or the
    // chip never re-renders and the toggle looks dead (user report a)
    const res = await api<{ data?: LabelKind }>(`/api/v1/projects/${encodeURIComponent(props.project)}/settings/label-kinds/${encodeURIComponent(kind)}`, {
      method: 'PUT',
      body: full,
    })
    const row = res.data
    const i = kinds.value.findIndex((k) => k.kind === kind)
    if (i >= 0 && row) kinds.value[i] = { ...kinds.value[i], ...row }
    else await load()
  } catch (err) {
    toast.error(failText(`Label kind "${kind}" not saved`, err))
    await load()
  } finally {
    busy.value.delete(kind)
  }
}

function toggle(k: LabelKind, field: 'useTree' | 'useMetadata' | 'useFacet' | 'hidden') {
  void patch(k.kind, { [field]: !k[field] })
}

function toggleUsage(k: LabelKind, field: 'useTree' | 'useMetadata' | 'useFacet' | 'useCase') {
  void patch(k.kind, { [field]: !k[field] })
}

async function confirmDraft(k: LabelKind) {
  await patch(k.kind, { status: 'confirmed' })
  toast.success(`"${k.displayName || k.kind}" confirmed: it stays in the registry`)
}

async function reset(kind: string) {
  busy.value.add(kind)
  try {
    await api(`/api/v1/projects/${encodeURIComponent(props.project)}/settings/label-kinds/${encodeURIComponent(kind)}`, { method: 'DELETE' })
    toast.success(`"${kind}" reset to default`)
    await load()
  } catch (err) {
    toast.error(failText('Reset failed', err))
  } finally {
    busy.value.delete(kind)
    confirmingKind.value = ''
  }
}

// --- reset: the house T2 inline confirm (ux-overhaul F4 — no
//     native confirm anywhere); the strip sits in place under the row
const confirmingKind = ref('')

// fix-round MUST 3 (the ConsequenceStrip cancel class): the row trigger
// is v-if'd away while the strip is open, so a cancel dropped focus on
// <body> — capture the triggers by ref and hand focus back after the
// strip unmounts
const rowTriggers = new Map<string, HTMLButtonElement>()
function setRowTrigger(key: string) {
  return (el: unknown) => {
    if (el) rowTriggers.set(key, el as HTMLButtonElement)
    else rowTriggers.delete(key)
  }
}
function cancelConfirm(key: string) {
  confirmingKind.value = ''
  void nextTick(() => rowTriggers.get(key)?.focus())
}

/** the strip's consequence sentence (what the reset does) */
function resetCopy(k: LabelKind): string {
  return `"${k.kind}" returns to its built-in default: the custom name, order and usage toggles are dropped.`
}

function editName(k: LabelKind) {
  editingName.value = k.kind
  nameDraft.value = k.displayName ?? ''
}

function onRenameEsc(e: KeyboardEvent) {
  if (e.isComposing || e.defaultPrevented) return
  e.preventDefault()
  editingName.value = null
}

function onRenameEnter(e: KeyboardEvent, k: LabelKind) {
  if (e.isComposing || e.keyCode === 229 || e.defaultPrevented) return
  e.preventDefault()
  void saveName(k)
}

async function saveName(k: LabelKind) {
  if (editingName.value !== k.kind) return
  editingName.value = null
  const name = nameDraft.value.trim()
  if (name === (k.displayName ?? '')) return
  await patch(k.kind, { displayName: name })
}

/** swap positions with the neighbor above/below (two PUTs, then refetch) */
async function move(index: number, dir: -1 | 1) {
  const a = sorted.value[index]
  const b = sorted.value[index + dir]
  if (!a || !b) return
  busy.value.add(a.kind)
  busy.value.add(b.kind)
  try {
    await api(`/api/v1/projects/${encodeURIComponent(props.project)}/settings/label-kinds/${encodeURIComponent(a.kind)}`, {
      method: 'PUT', body: { position: b.position },
    })
    await api(`/api/v1/projects/${encodeURIComponent(props.project)}/settings/label-kinds/${encodeURIComponent(b.kind)}`, {
      method: 'PUT', body: { position: a.position },
    })
    await load()
  } catch (err) {
    toast.error(failText('Reorder failed', err))
    await load()
  } finally {
    busy.value.delete(a.kind)
    busy.value.delete(b.kind)
  }
}

// --- drag-and-drop ordering (add-settings-ux P2; native HTML5 DnD, zero
// deps — the arrow buttons stay as the keyboard/a11y fallback and commit
// the identical position-swap PUTs) -------------------------------------------
const dragIndex = ref(-1)
const dragOverIndex = ref(-1)

function onDragStart(i: number, e: DragEvent) {
  dragIndex.value = i
  e.dataTransfer?.setData('text/plain', String(i)) // Firefox requires data
  if (e.dataTransfer) e.dataTransfer.effectAllowed = 'move'
}

function onDragOver(i: number, e: DragEvent) {
  if (dragIndex.value < 0 || dragIndex.value === i) return
  e.preventDefault()
  if (e.dataTransfer) e.dataTransfer.dropEffect = 'move'
  dragOverIndex.value = i
}

/** drop = commit the move: the dragged row takes the target's slot (a
 *  chain of adjacent swaps — the same server contract as the arrows) */
async function onDrop(i: number) {
  const from = dragIndex.value
  dragIndex.value = -1
  dragOverIndex.value = -1
  if (from < 0 || from === i) return
  const dir: -1 | 1 = i > from ? 1 : -1
  for (let cur = from; cur !== i; cur += dir) {
    await move(cur, dir)
  }
}
</script>

<template>
  <section
    class="card registry"
    aria-labelledby="lk-h"
  >
    <div class="card-head">
      <div>
        <TorPaneHeader
          id="lk-h"
          :level="2"
          inset="none"
          title="Label kinds"
        />
        <p class="hint">
          The property registry: which result label kinds exist and where each is offered.
          Drafts were discovered in recent results: confirm the ones that stay.
          <strong>Case label</strong> promotes a kind's values from the case's latest result
          to the case's label chips (severity, epic, feature, story, owner default on);
          everything else stays result-level.
        </p>
      </div>
      <button
        class="tor-btn ghost small reload"
        type="button"
        title="Reload the registry"
        aria-label="Reload the registry"
        @click="load"
      >
        <TorIcon
          name="refresh"
          :size="14"
        />
      </button>
    </div>

    <p
      v-if="loading && !kinds.length"
      class="state"
      aria-busy="true"
    >
      Loading label kinds…
    </p>
    <p
      v-else-if="loadError"
      class="state bad"
      role="alert"
      data-testid="lk-error"
    >
      {{ loadError }}
    </p>
    <p
      v-else-if="!sorted.length"
      class="state"
    >
      No label kinds yet: they appear once results are ingested.
    </p>

    <table
      v-else
      class="tbl tor-tbl-rows tor-tbl-rows-early"
      role="table"
    >
      <thead role="rowgroup">
        <tr role="row">
          <th role="columnheader"><span class="tor-sr">Order</span></th>
          <th role="columnheader">Kind</th>
          <th role="columnheader">Status</th>
          <th role="columnheader">Offered as</th>
          <th role="columnheader">Hidden</th>
          <th role="columnheader">Actions</th>
        </tr>
      </thead>
      <tbody role="rowgroup">
        <template
          v-for="(k, i) in sorted"
          :key="k.kind"
        >
          <tr
            :class="{ busy: busy.has(k.kind), dim: k.hidden, dragging: dragIndex === i, 'drag-over': dragOverIndex === i && dragIndex !== i }"
            draggable="true"
            data-testid="lk-row"
            role="row"
            @dragstart="onDragStart(i, $event)"
            @dragover="onDragOver(i, $event)"
            @drop.prevent="onDrop(i)"
            @dragend="dragIndex = -1; dragOverIndex = -1"
          >
            <td
              class="ord"
              role="cell"
            >
              <TorIcon
                class="grip"
                name="grip"
                :size="14"
              />
              <button
                class="iconbtn tor-hit"
                type="button"
                :disabled="i === 0"
                aria-label="Move up"
                @click="move(i, -1)"
              >
                <TorIcon
                  name="sort-up"
                  :size="14"
                />
              </button>
              <button
                class="iconbtn tor-hit"
                type="button"
                :disabled="i === sorted.length - 1"
                aria-label="Move down"
                @click="move(i, 1)"
              >
                <TorIcon
                  name="sort-down"
                  :size="14"
                />
              </button>
            </td>
            <td
              class="kindcell tor-cell-name"
              role="cell"
            >
              <template v-if="editingName === k.kind">
                <input
                  v-model="nameDraft"
                  class="name-input"
                  type="text"
                  maxlength="64"
                  aria-label="Display name"
                  @keydown.enter="onRenameEnter($event, k)"
                  @keydown.esc="onRenameEsc"
                  @blur="saveName(k)"
                >
              </template>
              <template v-else>
                <span class="kind tor-mono">{{ k.kind }}</span>
                <button
                  v-if="k.displayName"
                  class="displayname tor-hit"
                  type="button"
                  title="Rename"
                  @click="editName(k)"
                >
                  {{ k.displayName }}
                </button>
                <button
                  v-else
                  class="iconbtn rename tor-hit"
                  type="button"
                  title="Add a display name"
                  aria-label="Rename"
                  @click="editName(k)"
                >
                  <TorIcon
                    name="pencil"
                    :size="12"
                  />
                </button>
              </template>
            </td>
            <td
              class="tor-cell-verb"
              role="cell"
            >
              <span
                class="status"
                :class="k.status"
                :data-testid="`lk-status-${k.kind}`"
              >
                <template v-if="k.status === 'draft' && k.firstSeenAt">
                  draft · found {{ relTime(k.firstSeenAt) }}
                </template>
                <template v-else>{{ k.status }}</template>
              </span>
            </td>
            <td
              class="offers tor-cell-fact"
              data-word="Offered as"
              role="cell"
            >
              <span class="tor-cell-chips">
                <button
                  v-for="f in (['useMetadata', 'useTree', 'useFacet', 'useCase'] as const)"
                  :key="f"
                  class="offer tor-hit"
                  type="button"
                  :aria-pressed="k[f]"
                  :class="{ on: k[f] }"
                  :data-testid="`lk-${k.kind}-${f}`"
                  :title="f === 'useCase' ? `Case label: this kind's values promote from the case's latest result to the case's label chips` : undefined"
                  @click="toggleUsage(k, f)"
                >
                  {{ f === 'useMetadata' ? 'metadata' : f === 'useTree' ? 'tree' : f === 'useFacet' ? 'filter facet' : 'case label' }}
                </button>
              </span>
            </td>
            <td
              class="tor-cell-fact"
              data-word="Hidden"
              role="cell"
            >
              <button
                class="offer tor-hit"
                type="button"
                role="switch"
                :aria-checked="k.hidden"
                :class="{ on: k.hidden, danger: k.hidden }"
                :data-testid="`lk-${k.kind}-hidden`"
                :title="k.hidden ? 'Hidden everywhere: click to show' : 'Click to hide from every surface'"
                @click="toggle(k, 'hidden')"
              >
                {{ k.hidden ? 'hidden' : 'visible' }}
              </button>
            </td>
            <td
              class="acts"
              :class="k.status !== 'default' ? 'tor-cell-verbs' : undefined"
              role="cell"
            >
              <button
                v-if="k.status === 'draft' && confirmingKind !== k.kind"
                class="tor-btn ghost small"
                type="button"
                :data-testid="`lk-confirm-${k.kind}`"
                @click="confirmDraft(k)"
              >
                Confirm
              </button>
              <button
                v-if="k.status !== 'default' && confirmingKind !== k.kind"
                :ref="setRowTrigger(k.kind)"
                class="iconbtn tor-hit"
                type="button"
                title="Reset to default"
                aria-label="Reset to default"
                :data-testid="`lk-reset-${k.kind}`"
                :disabled="busy.has(k.kind)"
                @click="confirmingKind = k.kind"
              >
                <TorIcon
                  name="trash"
                  :size="12"
                />
              </button>
            </td>
          </tr>
          <tr
            v-if="confirmingKind === k.kind"
            class="confirm-row"
            role="row"
          >
            <td
              :colspan="6"
              role="cell"
            >
              <ConsequenceStrip
                :label="`Reset ${k.kind} to default`"
                :copy="resetCopy(k)"
                verb="Reset"
                :busy="busy.has(k.kind)"
                :testid="`lk-confirm-strip-${k.kind}`"
                :verb-testid="`lk-confirm-strip-verb-${k.kind}`"
                @confirm="reset(k.kind)"
                @cancel="cancelConfirm(k.kind)"
              />
            </td>
          </tr>
        </template>
      </tbody>
    </table>
  </section>
</template>

<style scoped>
/* the card is the table's ROOM (openspec fix-settings-small-defects, R4,
   R6): it names the container `tbl-room`, and from 1024, while it has less
   than 664 px, base.css's third block draws the table as rows */
.registry {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
  container: tbl-room / inline-size;
}
.card-head {
  display: flex;
  align-items: flex-start;
  gap: var(--tor-space-3);
}
.card-head > div {
  flex: 1;
}
.hint {
  margin: 4px 0 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
  max-width: 68ch;
}
.state {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
}
.state.bad {
  color: var(--color-intent-danger-text);
}
.tbl {
  width: 100%;
  border-collapse: collapse;
  font-size: var(--tor-text-sm);
}
th {
  text-align: left;
  font-weight: 500;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  padding: 4px 8px 6px 0;
  border-bottom: 1px solid var(--color-border-subtle);
}
td {
  padding: 7px 8px 7px 0;
  border-bottom: 1px solid var(--color-border-subtle);
  vertical-align: middle;
}
tr.busy {
  opacity: 0.55;
}
/* native DnD ordering affordances (add-settings-ux P2) */
tr.dragging,
li.dragging {
  opacity: 0.45;
}
tr.drag-over,
li.drag-over {
  outline: 2px dashed var(--color-focus-ring);
  outline-offset: -2px;
}
tr[draggable='true'],
li[draggable='true'] {
  cursor: grab;
}
tr[draggable='true']:active,
li[draggable='true']:active {
  cursor: grabbing;
}
/* a hidden kind is quiet by its ink, never by opacity (openspec
 * fix-settings-small-defects, R1): its key and its display name take the
 * muted ink; the red "hidden" says the state, and every verb stays as live
 * as a live kind's */
tr.dim .kind,
tr.dim .displayname {
  color: var(--color-text-muted);
}
/* the display name is a button: under the pointer it rests on its hover
 * fill, where the muted ink reads 4.09:1 in light, and takes the fill's
 * tier, the secondary ink (R3; 5.50:1) */
tr.dim .displayname:hover {
  color: var(--color-text-secondary);
}
.ord {
  white-space: nowrap;
  width: 72px;
}
.grip {
  color: var(--color-text-muted);
  opacity: 0.55;
  margin-right: 2px;
  vertical-align: middle;
}
.iconbtn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  border: none;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
}
.iconbtn:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.iconbtn:disabled {
  opacity: 0.3;
  cursor: default;
}
.kindcell {
  min-width: 140px;
}
.kind {
  color: var(--color-text-secondary);
  font-size: var(--tor-text-sm);
  margin-right: 8px;
}
.displayname {
  border: none;
  background: none;
  padding: 1px 5px;
  margin-left: -5px;
  border-radius: var(--tor-radius-control);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: text;
}
.displayname:hover {
  background: var(--color-control-bg-hover);
}
.name-input {
  height: 26px;
  width: 160px;
  padding: 0 7px;
  border: 1px solid var(--color-focus-ring);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-primary);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
}
.status {
  display: inline-block;
  padding: 1px 8px;
  border-radius: var(--tor-radius-pill);
  border: 1px solid var(--color-border-default);
  background: var(--color-control-bg);
  /* audit cluster 2 (R0-a): chips on control fills — secondary is the
   * fill tier (L21) */
  color: var(--color-text-secondary);
  font-size: var(--tor-text-2xs);
  line-height: 16px;
  white-space: nowrap;
}
.status.confirmed {
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
}
/* draft is a PENDING state, not a failure (critic round 1, finding 6):
 * never the salmon failure hue, which stays reserved for data. Its chip
 * wears the fill's ink tier (L21: secondary on a control fill; the skipped
 * status's slate read 4.36:1 in light, openspec fix-settings-small-defects,
 * R11) and is told from "default" by its words and its stronger border
 * ("draft · found 1mo ago"), never by a test status's colour */
.status.draft {
  border-color: var(--color-border-strong, var(--color-border-default));
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
}
/* above the tiers the offers cell is the flex box it always was (an anonymous
 * cell wraps it, and its chips' line sat by the row's baseline: a real cell
 * would set them 1.5 px lower under a mouse at 1440; under a coarse pointer it
 * is a real cell, see the block at the end); the wrapper is its one
 * item. Inside the tiers the shared row rule lays the cell out (its marker
 * out-ranks this rule) and the wrapper takes the lane */
.offers {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
}
.tor-cell-chips {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
}
.offer {
  padding: 1px 9px;
  border-radius: var(--tor-radius-control);
  border: 1px solid var(--color-border-default);
  background: var(--color-control-bg);
  /* audit cluster 2 (R0-a): a chip on a control fill — secondary is
   * the fill tier (L21) */
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-2xs);
  line-height: 18px;
  cursor: pointer;
  white-space: nowrap;
}
.offer:hover {
  color: var(--color-text-primary);
}
.offer.on {
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
}
.offer.on.danger {
  border-color: var(--color-intent-danger-border, var(--color-border-default));
  background: var(--color-intent-danger-bg-subtle, var(--color-control-bg));
  color: var(--color-intent-danger-text);
}
.acts {
  text-align: right;
  white-space: nowrap;
}
.confirm-row > td {
  padding: var(--tor-space-1) 0 var(--tor-space-2);
  border-bottom: 1px solid var(--color-border-subtle);
}

/* the name's lane (the shared rule's floor): 96 keeps a kind such as "layer"
 * on one line beside its pencil, 160 holds the rename field; where the line
 * has no room for both, the status takes the next one, at the right */
.kindcell {
  --tbl-name-min: 96px;
}
.kindcell:has(.name-input) {
  --tbl-name-min: 160px;
}
.tor-cell-verb {
  margin-left: auto;
}
/* in the rows the cell's own gap stands between the kind and its display
 * name (8, as at a table), and the name's text starts at the cell's edge when
 * it wraps: the two rules outweigh the shared row rule's `margin-left: 0` */
@media (max-width: 1023px) {
  .tbl.tor-tbl-rows.tor-tbl-rows-early .kind {
    margin-right: 0;
  }
  .tbl.tor-tbl-rows.tor-tbl-rows-early .displayname {
    margin-left: -5px;
  }
}
/* the same from 1024 where the card has less than 664 px of room (openspec
   fix-settings-small-defects, R6): CSS cannot join a window's condition with
   a container's, so the declarations repeat, as base.css's do; a unit cell
   holds the two blocks equal (settingsTableRows.spec.ts) */
@media (min-width: 1024px) {
  @container tbl-room (width < 664px) {
    .tbl.tor-tbl-rows.tor-tbl-rows-early .kind {
      margin-right: 0;
    }
    .tbl.tor-tbl-rows.tor-tbl-rows-early .displayname {
      margin-left: -5px;
    }
  }
}

/* the floor's widths (openspec fix-touch-floors-settings, lot 2): under a
 * coarse pointer an icon-only verb stands 44 WIDE with its height kept
 * (the arrows, the pencil, Reset, Reload); the room between two lines of
 * chips is the shared rule's (base.css). The bands are
 * `tor-hit`'s. Nothing moves under a fine pointer */
@media (pointer: coarse) {
  .iconbtn,
  .reload {
    min-width: 44px;
    justify-content: center;
  }
  /* the kind's verb (the pencil, or the name itself) carries its own room:
   * beside the kind it costs nothing (the name line is 44 anyway); wrapped
   * under a long kind, its band would reach the offers' line below it */
  .kindcell > button {
    margin-block: 10px;
  }
}
/* where the table STAYS a table from 1024 (664 px of room or more) under a
 * coarse pointer the offers cell is a REAL cell: as a flex box it stands
 * inside an anonymous one, where the shared row's 45 px is a hard height, and
 * two lines of chips ran out of their row into the next; in a narrower room the
 * table is rows and the shared rule's block wins by weight */
@media (pointer: coarse) and (min-width: 1024px) {
  .offers {
    display: table-cell;
  }
}
</style>

<script setup lang="ts">
/**
 * LinkTypesEditor (add-defect-typed-links task 2): the org-wide link-type
 * registry editor at the global settings scope — label, icon (the TorIcon
 * LINK_ICONS palette grid), has_state toggle, drag order, and the builtin
 * issue protections (relabelable, never deletable, its state lifecycle
 * locked — the tracker plane depends on it). Write model = the API's:
 * PUT /api/v1/config/link-types full-replace (the list order IS the
 * position); a type links still reference refuses the drop with its
 * count (409) and the editor surfaces exactly which.
 *
 * THE COARSE FLOOR (openspec fix-touch-floors-settings, lot 3; the design's
 * lot 3 table): the painted boxes stay under a mouse. Under a finger the
 * order pair stands side by side, 44 by 28 each, banded to the 44 height
 * (two stacked floors would need 88 px of row: R4's first X); the icon
 * trigger stands 44 wide with its height kept (W); the open/closed label
 * and the remove verb take the 44 box (R4's X: a label that holds a control
 * takes the box floor, never a band, and so does a verb beside it); the
 * picker's icons are 44 squares, five in a row at the compact tier and ten
 * above, the picker itself never past its row at any width (K7 at 320).
 * Those boxes make a row wider than a tablet's pane, so under a finger it
 * wraps at every width, and above the compact tier a remove verb keeps its
 * column at the right. A wrapped row's lines keep the base's 8 px gap: the
 * only reach in them is the arrows' and the icon's 8 (every other line holds
 * 44 px boxes or inputs), so no band meets a neighbour's paint (R3). At the
 * compact tier the key field gives width (R4): from 360 it stands beside its
 * icon and the row is three lines; at 320 it keeps a line of its own.
 */
import { computed, onMounted, ref } from 'vue'
import { api } from '@/api/client'
import { failText } from '@/lib/errorText'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorPaneHeader from '@/components/ui/TorPaneHeader.vue'
import { useWriteQueue } from './autosave'
import { LINK_ICONS } from '@/lib/linkIcons'

interface TypeRow {
  key: string
  label: string
  icon: string
  hasState: boolean
  builtin: boolean
  /** new-this-session row (its key still editable: the add wrote it with
   *  its placeholder key, the owner renames it through the full replace) */
  fresh?: boolean
}

const rows = ref<TypeRow[]>([])
const loading = ref(false)
const loadError = ref('')
const saveError = ref('')
const queue = useWriteQueue()

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const res = await api<{ data: { types: TypeRow[] } }>('/api/v1/config/link-types')
    rows.value = (res.data.types ?? []).map((t) => ({ ...t }))
  } catch (err) {
    loadError.value = failText('Link types did not load', err)
  } finally {
    loading.value = false
  }
}

onMounted(load)

// --- row edits: each is a change that writes at once -----------------------

/** the client's check per row: a blank label or key is never written (the
 *  error at the field); '' when the row passes */
function rowError(row: TypeRow): string {
  if (row.builtin) return row.label.trim() ? '' : 'The built-in type needs a label.'
  if (!row.key.trim()) return 'A key is required.'
  if (!row.label.trim()) return 'A label is required.'
  return ''
}
/** every row passes the client's check (the gate of the whole write) */
const rowsValid = computed(() => rows.value.length > 0 && rows.value.every((r) => !rowError(r)))

/** a label's commit: the text is the row's (typed), the write on the change */
function setLabel(row: TypeRow, label: string) {
  row.label = label
  saveError.value = ''
}

/** a fresh key's commit: the key is the row's (typed), the write on the change */
function setKey(row: TypeRow, key: string) {
  if (row.builtin) return // the builtin's key is its identity
  row.key = key
  saveError.value = ''
}

function toggleState(row: TypeRow) {
  if (row.builtin) return // the lifecycle is locked server-side
  row.hasState = !row.hasState
  commit()
}

/** Add type is a change: the fresh row (a free placeholder key and label,
 *  valid) is written at once; the owner renames it through later writes */
function addRow() {
  // a free key the seed set never uses; the owner renames everything
  let n = rows.value.length + 1
  while (rows.value.some((r) => r.key === `type-${n}`)) n++
  rows.value.push({ key: `type-${n}`, label: `Type ${n}`, icon: 'link', hasState: false, builtin: false, fresh: true })
  commit()
}

/** a removal is a change: written at once (a type links still reference
 *  refuses the drop: the row returns with the guidance) */
function dropRow(row: TypeRow) {
  if (row.builtin) return
  rows.value = rows.value.filter((r) => r.key !== row.key)
  commit()
}

// --- ordering (native DnD — the arrows stay as the a11y fallback) -------------

function move(index: number, dir: -1 | 1) {
  const target = index + dir
  if (target < 0 || target >= rows.value.length) return
  const [row] = rows.value.splice(index, 1)
  rows.value.splice(target, 0, row!)
  commit()
}

const dragIndex = ref(-1)
const dragOverIndex = ref(-1)

function onDragStart(i: number, e: DragEvent) {
  dragIndex.value = i
  e.dataTransfer?.setData('text/plain', String(i))
  if (e.dataTransfer) e.dataTransfer.effectAllowed = 'move'
}

function onDragOver(i: number, e: DragEvent) {
  if (dragIndex.value < 0 || dragIndex.value === i) return
  e.preventDefault()
  if (e.dataTransfer) e.dataTransfer.dropEffect = 'move'
  dragOverIndex.value = i
}

function onDrop(i: number) {
  const from = dragIndex.value
  dragIndex.value = -1
  dragOverIndex.value = -1
  if (from < 0 || from === i) return
  const dir: -1 | 1 = i > from ? 1 : -1
  for (let cur = from; cur !== i; cur += dir) {
    const [row] = rows.value.splice(cur, 1)
    rows.value.splice(cur + dir, 0, row!)
  }
  commit()
}

// --- the icon picker popover ---------------------------------------------------

const iconPickerFor = ref('')

function iconOf(row: TypeRow): string {
  return LINK_ICONS.includes(row.icon) ? row.icon : 'link'
}

function pickIcon(row: TypeRow, icon: string) {
  row.icon = icon
  iconPickerFor.value = ''
  commit()
}

// --- the write (PUT full replace; list order = position) ------------------------

/** a change: written when every row passes the client's check (a blank
 *  label or key holds the write; the error is at the field) */
function commit(): void {
  if (!rowsValid.value || loading.value) return
  write()
}

function write(): void {
  queue.run(async () => {
    // the gate again, when the write runs: a held write composes from the
    // live rows, and a label cleared meanwhile must not be written (the
    // code review, item 2)
    if (!rowsValid.value) return
    saveError.value = ''
    try {
      // the server's list is what was sent: the rows stay the user's (their
      // text, their fresh flags), nothing is replaced under them
      await api('/api/v1/config/link-types', {
        method: 'PUT',
        body: {
          types: rows.value.map((r) => ({
            key: r.key.trim(),
            label: r.label.trim(),
            icon: iconOf(r),
            ...(r.builtin ? {} : { hasState: r.hasState }),
          })),
        },
      })
    } catch (err) {
      // the 409 in-use refusal names the types and their counts; the
      // editor surfaces the guidance verbatim (which rows to keep)
      saveError.value = failText('Saving link types failed', err)
      await reconcile()
    }
  })
}

/** after a refusal the list is the server's (a refused removal is undone:
 *  the type is still there; a refused add or rename is gone), with the
 *  text of the rows present on both sides kept (the user's edits) */
async function reconcile(): Promise<void> {
  try {
    const res = await api<{ data: { types: TypeRow[] } }>('/api/v1/config/link-types')
    const server = (res.data.types ?? []).map((t) => ({ ...t }))
    const mine = new Map(rows.value.map((r) => [r.key, r]))
    rows.value = server.map((t) => {
      const m = mine.get(t.key)
      return t.builtin || !m ? t : { ...t, label: m.label, icon: m.icon, hasState: m.hasState }
    })
  } catch {
    /* the read failed too: the rows stay as they are, the error says the rest */
  }
}
</script>

<template>
  <section
    class="card"
    aria-labelledby="lt-h"
    data-testid="link-types-editor"
  >
    <div class="head">
      <div>
        <TorPaneHeader
          :level="2"
          inset="none"
          title="Link types"
        />
        <p class="hint">
          The org-wide registry every defect and case link groups by. The
          order below is the render order; Issue is built in (the tracker
          plane depends on it: relabel it, never remove it). Every change
          saves at once.
        </p>
      </div>
      <div class="head-actions">
        <button
          class="btn tor-hit"
          type="button"
          data-testid="link-types-add"
          :disabled="loading"
          @click="addRow"
        >
          <TorIcon
            name="plus"
            :size="14"
          /> Add type
        </button>
      </div>
    </div>

    <p
      v-if="loadError"
      class="err"
      data-testid="link-types-load-error"
    >
      {{ loadError }}
    </p>
    <p
      v-else-if="saveError"
      class="err"
      data-testid="link-types-save-error"
    >
      {{ saveError }}
      <button
        class="dismiss tor-hit-square"
        type="button"
        aria-label="Dismiss the error"
        @click="saveError = ''"
      >
        <TorIcon
          name="x"
          :size="12"
        />
      </button>
    </p>
    <div
      v-if="loading"
      class="loading"
      aria-busy="true"
    >
      Loading link types…
    </div>
    <ol
      v-else
      class="rows"
      aria-label="Link types in render order"
    >
      <li
        v-for="(row, i) in rows"
        :key="row.key + (row.fresh ? '-fresh' : '')"
        class="row"
        :class="{ over: dragOverIndex === i && dragIndex >= 0 && dragIndex !== i }"
        :data-testid="`link-type-row-${row.key}`"
        draggable="true"
        @dragstart="(e) => onDragStart(i, e)"
        @dragover="(e) => onDragOver(i, e)"
        @drop="onDrop(i)"
        @dragend="dragIndex = -1; dragOverIndex = -1"
      >
        <span
          class="grip"
          :title="`Drag to reorder (row ${i + 1} of ${rows.length})`"
          aria-hidden="true"
        ><TorIcon
          name="grip"
          :size="14"
        /></span>
        <span class="orderctl">
          <button
            class="mini tor-hit"
            type="button"
            :aria-label="`Move ${row.label} up`"
            :disabled="i === 0"
            @click="move(i, -1)"
          ><TorIcon
            name="chevron-up"
            :size="12"
          /></button>
          <button
            class="mini tor-hit"
            type="button"
            :aria-label="`Move ${row.label} down`"
            :disabled="i === rows.length - 1"
            @click="move(i, 1)"
          ><TorIcon
            name="chevron-down"
            :size="12"
          /></button>
        </span>
        <button
          class="iconbtn tor-hit"
          type="button"
          :aria-label="`Pick the icon for ${row.label}`"
          :title="`Icon: ${iconOf(row)}`"
          :data-testid="`link-type-icon-${row.key}`"
          @click.stop="iconPickerFor = iconPickerFor === row.key ? '' : row.key"
        >
          <TorIcon
            :name="iconOf(row)"
            :size="16"
          />
        </button>
        <div
          v-if="iconPickerFor === row.key"
          class="picker"
          :data-testid="`link-type-iconpicker-${row.key}`"
        >
          <button
            v-for="ic in LINK_ICONS"
            :key="ic"
            class="pick"
            type="button"
            :class="{ on: ic === iconOf(row) }"
            :aria-label="`Icon ${ic}`"
            @click.stop="pickIcon(row, ic)"
          >
            <TorIcon
              :name="ic"
              :size="14"
            />
          </button>
        </div>
        <input
          class="key tor-mono"
          type="text"
          :value="row.key"
          :readonly="row.builtin || !row.fresh"
          :title="row.builtin
            ? 'The builtin type\'s key is its identity: relabel it instead'
            : row.fresh ? 'The registry key (lowercase slug)' : 'Keys are fixed once saved: add a new type to rename'"
          :aria-label="`Key for ${row.label}`"
          :aria-invalid="row.builtin ? false : !row.key.trim()"
          :data-testid="`link-type-key-${row.key}`"
          @input="setKey(row, ($event.target as HTMLInputElement).value)"
          @change="commit"
        >
        <input
          class="label"
          type="text"
          :value="row.label"
          aria-label="Label"
          :aria-invalid="!row.label.trim()"
          :data-testid="`link-type-label-${row.key}`"
          @input="setLabel(row, ($event.target as HTMLInputElement).value)"
          @change="commit"
        >
        <label class="statetoggle tor-hit">
          <input
            type="checkbox"
            :checked="row.hasState"
            :disabled="row.builtin"
            :title="row.builtin
              ? 'Issue keeps its open/closed lifecycle: the tracker plane renders state on it'
              : 'A stateful type carries the open/closed lifecycle'"
            :data-testid="`link-type-state-${row.key}`"
            @change="toggleState(row)"
          >
          open/closed
        </label>
        <span
          v-if="row.builtin"
          class="badge"
          title="The builtin type: relabelable, never deletable"
        >built in</span>
        <span
          v-if="rowError(row)"
          class="row-err"
          role="alert"
          :data-testid="`link-type-error-${row.key}`"
        >{{ rowError(row) }}</span>
        <button
          class="mini danger"
          type="button"
          :disabled="row.builtin"
          :title="row.builtin
            ? 'The builtin issue type cannot be removed: the tracker plane depends on it'
            : 'Remove this type (refuses while links use it)'"
          :aria-label="`Remove ${row.label}`"
          :data-testid="`link-type-remove-${row.key}`"
          @click="dropRow(row)"
        >
          <TorIcon
            name="x"
            :size="12"
          />
        </button>
      </li>
    </ol>
  </section>
</template>

<script lang="ts">
export default { name: 'LinkTypesEditor' }
</script>

<style scoped>
.card {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
  padding: var(--tor-space-4);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
}
.head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: var(--tor-space-3);
  flex-wrap: wrap;
}
.hint {
  margin: 2px 0 0;
  max-width: 56ch;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.head-actions {
  display: inline-flex;
  gap: var(--tor-space-2);
}
.btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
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
.btn:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.btn:disabled {
  opacity: 0.55;
  cursor: default;
}
.err {
  margin: 0;
  color: var(--color-intent-danger-text);
  font-size: var(--tor-text-sm);
}
.err .dismiss {
  margin-left: 6px;
  border: 0;
  background: none;
  color: inherit;
  cursor: pointer;
}
/* the client's check, at the row (a blank label or key) */
.row-err {
  color: var(--color-intent-danger-text);
  font-size: var(--tor-text-xs);
  white-space: nowrap;
}
.loading {
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.rows {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.row {
  position: relative;
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  padding: 6px var(--tor-space-2);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
}
.row.over {
  border-color: var(--color-accent-border);
}
.grip {
  color: var(--color-text-muted);
  cursor: grab;
}
.orderctl {
  display: inline-flex;
  flex-direction: column;
  gap: 1px;
}
.mini {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 20px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-secondary);
  cursor: pointer;
}
.orderctl .mini {
  height: 14px;
}
.mini:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.mini:disabled {
  opacity: 0.45;
  cursor: default;
}
.mini.danger:hover:not(:disabled) {
  color: var(--color-intent-danger-text);
}
.iconbtn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 30px;
  height: 28px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-secondary);
  cursor: pointer;
}
.iconbtn:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.picker {
  position: absolute;
  top: calc(100% + 4px);
  left: 72px;
  z-index: 30;
  display: grid;
  grid-template-columns: repeat(10, 26px);
  gap: 2px;
  padding: 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-popover);
  background: var(--color-bg-overlay);
  box-shadow: var(--tor-shadow-overlay);
}
.pick {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 26px;
  border: 1px solid transparent;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-secondary);
  cursor: pointer;
}
.pick:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.pick.on {
  border-color: var(--color-accent-border);
  color: var(--color-text-primary);
}
.key {
  width: 150px;
  height: 28px;
  padding: 0 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-primary);
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
}
.label {
  flex: 1;
  min-width: 120px;
  height: 28px;
  padding: 0 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-primary);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
}
.key[readonly],
.label[readonly] {
  color: var(--color-text-secondary);
}
.statetoggle {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  white-space: nowrap;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.statetoggle input {
  accent-color: var(--color-intent-primary-bg);
}
/* S-C3 #3 (audit cluster 2, R0-a): the chip sits on the row's control
 * fill — muted is surface-only (L21); secondary is the fill tier */
.badge {
  padding: 1px 7px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-pill);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-2xs);
  white-space: nowrap;
}
/* the row wraps on the COMPACT TIER (the one literal from
 * lib/viewport.ts — the former ad-hoc 720px broke the tier law;
 * fix-case-view-parity's gate round migrated it) */
@media (max-width: 640px) {
  .row {
    flex-wrap: wrap;
  }
  .label {
    flex-basis: 100%;
  }
}

/* THE COARSE FLOOR (openspec fix-touch-floors-settings, lot 3; R3's cures
 * by the design's own table). THE FLOOR FOLLOWS THE POINTER, the layout the
 * width: every rule here stands under (pointer: coarse) alone, so a mouse
 * at any width draws the base's boxes (the journey's D1 cell holds them).
 * The band (base.css's tor-hit) reaches (44 - box) / 2 past the paint; a
 * later sibling's band would eat it, so two lines whose bands would meet
 * stand far enough apart (here none meet: a row has one banded line). */
@media (pointer: coarse) {
  /* the boxes below make the row's least width about 100 px wider: it wraps
   * at every width, not at the compact tier alone */
  .row {
    flex-wrap: wrap;
  }
  /* R4, X: the order pair side by side, 44 by 28 each (banded to 44 tall) */
  .orderctl {
    flex-direction: row;
    gap: 1px;
  }
  .orderctl .mini {
    width: 44px;
    height: 28px;
  }
  /* W: the icon trigger stands 44 wide, its height kept */
  .iconbtn {
    min-width: 44px;
  }
  /* R4, X: the open/closed label holds a checkbox, so it takes the box
   * floor: tor-hit's band alone would lose its inset to a later sibling. It
   * wears tor-hit as every checkbox's label does; on a 44 px box the band
   * reaches nothing past the paint */
  .statetoggle {
    min-height: 44px;
  }
  /* R4, X: the remove verb beside it, a 44 px square */
  .mini.danger {
    width: 44px;
    height: 44px;
  }
  /* R4, X: the picker's icons, a grid without room: ten in a row above the
   * compact tier, standing 476 px wide; the picker hangs under the icon it
   * picks for, and never past its row (min(): the row's own width decides) */
  .pick {
    width: 44px;
    height: 44px;
  }
  .picker {
    grid-template-columns: repeat(10, 44px);
    left: min(127px, calc(100% - 476px));
  }
}
/* above the compact tier a remove verb that wraps stands at the right edge,
 * in the other rows' column */
@media (pointer: coarse) and (min-width: 641px) {
  .mini.danger {
    margin-left: auto;
  }
}
/* the compact tier: five in a row (246 px), from the row's own left edge,
 * where the icon it picks for stands past the row's width; and the key field
 * gives width (R4). A line is broken on the basis, before anything shrinks,
 * so the basis is the least width: the field stands beside its icon from 360
 * and grows to its 150; at 320 it has no room there and takes its own line */
@media (pointer: coarse) and (max-width: 640px) {
  .picker {
    grid-template-columns: repeat(5, 44px);
    left: 0;
  }
  .key {
    flex: 1 1 108px;
    min-width: 108px;
    max-width: 150px;
  }
}
</style>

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
 */
import { computed, onMounted, ref } from 'vue'
import { api } from '@/api/client'
import { failText } from '@/lib/errorText'
import { useToastStore } from '@/stores/toast'
import TorIcon from '@/components/TorIcon.vue'
import { LINK_ICONS } from '@/lib/linkIcons'

interface TypeRow {
  key: string
  label: string
  icon: string
  hasState: boolean
  builtin: boolean
  /** new-this-session row (its key still editable) */
  fresh?: boolean
}

const toast = useToastStore()
const rows = ref<TypeRow[]>([])
const loading = ref(false)
const loadError = ref('')
const saveError = ref('')
const saving = ref(false)
const dirty = ref(false)

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const res = await api<{ data: { types: TypeRow[] } }>('/api/v1/config/link-types')
    rows.value = (res.data.types ?? []).map((t) => ({ ...t }))
    dirty.value = false
  } catch (err) {
    loadError.value = failText('Link types did not load', err)
  } finally {
    loading.value = false
  }
}

onMounted(load)

// --- row edits ---------------------------------------------------------------

function touch() {
  dirty.value = true
  saveError.value = ''
}

function setLabel(row: TypeRow, label: string) {
  row.label = label
  touch()
}

function setKey(row: TypeRow, key: string) {
  if (row.builtin) return // the builtin's key is its identity
  row.key = key
  touch()
}

function toggleState(row: TypeRow) {
  if (row.builtin) return // the lifecycle is locked server-side
  row.hasState = !row.hasState
  touch()
}

function addRow() {
  // a free key the seed set never uses; the owner renames everything
  let n = rows.value.length + 1
  while (rows.value.some((r) => r.key === `type-${n}`)) n++
  rows.value.push({ key: `type-${n}`, label: `Type ${n}`, icon: 'link', hasState: false, builtin: false, fresh: true })
  touch()
}

function dropRow(row: TypeRow) {
  if (row.builtin) return
  rows.value = rows.value.filter((r) => r.key !== row.key)
  touch()
}

// --- ordering (native DnD — the arrows stay as the a11y fallback) -------------

function move(index: number, dir: -1 | 1) {
  const target = index + dir
  if (target < 0 || target >= rows.value.length) return
  const [row] = rows.value.splice(index, 1)
  rows.value.splice(target, 0, row!)
  touch()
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
  touch()
}

// --- the icon picker popover ---------------------------------------------------

const iconPickerFor = ref('')

function iconOf(row: TypeRow): string {
  return LINK_ICONS.includes(row.icon) ? row.icon : 'link'
}

function pickIcon(row: TypeRow, icon: string) {
  row.icon = icon
  iconPickerFor.value = ''
  touch()
}

// --- save (PUT full replace; list order = position) ------------------------------

const canSave = computed(
  () =>
    dirty.value &&
    !saving.value &&
    rows.value.length > 0 &&
    rows.value.every((r) => r.key.trim() !== '' && r.label.trim() !== ''),
)

async function save() {
  if (!canSave.value) return
  saving.value = true
  saveError.value = ''
  try {
    const res = await api<{ data: { types: TypeRow[] } }>('/api/v1/config/link-types', {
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
    rows.value = (res.data.types ?? []).map((t) => ({ ...t }))
    dirty.value = false
    toast.success('Link types saved.')
  } catch (err) {
    // the 409 in-use refusal names the types and their counts; the
    // editor surfaces the guidance verbatim (which rows to keep)
    saveError.value = failText('Saving link types failed', err)
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <section
    class="card"
    aria-labelledby="lt-h"
    data-testid="link-types-editor"
  >
    <header class="head">
      <div>
        <h2 id="lt-h">
          Link types
        </h2>
        <p class="hint">
          The org-wide registry every defect and case link groups by. The
          order below is the render order; Issue is built in (the tracker
          plane depends on it — relabel it, never remove it).
        </p>
      </div>
      <div class="head-actions">
        <button
          class="btn"
          type="button"
          data-testid="link-types-add"
          :disabled="saving"
          @click="addRow"
        >
          <TorIcon
            name="plus"
            :size="13"
          /> Add type
        </button>
        <button
          class="btn primary"
          type="button"
          data-testid="link-types-save"
          :disabled="!canSave"
          @click="save"
        >
          {{ saving ? 'Saving…' : 'Save' }}
        </button>
      </div>
    </header>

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
        class="dismiss"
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
    <p
      v-else-if="dirty"
      class="pending"
      data-testid="link-types-dirty"
    >
      Unsaved changes — Save applies the whole list in one write.
    </p>

    <div
      v-if="loading"
      class="loading"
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
            class="mini"
            type="button"
            :aria-label="`Move ${row.label} up`"
            :disabled="i === 0"
            @click="move(i, -1)"
          ><TorIcon
            name="chevron-up"
            :size="12"
          /></button>
          <button
            class="mini"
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
          class="iconbtn"
          type="button"
          :aria-label="`Pick the icon for ${row.label}`"
          :title="`Icon: ${iconOf(row)}`"
          :data-testid="`link-type-icon-${row.key}`"
          @click.stop="iconPickerFor = iconPickerFor === row.key ? '' : row.key"
        >
          <TorIcon
            :name="iconOf(row)"
            :size="15"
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
            ? 'The builtin type\'s key is its identity — relabel it instead'
            : row.fresh ? 'The registry key (lowercase slug)' : 'Keys are fixed once saved — add a new type to rename'"
          :aria-label="`Key for ${row.label}`"
          :data-testid="`link-type-key-${row.key}`"
          @input="setKey(row, ($event.target as HTMLInputElement).value)"
        >
        <input
          class="label"
          type="text"
          :value="row.label"
          aria-label="Label"
          :data-testid="`link-type-label-${row.key}`"
          @input="setLabel(row, ($event.target as HTMLInputElement).value)"
        >
        <label class="statetoggle">
          <input
            type="checkbox"
            :checked="row.hasState"
            :disabled="row.builtin"
            :title="row.builtin
              ? 'Issue keeps its open/closed lifecycle — the tracker plane renders state on it'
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
        <button
          class="mini danger"
          type="button"
          :disabled="row.builtin"
          :title="row.builtin
            ? 'The builtin issue type cannot be removed — the tracker plane depends on it'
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
.head h2 {
  margin: 0;
  font-size: var(--tor-text-md);
  font-weight: 600;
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
.btn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.btn:disabled {
  opacity: 0.55;
  cursor: default;
}
.btn.primary {
  background: var(--color-intent-primary-bg);
  border-color: transparent;
  color: var(--color-intent-primary-on-bg);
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
.pending {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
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
.mini:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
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
.iconbtn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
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
.pick:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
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
.key:focus-visible,
.label:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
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
.badge {
  padding: 1px 7px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-pill);
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
  white-space: nowrap;
}
@media (max-width: 720px) {
  .row {
    flex-wrap: wrap;
  }
  .label {
    flex-basis: 100%;
  }
}
</style>

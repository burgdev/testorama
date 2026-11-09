<script setup lang="ts">
/**
 * FilterGroupsEditor: ordered saved-filter groups (M1 Project tab).
 * Groups organize a project's saved filters; deletion keeps the filters
 * (they become ungrouped) — the hint says so, the API does so.
 */
import { onMounted, ref, watch } from 'vue'
import { api } from '@/api/client'
import { useToastStore } from '@/stores/toast'
import TorIcon from '@/components/TorIcon.vue'
import { NSelect } from 'naive-ui'
import type { FilterGroup, SavedFilter } from '@/api/types'

const props = defineProps<{ project: string }>()

const toast = useToastStore()
const groups = ref<FilterGroup[]>([])
const filters = ref<SavedFilter[]>([])
const loading = ref(false)
const newName = ref('')
const creating = ref(false)
const editingId = ref<string | null>(null)
const renameDraft = ref('')

const sorted = () => [...groups.value].sort((a, b) => a.position - b.position || a.name.localeCompare(b.name))

async function load() {
  if (!props.project) return
  loading.value = true
  try {
    const [gr, fl] = await Promise.all([
      api<{ data: FilterGroup[] }>(`/api/v1/projects/${encodeURIComponent(props.project)}/settings/filter-groups`),
      api<{ data?: SavedFilter[] }>(`/api/v1/projects/${encodeURIComponent(props.project)}/filters`),
    ])
    groups.value = gr.data ?? []
    filters.value = fl.data ?? []
  } catch {
    groups.value = []
    filters.value = []
  } finally {
    loading.value = false
  }
}

/** filters in one group (by groupId) */
function groupFilters(gid: string): SavedFilter[] {
  return filters.value.filter((f) => (f as SavedFilter & { groupId?: string }).groupId === gid)
}

/** ungrouped filters (no groupId) */
const ungrouped = () => filters.value.filter((f) => !(f as SavedFilter & { groupId?: string }).groupId)

/** assign a filter to a group (PUT the saved filter with groupId) */
async function assignToGroup(filterId: string, groupId: string) {
  const f = filters.value.find((x) => x.id === filterId)
  if (!f) return
  try {
    await api(`/api/v1/projects/${encodeURIComponent(props.project)}/filters/${encodeURIComponent(filterId)}`, {
      method: 'PUT',
      body: { name: f.name, filter: f.filter, groupId },
    })
    const i = filters.value.findIndex((x) => x.id === filterId)
    if (i >= 0) (filters.value[i] as SavedFilter & { groupId?: string }).groupId = groupId
    toast.success(`"${f.name}" assigned`)
  } catch (err) {
    toast.error(`Not assigned: ${(err as Error).message}`)
  }
}

/** unassign a filter from its group (PUT with groupId='') */
async function unassign(filterId: string) {
  const f = filters.value.find((x) => x.id === filterId)
  if (!f) return
  try {
    await api(`/api/v1/projects/${encodeURIComponent(props.project)}/filters/${encodeURIComponent(filterId)}`, {
      method: 'PUT',
      body: { name: f.name, filter: f.filter, groupId: '' },
    })
    const i = filters.value.findIndex((x) => x.id === filterId)
    if (i >= 0) delete (filters.value[i] as SavedFilter & { groupId?: string }).groupId
    toast.success(`"${f.name}" unassigned`)
  } catch (err) {
    toast.error(`Not unassigned: ${(err as Error).message}`)
  }
}

onMounted(load)
watch(() => props.project, load)

async function create() {
  const name = newName.value.trim()
  if (!name) return
  creating.value = true
  try {
    await api(`/api/v1/projects/${encodeURIComponent(props.project)}/settings/filter-groups`, {
      method: 'POST',
      body: { name, position: groups.value.length },
    })
    newName.value = ''
    await load()
  } catch (err) {
    toast.error(`Group not created: ${(err as Error).message}`)
  } finally {
    creating.value = false
  }
}

async function patch(id: string, body: { name?: string; position?: number }) {
  try {
    await api(`/api/v1/projects/${encodeURIComponent(props.project)}/settings/filter-groups/${encodeURIComponent(id)}`, {
      method: 'PATCH',
      body,
    })
    await load()
  } catch (err) {
    toast.error(`Group not saved: ${(err as Error).message}`)
    await load()
  }
}

async function remove(g: FilterGroup) {
  if (!window.confirm(`Delete group "${g.name}"? Its filters keep existing: they become ungrouped.`)) return
  try {
    await api(`/api/v1/projects/${encodeURIComponent(props.project)}/settings/filter-groups/${encodeURIComponent(g.id)}`, { method: 'DELETE' })
    await load()
  } catch (err) {
    toast.error(`Group not deleted: ${(err as Error).message}`)
  }
}

async function move(index: number, dir: -1 | 1) {
  const a = sorted()[index]
  const b = sorted()[index + dir]
  if (!a || !b) return
  await patch(a.id, { position: b.position })
  await patch(b.id, { position: a.position })
}

// --- drag-and-drop ordering (add-settings-ux P2; native DnD — the arrows
// stay as the a11y fallback, same PATCH contract) ------------------------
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

function startRename(g: FilterGroup) {
  editingId.value = g.id
  renameDraft.value = g.name
}

async function commitRename(g: FilterGroup) {
  if (editingId.value !== g.id) return
  editingId.value = null
  const name = renameDraft.value.trim()
  if (!name || name === g.name) return
  await patch(g.id, { name })
}
</script>

<template>
  <section
    class="card"
    aria-labelledby="fg-h"
  >
    <header class="head">
      <div>
        <h2 id="fg-h">
          Filter groups
        </h2>
        <p class="hint">
          Ordered groups that organize this project's saved filters.
          Deleting a group keeps its filters: they become ungrouped.
        </p>
      </div>
    </header>

    <p
      v-if="loading && !groups.length"
      class="state"
    >
      Loading filter groups…
    </p>
    <p
      v-else-if="!groups.length"
      class="state"
    >
      No filter groups yet.
    </p>

    <ul
      v-else
      class="glist"
    >
      <li
        v-for="(g, i) in sorted()"
        :key="g.id"
        class="grow"
        :class="{ dragging: dragIndex === i, 'drag-over': dragOverIndex === i && dragIndex !== i }"
        draggable="true"
        data-testid="fg-row"
        @dragstart="onDragStart(i, $event)"
        @dragover="onDragOver(i, $event)"
        @drop.prevent="onDrop(i)"
        @dragend="dragIndex = -1; dragOverIndex = -1"
      >
        <span class="ord tor-nums">{{ i + 1 }}</span>
        <TorIcon
          class="grip"
          name="grip"
          :size="13"
        />
        <template v-if="editingId === g.id">
          <input
            v-model="renameDraft"
            class="rename-input"
            type="text"
            maxlength="64"
            aria-label="Group name"
            @keydown.enter.prevent="commitRename(g)"
            @keydown.esc.prevent="editingId = null"
            @blur="commitRename(g)"
          >
        </template>
        <button
          v-else
          class="gname"
          type="button"
          title="Rename"
          @click="startRename(g)"
        >
          {{ g.name }}
        </button>
        <span class="group-members">
          <span
            v-for="mf in groupFilters(g.id)"
            :key="mf.id"
            class="member-chip"
            :title="mf.filter"
          >
            {{ mf.name }}
            <button
              class="member-x"
              type="button"
              :aria-label="`Remove ${mf.name} from ${g.name}`"
              @click.stop="unassign(mf.id)"
            ><TorIcon
              name="x"
              :size="12"
            /></button>
          </span>
        </span>
        <span class="spacer" />
        <button
          class="iconbtn"
          type="button"
          :disabled="i === 0"
          aria-label="Move up"
          @click="move(i, -1)"
        >
          <TorIcon
            name="sort-up"
            :size="13"
          />
        </button>
        <button
          class="iconbtn"
          type="button"
          :disabled="i === sorted().length - 1"
          aria-label="Move down"
          @click="move(i, 1)"
        >
          <TorIcon
            name="sort-down"
            :size="13"
          />
        </button>
        <button
          class="iconbtn"
          type="button"
          title="Delete group (filters survive)"
          aria-label="Delete group"
          @click="remove(g)"
        >
          <TorIcon
            name="trash"
            :size="13"
          />
        </button>
      </li>
    </ul>

    <!-- ungrouped saved filters: assign to a group -->
    <div
      v-if="ungrouped().length"
      class="ungrouped"
    >
      <p class="ung-hint">
        Ungrouped filters: pick a group for each:
      </p>
      <div
        v-for="uf in ungrouped()"
        :key="uf.id"
        class="ung-row"
      >
        <span class="ung-name">{{ uf.name }}</span>
        <NSelect
          :value="null"
          :options="sorted().map((g) => ({ label: g.name, value: g.id }))"
          size="small"
          placeholder="Choose a group…"
          style="width: 180px"
          :data-testid="`assign-${uf.id}`"
          @update:value="(v: string) => assignToGroup(uf.id, v)"
        />
      </div>
    </div>

    <div class="addrow">
      <input
        v-model="newName"
        class="new-input"
        type="text"
        maxlength="64"
        placeholder="New group name"
        aria-label="New group name"
        @keydown.enter.prevent="create"
      >
      <button
        class="ghost"
        type="button"
        :disabled="creating || !newName.trim()"
        data-testid="fg-create"
        @click="create"
      >
        <TorIcon
          name="plus"
          :size="13"
        />
        Add
      </button>
    </div>
  </section>
</template>

<style scoped>
.card {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
}
.head h2 {
  margin: 0;
  font-size: var(--tor-text-base);
  font-weight: 600;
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
.glist {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
}
.grow {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  padding: 6px 0;
  border-bottom: 1px solid var(--color-border-subtle);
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
.ord {
  width: 22px;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.grip {
  color: var(--color-text-muted);
  opacity: 0.55;
  margin-right: 4px;
}
.gname {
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
.gname:hover {
  background: var(--color-control-bg-hover);
}
.rename-input,
.new-input {
  height: 28px;
  padding: 0 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-primary);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
}
.rename-input {
  border-color: var(--color-focus-ring);
}
.spacer {
  flex: 1;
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
.addrow {
  display: flex;
  gap: var(--tor-space-2);
}
.new-input {
  flex: 1;
  max-width: 280px;
}
.ghost {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 28px;
  padding: 0 12px;
  border-radius: var(--tor-radius-control);
  border: 1px solid var(--color-border-default);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.ghost:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.ghost:disabled {
  opacity: 0.5;
  cursor: default;
}
</style>

/* group member chips */
.group-members {
  display: inline-flex;
  gap: 4px;
  flex-wrap: wrap;
  min-width: 0;
}
.member-chip {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  padding: 0 7px;
  border: 1px solid var(--color-accent-border);
  border-radius: var(--tor-radius-control);
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
  font-size: var(--tor-text-2xs);
  line-height: 18px;
  white-space: nowrap;
}
.member-x {
  border: 0;
  background: none;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
  cursor: pointer;
  padding: 0;
  line-height: 1;
}
.member-x:hover {
  color: var(--color-intent-danger-text);
}
/* ungrouped section */
/* (the NSelect for assignment is themed by naive-ui's provider) */
.ungrouped {
  padding: var(--tor-space-3) 0;
  border-top: 1px dashed var(--color-border-subtle);
}
.ung-hint {
  margin: 0 0 6px;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.ung-row {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 3px 0;
}
.ung-name {
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
  min-width: 140px;
}
.ung-sel {
  height: 26px;
  padding: 0 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-primary);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-xs);
}

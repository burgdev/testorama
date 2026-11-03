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
import type { FilterGroup } from '@/api/types'

const props = defineProps<{ project: string }>()

const toast = useToastStore()
const groups = ref<FilterGroup[]>([])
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
    const res = await api<{ data: FilterGroup[] }>(`/api/v1/projects/${encodeURIComponent(props.project)}/settings/filter-groups`)
    groups.value = res.data ?? []
  } catch {
    groups.value = []
  } finally {
    loading.value = false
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
  if (!window.confirm(`Delete group "${g.name}"? Its filters keep existing — they become ungrouped.`)) return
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
          Deleting a group keeps its filters — they become ungrouped.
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
      >
        <span class="ord tor-nums">{{ i + 1 }}</span>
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
.ord {
  width: 22px;
  color: var(--color-text-muted);
  font-size: 12px;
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

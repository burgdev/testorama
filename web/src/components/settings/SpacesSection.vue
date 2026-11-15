<script setup lang="ts">
/**
 * SpacesSection (add-spaces): the space-plane settings surface — admin
 * CRUD for single-level project containers plus project membership.
 * Single level by design: a project belongs to at most one space;
 * assigning it elsewhere moves it (one hop, no nesting). Deletes are
 * safe by construction server-side: the space's projects become
 * ungrouped, nothing else changes.
 */
import { computed, nextTick, onMounted, ref } from 'vue'
import { NSelect } from 'naive-ui'
import { api } from '@/api/client'
import { failText } from '@/lib/errorText'
import { useToastStore } from '@/stores/toast'
import { useProjectsStore } from '@/stores/projects'
import TorIcon from '@/components/TorIcon.vue'
import ConsequenceStrip from '@/components/defects/ConsequenceStrip.vue'
import type { SpaceRecord } from '@/api/types'

const toast = useToastStore()
const projects = useProjectsStore()

const spaces = ref<SpaceRecord[]>([])
const loading = ref(false)
const loadError = ref('')
const newName = ref('')
const creating = ref(false)
const renamingId = ref<string | null>(null)
const renameDraft = ref('')

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const res = await api<{ data: SpaceRecord[] }>('/api/v1/admin/spaces')
    spaces.value = res.data ?? []
  } catch (err) {
    // ux-overhaul F2: an outage never reads as "no spaces"
    spaces.value = []
    loadError.value = failText('Spaces did not load', err)
  } finally {
    loading.value = false
  }
}

/** member ids of one space (detail rows carry them; list rows only counts) */
const memberIds = computed(() => {
  const m = new Map<string, string[]>()
  for (const s of spaces.value) m.set(s.id, (s.members ?? []).map((x) => x.project_id))
  return m
})

async function create() {
  const name = newName.value.trim()
  if (!name) return
  creating.value = true
  try {
    await api('/api/v1/admin/spaces', { method: 'POST', body: { name, position: spaces.value.length } })
    newName.value = ''
    await load()
    toast.success(`Space "${name}" created`)
  } catch (err) {
    toast.error(failText('Space not created', err))
  } finally {
    creating.value = false
  }
}

function startRename(s: SpaceRecord) {
  renamingId.value = s.id
  renameDraft.value = s.name
}

async function rename(s: SpaceRecord) {
  const name = renameDraft.value.trim()
  renamingId.value = null
  if (!name || name === s.name) return
  try {
    await api(`/api/v1/admin/spaces/${encodeURIComponent(s.id)}`, { method: 'PUT', body: { name } })
    await load()
    toast.success('Space renamed')
  } catch (err) {
    toast.error(failText('Space not renamed', err))
    await load()
  }
}

async function remove(s: SpaceRecord) {
  actingId.value = s.id
  try {
    await api(`/api/v1/admin/spaces/${encodeURIComponent(s.id)}`, { method: 'DELETE' })
    await load()
    await projects.load(true)
    toast.success(`Space "${s.name}" deleted: its projects are now ungrouped`)
  } catch (err) {
    toast.error(failText('Space not deleted', err))
  } finally {
    actingId.value = ''
    confirmingId.value = ''
  }
}

// --- delete: the house T2 inline confirm (ux-overhaul F4 — no
//     window.confirm anywhere; the rename-vs-delete asymmetry survives:
//     delete now confirms through the strip instead of a browser dialog)
const confirmingId = ref('')
const actingId = ref('')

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
  confirmingId.value = ''
  void nextTick(() => rowTriggers.get(key)?.focus())
}

/** the strip's consequence sentence (what the delete does) */
function removeCopy(s: SpaceRecord): string {
  return `"${s.name}" is deleted. Its ${s.project_count ?? 0} project${(s.project_count ?? 0) === 1 ? ' is' : 's are'} only ungrouped; nothing else changes.`
}

async function assign(spaceId: string, projectId: string) {
  try {
    await api(`/api/v1/admin/spaces/${encodeURIComponent(spaceId)}/projects/${encodeURIComponent(projectId)}`, {
      method: 'POST',
    })
    await Promise.all([load(), projects.load(true)])
    toast.success('Project assigned')
  } catch (err) {
    toast.error(failText('Project not assigned', err))
  }
}

async function unassign(spaceId: string, projectId: string) {
  try {
    await api(`/api/v1/admin/spaces/${encodeURIComponent(spaceId)}/projects/${encodeURIComponent(projectId)}`, {
      method: 'DELETE',
    })
    await Promise.all([load(), projects.load(true)])
    toast.success('Project ungrouped')
  } catch (err) {
    toast.error(failText('Project not ungrouped', err))
  }
}

/** projects without a space (candidates for assignment) */
/** NAMES, not raw ids (ux-overhaul P2, the picker/chips mismatch): the
 *  member chips and the picker read the same vocabulary — project
 *  names with the id as the detail. */
function projectName(id: string): string {
  return projects.items.find((p) => p.id === id)?.name || id
}

const ungroupedOptions = computed(() =>
  projects.items
    .filter((p) => !p.spaceId && !p.id.startsWith('vp_'))
    .map((p) => ({ label: p.name || p.id, value: p.id })),
)

onMounted(() => {
  projects.load()
  load()
})
</script>

<template>
  <section
    class="spaces"
    data-testid="spaces-section"
  >
    <header class="head">
      <h2>Spaces</h2>
      <p>
        Single-level containers for projects: the picker groups by space,
        a space role fills every member project without its own grant,
        and space settings resolve between global and project.
      </p>
    </header>

    <form
      class="row"
      @submit.prevent="create"
    >
      <input
        v-model="newName"
        class="name-input"
        type="text"
        placeholder="New space name"
        aria-label="New space name"
        data-testid="space-new-name"
        :disabled="creating"
      >
      <button
        class="btn"
        type="submit"
        :disabled="creating || !newName.trim()"
        data-testid="space-create"
      >
        Create space
      </button>
    </form>

    <p
      v-if="loading && !spaces.length"
      class="muted"
    >
      Loading spaces…
    </p>
    <p
      v-else-if="loadError"
      class="bad"
      role="alert"
      data-testid="spaces-error"
    >
      {{ loadError }}
    </p>
    <p
      v-else-if="!spaces.length"
      class="muted"
      data-testid="spaces-empty"
    >
      No spaces yet: create one to group projects.
    </p>

    <article
      v-for="s in spaces"
      :key="s.id"
      class="card"
      :data-testid="`space-card-${s.id}`"
    >
      <div class="card-head">
        <template v-if="renamingId === s.id">
          <input
            v-model="renameDraft"
            class="name-input"
            type="text"
            :aria-label="`Rename ${s.name}`"
            @keyup.enter="rename(s)"
            @keyup.esc="renamingId = null"
          >
          <button
            class="btn"
            type="button"
            data-testid="space-rename-save"
            @click="rename(s)"
          >
            Save
          </button>
          <button
            class="btn ghost"
            type="button"
            @click="renamingId = null"
          >
            Cancel
          </button>
        </template>
        <template v-else>
          <h3 class="space-name">
            {{ s.name }}
          </h3>
          <span class="count">{{ s.project_count ?? 0 }} project{{ (s.project_count ?? 0) === 1 ? '' : 's' }}</span>
          <span class="spacer" />
          <button
            class="btn ghost"
            type="button"
            data-testid="space-rename"
            @click="startRename(s)"
          >
            Rename
          </button>
          <button
            v-if="confirmingId !== s.id"
            :ref="setRowTrigger(s.id)"
            class="btn danger"
            type="button"
            :data-testid="`space-delete-${s.id}`"
            :disabled="actingId === s.id"
            @click="confirmingId = s.id"
          >
            Delete
          </button>
        </template>
      </div>
      <ConsequenceStrip
        v-if="confirmingId === s.id"
        class="space-confirm"
        :label="`Delete space ${s.name}`"
        :copy="removeCopy(s)"
        verb="Delete"
        :busy="actingId === s.id"
        :testid="`space-confirm-${s.id}`"
        :verb-testid="`space-confirm-verb-${s.id}`"
        @confirm="remove(s)"
        @cancel="cancelConfirm(s.id)"
      />

      <div
        v-if="memberIds.get(s.id)?.length"
        class="members"
      >
        <span
          v-for="pid in memberIds.get(s.id)"
          :key="pid"
          class="chip"
          :title="pid"
        >
          {{ projectName(pid) }}
          <button
            class="chip-x"
            type="button"
            :aria-label="`Ungroup ${pid}`"
            :data-testid="`space-ungroup-${pid}`"
            @click="unassign(s.id, pid)"
          ><TorIcon
            name="x"
            :size="12"
          /></button>
        </span>
      </div>
      <p
        v-else
        class="muted"
      >
        No member projects: assign one below.
      </p>

      <div class="row">
        <span
          :id="`assign-lbl-${s.id}`"
          class="muted"
        >Assign a project:</span>
        <NSelect
          :value="null"
          :options="ungroupedOptions"
          :disabled="!ungroupedOptions.length"
          :placeholder="ungroupedOptions.length ? 'Pick a project…' : 'Every project is grouped'"
          size="small"
          style="width: 240px"
          :aria-labelledby="`assign-lbl-${s.id}`"
          :data-testid="`space-assign-select-${s.id}`"
          @update:value="(v: string | null) => v && assign(s.id, v)"
        />
      </div>
    </article>
  </section>
</template>

<script lang="ts">
export default { name: 'SpacesSection' }
</script>

<style scoped>
.spaces {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-4);
}
.head h2 {
  margin: 0 0 4px;
  font-size: var(--tor-text-base);
  font-weight: 600;
}
.head p {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
  max-width: 60ch;
}
.row {
  display: flex;
  gap: var(--tor-space-3);
  align-items: center;
}
.name-input {
  padding: 6px 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-canvas);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
}
.btn {
  padding: 6px 12px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-canvas);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.btn:hover {
  background: var(--color-accent-bg-subtle);
}
.btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}
.btn.ghost {
  border-color: transparent;
  color: var(--color-text-secondary);
}
.btn.danger {
  color: var(--color-intent-danger-text);
}
.card {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
  padding: var(--tor-space-4);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-canvas);
}
.card-head {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
}
.space-name {
  margin: 0;
  font-size: var(--tor-text-base);
  font-weight: 600;
}
.count {
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
}
.spacer {
  flex: 1;
}
.members {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.chip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 2px 4px 2px 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-sm);
  font-family: var(--tor-font-mono);
}
.chip-x {
  border: 0;
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
  font-size: var(--tor-text-base);
  line-height: 1;
  padding: 2px 6px;
  border-radius: var(--tor-radius-control);
}
.chip-x:hover {
  background: var(--color-accent-bg-subtle);
  color: var(--color-text-primary);
}
.muted {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
}
.bad {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-intent-danger-text);
}
/* the inline confirm strip (ux-overhaul F4): in place under the card
 * head it confirms */
.space-confirm {
  margin-bottom: var(--tor-space-2);
}
.pick {
  padding: 6px 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-canvas);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
}
</style>

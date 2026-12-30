<script setup lang="ts">
/**
 * SpacesSection — the spaces MANAGEMENT table (fix-space-management,
 * the owner report: "I don't see which projects are in which spaces
 * and I cannot modify it"). Single level by design: a project belongs
 * to at most one space; assigning it elsewhere MOVES it (one hop, no
 * nesting). Every space row shows its member projects inline by NAME,
 * each member carries ungroup + move controls in place, and the
 * ungrouped bucket shows which projects have no space.
 *
 * THE PAYLOAD GAP, closed client-side: the LIST feed carries counts
 * only (ListSpaces); members live on the DETAIL rows (GetSpace). The
 * section fetches the details for its visible spaces and merges them
 * in — the smallest possible server change is none. If a future list
 * payload ever carries members, the detail fetch skips itself
 * (members !== undefined wins).
 *
 * THE COARSE FLOOR (openspec fix-touch-floors-settings, lot 3): under a
 * finger the section's verbs (Create space, Rename, Delete, Save, Cancel)
 * wear the house's band (`tor-hit`); the member rows and the cards' lines
 * stand 20 apart, so the member verbs' bands (44 around a 24 px verb) never
 * eat one another; the bucket holds no such verb, so a member's picker
 * stands 8 under its name. A mouse draws the base's boxes at every width.
 */
import { computed, nextTick, onMounted, ref } from 'vue'
import { NSelect } from 'naive-ui'
import { api } from '@/api/client'
import { failText } from '@/lib/errorText'
import { useToastStore } from '@/stores/toast'
import { useProjectsStore } from '@/stores/projects'
import ConsequenceStrip from '@/components/defects/ConsequenceStrip.vue'
import SpaceIconEditor from '@/components/settings/SpaceIconEditor.vue'
import TorPaneHeader from '@/components/ui/TorPaneHeader.vue'
import type { SpaceRecord } from '@/api/types'

const toast = useToastStore()
const projects = useProjectsStore()

const spaces = ref<SpaceRecord[]>([])
const loading = ref(false)
const loadError = ref('')
/** spaces whose DETAIL read failed on the last load (the spaces
 * review should: a failed detail fetch surfaces honestly as its own
 * per-row line — never the silent count-without-list, whose "No
 * member projects" copy would lie under a nonzero count) */
const membersFailed = ref<ReadonlySet<string>>(new Set())
const newName = ref('')
const creating = ref(false)
const renamingId = ref<string | null>(null)
const renameDraft = ref('')

/** THE MONOTONIC SEQUENCE GUARD (the spaces review should): load() is
 *  re-entrant (mount + every mutation), and a stale in-flight load
 *  resolving AFTER a newer one must never overwrite the newer commit —
 *  only the latest load's state write lands. */
let loadSeq = 0

async function load(forceDetails: string[] = []) {
  const seq = ++loadSeq
  loading.value = true
  loadError.value = ''
  try {
    const force = new Set(forceDetails)
    const res = await api<{ data: SpaceRecord[] }>('/api/v1/admin/spaces')
    const rows = res.data ?? []
    // THE GAP (fix-space-management): rows without members (and rows a
    // mutation just touched — the owner follow-up: "when I add a new or
    // remove it again the list is not directly updated") get their
    // detail read, ALL in parallel, committed in ONE state write: no
    // half-updated frame, no stale carry-over. Count-0 rows need no
    // round trip; a row that already carries members (a future list
    // payload) stays untouched unless a mutation touched it.
    const targets = rows.filter(
      (r) => force.has(r.id) || (r.members === undefined && (r.project_count ?? 0) > 0),
    )
    const fresh = new Map<string, { project_id: string; name: string }[]>()
    const failed = new Set<string>()
    await Promise.all(
      targets.map(async (r) => {
        try {
          const d = await api<{ data: SpaceRecord }>(`/api/v1/admin/spaces/${encodeURIComponent(r.id)}`)
          if (d.data?.members) fresh.set(r.id, d.data.members)
        } catch {
          // one unreadable detail never blanks the table: the row keeps
          // its count and SAYS the members did not load (the honest
          // degradation, not the silent count-without-list)
          failed.add(r.id)
        }
      }),
    )
    if (seq !== loadSeq) return // a newer load owns the state now
    spaces.value = rows.map((r) => {
      if (r.members) return r
      if (fresh.has(r.id)) return { ...r, members: fresh.get(r.id)! }
      if ((r.project_count ?? 0) === 0) return { ...r, members: [] }
      return r
    })
    membersFailed.value = failed
  } catch (err) {
    if (seq !== loadSeq) return
    // ux-overhaul F2: an outage never reads as "no spaces"
    spaces.value = []
    loadError.value = failText('Spaces did not load', err)
  } finally {
    if (seq === loadSeq) loading.value = false
  }
}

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

function onRenameEsc(e: KeyboardEvent) {
  if (e.isComposing || e.defaultPrevented) return
  e.preventDefault()
  renamingId.value = null
}

function onRenameEnter(e: KeyboardEvent, s: SpaceRecord) {
  if (e.isComposing || e.keyCode === 229 || e.defaultPrevented) return
  e.preventDefault()
  void rename(s)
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
//     native confirm anywhere; the rename-vs-delete asymmetry survives:
//     delete now confirms through the strip instead of a browser dialog)
const confirmingId = ref('')
const actingId = ref('')

// fix-round MUST 3 (the ConsequenceStrip cancel class): the row trigger
// is v-if'd away while the strip is open, so a cancel dropped focus on
// <body> — capture the triggers by ref and hand focus back after the
// strip unmounts (shared by the space-delete, member-ungroup and
// move-area triggers)
const rowTriggers = new Map<string, HTMLButtonElement>()
function setRowTrigger(key: string) {
  return (el: unknown) => {
    if (el) rowTriggers.set(key, el as HTMLButtonElement)
    else rowTriggers.delete(key)
  }
}
function cancelConfirm(key: string) {
  confirmingId.value = ''
  confirmingUngroup.value = ''
  void nextTick(() => rowTriggers.get(key)?.focus())
}

/** the strip's consequence sentence (what the delete does) */
function removeCopy(s: SpaceRecord): string {
  return `"${s.name}" is deleted. Its ${s.project_count ?? 0} project${(s.project_count ?? 0) === 1 ? ' is' : 's are'} only ungrouped; nothing else changes.`
}

/** assign, and (when the project already sits in another space) MOVE:
 *  the one-space-per-project law — both sides of the move refresh */
async function assign(spaceId: string, projectId: string, movedFrom?: { id: string; name: string }) {
  const target = spaces.value.find((s) => s.id === spaceId)
  try {
    await api(`/api/v1/admin/spaces/${encodeURIComponent(spaceId)}/projects/${encodeURIComponent(projectId)}`, {
      method: 'POST',
    })
    await Promise.all([
      load(movedFrom ? [spaceId, movedFrom.id] : [spaceId]),
      projects.load(true),
    ])
    if (movedFrom) toast.success(`${projectName(projectId)} moved from ${movedFrom.name} to ${target?.name ?? spaceId}`)
    else toast.success('Project assigned')
  } catch (err) {
    toast.error(failText('Project not assigned', err))
  }
}

async function unassign(spaceId: string, projectId: string) {
  actingKey.value = `${spaceId}:${projectId}`
  try {
    await api(`/api/v1/admin/spaces/${encodeURIComponent(spaceId)}/projects/${encodeURIComponent(projectId)}`, {
      method: 'DELETE',
    })
    await Promise.all([load([spaceId]), projects.load(true)])
    toast.success('Project ungrouped')
  } catch (err) {
    toast.error(failText('Project not ungrouped', err))
  } finally {
    actingKey.value = ''
    confirmingUngroup.value = ''
  }
}

/** NAMES, not raw ids (ux-overhaul P2, the picker/chips mismatch): the
 *  member rows and the pickers read the same vocabulary — project
 *  names, the payload's name first, the id only as the last resort. */
function projectName(id: string, payloadName?: string): string {
  return payloadName || projects.items.find((p) => p.id === id)?.name || id
}

/** THE PICKERS' NAMES (openspec fix-touch-floors-settings, R6): each picker
 *  is named by its own words and its project, on the field that takes focus
 *  (the filter input; Naive's wrapper name never reaches it, so the name
 *  rides input-props: the compare view's precedent), enabled or disabled.
 *  One title for every picker (the bucket's "Assign to") names none of
 *  them; the drawn words stay as they were. */
function moveWords(s: SpaceRecord, m: { project_id: string; name: string }): string {
  return `Moves ${projectName(m.project_id, m.name)} out of ${s.name} into:`
}
function assignWords(s: SpaceRecord): string {
  return `Assign a project: ${s.name}`
}
function bucketWords(project: string): string {
  return `Assign to: ${project}`
}

/** projects without a space: the General bucket's membership */
const ungrouped = computed(() =>
  projects.items.filter((p) => !p.spaceId && !p.id.startsWith('vp_')),
)

const ungroupedOptions = computed(() =>
  ungrouped.value.map((p) => ({ label: p.name || p.id, value: p.id })),
)

const spaceOptions = computed(() => spaces.value.map((s) => ({ label: s.name, value: s.id })))

// --- member ungroup: the house T2 inline confirm, per member row
const confirmingUngroup = ref('')
const actingKey = ref('')

/** the member strip's consequence sentence */
function ungroupCopy(s: SpaceRecord, projectId: string): string {
  return `${projectName(projectId)} leaves ${s.name} and lands in the ungrouped bucket (General); nothing else changes.`
}

// --- member move: the assign picker naming the CURRENT space
//     (the one-space-per-project law: picking another space MOVES the
//     project out of its current one — the copy says so, honestly)
const movingKey = ref('')

function moveOptions(currentSpaceId: string) {
  return spaces.value.filter((s) => s.id !== currentSpaceId).map((s) => ({ label: s.name, value: s.id }))
}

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
    <div class="head">
      <TorPaneHeader
        :level="2"
        inset="none"
        title="Spaces"
      />
      <p>
        Single-level containers for projects: every space lists its member projects below, ungrouping and moving happen in place, and a space role fills every member project without its own grant.
      </p>
    </div>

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
        class="btn tor-hit"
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
      aria-busy="true"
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
            @keydown.enter="onRenameEnter($event, s)"
            @keydown.esc="onRenameEsc"
          >
          <button
            class="btn tor-hit"
            type="button"
            data-testid="space-rename-save"
            @click="rename(s)"
          >
            Save
          </button>
          <button
            class="btn ghost tor-hit"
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
            class="btn ghost tor-hit"
            type="button"
            data-testid="space-rename"
            @click="startRename(s)"
          >
            Rename
          </button>
          <button
            v-if="confirmingId !== s.id"
            :ref="setRowTrigger(s.id)"
            class="btn danger tor-hit"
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

      <!-- the icon editor (fix-nav-selectors): the operator's mark
           pipeline — crop + downscale in the browser, svg pass-through,
           stored on the server's blob plane -->
      <SpaceIconEditor
        :space="s"
        @changed="load([s.id]); projects.load(true)"
      />

      <p
        v-if="membersFailed.has(s.id)"
        class="bad"
        :data-testid="`space-members-error-${s.id}`"
      >
        Members did not load.
      </p>
      <ul
        v-else-if="(s.members ?? []).length"
        class="members"
      >
        <li
          v-for="m in s.members"
          :key="m.project_id"
          class="member"
        >
          <span
            class="member-name"
            :title="m.project_id"
          >{{ projectName(m.project_id, m.name) }}</span>
          <span class="spacer" />
          <button
            v-if="movingKey !== `${s.id}:${m.project_id}` && confirmingUngroup !== `${s.id}:${m.project_id}`"
            :ref="setRowTrigger(`${s.id}:${m.project_id}`)"
            class="tor-btn ghost small"
            type="button"
            :data-testid="`space-move-${m.project_id}`"
            :disabled="spaces.length < 2"
            :title="spaces.length < 2 ? 'Create another space to move projects' : `Move ${projectName(m.project_id, m.name)} to another space`"
            @click="movingKey = `${s.id}:${m.project_id}`"
          >
            Move
          </button>
          <button
            v-if="confirmingUngroup !== `${s.id}:${m.project_id}`"
            class="tor-btn ghost small danger"
            type="button"
            :aria-label="`Ungroup ${projectName(m.project_id, m.name)}`"
            :data-testid="`space-ungroup-${m.project_id}`"
            :disabled="actingKey === `${s.id}:${m.project_id}`"
            @click="confirmingUngroup = `${s.id}:${m.project_id}`"
          >
            Ungroup
          </button>
          <div
            v-if="movingKey === `${s.id}:${m.project_id}`"
            class="move-area"
            role="group"
            :aria-label="`Move ${projectName(m.project_id, m.name)} out of ${s.name}`"
            :data-testid="`move-area-${m.project_id}`"
          >
            <span
              :id="`move-lbl-${s.id}-${m.project_id}`"
              class="muted"
            >Moves {{ projectName(m.project_id, m.name) }} out of {{ s.name }} into:</span>
            <NSelect
              :value="null"
              :options="moveOptions(s.id)"
              :disabled="!moveOptions(s.id).length"
              :placeholder="moveOptions(s.id).length ? 'Pick the new space…' : 'No other space yet'"
              size="small"
              style="width: 240px"
              :aria-labelledby="`move-lbl-${s.id}-${m.project_id}`"
              :input-props="{ 'aria-label': moveWords(s, m) }"
              :data-testid="`space-move-select-${m.project_id}`"
              filterable
              @update:value="(v: string | null) => { if (v) { movingKey = ''; void assign(v, m.project_id, { id: s.id, name: s.name }) } }"
            />
            <button
              class="tor-btn ghost small"
              type="button"
              @click="movingKey = ''"
            >
              Keep
            </button>
          </div>
          <ConsequenceStrip
            v-if="confirmingUngroup === `${s.id}:${m.project_id}`"
            class="member-confirm"
            :label="`Ungroup ${projectName(m.project_id, m.name)}`"
            :copy="ungroupCopy(s, m.project_id)"
            verb="Ungroup"
            :busy="actingKey === `${s.id}:${m.project_id}`"
            :testid="`space-ungroup-confirm-${m.project_id}`"
            :verb-testid="`space-ungroup-confirm-verb-${m.project_id}`"
            @confirm="unassign(s.id, m.project_id)"
            @cancel="cancelConfirm(`${s.id}:${m.project_id}`)"
          />
        </li>
      </ul>
      <p
        v-else
        class="muted"
      >
        No member projects: assign one below.
      </p>

      <div class="row">
        <span class="muted">Assign a project:</span>
        <NSelect
          :value="null"
          :options="ungroupedOptions"
          :disabled="!ungroupedOptions.length"
          :placeholder="ungroupedOptions.length ? 'Pick a project…' : 'Every project is grouped'"
          size="small"
          style="width: 240px"
          :aria-label="assignWords(s)"
          :input-props="{ 'aria-label': assignWords(s) }"
          :data-testid="`space-assign-select-${s.id}`"
          filterable
          @update:value="(v: string | null) => v && assign(s.id, v)"
        />
      </div>
    </article>

    <article
      class="card bucket"
      data-testid="ungrouped-bucket"
    >
      <div class="card-head">
        <h3 class="space-name">
          Ungrouped
        </h3>
        <span class="count">{{ ungrouped.length }} project{{ ungrouped.length === 1 ? '' : 's' }}</span>
        <span class="spacer" />
        <span class="muted bucket-hint">Projects without a space stay reachable under General.</span>
      </div>
      <ul
        v-if="ungrouped.length"
        class="members"
      >
        <li
          v-for="p in ungrouped"
          :key="p.id"
          class="member"
        >
          <span
            class="member-name"
            :title="p.id"
          >{{ p.name || p.id }}</span>
          <span class="spacer" />
          <span class="muted">Assign to:</span>
          <NSelect
            :value="null"
            :options="spaceOptions"
            :disabled="!spaceOptions.length"
            :placeholder="spaceOptions.length ? 'Pick a space…' : 'No space yet'"
            size="small"
            style="width: 200px"
            :aria-label="bucketWords(p.name || p.id)"
            :input-props="{ 'aria-label': bucketWords(p.name || p.id) }"
            :data-testid="`ungrouped-assign-select-${p.id}`"
            filterable
            @update:value="(v: string | null) => v && assign(v, p.id)"
          />
        </li>
      </ul>
      <p
        v-else
        class="muted"
      >
        Every project is grouped.
      </p>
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
/* live: the raised surface (design-system "A live neutral control is raised
 * and bordered"); a ghost keeps the card's own ground */
.btn:not(.ghost) {
  background: var(--color-control-bg);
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
/* the General bucket is not a space: the dashed border keeps it out of
 * the space family while it sits in the same table */
.card.bucket {
  border-style: dashed;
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
/* the management rows: one member per line, name left, controls right */
.members {
  display: flex;
  flex-direction: column;
  gap: 6px;
  margin: 0;
  padding: 0;
  list-style: none;
}
.member {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--tor-space-2);
}
.member-name {
  font-size: var(--tor-text-sm);
  font-family: var(--tor-font-mono);
  overflow-wrap: anywhere;
}
/* the member Ungroup trigger rides the house danger ink (a destructive
 * act, quiet until confirmed) */
.tor-btn.danger {
  color: var(--color-intent-danger-text);
}
.move-area {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--tor-space-2);
  padding: 6px 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-subtle);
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
/* the inline confirm strips (ux-overhaul F4): in place under the row
 * they confirm */
.space-confirm,
.member-confirm {
  margin-bottom: var(--tor-space-2);
}
.bucket-hint {
  display: none;
}
@media (min-width: 1024px) {
  .bucket-hint {
    display: inline;
  }
}
/* THE COARSE FLOOR (openspec fix-touch-floors-settings, lot 3; the file's
 * head). The floor follows the pointer, the layout the width: every rule
 * stands under (pointer: coarse) alone. A 24 px verb's band reaches 10 past
 * its paint, so two lines that hold one stand 20 apart (R3) */
@media (pointer: coarse) {
  .card {
    row-gap: var(--tor-space-5);
  }
  .members {
    gap: var(--tor-space-5);
  }
  .member {
    row-gap: var(--tor-space-5);
  }
  /* the bucket's rows hold no 24 px verb: a picker stands nearer its own
   * project than the next */
  .bucket .member {
    row-gap: var(--tor-space-2);
  }
  /* Keep wraps under the move picker: its band reaches 10 */
  .move-area {
    row-gap: var(--tor-space-3);
  }
}
@media (max-width: 640px) {
  .card-head {
    flex-wrap: wrap;
  }
  .member .spacer {
    display: none;
  }
  .move-area {
    width: 100%;
  }
}
</style>

<script setup lang="ts">
/**
 * FilterGroupsEditor: ordered saved-filter groups (M1 Project tab).
 * Groups organize a project's saved filters; deletion keeps the filters
 * (they become ungrouped) — the hint says so, the API does so.
 *
 * THE MEMBERSHIP WIRE (openspec fix-filter-group-membership-persist): a
 * saved filter joins a filter group by its NAME (`group`, the column a
 * rename follows and a delete clears). The scope group (`groupId`: who may
 * SEE a filter with scope=group) is another concept, and a body naming it
 * outside the group scope is refused 400 by the server: this editor once
 * sent a filter group's id through that field, the server answered 200 and
 * stored nothing, and the chip painted here from a local guess was gone at
 * the reload. The chip is now the write's answer (the server's row) and a
 * success note is spoken only when that answer carries the membership
 * asked for.
 */
import { nextTick, onMounted, ref, watch } from 'vue'
import { api } from '@/api/client'
import { failText } from '@/lib/errorText'
import { canMaintainProject, myActor } from '@/lib/collab'
import { useAuthStore } from '@/stores/auth'
import { useToastStore } from '@/stores/toast'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorPaneHeader from '@/components/ui/TorPaneHeader.vue'
import ConsequenceStrip from '@/components/defects/ConsequenceStrip.vue'
import { NSelect } from 'naive-ui'
import type { FilterGroup, SavedFilter } from '@/api/types'

const props = defineProps<{ project: string }>()

const auth = useAuthStore()
const toast = useToastStore()
const groups = ref<FilterGroup[]>([])
const filters = ref<SavedFilter[]>([])
const loading = ref(false)
const loadError = ref('')
const newName = ref('')
const creating = ref(false)
const editingId = ref<string | null>(null)
const renameDraft = ref('')

const sorted = () => [...groups.value].sort((a, b) => a.position - b.position || a.name.localeCompare(b.name))

async function load() {
  if (!props.project) return
  loading.value = true
  loadError.value = ''
  try {
    const [gr, fl] = await Promise.all([
      api<{ data: FilterGroup[] }>(`/api/v1/projects/${encodeURIComponent(props.project)}/settings/filter-groups`),
      api<{ data?: SavedFilter[] }>(`/api/v1/projects/${encodeURIComponent(props.project)}/filters`),
    ])
    groups.value = gr.data ?? []
    filters.value = fl.data ?? []
  } catch (err) {
    // ux-overhaul F2: an outage never reads as "no groups" — the error
    // is surfaced, the rows stay empty
    loadError.value = failText('Filter groups did not load', err)
    groups.value = []
    filters.value = []
  } finally {
    loading.value = false
  }
}

/** Mirrors server FilterViewer.edits: admin/anonymous edit all; personal is
 *  editable by its owner (myActor); group/project/omitted requires maintainer
 *  rights (project-settings:write); absent profile fails closed. */
function canEditFilter(f: SavedFilter): boolean {
  const p = auth.profile
  if (!p) return false
  if (p.global_admin || p.user?.is_admin || p.kind === 'admin' || p.kind === 'anonymous') return true
  if (f.scope === 'personal') {
    const me = myActor(p)
    return !!me && f.owner === me
  }
  return canMaintainProject(p, props.project)
}

/** filters in one group: those carrying the group's NAME (the membership is the saved
 *  filter's `group`, never the scope group's `groupId`) */
function groupFilters(g: FilterGroup): SavedFilter[] {
  return filters.value.filter((f) => (f.group ?? '') === g.name)
}

/** ungrouped filters: no group name, or one naming no filter group (a session-local builder
 *  group's name is not a row here: its filters stay reachable, never lost from this list) */
const ungrouped = () => {
  const names = new Set(groups.value.map((g) => g.name))
  return filters.value.filter((f) => !names.has(f.group ?? ''))
}

/** the write's answer replaces the row: the chip is the server's stored row, never a local guess */
function storeAnswer(row: SavedFilter | undefined) {
  if (!row) return
  const i = filters.value.findIndex((x) => x.id === row.id)
  if (i >= 0) filters.value[i] = row
}

/** assign a filter to a group: PUT the saved filter with the group's NAME. Success is spoken
 *  only when the answer carries that name (an answer with no row, or with another group, is an
 *  error: nothing was stored that this editor can see) */
async function assignToGroup(filterId: string, groupId: string) {
  const f = filters.value.find((x) => x.id === filterId)
  const g = groups.value.find((x) => x.id === groupId)
  if (!f || !g) return
  try {
    const res = await api<{ data?: SavedFilter }>(`/api/v1/projects/${encodeURIComponent(props.project)}/filters/${encodeURIComponent(filterId)}`, {
      method: 'PUT',
      body: { group: g.name },
    })
    storeAnswer(res.data)
    if (res.data?.group === g.name) toast.success(`"${f.name}" assigned to "${g.name}"`)
    else toast.error(`"${f.name}" was not assigned: the server stored no group`)
  } catch (err) {
    toast.error(failText('Filter not assigned', err))
  }
}

/** unassign a filter from its group: PUT an empty group NAME. The answer of an unassign never
 *  carries a membership (`group` is omitted when empty), so its success is a ROW carrying no
 *  group; an answer with no row, or with the group still on it, is an error */
async function unassign(filterId: string) {
  const f = filters.value.find((x) => x.id === filterId)
  if (!f) return
  try {
    const res = await api<{ data?: SavedFilter }>(`/api/v1/projects/${encodeURIComponent(props.project)}/filters/${encodeURIComponent(filterId)}`, {
      method: 'PUT',
      body: { group: '' },
    })
    storeAnswer(res.data)
    if (res.data && !res.data.group) toast.success(`"${f.name}" unassigned`)
    else toast.error(`"${f.name}" was not unassigned: the server kept its group`)
  } catch (err) {
    toast.error(failText('Filter not unassigned', err))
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
    toast.error(failText('Group not created', err))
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
    toast.error(failText('Group not saved', err))
    await load()
  }
}

async function remove(g: FilterGroup) {
  actingId.value = g.id
  try {
    await api(`/api/v1/projects/${encodeURIComponent(props.project)}/settings/filter-groups/${encodeURIComponent(g.id)}`, { method: 'DELETE' })
    await load()
  } catch (err) {
    toast.error(failText('Group not deleted', err))
  } finally {
    actingId.value = ''
    confirmingId.value = ''
  }
}

// --- delete: the house T2 inline confirm (ux-overhaul F4 — no
//     native confirm anywhere); the strip sits in place under the row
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
function removeCopy(g: FilterGroup): string {
  return `The group "${g.name}" goes away; its filters keep existing and become ungrouped.`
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

function onRenameEsc(e: KeyboardEvent) {
  if (e.isComposing || e.defaultPrevented) return
  e.preventDefault()
  editingId.value = null
}

function onRenameEnter(e: KeyboardEvent, g: FilterGroup) {
  if (e.isComposing || e.keyCode === 229 || e.defaultPrevented) return
  e.preventDefault()
  void commitRename(g)
}

function onCreateEnter(e: KeyboardEvent) {
  if (e.isComposing || e.keyCode === 229 || e.defaultPrevented) return
  e.preventDefault()
  void create()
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
    <div class="head">
      <div>
        <TorPaneHeader
          id="fg-h"
          :level="2"
          inset="none"
          title="Filter groups"
        />
        <p class="hint">
          Ordered groups that organize this project's saved filters.
          Deleting a group keeps its filters: they become ungrouped.
        </p>
      </div>
    </div>

    <p
      v-if="loading && !groups.length"
      class="state"
      aria-busy="true"
    >
      Loading filter groups…
    </p>
    <p
      v-else-if="loadError"
      class="state bad"
      role="alert"
      data-testid="fg-error"
    >
      {{ loadError }}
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
          :size="14"
        />
        <template v-if="editingId === g.id">
          <input
            v-model="renameDraft"
            class="rename-input"
            type="text"
            maxlength="64"
            aria-label="Group name"
            @keydown.enter="onRenameEnter($event, g)"
            @keydown.esc="onRenameEsc"
            @blur="commitRename(g)"
          >
        </template>
        <button
          v-else
          class="gname tor-hit"
          type="button"
          title="Rename"
          @click="startRename(g)"
        >
          {{ g.name }}
        </button>
        <span class="group-members">
          <span
            v-for="mf in groupFilters(g)"
            :key="mf.id"
            class="member-chip"
            :title="mf.filter"
          >
            {{ mf.name }}
            <button
              v-if="canEditFilter(mf)"
              class="member-x tor-hit"
              type="button"
              :aria-label="`Remove ${mf.name} from ${g.name}`"
              @click.stop="unassign(mf.id)"
            ><TorIcon
              name="x"
              :size="12"
            /></button>
          </span>
        </span>
        <!-- THE ROW VERBS ARE ONE UNIT (fix-narrow-tier-overflow, item 1):
             `.grow` wraps, and the spacer plus each verb were flex items of
             their own, so at 390 touch a line with room for one or two verbs
             kept them and wrapped the rest with no spacer before them (a
             one-member row with a wide chip put Move up and Move down on the
             chips' line and Delete alone under). One container right-aligns
             itself by its own auto margin and wraps as a unit or stands
             together; the buttons are moved, never re-created (the delete
             ref survives for the strip's focus return). The BOX floor under
             a coarse pointer is this container's own rule, never a band
             (three verbs 8px apart: a later sibling's band eats the inset) -->
        <span class="grow-verbs">
          <button
            class="iconbtn"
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
            class="iconbtn"
            type="button"
            :disabled="i === sorted().length - 1"
            aria-label="Move down"
            @click="move(i, 1)"
          >
            <TorIcon
              name="sort-down"
              :size="14"
            />
          </button>
          <button
            v-if="confirmingId !== g.id"
            :ref="setRowTrigger(g.id)"
            class="iconbtn"
            type="button"
            title="Delete group (filters survive)"
            aria-label="Delete group"
            :disabled="actingId === g.id"
            @click="confirmingId = g.id"
          >
            <TorIcon
              name="trash"
              :size="14"
            />
          </button>
        </span>
        <ConsequenceStrip
          v-if="confirmingId === g.id"
          class="grow-confirm"
          :label="`Delete group ${g.name}`"
          :copy="removeCopy(g)"
          verb="Delete"
          :busy="actingId === g.id"
          :testid="`fg-confirm-${g.id}`"
          :verb-testid="`fg-confirm-verb-${g.id}`"
          @confirm="remove(g)"
          @cancel="cancelConfirm(g.id)"
        />
      </li>
    </ul>

    <!-- ungrouped saved filters: assign to a group -->
    <div
      v-if="ungrouped().length"
      class="ungrouped"
    >
      <p class="ung-hint">
        {{ ungrouped().some(canEditFilter)
          ? 'Ungrouped filters: pick a group for each:'
          : 'Ungrouped filters (read-only: maintainer role required to organize shared filters):' }}
      </p>
      <div
        v-for="uf in ungrouped()"
        :key="uf.id"
        class="ung-row"
      >
        <span class="ung-name">{{ uf.name }}</span>
        <NSelect
          v-if="canEditFilter(uf)"
          :value="null"
          :options="sorted().map((g) => ({ label: g.name, value: g.id }))"
          size="small"
          placeholder="Choose a group…"
          style="width: 180px"
          :data-testid="`assign-${uf.id}`"
          @update:value="(v: string) => assignToGroup(uf.id, v)"
        />
        <span
          v-else
          class="ung-ro"
          :data-testid="`assign-ro-${uf.id}`"
        >Maintainer role required</span>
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
        @keydown.enter="onCreateEnter"
      >
      <button
        class="ghost tor-hit"
        type="button"
        :disabled="creating || !newName.trim()"
        data-testid="fg-create"
        @click="create"
      >
        <TorIcon
          name="plus"
          :size="14"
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
  flex-wrap: wrap;
}
/* the inline confirm strip (ux-overhaul F4): full-width second line of
 * the row it confirms — in place, never an overlay */
.grow-confirm {
  flex-basis: 100%;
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
/* THE ROW VERBS' CONTAINER (fix-narrow-tier-overflow, item 1): the three
 * verbs as ONE flex item, right-aligned by its own auto margin (the free
 * space of ITS OWN line, wrapped or not, lands before it: the spacer span
 * is gone), never growing (`flex: none`) and never splitting. On a fine
 * pointer nothing moves: the container sits inline on the name's line at
 * the same right edge, its verbs 24 by 24 */
.grow-verbs {
  display: inline-flex;
  gap: var(--tor-space-2);
  margin-left: auto;
  flex: none;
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

/* (fix-phone-tier-report-and-picker-defects, item 7: the nine rules below
 * stood AFTER the file's closing style tag since 20e93fa8, where the SFC
 * compiler drops top-level text in silence — the member chips and the
 * ungrouped rows rendered unstyled; moved inside the block, the values as
 * written. Law L39.) */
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
  /* the chip has a fill (accent-bg-subtle), and muted is not licensed on a
   * fill (L21; openspec fix-settings-small-defects, R8): the remove wears
   * the fill's tier, the secondary ink (6.05:1 in light; muted read 4.50) */
  color: var(--color-text-secondary);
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
/* THE COARSE FLOOR (fix round 1, the UI review's F2; the master's ruling on
 * the one value the revival adds): the revived 3px pitch packs these rows
 * 34px apart, and base.css's 44px coarse band on each select then reaches
 * into the next row's gap — the later row's band ate the inset (hit boxes
 * 34, 34, 44 at 390 touch against the parent's 44 ×3; the STYLEGUIDE's own
 * warning). The BOX floor on the row (the stacked-row law's shape, never
 * `.tor-hit`): 44 tall under a coarse pointer, the fine pointer's pitch as
 * written. A pointer query, not a width line: the component's breakpoint
 * law is untouched. */
@media (pointer: coarse) {
  .ung-row {
    min-height: 44px;
  }
}
.ung-name {
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
  min-width: 140px;
}
.ung-ro {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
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

/* THE CHIP's FLOOR (fix-filter-group-membership-persist; STYLEGUIDE "A11y floors": the 24px
 * fine-pointer hit area by a ::before inset, the 44px coarse floor by the same technique, and
 * every icon-only square trigger's rule: its hit area stands 44 wide as well as 44 tall).
 * The chip's remove is an icon-only square trigger 12 by 15 as written, below both floors.
 * It wears the house's `tor-hit` (the 44-tall band under the coarse media, base.css) and,
 * under the same media, stands 44 WIDE with its glyph centred in the widened box (TorFilter's
 * D-B shape). The group row takes the box floor, the `.ung-row` precedent above (a later row's
 * band would eat the inset), and SO DO THE CHIP LINES: a wrapped group stacks its chip lines
 * 24 apart as written, and each later line's removes eat the band of the line above exactly
 * as a later row would. A 20px line and a row-gap of 24 stand them 44 apart (MEASURED on
 * this component at 390 touch, five, ten and twenty-four members and one picked filter: 27
 * of 40 removes hit 44 by 24 with the gap dropped, 40 of 40 at least 44 by 44 with it). The
 * gap is the coarse pointer's alone: on a fine pointer 24 minus 20 is the grammar's own gap.
 * THE ROW's OWN LINES take the same clearance: the band reaches 12px past the chip's box,
 * and when the chips fill their last line the row's icon buttons drop to a line under them
 * (MEASURED at 390 touch: one remove of a twenty-four-member group hit 44 by 41, the later
 * buttons eating the band's last 3px), so the row's lines stand 12 apart there.
 * Inside this block a later rule wins by order over `.group-members { gap: 4px }` above.
 * THE FINE POINTER: a transparent 24 by 24 inset centred on the remove, inside the chip's own
 * box (nothing painted moves), its rule UNDER (pointer: fine): a component ::before outside a
 * media query would win the cascade over `.tor-hit::before` and opt the control out of the
 * coarse floor (base.css's own warning at .tor-hit). */
@media (pointer: coarse) {
  .grow {
    min-height: 44px;
    /* 24 since fix-touch-floors-settings (lot 3): the group's name wears
     * the band (tor-hit, reaching 10.5 past its 23 px paint) and a wrapped
     * chips line's removes reach 12 above theirs; two bands meet only at
     * 22.5 or more, so the lines stand a step apart */
    row-gap: var(--tor-space-6);
  }
  /* THE ROW VERBS' BOX FLOOR (fix-narrow-tier-overflow, item 1): each verb
   * takes the 44 box by its own box, the `.ung-row` precedent (never
   * `.tor-hit`: three verbs 8px apart, each band reaching 10 beyond its box,
   * a later sibling's band eats the inset — refused by measure). MEASURED at
   * 390 touch on the tip: the three verbs hit 24 by 24 on every row and the
   * one-member row with a wide chip split them; after: one line,
   * right-aligned, 44 by 44 each, the rows growing by the verbs' line alone
   * (148 to 168 for five and three members, 72 to 124 for two, 73 to 92 for
   * one), no verb's box eaten (the standing row-gap of 12px parts the chips'
   * lines from the verbs'). The standing centreing keeps the glyph mid-box */
  .grow-verbs .iconbtn {
    min-width: 44px;
    min-height: 44px;
  }
  .member-x {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    min-width: 44px;
  }
  .group-members {
    row-gap: 24px;
  }
}
@media (pointer: fine) {
  .member-x {
    position: relative;
  }
  .member-x::before {
    content: '';
    position: absolute;
    inset: calc(50% - 12px);
  }
}
</style>

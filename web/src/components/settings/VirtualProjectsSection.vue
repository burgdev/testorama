<script setup lang="ts">
/**
 * VirtualProjectsSection (openspec add-space-scope, the owner ruling
 * 2026-11-09: "virtual projects are space bound"): the admin plane for
 * virtual projects, with the SPACE-FIRST member picker the ruling
 * demands. You pick a space, THEN members: the picker's options are
 * exactly that space's real projects, so a cross-space virtual project
 * cannot even be assembled in this UI (the server-side one-space
 * validation mirrors the same law on every write).
 *
 * The list names each virtual project's space from the WIRE binding
 * (the row carries spaceId/spaceName; a stamped binding is the truth
 * even when the member index cannot confirm it). Only when the wire
 * does not stamp one does the member derivation speak (old-server
 * tolerance: all one space -> that space; several -> Mixed, the
 * grandfathered pre-ruling shape; none -> No space). Honest
 * degradation, no fake data: nothing invents a space the wire and the
 * members do not prove.
 *
 * Wire (backend slice 1 + the space-bound slice): /api/v1/admin/
 * virtual-projects CRUD; members must be REAL projects (virtual-of-
 * virtual refuses server-side); a predicate must parse as testRun RSQL;
 * rows carry their stamped space binding.
 *
 * THE COARSE FLOOR (openspec fix-touch-floors-settings, lot 3): under a
 * finger New, Edit, Delete, Cancel and Save wear the house's band
 * (`tor-hit`); their lines stand far enough apart already (the cards' and
 * the editor's 12 px against a 4.5 px reach). A mouse draws the base's
 * boxes at every width.
 */
import { computed, nextTick, onMounted, ref } from 'vue'
import { NSelect } from 'naive-ui'
import { api } from '@/api/client'
import { failText } from '@/lib/errorText'
import { useToastStore } from '@/stores/toast'
import { useProjectsStore } from '@/stores/projects'
import { vpSpaceOf, vpSpaceLabel } from '@/lib/vpSpace'
import ConsequenceStrip from '@/components/defects/ConsequenceStrip.vue'
import TorPaneHeader from '@/components/ui/TorPaneHeader.vue'
import type { SpaceRecord, VirtualProject } from '@/api/types'

const toast = useToastStore()
const projects = useProjectsStore()

const vps = ref<VirtualProject[]>([])
const spaces = ref<SpaceRecord[]>([])
const loading = ref(false)
const loadError = ref('')

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const res = await api<{ data: VirtualProject[] }>('/api/v1/admin/virtual-projects')
    vps.value = res.data ?? []
  } catch (err) {
    // an outage (or a non-admin key) never reads as "no virtual projects"
    vps.value = []
    loadError.value = failText('Virtual projects did not load', err)
  } finally {
    loading.value = false
  }
}

async function loadSpaces() {
  try {
    const res = await api<{ data: SpaceRecord[] }>('/api/v1/admin/spaces')
    spaces.value = res.data ?? []
  } catch {
    spaces.value = [] // the picker degrades to its no-spaces guidance
  }
}

/** id -> project row (name + space membership); REAL projects only */
const projectIndex = computed(() => {
  const m = new Map<string, { id: string; name?: string; spaceId?: string; spaceName?: string }>()
  for (const p of projects.items) {
    if (p.kind === 'virtual') continue // members must be real projects
    m.set(p.id, { id: p.id, name: p.name, spaceId: p.spaceId, spaceName: p.spaceName })
  }
  return m
})

/** the member world gate: the picker (space preselect, member
 *  options, outside naming) needs the projects listing. Until it
 *  lands the editor stays closed: opening on an empty index would
 *  derive 'none' and start space-less (review follow-up). */
const projectsReady = computed(() => projects.loaded)

function projectName(id: string): string {
  return projectIndex.value.get(id)?.name || id
}

/** honest member naming: an id the index carries is a live project
 *  (its name); one it does not is gone ('deleted project <id>',
 *  review follow-up: never a bare id pretending to be a name) */
function memberLabel(id: string): string {
  return projectIndex.value.has(id) ? projectName(id) : `deleted project ${id}`
}

/** the bound space of one virtual project (the wire field first,
 *  the member derivation only when the wire does not stamp one) */
function spaceOf(vp: VirtualProject): string {
  return vpSpaceLabel(vpSpaceOf(vp, projectIndex.value))
}

// --- the editor: space FIRST, then members constrained to it ----------

const editingId = ref<'' | 'new' | string>('') // '' = closed
const draftName = ref('')
const draftSpace = ref<string | null>(null)
const draftMembers = ref<string[]>([])
const draftPredicate = ref('')
const saving = ref(false)
const saveError = ref('')

/** the member picker's options: EXACTLY the chosen space's real
 *  projects. Cross-space selection is impossible: no other project is
 *  ever an option (the ruling's UI constraint). */
const memberOptions = computed(() => {
  const sid = draftSpace.value ?? ''
  if (!sid) return []
  return projects.items
    .filter((p) => p.kind !== 'virtual' && (p.spaceId ?? '') === sid)
    .map((p) => ({ label: p.name || p.id, value: p.id }))
})

const memberOptionIds = computed(() => new Set(memberOptions.value.map((o) => o.value)))

/** what the picker shows + what save sends: the draft narrowed to the
 *  chosen space (ids from another space cannot ride along) */
const memberValue = computed(() => draftMembers.value.filter((id) => memberOptionIds.value.has(id)))

/** the ORIGINAL members the chosen space cannot hold (a grandfathered
 *  mixed set, or a member since deleted): named honestly, dropped on
 *  save. Empty for creates and clean edits. */
const outsideMembers = computed(() => {
  const orig = editingId.value && editingId.value !== 'new' ? vps.value.find((v) => v.id === editingId.value)?.members ?? [] : []
  if (!draftSpace.value) return orig.slice() // nothing chosen yet: all are outside
  return orig.filter((id) => !memberOptionIds.value.has(id))
})

/** pick the space: members the new space cannot hold leave the draft
 *  (they were never re-addable; the picker only offers this space) */
function pickSpace(v: string | null) {
  draftSpace.value = v
  const keep = new Set(memberOptions.value.map((o) => o.value))
  draftMembers.value = draftMembers.value.filter((id) => keep.has(id))
}

function openCreate() {
  editingId.value = 'new'
  draftName.value = ''
  draftSpace.value = null
  draftMembers.value = []
  draftPredicate.value = ''
  saveError.value = ''
}

function openEdit(vp: VirtualProject) {
  editingId.value = vp.id
  draftName.value = vp.name
  draftPredicate.value = vp.predicate ?? ''
  draftMembers.value = vp.members.slice()
  // preselect the binding when it proves a space (the wire field
  // first; otherwise the members must); a mixed or spaceless set
  // starts UNCHOSEN: the admin picks the space (the ruling's shape)
  // and re-picks members inside it
  const d = vpSpaceOf(vp, projectIndex.value)
  draftSpace.value = d.kind === 'space' ? d.spaceId : null
  saveError.value = ''
}

function closeEditor() {
  if (saving.value) return
  editingId.value = ''
}

/** client-side honesty (the server revalidates everything): the shape
 *  the ruling demands before a byte leaves the browser */
function validate(): string {
  if (!draftName.value.trim()) return 'A name is required.'
  if (!draftSpace.value) return 'Pick the space first: a virtual project is space bound.'
  if (!memberValue.value.length) return 'Pick at least one member project from the space.'
  return ''
}

async function save() {
  if (saving.value) return
  saveError.value = validate()
  if (saveError.value) return
  saving.value = true
  const members = memberValue.value
  try {
    if (editingId.value === 'new') {
      await api('/api/v1/admin/virtual-projects', {
        method: 'POST',
        body: { name: draftName.value.trim(), members, predicate: draftPredicate.value.trim(), position: vps.value.length },
      })
      toast.success(`Virtual project ${draftName.value.trim()} created`)
    } else {
      await api(`/api/v1/admin/virtual-projects/${encodeURIComponent(editingId.value)}`, {
        method: 'PUT',
        body: { name: draftName.value.trim(), members, predicate: draftPredicate.value.trim() },
      })
      toast.success('Virtual project saved')
    }
    editingId.value = ''
    await Promise.all([load(), projects.load(true)])
  } catch (err) {
    saveError.value = failText('Virtual project not saved', err)
  } finally {
    saving.value = false
  }
}

// --- delete: the house inline confirm (no native confirm anywhere) ----

const confirmingId = ref('')
const actingId = ref('')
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

function removeCopy(vp: VirtualProject): string {
  return `"${vp.name}" is deleted. Its member projects are untouched; only the combined view goes away.`
}

async function remove(vp: VirtualProject) {
  actingId.value = vp.id
  try {
    await api(`/api/v1/admin/virtual-projects/${encodeURIComponent(vp.id)}`, { method: 'DELETE' })
    await Promise.all([load(), projects.load(true)])
    toast.success(`Virtual project ${vp.name} deleted`)
  } catch (err) {
    toast.error(failText('Virtual project not deleted', err))
  } finally {
    actingId.value = ''
    confirmingId.value = ''
  }
}

const spaceOptions = computed(() => spaces.value.map((s) => ({ label: s.name, value: s.id })))

onMounted(() => {
  projects.load()
  void load()
  void loadSpaces()
})
</script>

<template>
  <section
    class="vps"
    data-testid="vp-section"
  >
    <div class="head">
      <TorPaneHeader
        :level="2"
        inset="none"
        title="Virtual projects"
      />
      <p>
        Read-only combined views over real projects. Space bound: pick the
        space first, then members from that space only. A view carries no
        runs of its own; every row belongs to a member project.
      </p>
    </div>

    <button
      v-if="!editingId"
      class="btn primary tor-hit"
      type="button"
      data-testid="vp-new"
      :disabled="!projectsReady"
      :title="projectsReady ? undefined : 'Loading projects: the picker needs the member list'"
      @click="openCreate"
    >
      New virtual project
    </button>
    <p
      v-if="!editingId && !projectsReady"
      class="muted"
      :aria-busy="!projects.errorCopy || undefined"
      data-testid="vp-projects-loading"
    >
      Loading projects: the space picker and member list unlock when they land.
    </p>

    <!-- the editor: space FIRST, then the members constrained to it -->
    <form
      v-if="editingId"
      class="editor"
      data-testid="vp-form"
      @submit.prevent="save"
    >
      <h3>{{ editingId === 'new' ? 'New virtual project' : 'Edit virtual project' }}</h3>
      <label class="field">
        <span>Name</span>
        <input
          v-model="draftName"
          type="text"
          class="tor-ring-inset"
          maxlength="128"
          autocomplete="off"
          data-testid="vp-form-name"
          :disabled="saving"
        >
      </label>
      <label class="field">
        <span>Space <em>(members constrain to it)</em></span>
        <NSelect
          :value="draftSpace"
          :options="spaceOptions"
          :disabled="!spaceOptions.length || saving"
          :placeholder="spaceOptions.length ? 'Pick the space first…' : 'No spaces yet: create one under Spaces'"
          data-testid="vp-form-space"
          @update:value="pickSpace"
        />
      </label>
      <label class="field">
        <span>Member projects <em>(from {{ draftSpace ? 'the picked space' : 'the space you pick' }})</em></span>
        <NSelect
          :value="memberValue"
          :options="memberOptions"
          multiple
          :disabled="!draftSpace || saving"
          :placeholder="!draftSpace ? 'Pick a space first' : memberOptions.length ? 'Pick member projects…' : 'This space has no projects'"
          data-testid="vp-form-members"
          @update:value="(v: string[]) => (draftMembers = v)"
        />
      </label>
      <p
        v-if="outsideMembers.length"
        class="outside"
        data-testid="vp-outside"
      >
        Not in this space (dropped on save):
        {{ outsideMembers.map(memberLabel).join(', ') }}
      </p>
      <label class="field">
        <span>Filter <em>(optional, RSQL over the testRun grammar)</em></span>
        <input
          v-model="draftPredicate"
          class="tor-mono tor-ring-inset"
          type="text"
          autocomplete="off"
          spellcheck="false"
          placeholder="e.g. labels.platform == web"
          data-testid="vp-form-predicate"
          :disabled="saving"
        >
      </label>
      <p
        v-if="saveError"
        class="bad"
        role="alert"
        data-testid="vp-form-error"
      >
        {{ saveError }}
      </p>
      <div class="actions">
        <button
          class="btn ghost vp-quiet tor-hit"
          type="button"
          :disabled="saving"
          data-testid="vp-form-cancel"
          @click="closeEditor"
        >
          Cancel
        </button>
        <button
          class="btn primary tor-hit"
          type="submit"
          :disabled="saving"
          data-testid="vp-form-save"
        >
          {{ saving ? 'Saving…' : 'Save virtual project' }}
        </button>
      </div>
    </form>

    <p
      v-if="loading && !vps.length"
      class="muted"
      aria-busy="true"
    >
      Loading virtual projects…
    </p>
    <p
      v-else-if="loadError"
      class="bad"
      role="alert"
      data-testid="vp-error"
    >
      {{ loadError }}
    </p>
    <p
      v-else-if="!vps.length"
      class="muted"
      data-testid="vp-empty"
    >
      No virtual projects yet: create a combined view over one space's projects.
    </p>

    <article
      v-for="vp in vps"
      :key="vp.id"
      class="card"
      :data-testid="`vp-card-${vp.id}`"
    >
      <div class="card-head">
        <h3 class="vp-name">
          {{ vp.name }}
        </h3>
        <!-- the bound space: the wire field first (a stamped binding is
             the truth); derived from members only when the wire does not
             stamp one (Mixed = grandfathered cross-space set, that path
             only) -->
        <span
          class="space-chip"
          :class="{ mixed: spaceOf(vp) === 'Mixed', none: spaceOf(vp) === 'No space' }"
          :data-testid="`vp-space-${vp.id}`"
          :title="spaceOf(vp) === 'Mixed' ? 'Members span several spaces (grandfathered); saving rebinds to one space' : spaceOf(vp) === 'No space' ? 'No member sits in a space yet' : `Space bound to ${spaceOf(vp)}`"
        >{{ spaceOf(vp) }}</span>
        <span class="count">{{ vp.members.length }} member{{ vp.members.length === 1 ? '' : 's' }}</span>
        <span class="spacer" />
        <button
          class="btn ghost vp-quiet tor-hit"
          type="button"
          :data-testid="`vp-edit-${vp.id}`"
          :disabled="editingId !== '' || !projectsReady"
          :title="projectsReady ? undefined : 'Loading projects: the picker needs the member list'"
          @click="openEdit(vp)"
        >
          Edit
        </button>
        <button
          v-if="confirmingId !== vp.id"
          :ref="setRowTrigger(vp.id)"
          class="btn danger tor-hit"
          type="button"
          :data-testid="`vp-delete-${vp.id}`"
          :disabled="actingId === vp.id"
          @click="confirmingId = vp.id"
        >
          Delete
        </button>
      </div>
      <ConsequenceStrip
        v-if="confirmingId === vp.id"
        :label="`Delete virtual project ${vp.name}`"
        :copy="removeCopy(vp)"
        verb="Delete"
        :busy="actingId === vp.id"
        :testid="`vp-confirm-${vp.id}`"
        :verb-testid="`vp-confirm-verb-${vp.id}`"
        @confirm="remove(vp)"
        @cancel="cancelConfirm(vp.id)"
      />
      <div class="members">
        <span
          v-for="pid in vp.members"
          :key="pid"
          class="chip"
          :title="pid"
        >{{ projectName(pid) }}</span>
        <span
          v-if="vp.predicate"
          class="chip pred tor-mono"
          :title="vp.predicate"
        >filter: {{ vp.predicate }}</span>
      </div>
    </article>
  </section>
</template>

<script lang="ts">
export default { name: 'VirtualProjectsSection' }
</script>

<style scoped>
.vps {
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

/* the editor: one column of labeled fields, the house dialog grammar */
.editor {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
  padding: var(--tor-space-4);
  border: 1px solid var(--color-accent-border);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
}
.editor h3 {
  margin: 0;
  font-size: var(--tor-text-base);
  font-weight: 600;
}
.field {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.field > span {
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
}
.field em {
  font-style: normal;
  color: var(--color-text-muted);
}
.field input {
  padding: 7px 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-primary);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
}
.field input:focus {
  
  
  border-color: transparent;
}
.field input:disabled {
  opacity: 0.6;
}
.outside {
  margin: 0;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.actions {
  display: flex;
  justify-content: flex-end;
  gap: var(--tor-space-2);
}

.btn {
  padding: 6px 12px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-primary);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
  align-self: flex-start;
}
/* live: the raised surface (design-system "A live neutral control is raised
 * and bordered"); a ghost keeps the card's own ground, a primary its accent */
.btn:not(.ghost, .primary) {
  background: var(--color-control-bg);
}
.btn:hover:not(:disabled) {
  background: var(--color-row-bg-hover);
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
.btn.primary {
  border-color: var(--color-intent-primary-bg);
  background: var(--color-intent-primary-bg);
  color: var(--color-intent-primary-on-bg);
  font-weight: 500;
}
.btn.primary:hover:not(:disabled) {
  background: var(--color-intent-primary-bg-hover);
  border-color: var(--color-intent-primary-bg-hover);
}

.card {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
  padding: var(--tor-space-4);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
}
.card-head {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  flex-wrap: wrap;
}
.vp-name {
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

/* the derived space chip: the accent tint names a real binding; the
 * muted variants name its honest absence (no fake data) */
.space-chip {
  font-size: var(--tor-text-xs);
  color: var(--color-nav-item-text-active);
  border: 1px solid var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
  border-radius: var(--tor-radius-control);
  padding: 0 var(--tor-space-2);
}
.space-chip.mixed,
.space-chip.none {
  color: var(--color-text-muted);
  border-color: var(--color-border-default);
  background: none;
}

.members {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.chip {
  display: inline-flex;
  align-items: center;
  padding: 2px 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-sm);
  font-family: var(--tor-font-mono);
}
.chip.pred {
  color: var(--color-text-muted);
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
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
</style>

<script setup lang="ts">
/**
 * RequirementsSourcesSection (add-settings-ux G1-G4 — NOW LIVE against
 * the requirements-sources API): named traceability sources — the global
 * plane defines the base list; the project plane ADDS sources and HIDES
 * global ones (never modifies them).
 *
 * The API (10 routes, internal/server/routes_requirements.go):
 *   GET    /projects/{p}/requirements/sources          — effective list
 *   POST   /projects/{p}/requirements/sources          — add project source
 *   PATCH  /projects/{p}/requirements/sources/{id}      — update (own adds)
 *   DELETE /projects/{p}/requirements/sources/{id}      — delete (own adds)
 *   POST   /projects/{p}/requirements/sources/{id}/hide  — hide a global
 *   POST   /projects/{p}/requirements/sources/{id}/unhide — unhide
 *   + 4 global-plane CRUD routes at /config/requirements-sources
 *
 * At 640 and below the table is ROWS (openspec fix-touch-floors-settings,
 * R1, R2: 422 and 446 px wide in a 390 phone): `tor-tbl-rows` wears
 * base.css's shared rule, the name and its verb on a first line, each other
 * column on a line with its word. The roles are WRITTEN here (table,
 * rowgroup, row, columnheader, cell): a changed display can drop them, and
 * the head row is hidden from the eye alone. Each cell says which it is
 * (`tor-cell-name`, `tor-cell-fact` with its column's word in `data-word`,
 * `tor-cell-verb` or `tor-cell-verbs`): a project source has two verbs and
 * they stand on a last line of their own, a global one keeps Hide at its
 * name's right, whether or not the question is open (nothing jumps).
 */
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { api } from '@/api/client'
import { failText } from '@/lib/errorText'
import { useToastStore } from '@/stores/toast'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorPaneHeader from '@/components/ui/TorPaneHeader.vue'
import TorInlineForm from '@/components/ui/TorInlineForm.vue'
import ConsequenceStrip from '@/components/defects/ConsequenceStrip.vue'

const props = defineProps<{ project: string }>()

const toast = useToastStore()
const sources = ref<ReqSourceRow[]>([])
const loading = ref(true)
const loadError = ref('')

interface ReqSourceRow {
  id: string
  name: string
  labelName: string
  linkType: string
  keyPattern: string
  urlTemplate: string
  enabled: boolean
  position: number
  origin: 'global' | 'project'
  hidden?: boolean
  updatedAt?: number
  updatedBy?: string
}

async function load() {
  if (!props.project) return
  loading.value = true
  loadError.value = ''
  try {
    const res = await api<{ data?: ReqSourceRow[] }>(`/api/v1/projects/${encodeURIComponent(props.project)}/requirements/sources`)
    sources.value = (res.data ?? []).sort((a, b) => a.position - b.position)
  } catch (err) {
    // ux-overhaul F1: message + guidance through the shared helper
    loadError.value = failText('Requirement sources did not load', err)
  } finally {
    loading.value = false
  }
}

onMounted(load)
watch(() => props.project, load)

const visible = computed(() => sources.value.filter((s) => !s.hidden))
const hiddenGlobals = computed(() => sources.value.filter((s) => s.hidden))

// --- create form ---
const showForm = ref(false)
const newName = ref('')
const newLabel = ref('requirement')
const newLink = ref('')
const newPattern = ref('')
const newUrl = ref('')
const creating = ref(false)

async function create() {
  const name = newName.value.trim()
  if (!name) {
    toast.error('Name is required')
    return
  }
  creating.value = true
  try {
    await api(`/api/v1/projects/${encodeURIComponent(props.project)}/requirements/sources`, {
      method: 'POST',
      body: {
        name,
        labelName: newLabel.value.trim(),
        linkType: newLink.value.trim(),
        keyPattern: newPattern.value,
        urlTemplate: newUrl.value,
      },
    })
    showForm.value = false
    newName.value = ''
    newLabel.value = 'requirement'
    newLink.value = ''
    newPattern.value = ''
    newUrl.value = ''
    await load()
    toast.success(`"${name}" added`)
  } catch (err) {
    toast.error(failText('Source not added', err))
  } finally {
    creating.value = false
  }
}

async function toggleEnabled(s: ReqSourceRow) {
  try {
    await api(`/api/v1/projects/${encodeURIComponent(props.project)}/requirements/sources/${encodeURIComponent(s.id)}`, {
      method: 'PATCH',
      body: { name: s.name, labelName: s.labelName, linkType: s.linkType, keyPattern: s.keyPattern, urlTemplate: s.urlTemplate, enabled: !s.enabled },
    })
    await load()
  } catch (err) {
    toast.error(failText('Source not saved', err))
  }
}

async function toggleHidden(s: ReqSourceRow) {
  const action = s.hidden ? 'unhide' : 'hide'
  try {
    await api(`/api/v1/projects/${encodeURIComponent(props.project)}/requirements/sources/${encodeURIComponent(s.id)}/${action}`, { method: 'POST' })
    await load()
    toast.success(s.hidden ? `"${s.name}" unhidden` : `"${s.name}" hidden`)
  } catch (err) {
    toast.error(failText('Source not saved', err))
  }
}

async function remove(s: ReqSourceRow) {
  actingId.value = s.id
  try {
    await api(`/api/v1/projects/${encodeURIComponent(props.project)}/requirements/sources/${encodeURIComponent(s.id)}`, { method: 'DELETE' })
    await load()
    toast.success(`"${s.name}" deleted`)
  } catch (err) {
    toast.error(failText('Source not deleted', err))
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
function removeCopy(s: ReqSourceRow): string {
  return `The project source "${s.name}" is removed: new results stop extracting its requirement keys. The global base list is untouched.`
}

/** project sources can be edited; globals can only be hidden/unhidden */
const canEdit = (s: ReqSourceRow) => s.origin === 'project'
</script>

<template>
  <div class="sources">
    <section
      class="card"
      aria-labelledby="rs-h"
    >
      <div class="head">
        <div>
          <TorPaneHeader
            id="rs-h"
            :level="2"
            inset="none"
            title="Requirement sources"
          />
          <p class="hint">
            Where traceable IDs come from: result labels and links that carry
            requirement keys. Global sources are the shared base; this project
            adds its own and hides globals it doesn't use.
          </p>
        </div>
        <button
          class="primary tor-hit"
          type="button"
          data-testid="req-source-add"
          @click="showForm = !showForm"
        >
          <TorIcon
            name="plus"
            :size="14"
          />
          Add source
        </button>
      </div>

      <!-- the create form (I3, audit cluster 2): the ONE inline-form
           primitive owns the well, the labels and the field fills -->
      <TorInlineForm
        v-if="showForm"
        data-testid="req-source-form"
      >
        <label class="tor-iff-field">
          <span>Name <em>(required)</em></span>
          <input
            v-model="newName"
            class="tor-iff-in"
            type="text"
            maxlength="128"
            placeholder="Requirements, PRs, change requests…"
            data-testid="req-source-name"
          >
        </label>
        <label class="tor-iff-field">
          <span>Label name</span>
          <input
            v-model="newLabel"
            class="tor-iff-in tor-mono"
            type="text"
            placeholder="requirement"
          >
        </label>
        <label class="tor-iff-field">
          <span>Link type</span>
          <input
            v-model="newLink"
            class="tor-iff-in tor-mono"
            type="text"
            placeholder="issue"
          >
        </label>
        <label class="tor-iff-field">
          <span>Key pattern <em>(regex)</em></span>
          <input
            v-model="newPattern"
            class="tor-iff-in tor-mono"
            type="text"
            placeholder="REQ-\d+"
          >
        </label>
        <label class="tor-iff-field">
          <span>URL template</span>
          <input
            v-model="newUrl"
            class="tor-iff-in tor-mono"
            type="text"
            placeholder="https://tracker/req/{g0}"
          >
        </label>
        <template #actions>
          <button
            class="primary tor-hit"
            type="button"
            :disabled="creating || !newName.trim()"
            data-testid="req-source-create"
            @click="create"
          >
            {{ creating ? 'Adding…' : 'Add source' }}
          </button>
        </template>
      </TorInlineForm>

      <p
        v-if="loading"
        class="state"
        aria-busy="true"
      >
        Loading sources…
      </p>
      <p
        v-else-if="loadError"
        class="state bad"
        role="alert"
      >
        {{ loadError }}
      </p>
      <p
        v-else-if="!visible.length"
        class="state"
      >
        No sources: this project extracts nothing. Add one above or ask an
        admin to define global sources.
      </p>

      <table
        v-else
        class="tbl tor-tbl-rows"
        role="table"
      >
        <thead role="rowgroup">
          <tr role="row">
            <th role="columnheader">Name</th>
            <th role="columnheader">Label</th>
            <th role="columnheader">Link</th>
            <th role="columnheader">Pattern</th>
            <th role="columnheader">Origin</th>
            <th role="columnheader">Enabled</th>
            <th role="columnheader">Actions</th>
          </tr>
        </thead>
        <tbody role="rowgroup">
          <template
            v-for="s in visible"
            :key="s.id"
          >
            <tr
              :class="{ disabled: !s.enabled, 'tor-row-off': !s.enabled }"
              role="row"
            >
              <td
                class="name tor-cell-name"
                role="cell"
              >
                {{ s.name }}
              </td>
              <td
                class="tor-mono meta tor-cell-fact"
                data-word="Label"
                role="cell"
              >
                {{ s.labelName || '·' }}
              </td>
              <td
                class="tor-mono meta tor-cell-fact"
                data-word="Link"
                role="cell"
              >
                {{ s.linkType || '·' }}
              </td>
              <td
                class="tor-mono meta tor-cell-fact"
                data-word="Pattern"
                role="cell"
              >
                {{ s.keyPattern || '·' }}
              </td>
              <td
                class="tor-cell-fact"
                data-word="Origin"
                role="cell"
              >
                <span
                  class="origin-chip"
                  :class="s.origin"
                >{{ s.origin }}</span>
              </td>
              <td
                class="tor-cell-fact"
                data-word="Enabled"
                role="cell"
              >
                <button
                  class="ghost small tor-hit"
                  type="button"
                  :data-testid="`req-source-toggle-${s.id}`"
                  @click="toggleEnabled(s)"
                >
                  {{ s.enabled ? 'On' : 'Off' }}
                </button>
              </td>
              <td
                class="acts"
                :class="canEdit(s) ? 'tor-cell-verbs' : 'tor-cell-verb'"
                role="cell"
              >
                <button
                  class="ghost small tor-hit"
                  type="button"
                  :title="s.origin === 'global' ? 'Hide this global source for this project' : ''"
                  @click="toggleHidden(s)"
                >
                  Hide
                </button>
                <button
                  v-if="canEdit(s) && confirmingId !== s.id"
                  :ref="setRowTrigger(s.id)"
                  class="iconbtn tor-hit"
                  type="button"
                  :aria-label="`Delete ${s.name}`"
                  :disabled="actingId === s.id"
                  @click="confirmingId = s.id"
                >
                  <TorIcon
                    name="trash"
                    :size="14"
                  />
                </button>
              </td>
            </tr>
            <tr
              v-if="canEdit(s) && confirmingId === s.id"
              class="confirm-row"
              role="row"
            >
              <td
                :colspan="7"
                role="cell"
              >
                <ConsequenceStrip
                  :label="`Delete ${s.name}`"
                  :copy="removeCopy(s)"
                  verb="Delete"
                  :busy="actingId === s.id"
                  :testid="`req-source-confirm-${s.id}`"
                  :verb-testid="`req-source-confirm-verb-${s.id}`"
                  @confirm="remove(s)"
                  @cancel="cancelConfirm(s.id)"
                />
              </td>
            </tr>
          </template>
        </tbody>
      </table>

      <!-- hidden globals (unhide affordances) -->
      <div
        v-if="hiddenGlobals.length"
        class="hidden-section"
      >
        <p class="hidden-hint">
          Hidden global sources:
        </p>
        <span
          v-for="s in hiddenGlobals"
          :key="s.id"
          class="hidden-chip"
        >
          {{ s.name }}
          <button
            class="unhide tor-hit"
            type="button"
            @click="toggleHidden(s)"
          >unhide</button>
        </span>
      </div>
    </section>
  </div>
</template>

<style scoped>
.sources { display: flex; flex-direction: column; gap: var(--tor-space-4); }
.card {
  display: flex; flex-direction: column; gap: var(--tor-space-3);
  border: 1px solid var(--color-border-subtle); border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary); padding: var(--tor-space-4) var(--tor-space-5);
}
.head { display: flex; align-items: flex-start; gap: var(--tor-space-3); }
.head > div { flex: 1; }
.hint { margin: 4px 0 0; font-size: var(--tor-text-sm); color: var(--color-text-muted); max-width: 68ch; }
.state { margin: 0; font-size: var(--tor-text-sm); color: var(--color-text-muted); }
.state.bad { color: var(--color-intent-danger-text); }

/* the form's well/labels/fills live on TorInlineForm (I3, audit
 * cluster 2) — the duplicated .form/.f/.in family is gone */

.tbl { width: 100%; border-collapse: collapse; font-size: var(--tor-text-sm); }
th {
  text-align: left; font-weight: 500; font-size: var(--tor-text-xs); color: var(--color-text-muted);
  padding: 4px 8px 6px 0; border-bottom: 1px solid var(--color-border-subtle);
}
td { padding: 7px 8px 7px 0; border-bottom: 1px solid var(--color-border-subtle); vertical-align: top; }
/* a source that is off is quiet by its ink, never by opacity (openspec
 * fix-settings-small-defects, R1): the row wears base.css's `tor-row-off`
   and its words take the muted ink; "Off", Hide and Delete stay as live as
   in any other row */
.name { font-weight: 500; }
.meta { font-size: var(--tor-text-xs); color: var(--color-text-secondary); }

.origin-chip {
  padding: 0 7px; border: 1px solid var(--color-border-default); border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-2xs); line-height: 16px; color: var(--color-text-muted); text-transform: uppercase;
}
.origin-chip.project { border-color: var(--color-accent-border); background: var(--color-accent-bg-subtle); color: var(--color-intent-primary-text); }

.acts { text-align: right; white-space: nowrap; }
.confirm-row > td { padding: var(--tor-space-1) 0 var(--tor-space-2); border-bottom: 1px solid var(--color-border-subtle); }
.primary, .ghost {
  height: 28px; padding: 0 12px; border-radius: var(--tor-radius-control);
  font: inherit; font-size: var(--tor-text-sm); cursor: pointer;
}
.primary {
  display: inline-flex; align-items: center; gap: 6px;
  border: 1px solid var(--color-intent-primary-bg); background: var(--color-intent-primary-bg);
  color: var(--color-intent-primary-on-bg); font-weight: 500;
}
.primary:hover:not(:disabled) { background: var(--color-intent-primary-bg-hover); }
.primary:disabled { opacity: 0.55; cursor: default; }
.ghost { border: 1px solid var(--color-border-default); background: var(--color-control-bg); color: var(--color-text-secondary); }
.ghost:hover:not(:disabled) { background: var(--color-control-bg-hover); color: var(--color-text-primary); }
.ghost.small { height: 24px; padding: 0 10px; font-size: var(--tor-text-xs); }
.iconbtn {
  display: inline-flex; align-items: center; justify-content: center;
  width: 24px; height: 24px; margin-left: 6px; border: none;
  border-radius: var(--tor-radius-control); background: none;
  color: var(--color-text-muted); cursor: pointer; vertical-align: middle;
}
.iconbtn:hover { background: var(--color-control-bg-hover); color: var(--color-text-primary); }

.hidden-section { padding-top: var(--tor-space-2); border-top: 1px dashed var(--color-border-subtle); }
.hidden-hint { margin: 0 0 6px; font-size: var(--tor-text-xs); color: var(--color-text-muted); }
.hidden-chip {
  display: inline-flex; align-items: center; gap: 6px; margin: 0 6px 4px 0;
  padding: 2px 8px; border: 1px dashed var(--color-border-default); border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-2xs); color: var(--color-text-muted);
}
.unhide { border: none; background: none; color: var(--color-link-text); font-size: var(--tor-text-2xs); cursor: pointer; padding: 0; }
.unhide:hover { text-decoration: underline; }

/* the floor under a finger (openspec fix-touch-floors-settings, R3): W,
   the icon stands 44 wide by its box beside Hide, its height kept; G, the
   hidden chip's 12 px of room above and under it, so the unhide verb's
   band takes no neighbour's tap. The bands are `tor-hit`'s. A fine
   pointer keeps the boxes */
@media (pointer: coarse) {
  .iconbtn { min-width: 44px; justify-content: center; }
  .hidden-chip { margin-block: 12px; }
}
</style>

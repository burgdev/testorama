<script setup lang="ts">
/**
 * GlobalRequirementsSources (add-settings-inheritance-ux W4): the
 * global-plane editor for named traceability sources — the base list
 * every project inherits. Projects ADD their own sources and HIDE
 * globals they don't use; they never edit these rows (list-merge
 * semantics: additive + per-item hide, lower levels never mutate the
 * inherited item). This is the only surface that edits the base list.
 *
 * API (internal/server/routes_requirements.go, admin-scoped):
 *   GET    /config/requirements-sources
 *   POST   /config/requirements-sources
 *   PATCH  /config/requirements-sources/{id}   (full replace + enabled)
 *   DELETE /config/requirements-sources/{id}
 *
 * At 640 and below the table is ROWS (openspec fix-touch-floors-settings,
 * R1, R2): `tor-tbl-rows` wears base.css's shared rule, the name and its
 * verb on a first line, each other column on a line with its word. The
 * roles are WRITTEN here (table, rowgroup, row, columnheader, cell): a
 * changed display can drop them, and the head row is hidden from the eye
 * alone. Each cell says which it is (`tor-cell-name`, `tor-cell-fact` with
 * its column's word in `data-word`, `tor-cell-verb`).
 */
import { computed, nextTick, onMounted, ref } from 'vue'
import { api } from '@/api/client'
import { failText } from '@/lib/errorText'
import { useToastStore } from '@/stores/toast'
import { relTime } from '@/lib/format'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorPaneHeader from '@/components/ui/TorPaneHeader.vue'
import TorInlineForm from '@/components/ui/TorInlineForm.vue'
import ConsequenceStrip from '@/components/defects/ConsequenceStrip.vue'

const toast = useToastStore()

interface ReqSourceRow {
  id: string
  name: string
  labelName: string
  linkType: string
  keyPattern: string
  urlTemplate: string
  enabled: boolean
  position: number
  updatedAt?: number
  updatedBy?: string
}

const sources = ref<ReqSourceRow[]>([])
const loading = ref(true)
const loadError = ref('')

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const res = await api<{ data?: ReqSourceRow[] }>('/api/v1/config/requirements-sources')
    sources.value = (res.data ?? []).slice().sort((a, b) => a.position - b.position)
  } catch (err) {
    // ux-overhaul F1: message + guidance through the shared helper
    loadError.value = failText('Global sources did not load', err)
    sources.value = []
  } finally {
    loading.value = false
  }
}

onMounted(load)

const disabledCount = computed(() => sources.value.filter((s) => !s.enabled).length)

// --- create form (same fields as the project editor's form) ---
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
    await api('/api/v1/config/requirements-sources', {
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
    toast.success(`"${name}" added to the global list`)
  } catch (err) {
    toast.error(failText('Source not added', err))
  } finally {
    creating.value = false
  }
}

async function toggleEnabled(s: ReqSourceRow) {
  try {
    await api(`/api/v1/config/requirements-sources/${encodeURIComponent(s.id)}`, {
      method: 'PATCH',
      body: {
        name: s.name,
        labelName: s.labelName,
        linkType: s.linkType,
        keyPattern: s.keyPattern,
        urlTemplate: s.urlTemplate,
        enabled: !s.enabled,
      },
    })
    await load()
  } catch (err) {
    toast.error(failText('Source not saved', err))
  }
}

async function remove(s: ReqSourceRow) {
  actingId.value = s.id
  try {
    await api(`/api/v1/config/requirements-sources/${encodeURIComponent(s.id)}`, { method: 'DELETE' })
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
  return `Every project that inherits "${s.name}" loses it: their results stop extracting its requirement keys. Projects that added their own copy keep it.`
}
</script>

<template>
  <section
    class="card"
    aria-labelledby="grs-h"
    data-testid="global-req-sources"
  >
    <div class="head">
      <div>
        <TorPaneHeader
          id="grs-h"
          :level="2"
          inset="none"
          title="Requirement sources"
        />
        <p class="hint">
          The base list every project inherits. Projects add their own
          sources and hide globals they don't use; they never edit these
          rows. Deleting a global source removes it from every project
          that inherits it.
        </p>
      </div>
      <button
        class="primary tor-hit"
        type="button"
        data-testid="greq-source-add"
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
      data-testid="greq-source-form"
    >
      <label class="tor-iff-field">
        <span>Name <em>(required)</em></span>
        <input
          v-model="newName"
          class="tor-iff-in"
          type="text"
          maxlength="128"
          placeholder="Requirements, PRs, change requests…"
          data-testid="greq-source-name"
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
          data-testid="greq-source-create"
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
      data-testid="greq-error"
    >
      {{ loadError }}
    </p>
    <p
      v-else-if="!sources.length"
      class="state"
    >
      No global sources: every project starts from its own adds only.
      Define the shared base list here.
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
          <th role="columnheader">Enabled</th>
          <th role="columnheader">Updated</th>
          <th role="columnheader"><span class="tor-sr">Delete</span></th>
        </tr>
      </thead>
      <tbody role="rowgroup">
        <template
          v-for="s in sources"
          :key="s.id"
        >
          <tr
            :class="{ off: !s.enabled, 'tor-row-off': !s.enabled }"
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
              data-word="Enabled"
              role="cell"
            >
              <button
                class="ghost small tor-hit"
                type="button"
                :data-testid="`greq-source-toggle-${s.id}`"
                @click="toggleEnabled(s)"
              >
                {{ s.enabled ? 'On' : 'Off' }}
              </button>
            </td>
            <td
              class="upd tor-cell-fact"
              data-word="Updated"
              role="cell"
            >
              {{ relTime(s.updatedAt) }} by {{ s.updatedBy || 'unknown' }}
            </td>
            <td
              class="rm tor-cell-verb"
              role="cell"
            >
              <button
                v-if="confirmingId !== s.id"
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
            v-if="confirmingId === s.id"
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
                :testid="`greq-source-confirm-${s.id}`"
                :verb-testid="`greq-source-confirm-verb-${s.id}`"
                @confirm="remove(s)"
                @cancel="cancelConfirm(s.id)"
              />
            </td>
          </tr>
        </template>
      </tbody>
    </table>
    <p
      v-if="disabledCount"
      class="meta"
    >
      {{ disabledCount }} disabled {{ disabledCount === 1 ? 'source hides' : 'sources hide' }} from every project's effective list.
    </p>
  </section>
</template>

<style scoped>
.card {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
}
.head { display: flex; align-items: flex-start; gap: var(--tor-space-3); }
.head > div { flex: 1; }
.hint { margin: 4px 0 0; font-size: var(--tor-text-sm); color: var(--color-text-muted); max-width: 68ch; }
.state { margin: 0; font-size: var(--tor-text-sm); color: var(--color-text-muted); }
.state.bad { color: var(--color-intent-danger-text); }
.meta { margin: 0; font-size: var(--tor-text-xs); color: var(--color-text-muted); }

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
   and its words take the muted ink; "Off" and Delete stay as live as in
   any other row */
.name { font-weight: 500; }
.meta { font-size: var(--tor-text-xs); color: var(--color-text-secondary); }
.upd { white-space: nowrap; color: var(--color-text-muted); font-size: var(--tor-text-xs); }
.rm { width: 36px; text-align: right; }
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
  width: 24px; height: 24px; border: none;
  border-radius: var(--tor-radius-control); background: none;
  color: var(--color-text-muted); cursor: pointer; vertical-align: middle;
}
.iconbtn:hover { background: var(--color-control-bg-hover); color: var(--color-text-primary); }
/* the floor under a finger (openspec fix-touch-floors-settings, R3: W):
   the icon stands 44 wide by its box beside nothing to press, its height
   kept; the band is `tor-hit`'s. A fine pointer keeps the 24 px box */
@media (pointer: coarse) {
  .iconbtn { min-width: 44px; justify-content: center; }
}
</style>

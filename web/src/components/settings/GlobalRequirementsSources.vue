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
 */
import { computed, onMounted, ref } from 'vue'
import { api } from '@/api/client'
import { useToastStore } from '@/stores/toast'
import { relTime } from '@/lib/format'
import TorIcon from '@/components/TorIcon.vue'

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
    loadError.value = (err as Error).message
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
    toast.error(`Not added: ${(err as Error).message}`)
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
    toast.error(`Not saved: ${(err as Error).message}`)
  }
}

async function remove(s: ReqSourceRow) {
  if (!window.confirm(`Delete the global source "${s.name}"? Projects that inherit it lose it.`)) return
  try {
    await api(`/api/v1/config/requirements-sources/${encodeURIComponent(s.id)}`, { method: 'DELETE' })
    await load()
    toast.success(`"${s.name}" deleted`)
  } catch (err) {
    toast.error(`Not deleted: ${(err as Error).message}`)
  }
}
</script>

<template>
  <section
    class="card"
    aria-labelledby="grs-h"
    data-testid="global-req-sources"
  >
    <header class="head">
      <div>
        <h2 id="grs-h">
          Traceability sources
        </h2>
        <p class="hint">
          The base list every project inherits. Projects add their own
          sources and hide globals they don't use; they never edit these
          rows. Deleting a global source removes it from every project
          that inherits it.
        </p>
      </div>
      <button
        class="primary"
        type="button"
        data-testid="greq-source-add"
        @click="showForm = !showForm"
      >
        <TorIcon
          name="plus"
          :size="13"
        />
        Add source
      </button>
    </header>

    <div
      v-if="showForm"
      class="form"
      data-testid="greq-source-form"
    >
      <label class="f">
        <span>Name <em>(required)</em></span>
        <input
          v-model="newName"
          class="in"
          type="text"
          maxlength="128"
          placeholder="Requirements, PRs, change requests…"
          data-testid="greq-source-name"
        >
      </label>
      <label class="f">
        <span>Label name</span>
        <input
          v-model="newLabel"
          class="in tor-mono"
          type="text"
          placeholder="requirement"
        >
      </label>
      <label class="f">
        <span>Link type</span>
        <input
          v-model="newLink"
          class="in tor-mono"
          type="text"
          placeholder="issue"
        >
      </label>
      <label class="f">
        <span>Key pattern <em>(regex)</em></span>
        <input
          v-model="newPattern"
          class="in tor-mono"
          type="text"
          placeholder="REQ-\d+"
        >
      </label>
      <label class="f">
        <span>URL template</span>
        <input
          v-model="newUrl"
          class="in tor-mono"
          type="text"
          placeholder="https://tracker/req/{g0}"
        >
      </label>
      <div class="form-actions">
        <button
          class="primary"
          type="button"
          :disabled="creating || !newName.trim()"
          data-testid="greq-source-create"
          @click="create"
        >
          {{ creating ? 'Adding…' : 'Add source' }}
        </button>
      </div>
    </div>

    <p
      v-if="loading"
      class="state"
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
      class="tbl"
    >
      <thead>
        <tr>
          <th>Name</th>
          <th>Label</th>
          <th>Link</th>
          <th>Pattern</th>
          <th>Enabled</th>
          <th>Updated</th>
          <th><span class="tor-sr">Delete</span></th>
        </tr>
      </thead>
      <tbody>
        <tr
          v-for="s in sources"
          :key="s.id"
          :class="{ off: !s.enabled }"
        >
          <td class="name">
            {{ s.name }}
          </td>
          <td class="tor-mono meta">
            {{ s.labelName || '—' }}
          </td>
          <td class="tor-mono meta">
            {{ s.linkType || '—' }}
          </td>
          <td class="tor-mono meta">
            {{ s.keyPattern || '—' }}
          </td>
          <td>
            <button
              class="ghost small"
              type="button"
              :data-testid="`greq-source-toggle-${s.id}`"
              @click="toggleEnabled(s)"
            >
              {{ s.enabled ? 'On' : 'Off' }}
            </button>
          </td>
          <td class="upd">
            {{ relTime(s.updatedAt) }} by {{ s.updatedBy || 'unknown' }}
          </td>
          <td class="rm">
            <button
              class="iconbtn"
              type="button"
              :aria-label="`Delete ${s.name}`"
              @click="remove(s)"
            >
              <TorIcon
                name="trash"
                :size="13"
              />
            </button>
          </td>
        </tr>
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
.head h2 { margin: 0; font-size: var(--tor-text-base); font-weight: 600; }
.hint { margin: 4px 0 0; font-size: var(--tor-text-sm); color: var(--color-text-muted); max-width: 68ch; }
.state { margin: 0; font-size: var(--tor-text-sm); color: var(--color-text-muted); }
.state.bad { color: var(--color-intent-danger-text); }
.meta { margin: 0; font-size: var(--tor-text-xs); color: var(--color-text-muted); }

.form {
  display: grid; grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: var(--tor-space-3); padding: var(--tor-space-4);
  border: 1px dashed var(--color-border-default); border-radius: var(--tor-radius-card);
  background: var(--color-control-bg);
}
.f { display: flex; flex-direction: column; gap: 4px; }
.f > span { font-size: var(--tor-text-xs); color: var(--color-text-muted); }
.f em { font-style: normal; opacity: 0.7; }
.in {
  height: 28px; padding: 0 8px;
  border: 1px solid var(--color-border-default); border-radius: var(--tor-radius-control);
  background: var(--color-bg-primary); color: var(--color-text-primary);
  font: inherit; font-size: var(--tor-text-xs);
}
.in:focus { border-color: var(--color-focus-ring); outline: none; }
.form-actions { grid-column: 1 / -1; display: flex; justify-content: flex-end; }

.tbl { width: 100%; border-collapse: collapse; font-size: var(--tor-text-sm); }
th {
  text-align: left; font-weight: 500; font-size: var(--tor-text-xs); color: var(--color-text-muted);
  padding: 4px 8px 6px 0; border-bottom: 1px solid var(--color-border-subtle);
}
td { padding: 7px 8px 7px 0; border-bottom: 1px solid var(--color-border-subtle); vertical-align: top; }
tr.off { opacity: 0.55; }
.name { font-weight: 500; }
.meta { font-size: var(--tor-text-xs); color: var(--color-text-secondary); }
.upd { white-space: nowrap; color: var(--color-text-muted); font-size: var(--tor-text-xs); }
.rm { width: 36px; text-align: right; }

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
</style>

<script setup lang="ts">
/**
 * TemplateVarsEditor: {var.*} template variables (M1 Admin tab).
 * Editable rows (name [A-Za-z_][A-Za-z0-9_]*, value, description),
 * locked badges for deployment-pinned names (TESTORAMA_VARS_FILE /
 * TESTORAMA_VAR_* — API writes refuse 409, so the row is shown
 * read-only), the readable {env.*} allowlist, and the vars_file_error
 * notice when present (visible, not fatal).
 *
 * At 640 and below the table is ROWS (openspec fix-touch-floors-settings,
 * R1, R2: 475 px wide in a 390 phone): `tor-tbl-rows` wears base.css's
 * shared rule, the name and its verb on a first line, each other column on
 * a line with its word, an input taking the lane's width. The roles are
 * WRITTEN here (table, rowgroup, row, columnheader, cell): a changed display
 * can drop them, and the head row is hidden from the eye alone. Each cell
 * says which it is (`tor-cell-name`, `tor-cell-fact` with its column's word
 * in `data-word`, `tor-cell-verb`).
 */
import { nextTick, onMounted, ref } from 'vue'
import { api } from '@/api/client'
import { failText } from '@/lib/errorText'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorPaneHeader from '@/components/ui/TorPaneHeader.vue'
import { useToastStore } from '@/stores/toast'
import { useWriteQueue } from './autosave'
import ConsequenceStrip from '@/components/defects/ConsequenceStrip.vue'
import type { TemplateVar, TemplateVarsDoc } from '@/api/types'

const toast = useToastStore()
const vars = ref<TemplateVar[]>([])
const env = ref<string[]>([])
const fileError = ref('')
const loading = ref(true)
const loadError = ref('')

const newName = ref('')
const newValue = ref('')
const newDesc = ref('')

/** the rows' typed text: name → {value, description}. A field's `input`
 *  writes here (the user's text, never the wire); its `change` commits */
const drafts = ref(new Map<string, { value: string; description: string }>())
/** the refused writes' errors, at the row (name → line) */
const rowErrors = ref(new Map<string, string>())
const queue = useWriteQueue()

async function load() {
  loading.value = true
  loadError.value = ''
  try {
    const res = await api<{ data: TemplateVarsDoc }>('/api/v1/config/vars')
    const doc = res.data ?? { vars: [], env: [] }
    vars.value = doc.vars ?? []
    env.value = doc.env ?? []
    fileError.value = doc.vars_file_error ?? ''
    // the rows' typed text stays (a commit in one row never drops another's)
    for (const name of [...drafts.value.keys()]) if (!vars.value.some((v) => v.name === name)) drafts.value.delete(name)
  } catch (err) {
    // ux-overhaul F1: message + guidance through the shared helper
    loadError.value = failText('Template variables did not load', err)
  } finally {
    loading.value = false
  }
}

onMounted(load)

function draftOf(name: string): { value: string; description: string } {
  if (!drafts.value.has(name)) {
    const v = vars.value.find((x) => x.name === name)
    drafts.value.set(name, { value: v?.value ?? '', description: v?.description ?? '' })
  }
  return drafts.value.get(name)!
}

function dirty(name: string): boolean {
  const d = drafts.value.get(name)
  const v = vars.value.find((x) => x.name === name)
  if (!d || !v) return false
  return d.value !== v.value || d.description !== (v.description ?? '')
}

/** the row's write: PUT takes the FULL editable var set (locked names are
 *  skipped server-side); silent on success; a refusal shows its error at
 *  the row and the field keeps the user's text.
 *
 *  The body is composed when the write RUNS, from EVERY dirty draft, not
 *  only the committing row's: the queue keeps the last held write, so of
 *  rows a, b, c committed within one round trip, c's write replaces b's
 *  as the held one; composing from c's draft alone left b's edit off the
 *  wire (the code review, item 3). The drafts the write carried are
 *  cleared together, and a refusal shows at each of their rows. */
function writeRow(name: string): void {
  if (!dirty(name) || loading.value) return
  queue.run(async () => {
    // the rows whose drafts are dirty NOW (the held write may carry more
    // rows than the one that enqueued it; none: nothing to write)
    const carried = vars.value.filter((row) => dirty(row.name)).map((row) => row.name)
    if (!carried.length) return
    for (const n of carried) rowErrors.value.delete(n)
    try {
      const body = { vars: vars.value.map((row) => {
        const d = carried.includes(row.name) ? drafts.value.get(row.name) : undefined
        return { name: row.name, value: d?.value ?? row.value, description: d?.description ?? row.description ?? '' }
      }) }
      await api('/api/v1/config/vars', { method: 'PUT', body })
      // the server's list is the truth; the typed text it now stores is cleared
      for (const n of carried) drafts.value.delete(n)
      await load()
    } catch (err) {
      for (const n of carried) rowErrors.value.set(n, failText(`{var.${n}} not saved`, err))
    }
  })
}

function onAddVarEnter(e: KeyboardEvent) {
  if (e.isComposing || e.keyCode === 229 || e.defaultPrevented) return
  e.preventDefault()
  void addVar()
}

async function addVar() {
  const name = newName.value.trim()
  if (!name) return
  if (!/^[A-Za-z_][A-Za-z0-9_]*$/.test(name)) {
    toast.error('Names are [A-Za-z_][A-Za-z0-9_]* (letters, digits, underscore; no leading digit)')
    return
  }
  const body = { vars: [...vars.value.map((r) => ({ name: r.name, value: r.value, description: r.description ?? '' })), { name, value: newValue.value, description: newDesc.value.trim() }] }
  try {
    await api('/api/v1/config/vars', { method: 'PUT', body })
    newName.value = ''
    newValue.value = ''
    newDesc.value = ''
    await load()
    toast.success(`{var.${name}} added`)
  } catch (err) {
    toast.error(failText('Variable not added', err))
  }
}

async function removeVar(v: TemplateVar) {
  actingName.value = v.name
  try {
    await api(`/api/v1/config/vars/${encodeURIComponent(v.name)}`, { method: 'DELETE' })
    await load()
    toast.success(`{var.${v.name}} deleted`)
  } catch (err) {
    toast.error(failText('Variable not deleted', err))
  } finally {
    actingName.value = ''
    confirmingName.value = ''
  }
}

// --- delete: the house T2 inline confirm (ux-overhaul F4 — no
//     native confirm anywhere); the strip sits in place under the row
const confirmingName = ref('')
const actingName = ref('')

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
  confirmingName.value = ''
  void nextTick(() => rowTriggers.get(key)?.focus())
}

/** the strip's consequence sentence (what the delete does) */
function removeCopy(v: TemplateVar): string {
  return `Templates using {var.${v.name}} stop interpolating it. Locked names stay pinned by the environment.`
}
</script>

<template>
  <section
    class="card"
    aria-labelledby="tv-h"
  >
    <div class="head">
      <TorPaneHeader
        :level="2"
        inset="none"
        title="Template variables"
      />
      <p class="hint">
        <code class="tor-mono">{var.*}</code> names interpolate into link
        templates and URL templates. Deployment-locked names are pinned by
        the environment: visible here, editable there. Every change saves
        at once.
      </p>
    </div>

    <p
      v-if="fileError"
      class="fileerr"
      role="alert"
    >
      <TorIcon
        name="alert"
        :size="14"
      />
      vars file: {{ fileError }}
    </p>
    <p
      v-if="loading"
      class="state"
      aria-busy="true"
    >
      Loading template variables…
    </p>
    <p
      v-else-if="loadError"
      class="state bad"
      role="alert"
      data-testid="vars-error"
    >
      {{ loadError }}
    </p>
    <p
      v-else-if="!vars.length"
      class="state"
    >
      No editable template variables.
    </p>

    <table
      v-else
      class="tbl tor-tbl-rows"
      role="table"
    >
      <thead role="rowgroup">
        <tr role="row">
          <th role="columnheader">Name</th>
          <th role="columnheader">Value</th>
          <th role="columnheader">Note</th>
          <th role="columnheader"><span class="tor-sr">Actions</span></th>
        </tr>
      </thead>
      <tbody role="rowgroup">
        <template
          v-for="v in vars"
          :key="v.name"
        >
          <tr
            :class="{ locked: v.locked }"
            role="row"
          >
            <td
              class="namecell tor-cell-name"
              role="cell"
            >
              <span class="name tor-mono">{{ v.name }}</span>
              <span
                v-if="v.locked"
                class="lockchip"
                :data-testid="`var-locked-${v.name}`"
              >locked</span>
            </td>
            <td
              class="tor-cell-fact"
              data-word="Value"
              role="cell"
            >
              <input
                v-if="!v.locked"
                v-model="draftOf(v.name).value"
                class="in"
                type="text"
                maxlength="512"
                :aria-label="`Value of ${v.name}`"
                @change="writeRow(v.name)"
              >
              <code
                v-else
                class="ro tor-mono"
              >{{ v.value }}</code>
            </td>
            <td
              class="tor-cell-fact"
              data-word="Note"
              role="cell"
            >
              <input
                v-if="!v.locked"
                v-model="draftOf(v.name).description"
                class="in desc"
                type="text"
                maxlength="256"
                placeholder="optional note"
                :aria-label="`Note for ${v.name}`"
                @change="writeRow(v.name)"
              >
              <span
                v-else
                class="ro-note"
              >{{ v.description }}</span>
            </td>
            <td
              class="acts tor-cell-verb"
              role="cell"
            >
              <button
                v-if="!v.locked && confirmingName !== v.name"
                :ref="setRowTrigger(v.name)"
                class="iconbtn tor-hit"
                type="button"
                title="Delete"
                :aria-label="`Delete ${v.name}`"
                :disabled="actingName === v.name"
                @click="confirmingName = v.name"
              >
                <TorIcon
                  name="trash"
                  :size="14"
                />
              </button>
            </td>
          </tr>
          <tr
            v-if="rowErrors.get(v.name)"
            class="error-row"
            role="row"
          >
            <td
              :colspan="4"
              role="cell"
            >
              <p
                class="row-err"
                role="alert"
                :data-testid="`var-error-${v.name}`"
              >
                {{ rowErrors.get(v.name) }}
              </p>
            </td>
          </tr>
          <tr
            v-if="confirmingName === v.name"
            class="confirm-row"
            role="row"
          >
            <td
              :colspan="4"
              role="cell"
            >
              <ConsequenceStrip
                :label="`Delete ${v.name}`"
                :copy="removeCopy(v)"
                verb="Delete"
                :busy="actingName === v.name"
                :testid="`var-confirm-${v.name}`"
                :verb-testid="`var-confirm-verb-${v.name}`"
                @confirm="removeVar(v)"
                @cancel="cancelConfirm(v.name)"
              />
            </td>
          </tr>
        </template>
      </tbody>
    </table>

    <!-- the entry row: inset + dashed — an input surface, not a data row
         (critic round 1, finding 9: identical styling misread as data) -->
    <div class="addrow">
      <span class="addrow-lbl">Add a variable</span>
      <input
        v-model="newName"
        class="in name-in tor-mono"
        type="text"
        maxlength="64"
        placeholder="name"
        aria-label="New variable name"
        @keydown.enter="onAddVarEnter"
      >
      <input
        v-model="newValue"
        class="in"
        type="text"
        maxlength="512"
        placeholder="value"
        aria-label="New variable value"
        @keydown.enter="onAddVarEnter"
      >
      <input
        v-model="newDesc"
        class="in desc"
        type="text"
        maxlength="256"
        placeholder="note (optional)"
        aria-label="New variable note"
        @keydown.enter="onAddVarEnter"
      >
      <button
        class="ghost tor-hit"
        type="button"
        :disabled="!newName.trim()"
        data-testid="var-add"
        @click="addVar"
      >
        <TorIcon
          name="plus"
          :size="14"
        />
        Add
      </button>
    </div>

    <p
      v-if="env.length"
      class="envrow"
    >
      <span class="envlbl">Readable environment: </span>
      <code
        v-for="e in env"
        :key="e"
        class="envchip tor-mono"
      >{env.{{ e }}}</code>
    </p>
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
.hint code {
  font-size: var(--tor-text-xs);
}
.state {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
}
.state.bad {
  color: var(--color-intent-danger-text);
}
.fileerr {
  display: flex;
  gap: 7px;
  align-items: center;
  margin: 0;
  padding: var(--tor-space-2) var(--tor-space-3);
  border: 1px solid var(--color-intent-danger-border, var(--color-border-default));
  border-radius: var(--tor-radius-card);
  background: var(--color-intent-danger-bg-subtle, var(--color-control-bg));
  color: var(--color-intent-danger-text);
  font-size: var(--tor-text-sm);
}
.fileerr :deep(svg) {
  flex: none;
}
.tbl {
  width: 100%;
  border-collapse: collapse;
  font-size: var(--tor-text-sm);
}
th {
  text-align: left;
  font-weight: 500;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  padding: 4px 8px 6px 0;
  border-bottom: 1px solid var(--color-border-subtle);
}
td {
  padding: 7px 8px 7px 0;
  border-bottom: 1px solid var(--color-border-subtle);
  vertical-align: middle;
}
tr.locked .name {
  color: var(--color-text-muted);
}
.namecell {
  white-space: nowrap;
}
.name {
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
}
.lockchip {
  margin-left: 7px;
  padding: 0 7px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-2xs);
  line-height: 16px;
  color: var(--color-text-muted);
  text-transform: uppercase;
  letter-spacing: var(--tor-tracking-caps);
}
.in {
  height: 28px;
  padding: 0 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-primary);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
}
.in:focus {
  border-color: var(--color-focus-ring);
}
.in.desc {
  width: 180px;
}
.ro {
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
}
.ro-note {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.acts {
  text-align: right;
  white-space: nowrap;
}
.confirm-row > td {
  padding: var(--tor-space-1) 0 var(--tor-space-2);
  border-bottom: 1px solid var(--color-border-subtle);
}
/* a refused write's line, at its row */
.error-row > td {
  padding: 0 0 var(--tor-space-1);
}
.row-err {
  margin: 0;
  font-size: var(--tor-text-xs);
  color: var(--color-intent-danger-text);
}
.addrow {
  display: flex;
  gap: var(--tor-space-2);
  flex-wrap: wrap;
  align-items: center;
  /* inset entry surface — visually distinct from the data rows above */
  padding: var(--tor-space-2) var(--tor-space-3);
  border: 1px dashed var(--color-border-default);
  border-radius: var(--tor-radius-card);
  background: var(--color-control-bg);
}
/* S-C3 #6 (audit cluster 2, R0-a): the label sits on the add-row's
 * control fill — secondary is the fill tier (L21) */
.addrow-lbl {
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
  white-space: nowrap;
}
.name-in {
  width: 140px;
}
.envrow {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
  align-items: center;
}
.envlbl {
  font-size: var(--tor-text-xs);
}
.envchip {
  padding: 0 6px;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-2xs);
  line-height: 17px;
  color: var(--color-text-secondary);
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
.iconbtn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  margin-left: 6px;
  border: none;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
  vertical-align: middle;
}
.iconbtn:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
/* the floor under a finger (openspec fix-touch-floors-settings, R3: W):
   the icon stands 44 wide by its box beside nothing to press, its height
   kept; the band is `tor-hit`'s. A fine pointer keeps the 24 px box */
@media (pointer: coarse) {
  .iconbtn {
    min-width: 44px;
    justify-content: center;
  }
}
</style>

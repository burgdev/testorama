<script setup lang="ts">
/**
 * PropertyTypeRegistry (add-analytics-foundations §4 item 2): the
 * property/label TYPE management section — the typed-dimension registry
 * (property_keys) with inferred rows carrying their confidence ("seen
 * 47 values, all match"), the confirm override, and the derived-group
 * regex editor with the semver preset; the label-kind value types ride
 * the same one-type-system law.
 *
 * API note (flagged): the property-keys routes are the server lane's
 * to mount; until then this section shows the honest degraded state
 * and still manages the label half through the routed label-kinds PUT
 * (the full-row PUT persists a type while the stored one is 'text').
 *
 * AT 640 AND BELOW THE PROPERTY KEYS ARE ROWS (openspec
 * fix-touch-floors-settings, R1, R2: 472 px wide in a 390 phone): the
 * table wears base.css's shared rule (`tor-tbl-rows`); the key opens the
 * first line, each other column takes a line with its word, and Confirm
 * and Hide stand on a last line of their own. The roles are WRITTEN here
 * (table, rowgroup, row, columnheader, cell), and each cell says which it
 * is (`tor-cell-name`, the fact lines with their words in `data-word`,
 * `tor-cell-verbs`). A key without derived fields has no line for them.
 * The label value types stay a table and fit at 320 and 390.
 *
 * FROM 1024 THE PROPERTY KEYS FOLLOW THE CARD'S ROOM (openspec
 * fix-reader-visible-defects, R14): the card names the container `tbl-room`,
 * and while it has less than 664 px the table is the same rows (base.css's
 * third block): the rail comes back at 1024 and the table needs 580 px with a
 * mouse, 651 under a finger, in 512.
 *
 * UNDER A COARSE POINTER (the lot's floors): the type editor's lines stand
 * 22 px apart, so the select's band and the verbs' bands never reach into
 * one another's paint (at 820 Cancel took points of the type select); the
 * verbs' room when they wrap is the shared rule's. Nothing moves under a
 * fine pointer.
 */
import { computed, onMounted, ref, watch } from 'vue'
import { NSelect } from 'naive-ui'
import type { LabelKind, PropertyKeyItem, PropertyValueType } from '@/api/types'
import { api } from '@/api/client'
import { errorLine, failText } from '@/lib/errorText'
import { useToastStore } from '@/stores/toast'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorPaneHeader from '@/components/ui/TorPaneHeader.vue'
import {
  confidenceText,
  enumSuggestionText,
  groupPropertyKeys,
  groupsOf,
  PROPERTY_VALUE_TYPES,
  SEMVER_PRESET,
  TYPE_BADGE,
} from '@/components/milestones/milestones'
import { fetchPropertyKeys, scanPropertyTypes, setPropertyKeyHidden, setPropertyKeyType } from '@/components/milestones/api'
import { clearFieldRegistries } from '@/lib/filterContexts'

const props = defineProps<{ project: string }>()

const toast = useToastStore()

// ── property keys (the registry) ──────────────────────────────────────────

const keys = ref<PropertyKeyItem[]>([])
const loadingKeys = ref(false)
const keysError = ref('')
const keysUnavailable = ref(false)
const scanning = ref(false)

const grouped = computed(() => groupPropertyKeys(keys.value))

/** the type-picker options (shared by the editor + label rows) */
const TYPE_OPTIONS = PROPERTY_VALUE_TYPES.map((t) => ({ label: TYPE_BADGE[t]?.label ?? t, value: t }))

async function loadKeys() {
  if (!props.project) return
  loadingKeys.value = true
  keysError.value = ''
  keysUnavailable.value = false
  try {
    keys.value = await fetchPropertyKeys(props.project)
  } catch (err) {
    const e = err as { status?: number }
    if (e?.status === 404) {
      keysUnavailable.value = true
    } else {
      // ux-overhaul F1 + fix-round MUST 1: message + guidance through
      // the shared join (never a hand-rolled mash)
      keysError.value = errorLine(err, 'The property registry did not load')
    }
  } finally {
    loadingKeys.value = false
  }
}

async function rescan() {
  if (scanning.value) return
  scanning.value = true
  try {
    await scanPropertyTypes(props.project)
    await loadKeys()
    toast.success('Type scan complete: inferred rows refreshed')
  } catch (err) {
    toast.error(failText('Scan failed', err))
  } finally {
    scanning.value = false
  }
}

// ── the override editor (one base key at a time) ──────────────────────────

const editingKey = ref<string | null>(null)
const editType = ref<PropertyValueType>('text')
const editRegex = ref('')
const editRegexOn = ref(false)
const editBusy = ref(false)
const editError = ref('')

function startEdit(row: PropertyKeyItem) {
  editingKey.value = row.key
  editType.value = (PROPERTY_VALUE_TYPES as string[]).includes(row.type) ? (row.type as PropertyValueType) : 'text'
  editRegexOn.value = !!row.regex
  editRegex.value = row.type === 'semver' && !row.regex ? SEMVER_PRESET : (row.regex ?? '')
  editError.value = ''
}

function cancelEdit() {
  editingKey.value = null
  editError.value = ''
}

/** the named groups a regex declares — previewed live as you type
 *  (groupsOf, the shared pure helper in milestones.ts) */

const editGroups = computed(() => (editRegexOn.value ? groupsOf(editRegex.value) : []))

async function commitEdit() {
  const key = editingKey.value
  if (!key || editBusy.value) return
  editBusy.value = true
  editError.value = ''
  try {
    const regex = editRegexOn.value ? editRegex.value.trim() : ''
    keys.value = await setPropertyKeyType(props.project, key, editType.value, regex || undefined)
    toast.success(`"${key}" confirmed as ${editType.value}${regex ? ` (${groupsOf(regex).length} derived groups)` : ''}`)
    editingKey.value = null
  } catch (err) {
    editError.value = errorLine(err)
  } finally {
    editBusy.value = false
  }
}

// ── the picker-visibility toggle (fix-dashboards-grouping) ────────────
// hidden keys leave the FILTER and GROUPING pickers and the suggest
// feed; the data stays and saved URLs referencing the key still work
// (picker visibility only). The registries cache drops so every picker
// refetches the visible set on its next mount.
const hideBusy = ref(new Set<string>())

async function toggleKeyHidden(row: PropertyKeyItem) {
  if (hideBusy.value.has(row.key)) return
  hideBusy.value.add(row.key)
  try {
    keys.value = await setPropertyKeyHidden(props.project, row.key, !row.hidden)
    clearFieldRegistries()
    toast.success(`"${row.key}" ${row.hidden ? 'shown again' : 'hidden from the filter and grouping pickers'} (the data stays queryable)`)
  } catch (err) {
    toast.error(failText(`"${row.key}" not saved`, err))
  } finally {
    hideBusy.value.delete(row.key)
  }
}

// ── label kinds (the same type system on labels) ──────────────────────────

const kinds = ref<LabelKind[]>([])
const loadingKinds = ref(false)
const kindsError = ref('')
const kindBusy = ref(new Set<string>())

async function loadKinds() {
  if (!props.project) return
  loadingKinds.value = true
  kindsError.value = ''
  try {
    const env = await api<{ data: LabelKind[] }>(
      `/api/v1/projects/${encodeURIComponent(props.project)}/settings/label-kinds`,
    )
    // hidden kinds STAY listed (fix-dashboards-grouping): this table is
    // where their flag is managed — filtering them here made a hidden
    // kind unfindable forever (the old silent-trap behavior)
    kinds.value = env.data ?? []
  } catch (err) {
    // label kinds are a LIVE surface (routed today): a failed load is an
    // ERROR, never a silent "No label kinds yet" empty state
    kinds.value = []
    kindsError.value = errorLine(err, 'The label kinds did not load')
  } finally {
    loadingKinds.value = false
  }
}

/** confirm a label kind's value type: full-row PUT + RELOAD (the
 *  handler echoes the requested type even when the DB keeps its own on
 *  the non-text retype path — only the refetch tells the truth) */
async function setKindType(kind: LabelKind, type: PropertyValueType) {
  if (type === (kind.type || 'text')) return
  kindBusy.value.add(kind.kind)
  try {
    await api(`/api/v1/projects/${encodeURIComponent(props.project)}/settings/label-kinds/${encodeURIComponent(kind.kind)}`, {
      method: 'PUT',
      body: {
        displayName: kind.displayName ?? '',
        type,
        position: kind.position,
        useTree: kind.useTree,
        useMetadata: kind.useMetadata,
        useFacet: kind.useFacet,
        hidden: kind.hidden,
        ...(kind.status && kind.status !== 'default' ? { status: kind.status } : {}),
      },
    })
    await loadKinds()
    const now = kinds.value.find((k) => k.kind === kind.kind)
    if (now && (now.type || 'text') !== type) {
      toast.error(`"${kind.kind}" kept its inferred type: re-typing a non-text label needs the SetLabelKindType route (server lane follow-up)`)
    } else {
      toast.success(`"${kind.kind}" value type confirmed: ${type}`)
    }
  } catch (err) {
    toast.error(failText(`"${kind.kind}" not saved`, err))
    await loadKinds()
  } finally {
    kindBusy.value.delete(kind.kind)
  }
}

// ── the label-kind picker-visibility toggle (the same flag the
// LabelKindRegistry's kill-switch writes; managed here too so a hidden
// kind is never lost — the table stopped filtering them) ─────────────
async function toggleKindHidden(kind: LabelKind) {
  if (kindBusy.value.has(kind.kind)) return
  kindBusy.value.add(kind.kind)
  try {
    await api(`/api/v1/projects/${encodeURIComponent(props.project)}/settings/label-kinds/${encodeURIComponent(kind.kind)}`, {
      method: 'PUT',
      body: {
        displayName: kind.displayName ?? '',
        type: kind.type || 'text',
        position: kind.position,
        useTree: kind.useTree,
        useMetadata: kind.useMetadata,
        useFacet: kind.useFacet,
        hidden: !kind.hidden,
        ...(kind.status && kind.status !== 'default' ? { status: kind.status } : {}),
      },
    })
    await loadKinds()
    clearFieldRegistries()
    toast.success(`"${kind.kind}" ${kind.hidden ? 'shown again' : 'hidden from the filter and grouping pickers'} (the data stays queryable)`)
  } catch (err) {
    toast.error(failText(`"${kind.kind}" not saved`, err))
    await loadKinds()
  } finally {
    kindBusy.value.delete(kind.kind)
  }
}

onMounted(() => {
  void loadKeys()
  void loadKinds()
})
watch(
  () => props.project,
  () => {
    void loadKeys()
    void loadKinds()
  },
)
</script>

<template>
  <section
    class="card types"
    aria-labelledby="pt-h"
  >
    <div class="card-head">
      <div>
        <TorPaneHeader
          id="pt-h"
          :level="2"
          inset="none"
          title="Value types"
        />
        <p class="hint">
          One type system for run properties and label values. Types are
          inferred on first sight from real values and confirmed here:
          the confirmed type drives typed filtering
          (<code class="tor-mono">version.major &gt; 1</code>,
          <code class="tor-mono">git.commit == abc1234</code>). A key with
          a named-group regex derives queryable fields
          (<code class="tor-mono">version</code> with the semver preset
          derives <code class="tor-mono">version.major</code>,
          <code class="tor-mono">version.minor</code>,
          <code class="tor-mono">version.patch</code>).
        </p>
      </div>
      <div class="head-actions">
        <button
          class="tor-btn ghost small"
          type="button"
          :disabled="scanning || keysUnavailable"
          title="run the bounded inference scan over recent values"
          data-testid="pt-rescan"
          @click="rescan"
        >
          <TorIcon
            name="refresh"
            :size="14"
          />
          {{ scanning ? 'Scanning…' : 'Rescan values' }}
        </button>
      </div>
    </div>

    <p
      v-if="loadingKeys && !keys.length"
      class="state"
      aria-busy="true"
    >
      Loading the property registry…
    </p>
    <p
      v-else-if="keysUnavailable"
      class="state"
      data-testid="pt-unavailable"
    >
      The property-keys API is not mounted on this server yet: the
      registry reads stay empty until the routes land (flagged for the
      server lane). Label value types below work today.
    </p>
    <p
      v-else-if="keysError"
      class="state bad"
      role="alert"
      data-testid="pt-error"
    >
      {{ keysError }}
    </p>
    <p
      v-else-if="!grouped.length"
      class="state"
    >
      No property keys registered yet: they appear once the type scan
      sees run properties (Rescan values) or a run is ingested.
    </p>

    <!-- the property-key registry: base keys with their derived groups -->
    <table
      v-else
      class="tbl tor-tbl-rows"
      role="table"
      data-testid="pt-registry"
    >
      <thead role="rowgroup">
        <tr role="row">
          <th role="columnheader">Key</th>
          <th role="columnheader">Type</th>
          <th role="columnheader">Confidence</th>
          <th role="columnheader">Derived fields</th>
          <th role="columnheader"><span class="tor-sr">Actions</span></th>
        </tr>
      </thead>
      <tbody role="rowgroup">
        <template
          v-for="g in grouped"
          :key="g.base.key"
        >
          <tr
            :data-testid="`pt-row-${g.base.key}`"
            role="row"
          >
            <td
              class="keycell tor-cell-name"
              role="cell"
            >
              <span class="key tor-mono">{{ g.base.key }}</span>
              <span
                class="statusword"
                :class="g.base.status"
              >{{ g.base.status }}</span>
              <span
                v-if="g.base.hidden"
                class="statusword hidden-word"
                title="hidden from the filter and grouping pickers; the data stays queryable"
              >hidden</span>
            </td>
            <td
              class="tor-cell-fact"
              data-word="Type"
              role="cell"
            >
              <span
                class="type-badge"
                :data-testid="`pt-type-${g.base.key}`"
                :title="TYPE_BADGE[g.base.type]?.label ?? g.base.type"
              >
                <span class="glyph">{{ TYPE_BADGE[g.base.type]?.glyph ?? '?' }}</span>
                {{ TYPE_BADGE[g.base.type]?.label ?? g.base.type }}
              </span>
            </td>
            <td
              class="tor-cell-fact"
              data-word="Confidence"
              role="cell"
            >
              <!-- one wrapper: in the rows the fact line is a flex line, and the two parts stood side by side -->
              <span class="confidence-parts">
                <span
                  class="confidence"
                  :data-testid="`pt-confidence-${g.base.key}`"
                >{{ confidenceText(g.base) }}</span>
                <span
                  v-if="enumSuggestionText(g.base)"
                  class="enum-suggest"
                >{{ enumSuggestionText(g.base) }}</span>
              </span>
            </td>
            <td
              class="tor-cell-fact"
              data-word="Derived fields"
              role="cell"
            >
              <template v-if="g.groups.length">
                <!-- the shared chips' wrapper: the fields wrap under the first one, never under the word (no button: no band, no room) -->
                <span class="tor-cell-chips">
                  <span
                    v-for="gr in g.groups"
                    :key="gr.key"
                    class="derived"
                    :title="`derived ${TYPE_BADGE[gr.type]?.label ?? gr.type} field (${gr.status})`"
                  >
                    <span class="glyph">{{ TYPE_BADGE[gr.type]?.glyph ?? '?' }}</span>
                    {{ gr.key }}
                  </span>
                </span>
              </template>
              <span
                v-else-if="g.base.regex"
                class="dimword"
              >regex set, no groups seen yet</span>
            </td>
            <td
              class="acts tor-cell-verbs"
              role="cell"
            >
              <button
                v-if="editingKey !== g.base.key"
                class="tor-btn ghost small"
                type="button"
                :data-testid="`pt-edit-${g.base.key}`"
                @click="startEdit(g.base)"
              >
                <TorIcon
                  name="pencil"
                  :size="12"
                />
                {{ g.base.status === 'confirmed' ? 'Edit' : 'Confirm' }}
              </button>
              <!-- picker visibility only: hide = leave the filter/grouping
                   pickers + the suggest feed; the data stays queryable -->
              <button
                class="tor-btn ghost small"
                type="button"
                :class="{ danger: !g.base.hidden }"
                :disabled="hideBusy.has(g.base.key)"
                :data-testid="`pk-${g.base.key}-hide`"
                :title="g.base.hidden ? 'Show in the filter and grouping pickers' : 'Hide from the filter and grouping pickers (the data stays queryable)'"
                @click="toggleKeyHidden(g.base)"
              >
                <TorIcon
                  :name="g.base.hidden ? 'eye' : 'eye-off'"
                  :size="12"
                />
                {{ g.base.hidden ? 'Show' : 'Hide' }}
              </button>
            </td>
          </tr>
          <!-- the override editor (inline row, never a modal) -->
          <tr
            v-if="editingKey === g.base.key"
            class="editrow"
            role="row"
          >
            <td
              colspan="5"
              role="cell"
            >
              <div
                class="editor"
                data-testid="pt-editor"
              >
                <label class="col">
                  <span class="lbl">Type</span>
                  <NSelect
                    v-model:value="editType"
                    class="type-select"
                    :options="TYPE_OPTIONS"
                    data-testid="pt-editor-type"
                  />
                </label>
                <label class="col check tor-hit">
                  <input
                    v-model="editRegexOn"
                    type="checkbox"
                    class="tor-ring-inset"
                    data-testid="pt-editor-regex-on"
                  >
                  derive fields by regex
                </label>
                <label class="col grow">
                  <span class="lbl">Regex (named groups)</span>
                  <input
                    v-if="editRegexOn"
                    v-model="editRegex"
                    type="text"
                    class="tor-mono tor-ring-inset"
                    data-testid="pt-editor-regex"
                    spellcheck="false"
                  >
                </label>
                <button
                  v-if="editRegexOn && editType === 'semver' && editRegex !== SEMVER_PRESET"
                  class="tor-btn ghost small"
                  type="button"
                  data-testid="pt-editor-semver"
                  title="the semver preset: major.minor.patch as int derived fields"
                  @click="editRegex = SEMVER_PRESET"
                >
                  Use semver preset
                </button>
                <!-- the two verbs wrap as one (openspec fix-touch-rest, R11) -->
                <span class="editor-verbs">
                  <button
                    type="button"
                    class="tor-btn primary small"
                    :disabled="editBusy"
                    data-testid="pt-editor-save"
                    @click="commitEdit"
                  >
                    Save type
                  </button>
                  <button
                    type="button"
                    class="tor-btn ghost small"
                    data-testid="pt-editor-cancel"
                    @click="cancelEdit"
                  >
                    Cancel
                  </button>
                </span>
                <p
                  v-if="editRegexOn && editGroups.length"
                  class="groups-hint"
                >
                  derives <span
                    v-for="n in editGroups"
                    :key="n"
                    class="derived"
                  >{{ editingKey }}.{{ n }}</span>
                  (types refine from real values)
                </p>
                <p
                  v-if="editRegexOn && editType === 'semver' && !editRegex"
                  class="groups-hint"
                >
                  semver without a regex defaults to the preset server-side
                </p>
                <p
                  v-if="editError"
                  class="edit-error"
                  role="alert"
                  data-testid="pt-editor-error"
                >
                  {{ editError }}
                </p>
              </div>
            </td>
          </tr>
        </template>
      </tbody>
    </table>

    <!-- label value types (the same system on labels) -->
    <h3 class="subhead">
      Label value types
    </h3>
    <p class="hint">
      Label kinds share the same type enum; the confirmed type drives
      typed label filters.
    </p>
    <p
      v-if="loadingKinds && !kinds.length"
      class="state"
      aria-busy="true"
    >
      Loading label kinds…
    </p>
    <p
      v-else-if="kindsError"
      class="state bad"
      role="alert"
      data-testid="pt-labels-error"
    >
      {{ kindsError }}. Label kinds are served by this server today, so
      this is a real failure, not a missing route.
      <button
        class="tor-btn ghost small inline-retry"
        type="button"
        data-testid="pt-labels-retry"
        @click="loadKinds"
      >
        <TorIcon
          name="refresh"
          :size="12"
        />
        Retry
      </button>
    </p>
    <p
      v-else-if="!kinds.length"
      class="state"
    >
      No label kinds yet: they appear once results carry labels.
    </p>
    <table
      v-else
      class="tbl labeltypes"
      data-testid="pt-labels"
    >
      <thead>
        <tr>
          <th>Kind</th>
          <th>Value type</th>
        </tr>
      </thead>
      <tbody>
        <tr
          v-for="k in kinds"
          :key="k.kind"
          :class="{ busy: kindBusy.has(k.kind), dim: k.hidden }"
        >
          <td>
            <span class="key tor-mono">{{ k.kind }}</span>
            <span
              v-if="k.displayName"
              class="dimword"
            >{{ k.displayName }}</span>
            <span
              v-if="k.hidden"
              class="statusword hidden-word"
              title="hidden from the filter and grouping pickers; the data stays queryable"
            >hidden</span>
          </td>
          <td>
            <NSelect
              :value="k.type || 'text'"
              class="type-select"
              :options="TYPE_OPTIONS"
              :disabled="kindBusy.has(k.kind)"
              :data-testid="`pt-kind-type-${k.kind}`"
              size="small"
              @update:value="(t: string) => setKindType(k, t as PropertyValueType)"
            />
          </td>
          <td class="acts">
            <button
              class="tor-btn ghost small"
              type="button"
              :class="{ danger: !k.hidden }"
              :disabled="kindBusy.has(k.kind)"
              :data-testid="`lk-${k.kind}-hide`"
              :title="k.hidden ? 'Show in the filter and grouping pickers' : 'Hide from the filter and grouping pickers (the data stays queryable)'"
              @click="toggleKindHidden(k)"
            >
              <TorIcon
                :name="k.hidden ? 'eye' : 'eye-off'"
                :size="12"
              />
              {{ k.hidden ? 'Show' : 'Hide' }}
            </button>
          </td>
        </tr>
      </tbody>
    </table>
  </section>
</template>

<style scoped>
/* the card names the property keys' room (openspec
   fix-reader-visible-defects, R14): from 1024, under 664 px of it, base.css's
   third block draws their table as rows */
.types {
  container: tbl-room / inline-size;
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
}
.card-head {
  display: flex;
  align-items: flex-start;
  gap: var(--tor-space-3);
}
.card-head > div {
  flex: 1;
}
.head-actions {
  flex: none;
}
h3.subhead {
  margin: var(--tor-space-2) 0 0;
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
.state.bad {
  color: var(--color-intent-danger-text);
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
  vertical-align: top;
}
tr.busy {
  opacity: 0.6;
}
.keycell {
  min-width: 160px;
}
.key {
  font-size: var(--tor-text-xs);
}
.statusword {
  margin-left: 8px;
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  padding: 0 5px;
  line-height: 16px;
}
.statusword.confirmed {
  color: var(--color-nav-item-text-active);
  border-color: var(--color-accent-border);
}
.type-badge,
.derived {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 0 7px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-xs);
  line-height: 18px;
  color: var(--color-text-secondary);
  white-space: nowrap;
}
.type-badge .glyph,
.derived .glyph {
  font-family: var(--tor-font-mono, ui-monospace);
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
}
.derived {
  margin-right: 6px;
  font-size: var(--tor-text-2xs);
}
.confidence {
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
}
.enum-suggest {
  display: block;
  margin-top: 2px;
  font-size: var(--tor-text-2xs);
  color: var(--color-status-skipped-text);
}
.dimword {
  margin-left: 8px;
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
}
/* the label value types' kind cell: its words may break one from another
 * (a named, hidden kind's three words stood 186 px unbreakable, and the
 * table 425 px wide in a 390 phone); as atomic inlines they wrap only when
 * the line is too narrow, so nothing moves where they fit */
.labeltypes .dimword,
.labeltypes .statusword {
  display: inline-block;
}
.acts {
  text-align: right;
}
.editrow td {
  background: color-mix(in oklab, var(--color-bg-raised) 55%, var(--color-bg-primary));
}
/* THE EDITOR STANDS IN FROM ITS GROUND (openspec fix-touch-rest, R11): 8 px
 * on every side, in the table form (where the cell's own padding adds to it)
 * as in the rows */
.editor {
  display: flex;
  flex-wrap: wrap;
  gap: var(--tor-space-2) var(--tor-space-3);
  align-items: flex-end;
  padding: var(--tor-space-2);
}
.editor-verbs {
  display: flex;
  gap: var(--tor-space-3);
}
.editor .col {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.editor .grow {
  flex: 1;
  min-width: 260px;
}
.type-select {
  min-width: 128px;
}
.editor .check {
  flex-direction: row;
  align-items: center;
  gap: 6px;
  padding-bottom: 6px;
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
}
.lbl {
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
}
.editor select,
.editor input[type='text'] {
  padding: 4px 8px;
  font: inherit;
  font-size: var(--tor-text-sm);
  color: var(--color-text-primary);
  background: var(--color-bg-primary);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
}
.groups-hint {
  flex-basis: 100%;
  margin: 0;
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
}
.edit-error {
  flex-basis: 100%;
  margin: 0;
  font-size: var(--tor-text-xs);
  color: var(--color-intent-danger-text);
}
.state .inline-retry {
  margin-left: var(--tor-space-2);
  vertical-align: middle;
}

/* THE FLOORS' ROOM, under a coarse pointer (openspec
 * fix-touch-floors-settings, lot 2). This block stands AFTER the base rules
 * it overrides: the `.editor` rule's `gap` shorthand would win an equal
 * race. The type editor's lines stand 22 px apart, so no band reaches the
 * line above or under it (at 820 Cancel took 4 of the select's 25 points).
 * The label value types stay a table: their Hide verb's 44 px band gets its
 * own room in the row. Above 640 Confirm and Hide stand on ONE line, 4 px
 * apart, as the row's width allows, so two stacked verbs' bands never stand
 * one over the other (at 820 the property keys' narrow Actions column
 * wrapped them). Where the property keys are rows (at 640 and below, and
 * from 1024 in a card under 664 px) Confirm and Hide are a verbs line by the
 * shared row rule, which carries their room when they wrap (base.css); in
 * the rows from 1024 the 4 px margin adds to that line's 8 px gap (12
 * apart). Nothing moves under a fine pointer */
@media (pointer: coarse) {
  .editor {
    row-gap: 22px;
  }
  .labeltypes .acts .tor-btn {
    margin-block: 10px;
  }
}
@media (pointer: coarse) and (min-width: 641px) {
  .acts {
    white-space: nowrap;
  }
  .acts .tor-btn + .tor-btn {
    margin-left: 4px;
  }
}
/* the phone tier (the layout follows the width, any pointer): the label
 * value types' select takes its cell's width, 220 at most (openspec
 * fix-touch-floors-settings, R2: "a label value type's to its cell"), and
 * keeps the 128 px minimum of every tier: the open menu takes the select's
 * width, and under 128 it cuts "commit hash". So a long kind gives way first,
 * and the table fits at 320 and 390 */
@media (max-width: 640px) {
  .labeltypes .n-select.type-select {
    width: 100%;
    max-width: 220px;
  }
  .labeltypes .key {
    overflow-wrap: anywhere;
  }
}
</style>

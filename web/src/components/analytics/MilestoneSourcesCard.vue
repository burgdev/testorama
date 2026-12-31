<script setup lang="ts">
/**
 * MilestoneSourcesCard (openspec add-analytics-foundations §4 item 2):
 * the milestone SOURCE-RULES editor in settings — the requirement_
 * sources UI pattern applied to run properties: an ordered rule list
 * (global plane as the shared base, the project adds its own and hides
 * globals it does not use), the first-match-wins walk order, live
 * derivation preview, and the auto-create setting (auto | tracker_only
 * | off) riding the LIVE project-settings KV.
 *
 * Scope law (the ResolutionPolicyForm shape): scope="project" renders
 * the effective list (globals + own adds + hidden flags) and the
 * auto-create block; scope="global" manages the global base list alone
 * (hides and auto-create do not exist there).
 *
 * API note (flagged for the server lane): the source-plane service
 * methods (internal/query/milestones.go) are committed but their HTTP
 * routes are not mounted yet; until they land this section shows the
 * honest not-mounted state, while the AUTO-CREATE block below works
 * today (the project-settings KV is routed and is the same table the
 * server's GetMilestoneAutoCreate reads).
 *
 * At 640 and below the table is ROWS (openspec fix-touch-floors-settings,
 * R1, R2: 498 px wide in a 390 phone): `tor-tbl-rows` wears base.css's
 * shared rule; the walk order and the name open the first line, each other
 * column takes a line with its word. The roles are WRITTEN here (table,
 * rowgroup, row, columnheader, cell): a changed display can drop them, and
 * the head row is hidden from the eye alone. Each cell says which it is
 * (`tor-cell-name`, `tor-cell-fact` with its column's word in `data-word`,
 * `tor-cell-verb` or `tor-cell-verbs`): a rule that can be edited has
 * several verbs, on a last line of their own; a global rule seen from a
 * project keeps its one verb, Hide, at the name's right. From 1024 the
 * table follows its own room too (openspec fix-settings-small-defects, R4,
 * R6): in the project scope alone the card names the container `tbl-room`
 * (498 px wide in 470 at 1024), and base.css's third block draws the same
 * rows while the card has less than 664 px; the global table fits there.
 */
import { computed, onMounted, ref, watch } from 'vue'
import { NSelect } from 'naive-ui'
import { api } from '@/api/client'
import { useToastStore } from '@/stores/toast'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorDialog from '@/components/ui/TorDialog.vue'
import TorInlineForm from '@/components/ui/TorInlineForm.vue'
import {
  AUTO_CREATE_DEFAULT,
  AUTO_CREATE_KEY,
  AUTO_CREATE_OPTIONS,
  type AutoCreateValue,
  derivePreview,
  effectiveRuleOrder,
  groupsOf,
  MILESTONE_SOURCE_KINDS,
  type MilestoneSourceRow,
  normalizeAutoCreate,
  isPatternCompileError,
  ruleInputError,
  ruleSummary,
  templateTokenError,
  type RuleInput,
} from './milestoneSources'

const props = defineProps<{
  project: string
  scope: 'project' | 'global'
}>()

const toast = useToastStore()

const enc = encodeURIComponent

/** the wire roots per scope */
const listUrl = () => (props.scope === 'global' ? '/api/v1/config/milestone-sources' : `/api/v1/projects/${enc(props.project)}/milestones/sources`)
const rowUrl = (id: string) => `${listUrl()}/${enc(id)}`

// ── the rule list ────────────────────────────────────────────────────────────

const rows = ref<MilestoneSourceRow[]>([])
const loading = ref(false)
const loadError = ref('')
const notMounted = ref(false)

/** the effective walk order: global plane first, then project adds */
const ordered = computed(() => effectiveRuleOrder(rows.value))
const visible = computed(() => ordered.value.filter((r) => !r.hidden))
const hiddenGlobals = computed(() => ordered.value.filter((r) => r.hidden))

async function load() {
  if (props.scope === 'project' && !props.project) return
  loading.value = true
  loadError.value = ''
  notMounted.value = false
  try {
    const env = await api<{ data?: MilestoneSourceRow[] }>(listUrl())
    rows.value = Array.isArray(env.data) ? env.data : []
  } catch (err) {
    rows.value = []
    const e = err as { status?: number; message?: string }
    if (e?.status === 404) notMounted.value = true
    else loadError.value = e?.message ?? 'The source rules did not load'
  } finally {
    loading.value = false
  }
}

// ── the rule form (create + inline edit share it) ───────────────────────────

const KIND_OPTIONS = MILESTONE_SOURCE_KINDS.map((k) => ({ label: k, value: k }))

const showForm = ref(false)
const editingId = ref<string | null>(null)
const f = ref<RuleInput>({ name: '', propertyKey: 'milestone', keyPattern: '', nameTemplate: '', kind: 'milestone' })
const busy = ref(false)
const formError = ref('')
/** the live derivation preview's sample value */
const sample = ref('')

const formTitle = computed(() => (editingId.value ? 'Edit rule' : 'Add a rule'))

const formErrorLive = computed(() => ruleInputError(f.value))

const patternGroups = computed(() => (f.value.keyPattern.trim() ? groupsOf(f.value.keyPattern) : []))

/** the live derivation preview over the sample value. Independent of
 *  the form's OTHER validity (a missing name must not blank the
 *  pattern preview): only a PATTERN compile error suppresses the
 *  line, and a pattern the browser cannot preview honestly reports
 *  'unavailable' (the server checks it on save) instead of guessing. */
const preview = computed(() => {
  const v = sample.value.trim()
  if (!v) return null
  return derivePreview(f.value, v)
})

function openCreate() {
  editingId.value = null
  f.value = { name: '', propertyKey: 'milestone', keyPattern: '', nameTemplate: '', kind: 'milestone' }
  sample.value = ''
  formError.value = ''
  showForm.value = true
}

function openEdit(r: MilestoneSourceRow) {
  editingId.value = r.id
  f.value = { name: r.name, propertyKey: r.propertyKey, keyPattern: r.keyPattern, nameTemplate: r.nameTemplate, kind: r.kind || 'milestone' }
  sample.value = ''
  formError.value = ''
  showForm.value = true
}

function closeForm() {
  showForm.value = false
  editingId.value = null
  formError.value = ''
}

async function save() {
  if (busy.value) return
  if (formErrorLive.value) {
    formError.value = formErrorLive.value
    return
  }
  busy.value = true
  formError.value = ''
  const body = {
    name: f.value.name.trim(),
    propertyKey: f.value.propertyKey.trim(),
    keyPattern: f.value.keyPattern.trim(),
    nameTemplate: f.value.nameTemplate.trim(),
    kind: f.value.kind,
  }
  try {
    if (editingId.value) {
      await api(rowUrl(editingId.value), { method: 'PATCH', body })
      toast.success(`"${body.name}" saved`)
    } else {
      await api(listUrl(), { method: 'POST', body })
      toast.success(`"${body.name}" added`)
    }
    closeForm()
    await load()
  } catch (err) {
    const e = err as { message?: string; guidance?: string }
    formError.value = e?.guidance ? `${e.message} ${e.guidance}` : (e?.message ?? 'Not saved')
  } finally {
    busy.value = false
  }
}

// ── row actions ─────────────────────────────────────────────────────────────

async function toggleEnabled(r: MilestoneSourceRow) {
  try {
    await api(rowUrl(r.id), { method: 'PATCH', body: { enabled: !r.enabled } })
    await load()
  } catch (err) {
    toast.error(`Not saved: ${(err as Error).message}`)
  }
}

/** THE DELETE ASK (S5, §7.8 rung 4 — a global consequence: every
 *  project deriving from a global rule changes): TorDialog, never the
 *  native confirm. The armed row rides `deleteAsk`; the dialog's copy
 *  names the rule and what survives (assignments stay). */
const deleteAsk = ref<MilestoneSourceRow | null>(null)

async function remove(r: MilestoneSourceRow) {
  try {
    await api(rowUrl(r.id), { method: 'DELETE' })
    toast.success(`"${r.name}" deleted`)
    deleteAsk.value = null
    await load()
  } catch (err) {
    toast.error(`Not deleted: ${(err as Error).message}`)
  }
}

/** hide/unhide a GLOBAL rule for this project (project scope only) */
async function toggleHidden(r: MilestoneSourceRow) {
  const action = r.hidden ? 'unhide' : 'hide'
  try {
    await api(`${rowUrl(r.id)}/${action}`, { method: 'POST' })
    await load()
    toast.success(r.hidden ? `"${r.name}" unhidden` : `"${r.name}" hidden`)
  } catch (err) {
    toast.error(`Not saved: ${(err as Error).message}`)
  }
}

/** swap this project rule with its neighbor in the walk order (two
 *  position PATCHes; the reload shows the server's truth) */
async function move(r: MilestoneSourceRow, dir: -1 | 1) {
  const mine = visible.value.filter((x) => x.origin === 'project')
  const idx = mine.findIndex((x) => x.id === r.id)
  const other = mine[idx + dir]
  if (idx < 0 || !other) return
  try {
    await api(rowUrl(r.id), { method: 'PATCH', body: { position: other.position } })
    await api(rowUrl(other.id), { method: 'PATCH', body: { position: r.position } })
    await load()
  } catch (err) {
    toast.error(`Not moved: ${(err as Error).message}`)
  }
}

// ── the auto-create setting (the LIVE project-settings KV) ─────────────────

const autoValue = ref<AutoCreateValue>(AUTO_CREATE_DEFAULT)
/** '' = the stored row is absent OR unrecognized (the default is in
 *  effect without having been chosen; the server degrades the same
 *  way, so the mark never claims an override that is not there) */
const autoStored = ref(false)
/** the raw stored value when it is not a recognized choice: shown, not
 *  hidden, so an operator can see why the setting reads as the default */
const autoUnknown = ref('')
const autoLoading = ref(false)
const autoError = ref('')
const autoBusy = ref(false)

async function loadAuto() {
  if (props.scope !== 'project' || !props.project) return
  autoLoading.value = true
  autoError.value = ''
  try {
    const env = await api<{ data?: Array<{ key: string; value?: unknown }> }>(`/api/v1/projects/${enc(props.project)}/settings`)
    const row = (env.data ?? []).find((e) => e.key === AUTO_CREATE_KEY)
    // the KV value arrives as decoded JSON: narrow before the enum decode
    const raw = typeof row?.value === 'string' ? row.value : undefined
    autoStored.value = AUTO_CREATE_OPTIONS.some((o) => o.value === raw)
    autoUnknown.value = row && !autoStored.value ? String(row.value ?? '') : ''
    autoValue.value = normalizeAutoCreate(raw)
  } catch (err) {
    autoError.value = (err as Error).message
  } finally {
    autoLoading.value = false
  }
}

async function setAuto(v: AutoCreateValue) {
  if (autoBusy.value) return
  // writing the value already in effect is only meaningful while it is
  // NOT stored: that pins the default as this project's explicit choice
  if (v === autoValue.value && autoStored.value) return
  const before = autoValue.value
  autoValue.value = v // optimistic; the reload below confirms
  autoBusy.value = true
  try {
    await api(`/api/v1/projects/${enc(props.project)}/settings`, {
      method: 'PUT',
      body: { values: { [AUTO_CREATE_KEY]: v } },
    })
    autoStored.value = true
    autoUnknown.value = ''
    toast.success(`Auto-create: ${AUTO_CREATE_OPTIONS.find((o) => o.value === v)?.label ?? v}`)
  } catch (err) {
    autoValue.value = before
    toast.error(`Not saved: ${(err as Error).message}`)
  } finally {
    autoBusy.value = false
  }
}

onMounted(() => {
  void load()
  void loadAuto()
})
watch(
  () => [props.project, props.scope],
  () => {
    void load()
    void loadAuto()
  },
)

/** template tokens hint under the name-template field */
const templateHint = computed(() => {
  const t = f.value.nameTemplate.trim()
  const err = t ? templateTokenError(t) : ''
  if (err) return err
  const n = patternGroups.value.length
  const tokens = ['{g0} = whole match', n > 0 ? '{g1..} = groups' : '']
  return `Tokens: ${tokens.filter(Boolean).join(' · ')}; empty = group 1 when the pattern has groups, else the whole value`
})
</script>

<template>
  <section
    class="card"
    :class="{ 'follows-room': scope === 'project' }"
    aria-labelledby="ms-h"
    data-testid="ms-card"
  >
    <header class="head">
      <div>
        <h2 id="ms-h">
          Milestone sources
        </h2>
        <p class="hint">
          Where milestone names come from: run properties matched by ordered
          rules, first match wins. {{ scope === 'global' ? 'These rules are the base list every project inherits unless it hides them.' : 'Global rules are the shared base; this project adds its own and hides globals it does not use. Unassigned runs stay unassigned: dev runs never need a milestone.' }}
          Out of the box one rule derives milestones from the
          <code class="tor-mono">milestone</code> property (whole value); an
          explicit rule list replaces it.
        </p>
      </div>
      <button
        v-if="!notMounted"
        class="primary tor-hit"
        type="button"
        data-testid="ms-add"
        @click="showForm ? closeForm() : openCreate()"
      >
        <TorIcon
          name="plus"
          :size="14"
        />
        {{ showForm && !editingId ? 'Close' : 'Add rule' }}
      </button>
    </header>

    <!-- the rule form (create + inline edit, never a modal; I3, audit
         cluster 2: the ONE inline-form primitive owns the well) -->
    <TorInlineForm
      v-if="showForm"
      :title="formTitle"
      data-testid="ms-form"
    >
      <label class="tor-iff-field">
        <span>Name <em>(required)</em></span>
        <input
          v-model="f.name"
          class="tor-iff-in tor-ring-inset"
          type="text"
          maxlength="128"
          placeholder="Milestone, sprint, release train…"
          data-testid="ms-name"
        >
      </label>
      <label class="tor-iff-field">
        <span>Property key</span>
        <input
          v-model="f.propertyKey"
          class="tor-iff-in tor-mono tor-ring-inset"
          type="text"
          placeholder="milestone"
          data-testid="ms-key"
        >
      </label>
      <label class="tor-iff-field">
        <span>Key pattern <em>(regex, empty = whole value)</em></span>
        <input
          v-model="f.keyPattern"
          class="tor-iff-in tor-mono tor-ring-inset"
          type="text"
          placeholder="v(?P<ver>\d+\.\d+\.\d+)"
          spellcheck="false"
          data-testid="ms-pattern"
        >
      </label>
      <label class="tor-iff-field">
        <span>Name template</span>
        <input
          v-model="f.nameTemplate"
          class="tor-iff-in tor-mono tor-ring-inset"
          type="text"
          placeholder="release-{g1}"
          spellcheck="false"
          data-testid="ms-template"
        >
      </label>
      <label class="tor-iff-field">
        <span>Kind</span>
        <NSelect
          v-model:value="f.kind"
          class="kind-select"
          :options="KIND_OPTIONS"
          data-testid="ms-kind"
        />
      </label>
      <template #actions>
        <button
          class="primary tor-hit"
          type="button"
          :disabled="busy || !!formErrorLive"
          data-testid="ms-save"
          @click="save"
        >
          {{ busy ? 'Saving…' : editingId ? 'Save rule' : 'Add rule' }}
        </button>
        <button
          class="ghost tor-hit"
          type="button"
          data-testid="ms-cancel"
          @click="closeForm"
        >
          Cancel
        </button>
      </template>
      <p
        v-if="patternGroups.length"
        class="fhint"
        data-testid="ms-groups"
      >
        named groups: <span
          v-for="g in patternGroups"
          :key="g"
          class="grp"
        >{{ g }}</span>
      </p>
      <p
        class="fhint"
        data-testid="ms-template-hint"
      >
        {{ templateHint }}
      </p>
      <p
        v-if="formErrorLive"
        class="ferr"
        role="alert"
        data-testid="ms-form-error"
      >
        {{ formErrorLive }}
      </p>
      <!-- the live derivation preview: try a real property value -->
      <label class="tor-iff-field try">
        <span>Try a value</span>
        <input
          v-model="sample"
          class="tor-iff-in tor-mono tor-ring-inset"
          type="text"
          placeholder="v1.4.0-rc.2"
          data-testid="ms-sample"
        >
      </label>
      <p
        v-if="sample.trim()"
        class="fhint"
        data-testid="ms-preview"
      >
        <template v-if="preview && preview.name">
          derives milestone <span class="derived-name">{{ preview.name }}</span>
        </template>
        <!-- only a PATTERN compile error hides the line (the form error
             already says it); any other form error leaves it visible -->
        <template v-else-if="!isPatternCompileError(formErrorLive)">
          <template v-if="preview?.reason === 'unavailable'">
            Preview unavailable for this pattern; the server checks it on save.
          </template>
          <template v-else>
            {{
              preview?.reason === 'empty-name'
                ? 'the rule yields an empty name: it does not match'
                : preview?.reason === 'invalid-name'
                  ? 'the derived name is not a valid milestone name (over 256 bytes or a control character): the rule does not match'
                  : 'no match: this value derives nothing'
            }}
          </template>
        </template>
      </p>
      <p
        v-if="formError"
        class="ferr"
        role="alert"
        data-testid="ms-save-error"
      >
        {{ formError }}
      </p>
    </TorInlineForm>

    <p
      v-if="loading && !rows.length"
      class="state"
      aria-busy="true"
    >
      Loading source rules…
    </p>
    <!-- not-mounted degradation: operator copy only (no process
         jargon); the routing gap itself is tracked for the server lane
         in a comment, here it is: the source-plane service methods
         exist in internal/query/milestones.go, their HTTP routes are
         not mounted yet, so this section stays honestly empty until
         they land -->
    <p
      v-else-if="notMounted"
      class="state"
      data-testid="ms-unavailable"
    >
      This server does not expose milestone source rules yet; the rules
      list stays empty until it does.<template v-if="scope === 'project'">
        The auto-create setting below works today.
      </template>
    </p>
    <p
      v-else-if="loadError"
      class="state bad"
      role="alert"
      data-testid="ms-error"
    >
      {{ loadError }}
      <button
        class="ghost small inline-retry tor-hit"
        type="button"
        data-testid="ms-retry"
        @click="load"
      >
        <TorIcon
          name="refresh"
          :size="12"
        />
        Retry
      </button>
    </p>
    <p
      v-else-if="!visible.length"
      class="state"
    >
      No source rules: milestones come only from manual assignment (the
      run detail's combobox). Add a rule to derive them from run
      properties.
    </p>

    <table
      v-else
      class="tbl tor-tbl-rows"
      role="table"
      data-testid="ms-table"
    >
      <thead role="rowgroup">
        <tr role="row">
          <th role="columnheader">
            <span class="tor-sr">Walk order</span>
          </th>
          <th role="columnheader">Name</th>
          <th role="columnheader">Rule</th>
          <th role="columnheader">Kind</th>
          <th
            v-if="scope === 'project'"
            role="columnheader"
          >
            Origin
          </th>
          <th role="columnheader">Enabled</th>
          <th role="columnheader"><span class="tor-sr">Actions</span></th>
        </tr>
      </thead>
      <tbody role="rowgroup">
        <tr
          v-for="(r, i) in visible"
          :key="r.id"
          :class="{ disabled: !r.enabled, 'tor-row-off': !r.enabled }"
          :data-testid="`ms-row-${r.id}`"
          role="row"
        >
          <td
            class="ord tor-nums"
            role="cell"
          >
            {{ i + 1 }}
          </td>
          <td
            class="name tor-cell-name"
            role="cell"
          >
            {{ r.name }}
          </td>
          <td
            class="tor-mono meta tor-cell-fact"
            data-word="Rule"
            role="cell"
          >
            {{ ruleSummary(r) }}
          </td>
          <td
            class="meta tor-cell-fact"
            data-word="Kind"
            role="cell"
          >
            {{ r.kind }}
          </td>
          <td
            v-if="scope === 'project'"
            class="tor-cell-fact"
            data-word="Origin"
            role="cell"
          >
            <span
              class="origin-chip"
              :class="r.origin"
            >{{ r.origin }}</span>
          </td>
          <td
            class="tor-cell-fact"
            data-word="Enabled"
            role="cell"
          >
            <button
              class="ghost small tor-hit"
              type="button"
              :data-testid="`ms-toggle-${r.id}`"
              @click="toggleEnabled(r)"
            >
              {{ r.enabled ? 'On' : 'Off' }}
            </button>
          </td>
          <td
            class="acts"
            :class="scope === 'global' || r.origin === 'project' ? 'tor-cell-verbs' : 'tor-cell-verb'"
            role="cell"
          >
            <template v-if="scope === 'global' || r.origin === 'project'">
              <button
                class="ghost small tor-hit"
                type="button"
                :data-testid="`ms-edit-${r.id}`"
                @click="openEdit(r)"
              >
                <TorIcon
                  name="pencil"
                  :size="12"
                />
                Edit
              </button>
              <button
                class="ghost small tor-hit"
                type="button"
                :data-testid="`ms-delete-${r.id}`"
                @click="deleteAsk = r"
              >
                <TorIcon
                  name="trash"
                  :size="12"
                />
                Delete
              </button>
            </template>
            <template v-if="scope === 'project'">
              <button
                v-if="r.origin === 'project'"
                class="ghost small move tor-hit"
                type="button"
                :disabled="i === 0"
                :data-testid="`ms-up-${r.id}`"
                title="move earlier in the walk order"
                @click="move(r, -1)"
              >
                <TorIcon
                  name="chevron-up"
                  :size="12"
                />
              </button>
              <button
                v-if="r.origin === 'project'"
                class="ghost small move tor-hit"
                type="button"
                :disabled="i === visible.length - 1"
                :data-testid="`ms-down-${r.id}`"
                title="move later in the walk order"
                @click="move(r, 1)"
              >
                <TorIcon
                  name="chevron-down"
                  :size="12"
                />
              </button>
              <button
                v-if="r.origin === 'global'"
                class="ghost small tor-hit"
                type="button"
                :data-testid="`ms-hide-${r.id}`"
                title="hide this global rule for this project"
                @click="toggleHidden(r)"
              >
                Hide
              </button>
            </template>
          </td>
        </tr>
      </tbody>
    </table>

    <!-- hidden globals (unhide affordances) -->
    <div
      v-if="scope === 'project' && hiddenGlobals.length"
      class="hidden-section"
      data-testid="ms-hidden"
    >
      <p class="hidden-hint">
        Hidden global rules:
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

    <!-- the auto-create setting (project plane only; LIVE via the KV,
         so it renders in the not-mounted state too: the copy above
         says it works today and it must) -->
    <template v-if="scope === 'project'">
      <h3 class="subhead">
        Auto-create
      </h3>
      <p class="hint">
        Whether source rules may create milestones when a testrun carries a
        name no milestone has yet.<template v-if="autoUnknown && !autoLoading && !autoError">
          The stored value "{{ autoUnknown }}" is not a recognized choice; the
          default (auto) applies until you pick one.
        </template><template v-else-if="!autoStored && !autoLoading && !autoError">
          The default (auto) is in effect; no stored override.
        </template><button
          v-if="!autoStored && !autoLoading && !autoError"
          class="ghost small pin-auto tor-hit"
          type="button"
          :disabled="autoBusy"
          data-testid="ms-auto-pin"
          @click="setAuto(AUTO_CREATE_DEFAULT)"
        >
          Pin auto explicitly
        </button>
      </p>
      <p
        v-if="autoLoading"
        class="state"
        aria-busy="true"
      >
        Loading the setting…
      </p>
      <p
        v-else-if="autoError"
        class="state bad"
        role="alert"
        data-testid="ms-auto-error"
      >
        {{ autoError }}
        <button
          class="ghost small inline-retry tor-hit"
          type="button"
          data-testid="ms-auto-retry"
          @click="loadAuto"
        >
          <TorIcon
            name="refresh"
            :size="12"
          />
          Retry
        </button>
      </p>
      <fieldset
        v-else
        class="auto"
        data-testid="ms-auto"
      >
        <legend class="tor-sr">
          Auto-create setting
        </legend>
        <label
          v-for="o in AUTO_CREATE_OPTIONS"
          :key="o.value"
          class="auto-row tor-hit"
          :class="{ on: autoValue === o.value }"
        >
          <input
            type="radio"
            name="milestone-auto-create"
            :value="o.value"
            :checked="autoValue === o.value"
            :disabled="autoBusy"
            :data-testid="`ms-auto-${o.value}`"
            @change="setAuto(o.value)"
          >
          <span class="auto-main">
            <span class="auto-label">{{ o.label }}<template v-if="o.value === AUTO_CREATE_DEFAULT && !autoStored">
              (default)
            </template></span>
            <span class="auto-hint">{{ o.hint }}</span>
          </span>
        </label>
      </fieldset>
    </template>

    <!-- the delete ask (§7.8 rung 4): TorDialog — transient by type,
         consequence-first copy, Cancel keeps everything -->
    <TorDialog
      transient
      :open="!!deleteAsk"
      :title="deleteAsk ? `Delete '${deleteAsk.name}'?` : ''"
      data-testid="ms-delete-ask"
      @update:open="(v: boolean) => !v && (deleteAsk = null)"
    >
      <p class="ms-ask-copy">
        {{
          deleteAsk?.origin === 'global'
            ? 'Every project deriving from this global rule changes. Existing testrun assignments stay; only future derivation changes.'
            : 'Existing testrun assignments stay; only future derivation changes.'
        }}
      </p>
      <template #footer>
        <button
          type="button"
          class="ghost small tor-hit"
          data-testid="ms-delete-cancel"
          @click="deleteAsk = null"
        >
          Cancel
        </button>
        <button
          type="button"
          class="primary small tor-hit"
          data-testid="ms-delete-confirm"
          @click="deleteAsk && remove(deleteAsk)"
        >
          Delete
        </button>
      </template>
    </TorDialog>
  </section>
</template>

<script lang="ts">
export default { name: 'MilestoneSourcesCard' }
</script>

<style scoped>
.card {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
  padding: var(--tor-space-4) var(--tor-space-5);
}
/* the card is the table's ROOM in the project scope alone (openspec
   fix-settings-small-defects, R4, R6): it names the container `tbl-room`,
   and from 1024, while it has less than 664 px, base.css's third block
   draws the table as rows (470 at 1024, where the rail comes back and a
   rule stood 503 tall). The global table has one column and two verbs
   fewer and fits there, so it names no container */
.follows-room {
  container: tbl-room / inline-size;
}
.head {
  display: flex;
  align-items: flex-start;
  gap: var(--tor-space-3);
}
.head > div {
  flex: 1;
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
.state.bad {
  color: var(--color-status-failed-text);
}

/* the form's well/labels/fills live on TorInlineForm (I3, audit
 * cluster 2) — the duplicated .form/.form-title/.f/.in blocks and
 * the opacity hint are gone; the preview rows below are this card's
 * own additions on the well */
.kind-select {
  min-width: 120px;
}
/* I3's hint grammar: secondary 400 on the well (R0-a + R0-b — muted
 * was the old control-fill well's tier; the raised surface takes
 * the secondary token step, never opacity) */
.fhint {
  grid-column: 1 / -1;
  margin: 0;
  font-size: var(--tor-text-2xs);
  color: var(--color-text-secondary);
  font-weight: 400;
}
.fhint .grp {
  padding: 0 6px;
  margin-left: 4px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  font-family: var(--tor-font-mono, ui-monospace);
}
.ferr {
  grid-column: 1 / -1;
  margin: 0;
  font-size: var(--tor-text-xs);
  color: var(--color-status-failed-text);
}
.try {
  grid-column: 1 / -1;
  max-width: 340px;
}
.derived-name {
  padding: 0 6px;
  border: 1px solid var(--color-accent-border);
  border-radius: var(--tor-radius-control);
  background: var(--color-accent-bg-subtle);
  font-family: var(--tor-font-mono, ui-monospace);
  color: var(--color-intent-primary-text);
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
/* a rule that is off is quiet by its ink, never by opacity (openspec
 * fix-settings-small-defects, R1): the row wears base.css's `tor-row-off`
 * and its words take the muted ink, its order number by its own `.ord`
 * rule; "Off", Edit, Delete and the arrows stay as live as in any other
 * row */
.ord {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  width: 24px;
}
.name {
  font-weight: 500;
}
.meta {
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
  overflow-wrap: anywhere;
}
.origin-chip {
  padding: 0 7px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-2xs);
  line-height: 16px;
  color: var(--color-text-muted);
  text-transform: uppercase;
}
.origin-chip.project {
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
}
.acts {
  text-align: right;
  white-space: nowrap;
}

.hidden-section {
  padding-top: var(--tor-space-2);
  border-top: 1px dashed var(--color-border-subtle);
}
.hidden-hint {
  margin: 0 0 6px;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.hidden-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  margin: 0 6px 4px 0;
  padding: 2px 8px;
  border: 1px dashed var(--color-border-default);
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
}
.unhide {
  border: none;
  background: none;
  color: var(--color-link-text);
  font-size: var(--tor-text-2xs);
  cursor: pointer;
  padding: 0;
}
.unhide:hover {
  text-decoration: underline;
}

/* the floor under a finger (openspec fix-touch-floors-settings, R3): W,
   a move arrow stands 44 wide by its box beside its verbs, its height kept;
   G, the hidden chip's 12 px of room above and under it, so the unhide
   verb's band takes no neighbour's tap. The bands are `tor-hit`'s. A fine
   pointer keeps the boxes */
@media (pointer: coarse) {
  .move {
    min-width: 44px;
    justify-content: center;
  }
  .hidden-chip {
    margin-block: 12px;
  }
}

.subhead {
  margin: var(--tor-space-2) 0 0;
  padding-top: var(--tor-space-3);
  border-top: 1px solid var(--color-border-subtle);
  font-size: var(--tor-text-base);
  font-weight: 600;
}
.auto {
  margin: 0;
  padding: 0;
  border: 0;
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-1);
}
.auto-row {
  display: flex;
  align-items: flex-start;
  gap: var(--tor-space-2);
  padding: var(--tor-space-2) var(--tor-space-3);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  cursor: pointer;
}
.auto-row:hover {
  background: var(--color-control-bg-hover);
}
.auto-row.on {
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
}
.auto-row input {
  margin-top: 3px;
  accent-color: var(--color-intent-primary-bg);
}
.auto-main {
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.auto-label {
  font-size: var(--tor-text-sm);
  font-weight: 500;
  color: var(--color-text-primary);
}
.auto-hint {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  max-width: 72ch;
}
/* fix-l21-muted-words-on-class-fills: the chosen row's quiet word (the
 * hint) reads the SECONDARY text tier on the row's fill, at rest and on
 * hover: the muted-on-fill law (L21) applied at a site its landed scanner
 * cannot see (the row's fill arrives through a :class binding, beyond its
 * template arm). On the accent fill over the card's primary surface the
 * muted tier reads 6.24:1 in the dark theme and 4.98:1 in the light; the
 * secondary tier reads 7.75:1 dark and 6.69:1 light. On the hovered row's
 * fill over the same surface the muted tier reads 4.52:1 in both themes, the
 * secondary 5.62:1 dark and 6.07:1 light (the contrast gate's measures). The
 * higher specificity wins whatever the order */
.auto-row:hover .auto-hint,
.auto-row.on .auto-hint {
  color: var(--color-text-secondary);
}
.pin-auto {
  margin-left: var(--tor-space-2);
  vertical-align: middle;
}

.primary,
.ghost {
  height: 28px;
  padding: 0 12px;
  border-radius: var(--tor-radius-control);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.primary {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  border: 1px solid var(--color-intent-primary-bg);
  background: var(--color-intent-primary-bg);
  color: var(--color-intent-primary-on-bg);
  font-weight: 500;
}
.primary:hover:not(:disabled) {
  background: var(--color-intent-primary-bg-hover);
}
.primary:disabled {
  opacity: 0.55;
  cursor: default;
}
.ghost {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  border: 1px solid var(--color-border-default);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
}
.ghost:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.ghost.small {
  height: 24px;
  padding: 0 10px;
  font-size: var(--tor-text-xs);
}
.ghost:disabled {
  opacity: 0.45;
  cursor: default;
}
.state .inline-retry {
  margin-left: var(--tor-space-2);
  vertical-align: middle;
}
</style>

<script setup lang="ts">
/**
 * ReportDefaultsForm: the project's report view settings (M1 Project
 * tab) — the ONE-SOURCE surface for grouping (ux-overhaul P1-8):
 *
 *   Grouping tabs   grouping_options (project settings KV,
 *                   add-grouping-settings): the ordered tab list every
 *                   report/tree surface renders — default Suites only
 *                   (the user's thrice-given law). Ordered chips: toggle
 *                   a tab on (appends last), reorder with the arrows.
 *   Default group by   the tab a report OPENS with (report_settings
 *                   table) — constrained to the active tabs above, fed
 *                   by the server's own group-by options
 *                   (GET /results/group-by), never a hand-list.
 *
 * AUTOSAVE (add-ui-page-anatomy task 4.F, design 10: the owner's
 * "Autosave"): standing settings, so every change persists at once with
 * no pending state (no "Save tabs", no "Save hierarchies", no success
 * toast). The Manual switch is itself a change that persists on the
 * switch (the tabs it opens then write each of their own changes); a
 * tab add, remove or move writes; Inherit is the DELETE. A hierarchy's
 * name commits on its change (blur or Enter), a level on its field's
 * blur, an icon pick on its change; the client's shape law gates the
 * write: an incomplete hierarchy (a name missing, a level empty, a
 * level repeated) is never written, its error at its field, the last
 * saved value standing, and the write lands on the commit that
 * completes it. A refused write shows its error at the row and the
 * fields keep the user's text.
 *
 * ONE WRITE for the two keys (`writeGrouping`), composed when it RUNS
 * (the sonnet code review of round 1, items 2 and 3): the queue keeps
 * the last held write, so a hierarchies write held behind one in flight
 * and replaced by a later tab act still carries the hierarchies; and
 * the shape law is re-checked when the write runs, so an incomplete
 * hierarchy committed meanwhile is never written.
 *
 * THE COARSE FLOOR (openspec fix-touch-floors-settings, lot 3): under a
 * finger a tab's chip takes the 44 box (R4's X: it holds a line with
 * controls), its move and remove verbs and a level's remove stand 44 wide
 * with their height kept (W), so does a hierarchy's delete verb, and the
 * add verbs wear the house's band
 * (`tor-hit`); each column of lines stands exactly as far apart as the bands
 * it holds reach (a verb facing a verb 20; a verb facing an input its own
 * reach), so no band reaches a neighbour's paint (R3). A mouse draws the
 * base's boxes at every width.
 */
import { computed, onMounted, ref, watch } from 'vue'
import { NAutoComplete, NSelect } from 'naive-ui'
import { api } from '@/api/client'
import { failText } from '@/lib/errorText'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorPaneHeader from '@/components/ui/TorPaneHeader.vue'
import { useToastStore } from '@/stores/toast'
import { useWriteQueue } from './autosave'
import InheritableSetting from './InheritableSetting.vue'
import type { InheritLayer, InheritMode } from './inheritable'
import type { ReportSettings } from '@/api/types'

/** GET /results/group-by rows: {key, label, source} */
interface GroupByOption {
  key: string
  label?: string
  source?: string
}

const props = defineProps<{ project: string }>()

const toast = useToastStore()
const current = ref('')
const options = ref<{ label: string; value: string }[]>([])
const loading = ref(true)
const loadedGroupBy = ref('')
/** the refused writes' errors, each at its row (the fields keep the user's text) */
const groupByError = ref('')
const tabsError = ref('')
const customsError = ref('')
/** one write at a time per setting: the three settings never race each other's read */
const queue = useWriteQueue()

/** the grouping_options tab vocabulary — the setting's accepted values
 *  (validated server-side; the honest 400 lists the same set). FILES is
 *  deliberately absent (add-report-refinements item 9 dropped it);
 *  FLAT is deliberately absent (the web's always-offered list mode,
 *  never a setting entry). Labels here render in the editor; the
 *  SERVER list (/results/groupings) is what the report renders. */
const TABS: { token: string; label: string }[] = [
  { token: 'suites', label: 'Suites' },
  { token: 'behaviors', label: 'Behaviors' },
  { token: 'packages', label: 'Packages' },
]
/** a tab chip's label: the builtin vocabulary, or the custom hierarchy's
 *  NAME (custom:<id> tokens — report-v3) */
const tabLabel = (token: string) => {
  if (token.startsWith('custom:')) {
    const id = token.slice('custom:'.length)
    return customs.value.find((c) => c.id === id)?.name || id
  }
  return TABS.find((t) => t.token === token)?.label ?? token
}

/** the editor's working copy (ordered tokens); loadedTabs is what the
 *  server had when the form loaded — save() compares against it */
const tabs = ref<string[]>(['suites'])
const loadedTabs = ref<string[]>(['suites'])
/** does a grouping_options row exist at this project? (no row = the
 *  built-in Suites-only default answers — the inherit mode) */
const hasStoredTabs = ref(false)
/** the Manual intent while nothing is stored: the switch WRITES at once,
 *  so this outlives only a refused write (the editor stays open on its
 *  error; it is never an unsaved draft) */
const manualIntent = ref(false)

const groupingMode = computed<InheritMode>(() =>
  manualIntent.value || hasStoredTabs.value ? 'manual' : 'inherit')

/** the resolution chain for the grouping row, outermost first, this
 *  project last (space/global layers join here when their stores land) */
const groupingLayers = computed<InheritLayer[]>(() => [
  { plane: 'default', set: true, value: ['suites'], display: 'Suites' },
  {
    plane: 'project',
    set: hasStoredTabs.value,
    value: tabs.value,
    display: tabs.value.map(tabLabel).join(', ') || 'empty list',
  },
])

/** the Manual switch is a change that persists on the switch: the tabs
 *  (the built-in default list when nothing is stored) are written at once */
function onGroupingMode(mode: InheritMode) {
  if (mode !== 'manual') return
  manualIntent.value = true
  writeGrouping()
}

/** dropping the override: a stored row issues a DELETE and the read
 *  reloads, every report renders the built-in Suites-only default again;
 *  with nothing stored (a Manual whose write was refused) the editor
 *  folds locally: the server 404s a DELETE for a missing key and there
 *  is nothing to delete */
async function resetTabs() {
  if (!hasStoredTabs.value) {
    manualIntent.value = false
    tabs.value = [...loadedTabs.value]
    return
  }
  queue.run(async () => {
    tabsError.value = ''
    try {
      await api(`/api/v1/projects/${encodeURIComponent(props.project)}/settings/grouping_options`, { method: 'DELETE' })
      manualIntent.value = false
      await load(false)
      toast.success('Grouping tabs now inherit: reports render the built-in default')
    } catch (err) {
      tabsError.value = failText('Grouping tabs not reset', err)
    }
  })
}

const inactiveTabs = computed(() =>
  [...TABS.map((t) => t.token), ...customs.value.map((c) => `custom:${c.id}`)].filter(
    (tok) => !tabs.value.includes(tok),
  ),
)

// --- custom label hierarchies (report-v3 scope addition) ---------------------

/** ONE user-defined hierarchy (the user's law: "label.platform >
 *  label.subplatform … plus a name. Maybe an icon as well?"). The save
 * writes BOTH keys in one PUT: the definitions + the grouping_options
 * tokens (a new hierarchy's token appends to the tabs; a deleted one's
 * token drops) — the server's read side self-heals stale tokens, but
 * the editor never leaves one behind. */
interface CustomGrouping {
  id: string
  name: string
  icon?: string
  levels: string[]
}
const customs = ref<CustomGrouping[]>([])
const loadedCustoms = ref<CustomGrouping[]>([])
/** the autocomplete source: the project's label registry (the spec's
 *  "autocomplete from the project's EXISTING label keys") */
const labelKeys = ref<string[]>([])

/** the icon vocabulary — a curated TorIcon subset (one visual language;
 *  the tree dropdown renders the same name) */
const ICONS = ['layers', 'tag', 'grid', 'rows', 'projects', 'charts', 'gauge', 'terminal', 'link', 'plug']
const iconOptions = [{ label: 'no icon', value: '' }, ...ICONS.map((ic) => ({ label: ic, value: ic }))]

const CUSTOM_MIN = 2
const CUSTOM_MAX = 5
const CUSTOM_MAX_COUNT = 20

const customsDirty = computed(() => JSON.stringify(customs.value) !== JSON.stringify(loadedCustoms.value))

/** level autocomplete options: the registry keys, minus the keys
 *  already picked at OTHER levels of THIS hierarchy (each level a
 *  distinct key), filtered by the user's typing — typing 'plat' offers
 *  'platform' (the spec's scenario) */
function levelOptions(g: CustomGrouping, i: number): { label: string; value: string }[] {
  const q = (g.levels[i] ?? '').toLowerCase()
  const used = new Set(g.levels.filter((_, j) => j !== i))
  return labelKeys.value
    .filter((k) => !used.has(k))
    .filter((k) => !q || k.toLowerCase().includes(q))
    .slice(0, 12)
    .map((k) => ({ label: k, value: k }))
}

/** New hierarchy opens an empty one: nothing valid to write yet (the
 *  name field says so at the field); the fields' commits write */
function addCustom() {
  if (customs.value.length >= CUSTOM_MAX_COUNT) return
  const base = 'hierarchy'
  let id = base
  let n = 2
  while (customs.value.some((c) => c.id === id)) id = `${base}-${n++}`
  customs.value = [...customs.value, { id, name: '', levels: ['', ''] }]
}

/** a removal is a change: written at once */
function removeCustom(id: string) {
  customs.value = customs.value.filter((c) => c.id !== id)
  // the token goes with the definition (the editor never leaves a stale
  // token for the read side to self-heal)
  tabs.value = tabs.value.filter((t) => t !== `custom:${id}`)
  commitCustoms()
}

/** a level added is a change (the new level is empty: gated until filled) */
function addLevel(g: CustomGrouping) {
  if (g.levels.length < CUSTOM_MAX) g.levels = [...g.levels, '']
  commitCustoms()
}

function removeLevel(g: CustomGrouping, i: number) {
  if (g.levels.length > CUSTOM_MIN) g.levels = g.levels.filter((_, j) => j !== i)
  commitCustoms()
}

/** the name → id slug (server law: [a-z0-9-]); collisions get -2, -3… */
function slugify(name: string): string {
  const slug = name.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-+|-+$/g, '').slice(0, 48)
  if (!slug) return 'hierarchy'
  let id = slug
  let n = 2
  while (customs.value.some((c) => c.id === id)) id = `${slug}-${n++}`
  return id
}

/** the client's shape law, one hierarchy at a time: the first rule it
 *  fails, in words (the honest 400 names the rest); '' when it passes */
function customError(g: CustomGrouping): string {
  if (!g.name.trim()) return 'Every hierarchy needs a name.'
  if (g.levels.length < CUSTOM_MIN || g.levels.some((l) => !l.trim())) return `"${g.name || g.id}" needs ${CUSTOM_MIN}-${CUSTOM_MAX} filled levels.`
  if (new Set(g.levels).size !== g.levels.length) return `"${g.name}" repeats a level key.`
  return ''
}

/** THE WRITE: one PUT per change of either key, composed when the write
 *  RUNS. The hierarchies ride it when their drafts moved AND every one
 *  passes the shape law (the definitions + the grouping_options tokens:
 *  ids follow the slug of the possibly just-typed name; a NEW
 *  hierarchy's token appends to the tabs, visible by default and
 *  hide-able like every tab, the item-9 law); the tabs ride every write
 *  (a tab act's own change, the Manual switch's intent, or a token the
 *  hierarchies moved). One function for both rows: the queue keeps the
 *  LAST held write, and a write composing only its caller's key dropped
 *  the other row's held edit (the code review, item 3). The gate stands
 *  when the write runs: a hierarchy made incomplete after the write was
 *  enqueued is never written (item 2); with the tabs unchanged too, the
 *  held write has nothing to write and writes nothing. Silent on
 *  success; a refusal shows its error at each row whose change rode the
 *  write, and the fields keep the user's text. */
function writeGrouping(): void {
  if (loading.value) return
  queue.run(async () => {
    // the client's gate, when the write runs
    const customsGo = customsDirty.value && !customs.value.some((g) => customError(g))
    // nothing that may be written moved: the write before this one wrote
    // the tabs, and the hierarchies are clean or incomplete
    if (!customsGo && !manualIntent.value && JSON.stringify(tabs.value) === JSON.stringify(loadedTabs.value)) return
    tabsError.value = ''
    if (customsGo) customsError.value = ''
    const values: Record<string, unknown> = {}
    if (customsGo) {
      customs.value = customs.value.map((g) => ({ ...g, id: g.id && loadedCustoms.value.some((c) => c.id === g.id) ? g.id : slugify(g.name) || g.id }))
      for (const c of customs.value) {
        const tok = `custom:${c.id}`
        if (!tabs.value.includes(tok)) tabs.value = [...tabs.value, tok]
      }
      values.custom_groupings = customs.value.map(({ id, name, icon, levels }) => ({
        id, name: name.trim(), icon: icon || undefined, levels,
      }))
    }
    const tabsGo = manualIntent.value || JSON.stringify(tabs.value) !== JSON.stringify(loadedTabs.value)
    values.grouping_options = tabs.value
    try {
      await api(`/api/v1/projects/${encodeURIComponent(props.project)}/settings`, {
        method: 'PUT',
        body: { values },
      })
      if (customsGo) loadedCustoms.value = JSON.parse(JSON.stringify(customs.value))
      loadedTabs.value = [...tabs.value]
      hasStoredTabs.value = true
      manualIntent.value = false
    } catch (err) {
      if (customsGo) customsError.value = failText('Custom hierarchies not saved', err)
      if (tabsGo) tabsError.value = failText('Grouping tabs not saved', err)
    }
  })
}

/** a change of the hierarchies: written when every hierarchy passes the
 *  shape law (an incomplete one is never written: its error at its
 *  field, the last saved value standing) and something moved. The gate
 *  here keeps an empty hold from being made; the write re-checks it */
function commitCustoms(): void {
  if (!customsDirty.value) return
  if (customs.value.some((g) => customError(g))) return
  writeGrouping()
}

/** the name's commit (the native change: blur or Enter) */
function onCustomName(g: CustomGrouping): void {
  g.name = g.name.trim()
  commitCustoms()
}

/** a level's commit (the field's blur: a pick from the list or typed text) */
function commitCustomsFrom(): void {
  commitCustoms()
}

/** an icon pick is a change: written at once */
function setIcon(g: CustomGrouping, v: string | null): void {
  g.icon = v ?? undefined
  commitCustoms()
}

/** the default group-by vocabulary: the ACTIVE tabs only (a default
 *  outside the tab list could never render) — the stored value stays
 *  selectable with a marker even when its tab is off (honest fallback). */
const groupByOptions = computed(() => {
  const activeKeys = new Set(tabs.value.map(keyOf))
  const inTabs = options.value.filter((o) => activeKeys.has(o.value))
  if (current.value && !inTabs.some((o) => o.value === current.value)) {
    return [{ label: `${current.value} (stored, tab off)`, value: current.value }, ...inTabs]
  }
  return inTabs
})

/** setting token → tree API group_by key (the plural→singular map the
 *  server performs in EffectiveGroupings); a custom:<id> token IS the
 *  group_by key already */
function keyOf(token: string): string {
  switch (token) {
    case 'suites':
      return 'suite'
    case 'packages':
      return 'package'
    case 'files':
      return 'file'
    default:
      return token
  }
}

/** `seed` (the mount, a project change): the skeleton shows and the editor
 *  takes the stored state; after a DELETE the planes are read again
 *  WITHOUT the skeleton, the editor taking the stored state */
async function load(seed = true) {
  if (!props.project) return
  if (seed) loading.value = true
  try {
    const [rep, groupBy, kv] = await Promise.all([
      api<{ data?: ReportSettings }>(`/api/v1/projects/${encodeURIComponent(props.project)}/report/settings`),
      api<{ data?: GroupByOption[] }>(`/api/v1/projects/${encodeURIComponent(props.project)}/results/group-by`),
      api<{ data?: { key: string; value?: unknown }[] }>(
        `/api/v1/projects/${encodeURIComponent(props.project)}/settings`,
      ),
    ])
    current.value = rep.data?.defaultGroupBy ?? ''
    loadedGroupBy.value = current.value
    const keys = groupBy.data ?? []
    options.value = keys.map((k) => ({ label: k.label || k.key, value: k.key }))
    if (current.value && !keys.some((k) => k.key === current.value)) {
      options.value.unshift({ label: `${current.value} (stored)`, value: current.value })
    }
    // the raw grouping_options row (absent → the Suites-only default)
    const storedRow = kv.data?.find((e) => e.key === 'grouping_options')
    hasStoredTabs.value = Boolean(storedRow)
    manualIntent.value = false
    const stored = storedRow?.value
    tabs.value = Array.isArray(stored) && stored.length > 0 && stored.every((t) => typeof t === 'string')
      ? (stored as string[])
      : ['suites']
    loadedTabs.value = [...tabs.value]
    // the custom hierarchy definitions (report-v3): shape mirrors the
    // server's; a malformed row renders nothing (self-heal parity)
    const rawCustoms = kv.data?.find((e) => e.key === 'custom_groupings')?.value
    const parsed = Array.isArray(rawCustoms) ? rawCustoms : []
    customs.value = parsed
      .filter((c): c is CustomGrouping =>
        Boolean(c) && typeof c === 'object' && typeof (c as CustomGrouping).id === 'string' && Array.isArray((c as CustomGrouping).levels))
      .map((c) => ({ id: c.id, name: c.name ?? '', icon: c.icon, levels: [...c.levels] }))
    loadedCustoms.value = JSON.parse(JSON.stringify(customs.value))
  } catch (err) {
    toast.error(failText('Report defaults did not load', err))
  } finally {
    if (seed) loading.value = false
  }
}

/** the level autocomplete source: the project's label registry (the
 *  spec's "autocomplete from the project's EXISTING label keys") —
 *  loaded once per project alongside the settings */
async function loadLabelKeys() {
  try {
    const res = await api<{ data?: { kind: string; hidden?: boolean }[] }>(
      `/api/v1/projects/${encodeURIComponent(props.project)}/settings/label-kinds`,
    )
    labelKeys.value = (res.data ?? []).filter((k) => !k.hidden).map((k) => k.kind)
  } catch {
    labelKeys.value = [] // registry unreadable — free-text levels still work
  }
}

onMounted(() => {
  void load()
  void loadLabelKeys()
})
watch(() => props.project, () => {
  void load()
  void loadLabelKeys()
})

/** the default group by: a select, written on its change (the page's own
 *  precedent); silent on success; a refusal shows its error at the field
 *  and the select returns to the last saved value */
async function save(v: string | null): Promise<void> {
  if (!v) return
  groupByError.value = ''
  try {
    const res = await api<{ data?: ReportSettings }>(`/api/v1/projects/${encodeURIComponent(props.project)}/report/settings`, {
      method: 'PUT',
      body: { defaultGroupBy: v },
    })
    current.value = res.data?.defaultGroupBy ?? v
    loadedGroupBy.value = current.value
  } catch (err) {
    groupByError.value = failText('Report defaults not saved', err)
    current.value = loadedGroupBy.value
  }
}

/** each tab act is a change: written at once */
function addTab(token: string) {
  if (!tabs.value.includes(token)) tabs.value = [...tabs.value, token]
  writeGrouping()
}

function removeTab(token: string) {
  tabs.value = tabs.value.filter((t) => t !== token)
  writeGrouping()
}

function moveTab(i: number, dir: -1 | 1) {
  const j = i + dir
  if (j < 0 || j >= tabs.value.length) return
  const next = [...tabs.value]
  ;[next[i], next[j]] = [next[j]!, next[i]!]
  tabs.value = next
  writeGrouping()
}
</script>

<template>
  <section
    class="card"
    aria-labelledby="rd-h"
  >
    <div class="head">
      <TorPaneHeader
        :level="2"
        inset="none"
        title="Report defaults"
      />
      <p class="hint">
        How reports group test results. The flat list is always there.
      </p>
    </div>

    <!-- the grouping row as an INHERITABLE SETTING (W2): the explicit
         source selector replaces the silent unset; inherit = no row at
         this project, every report renders the built-in default. The
         preview names the layer that wins; the chain expands below. -->
    <InheritableSetting
      :def="{ key: 'grouping_options', label: 'Grouping tabs', hint: 'The tabs a report shows, in this order.' }"
      scope="project"
      :mode="groupingMode"
      :layers="groupingLayers"
      :can-edit="!loading"
      @update:mode="onGroupingMode"
      @reset="resetTabs"
    >
      <div
        class="tabs"
        data-testid="report-grouping-tabs"
      >
        <!-- the ACTIVE tabs, in the order reports render them: position
             number + label + reorder/remove controls (named buttons) -->
        <ol
          v-if="tabs.length"
          class="tabs-on"
        >
          <li
            v-for="(tok, i) in tabs"
            :key="tok"
            class="tabchip"
            :data-testid="`report-tab-${tok}`"
          >
            <span class="tabpos tor-nums">{{ i + 1 }}</span>
            <span class="tabname">{{ tabLabel(tok) }}</span>
            <span class="tabctl">
              <button
                type="button"
                class="tbtn tor-hit"
                :disabled="i === 0"
                :aria-label="`Move ${tabLabel(tok)} tab up`"
                :data-testid="`report-tab-${tok}-up`"
                @click="moveTab(i, -1)"
              ><TorIcon
                name="chevron-up"
                :size="12"
              /></button>
              <button
                type="button"
                class="tbtn tor-hit"
                :disabled="i === tabs.length - 1"
                :aria-label="`Move ${tabLabel(tok)} tab down`"
                :data-testid="`report-tab-${tok}-down`"
                @click="moveTab(i, 1)"
              ><TorIcon
                name="chevron-down"
                :size="12"
              /></button>
              <button
                type="button"
                class="tbtn rm tor-hit"
                :aria-label="`Remove the ${tabLabel(tok)} tab`"
                :data-testid="`report-tab-${tok}-rm`"
                @click="removeTab(tok)"
              ><TorIcon
                name="x"
                :size="12"
              /></button>
            </span>
          </li>
        </ol>
        <p
          v-else
          class="tabsempty"
        >
          No grouping tabs: reports offer only the Flat list.
        </p>
        <!-- the OFFERED tabs (toggle on: appends last) -->
        <div class="tabsoff">
          <button
            v-for="tok in inactiveTabs"
            :key="tok"
            type="button"
            class="tabadd tor-hit"
            :aria-label="`Add the ${tabLabel(tok)} tab`"
            :data-testid="`report-tab-add-${tok}`"
            @click="addTab(tok)"
          >
            + {{ tabLabel(tok) }}
          </button>
        </div>
        <p
          v-if="tabsError"
          class="row-err"
          role="alert"
          data-testid="report-grouping-tabs-error"
        >
          {{ tabsError }}
        </p>
      </div>
    </InheritableSetting>

    <!-- CUSTOM LABEL HIERARCHIES (report-v3, the user's law: "label.platform
         > label.subplatform … autocomplete from project labels … plus a
         name, maybe an icon"): multi-level (2-5) label-KEY chains that
         join the grouping tabs like any builtin -->
    <div class="row">
      <label
        id="cg-lbl"
        class="lbl"
      >Custom hierarchies</label>
      <div
        class="customs"
        aria-labelledby="cg-lbl"
        data-testid="custom-groupings"
      >
        <p
          v-if="!customs.length"
          class="customs-empty"
        >
          None yet: group by any label chain, e.g. platform > subplatform.
        </p>
        <div
          v-for="g in customs"
          :key="g.id"
          class="cgroup"
          :data-testid="`custom-grouping-${g.id}`"
        >
          <div class="cgroup-head">
            <span
              class="cicon-preview"
              :title="g.icon || 'no icon'"
              aria-hidden="true"
            >
              <TorIcon
                v-if="g.icon"
                :name="g.icon"
                :size="14"
              />
            </span>
            <NSelect
              :value="g.icon ?? null"
              :options="iconOptions"
              :aria-label="`Icon for ${g.name || g.id}`"
              size="small"
              placeholder="no icon"
              class="cicon"
              :consistent-menu-width="false"
              :data-testid="`custom-grouping-${g.id}-icon`"
              @update:value="(v: string | null) => setIcon(g, v)"
            />
            <input
              v-model="g.name"
              class="cname"
              type="text"
              placeholder="Hierarchy name"
              :aria-label="`Name for the custom hierarchy ${g.id}`"
              :aria-invalid="!g.name.trim()"
              :data-testid="`custom-grouping-${g.id}-name`"
              maxlength="64"
              @change="onCustomName(g)"
            >
            <button
              type="button"
              class="crm tor-hit"
              :aria-label="`Delete the ${g.name || g.id} hierarchy`"
              :data-testid="`custom-grouping-${g.id}-rm`"
              @click="removeCustom(g.id)"
            >
              <TorIcon
                name="x"
                :size="14"
              />
            </button>
          </div>
          <p
            v-if="customError(g)"
            class="row-err"
            role="alert"
            :data-testid="`custom-grouping-${g.id}-error`"
          >
            {{ customError(g) }}
          </p>
          <ol class="clevels">
            <li
              v-for="(_, li) in g.levels"
              :key="li"
              class="clevel"
            >
              <span class="clevel-n tor-nums">{{ li + 1 }}</span>
              <span
                class="clevel-ac"
                :data-testid="`custom-grouping-${g.id}-level-${li + 1}`"
              >
                <NAutoComplete
                  :value="g.levels[li]"
                  :options="levelOptions(g, li)"
                  :input-props="{ 'aria-label': `Level ${li + 1} label key for ${g.name || g.id}`, 'aria-invalid': !g.levels[li]!.trim() }"
                  placeholder="label key (e.g. platform)"
                  size="small"
                  clearable
                  @update:value="(v: string) => (g.levels[li] = v)"
                  @blur="commitCustomsFrom"
                />
              </span>
              <span
                v-if="li > 0"
                class="clevel-ctl"
              >
                <button
                  type="button"
                  class="tbtn rm tor-hit"
                  :disabled="g.levels.length <= CUSTOM_MIN"
                  :aria-label="`Remove level ${li + 1} from ${g.name || g.id}`"
                  :data-testid="`custom-grouping-${g.id}-level-${li + 1}-rm`"
                  @click="removeLevel(g, li)"
                ><TorIcon
                  name="x"
                  :size="12"
                /></button>
              </span>
            </li>
          </ol>
          <button
            v-if="g.levels.length < CUSTOM_MAX"
            type="button"
            class="cadd-level tor-hit"
            :data-testid="`custom-grouping-${g.id}-add-level`"
            @click="addLevel(g)"
          >
            + level
          </button>
        </div>
        <p
          v-if="customsError"
          class="row-err"
          role="alert"
          data-testid="custom-groupings-error"
        >
          {{ customsError }}
        </p>
        <div class="customs-actions">
          <button
            v-if="customs.length < CUSTOM_MAX_COUNT"
            type="button"
            class="cadd tor-hit"
            data-testid="custom-grouping-add"
            @click="addCustom"
          >
            + New hierarchy
          </button>
        </div>
        <p class="customs-note">
          Each level suggests this project's labels. A finished hierarchy
          becomes a tab above.
        </p>
      </div>
    </div>

    <div class="row">
      <label
        id="rgb-lbl"
        class="lbl"
      >Default group by</label>
      <NSelect
        :value="current || null"
        :options="groupByOptions"
        :loading="loading"
        :disabled="loading || !groupByOptions.length"
        placeholder="Choose a grouping"
        data-testid="report-default-groupby"
        class="sel"
        aria-labelledby="rgb-lbl"
        @update:value="save"
      />
    </div>
    <p
      v-if="groupByError"
      class="row-err"
      role="alert"
      data-testid="report-default-groupby-error"
    >
      {{ groupByError }}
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
}
.row {
  display: flex;
  align-items: flex-start;
  gap: var(--tor-space-3);
}
.lbl {
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
  padding-top: 4px;
  min-width: 120px;
}
/* the Default-group-by select: the desktop width, capped so no raw
 * width can push past the pane (fix-mobile-prefs-settings: the inline
 * 260px + the 120px label + gap = 392px inside a 366px column at 390
 * — the control clipped 14px past the viewport) */
.sel {
  width: 260px;
  max-width: 100%;
}
/* the grouping-tabs editor: ordered chips + the offered (off) toggles */
.tabs {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  flex: 1;
  min-width: 0;
}
.tabs-on {
  list-style: none;
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin: 0;
  padding: 0;
}
.tabchip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 2px 6px 2px 8px;
  border: 1px solid var(--color-accent-border);
  border-radius: var(--tor-radius-control);
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
  font-size: var(--tor-text-sm);
}
/* audit cluster 2 (R0-a): the position numeral sits on the tab chip's
 * accent fill — secondary is the fill tier (L21) */
.tabpos {
  font-size: var(--tor-text-2xs);
  color: var(--color-text-secondary);
}
.tabname {
  font-weight: 500;
}
.tabctl {
  display: inline-flex;
  gap: 2px;
}
.tbtn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 20px;
  height: 20px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: transparent;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-2xs);
  line-height: 1;
  cursor: pointer;
}
.tbtn:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.tbtn:disabled {
  opacity: 0.35;
  cursor: default;
}
.tbtn.rm:hover:not(:disabled) {
  color: var(--color-intent-danger-text);
}
.tabsoff {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.tabadd {
  padding: 1px 10px;
  border: 1px dashed var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.tabadd:hover:not(:disabled) {
  color: var(--color-text-primary);
  border-color: var(--color-border-strong);
}
.tabadd:disabled {
  opacity: 0.5;
  cursor: default;
}
.tabsempty {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
}
/* a refused write's line, at its row */
.row-err {
  margin: 0;
  font-size: var(--tor-text-xs);
  color: var(--color-intent-danger-text);
}
/* the custom-hierarchy editor (report-v3): definition rows with their
 * level chain — the same chip/control rhythm as the tabs editor above */
.customs {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  flex: 1;
  min-width: 0;
}
.customs-empty,
.customs-note {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
}
.customs-note {
  font-size: var(--tor-text-xs);
}
.customs-actions {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
}
.cgroup {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  padding: var(--tor-space-2);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
}
.cgroup-head {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  min-width: 0;
}
.cicon {
  width: 128px;
  flex: none;
}
.cicon-preview {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  color: var(--color-text-secondary);
  flex: none;
}
.cname {
  flex: 1;
  min-width: 0;
  height: 28px;
  padding: 0 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
}
.crm {
  border: 0;
  background: none;
  padding: 4px;
  border-radius: var(--tor-radius-control);
  color: var(--color-text-muted);
  cursor: pointer;
  flex: none;
}
.crm:hover {
  background: var(--color-intent-danger-bg-subtle);
  color: var(--color-intent-danger-text);
}
.clevels {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.clevel {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  min-width: 0;
}
.clevel-n {
  flex: none;
  width: 16px;
  text-align: center;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.clevel-ac {
  flex: 1;
  min-width: 0;
}
.clevel-ac :deep(.n-auto-complete) {
  width: 100%;
}
.clevel-ctl {
  flex: none;
}
.cadd-level,
.cadd {
  align-self: flex-start;
  border: 1px dashed var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: none;
  padding: 2px 10px;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.cadd-level:hover,
.cadd:hover {
  border-color: var(--color-border-strong);
  color: var(--color-text-primary);
}
/* the house compact tier (LinkTypesEditor's cited basis): the row
 * wraps with the label on its own line, the select fills the width */
@media (max-width: 640px) {
  .row {
    flex-wrap: wrap;
  }
  .lbl {
    flex-basis: 100%;
    min-width: 0;
    padding-top: 0;
  }
  .sel {
    width: 100%;
  }
  /* a hierarchy's head wraps where its name would fall under its least
   * width (130 px, the width the design accepts for a field on a laid-out
   * line: fix-touch-floors-settings R4), and the name takes the next line
   * whole: at 320 the delete verb's 44 px under a finger left it 60
   * (fix-touch-floors-settings, lot 3). The layout follows the width */
  .cgroup-head {
    flex-wrap: wrap;
  }
  .cname {
    flex: 1 1 130px;
    min-width: 130px;
  }
}

/* THE COARSE FLOOR (openspec fix-touch-floors-settings, lot 3; the file's
 * head). Every rule stands under (pointer: coarse) alone: the floor follows
 * the pointer, the layout the width. A band reaches (44 - box) / 2 past the
 * paint and a later line's band would eat it, so each column of lines stands as
 * far apart as the bands it holds reach: 20 for verb over verb, 12 or 16
 * where one side reaches less (R3). */
@media (pointer: coarse) {
  /* R4, X: a tab's chip holds a line with controls: the box floor, its
   * verbs' bands (44 around a 20 px verb) never leaving it */
  .tabchip {
    min-height: 44px;
  }
  /* W: a tab's move and remove, a level's remove, a hierarchy's delete:
   * 44 wide, the height kept */
  .tbtn,
  .crm {
    min-width: 44px;
  }
  /* the offered tabs: lines of banded verbs, 9.5 px of reach each */
  .tabsoff {
    row-gap: var(--tor-space-5);
  }
  /* the chips over the offered tabs: a chip's verbs' bands end at the chip's
   * edge, so the offered tab's 9.5 px of reach asks 12 */
  .tabs {
    row-gap: var(--tor-space-3);
  }
  /* the add-level verb under its levels (44 px rows, no reach): 12 */
  .cgroup {
    row-gap: var(--tor-space-3);
  }
  /* New hierarchy's 9.5 px over the last add-level's 9.5, across the group's
   * 9 px edge: the list's gap takes 12 */
  .customs {
    row-gap: var(--tor-space-3);
  }
  /* New hierarchy's 9.5 px over the Default group by select's 5: 16 */
  .card {
    row-gap: var(--tor-space-4);
  }
}
</style>

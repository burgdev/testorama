<script setup lang="ts">
/**
 * TorGroupByPicker (overhaul-grouping task 1): the GROUPING dimension
 * picker, the TorFilter way — the owner's ask, verbatim: "it should be
 * similar to the FILTER menu, with easy access to env and labels ..
 * With autocomplete search."
 *
 * It follows the unified filter picker's patterns (fix-filter-
 * unification design §6, TorFilterPicker): the two-pane body (left the
 * group nav, right the fields), typed search that flattens every
 * group into ONE sectioned ranked list, prefix scoping (label., env.,
 * build., executor.), 32px rows, the picker geometry tokens
 * (--tor-filter-picker-w / -nav-w / -row-h / -max-h) — the same visual
 * language, so grouping reads as the filter menu's sibling, not a new
 * control vocabulary. Picking a field applies IMMEDIATELY (a
 * dimension needs no value step: the values ARE the groups).
 *
 * "No grouping" is the pinned first row of every view of the list.
 */
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { loadFieldRegistries, type FieldRegistries, type FilterContext, type PickerField, type PickerGroup } from '@/lib/filterContexts'
import { dimLabel, dimNote, groupDims } from '@/lib/groupDims'
import {
  builtinGroupingTemplates,
  fetchGroupingPresets,
  saveGroupingPreset,
  type GroupingPreset,
  type GroupingTemplate,
} from '@/lib/groupingPresets'
import TorIcon from '@/components/TorIcon.vue'

const props = withDefaults(
  defineProps<{
    /** the dimension key ('' = no grouping) */
    modelValue: string
    /** the filter context whose registries drive the vocabulary */
    context?: FilterContext
    project?: string
    testid?: string
    /** compact tier (B0R2-05): drop the muted “nothing” filler — the
     *  trigger reads “Group by ⌄” until a dimension is picked (the
     *  one-row width diet; the picked value always stays) */
    compact?: boolean
  }>(),
  { context: 'testruns', project: '', testid: 'group-by', compact: false },
)
const emit = defineEmits<{ 'update:modelValue': [value: string] }>()

// ── the registries (settings-defined fields only, the shared seam) ──
const registries = ref<FieldRegistries>({ labelKinds: [], propertyKeys: [] })
const groups = computed<PickerGroup[]>(() => groupDims(props.context, registries.value))

onMounted(async () => {
  if (!props.project) return
  try {
    registries.value = await loadFieldRegistries(props.project)
  } catch {
    registries.value = { labelKinds: [], propertyKeys: [] }
  }
})

// ── open/close (never more than one popover on the page) ────────────
const open = ref(false)
const rootEl = ref<HTMLElement | null>(null)
const searchEl = ref<HTMLInputElement | null>(null)

function toggle() {
  open.value = !open.value
  if (open.value) {
    search.value = ''
    scopePrefix.value = ''
    activeIdx.value = 0
    starOpen.value = false
    starError.value = ''
    void loadPresets() // refresh on open: a star saved elsewhere this session shows immediately
    void nextTick(() => searchEl.value?.focus())
  }
}
function close() {
  open.value = false
}
function onDocPointerdown(e: PointerEvent) {
  if (!open.value) return
  const t = e.target as Node | null
  if (t && rootEl.value?.contains(t)) return
  close()
}
onMounted(() => document.addEventListener('pointerdown', onDocPointerdown))
onBeforeUnmount(() => document.removeEventListener('pointerdown', onDocPointerdown))

// ── search + nav state (the TorFilterPicker grammar) ────────────────
const search = ref('')
const navKey = ref('')
const scopePrefix = ref('')

/** group-prefix shortcuts that select a group while typing */
const GROUP_PREFIXES: Record<string, string> = {
  'label.': 'label',
  'env.': 'env',
  'build.': 'build',
  'executor.': 'executor',
}

watch(search, (q) => {
  const m = /^([a-z]+)\.(.*)$/.exec(q.toLowerCase())
  if (m && GROUP_PREFIXES[m[1] + '.'] && groupsByKey.value[GROUP_PREFIXES[m[1] + '.']]) {
    scopePrefix.value = m[1] + '.'
    navKey.value = GROUP_PREFIXES[m[1] + '.']
  } else if (scopePrefix.value) {
    if (!q.toLowerCase().startsWith(scopePrefix.value)) scopePrefix.value = ''
  }
})

const groupsByKey = computed<Record<string, PickerGroup>>(() =>
  Object.fromEntries(groups.value.map((g) => [g.key, g])),
)

function matchRank(f: PickerField, q: string): number {
  const key = f.key.toLowerCase()
  const name = f.name.toLowerCase()
  if (key.startsWith(q)) return 0
  if (name.startsWith(q)) return 1
  if (key.includes(q)) return 2
  if (name.includes(q)) return 3
  return -1
}

interface Row {
  group: PickerGroup
  field: PickerField
  id: string
}

// ── the gallery: FAVORITES + TEMPLATES above the field list ────────
// (fix-dashboards-grouping: the TorFilter saved-favorites precedent —
// named groupings, one click, deep-linkable through the URL state the
// host writes on our emit)
const presets = ref<GroupingPreset[]>([])
const presetError = ref('')
const builtins = computed<GroupingTemplate[]>(() => builtinGroupingTemplates(registries.value))

async function loadPresets() {
  if (!props.project) return
  try {
    // the preset store knows the two picker surfaces; every other
    // filter context reads the runs-list default
    const ctx = props.context === 'dashboard' ? 'dashboard' : 'testruns'
    presets.value = await fetchGroupingPresets(props.project, ctx)
    presetError.value = ''
  } catch {
    presets.value = [] // the gallery degrades to built-ins, never blocks picking
  }
}

const favorites = computed(() => presets.value.filter((p) => p.favorite))
const templates = computed(() => presets.value.filter((p) => !p.favorite))

function applyPreset(p: GroupingPreset | GroupingTemplate) {
  emit('update:modelValue', p.groupBy)
  close()
  void nextTick(() => triggerEl.value?.focus())
}

// starring the current grouping: name it once, one click forever
const starOpen = ref(false)
const starName = ref('')
const starBusy = ref(false)
const starError = ref('')

async function saveStar() {
  if (!props.project || starBusy.value) return
  const name = starName.value.trim()
  if (!name) return
  starBusy.value = true
  starError.value = ''
  try {
    await saveGroupingPreset(props.project, {
      name,
      context: props.context === 'dashboard' ? 'dashboard' : 'testruns',
      groupBy: props.modelValue,
      favorite: true,
    })
    starOpen.value = false
    starName.value = ''
    await loadPresets()
  } catch (err) {
    starError.value = (err as Error).message || 'Saving failed'
  } finally {
    starBusy.value = false
  }
}

/** at rest = the selected group's fields; searching = one sectioned
 *  cross-group ranked list; scoped search filters inside the scope */
const sections = computed<{ group: PickerGroup; rows: Row[] }[]>(() => {
  const q = search.value.trim().toLowerCase().replace(scopePrefix.value, '')
  const searching = Boolean(search.value.trim())
  const build = (g: PickerGroup): { group: PickerGroup; rows: Row[] } => ({
    group: g,
    rows: g.fields.map((f) => ({ group: g, field: f, id: `${g.key}:${f.key}` })),
  })
  if (!searching) {
    const g = groupsByKey.value[navKey.value] ?? groups.value[0]
    return g ? [build(g)] : []
  }
  const pool = scopePrefix.value && groupsByKey.value[navKey.value] ? [groupsByKey.value[navKey.value]] : groups.value
  return pool
    .map(build)
    .map((s) => ({
      ...s,
      rows: s.rows
        .map((r) => ({ r, rank: matchRank(r.field, q) }))
        .filter((x) => x.rank >= 0)
        .sort((a, b) => a.rank - b.rank)
        .map((x) => x.r),
    }))
    .filter((s) => s.rows.length)
})

/** the flat keyboard-walkable list: No-grouping first, then the rows */
const flatRows = computed<(Row | null)[]>(() => [null, ...sections.value.flatMap((s) => s.rows)])
const activeIdx = ref(0)
watch(flatRows, () => {
  activeIdx.value = Math.min(activeIdx.value, Math.max(0, flatRows.value.length - 1))
})

const groupCounts = computed<Record<string, number>>(() => {
  if (!search.value.trim()) {
    return Object.fromEntries(groups.value.map((g) => [g.key, g.fields.length]))
  }
  const q = search.value.trim().toLowerCase().replace(scopePrefix.value, '')
  const counts: Record<string, number> = {}
  for (const g of groups.value) counts[g.key] = g.fields.filter((f) => matchRank(f, q) >= 0).length
  return counts
})

watch(
  groups,
  () => {
    if (!navKey.value || !groupsByKey.value[navKey.value]) navKey.value = groups.value[0]?.key ?? ''
  },
  { immediate: true },
)

function selectNav(key: string) {
  navKey.value = key
  search.value = ''
  scopePrefix.value = ''
  activeIdx.value = 0
}

function pick(row: Row | null) {
  emit('update:modelValue', row ? row.field.key : '')
  close()
  void nextTick(() => triggerEl.value?.focus())
}

// ── keyboard: ↑/↓ walk, Ctrl+↑/↓ switch group, Enter picks ─────────
const triggerEl = ref<HTMLButtonElement | null>(null)

function onSearchKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape') {
    if (scopePrefix.value) {
      scopePrefix.value = ''
      search.value = ''
      return
    }
    close()
    void nextTick(() => triggerEl.value?.focus())
    return
  }
  if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
    e.preventDefault()
    if (!flatRows.value.length) return
    const dir = e.key === 'ArrowDown' ? 1 : -1
    activeIdx.value = (activeIdx.value + dir + flatRows.value.length) % flatRows.value.length
    void nextTick(() => document.getElementById(`${props.testid}-row-${activeIdx.value}`)?.scrollIntoView({ block: 'nearest' }))
    return
  }
  if (e.key === 'PageDown' || e.key === 'PageUp') {
    e.preventDefault()
    const items = groups.value.filter((g) => groupCounts.value[g.key] > 0 || !search.value.trim())
    const cur = items.findIndex((g) => g.key === navKey.value)
    const dir = e.key === 'PageDown' ? 1 : -1
    const next = items[(cur + dir + items.length) % items.length]
    if (next) selectNav(next.key)
    return
  }
  if (e.key === 'Enter') {
    e.preventDefault()
    pick(flatRows.value[activeIdx.value] ?? null)
  }
}

const label = computed(() => dimLabel(groups.value, props.modelValue))
const note = computed(() => dimNote(props.modelValue))
</script>

<template>
  <div
    ref="rootEl"
    class="tgp"
  >
    <button
      ref="triggerEl"
      class="tgp-trigger"
      type="button"
      :class="{ on: !!modelValue }"
      :aria-expanded="open"
      aria-haspopup="dialog"
      :title="modelValue ? `Grouped by ${label}` : 'Group the runs by any field'"
      :data-testid="testid"
      @click="toggle"
      @keydown.esc="open && close()"
    >
      <TorIcon
        name="layers"
        :size="13"
      />
      <span class="tgp-word">Group by</span>
      <span
        v-if="modelValue || !compact"
        class="tgp-value tor-mono"
        :class="{ none: !modelValue }"
      >{{ modelValue ? label : 'nothing' }}</span>
      <TorIcon
        name="chevron-down"
        :size="11"
        class="tgp-chev"
      />
    </button>

    <div
      v-if="open"
      class="tgp-pop"
      role="dialog"
      aria-label="Pick a grouping field"
      :data-testid="`${testid}-popover`"
      @keydown.esc="close()"
    >
      <input
        ref="searchEl"
        v-model="search"
        class="tgp-search"
        type="text"
        role="combobox"
        :aria-expanded="true"
        aria-controls="tgp-list"
        aria-autocomplete="list"
        :placeholder="scopePrefix ? `Searching ${scopePrefix}…` : 'Search grouping fields…'"
        spellcheck="false"
        :data-testid="`${testid}-search`"
        @keydown="onSearchKeydown"
      >
      <!-- THE GALLERY (fix-dashboards-grouping): Favorites + Templates
           above the field list — one click applies (the saved-filter
           precedent), the current grouping is starrable -->
      <div
        v-if="!search.trim() && (favorites.length || templates.length || builtins.length)"
        class="tgp-gallery"
        :data-testid="`${testid}-gallery`"
      >
        <div
          v-if="favorites.length"
          class="tgp-gsec"
        >
          <p class="tgp-ghead">
            <TorIcon
              name="star"
              :size="11"
            />Favorites
          </p>
          <button
            v-for="p in favorites"
            :key="p.id"
            class="tgp-grow"
            type="button"
            :class="{ picked: p.groupBy === modelValue }"
            :data-testid="`${testid}-preset-${p.id}`"
            @click="applyPreset(p)"
          >
            <span class="tgp-gname">{{ p.name }}</span>
            <span class="tgp-gkey tor-mono">{{ p.groupBy }}</span>
          </button>
        </div>
        <div
          v-if="templates.length || builtins.length"
          class="tgp-gsec"
        >
          <p class="tgp-ghead">
            Templates
          </p>
          <button
            v-for="p in templates"
            :key="p.id"
            class="tgp-grow"
            type="button"
            :class="{ picked: p.groupBy === modelValue }"
            :data-testid="`${testid}-preset-${p.id}`"
            @click="applyPreset(p)"
          >
            <span class="tgp-gname">{{ p.name }}</span>
            <span class="tgp-gtag">template</span>
            <span class="tgp-gkey tor-mono">{{ p.groupBy }}</span>
          </button>
          <button
            v-for="t in builtins"
            :key="t.groupBy"
            class="tgp-grow"
            type="button"
            :class="{ picked: t.groupBy === modelValue }"
            :data-testid="`${testid}-builtin-${t.name.replace(/\s+/g, '-')}`"
            @click="applyPreset(t)"
          >
            <span class="tgp-gname">{{ t.name }}</span>
            <span class="tgp-gtag">built-in</span>
            <span class="tgp-gkey tor-mono">{{ t.groupBy }}</span>
          </button>
        </div>
        <!-- star the current grouping: name it once, one click forever -->
        <div
          v-if="modelValue"
          class="tgp-star"
        >
          <template v-if="!starOpen">
            <button
              class="tgp-starbtn"
              type="button"
              :data-testid="`${testid}-star`"
              @click="starOpen = true"
            >
              <TorIcon
                name="star"
                :size="11"
              />Save this grouping as a favorite
            </button>
          </template>
          <template v-else>
            <input
              v-model="starName"
              class="tgp-starname"
              type="text"
              placeholder="Name this grouping…"
              maxlength="128"
              :data-testid="`${testid}-star-name`"
              @keydown.enter.prevent="saveStar"
              @keydown.esc.prevent="starOpen = false"
            >
            <button
              class="tgp-starsave"
              type="button"
              :disabled="starBusy || !starName.trim()"
              :data-testid="`${testid}-star-save`"
              @click="saveStar"
            >
              {{ starBusy ? 'Saving…' : 'Save' }}
            </button>
          </template>
          <p
            v-if="starError"
            class="tgp-starerr"
          >
            {{ starError }}
          </p>
        </div>
      </div>
      <div class="tgp-body">
        <nav
          class="tgp-nav"
          aria-label="Field groups"
        >
          <button
            v-for="g in groups"
            :key="g.key"
            class="tgp-navrow"
            type="button"
            :class="{ active: navKey === g.key, dim: search.trim() && groupCounts[g.key] === 0 && navKey !== g.key }"
            :aria-current="navKey === g.key"
            :data-testid="`${testid}-nav-${g.key}`"
            @click="selectNav(g.key)"
          >
            <span class="tgp-navlabel">{{ g.label }}</span>
            <span class="tgp-navcount tor-nums">{{ groupCounts[g.key] ?? 0 }}</span>
          </button>
        </nav>
        <ul
          id="tgp-list"
          class="tgp-list"
          role="listbox"
          aria-label="Grouping fields"
          :data-testid="`${testid}-list`"
        >
          <li
            :id="`${testid}-row-0`"
            role="option"
            :aria-selected="activeIdx === 0"
          >
            <button
              class="tgp-row"
              type="button"
              :class="{ active: activeIdx === 0, picked: !modelValue }"
              :data-testid="`${testid}-field-`"
              @click="pick(null)"
              @mousemove="activeIdx = 0"
            >
              <TorIcon
                name="list"
                :size="12"
                class="tgp-mark"
              />
              <span class="tgp-name">No grouping</span>
              <span class="tgp-type">{{ note }}</span>
            </button>
          </li>
          <template
            v-for="(s, si) in sections"
            :key="s.group.key"
          >
            <li
              class="tgp-sec"
              role="group"
              :aria-labelledby="`${testid}-sec-${si}`"
            >
              <p
                :id="`${testid}-sec-${si}`"
                class="tgp-sechead"
              >
                {{ s.group.label }}
              </p>
            </li>
            <li
              v-for="row in s.rows"
              :id="`${testid}-row-${flatRows.indexOf(row)}`"
              :key="row.id"
              role="option"
              :aria-selected="flatRows.indexOf(row) === activeIdx"
            >
              <button
                class="tgp-row"
                type="button"
                :class="{ active: flatRows.indexOf(row) === activeIdx, picked: row.field.key === modelValue }"
                :data-testid="`${testid}-field-${row.field.key}`"
                @click="pick(row)"
                @mousemove="activeIdx = flatRows.indexOf(row)"
              >
                <span class="tgp-key tor-mono">
                  <span
                    v-if="row.field.prefix"
                    class="tgp-prefix"
                  >{{ row.field.prefix }}</span>{{ row.field.key.slice((row.field.prefix ?? '').length) }}
                </span>
                <span class="tgp-name">{{ row.field.name }}</span>
                <span
                  v-if="row.field.draft"
                  class="tgp-tag"
                >draft</span>
                <span class="tgp-type">{{ row.field.kind }}</span>
              </button>
            </li>
          </template>
          <li v-if="flatRows.length <= 1">
            <p class="tgp-note">
              No matching field.
            </p>
          </li>
        </ul>
      </div>
    </div>
  </div>
</template>

<style scoped>
.tgp {
  position: relative;
  display: inline-flex;
}
/* ── the gallery (fix-dashboards-grouping): Favorites + Templates ── */
.tgp-gallery {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 6px 8px 4px;
  border-bottom: 1px solid var(--color-border-subtle, var(--color-border-default));
  max-height: 40%;
  overflow-y: auto;
}
.tgp-gsec {
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.tgp-ghead {
  display: flex;
  align-items: center;
  gap: 5px;
  margin: 2px 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.04em;
}
.tgp-grow {
  display: flex;
  align-items: center;
  gap: 8px;
  height: var(--tor-filter-picker-row-h, 28px);
  padding: 0 8px;
  border: none;
  border-radius: var(--tor-radius-control);
  background: transparent;
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-xs);
  text-align: left;
  cursor: pointer;
}
.tgp-grow:hover,
.tgp-grow:focus-visible {
  background: var(--color-control-bg-hover);
}
.tgp-grow:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.tgp-grow.picked {
  color: var(--color-intent-primary-text);
}
.tgp-gname {
  flex: none;
  max-width: 160px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.tgp-gtag {
  flex: none;
  padding: 0 5px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
  line-height: 16px;
}
.tgp-gkey {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--color-text-muted);
  text-align: right;
}
.tgp-star {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-top: 4px;
  padding-top: 6px;
  border-top: 1px dashed var(--color-border-subtle, var(--color-border-default));
}
.tgp-starbtn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 26px;
  padding: 0 8px;
  border: 1px dashed var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: transparent;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-2xs);
  cursor: pointer;
}
.tgp-starbtn:hover,
.tgp-starbtn:focus-visible {
  color: var(--color-text-primary);
  border-color: var(--color-border-strong, var(--color-border-default));
}
.tgp-starbtn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.tgp-starname {
  flex: 1;
  min-width: 0;
  height: 26px;
  padding: 0 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-xs);
}
.tgp-starname:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.tgp-starsave {
  flex: none;
  height: 26px;
  padding: 0 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.tgp-starsave:disabled {
  opacity: 0.5;
  cursor: default;
}
.tgp-starsave:not(:disabled):hover,
.tgp-starsave:not(:disabled):focus-visible {
  background: var(--color-control-bg-hover);
}
.tgp-starsave:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.tgp-starerr {
  margin: 2px 0 0;
  color: var(--color-intent-danger-text);
  font-size: var(--tor-text-2xs);
}
/* the trigger: the toolbar cluster grammar (one height/radius/padding
 * with every control; the ON state carries the accent pair) */
.tgp-trigger {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  height: var(--tor-control-h);
  padding: 0 var(--tor-control-pad-x);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.tgp-trigger:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.tgp-trigger:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.tgp-trigger.on {
  color: var(--color-intent-primary-text);
}
.tgp-value {
  max-width: 180px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: var(--tor-text-xs);
}
.tgp-value.none {
  color: var(--color-text-muted);
  font-family: inherit;
}
.tgp-chev {
  color: var(--color-text-muted);
}
/* the popover: the unified picker's geometry + surface */
.tgp-pop {
  position: absolute;
  top: calc(100% + 6px);
  right: 0;
  z-index: 41;
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  width: var(--tor-filter-picker-w);
  max-width: calc(100vw - 48px);
  padding: var(--tor-space-3);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-popover);
  background: var(--color-bg-overlay);
  box-shadow: var(--tor-shadow-md);
  animation: tgp-in var(--tor-motion-fast) var(--tor-ease-out);
}
@keyframes tgp-in {
  from {
    opacity: 0;
    transform: translateY(4px);
  }
  to {
    opacity: 1;
    transform: none;
  }
}
@media (prefers-reduced-motion: reduce) {
  .tgp-pop {
    animation: none;
  }
}
.tgp-search {
  height: var(--tor-control-h);
  box-sizing: border-box;
  padding: 0 var(--tor-space-2);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
}
.tgp-search:focus-visible {
  outline: 2px solid var(--tor-focus-ring, var(--color-focus-ring));
  outline-offset: -1px;
}
.tgp-body {
  display: flex;
  gap: var(--tor-space-2);
  min-height: 0;
}
.tgp-nav {
  flex: none;
  width: var(--tor-filter-picker-nav-w);
  display: flex;
  flex-direction: column;
  gap: 1px;
  overflow-y: auto;
  max-height: var(--tor-filter-picker-max-h);
}
.tgp-navrow {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--tor-space-1);
  height: var(--tor-filter-picker-row-h);
  box-sizing: border-box;
  padding: 0 var(--tor-space-2) 0 var(--tor-space-3);
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
  text-align: left;
}
.tgp-navrow:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.tgp-navrow.active {
  background: var(--color-nav-item-bg-active);
  color: var(--color-nav-item-text-active);
}
.tgp-navrow.dim {
  color: var(--color-text-muted);
}
.tgp-navcount {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.tgp-navrow.active .tgp-navcount {
  color: var(--color-nav-item-text-active);
}
.tgp-list {
  list-style: none;
  margin: 0;
  padding: 0;
  flex: 1;
  min-width: 0;
  max-height: var(--tor-filter-picker-max-h);
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 1px;
}
.tgp-sec {
  position: sticky;
  top: 0;
  z-index: 1;
  background: var(--color-bg-overlay);
}
.tgp-sechead {
  margin: 0;
  padding: var(--tor-space-2) var(--tor-space-2) var(--tor-space-1);
  font-size: var(--tor-text-2xs);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  color: var(--color-text-muted);
}
.tgp-row {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  width: 100%;
  min-width: 0;
  height: var(--tor-filter-picker-row-h);
  box-sizing: border-box;
  padding: 0 var(--tor-space-2);
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
  text-align: left;
}
.tgp-row:hover,
.tgp-row.active {
  background: var(--color-control-bg-hover);
}
.tgp-row:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
/* the picked dimension carries the accent pair (selection state) */
.tgp-row.picked {
  background: var(--color-accent-bg-subtle);
  color: var(--color-nav-item-text-active);
}
.tgp-key {
  flex: none;
  font-size: var(--tor-text-xs);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.tgp-prefix {
  color: var(--color-text-muted);
}
.tgp-name {
  flex: 1;
  min-width: 0;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-sm);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.tgp-row:hover .tgp-name,
.tgp-row.active .tgp-name,
.tgp-row.picked .tgp-name {
  color: inherit;
}
.tgp-type,
.tgp-tag {
  flex: none;
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
}
.tgp-tag {
  padding: 0 6px;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
}
.tgp-mark {
  color: var(--color-text-muted);
  flex: none;
}
.tgp-note {
  margin: 0;
  padding: var(--tor-space-2);
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
</style>

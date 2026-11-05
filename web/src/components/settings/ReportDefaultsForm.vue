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
 */
import { computed, onMounted, ref, watch } from 'vue'
import { NSelect } from 'naive-ui'
import { api } from '@/api/client'
import { useToastStore } from '@/stores/toast'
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
const saving = ref(false)
const loadedGroupBy = ref('')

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
const tabLabel = (token: string) => TABS.find((t) => t.token === token)?.label ?? token

/** the editor's working copy (ordered tokens); loadedTabs is what the
 *  server had when the form loaded — save() compares against it */
const tabs = ref<string[]>(['suites'])
const loadedTabs = ref<string[]>(['suites'])
const savingTabs = ref(false)

const inactiveTabs = computed(() => TABS.filter((t) => !tabs.value.includes(t.token)).map((t) => t.token))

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
 *  server performs in EffectiveGroupings) */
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

async function load() {
  if (!props.project) return
  loading.value = true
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
    const stored = kv.data?.find((e) => e.key === 'grouping_options')?.value
    tabs.value = Array.isArray(stored) && stored.length > 0 && stored.every((t) => typeof t === 'string')
      ? (stored as string[])
      : ['suites']
    loadedTabs.value = [...tabs.value]
  } catch (err) {
    toast.error(`Report defaults not loaded: ${(err as Error).message}`)
  } finally {
    loading.value = false
  }
}

onMounted(load)
watch(() => props.project, load)

async function save(v: string | null) {
  if (!v) return
  saving.value = true
  try {
    const res = await api<{ data?: ReportSettings }>(`/api/v1/projects/${encodeURIComponent(props.project)}/report/settings`, {
      method: 'PUT',
      body: { defaultGroupBy: v },
    })
    current.value = res.data?.defaultGroupBy ?? v
    loadedGroupBy.value = current.value
    toast.success('Report defaults saved')
  } catch (err) {
    toast.error(`Not saved: ${(err as Error).message}`)
    current.value = loadedGroupBy.value
  } finally {
    saving.value = false
  }
}

function addTab(token: string) {
  if (!tabs.value.includes(token)) tabs.value = [...tabs.value, token]
}

function removeTab(token: string) {
  tabs.value = tabs.value.filter((t) => t !== token)
}

function moveTab(i: number, dir: -1 | 1) {
  const j = i + dir
  if (j < 0 || j >= tabs.value.length) return
  const next = [...tabs.value]
  ;[next[i], next[j]] = [next[j]!, next[i]!]
  tabs.value = next
}

async function saveTabs() {
  savingTabs.value = true
  try {
    await api(`/api/v1/projects/${encodeURIComponent(props.project)}/settings`, {
      method: 'PUT',
      body: { values: { grouping_options: tabs.value } },
    })
    loadedTabs.value = [...tabs.value]
    toast.success('Grouping tabs saved')
  } catch (err) {
    toast.error(`Grouping tabs not saved: ${(err as Error).message}`)
    tabs.value = [...loadedTabs.value]
  } finally {
    savingTabs.value = false
  }
}
</script>

<template>
  <section
    class="card"
    aria-labelledby="rd-h"
  >
    <header class="head">
      <div>
        <h2 id="rd-h">
          Report defaults
        </h2>
        <p class="hint">
          The grouping for the test-selection hierarchy in reports. The tabs
          are set here once; every report renders exactly them, in this
          order. The Flat list is always offered regardless — every tab
          here is hide-able, all of them too (only Flat stays).
        </p>
      </div>
    </header>

    <div class="row">
      <label
        id="gt-lbl"
        class="lbl"
      >Grouping tabs</label>
      <div
        class="tabs"
        aria-labelledby="gt-lbl"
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
                class="tbtn"
                :disabled="i === 0 || savingTabs"
                :aria-label="`Move ${tabLabel(tok)} tab up`"
                :data-testid="`report-tab-${tok}-up`"
                @click="moveTab(i, -1)"
              >↑</button>
              <button
                type="button"
                class="tbtn"
                :disabled="i === tabs.length - 1 || savingTabs"
                :aria-label="`Move ${tabLabel(tok)} tab down`"
                :data-testid="`report-tab-${tok}-down`"
                @click="moveTab(i, 1)"
              >↓</button>
              <button
                type="button"
                class="tbtn rm"
                :disabled="savingTabs"
                :aria-label="`Remove the ${tabLabel(tok)} tab`"
                :data-testid="`report-tab-${tok}-rm`"
                @click="removeTab(tok)"
              >✕</button>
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
            class="tabadd"
            :disabled="savingTabs"
            :aria-label="`Add the ${tabLabel(tok)} tab`"
            :data-testid="`report-tab-add-${tok}`"
            @click="addTab(tok)"
          >
            + {{ tabLabel(tok) }}
          </button>
        </div>
        <button
          type="button"
          class="tabsave"
          :disabled="savingTabs || tabs.join() === loadedTabs.join()"
          data-testid="report-grouping-tabs-save"
          @click="saveTabs"
        >
          {{ savingTabs ? 'saving…' : 'Save tabs' }}
        </button>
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
        :disabled="saving || !groupByOptions.length"
        placeholder="Choose a grouping"
        data-testid="report-default-groupby"
        style="width: 260px"
        aria-labelledby="rgb-lbl"
        @update:value="save"
      />
    </div>
  </section>
</template>

<style scoped>
.card {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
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
.tabpos {
  font-size: 11px;
  color: var(--color-text-muted);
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
  font-size: 11px;
  line-height: 1;
  cursor: pointer;
}
.tbtn:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.tbtn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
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
.tabadd:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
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
.tabsave {
  align-self: flex-start;
  padding: 2px 12px;
  min-height: 26px;
  border: 1px solid var(--color-accent-border);
  border-radius: var(--tor-radius-control);
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.tabsave:hover:not(:disabled) {
  background: var(--color-nav-item-bg-active-hover, var(--color-accent-bg-subtle));
}
.tabsave:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.tabsave:disabled {
  opacity: 0.5;
  cursor: default;
}
</style>

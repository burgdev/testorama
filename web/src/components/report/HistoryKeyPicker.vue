<script setup lang="ts">
/**
 * HistoryKeyPicker (openspec add-report-v3, task 2.2 — item 5): the
 * picker over the UNION of label kinds + property keys across the
 * history's runs ("different test runs can have different properties,
 * but of course labels as well" — the union, never one run's set).
 * Chosen keys render per attempt on the history rows; the choice
 * persists per user via the historyPrefs pinia store (the
 * `history_columns` user-pref plane, per project).
 *
 * The vocabulary is DATA-DRIVEN (the loaded attempts), unlike v2's
 * LabelBadges which listed the project's label-kind registry — a run
 * carrying a property no registry knows still offers it here, and a
 * registry kind this history never carried stays absent (noise
 * control). Each key row samples its distinct values so the union's
 * shape is visible before committing.
 */
import { computed, nextTick, ref, watch } from 'vue'
import { SvgIcon, allureIcons } from '@allurereport/web-components/core'
import { PreactIsland } from '@/lib/preactIsland'
import TorPopover from '@/components/ui/TorPopover.vue'
import type { HistoryItem } from '@/api/types'
import { historyColumnKey, useHistoryPrefs } from '@/stores/historyPrefs'

/** the narrow read surface this picker consumes: per-row labels + the
 *  owning run's id/properties. HistoryItem satisfies it structurally
 *  (the history tab); the MATRIX tab (fix-compare-unified item 1b)
 *  feeds doc-derived sibling rows — same testrun, no property lane. */
export type HistoryPickerRow = Pick<HistoryItem, 'labels'> & {
  testrun?: { id?: string; properties?: Record<string, string> }
}

const props = defineProps<{ rows: HistoryPickerRow[]; project: string }>()

const store = useHistoryPrefs()
const open = ref(false)
const search = ref('')
const filterEl = ref<HTMLInputElement | null>(null)

/** S6: the picker rides TorPopover (kind dialog, 340px panel) — the
 *  primitive owns anchoring, clamping, outside-close, Esc and the
 *  focus return; the hand-rolled placement + the document click
 *  listener + the resize observer are retired with it (L4/L15). The
 *  search input takes focus on open (the combobox law).
 *
 * PLACEMENT bottom-START (fix-audit-cluster-3, finding 7): every
 * mount of this picker sits at the LEFT edge of its chip/facet bar,
 * deep in the content area. vueuc's align-flip demotes bottom-end
 * whenever the 340px panel cannot end-align (target.right +
 * target.w < panel.w): it served bottom-start at 820 (dx=0,
 * accidentally fine) and bottom-CENTER at 1440 (dx=-128, the panel
 * hanging over the expanded rail). bottom-start lands the panel's
 * left edge on the trigger's left edge at EVERY width — under its
 * own trigger, right of the rail, inside its own pane — and vueuc
 * never flips it (a content pane always has room to the right).
 */
/** the UNION across runs: label kinds from the attempts' labels,
 *  property keys from the owning runs' properties — each with its
 *  distinct values (attempt-weighted count shown per key). */
const union = computed(() => {
  const labels = new Map<string, Map<string, number>>()
  const propsByRun = new Map<string, Record<string, string>>()
  const propAttempts = new Map<string, number>()
  for (const r of props.rows) {
    for (const l of r.labels ?? []) {
      if (!l.name) continue
      const vals = labels.get(l.name) ?? new Map<string, number>()
      vals.set(l.value, (vals.get(l.value) ?? 0) + 1)
      labels.set(l.name, vals)
    }
    const rid = r.testrun?.id ?? ''
    if (rid && !propsByRun.has(rid) && r.testrun?.properties) {
      propsByRun.set(rid, r.testrun.properties)
    }
  }
  for (const r of props.rows) {
    const rid = r.testrun?.id ?? ''
    if (!rid || !propsByRun.has(rid)) continue
    for (const key of Object.keys(propsByRun.get(rid) ?? {})) {
      propAttempts.set(key, (propAttempts.get(key) ?? 0) + 1)
    }
  }
  const labelRows = [...labels.entries()]
    .map(([kind, vals]) => ({
      token: historyColumnKey('label', kind),
      lane: 'label' as const,
      key: kind,
      values: [...vals.entries()].sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0])).map(([v]) => v),
      count: [...vals.values()].reduce((a, b) => a + b, 0),
    }))
    .sort((a, b) => a.key.localeCompare(b.key))
  const propRows = [...propAttempts.entries()]
    .map(([key, count]) => ({
      token: historyColumnKey('prop', key),
      lane: 'prop' as const,
      key,
      values: [...new Set(props.rows.filter((r) => r.testrun?.id && r.testrun.properties && key in r.testrun.properties).map((r) => r.testrun!.properties![key]))],
      count,
    }))
    .sort((a, b) => a.key.localeCompare(b.key))
  return { labels: labelRows, props: propRows }
})

const chosen = computed(() => new Set(store.columnsFor(props.project)))

const shownLabels = computed(() => {
  const q = search.value.trim().toLowerCase()
  return q ? union.value.labels.filter((r) => r.key.toLowerCase().includes(q)) : union.value.labels
})
const shownProps = computed(() => {
  const q = search.value.trim().toLowerCase()
  return q ? union.value.props.filter((r) => r.key.toLowerCase().includes(q)) : union.value.props
})

function toggle(token: string) {
  const next = [...chosen.value]
  const i = next.indexOf(token)
  if (i >= 0) next.splice(i, 1)
  else next.push(token)
  void store.setColumns(props.project, next)
}

const chosenCount = computed(() => {
  const valid = new Set([...union.value.labels, ...union.value.props].map((r) => r.token))
  return [...chosen.value].filter((t) => valid.has(t)).length
})

/** sample values shown per row: first 2 + a "+n more" hint */
function sample(vals: string[]): string {
  if (!vals.length) return '(no values)'
  const head = vals.slice(0, 2).join(', ')
  return vals.length > 2 ? `${head} +${vals.length - 2} more` : head
}

watch(open, (on) => {
  if (!on) return
  void store.load()
  void nextTick(() => filterEl.value?.focus())
})

/** a remembered column the current history no longer carries (the
 *  preference outlives the data) never renders — the chosen count only
 *  counts keys the union still offers */
</script>

<template>
  <span class="hkp">
    <TorPopover
      v-model:open="open"
      kind="dialog"
      label="Choose history columns"
      placement="bottom-start"
      :width="340"
    >
      <template #trigger="{ props: tp }">
        <button
          v-bind="tp"
          class="hkp-btn"
          type="button"
          :title="`Choose which labels and properties each attempt shows (a personal preference, remembered per project)${chosenCount ? ` — ${chosenCount} chosen` : ''}`"
          data-testid="history-key-picker-toggle"
        >
          <PreactIsland
            :comp="SvgIcon"
            :island-props="{ id: allureIcons.lineLayoutsColumns2, size: 'xs' }"
            class="hkp-ic"
          />
          <span>columns</span>
          <span
            v-if="chosenCount"
            class="hkp-count tor-nums"
            data-testid="history-key-picker-count"
          >{{ chosenCount }}</span>
        </button>
      </template>
      <div
        class="hkp-pop"
        data-testid="history-key-picker"
      >
        <div class="hkp-head">
          <p class="hkp-title">
            Labels &amp; properties per attempt
          </p>
        </div>
        <input
          ref="filterEl"
          v-model="search"
          class="hkp-search"
          type="text"
          placeholder="Search keys…"
          spellcheck="false"
          data-testid="history-key-search"
        >
        <p
          v-if="!shownLabels.length && !shownProps.length"
          class="hkp-empty"
        >
          No label or property keys across this history.
        </p>
        <div
          v-else
          class="hkp-list"
          role="group"
          aria-label="Label kinds"
        >
          <p
            v-if="shownLabels.length"
            class="hkp-lane"
          >
            labels
          </p>
          <button
            v-for="r in shownLabels"
            :key="r.token"
            class="hkp-row tor-ring-inset"
            type="button"
            role="menuitemcheckbox"
            :aria-checked="chosen.has(r.token)"
            :data-testid="`history-key-${r.key}`"
            @click="toggle(r.token)"
          >
            <span class="hkp-check">{{ chosen.has(r.token) ? '✓' : '' }}</span>
            <span class="tor-mono">{{ r.key }}</span>
            <span class="hkp-sample">{{ sample(r.values) }}</span>
            <span class="hkp-count tor-nums">{{ r.count }}</span>
          </button>
          <p
            v-if="shownProps.length"
            class="hkp-lane"
          >
            properties
          </p>
          <button
            v-for="r in shownProps"
            :key="r.token"
            class="hkp-row tor-ring-inset"
            type="button"
            role="menuitemcheckbox"
            :aria-checked="chosen.has(r.token)"
            :data-testid="`history-prop-${r.key}`"
            @click="toggle(r.token)"
          >
            <span class="hkp-check">{{ chosen.has(r.token) ? '✓' : '' }}</span>
            <span class="tor-mono">{{ r.key }}</span>
            <span class="hkp-sample">{{ sample(r.values) }}</span>
            <span class="hkp-count tor-nums">{{ r.count }}</span>
          </button>
        </div>
      </div>
    </TorPopover>
  </span>
</template>

<style scoped>
.hkp {
  position: relative;
  display: inline-flex;
  flex: none;
}
.hkp-btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  border: 1px dashed var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: none;
  padding: 1px 8px;
  color: var(--color-text-muted);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
  white-space: nowrap;
}
.hkp-btn:hover {
  color: var(--color-text-primary);
  border-color: var(--color-border-strong);
}
.hkp-ic :deep(svg) {
  display: block;
}
.hkp-count {
  padding: 0 5px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  line-height: 15px;
}
/* the popover's geometry is MEASURED (fix-history-matrix): left/
 * right/max-width ride the inline :style — anchored to the trigger,
 * clamped to the content area (never under the sidenav). The CSS
 * right:0/top stay the no-measure fallback (and the vertical anchor). */
/* the panel CONTENT (S6: TorPopover owns the surface, the anchoring
 * and the reveal — the placement engine retired with it) */
.hkp-pop {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  margin: calc(var(--tor-space-3) * -1); /* eat the panel's padding:
   * the list rows bleed to the panel edge like the old 12px gutter */
}
.hkp-head {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
}
.hkp-title {
  margin: 0;
  flex: 1;
  font-size: var(--tor-text-xs);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: var(--tor-tracking-caps);
  color: var(--color-text-muted);
}
.hkp-search {
  height: 28px;
  padding: 0 8px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
}
.hkp-list {
  max-height: 260px;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 1px;
}
.hkp-lane {
  margin: var(--tor-space-2) 0 2px;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  text-transform: uppercase;
  letter-spacing: var(--tor-tracking-caps);
}
.hkp-row {
  display: flex;
  align-items: baseline;
  gap: 6px;
  width: 100%;
  padding: 5px 8px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
  text-align: left;
}
.hkp-row:hover {
  background: var(--color-control-bg-hover);
}
.hkp-check {
  width: 12px;
  flex: none;
  color: var(--color-intent-primary-text);
}
.hkp-row .tor-mono {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: 40%;
}
.hkp-sample {
  flex: 1;
  min-width: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.hkp-row .hkp-count {
  flex: none;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  line-height: inherit;
  border: 0;
  background: none;
  padding: 0;
}
.hkp-empty {
  margin: 0;
  padding: 6px 8px;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
</style>

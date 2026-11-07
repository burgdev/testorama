<script setup lang="ts">
/**
 * RegistryLane (openspec add-defect-view-refactoring §2.3, slice S1):
 * the Defects tab's master pane, moved verbatim out of DefectsView —
 * the toolbar (lifecycle switch, title search), the bulk bar, and the
 * sortable registry table. The shell owns the data and the actions;
 * this lane renders and emits. Every class, testid and aria attribute
 * is the monolith's own.
 */
import { computed } from 'vue'
import TorIcon from '@/components/TorIcon.vue'
import RegistryRow from '@/components/defects/RegistryRow.vue'
import type { RegistrySortKey } from '@/composables/useDefectsRoute'
import type { SignatureDefect } from '@/components/defects/signature'

const props = defineProps<{
  rows: SignatureDefect[]
  lifecycle: 'open' | 'closed'
  openTotal: number
  closedTotal: number
  search: string
  sortKey: RegistrySortKey
  sortDir: 'asc' | 'desc'
  selectedIds: Set<string>
  selectedDefectId: string
  /** id of the in-flight action (disables its controls) */
  acting: string
  allShownSelected: boolean
}>()

const emit = defineEmits<{
  life: [v: 'open' | 'closed']
  'update:search': [v: string]
  sort: [k: RegistrySortKey]
  'toggle-row': [d: SignatureDefect, on: boolean]
  'toggle-all': [on: boolean]
  bulk: [to: string]
  clear: []
  open: [id: string]
  transition: [d: SignatureDefect, to: string]
}>()

const searchModel = computed({
  get: () => props.search,
  set: (v: string) => emit('update:search', v),
})

function sortAria(k: RegistrySortKey): 'ascending' | 'descending' | undefined {
  return props.sortKey === k ? (props.sortDir === 'desc' ? 'descending' : 'ascending') : undefined
}
</script>

<template>
  <div class="master">
    <div class="reg-toolbar">
      <div
        class="segmented"
        role="tablist"
        aria-label="Defect lifecycle"
      >
        <button
          v-for="lk in ['open', 'closed'] as const"
          :key="lk"
          class="seg"
          type="button"
          role="tab"
          :aria-selected="lifecycle === lk"
          :data-testid="`lifecycle-${lk}`"
          @click="emit('life', lk)"
        >
          {{ lk === 'open' ? 'Open' : 'Closed' }}
          <span class="seg-n tor-nums">{{ lk === 'open' ? openTotal : closedTotal }}</span>
        </button>
      </div>
      <input
        v-model="searchModel"
        class="find"
        type="search"
        placeholder="Find defect…"
        aria-label="Find defect by title"
        data-testid="defect-search"
      >
    </div>

    <div
      v-if="selectedIds.size"
      class="bulkbar"
      data-testid="bulk-bar"
    >
      <span class="tor-nums">{{ selectedIds.size }} selected</span>
      <button
        class="btn"
        type="button"
        :disabled="acting === 'bulk'"
        @click="emit('bulk', 'fixed')"
      >
        Close as fixed
      </button>
      <button
        class="btn"
        type="button"
        :disabled="acting === 'bulk'"
        @click="emit('bulk', 'known')"
      >
        Reopen
      </button>
      <button
        class="btn"
        type="button"
        :disabled="acting === 'bulk'"
        @click="emit('bulk', 'invalid')"
      >
        Invalidate
      </button>
      <button
        class="btn ghost"
        type="button"
        @click="emit('clear')"
      >
        Clear
      </button>
    </div>

    <!-- quiet lane empty (ux-overhaul P2): NO second watermark —
         the detail pane's empty state is the one illustration */ -->
    <p
      v-if="!rows.length"
      class="lane-empty"
      data-testid="defect-lane-empty"
    >
      {{ lifecycle === 'open' ? 'No open defects: confirmed suggestions create defects here.' : 'No closed defects: fixed, verified, or invalid defects collect here.' }}
    </p>
    <table
      v-else
      class="reg"
    >
      <thead>
        <tr>
          <th scope="col">
            <input
              type="checkbox"
              class="checkbox"
              :checked="allShownSelected"
              aria-label="Select all shown defects"
              data-testid="bulk-all"
              @change="emit('toggle-all', ($event.target as HTMLInputElement).checked)"
            >
          </th>
          <th
            scope="col"
            :aria-sort="sortAria('title')"
          >
            <button
              class="th-sort"
              type="button"
              @click="emit('sort', 'title')"
            >
              Defect <TorIcon
                :name="sortKey === 'title' ? (sortDir === 'asc' ? 'sort-up' : 'sort-down') : 'sort'"
                :size="11"
              />
            </button>
          </th>
          <th
            scope="col"
            :aria-sort="sortAria('occurrences')"
          >
            <button
              class="th-sort"
              type="button"
              @click="emit('sort', 'occurrences')"
            >
              Count <TorIcon
                :name="sortKey === 'occurrences' ? (sortDir === 'asc' ? 'sort-up' : 'sort-down') : 'sort'"
                :size="11"
              />
            </button>
          </th>
          <th
            scope="col"
            :aria-sort="sortAria('cases')"
          >
            <button
              class="th-sort"
              type="button"
              @click="emit('sort', 'cases')"
            >
              Cases <TorIcon
                :name="sortKey === 'cases' ? (sortDir === 'asc' ? 'sort-up' : 'sort-down') : 'sort'"
                :size="11"
              />
            </button>
          </th>
          <th
            scope="col"
            :aria-sort="sortAria('lastFound')"
          >
            <button
              class="th-sort"
              type="button"
              @click="emit('sort', 'lastFound')"
            >
              Last found <TorIcon
                :name="sortKey === 'lastFound' ? (sortDir === 'asc' ? 'sort-up' : 'sort-down') : 'sort'"
                :size="11"
              />
            </button>
          </th>
          <th
            scope="col"
            :aria-sort="sortAria('updated')"
          >
            <button
              class="th-sort"
              type="button"
              @click="emit('sort', 'updated')"
            >
              Updated <TorIcon
                :name="sortKey === 'updated' ? (sortDir === 'asc' ? 'sort-up' : 'sort-down') : 'sort'"
                :size="11"
              />
            </button>
          </th>
          <th scope="col">
            State
          </th>
        </tr>
      </thead>
      <tbody>
        <RegistryRow
          v-for="d in rows"
          :key="d.id"
          :d="d"
          :selected="selectedIds.has(d.id)"
          :current="d.id === selectedDefectId"
          :acting="acting"
          @toggle="(dd, on) => emit('toggle-row', dd, on)"
          @open="(id) => emit('open', id)"
          @transition="(dd, to) => emit('transition', dd, to)"
        />
      </tbody>
    </table>
  </div>
</template>

<style scoped>
.master {
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-pane);
  background: var(--color-bg-primary);
  padding: var(--tor-space-3) var(--tor-space-4);
  min-width: 0;
  box-shadow: var(--tor-shadow-sm);
}
/* the registry's nowrap columns (title + counts + state select) exceed a
 * narrow pane — the pane scrolls horizontally instead of clipping the
 * state column off-screen (vision review catch) */
.master {
  overflow-x: auto;
}
.reg-toolbar {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  margin-bottom: var(--tor-space-3);
  flex-wrap: wrap;
}
.segmented {
  display: inline-flex;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  overflow: hidden;
}
.seg {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 28px;
  padding: 0 12px;
  border: 0;
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.seg + .seg {
  border-left: 1px solid var(--color-border-default);
}
.seg[aria-selected='true'] {
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
  font-weight: 500;
}
.seg-n {
  font-size: var(--tor-text-xs);
  opacity: 0.85;
}
.find {
  flex: 1;
  min-width: 160px;
  height: 28px;
  padding: 0 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
}
.bulkbar {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  padding: var(--tor-space-2) var(--tor-space-3);
  margin-bottom: var(--tor-space-3);
  border: 1px solid var(--color-accent-border);
  border-radius: var(--tor-radius-control);
  background: var(--color-accent-bg-subtle);
  font-size: var(--tor-text-sm);
  color: var(--color-intent-primary-text);
  flex-wrap: wrap;
}
.bulkbar .btn {
  background: var(--color-bg-overlay);
  color: var(--color-text-primary);
}
/* QUIET LANE EMPTY (ux-overhaul P2): a muted inline note — the ONE
 * watermark per view lives in the detail pane's empty state */
.lane-empty {
  margin: 0;
  padding: var(--tor-space-4) var(--tor-space-3);
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.reg {
  width: 100%;
  border-collapse: separate;
  border-spacing: 0;
  font-size: var(--tor-text-sm);
}
.reg th {
  text-align: left;
  font-weight: 500;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
  text-transform: uppercase;
  letter-spacing: 0.06em;
  padding: 6px 8px;
  border-bottom: 1px solid var(--color-border-subtle);
  background: var(--color-bg-canvas);
  white-space: nowrap;
}
.th-sort {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  border: 0;
  background: none;
  color: inherit;
  font: inherit;
  text-transform: inherit;
  letter-spacing: inherit;
  cursor: pointer;
  padding: 0;
}
.th-sort:hover {
  color: var(--color-text-primary);
}
.reg tbody tr:last-child td {
  border-bottom: 0;
}
.btn {
  height: 28px;
  padding: 0 12px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
  white-space: nowrap;
}
.btn:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.btn:disabled {
  opacity: 0.5;
  cursor: default;
}
.btn.ghost {
  background: none;
}
</style>

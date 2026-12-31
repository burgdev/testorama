<script setup lang="ts">
/**
 * DefaultsSection (add-settings-redesign §3.1): the personal defaults —
 * start page, list views, compare mode, report grouping, dashboards and
 * history columns (read-only rows with Reset). Every value is a
 * registered account pref through the ONE store; instant apply.
 *
 * The three switches under a finger (openspec fix-touch-floors-settings,
 * lot 4, R3 and R4): as `AppearanceSection` does it. Each segment wears
 * `tor-hit`, the house's 44 px band; the clip box let the bands through
 * and the end segments carry the corners it rounded; a label keeps one
 * line (a segment MAY widen to keep it). A ROW FOLLOWS ITS SECTION'S ROOM,
 * whatever the pointer (openspec fix-settings-small-defects, R10): the
 * grouping switch needs 300 px on one line and the control column has it
 * from 524 px of section ((524 - 24) x 3/5); under that the row takes its
 * phone form (the label over its control), at 820 and from 1024 to 1095,
 * where the second rail comes back (204 and 228 beside the label). THE
 * LAYOUT FOLLOWS THE WIDTH, THE FLOOR THE POINTER: the rule lot 4 kept for
 * a finger alone stacked every row with 868 px of room at 1440, and with a
 * mouse the rows stood beside a switch that cut both its labels.
 * Below 360 that switch alone gives up side padding. A fine pointer keeps
 * every box.
 */
import { computed } from 'vue'
import { NSelect } from 'naive-ui'
import { usePref, usePrefsStore } from '@/stores/prefs'
import { IMAGE_MODES, type ImageCompareMode } from '@/lib/prefs/registry'
import { useProjectsStore } from '@/stores/projects'
import SettingRow from './SettingRow.vue'

const prefs = usePrefsStore()
const projects = useProjectsStore()
void projects.load().catch(() => {})

const startPage = usePref('start_page')
const runsView = usePref('testruns_view')
const projectsView = usePref('projects_view')
const compareMode = usePref('compare_mode')
const groupingLast = usePref('grouping_last')
const historyColumns = usePref('history_columns')
const dashboards = usePref('dashboards')

const START_MODES = [
  { value: 'last_project', label: 'Last project I opened' },
  { value: 'projects', label: 'Projects overview' },
  { value: '__pinned', label: 'A specific project' },
]
const startMode = computed({
  get: () => {
    const v = startPage.value.value
    return v === 'last_project' || v === 'projects' ? v : '__pinned'
  },
  set: (m: string) => {
    startPage.set(m === '__pinned' ? (projects.items[0]?.id ?? 'last_project') : m)
  },
})
const pinnedProject = computed({
  get: () => {
    const v = startPage.value.value
    return v !== 'last_project' && v !== 'projects' ? v : null
  },
  set: (id: string | null) => {
    if (id) startPage.set(id)
  },
})
const projectOptions = computed(() =>
  projects.items.map((p) => ({ label: p.name || p.id, value: p.id })),
)

const RUNS_MODES = [
  { value: 'table', label: 'Table' },
  { value: 'cards', label: 'Cards' },
]
const PROJECTS_MODES = [
  { value: 'cards', label: 'Cards' },
  { value: 'list', label: 'List' },
]

/** report grouping memory: "project default" = the map stays empty */
const groupingOwns = computed(() => Object.keys(groupingLast.value.value).length > 0)
function setGrouping(owns: boolean) {
  if (!owns) groupingLast.set({})
  // choosing "remember" needs no write: the next pick in the tree
  // populates the map (an empty map IS remember-with-nothing-yet)
}

const historyCount = computed(() => Object.keys(historyColumns.value.value).length)
const dashCount = computed(() => Object.keys(dashboards.value.value).length)
</script>

<template>
  <section
    class="defaults"
    aria-label="Defaults"
  >
    <div class="rows">
      <SettingRow
        label="Open on"
        help="Where the app lands when you open it."
      >
        <NSelect
          :value="startMode"
          :options="START_MODES"
          size="small"
          style="width: 220px"
          data-testid="pref-start-page"
          @update:value="startMode = $event"
        />
        <NSelect
          v-if="startMode === '__pinned'"
          :value="pinnedProject"
          :options="projectOptions"
          size="small"
          style="width: 220px"
          placeholder="Pick a project"
          data-testid="pref-start-project"
          @update:value="pinnedProject = $event as string"
        />
      </SettingRow>
      <SettingRow
        label="Test runs view"
        help="The default presentation of a project's test runs."
      >
        <div
          class="segmented"
          role="radiogroup"
          aria-label="Test runs view"
          data-testid="pref-runs-view"
        >
          <button
            v-for="opt in RUNS_MODES"
            :key="opt.value"
            type="button"
            role="radio"
            :aria-checked="runsView.value.value === opt.value"
            class="tor-ring-inset tor-hit"
            :class="{ on: runsView.value.value === opt.value }"
            @click="runsView.set(opt.value as 'table' | 'cards')"
          >
            {{ opt.label }}
          </button>
        </div>
      </SettingRow>
      <SettingRow
        label="Projects view"
        help="The projects overview's presentation."
      >
        <div
          class="segmented"
          role="radiogroup"
          aria-label="Projects view"
          data-testid="pref-projects-view"
        >
          <button
            v-for="opt in PROJECTS_MODES"
            :key="opt.value"
            type="button"
            role="radio"
            :aria-checked="projectsView.value.value === opt.value"
            class="tor-ring-inset tor-hit"
            :class="{ on: projectsView.value.value === opt.value }"
            @click="projectsView.set(opt.value as 'cards' | 'list')"
          >
            {{ opt.label }}
          </button>
        </div>
      </SettingRow>
      <SettingRow
        label="Compare mode"
        help="How attachment pairs open in the compare view."
      >
        <NSelect
          :value="compareMode.value.value"
          :options="IMAGE_MODES.map((m) => ({ value: m, label: m === 'side-by-side' ? 'Side by side' : m[0].toUpperCase() + m.slice(1) }))"
          size="small"
          style="width: 180px"
          data-testid="pref-compare-mode"
          @update:value="compareMode.set($event as ImageCompareMode)"
        />
      </SettingRow>
      <SettingRow
        label="Report tree grouping"
        help="Remember the grouping you picked per project, or always start from the project's default."
      >
        <div
          class="segmented grouping"
          role="radiogroup"
          aria-label="Report tree grouping"
          data-testid="pref-grouping"
        >
          <button
            type="button"
            role="radio"
            :aria-checked="!groupingOwns"
            class="tor-ring-inset tor-hit"
            :class="{ on: !groupingOwns }"
            @click="setGrouping(false)"
          >
            Project default
          </button>
          <button
            type="button"
            role="radio"
            :aria-checked="groupingOwns"
            class="tor-ring-inset tor-hit"
            :class="{ on: groupingOwns }"
            @click="setGrouping(true)"
          >
            Remember my choice
          </button>
        </div>
      </SettingRow>
      <SettingRow
        label="History columns"
        :help="`Your per-project column picks (${historyCount} project${historyCount === 1 ? '' : 's'}). Changed from the history tab's column picker.`"
      >
        <button
          type="button"
          class="tor-btn ghost"
          :disabled="!historyCount"
          data-testid="pref-history-reset"
          @click="historyColumns.reset()"
        >
          Reset
        </button>
      </SettingRow>
      <SettingRow
        label="My default dashboards"
        :help="`Your per-project default boards and tab orders (${dashCount} project${dashCount === 1 ? '' : 's'}). Set from a board's context menu.`"
      >
        <button
          type="button"
          class="tor-btn ghost"
          :disabled="!dashCount"
          data-testid="pref-dashboards-reset"
          @click="dashboards.reset()"
        >
          Reset
        </button>
      </SettingRow>
    </div>
    <p class="sync-note">
      {{ prefs.syncLine }}
    </p>
  </section>
</template>

<style scoped>
.defaults {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
  /* the section is its rows' container: a row follows the section's room
   * (the rule at the end) */
  container-type: inline-size;
}
.section-desc {
  margin: 0 0 var(--tor-space-2);
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
  max-width: 65ch;
}
.segmented {
  display: inline-flex;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  overflow: hidden;
}
.segmented button {
  appearance: none;
  border: none;
  background: transparent;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-sm);
  padding: 0 var(--tor-space-4);
  height: var(--tor-control-h);
  cursor: pointer;
}
.segmented button + button {
  border-left: 1px solid var(--color-border-default);
}
.segmented button.on {
  background: var(--color-nav-item-bg-active, var(--color-control-bg-hover));
  color: var(--color-text-primary);
  font-weight: 600;
}
.sync-note {
  margin: var(--tor-space-2) 0 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
}
/* the floor under a finger (openspec fix-touch-floors-settings, lot 4):
   as AppearanceSection's switches */
@media (pointer: coarse) {
  /* the segmented switches: the clip box cut the bands, so it lets them
   * through and the end segments carry the corners it rounded */
  .segmented {
    overflow: visible;
  }
  .segmented button:first-child {
    border-radius: var(--tor-radius-control) 0 0 var(--tor-radius-control);
  }
  .segmented button:last-child {
    border-radius: 0 var(--tor-radius-control) var(--tor-radius-control) 0;
  }
  /* the label keeps one line: a wrapped "Remember my choice" painted over
   * the border once the clip box let go */
  .segmented button {
    white-space: nowrap;
  }
}
/* the grouping switch's two labels need 235 px of text, and it stands 300
   wide with the house's padding: below a 360 window the topic is narrower
   than that (264 at 320), so this switch's padding steps down with the
   window, 16 px again from 360 up, and no other switch gives any */
@media (pointer: coarse) and (max-width: 640px) {
  .segmented.grouping button {
    padding: 0 clamp(var(--tor-space-1-5), calc((100vw - 296px) / 4), var(--tor-space-4));
  }
}
/* a row follows its SECTION's room, whatever the pointer (openspec
   fix-settings-small-defects, R10): under 524 px the label stands over its
   control, as at 640 and below; from 524 the control column reaches the
   grouping switch's 300 ((524 - 24) x 3/5) and the rows stand beside their
   label under a finger as with a mouse. The layout follows the width, the
   floor the pointer: the rule touch-floors-settings kept for a finger
   alone stacked every row with 868 px of room at 1440 */
@container (width < 524px) {
  .rows :deep(.setting-row) {
    grid-template-columns: 1fr;
    gap: var(--tor-space-3);
  }
}
</style>

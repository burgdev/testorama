<script setup lang="ts">
/**
 * RunsGroupHeader (openspec fix-defect-runs-parity, opus 4.3/1.1/1.2/
 * 1.6/5.1/5.2): ONE group header of the shared runs surface — the same
 * band for every grouping and every subject kind.
 *
 * THE BAND (opus 1.1): the header is a RAISED band (weight 600, sticky
 * at the pane's top while its rows scroll) over the primary-background
 * rows — the flat striped list the UX review diagnosed is gone: header
 * and rows are now two planes.
 *
 * THE BLOCK (opus 1.2): line 1 carries the identity + the count; line
 * 2 carries the run's properties (when it has them); ONE border under
 * the whole block. The count reads the Allure tree-group anatomy
 * (opus 1.6): a Counter island in the failed tone + a muted tabular
 * 'of N' — the full sentence rides the title/aria (values stay text,
 * never tooltip-only).
 *
 * 5.1: a click anywhere on the band proxies the chevron toggle (a
 * click on any interactive element inside — the run link, the popover
 * trigger — keeps its own meaning; the M8 nesting law holds).
 * 5.2: the popover reads the overlay surface (bg-overlay +
 * shadow-overlay + radius 8), takes focus on open, and returns it to
 * its trigger on close.
 */
import { nextTick, ref } from 'vue'
import { PreactIsland } from '@/lib/preactIsland'
import { Counter } from '@allurereport/web-components/core'
import { relTime } from '@/lib/format'
import { runNameTail, shortRunId } from '@/lib/runIdentity'
import { useSpaceNav } from '@/lib/spaceNav'
import TorIcon from '@/components/TorIcon.vue'

/** one group's display shape (built by RunsSurface) */
export interface RunsGroupData {
  kind: 'run' | 'case'
  /** the expansion key: testrunId under runs, caseId under tests */
  key: string
  /** the count sentence's parts: matched n, total m (null = unknown) */
  countMatched: number
  countTotal: number | null
  /** the FULL sentence (title + aria — opus 1.6) */
  countSentence: string
  /** the visible tail after the Counter island ('of N' | 'of N runs matched') */
  countTailText: string
  lastAt: number
  /** kind 'run' facts */
  runTitle: string
  branch: string
  /** the props line (chosen-first, capped) + the hidden rest + all */
  lineProps: [string, string][]
  hiddenProps: [string, string][]
  allProps: [string, string][]
  /** kind 'case': the case's full-name label */
  label: string
}

const props = defineProps<{
  project: string
  group: RunsGroupData
  expanded: boolean
  /** the popover's open state is the surface's (one at a time) */
  propsOpen: boolean
  /** the tree's roving tabindex (fix-ui-polish item 8): 0 on the
   *  surface's ONE focused stop, -1 on every other band */
  treeTabindex?: number
}>()

const emit = defineEmits<{
  toggle: []
  'toggle-props': []
}>()

const { projectParams } = useSpaceNav()

const popoverEl = ref<HTMLElement | null>(null)
/** the +N trigger, for the focus return on close (opus 5.2) */
const moreBtnEl = ref<HTMLButtonElement | null>(null)

/** the band's proxy click (opus 5.1): anything interactive inside the
 *  band keeps its own meaning — only the quiet surface toggles */
function onBandClick(e: MouseEvent) {
  const t = e.target as HTMLElement | null
  if (t?.closest?.('a, button, [role="button"], [role="dialog"]')) return
  emit('toggle')
}

/** focus the popover on open (opus 5.2) */
async function afterOpen() {
  await nextTick()
  popoverEl.value?.focus()
}

/** the surface flips propsOpen; the focus law rides the watcher-less
 *  pair: open → focus in; close → focus back to the trigger */
function onToggleProps() {
  const wasOpen = props.propsOpen
  emit('toggle-props')
  if (wasOpen) moreBtnEl.value?.focus()
  else void afterOpen()
}

function groupTail(): string {
  return runNameTail(props.group.runTitle) ?? props.group.runTitle ?? ''
}
</script>

<template>
  <!-- opus 1.1/1.2: the RAISED band — identity + count on line 1, the
       props on line 2, ONE border under the block; sticky while the
       group's rows scroll past. fix-ui-polish item 8: the band is the
       tree's LEVEL-1 treeitem (the surface owns the key walk); the
       disclosure button keeps its own aria pair (the pinned M8
       contract) and joins the band's single stop at tabindex -1 -->
  <div
    class="r-head"
    :class="{ open: expanded }"
    role="treeitem"
    :aria-expanded="expanded"
    :aria-level="1"
    :tabindex="treeTabindex ?? 0"
    :data-tree-key="group.key"
    @click="onBandClick"
  >
    <div class="r-headrow">
      <button
        class="r-gtoggle"
        type="button"
        tabindex="-1"
        :aria-expanded="expanded"
        :aria-controls="`runs-group-rows-${group.key}`"
        :data-testid="group.kind === 'run' ? `runs-toggle-${group.key}` : `runs-case-toggle-${group.key}`"
        :title="
          expanded
            ? group.kind === 'run'
              ? `Hide the tests in run ${group.key}`
              : `Hide the runs of ${group.label}`
            : group.kind === 'run'
              ? `Show the tests in run ${group.key}`
              : `Show the runs of ${group.label}`
        "
        :aria-label="
          expanded
            ? group.kind === 'run'
              ? `Hide the tests in run ${group.key}`
              : `Hide the runs of ${group.label}`
            : group.kind === 'run'
              ? `Show the tests in run ${group.key}`
              : `Show the runs of ${group.label}`
        "
        @click.stop="emit('toggle')"
      >
        <span
          class="r-caret"
          :class="{ open: expanded }"
          aria-hidden="true"
        ><TorIcon
          name="chevron-down"
          :size="12"
        /></span>
      </button>
      <template v-if="group.kind === 'run'">
        <router-link
          class="r-run tor-mono"
          tabindex="-1"
          :to="{
            name: 'testrun-report',
            params: { ...projectParams(project), testrunId: group.key },
          }"
          :title="`open test run ${group.key}`"
        >{{ shortRunId(group.key) }}</router-link>
        <span
          class="r-title"
          :title="group.runTitle"
        >{{ groupTail() }}</span>
        <span
          v-if="group.branch"
          class="r-branch"
          :title="`branch ${group.branch}`"
        >{{ group.branch }}</span>
      </template>
      <span
        v-else
        class="r-case-name"
        :title="group.label"
      >{{ group.label }}</span>
      <span class="r-fill" />
      <!-- opus 1.6: the tree-group count anatomy — a Counter island in
           the failed tone + a muted tabular 'of N'; the full sentence
           rides title + aria-label (never tooltip-only values) -->
      <span
        class="r-count"
        :data-testid="`runs-count-${group.key}`"
        :title="group.countSentence"
        :aria-label="group.countSentence"
      >
        <PreactIsland
          class="r-count-n"
          :comp="Counter"
          :island-props="{ count: group.countMatched, size: 's', status: 'failed' }"
        /><span class="r-count-of tor-nums">{{ group.countTailText }}</span>
      </span>
      <span
        class="r-when"
        :title="String(group.lastAt)"
      >{{ relTime(group.lastAt) }}</span>
    </div>
    <!-- opus 1.2: line 2 — the run's properties (the history view's
         chosen subset first, the ad-hoc keys after; branch rides its
         own chip above, never duplicated), the FULL set one popover
         away. The line stays visible when the group's rows are
         collapsed: it is header metadata, not row content -->
    <div
      v-if="group.kind === 'run' && group.lineProps.length"
      class="r-propline"
      :data-testid="`runs-props-${group.key}`"
    >
      <span
        v-for="[k, v] in group.lineProps"
        :key="k"
        class="r-prop"
        :title="`${k} = ${v}`"
      >{{ k }}={{ v }}</span>
      <button
        v-if="group.hiddenProps.length"
        ref="moreBtnEl"
        class="r-props-more"
        type="button"
        tabindex="-1"
        :aria-expanded="propsOpen"
        :aria-controls="`runs-propop-${group.key}`"
        :data-testid="`runs-props-more-${group.key}`"
        :title="`Show every property of run ${group.key}`"
        @click.stop="onToggleProps"
      >
        +{{ group.hiddenProps.length }}
      </button>
    </div>
  </div>
  <!-- opus 5.2: the full-set popover — the overlay surface, focus in
       on open, focus back to the trigger on close; the Labels grid
       grammar (key left, value right) -->
  <div
    v-if="group.kind === 'run' && propsOpen && group.lineProps.length"
    class="r-propwrap"
  >
    <div
      :id="`runs-propop-${group.key}`"
      ref="popoverEl"
      class="r-propop"
      role="dialog"
      tabindex="-1"
      :aria-label="`Properties of test run ${group.runTitle || group.key}`"
      :data-testid="`runs-propop-${group.key}`"
    >
      <dl class="r-propop-grid">
        <template
          v-for="[k, v] in group.allProps"
          :key="k"
        >
          <dt class="tor-mono">
            {{ k }}
          </dt>
          <dd>{{ v }}</dd>
        </template>
      </dl>
    </div>
  </div>
</template>

<style scoped>
/* ══ opus 1.1: the RAISED band — sticky while its rows scroll */
.r-head {
  position: sticky;
  top: 0;
  z-index: 5;
  min-width: 0;
  background: var(--color-bg-raised);
  border-bottom: 1px solid var(--color-border-default);
  cursor: pointer;
}
.r-headrow {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  width: 100%;
  height: 36px;
  padding: 0 var(--tor-space-1);
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  font-weight: 600;
}
.r-head:hover {
  background: var(--color-control-bg-hover);
}
/* the treeitem's own focus ring (fix-ui-polish item 8: the band
 * carries the tree's roving tab stop) */
.r-head:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
/* the disclosure button: the band's chevron, its own tab stop */
.r-gtoggle {
  flex: none;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  align-self: stretch;
  width: 26px;
  border: 0;
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
}
.r-gtoggle:hover {
  color: var(--color-text-primary);
}
.r-gtoggle:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.r-caret {
  color: var(--color-text-muted);
  transition: transform var(--tor-motion-fast) cubic-bezier(0.25, 1, 0.5, 1);
}
.r-caret.open {
  transform: rotate(0deg);
}
.r-caret:not(.open) {
  transform: rotate(-90deg);
}
/* reduced motion: the chevron rotation is instant, never animated */
@media (prefers-reduced-motion: reduce) {
  .r-caret {
    transition: none;
  }
}
.r-run {
  display: inline-flex;
  align-items: center;
  align-self: stretch;
  color: var(--color-link-text);
  text-decoration: none;
  font-size: var(--tor-text-sm);
}
.r-run:hover {
  text-decoration: underline;
}
.r-run:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.r-title {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--color-text-secondary);
  font-weight: 400;
}
.r-branch {
  flex: none;
  padding: 1px 8px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-2xs);
  font-weight: 400;
  max-width: 160px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.r-fill {
  flex: 1;
}
/* opus 1.6: the count anatomy — Counter island (failed tone) + muted
 * tabular 'of N'; the sentence rides title/aria on the wrapper */
.r-count {
  flex: none;
  display: inline-flex;
  align-items: center;
  gap: 5px;
  white-space: nowrap;
}
.r-count-n {
  display: inline-flex;
}
.r-count-of {
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.r-when {
  flex: none;
  width: 7ch;
  text-align: right;
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
  font-weight: 400;
}
/* the case-group label under By test name */
.r-case-name {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--color-text-primary);
}
/* opus 1.2: line 2 — the props line inside the band block */
.r-propline {
  display: flex;
  align-items: center;
  gap: 4px;
  flex-wrap: wrap;
  padding: 2px var(--tor-space-1) 4px 26px;
}
/* the quiet prop chip: the history view's key=value grammar, mono,
 * never below the 12px content floor */
.r-prop {
  flex: none;
  display: inline-flex;
  align-items: center;
  max-width: 220px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  padding: 0 6px;
  height: 18px;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  background: transparent;
  color: var(--color-text-muted);
  font-size: var(--tor-text-min);
}
.r-props-more {
  flex: none;
  display: inline-flex;
  align-items: center;
  padding: 0 6px;
  height: 18px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-min);
  cursor: pointer;
}
.r-props-more:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.r-props-more:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
</style>
<!-- the popover styles are GLOBAL (opus 5.2): the popover renders as a
     sibling of the sticky band, so scoped styles would still apply —
     but the dialog must not inherit the band's sticky context -->
<style>
/* the full-set popover: the Labels grid grammar (key 140px left,
 * value right), the OVERLAY surface (opus 5.2 — bg-overlay +
 * shadow-overlay + radius 8), anchored under the band's end */
.r-propwrap {
  position: relative;
  min-width: 0;
}
.r-propop {
  position: absolute;
  top: 2px;
  right: var(--tor-space-1);
  z-index: 30;
  min-width: 280px;
  max-width: min(420px, 100%);
  padding: var(--tor-space-2);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-popover);
  background: var(--color-bg-overlay);
  box-shadow: var(--tor-shadow-overlay);
}
.r-propop:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
.r-propop-grid {
  display: grid;
  grid-template-columns: 140px minmax(0, 1fr);
  gap: 4px var(--tor-space-2);
  margin: 0;
  font-size: var(--tor-text-sm);
}
.r-propop-grid dt {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--color-text-muted);
  font-size: var(--tor-text-min);
}
.r-propop-grid dd {
  margin: 0;
  min-width: 0;
  overflow-wrap: anywhere;
  color: var(--color-text-primary);
}
</style>

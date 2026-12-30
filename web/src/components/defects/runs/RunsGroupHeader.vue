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
 *
 * IN A NARROW PANE (openspec fix-touch-floors-rest, R2, the container
 * `runs-pane` at 767px or less) the head takes lines: the caret, the id,
 * the title, the count and the time; then the branch; then the
 * properties. Under By test name the name takes the first line whole and
 * the count stands under it. The head is not sticky there: at 320 it
 * stood 181px tall over its own rows. UNDER A FINGER the first line is
 * 45px, the caret 44 wide, the id a 44px box, the properties' verb
 * banded with 13px over and under.
 */
import { computed, ref } from 'vue'
import { PreactIsland } from '@/lib/preactIsland'
import { Counter } from '@allurereport/web-components/core'
import { relTime, runNameTail} from '@/lib/format'

import { useSpaceNav } from '@/lib/spaceNav'
import type { TorListRowSlot } from '@/components/ui/torListRow.types'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorListRow from '@/components/ui/TorListRow.vue'
import TorPopover from '@/components/ui/TorPopover.vue'
import { shortId } from '@/lib/entityId'
import type { RunsGroupData } from './runsGroupHeader.types'

/** compat re-export (fix-micro-2026-12-06 item 14): the type lives in
 *  ./runsGroupHeader.types, where every language tool resolves it */
export type { RunsGroupData } from './runsGroupHeader.types'

const props = defineProps<{
  project: string
  group: RunsGroupData
  expanded: boolean
  /** the tree's roving tabindex (fix-ui-polish item 8): 0 on the
   *  surface's ONE focused stop, -1 on every other band */
  treeTabindex?: number
}>()

const emit = defineEmits<{ toggle: [] }>()

const { projectParams } = useSpaceNav()

/** the props popover's open state — S4: TorPopover owns the open/
 *  close/outside/Esc/focus-return laws (and closes same-parent
 *  siblings, so “one at a time” is the engine's, not the surface's) */
const propsOpen = ref(false)

/** the band's proxy click (opus 5.1): anything interactive inside the
 *  band keeps its own meaning — only the quiet surface toggles */
function onBandClick(e: MouseEvent) {
  const t = e.target as HTMLElement | null
  if (t?.closest?.('a, button, [role="button"]')) return
  emit('toggle')
}

function groupTail(): string {
  return runNameTail(props.group.runTitle) ?? props.group.runTitle ?? ''
}

/** THE BAND'S RECIPE (openspec unify-defects-runs-anatomy, D25): the
 *  band is a TorListRow (as="li"; L30's letter, the hand div.r-head
 *  retired) whose root is the tree's LEVEL-1 treeitem (the marks ride
 *  the primitive's root through the attribute fallthrough). Line 1:
 *  the disclosure toggle with the run link and its title tail BESIDE
 *  it in the title slot (the M8 contract: the toggle holds only its
 *  chevron), the branch in the meta slot, the group's count and its
 *  time in the counts slot; line 2 the properties line (the actions
 *  slot: never part of the treeitem's name) */
const HEAD_LINES: readonly (readonly TorListRowSlot[])[] = [['title', 'meta', 'counts'], ['actions']]
/** the recipe as rendered: line 2 exists only while a properties line
 *  rides it (no empty line under a case band or a run without props) */
const headLines = computed<readonly (readonly TorListRowSlot[])[]>(() =>
  props.group.kind === 'run' && props.group.lineProps.length ? HEAD_LINES : HEAD_LINES.slice(0, 1),
)
</script>

<template>
  <!-- opus 1.1/1.2: the RAISED band — identity + count on line 1, the
       props on line 2, ONE border under the block; sticky while the
       group's rows scroll past. fix-ui-polish item 8: the band is the
       tree's LEVEL-1 treeitem (the surface owns the key walk); the
       disclosure button keeps its own aria pair (the pinned M8
       contract) and joins the band's single stop at tabindex -1 -->
  <TorListRow
    class="r-head tor-ring-inset"
    :class="{ open: expanded, 'r-head-case': group.kind !== 'run' }"
    as="li"
    :lines="headLines"
    role="treeitem"
    :aria-expanded="expanded"
    :aria-level="1"
    :tabindex="treeTabindex ?? 0"
    :data-tree-key="group.key"
    @click="onBandClick"
  >
    <template #title>
      <button
        class="r-gtoggle tor-ring-inset"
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
          class="r-run tor-mono tor-ring-inset"
          tabindex="-1"
          :to="{
            name: 'testrun-report',
            params: { ...projectParams(project), testrunId: group.key },
          }"
          :title="`open test run ${group.key}`"
        >{{ shortId('run', group.key) }}</router-link>
        <span
          class="r-title"
          :title="group.runTitle"
        >{{ groupTail() }}</span>
      </template>
      <span
        v-else
        class="r-case-name"
        :title="group.label"
      >{{ group.label }}</span>
    </template>
    <template
      v-if="group.kind === 'run' && group.branch"
      #meta
    >
      <span
        class="r-branch"
        :title="`branch ${group.branch}`"
      >{{ group.branch }}</span>
    </template>
    <template #counts>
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
    </template>
    <!-- opus 1.2: line 2 — the run's properties (the history view's
         chosen subset first, the ad-hoc keys after; branch rides its
         own chip above, never duplicated), the FULL set one popover
         away. The line stays visible when the group's rows are
         collapsed: it is header metadata, not row content -->
    <template
      v-if="group.kind === 'run' && group.lineProps.length"
      #actions
    >
      <div
        class="r-propline"
        :data-testid="`runs-props-${group.key}`"
      >
        <span
          v-for="[k, v] in group.lineProps"
          :key="k"
          class="r-prop"
          :title="`${k} = ${v}`"
        >{{ k }}={{ v }}</span>
        <!-- opus 5.2 → S4: the full-set popover rides TorPopover (the ONE
           engine): focus in on open, back to the trigger on close, Esc
           through the layer stack, outside-pointerdown, siblings
           replace; the Labels grid grammar stays this band's own -->
        <TorPopover
          v-if="group.hiddenProps.length"
          v-model:open="propsOpen"
          kind="dialog"
          :label="`Properties of test run ${group.runTitle || group.key}`"
        >
          <template #trigger="{ props: tp }">
            <button
              v-bind="tp"
              type="button"
              class="r-props-more tor-hit"
              tabindex="-1"
              :data-testid="`runs-props-more-${group.key}`"
              :title="`Show every property of run ${group.key}`"
            >
              +{{ group.hiddenProps.length }}
            </button>
          </template>
          <dl
            class="r-propop-grid"
            :data-testid="`runs-propop-${group.key}`"
          >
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
        </TorPopover>
      </div>
    </template>
  </TorListRow>
</template>

<style scoped>
/* ══ opus 1.1: the RAISED band — sticky while its rows scroll. D25: the
 * band IS a TorListRow (the primitive owns the box); the primitive's
 * class rides the selectors that must outrank it */
.tor-list-row.r-head {
  position: sticky;
  top: 0;
  z-index: 5;
  min-width: 0;
  gap: 0;
  background: var(--color-bg-raised);
  border-bottom: 1px solid var(--color-border-default);
  cursor: pointer;
  color: var(--color-text-primary);
  font-weight: 600;
}
.tor-list-row.r-head:hover {
  background: var(--color-control-bg-hover);
}
/* line 1: the toggle, the run link and its tail share the title slot
 * (one row: the M8 contract's sibling law) */
.r-head :deep(.tor-list-row-title) {
  display: flex;
  align-items: stretch;
  gap: var(--tor-space-2);
  min-height: 36px;
  overflow: visible;
}
.r-head :deep(.tor-list-row-meta),
.r-head :deep(.tor-list-row-counts) {
  display: inline-flex;
  align-items: center;
  gap: var(--tor-space-2);
}
/* line 2: the properties line spans the row (the actions slot, left out
 * of the treeitem's name) */
.r-head :deep(.tor-list-row-actions) {
  margin-left: 0;
  flex: 1 1 auto;
  min-width: 0;
}
.r-fill {
  display: none;
}
/* the disclosure button: the band's chevron, its own tab stop */
.r-gtoggle {
  flex: none;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  align-self: stretch;
  width: 26px;
  margin-left: calc(var(--tor-space-2) * -1);
  border: 0;
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
}
.r-gtoggle:hover {
  color: var(--color-text-primary);
}
.r-caret {
  color: var(--color-text-muted);
  transition: transform var(--tor-motion-fast) var(--tor-ease-out);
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
.r-title {
  flex: 0 1 auto;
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
  flex: 1 1 auto;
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
/* ══ a narrow pane: the head in lines (openspec fix-touch-floors-rest) */
@container runs-pane (max-width: 767px) {
  .tor-list-row.r-head {
    position: relative;
  }
  .r-head :deep(.tor-list-row-line) {
    flex-wrap: wrap;
  }
  /* the id and the title share the first line while both fit; a title
   * with no room takes the next one, under the id: the padding is the
   * id's offset, and the caret hangs back over it */
  .r-head :deep(.tor-list-row-title) {
    flex: 1 1 0;
    /* never narrower than the caret and the id: at 320 the count takes
     * the next line instead */
    min-width: min-content;
    flex-wrap: wrap;
    align-content: center;
    gap: 0 var(--tor-space-2);
    padding-left: 26px;
    white-space: normal;
  }
  .r-gtoggle {
    min-height: 36px;
    margin-left: calc(-26px - var(--tor-space-2));
  }
  .r-run {
    flex: none;
    min-height: 36px;
    white-space: nowrap;
  }
  .r-head :deep(.tor-list-row-counts) {
    margin-left: auto;
  }
  /* after the count: the branch's own line, under the id */
  .r-head :deep(.tor-list-row-meta) {
    order: 1;
    flex: 1 1 100%;
    padding-left: 26px;
  }
  .r-title,
  .r-case-name {
    align-self: center;
    overflow-wrap: anywhere;
    white-space: normal;
  }
  .r-title {
    flex: 1 1 8em;
  }
  .r-case-name {
    flex: 1 1 0;
    min-width: 0;
  }
  .r-head-case :deep(.tor-list-row-title) {
    flex-basis: 100%;
  }
  .r-head-case :deep(.tor-list-row-counts) {
    flex: 1 1 100%;
    padding: 0 0 8px 26px;
  }
  .r-head-case .r-when {
    margin-left: auto;
  }
  /* the properties stand off what is over them */
  .r-propline {
    padding-top: 4px;
  }
}
/* ══ the floor: the pointer's, at any width */
@media (pointer: coarse) {
  .r-head :deep(.tor-list-row-title) {
    min-height: 45px;
  }
  /* 44 wide, the gap after it given up so the id stays near */
  .r-gtoggle {
    width: 44px;
    margin-right: calc(var(--tor-space-2) * -1);
  }
  /* the line's own air is given up only where "+N" and its band are */
  .r-propline:has(.r-props-more) {
    padding-block: 0;
  }
  .r-props-more {
    margin-block: 13px;
  }
}
@container runs-pane (max-width: 767px) {
  @media (pointer: coarse) {
    /* 1px over the floor: at 390 the id answered 43 in two states */
    .r-run,
    .r-gtoggle {
      min-height: 45px;
    }
    .r-head :deep(.tor-list-row-title) {
      padding-left: 36px;
    }
    .r-gtoggle {
      margin-left: calc(-36px - var(--tor-space-2));
    }
    /* under the label, past the wider caret */
    .r-head :deep(.tor-list-row-meta) {
      padding-left: 36px;
    }
    .r-head-case :deep(.tor-list-row-counts),
    .r-propline {
      padding-left: 36px;
    }
    .r-propline:has(.r-props-more) {
      padding-top: 4px;
    }
  }
}
/* a phone's pane: the title stands under the id, the count beside the id */
@container runs-pane (min-width: 301px) and (max-width: 360px) {
  .r-head:not(.r-head-case) :deep(.tor-list-row-counts) {
    align-self: flex-start;
    min-height: 36px;
  }
}
@container runs-pane (min-width: 301px) and (max-width: 360px) {
  @media (pointer: coarse) {
    .r-head:not(.r-head-case) :deep(.tor-list-row-counts) {
      min-height: 45px;
    }
  }
}
/* a pane of a 320 px phone: the count under the title, never beside it */
@container runs-pane (max-width: 300px) {
  .r-head :deep(.tor-list-row-title) {
    flex-basis: 100%;
  }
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

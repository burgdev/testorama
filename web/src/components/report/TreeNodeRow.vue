<script setup lang="ts">
/**
 * TreeNodeRow (milestone 2, Awesome parity rework): one recursive row of
 * the report tree, styled like web-awesome's TreeItem:
 *   group  [chevron] name counter [proportional status bar]
 *   leaf   [TreeItemIcon] name duration
 * — the status icon is the design system's own TreeItemIcon (the exact
 * atom Awesome's tree uses), rows are 32px with hover + selected accent,
 * hairlines between siblings. Truncated levels (capOf) keep the honest
 * "showing N of M" + load-more row under the kids.
 */
import { computed } from 'vue'
import { PreactIsland } from '@/lib/preactIsland'
import { TreeItemIcon, allureIcons, SvgIcon } from '@allurereport/web-components/core'
import type { TreeLevelCap, TreeNode } from '@/api/types'
import { humanDuration } from '@/lib/format'

const props = defineProps<{
  node: TreeNode
  depth: number
  childrenOf: Map<string, TreeNode[]>
  capOf: Map<string, TreeLevelCap>
  expanded: Set<string>
  selectedPath: string
}>()

defineEmits<{
  toggle: [node: TreeNode]
  select: [node: TreeNode]
  'load-more': [path: string]
}>()

const STATUS_COLORS: { key: keyof TreeNode['counters']; color: string }[] = [
  { key: 'failed', color: 'var(--color-status-failed-chart-fill)' },
  { key: 'broken', color: 'var(--color-status-broken-chart-fill)' },
  { key: 'passed', color: 'var(--color-status-passed-chart-fill)' },
  { key: 'skipped', color: 'var(--tor-seg-skipped, var(--color-status-skipped-border))' },
  { key: 'unknown', color: 'var(--color-status-unknown-border)' },
]

/** this level's cap state, when the API truncated it */
const cap = computed(() => props.capOf.get(props.node.path))
const canLoadMore = computed(
  () => !!cap.value && cap.value.loaded < cap.value.total && cap.value.limit < 1000,
)
</script>

<template>
  <li
    class="tnode"
    :aria-expanded="node.expandable ? expanded.has(node.path) : undefined"
  >
    <div
      class="tnode-row"
      :class="{ selected: node.path === selectedPath, leaf: !node.expandable }"
      :style="{ paddingInlineStart: `${6 + depth * 14}px` }"
      :data-testid="`tree-node-${node.name}`"
    >
      <!-- group: the caret toggles, the row selects -->
      <button
        v-if="node.expandable"
        class="tnode-caret"
        type="button"
        :aria-label="`${expanded.has(node.path) ? 'Collapse' : 'Expand'} ${node.name}`"
        @click.stop="$emit('toggle', node)"
      >
        <PreactIsland
          :comp="SvgIcon"
          :island-props="{ id: allureIcons.lineArrowsChevronDown, size: 's' }"
        />
      </button>

      <!-- result leaf: the design system's own status icon -->
      <PreactIsland
        v-if="node.type === 'result'"
        class="tnode-icon"
        :comp="TreeItemIcon"
        :island-props="{ status: node.result?.status ?? 'unknown' }"
      />

      <button
        class="tnode-name"
        type="button"
        :title="node.name"
        @click="$emit('select', node)"
      >
        <span class="tnode-label">{{ node.name }}</span>
        <span
          v-if="node.expandable"
          class="tnode-count tor-nums"
          :title="`${node.counters.total} results · ${node.counters.failed} failed · ${node.counters.broken} broken · ${node.counters.passed} passed`"
        >{{ node.counters.total }}</span>
        <span
          v-else-if="node.result"
          class="tnode-duration tor-nums"
        >{{ humanDuration(node.result.duration) }}</span>
      </button>
      <span
        v-if="node.expandable"
        class="tnode-mix"
        aria-hidden="true"
      >
        <span
          v-for="s in STATUS_COLORS.filter((c) => Number(node.counters[c.key]) > 0)"
          :key="s.key"
          class="tnode-seg"
          :style="{ backgroundColor: s.color, flexGrow: Number(node.counters[s.key]) }"
        />
      </span>
    </div>
    <ul
      v-if="node.expandable && expanded.has(node.path) && childrenOf.get(node.path)?.length"
      class="tnode-kids"
    >
      <TreeNodeRow
        v-for="kid in childrenOf.get(node.path)"
        :key="kid.path"
        :node="kid"
        :depth="depth + 1"
        :children-of="childrenOf"
        :cap-of="capOf"
        :expanded="expanded"
        :selected-path="selectedPath"
        @toggle="(n: TreeNode) => $emit('toggle', n)"
        @select="(n: TreeNode) => $emit('select', n)"
        @load-more="(p: string) => $emit('load-more', p)"
      />
      <li
        v-if="cap && cap.loaded < cap.total"
        class="tnode-cap"
        :data-testid="`tree-node-cap-${depth}`"
      >
        <span class="tor-nums">showing {{ cap.loaded }} of {{ cap.total }}</span>
        <button
          v-if="canLoadMore"
          class="tnode-cap-btn"
          type="button"
          @click.stop="$emit('load-more', node.path)"
        >
          load more
        </button>
        <span
          v-else
          class="tnode-cap-max"
        >server cap</span>
      </li>
    </ul>
  </li>
</template>

<style scoped>
.tnode {
  min-width: 0;
}
.tnode-row {
  display: flex;
  align-items: center;
  gap: 4px;
  min-height: 32px;
  border-radius: var(--tor-radius-control);
  padding-right: 8px;
}
.tnode-row:hover {
  background: var(--color-row-bg-hover);
}
.tnode-row.selected {
  background: var(--tor-row-selected);
}
.tnode-caret {
  flex: none;
  width: 18px;
  height: 18px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border: 0;
  background: none;
  color: var(--color-text-muted);
  font-size: 10px;
  cursor: pointer;
  padding: 0;
  border-radius: 4px;
}
.tnode-caret:hover {
  background: var(--tor-chip-bg);
  color: var(--color-text-primary);
}
.tnode-caret:focus-visible,
.tnode-name:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -1px;
}
.tnode-caret :deep(.preact-island),
.tnode-caret :deep(svg) {
  display: inline-flex;
  transition: transform var(--tor-motion-fast) var(--tor-ease-out);
}
/* closed groups rotate the chevron right (Awesome's tree behavior) */
.tnode-row:not([aria-expanded='true']) .tnode-caret :deep(svg) {
  transform: rotate(-90deg);
}
/* the result-leaf status icon (the design system's TreeItemIcon) */
.tnode-icon {
  flex: none;
  display: inline-flex;
  margin-left: 2px;
}
.tnode-icon :deep(.preact-island),
.tnode-icon :deep(svg) {
  display: inline-flex;
}
.tnode-name {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: baseline;
  gap: 6px;
  border: 0;
  background: none;
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-xs);
  text-align: left;
  cursor: pointer;
  padding: 3px 4px;
}
.tnode-label {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
/* result-leaf names read mono like the results list; groups stay UI */
.tnode-count {
  flex: none;
  color: var(--color-text-muted);
  font-size: 11px;
}
.tnode-duration {
  flex: none;
  color: var(--color-text-muted);
  font-size: 11px;
}
.tnode-mix {
  flex: none;
  display: flex;
  width: 42px;
  height: 4px;
  border-radius: 2px;
  overflow: hidden;
  /* opus #5: flush against the row's right padding — the old margin
   * left a floating sliver reading as a stray rule */
  margin-left: 8px;
}
.tnode-seg {
  min-width: 2px;
}
.tnode-kids {
  list-style: none;
  margin: 0;
  padding: 0;
}
/* truncated-level row (TreeLevelCap) */
.tnode-cap {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 2px 8px 4px;
  font-size: 11px;
  color: var(--color-text-muted);
}
.tnode-cap-btn {
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: 11px;
  padding: 0 6px;
  cursor: pointer;
}
.tnode-cap-btn:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.tnode-cap-btn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.tnode-cap-max {
  font-size: 10px;
}
</style>

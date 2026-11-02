<script setup lang="ts">
/**
 * TreeNodeRow: one recursive row of the report style view's tree sidebar.
 * Groups carry a lazy-expand caret (children live in the sidebar's Map)
 * and are selectable (the parent builds the results list from the node);
 * the verdict mix renders as a compact proportional bar (Allure-true
 * status colors, widths from the node's server-side counters). Truncated
 * levels (capOf) render a "showing N of M" row with load-more under the
 * kids — a >200-children node never truncates silently.
 */
import { computed } from 'vue'
import type { TreeLevelCap, TreeNode } from '@/api/types'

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
  { key: 'failed', color: 'var(--color-status-failed)' },
  { key: 'broken', color: 'var(--color-status-broken)' },
  { key: 'passed', color: 'var(--color-status-passed)' },
  { key: 'skipped', color: 'var(--color-status-skipped)' },
  { key: 'unknown', color: 'var(--color-status-unknown)' },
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
      :class="{ selected: node.path === selectedPath }"
      :style="{ paddingInlineStart: `${8 + depth * 14}px` }"
      :data-testid="`tree-node-${node.name}`"
    >
      <button
        v-if="node.expandable"
        class="tnode-caret"
        type="button"
        :aria-label="`${expanded.has(node.path) ? 'Collapse' : 'Expand'} ${node.name}`"
        @click.stop="$emit('toggle', node)"
      >
        {{ expanded.has(node.path) ? '▾' : '▸' }}
      </button>
      <span
        v-else
        class="tnode-caret ghost"
        aria-hidden="true"
      >•</span>
      <button
        class="tnode-name"
        type="button"
        :title="node.name"
        @click="$emit('select', node)"
      >
        <span class="tnode-label">{{ node.name }}</span>
        <span
          class="tnode-count tor-nums"
          :title="`${node.counters.total} results · ${node.counters.failed} failed · ${node.counters.broken} broken · ${node.counters.passed} passed`"
        >{{ node.counters.total }}</span>
      </button>
      <span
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
  min-height: 26px;
  border-radius: var(--tor-radius-control);
}
.tnode-row:hover {
  background: var(--tor-chip-bg);
}
.tnode-row.selected {
  background: var(--tor-row-selected);
}
.tnode-caret {
  flex: none;
  width: 16px;
  border: 0;
  background: none;
  color: var(--color-text-muted);
  font-size: 10px;
  cursor: pointer;
  padding: 0;
}
.tnode-caret.ghost {
  cursor: default;
  text-align: center;
}
.tnode-caret:focus-visible,
.tnode-name:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -1px;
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
.tnode-count {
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
  margin-right: 8px;
  background: var(--color-border-subtle);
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

<script setup lang="ts">
/**
 * THE fact line (add-design-system S2, DESIGN.md §2.3 + §1.6): "·"-
 * separated facts with a separator ONLY between two present items —
 * the dangling-"·" bug class (fix-mobile-defects-comments' Overview
 * stats line) is impossible through this component. The separator is
 * a mid-dot at `text-muted` with 6px of space on each side (§5.1.7),
 * aria-hidden, never a typed "·" in a template (§4.2 copy law).
 *
 * Items: strings, numbers, false/null/undefined/'' all DROP. RICH ITEMS
 * (openspec unify-defects-runs-look, design 7): an item may be `{ key }`;
 * the primitive renders `<slot name="item" :item :index />` in its place,
 * inside the item's span (nowrap, as a string item), between the same
 * separators: a status pill or a strip of dots rides a fact line and is
 * still one of its facts. The separator law is the item list's.
 *
 * THE BREAK LAW (design 7, reversing anatomy lane F's ruling): the
 * separator rides INSIDE the item's span (`.tor-meta-fact`: the item and
 * the dot it FOLLOWS) and the `wbr` comes AFTER that span, so the line wraps
 * BETWEEN items: each fact is nowrap, the dot is glued to the fact it ends,
 * and a wrapped line NEVER STARTS with a separator (it may end on one; the
 * LAST item carries none, so the list never ends on a dangling dot). The
 * item's own content stays `.tor-meta-item` (what a reader of the line
 * reads: the fact without its dot). A host that hides an item hides its
 * SPAN, taking its separator with it (`.tor-meta-fact:has(.info-history)`
 * for the defect header's dots under a 520px container): never the content
 * alone, which would leave two dots side by side.
 */
import { computed } from 'vue'
import type { MetaLineItem } from '@/components/ui/torPageHeader.types'

const props = defineProps<{
  items: Array<MetaLineItem | { key: string }>
}>()

defineSlots<{
  /** a rich item `{ key }`, rendered in its fact's place */
  item?: (p: { item: { key: string }; index: number }) => unknown
}>()

type Present = string | number | { key: string }
const rich = (it: Present): it is { key: string } => typeof it === 'object'

const present = computed<Present[]>(() =>
  props.items.filter(
    (it): it is Present =>
      typeof it === 'number' || (typeof it === 'string' && it !== '') || (typeof it === 'object' && it !== null),
  ),
)
</script>

<template>
  <span
    v-if="present.length > 0"
    class="tor-meta"
    data-testid="tor-meta"
  >
    <template
      v-for="(item, i) in present"
      :key="i"
    >
      <span class="tor-meta-fact"><span class="tor-meta-item"><slot
        v-if="rich(item)"
        name="item"
        :item="item"
        :index="i"
      /><template v-else>{{ item }}</template></span><span
        v-if="i < present.length - 1"
        class="tor-meta-sep"
        aria-hidden="true"
      >·</span></span><wbr v-if="i < present.length - 1">
    </template>
  </span>
</template>

<style scoped>
.tor-meta {
  display: inline;
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
}
/* the separator (§5.1.7): a mid-dot at text-muted, 6px each side; it rides
 * inside the item it follows (the break law), so it never leads a line */
.tor-meta-sep {
  margin: 0 6px;
  color: var(--color-text-muted);
}
/* the fact (the item and the dot it follows): one unbreakable unit */
.tor-meta-fact {
  white-space: nowrap;
}
</style>

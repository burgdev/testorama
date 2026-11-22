<script setup lang="ts">
/**
 * THE fact line (add-design-system S2, DESIGN.md §2.3 + §1.6): "·"-
 * separated facts with a separator ONLY between two present items —
 * the dangling-"·" bug class (fix-mobile-defects-comments' Overview
 * stats line) is impossible through this component. The separator is
 * a mid-dot at `text-muted` with 6px of space on each side (§5.1.7),
 * aria-hidden, never a typed "·" in a template (§4.2 copy law).
 *
 * Items: strings, numbers, false/null/undefined/'' all DROP. Rich
 * items (a status chip inside a fact line) pass as slots when the
 * zones migrate — the separator law is the item list's.
 */
import { computed } from 'vue'

const props = defineProps<{
  items: Array<string | number | null | undefined | false>
}>()

const present = computed(() =>
  props.items.filter((it): it is string | number => typeof it === 'number' || (typeof it === 'string' && it !== '')),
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
      <span
        v-if="i > 0"
        class="tor-meta-sep"
        aria-hidden="true"
      >·</span>
      <span class="tor-meta-item">{{ item }}</span>
    </template>
  </span>
</template>

<style scoped>
.tor-meta {
  display: inline;
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
}
/* the separator (§5.1.7): a mid-dot at text-muted, 6px each side */
.tor-meta-sep {
  margin: 0 6px;
  color: var(--color-text-muted);
}
.tor-meta-item {
  white-space: nowrap;
}
</style>

<script setup lang="ts">
/** what stands in a Markdown document's box while its renderer is on the way:
 *  the source text itself, unseen, so the box has the document's shape at
 *  this width before the document is drawn */
defineOptions({ inheritAttrs: false })
defineProps<{ text?: string }>()
</script>

<template>
  <div
    class="held-text"
    aria-busy="true"
  >
    <div
      class="held-text-shape"
      aria-hidden="true"
    >
      {{ text }}
    </div>
    <span class="held-text-note">Loading…</span>
  </div>
</template>

<style scoped>
.held-text {
  position: relative;
  min-height: 24px;
  min-width: 0;
}
.held-text-shape {
  visibility: hidden;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}
.held-text-note {
  position: absolute;
  top: 0;
  left: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
</style>

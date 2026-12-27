<script setup lang="ts">
/** what stands in a tab's or section's place while its code is on the way:
 *  the table skeleton. It takes the part's class and style only; the part's
 *  props are not the skeleton's (its `rows` would read the part's rows) */
import TorSkeleton from '@/components/ui/TorSkeleton.vue'

defineOptions({ inheritAttrs: false })
</script>

<template>
  <div
    class="held-pane"
    :class="$attrs.class"
    :style="$attrs.style as string"
    aria-busy="true"
  >
    <TorSkeleton />
  </div>
</template>

<style scoped>
.held-pane {
  min-width: 0;
}
</style>

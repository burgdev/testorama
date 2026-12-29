<script setup lang="ts">
/** what stands in the default board's place while the runtime's code is on
 *  the way: the board's four cards (openspec fix-loading-states, R3), under
 *  the head the landing already draws. Like HeldDetail it takes the part's
 *  class and style only */
import TorSkeleton from '@/components/ui/TorSkeleton.vue'

defineOptions({ inheritAttrs: false })
</script>

<template>
  <TorSkeleton
    shape="board"
    :titled="false"
    :class="$attrs.class"
    :style="$attrs.style as string"
  />
</template>

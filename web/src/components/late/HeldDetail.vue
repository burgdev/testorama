<script setup lang="ts">
/** what stands in the run overview's place while its code is on the way: the
 *  detail skeleton (openspec fix-loading-states, R6). Like HeldPane it takes
 *  the part's class and style only */
import TorSkeleton from '@/components/ui/TorSkeleton.vue'

defineOptions({ inheritAttrs: false })
</script>

<template>
  <TorSkeleton
    shape="detail"
    :class="$attrs.class"
    :style="$attrs.style as string"
  />
</template>

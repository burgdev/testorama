<script setup lang="ts">
/** what stands in a chart's box while the chart engine is on its way: the
 *  box's reserved room and nothing else (no live dot: that says live). The
 *  host's own class or style sizes it, as it sizes the chart, so the chart
 *  lands without moving a row */
defineOptions({ inheritAttrs: false })
</script>

<template>
  <div
    class="held-chart"
    :class="$attrs.class"
    :style="$attrs.style as string"
    aria-busy="true"
  />
</template>

<style scoped>
/* `:where`: a host's class that sizes the chart wins over these */
:where(.held-chart) {
  width: 100%;
  height: 100%;
}
</style>

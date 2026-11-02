<script setup lang="ts">
/** Table skeleton (no spinners in content): quiet rows on the pane
 *  surface, opacity shimmer (static under reduced-motion), shape-matched
 *  to the testrun table. */
defineProps<{ rows?: number }>()
const ROWS = 8
</script>

<template>
  <div
    class="skel"
    aria-hidden="true"
  >
    <div class="skel-row head">
      <div
        v-for="c in 6"
        :key="c"
        class="skel-block w20"
      />
    </div>
    <div
      v-for="r in (rows ?? ROWS)"
      :key="r"
      class="skel-row"
    >
      <div class="skel-block w10" />
      <div class="skel-block w25" />
      <div class="skel-block w10" />
      <div class="skel-block w12" />
      <div class="skel-block w20" />
      <div class="skel-block w12" />
    </div>
  </div>
</template>

<style scoped>
.skel {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-1);
  padding: var(--tor-space-2) 0;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-pane);
  background: var(--color-bg-primary);
}
.skel-row {
  display: grid;
  grid-template-columns: repeat(6, 1fr);
  gap: var(--tor-space-3);
  align-items: center;
  height: var(--tor-row-height);
  padding: 0 var(--tor-space-3);
}
.skel-row.head {
  opacity: 0.5;
}
.skel-block {
  height: 10px;
  border-radius: var(--tor-radius-control);
  background: var(--color-border-subtle);
  animation: skel 1.4s ease-in-out infinite;
}
@keyframes skel {
  0%,
  100% {
    opacity: 1;
  }
  50% {
    opacity: 0.55;
  }
}
@media (prefers-reduced-motion: reduce) {
  .skel-block {
    animation: none;
  }
}
.w10 { width: 55%; }
.w12 { width: 70%; }
.w20 { width: 90%; }
.w25 { width: 100%; }
</style>

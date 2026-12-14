<script setup lang="ts">
/** Table skeleton (no spinners in content): quiet rows on the pane
 *  surface, riding the ONE shared shimmer keyframe + the ambient
 *  token (§6.2/§6.4 — add-design-system S1b): the private `skel`
 *  keyframes are gone, and the reduced-motion path (a static quiet
 *  block) is base.css's single ambient reduce block via the
 *  `.tor-shimmer` carrier — no per-component media query here.
 *  shape-matched to the testrun table. */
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
        class="skel-block w20 tor-shimmer"
      />
    </div>
    <div
      v-for="r in (rows ?? ROWS)"
      :key="r"
      class="skel-row"
    >
      <div class="skel-block w10 tor-shimmer" />
      <div class="skel-block w25 tor-shimmer" />
      <div class="skel-block w10 tor-shimmer" />
      <div class="skel-block w12 tor-shimmer" />
      <div class="skel-block w20 tor-shimmer" />
      <div class="skel-block w12 tor-shimmer" />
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
  /* the animation rides the shared .tor-shimmer carrier (base.css):
  *  tor-shimmer over var(--tor-motion-ambient), animation:none under
  *  prefers-reduced-motion from the ONE ambient reduce block */
}
.w10 { width: 55%; }
.w12 { width: 70%; }
.w20 { width: 90%; }
.w25 { width: 100%; }
</style>

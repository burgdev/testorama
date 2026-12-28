<script setup lang="ts">
/** what stands in a test's detail until it is read: the DETAIL's own shape
 *  (heading, status chips, description lines, two sections; the owner's
 *  report 3: "at least show better loading"). One component for both waits,
 *  the address that names a test and the document's fetch (openspec
 *  fix-loading-states, R6), so the second takes the first's place to the
 *  pixel. The fill and the one motion are base.css's `.tor-shimmer`, which
 *  stills it under reduced motion (R4) */
</script>

<template>
  <div
    class="doc-skel"
    aria-busy="true"
    data-testid="composed-loading"
  >
    <span class="tor-sr">Loading the test detail…</span>
    <span class="doc-skel-h tor-shimmer" />
    <div class="doc-skel-chips">
      <span class="doc-skel-chip tor-shimmer" />
      <span class="doc-skel-chip w30 tor-shimmer" />
      <span class="doc-skel-chip w20 tor-shimmer" />
    </div>
    <span class="doc-skel-line w90 tor-shimmer" />
    <span class="doc-skel-line w75 tor-shimmer" />
    <span class="doc-skel-line w82 tor-shimmer" />
    <div class="doc-skel-sec">
      <span class="doc-skel-line w40 tor-shimmer" />
      <span class="doc-skel-line w90 tor-shimmer" />
      <span class="doc-skel-line w68 tor-shimmer" />
    </div>
    <div class="doc-skel-sec">
      <span class="doc-skel-line w30 tor-shimmer" />
      <span class="doc-skel-line w85 tor-shimmer" />
    </div>
  </div>
</template>

<style scoped>
.doc-skel {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  padding: var(--tor-space-4) var(--tor-space-2) var(--tor-space-6);
}
.doc-skel-h {
  height: 18px;
  width: 55%;
  border-radius: var(--tor-radius-control);
}
.doc-skel-chips {
  display: flex;
  gap: 6px;
  margin-bottom: var(--tor-space-2);
}
.doc-skel-chip {
  height: 18px;
  width: 64px;
  border-radius: var(--tor-radius-control);
}
.doc-skel-chip.w30 {
  width: 44px;
}
.doc-skel-chip.w20 {
  width: 30px;
}
.doc-skel-line {
  height: 10px;
  border-radius: var(--tor-radius-control);
}
.doc-skel-line.w90 {
  width: 90%;
}
.doc-skel-line.w85 {
  width: 85%;
}
.doc-skel-line.w82 {
  width: 82%;
}
.doc-skel-line.w75 {
  width: 75%;
}
.doc-skel-line.w68 {
  width: 68%;
}
.doc-skel-line.w40 {
  width: 40%;
}
.doc-skel-line.w30 {
  width: 30%;
}
.doc-skel-sec {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  margin-top: var(--tor-space-3);
  padding-top: var(--tor-space-3);
  border-top: 1px solid var(--color-border-subtle);
}
</style>

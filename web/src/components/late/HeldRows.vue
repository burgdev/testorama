<script setup lang="ts">
/** what stands in the Defects lane's place while its code is on the way:
 *  the pane's own row skeleton — the report's rp-skelrows recipe (quiet
 *  rows on the pane surface, no card: the lane lands as two-line rows,
 *  never a table), so the held shape matches the pane it stands in
 *  (openspec improve-web-performance, R6: "its shape-matched skeleton") */
defineOptions({ inheritAttrs: false })
</script>

<template>
  <div
    class="held-rows"
    :class="$attrs.class"
    :style="$attrs.style as string"
    aria-busy="true"
  >
    <ul class="held-rows-list">
      <li
        v-for="i in 6"
        :key="i"
        class="held-row"
      >
        <span class="held-block sq tor-shimmer" />
        <span class="held-block w60 tor-shimmer" />
        <span class="held-block w15 tor-shimmer" />
      </li>
    </ul>
  </div>
</template>

<style scoped>
.held-rows {
  min-width: 0;
}
.held-rows-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.held-row {
  display: flex;
  align-items: center;
  gap: 10px;
  height: 28px;
  padding: 0 6px;
}
.held-block {
  height: 10px;
  border-radius: var(--tor-radius-control);
  background: var(--color-border-subtle);
}
.held-block.sq {
  flex: none;
  width: 16px;
  height: 16px;
  border-radius: 50%;
}
.held-block.w60 {
  width: 60%;
}
.held-block.w15 {
  flex: none;
  width: 15%;
  margin-left: auto;
}
</style>

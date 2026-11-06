<!-- semgrep unit-test fixtures for the .semgrep/web.yml repo rules
     (openspec: add-security-gates SG-1). The marker comment sits on the line
     before an expected match; the ok-marker on a line before an explicit
     negative. Run: just _sec-semgrep (semgrep --test + scan tiers). -->
<template>
  <!-- ruleid: web-no-v-html -->
  <div v-html="ingested.description"></div>
  <!-- ok: web-no-v-html -->
  <div>{{ ingested.description }}</div>
</template>

<script setup lang="ts">
// ruleid: web-no-innerhtml-assign
el.innerHTML = ingested
// ruleid: web-no-innerhtml-assign
el.insertAdjacentHTML('beforeend', ingested)
// ok: web-no-innerhtml-assign
el.textContent = ingested
</script>

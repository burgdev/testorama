<!-- semgrep unit-test fixtures for the .semgrep/web.yml repo rules
     (openspec: add-security-gates SG-1; the href/src companion landed
     with SG-2's follow-up sitting, task 2.4). The marker comment sits
     on the line before an expected match; the ok-marker on a line
     before an explicit negative. Run: just _sec-semgrep (semgrep --test
     + scan tiers). -->
<template>
  <!-- ruleid: web-no-v-html -->
  <div v-html="ingested.description"></div>
  <!-- ok: web-no-v-html -->
  <div>{{ ingested.description }}</div>

  <!-- ruleid: web-no-unsafe-href-src-literal -->
  <a href="javascript:alert(document.cookie)">stolen link</a>
  <!-- ruleid: web-no-unsafe-href-src-literal -->
  <a HREF="JaVaScRiPt:alert(document.cookie)">case-folded escape</a>
  <!-- ruleid: web-no-unsafe-href-src-literal -->
  <img src="data:text/html;base64,PHNjcmlwdD5hbGVydCgxKTwvc2NyaXB0Pg==" alt="payload">
  <!-- ruleid: web-no-unsafe-href-src-literal -->
  <img src="data:image/svg+xml,%3Cscript%3Ealert(1)%3C/script%3E" alt="svg payload">
  <!-- ruleid: web-no-unsafe-href-src-literal -->
  <use xlink:href="vbscript:msgbox(1)"></use>
  <!-- ruleid: web-no-unsafe-href-src-literal -->
  <a href = "javascript:alert(1)">whitespace around =</a>
  <!-- ok: web-no-unsafe-href-src-literal -->
  <a href="/projects">same-origin literal path</a>
  <!-- ok: web-no-unsafe-href-src-literal -->
  <a href="https://allurereport.org/">external literal</a>
  <!-- ok: web-no-unsafe-href-src-literal -->
  <a href="mailto:triage@example.com">mailto literal</a>
  <!-- ok: web-no-unsafe-href-src-literal -->
  <img src="/logo.svg" alt="static asset">
  <!-- ok: web-no-unsafe-href-src-literal -->
  <a :href="safeHref(l.url)">runtime URL through the helper</a>
</template>

<script setup lang="ts">
// ruleid: web-no-innerhtml-assign
el.innerHTML = ingested
// ruleid: web-no-innerhtml-assign
el.insertAdjacentHTML('beforeend', ingested)
// ok: web-no-innerhtml-assign
el.textContent = ingested
// ok: web-no-unsafe-href-src-literal
const denied = 'javascript:' // a plain string, not an href=/src= attribute
</script>

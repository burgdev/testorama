<script setup lang="ts">
/**
 * DefectCasesSection (openspec add-defect-view-refactoring §2.3,
 * slice S1): the detail's affected-cases section, moved verbatim out
 * of DefectsView — linked cases as case-detail links, capped at 8 with
 * the "+N more" note. S2 adds the Link-case combobox and unlink here;
 * every class and aria attribute is the monolith's own.
 */
import type { DefectLink } from '@/api/types'

defineProps<{
  project: string
  links: DefectLink[]
}>()
</script>

<template>
  <!-- affected cases -->
  <section
    class="dcases"
    aria-label="Affected cases"
  >
    <h3>
      Affected cases
      <span class="tor-nums">{{ links.length }}</span>
    </h3>
    <p
      v-if="!links.length"
      class="dnote"
    >
      No linked cases.
    </p>
    <ul
      v-else
      class="dcase-rows"
    >
      <li
        v-for="l in links.slice(0, 8)"
        :key="l.caseId"
      >
        <router-link
          class="dlink"
          :to="{ name: 'case-detail', params: { project: project, caseId: l.caseId } }"
        >{{ l.fullName || l.caseId.slice(0, 14) }}</router-link>
      </li>
    </ul>
    <p
      v-if="links.length > 8"
      class="dnote tor-nums"
    >
      + {{ links.length - 8 }} more
    </p>
  </section>
</template>

<style scoped>
.dnote {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.dlink {
  color: var(--color-link-text);
  text-decoration: none;
}
.dlink:hover {
  text-decoration: underline;
}
.dcases {
  border-top: 1px solid var(--color-border-subtle);
  padding-top: var(--tor-space-3);
  margin-top: var(--tor-space-2);
}
.dcases h3 {
  margin: 0 0 var(--tor-space-2);
  font-size: var(--tor-text-xs);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--color-text-muted);
}
.dcase-rows {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 4px;
  font-size: var(--tor-text-sm);
}
</style>

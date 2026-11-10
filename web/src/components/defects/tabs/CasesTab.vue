<script setup lang="ts">
/**
 * CasesTab (openspec add-defect-view-refactoring, redesign A3): the
 * affected-cases section — DefectCasesSection UNCHANGED (link, unlink,
 * mute badges; the T1 engine lives in the parent) — plus "Mute
 * cases…" promoted here: the §1.3 #17 strip's most natural home next
 * to the cases it mutes (the action bar keeps its copy too).
 */
import DefectCasesSection from '@/components/defects/DefectCasesSection.vue'
import type { DefectLink, Mute } from '@/api/types'

defineProps<{
  project: string
  links: DefectLink[]
  mutes: Mute[]
}>()

const emit = defineEmits<{
  link: [caseId: string, name: string]
  unlink: [link: DefectLink]
  mute: []
}>()
</script>

<template>
  <div
    class="cases"
    data-testid="cases-tab"
  >
    <p class="cases-bar">
      <button
        class="btn"
        type="button"
        data-testid="cases-mute-cases"
        @click="emit('mute')"
      >
        Mute test cases…
      </button>
      <span class="hint">Mutes this defect drives lift when it closes.</span>
    </p>
    <DefectCasesSection
      :project="project"
      :links="links"
      :mutes="mutes"
      @link="(id, name) => emit('link', id, name)"
      @unlink="(l) => emit('unlink', l)"
    />
  </div>
</template>

<style scoped>
/* R12: the outer rhythm (sides + bottom) lives on the shared
 * .tabpanel in DefectView */
.cases {
  min-width: 0;
}
.cases-bar {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  margin: 0 0 var(--tor-space-2);
}
.btn {
  height: 28px;
  padding: 0 12px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.btn:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.btn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.hint {
  color: var(--color-text-muted);
  font-size: var(--tor-text-min);
}
</style>

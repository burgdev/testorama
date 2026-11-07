<script setup lang="ts">
/**
 * DefectCompareView (openspec add-defect-view-refactoring §2.2, slice
 * S1): the REGISTERED PLACEHOLDER for the defect-based compare route —
 * one base occurrence against every other occurrence of the same defect
 * over time (§4). S4 builds the real surface (OccurrenceRail,
 * CompareTimeAxis, the PairHeader adapter over PairDiffPane/DualReport);
 * until then landing here redirects to the defect detail so the URL
 * shape is stable, shareable and never a dead end.
 */
import { onBeforeMount } from 'vue'
import { useRoute, useRouter } from 'vue-router'

const route = useRoute()
const router = useRouter()

onBeforeMount(() => {
  void router.replace({
    name: 'defect-detail',
    params: { project: route.params.project, defectId: route.params.defectId },
    query: route.query,
    hash: route.hash,
  })
})
</script>

<template>
  <section
    class="defect-compare-redirect"
    aria-live="polite"
  >
    <p class="note">
      Opening the defect…
    </p>
  </section>
</template>

<style scoped>
.defect-compare-redirect {
  padding: var(--tor-space-6) var(--tor-space-4);
}
.note {
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
</style>

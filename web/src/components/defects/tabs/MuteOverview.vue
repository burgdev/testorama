<script setup lang="ts">
/**
 * MuteOverview (DETAIL V2 §4, the mute Overview body): reason, the
 * mute law sentence (MuteDetail's copy, moved), the test case link,
 * and the driving defect link (a driven mute lifts when its defect
 * closes).
 */
import { computed } from 'vue'
import { relTime } from '@/lib/format'
import { useSpaceNav } from '@/lib/spaceNav'

import TorMetaLine from '@/components/ui/TorMetaLine.vue'
import type { Mute } from '@/api/types'
import { shortId } from '@/lib/entityId'

const props = defineProps<{
  mute: Mute
  /** the driving defect's title (fetched by the view; '' degrades) */
  driverTitle?: string
}>()

const { projectParams } = useSpaceNav()

const emit = defineEmits<{
  'open-defect': [id: string]
}>()

const driven = computed(() => !!props.mute.defectId)

const law = computed(() =>
  driven.value
    ? 'This mute is driven by its defect: it lifts by itself the moment the defect closes. Until-fixed expiry and the defect close compose: whichever comes first lifts it.'
    : 'While muted, this case stays recorded on test runs and defects but stops failing test run verdicts. Demuting is immediate.',
)
</script>

<template>
  <div class="mov">
    <section class="m-sec">
      <h3 class="m-h">
        Reason
      </h3>
      <p class="m-sentence">
        {{ mute.reason || '(no reason recorded)' }}
      </p>
      <!-- S4: the facts line is TorMetaLine — the separator law is
           the component's (a mid-dot only between present items) -->
      <TorMetaLine
        class="m-meta tor-nums"
        :items="[
          `by ${mute.createdBy}`,
          relTime(mute.createdAt),
          mute.until ? `expires ${relTime(mute.until)}` : false,
        ]"
      />
    </section>

    <section class="m-sec">
      <h3 class="m-h">
        The mute law
      </h3>
      <p class="m-sentence">
        {{ law }}
      </p>
    </section>

    <section class="m-sec">
      <h3 class="m-h">
        Test case
      </h3>
      <p class="m-sentence">
        <router-link
          class="m-link tor-mono"
          :to="{ name: 'case-detail', params: { ...projectParams(mute.projectId), caseId: mute.caseId } }"
          :title="mute.caseId"
        >{{ mute.caseName || shortId('case', mute.caseId) }}</router-link>
        Its failures stay recorded; they stop failing verdicts.
      </p>
    </section>

    <section
      v-if="driven && mute.defectId"
      class="m-sec"
      data-testid="mute-driver"
    >
      <h3 class="m-h">
        Driving defect
      </h3>
      <p class="m-sentence">
        <!-- openspec fix-touch-floors-rest: a control on a line of its own,
             so it wears the band (the test case link above is in a sentence) -->
        <button
          class="m-link tor-hit"
          type="button"
          title="Open the driving defect"
          @click="emit('open-defect', mute.defectId!)"
        >
          {{ driverTitle || shortId('defect', mute.defectId) }}
        </button>
      </p>
    </section>
  </div>
</template>

<style scoped>
/* R12: the .tabpanel rhythm — 12px between sections, 6px head to
 * content; sentence-case sm/600 heads, no uppercase small caps */
.mov {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
}
.m-sec {
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.m-h {
  margin: 0;
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-primary);
}
.m-sentence {
  margin: 0;
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
  line-height: var(--tor-lh-body);
  max-width: 78ch;
  overflow-wrap: anywhere;
}
.m-meta {
  margin: var(--tor-space-1) 0 0;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-sm);
}
.m-link {
  border: 0;
  padding: 0;
  background: none;
  color: var(--color-link-text);
  font: inherit;
  font-weight: 500;
  cursor: pointer;
  text-decoration: none;
}
.m-link:hover {
  text-decoration: underline;
}
.m-link:focus-visible {
  
  
  border-radius: var(--tor-radius-control);
}
</style>

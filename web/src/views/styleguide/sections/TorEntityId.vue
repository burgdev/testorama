<script setup lang="ts">
/**
 * The TorEntityId section (§4.1): every kind × variant × action, the
 * two-tone law, the state-toned glyphs, the passthrough cases and the
 * in-a-link row (where ids are action="none" — §3.4's no-nesting
 * law). Card mode arrives in S3 (sections/TorEntityIdCard.vue).
 */
import { ref } from 'vue'
import TorEntityId from '@/components/ui/TorEntityId.vue'
import type { EntityKind } from '@/lib/entityId'
import { FIXTURE_DEFECT_STATES, FIXTURE_FOREIGN_IDS, FIXTURE_IDS, FIXTURE_RUN_VERDICTS } from '../fixtures'

/** the example's link target: a RESOLVED route (the params the route
 *  names), so the section's rows render instead of throwing "Missing
 *  required param spaceId" at mount (full UI review N1, the micro's
 *  item 14) */
const linkTo = ref({ name: 'testruns', params: { spaceId: 'general', project: 'demo' } })
const kinds = Object.entries(FIXTURE_IDS) as [EntityKind, string][]
</script>

<template>
  <section
    class="sec"
    data-testid="sg-section-tor-entity-id"
  >
    <h2>TorEntityId</h2>
    <p class="sec-note">
      One component for every id a reader sees: prefix muted, the 7-char tail in ink, the full id in <code>title</code>. One action
      per id — never two.
    </p>

    <h3>Text, action none</h3>
    <div class="row">
      <TorEntityId
        v-for="[kind, id] in kinds"
        :id="id"
        :key="kind"
        :kind="kind"
      />
    </div>

    <h3>Chip, glyph, state-toned (defect states)</h3>
    <div class="row">
      <TorEntityId
        v-for="st in FIXTURE_DEFECT_STATES"
        :id="FIXTURE_IDS.defect"
        :key="st"
        kind="defect"
        :state="st"
        variant="chip"
        glyph
      />
    </div>

    <h3>Run verdicts</h3>
    <div class="row">
      <TorEntityId
        v-for="v in FIXTURE_RUN_VERDICTS"
        :id="FIXTURE_IDS.run"
        :key="v"
        kind="run"
        :state="v"
        variant="chip"
        glyph
      />
    </div>

    <h3>Actions: link · copy</h3>
    <div class="row">
      <TorEntityId
        :id="FIXTURE_IDS.run"
        kind="run"
        action="link"
        :to="linkTo"
      />
      <TorEntityId
        :id="FIXTURE_IDS.result"
        kind="result"
        action="copy"
      />
      <TorEntityId
        :id="FIXTURE_IDS.defect"
        kind="defect"
        action="copy"
        variant="chip"
        glyph
      />
    </div>

    <h3>Inside a navigating row (action none — the row navigates)</h3>
    <RouterLink
      :to="linkTo"
      class="row-link"
    >
      <span>Python demo suite #25</span>
      <TorEntityId
        :id="FIXTURE_IDS.run"
        kind="run"
      />
    </RouterLink>

    <h3>Passthrough (foreign ids — never a fake badge)</h3>
    <div class="row">
      <TorEntityId
        v-for="id in FIXTURE_FOREIGN_IDS"
        :id="id"
        :key="id || 'empty'"
        kind="run"
        variant="chip"
        glyph
      />
    </div>
  </section>
</template>

<style scoped>
.sec {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
}
.sec h2 {
  margin: 0;
  font-size: var(--tor-text-lg);
  font-weight: 600;
}
.sec h3 {
  margin: var(--tor-space-3) 0 0;
  font-size: var(--tor-text-min);
  font-weight: 500;
  color: var(--color-text-muted);
}
.sec-note {
  margin: 0;
  max-width: 75ch;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-sm);
}
.row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--tor-space-3);
  padding: var(--tor-space-2) var(--tor-space-3);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
}
.row-link {
  display: inline-flex;
  align-items: center;
  gap: var(--tor-space-3);
  padding: var(--tor-space-2) var(--tor-space-3);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  text-decoration: none;
  color: var(--color-text-primary);
  font-size: var(--tor-text-sm);
}
.row-link:hover {
  background: var(--color-control-bg-hover);
}
</style>

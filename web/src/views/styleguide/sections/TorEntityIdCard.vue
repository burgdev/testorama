<script setup lang="ts">
/**
 * The TorEntityId CARD MODE section (add-design-system S3, task 3.6):
 * the peek rung of the presentation ladder — hover previews after
 * 300ms on a mouse pointer only, click/tap pins, ArrowDown pins +
 * focuses from any open state, Esc closes and returns focus. The
 * styleguide provides the fixture binder registry (cardRegistry.ts —
 * the REAL cards fed by wire-shaped fixtures, with the latency and
 * failure toggles driving the real frame's loading/failed states);
 * the app provides the bare real registry at its root (main.ts).
 */
import { FIXTURE_DEFECT_STATES, FIXTURE_IDS, FIXTURE_RUN_VERDICTS } from '../fixtures'
import { fixtureCardCfg } from '../cardRegistry'
import TorEntityId from '@/components/ui/TorEntityId.vue'

const defectId: string = FIXTURE_IDS.defect
const runId: string = FIXTURE_IDS.run
</script>

<template>
  <section
    class="sec"
    data-testid="sg-section-tor-entity-id-card"
  >
    <h2>TorEntityId card mode</h2>
    <p class="sec-note">
      One action contains the others: the card holds the copy and the open link. Hover previews (300ms in, 150ms out) on a mouse
      pointer only, per event and never a media query, and a click pins. In this styleguide the card renders through
      <code>fixtureCardRegistry</code>, the real cards on fixture data; the app provides the bare registry at its root.
    </p>

    <h3>The five card kinds (chip + glyph)</h3>
    <div class="row">
      <TorEntityId
        :id="defectId"
        kind="defect"
        :state="FIXTURE_DEFECT_STATES[1]"
        action="card"
        variant="chip"
        glyph
        project="demo"
      />
      <TorEntityId
        :id="runId"
        kind="run"
        :state="FIXTURE_RUN_VERDICTS[0]"
        action="card"
        variant="chip"
        glyph
        project="demo"
      />
      <TorEntityId
        :id="FIXTURE_IDS.case"
        kind="case"
        action="card"
        variant="chip"
        glyph
        project="demo"
      />
      <TorEntityId
        :id="FIXTURE_IDS.suggestion"
        kind="suggestion"
        action="card"
        variant="chip"
        glyph
        project="demo"
      />
      <TorEntityId
        :id="FIXTURE_IDS.link"
        kind="link"
        action="card"
        variant="chip"
        glyph
        project="demo"
      />
    </div>

    <h3>Text variant (inline citation)</h3>
    <div class="row">
      <span class="cite">failed in</span>
      <TorEntityId
        :id="runId"
        kind="run"
        action="card"
        project="demo"
      />
    </div>

    <h3>Fixture toggles (the frame's loading + failed states)</h3>
    <div class="row">
      <label class="tgl">
        <input
          v-model.number="fixtureCardCfg.latencyMs"
          type="range"
          min="0"
          max="1200"
          step="200"
        >
        card latency {{ fixtureCardCfg.latencyMs }}ms
      </label>
      <label class="tgl tor-hit">
        <input
          v-model="fixtureCardCfg.fail"
          type="checkbox"
        >
        card fetch fails
      </label>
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
.cite {
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.tgl {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
}
</style>

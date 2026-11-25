<script setup lang="ts">
/**
 * The TorPopover section: the three triggers (click / hover-click /
 * manual), the roles (dialog / menu), nesting (a picker inside the
 * card), and the fixture card with its LATENCY and FAILURE toggles —
 * the loading skeleton and the §3.5 failed state.
 */
import { ref } from 'vue'
import TorPopover from '@/components/ui/TorPopover.vue'
import TorEntityId from '@/components/ui/TorEntityId.vue'
import { FIXTURE_CARDS, FIXTURE_IDS } from '../fixtures'
import { fixtureCardCfg } from '../cardRegistry'
import FixtureCard from '../FixtureCard.vue'

const open = ref(false)
const menuOpen = ref(false)
const cardOpen = ref(false)
const nestedOpen = ref(false)
</script>

<template>
  <section
    class="sec"
    data-testid="sg-section-tor-popover"
  >
    <h2>TorPopover</h2>
    <p class="sec-note">
      One engine: dialog or menu semantics, Esc and focus return through the layer stack, outside-pointerdown close, siblings
      replace and children nest. Width <code>min(340px, 100vw - 16px)</code> for cards.
    </p>

    <h3>Click, dialog role</h3>
    <div class="row">
      <TorPopover
        v-model:open="open"
        label="Run properties"
        :width="340"
      >
        <template #trigger="{ props }">
          <button
            v-bind="props"
            class="tor-btn ghost small"
            type="button"
            data-testid="sg-pop-dialog-open"
          >
            Properties
          </button>
        </template>
        <div class="pop-body">
          <TorEntityId
            :id="FIXTURE_IDS.run"
            kind="run"
            action="copy"
            variant="chip"
            glyph
          />
          <p>Esc closes and focus returns to the trigger; a click outside closes too.</p>
        </div>
      </TorPopover>
    </div>

    <h3>Click, menu role</h3>
    <div class="row">
      <TorPopover
        v-model:open="menuOpen"
        kind="menu"
        label="Actions"
      >
        <template #trigger="{ props }">
          <button
            v-bind="props"
            class="tor-btn ghost small"
            type="button"
            data-testid="sg-pop-menu-open"
          >
            Actions
          </button>
        </template>
        <div class="pop-menu">
          <button type="button">
            Open in report
          </button>
          <button type="button">
            Copy link
          </button>
          <button type="button">
            Hide from lists
          </button>
        </div>
      </TorPopover>
    </div>

    <h3>Hover-click: the entity card (fixture, with toggles)</h3>
    <div class="row">
      <TorPopover
        v-model:open="cardOpen"
        trigger="hover-click"
        :label="`${FIXTURE_CARDS.defect.title} details`"
        :width="340"
      >
        <template #trigger="{ props }">
          <button
            v-bind="props"
            type="button"
            class="card-trigger"
            data-testid="sg-pop-card-open"
          >
            <TorEntityId
              :id="FIXTURE_IDS.defect"
              kind="defect"
              variant="chip"
              glyph
              state="new"
            />
          </button>
        </template>
        <!-- nesting: a picker INSIDE the card is the card's child -->
        <div class="pop-body">
          <FixtureCard kind="defect" />
          <TorPopover
            v-model:open="nestedOpen"
            kind="menu"
            label="Card actions"
          >
            <template #trigger="{ props }">
              <button
                v-bind="props"
                class="tor-btn ghost small"
                type="button"
                data-testid="sg-pop-nested-open"
              >
                More…
              </button>
            </template>
            <div class="pop-menu">
              <button type="button">
                Copy id
              </button>
              <button type="button">
                Open in Defects
              </button>
            </div>
          </TorPopover>
        </div>
      </TorPopover>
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
.card-trigger {
  border: 0;
  background: none;
  padding: 0;
  font: inherit;
  cursor: pointer;
}
.pop-body {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
}
.pop-menu {
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.pop-menu button {
  border: 0;
  background: none;
  padding: 6px 10px;
  border-radius: var(--tor-radius-control);
  font: inherit;
  font-size: var(--tor-text-sm);
  text-align: start;
  color: var(--color-text-primary);
  cursor: pointer;
}
.pop-menu button:hover {
  background: var(--color-control-bg-hover);
}
.tgl {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
}
</style>

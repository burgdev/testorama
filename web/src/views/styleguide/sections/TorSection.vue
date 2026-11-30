<script setup lang="ts">
/**
 * The TorSection section: the Detail's section blocks and the Settings
 * family's sub-sections. The one heading case (an h3 at sm/600, sentence
 * case), the count badge after the label (a figure, or "n noun"; 0
 * renders nothing: the stray "0" of D14), the aside action, the card
 * frame where the section is a unit, and the rule between plain
 * sections. Pure fixtures.
 */
import TorSection from '@/components/ui/TorSection.vue'

const DESCRIPTION =
  'The card form submits once when the network drops between the first and the second attempt. The retry button is pressed twice, and the second press is the one that lands.'
</script>

<template>
  <section
    class="sec"
    data-testid="sg-section-tor-section"
  >
    <h2>TorSection</h2>
    <p class="sec-note">
      The section block: one heading case (an h3 at sm/600, sentence case, never uppercased in the source), the count badge after the label, the aside action, a card frame only where the section is a unit, and the rule between sections.
    </p>

    <h3>A detail body: plain sections one after another (the rule between them), the aside action, the counts</h3>
    <div class="pane">
      <TorSection title="Description">
        <p class="sg-prose">
          {{ DESCRIPTION }}
        </p>
      </TorSection>
      <TorSection
        title="Last 3 runs"
        :count="3"
      >
        <template #aside>
          <button
            type="button"
            class="tor-btn ghost small"
          >
            Show all
          </button>
        </template>
        <ul class="sg-runs">
          <li>ci-nightly#1 · failed · 5d ago</li>
          <li>ci-nightly#2 · passed · 5d ago</li>
          <li>live-run#44 · failed · 5d ago</li>
        </ul>
      </TorSection>
      <TorSection
        title="Latest failure in ci-nightly#1"
        :count="0"
      >
        <p class="sg-prose">
          The count is 0, so no badge renders after the label (D14: the stray "0" retires).
        </p>
      </TorSection>
      <TorSection
        title="Linked defects"
        :count="{ n: 4, noun: 'defect' }"
      >
        <p class="sg-prose">
          A count of "n noun" spells through the one pluralize helper.
        </p>
      </TorSection>
    </div>

    <h3>A unit: the card frame</h3>
    <div class="pane">
      <TorSection
        title="Case health"
        :count="{ n: 38, noun: 'test case' }"
        card
      >
        <template #aside>
          <button
            type="button"
            class="tor-btn ghost small"
          >
            Open overview
          </button>
        </template>
        <p class="sg-prose">
          38.09% passing. Four cases need attention: two login timeouts, the checkout and the SDK finish.
        </p>
      </TorSection>
      <TorSection
        title="History"
        :count="2"
        card
      >
        <ul class="sg-runs">
          <li>Re-triaged as a product defect · 2d ago</li>
          <li>First seen in ci-nightly#1 · 5d ago</li>
        </ul>
      </TorSection>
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
.pane {
  padding: var(--tor-space-2) var(--tor-space-3);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
}
.sg-prose {
  margin: 0;
  max-width: 72ch;
  font-size: var(--tor-text-sm);
  line-height: var(--tor-lh-body);
  color: var(--color-text-secondary);
}
.sg-runs {
  list-style: none;
  margin: 0;
  padding: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-primary);
}
.sg-runs li {
  min-height: var(--tor-row-height);
  display: flex;
  align-items: center;
  border-bottom: 1px solid var(--color-border-subtle);
}
.sg-runs li:last-child {
  border-bottom: 0;
}
</style>

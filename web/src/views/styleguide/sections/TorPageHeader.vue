<script setup lang="ts">
/**
 * The TorPageHeader section: the List master's header on the primitive.
 * The title, the count line (pluralized, then the breakdown), the
 * actions cluster (a toggle, a primary action, TorToolbarMore) on the
 * count line, the one-line description under the title row and its "?"
 * when the line cuts, level 2, and the count's edge forms (0 stays, 1
 * is singular), and the one-row form below 1024. Pure fixtures.
 */
import { ref } from 'vue'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorPageHeader from '@/components/ui/TorPageHeader.vue'
import TorToolbarMore from '@/components/ui/TorToolbarMore.vue'
import type { TorToolbarMoreItem } from '@/components/ui/torToolbarMore.types'

const hidden = ref(false)
const RUN_MORE: TorToolbarMoreItem[] = [
  {
    key: 'hidden',
    label: 'Show hidden',
    get on() {
      return hidden.value
    },
    action: () => {
      hidden.value = !hidden.value
    },
  },
  { key: 'export', label: 'Export…', action: () => {} },
]
const MILESTONE_MORE: TorToolbarMoreItem[] = [{ key: 'rederive', label: 'Re-derive', action: () => {} }]

/** Milestones' three-line description (D9), now one line */
const LONG =
  'Release entities run group into verdicts and readiness from the case census, frozen at release. Unassigned runs stay first-class: a run without a milestone is listed here until it has one.'
const SHORT = 'Every test run of this project, newest first.'
</script>

<template>
  <section
    class="sec"
    data-testid="sg-section-tor-page-header"
  >
    <h2>TorPageHeader</h2>
    <p class="sec-note">
      The page header of the List, the Board and the Settings family: one h1 at the page-title rule, the count line under it, the actions on the count line at the right (wrapping under the title below 1024; `one-row` keeps them beside the title there, the count under both), the description on one line under the title row.
    </p>

    <h3>The List master: title, count with a breakdown, a toggle and the more menu</h3>
    <div class="pane pane-wide">
      <TorPageHeader
        title="Test runs"
        :count="{ n: 7, noun: 'test run' }"
        :meta="['api', '2m ago']"
      >
        <template #actions>
          <button
            type="button"
            class="tor-btn ghost small"
            aria-pressed="false"
          >
            Show hidden
          </button>
          <TorToolbarMore
            label="Test runs toolbar, more actions"
            :items="RUN_MORE"
          />
        </template>
      </TorPageHeader>
    </div>

    <h3>A primary action, the one-line description and its "?" (the line cuts: measured)</h3>
    <div class="pane pane-wide">
      <TorPageHeader
        title="Milestones"
        :count="{ n: 2, noun: 'milestone' }"
      >
        <template #actions>
          <button
            type="button"
            class="tor-btn primary small"
          >
            <TorIcon
              name="plus"
              :size="14"
            />
            New milestone
          </button>
          <TorToolbarMore
            label="Milestones toolbar, more actions"
            :items="MILESTONE_MORE"
          />
        </template>
        <template #description>
          {{ LONG }}
        </template>
      </TorPageHeader>
    </div>

    <h3>Counting: the count not read yet, its line held at its own height</h3>
    <div class="pane pane-wide">
      <TorPageHeader
        title="Test runs"
        counting
      />
    </div>

    <h3>A short description fits: no "?"; the count stays at 0 ("0 dashboards")</h3>
    <div class="pane pane-wide">
      <TorPageHeader
        title="Dashboards"
        :count="{ n: 0, noun: 'dashboard' }"
      >
        <template #description>
          {{ SHORT }}
        </template>
      </TorPageHeader>
    </div>

    <h3>One row below 1024 (`one-row`): actions too wide for the title's line wrap under it, still at the right</h3>
    <div class="pane pane-wide">
      <TorPageHeader
        data-testid="sg-onerow-wide"
        title="Test runs"
        :count="{ n: 7, noun: 'test run' }"
        one-row
      >
        <template #actions>
          <button
            type="button"
            class="tor-btn ghost small"
          >
            Show hidden test runs
          </button>
          <button
            type="button"
            class="tor-btn ghost small"
          >
            Export the history
          </button>
          <button
            type="button"
            class="tor-btn primary small"
          >
            Upload results
          </button>
        </template>
      </TorPageHeader>
    </div>

    <h3>One row with a title longer than the page: it ends in an ellipsis, the actions under it</h3>
    <div class="pane pane-wide">
      <TorPageHeader
        data-testid="sg-onerow-long"
        title="Nightly regression of the reporting service across every supported browser and device"
        :count="{ n: 4000, noun: 'test run' }"
        one-row
      >
        <template #actions>
          <button
            type="button"
            class="tor-btn primary small"
          >
            Upload results
          </button>
        </template>
      </TorPageHeader>
    </div>

    <h3>Level 2 (the element changes, the rule stays) and the singular count</h3>
    <div class="pane pane-wide">
      <TorPageHeader
        title="Projects"
        :count="{ n: 1, noun: 'project' }"
        :level="2"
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
.pane {
  padding: var(--tor-space-2) var(--tor-space-3);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}
/* the page's width: the header fills it as a page would */
.pane-wide {
  padding: 0;
  border: 0;
  border-radius: 0;
}
</style>

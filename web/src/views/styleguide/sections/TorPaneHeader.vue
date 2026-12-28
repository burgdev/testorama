<script setup lang="ts">
/**
 * The TorPaneHeader section: the Workspace's two rows at level 1 (the
 * master's form: back and the Overview verb leading, the live dot and
 * the controls at the right, the h1 with its count under them), Defects'
 * form (a top row leading with nothing), level 2 (the one title row, the
 * right pane's and a Settings topic's), and the live dot at level 2
 * only when it is set, and the three insets (pane, edge, none). Below
 * 1024 (the styleguide's 390 frame) every level-1 fixture folds into
 * ONE wrapping row: the h1 first, the top row's parts at its right, the
 * count line under them (openspec unify-defects-runs-anatomy, Q3). Pure
 * fixtures.
 */
import TorIcon from '@/components/ui/TorIcon.vue'
import TorPaneHeader from '@/components/ui/TorPaneHeader.vue'
import TorToolbarMore from '@/components/ui/TorToolbarMore.vue'
import type { TorToolbarMoreItem } from '@/components/ui/torToolbarMore.types'

const REPORT_MORE: TorToolbarMoreItem[] = [
  { key: 'globals', label: 'Run globals', action: () => {} },
  { key: 'share', label: 'Copy link', action: () => {} },
]
const DEFECTS_MORE: TorToolbarMoreItem[] = [
  { key: 'zen', label: 'Zen mode', action: () => {} },
  { key: 'help', label: 'What Defects shows', action: () => {} },
]

/** the back link's targets: named routes of the app (the link must resolve) */
const RUN_REPORT = { name: 'testrun-report', params: { spaceId: 'general', project: 'demo', testrunId: 'run_01M6VZA2NM02VB4BP69STV7QT7' } }
const TEST_RUNS = { name: 'testruns', params: { spaceId: 'general', project: 'demo' } }
</script>

<template>
  <section
    class="sec"
    data-testid="sg-section-tor-pane-header"
  >
    <h2>TorPaneHeader</h2>
    <p class="sec-note">
      The Workspace's pane head in two rows at level 1 (the master's form) and one row at level 2; md/600 on both levels, the level-2 h2 never larger than the h1.
      Below 1024 (the 390 frame) a level-1 head is one wrapping row: the h1 first, the top row's parts at its right, the count line under them.
    </p>

    <h3>Level 1, the master: back link and the Overview verb, the live dot, the controls, then the h1 and its count</h3>
    <div class="pane pane-head">
      <TorPaneHeader
        title="Error panel showcase"
        :level="1"
        :count="{ n: 52, noun: 'test case' }"
        :meta="['api', 'started 2m ago', 'ran 12s']"
        :back="{ label: 'Run report', to: RUN_REPORT }"
        live
      >
        <template #nav>
          <button
            type="button"
            class="tor-pane-header-verb tor-hit"
          >
            Overview
          </button>
        </template>
        <template #actions>
          <button
            type="button"
            class="sg-ico tor-hit"
            aria-label="Expand"
          >
            <TorIcon
              name="fullscreen"
              :size="16"
            />
          </button>
          <button
            type="button"
            class="sg-ico tor-hit"
            aria-label="Help"
          >
            <TorIcon
              name="help"
              :size="16"
            />
          </button>
          <TorToolbarMore
            label="Run report, more actions"
            :items="REPORT_MORE"
          />
        </template>
      </TorPaneHeader>
    </div>

    <h3>Level 1, Defects: size="xl" (the List's h1 size, Q1 (a)); the top row leads with nothing; the count line reads the total, the meta after it</h3>
    <div class="pane pane-head">
      <TorPaneHeader
        title="Defects"
        :level="1"
        size="xl"
        :count="{ n: 904, noun: 'defect' }"
        :meta="['in 7 groups']"
        live
      >
        <template #actions>
          <button
            type="button"
            class="sg-ico tor-hit"
            aria-label="Expand"
          >
            <TorIcon
              name="fullscreen"
              :size="16"
            />
          </button>
          <button
            type="button"
            class="sg-ico tor-hit"
            aria-label="Help"
          >
            <TorIcon
              name="help"
              :size="16"
            />
          </button>
          <TorToolbarMore
            label="Defects toolbar, more actions"
            :items="DEFECTS_MORE"
          />
        </template>
      </TorPaneHeader>
    </div>

    <h3>Counting: the count not read yet, its line held at its own height</h3>
    <div class="split">
      <div class="pane pane-head">
        <TorPaneHeader
          title="Test cases"
          :level="1"
          counting
        />
      </div>
    </div>

    <h3>Level 2: the one title row (the right pane, a Settings topic), and the live dot only when set</h3>
    <div class="split">
      <div class="pane pane-head">
        <TorPaneHeader
          title="Overview"
          :meta="['Every number the list counts']"
          :level="2"
        />
      </div>
      <div class="pane pane-head">
        <TorPaneHeader
          title="Appearance"
          :level="2"
        />
      </div>
      <div class="pane pane-head">
        <TorPaneHeader
          title="Overview"
          :level="2"
          live
        />
      </div>
    </div>

    <h3>The inset: pane (the default, the masters' 4/12/8, in a pane whose rows carry the same 12px), edge (a pane with a gutter of its own: the head at the content edge, the block rhythm kept), none (a card's topic head: the card supplies the gutter and the spacing)</h3>
    <div class="split">
      <div class="pane pane-head">
        <TorPaneHeader
          title="Overview"
          :level="2"
        />
        <p class="sg-line">
          the list rows' edge
        </p>
      </div>
      <div class="pane pane-head pane-gutter">
        <TorPaneHeader
          title="Overview"
          :level="2"
          inset="edge"
        />
        <p class="sg-line">
          the pane's content edge
        </p>
      </div>
      <div class="pane pane-card">
        <TorPaneHeader
          title="Appearance"
          :level="2"
          inset="none"
        />
        <p class="sg-line">
          the card's content edge
        </p>
      </div>
    </div>

    <h3>The size: xl is level 1's page-h1 rule; an h2 ignores it (never larger than the h1), and a default host never moves</h3>
    <div class="split">
      <div class="pane pane-head">
        <TorPaneHeader
          title="Topic"
          :level="2"
          size="xl"
        />
        <p class="sg-line">
          level 2 ignores size: it stays the md/600 h2
        </p>
      </div>
      <div class="pane pane-head">
        <TorPaneHeader
          title="Overview"
          :level="2"
          :meta="['Every number the list counts']"
        />
        <p class="sg-line">
          no size passed: md, as every host but one reads it
        </p>
      </div>
    </div>

    <h3>An empty title renders no title element: the count line and the top row stand alone (the report's Defects tab, whose tab IS the title)</h3>
    <div class="pane pane-head">
      <TorPaneHeader
        title=""
        :level="1"
        size="xl"
        :count="{ n: 4, noun: 'defect' }"
      >
        <template #actions>
          <button
            type="button"
            class="sg-ico tor-hit"
            aria-label="Expand"
          >
            <TorIcon
              name="fullscreen"
              :size="16"
            />
          </button>
        </template>
      </TorPaneHeader>
    </div>

    <h3>Level 1 with a back link and no verb (the compare modes), at the pane's own width</h3>
    <div class="pane pane-head pane-narrow">
      <TorPaneHeader
        title="Compare"
        :back="{ label: 'Run report', to: TEST_RUNS }"
        :level="1"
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
/* a pane head's frame: the raised surface and the rule the hosts paint
 * (the report's .rp-head), here so the two rows read in context */
.pane {
  padding: 0;
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  overflow: hidden;
}
.pane-head {
  background: var(--color-bg-raised);
}
.pane-narrow {
  max-width: 340px;
}
/* the inset cells' content line: the edge the head must share */
.sg-line {
  margin: 0;
  padding: var(--tor-space-1) var(--tor-space-3) var(--tor-space-2);
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
}
/* a pane with a gutter of its own (the Defects overview's 20px): the
   default head's 12px pushes the h2 past the body's edge; edge puts
   them on one x */
.pane-gutter {
  padding: 0 var(--tor-space-5);
}
.pane-gutter .sg-line {
  padding-inline: 0;
}
/* a card's topic head (the Settings topics): the card's 16px inset is
   the head's own */
.pane-card {
  padding: var(--tor-space-4);
  background: var(--tor-surface-card);
}
.pane-card .sg-line {
  padding-inline: 0;
}
.split {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: var(--tor-space-3);
}
/* the icon control of the actions cluster: the toolbar's quiet 26px
 * ghost (TorToolbarMore's trigger geometry) */
.sg-ico {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 26px;
  border: 1px solid transparent;
  border-radius: var(--tor-radius-control);
  background: transparent;
  color: var(--color-text-secondary);
  cursor: pointer;
}
.sg-ico:hover,
.sg-ico:focus-visible {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
@media (max-width: 1023px) {
  .split {
    grid-template-columns: 1fr;
  }
}
</style>

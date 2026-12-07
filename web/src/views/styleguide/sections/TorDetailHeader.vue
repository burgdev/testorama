<script setup lang="ts">
/**
 * The TorDetailHeader section: the Detail's header as a page (level 1:
 * the back link "‹ Test cases", the wrapping title, the CASE- chip with
 * the full id in title, the lowercase status chip inline, the meta line,
 * one primary action and the more menu, the tabs with count badges),
 * in a pane (level 2: the defect detail, with its back link; the case
 * detail embedded in a split's right pane, without one, its actions on
 * the title row), and the forms without an id. Pure fixtures.
 */
import TorDetailHeader from '@/components/ui/TorDetailHeader.vue'
import TorMetaLine from '@/components/ui/TorMetaLine.vue'
import TorToolbarMore from '@/components/ui/TorToolbarMore.vue'
import type { TorToolbarMoreItem } from '@/components/ui/torToolbarMore.types'
import { FIXTURE_IDS } from '../fixtures'

const CASE_MORE: TorToolbarMoreItem[] = [
  { key: 'hide', label: 'Hide', action: () => {} },
  { key: 'link', label: 'Copy link', action: () => {} },
]
const DEFECT_MORE: TorToolbarMoreItem[] = [
  { key: 'mute', label: 'Mute', action: () => {} },
  { key: 'link', label: 'Copy link', action: () => {} },
]

const TEST_CASES = { name: 'cases', params: { spaceId: 'general', project: 'demo' } }
const DEFECTS = { name: 'defects', params: { spaceId: 'general', project: 'demo' } }

const CASE_META = ['1 run', '1 failure', 'last seen 5d ago']
const DEFECT_META = ['product', '1 test case', '0 retries']
const LONG_TITLE =
  'Verifies that the card form submits once when the network drops between the first and the second attempt and the retry button is pressed twice'
</script>

<template>
  <section
    class="sec"
    data-testid="sg-section-tor-detail-header"
  >
    <h2>TorDetailHeader</h2>
    <p class="sec-note">
      The Detail's header: the back link "‹ Parent page", the title (xl as a page, md in a pane), the entity id chip, the lowercase status chip inline after the title, the meta line, the actions, the tabs.
    </p>

    <h3>Level 1: case detail (the Detail master): id chip, failed chip, meta, one primary, the more menu, tabs with counts</h3>
    <div class="pane">
      <TorDetailHeader
        :id="FIXTURE_IDS.case"
        title="api/login/timeout waits for the card form"
        kind="case"
        :status="{ key: 'failed' }"
        :back="{ label: 'Test cases', to: TEST_CASES }"
      >
        <template #actions>
          <button
            type="button"
            class="tor-btn primary small"
          >
            Edit
          </button>
          <TorToolbarMore
            label="Test case, more actions"
            :items="CASE_MORE"
          />
        </template>
        <template #meta>
          <TorMetaLine :items="CASE_META" />
        </template>
        <template #tabs>
          <div
            class="tabs"
            role="tablist"
            aria-label="Test case sections"
          >
            <button
              type="button"
              class="tab tor-ring-inset"
              role="tab"
              aria-selected="true"
            >
              Overview
            </button>
            <button
              type="button"
              class="tab tor-ring-inset"
              role="tab"
              aria-selected="false"
            >
              Test runs
              <span class="tab-count tor-nums">1</span>
            </button>
            <button
              type="button"
              class="tab tor-ring-inset"
              role="tab"
              aria-selected="false"
            >
              History
              <span class="tab-count tor-nums">3</span>
            </button>
          </div>
        </template>
      </TorDetailHeader>
    </div>

    <h3>Level 2: the defect detail in the registry's right pane (md/600, never larger than the page's h1)</h3>
    <div class="pane">
      <TorDetailHeader
        :id="FIXTURE_IDS.defect"
        title="(?i)Connection reset by peer"
        kind="defect"
        :back="{ label: 'Defects', to: DEFECTS }"
        :level="2"
      >
        <template #actions>
          <button
            type="button"
            class="tor-btn primary small"
          >
            Acknowledge
          </button>
          <TorToolbarMore
            label="Defect, more actions"
            :items="DEFECT_MORE"
          />
        </template>
        <template #meta>
          <TorMetaLine :items="DEFECT_META" />
        </template>
      </TorDetailHeader>
    </div>

    <h3>Level 2 without a back link (the case detail embedded in the split's right pane): the actions join the title row, no row for the menu alone</h3>
    <div class="pane">
      <TorDetailHeader
        :id="FIXTURE_IDS.case"
        title="api/login/timeout waits for the card form"
        kind="case"
        :status="{ key: 'failed' }"
        :level="2"
      >
        <template #actions>
          <button
            type="button"
            class="tor-btn ghost small"
          >
            Assign me
          </button>
          <TorToolbarMore
            label="Case, more actions"
            :items="CASE_MORE"
          />
        </template>
        <template #meta>
          <TorMetaLine :items="CASE_META" />
        </template>
      </TorDetailHeader>
    </div>

    <h3>No id (L31 decides whether that is lawful); a passed chip; a title that wraps whole</h3>
    <div class="pane">
      <TorDetailHeader
        title="Login shows the dashboard"
        :status="{ key: 'passed' }"
      />
      <TorDetailHeader
        :title="LONG_TITLE"
        :status="{ key: 'broken' }"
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
  /* no gap of its own: the header owns the spacing below it */
  gap: 0;
}
/* the tab strip the host brings (Milestones' tab grammar: the count
 * badge after the label, the active tab in the accent) */
.tabs {
  display: flex;
  gap: var(--tor-space-2);
  border-bottom: 1px solid var(--color-border-subtle);
}
.tab {
  display: inline-flex;
  align-items: center;
  gap: var(--tor-space-1-5);
  min-height: 32px;
  padding: 0 var(--tor-space-2);
  border: 0;
  border-bottom: 2px solid transparent;
  margin-bottom: -1px;
  background: none;
  font: inherit;
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
  cursor: pointer;
}
.tab[aria-selected='true'] {
  color: var(--color-nav-item-text-active);
  font-weight: 500;
  border-bottom-color: var(--color-intent-primary-bg);
}
.tab-count {
  font-size: var(--tor-text-2xs);
  color: var(--color-text-muted);
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  padding: 0 5px;
  line-height: 16px;
}
</style>

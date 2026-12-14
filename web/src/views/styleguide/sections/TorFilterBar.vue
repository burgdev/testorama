<script setup lang="ts">
/**
 * The TorFilterBar section: the three rows in the report's order
 * (search, quick, status), the search-only bar of a List with no counts
 * (an empty slot renders no row), and the bar without quick chips. The
 * search slot's TorFilter and the quick slot's TorFilterQuickChips are
 * components/filter/ (store and API components, no ui/ primitive), so
 * this pure section stands fixtures in their place at the control
 * height, and its visible note says so: the search stand-in is a label,
 * a "+" and the placeholder; the chip stand-in copies the real
 * .tqc-chip (its resting tokens, its leading check when pressed: never
 * colour alone); the status row is the real TorStatusCounts.
 */
import { ref } from 'vue'
import TorFilterBar from '@/components/ui/TorFilterBar.vue'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorStatusCounts from '@/components/ui/TorStatusCounts.vue'

const COUNTS = { total: 42, failed: 4, broken: 1, passed: 16, skipped: 0, unknown: 21, flaky: 0 }
const QUICK = ['Failures', 'Retry', 'Flaky']
const pressed = ref<Record<string, boolean>>({ Failures: true })

/** the stand-in for the search slot's TorFilter: a label, a "+" and the
 *  placeholder, at --tor-control-h */
const PLACEHOLDER = 'Search test cases: words, milestone:v1.2, owner:u-alice'
</script>

<template>
  <section
    class="sec"
    data-testid="sg-section-tor-filter-bar"
  >
    <h2>TorFilterBar</h2>
    <p class="sec-note">
      The filter rows in the report's order: the search (exactly one TorFilter, 32px), the quick chips, the status counts. An empty slot renders no row. Below 1024 the rows wrap per the filter geometry.
      The search and quick rows here are stand-ins for <code>TorFilter</code> and <code>TorFilterQuickChips</code> (store and API components).
    </p>

    <h3>All three rows: search, quick, status</h3>
    <div class="pane">
      <TorFilterBar label="Test cases filters">
        <template #search>
          <div
            class="sg-filter"
            role="searchbox"
            aria-label="Search test cases (fixture)"
          >
            <TorIcon
              name="plus"
              :size="14"
            />
            <span class="sg-filter-ph">{{ PLACEHOLDER }}</span>
          </div>
        </template>
        <template #quick>
          <button
            v-for="q in QUICK"
            :key="q"
            type="button"
            class="sg-chip tor-hit"
            :aria-pressed="pressed[q] ? 'true' : 'false'"
            @click="pressed[q] = !pressed[q]"
          >
            <TorIcon
              v-if="pressed[q]"
              name="check"
              :size="12"
            />
            <span class="sg-chip-label">{{ q }}</span>
          </button>
        </template>
        <template #status>
          <TorStatusCounts
            :counts="COUNTS"
            variant="chip"
            name="hide"
          />
        </template>
      </TorFilterBar>
    </div>

    <h3>A List with no counts: the search row, then the body (no counts row renders)</h3>
    <div class="pane">
      <TorFilterBar label="Test runs filters">
        <template #search>
          <div
            class="sg-filter"
            role="searchbox"
            aria-label="Filter test runs (fixture)"
          >
            <TorIcon
              name="plus"
              :size="14"
            />
            <span class="sg-filter-ph">Filter test runs: words, verdict:failed, owner:u-alice</span>
          </div>
        </template>
      </TorFilterBar>
      <p class="sg-body-note">
        the body follows here
      </p>
    </div>

    <h3>Search and counts, no quick chips (the quick row renders nothing)</h3>
    <div class="pane pane-narrow">
      <TorFilterBar>
        <template #search>
          <div
            class="sg-filter"
            role="searchbox"
            aria-label="Search defects (fixture)"
          >
            <TorIcon
              name="plus"
              :size="14"
            />
            <span class="sg-filter-ph">Search defects: words, status:open, owner:u-alice</span>
          </div>
        </template>
        <template #status>
          <TorStatusCounts
            :counts="COUNTS"
            variant="chip"
            name="auto"
          />
        </template>
      </TorFilterBar>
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
  padding: var(--tor-space-2);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}
.pane-narrow {
  max-width: 340px;
}
/* the stand-in's outer geometry: exactly --tor-control-h, the control
 * radius, a subtle border, the placeholder in muted ink */
.sg-filter {
  display: flex;
  align-items: center;
  gap: var(--tor-space-1-5);
  flex: 1 1 auto;
  min-width: 0;
  height: var(--tor-control-h);
  padding: 0 var(--tor-control-pad-x);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-sm);
}
.sg-filter-ph {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--color-text-secondary);
}
/* the quick chip stand-in: the real TorFilterQuickChips .tqc-chip copied
 * (the quick-height token, the control radius, its resting tokens:
 * raised surface, default border, secondary ink; the hover wash; the
 * pressed accent fill) plus the real chip's leading check when pressed
 * (its law: never colour alone; the aria says the same). Its geometry
 * reads the tokens where the real chip writes raw px (its 10px inset,
 * its 5px gap): the control pad, the 1-5 space. */
.sg-chip {
  display: inline-flex;
  align-items: center;
  gap: var(--tor-space-1-5);
  height: var(--tor-filter-quick-h);
  box-sizing: border-box;
  padding: 0 var(--tor-control-pad-x);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-raised);
  font: inherit;
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
  cursor: pointer;
}
.sg-chip:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.sg-chip-label {
  white-space: nowrap;
}
.sg-chip[aria-pressed='true'] {
  background: var(--color-accent-bg-subtle);
  border-color: var(--color-accent-border);
  color: var(--color-nav-item-text-active);
}
.sg-body-note {
  margin: 0;
  font-size: var(--tor-text-min);
  color: var(--color-text-secondary);
}
</style>

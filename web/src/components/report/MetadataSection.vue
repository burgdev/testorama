<script setup lang="ts">
/**
 * MetadataSection (milestone 2, Awesome parity): the collapsible
 * key-value section web-awesome renders for Labels / Parameters
 * (TrMetadata + TrParameters + Metadata/MetadataList in its source):
 * a quiet header row (chevron + bold title + Counter island) over a
 * two-column `name → values` grid — NOT chips (the sonnet critique's #2:
 * solid info-blue Tag pills dominated the panel; Awesome's labels are a
 * quiet grid). Show-more collapses at 8 rows exactly like Awesome's
 * VISIBLE_LABELS_LIMIT / PARAMETERS_VISIBLE_LIMIT.
 *
 * Allure atoms used: Counter (the count badge), ArrowButton (the
 * chevron) — islands through PreactIsland like every composed atom.
 */
import { computed, ref, useSlots } from 'vue'
import { PreactIsland } from '@/lib/preactIsland'
import { Button, Counter } from '@allurereport/web-components/core'
import TagLabelPopup from './TagLabelPopup.vue'
import TorPopover from '@/components/ui/TorPopover.vue'
import TorIcon from '@/components/ui/TorIcon.vue'

const props = withDefaults(
  defineProps<{
    title: string
    /** key-value rows for the default grid body; optional when the
     * #body slot replaces the grid (the v3 Links section renders its
     * anchor chips through the slot — same section anatomy, different
     * body) */
    rows?: { name: string; values: string[] }[]
    /** collapsed-row limit (Awesome: 8) */
    limit?: number
    /** start expanded */
    open?: boolean
    /** the Counter badge value; defaults to rows.length (slot mounts
     * pass their own count — Links counts its links) */
    count?: number
    /** offer the Filter action on value chips (add-report-refinements
     *  item 11): the Labels section passes the token `name:value` up to
     *  the report's search bar; Parameters never filter (not in the
     *  report's label-token vocabulary) */
    filterEnabled?: boolean
    /** the header's count badge; a section whose rows are not a count
     *  (Identity) turns it off */
    counter?: boolean
    /** values wrap inside the pane instead of ending in an ellipsis */
    wrap?: boolean
  }>(),
  { rows: () => [], limit: 8, open: true, count: undefined, filterEnabled: false, counter: true, wrap: false },
)

const emit = defineEmits<{
  /** a value chip's Filter action — the search token (name:value) */
  filter: [token: string]
}>()

const opened = ref(props.open)
const showAll = ref(false)

/** ITEM 11 (tag/label popup): clicking a value chip opens the action
 *  popup — Copy (the old hover-revealed copy button moved in) and,
 *  when filterEnabled, Filter by `name:value`. One popup at a time,
 *  keyed by the value's identity; the layer stack returns focus to
 *  the chip on close (S6: TorPopover owns it — the anchor bookkeeping
 *  retired with the hand-rolled engine). */
const openKey = ref('')
function closeValuePopup() {
  openKey.value = ''
}
function valueToken(name: string, v: string): string | undefined {
  return props.filterEnabled ? `${name}:${v}` : undefined
}
function onValueFilter(token: string) {
  emit('filter', token)
  closeValuePopup()
}

const visibleRows = computed(() =>
  showAll.value ? props.rows : props.rows.slice(0, props.limit),
)
const overflow = computed(() => props.rows.length - props.limit)
const totalCount = computed(() => props.count ?? props.rows.length)
const hasBodySlot = computed(() => Boolean(useSlots()['body']))
</script>

<template>
  <section
    class="meta-sec"
    :class="{ wrap }"
    :data-testid="`metadata-${title.toLowerCase().replace(/\s+/g, '-')}`"
  >
    <button
      type="button"
      class="meta-head tor-ring-inset"
      :aria-expanded="opened"
      :data-testid="`metadata-toggle-${title.toLowerCase().replace(/\s+/g, '-')}`"
      @click="opened = !opened"
    >
      <span class="meta-title">{{ title }}</span>
      <PreactIsland
        v-if="counter"
        :comp="Counter"
        :island-props="{ count: totalCount, size: 's' }"
      />
      <span
        class="meta-chevron"
        aria-hidden="true"
      >
        <TorIcon
          name="chevron-down"
          :size="16"
        />
      </span>
    </button>
    <div
      v-if="opened"
      class="meta-body"
    >
      <!-- v3 item 1: a #body slot mount replaces the kv grid wholesale
           (Links renders anchor chips + its own show-more inside); the
           default body stays the Awesome metadata grid -->
      <slot
        v-if="hasBodySlot"
        name="body"
      />
      <div
        v-else
        class="meta-grid"
      >
        <div
          v-for="row in visibleRows"
          :key="row.name"
          class="meta-kv"
        >
          <span class="meta-kv-name">{{ row.name }}</span>
          <span class="meta-kv-values">
            <!-- value chips open the ITEM-11 action popup on click
                 (keyboard too — real buttons): Copy inside it (the old
                 hover copy button moved in) + Filter when offered -->
            <span
              v-for="v in row.values"
              :key="v"
              class="meta-kv-anchor"
            >
              <!-- S6: the chip rides TorPopover (the ONE engine); the
                   popup content (Copy/Filter) is TagLabelPopup's -->
              <TorPopover
                :open="openKey === `${row.name}:${v}`"
                kind="menu"
                :label="`Actions for ${v}`"
                placement="bottom-start"
                @update:open="(on: boolean) => (on ? (openKey = `${row.name}:${v}`) : openKey === `${row.name}:${v}` && closeValuePopup())"
              >
                <template #trigger="{ props: tp }">
                  <button
                    v-bind="tp"
                    type="button"
                    class="meta-kv-value"
                    :title="v"
                    :data-testid="`label-value-${row.name}:${v}`"
                  >
                    <span class="meta-kv-text">{{ v }}</span>
                  </button>
                </template>
                <TagLabelPopup
                  :text="v"
                  :token="valueToken(row.name, v)"
                  @filter="onValueFilter"
                  @close="closeValuePopup"
                />
              </TorPopover>
            </span>
          </span>
        </div>
      </div>
      <PreactIsland
        v-if="overflow > 0 && !hasBodySlot"
        class="meta-more"
        :comp="Button"
        :island-props="{ text: showAll ? 'Show less' : 'Show more', style: 'ghost', size: 's' }"
        :data-testid="'metadata-show-more'"
        @click="showAll = !showAll"
      />
    </div>
  </section>
</template>

<style scoped>
/* Awesome's .test-result-metadata: 12px top padding, hairline bottom */
.meta-sec {
  display: flex;
  flex-direction: column;
  gap: 6px;
  min-width: 0;
  padding-bottom: 12px;
  border-bottom: 1px solid var(--color-border-subtle);
}
.meta-head {
  display: flex;
  align-items: center;
  gap: 8px;
  border: 0;
  background: none;
  padding: 2px 4px;
  margin-left: -4px;
  border-radius: var(--tor-radius-control);
  font: inherit;
  text-align: left;
  cursor: pointer;
  width: 100%;
  max-width: 100%;
}
.meta-head:hover {
  background: var(--tor-chip-bg);
}
/* the disclosure chevron rides the RIGHT edge (user round 12). Oracle
 * exact (awesome MetadataButton styles.scss): VISIBLE when closed (the
 * collapsed state needs its "there's more" cue), opacity 0 when open
 * and revealed on hover — the affordance never fights the content */
.meta-chevron {
  margin-left: auto;
  flex: none;
  display: inline-flex;
  color: var(--color-text-muted);
  transition: opacity var(--tor-motion-fast) var(--tor-ease-out), transform var(--tor-motion-fast) var(--tor-ease-out);
}
.meta-chevron :deep(.preact-island) {
  display: inline-flex;
}
.meta-head:hover .meta-chevron,
.meta-head:focus-visible .meta-chevron {
  opacity: 1;
}
.meta-head[aria-expanded='true'] .meta-chevron {
  opacity: 0;
}
.meta-chevron :deep(svg) {
  transition: transform var(--tor-motion-fast) var(--tor-ease-out);
}
.meta-head[aria-expanded='false'] .meta-chevron :deep(svg) {
  transform: rotate(-90deg);
}
.meta-kv-copy.copied {
  opacity: 1;
  color: var(--color-status-passed-chart-fill);
}
.meta-title {
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-primary);
  white-space: nowrap;
}
/* Awesome's .report-metadata-list: 2 columns, 5% gutter. NOTE: row-gap
 * takes ONE length — the previous `6px 10px` was a parse error that
 * collapsed the rows to 0 (the user's "label padding" complaint, opus
 * round 5 C1) */
.meta-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  column-gap: 5%;
  row-gap: 0; /* measured: their items carry 32px rows via key padding */
  min-width: 0;
}
/* measured from the vendored pane (per-section sweep S4): key column
 * 30% / value 60% with a 10% gutter; the KEY carries the row height
 * (padding 8px 0 → 32px rows). BLOCK-level grid (not inline) so the
 * 30% resolves against the full cell — value columns line up ACROSS
 * rows (the vision-critic pair caught per-row inline sizing drifting) */
.meta-kv {
  display: grid;
  grid-template-columns: minmax(0, 30%) minmax(0, 1fr);
  column-gap: 10%;
  min-width: 0;
  align-items: start;
}
.meta-kv-name {
  color: var(--color-text-secondary);
  font-size: var(--tor-text-sm);
  /* 1.25, not the body 1.45: the oracle's rows are 32px (8px 0 key
   * padding + a 13px line) — the body line-height alone pushed ours
   * to a ~36px pitch (the meta-tab pair's density finding) */
  line-height: 1.25;
  padding: 8px 0;
  overflow-wrap: anywhere;
}
.meta-kv-values {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  min-width: 0;
  max-width: 100%;
  align-items: baseline;
  padding: 5px 0 0;
  overflow: hidden;
}
/* values render as quiet pills (Awesome 3.16's metadata look — opus
 * round 3, fix 1: bold plain text was the clearest not-Awesome tell);
 * padding follows Awesome's chip rhythm (user-checked). ITEM 11: the
 * pill is a BUTTON now — it opens the action popup (Copy inside it,
 * the old hover copy button is gone) */
.meta-kv-anchor {
  position: relative;
  display: inline-flex;
  min-width: 0;
  max-width: 100%;
}
/* the button is the tap target, its inner span wears the pill: under a
 * coarse pointer the button grows to 44px and the pill keeps its size */
.meta-kv-value {
  display: inline-flex;
  align-items: center;
  font: inherit;
  font-size: var(--tor-text-sm);
  font-weight: 400;
  color: var(--color-text-primary);
  padding: 0;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  cursor: pointer;
  max-width: 240px;
  min-width: 0;
}
/* user round 17: long values get … not two lines; full value via the
 * parent's title attr. The ELLIPSIS lives on the inner text span —
 * text-overflow only applies to an element's OWN inline content, so
 * the button-level rule clipped the span flush with no … (the
 * meta-tab pair's clipped-URL finding; the title always carried the
 * full value, the visual signal was the lie) */
.meta-kv-text {
  min-width: 0;
  padding: 1px 8px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.meta-kv-value:hover .meta-kv-text {
  border-color: var(--color-border-strong);
}
/* the whole value, on as many lines as it takes */
.meta-sec.wrap .meta-kv-value {
  max-width: 100%;
  white-space: normal;
  text-align: left;
}
.meta-sec.wrap .meta-kv-text {
  white-space: normal;
  overflow-wrap: anywhere;
}
.meta-more {
  align-self: flex-start;
  margin-top: 4px;
}
.meta-more :deep(.preact-island) {
  display: inline-flex;
}
/* the 44px floor under a coarse pointer (STYLEGUIDE "A11y floors"): the
 * header is a stacked row that is a control, so its box takes it; a value's
 * transparent button takes it round the pill, and the name keeps to the
 * value's first line */
@media (pointer: coarse) {
  .meta-head {
    min-height: 44px;
  }
  .meta-kv {
    align-items: baseline;
  }
  .meta-kv-value {
    min-width: 44px;
    min-height: 44px;
  }
}
/* the tier line (Block 0 R1, lib/viewport.ts) — was 560px */
@media (max-width: 640px) {
  .meta-grid {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>

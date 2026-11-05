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
import { computed, nextTick, onBeforeUnmount, ref } from 'vue'
import { PreactIsland } from '@/lib/preactIsland'
import { allureIcons, Button, Counter, SvgIcon } from '@allurereport/web-components/core'
import TagLabelPopup from './TagLabelPopup.vue'

const props = withDefaults(
  defineProps<{
    title: string
    rows: { name: string; values: string[] }[]
    /** collapsed-row limit (Awesome: 8) */
    limit?: number
    /** start expanded */
    open?: boolean
    /** offer the Filter action on value chips (add-report-refinements
     *  item 11): the Labels section passes the token `name:value` up to
     *  the report's search bar; Parameters never filter (not in the
     *  report's label-token vocabulary) */
    filterEnabled?: boolean
  }>(),
  { limit: 8, open: true, filterEnabled: false },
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
 *  keyed by the value's identity; the anchor element gets focus back
 *  on close (Esc/outside) so keyboard users never lose their place. */
const openKey = ref('')
let openAnchor: HTMLElement | null = null
function toggleValuePopup(key: string, el: EventTarget | null) {
  if (openKey.value === key) {
    closeValuePopup()
    return
  }
  openKey.value = key
  openAnchor = (el as HTMLElement | null) ?? null
}
function closeValuePopup() {
  const anchor = openAnchor
  openKey.value = ''
  openAnchor = null
  void nextTick(() => anchor?.focus())
}
function valueToken(name: string, v: string): string | undefined {
  return props.filterEnabled ? `${name}:${v}` : undefined
}
function onValueFilter(token: string) {
  emit('filter', token)
  closeValuePopup()
}
onBeforeUnmount(() => {
  openAnchor = null
})

const visibleRows = computed(() =>
  showAll.value ? props.rows : props.rows.slice(0, props.limit),
)
const overflow = computed(() => props.rows.length - props.limit)
</script>

<template>
  <section
    class="meta-sec"
    :data-testid="`metadata-${title.toLowerCase().replace(/\s+/g, '-')}`"
  >
    <button
      type="button"
      class="meta-head"
      :aria-expanded="opened"
      :data-testid="`metadata-toggle-${title.toLowerCase().replace(/\s+/g, '-')}`"
      @click="opened = !opened"
    >
      <span class="meta-title">{{ title }}</span>
      <PreactIsland
        :comp="Counter"
        :island-props="{ count: rows.length, size: 's' }"
      />
      <span
        class="meta-chevron"
        aria-hidden="true"
      >
        <PreactIsland
          :comp="SvgIcon"
          :island-props="{ id: allureIcons.lineArrowsChevronDown, size: 's' }"
        />
      </span>
    </button>
    <div
      v-if="opened"
      class="meta-body"
    >
      <div class="meta-grid">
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
              <button
                type="button"
                class="meta-kv-value"
                :title="v"
                :data-testid="`label-value-${row.name}:${v}`"
                :aria-expanded="openKey === `${row.name}:${v}`"
                @click="toggleValuePopup(`${row.name}:${v}`, $event.currentTarget)"
              >
                <span class="meta-kv-text">{{ v }}</span>
              </button>
              <TagLabelPopup
                v-if="openKey === `${row.name}:${v}`"
                :text="v"
                :token="valueToken(row.name, v)"
                :anchor="openAnchor"
                @filter="onValueFilter"
                @close="closeValuePopup"
              />
            </span>
          </span>
        </div>
      </div>
      <PreactIsland
        v-if="overflow > 0"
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
.meta-head:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: -2px;
}
/* the disclosure chevron rides the RIGHT edge and appears on hover
 * (user round 12 — Awesome's MetadataButton behavior) */
.meta-chevron {
  margin-left: auto;
  flex: none;
  display: inline-flex;
  color: var(--color-text-muted);
  opacity: 0;
  transition: opacity var(--tor-motion-fast) var(--tor-ease-out), transform var(--tor-motion-fast) var(--tor-ease-out);
}
.meta-chevron :deep(.preact-island) {
  display: inline-flex;
}
.meta-head:hover .meta-chevron,
.meta-head:focus-visible .meta-chevron {
  opacity: 1;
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
 * (padding 8px 0 → 32px rows) */
.meta-kv {
  display: inline-grid;
  grid-template-columns: minmax(0, 30%) minmax(0, 1fr);
  column-gap: 10%;
  min-width: 0;
  align-items: start;
}
.meta-kv-name {
  color: var(--color-text-secondary);
  font-size: var(--tor-text-sm);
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
.meta-kv-value {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font: inherit;
  font-size: var(--tor-text-sm);
  font-weight: 400;
  color: var(--color-text-primary);
  padding: 1px 8px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  background: var(--tor-chip-bg);
  cursor: pointer;
  /* user round 17: long values get … not two lines; full text via the
   * parent's title attr (the chip text node truncates) */
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 240px;
  min-width: 0;
}
.meta-kv-value:hover {
  border-color: var(--color-border-strong);
}
.meta-kv-value:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.meta-more {
  align-self: flex-start;
  margin-top: 4px;
}
.meta-more :deep(.preact-island) {
  display: inline-flex;
}
@media (max-width: 560px) {
  .meta-grid {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>

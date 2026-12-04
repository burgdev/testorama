<script setup lang="ts">
/**
 * TorSection (add-ui-page-anatomy, task 1.1; design 2): the Detail's
 * section blocks and the Settings family's sub-sections inside a topic.
 * ONE heading case: an h3 at --tor-text-sm / 600, sentence case, never
 * uppercased in the source (D7 retires the uppercase eyebrow cards;
 * L32 reads the reach for `text-transform: uppercase`). The section is
 * named for assistive tech by its heading (aria-labelledby).
 *
 * THE COUNT after the label: a muted .tor-nums badge in the tabs'
 * grammar (a 1px chip border, no fill), a bare figure or "n noun"
 * through the one pluralize helper; 0, in either form, renders
 * nothing (D14: the stray "0" of "Last run, 0 with this defect"
 * retires here).
 *
 * `card`: a card frame (the house frame: 1px border-subtle, the card
 * radius, the primary surface, a 16px inset) only where the section is
 * a unit. `aside`: the action at the heading's right; the head wraps
 * (the row-gap rule TorPageHeader uses for its actions), so a long
 * heading never loses to its own badge and button: the aside drops
 * under the heading, right-aligned. The rule between sections
 * (border-subtle) is the primitive's: a plain section after a plain
 * section wears it, centred (--tor-space-4 above it and under it); a
 * card's frame is its own. THE HEAD'S 28px FLOOR IS THE ASIDE'S: a head
 * WITH an aside holds the control's height beside the heading; without
 * one the head is the heading's line alone, so a hint under a plain
 * heading sits a line under it, not a control's height (task 5, the opus
 * UI review of lane F's round 1, item 7).
 */
import { computed, useId } from 'vue'
import { pluralize, type CountSpec } from '@/lib/plural'

const props = withDefaults(
  defineProps<{
    /** sentence case */
    title: string
    /** a figure, or "n noun"; 0 renders nothing */
    count?: number | CountSpec
    /** a card frame only where the section is a unit */
    card?: boolean
  }>(),
  { count: undefined, card: false },
)

const uid = useId()
const headingId = `tor-section-${uid}`

const countText = computed<string | null>(() => {
  const c = props.count
  if (c === undefined || c === null) return null
  if (typeof c === 'number') return c === 0 ? null : c.toLocaleString()
  return c.n === 0 ? null : pluralize(c.n, c.noun)
})
</script>

<template>
  <section
    class="tor-section"
    :class="{ 'tor-section-card': card }"
    :aria-labelledby="headingId"
  >
    <div
      class="tor-section-head"
      :class="{ 'has-aside': $slots.aside }"
    >
      <h3
        :id="headingId"
        class="tor-section-title"
      >
        <span class="tor-section-label">{{ title }}</span>
        <span
          v-if="countText"
          class="tor-section-count tor-nums"
          data-testid="tor-section-count"
        >{{ countText }}</span>
      </h3>
      <div
        v-if="$slots.aside"
        class="tor-section-aside"
      >
        <slot name="aside" />
      </div>
    </div>
    <div class="tor-section-body">
      <slot />
    </div>
  </section>
</template>

<style scoped>
.tor-section {
  min-width: 0;
}
/* THE HEAD WRAPS: the title keeps its line (it ellipsizes only when the
 * line alone is too narrow) and the aside drops under it, right-aligned
 * (margin-left: auto holds on the wrapped line); the wrapped rows sit
 * a --tor-space-1 apart. The same wrap rule as TorPageHeader's actions. */
.tor-section-head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--tor-space-2);
  row-gap: var(--tor-space-1);
  margin-bottom: var(--tor-space-2);
}
/* THE 28px FLOOR IS THE ASIDE'S: with an aside the head holds the
 * control's height (a 28px ghost button) beside the heading; without
 * one it is the heading's line alone (task 5, the opus UI review of
 * lane F's round 1, item 7: the Preferences cards' hints sat about 16px
 * under their headings) */
.tor-section-head.has-aside {
  min-height: 28px;
}
/* THE ONE HEADING CASE: sm/600, sentence case in the source (no
 * text-transform here, ever) */
.tor-section-title {
  margin: 0;
  display: inline-flex;
  align-items: center;
  gap: var(--tor-space-1-5);
  min-width: 0;
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-primary);
}
.tor-section-label {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
/* the count badge: the tabs' grammar (muted, a 1px chip border, the
 * control radius), no fill */
.tor-section-count {
  flex: none;
  padding: 0 5px;
  border: 1px solid var(--tor-chip-border);
  border-radius: var(--tor-radius-control);
  font-size: var(--tor-text-min);
  font-weight: 500;
  line-height: 16px;
  color: var(--color-text-muted);
}
.tor-section-aside {
  margin-left: auto;
  display: inline-flex;
  align-items: center;
  flex: none;
}
.tor-section-body {
  min-width: 0;
}
/* THE GAP BETWEEN SECTIONS: --tor-space-4 above every section that
 * follows one, so the rule between two plain sections sits centred (the
 * same room above it and under it) and a card's frame never touches
 * its neighbour */
.tor-section + .tor-section {
  margin-top: var(--tor-space-4);
}
/* THE RULE BETWEEN SECTIONS: a plain section after a plain one */
.tor-section:not(.tor-section-card) + .tor-section:not(.tor-section-card) {
  padding-top: var(--tor-space-4);
  border-top: 1px solid var(--color-border-subtle);
}
/* THE CARD FRAME (the house frame: TestRunCard's .card without the
 * pointer): only where the section is a unit */
.tor-section-card {
  padding: var(--tor-space-4);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--tor-surface-card);
}
</style>

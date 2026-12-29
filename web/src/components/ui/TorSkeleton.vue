<script setup lang="ts">
/** THE PLACEHOLDER (no spinners in content), in the shape of what comes
 *  (openspec fix-loading-states, R3): `table` (the default: six columns
 *  under a head row; below 1024, where a List shows two-line rows, the
 *  rows form by CSS alone), `rows` (two-line list rows, flush in a
 *  pane), `detail` (a title, a line of facts, three sections), `lines`
 *  (text), `board` (a title and four cards) and `cards` (the card grid of
 *  the Projects overview from 1024 up: a frame a card, the entity card's
 *  three bars in it). How many rows, lines or cards stand is the host's
 *  constant, never read from the data to come. `titled: false` leaves the
 *  board's title out: a board that has answered draws its own head, and
 *  the four cards stand under it until the widgets land, at the widgets'
 *  own top (the block padding is the title's).
 *
 *  The blocks are hidden from assistive technology; beside them stands
 *  the word "Loading…" in a region that is busy and not live. The fill
 *  and the one motion are base.css's `.tor-shimmer`, which also stills
 *  it under reduced motion: no block here sets a fill of its own (R4). */
import type { TorSkeletonShape } from '@/components/ui/torSkeleton.types'

withDefaults(defineProps<{ shape?: TorSkeletonShape; rows?: number; titled?: boolean }>(), {
  shape: 'table',
  rows: 8,
  titled: true,
})

/** a table row's six column blocks; below 1024 the first three are the
 *  row's mark and its two lines, the rest leave */
const COLUMNS = ['w10', 'w25', 'w10', 'w12', 'w20', 'w12'] as const
/** the line lengths of the text shapes, repeated */
const LENGTHS = ['w25', 'w20', 'w12'] as const
</script>

<template>
  <div
    class="tor-skeleton"
    :data-shape="shape"
    aria-busy="true"
  >
    <span class="tor-sr">Loading…</span>
    <div
      class="skel"
      :class="[`skel-${shape}`, { untitled: shape === 'board' && !titled }]"
      aria-hidden="true"
    >
      <template v-if="shape === 'table' || shape === 'rows'">
        <div
          v-for="r in rows"
          :key="r"
          class="skel-row"
        >
          <div
            v-for="(w, c) in shape === 'table' ? COLUMNS : COLUMNS.slice(0, 3)"
            :key="c"
            class="skel-block tor-shimmer"
            :class="w"
          />
        </div>
        <!-- the head row is last here and first on screen (CSS order), so
             the first block in the document is one every width shows -->
        <div
          v-if="shape === 'table'"
          class="skel-row head"
        >
          <div
            v-for="c in 6"
            :key="c"
            class="skel-block w20 tor-shimmer"
          />
        </div>
      </template>
      <template v-else-if="shape === 'detail'">
        <div class="skel-block skel-title tor-shimmer" />
        <div class="skel-block w12 tor-shimmer" />
        <div
          v-for="s in 3"
          :key="s"
          class="skel-section"
        >
          <div class="skel-block skel-head tor-shimmer" />
          <div
            v-for="w in LENGTHS"
            :key="w"
            class="skel-block tor-shimmer"
            :class="w"
          />
        </div>
      </template>
      <template v-else-if="shape === 'lines'">
        <div
          v-for="r in rows"
          :key="r"
          class="skel-block tor-shimmer"
          :class="LENGTHS[(r - 1) % LENGTHS.length]"
        />
      </template>
      <template v-else-if="shape === 'cards'">
        <div
          v-for="r in rows"
          :key="r"
          class="skel-row"
        >
          <div class="skel-block skel-bar tor-shimmer" />
          <div class="skel-block skel-bar tor-shimmer" />
          <div class="skel-block skel-bar skel-bar-w tor-shimmer" />
        </div>
      </template>
      <template v-else-if="shape === 'board'">
        <div
          v-if="titled"
          class="skel-block skel-title tor-shimmer"
        />
        <div class="skel-board-cards">
          <div
            v-for="c in 4"
            :key="c"
            class="skel-card tor-shimmer"
          />
        </div>
      </template>
    </div>
  </div>
</template>

<style scoped>
.tor-skeleton {
  min-width: 0;
}
.skel {
  display: flex;
  flex-direction: column;
  min-width: 0;
}
.skel-block {
  height: 10px;
  border-radius: var(--tor-radius-control);
}
.w10 { width: 55%; }
.w12 { width: 70%; }
.w20 { width: 90%; }
.w25 { width: 100%; }

/* TABLE: a framed box, no inset above the head row, so the head stands
 * where the table's head will */
.skel-table {
  gap: var(--tor-space-1);
  padding-bottom: var(--tor-space-2);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-pane);
  background: var(--color-bg-primary);
}
.skel-table .skel-row {
  display: grid;
  grid-template-columns: repeat(6, 1fr);
  gap: var(--tor-space-3);
  align-items: center;
  height: var(--tor-row-height);
  padding: 0 var(--tor-space-3);
}
.skel-row.head {
  order: -1;
  opacity: 0.5;
}

/* ROWS: flush in a pane, at the list's own inset: a round mark, a long
 * line over a short one, at the two-line row's height */
.skel-rows {
  padding-top: var(--tor-space-1);
}
.skel-rows .skel-row {
  display: grid;
  grid-template-columns: 14px minmax(0, 1fr);
  grid-template-rows: auto auto;
  align-content: center;
  align-items: center;
  column-gap: var(--tor-space-2);
  row-gap: var(--tor-space-2);
  min-height: 44px;
  padding: 0 var(--tor-space-3);
}
.skel-rows .skel-row > :nth-child(1) {
  grid-row: 1 / span 2;
  width: 14px;
  height: 14px;
  border-radius: 50%;
}
.skel-rows .skel-row > :nth-child(2) {
  grid-column: 2;
  width: 70%;
}
.skel-rows .skel-row > :nth-child(3) {
  grid-column: 2;
  width: 40%;
}

/* CARDS: the columns and the gap of the grid that lands (the Projects
 * cards), each card a frame round the entity card's three bars */
.skel-cards {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: var(--tor-space-3);
}
.skel-cards .skel-row {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  padding: var(--tor-space-4);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
}
.skel-bar {
  height: 12px;
}
.skel-bar-w {
  width: 60%;
}

/* TEXT, DETAIL, BOARD */
.skel-detail,
.skel-lines,
.skel-board {
  gap: var(--tor-space-3);
  padding: var(--tor-space-2) 0;
}
.skel-board.untitled {
  padding-top: 0;
}
.skel-section {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  padding-top: var(--tor-space-3);
}
.skel-title {
  width: 40%;
  height: 18px;
}
.skel-head {
  width: 20%;
}
.skel-board-cards {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: var(--tor-space-4);
}
.skel-card {
  height: 140px;
  border-radius: var(--tor-radius-card);
}

/* BELOW 1024 (lib/viewport's line) a List shows two-line rows: the
 * table shape draws the rows form, its head row and its last three
 * columns gone */
@media (max-width: 1023px) {
  .skel-table {
    gap: 0;
    padding-bottom: 0;
  }
  .skel-table .skel-row {
    grid-template-columns: 14px minmax(0, 1fr);
    grid-template-rows: auto auto;
    align-content: center;
    column-gap: var(--tor-space-2);
    row-gap: var(--tor-space-2);
    height: auto;
    min-height: 44px;
  }
  .skel-table .skel-row.head,
  .skel-table .skel-row > :nth-child(n + 4) {
    display: none;
  }
  .skel-table .skel-row > :nth-child(1) {
    grid-row: 1 / span 2;
    width: 14px;
    height: 14px;
    border-radius: 50%;
  }
  .skel-table .skel-row > :nth-child(2) {
    grid-column: 2;
    width: 70%;
  }
  .skel-table .skel-row > :nth-child(3) {
    grid-column: 2;
    width: 40%;
  }
  .skel-board-cards {
    grid-template-columns: minmax(0, 1fr);
  }
}

/* a loading row under a coarse pointer keeps the list row's floor (45:
 * openspec fix-touch-floors R7) */
@media (pointer: coarse) {
  .skel-rows .skel-row {
    min-height: 45px;
  }
}
@media (pointer: coarse) and (max-width: 1023px) {
  .skel-table .skel-row {
    min-height: 45px;
  }
}
</style>

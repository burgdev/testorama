<script setup lang="ts">
/**
 * NavInfoItem (openspec add-ux-overhaul, lane G2+G3+G4): the version /
 * build stamp in the rail's tail group — the tail's last row, under
 * Storage and Settings.
 *
 * EXPANDED (G3, the user ruling): the stamp is INLINE TEXT — the (i)
 * info glyph + the short "sha · HH:MM UTC" in mono, muted, ellipsized
 * to one line. NOT a button: no tooltip round trip, nothing to
 * toggle; the full string is the stamp in About (Settings, Global scope, Server). (Owner round
 * 2026-11-09: "Do not use question mark icon, but (i) info" — the
 * concept is `info`, never `help`.)
 *
 * MINI (G4): an icon-only button whose popover opens to the RIGHT of
 * the icon — outside the 56px rail, over the content pane — so it can
 * never clip against the rail's edge or the viewport's right side
 * (the old in-rail tooltip's two failure modes).
 *
 * S6b: the ENGINE is TorPopover `hover-click` (§3.4's pin model — the
 * very model this component's fix round hand-rolled: a MOUSE hover
 * previews (300ms in / 150ms out), a click PINS, the next click, Esc
 * or a tap away closes; one gesture never both opens and closes).
 * Outside-close, Esc and the focus law ride the layer stack (L4/L15).
 */
import { computed, ref } from 'vue'
import { BUILD_SHA, BUILD_TS } from '@/generated/buildInfo'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorPopover from '@/components/ui/TorPopover.vue'

const props = defineProps<{
  /** the mini rail renders the button + popover form */
  mini?: boolean
}>()

/* widen the generated literals (string, not '' / 'dev'): the committed
 * buildInfo default is the falsy literal '' and the truthy branch would
 * narrow to never — the generator stamps arbitrary strings at build time */
const buildSha: string = BUILD_SHA
const buildTs: string = BUILD_TS

// the SHORT form drops " UTC" (fix-nav-selectors' impeccable round:
// the rail's 220px row clipped the stamp mid-token — the timezone
// rides the title's full form; HH:MM alone stays whole)
const short = computed(() => (buildTs ? `${buildSha} · ${buildTs.slice(11, 16)}` : buildSha))
const full = computed(() =>
  buildTs ? `${buildSha} built ${buildTs.replace('T', ' ').replace('Z', ' UTC')}` : 'dev build (no build stamp)',
)

const open = ref(false)
</script>

<template>
  <li
    class="nav-info"
    :class="{ mini: props.mini }"
  >
    <!-- expanded (G3): inline text, never a button. ON THE GRID
         (fix-nav-selectors): the (i) glyph sits in the slot column
         [16..40] like every rail glyph (the old right-anchored row put
         it at x≈192 — the one-grid violation), the stamp reads left
         from the label column, muted, ellipsized to one line -->
    <span
      v-if="!props.mini"
      class="nav-info-text tor-mono"
      data-testid="nav-info-text"
      :title="full"
    >
      <span class="nav-info-slot">
        <TorIcon
          name="info"
          :size="20"
        />
      </span>
      <span class="nav-info-stamp">{{ short }}</span>
    </span>
    <!-- mini (G4): icon button + right-anchored popover (S6b: the
         TorPopover hover-click engine — preview/pin/outside/Esc are
         the stack's) -->
    <TorPopover
      v-else
      v-model:open="open"
      trigger="hover-click"
      kind="dialog"
      label="Build info"
      placement="right-end"
    >
      <template #trigger="{ props: tp }">
        <button
          v-bind="tp"
          class="nav-info-btn tor-hit tor-hit-square"
          type="button"
          :aria-label="`Build info: ${short}`"
          data-testid="nav-info-btn"
        >
          <!-- (i) info, not the question mark (owner round 2026-11-09) — the
               18px glyph grid, centered on the rail's true centerline via the
               32px hit target -->
          <TorIcon
            name="info"
            :size="20"
          />
        </button>
      </template>
      <!-- WRAPS (fix round): long stamps wrap, breaking anywhere the sha
           demands. WIDTH LAW (owner round 2026-11-09): max-content sizing
           capped at 400px keeps the standard stamp on ONE line and still
           caps an oversized stamp instead of spilling -->
      <span
        class="nav-info-tip tor-mono"
        data-testid="nav-build-tip"
      >{{ full }}</span>
    </TorPopover>
  </li>
</template>

<style scoped>
.nav-info {
  /* the row container; the mini popover teleports to its own layer
     container (S6b) — no local anchor needed */
}
/* the inline stamp (G3): mono, muted, ellipsized to the one line. ON
 * THE GRID (fix-nav-selectors): the glyph rides a 24px slot inset 8px
 * (the slot column [16..40]), the stamp reads left from the label
 * column — the same anatomy as every nav row, so the rail's last row
 * anchors the grid at the bottom too */
.nav-info-text {
  display: flex;
  align-items: center;
  justify-content: flex-start;
  gap: 12px;
  width: 100%;
  padding: 8px 10px 8px 8px;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  white-space: nowrap;
}
.nav-info-slot {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: none;
  width: var(--tor-nav-slot);
  height: var(--tor-nav-slot);
}
.nav-info-stamp {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
}
/* the mini button: the tail's icon rows' shape and sizing — anchored
   on the centerline like every row (8px sidenav padding + this 4px
   margin put the 32px target's center at the slot column's 28).
   THE STATE-CONSTANT ROW (fix-nav-round3, owner: "Icons move up a bit
   in mini view"): the expanded stamp row is 40px (8+24+8 like every
   row); the bare 32px button made the mini tail 8px shorter, and the
   bottom-pinned tail rode that shift — Storage/Settings climbed 8px
   on every toggle. The 4px block margins grow the row back to the
   one row height in both states */
.nav-info-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  margin-block: 4px;
  margin-inline-start: 4px;
  padding: 0;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
  transition:
    background var(--tor-motion-fast) var(--tor-ease-out),
    color var(--tor-motion-fast) var(--tor-ease-out);
}
/* coarse: the row stands 44 like the rail's other rows, so the square
 * covers no neighbour */
@media (pointer: coarse) {
  .nav-info-btn {
    margin-block: 6px;
  }
}
.nav-info-btn:hover,
.nav-info-btn:focus-visible {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
/* the tip CONTENT (S6b: TorPopover owns the surface and the reveal):
   mono 2xs, wraps anywhere the sha demands, max-content sizing capped
   at 400px (the width law: the standard stamp stays on ONE line, an
   oversized stamp wraps instead of spilling) */
.nav-info-tip {
  display: block;
  width: max-content;
  max-width: min(400px, calc(100vw - 80px));
  font-size: var(--tor-text-2xs);
  line-height: 1.5;
  color: var(--color-text-secondary);
  white-space: normal;
  overflow-wrap: anywhere;
}

</style>

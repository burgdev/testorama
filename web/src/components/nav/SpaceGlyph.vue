<script setup lang="ts">
/**
 * SpaceGlyph (fix-nav-selectors, restyled fix-nav-polish): the space's
 * mark, ONE grammar — a 24px slot (the rail's --tor-nav-slot grid)
 * holding either the operator's UPLOADED ICON (svg/png, served from
 * the space's API shape) or the space's FIRST LETTER as a DESIGNED
 * MONOGRAM TILE (the owner's ruling: "The Letter needs its own
 * 'style'. It is not properly centered"). The same component renders
 * the selector trigger, every dropdown row, the bottom bar's More
 * sheet and the settings editor's preview — one mark, everywhere,
 * on the same box.
 *
 * The letter (fix-nav-polish): the shell's identity grammar — the
 * user-chip avatar's filled treatment on a control-radius square
 * (distinct from the avatar's circle, harmonious with the rail's
 * rounded controls): intent-primary fill, on-bg ink, 600 weight,
 * text-xs at a 24px tile (the avatar's exact size-to-box ratio),
 * optically centered (caps-only ink reads high when merely flex-
 * centered; the nudge is measured, see the spec's 1px contract).
 * A bare character sharing the label's ink read as a typo, not a
 * mark. The icon: an img with object-fit contain filling the slot
 * (a pictorial mark — it does not read the glyph grid), radius
 * control, currentColor-independent (the icon IS the brand of the
 * space). Broken load (404 after a clear, a stale object URL): the
 * img unmounts and the letter answers — the fallback is universal.
 */
import { computed, ref } from 'vue'

const props = withDefaults(
  defineProps<{
    /** the space's display label (the letter derives from it) */
    label: string
    /** the uploaded icon's URL (the space's API iconUrl) — empty = letter */
    iconUrl?: string
  }>(),
  { iconUrl: '' },
)

const broken = ref(false)

const letter = computed(() => {
  const chars = Array.from(props.label.trim())
  return chars.length ? (chars[0] ?? '?').toUpperCase() : '?'
})

function onImgError() {
  broken.value = true
}
</script>

<template>
  <span
    class="space-glyph"
    aria-hidden="true"
  >
    <img
      v-if="iconUrl && !broken"
      :src="iconUrl"
      alt=""
      loading="lazy"
      width="24"
      height="24"
      @error="onImgError"
    >
    <span
      v-else
      class="space-letter"
    >{{ letter }}</span>
  </span>
</template>

<style scoped>
.space-glyph {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex: none;
  width: var(--tor-nav-slot, 24px);
  height: var(--tor-nav-slot, 24px);
}
.space-glyph img {
  width: 100%;
  height: 100%;
  object-fit: contain;
  border-radius: var(--tor-radius-control);
  /* the letter box and the icon share the slot's footprint; a light
   * neutral floor keeps transparent svgs readable on the rail canvas */
  background: var(--color-control-bg);
}
/* THE MONOGRAM TILE (fix-nav-polish): the letter gets its OWN style —
 * the identity grammar (the user chip's avatar treatment on a square:
 * intent fill, on-bg ink, 600). It reads as a designed mark beside
 * icon glyphs instead of a bare character sharing the label's ink.
 * THE LARGER LETTER (fix-nav-round3, owner: "Larger letter"): the
 * 13px cap read pin-head size at the rail's mini scale — text-sm (14)
 * fills the 24px tile with presence (the avatar grammar's ~0.58
 * size-to-box ratio, still caps-only ink). ONE mark everywhere: the
 * bump rides the shared grammar (trigger, dropdown rows, the bottom
 * bar's More sheet, the settings preview), not a per-surface size.
 * OPTICAL CENTER: caps-only ink sits high in a flex-centered box
 * (the em box centers, the cap ink does not); the half-pixel nudge
 * puts the INK center on the tile's center (the spec's ≤1px
 * contract, measured against the rendered glyph bounds). */
.space-letter {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  height: 100%;
  border-radius: var(--tor-radius-control);
  background: var(--color-intent-primary-bg);
  color: var(--color-intent-primary-on-bg);
  font-size: var(--tor-text-sm);
  font-weight: 600;
  line-height: 1;
  letter-spacing: 0.01em;
  transform: translateY(0.5px);
}
</style>

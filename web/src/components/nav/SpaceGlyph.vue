<script setup lang="ts">
/**
 * SpaceGlyph (fix-nav-selectors): the space's mark, ONE grammar — a
 * 24px slot (the rail's --tor-nav-slot grid) holding either the
 * operator's UPLOADED ICON (svg/png, served from the space's API
 * shape) or the space's FIRST LETTER (the owner's ruling verbatim:
 * "Show the First Letter, E.g. [A] instead of the icon"). The same
 * component renders the selector trigger, every dropdown row, the
 * bottom bar's More sheet and the settings editor's preview — one
 * mark, everywhere, on the same box.
 *
 * The letter: uppercase, 600 weight, text-base — the avatar grammar
 * (the user chip's initials), never a stray font size. The icon: an
 * img with object-fit contain filling the slot (a pictorial mark, not
 * a stroke glyph — it does not read the 18px glyph grid), radius
 * control, currentColor-independent (the icon IS the brand of the
 * space). Broken load (404 after a clear, a stale object URL): the img
 * unmounts and the letter answers — the fallback is universal.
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
.space-letter {
  font-size: var(--tor-text-base);
  /* 500 (impeccable pass): 600 read as a foreign family beside the
   * rail's 1.5-stroke icons — 500 keeps the avatar grammar's presence
   * without shouting past the glyphs it substitutes for */
  font-weight: 500;
  line-height: 1;
  /* inherits the row's color grammar (secondary at rest, active on the
   * active pill) — a mark, not a chip, so no box of its own */
  color: inherit;
}
</style>

<script setup lang="ts">
/**
 * BuildBadge (openspec add-test-strategy, layer 4 → UX batch 2): the
 * UI's build provenance — a small info-icon button in the sidenav rail
 * footer carrying a PROPER tooltip (never a native title attr): hover
 * OR focus opens it, Escape dismisses, aria-describedby names it for
 * screen readers. The stamp travels with the dist (scripts/gen-web-
 * buildinfo.sh → web/src/generated/buildInfo.ts): an old stamp here
 * means an old embedded bundle. Compare against the server version in
 * Settings → About.
 */
import { computed, ref } from 'vue'
import { BUILD_SHA, BUILD_TS } from '@/generated/buildInfo'
import TorIcon from '@/components/TorIcon.vue'

/* widen the generated literals (string, not '' / 'dev'): the committed
 * buildInfo default is the falsy literal '' and the truthy branch would
 * narrow to never — the generator stamps arbitrary strings at build time */
const buildSha: string = BUILD_SHA
const buildTs: string = BUILD_TS

const short = computed(() => (buildTs ? `${buildSha} · ${buildTs.slice(11, 16)} UTC` : buildSha))
const full = computed(() =>
  buildTs ? `${buildSha} built ${buildTs.replace('T', ' ').replace('Z', ' UTC')}` : 'dev build (no build stamp)',
)

const open = ref(false)
const show = () => (open.value = true)
/** Escape dismisses (blur follows, keeping focus on the button) */
function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape') {
    open.value = false
    e.stopPropagation()
  }
}
</script>

<template>
  <span class="build-wrap">
    <button
      class="build-btn"
      type="button"
      aria-describedby="build-tip"
      :aria-label="`Build info: ${short}`"
      data-testid="build-badge"
      @mouseenter="show"
      @mouseleave="open = false"
      @focus="show"
      @blur="open = false"
      @keydown="onKeydown"
    >
      <TorIcon
        name="help"
        :size="16"
      />
    </button>
    <!-- ALWAYS rendered (v-show): aria-describedby must resolve whenever
         the assistive tech reads it; visually it fades in above the
         button — opacity/transform only, 0ms under reduced motion -->
    <span
      id="build-tip"
      class="build-tip tor-mono"
      role="tooltip"
      data-testid="build-tip"
      :class="{ shown: open }"
    >{{ full }}</span>
  </span>
</template>

<style scoped>
.build-wrap {
  position: relative;
  display: inline-flex;
}
.build-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  padding: 0;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
}
.build-btn:hover,
.build-btn:focus-visible {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.build-btn:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
.build-tip {
  position: absolute;
  bottom: calc(100% + 6px);
  left: 0;
  max-width: 260px;
  padding: 5px 9px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-popover);
  background: var(--color-bg-overlay);
  box-shadow: var(--tor-shadow-md);
  font-size: var(--tor-text-2xs);
  line-height: 1.5;
  color: var(--color-text-secondary);
  white-space: nowrap;
  opacity: 0;
  transform: translateY(2px);
  pointer-events: none;
  transition: opacity var(--tor-motion-fast) var(--tor-ease-out), transform var(--tor-motion-fast) var(--tor-ease-out);
}
.build-tip.shown {
  opacity: 1;
  transform: translateY(0);
}
@media (prefers-reduced-motion: reduce) {
  .build-tip {
    transition: none;
  }
}
</style>

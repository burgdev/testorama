<script setup lang="ts">
/**
 * THE "Exit zen" pill (add-design-system S-N, DESIGN.md §7.6): zen's
 * one explicit exit, rendered by App.vue inside the `.shell.is-zen`
 * root (never inside the embed branch — "the pill is not rendered").
 *
 * THE IDLE LAW (§7.6): top right (bottom right above the safe area on
 * compact); fades to 40% opacity after 2s idle, back to full on
 * pointer move or focus; ALWAYS in the tab order. The fade is an
 * opacity-only token transition (never `visibility` — the pill stays
 * focusable, keyboard-reachable, screen-reader visible).
 *
 * ROUTER-FREE (L5): the pill emits `exit`; App.vue wires that to
 * `useZen().exit()`. Zen's URL law lives in the composable.
 */
import { onBeforeUnmount, onMounted, ref } from 'vue'
import TorIcon from '@/components/ui/TorIcon.vue'

defineProps<{
  /** the accessible label (default "Exit zen") */
  label?: string
  /** the testid (default "tor-zen-exit"; the styleguide's preview
   *  copy passes its own so the shell's live pill stays unique) */
  testid?: string
}>()

const emit = defineEmits<{ (e: 'exit'): void }>()

const idle = ref(false)
let idleTimer: ReturnType<typeof setTimeout> | undefined
let listening = false

function armIdle(): void {
  clearTimeout(idleTimer)
  idle.value = false
  idleTimer = setTimeout(() => {
    idle.value = true
  }, 2000)
}

function onWake(): void {
  armIdle()
}

onMounted(() => {
  armIdle()
  listening = true
  window.addEventListener('pointermove', onWake, { passive: true })
  document.addEventListener('focusin', onWake)
})
onBeforeUnmount(() => {
  clearTimeout(idleTimer)
  if (listening) {
    window.removeEventListener('pointermove', onWake)
    document.removeEventListener('focusin', onWake)
  }
})
</script>

<template>
  <button
    type="button"
    class="tor-zen-pill tor-hit"
    :class="{ 'is-idle': idle }"
    :data-testid="testid ?? 'tor-zen-exit'"
    :aria-label="label ?? 'Exit zen'"
    @click="emit('exit')"
    @pointerenter="onWake"
    @focus="onWake"
  >
    <TorIcon
      name="chevron-left"
      :size="14"
    />
    <span>Exit zen</span>
  </button>
</template>

<style scoped>
/* the pill: overlay-surface chip, fixed top right; compact moves it
 * bottom right above the safe area (§7.6). Motion is opacity-only
 * through tokens (the idle fade); reduced motion keeps the fade (a
 * short opacity change is not vestibular motion — §6.4). */
.tor-zen-pill {
  position: fixed;
  top: var(--tor-space-3);
  right: var(--tor-space-3);
  z-index: 900;
  display: inline-flex;
  align-items: center;
  gap: 3px;
  min-height: 32px;
  padding: 0 var(--tor-space-2) 0 6px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-pill);
  background: var(--color-bg-overlay);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
  font-weight: 500;
  box-shadow: var(--tor-shadow-overlay);
  cursor: pointer;
  transition: opacity var(--tor-motion-base) var(--tor-ease-out);
}
.tor-zen-pill:hover {
  border-color: var(--color-accent-border);
}
/* ALWAYS in the tab order: opacity only, never visibility/display */
.tor-zen-pill.is-idle {
  opacity: 0.4;
}
@media (max-width: 640px) {
  .tor-zen-pill {
    top: auto;
    bottom: calc(var(--tor-space-3) + env(safe-area-inset-bottom));
  }
}
</style>

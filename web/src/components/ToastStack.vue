<script setup lang="ts">
/**
 * THE toast stack (add-design-system S2 containment edit, §7.3 M3c):
 * teleported to `#tor-toasts` — a DIRECT BODY CHILD `ui/layers.ts`'s
 * inert set never touches, so a "Copied"/"Saved"/error from inside an
 * open dialog still reaches the reader. The outlets are created by
 * `installLayers` (main.ts) before the app mounts; ToastStack also
 * ensures them itself so unit-test mounts without the binding work.
 *
 * THE TABINDEX RULE (§7.3): while a modal layer is open, every toast
 * action button carries `tabindex="-1"` — clickable, but OUT of the
 * Tab order, so the modal's containment holds (the reader's Tab
 * never escapes the dialog into a toast). Reads the live stack state
 * through `onLayersChange`; the coalescing and the zen queue stay
 * S-L's. The containment edit also moved the toast surface onto the
 * shared `--tor-shadow-overlay` token (one shadow ladder — recorded
 * for the landing; the opus-review fix round asked for the note).
 */
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { storeToRefs } from 'pinia'
import { useRoute } from 'vue-router'
import { useToastStore } from '@/stores/toast'
import { chromeOf } from '@/lib/chromeFlags'
import { ensureShellOutlets, hasModalLayer, onLayersChange } from '@/components/ui/layers'
import TorIcon from '@/components/ui/TorIcon.vue'

const store = useToastStore()
const { toasts } = storeToRefs(store)

// SETUP scope, not onMounted (the opus-review fix round): the Teleport
// resolves its `to` target during the FIRST render — onMounted ran
// after it, so a unit-test mount without the router binding failed
// against a missing #tor-toasts.
ensureShellOutlets()

const modalOpen = ref(hasModalLayer())
let unsubscribe: (() => void) | undefined

onMounted(() => {
  unsubscribe = onLayersChange(() => {
    modalOpen.value = hasModalLayer()
  })
})
onBeforeUnmount(() => unsubscribe?.())

/** §7.3: toast verbs leave the tab order while a modal layer owns focus */
const actionTabindex = computed(() => (modalOpen.value ? '-1' : undefined))

// ── THE ZEN QUEUE SYNC (S-L, §8.5 + §7.6) ────────────────────────────
// While zen is active live toasts QUEUE in the store and replay on
// exit — this component is the ROUTE-AWARE half: it reads zen through
// the chrome table (the same truth `useZen().active` computes, without
// that composable's first-entry seed watch — a second useZen() here
// would only add a no-op watcher) and pushes the flag into the store.
// `useRoute()` is undefined in a router-less unit mount (the S2
// containment test): zen reads as off there, which is the honest
// default for a mount with no chrome at all.
const route = useRoute()
watch(
  () => (route ? chromeOf(route).zen : false),
  (on) => store.setZen(on),
  { immediate: true },
)
</script>

<template>
  <Teleport to="#tor-toasts">
    <div
      class="toast-region"
      role="status"
      aria-live="polite"
    >
      <div
        v-for="t in toasts"
        :key="t.id"
        class="toast"
        :class="t.kind"
        data-testid="toast"
      >
        <TorIcon
          :name="t.kind === 'error' ? 'alert' : t.kind === 'success' ? 'check' : 'info'"
          :size="14"
        />
        <span class="toast-text">{{ t.text }}</span>
        <button
          v-if="t.action"
          class="toast-action tor-hit"
          type="button"
          :tabindex="actionTabindex"
          :data-testid="`toast-action-${t.action.label.toLowerCase()}`"
          @click="store.runAction(t.id)"
        >
          {{ t.action.label }}
        </button>
        <button
          class="toast-close tor-hit tor-hit-square"
          type="button"
          aria-label="Dismiss"
          :tabindex="actionTabindex"
          @click="store.dismiss(t.id)"
        >
          <TorIcon
            name="x"
            :size="12"
          />
        </button>
      </div>
    </div>
  </Teleport>
</template>

<style scoped>
/* the region floats above every layer (§7.3 M3c): layer containers
 * step z-index by 10 from 1000; toasts outrank them all by an order of
 * magnitude so a toast from inside a dialog paints above its backdrop */
.toast-region {
  position: fixed;
  bottom: var(--tor-space-6);
  right: var(--tor-space-6);
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  z-index: 100000;
  max-width: min(420px, calc(100vw - 48px));
}
.toast {
  display: flex;
  align-items: flex-start;
  gap: var(--tor-space-2);
  padding: 10px 12px;
  border-radius: var(--tor-radius-popover);
  background: var(--color-bg-overlay);
  border: 1px solid var(--color-border-default);
  box-shadow: var(--tor-shadow-overlay);
  font-size: var(--tor-text-sm);
  color: var(--color-text-primary);
  /* the shared reveal keyframe (§6.2/§6.5 — L12: one keyframe set in
   * base.css): toast rise 8px in, token-driven, off under reduced
   * motion through the token block */
  animation: tor-rise-in var(--tor-motion-base) var(--tor-ease-out);
}
.toast.error {
  border-color: var(--color-intent-danger-border);
}
.toast.error > :first-child {
  color: var(--color-intent-danger-text);
}
.toast.success > :first-child {
  color: var(--color-intent-success-text);
}
.toast-text {
  flex: 1;
  overflow-wrap: anywhere;
}
.toast-action {
  flex: none;
  align-self: center;
  height: 24px;
  padding: 0 10px;
  border: 1px solid var(--color-accent-border);
  border-radius: var(--tor-radius-control);
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
  font: inherit;
  font-size: var(--tor-text-2xs);
  font-weight: 600;
  cursor: pointer;
}
.toast-action:hover,
.toast-action:focus-visible {
  background: var(--color-intent-primary-bg);
  color: var(--color-intent-primary-on-bg);
}
.toast-close {
  border: 0;
  background: none;
  color: var(--color-icon-muted);
  cursor: pointer;
  padding: 2px;
  border-radius: var(--tor-radius-control);
}
.toast-close:hover {
  color: var(--color-text-primary);
}
/* the cross's 44px square reaches 14px past its 16px paint: the action
 * beside it gets the room (a band never takes a neighbour's tap) */
@media (pointer: coarse) {
  .toast-action + .toast-close {
    margin-left: var(--tor-space-2);
  }
}
</style>

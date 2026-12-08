<script setup lang="ts">
/**
 * DashboardsShell (add-dashboard-refactoring §2.1, slice B): the ONE
 * parent under the whole dashboards IA. The tab strip (DashboardTabs)
 * stays MOUNTED across board switches (no remount flash); the board
 * area swaps inside a nested <router-view> with a 120ms opacity
 * crossfade (--tor-motion-fast; opacity only, never layout properties,
 * and 0ms under prefers-reduced-motion through the tokens).
 *
 * The shell also owns the SESSION last-viewed mirror (§2.4): watching
 * the active board route writes sessionStorage
 * 'testorama.dash.<project>.last' so returning to the section within
 * the same session restores the tab (the '' landing child reads it).
 * There is NO cross-session mirror (user ruling 1, add-ux-overhaul):
 * a fresh session lands on the DEFAULT board; the watcher only cleans
 * up the localStorage key an older build left behind.
 *
 * S6b (§7.6): the board's fullscreen is ZEN — `?zen=1` (the legacy
 * `?nav=0` reads in place as the alias). The APP chrome hides through
 * `.shell.is-zen` (App.vue); §7.6's law keeps the tab strip visible
 * (the pre-zen look that hid it was the one recorded deviation — S6b
 * ends it), and the board view's slim header (BoardBareHeader) is the
 * surface's own compact bar while zen is on.
 */
import { computed, watch } from 'vue'
import { useRoute } from 'vue-router'
import DashboardTabs from '@/components/dashboards/DashboardTabs.vue'
import { chromeOf } from '@/lib/chromeFlags'
import { useDashboardsStore, lastViewedKey, lastDashboardKey } from '@/stores/dashboards'

const route = useRoute()
const store = useDashboardsStore()

const project = computed(() => (route.params.project as string) ?? '')

/** TV DROPS THE STRIP (improve-dashboards-2 R1.2, Q6 RULED "yes"):
 *  under `zen=1&tv=1` nobody switches boards on a wall, and the fixed
 *  bar covered the strip — the shell renders no DashboardTabs. `tv` is
 *  the board's own state (zen never carries it in or out); the view's
 *  44px runtime inset stays (the bar's). */
const tv = computed(() => {
  const chrome = chromeOf(route)
  return chrome.zen && route.query.tv === '1'
})

// the slice loads through the store (the ONE data home now; the
// scattered api() calls in the old views are gone)
watch(
  project,
  (p) => {
    if (p) void store.load(p)
  },
  { immediate: true },
)

// the session restore mirror: whichever board the route shows is the
// last-viewed one (view or edit mode both count). The cross-session
// localStorage mirror is REMOVED (user ruling 1, add-ux-overhaul: "Go
// to default view") — a fresh session lands on the default board; the
// watcher only REMOVES the legacy key an older build may have left.
watch(
  () => [route.name, route.params.dashboardId, project.value] as const,
  ([name, id, p]) => {
    if ((name === 'board' || name === 'board-edit') && p && typeof id === 'string' && id) {
      try {
        sessionStorage.setItem(lastViewedKey(p), id)
        localStorage.removeItem(lastDashboardKey(p))
      } catch {
        /* storage blocked: fresh landings only */
      }
    }
  },
  { immediate: true },
)

/** the tab strip stays MOUNTED and visible on every child (boards,
 *  edit, manage): one consistent section chrome, zero remount flashes */
</script>

<template>
  <section class="dash-shell">
    <!-- the tab strip stays MOUNTED and visible on every child (S6b:
         §7.6's "tab strips stay" — zen hides the APP chrome through
         .shell.is-zen, the surface's own strip survives it) — a TV
         wall excepted: no strip under zen=1&tv=1 (R1.2) -->
    <DashboardTabs
      v-if="!tv"
      :project="project"
    />
    <div class="board-area">
      <router-view v-slot="{ Component, route: r }">
        <Transition
          name="board-x"
          mode="out-in"
        >
          <component
            :is="Component"
            :key="r.path"
          />
        </Transition>
      </router-view>
    </div>
  </section>
</template>

<style scoped>
.dash-shell {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-4);
  min-width: 0;
}
.board-area {
  min-width: 0;
}
/* the 120ms opacity crossfade: opacity only (the motion law), 0ms under
 * prefers-reduced-motion through the token */
.board-x-enter-active,
.board-x-leave-active {
  transition: opacity var(--tor-motion-fast) var(--tor-ease-out);
}
.board-x-enter-from,
.board-x-leave-to {
  opacity: 0;
}
</style>

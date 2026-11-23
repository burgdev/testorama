<script setup lang="ts">
/**
 * BottomBar (fable Block 0 R2, owner decision D1 — CONFIRMED): at the
 * compact tier (≤640, lib/viewport.ts) the nav is a BOTTOM TAB BAR,
 * not the drawer fable recommended — the owner overrode: "Bottom
 * bar", thumb-friendly. ONE NAV LAW, THREE TRIGGERS (expanded rail /
 * mini rail / bottom bar): the same main sections, the same hrefs
 * (navTarget), the same active grammar (the tint pill + aria-current)
 * and the same badge grammar (the dot on the icon — the mini law; the
 * link's aria-label carries the full meaning).
 *
 * The rail's TAIL (Storage + Settings), the space selector and the
 * build info live in the "More" tab's bottom SHEET (an NDrawer — the
 * app's one modal system, §2.4 overlays): a tab bar shows five
 * sections, not seven. The sheet owns the drawer laws (§2.6): focus
 * trap on (NDrawer default), Escape closes, the opener gets focus
 * back, a navigation closes it. Safe-area insets pad the bar's bottom
 * (home-indicator territory) and the sheet's content.
 *
 * Keyboard: the tabs are real links (Tab walks them in order); the
 * More trigger carries aria-expanded + aria-haspopup="dialog" — the
 * gate's aria/Tab law for the shell's one expandable.
 */
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { NDrawer, NSelect } from 'naive-ui'
import { h } from 'vue'
import TorIcon from '@/components/TorIcon.vue'
import NavBadge from '@/components/nav/NavBadge.vue'
import NavInfoItem from '@/components/nav/NavInfoItem.vue'
import SpaceGlyph from '@/components/nav/SpaceGlyph.vue'
import type { NavBadge as NavBadgeModel } from '@/stores/navBadges'

/** one bar tab / one More-sheet row: everything the rail's nav-item
 *  grammar carries, pre-resolved by the shell (href, active, the
 *  aria-label with the badge's meaning — the tab never re-derives
 *  routing truth the shell already owns) */
export interface BottomTab {
  /** router route name (identity only — the href is pre-resolved) */
  name: string
  label: string
  icon: string
  /** the resolved href (App.vue navTarget: project + space segments) */
  href: string
  active: boolean
  /** the accessible name incl. the badge's meaning (navAriaLabel) */
  aria: string
  /** 0..2 badges (fix-defect-icon-system §2c: the defect tab carries
   *  BOTH lane dots — open top-right, suggestions bottom-right) */
  badges?: NavBadgeModel[]
}

const props = defineProps<{
  /** the main sections — the tab bar itself (the five-item rule rides
   *  the caller's tabs: four sections + More) */
  tabs: BottomTab[]
  /** the More sheet's rows — the compact overflow sections (Milestones)
   * + the rail's tail (Storage + Settings) */
  more: BottomTab[]
  /** the space selector's options; empty (or omitted) hides it — the
   *  same more-than-one-space law as the rail (add-spaces-first-class).
   *  iconUrl rides every option (fix-nav-selectors): the sheet's rows
   *  render the space's mark (icon or letter) */
  spaceOptions?: { value: string; label: string; iconUrl?: string }[]
  currentSpace?: string
}>()

const emit = defineEmits<{ (e: 'select-space', id: string): void }>()

const route = useRoute()
const moreOpen = ref(false)
const moreBtn = ref<HTMLButtonElement | null>(null)

/** the tail's active state IS the More tab's (R2 review nit, fable-
 *  decided): when Storage or Settings is the page, the tab bar's one
 *  highlighted tab is More — the same tint pill + aria-current grammar
 *  as a direct tab (the sheet's own row carries it too while open) */
const moreActive = computed(() => props.more.some((t) => t.active))

/** a navigation from the sheet closes it — the bar reflects the move;
 *  the sheet is NEVER URL state (no history entry, §2.2) */
watch(
  () => route.name,
  () => {
    moreOpen.value = false
  },
)

function onAfterLeave() {
  // the drawer law (§2.6): the opener gets focus back
  moreBtn.value?.focus()
}

function selectSpace(id: string | number | null) {
  if (id === null) return
  emit('select-space', String(id))
  moreOpen.value = false
}

/** the sheet's space rows render the space's MARK (the owner's [A]
 * ruling) — the same SpaceGlyph grammar as the rail's selector */
function renderSpaceLabel(option: { label?: string; iconUrl?: string }) {
  return h('span', { class: 'space-option' }, [
    h(SpaceGlyph, { label: option.label ?? '', iconUrl: option.iconUrl ?? '' }),
    h('span', { class: 'space-option-label' }, option.label ?? ''),
  ])
}
</script>

<template>
  <nav
    class="bottombar"
    aria-label="Primary"
    data-testid="bottom-bar"
  >
    <router-link
      v-for="t in tabs"
      :key="t.name"
      class="bar-tab tor-ring-inset"
      :to="t.href"
      :class="t.active ? 'active' : undefined"
      :aria-current="t.active ? 'page' : undefined"
      :aria-label="t.aria"
      :title="t.aria"
    >
      <span class="bar-icon">
        <TorIcon
          :name="t.icon"
          :size="20"
        />
        <NavBadge
          v-for="(b, i) in t.badges ?? []"
          :key="`${b.level}-${i}`"
          :badge="b"
          mini
        />
      </span>
      <span class="bar-label">{{ t.label }}</span>
    </router-link>
    <!-- the tail's door: Storage + Settings + the space selector + the
         build stamp, in a bottom sheet (the tab bar holds five) -->
    <button
      ref="moreBtn"
      class="bar-tab more tor-ring-inset"
      type="button"
      :class="moreActive ? 'active' : undefined"
      :aria-expanded="moreOpen"
      :aria-current="moreActive ? 'page' : undefined"
      aria-haspopup="dialog"
      :aria-label="moreOpen ? 'Close more navigation' : 'Open more navigation (Milestones, Storage, Settings, Preferences, spaces)'"
      data-testid="bottombar-more"
      @click="moreOpen = !moreOpen"
    >
      <span class="bar-icon">
        <TorIcon
          name="more"
          :size="20"
        />
      </span>
      <span class="bar-label">{{ moreOpen ? 'Close' : 'More' }}</span>
    </button>

    <!-- the More sheet: an NDrawer from the bottom (§2.4 overlays —
         Naive is the modal system; trap-focus, close-on-esc and
         scroll-lock are its defaults). aria-label names the dialog
         ($attrs land on its role="dialog" root) -->
    <NDrawer
      v-model:show="moreOpen"
      placement="bottom"
      height="auto"
      aria-label="More navigation"
      data-testid="bottombar-more-sheet"
      @after-leave="onAfterLeave"
    >
      <div class="more-sheet">
        <div class="more-head">
          <span class="more-title">More</span>
          <button
            class="more-close"
            type="button"
            aria-label="Close more navigation"
            data-testid="bottombar-more-close"
            @click="moreOpen = false"
          >
            <TorIcon
              name="x"
              :size="14"
            />
          </button>
        </div>
        <div
          v-if="spaceOptions && spaceOptions.length"
          class="more-space"
        >
          <span
            id="bottombar-space-label"
            class="tor-sr"
          >Space</span>
          <NSelect
            :value="currentSpace || null"
            :options="spaceOptions"
            :render-label="renderSpaceLabel"
            size="small"
            aria-labelledby="bottombar-space-label"
            data-testid="bottombar-space-switcher"
            @update:value="selectSpace"
          />
        </div>
        <ul class="more-list">
          <li
            v-for="t in more"
            :key="t.name"
          >
            <router-link
              class="more-item"
              :to="t.href"
              :class="t.active ? 'active' : undefined"
              :aria-current="t.active ? 'page' : undefined"
              :aria-label="t.aria"
              :title="t.aria"
              @click="moreOpen = false"
            >
              <span class="bar-icon">
                <TorIcon
                  :name="t.icon"
                  :size="18"
                />
              </span>
              <span class="more-label">{{ t.label }}</span>
              <NavBadge
                v-for="(b, i) in t.badges ?? []"
                :key="`${b.level}-${i}`"
                :badge="b"
              />
            </router-link>
          </li>
          <NavInfoItem />
        </ul>
        <!-- fix-mobile-report (the owner's ask 2): the identity/theme
             cluster's compact home — App.vue slots the SAME chips the
             wide topbar carries; the sheet row gives them the full
             width and thumb-height targets -->
        <div
          v-if="$slots['sheet-extra']"
          class="more-extra"
        >
          <slot name="sheet-extra" />
        </div>
      </div>
    </NDrawer>
  </nav>
</template>

<style scoped>
/* the bar: the rail's surface law (canvas step + border), full-width
 * tabs of ≥52px (thumb targets, §2.6 — the 40px floor with the label's
 * breathing room), icon over label like every tab bar */
.bottombar {
  display: flex;
  align-items: stretch;
  border-top: 1px solid var(--tor-rail-border);
  background: var(--color-bg-canvas);
  padding-left: env(safe-area-inset-left);
  padding-right: env(safe-area-inset-right);
  /* the home-indicator band: the bar's LAST pixel row is the inset,
   * never a tab (iOS law) */
  padding-bottom: env(safe-area-inset-bottom);
}
.bar-tab {
  flex: 1 1 0;
  min-width: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 3px;
  min-height: 52px;
  padding: 6px 2px 4px;
  border: 0;
  border-radius: 0;
  background: none;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-min);
  text-decoration: none;
  cursor: pointer;
  -webkit-tap-highlight-color: transparent;
  transition: background var(--tor-motion-fast) var(--tor-ease-out), color var(--tor-motion-fast) var(--tor-ease-out);
}
.bar-tab:hover {
  color: var(--color-text-primary);
}
/* the active grammar IS the rail's: the full-width tint pill (never a
 * side stripe), the active text/icon tokens, aria-current on the link */
.bar-tab.active {
  background: var(--color-nav-item-bg-active);
  color: var(--color-nav-item-text-active);
}
.bar-tab.active :deep(svg) {
  color: var(--color-nav-item-icon-active);
}
.bar-tab.active:hover {
  background: var(--color-nav-item-bg-active-hover);
}
/* the badge dot's lift-off ring follows the row it sits on (the rail's
 * fix-round law): on the active tab the canvas ring read as a halo */
.bar-tab.active :deep(.nav-badge-dot) {
  box-shadow: 0 0 0 2px var(--color-nav-item-bg-active);
}
.bar-tab.active:hover :deep(.nav-badge-dot) {
  box-shadow: 0 0 0 2px var(--color-nav-item-bg-active-hover);
}
.bar-icon {
  position: relative;
  display: inline-flex;
  align-items: center;
  justify-content: center;
}
.bar-label {
  min-width: 0;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* ── the More sheet ──────────────────────────────────────────────── */
.more-sheet {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  padding: var(--tor-space-4) var(--tor-space-4) calc(var(--tor-space-4) + env(safe-area-inset-bottom));
}
.more-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
.more-title {
  font-size: var(--tor-text-sm);
  font-weight: 600;
  color: var(--color-text-primary);
}
.more-close {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  padding: 0;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  cursor: pointer;
}
.more-close:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.more-space {
  padding: 0 2px;
}
/* the sheet's space rows: the mark + label, the rail selector's grammar
   — the base .space-option rules now live UNSCOPED in App.vue (the
   nav-round-3 fix for the never-applied scoped rule); only the label's
   truncation is sheet-specific here */
.more-space :deep(.space-option-label) {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.more-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
}
/* the sheet rows ARE the rail's tail rows: icon-first, reading from
 * the left, the chip beside the label, the same hover/active tokens */
.more-item {
  display: flex;
  align-items: center;
  justify-content: flex-start;
  gap: 10px;
  padding: 10px;
  border-radius: var(--tor-radius-control);
  color: var(--color-text-secondary);
  text-decoration: none;
  font-size: var(--tor-text-md);
  transition: background var(--tor-motion-fast) var(--tor-ease-out), color var(--tor-motion-fast) var(--tor-ease-out);
}
.more-item:hover {
  background: var(--color-accent-bg-subtle);
  color: var(--color-text-primary);
}
.more-item.active {
  background: var(--color-nav-item-bg-active);
  color: var(--color-nav-item-text-active);
}
.more-item.active :deep(svg) {
  color: var(--color-nav-item-icon-active);
}
.more-label {
  min-width: 0;
  flex: 1 1 auto;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  text-align: left;
}
/* the build stamp rides the sheet's tail (the rail tail's last row) */
.more-list :deep(.nav-info) {
  margin-top: var(--tor-space-1);
}
.more-list :deep(.nav-info-text) {
  justify-content: flex-start;
}
/* the identity/theme cluster's compact home: a top-border row above
 * the sheet's safe-area padding, the chips left-aligned (the cluster
 * keeps its own grammar — IdentityCluster) */
.more-extra {
  display: flex;
  align-items: center;
  justify-content: flex-start;
  min-height: 48px;
  padding: var(--tor-space-2) 2px 0;
  border-top: 1px solid var(--color-border-subtle);
  margin-top: var(--tor-space-1);
}
</style>

<style>
/* UNSCOPED on purpose: NDrawer portals its panel to body, outside this
 * component's scoped-attribute reach (the whoami-header precedent in
 * App.vue). The reduced-motion law (§2.6): no slide, opacity only. */
@media (prefers-reduced-motion: reduce) {
  .n-drawer-container .n-drawer,
  .n-drawer-container .n-drawer-mask {
    transition: none !important;
  }
}
</style>

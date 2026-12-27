<script setup lang="ts">
/**
 * IdentityCluster (fix-mobile-report, the owner's ask 2): the
 * identity chip + theme toggle, ONE implementation, TWO homes —
 * the topbar's right cluster on the wide/narrow tiers, and the
 * bottom bar's More sheet on the compact tier (the owner: "Remove
 * the 2nd top header row with theme toggle and user, probably move
 * it into more (bottom) or add a 3 dots menu").
 *
 * The host passes the auth state, the identity and the menu's items,
 * and owns every action. The sheet copy renders inside the More
 * sheet's rows; the topbar copy is display:none at compact (App.vue),
 * so exactly one cluster lives in the a11y tree per tier.
 *
 * THE SIGNED-IN TRIGGER IS THE NAME ALONE (fix-user-menu-name-only,
 * the owner: "Show only name."). Its menu says who is signed in (a
 * head that is no item), then the items; it runs on TorPopover
 * (`kind="menu"`), which owns open, outside press, Escape, Tab and
 * focus return. The arrow keys and the focus on an item live here.
 */
import { computed, nextTick, ref, watch } from 'vue'
import { NTooltip } from 'naive-ui'
import TorIcon from '@/components/ui/TorIcon.vue'
import TorPopover from '@/components/ui/TorPopover.vue'
import ThemeToggle from '@/components/ThemeToggle.vue'

const props = defineProps<{
  /** 'user' (the name + its menu) | 'principal' (keyed) | 'anonymous'
   *  | anything else renders the sign-in door (the topbar's ladder) */
  status: string
  displayName?: string
  /** the signed-in account's email; empty or absent: no line */
  email?: string
  /** the signed-in account's roles summary */
  roles?: string
  /** the keyed bearer's profile name (the tooltip) */
  keyName?: string
  /** the menu's items in order; `apart` stands one under a separator */
  menuItems: { key: string; label: string; apart?: boolean }[]
}>()

const emit = defineEmits<{
  (e: 'menu-select', key: string): void
  (e: 'open-settings'): void
  (e: 'sign-in'): void
}>()

const menuOpen = ref(false)

/** the panel's accessible name carries the identity: a menu's plain
 *  text is skipped by many screen readers */
const menuLabel = computed(() => ['Signed in as ' + (props.displayName ?? ''), props.email].filter(Boolean).join(', '))

/** the OPEN panel's content (a function ref, MilestoneRowMenu's form) */
const menuEl = ref<HTMLElement | null>(null)
function setMenuEl(el: unknown) {
  menuEl.value = el instanceof HTMLElement ? el : null
}
const itemEls = (): HTMLElement[] => Array.from(menuEl.value?.querySelectorAll<HTMLElement>('[role="menuitem"]') ?? [])

/** which end takes focus on open: Up on the trigger says the last */
let focusEnd: 'first' | 'last' = 'first'

/** after the flush, and after the engine's own focus on its panel */
function focusItem() {
  void nextTick(() => {
    const list = itemEls()
    list[focusEnd === 'first' ? 0 : list.length - 1]?.focus({ preventScroll: true })
    focusEnd = 'first'
  })
}
watch(menuOpen, (open) => {
  if (open) focusItem()
})

/** Down and Up on the trigger open through the slot's `pin`, never by
 *  setting `menuOpen`: there the engine's focus on its panel lands
 *  after this one and the arrows die */
function openFrom(end: 'first' | 'last', pin: () => void) {
  const held = menuOpen.value // already open: the watcher stays silent
  focusEnd = end
  pin()
  if (held) focusItem()
}

/** the menu keys: Up and Down walk the items, Home and End jump */
function onMenuKeydown(e: KeyboardEvent) {
  const list = itemEls()
  const at = list.indexOf(document.activeElement as HTMLElement)
  const move = (to: number) => {
    e.preventDefault()
    list[Math.max(0, Math.min(list.length - 1, to))]?.focus()
  }
  if (e.key === 'ArrowDown') move(at < 0 ? 0 : at + 1)
  else if (e.key === 'ArrowUp') move(at < 0 ? list.length - 1 : at - 1)
  else if (e.key === 'Home') move(0)
  else if (e.key === 'End') move(list.length - 1)
}

function pick(key: string) {
  menuOpen.value = false
  emit('menu-select', key)
}
</script>

<template>
  <div class="identity-cluster">
    <!-- the identity chip (M2): whoami-driven. Login session → the name
         + its menu (who, Preferences, Settings, Sign out); key/admin
         bearer → the keyed chip → Settings; auth=none → the neutral
         anonymous chip with NO login prompt; signed out where the
         plane is active → the sign-in door. -->
    <TorPopover
      v-if="status === 'user'"
      v-model:open="menuOpen"
      kind="menu"
      :label="menuLabel"
      placement="bottom-end"
      shift-into-view
    >
      <template #trigger="{ props: tp, pin }">
        <button
          v-bind="tp"
          class="user-chip session tor-hit"
          type="button"
          data-testid="identity-chip"
          :title="displayName"
          @keydown.down.prevent="openFrom('first', pin)"
          @keydown.up.prevent="openFrom('last', pin)"
        >
          <span class="chip-name">{{ displayName }}</span>
        </button>
      </template>
      <div
        :ref="setMenuEl"
        class="idmenu"
        @keydown="onMenuKeydown"
      >
        <div class="idmenu-head">
          <div class="idmenu-name">
            {{ displayName }}
          </div>
          <div
            v-if="email"
            class="idmenu-email"
          >
            {{ email }}
          </div>
          <div
            v-if="roles"
            class="idmenu-roles"
          >
            {{ roles }}
          </div>
        </div>
        <template
          v-for="item in menuItems"
          :key="item.key"
        >
          <div
            v-if="item.apart"
            class="idmenu-sep"
            role="separator"
          />
          <!-- tabindex -1: a tabbable item would keep Tab inside the panel -->
          <button
            type="button"
            class="idmenu-item"
            role="menuitem"
            tabindex="-1"
            @click="pick(item.key)"
          >
            {{ item.label }}
          </button>
        </template>
      </div>
    </TorPopover>
    <NTooltip
      v-else-if="status === 'principal'"
      placement="bottom"
    >
      <template #trigger>
        <button
          class="user-chip keyed tor-hit tor-hit-square"
          type="button"
          data-testid="user-chip"
          @click="emit('open-settings')"
        >
          <TorIcon
            name="user"
            :size="14"
          />
          <span class="tor-sr">API key identity: open settings</span>
        </button>
      </template>
      Bearer credential {{ keyName || 'API key' }} (Settings manages keys)
    </NTooltip>
    <NTooltip
      v-else-if="status === 'anonymous'"
      placement="bottom"
    >
      <template #trigger>
        <button
          class="user-chip anon tor-hit tor-hit-square"
          type="button"
          data-testid="user-chip"
          @click="emit('open-settings')"
        >
          <TorIcon
            name="user"
            :size="14"
          />
          <span class="tor-sr">anonymous: open settings</span>
        </button>
      </template>
      Auth is disabled on this server: every visitor is the anonymous admin
    </NTooltip>
    <button
      v-else
      class="user-chip signin tor-hit"
      type="button"
      data-testid="signin-chip"
      @click="emit('sign-in')"
    >
      <TorIcon
        name="user"
        :size="14"
      />
      <span>Sign in</span>
    </button>
    <ThemeToggle />
  </div>
</template>

<style scoped>
/* the cluster is layout-neutral: the HOST owns where the chips sit
 * (the topbar's right edge; the More sheet's full-width row). It may
 * shrink, so a long name is cut rather than pushing the row wider */
.identity-cluster {
  display: inline-flex;
  align-items: center;
  gap: var(--tor-space-2);
  min-width: 0;
  max-width: 100%;
}
.identity-cluster > .theme-toggle {
  flex: none;
}
/* two 44px squares side by side (the chip in its icon form and the
 * theme switch) need 16px between their paints (the More sheet's row;
 * the top bar's gap is App.vue's) */
@media (pointer: coarse) {
  .identity-cluster {
    gap: var(--tor-space-4);
  }
}
/* the identity chip, all four states: a quiet control; keyed reads teal
 * (the interaction accent), anonymous reads neutral, never a status hue */
.user-chip {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  min-width: 28px;
  height: 28px;
  padding: 0 8px;
  border-radius: var(--tor-radius-control);
  border: 1px solid var(--color-border-default);
  cursor: pointer;
  font-family: inherit;
  background: var(--color-bg-raised);
  color: var(--color-text-secondary);
}
.user-chip:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.user-chip.keyed {
  color: var(--color-intent-primary-text);
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
}
/* the login-session identity: the name, the one loud identity moment */
.user-chip.session {
  min-width: 0;
  padding: 0 10px;
  color: var(--color-text-primary);
}
/* one line, cut at the end: people know a name by its start */
.chip-name {
  min-width: 0;
  max-width: 160px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: var(--tor-text-sm);
}
/* compact: the trigger has its own row in the More sheet, so the name
 * takes what the theme toggle leaves */
@media (max-width: 640px) {
  .chip-name {
    max-width: none;
  }
}
.user-chip.signin {
  color: var(--color-intent-primary-text);
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
  font-size: var(--tor-text-sm);
}
/* the menu's content inside TorPopover's panel, the house menu grammar:
 * a column whose negative margin eats the panel's padding. The panel is
 * this box plus its own 1px border: 240px to min(320px, 90vw) */
.idmenu {
  box-sizing: border-box;
  min-width: calc(240px - 2px);
  max-width: calc(min(320px, 90vw) - 2px);
  margin: calc(var(--tor-space-3) * -1);
  padding: var(--tor-space-1);
  display: flex;
  flex-direction: column;
  gap: 1px;
}
/* who: a long name or email wraps, never cut here */
.idmenu-head {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: var(--tor-space-2) 10px;
  overflow-wrap: anywhere;
}
.idmenu-name {
  font-size: var(--tor-text-base);
  font-weight: 600;
  color: var(--color-text-primary);
}
.idmenu-email,
.idmenu-roles {
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
.idmenu-item {
  padding: 5px 10px;
  font: inherit;
  font-size: var(--tor-text-sm);
  text-align: left;
  color: var(--color-text-primary);
  background: none;
  border: 0;
  border-radius: var(--tor-radius-control);
  cursor: pointer;
}
.idmenu-item:hover {
  background: var(--color-control-bg-hover);
}
.idmenu-sep {
  height: 1px;
  margin: var(--tor-space-1) 0;
  background: var(--color-border-default);
}
</style>

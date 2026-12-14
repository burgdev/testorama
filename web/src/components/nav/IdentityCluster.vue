<script setup lang="ts">
/**
 * IdentityCluster (fix-mobile-report, the owner's ask 2): the
 * identity chip + theme toggle, ONE implementation, TWO homes —
 * the topbar's right cluster on the wide/narrow tiers, and the
 * bottom bar's More sheet on the compact tier (the owner: "Remove
 * the 2nd top header row with theme toggle and user, probably move
 * it into more (bottom) or add a 3 dots menu").
 *
 * Extracted VERBATIM from App.vue's topbar-right (the same
 * NDropdown/NTooltip grammar, the same initials, the same events —
 * the host passes auth state + the user menu and owns every action).
 * The sheet copy renders inside the More sheet's rows; the topbar
 * copy is display:none at compact (App.vue), so exactly one cluster
 * lives in the a11y tree per tier.
 */
import { NDropdown, NTooltip, type DropdownOption } from 'naive-ui'
import TorIcon from '@/components/ui/TorIcon.vue'
import ThemeToggle from '@/components/ThemeToggle.vue'

defineProps<{
  /** 'user' (session avatar + menu) | 'principal' (keyed) | 'anonymous'
   *  | anything else renders the sign-in door (the topbar's ladder) */
  status: string
  displayName?: string
  /** the keyed bearer's profile name (the tooltip) */
  keyName?: string
  menuOptions: DropdownOption[]
}>()

const emit = defineEmits<{
  (e: 'menu-select', key: string | number): void
  (e: 'open-settings'): void
  (e: 'sign-in'): void
}>()

function initials(name: string): string {
  const parts = name.trim().split(/\s+/).filter(Boolean)
  if (!parts.length) return '?'
  return (parts[0][0] + (parts[1]?.[0] ?? '')).toUpperCase()
}
</script>

<template>
  <div class="identity-cluster">
    <!-- the identity chip (M2): whoami-driven. Login session → avatar
         + menu (whoami header, Settings, Sign out); key/admin bearer
         → the keyed chip → Settings; auth=none → the neutral
         anonymous chip with NO login prompt; signed out where the
         plane is active → the sign-in door. -->
    <NDropdown
      v-if="status === 'user'"
      :options="menuOptions"
      trigger="click"
      @select="(key: string | number) => emit('menu-select', key)"
    >
      <button
        class="user-chip session"
        type="button"
        data-testid="identity-chip"
      >
        <span class="avatar tor-mono">{{ initials(displayName || '') }}</span>
        <span class="chip-name">{{ displayName }}</span>
        <TorIcon
          name="chevron-down"
          :size="12"
        />
      </button>
    </NDropdown>
    <NTooltip
      v-else-if="status === 'principal'"
      placement="bottom"
    >
      <template #trigger>
        <button
          class="user-chip keyed"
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
          class="user-chip anon"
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
      class="user-chip signin"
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
 * (the topbar's right edge; the More sheet's full-width row) */
.identity-cluster {
  display: inline-flex;
  align-items: center;
  gap: var(--tor-space-2);
}
</style>

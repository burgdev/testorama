<script setup lang="ts">
/**
 * PreferencesView (add-settings-redesign §3.1/§3.2): the personal home
 * at /preferences/:section? — no scope, no project in the URL, reachable
 * from the identity menu in every auth state.
 *
 * The rail (three groups): PREFERENCES (Appearance, Defaults,
 * Notifications), ACCOUNT (signed in only: Profile & password, Access
 * tokens, Sessions), THIS BROWSER (Connection & data). The topic pane
 * follows §3.2: content max 880px, sections with hairlines, instant
 * apply with the sync status line announced politely
 * (aria-live=polite). Compact widths (<768px) collapse the rail into a
 * horizontal section list (the master-detail ladder's first rung; the
 * full compact treatment is R3's).
 */
import { computed, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { usePrefsStore } from '@/stores/prefs'
import AppearanceSection from '@/components/preferences/AppearanceSection.vue'
import DefaultsSection from '@/components/preferences/DefaultsSection.vue'
import NotificationsSection from '@/components/preferences/NotificationsSection.vue'
import ProfilePasswordSection from '@/components/preferences/ProfilePasswordSection.vue'
import MyTokens from '@/components/preferences/MyTokens.vue'
import MySessions from '@/components/preferences/MySessions.vue'
import ConnectionDataSection from '@/components/preferences/ConnectionDataSection.vue'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const prefs = usePrefsStore()
prefs.ensureStarted()

interface SectionDef {
  key: string
  label: string
  desc: string
  /** account-group sections render only for login sessions */
  account?: boolean
}

const SECTIONS: SectionDef[] = [
  { key: 'appearance', label: 'Appearance', desc: 'Theme, density and motion — how Testorama looks to you.' },
  { key: 'defaults', label: 'Defaults', desc: 'Start page, list views, compare mode and per-project memories.' },
  { key: 'notifications', label: 'Notifications', desc: 'Your subscriptions: which events reach which channels.' },
  { key: 'profile', label: 'Profile & password', desc: 'Your account identity and credential.', account: true },
  { key: 'tokens', label: 'Access tokens', desc: 'Personal access tokens for scripts and agents.', account: true },
  { key: 'sessions', label: 'Sessions', desc: 'This account\u2019s signed-in devices.', account: true },
  { key: 'connection', label: 'Connection & data', desc: 'This browser\u2019s API key, sync status, resets, export/import.' },
]

const signedIn = computed(() => auth.status === 'user')
/** the auth probe must ANSWER before any fallback redirect: during
 *  loading/unknown the Account group is hidden, and a deep link to
 *  /preferences/tokens (or a legacy ?section= redirect) would bounce
 *  to /appearance before the probe lands — signed-in users lose
 *  their target */
const authSettled = computed(() => auth.status !== 'loading' && auth.status !== 'unknown')
/** the Account group hides entirely unless signed in; Connection &
 *  data belongs to THIS BROWSER alone (never duplicated under
 *  Preferences — the fix round's screenshot review) */
const visibleSections = computed(() => SECTIONS.filter((s) => !s.account || signedIn.value))
const groups = computed(() => [
  { title: 'Preferences', sections: visibleSections.value.filter((s) => !s.account && s.key !== 'connection') },
  ...(signedIn.value ? [{ title: 'Account', sections: visibleSections.value.filter((s) => s.account) }] : []),
  { title: 'This browser', sections: visibleSections.value.filter((s) => s.key === 'connection') },
])

const section = computed(() => String(route.params.section ?? 'appearance'))
const current = computed(
  () => visibleSections.value.find((s) => s.key === section.value) ?? visibleSections.value[0],
)

// an unknown or signed-out-account section lands on the first visible
// one — but NEVER while the auth probe is unsettled (see authSettled)
watch(
  current,
  (c) => {
    if (!authSettled.value) return
    if (c && c.key !== section.value) {
      void router.replace({ name: 'preferences', params: { section: c.key } })
    }
  },
  { immediate: true },
)

function isActive(key: string): boolean {
  return current.value?.key === key
}
</script>

<template>
  <div class="prefs-shell">
    <nav
      class="prefs-rail"
      aria-label="Preferences sections"
    >
      <p class="rail-title">
        Preferences
      </p>
      <div
        v-for="g in groups"
        :key="g.title"
        class="rail-group"
      >
        <p class="rail-eyebrow">
          {{ g.title }}
        </p>
        <router-link
          v-for="s in g.sections"
          :key="s.key"
          class="rail-item"
          :to="{ name: 'preferences', params: { section: s.key } }"
          :class="{ active: isActive(s.key) }"
          :aria-current="isActive(s.key) ? 'page' : undefined"
        >
          {{ s.label }}
        </router-link>
      </div>
    </nav>

    <section
      class="prefs-pane"
      aria-label="Preferences topic"
    >
      <header
        v-if="current"
        class="topic-header"
      >
        <h1>{{ current.label }}</h1>
        <p class="topic-desc">
          {{ current.desc }}
        </p>
      </header>
      <p
        class="sync-line"
        aria-live="polite"
        data-testid="prefs-sync-line"
      >
        {{ prefs.syncLine }}
      </p>

      <div class="topic-body">
        <AppearanceSection v-if="current?.key === 'appearance'" />
        <DefaultsSection v-else-if="current?.key === 'defaults'" />
        <NotificationsSection v-else-if="current?.key === 'notifications'" />
        <ProfilePasswordSection v-else-if="current?.key === 'profile'" />
        <MyTokens v-else-if="current?.key === 'tokens'" />
        <MySessions v-else-if="current?.key === 'sessions'" />
        <ConnectionDataSection v-else-if="current?.key === 'connection'" />
      </div>
    </section>
  </div>
</template>

<style scoped>
.prefs-shell {
  display: grid;
  grid-template-columns: 240px 1fr;
  height: 100%;
  overflow: hidden;
}
.prefs-rail {
  border-right: 1px solid var(--color-border-subtle);
  background: var(--color-bg-canvas);
  padding: var(--tor-space-5) var(--tor-space-3);
  overflow-y: auto;
}
.rail-title {
  font-size: var(--tor-text-md);
  font-weight: 600;
  color: var(--color-text-primary);
  margin: 0 0 var(--tor-space-4) var(--tor-space-3);
}
.rail-group + .rail-group {
  margin-top: var(--tor-space-5);
}
.rail-eyebrow {
  font-size: var(--tor-text-xs);
  font-weight: 600;
  letter-spacing: var(--tor-tracking-caps);
  text-transform: uppercase;
  color: var(--color-text-muted);
  margin: 0 0 var(--tor-space-1) var(--tor-space-3);
}
.rail-item {
  display: block;
  padding: var(--tor-space-2) var(--tor-space-3);
  border-radius: var(--tor-radius-control);
  color: var(--color-text-secondary);
  text-decoration: none;
  font-size: var(--tor-text-sm);
}
.rail-item:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.rail-item.active {
  background: var(--color-nav-item-bg-active);
  color: var(--color-nav-item-text-active);
  font-weight: 600;
}
.prefs-pane {
  overflow-y: auto;
  padding: var(--tor-space-6) var(--tor-space-8) var(--tor-space-10);
}
.topic-header h1 {
  font-size: var(--tor-text-xl);
  font-weight: 600;
  margin: 0;
}
.topic-desc {
  margin: var(--tor-space-2) 0 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
  max-width: 65ch;
}
.sync-line {
  margin: var(--tor-space-3) 0 var(--tor-space-5);
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
}
.topic-body {
  max-width: 880px;
}
/* compact: the rail becomes a horizontal scroller above the topic
 * (the house 640 tier — fix-report-overview: the ad-hoc 767 from the
 * train yields to the media law) */
@media (max-width: 640px) {
  .prefs-shell {
    grid-template-columns: 1fr;
    grid-template-rows: auto 1fr;
  }
  .prefs-rail {
    border-right: none;
    border-bottom: 1px solid var(--color-border-subtle);
    display: flex;
    gap: var(--tor-space-2);
    overflow-x: auto;
    padding: var(--tor-space-3);
  }
  .rail-title {
    display: none;
  }
  .rail-group {
    display: flex;
    gap: var(--tor-space-2);
    align-items: center;
  }
  .rail-group + .rail-group {
    margin-top: 0;
    padding-left: var(--tor-space-2);
    border-left: 1px solid var(--color-border-subtle);
  }
  .rail-eyebrow {
    display: none;
  }
  .rail-item {
    white-space: nowrap;
  }
  .prefs-pane {
    padding: var(--tor-space-4) var(--tor-space-4) var(--tor-space-8);
  }
}
</style>

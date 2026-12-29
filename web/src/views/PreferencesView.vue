<script setup lang="ts">
/**
 * PreferencesView (add-settings-redesign §3.1/§3.2): the personal home
 * at /preferences/:section? — no scope, no project in the URL, reachable
 * from the rail's tail and the More sheet in every auth state, and from
 * the identity menu when signed in (fix-micro-2026-12-04).
 *
 * The rail (three groups): PREFERENCES (Appearance, Defaults,
 * Notifications), ACCOUNT (signed in only: Profile & password, Access
 * tokens, Sessions), THIS BROWSER (Connection & data). The topic pane
 * follows §3.2: content max 880px, sections with hairlines, instant
 * apply with the sync status line announced politely
 * (aria-live=polite). Compact widths (640 and below) collapse the rail into a
 * horizontal section list (the master-detail ladder's first rung; the
 * full compact treatment is R3's).
 *
 * THE ANATOMY (add-ui-page-anatomy task 4.F, design 1): the PAGE name
 * on TorPageHeader above the rail and the pane (the h1; the rail's own
 * copy of it, `.rail-title`, is retired: a second "Preferences" was the
 * duplicate the anatomy removes); the TOPIC's heading a TorPaneHeader
 * level 2 in the pane (an h2 at the pane rule, above the row-group
 * headings the sections render as TorSection h3s). The rail's group
 * labels wear the licensed `.tor-eyebrow` (the hand copy of its form
 * retired). Every write here was already instant (the ruling's model).
 *
 * THE STRIP (openspec simplify-settings-sections, R9): at 640 and below the
 * rail is one line that scrolls sideways; an edge fades only while more
 * entries lie behind it (useScrollFades), the account entries that arrive
 * after the sign-in probe included, and the open section's entry stands
 * whole, clear of the fade (useStripReveal, the report's strip's own). Above
 * 640 the rail keeps its column. The entries stay links, the open one
 * aria-current, inside this named nav; never the tab role.
 */
import { computed, ref, watch, watchEffect } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { usePrefsStore } from '@/stores/prefs'
import { usePageNamesStore } from '@/stores/pageNames'
import { useScrollFades } from '@/composables/useScrollFades'
import { useStripReveal } from '@/composables/useStripReveal'
import AppearanceSection from '@/components/preferences/AppearanceSection.vue'
import DefaultsSection from '@/components/preferences/DefaultsSection.vue'
import NotificationsSection from '@/components/preferences/NotificationsSection.vue'
import ProfilePasswordSection from '@/components/preferences/ProfilePasswordSection.vue'
import MyTokens from '@/components/preferences/MyTokens.vue'
import MySessions from '@/components/preferences/MySessions.vue'
import ConnectionDataSection from '@/components/preferences/ConnectionDataSection.vue'
import TorPageHeader from '@/components/ui/TorPageHeader.vue'
import TorPaneHeader from '@/components/ui/TorPaneHeader.vue'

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
  { key: 'appearance', label: 'Appearance', desc: 'Theme, density and motion: how Testorama looks to you.' },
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
/** auth none (the anonymous everyone-admin): an account section is
 *  unreachable from the rail, but a deep link (/preferences/tokens)
 *  must not silently swap to Appearance — the named section renders
 *  with the sign-in note (full UI review item 45, the micro's item
 *  12). Any other auth mode keeps the redirect. */
const authNone = computed(() => auth.status === 'anonymous')
const current = computed(
  () => visibleSections.value.find((s) => s.key === section.value)
    ?? (authNone.value ? SECTIONS.find((s) => s.key === section.value) : undefined)
    ?? visibleSections.value[0],
)

// the tab's title names the open section (openspec add-page-titles R7)
const pageNames = usePageNamesStore()
watchEffect(() => {
  pageNames.set('preferences', current.value?.label)
})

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

// ── the strip (R9): the rail's fade and its reveal ─────────────────────

const railEl = ref<HTMLElement | null>(null)
const fade = useScrollFades(railEl)
/** the open entry, brought into view on arrival, after a pick (the
 *  section) and when the entries change (the account group, once the
 *  sign-in probe answers); the strip alone moves */
useStripReveal(
  railEl,
  () => railEl.value?.querySelector<HTMLElement>('.rail-item[aria-current="page"]') ?? null,
  [() => current.value?.key, () => groups.value.flatMap((g) => g.sections.map((s) => s.key)).join(' ')],
)
</script>

<template>
  <div class="prefs-page">
    <TorPageHeader title="Preferences" />
    <div class="prefs-shell">
      <nav
        ref="railEl"
        class="prefs-rail"
        aria-label="Preferences sections"
        :data-scroll="fade"
      >
        <div
          v-for="g in groups"
          :key="g.title"
          class="rail-group"
        >
          <p class="tor-eyebrow rail-eyebrow">
            {{ g.title }}
          </p>
          <router-link
            v-for="s in g.sections"
            :key="s.key"
            class="rail-item tor-ring-inset"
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
        <template v-if="current">
          <TorPaneHeader
            :level="2"
            inset="none"
            :title="current.label"
          />
          <p class="topic-desc">
            {{ current.desc }}
          </p>
          <p
            v-if="authNone && current.account"
            class="topic-note"
            data-testid="prefs-signin-note"
          >
            Sign in to use this section.
          </p>
        </template>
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
  </div>
</template>

<style scoped>
/* the page: the header above, the shell (rail + pane) filling the rest */
.prefs-page {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 0;
}
.prefs-shell {
  display: grid;
  grid-template-columns: 240px 1fr;
  flex: 1 1 auto;
  min-height: 0;
  overflow: hidden;
}
.prefs-rail {
  border-right: 1px solid var(--color-border-subtle);
  background: var(--color-bg-canvas);
  padding: var(--tor-space-3);
  overflow-y: auto;
}
.rail-group + .rail-group {
  margin-top: var(--tor-space-5);
}
/* the rail's group label: the licensed eyebrow (base.css owns the form) */
.rail-eyebrow {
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
/* the pane's top inset: the before's own (24px), so the topic heading
   keeps its rhythm against the rail's first group label (about 10px
   above it, as on the Settings page: there the topic sits above the
   nav's "GLOBAL"); the Settings page's topic sits lower only because
   its scope row stands between */
.prefs-pane {
  overflow-y: auto;
  padding: var(--tor-space-6) var(--tor-space-8) var(--tor-space-10);
}
/* THE TOPIC HEAD (TorPaneHeader level 2) carries `inset="none"`: the
   pane has its own inset, so the h2's first glyph, the description and
   the sections below share one x. The primitive's own prop since the
   anatomy's closeout (task 5); until then this file zeroed the title row
   through :deep */
.topic-desc {
  margin: var(--tor-space-1) 0 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
  max-width: 65ch;
}
/* the auth-none note on an account section (item 45): the desc's own
 * family, one line quieter */
.topic-note {
  margin: var(--tor-space-1) 0 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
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
 * train yields to the media law). THE STRIP (R9): its bar hidden, an edge
 * fading only while more entries lie behind it (useScrollFades keys
 * data-scroll; the mask's 24px is the reveal's FADE_PX). The rail's
 * horizontal padding leaves the scroller (openspec simplify-settings-
 * sections, lot 2): the entries' boxes sit at the strip's edges as
 * Settings' do, so the whole 24px of a fading edge is the entries' and
 * none of it the rail's; each entry's own padding keeps its label clear */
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
    scroll-padding-inline: var(--tor-space-6);
    scrollbar-width: none;
    padding: var(--tor-space-3) 0;
  }
  .prefs-rail::-webkit-scrollbar {
    display: none;
  }
  .prefs-rail[data-scroll='start'] {
    mask-image: linear-gradient(to left, transparent 0, #fff 24px);
  }
  .prefs-rail[data-scroll='end'] {
    mask-image: linear-gradient(to right, transparent 0, #fff 24px);
  }
  .prefs-rail[data-scroll='middle'] {
    mask-image:
      linear-gradient(to right, transparent 0, #fff 24px),
      linear-gradient(to left, transparent 0, #fff 24px);
    mask-composite: intersect;
    -webkit-mask-composite: source-in;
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
/* fix-touch-floors, lot 3 */
@media (pointer: coarse) {
  /* the sections are tabs: the box is the floor */
  .rail-item {
    display: flex;
    align-items: center;
    min-height: 44px;
  }
}
</style>

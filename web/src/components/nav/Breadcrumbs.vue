<script setup lang="ts">
/**
 * Breadcrumbs — the ONE crumb component (ux-overhaul lane A, major #7).
 * Every CONTEXT trail (a breadcrumb that says where you are inside the
 * app, beyond the shell's section trail) renders through this nav: the
 * report (Projects › project NAME › RunSwitcher) and the run-compare
 * page (Projects › project NAME › run › Compare). The shell's own
 * topbar trail stays in App.vue — it is a switcher surface (project +
 * board selects), not a plain segment trail.
 *
 * Vocabulary: quiet crumbs over their surface — link segments read
 * text-secondary and lift to the link color on hover, the leaf carries
 * aria-current, separators are muted and aria-hidden, and real
 * router-links keep middle-click/open-in-new-tab working. Interactive
 * tails (the report's run switcher) ride the #tail slot with an
 * automatic separator before them.
 */
import type { RouteLocationRaw } from 'vue-router'
import TorIcon from '@/components/TorIcon.vue'

/** one trail segment: a link when `to` is set, the aria-current leaf
 *  when it is not. Labels arrive PRE-RESOLVED — the project NAME, the
 *  run title — never a raw id (lib/nav.ts projectLabel). */
export interface CrumbSegment {
  label: string
  to?: RouteLocationRaw
  /** leading TorIcon name (the Projects root carries one) */
  icon?: string
  /** the link's title: tooltips carry the full id where labels cut */
  title?: string
  testid?: string
}

withDefaults(defineProps<{ segments: CrumbSegment[]; testid?: string }>(), { testid: undefined })
</script>

<template>
  <nav
    class="bc"
    aria-label="Breadcrumb"
    :data-testid="testid"
  >
    <template
      v-for="(s, i) in segments"
      :key="i"
    >
      <span
        v-if="i > 0"
        class="bc-sep"
        aria-hidden="true"
      >/</span>
      <router-link
        v-if="s.to"
        class="bc-crumb"
        :class="{ root: !!s.icon }"
        :to="s.to"
        :title="s.title"
        :data-testid="s.testid"
      >
        <TorIcon
          v-if="s.icon"
          :name="s.icon"
          :size="12"
        />
        <span class="bc-label">{{ s.label }}</span>
      </router-link>
      <span
        v-else
        class="bc-crumb bc-here"
        :data-testid="s.testid"
        aria-current="page"
      >{{ s.label }}</span>
    </template>
    <template v-if="segments.length && $slots.tail">
      <span
        class="bc-sep"
        aria-hidden="true"
      >/</span>
      <!-- the interactive tail: the report's run switcher earns the
           trail's last segment; it renders as a peer, never a link -->
      <slot name="tail" />
    </template>
  </nav>
</template>

<style scoped>
.bc {
  display: flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
  min-height: 28px;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
  overflow: hidden;
  white-space: nowrap;
}
.bc-crumb {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  min-width: 0;
  color: var(--color-text-secondary);
  text-decoration: none;
  border-radius: var(--tor-radius-control);
  padding: 1px 4px;
}
a.bc-crumb:hover {
  color: var(--color-link-text);
}
.bc-crumb:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
/* the icon-led root never shrinks: the trail clips at the far end */
.bc-crumb.root,
.bc-sep {
  flex: none;
}
.bc-label {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
}
.bc-here {
  color: var(--color-text-muted);
  cursor: default;
}
.bc-sep {
  color: var(--color-text-muted);
  opacity: 0.7;
}
</style>

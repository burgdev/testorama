<script setup lang="ts">
/**
 * THE card frame (add-design-system S3, DESIGN.md §3.5): every entity
 * card renders through this anatomy —
 *
 *   header   kind glyph + the short id (TorEntityId chip) + Copy id
 *   body     the per-kind slot content (or the states below)
 *   footer   "Open in <place>" (internal route or external href)
 *
 * The frame OWNS the three states (§3.5): the loading skeleton, the
 * failed state "`<Noun>` unavailable (pruned or hidden)" + the short id
 * + Copy id — and NO Open link, the target would 404 — and the width
 * (`--tor-card-w`, clamped to the viewport; the popover panel carries
 * it at the open site). The failed line also carries the wire pair's
 * STATE when the caller knows it (the defect card's `state` prop —
 * DefectTooltip's failed copy never dropped it; the opus-review fix
 * round restored the pairing). It never positions itself, never
 * handles Esc or focus: TorPopover (under TorEntityId's card mode)
 * owns all of that.
 *
 * The card CONTRACT (§3.5): a per-kind card (cards/DefectCard.vue …)
 * calls `useEntityFetch` itself, then hands `{ loading, error }` here
 * and its body through the default slot. Adding a kind means one card
 * file plus one registry line (registry.ts).
 *
 * THE DEFECT ALIASES (§3.7): kind=defect keeps DefectTooltip's
 * testids (`defect-tooltip` on the card, `defect-tooltip-open` on the
 * open link) so the journeys keep passing; slice 7 deletes them (the
 * scheme becomes `entity-card` / `entity-card-open` everywhere).
 */
import { computed } from 'vue'
import { RouterLink, type RouteLocationRaw } from 'vue-router'
import { safeHref } from '@/lib/safeUrl'
import { ENTITY } from '@/lib/entityId'
import type { EntityCardKind } from './useEntityFetch'
import TorEntityId from '@/components/ui/TorEntityId.vue'
import TorCopyButton from '@/components/ui/TorCopyButton.vue'
import TorMetaLine from '@/components/ui/TorMetaLine.vue'
import TorIcon from '@/components/TorIcon.vue'

/** one glyph per kind (TorEntityId's own map, mirrored here — TorIcon
 *  names, never inline SVGs) */
const KIND_GLYPH: Record<EntityCardKind, string> = {
  defect: 'bug',
  run: 'play',
  case: 'layers',
  suggestion: 'suggestion',
  link: 'link',
}

const props = withDefaults(
  defineProps<{
    kind: EntityCardKind
    /** the FULL wire id */
    id: string
    /** the fetch state (the card's useEntityFetch) */
    loading?: boolean
    error?: boolean
    /** the wire pair's state (TorEntityId's `state`) — rides the
     *  failed line so the pair's own facts survive a failed fetch
     *  (DefectTooltip's "DFC-… · <state>" contract, restored) */
    state?: string
    /** the footer's place word ("Defects", "Report", …); omit to hide the footer */
    openIn?: string
    /** the internal open target (a named route) */
    route?: RouteLocationRaw
    /** the external open target (the link card's URL) */
    href?: string
  }>(),
  { loading: false, error: false, openIn: undefined, route: undefined, href: undefined, state: undefined },
)

const spec = computed(() => ENTITY[props.kind])
const isDefect = computed(() => props.kind === 'defect')
/** the §3.7 defect aliases ride the frame (one place, S7 deletes) */
const rootTestid = computed(() => (isDefect.value ? 'defect-tooltip' : 'entity-card'))
const openTestid = computed(() => (isDefect.value ? 'defect-tooltip-open' : 'entity-card-open'))
/** the external target through the one safe-URL gate (a foreign
 *  scheme renders nothing — the law: never a clickable javascript:
 *  link); internal routes are router-resolved and need no gate */
const safeOpenHref = computed(() => (props.href ? safeHref(props.href) : undefined))
/** the footer renders when there is somewhere to go AND the entity
 *  loaded (a failed fetch has no working target — §3.5) */
const showOpen = computed(
  () => !props.error && !props.loading && !!(props.route || safeOpenHref.value),
)
/** the failed line: the §3.5 sentence, plus the wire pair's state
 *  when known (the separator rides TorMetaLine — never a typed "·") */
const failLine = computed(() => {
  const sentence = `${spec.value.noun} unavailable (pruned or hidden)`
  return props.state ? [sentence, props.state] : [sentence]
})
</script>

<template>
  <div
    class="tor-ec"
    :data-kind="kind"
    :data-testid="rootTestid"
  >
    <header class="tor-ec-head">
      <span
        class="tor-ec-glyph"
        aria-hidden="true"
      ><TorIcon
        :name="KIND_GLYPH[kind]"
        :size="14"
      /></span>
      <!-- the short id (TorEntityId chip, action none — the header's
           own Copy id button is the action) + the FULL id in title -->
      <TorEntityId
        :id="id"
        :kind="kind"
        variant="chip"
      />
      <TorCopyButton
        class="tor-ec-copy"
        icon-only
        label="Copy id"
        :aria-label="`Copy ${spec.noun.toLowerCase()} id`"
        :text="id"
      />
    </header>

    <!-- THE LOADING SKELETON (§3.5): the frame's own state -->
    <div
      v-if="loading"
      class="tor-ec-skel"
      aria-busy="true"
      data-testid="entity-card-loading"
    >
      <span class="tor-ec-bar tor-shimmer" />
      <span class="tor-ec-bar tor-shimmer" />
      <span class="tor-ec-bar tor-ec-bar-w tor-shimmer" />
      <span class="vh">Loading…</span>
    </div>

    <!-- THE FAILED STATE (§3.5): the noun + the reason + the wire
         pair's state (when known) + the short id (the header) + Copy
         id; NO Open link (the target would 404) -->
    <p
      v-else-if="error"
      class="tor-ec-fail"
      role="alert"
      data-testid="entity-card-error"
    >
      <TorIcon
        :name="KIND_GLYPH[kind]"
        :size="12"
        aria-hidden="true"
      />
      <TorMetaLine :items="failLine" />
    </p>

    <!-- the body: the per-kind card's slot content -->
    <div
      v-else
      class="tor-ec-body"
    >
      <slot />
    </div>

    <footer
      v-if="showOpen"
      class="tor-ec-foot"
    >
      <RouterLink
        v-if="route"
        class="tor-ec-open"
        :to="route"
        :data-testid="openTestid"
      ><TorIcon
        name="external"
        :size="12"
        aria-hidden="true"
      /> Open in {{ openIn }}</RouterLink>
      <a
        v-else-if="safeOpenHref"
        class="tor-ec-open"
        :href="safeOpenHref"
        target="_blank"
        rel="noopener noreferrer"
        :data-testid="openTestid"
      ><TorIcon
        name="external"
        :size="12"
        aria-hidden="true"
      /> Open in {{ openIn }}</a>
    </footer>
  </div>
</template>

<style scoped>
/* the frame never positions itself — the popover panel under
 * TorEntityId's card mode owns placement; the width LAW rides
 * --tor-card-w (tokens.css), clamped to the viewport so a card never
 * overflows however it is hosted */
.tor-ec {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  max-width: min(var(--tor-card-w), calc(100vw - 16px));
}
.tor-ec-head {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  color: var(--color-text-muted);
}
.tor-ec-glyph {
  display: inline-flex;
  flex: none;
}
.tor-ec-copy {
  margin-inline-start: auto;
}
/* the skeleton: the shared shimmer animation (base.css) — a local
 * keyframes block would break L12 */
.tor-ec-skel {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
}
.tor-ec-bar {
  height: 12px;
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-secondary);
}
.tor-ec-bar-w {
  width: 60%;
}
.tor-ec-fail {
  display: flex;
  align-items: center;
  gap: var(--tor-space-2);
  margin: 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-sm);
}
.tor-ec-body {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  min-width: 0;
}
.tor-ec-foot {
  display: flex;
  padding-top: var(--tor-space-2);
  border-top: 1px solid var(--color-border-subtle);
}
.tor-ec-open {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  color: var(--color-link-text);
  font-size: var(--tor-text-sm);
}
.tor-ec-open:hover,
.tor-ec-open:focus-visible {
  text-decoration: underline;
  text-underline-offset: 3px;
}
/* the screen-reader twin of the skeleton's visual-only state */
.vh {
  position: absolute;
  width: 1px;
  height: 1px;
  margin: -1px;
  overflow: hidden;
  clip-path: inset(50%);
  white-space: nowrap;
}
</style>

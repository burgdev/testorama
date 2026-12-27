<script setup lang="ts">
/**
 * TorResourceState (fix-one-shell, the audit's C2): the ONE missing-
 * resource / failed-load state. Every "this specific run/case/defect/
 * project is not here" surface renders through this component instead
 * of a per-surface variant - the TorEmptyState grammar (mono watermark,
 * title, hint, ONE teal action) with the page's h1, because this state
 * REPLACES the page content (the h1 law: exactly one h1 per page).
 *
 * Two modes, derived from the captured error (never from the caller's
 * guess - errorStatus is the truth):
 *
 *   404            "<Kind> not found" + honest hint + Back link.
 *                  NO Retry: retrying a 404 is pointless (audit C2).
 *   other errors   "<Kind> did not load" + the message/guidance copy
 *                  (errorText composition) + Retry AND the Back link.
 *
 * The router-level 404 (NotFoundView) passes an explicit title/hint -
 * there the missing resource is the address itself.
 *
 * One exception to the one teal action (openspec add-page-titles R11):
 * the unknown-address page may show two ways out, the projects and the
 * last project (`alsoLabel`/`alsoTo`); neither is a verb.
 */
import { computed } from 'vue'
import type { RouteLocationRaw } from 'vue-router'
import TorIcon from '@/components/ui/TorIcon.vue'
import { errorStatus, errorText } from '@/lib/errorText'

const props = withDefaults(
  defineProps<{
    /** the resource's name, vocabulary-law words: "Test run", "Test
     *  case", "Defect", "Project" - used to build the derived titles */
    kind?: string
    /** the captured error OBJECT (ApiError), when the state came from a
     *  fetch; drives the mode + the error copy */
    error?: unknown
    /** explicit title/hint (the router 404); overrides the derived ones */
    title?: string
    hint?: string
    /** the way back: label + target (the trail already sits in the
     *  shell's top bar; this is the in-content return affordance);
     *  OPTIONAL (fix-case-view): an embedded mount (the split view's
     *  right pane) has no way back — the list owns the navigation */
    backLabel?: string
    backTo?: RouteLocationRaw
    /** a second way out, in the back link's style: the unknown address
     *  alone passes it */
    alsoLabel?: string
    alsoTo?: RouteLocationRaw
  }>(),
  { kind: '', error: undefined, title: '', hint: '', backLabel: '', backTo: undefined, alsoLabel: '', alsoTo: undefined },
)

const emit = defineEmits<{ retry: [] }>()

/** the mode: derived from the captured error, never the caller's
 * guess — a 404 is not-found. A DECLARATIVE mount (no captured error:
 * the router 404, whose missing resource is the address itself)
 * renders the same not-found posture — there is nothing captured to
 * retry either way, so no Retry button */
const notFound = computed(() => props.error === undefined || errorStatus(props.error) === 404)
const copy = computed(() => (props.error !== undefined ? errorText(props.error) : null))
const heading = computed(
  () =>
    props.title ||
    (props.error === undefined
      ? ''
      : notFound.value
        ? `${props.kind} not found`
        : `${props.kind} did not load`),
)
/** the not-found hint names the honest causes; the error hint is the
 *  server's own message + guidance (what happened + what to do next) */
const text = computed(() => {
  if (props.hint) return props.hint
  if (props.error === undefined) return ''
  if (notFound.value)
    return `No ${props.kind.toLowerCase()} matches this address. It may be deleted or hidden, or the link is stale.`
  const c = copy.value
  return c?.guidance ? `${c.message} ${c.guidance}` : (c?.message ?? '')
})
</script>

<template>
  <div
    class="rstate"
    role="alert"
    :data-not-found="notFound || undefined"
  >
    <img
      class="watermark"
      src="/logo_mono.svg"
      alt=""
      aria-hidden="true"
    >
    <div class="rstate-body">
      <h1 class="rstate-title">
        {{ heading }}
      </h1>
      <p
        v-if="text"
        class="rstate-hint"
      >
        {{ text }}
      </p>
      <div class="rstate-actions">
        <router-link
          v-if="backLabel && backTo"
          class="back tor-hit"
          :to="backTo"
        >{{ backLabel }}</router-link>
        <router-link
          v-if="alsoLabel && alsoTo"
          class="back tor-hit"
          :to="alsoTo"
        >{{ alsoLabel }}</router-link>
        <button
          v-if="!notFound"
          type="button"
          class="retry tor-hit"
          data-testid="rstate-retry"
          @click="emit('retry')"
        >
          <TorIcon
            name="refresh"
            :size="14"
          /> Retry
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
/* the TorEmptyState grammar: centered muted copy over the mono mark, the
 * back link as the ONE teal action; the Retry rides beside it only in
 * the error mode (a 404 has nothing to retry) */
.rstate {
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: var(--tor-space-2);
  padding: var(--tor-space-8) var(--tor-space-6);
  text-align: center;
  color: var(--color-text-secondary);
  overflow: hidden;
}
.watermark {
  width: 88px;
  height: 88px;
  opacity: 0.08;
  flex: none;
  user-select: none;
}
/* W5-2/W7-2 (fix-mobile-report-regressions): the mono mark is a BLACK svg
 * at 8% — on the dark surface that is black on near-black, the glyph
 * vanished. Dark inverts it to the light ink (same 8% quiet). */
:root[data-theme='dark'] .watermark {
  filter: invert(1);
}
.rstate-body {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: var(--tor-space-2);
}
.rstate-title {
  margin: 0;
  font-size: var(--tor-text-lg);
  font-weight: 600;
  color: var(--color-text-primary);
}
.rstate-hint {
  margin: 0;
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
  max-width: 52ch;
}
.rstate-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: center;
  gap: var(--tor-space-3);
  margin-top: var(--tor-space-1);
}
/* wrapped links part by 24px on a coarse pointer, so a later link's
 * 44px band never eats the one above it */
@media (pointer: coarse) {
  .rstate-actions {
    row-gap: var(--tor-space-6);
  }
}
.back {
  min-width: 0;
  overflow-wrap: anywhere;
  color: var(--color-link-text);
  font-size: var(--tor-text-sm);
  text-decoration: none;
}
.back:hover,
.back:focus-visible {
  text-decoration: underline;
}
.retry {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 5px 12px;
  border-radius: var(--tor-radius-control);
  border: 1px solid var(--color-border-default);
  background: var(--color-control-bg);
  color: var(--color-text-primary);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.retry:hover {
  background: var(--color-control-bg-hover);
}
</style>

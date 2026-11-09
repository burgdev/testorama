<script setup lang="ts">
/**
 * DefectStatusGlyph (OWNER RULING 2 / U1): the row's status mark in the
 * unified registry — icon + color + label, NEVER color alone (the run
 * view's TreeItemIcon grammar: a colored mark whose meaning also rides
 * its shape and its word). One vocabulary for all seven statuses the
 * merged list can carry:
 *
 *   defect states  new (alert, failed red) · known (dot, broken salmon)
 *                  fixed (check, unstable amber — fixed, awaiting
 *                  verification) · verified (shield, passed green)
 *                  invalid (x, skipped slate)
 *   row kinds      queue (clock, unknown violet — not yet classified)
 *                  muted (bell-off, muted)
 *
 * Status hues stay Allure-true (DESIGN.md: statuses are the shared
 * language; brand teal never means a status). The old colorless
 * state-chip text pill this replaces carried no state distinction at
 * a glance — the ruling's "different color or icon or status badge to
 * make it obvious".
 */
import { computed } from 'vue'
import TorIcon from '@/components/TorIcon.vue'

const props = defineProps<{
  /** defect state (new|known|fixed|verified|invalid) or row kind (queue|muted) */
  status: string
}>()

interface GlyphSpec {
  icon: string
  label: string
  /** the CSS tone class (colors bound in the style block, per token) */
  tone: string
  title: string
}

const SPECS: Record<string, GlyphSpec> = {
  new: {
    icon: 'alert',
    label: 'new',
    tone: 'failed',
    title: 'New defect: seen but not yet acknowledged',
  },
  known: {
    icon: 'dot',
    label: 'known',
    tone: 'broken',
    title: 'Known defect: acknowledged, still open',
  },
  fixed: {
    icon: 'check',
    label: 'fixed',
    tone: 'unstable',
    title: 'Marked fixed: waiting for the verification policy to close it',
  },
  verified: {
    icon: 'shield',
    label: 'verified',
    tone: 'passed',
    title: 'Verified: the policy or a human confirmed the fix',
  },
  invalid: {
    icon: 'x',
    label: 'invalid',
    tone: 'skipped',
    title: 'Invalidated: stops matching; restore brings it back',
  },
  queue: {
    icon: 'clock',
    label: 'queue',
    tone: 'unknown',
    title: 'Suggestion: waiting for a triage decision',
  },
  muted: {
    icon: 'bell-off',
    label: 'muted',
    tone: 'muted',
    title: 'Muted case: failures stay recorded but stop failing verdicts',
  },
}

const spec = computed<GlyphSpec | null>(() => SPECS[props.status] ?? null)
</script>

<template>
  <span
    v-if="spec"
    class="glyph"
    :class="spec.tone"
    :data-glyph="status"
    :title="spec.title"
  >
    <TorIcon
      :name="spec.icon"
      :size="11"
    />
    <span class="glabel">{{ spec.label }}</span>
  </span>
  <span
    v-else
    class="glyph"
    :data-glyph="status"
  ><span class="glabel">{{ status }}</span></span>
</template>

<style scoped>
.glyph {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  flex: none;
  font-size: var(--tor-text-2xs);
  line-height: 1;
  white-space: nowrap;
  color: var(--color-text-secondary);
}
.glabel {
  /* the word always rides beside the icon: never color alone */
  font-weight: 500;
}
.glyph.failed {
  color: var(--color-status-failed-text);
}
.glyph.broken {
  color: var(--color-status-broken-text);
}
.glyph.unstable {
  color: var(--tor-status-unstable-text, #b45309);
}
.glyph.passed {
  color: var(--color-status-passed-text);
}
.glyph.skipped {
  color: var(--color-status-skipped-text);
}
.glyph.unknown {
  color: var(--color-status-unknown-text);
}
.glyph.muted {
  color: var(--color-text-muted);
}
</style>

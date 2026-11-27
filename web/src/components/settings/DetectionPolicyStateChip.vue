<script setup lang="ts">
/**
 * DetectionPolicyStateChip (openspec add-detector-plugin-protocol, task
 * 10; design section 2.1's state table; STYLEGUIDE.md "The plugin state
 * chips"): ONE anatomy for the state a plugin type's row states.
 *
 * A bordered badge in the intent family of its state, the word always
 * inside (status is never color alone). THE TONE RULE IS WHAT THE READER
 * MUST DO: starting is info (wait); down, unavailable and disabled are
 * warning (wait and tell an operator if it persists, or change the
 * policy: disabled results are already on the fallback, and the design's
 * table files the host breaker and permanent errors under disabled too);
 * conflict is danger (an operator must fix the setup); unregistered is
 * the neutral badge with a DASHED border: the unset-value grammar (the
 * dashed ghost chip), because the type names nothing yet. The border
 * style is the second signal, so it never relies on the word alone
 * either; Down and Disabled share a tone and are told apart by word.
 *
 * THE `title` IS A HOVER AID AND NOTHING MORE: it carries the detector's
 * producer id for the pointer user, it is not announced, and nothing
 * accessible depends on it. The chip's accessible name is its word.
 *
 * No motion of its own: a chip is a fact, and the page does not poll
 * (a loop would promise live tracking the editor does not do). The
 * Active types rows, the matching type's state line, the suggestions
 * rows and the inherited values' provenance line all wear this one
 * component, so the anatomy cannot drift between them.
 */
import { PLUGIN_STATE_LABEL, type PluginRowState } from './detectionPolicy'

withDefaults(defineProps<{ state: PluginRowState; /** the detector's producer id, a hover aid in the title (the full id, never a cut) */ producer?: string }>(), { producer: '' })
</script>

<template>
  <span
    class="dps"
    :class="`is-${state}`"
    :data-state="state"
    :title="producer || undefined"
    data-testid="detection-policy-state"
  >{{ PLUGIN_STATE_LABEL[state] }}</span>
</template>

<style scoped>
.dps {
  display: inline-flex;
  align-items: center;
  flex: none;
  padding: 0 6px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font-size: var(--tor-text-min);
  font-weight: 500;
  line-height: 18px;
  white-space: nowrap;
}
/* running: the plugin serves the type */
.dps.is-running {
  border-color: var(--color-intent-success-border);
  background: var(--color-intent-success-bg-subtle);
  color: var(--color-intent-success-text);
}
/* starting (transient): wait */
.dps.is-starting {
  border-color: var(--color-intent-info-border);
  background: var(--color-intent-info-bg-subtle);
  color: var(--color-intent-info-text);
}
/* down and unavailable (transient), disabled (stays until someone
   acts): warning. The first two say wait; the last says the results are
   already on the fallback, so tell an operator or change the policy */
.dps.is-down,
.dps.is-unavailable,
.dps.is-disabled {
  border-color: var(--color-intent-warning-border);
  background: var(--color-intent-warning-bg-subtle);
  color: var(--color-intent-warning-text);
}
/* conflict: an operator must fix the setup */
.dps.is-conflict {
  border-color: var(--color-intent-danger-border);
  background: var(--color-intent-danger-bg-subtle);
  color: var(--color-intent-danger-text);
}
/* unregistered: the type names nothing yet, so the unset-value grammar (a dashed border) */
.dps.is-unregistered {
  border-style: dashed;
}
</style>

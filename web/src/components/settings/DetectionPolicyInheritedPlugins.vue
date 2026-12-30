<script setup lang="ts">
/**
 * DetectionPolicyInheritedPlugins (openspec add-detector-plugin-protocol,
 * task 10 fix round; specs/web-ui-settings "An inherited value states its
 * plugin types' state"): what an INHERITED value must also say about the
 * plugin types it names. It renders in the two optional slots the
 * provenance line's row (InheritableSetting) offers:
 *
 *   part "value": the value's own text, with each plugin type's state chip
 *                 spliced in right after that type's name (the text itself
 *                 is the row's, unchanged: a chip is never preceded by a
 *                 second copy of the name)
 *   part "notes": under the line, the state's note in the FIELD'S OWN
 *                 context, the ownership note, then the plugin's warning
 *
 * READ-ONLY BY CONSTRUCTION: no tick, reorder or remove control exists
 * here. The rows resolve from the same candidates read as the Manual
 * editors: unresolved while it is pending or failed (no chip; the entry
 * says it is being checked), unregistered once it is in without the type.
 * A running type with no warning says nothing under the line.
 */
import { computed } from 'vue'
import type { PluginPolicyCandidate } from '@/api/types'
import DetectionPolicyStateChip from './DetectionPolicyStateChip.vue'
import {
  COPY,
  pluginRowsOf,
  pluginValueRows,
  type PluginNoteContext,
  type PluginNoteContexts,
  type PluginValueRow,
} from './detectionPolicy'

const props = withDefaults(
  defineProps<{
    /** which half of the statement this instance renders */
    part: 'value' | 'notes'
    /** the row's own display text of the value (the value part renders it, chips spliced in) */
    text?: string
    /** the row sets the value in the mono face */
    mono?: boolean
    /** the plugin types the inherited value names, in value order (anything else is ignored) */
    types: string[]
    /** the field the value belongs to: it decides what the note says happens meanwhile */
    context: PluginNoteContext
    /** the registered plugin types (the candidates read's `plugins[]`) */
    plugins: PluginPolicyCandidate[]
    candidatesState: 'loading' | 'error' | 'ready'
    /** an Active types value's other hats per type (the matching type, a suggestion) */
    hats?: (type: string) => PluginNoteContexts
  }>(),
  { text: '', mono: false, hats: undefined },
)

const rows = computed(() => pluginValueRows(props.types, props.context, pluginRowsOf(props.plugins, props.candidatesState), props.candidatesState, props.hats))

/** where a type occurs in a text as a WHOLE token (never inside another name) */
function tokenIndex(text: string, type: string): number {
  const escaped = type.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
  const m = new RegExp(`(^|[\\s,(])${escaped}($|[\\s,)])`).exec(text)
  return m ? m.index + m[1]!.length : -1
}

/** the display text cut into segments: plain runs, and each plugin type's own run (its chip follows) */
const segments = computed(() => {
  const out: Array<{ text: string; row: PluginValueRow | null }> = []
  let rest = props.text
  for (let guard = 0; rest !== '' && guard < 64; guard++) {
    let hit: { at: number; row: PluginValueRow } | null = null
    for (const row of rows.value) {
      const at = tokenIndex(rest, row.type)
      if (at !== -1 && (!hit || at < hit.at)) hit = { at, row }
    }
    if (!hit) {
      out.push({ text: rest, row: null })
      break
    }
    out.push({ text: rest.slice(0, hit.at), row: null })
    out.push({ text: hit.row.type, row: hit.row })
    rest = rest.slice(hit.at + hit.row.type.length)
  }
  return out
})
</script>

<template>
  <span
    v-if="part === 'value'"
    class="dpi-val"
    :class="{ 'tor-mono': mono }"
    data-testid="detection-policy-inherited-value"
  >
    <template
      v-for="(seg, i) in segments"
      :key="i"
    >
      <span v-if="seg.text !== ''">{{ seg.text }}</span>
      <span
        v-if="seg.row && seg.row.state"
        class="dpi-chip"
        :data-testid="`detection-policy-inherited-chip-${seg.row.type}`"
      >
        <DetectionPolicyStateChip
          :state="seg.row.state"
          :producer="seg.row.producer"
        />
      </span>
    </template>
  </span>
  <div
    v-else-if="part === 'notes' && rows.some((r) => r.note !== '' || r.warning !== '')"
    class="dpi-notes"
    data-testid="detection-policy-inherited-notes"
  >
    <template
      v-for="r in rows"
      :key="r.type"
    >
      <p
        v-if="r.note"
        class="dpi-note"
        :aria-busy="candidatesState === 'loading' || undefined"
        :data-testid="`detection-policy-inherited-note-${r.type}`"
      >
        {{ r.note }}
      </p>
      <p
        v-if="r.warning"
        class="dpi-note dpi-warning"
        :data-testid="`detection-policy-inherited-warning-${r.type}`"
      >
        {{ COPY.pluginWarningLead }} {{ r.warning }}
      </p>
    </template>
  </div>
</template>

<style scoped>
/* the value's own face (the row's eff-val recipe: xs, secondary), so the spliced-in line reads exactly as the plain one */
.dpi-val {
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
}
.dpi-chip {
  display: inline-flex;
  align-items: center;
  margin-left: var(--tor-space-1-5);
}
/* the notes sit under the value's own left edge (past the line's link icon) */
.dpi-notes {
  display: flex;
  flex-direction: column;
  gap: 2px;
  max-width: 72ch;
  padding-left: calc(var(--tor-icon-xs) + var(--tor-space-1-5));
}
.dpi-note {
  margin: 0;
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
  color: var(--color-text-secondary);
  overflow-wrap: anywhere;
}
/* the plugin's own warning: the warning ink (the lead-in names the speaker) */
.dpi-warning {
  color: var(--color-intent-warning-text);
}
</style>

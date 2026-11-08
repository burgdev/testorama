<script setup lang="ts">
/**
 * ServerPreview (redesign A8 #4): the exact RE2 layer — what a "Check
 * on server" pass answered. The three buckets a save would touch
 * (wouldDetach / wouldAbsorb / wouldAlsoMatch) with exact counts and
 * capped sample rids, and the merge nudge when the broadened pair would
 * also claim other defects' failures ("Merge?" is a real button: it
 * opens the merge picker on the same tab, it never merges alone).
 */
import TorIcon from '@/components/TorIcon.vue'

export interface PreviewBucket {
  count: number
  sampleRids: string[]
}
export interface ServerPreviewData {
  wouldDetach: PreviewBucket
  wouldAbsorb: PreviewBucket
  wouldAlsoMatch: PreviewBucket & { defects: number }
}

defineProps<{
  result: ServerPreviewData
}>()

const emit = defineEmits<{ 'open-merge': [] }>()

function rids(r: string[]): string {
  return r.join(', ')
}
</script>

<template>
  <div
    class="svp"
    data-testid="pattern-server-preview"
  >
    <h4 class="svp-h">
      Server check
      <span class="svp-note">exact RE2 evaluation, nothing written</span>
    </h4>
    <ul class="svp-list">
      <li
        class="svp-row"
        data-testid="pattern-server-detach"
      >
        <span
          class="svp-n tor-nums"
          :class="{ hot: result.wouldDetach.count > 0 }"
        >{{ result.wouldDetach.count }}</span>
        <span class="svp-what">occurrence{{ result.wouldDetach.count === 1 ? '' : 's' }} would detach and re-enter the Queue</span>
        <span
          v-if="result.wouldDetach.sampleRids.length"
          class="svp-rids tor-mono"
          :title="rids(result.wouldDetach.sampleRids)"
        >{{ rids(result.wouldDetach.sampleRids.slice(0, 5)) }}<template v-if="result.wouldDetach.sampleRids.length > 5"> +{{ result.wouldDetach.sampleRids.length - 5 }}</template></span>
      </li>
      <li
        class="svp-row"
        data-testid="pattern-server-absorb"
      >
        <span
          class="svp-n tor-nums"
          :class="{ hot: result.wouldAbsorb.count > 0 }"
        >{{ result.wouldAbsorb.count }}</span>
        <span class="svp-what">open suggestion{{ result.wouldAbsorb.count === 1 ? '' : 's' }} would be absorbed; their failures attach here</span>
        <span
          v-if="result.wouldAbsorb.sampleRids.length"
          class="svp-rids tor-mono"
          :title="rids(result.wouldAbsorb.sampleRids)"
        >{{ rids(result.wouldAbsorb.sampleRids.slice(0, 5)) }}<template v-if="result.wouldAbsorb.sampleRids.length > 5"> +{{ result.wouldAbsorb.sampleRids.length - 5 }}</template></span>
      </li>
      <li
        class="svp-row"
        data-testid="pattern-server-also"
      >
        <span
          class="svp-n tor-nums"
          :class="{ hot: result.wouldAlsoMatch.count > 0 }"
        >{{ result.wouldAlsoMatch.count }}</span>
        <span class="svp-what">failures owned by other defects would also match</span>
        <span
          v-if="result.wouldAlsoMatch.sampleRids.length"
          class="svp-rids tor-mono"
          :title="rids(result.wouldAlsoMatch.sampleRids)"
        >{{ rids(result.wouldAlsoMatch.sampleRids.slice(0, 5)) }}<template v-if="result.wouldAlsoMatch.sampleRids.length > 5"> +{{ result.wouldAlsoMatch.sampleRids.length - 5 }}</template></span>
      </li>
    </ul>
    <p
      v-if="result.wouldAlsoMatch.count > 0"
      class="svp-nudge"
      data-testid="pattern-server-nudge"
    >
      Would also match {{ result.wouldAlsoMatch.count }} failure{{ result.wouldAlsoMatch.count === 1 ? '' : 's' }}
      owned by {{ result.wouldAlsoMatch.defects === 1 ? '1 other defect' : `${result.wouldAlsoMatch.defects} other defects` }}.
      They never move on save.
      <button
        class="svp-merge"
        type="button"
        data-testid="pattern-nudge-merge"
        @click="emit('open-merge')"
      >
        <TorIcon
          name="link"
          :size="11"
        />
        Merge
      </button>
    </p>
    <p
      v-else
      class="svp-clear"
    >
      Nothing outside this defect is affected.
    </p>
  </div>
</template>

<style scoped>
.svp {
  display: flex;
  flex-direction: column;
  gap: 5px;
  padding: var(--tor-space-2) var(--tor-space-3);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-canvas);
}
.svp-h {
  margin: 0;
  font-size: var(--tor-text-2xs);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--color-text-muted);
}
.svp-note {
  font-weight: 400;
  text-transform: none;
  letter-spacing: 0;
  color: var(--color-text-muted);
}
.svp-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
}
.svp-row {
  display: flex;
  align-items: baseline;
  gap: var(--tor-space-2);
  padding: 3px 0;
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
}
.svp-n {
  min-width: 3ch;
  text-align: right;
  font-variant-numeric: tabular-nums;
  color: var(--color-text-muted);
}
.svp-n.hot {
  color: var(--color-text-primary);
  font-weight: 600;
}
.svp-what {
  flex: 1;
  min-width: 0;
}
.svp-rids {
  color: var(--color-text-muted);
  font-size: var(--tor-text-2xs);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: 40%;
}
.svp-nudge {
  margin: 2px 0 0;
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  color: var(--tor-diff-text);
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
}
.svp-clear {
  margin: 2px 0 0;
  color: var(--color-text-muted);
  font-size: var(--tor-text-xs);
}
.svp-merge {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 24px;
  padding: 0 10px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
  white-space: nowrap;
}
.svp-merge:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.svp-merge:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
</style>

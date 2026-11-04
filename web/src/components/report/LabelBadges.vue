<script setup lang="ts">
/**
 * LabelBadges (item 4): compact `(kind|value)` badges rendered on history
 * rows — ONLY the label kinds the user picked for badge display, and only
 * when that entry actually carries them. The selection is user-scoped
 * (the `badge_labels` user-plane pref, useUserPref).
 *
 * The picker lists the project's non-hidden label kinds (the registry);
 * hidden kinds never badge. DATA NOTE: the history API does not carry
 * labels today (HistoryItem.labels renders when the server adds them —
 * flagged as a gap, not hacked).
 */
import { computed, onMounted, ref } from 'vue'
import { api } from '@/api/client'
import { useUserPref } from '@/composables/useUserPref'
import type { ViewerLabel } from '@/api/types'

const props = defineProps<{ labels?: ViewerLabel[]; project: string }>()

const { value: selectedKinds, set: setSelectedKinds } = useUserPref<string[]>('badge_labels', [])
const pickerOpen = ref(false)
const registryKinds = ref<{ kind: string; displayName?: string; hidden?: boolean }[]>([])

onMounted(async () => {
  try {
    const res = await api<{ data: typeof registryKinds.value }>(`/api/v1/projects/${encodeURIComponent(props.project)}/settings/label-kinds`)
    registryKinds.value = (res.data ?? []).filter((k) => !k.hidden)
  } catch {
    registryKinds.value = []
  }
})

function toggleKind(kind: string) {
  const next = selectedKinds.value.includes(kind)
    ? selectedKinds.value.filter((k) => k !== kind)
    : [...selectedKinds.value, kind]
  void setSelectedKinds(next)
}

/** the badge rows: only picked kinds, only labels present on THIS entry */
const badges = computed(() => {
  const wanted = new Set(selectedKinds.value)
  return (props.labels ?? []).filter((l) => wanted.has(l.name))
})
</script>

<template>
  <span class="badges">
    <span
      v-for="l in badges"
      :key="l.name"
      class="badge tor-mono"
      :data-testid="`label-badge-${l.name}`"
    >({{ l.name }}|{{ l.value }})</span>
    <button
      class="pick"
      type="button"
      :aria-expanded="pickerOpen"
      title="Choose which labels show as badges (a personal preference)"
      data-testid="badge-picker-toggle"
      @click="pickerOpen = !pickerOpen"
    >
      <template v-if="!badges.length">+ badges</template>
      <template v-else>±</template>
    </button>
    <span
      v-if="pickerOpen"
      class="picker"
      role="menu"
      data-testid="badge-picker"
      @focusout="!$event.relatedTarget && (pickerOpen = false)"
    >
      <button
        v-for="k in registryKinds"
        :key="k.kind"
        class="pick-row"
        type="button"
        role="menuitemcheckbox"
        :aria-checked="selectedKinds.includes(k.kind)"
        :data-testid="`badge-pick-${k.kind}`"
        @click="toggleKind(k.kind)"
      >
        <span class="pick-check">{{ selectedKinds.includes(k.kind) ? '✓' : '' }}</span>
        <span class="tor-mono">{{ k.kind }}</span>
        <span
          v-if="k.displayName"
          class="pick-name"
        >{{ k.displayName }}</span>
      </button>
      <span
        v-if="!registryKinds.length"
        class="pick-empty"
      >no label kinds</span>
    </span>
  </span>
</template>

<style scoped>
.badges {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  position: relative;
  min-width: 0;
  flex-wrap: wrap;
}
.badge {
  padding: 0 7px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  color: var(--color-text-secondary);
  font-size: 11px;
  line-height: 18px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 220px;
}
.pick {
  border: 1px dashed var(--color-border-default);
  border-radius: var(--tor-radius-control);
  background: none;
  padding: 0 7px;
  color: var(--color-text-muted);
  font: inherit;
  font-size: 11px;
  line-height: 18px;
  cursor: pointer;
  white-space: nowrap;
}
.pick:hover {
  color: var(--color-text-primary);
  border-color: var(--color-border-strong);
}
.picker {
  position: absolute;
  top: calc(100% + 4px);
  left: 0;
  z-index: 30;
  min-width: 200px;
  max-height: 240px;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  padding: 4px;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-popover, 8px);
  background: var(--color-bg-overlay);
  box-shadow: var(--tor-shadow-overlay);
}
.pick-row {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 5px 8px;
  border: 0;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-secondary);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
  text-align: left;
}
.pick-row:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.pick-check {
  width: 12px;
  color: var(--color-intent-primary-text);
}
.pick-name {
  color: var(--color-text-muted);
  margin-left: auto;
}
.pick-empty {
  padding: 6px 8px;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
</style>

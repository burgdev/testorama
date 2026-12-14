<script setup lang="ts">
/**
 * SettingRow (add-settings-redesign §3.2): the label-left/control-right
 * anatomy every Preferences section uses — a two-column grid
 * (minmax(200px, 2fr) / 3fr), hairline between rows, stacking below
 * 720px. Left: label + help + optional source caption; right: the
 * control, left-aligned. R3 graduates this shape into
 * components/settings/frame for the admin sections (one anatomy).
 */
defineProps<{
  label: string
  help?: string
  /** source caption for inherited/admin-owned values ("Inherited from Organization") */
  caption?: string
}>()
</script>

<template>
  <div class="setting-row">
    <div class="setting-label">
      <span class="label">{{ label }}</span>
      <span
        v-if="help"
        class="help"
      >{{ help }}</span>
      <span
        v-if="caption"
        class="caption"
      >{{ caption }}</span>
    </div>
    <div class="setting-control">
      <slot />
    </div>
  </div>
</template>

<style scoped>
.setting-row {
  display: grid;
  grid-template-columns: minmax(200px, 2fr) 3fr;
  gap: var(--tor-space-6);
  padding: var(--tor-space-4) 0;
  border-bottom: 1px solid var(--color-border-subtle);
}
.setting-row:last-child {
  border-bottom: none;
}
.setting-label {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-1);
  min-width: 0;
}
.label {
  font-size: var(--tor-text-base);
  font-weight: 500;
  color: var(--color-text-primary);
}
.help {
  font-size: var(--tor-text-sm);
  color: var(--color-text-secondary);
  max-width: 42ch;
}
.caption {
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
}
.setting-control {
  display: flex;
  align-items: center;
  gap: var(--tor-space-3);
  flex-wrap: wrap;
  min-width: 0;
}
.setting-control > :deep(button),
.setting-control > :deep(.n-select),
.setting-control > :deep(.n-radio-group) {
  --control-height: var(--tor-control-h);
}
/* the house 640 compact tier (fix-report-overview: the ad-hoc 719
 * from the train yields to the media law) */
@media (max-width: 640px) {
  .setting-row {
    grid-template-columns: 1fr;
    gap: var(--tor-space-3);
  }
}
</style>

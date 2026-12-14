<script setup lang="ts">
/**
 * DashboardTemplatePicker (add-dashboard-refactoring §2.4, slice B): the
 * template cards offered when a project has NO dashboards yet — the
 * shell's landing empty state and the manage view's empty mode share it
 * (design 2.4: "the template-picker empty state ... moved into
 * DashboardsManage's empty mode and reused"). A card creates the
 * caller's PERSONAL copy (the templates API is read-only); the copy is
 * auto-pinned by the store's create flow.
 */
import type { DashboardTemplate } from '@/api/types'
import TorIcon from '@/components/ui/TorIcon.vue'

defineProps<{ templates: DashboardTemplate[]; creating: string }>()
defineEmits<{ create: [t: DashboardTemplate] }>()
</script>

<template>
  <div
    class="tpl-grid"
    data-testid="dashboard-template-picker"
  >
    <button
      v-for="t in templates"
      :key="t.key"
      class="tpl"
      type="button"
      :disabled="creating === t.key"
      :data-testid="`template-${t.key}`"
      @click="$emit('create', t)"
    >
      <span class="tpl-name">{{ t.name }}</span>
      <span class="tpl-desc">{{ t.description }}</span>
      <span class="tpl-cta">
        <template v-if="creating === t.key">creating…</template>
        <template v-else>
          <!-- the registered plus glyph (R7.3): never a text "+" -->
          <TorIcon
            name="plus"
            :size="12"
          />
          {{ t.doc.widgets.length }} widgets
        </template>
      </span>
    </button>
  </div>
</template>

<style scoped>
.tpl-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(240px, 1fr));
  gap: var(--tor-space-3);
}
.tpl {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: var(--tor-space-4);
  text-align: left;
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
  cursor: pointer;
  font: inherit;
  transition: border-color var(--tor-motion-fast) var(--tor-ease-out),
    background var(--tor-motion-fast) var(--tor-ease-out);
}
.tpl:hover:not(:disabled) {
  border-color: var(--color-accent-border);
  background: var(--color-accent-bg-subtle);
}
.tpl:disabled {
  opacity: 0.6;
  cursor: default;
}
.tpl-name {
  font-size: var(--tor-text-base);
  font-weight: 600;
  color: var(--color-text-primary);
}
.tpl-desc {
  font-size: var(--tor-text-sm);
  color: var(--color-text-muted);
  line-height: var(--tor-lh-body);
}
.tpl-cta {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: var(--tor-text-xs);
  color: var(--color-intent-primary-text);
}
</style>

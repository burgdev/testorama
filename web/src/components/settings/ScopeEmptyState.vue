<script setup lang="ts">
/**
 * ScopeEmptyState (add-settings-inheritance-ux W1): the ONE empty
 * state for every topic that has no surface at the current scope —
 * consistent markup, teaching copy, and (when another scope owns the
 * topic) one action that switches there, keeping the section. The
 * audit's P6: empty states were three different shapes of nothing.
 *
 * The action is data, not routing: {label, query} describes the target
 * URL query; the parent (SettingsView) owns the router. This keeps the
 * component presentational and testable.
 */
import TorIcon from '@/components/TorIcon.vue'

withDefaults(
  defineProps<{
    /** the empty state's headline (short, names the topic) */
    title: string
    /** one line of why + where the surface lives */
    body: string
    /** optional switch action: label + the target URL query */
    action?: { label: string; query: Record<string, string> } | null
    icon?: string
  }>(),
  { icon: 'help', action: null },
)

const emit = defineEmits<{ navigate: [query: Record<string, string>] }>()
</script>

<template>
  <div
    class="scope-empty"
    data-testid="scope-empty"
  >
    <TorIcon
      :name="icon"
      :size="16"
      class="ic"
    />
    <div class="tx">
      <h2 class="t">
        {{ title }}
      </h2>
      <p class="b">
        {{ body }}
      </p>
      <button
        v-if="action"
        type="button"
        class="go"
        data-testid="scope-empty-action"
        @click="emit('navigate', action.query)"
      >
        {{ action.label }}
      </button>
    </div>
  </div>
</template>

<style scoped>
.scope-empty {
  display: flex;
  gap: 10px;
  padding: var(--tor-space-6) var(--tor-space-5);
  border: 1px dashed var(--color-border-default);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-canvas);
  color: var(--color-text-muted);
}
.ic {
  flex: none;
  margin-top: 3px;
}
.t {
  margin: 0;
  font-size: var(--tor-text-base);
  font-weight: 600;
  color: var(--color-text-secondary);
}
.b {
  margin: 4px 0 0;
  font-size: var(--tor-text-sm);
  max-width: 68ch;
}
.go {
  margin-top: var(--tor-space-3);
  display: inline-flex;
  align-items: center;
  height: 28px;
  padding: 0 12px;
  border: 1px solid var(--color-accent-border);
  border-radius: var(--tor-radius-control);
  background: var(--color-accent-bg-subtle);
  color: var(--color-intent-primary-text);
  font: inherit;
  font-size: var(--tor-text-sm);
  cursor: pointer;
}
.go:hover {
  background: var(--color-nav-item-bg-active-hover, var(--color-accent-bg-subtle));
}
.go:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 1px;
}
</style>

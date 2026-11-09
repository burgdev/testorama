<script setup lang="ts">
/**
 * KeyboardHelp (openspec add-defect-view-refactoring §2.5, slice S2):
 * the `?` cheat-sheet popover — the whole keyboard map in one quiet
 * panel. An inline popover, never a modal: no backdrop, Esc or `?`
 * closes it.
 */
defineProps<{ open: boolean }>()
const emit = defineEmits<{ close: [] }>()

/** the §2.5 map this surface can HONESTLY list today: the occurrence
 *  keys ([ ] o c b) stay off the sheet until S3/S0 mount their
 *  surfaces (the feature-check law: never list a key that does
 *  nothing). The g-prefix lane keys retired with the lanes (U1). */
const SECTIONS: { title: string; rows: [string, string][] }[] = [
  {
    title: 'Registry',
    rows: [
      ['j / k', 'move to the next / previous row'],
      ['Enter', 'open the row under the cursor'],
      ['x', 'select the row under the cursor'],
      ['Shift+X', 'select the range to the cursor'],
      ['/', 'focus the search box'],
    ],
  },
  {
    title: 'Detail',
    rows: [
      ['a', 'acknowledge'],
      ['f', 'mark fixed'],
      ['v', 'verify'],
      ['i', 'invalidate (opens the strip)'],
      ['m', 'merge'],
      ['s', 'open the Signature tab'],
      ['e', 'open Signature with the editor focused'],
      ['r', 'rename'],
      ['Shift+F', 'toggle full width'],
      ['Esc', 'close the open strip, then full width, then the detail'],
    ],
  },
  {
    title: 'Everywhere',
    rows: [
      ['z', 'undo the pending action'],
      ['?', 'this cheat sheet'],
    ],
  },
]
</script>

<template>
  <div
    v-if="open"
    class="khelp"
    role="dialog"
    aria-label="Keyboard shortcuts"
    data-testid="keyboard-help"
    @keydown.escape="emit('close')"
  >
    <div class="khelp-head">
      <h3>Keyboard</h3>
      <button
        class="khelp-x"
        type="button"
        aria-label="Close the keyboard shortcuts"
        @click="emit('close')"
      >
        ×
      </button>
    </div>
    <div
      v-for="s in SECTIONS"
      :key="s.title"
      class="khelp-sec"
    >
      <h4>{{ s.title }}</h4>
      <dl>
        <template
          v-for="[k, what] in s.rows"
          :key="k"
        >
          <dt><kbd>{{ k }}</kbd></dt>
          <dd>{{ what }}</dd>
        </template>
      </dl>
    </div>
  </div>
</template>

<style scoped>
.khelp {
  position: absolute;
  top: 8px;
  right: 8px;
  z-index: 40;
  width: 300px;
  max-height: 70vh;
  overflow-y: auto;
  padding: var(--tor-space-3);
  border: 1px solid var(--color-border-default);
  border-radius: var(--tor-radius-popover);
  background: var(--color-bg-overlay);
  box-shadow: var(--tor-shadow-overlay);
  font-size: var(--tor-text-xs);
}
.khelp-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: var(--tor-space-2);
}
.khelp-head h3 {
  margin: 0;
  font-size: var(--tor-text-sm);
  font-weight: 600;
}
.khelp-x {
  border: 0;
  background: none;
  color: var(--color-text-muted);
  font-size: var(--tor-text-base);
  line-height: 1;
  cursor: pointer;
  border-radius: var(--tor-radius-control);
}
.khelp-x:hover {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
}
.khelp-sec h4 {
  margin: var(--tor-space-2) 0 4px;
  font-size: var(--tor-text-2xs);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--color-text-muted);
}
.khelp-sec dl {
  display: grid;
  grid-template-columns: auto 1fr;
  gap: 2px var(--tor-space-2);
  margin: 0;
}
.khelp-sec dt {
  white-space: nowrap;
}
.khelp-sec dd {
  margin: 0;
  color: var(--color-text-secondary);
}
kbd {
  display: inline-block;
  min-width: 18px;
  padding: 0 5px;
  border: 1px solid var(--color-border-default);
  border-bottom-width: 2px;
  border-radius: var(--tor-radius-control);
  background: var(--color-control-bg);
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-2xs);
  text-align: center;
  color: var(--color-text-secondary);
}
</style>

<script setup lang="ts">
/**
 * RegexHelper (redesign A8 #3): the collapsible cheat-sheet under the
 * fields — insert chips, Escape/Generalize selection, the halfway-form
 * rule in one line, and the RE2 differences list. It never edits the
 * fields itself: it emits, and PatternEditor routes the edit to the
 * focused RegexField (insert chips need a field to act on).
 */
import { computed, ref } from 'vue'
import TorIcon from '@/components/ui/TorIcon.vue'
import { generalizeLiteral, type GeneralizeContext } from './generalize'

const props = withDefaults(
  defineProps<{
    /** a regex field holds focus (chips act on it) */
    active?: boolean
    /** the focused field's selected text */
    selection?: string
    /** the selection's immediate surroundings (mid-word \b handling) */
    context?: GeneralizeContext
  }>(),
  { active: false, selection: '', context: undefined },
)
const emit = defineEmits<{
  insert: [pattern: string]
  'escape-selection': []
  'generalize-selection': [pattern: string]
}>()

const open = ref(false)

const CHIPS: readonly { label: string; pattern: string; hint: string }[] = [
  { label: '\\d+', pattern: '\\d+', hint: 'one or more digits' },
  { label: '.*?', pattern: '.*?', hint: 'any text, lazy' },
  { label: '[^\\n]*', pattern: '[^\\n]*', hint: 'rest of the line' },
  { label: '(?i)', pattern: '(?i)', hint: 'case-insensitive (leading)' },
  { label: '\\b', pattern: '\\b', hint: 'word boundary' },
]

const SHEET: readonly { syntax: string; meaning: string }[] = [
  { syntax: '\\d \\w \\s', meaning: 'digit, word char, whitespace' },
  { syntax: '. ', meaning: 'any character except newline' },
  { syntax: '[abc] [^abc]', meaning: 'one of / none of these characters' },
  { syntax: '* + ? {2,4}', meaning: 'repeat: 0+, 1+, optional, between' },
  { syntax: '^ $ \\b', meaning: 'line start, line end, word boundary' },
  { syntax: '(?:…)', meaning: 'group without capturing' },
  { syntax: '|', meaning: 'alternation (either side)' },
  { syntax: '(?i)…', meaning: 'case-insensitive from here on' },
]

const generalization = computed(() => generalizeLiteral(props.selection, props.context))
</script>

<template>
  <div
    class="rxh"
    data-testid="pattern-helper"
  >
    <button
      class="rxh-toggle tor-hit"
      type="button"
      :aria-expanded="open"
      data-testid="pattern-helper-toggle"
      @click="open = !open"
    >
      <TorIcon
        name="chevron-right"
        :size="12"
        :class="{ 'rxh-chev': true, open }"
      />
      Regex helper
    </button>
    <div
      v-if="open"
      class="rxh-body"
    >
      <div class="rxh-chips">
        <button
          v-for="c in CHIPS"
          :key="c.label"
          class="rxh-chip tor-mono tor-hit"
          type="button"
          :disabled="!active"
          :title="active ? `Insert ${c.label} (${c.hint}) at the caret` : 'Focus a regex field first'"
          :data-testid="`pattern-chip-${c.label}`"
          @click="emit('insert', c.pattern)"
        >
          {{ c.label }}
        </button>
        <button
          class="rxh-chip tor-hit"
          type="button"
          :disabled="!active || !selection"
          :title="selection ? 'Quote every metacharacter in the selection' : 'Select literal text in a regex field first'"
          data-testid="pattern-chip-escape"
          @click="emit('escape-selection')"
        >
          Escape selection
        </button>
        <button
          class="rxh-chip tor-hit"
          type="button"
          :disabled="!generalization"
          :title="generalization
            ? `Replace the selection with the ${generalization.label} class it matches`
            : 'Select a literal number, uuid, hex string or timestamp first'"
          data-testid="pattern-chip-generalize"
          @click="generalization && emit('generalize-selection', generalization.pattern)"
        >
          Generalize selection<span
            v-if="generalization"
            class="tor-mono"
          >&nbsp;{{ '\u2192' }} {{ generalization.pattern }}</span>
        </button>
      </div>
      <dl class="rxh-sheet">
        <div
          v-for="row in SHEET"
          :key="row.syntax"
          class="rxh-row"
        >
          <dt class="tor-mono">
            {{ row.syntax }}
          </dt>
          <dd>{{ row.meaning }}</dd>
        </div>
      </dl>
      <p class="rxh-rule">
        Empty side matches anything; both empty is not allowed.
      </p>
      <p class="rxh-rule">
        The server engine (RE2) has no lookarounds and no backreferences.
        <span class="rxh-dim">\A, \z and POSIX classes like [[:alpha:]] differ from the browser preview; Check on server is exact.</span>
      </p>
    </div>
  </div>
</template>

<style scoped>
.rxh {
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.rxh-toggle {
  align-self: flex-start;
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 24px;
  padding: 0 8px;
  border: none;
  border-radius: var(--tor-radius-control);
  background: none;
  color: var(--color-text-muted);
  font: inherit;
  font-size: var(--tor-text-xs);
  cursor: pointer;
}
.rxh-toggle:hover {
  color: var(--color-text-primary);
  background: var(--color-control-bg-hover);
}
.rxh-chev {
  transition: transform var(--tor-motion-fast) var(--tor-ease-out);
}
.rxh-chev.open {
  transform: rotate(90deg);
}
@media (prefers-reduced-motion: reduce) {
  .rxh-chev {
    transition: none;
  }
}
.rxh-body {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: var(--tor-space-2) var(--tor-space-3);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-control);
  background: var(--color-bg-canvas);
}
.rxh-chips {
  display: flex;
  align-items: center;
  gap: 5px;
  flex-wrap: wrap;
}
.rxh-chip {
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
.rxh-chip:hover:not(:disabled) {
  background: var(--color-control-bg-hover);
  color: var(--color-text-primary);
  border-color: var(--color-border-strong);
}
.rxh-chip:disabled {
  opacity: 0.5;
  cursor: default;
}
.rxh-sheet {
  margin: 0;
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: 2px 16px;
}
.rxh-row {
  display: flex;
  align-items: baseline;
  gap: 8px;
  font-size: var(--tor-text-xs);
}
.rxh-row dt {
  min-width: 86px;
  color: var(--color-text-primary);
  font-size: var(--tor-text-xs);
}
.rxh-row dd {
  margin: 0;
  color: var(--color-text-muted);
}
.rxh-rule {
  margin: 0;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
}
.rxh-dim {
  color: var(--color-text-muted);
}
/* fix-touch-floors, lot 3 */
@media (pointer: coarse) {
  /* the toggle's band ends before the chips', which wear one once a field
   * enables them */
  .rxh {
    gap: var(--tor-space-3);
  }
  /* wrapped chips stand one floor apart */
  .rxh-chips {
    row-gap: var(--tor-space-5);
  }
  /* a chip of glyphs alone (".*?") is icon only: 44 wide */
  .rxh-chip {
    min-width: 44px;
  }
}
</style>

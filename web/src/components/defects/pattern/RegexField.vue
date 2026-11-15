<script setup lang="ts">
/**
 * RegexField (redesign A8 #1/#2): one full-width regex editor field —
 * a highlighted <pre> BEHIND a transparent textarea, so the same mono
 * text carries syntax colors, the matching-bracket highlight under the
 * cursor, and the red wavy underline on RE2-rejected constructs. The
 * field grows to fit its content (no inner scrollbar), keeps the
 * textarea the real focusable input (the overlay is aria-hidden), and
 * exposes selection/splice methods the RegexHelper chips act on.
 */
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { analyzeRegex, bracketAt, re2Rejects } from './regexTokens'

const props = withDefaults(
  defineProps<{
    modelValue: string
    label: string
    /** the shared testid stem: input `${testid}-input`, errors `${testid}-re2` */
    testid: string
    sub?: string
    placeholder?: string
    minRows?: number
    /** the browser cannot compile the draft (RE2-only syntax is possible) */
    invalid?: boolean
  }>(),
  { sub: undefined, placeholder: undefined, minRows: 2, invalid: false },
)
const emit = defineEmits<{ 'update:modelValue': [v: string]; focus: []; 'selection-change': [sel: { start: number; end: number; text: string }] }>()

const ta = ref<HTMLTextAreaElement | null>(null)
const caret = ref(0)

const analysis = computed(() => analyzeRegex(props.modelValue))
const rejects = computed(() => re2Rejects(props.modelValue))
const pair = computed(() => bracketAt(analysis.value, caret.value))
const re2Why = computed(() => (rejects.value.length ? rejects.value[0]!.why : null))

/** one renderable piece: token color + optional underline/bracket flags */
interface Piece {
  text: string
  kind: string
  reject?: string
  bracket?: boolean
}

/** tokens sliced at reject/bracket ranges, so a piece can be both
 *  colored and underlined without nesting spans */
const pieces = computed<Piece[]>(() => {
  const out: Piece[] = []
  const cuts: { start: number; end: number; reject?: string; bracket?: boolean }[] = []
  for (const r of rejects.value) cuts.push({ start: r.start, end: r.end, reject: r.why })
  if (pair.value) {
    cuts.push(
      { start: pair.value.open, end: pair.value.open + 1, bracket: true },
      { start: pair.value.close, end: pair.value.close + 1, bracket: true },
    )
  }
  for (const t of analysis.value.tokens) {
    let pos = t.start
    const inside = cuts.filter((c) => c.end > t.start && c.start < t.end)
    for (const c of inside) {
      const s = Math.max(c.start, pos)
      if (s > pos) out.push({ text: props.modelValue.slice(pos, s), kind: t.kind })
      out.push({
        text: props.modelValue.slice(s, Math.min(c.end, t.end)),
        kind: t.kind,
        reject: c.reject,
        bracket: c.bracket,
      })
      pos = Math.min(c.end, t.end)
    }
    if (pos < t.end) out.push({ text: props.modelValue.slice(pos, t.end), kind: t.kind })
  }
  return out
})

function syncCaret() {
  const el = ta.value
  if (!el) return
  caret.value = el.selectionStart ?? 0
  const s = el.selectionStart ?? 0
  const e = el.selectionEnd ?? s
  emit('selection-change', { start: s, end: e, text: props.modelValue.slice(s, e) })
}

function grow() {
  const el = ta.value
  if (!el) return
  el.style.height = 'auto'
  el.style.height = `${el.scrollHeight}px`
}

watch(
  () => props.modelValue,
  () => void nextTick(grow),
)
onMounted(grow)

function onInput(e: Event) {
  emit('update:modelValue', (e.target as HTMLTextAreaElement).value)
  syncCaret()
}

// --- the splice API the helper chips use -----------------------------------------

function edit(start: number, end: number, replacement: string) {
  const v = props.modelValue.slice(0, start) + replacement + props.modelValue.slice(end)
  emit('update:modelValue', v)
  void nextTick(() => {
    const el = ta.value
    if (el) {
      const at = start + replacement.length
      el.focus()
      el.setSelectionRange(at, at)
      caret.value = at
    }
  })
}

/** insert at the caret (a selection is replaced) */
function insert(text: string) {
  const el = ta.value
  if (!el) return
  edit(el.selectionStart ?? 0, el.selectionEnd ?? 0, text)
}

defineExpose({
  focus: () => ta.value?.focus(),
  selection: () => {
    const el = ta.value
    return el ? { start: el.selectionStart ?? 0, end: el.selectionEnd ?? 0 } : { start: 0, end: 0 }
  },
  insert,
  edit,
})
</script>

<template>
  <div class="rxf">
    <label
      class="rxf-label"
      :for="`${testid}-input`"
    >{{ label }} <span class="rxf-sub">{{ sub }}</span></label>
    <div class="rxf-box">
      <pre
        class="rxf-hl tor-mono"
        aria-hidden="true"
      ><span
        v-for="(p, i) in pieces"
        :key="i"
        :class="['rx-' + p.kind, { 'rx-rej': p.reject, 'rx-brk': p.bracket }]"
        :title="p.reject ? `RE2 does not support ${p.reject}` : undefined"
      >{{ p.text }}</span></pre>
      <textarea
        :id="`${testid}-input`"
        ref="ta"
        class="rxf-ta tor-mono"
        rows="1"
        :value="modelValue"
        :placeholder="placeholder"
        :data-testid="`${testid}-input`"
        spellcheck="false"
        autocomplete="off"
        :aria-invalid="invalid || !!re2Why || undefined"
        :aria-describedby="invalid ? `${testid}-err` : re2Why ? `${testid}-re2` : undefined"
        @input="onInput"
        @keyup="syncCaret"
        @click="syncCaret"
        @select="syncCaret"
        @focus="emit('focus')"
      />
    </div>
    <p
      v-if="invalid"
      :id="`${testid}-err`"
      class="rxf-err"
      role="alert"
    >
      The browser cannot parse this regex. RE2-only syntax may still be
      accepted by the server; Check on server evaluates it exactly.
    </p>
    <p
      v-if="re2Why"
      :id="`${testid}-re2`"
      class="rxf-err"
      :data-testid="`${testid}-re2`"
      role="alert"
    >
      The server's engine (RE2) does not support {{ re2Why }}: saving will
      be rejected. Rewrite the pattern without them.
    </p>
  </div>
</template>

<style scoped>
.rxf {
  display: flex;
  flex-direction: column;
  gap: 3px;
}
.rxf-label {
  font-size: var(--tor-text-xs);
  color: var(--color-text-secondary);
}
.rxf-sub {
  color: var(--color-text-muted);
}
.rxf-box {
  position: relative;
  min-height: calc(var(--tor-lh-body) * 1em * v-bind(minRows) + 16px);
}
/* the highlighted backdrop and the transparent textarea share ONE
 * metric set: font, size, padding, wrap — the characters must land on
 * the same pixels or the colors drift under the caret */
.rxf-hl,
.rxf-ta {
  margin: 0;
  padding: 7px 9px;
  border: 1px solid transparent;
  border-radius: var(--tor-radius-control);
  font-family: var(--tor-font-mono);
  font-size: var(--tor-text-xs);
  line-height: var(--tor-lh-body);
  letter-spacing: 0;
  white-space: pre-wrap;
  word-break: break-all;
  overflow-wrap: anywhere;
  tab-size: 2;
}
.rxf-hl {
  position: absolute;
  inset: 0;
  overflow: hidden;
  background: var(--color-control-bg);
  border-color: var(--color-border-default);
  color: var(--color-text-primary);
}
.rxf-ta {
  position: relative;
  display: block;
  width: 100%;
  min-height: inherit;
  resize: none;
  overflow: hidden;
  background: transparent;
  color: transparent;
  caret-color: var(--color-text-primary);
}
.rxf-ta::placeholder {
  color: var(--color-text-muted);
}
.rxf-ta:focus-visible {
  outline: 2px solid var(--color-focus-ring);
  outline-offset: 0;
}
.rxf-box:has(.rxf-ta[aria-invalid='true']) .rxf-hl {
  border-color: var(--color-intent-danger-border);
}
.rxf-err {
  margin: 0;
  color: var(--color-text-secondary);
  font-size: var(--tor-text-xs);
}

/* the coloring: the Allure syntax palette (Allure-true in both themes) */
.rx-group {
  color: var(--color-syntax-function);
}
.rx-class {
  color: var(--color-syntax-type);
}
.rx-quantifier {
  color: var(--color-syntax-number);
}
.rx-anchor {
  color: var(--color-syntax-property);
}
.rx-escape {
  color: var(--color-syntax-string);
}
.rx-alt,
.rx-flag {
  color: var(--color-syntax-keyword);
}
.rx-text {
  color: var(--color-text-primary);
}
.rx-rej {
  text-decoration: underline wavy var(--color-intent-danger-text);
  text-decoration-skip-ink: none;
  text-underline-offset: 3px;
}
.rx-brk {
  background: var(--color-accent-bg-subtle);
  border-radius: var(--tor-radius-control);
}
</style>

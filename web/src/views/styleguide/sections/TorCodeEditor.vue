<script setup lang="ts">
/**
 * The TorCodeEditor section: the one code editor (CodeMirror 6 over
 * UNTRUSTED TEXT) in its three states. Pure fixtures (no API, no
 * store); the demo lint is a Lezer parse flagging syntax errors and
 * the refused globals, so the gutter and the wavy ranges show.
 */
import { ref } from 'vue'
import { javascript } from '@codemirror/lang-javascript'
import { parser } from '@lezer/javascript'
import type { Diagnostic } from '@codemirror/lint'
import TorCodeEditor from '@/components/ui/TorCodeEditor.vue'

const GOOD = `// A detector sees one failed result at a time.
function key(input) {
  const result = JSON.parse(input)
  const message = (result.message || '').replace(/\\d+/g, '#')
  return message ? 'message: ' + message : ''
}
`

const BROKEN = `function key(input) {
  const result = JSON.parse(input
  const stamp = Date.now()
  return result.message
}
`

const js = javascript({ jsx: false, typescript: false })

const REFUSED = new Set(['Date', 'Math.random', 'performance', 'Intl', 'WeakRef', 'eval'])

/** the demo lint: syntax errors first, then the names a detector may
 *  not read (the same input must always give the same key) */
function demoLint(doc: string): Diagnostic[] {
  const out: Diagnostic[] = []
  parser.parse(doc).iterate({
    enter(node) {
      const text = doc.slice(node.from, node.to)
      if (node.type.isError) out.push({ from: node.from, to: Math.max(node.to, node.from + 1), severity: 'error', message: 'Syntax error: the parser cannot read this part.' })
      else if (node.name === 'VariableName' && REFUSED.has(text)) out.push({ from: node.from, to: node.to, severity: 'error', message: `${text} is not available in a detector: the same input must always give the same key.` })
      else if (node.name === 'MemberExpression' && text === 'Math.random') out.push({ from: node.from, to: node.to, severity: 'error', message: 'Math.random is not available in a detector.' })
    },
  })
  return out
}

const good = ref(GOOD)
const broken = ref(BROKEN)
const readonly = ref(GOOD)
const empty = ref('')
const verdicts = ref<Record<string, number>>({ good: 0, broken: 0 })
function onVerdict(which: 'good' | 'broken', diags: Diagnostic[]): void {
  verdicts.value[which] = diags.length
}
</script>

<template>
  <section
    class="sec"
    data-testid="sg-section-tor-code-editor"
  >
    <h2>TorCodeEditor</h2>
    <p class="sec-note">
      The one code editor: CodeMirror 6 over untrusted text. The value is parsed for highlighting and linting and rendered as text; it is never evaluated in the browser. Every color is a token (Allure's syntax palette, the control fill, the intent tones for the lint marks). Esc steps focus out of the code; a second Esc closes the dialog (the layer stack owns that key).
    </p>

    <h3>Editing, with the lint gutter</h3>
    <div class="pane">
      <label
        id="sg-tce-good-label"
        class="field-label"
      >Detector code</label>
      <TorCodeEditor
        v-model="good"
        :language="js"
        :lint="demoLint"
        aria-labelledby="sg-tce-good-label"
        min-height="200px"
        max-height="360px"
        data-testid="sg-tce-good"
        @diagnostics="onVerdict('good', $event)"
      />
      <p
        class="fact tor-nums"
        data-testid="sg-tce-good-fact"
      >
        {{ good.length }} characters round-tripped · {{ verdicts.good }} lint mark{{ verdicts.good === 1 ? '' : 's' }}
      </p>
    </div>

    <h3>Syntax errors and refused names</h3>
    <div class="pane">
      <label
        id="sg-tce-broken-label"
        class="field-label"
      >Detector code</label>
      <TorCodeEditor
        v-model="broken"
        :language="js"
        :lint="demoLint"
        aria-labelledby="sg-tce-broken-label"
        min-height="160px"
        max-height="360px"
        data-testid="sg-tce-broken"
        @diagnostics="onVerdict('broken', $event)"
      />
      <p
        class="fact tor-nums"
        data-testid="sg-tce-broken-fact"
      >
        {{ verdicts.broken }} lint mark{{ verdicts.broken === 1 ? '' : 's' }} (an unclosed call, a read of the clock)
      </p>
    </div>

    <h3>Read-only</h3>
    <div class="pane">
      <label
        id="sg-tce-ro-label"
        class="field-label"
      >Detector code (read-only)</label>
      <TorCodeEditor
        v-model="readonly"
        :language="js"
        readonly
        aria-labelledby="sg-tce-ro-label"
        min-height="120px"
        max-height="200px"
        data-testid="sg-tce-readonly"
      />
    </div>

    <h3>Empty, with the placeholder</h3>
    <div class="pane">
      <label
        id="sg-tce-empty-label"
        class="field-label"
      >Detector code</label>
      <TorCodeEditor
        v-model="empty"
        :language="js"
        placeholder="Write the detector here"
        aria-labelledby="sg-tce-empty-label"
        min-height="96px"
        max-height="200px"
        data-testid="sg-tce-empty"
      />
    </div>
  </section>
</template>

<style scoped>
.sec {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-3);
}
.sec h2 {
  margin: 0;
  font-size: var(--tor-text-lg);
  font-weight: 600;
}
.sec h3 {
  margin: var(--tor-space-3) 0 0;
  font-size: var(--tor-text-min);
  font-weight: 500;
  color: var(--color-text-muted);
}
.sec-note {
  margin: 0;
  max-width: 75ch;
  color: var(--color-text-secondary);
}
.pane {
  display: flex;
  flex-direction: column;
  gap: var(--tor-space-2);
  padding: var(--tor-space-3);
  border: 1px solid var(--color-border-subtle);
  border-radius: var(--tor-radius-card);
  background: var(--color-bg-primary);
}
.field-label {
  font-size: var(--tor-text-sm);
  font-weight: 500;
  color: var(--color-text-secondary);
}
.fact {
  margin: 0;
  font-size: var(--tor-text-xs);
  color: var(--color-text-muted);
}
</style>

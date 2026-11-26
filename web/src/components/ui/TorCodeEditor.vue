<script setup lang="ts">
/**
 * THE code editor primitive (openspec add-js-detector-runtime, Zone F:
 * the authoring GUI's editor; DESIGN.md §2.1 tier T2, the chapter
 * web/styleguide/TorCodeEditor.md): a CodeMirror 6 view over UNTRUSTED
 * TEXT.
 *
 * THE LAW IT EXISTS FOR (the spec's scenario "Code renders as text,
 * never as script"): the value is DATA. CodeMirror parses it with a
 * Lezer grammar for highlighting and linting and renders it as text
 * nodes. It is NEVER evaluated in the browser (no eval, no script
 * element, no inline handler), and the shell's CSP is unchanged
 * (`script-src 'self'`; CodeMirror needs no eval and injects its
 * styles at runtime through the existing `style-src 'self'
 * 'unsafe-inline'`).
 *
 * THE CONTRACT: language-agnostic and lint-agnostic by design (a
 * primitive is domain-free, §2.1). The host passes the language
 * (`javascript()` from @codemirror/lang-javascript) and, optionally, a
 * `lint(doc)` source answering CodeMirror diagnostics; the primitive
 * owns the plumbing: the view's lifecycle, the house theme (tokens
 * only), the line-number and lint gutters, and the lint debounce.
 *
 * THE BYTE LAW: an edit emits exactly the document's text. Nothing is
 * trimmed or re-indented, and an UNEDITED value is never re-emitted (a
 * stored script is not rewritten by being opened). THE LINE-ENDING LAW
 * (measured, stated rather than hidden): CodeMirror's document model is
 * line-based, so the moment the author edits, CRLF and lone CR read
 * back as LF: the value the primitive EMITS always uses LF.
 *
 * THE FOCUS RULING (§5.1.7; recorded here and in the chapter for the
 * UI review): the ONE house ring is base.css's global `:focus-visible`
 * outline. CodeMirror's base theme moves the indicator OFF the focused
 * contenteditable (it declares `outline: none` on it, above the global
 * rule, because the scroller would clip a ring there) and paints its
 * OWN dotted ring in a hard-coded color on the outer editor element.
 * This primitive turns CodeMirror's ring off and re-applies the house
 * ring's OWN tokens on that same outer element (the editor's visual
 * box): --tor-focus-width, --tor-focus-offset, --color-focus-ring. It
 * is the one ring, not a second design.
 *
 * KEYS: the default keymap (undo, redo, auto-indent on Enter) plus the
 * history keys, THE INDENT KEYS (Ctrl+] indents the selected lines,
 * Ctrl+[ outdents them: INDENT_KEYS below) and THE ESC STEP (below).
 * Tab is deliberately NOT bound: it leaves the editor, so a keyboard
 * author is never trapped.
 *
 * THE ESC STEP (the opus UX re-check's P1; L15 holds: the layer stack in
 * ui/layers.ts stays the ONE owner of Esc, and this primitive closes
 * nothing). The stack keeps the filter law's exception — NARROWED to
 * an opt-in (the ds follow-up of 2026-11-26): a text entry that wears
 * `data-tor-esc-self` keeps its first Esc while it holds a value, and
 * the stack leaves that Esc alone. A code document IS such an entry
 * but never clears itself, and CodeMirror binds nothing to Esc: with
 * the caret in the code, Esc did nothing however many times it was
 * pressed, and the dialog around the editor would not close. So the
 * primitive OPTS ITS TEXT IN (the attribute rides CodeMirror's content
 * entry) and binds Esc ONCE, FIRST in its key map, to step focus OUT of
 * the text onto its own wrapper (a non-text element, tabindex="-1"): the
 * stack's next Esc closes the layer, or asks a dirty one. First,
 * because CodeMirror's own default key map binds Escape too
 * (`simplifySelection`: it collapses a selection and CONSUMES the key):
 * behind it, an author with text selected would need three presses.
 * ESC_STEP closes nothing and swallows nothing: an EMPTY document is not
 * covered by the stack's exception (the stack closes on the first Esc
 * and marks the key consumed, and CodeMirror ignores a consumed
 * keydown), and a wrapper that cannot take focus reports the key
 * unhandled.
 * The wrapper is therefore a real focus stop, and a focus stop has a
 * name: it is a named group carrying the same accessible name as the
 * textbox (the house pattern: ConsequenceStrip, the dialog panel).
 *
 * The lint verdict also leaves the primitive as `diagnostics` so the
 * host can list the messages under the editor in its own words.
 */
import { Compartment, EditorState, type Extension } from '@codemirror/state'
import { EditorView, keymap, lineNumbers, placeholder as cmPlaceholder, type KeyBinding } from '@codemirror/view'
import { defaultKeymap, history, historyKeymap, indentLess, indentMore } from '@codemirror/commands'
import { HighlightStyle, syntaxHighlighting, type LanguageSupport } from '@codemirror/language'
import { lintGutter, setDiagnostics, type Diagnostic } from '@codemirror/lint'
import { tags } from '@lezer/highlight'
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { ESC_SELF_ATTR } from '@/components/ui/layers'

const props = withDefaults(
  defineProps<{
    /** the UNTRUSTED TEXT (v-model) */
    modelValue: string
    /** the Lezer language support (null = plain text) */
    language?: LanguageSupport | null
    /** the lint source: the document answers its diagnostics (null = no
     *  lint gutter) */
    lint?: ((doc: string) => Diagnostic[]) | null
    ariaLabel?: string
    ariaLabelledby?: string
    /** an id of the element describing the field (a hint or error line) */
    ariaDescribedby?: string
    readonly?: boolean
    /** CSS lengths: the editor grows with its content between the two,
     *  then the scroller scrolls */
    minHeight?: string
    maxHeight?: string
    placeholder?: string
  }>(),
  {
    language: null,
    lint: null,
    ariaLabel: undefined,
    ariaLabelledby: undefined,
    ariaDescribedby: undefined,
    readonly: false,
    minHeight: '160px',
    maxHeight: '420px',
    placeholder: undefined,
  },
)

const emit = defineEmits<{
  'update:modelValue': [value: string]
  diagnostics: [diagnostics: Diagnostic[]]
  focus: []
  blur: []
}>()

/** the lint debounce: parsing is cheap, but every keystroke should not
 *  re-lint a 64 KiB script */
const LINT_DEBOUNCE_MS = 180

/** THE INDENT KEYS: the editor's own pair (the detector editor's hint
 *  names them: "Ctrl+] indents a line and Ctrl+[ outdents it"). Mod is
 *  Cmd on macOS and Ctrl elsewhere; the plain Ctrl spelling is bound as
 *  well, so the hint holds on every platform (a duplicate binding is
 *  harmless: the first match runs). Tab stays free. */
const INDENT_KEYS = [
  { key: 'Mod-]', run: indentMore },
  { key: 'Mod-[', run: indentLess },
  { key: 'Ctrl-]', run: indentMore },
  { key: 'Ctrl-[', run: indentLess },
]

/** THE ONE highlight vocabulary: Allure's syntax colors (DESIGN.md:
 *  "Syntax/ANSI … inherit Allure values"), never a per-component hue */
const torHighlight = HighlightStyle.define([
  { tag: tags.keyword, color: 'var(--color-syntax-keyword)' },
  { tag: [tags.string, tags.special(tags.string)], color: 'var(--color-syntax-string)' },
  { tag: [tags.number, tags.bool, tags.null, tags.atom], color: 'var(--color-syntax-number)' },
  { tag: [tags.function(tags.variableName), tags.function(tags.propertyName), tags.definition(tags.variableName)], color: 'var(--color-syntax-function)' },
  { tag: [tags.typeName, tags.className, tags.namespace], color: 'var(--color-syntax-type)' },
  { tag: [tags.propertyName, tags.definition(tags.propertyName)], color: 'var(--color-syntax-property)' },
  { tag: [tags.operator, tags.punctuation, tags.bracket, tags.separator, tags.modifier], color: 'var(--color-syntax-muted-accent)' },
  { tag: tags.comment, color: 'var(--color-text-muted)' },
])

/** the marker shapes as MASKS: the color is a token painted by
 *  background-color (currentColor through a mask would need a raw SVG
 *  per color); the shapes carry no color of their own */
const ERROR_MASK = 'url("data:image/svg+xml,%3Csvg xmlns=%27http://www.w3.org/2000/svg%27 viewBox=%270 0 40 40%27%3E%3Ccircle cx=%2720%27 cy=%2720%27 r=%2716%27/%3E%3C/svg%3E")'
const WARNING_MASK = 'url("data:image/svg+xml,%3Csvg xmlns=%27http://www.w3.org/2000/svg%27 viewBox=%270 0 40 40%27%3E%3Cpath d=%27M20 4L38 36L2 36Z%27/%3E%3C/svg%3E")'

/** THE HOUSE THEME: every value a token (the field surface of the
 *  settings inputs: the control fill, the default border, the control
 *  radius; JetBrains Mono at the code size, DESIGN.md Typography). */
const torTheme = EditorView.theme({
  '&': {
    color: 'var(--color-text-primary)',
    backgroundColor: 'var(--color-control-bg)',
    border: '1px solid var(--color-border-default)',
    borderRadius: 'var(--tor-radius-control)',
    minHeight: 'var(--tce-min-h)',
    maxHeight: 'var(--tce-max-h)',
    // THE FOCUS RULING (the header): CodeMirror's dotted ring is OFF
    // and the house ring's own tokens paint this same element
    '&.cm-focused': {
      borderColor: 'var(--color-border-strong)',
      outline: 'var(--tor-focus-width) solid var(--color-focus-ring)',
      outlineOffset: 'var(--tor-focus-offset)',
    },
  },
  '.cm-scroller': {
    fontFamily: 'var(--tor-font-mono)',
    lineHeight: 'var(--tor-lh-table)',
    borderRadius: 'var(--tor-radius-control)',
    overflow: 'auto',
  },
  '.cm-content': {
    fontFamily: 'var(--tor-font-mono)',
    fontSize: 'var(--tor-text-sm)',
    padding: 'var(--tor-space-2) var(--tor-space-3)',
    caretColor: 'var(--color-text-primary)',
  },
  '.cm-line': { padding: '0' },
  '&.cm-focused .cm-cursor': { borderLeftColor: 'var(--color-text-primary)' },
  '&.cm-focused > .cm-scroller > .cm-selectionLayer .cm-selectionBackground, .cm-selectionBackground, .cm-content ::selection': {
    // the house ::selection tint (base.css)
    backgroundColor: 'color-mix(in oklab, var(--color-focus-ring) 25%, transparent)',
  },
  '.cm-gutters': {
    backgroundColor: 'var(--color-bg-primary)',
    color: 'var(--color-text-muted)',
    borderRight: '1px solid var(--color-border-subtle)',
    borderRadius: 'var(--tor-radius-control) 0 0 var(--tor-radius-control)',
  },
  '.cm-lineNumbers .cm-gutterElement': {
    fontSize: 'var(--tor-text-min)',
    padding: '0 var(--tor-space-1-5) 0 var(--tor-space-3)',
    minWidth: '32px',
  },
  '.cm-gutter-lint': { width: '18px' },
  '.cm-gutter-lint .cm-gutterElement': { padding: '0' },
  // the lint markers: CM's base theme paints them with hard-coded SVG
  // colors through `content` (which not every engine honors on an
  // element); the masks below carry the shape and the token the color
  '.cm-lint-marker': {
    content: 'none',
    width: '12px',
    height: '12px',
    margin: 'auto',
    backgroundRepeat: 'no-repeat',
    backgroundSize: 'contain',
    WebkitMaskRepeat: 'no-repeat',
    WebkitMaskSize: 'contain',
    maskRepeat: 'no-repeat',
    maskSize: 'contain',
  },
  '.cm-lint-marker-error': {
    backgroundColor: 'var(--color-intent-danger-text)',
    WebkitMaskImage: ERROR_MASK,
    maskImage: ERROR_MASK,
  },
  '.cm-lint-marker-warning': {
    backgroundColor: 'var(--color-intent-warning-text)',
    WebkitMaskImage: WARNING_MASK,
    maskImage: WARNING_MASK,
  },
  // the marked ranges: a token-colored wavy underline (never CM's SVG)
  '.cm-lintRange-error': {
    backgroundImage: 'none',
    textDecoration: 'underline',
    textDecorationStyle: 'wavy',
    textDecorationColor: 'var(--color-intent-danger-text)',
    textUnderlineOffset: '2px',
  },
  '.cm-lintRange-warning': {
    backgroundImage: 'none',
    textDecoration: 'underline',
    textDecorationStyle: 'wavy',
    textDecorationColor: 'var(--color-intent-warning-text)',
    textUnderlineOffset: '2px',
  },
  // the hover tooltip: the overlay surface
  '.cm-tooltip': {
    backgroundColor: 'var(--color-bg-overlay)',
    color: 'var(--color-text-primary)',
    border: '1px solid var(--color-border-default)',
    borderRadius: 'var(--tor-radius-popover)',
    boxShadow: 'var(--tor-shadow-overlay)',
    fontSize: 'var(--tor-text-sm)',
  },
  '.cm-tooltip-lint': { padding: 'var(--tor-space-1-5) var(--tor-space-2)' },
  '.cm-diagnostic-error .cm-diagnosticText': { color: 'var(--color-intent-danger-text)' },
  '.cm-diagnostic-warning .cm-diagnosticText': { color: 'var(--color-intent-warning-text)' },
  // on the control fill, quiet text is SECONDARY (L21, the muted-on-fill law)
  '.cm-placeholder': { color: 'var(--color-text-secondary)' },
})

/** the wrapper element: the private size custom properties (--tce-min-h /
 *  --tce-max-h) ride it, and it is THE ESC STEP'S FOCUS STOP (the
 *  header): programmatically focusable (tabindex="-1": never a Tab stop),
 *  a named group. NEVER a root-level comment in the template: a
 *  comment beside the root element makes the component a fragment root and
 *  the host's attributes (data-testid, aria-*) stop falling through. And
 *  never a --tor-* name: tokens are defined in styles/ only. */
const hostEl = ref<HTMLElement | null>(null)
let view: EditorView | null = null
const languageCompartment = new Compartment()
const lintCompartment = new Compartment()
const editCompartment = new Compartment()
const ariaCompartment = new Compartment()
let lintTimer: ReturnType<typeof setTimeout> | undefined
/** a HOST write replaces the document: it is not an edit, so it is never
 *  echoed back as update:modelValue (the v-model contract: the event
 *  reports the component's OWN changes). A host that shows first one
 *  buffer and then another through the same editor (a read-only view
 *  beside the editing buffer) would else have its buffer overwritten by
 *  what it merely displayed: found live in the detector editor's code
 *  history, where View made the draft dirty without an edit. */
let hostWrite = false

/** THE ESC STEP (the header): the first Esc with the caret in the code
 *  moves focus to the wrapper, so the layer stack's next Esc is not held
 *  back by the filter law's text-entry exception. FIRST in the key map:
 *  it wins over CodeMirror's own Escape binding (`simplifySelection`,
 *  which collapses a selection and consumes the key), so text being
 *  selected never costs the author a press. */
const ESC_STEP: KeyBinding = {
  key: 'Escape',
  run: (view) => {
    // preventScroll: the editor is on screen (the author was just in it)
    hostEl.value?.focus({ preventScroll: true })
    // handled only when the step really left the text: a wrapper that
    // cannot take focus must not swallow the key
    return view.root.activeElement !== view.contentDOM
  },
}

function lintExtension(): Extension {
  return props.lint ? [lintGutter(), lintPlumbing] : []
}

function editExtension(): Extension {
  return [EditorState.readOnly.of(props.readonly), EditorView.editable.of(!props.readonly)]
}

function ariaExtension(): Extension {
  const attrs: Record<string, string> = {
    // THE OPT-IN (the header's Esc step): this text handles its own
    // first Esc — the stack's filter law holds for it while it has a
    // value, and for no contenteditable that lacks the attribute
    [ESC_SELF_ATTR]: '',
  }
  if (props.ariaLabel) attrs['aria-label'] = props.ariaLabel
  if (props.ariaLabelledby) attrs['aria-labelledby'] = props.ariaLabelledby
  if (props.ariaDescribedby) attrs['aria-describedby'] = props.ariaDescribedby
  return EditorView.contentAttributes.of(attrs)
}

/** THE LINT: the source reads the document and answers diagnostics; the
 *  verdict lands in the lint state (the gutter + the ranges) and leaves
 *  for the host */
function runLint(): void {
  if (!view || !props.lint) return
  const diagnostics = props.lint(view.state.doc.toString()) ?? []
  view.dispatch(setDiagnostics(view.state, diagnostics))
  emit('diagnostics', diagnostics)
}

const lintPlumbing: Extension = EditorView.updateListener.of((update) => {
  if (!update.docChanged || !props.lint) return
  clearTimeout(lintTimer)
  lintTimer = setTimeout(runLint, LINT_DEBOUNCE_MS)
})

onMounted(() => {
  if (!hostEl.value) return
  view = new EditorView({
    parent: hostEl.value,
    state: EditorState.create({
      doc: props.modelValue,
      extensions: [
        lineNumbers(),
        history(),
        keymap.of([ESC_STEP, ...defaultKeymap, ...historyKeymap, ...INDENT_KEYS]),
        languageCompartment.of(props.language ?? []),
        syntaxHighlighting(torHighlight),
        torTheme,
        lintCompartment.of(lintExtension()),
        editCompartment.of(editExtension()),
        ariaCompartment.of(ariaExtension()),
        cmPlaceholder(props.placeholder ?? ''),
        EditorView.updateListener.of((update) => {
          // the document's text leaves on an EDIT (a host write is the
          // host's own value coming back: never an echo)
          if (update.docChanged && !hostWrite) emit('update:modelValue', update.state.doc.toString())
          if (update.focusChanged) {
            if (update.view.hasFocus) emit('focus')
            else emit('blur')
          }
        }),
      ],
    }),
  })
  runLint()
})

onBeforeUnmount(() => {
  clearTimeout(lintTimer)
  view?.destroy()
  view = null
})

// the host writes: a different value replaces the document (the same
// value is the echo of this editor's own edit and costs nothing). The
// write is marked, so the update listener does not report it as an edit.
watch(
  () => props.modelValue,
  (value) => {
    if (!view || value === view.state.doc.toString()) return
    hostWrite = true
    try {
      view.dispatch({ changes: { from: 0, to: view.state.doc.length, insert: value } })
    } finally {
      hostWrite = false
    }
  },
)

watch(
  () => [props.language, props.lint],
  () => {
    if (!view) return
    view.dispatch({
      effects: [languageCompartment.reconfigure(props.language ?? []), lintCompartment.reconfigure(lintExtension())],
    })
    runLint()
  },
)

watch(
  () => props.readonly,
  () => view?.dispatch({ effects: editCompartment.reconfigure(editExtension()) }),
)

watch(
  () => [props.ariaLabel, props.ariaLabelledby, props.ariaDescribedby],
  () => view?.dispatch({ effects: ariaCompartment.reconfigure(ariaExtension()) }),
)

defineExpose({
  /** move focus into the editor (the end of the document) */
  focus: (): void => {
    view?.focus()
    view?.dispatch({ selection: { anchor: view.state.doc.length } })
  },
  /** move the cursor to a document offset (a diagnostic's position) */
  focusPos: (pos: number): void => {
    if (!view) return
    const at = Math.max(0, Math.min(pos, view.state.doc.length))
    view.focus()
    view.dispatch({ selection: { anchor: at }, scrollIntoView: true })
  },
})
</script>

<template>
  <div
    ref="hostEl"
    class="tor-code"
    :class="{ 'tor-code-readonly': readonly }"
    :style="{ '--tce-min-h': minHeight, '--tce-max-h': maxHeight }"
    role="group"
    :aria-label="ariaLabel"
    :aria-labelledby="ariaLabelledby"
    :aria-disabled="readonly ? 'true' : undefined"
    tabindex="-1"
  />
</template>

<style scoped>
.tor-code {
  display: block;
  min-width: 0;
}
</style>

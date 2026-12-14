# TorCodeEditor

The one code editor: a CodeMirror 6 view over **untrusted text**. Born
with the JS detector authoring GUI (openspec add-js-detector-runtime,
the owner's ask "add algorithm just with … js directly in the gui"),
where the text a reader writes is executable on the SERVER and must
never execute in the browser.

## When to use it

Any field whose value is code a reader authors or reads back: a
detector script today; any future stored-script surface (a plugin
snippet, a computed expression). Pass the Lezer language
(`javascript()` from `@codemirror/lang-javascript`) and, when the
domain has rules, a `lint(doc)` source.

## When NOT to use it

Plain text and prose stay on the native inputs (the settings fields,
`TorInlineForm`'s `tor-iff-in`). A short identifier or regex never
needs an editor.

## The API

| Prop | Type | Default | Meaning |
|---|---|---|---|
| `modelValue` | `string` | (required) | the UNTRUSTED TEXT (`v-model`) |
| `language` | `LanguageSupport \| null` | `null` | the Lezer language (null = plain text) |
| `lint` | `(doc: string) => Diagnostic[] \| null` | `null` | the lint source; non-null shows the lint gutter |
| `ariaLabel` / `ariaLabelledby` / `ariaDescribedby` | `string` | none | the accessible name and description, set on CodeMirror's textbox |
| `readonly` | `boolean` | `false` | read-only (not editable; `aria-readonly` on the textbox) |
| `minHeight` / `maxHeight` | CSS length | `160px` / `420px` | the box grows with the text, then the scroller scrolls |
| `placeholder` | `string` | none | the empty-state hint |

Emits `update:modelValue` (the same string the document holds),
`diagnostics` (the lint verdict, so the host can list the messages in
its own words), `focus` and `blur`. Exposes `focus()` and
`focusPos(offset)` (move the cursor to a diagnostic's position).

The wrapper element (`.tor-code`, the root the host's `data-testid`
falls on) is the Esc step's focus stop (below): `tabindex="-1"`
(programmatically focusable, never a Tab stop), `role="group"`, named
by the same `ariaLabel` / `ariaLabelledby` as the textbox, and
`aria-disabled` while read-only.

## The contract

- **Text, never script.** The value is parsed (Lezer) and rendered as
  text nodes. Nothing evaluates it: no `eval`, no script element, no
  inline handler. The shell's CSP is unchanged (`script-src 'self'`);
  CodeMirror's runtime styles ride the existing `style-src 'self'
  'unsafe-inline'`.
- **The byte law.** An edit emits exactly the document's text, never
  trimmed or re-indented, and an UNEDITED value is never re-emitted (a
  stored script is not rewritten by being opened). **A host write is not
  an edit**: a new `modelValue` replaces the document and is never
  echoed back as `update:modelValue` (the v-model contract: the event
  reports the field's own changes). A host that shows first one buffer
  and then another through the same editor (a read-only view beside the
  editing buffer) keeps its buffer intact. **The line-ending law**:
  CodeMirror's document model is line-based, so once the author edits,
  CRLF and lone CR read back as LF: the emitted value always uses LF.
- **Tokens only.** The field is the settings inputs' own surface (the
  control fill, the default border, the control radius). Code is
  JetBrains Mono at the code size (14px). Highlighting reads Allure's
  syntax palette (`--color-syntax-*`). Lint marks read the intent
  tones: `--color-intent-danger-text` for errors,
  `--color-intent-warning-text` for warnings. The selection is the
  house `::selection` tint.
- **The focus ruling (§5.1.7).** The one ring is base.css's global
  `:focus-visible` outline. CodeMirror moves the indicator off the
  focused contenteditable (it declares `outline: none` there because
  the scroller would clip a ring) and paints its own dotted ring in a
  hard-coded color on the outer editor element. The primitive turns
  CodeMirror's ring OFF and re-applies the house ring's OWN tokens
  (`--tor-focus-width`, `--tor-focus-offset`, `--color-focus-ring`) on
  that same element. It is the one ring, not a second design; the
  border steps to `--color-border-strong` while focused, like every
  composite field (the filter bar's pattern). After the Esc step the
  wrapper holds focus and the same house ring shows on it (the global
  rule on the wrapper, which is the editor's box).
- **Keys.** The default keymap (undo, redo, auto-indent on Enter) and
  the history keys. **Ctrl+] indents** the selected lines and **Ctrl+[
  outdents** them (the detector editor's contract line names the pair
  while the code can be edited; `Mod` is Cmd on macOS, plain Ctrl is
  bound everywhere). **Tab is not bound**: it leaves the editor, so a
  keyboard author is never trapped.
- **The Esc step.** Esc belongs to the layer stack (L15): the editor
  closes nothing. The stack keeps one exception (the filter law), and
  since 2026-11-26 it holds ONLY for a text entry that opted in with
  `data-tor-esc-self`: such an entry keeps its first Esc while it has
  a value. A code document is such an entry (the primitive sets the
  attribute on CodeMirror's text) and never clears itself, so with
  the caret in the code Esc did nothing, however many times it was
  pressed (the opus UX re-check's P1). The primitive therefore binds
  Esc **once, first in its key map**, to step focus OUT of the text
  onto its own wrapper (a non-text element): the stack's next Esc
  closes the layer, or asks a dirty one. **Esc twice from the code
  closes the dialog.**
  First in the map, because CodeMirror's default key map binds Escape
  too (`simplifySelection`: it collapses a selection and consumes the
  key), so text being selected never costs a press. An empty document
  is the stack's from the first Esc (no value to step over, and a
  consumed key never reaches the editor); a read-only view is never
  where Esc starts (its text is not focusable).
- **The lint is the host's.** The primitive debounces (180ms), paints
  the gutter markers (shape masks, token colors) and the wavy ranges,
  and hands the verdict back through `diagnostics`. The rules live with
  the domain that knows them.
- **Domain-free.** `ui/` imports CodeMirror and Lezer only (L5); no
  API, no store, no route.

## Do / don't

- **Do**: list the diagnostics under the editor in product words and
  move the cursor to one on click (`focusPos`); hover alone is not a
  keyboard equivalent.
- **Do**: lazy-load the surface that mounts the editor (CodeMirror is
  its own chunk); a settings page that never opens an editor never
  downloads it.
- **Don't**: bind Tab or Esc in a host keymap (the primitive owns the
  Esc step; the stack owns the close); don't add a second theme, a raw
  color, or an `outline` of your own.

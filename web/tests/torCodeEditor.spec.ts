/**
 * TorCodeEditor (openspec add-js-detector-runtime, Zone F): the code editor
 * primitive against the REAL CodeMirror 6 under jsdom.
 *
 * THE LAW UNDER TEST (the spec's scenario "Code renders as text, never
 * script"): the value is data. A stored script containing markup and an
 * inline handler renders as text nodes: no script element, no image, no
 * handler ever runs, the shell's CSP untouched (the primitive's source
 * holds no eval path: no eval, no Function constructor, no v-html).
 *
 * THE BYTE LAW: a string in, the same string out (v-model round-trips the
 * document; a host write replaces the document; an edit emits exactly the
 * document's text).
 *
 * The lint plumbing (the gutter markers, the ranges, the verdict handed
 * to the host), the accessible name on CodeMirror's textbox, read-only,
 * focusPos, and the unbound Tab (a keyboard author is never trapped).
 *
 * THE ESC STEP (the opus UX re-check's P1: with the caret in the code, Esc
 * did nothing however many times it was pressed, and the dialog around
 * the editor would not close). The layer stack (`ui/layers.ts`) keeps a
 * filter-law exception for a text entry WITH a value: it leaves that
 * entry's first Esc alone so the entry can handle it. Since the ds
 * follow-up of 2026-11-26 the exception is an OPT-IN (`data-tor-esc-self`)
 * and the primitive sets it on CodeMirror's text; a raw field or a bare
 * contenteditable holds nothing. A code document never clears itself.
 * The primitive's ONE Esc
 * binding steps focus out of the text onto its wrapper, so the stack's
 * next Esc closes the layer. PINNED HERE against the REAL CodeMirror and
 * the REAL layer stack: Esc twice from the code closes the layer.
 *
 * jsdom has no `isContentEditable` (nor `contentEditable`). The stack no
 * longer reads that property (it reads the opt-in attribute), but these
 * tests still assert the browser's editable state themselves, so they
 * stand the browser's answer in from the attribute for their duration.
 */
import { afterEach, describe, expect, it } from 'vitest'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { DOMWrapper, flushPromises, mount } from '@vue/test-utils'
import { defineComponent, ref } from 'vue'
import { EditorView, keymap } from '@codemirror/view'
import { insertNewlineAndIndent } from '@codemirror/commands'
import type { Diagnostic } from '@codemirror/lint'
import { ESC_SELF_ATTR, openLayers, popLayer, pushLayer } from '@/components/ui/layers'
import TorDialog from '@/components/ui/TorDialog.vue'
import TorCodeEditor from '@/components/ui/TorCodeEditor.vue'

const MALICIOUS = `<script>window.__pwned = 1</script><img src=x onerror="window.__pwned = 2">function key(r) { return r }`

function viewOf(w: ReturnType<typeof mount>) {
  const dom = w.element.querySelector('.cm-editor')
  if (!(dom instanceof HTMLElement)) throw new Error('no .cm-editor mounted')
  const view = EditorView.findFromDOM(dom)
  if (!view) throw new Error('no EditorView for the mounted dom')
  return view
}

describe('TorCodeEditor: untrusted text, never script', () => {
  it('renders markup and handlers as TEXT: no script element, no image, nothing runs', () => {
    const w = mount(TorCodeEditor, { props: { modelValue: MALICIOUS, ariaLabel: 'Code' }, attachTo: document.body })
    const text = w.element.textContent ?? ''
    expect(text).toContain('<script>window.__pwned = 1</script>')
    expect(text).toContain('onerror="window.__pwned = 2"')
    expect(w.element.querySelector('script')).toBeNull()
    expect(w.element.querySelector('img')).toBeNull()
    expect(w.element.querySelector('[onerror]')).toBeNull()
    expect((window as unknown as { __pwned?: number }).__pwned).toBeUndefined()
    expect(viewOf(w).state.doc.toString()).toBe(MALICIOUS)
    w.unmount()
  })

  it('the primitive holds no evaluation path in its source (no eval, no Function constructor, no v-html)', () => {
    const src = readFileSync(join(import.meta.dirname, '..', 'src', 'components', 'ui', 'TorCodeEditor.vue'), 'utf8')
    expect(/\beval\s*\(/.test(src)).toBe(false)
    expect(/new\s+Function\b/.test(src)).toBe(false)
    expect(/v-html/.test(src)).toBe(false)
    expect(/innerHTML\s*=/.test(src)).toBe(false)
    // and CodeMirror's own CSP need: styles only (the shell's existing
    // style-src 'self' 'unsafe-inline'); nothing here asks for script eval
    expect(src).toContain("'unsafe-inline'")
  })
})

describe('TorCodeEditor: the byte law', () => {
  it('keeps tabs, unicode and trailing spaces; an unedited value is never re-emitted', () => {
    const odd = 'function key(r) {\n\treturn "héllo — wörld"\n}   '
    const w = mount(TorCodeEditor, { props: { modelValue: odd }, attachTo: document.body })
    expect(viewOf(w).state.doc.toString()).toBe(odd)
    // opening a stored script rewrites nothing: no update without an edit
    expect(w.emitted('update:modelValue')).toBeUndefined()
    w.unmount()
  })

  it('THE LINE-ENDING LAW: the document is line-based, so CRLF reads as LF and an edit emits LF', () => {
    const crlf = 'function key(r) {\r\n\treturn r\r\n}'
    const w = mount(TorCodeEditor, { props: { modelValue: crlf }, attachTo: document.body })
    // the stored value is NOT re-emitted by being opened
    expect(w.emitted('update:modelValue')).toBeUndefined()
    expect(viewOf(w).state.doc.toString()).toBe('function key(r) {\n\treturn r\n}')
    // a host write with the SAME value is a no-op (the echo of its own edit)
    viewOf(w).dispatch({ changes: { from: 0, insert: 'x' } })
    expect(w.emitted('update:modelValue')?.at(-1)).toEqual(['xfunction key(r) {\n\treturn r\n}'])
    w.unmount()
  })

  it('a host write with a new value replaces the document', async () => {
    const w = mount(TorCodeEditor, { props: { modelValue: 'a' }, attachTo: document.body })
    await w.setProps({ modelValue: 'next' } as never)
    expect(viewOf(w).state.doc.toString()).toBe('next')
    w.unmount()
  })

  it('a host write is not an edit: it is never echoed back as update:modelValue (found live: a read-only view made the buffer dirty)', async () => {
    const w = mount(TorCodeEditor, { props: { modelValue: 'the buffer' }, attachTo: document.body })
    await w.setProps({ modelValue: 'a displayed version' } as never)
    await w.setProps({ modelValue: 'the buffer' } as never)
    expect(viewOf(w).state.doc.toString()).toBe('the buffer')
    expect(w.emitted('update:modelValue')).toBeUndefined()
    w.unmount()
  })

  it('an edit emits exactly the document text', () => {
    const w = mount(TorCodeEditor, { props: { modelValue: 'ab' }, attachTo: document.body })
    viewOf(w).dispatch({ changes: { from: 1, insert: 'λ' } })
    const events = w.emitted('update:modelValue') ?? []
    expect(events.at(-1)).toEqual(['aλb'])
    w.unmount()
  })
})

describe('TorCodeEditor: the lint plumbing', () => {
  const boom: Diagnostic = { from: 0, to: 1, severity: 'error', message: 'Syntax error' }

  it('paints the gutter marker and the range, and hands the verdict to the host', () => {
    const lint = () => [boom]
    const w = mount(TorCodeEditor, { props: { modelValue: 'x = 1', lint }, attachTo: document.body })
    expect(w.element.querySelector('.cm-lint-marker-error')).not.toBeNull()
    expect(w.element.querySelector('.cm-lintRange-error')).not.toBeNull()
    expect(w.emitted('diagnostics')?.at(-1)).toEqual([[boom]])
    w.unmount()
  })

  it('without a lint source there is no lint gutter', () => {
    const w = mount(TorCodeEditor, { props: { modelValue: 'x = 1' }, attachTo: document.body })
    expect(w.element.querySelector('.cm-gutter-lint')).toBeNull()
    w.unmount()
  })
})

describe('TorCodeEditor: the accessible textbox', () => {
  it('carries the name and the description the host declared', () => {
    const w = mount(TorCodeEditor, { props: { modelValue: '', ariaLabelledby: 'lbl', ariaDescribedby: 'hint err' }, attachTo: document.body })
    const content = viewOf(w).contentDOM
    expect(content.getAttribute('role')).toBe('textbox')
    expect(content.getAttribute('aria-labelledby')).toBe('lbl')
    expect(content.getAttribute('aria-describedby')).toBe('hint err')
    w.unmount()
  })

  it('read-only: the textbox says so, is not editable and refuses user commands', async () => {
    const w = mount(TorCodeEditor, { props: { modelValue: 'x', ariaLabel: 'Code', readonly: true }, attachTo: document.body })
    const view = viewOf(w)
    expect(view.contentDOM.getAttribute('aria-readonly')).toBe('true')
    expect(view.contentDOM.getAttribute('contenteditable')).toBe('false')
    expect(view.state.readOnly).toBe(true)
    expect(w.element.classList.contains('tor-code-readonly')).toBe(true)
    // a read-only view is never where Esc STARTS: its text is neither an
    // entry nor focusable (no tabindex), so the stack's first Esc closes
    expect(view.contentDOM.hasAttribute('tabindex')).toBe(false)
    // read-only refuses the editing commands
    expect(insertNewlineAndIndent(view)).toBe(false)
    expect(view.state.doc.toString()).toBe('x')
    w.unmount()
  })

  it('focusPos moves the cursor and focuses the editor', async () => {
    const w = mount(TorCodeEditor, { props: { modelValue: 'abcdef', ariaLabel: 'Code' }, attachTo: document.body })
    ;(w.vm as unknown as { focusPos: (pos: number) => void }).focusPos(3)
    const view = viewOf(w)
    expect(view.state.selection.main.anchor).toBe(3)
    expect(view.hasFocus).toBe(true)
    w.unmount()
  })
})

describe('TorCodeEditor: the keys', () => {
  const boundKeys = (view: EditorView): string[] =>
    view.state
      .facet(keymap)
      .flat()
      .flatMap((k) => (k.key === undefined ? [] : Array.isArray(k.key) ? k.key : [k.key]))

  it('Tab is not bound: it leaves the editor (a keyboard author is never trapped)', () => {
    const w = mount(TorCodeEditor, { props: { modelValue: 'x' }, attachTo: document.body })
    const bound = boundKeys(viewOf(w))
    expect(bound).not.toContain('Tab')
    expect(bound).not.toContain('Shift-Tab')
    // undo and redo are there (the default keymap + the history keys)
    expect(bound.some((k) => /-z$/i.test(k))).toBe(true)
    w.unmount()
  })

  it('Ctrl+] indents and Ctrl+[ outdents (the detector editor\'s contract line names the pair)', () => {
    const w = mount(TorCodeEditor, { props: { modelValue: 'function key(r) {\nreturn r\n}\n' }, attachTo: document.body })
    const view = viewOf(w)
    const bindings = view.state.facet(keymap).flat()
    const keys = bindings.flatMap((k) => (k.key === undefined ? [] : Array.isArray(k.key) ? k.key : [k.key]))
    // both spellings: Mod (Cmd on macOS, Ctrl elsewhere) and plain Ctrl
    for (const k of ['Mod-]', 'Ctrl-]', 'Mod-[', 'Ctrl-[']) expect(keys).toContain(k)
    // the bound commands do what the hint says: the selected line indents, then outdents
    const indent = bindings.find((k) => k.key === 'Ctrl-]')?.run
    const outdent = bindings.find((k) => k.key === 'Ctrl-[')?.run
    if (!indent || !outdent) throw new Error('the indent keys carry no command')
    view.dispatch({ selection: { anchor: 'function key(r) {\n'.length } })
    expect(indent(view)).toBe(true)
    expect(view.state.doc.toString()).toContain('\n  return r\n')
    expect(outdent(view)).toBe(true)
    expect(view.state.doc.toString()).toBe('function key(r) {\nreturn r\n}\n')
    w.unmount()
  })
})

describe('TorCodeEditor: a DOM helper for the hosts', () => {
  it('the wrapper carries the host\'s attributes and sizes ride private properties', () => {
    const w = mount(TorCodeEditor, {
      props: { modelValue: '' },
      attrs: { 'data-testid': 'my-code', 'aria-label': 'Code' },
      attachTo: document.body,
    })
    // ONE root element: the host's data-testid and aria-* fall through to it
    const root = w.find('.tor-code').element as HTMLElement
    expect(root.getAttribute('data-testid')).toBe('my-code')
    // the accessible NAME is a declared prop: it lands on CodeMirror's
    // textbox (the element that takes focus while editing), and on the
    // wrapper too, which is the Esc step's focus stop (the next block)
    expect(viewOf(w).contentDOM.getAttribute('aria-label')).toBe('Code')
    expect(root.getAttribute('aria-label')).toBe('Code')
    expect(root.style.getPropertyValue('--tce-min-h')).toBe('160px')
    expect(root.style.getPropertyValue('--tce-max-h')).toBe('420px')
    // private size properties, never a --tor-* token (those are styles/' own)
    expect(root.getAttribute('style') ?? '').not.toContain('--tor-')
    // and the element the host addresses is inside the teleported dialog's
    // reach too: DOMWrapper drives it like any field
    expect(new DOMWrapper(root).attributes('data-testid')).toBe('my-code')
    w.unmount()
  })
})

describe('TorCodeEditor: the Esc step (Esc twice from the code closes the dialog)', () => {
  const CODE = 'function key(result) {\n  return result\n}\n'

  /** the browser's `isContentEditable`, stood in from the attribute chain
   *  for one test (jsdom has neither the property nor contentEditable);
   *  whatever was there is put back */
  function standInContentEditable(): () => void {
    const read = (el: Element): boolean => {
      for (let n: Element | null = el; n; n = n.parentElement) {
        const ce = n.getAttribute('contenteditable')
        if (ce === 'false') return false
        if (ce === '' || ce === 'true' || ce === 'plaintext-only') return true
      }
      return false
    }
    const own = Object.getOwnPropertyDescriptor(HTMLElement.prototype, 'isContentEditable')
    Object.defineProperty(HTMLElement.prototype, 'isContentEditable', {
      configurable: true,
      get(this: HTMLElement) {
        return read(this)
      },
    })
    return () => {
      if (own) Object.defineProperty(HTMLElement.prototype, 'isContentEditable', own)
      else delete (HTMLElement.prototype as { isContentEditable?: unknown }).isContentEditable
    }
  }

  /** a real Esc from `target`: bubbling, cancelable, named the way
   *  CodeMirror's key map and the stack's capture listener both read it */
  const escOn = (target: Element): KeyboardEvent => {
    const e = new KeyboardEvent('keydown', { key: 'Escape', code: 'Escape', keyCode: 27, bubbles: true, cancelable: true })
    target.dispatchEvent(e)
    return e
  }

  const settle = (ms = 40): Promise<void> => new Promise((r) => setTimeout(r, ms))
  const active = (): Element | null => document.activeElement
  const dialogOpen = (): boolean => !!document.querySelector('[data-testid="dlg"]')
  const askShown = (): boolean => !!document.querySelector('[data-testid="tor-dialog-ask"]')

  /** the REAL dialog around the REAL editor, driven the way every host
   *  drives it: the v-model owns the close, the opener is the focus-return
   *  target; `dirty` arms the dialog's own guard */
  const host = (dirty: boolean) =>
    defineComponent({
      components: { TorDialog, TorCodeEditor },
      setup() {
        const open = ref(false)
        return { open, code: CODE, dirty }
      },
      template: `
        <button id="opener" type="button" @click="open = true">New detector</button>
        <TorDialog
          :open="open"
          title="New detector"
          transient
          :dirty="dirty ? () => true : undefined"
          data-testid="dlg"
          @update:open="(v) => (open = v)"
        >
          <TorCodeEditor :model-value="code" aria-label="Detector code" />
        </TorDialog>
      `,
    })

  async function openDialog(dirty: boolean) {
    const w = mount(host(dirty), { attachTo: document.body })
    await flushPromises()
    const opener = document.querySelector<HTMLElement>('#opener')!
    opener.focus()
    opener.click()
    await flushPromises()
    expect(dialogOpen(), 'the dialog opened').toBe(true)
    expect(openLayers(), 'the modal layer registered').toHaveLength(1)
    const view = EditorView.findFromDOM(document.querySelector('[data-testid="dlg"] .cm-editor') as HTMLElement)!
    return {
      w,
      opener,
      view,
      content: view.contentDOM,
      /** the editor's wrapper: THE ESC STEP'S FOCUS STOP */
      wrapper: view.contentDOM.closest('.tor-code') as HTMLElement,
    }
  }

  afterEach(async () => {
    // whatever a failed test left open: close (a dirty layer would ask,
    // so pop it outright afterwards, as the dialog's own suite does)
    for (const l of [...openLayers()]) l.close()
    await settle(200)
    for (const l of [...openLayers()]) popLayer(l)
    document.body.innerHTML = ''
  })

  it('jsdom has no isContentEditable: why the bug never showed here (the day jsdom grows it, the stand-in above is moot)', () => {
    expect('isContentEditable' in HTMLElement.prototype).toBe(false)
  })

  it('THE PIN: Esc twice from the code closes the dialog. The first Esc leaves it open, with focus out of the text', async () => {
    const restore = standInContentEditable()
    let w: ReturnType<typeof mount> | null = null
    try {
      const d = await openDialog(false)
      w = d.w
      const { opener, view, content, wrapper } = d

      // the caret is in the code: the document is a text entry WITH a value
      view.focus()
      await settle()
      expect(active()).toBe(content)
      expect(content.getAttribute('contenteditable')).toBe('true')
      expect(content.isContentEditable).toBe(true)
      // THE OPT-IN (the ds follow-up): the text wears the stack's one
      // exception — without it the stack would close the dialog on this Esc
      expect(content.hasAttribute(ESC_SELF_ATTR)).toBe(true)

      // ESC #1: the stack's filter law leaves the OPTED-IN text entry's Esc
      // alone; the editor's own step takes it and moves focus to the wrapper
      const e1 = escOn(content)
      expect(dialogOpen(), 'one Esc never closes').toBe(true)
      expect(active()).toBe(wrapper)
      expect(e1.defaultPrevented).toBe(true) // the step consumed it: no other handler acts on it
      expect(view.state.doc.toString()).toBe(CODE) // the text is never cleared: the step is not "clear"
      // the focus stop: reachable by the step only, and named like the textbox
      expect(wrapper.tabIndex).toBe(-1) // never a Tab stop
      expect(wrapper.getAttribute('role')).toBe('group')
      expect(wrapper.getAttribute('aria-label')).toBe('Detector code')
      expect(content.getAttribute('aria-label')).toBe('Detector code')

      // ESC #2: from the wrapper (no text entry) the stack closes the TOP layer
      const e2 = escOn(wrapper)
      expect(e2.defaultPrevented).toBe(true) // the stack's contract
      expect(askShown(), 'a clean dialog is not asked').toBe(false)
      // the 120ms exit fade owns the unmount and the pop (the dialog's contract)
      await settle(250)
      expect(dialogOpen(), 'two Escapes closed it').toBe(false)
      expect(openLayers()).toHaveLength(0)
      expect(active(), 'focus returned to the opener').toBe(opener)
    } finally {
      w?.unmount()
      restore()
    }
  })

  it('with text SELECTED the first Esc still steps out: the step wins over CodeMirror\'s own Escape binding (it would collapse the selection and eat the key)', async () => {
    const restore = standInContentEditable()
    let w: ReturnType<typeof mount> | null = null
    try {
      const d = await openDialog(false)
      w = d.w
      const { view, content, wrapper } = d
      view.focus()
      await settle()
      view.dispatch({ selection: { anchor: 0, head: view.state.doc.length } })
      expect(view.state.selection.main.empty).toBe(false)

      escOn(content)
      expect(active()).toBe(wrapper) // stepped out, not "selection collapsed"
      expect(view.state.selection.main.empty).toBe(false) // and the selection is still the author's
      expect(dialogOpen()).toBe(true)

      escOn(wrapper)
      await settle(250)
      expect(dialogOpen(), 'still two presses').toBe(false)
    } finally {
      w?.unmount()
      restore()
    }
  })

  it('a DIRTY dialog is ASKED on the second Esc, never closed silently (the guard still owns that Esc)', async () => {
    const restore = standInContentEditable()
    let w: ReturnType<typeof mount> | null = null
    try {
      const d = await openDialog(true)
      w = d.w
      escOn(d.content)
      expect(active()).toBe(d.wrapper)
      expect(askShown()).toBe(false) // the first Esc is the step, not the ask

      escOn(d.wrapper)
      await flushPromises()
      expect(askShown(), 'the inline ask').toBe(true)
      expect(dialogOpen(), 'asked, not closed').toBe(true)
      expect(openLayers()).toHaveLength(1)
      // Keep editing: the ask leaves, the dialog and its text stay
      ;(document.querySelector('[data-testid="tor-dialog-ask"] [data-ask-keep]') as HTMLElement).click()
      await flushPromises()
      expect(askShown()).toBe(false)
      expect(dialogOpen()).toBe(true)
    } finally {
      w?.unmount()
      restore()
    }
  })

  it('the step leaves the text untouched and reports the blur to the host (focus really left it)', async () => {
    const restore = standInContentEditable()
    let w: ReturnType<typeof mount> | null = null
    try {
      const l = pushLayer({ id: 'blur-dialog', modal: true, close: () => {} })
      w = mount(TorCodeEditor, { props: { modelValue: CODE }, attachTo: l.root })
      const view = viewOf(w)
      view.focus()
      // CodeMirror reports a focus change on its next tick (10ms): an
      // author presses Esc long after focusing, so the test waits too
      await settle()
      expect(w.emitted('focus')).toHaveLength(1)
      escOn(view.contentDOM)
      expect(active()).toBe(w.element)
      expect(w.emitted('update:modelValue')).toBeUndefined()
      await settle()
      expect(w.emitted('blur')).toHaveLength(1)
      w.unmount()
      w = null
      popLayer(l)
    } finally {
      w?.unmount()
      restore()
    }
  })

  it('an EMPTY document is the stack\'s from the first Esc (the filter law never held it): the editor does not even see that key', async () => {
    const restore = standInContentEditable()
    let w: ReturnType<typeof mount> | null = null
    try {
      // like a real dialog: the close starts here, the layer pops later
      const closed: string[] = []
      const l = pushLayer({ id: 'empty-dialog', modal: true, close: () => closed.push(l.id) })
      w = mount(TorCodeEditor, { props: { modelValue: '' }, attachTo: l.root })
      const view = viewOf(w)
      view.focus()
      await settle()
      expect(view.contentDOM.textContent).toBe('')

      const e = escOn(view.contentDOM)
      expect(closed).toEqual(['empty-dialog']) // one Esc closes: there is no value to step over
      expect(e.defaultPrevented).toBe(true) // the stack consumed it...
      expect(active()).toBe(view.contentDOM) // ...so CodeMirror ignored it: the step never ran
      expect(view.hasFocus).toBe(true)
      w.unmount()
      w = null
      popLayer(l)
    } finally {
      w?.unmount()
      restore()
    }
  })
})

/**
 * The detector editor's lint source (openspec add-js-detector-runtime,
 * Zone F): the client-side half of the server's law, so an author learns
 * before the round trip. It PARSES the code with Lezer (the same parser
 * that highlights it): nothing here evaluates a byte of it.
 *
 * Three families of diagnostic, every one a refusal the server would
 * answer (docs/guides/js-detectors.md, "When a script fails"):
 *
 *   1. SYNTAX: a Lezer error node. The server refuses to compile the
 *      script (compile_error).
 *   2. THE PURITY LAW: Date, Math.random, performance, Intl, WeakRef,
 *      FinalizationRegistry, eval and the Function constructors, the
 *      `with` statement (refused at compile: it can shadow the step
 *      counter). The server throws the moment one runs.
 *   3. THE CONTRACT: the script defines no global function `key`
 *      (no_key_function).
 *
 * Reading an error's `stack` is a WARNING (the server refuses it at run
 * time; statically a property named `stack` may be the author's own).
 *
 * ONE KNOWN LIMIT, stated rather than hidden: there is no scope analysis
 * here, so a LOCAL named like a refused global (`const Date = ...`,
 * `function key(eval)`) is flagged too. Rename the local; the names are
 * reserved inside a detector either way.
 *
 * THE SERVER'S OWN VERDICT, three ways in: a preview's structured
 * compileError (the message, the line and the column as three fields:
 * `compileErrorDiagnostic` pins it), a 400 whose message carries a
 * compile position ("(line N, column M)", the engine's CompileError text:
 * `compileDiagnostic(message, doc)` answers it, or null), and a
 * preview's firstError (the engine's text for a script that RAN and
 * failed: `runErrorText` reads its sentence and its throw site).
 */
import type { Diagnostic } from '@codemirror/lint'
import { parser } from '@lezer/javascript'

/** the globals a detector may not touch (the JS determinism layer) */
const REFUSED_GLOBALS = new Set(['Date', 'WeakRef', 'FinalizationRegistry', 'performance', 'Intl', 'eval'])

/** the string-compiling constructors (every function constructor) */
const CODE_CONSTRUCTORS = new Set(['Function', 'AsyncFunction', 'GeneratorFunction', 'AsyncGeneratorFunction'])

const REFUSED_MESSAGE = 'is not available in a detector: the same input must always give the same key.'
const DYNAMIC_CODE_MESSAGE = 'Dynamic code is refused: a detector is exactly the script that was saved.'
const WITH_MESSAGE = 'The with statement is refused in a detector: it can shadow the step counter.'
const NO_KEY_MESSAGE = 'The script defines no global function key. The server answers: the script defines no global function key(result).'
const KEY_NOT_FUNCTION = 'key must be a function: the server calls it once per failing result.'
const STACK_MESSAGE = 'An error\'s stack is refused in a detector: it holds line numbers and addresses that differ between runs.'

const err = (from: number, to: number, message: string): Diagnostic => ({ from, to: Math.max(to, from + 1), severity: 'error', message })
const warn = (from: number, to: number, message: string): Diagnostic => ({ from, to: Math.max(to, from + 1), severity: 'warning', message })

/** CodeMirror's document is line-based (LF): the editor's lint offsets are
 *  LF offsets, so the host's text is read through the same lens before
 *  any offset is mapped onto it (a stored CRLF script, before its first
 *  edit) */
export function toLf(text: string): string {
  return /\r/.test(text) ? text.replace(/\r\n?/g, '\n') : text
}

/** the 1-based line/column of a document offset (the engine's shape) */
export function lineColOf(doc: string, offset: number): { line: number; col: number } {
  const before = doc.slice(0, Math.max(0, Math.min(offset, doc.length)))
  const line = before.split('\n')
  return { line: line.length, col: (line.at(-1) ?? '').length + 1 }
}

/** the document offset of a 1-based line/column (clamped) */
export function offsetOfLineCol(doc: string, line: number, col: number): number {
  const lines = doc.split('\n')
  const index = Math.max(0, Math.min(line - 1, lines.length - 1))
  let at = 0
  for (let i = 0; i < index; i++) at += (lines[i] ?? '').length + 1
  return at + Math.max(0, Math.min(col - 1, (lines[index] ?? '').length))
}

/** THE SERVER'S CompileError TEXT: "… (line N, column M)". Null when the
 *  message carries no position or it falls outside the document. */
export function compilePosition(message: string): { line: number; col: number } | null {
  const m = /\(line (\d+), column (\d+)\)\s*$/.exec(message)
  if (!m) return null
  const line = Number(m[1])
  const col = Number(m[2])
  if (!Number.isFinite(line) || !Number.isFinite(col) || line < 1 || col < 1) return null
  return { line, col }
}

/** a server message as a diagnostic pinned to its position (the prose
 *  before the parenthetical position is the message) */
export function compileDiagnostic(message: string, text: string): Diagnostic | null {
  const pos = compilePosition(message)
  if (!pos) return null
  const at = offsetOfLineCol(toLf(text), pos.line, pos.col)
  return err(at, at, message.replace(/\s*\(line \d+, column \d+\)\s*$/, '').trim())
}

/** the wire's structured compile verdict (Preview.compileError: the
 *  engine's message and a 1-based line/column) as a diagnostic pinned to
 *  that position in `text`. The range runs from the position to the end of
 *  its line's last token (at least one character), so the wavy underline is
 *  visible. Null for a position outside the document or not 1-based. */
export function compileErrorDiagnostic(compileError: { message: string; line: number; column: number }, text: string): Diagnostic | null {
  const { line, column } = compileError
  if (!(line >= 1) || !(column >= 1)) return null
  const doc = toLf(text)
  // a line beyond the document is no position the author can jump to
  if (line > doc.split('\n').length) return null
  const from = offsetOfLineCol(doc, line, column)
  // the range runs to the end of the token at the position (one
  // character at least), so the wavy underline is visible
  const rest = doc.slice(from)
  const space = rest.search(/\s/)
  return err(from, from + Math.max(1, space === -1 ? rest.length : space), compileMessage(compileError))
}

/** the engine's compile message as a reader meets it: the prose alone —
 *  the goja position some compile rejections END with (" at detector:1:17")
 *  is dropped, because the line and column ride the wire beside it */
export function compileMessage(compileError: { message: string }): string {
  return compileError.message.replace(/\s+at \S+:\d+:\d+\s*$/, '').trim()
}

/** the engine's text for a script that RAN and failed (Preview.firstError;
 * internal/script/errors.go): the wire carries the engine's error verbatim,
 *
 *   detector script error (<kind>): <message>      (the script family)
 *   detector budget breach (<kind>): <message>      (the budget family)
 *
 * both optionally ending in goja's ONE short stack frame (runtime.go,
 * Exception.Error -> StackFrame.Write: `[<fn> (]detector:<line>:<col>(<pc>)[)]`;
 * the pc in parentheses is goja's own and means nothing to an author; the
 * server's interrupt reasons append the same frame, engine.go
 * `position()`):
 *
 *   TypeError: x is not a function at key (detector:3:17(11))
 *
 * The reader gets the engine's SENTENCE: the framing is the verdict's to
 * say ("The script failed on all 8 results"), and the throw site rides the
 * jump beside the quote, never the quote too. A text that is neither
 * framing (a bare breach with no message, the sandbox's own words) passes
 * through untouched: those are the operator's to read. The position is
 * 1-based like the wire's compileError; null when none was named. */
export type RunErrorText = { message: string; position: { line: number; col: number } | null }

/** the two framings errors.go defines, each with a message after it */
const ENGINE_FRAMING = /^detector (?:script error|budget breach) \([a-z_]+\): ?([\s\S]*)$/
/** goja's short stack frame at the END of the sentence (both shapes: a
 *  named function in parentheses, or the bare position). A function name
 *  has no spaces, so an " at " inside the engine's own words ("failed at
 *  the checkout") is never mistaken for the frame: only the LAST " at "
 *  can be followed by the frame's grammar. */
const GOJA_FRAME = / at (?:(\S+) \()?detector:(?<line>\d+):(?<col>\d+)(?:\(\d+\))?\)?\s*$/

export function runErrorText(raw: string): RunErrorText {
  const framed = ENGINE_FRAMING.exec(raw)
  const text = framed ? (framed[1] ?? '') : raw
  const at = GOJA_FRAME.exec(text)
  if (!at) return { message: text, position: null }
  const line = Number(at.groups?.line)
  const col = Number(at.groups?.col)
  // a position that is not real is no position (the engine's is 1-based)
  if (!(line >= 1) || !(col >= 1)) return { message: text, position: null }
  return { message: text.slice(0, at.index).trimEnd(), position: { line, col } }
}

/** the lint source: the document answers its diagnostics */
export function lintDetector(doc: string): Diagnostic[] {
  const out: Diagnostic[] = []
  let keyDeclared = false
  let keyIsFunction = false
  const tree = parser.parse(doc)
  let inFunction = 0

  tree.iterate({
    enter(cursor) {
      const node = cursor.node
      const name = cursor.name
      const text = doc.slice(cursor.from, cursor.to)
      // top-level is read BEFORE the function depth counts this node: a
      // top-level `function key` IS the declaration being tested
      const atTop = inFunction === 0
      if (cursor.type.isError) {
        const { line, col } = lineColOf(doc, cursor.from)
        out.push(err(cursor.from, cursor.to, `Syntax error (line ${line}, column ${col}): the server would refuse to compile this.`))
        return
      }
      if (name === 'FunctionDeclaration' || name === 'FunctionExpression' || name === 'ArrowFunction' || name === 'MethodDeclaration') inFunction++
      // THE CONTRACT: a top-level `key` that is a function (the declared
      // NAME is the node's text, never its type name)
      const declared = node.getChild('VariableDefinition')
      const declaredName = declared ? doc.slice(declared.from, declared.to) : ''
      if (atTop && name === 'FunctionDeclaration' && declaredName === 'key') {
        keyDeclared = true
        keyIsFunction = true
      }
      if (atTop && name === 'VariableDeclaration') {
        for (const def of node.getChildren('VariableDefinition')) {
          if (doc.slice(def.from, def.to) === 'key') {
            keyDeclared = true
            // VariableDefinition, Equals, then the value
            const value = def.nextSibling?.nextSibling
            if (value && (value.name === 'FunctionExpression' || value.name === 'ArrowFunction')) keyIsFunction = true
          }
        }
      }
      // THE PURITY LAW: `with` (compile-time on the server)
      if (name === 'WithStatement') out.push(err(cursor.from, Math.min(cursor.from + 4, cursor.to), WITH_MESSAGE))
      // THE PURITY LAW: refused globals (run-time on the server)
      if (name === 'VariableName' && REFUSED_GLOBALS.has(text)) out.push(err(cursor.from, cursor.to, `${text} ${REFUSED_MESSAGE}`))
      if (name === 'MemberExpression' && text === 'Math.random') out.push(err(cursor.from, cursor.to, `Math.random ${REFUSED_MESSAGE}`))
      if (name === 'NewExpression' || name === 'CallExpression') {
        const callee = node.getChild('VariableName')
        const calleeText = callee ? doc.slice(callee.from, callee.to) : ''
        if (callee && CODE_CONSTRUCTORS.has(calleeText)) out.push(err(callee.from, callee.to, DYNAMIC_CODE_MESSAGE))
      }
      if (name === 'MemberExpression') {
        const property = node.getChild('PropertyName')
        if (property && doc.slice(property.from, property.to) === 'stack') out.push(warn(property.from, property.to, STACK_MESSAGE))
      }
    },
    leave(cursor) {
      if (cursor.name === 'FunctionDeclaration' || cursor.name === 'FunctionExpression' || cursor.name === 'ArrowFunction' || cursor.name === 'MethodDeclaration') inFunction--
    },
  })

  if (doc.trim() === '') return out
  if (!keyDeclared) out.push(err(0, 0, NO_KEY_MESSAGE))
  else if (!keyIsFunction) out.push(err(0, 0, KEY_NOT_FUNCTION))
  return out
}

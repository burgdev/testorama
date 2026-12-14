/**
 * THE INVALID-FIELD LAW (add-ui-page-anatomy task 5, the anatomy's
 * closeout; the opus UI review of lane F, round 1, items 2 and 5, and its
 * round 2's ledger): ONE house rule paints a field its host marks invalid,
 * `aria-invalid`, in base.css; no component carries a copy of it. The
 * five Settings forms that each carried one (MetricsSettingsForm,
 * LinkTypesEditor, ReportDefaultsForm, RequirementsConfigForm,
 * CaseVersionLabelForm), each on its own input class, read the house
 * rule now, pixel for pixel; and the mark reaches the Naive select's
 * border layer (the detection policy's matching type, which carried the
 * mark with no paint).
 *
 * Pinned at source: jsdom computes no CSS, so the pins read the rule
 * where it lives and read every style block for a copy. The judgement
 * of what a copy IS, is a pure function with its own two-sided cases:
 * a rule whose selector ENDS in the attribute (the five forms' shape)
 * is a copy; a rule that composes the mark into a larger selector
 * (RegexField's box painting for its textarea) is a host's own and
 * passes; a comment quoting the shape is not a rule.
 */
import { describe, expect, it } from 'vitest'
import { readFileSync, readdirSync, statSync } from 'node:fs'
import { join } from 'node:path'

const WEB = join(import.meta.dirname, '..')
const BASE_CSS = join(WEB, 'src', 'styles', 'base.css')
const base = readFileSync(BASE_CSS, 'utf8')

/** comments stripped, so a quoted rule is not read as one */
const uncomment = (text: string): string =>
  text
    .replace(/\/\*[\s\S]*?\*\//g, '')
    .replace(/<!--[\s\S]*?-->/g, '')

/** a hand copy of the house rule: a rule whose selector ends in the
 *  aria-invalid attribute (with or without its value) and declares a
 *  border colour */
export function isHandCopy(css: string): boolean {
  return /\[aria-invalid(?:=['"]?true['"]?)?\]\s*\{[^}]*border(?:-color)?\s*:/.test(uncomment(css))
}

/** every .vue and .css file under src/ */
function styleSources(dir: string, out: string[] = []): string[] {
  for (const name of readdirSync(dir)) {
    const full = join(dir, name)
    if (statSync(full).isDirectory()) styleSources(full, out)
    else if (/\.(vue|css)$/.test(name)) out.push(full)
  }
  return out
}

describe('the invalid-field law (task 5): the house rule in base.css', () => {
  it('a text input or a native select marked aria-invalid wears the danger border', () => {
    expect(base).toMatch(
      /:is\(input:not\(\[type='checkbox'\]\):not\(\[type='radio'\]\), select\)\[aria-invalid='true'\]\s*\{\s*border-color:\s*var\(--color-intent-danger-text\);\s*\}/,
    )
  })

  it('the mark reaches the Naive select: its root carries aria-invalid, the border layer paints', () => {
    expect(base).toMatch(/\.n-select\[aria-invalid='true'\] \.n-base-selection__border,/)
  })

  it('FIX ROUND 1 (the opus UI review, P1-1): the rule reaches BOTH of Naive\'s layers on a select, the idle border and the state border (hover and focus), and the wrapper of an input or autocomplete whose INNER input carries the mark; each arm holds over Naive\'s own state colour', () => {
    const rule = /\.n-select\[aria-invalid='true'\] \.n-base-selection__border,[^{]*\{[^}]*\}/.exec(base)?.[0] ?? ''
    // the select's state border (Naive's hover and focus layer), not disabled: without :not(--disabled) Naive's own hover rule wins the specificity tie
    expect(rule).toContain(".n-select[aria-invalid='true'] .n-base-selection:not(.n-base-selection--disabled) .n-base-selection__state-border")
    // the input / autocomplete wrapper whose inner input is marked (input-props): the idle border and the state border; the textarea's element class is not .n-input__input-el, so RegexField stays out
    expect(rule).toContain(".n-input:not(.n-input--disabled):has(.n-input__input-el[aria-invalid='true']) :is(.n-input__border, .n-input__state-border)")
    expect(rule).toMatch(/border-color:\s*var\(--color-intent-danger-text\)/)
    expect(rule).not.toMatch(/!important/)
    expect(rule).not.toMatch(/textarea/)
  })

  it('no textarea in the selector (the one textarea marked invalid paints no border of its own: its box paints for it), and the rule carries no !important', () => {
    const rule = /:is\([^)]*select\)\[aria-invalid='true'\]\s*\{[^}]*\}/.exec(base)?.[0] ?? ''
    expect(rule).not.toMatch(/textarea/)
    expect(rule).not.toMatch(/!important/)
  })
})

describe('the invalid-field law (task 5): no hand copy anywhere else', () => {
  it('what a copy is, two-sided: the five forms\' shape is one; a host composing the mark into its own selector is not; a comment quoting the shape is not a rule', () => {
    // the five forms' shape (a copy): the attribute ends the selector
    for (const css of [
      ".in[aria-invalid='true'] {\n  border-color: var(--color-intent-danger-text);\n}\n",
      "input[aria-invalid='true'] {\n  border-color: var(--color-intent-danger-text);\n}\n",
      ".key-in[aria-invalid] { border: 1px solid var(--color-intent-danger-text) }",
    ]) {
      expect(isHandCopy(css)).toBe(true)
    }
    // a host's own composition (RegexField's box paints for its textarea): passes
    expect(isHandCopy(".rxf-box:has(.rxf-ta[aria-invalid='true']) .rxf-hl {\n  border-color: var(--color-intent-danger-text);\n}\n")).toBe(false)
    // a control marked invalid with some other property (a background wash): passes
    expect(isHandCopy(".x[aria-invalid='true'] { background: var(--tor-surface-card) }")).toBe(false)
    // a comment quoting the shape: not a rule
    expect(isHandCopy("/* was: .in[aria-invalid='true'] { border-color: var(--color-intent-danger-text); } */\n.in { border: 1px solid var(--color-border-default) }")).toBe(false)
    expect(isHandCopy("<!-- .in[aria-invalid='true'] { border-color: red } -->\n<div />")).toBe(false)
  })

  it('no .vue or .css file under src/ outside base.css carries a copy (the five Settings forms read the house rule)', () => {
    const copies = styleSources(join(WEB, 'src'))
      .filter((f) => f !== BASE_CSS)
      .filter((f) => isHandCopy(readFileSync(f, 'utf8')))
      .map((f) => f.slice(WEB.length + 1))
    expect(copies, 'hand copies of the house invalid-field rule (base.css, THE INVALID FIELD): remove them').toEqual([])
  })
})

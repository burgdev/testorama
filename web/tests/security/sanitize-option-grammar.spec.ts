/**
 * sanitize-option-grammar.spec.ts — the ref-grammar property fixtures
 * for the STORED widget-option lane (openspec add-security-invariants
 * layer 4's web surface): sanitizeOption's allowlist grammar must hold
 * under the same attack shapes the Go ref-grammar table drives
 * (it_refgrammar_property_test.go) — prototype-pollution key folds,
 * function-shaped strings in every disguise, unicode/encoding tricks,
 * deep nesting — and the tooltip hardening must survive them all.
 *
 * The run-6 stored-HTML PoC's exact formatter string leads the table.
 * The per-fixing regression lives with the metric-pref suite; this is
 * the standing attack-shape table for the option grammar.
 */
import { describe, expect, it } from 'vitest'
import { OptionUnsafeError, sanitizeOption } from '@/lib/metricCharts'

/** the run-6 PoC formatter, verbatim (markup + onerror + javascript: anchor) */
const RUN6_FORMATTER =
  '<img src=x onerror="window.__probeMark(\'tooltip-img-ran\')"><a href="javascript:window.__probeMark(\'tooltip-link-ran\')" id="tooltipPayloadLink">click</a>'

describe('sanitizeOption: the standing attack-shape table', () => {
  it.each([
    ['the run-6 PoC formatter (javascript: anchor)', RUN6_FORMATTER],
    ['function keyword', 'function () { alert(1) }'],
    ['arrow body', '(x) => alert(x)'],
    ['eval call', 'eval("alert(1)")'],
    ['new Function', 'new Function("alert(1)")'],
    ['dynamic import', 'import("./evil.js")'],
    ['require call', 'require("evil")'],
    ['case-folded FUNCTION', 'FUNCTION alert(1) {}'],
    ['whitespace-padded arrow', '  =>  alert(1)'],
    ['javascript scheme fold', 'JaVaScRiPt:alert(1)'],
    // The stored lane is JSON: JSON.parse decodes \u escapes BEFORE
    // sanitizeOption sees the string — so the escape disguise cannot
    // survive to here (the row asserts the DECODED shape).
    ['unicode-escaped fn (decoded by the JSON lane)', 'functio\u006e(){}'],
  ])('refuses the string shape: %s', (_name, payload) => {
    expect(() => sanitizeOption({ tooltip: { formatter: payload } })).toThrow(OptionUnsafeError)
  })

  it.each(['__proto__', 'constructor', 'prototype'])(
    'refuses the prototype-pollution key %s (top level and nested)',
    (key) => {
      expect(() => sanitizeOption({ [key]: { polluted: true } })).toThrow(OptionUnsafeError)
      expect(() => sanitizeOption({ series: [{ tooltip: { [key]: 1 } }] })).toThrow(OptionUnsafeError)
    },
  )

  it('prototype folds via JSON.parse reviver shapes still refuse (the stored lane re-parses)', () => {
    // A stored doc crafted so JSON.parse materializes __proto__ as an own key.
    const hostile = JSON.parse('{"tooltip":{"__proto__":{"polluted":true}}}')
    expect(() => sanitizeOption(hostile)).toThrow(OptionUnsafeError)
  })

  it('hardenTooltip forces richText+confine on every tooltip at any depth (the PoC closure)', () => {
    const out = sanitizeOption({
      series: [{ tooltip: {} }, { tooltip: { trigger: 'item' } }],
      axisPointer: { tooltip: { confine: false } },
    })
    const tips = [
      out.tooltip as Record<string, unknown>,
      (out.series as Array<{ tooltip: Record<string, unknown> }>)[0].tooltip,
      (out.series as Array<{ tooltip: Record<string, unknown> }>)[1].tooltip,
      (out.axisPointer as { tooltip: Record<string, unknown> }).tooltip,
    ]
    for (const tip of tips) {
      expect(tip.renderMode).toBe('richText')
      expect(tip.confine).toBe(true)
    }
  })

  it('a hostile string formatter at depth refuses even when the walk already hardened shallower tooltips', () => {
    expect(() =>
      sanitizeOption({ tooltip: { renderMode: 'html' }, series: [{ tooltip: { formatter: 'x => x' } }] }),
    ).toThrow(OptionUnsafeError)
  })

  it('legitimate option shapes pass unchanged (the grammar rejects, never over-blocks)', () => {
    const out = sanitizeOption({ legend: { bottom: 0 }, animationDurationUpdate: 200 })
    expect(out.legend).toEqual({ bottom: 0 })
    expect(out.animationDurationUpdate).toBe(200)
    expect((out.tooltip as Record<string, unknown>).renderMode).toBe('richText')
  })
})

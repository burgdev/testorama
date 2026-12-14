/**
 * The detection policy's touch targets, pinned at the source
 * (add-policy-picker polish, task 23): every button of the family wears
 * .tor-hit (the 44px hit band on a compact box), and the suggest-order
 * actions row keeps the room that stops the Naive select's own band
 * taking the overlap back at 640px and below.
 */
import { describe, expect, it } from 'vitest'
import { readdirSync, readFileSync } from 'node:fs'
import { join } from 'node:path'

const dir = join(import.meta.dirname, '..', 'src', 'components', 'settings')
const files = readdirSync(dir).filter((f) => /^DetectionPolicy.*\.vue$/.test(f))
const src = (f: string): string => readFileSync(join(dir, f), 'utf8')

describe('detection policy touch targets', () => {
  it('finds the components it scans (the scan cannot pass on an empty set)', () => {
    expect(files).toEqual(expect.arrayContaining(['DetectionPolicyActiveTypes.vue', 'DetectionPolicyChain.vue', 'DetectionPolicyForm.vue']))
  })

  it('every <button class="tor-btn ..."> carries tor-hit', () => {
    let seen = 0
    const bare: string[] = []
    for (const f of files) {
      for (const m of src(f).matchAll(/<button\b[^>]*>/g)) {
        const cls = /\bclass="([^"]*)"/.exec(m[0])?.[1] ?? ''
        if (!/\btor-btn\b/.test(cls)) continue
        seen++
        if (!/\btor-hit\b/.test(cls)) bare.push(`${f}: ${m[0].replace(/\s+/g, ' ').slice(0, 120)}`)
      }
    }
    // 16 since add-ui-page-anatomy task 4.F (design 10: the owner's
    // "Autosave"): the form's Save and Discard buttons left with the
    // pending state they stood for (18 before)
    expect(seen).toBeGreaterThanOrEqual(16)
    expect(bare).toEqual([])
  })

  it('the 640px .dpc-actions rule keeps its padding-block and margin-bottom (the Naive select band must not take the overlap)', () => {
    const css = src('DetectionPolicyChain.vue')
    // the sweep (fix-test-mechanics-batch item 1): the pin names the
    // rule under the tier's media — the old zone window read from the
    // media anchor to EOF and matched the declarations in ANY later
    // rule, inside the media or out
    const walkRules = (text: string, prelude: string): { selector: string; body: string }[] => {
      const out: { selector: string; body: string }[] = []
      const t = text.replace(/\/\*[\s\S]*?\*\//g, '')
      let i = 0
      while (i < t.length) {
        const open = t.indexOf('{', i)
        if (open === -1) break
        const selector = t.slice(i, open).trim()
        let depth = 1
        let j = open + 1
        while (j < t.length && depth > 0) {
          if (t[j] === '{') depth++
          else if (t[j] === '}') depth--
          j++
        }
        const body = t.slice(open + 1, j - 1)
        if (selector.startsWith('@')) out.push(...walkRules(body, `${prelude}${selector} `))
        else out.push({ selector: `${prelude}${selector}`, body })
        i = j
      }
      return out
    }
    const rules = walkRules(css.slice(css.indexOf('<style'), css.lastIndexOf('</style>')).replace(/<\/?style\b[^>]*>/g, ''), '')
    const mediaActions = rules.filter(
      (r) => r.selector.replace(/\s+/g, ' ').startsWith('@media (max-width: 640px) ') && r.selector.replace(/\s+/g, ' ').endsWith('.dpc-actions'),
    )
    expect(mediaActions, 'the .dpc-actions rule under the 640 media').toHaveLength(1)
    expect(mediaActions[0]!.body).toMatch(/padding-block:\s*10px/)
    expect(mediaActions[0]!.body).toMatch(/margin-bottom:\s*var\(--tor-space-2\)/)
  })
})

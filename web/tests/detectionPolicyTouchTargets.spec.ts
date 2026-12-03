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
    const media = css.slice(css.indexOf('@media (max-width: 640px)'))
    expect(media.startsWith('@media')).toBe(true)
    expect(media).toMatch(/\.dpc-actions\s*{[^}]*padding-block:\s*10px;/s)
    expect(media).toMatch(/\.dpc-actions\s*{[^}]*margin-bottom:\s*var\(--tor-space-2\);/s)
  })
})

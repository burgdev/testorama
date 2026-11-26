/* eslint-disable vue/one-component-per-file -- inline one-off test hosts: each case mounts its own tiny host component, a helper file per host would only hide the case from its assertions */
/**
 * The inline ask ("Discard changes? · Keep editing · Discard", §7.3's
 * dirty guard) and the button family it is built from — the opus UI
 * review of e9188f38 (fix round 1), pinned:
 *
 *  - P1-1  `.tor-btn.danger` has a GLOBAL rule in base.css beside its
 *          siblings. The asks carried `tor-btn danger` with no
 *          definition anywhere global (`.danger` lived only in scoped
 *          sheets), so the one destructive verb on the surface rendered
 *          as a browser-default button — Arial on UA grey, no danger
 *          intent — in the sheet AND in the dialog (which had always
 *          carried it).
 *  - P1-2  both actions of both asks wear the house hit extension
 *          (`tor-hit`, the 44px coarse-pointer floor), and coarse
 *          pointers part the verbs by a wider gap (measured at 390:
 *          keep 95×24, discard 68×24, 8px apart).
 *  - P1-3  the ask reads as a STOP: the danger family owns the strip
 *          (a tinted surface over the danger border), the label is
 *          primary ink at 600, and it rises in on the fast token (the
 *          owner's cap: at most 130ms) — a fade alone under reduced
 *          motion. ONE look for TorSheet and TorDialog: the shared
 *          rules live in base.css (`.tor-ask`), the primitives wear
 *          them.
 *
 * jsdom computes no styles, so the look is read from the source (the
 * browser evidence measures it); what the DOM can say — the classes the
 * real primitives render — is asserted through the real TorSheet and
 * TorDialog.
 */
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { flushPromises, mount } from '@vue/test-utils'
import { defineComponent } from 'vue'
import TorDialog from '@/components/ui/TorDialog.vue'
import TorSheet from '@/components/ui/TorSheet.vue'
import { openLayers, popLayer, setDirtyDiscardHook } from '@/components/ui/layers'

const webRoot = join(import.meta.dirname, '..', '..')
const base = (): string => readFileSync(join(webRoot, 'src', 'styles', 'base.css'), 'utf8')
/** declarations only: comments NAME tokens and laws; strip them */
const decls = (css: string): string => css.replace(/\/\*[^]*?\*\//g, '')

beforeEach(() => {
  document.body.innerHTML = '<div id="app"></div>'
})
afterEach(async () => {
  for (const l of [...openLayers()]) l.close()
  await new Promise((r) => setTimeout(r, 160))
  for (const l of [...openLayers()]) popLayer(l)
  setDirtyDiscardHook(null)
  document.body.innerHTML = ''
})

interface CssRule {
  /** the WHOLE selector list of the rule, trimmed (`.a,\n.b` stays one string) */
  selector: string
  body: string
  /** the enclosing @media condition(s), ` && `-joined ('' at top level) */
  media: string
}

/** a small CSS reader: every rule with its whole selector list, its body
 *  and its @media context (a selector that is merely the LAST line of a
 *  multi-selector rule is not a rule of its own) */
function rulesOf(css: string, media = ''): CssRule[] {
  const out: CssRule[] = []
  let selStart = 0
  let i = 0
  while (i < css.length) {
    const c = css[i]
    if (c === '{') {
      const selector = css.slice(selStart, i).trim()
      let depth = 1
      let j = i + 1
      while (j < css.length && depth > 0) {
        if (css[j] === '{') depth++
        else if (css[j] === '}') depth--
        j++
      }
      const inner = css.slice(i + 1, j - 1)
      if (selector.startsWith('@media')) {
        const cond = selector.replace(/^@media\s*/, '').trim()
        for (const r of rulesOf(inner, [media, cond].filter(Boolean).join(' && '))) out.push(r)
      } else {
        out.push({ selector, body: inner, media })
      }
      i = j
      selStart = j
    } else if (c === '}' || c === ';') {
      selStart = i + 1
      i++
    } else {
      i++
    }
  }
  return out
}

/** the body of the rule whose WHOLE selector list is `selector`, inside
 *  a media block whose condition contains `media` (any media when omitted) */
function ruleOf(css: string, selector: string, media?: string): string {
  return rulesOf(css).find((r) => r.selector === selector && (!media || r.media.includes(media)))?.body ?? ''
}

describe('the button family — every modifier has a GLOBAL rule (the UI review P1-1)', () => {
  it('primary, ghost, small AND danger are defined in base.css; danger is the ghost anatomy in the danger ink, tokens only', () => {
    const css = decls(base())
    for (const mod of ['primary', 'ghost', 'small']) expect(ruleOf(css, `.tor-btn.${mod}`), `.tor-btn.${mod}`).not.toBe('')
    const danger = ruleOf(css, '.tor-btn.danger')
    expect(danger, 'RED at e9188f38: no global .tor-btn.danger — the asks rendered a browser-default button').not.toBe('')
    // the house danger grammar (the scoped precedents' one ink)
    expect(danger).toMatch(/color:\s*var\(--color-intent-danger-text\)/)
    expect(danger).toMatch(/border:\s*1px solid var\(--color-intent-danger-border\)/)
    // tokens only — no raw colour, no var() hex fallback (L23), no raw motion (L10)
    // the family's own state selectors (hover/active never on a disabled verb)
    expect(ruleOf(css, '.tor-btn.danger:hover:not(:disabled)')).toMatch(/background:\s*var\(--color-intent-danger-bg-subtle-hover\)/)
    expect(ruleOf(css, '.tor-btn.danger:active:not(:disabled)')).toMatch(/background:\s*var\(--color-intent-danger-bg-subtle-active\)/)
    for (const sel of ['.tor-btn.danger', '.tor-btn.danger:hover:not(:disabled)', '.tor-btn.danger:active:not(:disabled)', '.tor-btn.danger:disabled']) {
      expect(ruleOf(css, sel), sel).not.toMatch(/#[0-9a-fA-F]{3,8}\b/)
    }
    // the anatomy is the family's (the shared block names danger beside primary and ghost)
    expect(ruleOf(css, '.tor-btn.primary,\n.tor-btn.ghost,\n.tor-btn.danger')).toContain('height: 28px')
  })

  it('every modifier either ask uses is a member of the family with a global rule (no verb in UA chrome, by construction)', () => {
    const css = decls(base())
    for (const [file, source] of [
      ['TorSheet.vue', readFileSync(join(webRoot, 'src', 'components', 'ui', 'TorSheet.vue'), 'utf8')],
      ['TorDialog.vue', readFileSync(join(webRoot, 'src', 'components', 'ui', 'TorDialog.vue'), 'utf8')],
    ]) {
      const ask = source.slice(source.indexOf('role="alertdialog"'))
      for (const m of ask.matchAll(/class="tor-btn ([a-z ]+)"/g)) {
        for (const mod of m[1]!.split(/\s+/)) {
          expect(ruleOf(css, `.tor-btn.${mod}`), `${file}: tor-btn ${mod} has a global rule`).not.toBe('')
        }
      }
    }
  })
})

describe('the inline ask — ONE look for the sheet and the dialog (the UI review P1-2, P1-3)', () => {
  it('THE STOP: the danger family owns the strip, the label is primary ink at 600, the entrance is the fast-token rise (a fade under reduced motion)', () => {
    const css = decls(base())
    const ask = ruleOf(css, '.tor-ask')
    expect(ask, 'RED at e9188f38: no shared .tor-ask — the strip was bg-raised with a default border and no entrance').not.toBe('')
    expect(ask).toMatch(/border-top:\s*1px solid var\(--color-intent-danger-border\)/)
    expect(ask).toMatch(/background:\s*var\(--color-intent-danger-bg-subtle\)/)
    expect(ask).toMatch(/color:\s*var\(--color-text-primary\)/)
    // the owner's cap: at most 130ms, the house easing (§6.1: --tor-motion-fast is 120ms)
    expect(ask).toMatch(/animation:\s*tor-rise-in var\(--tor-motion-fast\) var\(--tor-ease-out\)/)
    expect(ruleOf(css, '.tor-ask-text')).toMatch(/font-weight:\s*600/)
    // reduced motion: the fade preset on the same token (the tokens re-step it to the 80ms instant)
    expect(ruleOf(css, '.tor-ask', 'prefers-reduced-motion: reduce')).toMatch(/animation:\s*tor-fade-in var\(--tor-motion-fast\) var\(--tor-ease-out\)/)
    for (const sel of ['.tor-ask', '.tor-ask-text', '.tor-ask-actions']) {
      expect(ruleOf(css, sel), sel).not.toMatch(/#[0-9a-fA-F]{3,8}\b/)
      expect(ruleOf(css, sel), sel).not.toMatch(/opacity\s*:/) // L22
    }
  })

  it('THE HIT: both actions wear tor-hit, and coarse pointers part them by a wider gap', () => {
    const css = decls(base())
    expect(ruleOf(css, '.tor-ask-actions')).toMatch(/gap:\s*var\(--tor-space-2\)/) // fine pointers
    expect(ruleOf(css, '.tor-ask-actions', 'pointer: coarse')).toMatch(/gap:\s*var\(--tor-space-3\)/) // RED at e9188f38: 8px everywhere
    // and the bar hosts the hit inset on a coarse pointer
    expect(ruleOf(css, '.tor-ask', 'pointer: coarse')).toMatch(/padding-top:\s*var\(--tor-space-3\)/)
    for (const file of ['TorSheet.vue', 'TorDialog.vue']) {
      const source = readFileSync(join(webRoot, 'src', 'components', 'ui', file), 'utf8')
      const ask = source.slice(source.indexOf('role="alertdialog"'), source.indexOf('role="alertdialog"') + 1400)
      expect(ask, `${file}: Keep editing wears the hit extension`).toMatch(/class="tor-btn ghost small tor-hit"\s+data-ask-keep/)
      expect(ask, `${file}: Discard wears the hit extension and the danger verb`).toMatch(/class="tor-btn danger small tor-hit"\s+data-ask-discard/)
      // the shared strip: both wear .tor-ask (the primitives declare no look of their own for it)
      expect(source).toMatch(/class="tor-ask tor-(sheet|dlg)-ask"/)
    }
  })

  it('THE VERBS NEVER WRAP (found by the continuation\'s 390 shot): the actions keep their width and the LABEL gives — "Discard" must not break into "Discar/d" beside a long label', () => {
    const css = decls(base())
    expect(ruleOf(css, '.tor-ask-actions')).toMatch(/flex:\s*none/) // RED: the actions shrank under a long label
    expect(ruleOf(css, '.tor-ask-actions .tor-btn')).toMatch(/white-space:\s*nowrap/)
  })

  it('through the REAL primitives: the sheet\'s and the dialog\'s ask render the shared strip, the danger Discard and the hit targets', async () => {
    const esc = (): void => {
      window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }))
    }
    // TorSheet
    const sheet = mount(
      defineComponent({
        components: { TorSheet },
        data: () => ({ open: true, dirty: true }),
        template: `
        <div>
          <TorSheet url-key="sel" :open="open" title="Detail" :dirty="() => dirty" @close="open = false">
            <input data-testid="sheet-field">
          </TorSheet>
        </div>`,
      }),
      { attachTo: document.getElementById('app')! },
    )
    await flushPromises()
    ;(document.querySelector<HTMLInputElement>('[data-testid="sheet-field"]')!).focus()
    esc()
    await flushPromises()
    const sheetAsk = document.querySelector<HTMLElement>('[data-testid="tor-sheet-ask"]')!
    expect(sheetAsk).toBeTruthy()
    expect(sheetAsk.classList.contains('tor-ask')).toBe(true) // RED at e9188f38: only the scoped class
    const sheetDiscard = sheetAsk.querySelector<HTMLElement>('[data-ask-discard]')!
    expect(sheetDiscard.classList.contains('danger')).toBe(true)
    expect(sheetDiscard.classList.contains('tor-hit')).toBe(true)
    expect(sheetAsk.querySelector('[data-ask-keep]')!.classList.contains('tor-hit')).toBe(true)
    sheet.unmount()
    await new Promise((r) => setTimeout(r, 30))

    // TorDialog
    const dlg = mount(
      defineComponent({
        components: { TorDialog },
        data: () => ({ open: true }),
        template: `
        <div>
          <TorDialog v-model:open="open" title="Edit" transient :dirty="() => true" data-testid="dlg">
            <input data-testid="dlg-field">
          </TorDialog>
        </div>`,
      }),
      { attachTo: document.getElementById('app')! },
    )
    await flushPromises()
    ;(document.querySelector<HTMLInputElement>('[data-testid="dlg-field"]')!).focus()
    esc()
    await flushPromises()
    const dlgAsk = document.querySelector<HTMLElement>('[data-testid="tor-dialog-ask"]')!
    expect(dlgAsk).toBeTruthy()
    expect(dlgAsk.classList.contains('tor-ask')).toBe(true) // RED at e9188f38
    const dlgDiscard = dlgAsk.querySelector<HTMLElement>('[data-ask-discard]')!
    expect(dlgDiscard.classList.contains('danger')).toBe(true)
    expect(dlgDiscard.classList.contains('tor-hit')).toBe(true)
    expect(dlgAsk.querySelector('[data-ask-keep]')!.classList.contains('tor-hit')).toBe(true)
    ;(dlgAsk.querySelector<HTMLElement>('[data-ask-keep]')!).click() // decline: the dialog closes through unmount below
    await flushPromises()
    dlg.unmount()
  })
})

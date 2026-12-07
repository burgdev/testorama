/**
 * TorSheet's title is the host's to give (openspec
 * unify-defects-runs-anatomy, design 1 / M11; the design-system delta's
 * scenario "A sheet without a title").
 *
 * THE MOUNT (the askLook / exitRace precedent): a host template around the
 * real primitive; the layer stack's wiring is App.vue's and never ran
 * here, so the sheet's own fallback paths answer (the header's "THE
 * FALLBACK WINS"). jsdom cannot lay out: the bar's geometry is a source
 * pin; the rendered DOM pins what renders.
 */
import { describe, expect, it } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import TorSheet from '@/components/ui/TorSheet.vue'

const SRC = readFileSync(join(import.meta.dirname, '../../src/components/ui/TorSheet.vue'), 'utf8')

async function mountSheet(props: Record<string, unknown>, actions = '') {
  const host = mount(
    {
      components: { TorSheet },
      data: () => ({ open: true }),
      template: `<div><TorSheet :open="open" back-name="Defects" label="Defects overview" v-bind="sheetProps">${actions}<p class="payload">The overview</p></TorSheet></div>`,
      setup: () => ({ sheetProps: props }),
    },
    { attachTo: document.body },
  )
  await flushPromises()
  return host
}
const bar = () => document.querySelector('.tor-sheet-bar')

describe('TorSheet: the title is the host\'s to give', () => {
  it('given, the bar carries it as today', async () => {
    const host = await mountSheet({ title: 'Defect details' })
    expect(bar()!.querySelector('.tor-sheet-title')?.textContent).toBe('Defect details')
    expect(bar()!.classList).not.toContain('no-title')
    host.unmount()
  })

  it('withheld: no .tor-sheet-title renders, the bar reads "‹ Defects" and the slotted actions, and the dialog keeps the label as its accessible name', async () => {
    const host = await mountSheet({}, '<template #actions><button type="button" class="tor-btn ghost small">Next</button></template>')
    const b = bar()!
    expect(b.querySelector('.tor-sheet-title')).toBeNull()
    expect(b.classList).toContain('no-title')
    expect(b.querySelector('[data-testid="detail-sheet-back"]')!.textContent!.trim()).toBe('Defects')
    expect(b.querySelector('.tor-sheet-actions')!.textContent).toContain('Next')
    const dialog = document.querySelector('[role="dialog"]')
    expect(dialog).not.toBeNull()
    expect(dialog!.getAttribute('aria-label')).toBe('Defects overview')
    host.unmount()
  })

  it("the source pins: title is optional and the actions keep the bar's right without it (margin-left: auto)", () => {
    expect(SRC).toMatch(/title\?: string/)
    expect(SRC).toMatch(/v-if="title"\s+class="tor-sheet-title"/)
    const rule = /\.tor-sheet-bar\.no-title \.tor-sheet-actions\s*\{([^}]*)\}/.exec(SRC)?.[1] ?? ''
    expect(rule).toContain('margin-left: auto')
  })
})

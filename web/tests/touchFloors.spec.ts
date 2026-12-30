/**
 * The 44 px floor's source half (openspec fix-touch-floors; design
 * "Acceptance" U1, U2). jsdom computes no cascade and hit-tests nothing:
 * where a tap lands is the journey's (tests/journey/touch-floors.e2e.ts;
 * Settings and Preferences: touch-floors-settings.e2e.ts).
 * U1 pins WHERE the band is drawn, U2 the direction pair's role.
 */
import { afterEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { readdirSync, readFileSync } from 'node:fs'
import { join } from 'node:path'

vi.mock('@/api/client', () => ({ api: () => Promise.resolve({ data: [] }) }))

import RegistryLane from '@/components/defects/RegistryLane.vue'
import RunSortMenu from '@/components/runs/RunSortMenu.vue'
import type { RegistryChip } from '@/components/defects/registryRows'

const SRC = join(import.meta.dirname, '../src')

interface Rule {
  /** the at-rules around the rule, outermost first */
  at: string[]
  selectors: string[]
  body: string
}

/** every style rule of a sheet, with the at-rules it stands under */
function parse(css: string, at: string[] = [], out: Rule[] = []): Rule[] {
  let i = 0
  let head = 0
  while (i < css.length) {
    if (css[i] === ';') head = i + 1
    if (css[i] !== '{') {
      i++
      continue
    }
    const prelude = css.slice(head, i).trim()
    let depth = 1
    let j = i + 1
    for (; j < css.length && depth; j++) {
      if (css[j] === '{') depth++
      else if (css[j] === '}') depth--
    }
    const body = css.slice(i + 1, j - 1)
    if (/^@(media|supports|layer|container)/.test(prelude)) parse(body, [...at, prelude], out)
    else if (!prelude.startsWith('@')) out.push({ at, selectors: prelude.split(/,(?![^(]*\))/).map((s) => s.trim()), body })
    i = j
    head = j
  }
  return out
}

const plain = (css: string): string => css.replace(/\/\*[\s\S]*?\*\//g, '')

/** every stylesheet of the app: the .css files and the SFCs' style blocks */
function sheets(dir = SRC): { file: string; rules: Rule[] }[] {
  return readdirSync(dir, { withFileTypes: true }).flatMap((entry) => {
    const path = join(dir, entry.name)
    if (entry.isDirectory()) return sheets(path)
    if (path.endsWith('.css')) return [{ file: path.slice(SRC.length + 1), rules: parse(plain(readFileSync(path, 'utf8'))) }]
    if (!path.endsWith('.vue')) return []
    const styles = [...readFileSync(path, 'utf8').matchAll(/<style[^>]*>([\s\S]*?)<\/style>/g)].map((m) => m[1]!)
    return [{ file: path.slice(SRC.length + 1), rules: parse(plain(styles.join('\n'))) }]
  })
}

const BASE = parse(plain(readFileSync(join(SRC, 'styles/base.css'), 'utf8')))
const COARSE = '@media (pointer: coarse)'
const FAMILY = ['.tor-hit', '.tor-hit-square', '.tor-btn', '.tor-verb']
const BAND = 'calc(50% - 22px)'

/** the rules drawing a 44 px pseudo-element on `cls` itself */
const bandsOf = (cls: string): Rule[] => BASE.filter((r) => r.selectors.includes(`${cls}::before`) && r.body.includes(BAND))

describe('U1: the class and the family draw the band under a coarse pointer, and nowhere else', () => {
  it.each(FAMILY)('%s', (cls) => {
    const bands = bandsOf(cls)
    expect(bands.length, `${cls}::before draws the band`).toBeGreaterThan(0)
    for (const r of bands) expect(r.at, `${cls}: only under a coarse pointer`).toEqual([COARSE])
    // the band's containing block is the control itself
    const anchored = BASE.filter((r) => r.at.join() === COARSE && r.selectors.includes(cls) && /position:\s*relative/.test(r.body))
    expect(anchored.length, `${cls} is the band's containing block`).toBeGreaterThan(0)
  })

  it('the square takes both axes, and wins over the family\'s band', () => {
    const square = bandsOf('.tor-hit-square')
    expect(square).toHaveLength(1)
    expect(square[0]!.body).toMatch(/inset:\s*calc\(50% - 22px\)\s*;/)
    // equal specificity: the later rule wins
    const at = (cls: string): number => BASE.indexOf(bandsOf(cls)[0]!)
    expect(at('.tor-hit-square')).toBeGreaterThan(at('.tor-btn'))
  })

  it('no source gives a .tor-btn or a .tor-verb a ::before of its own', () => {
    const own: string[] = []
    for (const sheet of sheets()) {
      for (const rule of sheet.rules) {
        for (const sel of rule.selectors) {
          if (!/\.tor-(btn|verb)\b[^\s>+~]*::?before/.test(sel)) continue
          if (sheet.file === 'styles/base.css' && rule.body.includes(BAND)) continue
          own.push(`${sheet.file}: ${sel}`)
        }
      }
    }
    expect(own).toEqual([])
  })
})

describe('U2: the direction pair is two menu choices, one of them checked', () => {
  afterEach(() => {
    document.body.innerHTML = ''
  })

  function pair(prefix: string): void {
    const items = [...document.querySelectorAll(`[data-testid^="${prefix}"]`)]
    expect(items.map((e) => e.getAttribute('data-testid'))).toEqual([`${prefix}desc`, `${prefix}asc`])
    expect(items.map((e) => e.getAttribute('role'))).toEqual(['menuitemradio', 'menuitemradio'])
    expect(items.map((e) => e.getAttribute('aria-checked'))).toEqual(['true', 'false'])
    expect(items.map((e) => e.getAttribute('aria-pressed'))).toEqual([null, null])
  }

  it('Test runs', async () => {
    const w = mount(RunSortMenu, { attachTo: document.body, props: { order: 'created:desc' } })
    await w.find('[data-testid="testrun-sort-trigger"]').trigger('click')
    await flushPromises()
    pair('sort-dir-')
    w.unmount()
  })

  it('Defects', async () => {
    const pinia = createPinia()
    setActivePinia(pinia)
    const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/:any(.*)*', component: { template: '<div />' } }] })
    const w = mount(RegistryLane, {
      attachTo: document.body,
      global: { plugins: [pinia, router] },
      props: {
        project: 'p1',
        rows: [],
        chips: new Set<RegistryChip>(),
        chipCounts: { open: 0, closed: 0, queue: 0, dismissed: 0, muted: 0 },
        totalCount: 0,
        pageTotals: { open: 0, closed: 0, queue: 0, muted: 0, shownOpen: 0, shownClosed: 0, shownQueue: 0, shownMuted: 0 },
        search: '',
        filter: '',
        filterError: '',
        cat: '',
        override: false,
        sortKey: 'updated',
        sortDir: 'desc',
        selectedIds: new Set<string>(),
        selectedRowId: '',
        cursorId: '',
        acting: '',
        allShownSelected: false,
        bulkMuteCases: null,
        bulkMuteLoading: false,
        view: 'list',
        timelines: {},
      },
    })
    await flushPromises()
    await w.find('[data-testid="registry-sort"]').trigger('click')
    await flushPromises()
    pair('registry-sort-dir-')
    w.unmount()
  })
})

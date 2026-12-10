/**
 * THE REGISTRY ROW'S NAME IS ITS VISIBLE TEXT (openspec
 * fix-registry-row-name-mismatch; web-ui-defects "The registry row's name
 * is its visible text"): the unit pins.
 *
 * jsdom computes no accessible name, so each pin reads the STRUCTURE the
 * name is computed from: the treeitem's aria-labelledby and the elements it
 * names, the text nodes between them (the rule's reader concatenates text
 * nodes with no separator of its own), and the clipped-fact marks. The
 * computed pins (Chromium's name itself, axe's rule) ride the journey:
 * registry-row-name.e2e.ts.
 *
 * THE FINDING (the change's design 1, measured on the tip): the treeitem's
 * name was NOT the row's aria-label ("SUG-…, Suggested, 1×, <title>").
 * TorListRow's root binds aria-labelledby over its PARTS (the status part
 * holding the bulk checkbox, the title part holding the open verb), which
 * outranks an aria-label; so the name as the accessibility tree computed it
 * read "Select <title> Suggested SUG-… fingerprint suggestion Suggested ·1×
 * ·seen … <title> SUG-…, Suggested, 1×, <title>", and axe's
 * `label-content-name-mismatch` (serious, WCAG 2.5.3) fired on every
 * registry row and every group head.
 *
 * THE RULING (design 3): the treeitem's name comes from the row's OWN text
 * parts by aria-labelledby, in DOM order (the id chip, the kind chip, the
 * facts, the title, the override or fallback chip, each that renders); the
 * treeitem carries no aria-label; the bulk checkbox and the open verb stay
 * outside the name (a control's name is not a fact), each keeping its own;
 * the visible text tokenizes as the name reads (no two name parts glue at
 * their seam); a fact the one-line facts box clips leaves the name too,
 * MEASURED (never by the viewport alone: which facts fit depends on the
 * content and the lane's width).
 *
 * THE TOKENIZER is axe's own in this file's words (axe-core 4.14.1, the
 * rule's): NFKD, then whitespace and every punctuation or symbol run
 * separate words. Two parts GLUE when the last word of the one and the
 * first of the other merge once the DOM's own separators are counted. No
 * separator is needed between two facts: they are one name part, and a
 * seam inside a part glues on both sides alike (design R2).
 *
 * ON THE TIP: eleven of these thirteen cells red; the two greens are the
 * unchanged law (the open verb) and the no-observer cell. The mutants each
 * pin reds are the change's design 4.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type DOMWrapper } from '@vue/test-utils'
import { nextTick } from 'vue'
import RegistryRow from '@/components/defects/RegistryRow.vue'
import type { UnifiedRow } from '@/components/defects/registryRows'
import type { Mute, TriageSuggestion } from '@/api/types'
import type { SignatureDefect } from '@/components/defects/signature'

vi.mock('@/api/client', () => ({ api: vi.fn() }))

const now = Date.now()

// ── the fixtures: one row of every kind the list anatomy renders ─────────
// the ids read in the ULID display law's short form (prefix + the last 7)

const SUG = 'sug_01M9EDQHC9Y25AD3EXECW4TR42' // SUG-CW4TR42
const DFC = 'dfc_01M9EDQHPDFE1NY4KGP5TTJSGR' // DFC-5TTJSGR
const OVR = 'dfc_01M9EEWSFJ6C9H2CXB8WT6280F' // DFC-WT6280F
const CASE = 'c2b4886c3fd059a7bb02d5771' // CASE-02D5771

const suggestion: UnifiedRow = {
  kind: 'queue',
  id: SUG,
  suggestion: {
    id: SUG,
    projectId: 'p1',
    kind: 'fingerprint',
    state: 'open',
    occurrences: 3,
    firstSeenAt: now - 3_600_000,
    lastSeenAt: now - 60_000,
    category: 'product',
    sampleStatus: 'failed',
    sampleMessage: 'expected 200, got 500',
    caseId: 'c1',
    resultId: 'r1',
  } as unknown as TriageSuggestion,
}

function defect(id: string, title: string, over: Partial<SignatureDefect> = {}): UnifiedRow {
  return {
    kind: 'defect',
    id,
    defect: {
      id,
      projectId: 'p1',
      title,
      state: 'new',
      category: 'test',
      createdBy: 'tester',
      createdAt: now - 100_000,
      updatedAt: now - 10_000,
      occurrences: 0,
      ...over,
    } as unknown as SignatureDefect,
  }
}
const plainDefect = defect(DFC, 'journey-new-defect: the second group')
const OVERRIDE_TITLE = 'Checkout totals drift on rounded carts'
const overrideDefect = defect(OVR, OVERRIDE_TITLE, {
  state: 'known',
  category: 'product',
  occurrences: 1,
  lastOccurrenceAt: now - 20_000,
  caseCount: 1,
  matchSource: 'override',
})

function mute(id: string, caseName: string, reason: string): UnifiedRow {
  return {
    kind: 'mute',
    id,
    mute: { id, projectId: 'p1', caseId: CASE, caseName, reason, createdAt: now - 60_000, createdBy: 'tester' } as unknown as Mute,
  }
}
const namedMute = mute('mute-1', 'Checkout flow', 'flaky locator')
/** the one kind whose FIRST name part is the facts: no chip renders (a mute's badge is its case's, and only beside a case name); its title is the case badge */
const namelessMute = mute('mute-2', '', 'waiting for the device farm fix')

const ROWS: Record<string, UnifiedRow> = {
  suggestion,
  'a defect (no kind chip)': plainDefect,
  'a defect with the override chip': overrideDefect,
  'a named mute': namedMute,
}

// ── the readers ─────────────────────────────────────────────────────────

/** axe's tokenizer: NFKD, then whitespace and every punctuation or symbol run separate words */
const tokens = (s: string) => s.normalize('NFKD').split(/[\s\p{P}\p{S}]+/u).filter(Boolean)

/** the row's text parts, the name's sources, in DOM order */
const NAME_PARTS = ['.idc', '.kind', '.facts', '.dname', '.ovr'] as const
const partName = (el: Element) => NAME_PARTS.find((s) => el.matches(s))?.slice(1) ?? el.tagName.toLowerCase()

/** every error Vue's handler receives while a row is mounted: a cell asserts none did */
const errors: unknown[] = []

function mountRow(row: UnifiedRow) {
  return mount(RegistryRow, {
    props: { row, mode: 'list', selected: false, current: false, cursor: false, acting: '', timelines: {} },
    global: { config: { errorHandler: (e: unknown) => void errors.push(e) } },
    attachTo: document.body,
  })
}
type RowWrapper = ReturnType<typeof mountRow>

function treeitem(w: RowWrapper): DOMWrapper<Element> {
  const li = w.find('li[role="treeitem"]')
  expect(li.exists(), 'the list anatomy renders the treeitem').toBe(true)
  return li
}

/** the elements the treeitem's aria-labelledby names, in its order; each must exist inside the row */
function nameRefs(li: DOMWrapper<Element>): Element[] {
  const ids = (li.attributes('aria-labelledby') ?? '').split(/\s+/).filter(Boolean)
  expect(ids.length, 'the treeitem carries a non-empty aria-labelledby').toBeGreaterThan(0)
  return ids.map((id) => {
    const el = li.find(`[id="${id}"]`)
    expect(el.exists(), `the aria-labelledby id "${id}" names an element inside the row`).toBe(true)
    return el.element
  })
}

/** the text between two name parts as the rule's reader sees it: every text node between them in document order, except an svg's (a title with no box is no visible text) and that of an EMPTY part of the primitive (a box with no content is hidden for axe: its whitespace separates nothing) */
function textBetween(li: DOMWrapper<Element>, a: Element, b: Element): string {
  let out = ''
  const walker = document.createTreeWalker(li.element, NodeFilter.SHOW_TEXT)
  for (let n = walker.nextNode(); n; n = walker.nextNode()) {
    if (!(a.compareDocumentPosition(n) & Node.DOCUMENT_POSITION_FOLLOWING)) continue
    if (!(b.compareDocumentPosition(n) & Node.DOCUMENT_POSITION_PRECEDING)) continue
    const parent = n.parentElement
    if (parent?.closest('svg')) continue
    const part = parent?.closest('.tor-list-row-part')
    if (part && !part.textContent?.trim()) continue
    out += n.nodeValue
  }
  return out
}

/** the seams that glue: for each adjacent pair of name parts, the words at the seam merge once the DOM's own separators are counted (axe's comparison: the visible tokens must be a run of the name's) */
function gluedJunctions(li: DOMWrapper<Element>, refs: Element[]): string[] {
  const out: string[] = []
  for (let i = 0; i + 1 < refs.length; i++) {
    const a = refs[i]!.textContent ?? ''
    const between = textBetween(li, refs[i]!, refs[i + 1]!)
    const b = refs[i + 1]!.textContent ?? ''
    const ta = tokens(a + between)
    const tb = tokens(b)
    if (!ta.length || !tb.length) continue
    const merged = tokens(a + between + b)
    const apart = merged.length === ta.length + tb.length && merged.every((t, k) => t === (k < ta.length ? ta[k] : tb[k - ta.length]))
    if (!apart) out.push(`${partName(refs[i]!)} → ${partName(refs[i + 1]!)} ("${ta.at(-1)}${tb[0]}")`)
  }
  return out
}

// ── the clipped facts: a capturing ResizeObserver, the geometry by hand ──

let observers: Array<() => void> = []
const fireObservers = () => observers.forEach((cb) => cb())
class CapturingObserver {
  constructor(cb: () => void) {
    observers.push(cb)
  }
  observe() {}
  unobserve() {}
  disconnect() {}
}

/** jsdom lays nothing out: the geometry is written per element (each entry an element and its box's bottom in px; the top is 0, so the bottom is the height, and 0 is NO box: a fact the lane's container query dropped) */
function lay(boxes: Array<[Element, number]>) {
  const rect = (bottom: number) =>
    ({ bottom, top: 0, left: 0, right: 0, width: 0, height: Math.max(0, bottom), x: 0, y: 0, toJSON: () => ({}) }) as DOMRect
  for (const [el, bottom] of boxes) el.getBoundingClientRect = () => rect(bottom)
}
/** the clipped-fact mark on every fact, in order (null: unmarked) */
const marks = (li: DOMWrapper<Element>) => li.findAll('.fact').map((f) => f.attributes('aria-hidden') ?? null)

beforeEach(() => {
  observers = []
  errors.length = 0
  vi.stubGlobal('ResizeObserver', CapturingObserver)
})

afterEach(() => {
  // nothing threw while a row was mounted or re-measured
  expect(errors, 'errors that reached the app handler').toEqual([])
  vi.unstubAllGlobals()
  document.body.innerHTML = ''
})

// ── the pins ────────────────────────────────────────────────────────────

describe('the registry row’s name is its visible text (fix-registry-row-name-mismatch)', () => {
  for (const [label, row] of Object.entries(ROWS)) {
    it(`THE SOURCE (${label}): the treeitem is labelled by the row’s own text parts in DOM order and carries no aria-label`, async () => {
      const w = mountRow(row)
      const li = treeitem(w)
      expect(li.attributes('aria-label'), 'the treeitem carries no aria-label: under a labelledby it is dead (the tip’s defect)').toBeUndefined()
      const refs = nameRefs(li)
      const rendered = li.findAll(NAME_PARTS.join(', ')).map((r) => partName(r.element))
      expect(rendered.length, 'the row renders at least one text part').toBeGreaterThan(0)
      expect(refs.map(partName), 'the name parts, in DOM order').toEqual(rendered)
      if (row === overrideDefect) {
        // the FALLBACK chip wears the same id: the name's last part follows whichever chip renders
        await w.setProps({ row: defect(OVR, OVERRIDE_TITLE, { matchSource: 'fallback' }) })
        expect(treeitem(w).find('.ovr.fb').text()).toBe('fallback')
        expect(nameRefs(treeitem(w)).map(partName)).toEqual(['idc', 'facts', 'dname', 'ovr'])
      }
      if (row === namedMute) {
        // the NAMELESS mute: no chip renders, so the facts lead the name and the case badge is the title
        await w.setProps({ row: namelessMute })
        const bare = treeitem(w)
        expect(bare.findAll('.idc'), 'a nameless mute renders no id chip').toHaveLength(0)
        expect(nameRefs(bare).map(partName)).toEqual(['facts', 'dname'])
        expect(bare.find('.dname').text()).toBe('CASE-02D5771')
      }
      w.unmount()
    })
  }

  for (const [label, row] of Object.entries(ROWS)) {
    it(`THE TOKENS (${label}): the visible text tokenizes as the name reads (no two name parts glue)`, async () => {
      const w = mountRow(row)
      expect(gluedJunctions(treeitem(w), nameRefs(treeitem(w))), 'the seams that glue (the rule reads "…suggestionSuggested…" where the name reads two words)').toEqual([])
      if (row === namedMute) {
        await w.setProps({ row: namelessMute })
        expect(gluedJunctions(treeitem(w), nameRefs(treeitem(w))), 'the nameless mute’s seams').toEqual([])
      }
      w.unmount()
    })
  }

  it('NO CONTROL IN THE NAME: the bulk checkbox and the open verb sit outside every name part, each keeping its own name', () => {
    const w = mountRow(suggestion)
    const li = treeitem(w)
    const refs = nameRefs(li)
    for (const el of refs) {
      expect(el.querySelector('button, input, select, textarea, a[href], [aria-label], [aria-labelledby]'), `a control or a named element inside the name part .${partName(el)}`).toBeNull()
    }
    // the controls themselves stay, each with its name
    expect(li.find('input.checkbox').attributes('aria-label')).toBe('Select expected 200, got 500')
    expect(li.find('button.dopen').attributes('aria-label')).toBe('SUG-CW4TR42, Suggested, 3×, expected 200, got 500')
    // the glyph's word and the checkbox's label lead no name: the id chip does
    expect(partName(refs[0]!)).toBe('idc')
    w.unmount()
  })

  it('THE OPEN VERB: its compact name stays (the id chip, the state word, the count, the title), with the row’s tooltip', () => {
    const w = mountRow(plainDefect)
    const verb = treeitem(w).find('button.dopen')
    expect(verb.attributes('aria-label')).toBe('DFC-5TTJSGR, New, 0×, journey-new-defect: the second group')
    // the relative times are matched by shape, never typed
    expect(verb.attributes('title')).toMatch(/^journey-new-defect: the second group · 0× · updated .+ ago · test$/)
    w.unmount()
  })

  it('CLIPPED FACTS: a fact the one-line box clips is aria-hidden (out of the name) and a fact inside is not; a resize re-measures both ways; a fact with no box is never marked', async () => {
    const w = mountRow(suggestion)
    const li = treeitem(w)
    const box = li.find('.facts').element
    const facts = li.findAll('.fact').map((f) => f.element)
    expect(facts.length).toBeGreaterThanOrEqual(3)
    // line one holds the state word and the count; the rest wrapped below the box
    lay([[box, 20], ...facts.map((f, i) => [f, i < 2 ? 16 : 34] as [Element, number])])
    fireObservers()
    await nextTick()
    expect(marks(li).slice(0, 3), 'the wrapped facts are hidden from the name; the first line is not').toEqual([null, null, 'true'])
    // the box grows: every fact back inside, its mark gone
    lay([[box, 40]])
    fireObservers()
    await nextTick()
    expect(marks(li), 'a resized box re-measures: nothing hidden once every fact is inside').toEqual(facts.map(() => null))
    // the box shrinks again: the wrapped facts leave the name again
    lay([[box, 18]])
    fireObservers()
    await nextTick()
    expect(marks(li)).toEqual(facts.map((_, i) => (i < 2 ? null : 'true')))
    // a fact with NO box (a category the lane's container query dropped) is
    // never marked, even with the row scrolled out of view above the
    // viewport, where its empty box lies "below" the edge
    lay([[box, -500], ...facts.map((f, i) => [f, i < 2 ? -516 : 0] as [Element, number])])
    fireObservers()
    await nextTick()
    expect(marks(li)).toEqual(facts.map(() => null))
    w.unmount()
  })

  it('CLIPPED FACTS: a facts change re-measures without a resize (the observer stays silent)', async () => {
    const w = mountRow(plainDefect)
    const li = treeitem(w)
    const box = li.find('.facts').element
    const facts = li.findAll('.fact').map((f) => f.element)
    expect(facts.length, 'the fixture carries the category as its fourth fact').toBe(4)
    // mounted inside: nothing hidden
    lay([[box, 20], ...facts.map((f) => [f, 16] as [Element, number])])
    fireObservers()
    await nextTick()
    expect(marks(li)).toEqual([null, null, null, null])
    // the same elements now read below the box's edge (longer texts would wrap) and the content changes: nothing fires the observer; the watch re-measures
    lay([[box, 20], ...facts.map((f, i) => [f, i < 2 ? 16 : 34] as [Element, number])])
    await w.setProps({ row: defect(DFC, 'journey-new-defect: the second group', { category: 'assert' }) })
    await nextTick()
    expect(li.findAll('.fact').every((f, i) => f.element === facts[i]), 'the same elements, patched').toBe(true)
    expect(li.findAll('.fact')[3]!.text(), 'the content did change').toBe('assert')
    expect(marks(li), 'the re-measure on the content change hides the facts that now wrap').toEqual([null, null, 'true', 'true'])
    w.unmount()
  })

  it('NO OBSERVER, NO HIDDEN FACT: where ResizeObserver does not exist the row hides nothing and throws nothing', async () => {
    vi.stubGlobal('ResizeObserver', undefined)
    const w = mountRow(suggestion)
    await flushPromises()
    expect(marks(treeitem(w))).toEqual(treeitem(w).findAll('.fact').map(() => null))
    w.unmount()
  })
})

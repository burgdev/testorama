/**
 * THE MEMBERSHIP WIRE OF THE SETTINGS' FILTER GROUPS (openspec
 * fix-filter-group-membership-persist, web-ui-settings "Grouped saved
 * filters").
 *
 * THE FINDING (measured on the tip through the public API): the Settings'
 * Filters section assigned a saved filter to a filter group by PUTting
 * `groupId` (the SCOPE group's wire field, validated against the
 * user-management groups and cleared outside scope=group): the server
 * answered 200 and stored nothing, and the editor painted the chip from its
 * own guess, so the membership never persisted since the editor's wire was
 * born (2026-11-04). THE LAW: the membership is the group's NAME (`group`:
 * saved_filters.group_name, which a rename follows and a delete clears);
 * the chip is the SERVER's row, never a local guess; a success note is
 * spoken only when the write's answer carries the membership ASKED FOR: the
 * group's name after an assign, a row carrying no group after an unassign.
 *
 * THE SERVER STUB stores only what the real server stores: a `group` in the
 * body. It can also answer a write 200 without storing it (`drop`: the
 * tip's road), refuse one (`refuse`), answer an unassign with the group
 * still on the row (`keep`), or answer with no row at all (`norow`).
 * ON THE TIP (design 4): RED at W1, W1b, W1c, W2, W2b and W3; GREEN at W4
 * and W5 (guards). The floor's source pin (F-unit) is RED before the
 * floor lands (task 3.1): jsdom matches no pointer media, so the floor is
 * read off the component's own style block here and measured for real by
 * the journey (settings-filter-group-membership.e2e.ts).
 */
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createPinia, setActivePinia, type Pinia } from 'pinia'
import { NSelect } from 'naive-ui'
import { useAuthStore } from '@/stores/auth'
import type { SavedFilter } from '@/api/types'
import { drainToasts, toastsOf } from './helpers/stableFact'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
}))

const FilterGroupsEditor = (await import('@/components/settings/FilterGroupsEditor.vue')).default

type Row = SavedFilter
const GROUPS = [
  { id: 'g1', projectId: 'demo', name: 'Regression', position: 0, createdAt: 1, updatedAt: 1 },
  { id: 'g2', projectId: 'demo', name: 'Nightly', position: 1, createdAt: 2, updatedAt: 2 },
]
const row = (id: string, name: string, extra: Partial<Row> = {}): Row => ({
  id, projectId: 'demo', name, filter: 'status==passed', favorite: false, scope: 'project', createdAt: 1, updatedAt: 1, ...extra,
})

type Mode = 'store' | 'drop' | 'refuse' | 'keep' | 'norow'

/** the server's world: the stored rows, what each write stores (a `group` alone), and its other answers:
 *  `drop` answers 200 without storing (the tip's road for a scope group), `refuse` answers 403,
 *  `keep` stores an assign but answers an unassign with the group still on the row, `norow`
 *  answers 200 with no row on it (an answer the real server cannot produce; the law names it) */
function server(stored: Row[], mode: Mode = 'store') {
  const writes: { path: string; body: Record<string, unknown> }[] = []
  apiMock.mockImplementation((path: string, init?: { method?: string; body?: unknown }) => {
    const method = init?.method ?? 'GET'
    if (path.endsWith('/settings/filter-groups')) return Promise.resolve({ data: GROUPS })
    if (method === 'GET' && path.endsWith('/filters')) return Promise.resolve({ data: stored.map((r) => ({ ...r })) })
    if (method === 'PUT' && /\/filters\/[^/]+$/.test(path)) {
      writes.push({ path, body: (init?.body ?? {}) as Record<string, unknown> })
      if (mode === 'refuse') return Promise.reject(new Error('only the owner edits a personal filter; group/project filters are maintainer-curated'))
      const i = stored.findIndex((r) => path.endsWith('/' + r.id))
      const asked = writes[writes.length - 1]!.body.group
      if ((mode === 'store' || mode === 'keep') && typeof asked === 'string' && !(mode === 'keep' && asked === '')) {
        stored[i] = { ...stored[i]!, group: asked }
      }
      if (mode === 'norow') return Promise.resolve({})
      return Promise.resolve({ data: { ...stored[i]! } })
    }
    return Promise.resolve({})
  })
  return writes
}

let pinia: Pinia
const mountedWrappers: VueWrapper[] = []
let lastMounted: VueWrapper | null = null

const mountEditor = async () => {
  const w = mount(FilterGroupsEditor, { props: { project: 'demo' }, attachTo: document.body, global: { plugins: [pinia] } })
  mountedWrappers.push(w)
  lastMounted = w
  await flushPromises()
  return w
}
type Wrapper = Awaited<ReturnType<typeof mountEditor>>
const groupRow = (w: Wrapper, groupName: string) =>
  w.findAll('[data-testid="fg-row"]').find((r) => r.find('.gname').text() === groupName)
const chipsUnder = (w: Wrapper, groupName: string) =>
  (groupRow(w, groupName)?.findAll('.member-chip') ?? []).map((c) => c.text().replace(/\s+$/, ''))
const ungroupedNames = (w: Wrapper) => w.findAll('.ung-row .ung-name').map((n) => n.text())
const notes = (w: VueWrapper = lastMounted!): string[] => toastsOf(w).map((t) => `${t.kind}: ${t.text}`)
const successNotes = (w: VueWrapper = lastMounted!) => notes(w).filter((n) => n.startsWith('success:'))
const errorNotes = (w: VueWrapper = lastMounted!) => notes(w).filter((n) => n.startsWith('error:'))
const pickFor = async (w: Wrapper, name: string, groupId: string) => {
  const i = w.findAll('.ung-row .ung-name').findIndex((n) => n.text() === name)
  expect(i, `${name} is listed under Ungrouped`).toBeGreaterThanOrEqual(0)
  w.findAllComponents(NSelect)[i]!.vm.$emit('update:value', groupId)
  await flushPromises()
}
const removeOf = (w: Wrapper, groupName: string, name: string) => {
  const chip = groupRow(w, groupName)?.findAll('.member-chip').find((c) => c.text().trim() === name)
  const x = chip?.find('.member-x')
  expect(x?.exists(), `${name}'s chip carries its remove`).toBe(true)
  return x!
}

beforeEach(() => {
  pinia = createPinia()
  setActivePinia(pinia)
  useAuthStore(pinia).profile = { kind: 'anonymous' }
  vi.clearAllMocks()
})
afterEach(() => {
  for (const w of mountedWrappers.splice(0).reverse()) {
    try { w.unmount() } catch { /* already unmounted */ }
  }
  lastMounted = null
  drainToasts(pinia)
  document.body.innerHTML = ''
  vi.restoreAllMocks()
})

describe('FilterGroupsEditor: the membership wire', () => {
  it('W1 assigns by the group NAME: one PUT carrying group, never groupId', async () => {
    const stored = [row('f1', 'solo')]
    const writes = server(stored)
    const w = await mountEditor()
    await pickFor(w, 'solo', 'g1')
    const put = writes.find((x) => x.path.endsWith('/filters/f1'))
    expect(put, 'the assign is one PUT to the filter').toBeDefined()
    expect(put!.body.group, 'the body carries the group\'s name').toBe('Regression')
    expect(put!.body.groupId, 'the body carries no scope group').toBeUndefined()
    expect(stored[0]!.group, 'the server stored the membership').toBe('Regression')
  })

  it('W1b the chip is the server\'s row: a fresh mount lists the filter under its group and nowhere else', async () => {
    const stored = [row('f1', 'solo')]
    server(stored)
    const first = await mountEditor()
    await pickFor(first, 'solo', 'g1')
    first.unmount()
    document.body.innerHTML = ''
    const again = await mountEditor()
    expect(chipsUnder(again, 'Regression').map((t) => t.trim())).toEqual(['solo'])
    expect(ungroupedNames(again)).toEqual([])
  })

  it('W1c a write answered without the membership paints no chip and speaks no success', async () => {
    // the tip's road: the server answers 200 and stores nothing
    server([row('f1', 'solo')], 'drop')
    const w = await mountEditor()
    await pickFor(w, 'solo', 'g1')
    expect(chipsUnder(w, 'Regression')).toHaveLength(0)
    expect(ungroupedNames(w), 'the filter stays where it was').toEqual(['solo'])
    expect(successNotes(), 'no success note').toEqual([])
    expect(errorNotes().length, 'an error note').toBeGreaterThan(0)
  })

  it('W1d an answer carrying no row is no membership: nothing painted, nothing removed, an error note', async () => {
    server([row('f1', 'solo'), row('f2', 'flaky', { group: 'Regression' })], 'norow')
    const w = await mountEditor()
    await pickFor(w, 'solo', 'g1')
    expect(chipsUnder(w, 'Regression').map((t) => t.trim())).toEqual(['flaky'])
    expect(ungroupedNames(w)).toEqual(['solo'])
    expect(errorNotes().length, 'the assign speaks an error').toBeGreaterThan(0)
    expect(successNotes()).toEqual([])
    vi.clearAllMocks()
    await removeOf(w, 'Regression', 'flaky').trigger('click')
    await flushPromises()
    expect(chipsUnder(w, 'Regression').map((t) => t.trim()), 'the chip stays').toEqual(['flaky'])
    expect(ungroupedNames(w)).toEqual(['solo'])
    expect(errorNotes().length, 'the unassign speaks an error').toBeGreaterThan(0)
    expect(successNotes()).toEqual([])
  })

  it('W2 unassigns with an empty group NAME', async () => {
    const stored = [row('f1', 'flaky', { group: 'Regression' })]
    const writes = server(stored)
    const w = await mountEditor()
    await removeOf(w, 'Regression', 'flaky').trigger('click')
    await flushPromises()
    const put = writes.find((x) => x.path.endsWith('/filters/f1'))
    expect(put, 'the unassign is one PUT to the filter').toBeDefined()
    expect(put!.body.group, 'the body clears the group\'s name').toBe('')
    expect(put!.body.groupId).toBeUndefined()
    expect(stored[0]!.group ?? '', 'the server cleared the membership').toBe('')
    expect(chipsUnder(w, 'Regression')).toHaveLength(0)
    expect(ungroupedNames(w)).toEqual(['flaky'])
    expect(successNotes().length, 'a success note after the unassign').toBeGreaterThan(0)
    expect(errorNotes()).toEqual([])
  })

  it('W2b an unassign answered with the group still on the row keeps the chip and speaks an error', async () => {
    server([row('f1', 'flaky', { group: 'Regression' })], 'keep')
    const w = await mountEditor()
    await removeOf(w, 'Regression', 'flaky').trigger('click')
    await flushPromises()
    expect(chipsUnder(w, 'Regression').map((t) => t.trim())).toEqual(['flaky'])
    expect(ungroupedNames(w)).toEqual([])
    expect(errorNotes().length, 'an error note').toBeGreaterThan(0)
    expect(successNotes(), 'no success note').toEqual([])
  })

  it('W3 reads the membership off the group NAME: chips under their groups, the nameless under Ungrouped', async () => {
    server([
      row('f1', 'flaky', { group: 'Regression' }),
      row('f2', 'nightly', { group: 'Nightly' }),
      row('f3', 'solo'),
      // a scope group is no membership
      row('f4', 'crew', { scope: 'group', groupId: 'g1' }),
    ])
    const w = await mountEditor()
    expect(chipsUnder(w, 'Regression').map((t) => t.trim())).toEqual(['flaky'])
    expect(chipsUnder(w, 'Nightly').map((t) => t.trim())).toEqual(['nightly'])
    expect(ungroupedNames(w)).toEqual(['solo', 'crew'])
  })

  it('W4 a refused assign leaves the row where it was and speaks the refusal', async () => {
    server([row('f1', 'solo')], 'refuse')
    const w = await mountEditor()
    await pickFor(w, 'solo', 'g1')
    expect(chipsUnder(w, 'Regression')).toHaveLength(0)
    expect(ungroupedNames(w)).toEqual(['solo'])
    expect(errorNotes().length, 'an error note').toBeGreaterThan(0)
    expect(successNotes(), 'no success note').toEqual([])
  })

  it('W4b a refused unassign keeps the chip and speaks the refusal', async () => {
    server([row('f1', 'flaky', { group: 'Regression' })], 'refuse')
    const w = await mountEditor()
    await removeOf(w, 'Regression', 'flaky').trigger('click')
    await flushPromises()
    expect(chipsUnder(w, 'Regression').map((t) => t.trim())).toEqual(['flaky'])
    expect(ungroupedNames(w)).toEqual([])
    expect(errorNotes().length, 'an error note').toBeGreaterThan(0)
    expect(successNotes(), 'no success note').toEqual([])
  })

  it('W5 a filter whose group names no filter group stays reachable under Ungrouped', async () => {
    server([row('f1', 'ad-hoc', { group: 'Session group' }), row('f2', 'solo')])
    const w = await mountEditor()
    expect(ungroupedNames(w)).toEqual(['ad-hoc', 'solo'])
    expect(w.findAll('.member-chip')).toHaveLength(0)
  })
})

/** the component's own style block, its `@media (...)` blocks and the rule blocks inside a text */
const SFC = readFileSync(join(import.meta.dirname, '..', 'src', 'components', 'settings', 'FilterGroupsEditor.vue'), 'utf8')
const STYLE = SFC.slice(SFC.indexOf('<style scoped>'), SFC.indexOf('</style>'))

/** every `@media (<query>) { ... }` body whose query is exactly `query` (comments stripped first) */
function mediaBodies(query: string): string[] {
  const css = STYLE.replace(/\/\*[\s\S]*?\*\//g, '')
  const out: string[] = []
  const needle = `@media (${query})`
  for (let at = css.indexOf(needle); at >= 0; at = css.indexOf(needle, at + needle.length)) {
    const open = css.indexOf('{', at)
    if (open < 0 || css.slice(at + needle.length, open).trim() !== '') continue
    let depth = 0
    for (let i = open; i < css.length; i++) {
      if (css[i] === '{') depth++
      else if (css[i] === '}' && --depth === 0) {
        out.push(css.slice(open + 1, i))
        break
      }
    }
  }
  return out
}

/** `selector { declarations }` pairs of one block of text: the selector verbatim, trimmed */
function rulesOf(text: string): Record<string, string> {
  const out: Record<string, string> = {}
  const re = /([^{}]+)\{([^{}]*)\}/g
  for (const m of text.matchAll(re)) out[m[1]!.trim()] = m[2]!
  return out
}
const has = (decls: string | undefined, declaration: string) =>
  !!decls && decls.split(';').map((d) => d.trim().replace(/\s+/g, ' ')).includes(declaration)

describe('FilterGroupsEditor: the chip\'s remove takes the floor (the source pin; the journey measures it)', () => {
  it('F-unit the remove wears tor-hit, stands 44 wide in a 44-tall row with its chip lines 44 apart under a coarse pointer, and 24 by 24 under a fine one', () => {
    // the template: the remove is the icon-only square trigger, wearing the house's opt-in band
    // the template section runs to the style block (a nested <template v-if> closes inside it)
    const template = SFC.slice(SFC.indexOf('<template>'), SFC.indexOf('<style scoped>'))
    const remove = template.match(/<button[^>]*class="([^"]*)"[^>]*>/g)?.find((tag) => /\bmember-x\b/.test(tag.match(/class="([^"]*)"/)![1]!))
    expect(remove, 'the remove is a button').toBeDefined()
    expect(remove!.match(/class="([^"]*)"/)![1]!.split(/\s+/), 'the remove wears tor-hit').toContain('tor-hit')

    // the coarse pointer: the box 44 wide, the group row 44 tall, the chip lines 44 apart
    const coarse = rulesOf(mediaBodies('pointer: coarse').join('\n'))
    expect(has(coarse['.member-x'], 'min-width: 44px'), 'the remove stands 44 wide').toBe(true)
    expect(has(coarse['.grow'], 'min-height: 44px'), 'the group row stands 44 tall').toBe(true)
    // 24 since fix-touch-floors-settings (lot 3): the group's name wears the band too, and a
    // wrapped chips line's removes reach 12 above theirs; two bands meet only at 22.5 or more
    expect(has(coarse['.grow'], 'row-gap: var(--tor-space-6)'), 'the row\'s own lines stand far enough apart that the icon buttons dropped under a full last chip line, and the banded name over a chips line, eat no band').toBe(true)
    expect(has(coarse['.group-members'], 'row-gap: 24px'), 'the chip lines stand 44 apart (a 20px line and a 24px gap)').toBe(true)

    // the fine pointer: a transparent 24 by 24 inset centred on the remove, nothing painted moved
    const fine = rulesOf(mediaBodies('pointer: fine').join('\n'))
    expect(has(fine['.member-x'], 'position: relative'), 'the remove hosts its inset').toBe(true)
    expect(has(fine['.member-x::before'], 'position: absolute'), 'the inset is the remove\'s own pseudo').toBe(true)
    expect(has(fine['.member-x::before'], 'inset: calc(50% - 12px)'), 'the inset is 24 by 24, centred').toBe(true)

    // the cascade hazard (base.css at .tor-hit): a bare component ::before outside a media query
    // would win over .tor-hit::before and opt the control out of the coarse floor
    const css = STYLE.replace(/\/\*[\s\S]*?\*\//g, '').replace(/@media\s*\([^)]*\)\s*\{[^{}]*(\{[^{}]*\}[^{}]*)*\}/g, '')
    expect(Object.keys(rulesOf(css)).some((sel) => sel.includes('.member-x::before')), 'no ::before of the remove outside a media query').toBe(false)
  })
})

// ── fix-narrow-tier-overflow, item 1 (design 1.1, P1.1): THE GROUP ROW's
// VERBS ARE ONE UNIT WITH THE BOX FLOOR. THE FINDING (design 0, item 1): at
// 390 touch the three row verbs hit 24 by 24 on every row, and a one-member
// row with a wide chip SPLIT them (Move up and Move down on the chips' line,
// Delete alone under): `.grow` wraps, and `.spacer` (flex: 1) and each
// `.iconbtn` were separate flex items, so a line with room for one or two
// verbs kept them and wrapped the rest with no spacer before them. THE RULING:
// one container, `.grow-verbs` (inline-flex, the gap token, margin-left auto,
// flex none), holds the three; the spacer span goes (its role is the
// container's auto margin); under (pointer: coarse) each `.grow-verbs
// .iconbtn` takes the BOX floor (min-width and min-height 44px: the `.ung-row`
// precedent), never `tor-hit` (a band is refused by measure: a later
// sibling's band eats the inset). HAZARD 1: the buttons are MOVED, never
// re-created (the delete ref survives for the strip's focus return). THE
// MUTANTS: m1-c the container unwrapped; m1-b the coarse block dropped; m1-d
// tor-hit added to a verb (and m1-a, margin-left dropped, reds the margin
// read). jsdom lays nothing out: this pin reads the DOM and the style; the
// journey measures it (settings-filter-group-membership.e2e.ts, P1.2).
// ──────────────────────────────────────────────────────────────────────
describe('FilterGroupsEditor: the group row\'s verbs are one unit and take the box floor (fix-narrow-tier-overflow, item 1; P1.1): the source pin; the journey measures it', () => {
  it('P1.1 F-unit: on every row the three verbs share ONE parent carrying grow-verbs, none wearing tor-hit, and no spacer stands anywhere; the delete ref survives the move (a cancelled strip returns focus to it); .grow-verbs declares margin-left: auto; under (pointer: coarse) .grow-verbs .iconbtn declares min-width and min-height: 44px', async () => {
    // the journey's world: groups of 1, 2, 3 and 5 members
    const groups = [
      { id: 'solo', projectId: 'demo', name: 'Solo', position: 0, createdAt: 1, updatedAt: 1 },
      { id: 'duo', projectId: 'demo', name: 'Duo', position: 1, createdAt: 1, updatedAt: 1 },
      { id: 'trio', projectId: 'demo', name: 'Trio', position: 2, createdAt: 1, updatedAt: 1 },
      { id: 'kitchen', projectId: 'demo', name: 'Kitchen sink', position: 3, createdAt: 1, updatedAt: 1 },
    ]
    const stored = [
      row('s1', 'Blocking regressions', { group: 'Solo' }),
      row('d1', 'Passed on mobile', { group: 'Duo' }), row('d2', 'Flaky on firefox', { group: 'Duo' }),
      row('t1', 'Failed in CI', { group: 'Trio' }), row('t2', 'Smoke suite', { group: 'Trio' }), row('t3', 'Nightly android', { group: 'Trio' }),
      ...['a', 'b', 'c', 'd', 'e'].map((k) => row(`k-${k}`, `${k}-tag`, { group: 'Kitchen sink' })),
    ]
    apiMock.mockImplementation((path: string) => {
      if (path.endsWith('/settings/filter-groups')) return Promise.resolve({ data: groups })
      if (path.endsWith('/filters')) return Promise.resolve({ data: stored.map((r) => ({ ...r })) })
      return Promise.resolve({})
    })
    const w = await mountEditor()
    const rows = w.findAll('[data-testid="fg-row"]')
    expect(rows, 'the four groups render as rows').toHaveLength(4)
    expect(rows.map((r) => r.findAll('.member-chip').length), 'the world: 1, 2, 3 and 5 members').toEqual([1, 2, 3, 5])
    for (const [i, r] of rows.entries()) {
      const verbs = r.findAll('.iconbtn')
      expect(verbs.map((b) => b.attributes('aria-label')), `row ${i + 1}: the three row verbs`).toEqual(['Move up', 'Move down', 'Delete group'])
      const parents = new Set(verbs.map((b) => b.element.parentElement))
      expect(parents.size, `row ${i + 1}: the three verbs share ONE parent (m1-c unwraps them)`).toBe(1)
      const parent = [...parents][0]!
      expect(parent.classList.contains('grow-verbs'), `row ${i + 1}: the parent carries grow-verbs`).toBe(true)
      expect(parent.tagName, 'the container is a span (the row\'s list-item grammar unchanged)').toBe('SPAN')
      expect(verbs.every((b) => !b.classes('tor-hit')), `row ${i + 1}: no verb wears tor-hit (m1-d: a later sibling's band eats the inset)`).toBe(true)
      // the verbs stand in the row's flow after the chips: the container is the row's LAST child while no strip is armed
      expect(r.element.lastElementChild, `row ${i + 1}: the container is the row's last child (the confirm strip takes that place when armed)`).toBe(parent)
    }
    expect(w.find('.spacer').exists(), 'the spacer span is gone (its role is the container\'s auto margin)').toBe(false)

    // HAZARD 1: the buttons were MOVED, never re-created — the delete ref survives: a cancelled strip returns focus to the row's Delete verb
    const first = rows[0]!
    const del = first.findAll('.iconbtn')[2]!.element as HTMLButtonElement
    del.click()
    await flushPromises()
    const strip = w.find(`[data-testid="fg-confirm-solo"]`)
    expect(strip.exists(), 'the strip arms in place').toBe(true)
    expect(del.isConnected, 'the trigger is v-if\'d away while the strip is open (the house\'s shape)').toBe(false)
    await strip.find('[data-strip-cancel]').trigger('click')
    await flushPromises()
    expect(w.find('[data-testid="fg-confirm-solo"]').exists(), 'the strip is gone').toBe(false)
    const again = w.findAll('[data-testid="fg-row"]')[0]!.findAll('.iconbtn')[2]!.element as HTMLButtonElement
    expect(again.isConnected).toBe(true)
    expect(document.activeElement, 'the focus returned to the row\'s Delete verb (the ref survived the move into the container)').toBe(again)

    // THE STYLE: the container's own four declarations
    const base = rulesOf(STYLE.replace(/\/\*[\s\S]*?\*\//g, '').replace(/@media\s*\([^)]*\)\s*\{[^{}]*(\{[^{}]*\}[^{}]*)*\}/g, ''))
    for (const declaration of ['display: inline-flex', 'gap: var(--tor-space-2)', 'margin-left: auto', 'flex: none']) {
      expect(has(base['.grow-verbs'], declaration), `.grow-verbs declares ${declaration}`).toBe(true)
    }
    // under a coarse pointer: the box floor on the verb, by the container's scope; nothing of the floor outside that media
    const coarse = rulesOf(mediaBodies('pointer: coarse').join('\n'))
    expect(has(coarse['.grow-verbs .iconbtn'], 'min-width: 44px'), 'the coarse block gives the verb the 44 width (m1-b drops it)').toBe(true)
    expect(has(coarse['.grow-verbs .iconbtn'], 'min-height: 44px'), 'the coarse block gives the verb the 44 height').toBe(true)
    const css = STYLE.replace(/\/\*[\s\S]*?\*\//g, '').replace(/@media\s*\([^)]*\)\s*\{[^{}]*(\{[^{}]*\}[^{}]*)*\}/g, '')
    expect(rulesOf(css)['.grow-verbs .iconbtn'], 'the floor stands under the pointer\'s media alone (never bare: the fine pointer keeps 24 by 24)').toBeUndefined()
    expect(has(coarse['.grow'], 'min-height: 44px'), "the row's own standing box floor stays").toBe(true)
    expect(has(coarse['.grow'], 'row-gap: var(--tor-space-6)'), "the row's own standing line gap stays (24 px: fix-touch-floors-settings, lot 3)").toBe(true)
  })
})

describe('FilterGroupsEditor inline rename guards (fix-inline-cancels-composition-guard, P8)', () => {
  it('P8: group rename input ignores isComposing and defaultPrevented Escape; real unconsumed Escape cancels, marks defaultPrevented, and sends no PATCH on blur', async () => {
    server([row('f1', 'solo')])
    const w = await mountEditor()
    await w.findAll('[data-testid="fg-row"]')[0]!.find('button.gname').trigger('click')
    await flushPromises()
    const input = w.find('input[aria-label="Group name"]')
    expect(input.exists(), 'group rename input mounts').toBe(true)
    await input.setValue('Regression-ime')
    const el = input.element as HTMLInputElement
    apiMock.mockClear()

    const readDraft = () => {
      const f = w.find('input[aria-label="Group name"]')
      return f.exists() ? (f.element as HTMLInputElement).value : undefined
    }

    // 1. IME Escape: stays open, draft intact, unprevented
    const imeEv = new KeyboardEvent('keydown', { key: 'Escape', isComposing: true, bubbles: true, cancelable: true })
    el.dispatchEvent(imeEv)
    await flushPromises()
    expect.soft(imeEv.defaultPrevented, 'isComposing Escape stays unprevented').toBe(false)
    expect.soft(w.find('input[aria-label="Group name"]').exists(), 'stays open under isComposing Escape').toBe(true)
    expect.soft(readDraft(), 'draft intact after isComposing Escape').toBe('Regression-ime')

    // 2. Consumed Escape (defaultPrevented already true): stays open, draft intact
    const consumedEv = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true })
    consumedEv.preventDefault()
    el.dispatchEvent(consumedEv)
    await flushPromises()
    expect.soft(w.find('input[aria-label="Group name"]').exists(), 'stays open under defaultPrevented Escape').toBe(true)
    expect.soft(readDraft(), 'draft intact after defaultPrevented Escape').toBe('Regression-ime')

    // 3. Guard: real unconsumed Escape cancels, marks defaultPrevented, and blur sends no PATCH
    const realEv = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true })
    el.dispatchEvent(realEv)
    await flushPromises()
    expect(realEv.defaultPrevented, 'real Escape marks defaultPrevented').toBe(true)
    expect(w.find('input[aria-label="Group name"]').exists(), 'real Escape cancels rename').toBe(false)
    el.dispatchEvent(new FocusEvent('blur'))
    await flushPromises()
    const patches = apiMock.mock.calls.filter(([, init]) => (init as { method?: string } | undefined)?.method === 'PATCH')
    expect(patches, 'no PATCH sent on blur after cancel').toHaveLength(0)
    w.unmount()
  })

  it('P8 (fix-product-follow-ups-batch-3, item 4): rename and create inputs ignore isComposing, keyCode 229, and defaultPrevented Enter; real Enter commits and marks defaultPrevented', async () => {
    server([row('f1', 'solo')])
    const w = await mountEditor()

    // 1. Group rename input
    await w.findAll('[data-testid="fg-row"]')[0]!.find('button.gname').trigger('click')
    await flushPromises()
    const renInput = w.find('input[aria-label="Group name"]')
    await renInput.setValue('Regression-enter')
    const renEl = renInput.element as HTMLInputElement
    apiMock.mockClear()
    const patches = () => apiMock.mock.calls.filter(([, init]) => (init as { method?: string } | undefined)?.method === 'PATCH')

    const imeRen = new KeyboardEvent('keydown', { key: 'Enter', isComposing: true, bubbles: true, cancelable: true })
    renEl.dispatchEvent(imeRen)
    await flushPromises()
    expect.soft(imeRen.defaultPrevented, 'rename: isComposing Enter stays unprevented').toBe(false)
    expect.soft(w.find('input[aria-label="Group name"]').exists(), 'rename stays open under isComposing Enter').toBe(true)

    const wkRen = new KeyboardEvent('keydown', { key: 'Enter', isComposing: false, bubbles: true, cancelable: true })
    Object.defineProperty(wkRen, 'keyCode', { value: 229 })
    renEl.dispatchEvent(wkRen)
    await flushPromises()
    expect.soft(wkRen.defaultPrevented, 'rename: keyCode 229 Enter stays unprevented').toBe(false)
    expect.soft(w.find('input[aria-label="Group name"]').exists(), 'rename stays open under keyCode 229 Enter').toBe(true)

    const consRen = new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true })
    consRen.preventDefault()
    renEl.dispatchEvent(consRen)
    await flushPromises()
    expect.soft(w.find('input[aria-label="Group name"]').exists(), 'rename stays open under consumed Enter').toBe(true)
    expect.soft(patches(), 'rename: 0 PATCHes under guarded Enters').toHaveLength(0)

    const realRen = new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true })
    renEl.dispatchEvent(realRen)
    await flushPromises()
    expect(realRen.defaultPrevented, 'rename: real Enter marks defaultPrevented').toBe(true)
    expect(patches(), 'rename: real Enter sends 1 PATCH').toHaveLength(1)

    // 2. New group create input
    const createInput = w.find('input[aria-label="New group name"]')
    await createInput.setValue('Release')
    const createEl = createInput.element as HTMLInputElement
    apiMock.mockClear()
    const posts = () => apiMock.mock.calls.filter(([, init]) => (init as { method?: string } | undefined)?.method === 'POST')

    const imeCr = new KeyboardEvent('keydown', { key: 'Enter', isComposing: true, bubbles: true, cancelable: true })
    createEl.dispatchEvent(imeCr)
    await flushPromises()
    expect.soft(imeCr.defaultPrevented, 'create: isComposing Enter stays unprevented').toBe(false)

    const wkCr = new KeyboardEvent('keydown', { key: 'Enter', isComposing: false, bubbles: true, cancelable: true })
    Object.defineProperty(wkCr, 'keyCode', { value: 229 })
    createEl.dispatchEvent(wkCr)
    await flushPromises()
    expect.soft(wkCr.defaultPrevented, 'create: keyCode 229 Enter stays unprevented').toBe(false)

    const consCr = new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true })
    consCr.preventDefault()
    createEl.dispatchEvent(consCr)
    await flushPromises()
    expect.soft(posts(), 'create: 0 POSTs under guarded Enters').toHaveLength(0)

    const realCr = new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true })
    createEl.dispatchEvent(realCr)
    await flushPromises()
    expect(realCr.defaultPrevented, 'create: real Enter marks defaultPrevented').toBe(true)
    expect(posts(), 'create: real Enter sends 1 POST').toHaveLength(1)
    w.unmount()
  })
})

describe('Item 5B/5C (fix-product-follow-ups-batch-3): P17 SavedFilter type & FilterGroupsEditor edit-rights gate', () => {
  const fixtureRows = (): SavedFilter[] => [
    row('f_own_ung', 'My Personal Ung', { scope: 'personal', owner: 'user:usr_bob' }),
    row('f_for_ung', 'Alice Personal Ung', { scope: 'personal', owner: 'user:usr_alice' }),
    row('f_proj_ung', 'Project Shared Ung', { scope: 'project' }),
    row('f_grp_ung', 'Group Shared Ung', { scope: 'group', groupId: 'grp_crew' }),
    row('f_own_mem', 'My Personal Mem', { scope: 'personal', owner: 'user:usr_bob', group: 'Regression' }),
    row('f_for_mem', 'Alice Personal Mem', { scope: 'personal', owner: 'user:usr_alice', group: 'Regression' }),
    row('f_proj_mem', 'Project Shared Mem', { scope: 'project', group: 'Regression' }),
    row('f_grp_mem', 'Group Shared Mem', { scope: 'group', groupId: 'grp_crew', group: 'Regression' }),
  ]

  const chipHasRemove = (w: Wrapper, name: string) =>
    groupRow(w, 'Regression')!
      .findAll('.member-chip')
      .find((c) => c.text().trim() === name)!
      .find('.member-x')
      .exists()

  it('P17: developer edits only own personal; maintainer edits shared + own personal; admin/anonymous edit all; null profile fails closed', async () => {
    const auth = useAuthStore()

    // 1. Developer without project-settings:write
    auth.profile = {
      kind: 'user',
      user: { id: 'usr_bob', login: 'bob', display_name: 'Bob', email: 'bob@example.test', is_admin: false, created_at: 1 },
      projects: [{ project: 'demo', roles: ['developer'], scopes: ['runs:read', 'defects:write'], bypasses_standing_filters: false }],
    }
    server(fixtureRows())
    {
      const w = await mountEditor()
      expect(w.find('[data-testid="assign-f_own_ung"]').exists(), 'dev sees NSelect on own personal').toBe(true)
      expect(w.find('[data-testid="assign-f_for_ung"]').exists(), 'dev sees no NSelect on foreign personal').toBe(false)
      expect(w.find('[data-testid="assign-f_proj_ung"]').exists(), 'dev sees no NSelect on project filter').toBe(false)
      expect(w.find('[data-testid="assign-f_grp_ung"]').exists(), 'dev sees no NSelect on group filter').toBe(false)
      expect(w.find('[data-testid="assign-ro-f_proj_ung"]').text()).toBe('Maintainer role required')
      expect(w.find('[data-testid="assign-ro-f_grp_ung"]').text()).toBe('Maintainer role required')
      expect(w.find('[data-testid="assign-ro-f_for_ung"]').text()).toBe('Maintainer role required')
      expect(chipHasRemove(w, 'My Personal Mem'), 'dev sees .member-x on own personal chip').toBe(true)
      expect(chipHasRemove(w, 'Alice Personal Mem'), 'dev sees no .member-x on foreign personal chip').toBe(false)
      expect(chipHasRemove(w, 'Project Shared Mem'), 'dev sees no .member-x on project chip').toBe(false)
      expect(chipHasRemove(w, 'Group Shared Mem'), 'dev sees no .member-x on group chip').toBe(false)
      expect(w.find('.ung-hint').text()).toBe('Ungrouped filters: pick a group for each:')
      w.unmount()
    }

    // 1b. Developer with ONLY shared ungrouped filters -> read-only .ung-hint copy
    server([row('f_proj_only', 'Project Only', { scope: 'project' })])
    {
      const w = await mountEditor()
      expect(w.find('[data-testid="assign-f_proj_only"]').exists()).toBe(false)
      expect(w.find('[data-testid="assign-ro-f_proj_only"]').text()).toBe('Maintainer role required')
      expect(w.find('.ung-hint').text()).toBe('Ungrouped filters (read-only: maintainer role required to organize shared filters):')
      w.unmount()
    }

    // 2. Maintainer (project-settings:write) edits shared + own personal, NOT foreign personal
    auth.profile = {
      kind: 'user',
      user: { id: 'usr_bob', login: 'bob', display_name: 'Bob', email: 'bob@example.test', is_admin: false, created_at: 1 },
      projects: [{ project: 'demo', roles: ['maintainer'], scopes: ['project-settings:write'], bypasses_standing_filters: false }],
    }
    server(fixtureRows())
    {
      const w = await mountEditor()
      expect(w.find('[data-testid="assign-f_own_ung"]').exists(), 'maintainer edits own personal').toBe(true)
      expect(w.find('[data-testid="assign-f_proj_ung"]').exists(), 'maintainer edits project filter').toBe(true)
      expect(w.find('[data-testid="assign-f_grp_ung"]').exists(), 'maintainer edits group filter').toBe(true)
      expect(w.find('[data-testid="assign-f_for_ung"]').exists(), 'non-admin maintainer cannot edit foreign personal').toBe(false)
      expect(chipHasRemove(w, 'My Personal Mem')).toBe(true)
      expect(chipHasRemove(w, 'Project Shared Mem')).toBe(true)
      expect(chipHasRemove(w, 'Group Shared Mem')).toBe(true)
      expect(chipHasRemove(w, 'Alice Personal Mem')).toBe(false)
      w.unmount()
    }

    // 3. Admin and anonymous edit all
    for (const prof of [
      { kind: 'admin' as const },
      { kind: 'anonymous' as const },
    ]) {
      auth.profile = prof
      server(fixtureRows())
      const w = await mountEditor()
      for (const id of ['f_own_ung', 'f_for_ung', 'f_proj_ung', 'f_grp_ung']) {
        expect(w.find(`[data-testid="assign-${id}"]`).exists(), `${prof.kind} edits ${id}`).toBe(true)
      }
      for (const name of ['My Personal Mem', 'Alice Personal Mem', 'Project Shared Mem', 'Group Shared Mem']) {
        expect(chipHasRemove(w, name), `${prof.kind} removes ${name}`).toBe(true)
      }
      w.unmount()
    }

    // 4. Null profile fails closed (zero selects, zero remove buttons)
    auth.profile = null
    server(fixtureRows())
    {
      const w = await mountEditor()
      expect(w.findAllComponents(NSelect), 'null profile renders 0 NSelects').toHaveLength(0)
      expect(w.findAll('.member-x'), 'null profile renders 0 .member-x buttons').toHaveLength(0)
      expect(w.find('.ung-hint').text()).toBe('Ungrouped filters (read-only: maintainer role required to organize shared filters):')
      w.unmount()
    }
  })
})

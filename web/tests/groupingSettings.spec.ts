/**
 * Grouping settings spec (openspec add-grouping-settings, task 3.2):
 * the report tree's hierarchy tabs derive from the tree API's
 * settings-derived list — exactly the project's grouping_options, in
 * order; default Suites only; no phantom tabs; the tab choice persists
 * per session. Plus the Report defaults card surfacing the setting
 * (ordered chips editor + the default group-by constrained to the
 * active tabs).
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { createPinia, setActivePinia } from 'pinia'
import { NSelect } from 'naive-ui'
import { openLayers, popLayer } from '@/components/ui/layers'
import { waitForFact } from './helpers/stableFact'

const apiMock = vi.fn()
// the tree levels read through swrApi (lib/reportCache.ts:97), which
// builds its cache key with the client's own buildUrl: the mock keeps the
// real module and replaces only `api`
vi.mock('@/api/client', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/api/client')>()),
  api: (...a: unknown[]) => apiMock(...a),
}))
vi.spyOn(console, 'error').mockImplementation(() => {})

const { useAuthStore } = await import('@/stores/auth')
const { usePrefsStore } = await import('@/stores/prefs')
const ResultsTreeSidebar = (await import('@/components/report/ResultsTreeSidebar.vue')).default
const ReportDefaultsForm = (await import('@/components/settings/ReportDefaultsForm.vue')).default

import type { TreeNode, TreeResult } from '@/api/types'

const groupNode = (name: string): TreeNode => ({
  type: 'group', key: name, name, path: `g:${name}`,
  counters: { total: 1, passed: 1, failed: 0, broken: 0, skipped: 0, unknown: 0 },
  expandable: true,
})
const treeRoot = (): { data: TreeResult } => ({
  data: {
    groupBy: 'suite', levels: ['parentSuite', 'suite', 'subSuite'], node: '', nodeName: '',
    children: [groupNode('Web')], truncated: false, totalChildren: 1, results: 1,
  },
})

/** mount-time calls the sidebar makes: groupings (+ report settings
 *  for the default tab, + the durable remember-last pref) and the tree
 *  levels (root = one group; expansions answer LEAVES — a group feeding
 *  itself would recurse forever) */
function stubApi(routes: Record<string, unknown> = {}) {
  apiMock.mockImplementation((url: string | URL, opts?: { params?: Record<string, string | number | undefined> }) => {
    const u = String(url)
    if (u.includes('/results/groupings')) {
      return Promise.resolve(routes.groupings ?? { data: [{ key: 'suite', label: 'Suites' }] })
    }
    if (u.includes('/report/settings')) {
      return Promise.resolve(routes.reportSettings ?? { data: {} })
    }
    if (u.includes('/me/prefs')) {
      return Promise.resolve(routes.prefs ?? { data: [] })
    }
    for (const [k, v] of Object.entries(routes)) {
      if (k !== 'groupings' && k !== 'reportSettings' && u.includes(k)) return Promise.resolve(v)
    }
    if (u.includes('/results/tree')) {
      const node = String(opts?.params?.node ?? '')
      if (!node) return Promise.resolve(treeRoot())
      return Promise.resolve({
        data: {
          groupBy: 'suite', levels: ['parentSuite', 'suite', 'subSuite'], node, nodeName: node,
          children: [{
            type: 'result', key: 'leaf', name: 'a test', path: node,
            counters: { total: 1, passed: 1, failed: 0, broken: 0, skipped: 0, unknown: 0 },
            expandable: false,
            result: { id: 'leaf', caseId: 'c', stableKey: 'sk', status: 'passed', duration: 1, startMs: 1, stopMs: 2, retryOf: '', isLatest: true, flaky: false, flakyHint: false, seq: 1, createdAt: 1, name: 'a test' },
          }],
          truncated: false, totalChildren: 1, results: 1,
        },
      })
    }
    return Promise.resolve({ data: {} })
  })
}

function mountSidebar() {
  return mount(ResultsTreeSidebar, { props: { project: 'demo', testrunId: 'r1' }, attachTo: document.body })
}

/** the tree levels are fetched under the grouper the sidebar settled on:
 *  the fetch rides the groupings + report settings + prefs settle
 *  (ResultsTreeSidebar.vue fetchGroupings), so the spec WAITS for the
 *  call, never for a flush count */
async function treeFetchedBy(groupBy: string) {
  await waitForFact(`the tree levels are fetched with group_by=${groupBy}`, () => {
    expect(apiMock).toHaveBeenCalledWith(
      expect.stringContaining('/results/tree'),
      expect.objectContaining({ params: expect.objectContaining({ group_by: groupBy }) }),
    )
  })
}

/** a group-by menu item: the popover teleports out of the wrapper
 *  (ResultsTreeSidebar.vue:1206 TorPopover), so it is read from the document */
function menuItem(testid: string): HTMLElement {
  const el = document.querySelector<HTMLElement>(`[data-testid="${testid}"]`)
  if (!el) throw new Error(`no menu item ${testid}`)
  return el
}

/** the dropdown's rendered options, in order */
async function menuLabels(w: VueWrapper) {
  await w.findAll('[data-testid="tree-group-by"]')[0]!.trigger('click')
  await flushPromises()
  // the menu rides TorPopover (ResultsTreeSidebar.vue:1206-1211): its list
  // TELEPORTS to the layer root on <body>, outside the wrapper's subtree
  return [...document.querySelectorAll('.tree-menu-item-label')].map((el) => el.textContent?.trim() ?? '')
}

beforeEach(() => {
  setActivePinia(createPinia())
  // THE REMEMBERED CHOICE RIDES THE ONE PREFS STORE (ResultsTreeSidebar.vue
  // fetchGroupings, :913-925: `usePrefsStore().whenSettled()`), which PARKS
  // while the auth probe is 'loading' (stores/prefs.ts:388-394) and writes
  // the account plane (PUT /api/v1/me/prefs) only for a signed-in owner:
  // the spec's world is a signed-in user (the prefsStore.spec boot shape)
  localStorage.clear()
  const auth = useAuthStore()
  auth.status = 'user'
  auth.profile = { user: { id: 'u1', login: 'ada', display_name: 'Ada', is_admin: false } } as never
  usePrefsStore().reboot()
  vi.clearAllMocks()
  Element.prototype.scrollTo = () => {}
  sessionStorage.clear()
})
afterEach(() => {
  for (const l of [...openLayers()]) popLayer(l)
  document.body.innerHTML = ''
})

describe('the sidebar tabs come from the tree API (one source)', () => {
  it('default: exactly one tab, Suites — no phantom tabs (no Flat unless offered)', async () => {
    stubApi({})
    const w = mountSidebar()
    await flushPromises()
    const labels = await menuLabels(w)
    expect(labels.filter((l) => !l.includes('Custom'))).toEqual(['Suites'])
    // and the tree loads under the suite grouper
    await treeFetchedBy('suite')
    w.unmount()
  })

  it('offerFlat pins the Flat entry FIRST, always — even under the hide-all', async () => {
    stubApi({})
    const w = mount(ResultsTreeSidebar, {
      props: { project: 'demo', testrunId: 'r1', offerFlat: true },
      attachTo: document.body,
    })
    await flushPromises()
    const labels = await menuLabels(w)
    expect(labels.filter((l) => !l.includes('Custom'))).toEqual(['Flat', 'Suites'])
    w.unmount()

    // hide-all (grouping_options = []): only Flat + the custom-label entry
    stubApi({ groupings: { data: [] } })
    const w2 = mount(ResultsTreeSidebar, {
      props: { project: 'demo', testrunId: 'r1', offerFlat: true },
      attachTo: document.body,
    })
    await flushPromises()
    const labels2 = await menuLabels(w2)
    expect(labels2.filter((l) => !l.includes('Custom'))).toEqual(['Flat'])
    w2.unmount()
  })

  it('picking Flat switches mode: no tree refetch, group-by announces flat, the pref persists', async () => {
    stubApi({})
    const events: string[] = []
    const w = mount(ResultsTreeSidebar, {
      props: { project: 'demo', testrunId: 'r1', offerFlat: true, onGroupBy: (v: string) => events.push(v) },
      attachTo: document.body,
    })
    await flushPromises()
    const treeCallsBefore = apiMock.mock.calls.filter(([u]) => String(u).includes('/results/tree')).length
    await w.findAll('[data-testid="tree-group-by"]')[0]!.trigger('click')
    await flushPromises()
    menuItem('tree-group-flat').click()
    await flushPromises()
    expect(events.at(-1)).toBe('flat')
    // flat is a MODE, not a grouper: the tree is never fetched with it
    const treeCallsAfter = apiMock.mock.calls.filter(([u]) => String(u).includes('/results/tree')).length
    expect(treeCallsAfter).toBe(treeCallsBefore)
    // the durable remember-last landed on the user-pref plane as ONE
    // PER-PROJECT MAP (a pick in project A never overwrites project B)
    // (the prefs store coalesces writes in a 400 ms window, stores/prefs.ts
    // flush: the spec WAITS for the PUT, never for a flush count)
    await waitForFact('the pick PUT to the user-pref plane as one per-project map', () => {
      expect(apiMock).toHaveBeenCalledWith(
        '/api/v1/me/prefs',
        expect.objectContaining({ method: 'PUT', body: { values: { grouping_last: { demo: 'flat' } } } }),
      )
    })
    w.unmount()
  })

  it('the remembered choice restores DURABLY from the user-pref plane (across sessions)', async () => {
    sessionStorage.clear() // no session mirror — only the durable pref
    stubApi({
      groupings: { data: [
        { key: 'suite', label: 'Suites' },
        { key: 'behaviors', label: 'Behaviors' },
      ] },
      prefs: { data: [{ key: 'grouping_last', value: { other: 'flat', demo: 'behaviors' } }] },
    })
    const w = mountSidebar()
    await flushPromises()
    await treeFetchedBy('behaviors')
    w.unmount()
  })

  it('the SESSION pick beats a stale durable pref (a failed PUT must not strand the old choice)', async () => {
    sessionStorage.clear()
    const TWO_TABS = {
      groupings: { data: [
        { key: 'suite', label: 'Suites' },
        { key: 'behaviors', label: 'Behaviors' },
      ] },
    }
    stubApi(TWO_TABS)
    const first = mountSidebar()
    await flushPromises()
    await first.findAll('[data-testid="tree-group-by"]')[0]!.trigger('click')
    await flushPromises()
    menuItem('tree-group-behaviors').click()
    await flushPromises()
    first.unmount()
    // the durable map still holds the stale value (the PUT "failed" —
    // this stub never persisted it); the session mirror is newer
    stubApi({
      groupings: { data: [
        { key: 'suite', label: 'Suites' },
        { key: 'behaviors', label: 'Behaviors' },
      ] },
      prefs: { data: [{ key: 'grouping_last', value: { demo: 'suite' } }] },
    })
    const second = mountSidebar()
    await flushPromises()
    await treeFetchedBy('behaviors')
    second.unmount()
  })

  it('a HIDDEN remembered tab falls back to the FIRST VISIBLE grouping — not the project default (default ≠ first tab)', async () => {
    sessionStorage.clear()
    // remembered packages (hidden — not offered); first visible = suite;
    // the project default is behaviors: the fix-round law says FIRST
    // VISIBLE wins, never the default
    stubApi({
      groupings: { data: [
        { key: 'suite', label: 'Suites' },
        { key: 'behaviors', label: 'Behaviors' },
      ] },
      reportSettings: { data: { defaultGroupBy: 'behaviors' } },
      prefs: { data: [{ key: 'grouping_last', value: { demo: 'packages' } }] },
    })
    const w = mountSidebar()
    await flushPromises()
    await treeFetchedBy('suite')
    w.unmount()
  })

  it('the setting\u2019s order renders verbatim (behaviors before suites)', async () => {
    stubApi({ groupings: { data: [
      { key: 'behaviors', label: 'Behaviors' },
      { key: 'suite', label: 'Suites' },
    ] } })
    const w = mountSidebar()
    await flushPromises()
    const labels = await menuLabels(w)
    expect(labels.filter((l) => !l.includes('Custom'))).toEqual(['Behaviors', 'Suites'])
    expect(labels).not.toContain('Packages')
    expect(labels).not.toContain('Files')
    w.unmount()
  })

  it('the project\u2019s default group_by picks the opening tab (when in the list)', async () => {
    stubApi({
      groupings: { data: [
        { key: 'suite', label: 'Suites' },
        { key: 'behaviors', label: 'Behaviors' },
      ] },
      reportSettings: { data: { defaultGroupBy: 'behaviors' } },
    })
    const w = mountSidebar()
    await flushPromises()
    await treeFetchedBy('behaviors')
    w.unmount()
  })

  it('a default OUTSIDE the tab list never applies (no phantom tab renders)', async () => {
    stubApi({
      groupings: { data: [{ key: 'suite', label: 'Suites' }] },
      reportSettings: { data: { defaultGroupBy: 'file' } },
    })
    const w = mountSidebar()
    await flushPromises()
    await treeFetchedBy('suite')
    w.unmount()
  })

  it('the session pick survives a remount and outranks the project default', async () => {
    stubApi({
      groupings: { data: [
        { key: 'suite', label: 'Suites' },
        { key: 'behaviors', label: 'Behaviors' },
      ] },
      reportSettings: { data: { defaultGroupBy: 'suite' } },
    })
    const w = mountSidebar()
    await flushPromises()
    await w.findAll('[data-testid="tree-group-by"]')[0]!.trigger('click')
    await flushPromises()
    menuItem('tree-group-behaviors').click()
    await flushPromises()
    expect(sessionStorage.getItem('tor.tree.groupBy:demo')).toBe('behaviors')
    w.unmount()

    stubApi({
      groupings: { data: [
        { key: 'suite', label: 'Suites' },
        { key: 'behaviors', label: 'Behaviors' },
      ] },
      reportSettings: { data: { defaultGroupBy: 'suite' } },
    })
    const w2 = mountSidebar()
    await flushPromises()
    await treeFetchedBy('behaviors')
    w2.unmount()
  })

  it('a non-array groupings payload (old mock/endpoint drift) keeps the Suites floor', async () => {
    stubApi({ groupings: { data: {} } })
    const w = mountSidebar()
    await flushPromises()
    const labels = await menuLabels(w)
    expect(labels.filter((l) => !l.includes('Custom'))).toEqual(['Suites'])
    w.unmount()
  })
})

describe('ReportDefaultsForm surfaces grouping_options', () => {
  const KV = (tokens: string[]) => ({
    '/settings': { data: tokens.length ? [{ key: 'grouping_options', value: tokens, updatedAt: 1, updatedBy: 'ci' }] : [] },
  })

  // R2 (the UI review of anatomy lane F, round 1): the "Save tabs" button went with the save
  // model (design 10, lane F); every tab act PUTs the array through the queue, so the PUT this
  // row asserts lands on the remove above it. F deleted the click in its own commit (E had not
  // started: one owner at a time) and retitled the row.
  it('renders the stored order with position numbers; add/remove/reorder; each act PUTs the array', async () => {
    stubApi({
      ...KV(['packages', 'suites']),
      '/report/settings': { data: { defaultGroupBy: 'suite' } },
      'group-by': { data: [
        { key: 'suite', label: 'Suites', source: 'builtin' },
        { key: 'behaviors', label: 'Behaviors', source: 'builtin' },
        { key: 'package', label: 'Packages', source: 'builtin' },
        { key: 'file', label: 'Files', source: 'builtin' },
      ] },
    })
    const w = mount(ReportDefaultsForm, { props: { project: 'demo' }, attachTo: document.body })
    await flushPromises()
    // stored order verbatim: Packages(1), Suites(2)
    const chips = w.findAll('.tabchip')
    expect(chips.map((c) => c.find('.tabname').text())).toEqual(['Packages', 'Suites'])

    // default group-by constrained to the ACTIVE tabs (no behaviors/file)
    const select = w.findComponent(NSelect)
    expect((select.props('options') as { value: string }[]).map((o) => o.value).sort()).toEqual(['package', 'suite'])

    // add behaviors (appends last), move it up twice (to the front), remove packages
    await w.find('[data-testid="report-tab-add-behaviors"]').trigger('click')
    await w.find('[data-testid="report-tab-behaviors-up"]').trigger('click')
    await w.find('[data-testid="report-tab-behaviors-up"]').trigger('click')
    await w.find('[data-testid="report-tab-packages-rm"]').trigger('click')
    await flushPromises()
    expect(apiMock).toHaveBeenCalledWith(
      '/api/v1/projects/demo/settings',
      expect.objectContaining({ method: 'PUT', body: { values: { grouping_options: ['behaviors', 'suites'] } } }),
    )
    w.unmount()
  })

  it('no stored row: INHERIT mode — the editor is closed, the preview carries the built-in default (W2)', async () => {
    stubApi({
      ...KV([]),
      '/report/settings': { data: { defaultGroupBy: 'suite' } },
      'group-by': { data: [{ key: 'suite', label: 'Suites', source: 'builtin' }] },
    })
    const w = mount(ReportDefaultsForm, { props: { project: 'demo' }, attachTo: document.body })
    await flushPromises()
    // the chips editor is GONE until Manual: the preview states the
    // inherited truth (Suites, from the built-in default)
    expect(w.findAll('.tabchip')).toHaveLength(0)
    const eff = w.find('[data-testid="inherit-eff-grouping_options"]').text()
    expect(eff).toContain('Suites')
    expect(eff).toContain('the built-in default')
    // Manual opens the editor seeded with the default: one Suites tab
    await w.find('[data-testid="manual-mode-grouping_options"]').trigger('click')
    await flushPromises()
    expect(w.findAll('.tabchip').map((c) => c.find('.tabname').text())).toEqual(['Suites'])
    w.unmount()
  })
})

describe('custom label hierarchies ride the grouping dropdown (report-v3)', () => {
  it('a custom:<id> grouping renders with its NAME + ICON and drives the tree with its token', async () => {
    stubApi({
      groupings: {
        data: [
          { key: 'suite', label: 'Suites' },
          { key: 'custom:plat', label: 'Platform tree', icon: 'layers' },
        ],
      },
    })
    const w = mountSidebar()
    await flushPromises()
    const labels = await menuLabels(w)
    expect(labels).toContain('Platform tree')
    // the optional icon rides the menu item (the settings editor's pick)
    const item = menuItem('tree-group-custom:plat')
    expect(item.querySelector('.tree-menu-item-icon')).not.toBeNull()
    // picking it fetches the tree under the CUSTOM token — the server
    // resolves the label-key chain
    item.click()
    await flushPromises()
    expect(apiMock).toHaveBeenCalledWith(
      expect.stringContaining('/results/tree'),
      expect.objectContaining({ params: expect.objectContaining({ group_by: 'custom:plat' }) }),
    )
    w.unmount()
  })
})

describe('ResultsTreeSidebar layer-owned Escape (fix-inline-cancels-composition-guard, P1 & P2)', () => {
  it('P1: isComposing Escape on tree-custom-label keeps TorPopover and text open; real cancelable Escape closes via layers.ts onto tree-group-by', async () => {
    stubApi({})
    const w = mountSidebar()
    await flushPromises()
    const trigger = w.find('[data-testid="tree-group-by"]').element as HTMLButtonElement
    trigger.focus()
    await w.find('[data-testid="tree-group-by"]').trigger('click')
    await flushPromises()
    menuItem('tree-group-custom').click()
    await flushPromises()

    const input = document.querySelector<HTMLInputElement>('[data-testid="tree-custom-label"]')
    expect(input, 'custom-label input mounts inside the popover').toBeTruthy()
    input!.focus()
    input!.value = 'sev'
    input!.dispatchEvent(new Event('input', { bubbles: true }))
    await flushPromises()

    // IME Escape: layers.ts leaves isComposing unconsumed; with no local Escape handler
    // the popover and input stay open with the typed text intact
    const imeEv = new KeyboardEvent('keydown', {
      key: 'Escape',
      isComposing: true,
      bubbles: true,
      cancelable: true,
    })
    input!.dispatchEvent(imeEv)
    await flushPromises()
    await new Promise((r) => setTimeout(r, 200))
    await flushPromises()
    const stillOpen = document.querySelector<HTMLInputElement>('[data-testid="tree-custom-label"]')
    expect(stillOpen, 'tree-custom-label stays mounted under isComposing Escape').toBeTruthy()
    expect(stillOpen?.value, 'typed text stays intact under isComposing Escape').toBe('sev')
    expect(document.querySelector('[data-testid="tree-group-custom"]'), 'TorPopover stays open').toBeTruthy()

    // guard: real cancelable Escape closes via capture-phase layers.ts even past
    // .tree-menu-label-editor's bubble-phase @keydown.stop, returning focus to tree-group-by
    const realEv = new KeyboardEvent('keydown', {
      key: 'Escape',
      bubbles: true,
      cancelable: true,
    })
    stillOpen!.dispatchEvent(realEv)
    expect(realEv.defaultPrevented, 'layers.ts consumes the real Escape').toBe(true)
    await flushPromises()
    await new Promise((r) => setTimeout(r, 220))
    await flushPromises()
    expect(document.querySelector('[data-testid="tree-custom-label"]'), 'popover closed on real Escape').toBeNull()
    expect(document.activeElement, 'focus returns to tree-group-by').toBe(trigger)
    w.unmount()
  })

  it('P2: source law — ResultsTreeSidebar.vue outside comments declares no .esc or Escape handler on tree-custom-label', () => {
    const raw = readFileSync(
      resolve(process.cwd(), 'src/components/report/ResultsTreeSidebar.vue'),
      'utf8',
    )
    const tmplStart = raw.indexOf('<template>')
    const tmplEnd = raw.lastIndexOf('</template>')
    const templateNoComments = raw
      .slice(tmplStart, tmplEnd)
      .replace(/<!--[\s\S]*?-->/g, '')
    const inputTag = templateNoComments.match(/<input\b[^>]*data-testid="tree-custom-label"[^>]*>/s)?.[0]
    expect(inputTag, 'tree-custom-label input tag found in template').toBeTruthy()
    expect(inputTag, 'no .esc modifier on tree-custom-label').not.toMatch(/\.esc\b/i)
    expect(inputTag, 'no Escape handler reference on tree-custom-label').not.toMatch(/escape/i)
  })

  it('P13 (fix-product-follow-ups-batch-3, item 4): tree-custom-label ignores isComposing, keyCode 229, and defaultPrevented Enter; real Enter closes menu and marks defaultPrevented', async () => {
    stubApi({})
    const w = mountSidebar()
    await flushPromises()
    await w.find('[data-testid="tree-group-by"]').trigger('click')
    await flushPromises()
    menuItem('tree-group-custom').click()
    await flushPromises()

    const input = document.querySelector<HTMLInputElement>('[data-testid="tree-custom-label"]')!
    expect(input).toBeTruthy()
    input.focus()
    input.value = 'sev'
    input.dispatchEvent(new Event('input', { bubbles: true }))
    await flushPromises()

    const imeEv = new KeyboardEvent('keydown', { key: 'Enter', isComposing: true, bubbles: true, cancelable: true })
    input.dispatchEvent(imeEv)
    await flushPromises()
    await new Promise((r) => setTimeout(r, 180))
    await flushPromises()
    expect.soft(imeEv.defaultPrevented, 'isComposing Enter stays unprevented').toBe(false)
    expect.soft(document.querySelector('[data-testid="tree-custom-label"]'), 'popover stays open under isComposing Enter').toBeTruthy()

    const wkEv = new KeyboardEvent('keydown', { key: 'Enter', isComposing: false, bubbles: true, cancelable: true })
    Object.defineProperty(wkEv, 'keyCode', { value: 229 })
    input.dispatchEvent(wkEv)
    await flushPromises()
    await new Promise((r) => setTimeout(r, 180))
    await flushPromises()
    expect.soft(wkEv.defaultPrevented, 'keyCode 229 Enter stays unprevented').toBe(false)
    expect.soft(document.querySelector('[data-testid="tree-custom-label"]'), 'popover stays open under keyCode 229 Enter').toBeTruthy()

    const consumedEv = new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true })
    consumedEv.preventDefault()
    input.dispatchEvent(consumedEv)
    await flushPromises()
    await new Promise((r) => setTimeout(r, 180))
    await flushPromises()
    expect.soft(document.querySelector('[data-testid="tree-custom-label"]'), 'popover stays open under consumed Enter').toBeTruthy()

    const realEv = new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true })
    input.dispatchEvent(realEv)
    await flushPromises()
    await new Promise((r) => setTimeout(r, 220))
    await flushPromises()
    expect(realEv.defaultPrevented, 'real Enter marks defaultPrevented').toBe(true)
    expect(document.querySelector('[data-testid="tree-custom-label"]'), 'real Enter closes popover').toBeNull()
    w.unmount()
  })
})

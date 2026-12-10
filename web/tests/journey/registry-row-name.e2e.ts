/**
 * fix-registry-row-name-mismatch (openspec; web-ui-defects "The registry
 * row's name is its visible text"): THE COMPUTED PINS, on a real build. The
 * unit tier (`registryRowName.spec.ts`) reads the structure a name is
 * computed from, because jsdom computes none; here the name is read from
 * Chromium's accessibility tree itself, and the rule is axe's own.
 *
 *   P-A  THE RULE: axe's `label-content-name-mismatch` (serious, WCAG
 *        2.5.3) reads ZERO over the registry's tree, with EVERY row inside
 *        the lane's box (the rule reads no row scrolled out of that box and
 *        reads a clipped row partly: measured on the tip, the change's
 *        design 2), flat and grouped by status (the group heads are
 *        treeitems too), in both themes, at 1440 and at 390 with touch
 *        (where the one-line facts box clips the seen lead of every
 *        suggestion row: a clipped fact must be out of the name), and it
 *        PASSES at least one node per treeitem (a rule that matched
 *        nothing proves nothing: never silence).
 *   P-B  THE NAME: every treeitem's name as Chromium computes it (CDP, the
 *        accessibility tree) equals the row's OWN visible parts in DOM
 *        order, token for token: the id chip, the kind chip, the facts the
 *        box shows, the title, the override chip (a group head: its label
 *        and its count); the expected words are read off the page, never
 *        hand-typed. No name starts with the bulk checkbox's "Select", and
 *        none carries the open verb's compact name (on the tip every row
 *        read "Select <title> Suggested SUG-… … <title> SUG-…, Suggested,
 *        1×, <title>").
 *   P-C  THE OPEN VERB: its own name stays the compact comma form (the id
 *        chip, the state word, the count where the kind has one, the
 *        title), built from the same page reads.
 *
 * THE CELL's WORLD, stated as this file's own preconditions
 * (journey-battery): the journey server's seeded registry (live
 * suggestions and the seeded defects) plus one DISMISSED suggestion and
 * one MANUAL MUTE the file creates through the public API before its first
 * cell and removes after its last (the kinds the seed ships none of; the
 * shared server is left as it was found). THE HEADS ARE A STABLE FACT the
 * grouped cells wait on: each source's head renders once its own fetch has
 * landed, so a head is opened only after every expected head exists (a
 * head that has not rendered yet cannot be opened: it arrives collapsed,
 * and a loop that finds nothing to open proves nothing).
 *
 * ON THE TIP: eight cells red at P-A (the rule fired on every row in the
 * lane's box and on every group head, in all four theme x tier cells).
 */
import { test, expect, appReady } from './helpers'
import AxeBuilder from '@axe-core/playwright'
import type { Page } from '@playwright/test'

const PROJECT = 'demo'
const LIST = '[data-testid="registry-list"]'
const RULE = 'label-content-name-mismatch'

type Theme = 'light' | 'dark'
type Tier = 'd1440' | 'm390'

/** axe's tokenizer in this file's words (axe-core 4.14.1): NFKD, then
 *  whitespace and every punctuation or symbol run separate words */
const tokens = (s: string) => s.normalize('NFKD').split(/[\s\p{P}\p{S}]+/u).filter(Boolean)

// ── the cell's world: one dismissed suggestion, one manual mute ──────────

/** status grouping's key for a defect by its wire state (registryRows'
 *  `statusGroupOf`: new, open, verifying, closed); a live suggestion's head
 *  is `suggested`, a dismissed one's `dismissed`, a mute's `muted` */
const defectHead = (state: string): string => (({ new: 'new', known: 'open', fixed: 'verifying' }) as Record<string, string>)[state] ?? 'closed'

const world: { suggestion: string; mute: string; heads: string[] } = { suggestion: '', mute: '', heads: [] }
/** the mute's reason: afterAll sweeps every mute carrying it, should the create's answer ever lose the id */
const MUTE_REASON = 'registry-row-name journey (removed at the end)'

test.beforeAll(async ({ request }) => {
  const queue = await (await request.get(`/api/v1/projects/${PROJECT}/triage/queue?limit=25`)).json()
  const live = (queue.data ?? []).find((s: { state: string }) => s.state !== 'dismissed') as { id: string } | undefined
  expect(live, 'the seed ships a live suggestion').toBeTruthy()
  // the id is recorded BEFORE the request: afterAll reopens whatever this
  // world dismissed, whatever the answer
  world.suggestion = live!.id
  const dismissed = await request.post(`/api/v1/projects/${PROJECT}/triage/queue/${world.suggestion}/dismiss`, {
    data: { mode: 'future', note: 'registry-row-name journey: reopened at the end' },
  })
  expect(dismissed.status(), `dismiss ${world.suggestion}`).toBeLessThan(300)

  // the seeded defects, open and closed as the registry itself lists them: one head per state under the status grouping
  const heads = new Set(['suggested', 'dismissed'])
  for (const state of ['open', 'closed']) {
    const list = await (await request.get(`/api/v1/projects/${PROJECT}/defects?limit=25&state=${state}`)).json()
    for (const d of list.data ?? []) heads.add(defectHead(d.state))
  }
  expect(heads.size, 'the seed ships a defect (its row is a treeitem to read)').toBeGreaterThan(2)
  world.heads = [...heads, 'muted']

  const cases = await (await request.get(`/api/v1/projects/${PROJECT}/testcases?limit=1`)).json()
  const caseId = (cases.data ?? [])[0]?.id as string | undefined
  expect(caseId, 'the seed ships a testcase (the mute needs a case)').toBeTruthy()
  const mute = await request.post(`/api/v1/projects/${PROJECT}/mutes`, {
    data: { caseIds: [caseId], reason: MUTE_REASON },
  })
  expect(mute.status(), 'create the mute').toBeLessThan(300)
  // the create answers the created mutes as a LIST (measured: {"data":[{"id":…}]})
  const body = (await mute.json()) as { data?: Array<{ id?: string }>; id?: string }
  world.mute = body.data?.[0]?.id ?? body.id ?? ''
  expect(world.mute, 'the mute answer carries an id').toBeTruthy()
})

test.afterAll(async ({ request }) => {
  // the shared server as it was found: every answer read, none assumed
  if (world.suggestion) {
    const reopened = await request.post(`/api/v1/projects/${PROJECT}/triage/queue/${world.suggestion}/reopen`, { data: {} })
    expect(reopened.status(), `reopen ${world.suggestion}`).toBeLessThan(300)
  }
  if (world.mute) {
    const deleted = await request.delete(`/api/v1/projects/${PROJECT}/mutes/${world.mute}`)
    expect(deleted.status(), `delete the mute ${world.mute}`).toBeLessThan(300)
  }
  // and a mute of this world that no answer named is swept by its reason
  const mutes = await (await request.get(`/api/v1/projects/${PROJECT}/mutes?limit=50`)).json()
  for (const m of (mutes.data ?? []) as Array<{ id: string; reason?: string }>) {
    if (m.id === world.mute || m.reason !== MUTE_REASON) continue
    const swept = await request.delete(`/api/v1/projects/${PROJECT}/mutes/${m.id}`)
    expect(swept.status(), `sweep the mute ${m.id} of this world`).toBeLessThan(300)
  }
})

// ── the readers ──────────────────────────────────────────────────────────

/** every row inside the lane's box: the lane's scroll gap closed by a taller
 *  viewport (its width never moves), polled: a journey waits on a stable fact */
async function everyRowInView(page: Page): Promise<void> {
  const gap = () =>
    page.locator(LIST).evaluate((el) => {
      let c: Element | null = el.parentElement
      while (c && !(c.scrollHeight > c.clientHeight + 2 && /(auto|scroll)/.test(getComputedStyle(c).overflowY))) c = c.parentElement
      // the lane's own scroller; else the document under the list's last row
      if (c) return c.scrollHeight - c.clientHeight
      const last = el.lastElementChild?.getBoundingClientRect().bottom ?? 0
      return Math.max(0, Math.ceil(last - window.innerHeight))
    })
  // THE PROGRESS GUARD (fix-test-mechanics-batch item 5): the loop
  // continues while the gap SHRINKS — the viewport growth is doing its
  // job — and a reading that stops shrinking (the battery's load: the
  // page grew with the viewport, the gap never closed) aborts NAMING
  // the gap and the iteration. Never a silent clock bump.
  let prev = Number.POSITIVE_INFINITY
  for (let i = 0; i < 8; i++) {
    const g = await gap()
    if (g <= 2) break
    if (g >= prev)
      throw new Error(
        `the viewport grew without progress: the gap holds ${g} at growth ${i + 1} of 8 — the page grows with the viewport (the load-flake's signature); the growth loop stops here and the settle poll below owns the fact`,
      )
    prev = g
    const vp = page.viewportSize()!
    await page.setViewportSize({ width: vp.width, height: vp.height + Math.ceil(g) + 80 })
  }
  // THE WIDENED FACT (item 5): the gap closed AND stable — two
  // consecutive reads ≤ 2 (the page stopped growing; a single read
  // passed on instability's transient instants). The clock stays at the
  // config's 8 s; the message is unchanged.
  let stable = 0
  await expect
    .poll(
      async () => {
        const g = await gap()
        stable = g <= 2 ? stable + 1 : 0
        return stable
      },
      { message: 'every registry row inside the lane’s box (nothing left to scroll; stable across two reads)' },
    )
    .toBeGreaterThanOrEqual(2)
}

type RowKind = 'group' | 'suggestion' | 'defect' | 'mute'

/** a treeitem as the page shows it: the text of each part a name may be
 *  built from (a leaf the page hides reads empty: display none, visibility
 *  hidden, or the clipped-fact mark aria-hidden) and its verb's own name */
interface RowText {
  key: string
  kind: RowKind
  idc: string
  kindChip: string
  facts: string[]
  label: string
  title: string
  count: string
  ovr: string
  verb: string | null
}

async function readRows(page: Page): Promise<RowText[]> {
  return page.locator(`${LIST} li[role="treeitem"]`).evaluateAll((rows) =>
    rows.map((li) => {
      const el = li as HTMLElement
      const shown = (n: Element | null): n is Element =>
        !!n && getComputedStyle(n).display !== 'none' && getComputedStyle(n).visibility !== 'hidden' && n.getAttribute('aria-hidden') !== 'true'
      const text = (sel: string) => {
        const n = li.querySelector(sel)
        return shown(n) ? (n.textContent ?? '') : ''
      }
      const kind: RowKind =
        el.dataset.group !== undefined ? 'group' : el.dataset.defect !== undefined ? 'defect' : el.dataset.suggestion !== undefined ? 'suggestion' : 'mute'
      return {
        key: el.dataset.rowId ?? el.dataset.group ?? '',
        kind,
        idc: text('.idc'),
        kindChip: text('.kind'),
        facts: [...li.querySelectorAll('.fact')].filter(shown).map((f) => f.textContent ?? ''),
        label: text('.ghead-label'),
        title: text('.dname'),
        count: text('.ghead-count'),
        ovr: text('.ovr'),
        verb: li.querySelector('button.dopen')?.getAttribute('aria-label') ?? null,
      }
    }),
  )
}

/** the row's visible text in DOM order as the name should read it: a
 *  registry row (the id chip, the kind chip, the facts, the title, the
 *  override chip) or a group head (the label, the count); an absent part
 *  contributes nothing */
const visibleTokens = (r: RowText) =>
  [r.idc, r.kindChip, ...r.facts, r.label, r.title, r.count, r.ovr].filter((s) => s.trim()).flatMap(tokens)

/** the open verb's compact comma form: the id chip (the kind chip where no
 *  id renders), the state word (the first fact), the count where the kind
 *  has one (a mute has none), the title */
const compactVerb = (r: RowText) =>
  [r.idc || r.kindChip, r.facts[0] ?? '', /^\d+×$/.test(r.facts[1] ?? '') ? r.facts[1]! : '', r.title].filter(Boolean).join(', ')

/** every treeitem's name as Chromium computes it (the accessibility tree,
 *  over CDP), one per row read, in document order */
async function chromiumNames(page: Page, rows: RowText[]): Promise<string[]> {
  const cdp = await page.context().newCDPSession(page)
  try {
    await cdp.send('DOM.enable')
    const { root } = await cdp.send('DOM.getDocument', { depth: 0 })
    const names: string[] = []
    for (const r of rows) {
      const attr = r.kind === 'group' ? 'data-group' : 'data-row-id'
      const { nodeId } = await cdp.send('DOM.querySelector', {
        nodeId: root.nodeId,
        selector: `${LIST} li[role="treeitem"][${attr}="${r.key}"]`,
      })
      expect(nodeId, `${r.kind} ${r.key} resolves in Chromium’s DOM`).toBeTruthy()
      const { nodes } = await cdp.send('Accessibility.getPartialAXTree', { nodeId, fetchRelatives: false })
      expect(nodes[0]?.role?.value, `${r.kind} ${r.key} is a treeitem in the tree`).toBe('treeitem')
      names.push(nodes[0]?.name?.value ?? '')
    }
    return names
  } finally {
    await cdp.detach()
  }
}

// ── the cells ────────────────────────────────────────────────────────────

const VIEWS: Array<{ name: string; path: string }> = [
  { name: 'flat', path: `/projects/${PROJECT}/defects` },
  { name: 'grouped by status', path: `/projects/${PROJECT}/defects?group_by=status` },
]
const TIERS: Array<{ tier: Tier; viewport: { width: number; height: number }; touch: boolean }> = [
  { tier: 'd1440', viewport: { width: 1440, height: 900 }, touch: false },
  { tier: 'm390', viewport: { width: 390, height: 844 }, touch: true },
]

for (const theme of ['light', 'dark'] as Theme[]) {
  for (const t of TIERS) {
    test.describe(`the registry’s names, ${theme}, ${t.tier}`, () => {
      test.use({ viewport: t.viewport, hasTouch: t.touch, isMobile: t.touch, colorScheme: theme, reducedMotion: 'reduce' })

      for (const view of VIEWS) {
        test(`${view.name}: the rule reads zero over every row in view, and every treeitem’s name is the row’s own visible text`, async ({ page, clean }) => {
          await page.addInitScript((th) => localStorage.setItem('testorama.theme', th), theme)
          await page.goto(view.path)
          await page.getByTestId('registry-list').first().waitFor({ state: 'visible', timeout: 20_000 })
          await appReady(page)
          await page.evaluate(() => document.fonts.ready)

          // THE SURFACE IS PRESENT before it is scanned (no vacuous cell):
          // every kind the seed and the cell's world ship, and the heads
          const rows = page.locator(`${LIST} li[role="treeitem"]`)
          await expect(rows.nth(0), 'the registry renders rows').toBeVisible()
          await expect(page.locator(`${LIST} li[data-suggestion]`).first(), 'a suggestion row').toBeAttached()
          if (view.name !== 'flat') {
            // every expected head RENDERED (each once its source's fetch landed)
            for (const key of world.heads) await expect(page.locator(`${LIST} > li[data-group="${key}"]`), `the status grouping’s ${key} head`).toBeAttached()
            // Suggested and Open start expanded, every other group collapsed:
            // open each collapsed head once by its key, so every row is
            // rendered and read
            for (const key of world.heads) {
              const head = page.locator(`${LIST} > li[data-group="${key}"]`)
              if ((await head.getAttribute('aria-expanded')) !== 'true') await head.getByTestId(`registry-group-row-${key}`).click()
              await expect(head, `the ${key} head expanded`).toHaveAttribute('aria-expanded', 'true')
            }
            await expect(page.locator(`${LIST} > li[data-group][aria-expanded="false"]`), 'every group head expanded').toHaveCount(0)
          }
          // the defect row renders under its head once that head is open
          await expect(page.locator(`${LIST} li[data-defect]`).first(), 'the seeded defect row').toBeAttached()
          await expect(page.locator(`${LIST} li[data-row-id="${world.suggestion}"]`), 'the cell’s dismissed suggestion row').toBeAttached()
          await expect(page.locator(`${LIST} li[data-row-id="${world.mute}"]`), 'the cell’s manual mute row').toBeAttached()
          await everyRowInView(page)

          // P-A: the rule
          const scan = await new AxeBuilder({ page }).include(LIST).withRules([RULE]).analyze()
          const fired = scan.violations.flatMap((v) => v.nodes.map((n) => `${v.id}: ${n.target.join(' ')}`))
          expect(fired, `${RULE} over the registry (${view.name}, ${theme}, ${t.tier})`).toEqual([])
          expect(scan.passes.find((p) => p.id === RULE)?.nodes.length ?? 0, 'the rule READ the rows (a pass per treeitem, never silence)').toBeGreaterThanOrEqual(
            await rows.count(),
          )

          // P-B: the names, token for token the visible parts in DOM order
          const read = await readRows(page)
          const names = await chromiumNames(page, read)
          expect(names.length, 'one Chromium name per treeitem').toBe(read.length)
          for (let i = 0; i < read.length; i++) {
            const r = read[i]!
            const name = names[i] ?? ''
            expect(tokens(name), `${r.kind} ${r.key}: the name is the visible parts in DOM order (${JSON.stringify(visibleTokens(r))})`).toEqual(visibleTokens(r))
            expect(name.startsWith('Select '), `${r.key}: the bulk checkbox’s label leads no name`).toBe(false)
            if (r.verb) expect(name.includes(r.verb), `${r.key}: the open verb’s compact name is not inside the row’s name`).toBe(false)
            // P-C: the open verb
            if (r.verb) expect(r.verb, `${r.key}: the open verb keeps its compact name (id, state word, count, title)`).toBe(compactVerb(r))
          }
          await clean('the registry row names')
        })
      }
    })
  }
}

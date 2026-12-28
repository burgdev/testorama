/**
 * THE PLUGIN PROPOSALS JOURNEY (openspec add-plugin-supplied-rules, task
 * 6: "one journey through the real API: a proposal accepted, a switch
 * flipped, the list re-read"): the custom-patterns section carries a
 * plugin's proposals, the Accept verb, the Revoke verb and the project
 * admin's switch, and every click lands on the real API.
 *
 * THE JOURNEY'S OWN PLUGIN (the ds-nav-zen discipline: never mutate the
 * shared seed's DATA; a plugin of this journey's own is the fixture): the
 * recipe's scratch server (just _journey-serve) runs one DETECTOR plugin
 * whose binary is the test double (internal/plugin/testplugin) built from
 * the current tree under .journey/plugins/. The double answers
 * `detector.rules` when TESTPLUGIN_RULES is set, so the journey copies
 * that binary into a plugin directory of its own, writes a manifest that
 * declares `provider:triage.rules` at plugin API 1.3.0, appends the entry
 * to the scratch config's plugins.yaml, and the config manager's hot
 * reload (fsnotify on the config dir) spawns it: the real host asks the
 * rules once, validates them under the text law, and the server's drainer
 * books one `proposed` row per rule into every real project (zone S's
 * booking). A NEW plugin id per run (the id carries the run's stamp) gives
 * every run fresh proposals: the identity is per plugin, so the journey
 * is honest on a re-used scratch server too, and the leftovers of
 * earlier runs (their own plugins, never the seed's data) leave the
 * group before the journey reads a count, through the product's own
 * verbs (sweepEarlierRuns, after the landing). Nothing here compiles: the
 * binary is the recipe's. The justfile recipe is not touched.
 *
 * THE FLOW: the proposals land (read through the API, then in the
 * section's group with the badges and the CPT- ids) → Accept opens the
 * editor prefilled and its save is the accept (the row leaves the group
 * and reads "accepted by" in the main list) → the switch's consequence
 * reads the waiting count, the flip merges them (the answer's true counts
 * in place, no toast) → the list re-read through the API: one accepted,
 * two auto-merged, the opt-in on → Revoke on an auto-merged rule (the
 * strip's consequence, then the tombstone) → the switch off (the last
 * merged rule revoked by the switch). Zero failed fetches on every page.
 *
 * FIX ROUND 4 (the opus UI review of record, round 3) rides the same
 * flow in a REAL browser, where the focus fixup rule applies (jsdom
 * never blurs a control by itself, so the unit pins state the cause;
 * here the effect is observed): the proposals are GROUPED BY PLUGIN
 * (the sub-row carries the id once; a row's badge is the key; P1-1);
 * line 2's members are never clipped at 1440 (P1-2); the switch keeps
 * keyboard focus through a Space-key flip (P1-3); Accept opens with
 * focus on the message field and a landed accept lands on the next
 * proposal's Accept (P1-4); a confirmed revoke lands there too (P2-8).
 */
import { cpSync, appendFileSync, existsSync, mkdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { join, resolve } from 'node:path'
import type { Page } from '@playwright/test'
import { test, appReady, expect } from './helpers'

test.setTimeout(120_000)

const ROOT = resolve(fileURLToPath(new URL('../../..', import.meta.url)))
// a shard of `just journey-shards` serves a world of its own
const JOURNEY = join(ROOT, process.env.TOR_JOURNEY_DIR ?? '.journey')
const PROJECT = 'demo'

interface WirePattern {
  id: string
  lifecycle: string
  proposedBy?: string
  ruleKey?: string
  messageRe: string
  traceRe: string
  active: boolean
  revokedKind?: string
  acceptedBy?: string
}
interface WireOptIn {
  pluginId: string
  autoMerge: boolean
  waiting: number
  merged: number
}

/** register the journey's rules plugin on the scratch server and wait
 *  until the real host booked its proposals into the project */
async function landProposals(page: Page, pluginId: string): Promise<WirePattern[]> {
  const source = join(JOURNEY, 'plugins', 'testorama.journey.detector', 'testplugin')
  if (!existsSync(source))
    throw new Error(
      `pluginRules journey: the recipe's test plugin is not built (${source}); start the scratch server with \`just journey-serve\` (JOURNEY_PORT set) first`,
    )
  const dir = join(JOURNEY, 'plugins', pluginId)
  mkdirSync(dir, { recursive: true })
  cpSync(source, join(dir, 'testplugin'))
  writeFileSync(
    join(dir, 'plugin.yaml'),
    [
      `id: ${pluginId}`,
      'name: Journey rules plugin',
      'version: 1.0.0',
      'api: ">=1.3.0 <2.0.0"',
      'entrypoint: ./testplugin',
      'capabilities: [provider:triage.rules]',
      '',
    ].join('\n'),
  )
  // the plugins list is the file's last top-level key (the recipe's own
  // printf order): appending an entry keeps the document whole
  appendFileSync(
    join(JOURNEY, 'conf', 'plugins.yaml'),
    `  - id: ${pluginId}\n    env:\n      TESTPLUGIN_RULES: ok:3\n`,
  )
  const res = await page.request.get(`/api/v1/projects/${PROJECT}/custom-patterns`)
  expect(res.ok(), 'the custom-patterns list reads').toBe(true)
  let rows: WirePattern[] = []
  await expect
    .poll(
      async () => {
        const listRes = await page.request.get(`/api/v1/projects/${PROJECT}/custom-patterns`)
        if (!listRes.ok()) return 0
        rows = ((await listRes.json()) as { data: WirePattern[] }).data.filter(
          (r) => r.proposedBy === `plugin:${pluginId}`,
        )
        return rows.length
      },
      {
        timeout: 45_000,
        intervals: [250, 500],
        message: `the real host booked the plugin's three proposals (${pluginId}) into ${PROJECT}`,
      },
    )
    .toBe(3)
  expect(rows, 'the real host booked the plugin\u2019s three proposals into the project (the config reload spawned it)').toHaveLength(3)
  expect(rows.every((r) => r.lifecycle === 'proposed' && !r.active), 'every proposal lands proposed and inactive (guard 0)').toBe(true)
  return rows
}

/** remove only this run's `pluginId` list item block from `.journey/conf/plugins.yaml`,
 *  preserving `testorama.journey.detector` and every other plugin entry */
function removePluginBlock(yaml: string, pluginId: string): string {
  const lines = yaml.split('\n')
  const out: string[] = []
  const target = `  - id: ${pluginId}`
  let skipping = false
  for (const line of lines) {
    if (line === target) {
      skipping = true
      continue
    }
    if (skipping) {
      if (line.startsWith('    ') || line === '') continue
      skipping = false
    }
    out.push(line)
  }
  const joined = out.join('\n')
  return joined.endsWith('\n') ? joined : `${joined}\n`
}

/** teardown in strict order: (1) delete `.journey/plugins/<pluginId>` FIRST
 *  so Host.Load cannot auto-discover and re-spawn it, (2) rewrite
 *  `.journey/conf/plugins.yaml` removing only this run's block to trigger
 *  fsnotify reload, (3) poll GET /api/v1/plugins until pluginId disappears
 *  from the active host (retrying past any transient 503 during swap). */
async function teardownPlugin(page: Page, pluginId: string): Promise<void> {
  rmSync(join(JOURNEY, 'plugins', pluginId), { recursive: true, force: true })
  const confPath = join(JOURNEY, 'conf', 'plugins.yaml')
  if (existsSync(confPath)) {
    const prev = readFileSync(confPath, 'utf8')
    const next = removePluginBlock(prev, pluginId)
    if (next !== prev) writeFileSync(confPath, next)
  }
  await expect
    .poll(
      async () => {
        const res = await page.request.get('/api/v1/plugins')
        if (!res.ok()) return true
        const body = (await res.json()) as { data?: { id: string }[] }
        return (body.data ?? []).some((p) => p.id === pluginId)
      },
      {
        timeout: 20_000,
        intervals: [150, 300],
        message: `plugin ${pluginId} unloaded from active host after teardown`,
      },
    )
    .toBe(false)
}

async function readOptIn(page: Page, pluginId: string): Promise<WireOptIn | undefined> {
  const res = await page.request.get(`/api/v1/projects/${PROJECT}/custom-patterns/plugin-opt-ins`)
  expect(res.ok(), 'the opt-in read answers').toBe(true)
  return ((await res.json()) as { data: WireOptIn[] }).data.find((o) => o.pluginId === pluginId)
}

/** the leftovers of earlier runs of this file and of the evidence capture
 *  (THEIR OWN plugins, `testorama.journey.rules*`: never the seed's
 *  data) leave the way through the product's own verbs, switched off
 *  first (OFF revokes what a dead run merged), their accepted rules
 *  deleted (a live human rule of an earlier run would HOLD this run's
 *  same-key proposal at the flip), then their proposals revoked, so the
 *  group holds only THIS run's proposals and the counts below are
 *  absolute on a re-used scratch server too. IT RUNS AFTER THE LANDING:
 *  the config reload that spawned this run's plugin re-books every rules
 *  plugin still running (R-R8: every real project, at every spawn), so a
 *  rule deleted before it would come back as a fresh proposal. */
async function sweepEarlierRuns(page: Page, mine: string): Promise<void> {
  const list = async () =>
    ((await (await page.request.get(`/api/v1/projects/${PROJECT}/custom-patterns`)).json()) as { data: WirePattern[] }).data
  const theirs = (id: string | undefined) => !!id && id.startsWith('testorama.journey.rules') && id !== mine
  const optIns = ((await (await page.request.get(`/api/v1/projects/${PROJECT}/custom-patterns/plugin-opt-ins`)).json()) as {
    data: WireOptIn[]
  }).data
  for (const o of optIns) {
    if (!theirs(o.pluginId) || !o.autoMerge) continue
    const res = await page.request.put(`/api/v1/projects/${PROJECT}/custom-patterns/plugin-opt-ins/${o.pluginId}`, { data: { autoMerge: false } })
    expect(res.ok(), `the leftover switch of ${o.pluginId} reads off again`).toBe(true)
  }
  for (const r of await list()) {
    if (!theirs(r.proposedBy?.replace(/^plugin:/, ''))) continue
    // an ACCEPTED row of an earlier run is a live human rule: its pair
    // would HOLD this run's same-key proposal at the flip (R-R8's gate,
    // the skip the answer counts), so it goes first, by the verb the
    // API keeps for accepted rows
    if (r.lifecycle === 'accepted') {
      const res = await page.request.delete(`/api/v1/projects/${PROJECT}/custom-patterns/${r.id}`)
      expect(res.ok(), `the leftover accepted rule ${r.id} is deleted`).toBe(true)
      continue
    }
    if (r.lifecycle !== 'proposed') continue
    const res = await page.request.post(`/api/v1/projects/${PROJECT}/custom-patterns/${r.id}/revoke`, { data: {} })
    expect(res.ok(), `the leftover proposal ${r.id} is revoked`).toBe(true)
  }
}

/** P1-2 in a real layout: every member of every proposal's second line is
 *  WHOLE: its box is at least its text's natural width, nothing is
 *  clipped or ellipsized (the 350px pane at 1440 is the tightest width) */
async function expectLine2Whole(page: Page): Promise<void> {
  const clipped = await page.evaluate(() => {
    const out: string[] = []
    for (const m of document.querySelectorAll('[data-testid^="plugin-proposal-cpt_"] .cps-pmeta > *')) {
      const el = m as HTMLElement
      const range = document.createRange()
      range.selectNodeContents(el)
      const natural = range.getBoundingClientRect().width
      const cs = getComputedStyle(el)
      if (el.scrollWidth > el.clientWidth + 1 || natural > el.getBoundingClientRect().width + 1 || cs.textOverflow === 'ellipsis')
        out.push(`${el.className}: "${el.textContent?.trim()}"`)
    }
    return out
  })
  expect(clipped, 'no member of line 2 clips or ellipsizes').toEqual([])
}

/** the first strip the accept editor arms: the plain confirm, or the
 *  breadth confirm when the server's preview is above the line */
async function confirmAccept(page: Page): Promise<void> {
  const plain = page.getByTestId('custom-pattern-accept-confirm-ok')
  const breadth = page.getByTestId('custom-pattern-breadth-confirm-ok')
  await expect(plain.or(breadth).first()).toBeVisible()
  await plain.or(breadth).first().click()
}

test('a plugin\u2019s proposals: accepted, switched on, re-read, revoked, switched off, all through the real API', async ({ page, clean }) => {
  await page.goto('/')
  await appReady(page)
  const pluginId = `testorama.journey.rules-${Date.now()}`
  try {
    const proposals = await landProposals(page, pluginId)
    await sweepEarlierRuns(page, pluginId)
    const first = proposals[0]!

    // ── the section: the group with the badges and the ids ──────────
    await page.goto(`/projects/${PROJECT}/defects`)
    await appReady(page)
    await page.getByTestId('custom-patterns-toggle').click()
    const group = page.getByTestId('plugin-proposals')
    await expect(group).toBeVisible()
    await expect(group.getByTestId('tor-section-count')).toHaveText('3')
    const row = page.getByTestId(`plugin-proposal-${first.id}`)
    await expect(row).toBeVisible()
    // GROUPED BY PLUGIN (P1-1): the sub-row carries the plugin's id once,
    // whole; a row's badge is the key alone; no author line on a row
    const head = page.getByTestId(`plugin-proposal-group-${pluginId}`)
    await expect(head).toBeVisible()
    await expect(head.getByTestId(`plugin-proposal-plugin-${pluginId}`)).toHaveText(pluginId)
    await expect(head.getByTestId(`plugin-proposal-plugin-${pluginId}`)).toHaveAttribute('title', pluginId)
    await expect(head.getByTestId(`plugin-proposal-plugin-count-${pluginId}`)).toHaveText('3 waiting')
    await expect(page.getByTestId(`plugin-proposal-badge-${first.id}`)).toHaveText(first.ruleKey!)
    await expect(page.getByTestId(`plugin-proposal-badge-${first.id}`)).toHaveAttribute('title', `plugin ${pluginId} · ${first.ruleKey}`)
    await expect(page.getByTestId(`plugin-proposal-author-${first.id}`)).toHaveCount(0)
    await expect(page.getByTestId(`plugin-proposal-id-${first.id}`)).toHaveAttribute('title', first.id)
    await expect(page.getByTestId(`plugin-proposal-id-${first.id}`)).toHaveText(/^CPT-[0-9A-Z]{7}$/)
    await expect(row.getByTestId(`plugin-proposal-state-${first.id}`)).toHaveText('proposed')
    await expect(group.getByTestId('plugin-proposals-note')).toContainText('matches nothing')
    // P1-2 at the tightest width (the 350px pane at 1440): nothing clips
    await page.setViewportSize({ width: 1440, height: 1000 })
    await expectLine2Whole(page)
    // the switch block, with the consequence BEFORE the flip
    await expect(page.getByTestId(`plugin-opt-in-consequence-${pluginId}`)).toHaveText('Turning it on: 3 proposals waiting, about to be merged.')
    await expect(page.getByTestId(`plugin-opt-in-switch-${pluginId}`)).toHaveAttribute('aria-checked', 'false')
    clean('the section with the proposals and the switch')

    // ── Accept: the editor prefilled, its save is the accept ────────
    const acceptPath = `/api/v1/projects/${PROJECT}/custom-patterns/${first.id}/accept`
    const acceptCall = page.waitForResponse((r) => r.url().endsWith(acceptPath) && r.request().method() === 'POST')
    const acceptVerb = page.getByTestId(`plugin-proposal-accept-${first.id}`)
    await acceptVerb.focus()
    await acceptVerb.click()
    const editor = page.getByTestId('plugin-proposals').getByTestId('plugin-proposal-editor')
    await expect(editor).toBeVisible()
    // P1-4: the editor's message field takes focus (the clicked button is gone)
    await expect(editor.getByTestId('custom-pattern-msg-input')).toBeFocused()
    await expect(editor.getByTestId('custom-pattern-msg-input')).toHaveValue(first.messageRe)
    await expect(editor.getByTestId('custom-pattern-trace-input')).toHaveValue(first.traceRe)
    await expect(editor.getByTestId('custom-pattern-delete')).toHaveCount(0)
    await editor.getByTestId('custom-pattern-accept').click()
    await confirmAccept(page)
    const accepted = await acceptCall
    expect(accepted.status(), 'the accept answers 200').toBe(200)
    expect(accepted.request().method(), 'the accept is a POST on the accept route').toBe('POST')
    // the list re-read: the row left the group and reads as the human's
    await expect(page.getByTestId('plugin-proposals').getByTestId('tor-section-count')).toHaveText('2')
    await expect(page.getByTestId(`custom-patterns-row-${first.id}`)).toContainText('accepted by')
    await expect(page.getByTestId(`custom-patterns-row-${first.id}`)).toContainText(`plugin ${pluginId} · ${first.ruleKey}`)
    await expect(page.getByTestId(`plugin-opt-in-consequence-${pluginId}`)).toHaveText('Turning it on: 2 proposals waiting, about to be merged.')
    // P1-4: focus landed on the proposal that followed the accepted one, never the body
    await expect(page.getByTestId(`plugin-proposal-accept-${proposals[1]!.id}`)).toBeFocused()
    clean('the accept')

    // ── the switch ON: one PUT, the answer's true counts in place ───
    const putPath = `/api/v1/projects/${PROJECT}/custom-patterns/plugin-opt-ins/${pluginId}`
    const putOn = page.waitForResponse((r) => r.url().endsWith(putPath) && r.request().method() === 'PUT')
    const switchEl = page.getByTestId(`plugin-opt-in-switch-${pluginId}`)
    await switchEl.focus()
    await switchEl.press('Space')
    const on = await putOn
    expect(on.status(), 'the flip answers 200').toBe(200)
    expect(on.request().postDataJSON(), 'the body names the way').toEqual({ autoMerge: true })
    const onBody = (await on.json()) as { data: { merged: number; superseded: number; skipped: number } }
    expect(onBody.data).toMatchObject({ merged: 2, superseded: 0, skipped: 0 })
    await expect(page.getByTestId(`plugin-opt-in-result-${pluginId}`)).toContainText('Merged 2, superseded 0, skipped 0.')
    await expect(page.getByTestId(`plugin-opt-in-switch-${pluginId}`)).toHaveAttribute('aria-checked', 'true')
    await expect(page.getByTestId('toast'), 'no success toast rides the flip (the autosave model)').toHaveCount(0)
    // P1-3 in a real browser: the keyboard's focus never left the switch
    // (the in-flight button was never disabled; the re-read swapped nothing)
    await expect(switchEl).toBeFocused()
    for (const p of proposals.slice(1)) {
      const merged = page.getByTestId(`plugin-proposal-${p.id}`)
      await expect(merged.getByTestId(`plugin-proposal-state-${p.id}`)).toHaveText('auto-merged')
      await expect(merged.getByTestId(`plugin-proposal-matched-${p.id}`)).toHaveText('Matched 0')
      await expect(merged).toHaveAttribute('title', new RegExp(`^plugin ${pluginId} · ${p.ruleKey} · author: plugin · accepted by `))
    }
    // P1-2 again with the merged rows on screen: the count stays whole at 1440
    await expectLine2Whole(page)
    clean('the switch on')

    // ── the list re-read through the API ───────────────────────────
    const after = ((await (await page.request.get(`/api/v1/projects/${PROJECT}/custom-patterns`)).json()) as { data: WirePattern[] }).data.filter(
      (r) => r.proposedBy === `plugin:${pluginId}`,
    )
    const byLife = after.reduce<Record<string, number>>((m, r) => ((m[r.lifecycle] = (m[r.lifecycle] ?? 0) + 1), m), {})
    expect(byLife, 'one accepted, two auto-merged').toEqual({ accepted: 1, auto_merged: 2 })
    const optIn = await readOptIn(page, pluginId)
    expect(optIn, 'the opt-in read: on, nothing waiting, two merged').toMatchObject({ autoMerge: true, waiting: 0, merged: 2 })

    // ── Revoke an auto-merged rule: the strip, then the tombstone ───
    const target = proposals[1]!
    await page.getByTestId(`plugin-proposal-revoke-${target.id}`).click()
    const strip = page.getByTestId('plugin-proposal-revoke-confirm')
    await expect(strip).toContainText('ends this rule at once')
    const revokePath = `/api/v1/projects/${PROJECT}/custom-patterns/${target.id}/revoke`
    const revokeCall = page.waitForResponse((r) => r.url().endsWith(revokePath) && r.request().method() === 'POST')
    await page.getByTestId('plugin-proposal-revoke-ok').click()
    expect((await revokeCall).status(), 'the revoke answers 200').toBe(200)
    await expect(page.getByTestId(`custom-patterns-row-${target.id}`)).toContainText('revoked by')
    await expect(page.getByTestId('plugin-proposals').getByTestId('tor-section-count')).toHaveText('1')
    // P2-8: the tombstone has no verb of its own; focus lands on the next
    // proposal's Accept, never the body
    await expect(page.getByTestId(`plugin-proposal-accept-${proposals[2]!.id}`)).toBeFocused()
    clean('the revoke')

    // ── the switch OFF: the last merged rule revoked at once ────────
    const putOff = page.waitForResponse((r) => r.url().endsWith(putPath) && r.request().method() === 'PUT')
    await page.getByTestId(`plugin-opt-in-switch-${pluginId}`).click()
    const off = await putOff
    expect(off.request().postDataJSON()).toEqual({ autoMerge: false })
    const offBody = (await off.json()) as { data: { revoked: number } }
    expect(offBody.data.revoked, 'one rule was still merged: the switch revoked it').toBe(1)
    await expect(page.getByTestId(`plugin-opt-in-result-${pluginId}`)).toContainText('Revoked 1 auto-merged rule')
    await expect(page.getByTestId(`plugin-opt-in-switch-${pluginId}`)).toHaveAttribute('aria-checked', 'false')
    await expect(page.getByTestId('plugin-proposals')).toHaveCount(0)
    const last = proposals[2]!
    await expect(page.getByTestId(`custom-patterns-row-${last.id}`)).toContainText('revoked by the switch')
    // the final read: the accepted row stands (a human ratified it), the two others revoked
    const optInOff = await readOptIn(page, pluginId)
    expect(optInOff).toMatchObject({ autoMerge: false, waiting: 0, merged: 0 })
    clean('the switch off')
  } finally {
    await teardownPlugin(page, pluginId)
  }
})

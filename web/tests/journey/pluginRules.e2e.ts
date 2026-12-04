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
 */
import { cpSync, appendFileSync, existsSync, mkdirSync, writeFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { join, resolve } from 'node:path'
import type { Page } from '@playwright/test'
import { test, appReady, expect } from './helpers'

test.setTimeout(120_000)

const ROOT = resolve(fileURLToPath(new URL('../../..', import.meta.url)))
const JOURNEY = join(ROOT, '.journey')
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
  const read = async () =>
    ((await (await page.request.get(`/api/v1/projects/${PROJECT}/custom-patterns`)).json()) as { data: WirePattern[] }).data.filter(
      (r) => r.proposedBy === `plugin:${pluginId}`,
    )
  let rows = await read()
  for (const deadline = Date.now() + 45_000; rows.length < 3 && Date.now() < deadline; ) {
    await page.waitForTimeout(500)
    rows = await read()
  }
  expect(rows, 'the real host booked the plugin\u2019s three proposals into the project (the config reload spawned it)').toHaveLength(3)
  expect(rows.every((r) => r.lifecycle === 'proposed' && !r.active), 'every proposal lands proposed and inactive (guard 0)').toBe(true)
  return rows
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
  await expect(page.getByTestId(`plugin-proposal-badge-${first.id}`)).toHaveText(`plugin ${pluginId} · ${first.ruleKey}`)
  await expect(page.getByTestId(`plugin-proposal-author-${first.id}`)).toHaveText('author: plugin')
  await expect(page.getByTestId(`plugin-proposal-id-${first.id}`)).toHaveAttribute('title', first.id)
  await expect(page.getByTestId(`plugin-proposal-id-${first.id}`)).toHaveText(/^CPT-[0-9A-Z]{7}$/)
  await expect(row).toContainText('matches nothing')
  // the switch block, with the consequence BEFORE the flip
  await expect(page.getByTestId(`plugin-opt-in-consequence-${pluginId}`)).toHaveText('Turning it on: 3 proposals waiting, about to be merged.')
  await expect(page.getByTestId(`plugin-opt-in-switch-${pluginId}`)).toHaveAttribute('aria-checked', 'false')
  await clean('the section with the proposals and the switch')

  // ── Accept: the editor prefilled, its save is the accept ────────
  const acceptPath = `/api/v1/projects/${PROJECT}/custom-patterns/${first.id}/accept`
  const acceptCall = page.waitForResponse((r) => r.url().endsWith(acceptPath) && r.request().method() === 'POST')
  await page.getByTestId(`plugin-proposal-accept-${first.id}`).click()
  const editor = page.getByTestId('plugin-proposals').getByTestId('plugin-proposal-editor')
  await expect(editor).toBeVisible()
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
  await clean('the accept')

  // ── the switch ON: one PUT, the answer's true counts in place ───
  const putPath = `/api/v1/projects/${PROJECT}/custom-patterns/plugin-opt-ins/${pluginId}`
  const putOn = page.waitForResponse((r) => r.url().endsWith(putPath) && r.request().method() === 'PUT')
  await page.getByTestId(`plugin-opt-in-switch-${pluginId}`).click()
  const on = await putOn
  expect(on.status(), 'the flip answers 200').toBe(200)
  expect(on.request().postDataJSON(), 'the body names the way').toEqual({ autoMerge: true })
  const onBody = (await on.json()) as { data: { merged: number; superseded: number; skipped: number } }
  expect(onBody.data).toMatchObject({ merged: 2, superseded: 0, skipped: 0 })
  await expect(page.getByTestId(`plugin-opt-in-result-${pluginId}`)).toContainText('Merged 2, superseded 0, skipped 0.')
  await expect(page.getByTestId(`plugin-opt-in-switch-${pluginId}`)).toHaveAttribute('aria-checked', 'true')
  await expect(page.getByTestId('toast'), 'no success toast rides the flip (the autosave model)').toHaveCount(0)
  for (const p of proposals.slice(1)) {
    await expect(page.getByTestId(`plugin-proposal-${p.id}`)).toContainText('auto-merged')
    await expect(page.getByTestId(`plugin-proposal-author-${p.id}`)).toContainText('accepted by')
  }
  await clean('the switch on')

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
  await clean('the revoke')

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
  await clean('the switch off')
})

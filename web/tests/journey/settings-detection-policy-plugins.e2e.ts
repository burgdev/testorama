/**
 * Journey: the detection policy editor's PLUGIN TYPES (openspec
 * add-detector-plugin-protocol, task 10; the policy picker's precedent is
 * settings-detection-policy.e2e.ts) on the REAL scratch server, the loop
 * tasks.md names:
 *
 *   enable a plugin type from the picker → see its state → an operator
 *   disables the plugin → see the honest note → enabled again → running
 *   again → the policy is reset for the journeys after it.
 *
 * THE PREREQUISITES (they land with the server half of the same change,
 * tasks 1, 2 and 7): the scratch server boots with ONE detector plugin
 * whose manifest declares `provider:triage.detector` and a primary-role
 * type (the test plugin in detector mode, under the journey's plugin
 * dir), and the candidates read answers `plugins[]`. Until a plugin type
 * is listed this journey SAYS SO and skips; it starts running by itself
 * the moment one is, with no edit here. The anonymous principal of the
 * auth=none scratch server is unstamped, so the instance-plane plugin
 * routes (disable, enable) answer it.
 */
import { test, expect, appReady } from './helpers'
import type { Page } from '@playwright/test'
import type { PluginPolicyCandidate } from '@/api/types'

const URL = '/settings?scope=project&section=detection-policy'

type Candidates = { plugins?: PluginPolicyCandidate[]; tier0?: { active?: number } }

/** ends the journey as a SKIP with a reason. Playwright's test.skip throws
 *  inside a test; the `never` tells the type checker, so every caller can
 *  rely on its guard. EVERY way this journey cannot run ends here, never
 *  in a throw (a server without a project, without the reads, without a
 *  detector plugin): a skip that says why, never a TypeError */
function skip(reason: string): never {
  test.skip(true, reason)
  throw new Error(`unreachable: test.skip did not stop the journey (${reason})`)
}

/** a JSON answer read defensively (a non-JSON body reads as an empty object) */
async function jsonOf<T>(res: { json: () => Promise<unknown> }): Promise<T> {
  return (await res.json().catch(() => ({}))) as T
}

/** the candidates read as the browser's own session sees it (same-origin, the cookie ride) */
async function candidates(page: Page): Promise<{ project: string; plugins: PluginPolicyCandidate[]; tier0: Candidates['tier0'] }> {
  const projects = await page.request.get('/api/v1/projects')
  const list = await jsonOf<{ data?: Array<{ id: string }> }>(projects)
  const project = list.data?.[0]?.id
  if (!project) skip('the scratch server has no project: this journey needs a seeded project')
  const res = await page.request.get(`/api/v1/projects/${encodeURIComponent(project)}/detection-policy/candidates?plane=project`)
  if (res.status() !== 200) skip(`the candidates read answers ${res.status()}, not 200: this journey needs a server with the detection-policy reads (project-settings:read)`)
  const body = await jsonOf<Candidates>(res)
  return { project, plugins: Array.isArray(body.plugins) ? body.plugins : [], tier0: body.tier0 }
}

/** the effective read as the browser sees it */
async function effective(page: Page, project: string): Promise<{ stored?: unknown; fields: Record<string, { effective: unknown; source: string }> }> {
  const res = await page.request.get(`/api/v1/projects/${encodeURIComponent(project)}/detection-policy`)
  if (res.status() !== 200) skip(`the effective read answers ${res.status()}, not 200: this journey needs a server with the detection-policy reads (project-settings:read)`)
  const body = await jsonOf<{ data?: { stored?: unknown; fields: Record<string, { effective: unknown; source: string }> } }>(res)
  if (!body.data?.fields) skip('the effective read carries no fields: this journey needs a server with the detection-policy reads')
  return body.data
}

/** the chip's state under the matching type select, as the page shows it after a fresh load */
async function loadAndReadState(page: Page, project: string): Promise<string> {
  await page.goto(`${URL}&project=${encodeURIComponent(project)}`)
  await appReady(page)
  const chip = page.getByTestId('detection-policy-primary-plugin').getByTestId('detection-policy-state')
  await expect(chip).toBeVisible()
  return (await chip.getAttribute('data-state')) ?? ''
}

test('detection policy plugins: enable a plugin type, see its state; an operator disables the plugin, the honest note; enabled again', async ({ page, clean }) => {
  // 0. the prerequisites: a registered plugin type with the primary role
  const first = await candidates(page)
  const plugin = first.plugins.find((p) => p.role === 'primary')
  if (!plugin) {
    test.skip(true, first.plugins.length === 0
      ? 'the scratch server lists no plugin type yet: add-detector-plugin-protocol tasks 1, 2 and 7 (a detector plugin in the journey plugin dir, the candidates read\'s plugins[]) are prerequisites of this journey'
      : `the scratch server lists no plugin type with the PRIMARY role yet (only ${first.plugins.map((p) => `${p.type}:${p.role}`).join(', ')}): a detector plugin declaring a primary-role type is a prerequisite of this journey`)
    return
  }
  const type = plugin.type
  const project = first.project
  clean('the candidates read lists a plugin type')

  // 1. the editor opens; the customs note states what runs first
  await page.goto(`${URL}&project=${encodeURIComponent(project)}`)
  await appReady(page)
  await expect(page.getByTestId('detection-policy-form')).toBeVisible()
  await expect(page.getByTestId('detection-policy-tier0')).toContainText('Custom patterns run before this policy and outrank it.')
  await expect(page.getByTestId('detection-policy-tier0-facts')).toContainText('active on this project')

  // 2. the plugin type is listed under Active types, whatever its state, and is tickable
  await page.getByTestId('manual-mode-fingerprint_policy.enabled').click()
  const row = page.getByTestId(`detection-policy-type-${type}`)
  await expect(row).toBeVisible()
  await expect(row.getByTestId('detection-policy-state')).toHaveAttribute('data-state', /^[a-z]+$/)
  await page.getByTestId(`detection-policy-tick-${type}`).check()

  // 3. enable it from the picker: the matching type offers it by its role; its state shows under the select
  await page.getByTestId('manual-mode-fingerprint_policy.primary').click()
  await page.getByTestId('detection-policy-primary').click()
  await page.locator('.n-base-select-option').filter({ hasText: type }).first().click()
  const stateLine = page.getByTestId('detection-policy-primary-plugin')
  await expect(stateLine).toBeVisible()
  const seen = (await stateLine.getByTestId('detection-policy-state').getAttribute('data-state')) ?? ''
  expect(seen).toBe(plugin.state)
  clean('the plugin type is chosen; its state shows under the matching type')

  // 4. the write: the pick PUTs at once (autosave, design 10: no Save button, no toast); the server is read
  await expect(page.getByTestId('detection-policy-save')).toHaveCount(0)
  await expect.poll(async () => (await effective(page, project)).fields.primary!.source, { timeout: 10_000 }).toBe('project')
  const saved = await effective(page, project)
  expect(saved.fields.enabled!.effective).toContain(type)
  expect(saved.fields.primary!.effective).toBe(type)
  clean('the policy naming the plugin type is saved')

  // 5. an operator disables the plugin: the admin API, then the page tells the truth on a fresh load
  const disabled = await page.request.post(`/api/v1/plugins/${encodeURIComponent(plugin.pluginId)}/disable`)
  expect(disabled.status(), 'POST /plugins/{id}/disable answers 2xx (the unstamped anonymous principal passes the instance-plane gate)').toBeLessThan(300)
  try {
    expect(await loadAndReadState(page, project)).toBe('disabled')
    await expect(page.getByTestId(`detection-policy-state-note-${type}`)).toContainText('Matching uses the built-in fallback')
    await expect(page.getByTestId('detection-policy-primary-plugin')).toContainText('built-in fallback')
    clean('the disabled plugin reads disabled, with the note that matching uses the built-in fallback')
  } finally {
    // 6. enabled again (whatever the assertions above found): the plugin comes back, the state follows
    const enabled = await page.request.post(`/api/v1/plugins/${encodeURIComponent(plugin.pluginId)}/enable`)
    expect(enabled.status(), 'POST /plugins/{id}/enable answers 2xx').toBeLessThan(300)
  }
  await expect.poll(async () => (await candidates(page)).plugins.find((p) => p.type === type)?.state, { timeout: 45_000 }).toBe('running')
  expect(await loadAndReadState(page, project)).toBe('running')
  await expect(page.getByTestId('detection-policy-primary-plugin')).not.toContainText('built-in fallback')
  clean('the plugin is enabled again and reads running')

  // 7. the policy is reset for the journeys after this one: both rows to Inherit, the stored layer deleted
  await page.getByTestId('inherit-mode-fingerprint_policy.primary').click()
  await page.getByTestId('inherit-mode-fingerprint_policy.enabled').click()
  await expect(page.getByTestId('detection-policy-stop')).toBeVisible()
  await page.getByTestId('detection-policy-stop').click()
  await expect(page.getByText('This project inherits the detection policy again')).toBeVisible()
  expect((await effective(page, project)).stored, 'the stored layer is gone').toBeUndefined()
  clean('the policy is reset')
})

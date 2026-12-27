/**
 * THE MEASURED VIEWS (openspec improve-web-performance): the list the
 * journey gate counts (web-performance.e2e.ts) and the scale family times
 * (scale.e2e.ts), and the fixture both read them on.
 *
 * THE FIXTURE is seed-journey.sh's `--rows` block, in a project of its own
 * (`perf-rows`, ruling R14): one run of 600 results in three suites. Every
 * project view is measured on it, so no other journey's data moves a number.
 */
import { execFileSync } from 'node:child_process'
import { resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const ROOT = resolve(fileURLToPath(new URL('../../..', import.meta.url)))
export const PROJECT = 'perf-rows'
export const REF = 'perf-rows#1'
export const HOME = `/spaces/general/projects/${PROJECT}`

export interface World {
  run: string
  result: string
  caseId: string
}

export interface View {
  name: string
  /** KB compressed (1,024 bytes), the spec's table */
  budget: number
  path: (w: World) => string
  /** the view's rows: what "shown" means for this view */
  ready: string
}

export const VIEWS: View[] = [
  {
    name: 'Projects overview',
    budget: 345,
    path: () => '/projects',
    ready: `[data-testid="project-card-${PROJECT}"], [data-testid="project-row-${PROJECT}"]`,
  },
  { name: 'Storage', budget: 345, path: () => '/storage', ready: 'dd.tor-nums' },
  {
    name: 'Test runs',
    budget: 405,
    path: () => `${HOME}/testruns`,
    // the table at the wide tier, the two-line rows below it
    ready: '[data-testid="testrun-table"] tbody tr, [data-testid="testrun-rows"] li',
  },
  {
    name: 'Test case',
    budget: 390,
    path: (w) => `${HOME}/testcases/${w.caseId}`,
    ready: '[data-testid="case-head"]',
  },
  { name: 'Settings', budget: 430, path: () => '/settings', ready: '[data-testid^="settings-nav-"]' },
  { name: 'Test cases', budget: 450, path: () => `${HOME}/testcases`, ready: '[data-case-row]' },
  {
    name: 'Report with a test open',
    budget: 550,
    path: (w) => `${HOME}/testruns/${w.run}/report#${w.result}`,
    ready: '.rp-detail-body [data-testid]',
  },
  // the demo project's registry: it has defects, the fixture's project none
  {
    name: 'Defects',
    budget: 566,
    path: () => '/spaces/general/projects/demo/defects',
    ready: '[data-testid="registry-list"] [id^="reg-name-"]',
  },
]

/** the data of one server's answer */
export async function read<T>(base: string, path: string): Promise<T> {
  const res = await fetch(`${base}${path}`)
  if (!res.ok) throw new Error(`${path}: ${res.status}`)
  return ((await res.json()) as { data: T }).data
}

/** the fixture, seeded (idempotent by its ref), and what the views name of it */
export async function seedWorld(base: string): Promise<World> {
  execFileSync('bash', [resolve(ROOT, 'web/tests/journey/seed-journey.sh'), base, '--rows'], {
    cwd: ROOT,
    stdio: 'inherit',
  })
  const runs = await read<Array<{ id: string; externalRef?: string }>>(base, `/api/v1/projects/${PROJECT}/testruns?limit=10`)
  const run = runs.find((r) => r.externalRef === REF)?.id
  if (!run) throw new Error(`${REF} is not on the server after its seed`)
  const results = await read<Array<{ id: string; caseId: string; status: string }>>(
    base,
    `/api/v1/projects/${PROJECT}/testruns/${run}/results?limit=200`,
  )
  const failed = results.find((r) => r.status === 'failed')
  if (!failed) throw new Error(`${REF} has no failed result`)
  return { run, result: failed.id, caseId: failed.caseId }
}

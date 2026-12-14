/**
 * Global-globals parity spec (openspec add-run-artifacts, tasks 5+7):
 * the DOM assertion that our Global errors / Global attachments fold
 * MIRRORS the AWESOME report's own globals structure (the vendored
 * report under internal/reports/vendor/awesome is the parity oracle,
 * read AT TEST TIME like the attachment-parity precedent: an upstream
 * change that breaks the mirror fails loudly here).
 *
 * The oracle facts pinned from the vendored app dist:
 *   1. globals are first-class root surfaces: GlobalErrors +
 *      GlobalAttachments tabs exist (their enum + tab strip).
 *   2. the errors surface carries its count and badges it with the
 *      FAILED status when errors exist; the attachments surface counts
 *      its rows.
 *   3. both surfaces GROUP BY ENVIRONMENT (errorsByEnv /
 *      attachmentsByEnv) and render each row through their error /
 *      attachment components with honest empty states.
 *
 * Our mirror (RunGlobalsFold):
 *   errors lead with their count; attachments follow with name + size
 *   rows through the EXISTING AttachmentChip; environment tags ride
 *   each row (the env-grouping mirrored at row level, the TUI's
 *   flattened order); no fold at all when the run carries no globals.
 */
import { afterEach, describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { readFileSync, readdirSync } from 'node:fs'
import { join } from 'node:path'

// the attachment row's AttachmentChip connects the chart theme
// (AttachmentChip.vue:70 useChartTheme, useTheme.ts:97 usePrefsStore),
// which needs an installed pinia; the fold's own assertions are
// structural, so the theme is the sibling specs' fixed mock
vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

import type { RunGlobalsSection } from '@/api/types'
const RunGlobalsFold = (await import('@/components/report/RunGlobalsFold.vue')).default

/** S6 (580c649a) gave the fold its full-body rung: RunGlobalsFold.vue:98
 *  reads `?fs=globals:<id>` through useOverlayRoute, and its immediate
 *  watch (:111 to :130) evaluates `route.query` in SETUP
 *  (useOverlayRoute.ts:62, off the :58 useRoute), so a mount with no
 *  router throws before the first assertion. Every mount carries a real
 *  router (memory history), the runGlobalsFold spec's own posture since
 *  the same landing */
async function mountFold(g: RunGlobalsSection | null) {
  const { createRouter, createMemoryHistory } = await import('vue-router')
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/:pathMatch(.*)*', component: { render: () => null } }],
  })
  await router.push('/report')
  return mount(RunGlobalsFold, {
    props: { project: 'demo', testrunId: 'l1', globals: g },
    global: { plugins: [router] },
  })
}

// the vendored AWESOME report (the parity oracle), resolved from
// web/tests into the repo's internal vendor tree
const AWESOME = join(import.meta.dirname ?? '', '..', '..', 'internal', 'reports', 'vendor', 'awesome')

/** concatenate every app chunk: the tab strip, the enum and both
 *  globals pages live across the app + page chunks */
function awesomeAppSource(): string {
  const files = readdirSync(AWESOME).filter((f) => f.endsWith('.js') && !f.endsWith('.map'))
  return files.map((f) => readFileSync(join(AWESOME, f), 'utf8')).join('\n')
}

const globals = (): RunGlobalsSection => ({
  counts: { errors: 1, attachments: 1, stdout: 0, stderr: 0, total: 2 },
  artifacts: [
    { id: 'ge1', kind: 'error', name: 'environment bootstrap failed', size: 42, source: 'ingested', createdAt: 1, body: 'RuntimeError: DB unreachable', environment: 'default' },
    { id: 'ga2', kind: 'attachment', name: 'ci-stdout.log', mime: 'text/plain', size: 2048, source: 'ingested', createdAt: 2, environment: 'ci' },
  ],
})

afterEach(() => {
  document.body.innerHTML = ''
})

describe('the oracle: the vendored AWESOME report HAS the globals surfaces', () => {
  const src = awesomeAppSource()

  it('globals are first-class root surfaces (the GlobalErrors / GlobalAttachments tabs exist)', () => {
    expect(src).toMatch(/GlobalErrors="globalErrors"/)
    expect(src).toMatch(/GlobalAttachments="globalAttachments"/)
  })

  it('the errors tab counts its errors and badges them FAILED when any exist; the attachments tab counts its rows', () => {
    // the exact minified anatomy: e("globalErrors"), Counter({status:
    // errors.length>0?"failed":void 0, count: errors.length})
    expect(src).toMatch(/globalErrors"\)[\s\S]{0,80}status:\w+\.length>0\?"failed":void 0,count:\w+\.length/)
    expect(src).toMatch(/globalAttachments"\)[\s\S]{0,80}count:\w+\.length/)
  })

  it('both surfaces group by environment and render their rows with honest empty states', () => {
    expect(src).toMatch(/errorsByEnv/)
    expect(src).toMatch(/attachmentsByEnv/)
    expect(src).toMatch(/no-global-errors-results/)
    expect(src).toMatch(/no-attachments-results/)
    // the attachments surface renders rows through the ATTACHMENT item
    // component (type:"attachment" links), never a bespoke row
    expect(src).toMatch(/link:e,type:"attachment"/)
  })
})

describe('our mirror: the fold carries the same structure, our tokens', () => {
  it('errors lead with their count, attachments follow through the EXISTING viewer, environment rides each row', async () => {
    const w = await mountFold(globals())
    // two folds, errors FIRST (their tab order: errors tab rides after
    // attachments in the strip, but the ERROR payload is what the fold
    // exists for: the TUI's flattened order, errors leading)
    const heads = w.findAll('button.csec-head')
    expect(heads.length).toBe(2)
    expect(heads[0]!.text()).toContain('Global errors')
    expect(heads[0]!.text()).toContain('1')
    expect(heads[1]!.text()).toContain('Global attachments')
    expect(heads[1]!.text()).toContain('1')
    // open both: the error row carries its environment tag; the
    // attachment row renders through AttachmentChip (the vendored
    // package's own viewer behind it) with name + size
    await heads[0]!.trigger('click')
    await heads[1]!.trigger('click')
    const text = w.element.textContent ?? ''
    expect(text).toContain('default')
    expect(text).toContain('environment bootstrap failed')
    expect(text).toContain('RuntimeError: DB unreachable')
    expect(text).toContain('ci-stdout.log')
    expect(text).toContain('2.0 KiB')
    const chips = w.findAllComponents({ name: 'AttachmentChip' })
    expect(chips.length).toBe(1)
    // the absent-globals run mirrors their hidden tabs: no fold at all
    const clean = await mountFold(null)
    expect(clean.find('[data-testid="run-globals-fold"]').exists()).toBe(false)
    w.unmount()
    clean.unmount()
  })
})

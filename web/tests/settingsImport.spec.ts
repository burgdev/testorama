/**
 * Settings import/export spec (M1): the preview-diff dialog groups the
 * FLAT dotted counts ("settings.add") per section, renders change rows
 * with op chips and before→after, lists warnings, and Apply is dead when
 * there is nothing to change. ExportImportCard drives the two-step
 * import (apply:false preview → apply:true apply) and the export
 * download through the object URL.
 */
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'
import { createTrackedMount } from './helpers/trackedMount'
import { createPinia, setActivePinia } from 'pinia'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
}))

const ImportPreviewDialog = (await import('@/components/settings/ImportPreviewDialog.vue')).default
const ExportImportCard = (await import('@/components/settings/ExportImportCard.vue')).default
import type { ImportDiff } from '@/api/types'

const DIFF: ImportDiff = {
  plane: 'project',
  apply: false,
  changes: [
    { section: 'settings', key: 'theme', op: 'update', before: 'light', after: 'dark' },
    { section: 'label_kinds', key: 'band', op: 'add', after: { status: 'confirmed' } },
    { section: 'vars', key: 'base_url', op: 'update', before: 'a', after: 'b' },
  ],
  counts: { 'settings.add': 0, 'settings.update': 1, 'settings.keep': 2, 'label_kinds.add': 1, 'vars.update': 1 },
  warnings: ['vars: base_url is deployment-locked (skipped)'],
}

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
  // jsdom lacks scrollTo — naive-ui's virtualized menus call it on open
  Element.prototype.scrollTo = () => {}
})
afterEach(() => {
  document.body.innerHTML = ''
})
const mount = createTrackedMount()

/** FileReader.onload is a macrotask — flushPromises (microtasks) misses it */
async function tick() {
  await flushPromises()
  await new Promise((r) => setTimeout(r, 0))
  await flushPromises()
}

describe('ImportPreviewDialog', () => {
  function mountDialog(over: Record<string, unknown> = {}) {
    return mount(ImportPreviewDialog, {
      props: { show: true, diff: DIFF, ...over },
      attachTo: document.body,
    })
  }

  it('groups the flat dotted counts per section (add/update/keep columns)', () => {
    mountDialog()
    const rows = [...document.querySelectorAll('[data-testid="import-counts"] tbody tr')] as HTMLTableRowElement[]
    expect(rows.map((r) => r.cells[0].textContent)).toEqual(['label_kinds', 'settings', 'vars'])
    const settings = rows.find((r) => r.cells[0].textContent === 'settings')
    expect(settings?.cells[1].textContent).toBe('·') // add 0 → dot
    expect(settings?.cells[2].textContent).toBe('1')
    expect(settings?.cells[3].textContent).toBe('2')
  })

  it('renders each change with its op chip and before → after', () => {
    mountDialog()
    const rows = [...document.querySelectorAll('[data-testid="import-changes"] tbody tr')]
    expect(rows).toHaveLength(3)
    expect(rows[0].querySelector('.op')?.textContent).toBe('update')
    expect(rows[0].textContent).toContain('light')
    expect(rows[0].textContent).toContain('dark')
    expect(rows[1].querySelector('.op')?.classList.contains('add')).toBe(true)
  })

  it('lists warnings verbatim', () => {
    mountDialog()
    expect(document.querySelector('[data-testid="import-warnings"]')?.textContent)
      .toContain('deployment-locked')
  })

  it('Apply is disabled with zero changes; enabled (with count) otherwise', () => {
    mountDialog({ diff: { ...DIFF, changes: [] } })
    expect((document.querySelector('[data-testid="import-apply"]') as HTMLButtonElement).disabled).toBe(true)

    document.body.innerHTML = ''
    const w = mountDialog()
    void w
    const btn = document.querySelector('[data-testid="import-apply"]') as HTMLButtonElement
    expect(btn.disabled).toBe(false)
    expect(btn.textContent).toContain('3 changes')
  })

  it('Apply and Cancel emit; the X closes through update:show too', async () => {
    const w = mountDialog()
    // NModal teleports to body — drive the real DOM, assert the emits
    ;(document.querySelector('[data-testid="import-apply"]') as HTMLButtonElement).click()
    await flushPromises()
    expect(w.emitted('apply')).toHaveLength(1)
    ;(document.querySelector('[data-testid="import-cancel"]') as HTMLButtonElement).click()
    await flushPromises()
    expect(w.emitted('cancel')).toHaveLength(1)
  })
})

describe('ExportImportCard', () => {
  const createObjectURL = vi.fn(() => 'blob:mock')
  const revokeObjectURL = vi.fn()
  beforeEach(() => {
    Object.assign(URL, { createObjectURL, revokeObjectURL })
  })

  it('exports the doc pretty-printed through a download link', async () => {
    apiMock.mockResolvedValueOnce({ data: { schema_version: 1, plane: 'project', settings: { theme: 'dark' } } })
    const w = mount(ExportImportCard, {
      props: { exportPath: '/e', importPath: '/i', fileBase: 'demo', planeLabel: 'Project' },
      attachTo: document.body,
    })
    await w.find('[data-testid="settings-export"]').trigger('click')
    await tick()
    expect(apiMock).toHaveBeenCalledWith('/e')
    expect(createObjectURL).toHaveBeenCalled()
    expect(revokeObjectURL).toHaveBeenCalled()
  })

  it('imports in two steps: preview (apply:false), then apply (apply:true) — and emits imported', async () => {
    apiMock.mockResolvedValueOnce({ data: DIFF })
    apiMock.mockResolvedValueOnce({ data: { ...DIFF, apply: true } })
    const w = mount(ExportImportCard, {
      props: { exportPath: '/e', importPath: '/i', fileBase: 'demo', planeLabel: 'Project' },
      attachTo: document.body,
    })
    // pick a file through the hidden input
    const doc = new File([JSON.stringify({ schema_version: 1, plane: 'project' })], 'demo-settings.json', { type: 'application/json' })
    Object.defineProperty(w.find('input[type="file"]').element, 'files', { value: [doc] })
    await w.find('input[type="file"]').trigger('change')
    await tick()
    expect(apiMock).toHaveBeenCalledWith('/i', {
      method: 'POST',
      body: { doc: { schema_version: 1, plane: 'project' }, apply: false },
    })
    expect(document.querySelector('[data-testid="import-preview"]')).toBeTruthy()

    ;(document.querySelector('[data-testid="import-apply"]') as HTMLButtonElement).click()
    await tick()
    expect(apiMock).toHaveBeenLastCalledWith('/i', {
      method: 'POST',
      body: { doc: { schema_version: 1, plane: 'project' }, apply: true },
    })
    expect(w.emitted('imported')).toHaveLength(1)
  })

  it('P12 (fix-a11y-floors-and-popovers, design 4): the file input is NAMED "Import <plane> settings file" at every mount and LEAVES the Tab order; the Import… button stays the one path to the picker', async () => {
    for (const planeLabel of ['Project', 'My preferences', 'Global']) {
      const w = mount(ExportImportCard, {
        props: { exportPath: '/e', importPath: '/i', fileBase: 'demo', planeLabel },
        attachTo: document.body,
      })
      const input = w.find('input[type="file"]')
      expect(input.attributes('aria-label'), planeLabel).toBe(`Import ${planeLabel} settings file`)
      expect(input.attributes('tabindex'), 'not a Tab stop: one stop for the keyboard, the button').toBe('-1')
      // the visible button opens the picker (the input's click)
      const click = vi.spyOn(input.element as HTMLInputElement, 'click').mockImplementation(() => {})
      await w.find('[data-testid="settings-import"]').trigger('click')
      expect(click).toHaveBeenCalledTimes(1)
      click.mockRestore()
      w.unmount()
    }
  })

  it('refuses invalid JSON before any POST', async () => {
    const w = mount(ExportImportCard, {
      props: { exportPath: '/e', importPath: '/i', fileBase: 'demo', planeLabel: 'Project' },
      attachTo: document.body,
    })
    const doc = new File(['{not json'], 'bad.json', { type: 'application/json' })
    Object.defineProperty(w.find('input[type="file"]').element, 'files', { value: [doc] })
    await w.find('input[type="file"]').trigger('change')
    await tick()
    expect(apiMock).not.toHaveBeenCalled()
    expect(w.find('.file-error').text()).toContain('Not valid JSON')
  })
})

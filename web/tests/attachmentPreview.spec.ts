/**
 * One view of a file, in its row and in its dialog (openspec
 * fix-attachment-viewer-ux, R3, R4, R5; P5, P8, P9, P10, P12, P13, P14, P16).
 *
 * A view is read off the DOM in both places: its kind (`data-view`) and what
 * it draws. Layout (P11, the long file) is the journey's.
 *
 * THE MUTANTS: M6 the link offered without looking whether the file has a
 * page; M9 the dialog without the Markdown view; M10 the table splits on
 * commas alone; M11 XML back to a download; M12 the empty file falls through
 * to "loading"; M15 the switch always offered for JSON; M18 the syntax switch
 * offered for a language the highlighter does not have, or does not colour;
 * M20 the kind without a preview, or the removed file, falls through to
 * "loading".
 */
import { readdirSync, readFileSync, realpathSync } from 'node:fs'
import { join } from 'node:path'
import { afterEach, beforeAll, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount, flushPromises, type VueWrapper } from '@vue/test-utils'
import { createRouter, createMemoryHistory, type Router } from 'vue-router'

vi.mock('@/composables/useTheme', async () => {
  const { ref } = await import('vue')
  return { reapplyTheme: vi.fn(), useTheme: () => ({ mode: ref('system'), resolved: ref('light'), set: vi.fn(), cycle: vi.fn() }) }
})

vi.mock('@/api/client', async () => ({
  api: vi.fn(),
  apiBlob: vi.fn(),
  storedKey: () => '',
  storeKey: () => {},
  downloadUrl: vi.fn(),
  ApiError: class extends Error {},
}))

// the chart needs a canvas: a mark stands for it
vi.mock('@/lib/echartsCore', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/lib/echartsCore')>()),
  VChart: { name: 'VChart', template: '<div data-testid="vchart" />' },
}))

vi.spyOn(console, 'error').mockImplementation(() => {})

const apiBlobMock = vi.mocked((await import('@/api/client')).apiBlob)
const AttachmentChip = (await import('@/components/report/AttachmentChip.vue')).default
const AttachmentPreview = (await import('@/components/report/AttachmentPreview.vue')).default
import { COLOURED_LANGUAGES } from '@/lib/attachmentTypes'
import type { ViewerAttachmentLink } from '@/api/types'
import { LateMarkdownText } from '@/components/late/parts'

// these cells read the part as a second visit does, its code already here
// (the held and failed frames are latePart.spec's and the journey's)
beforeAll(async () => {
  await LateMarkdownText.preload()
})

const textBlob = (text: string): Blob => Object.assign(new Blob([text]), { text: () => Promise.resolve(text) })

interface File {
  name: string
  type: string
  body: string
  size?: number
  missed?: boolean
}
const link = (f: File): ViewerAttachmentLink => ({
  id: 'hash9', name: f.name, contentType: f.type,
  contentLength: f.size ?? new TextEncoder().encode(f.body).length,
  ...(f.missed ? { missed: true } : {}),
})

const flush = async () => {
  await flushPromises()
  await flushPromises()
  // a Markdown frame stays held until it has loaded and sized
  await vi.waitFor(() => expect(document.querySelector('.md-text.sizing')).toBeNull())
}

let mounted: VueWrapper[] = []
async function chip(f: File, opts: { query?: string; href?: string } = {}) {
  apiBlobMock.mockResolvedValue(textBlob(f.body))
  const router: Router = createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/:pathMatch(.*)*', component: { render: () => null } }],
  })
  await router.push(`/testruns/t1/report${opts.query ?? ''}`)
  const w = mount(AttachmentChip, {
    props: { testrunId: 't1', resultId: 'r1', link: link(f), ...(opts.href ? { hrefOverride: opts.href } : {}) },
    global: { plugins: [router] },
    attachTo: document.body,
  })
  mounted.push(w)
  await flush()
  return { w, router }
}

const dialog = () => document.querySelector<HTMLElement>('[data-testid="att-modal"]')
const header = () => document.querySelector<HTMLElement>('[data-testid="tor-fullscreen"] .tor-fs-bar')!
const rowView = (w: VueWrapper) => (w.element as HTMLElement).querySelector<HTMLElement>('[data-view]')
const dialogView = () => dialog()!.querySelector<HTMLElement>('[data-view]')

async function openRow(w: VueWrapper) {
  await w.find('button.att-main').trigger('click')
  await flush()
}
async function openDialog(w: VueWrapper, f: File) {
  await w.find(`[aria-label="Open ${f.name} fullscreen"]`).trigger('click')
  await flush()
}
/** a header control of the dialog, by its name */
const verb = (name: string | RegExp) =>
  Array.from(header().querySelectorAll<HTMLElement>('button, a')).find((el) => {
    const label = el.getAttribute('aria-label') ?? ''
    return typeof name === 'string' ? label === name : name.test(label)
  })
const VIEW_SWITCH = /^(Source code|Rendered view)$/
const SYNTAX_SWITCH = /highlight/
async function press(el: HTMLElement | undefined) {
  expect(el, 'the control exists').toBeDefined()
  el!.click()
  await flush()
}

/** what a view draws: its kind, its words, its table's shape, its frame's
 *  document and its code's language */
function drawn(view: HTMLElement | null) {
  if (!view) return null
  return {
    view: view.dataset.view,
    text: (view.textContent ?? '').trim(),
    cells: Array.from(view.querySelectorAll('tr')).map((tr) => tr.querySelectorAll('td').length),
    frame: view.querySelector('iframe')?.getAttribute('srcdoc') ?? '',
    code: view.querySelector('code')?.className ?? '',
  }
}

beforeEach(() => {
  apiBlobMock.mockReset()
  localStorage.clear()
})
afterEach(async () => {
  for (const w of mounted) w.unmount()
  mounted = []
  document.body.innerHTML = ''
})

const md: File = { name: 'notes.md', type: 'text/markdown', body: '# Head\n\n- one\n- two\n' }
const tsv: File = { name: 'rows.tsv', type: 'text/tab-separated-values', body: 'sku\tname\nA-1\tbolt, 4 mm\n' }
const xml: File = { name: 'order.xml', type: 'application/xml', body: '<order id="7"><line>2</line></order>\n' }
const oneLine = '{"id":12345678901234567890,"rate":1.0,"k":1,"k":2}'
const json: File = { name: 'cart.json', type: 'application/json', body: oneLine }
const chart: File = { name: 'load.echarts.json', type: 'application/json', body: '{"xAxis":{},"yAxis":{},"series":[{"type":"line","data":[1]}]}' }
const yaml: File = { name: 'conf.yaml', type: 'application/yaml', body: 'a: 1\n' }
const python: File = { name: 'run.py', type: 'text/x-python', body: 'def f():\n    return 1\n' }
const csv: File = { name: 'rows.csv', type: 'text/csv', body: 'a,b\n1,2\n' }

describe('Markdown fullscreen (P8)', () => {
  it('opens rendered, shows its source, then is rendered again', async () => {
    const { w } = await chip(md)
    await openDialog(w, md)
    expect(dialogView()!.dataset.view).toBe('markdown')
    expect(dialog()!.querySelector('iframe')!.getAttribute('srcdoc')).toContain('<h1>Head</h1>')
    await press(verb('Source code'))
    expect(dialogView()!.dataset.view).toBe('code')
    expect(dialog()!.querySelector('iframe')).toBeNull()
    expect(dialog()!.textContent).toContain('# Head')
    expect(dialog()!.querySelector('code')!.className).toContain('language-markdown')
    expect(verb(SYNTAX_SWITCH), 'the source of Markdown offers the syntax switch').toBeDefined()
    await press(verb('Rendered view'))
    expect(dialogView()!.dataset.view).toBe('markdown')
  })
})

describe('the row and the dialog show the same view on both sides (P9)', () => {
  it.each([
    ['Markdown', md],
    ['JSON', json],
    ['CSV', csv],
    ['TSV', tsv],
    ['HTML', { name: 'page.html', type: 'text/html', body: '<p>hello</p>' }],
    ['a chart', chart],
    ['text', { name: 'server.log', type: 'text/plain', body: 'hello\n' }],
    ['code', python],
    ['CSS', { name: 'a.css', type: 'text/css', body: 'a{color:red}\n' }],
    ['YAML', yaml],
    ['XML', xml],
    ['an empty file', { name: 'none.txt', type: 'text/plain', body: '' }],
    ['a text past the cap', { name: 'big.log', type: 'text/plain', body: 'x', size: 900_000 }],
    ['Markdown past the cap', { name: 'big.md', type: 'text/markdown', body: 'x', size: 900_000 }],
    ['a chart past the cap', { name: 'big.echarts.json', type: 'application/vnd.echarts+json', body: '{}', size: 900_000 }],
  ] as [string, File][])('%s', async (_kind, f) => {
    const { w } = await chip(f)
    await openRow(w)
    await openDialog(w, f)
    expect(drawn(rowView(w)), 'the row draws a view').not.toBeNull()
    expect(drawn(dialogView())).toEqual(drawn(rowView(w)))
    expect(drawn(dialogView())!.view).not.toBe('loading')
    if (!verb(VIEW_SWITCH)) return
    const before = drawn(dialogView())
    await press(verb(VIEW_SWITCH))
    expect(drawn(dialogView())).toEqual(drawn(rowView(w)))
    expect(drawn(dialogView()), 'a switch that changes nothing is not offered').not.toEqual(before)
  })
})

describe('TSV, XML and the empty file (P10)', () => {
  it('a tab-separated file is a table of two columns, in the row and fullscreen', async () => {
    const { w } = await chip(tsv)
    await openRow(w)
    await openDialog(w, tsv)
    for (const view of [rowView(w), dialogView()]) {
      expect(drawn(view)).toMatchObject({ view: 'table', cells: [2, 2] })
      expect(view!.textContent).toContain('bolt, 4 mm')
    }
  })

  it('a comma-separated file splits on commas, tabs stay in the cell', async () => {
    const f: File = { name: 'a.csv', type: 'text/csv', body: 'a\tb,c\n' }
    const { w } = await chip(f)
    await openRow(w)
    expect(drawn(rowView(w))).toMatchObject({ view: 'table', cells: [2] })
  })

  it('XML shows as code with syntax colours, never a download', async () => {
    const f: File = { ...xml, name: 'order', type: 'application/xml' }
    const { w } = await chip(f)
    expect(w.find('[data-testid="att-download"]').exists()).toBe(false)
    await openRow(w)
    const view = rowView(w)!
    expect(view.dataset.view).toBe('code')
    expect(view.querySelector('code')!.className).toContain('language-markup')
    expect(view.querySelector('order'), 'inert text: nothing of it is parsed into the page').toBeNull()
    expect(view.textContent).toContain('<order id="7">')
  })

  it('an empty file says so in both places and offers no switch', async () => {
    for (const f of [
      { name: 'none.txt', type: 'text/plain', body: '' },
      { name: 'none.md', type: 'text/markdown', body: '' },
      { name: 'none.json', type: 'application/json', body: '' },
      { name: 'none.csv', type: 'text/csv', body: '' },
      { name: 'none.png', type: 'image/png', body: '' },
    ]) {
      const { w } = await chip(f)
      await openRow(w)
      await openDialog(w, f)
      for (const view of [rowView(w), dialogView()]) {
        expect(view!.textContent!.trim(), f.name).toBe('This file is empty.')
      }
      expect(verb(VIEW_SWITCH), f.name).toBeUndefined()
      expect(verb(SYNTAX_SWITCH), f.name).toBeUndefined()
      expect(w.element.textContent!.toLowerCase(), f.name).not.toContain('loading')
      for (const x of mounted) x.unmount()
      mounted = []
      document.body.innerHTML = ''
    }
  })

  it('a table that is cut says so in both places', async () => {
    const f: File = { name: 'long.csv', type: 'text/csv', body: Array.from({ length: 700 }, (_, i) => `${i},x`).join('\n') }
    const { w } = await chip(f)
    await openRow(w)
    await openDialog(w, f)
    for (const view of [rowView(w), dialogView()]) expect(view!.textContent).toContain('showing the first 500 rows')
  })
})

describe('a JSON file reads formatted (P12, P13)', () => {
  const code = (view: HTMLElement | null) => view!.querySelector('code')!.textContent

  it('formatted in the row and fullscreen, the switch shows the file\'s own text', async () => {
    const { w } = await chip(json)
    await openRow(w)
    await openDialog(w, json)
    const formatted = '{\n  "id": 12345678901234567890,\n  "rate": 1.0,\n  "k": 1,\n  "k": 2\n}'
    expect(code(rowView(w))).toBe(formatted)
    expect(code(dialogView())).toBe(formatted)
    expect(dialog()!.querySelector('code')!.className).toContain('language-json')
    await press(verb('Source code'))
    expect(code(dialogView())).toBe(oneLine)
    expect(code(rowView(w))).toBe(oneLine)
    expect(verb(SYNTAX_SWITCH), 'the source keeps its colours').toBeDefined()
  })

  it.each([
    ['that does not parse', '{"a":'],
    ['formatted already, a newline at its end', '{\n  "a": 1\n}\n'],
    ['formatted already, Windows line ends', '{\r\n  "a": 1\r\n}\r\n'],
    ['nested past the bound', '['.repeat(2000) + ']'.repeat(2000)],
  ])('a file %s shows its own text and offers no switch', async (_case, body) => {
    const f: File = { name: 'x.json', type: 'application/json', body }
    const { w } = await chip(f)
    await openRow(w)
    await openDialog(w, f)
    // the highlighter reads Windows line ends as line ends
    expect(code(dialogView())).toBe(body.replace(/\r\n/g, '\n'))
    expect(verb(VIEW_SWITCH)).toBeUndefined()
    expect(dialog()!.querySelector('[role="alert"]')).toBeNull()
    expect(w.find('[aria-label="Source code"]').exists()).toBe(false)
  })

  it('a chart stays a chart, and its source the file\'s own text', async () => {
    const f: File = { name: 'load.json', type: 'application/json', body: '{"xAxis":{},"series":[{"type":"line","data":[1]}]}' }
    const { w } = await chip(f)
    await openDialog(w, f)
    expect(dialogView()!.dataset.view).toBe('chart')
    expect(verb(SYNTAX_SWITCH), 'no syntax switch over a chart').toBeUndefined()
    await press(verb('Source code'))
    expect(code(dialogView())).toBe(f.body)
  })
})

describe('a switch that changes nothing is not offered (P14)', () => {
  it.each([
    ['a YAML file', yaml, false],
    ['the source of a CSV', csv, true],
    ['the source of a TSV', tsv, true],
    ['a plain text file', { name: 'a.log', type: 'text/plain', body: 'x\n' }, false],
  ] as [string, File, boolean][])('%s offers no syntax switch', async (_case, f, toSource) => {
    const { w } = await chip(f)
    await openRow(w)
    await openDialog(w, f)
    if (toSource) await press(verb('Source code'))
    expect(dialogView()!.dataset.view).toBe('code')
    expect(verb(SYNTAX_SWITCH)).toBeUndefined()
    expect(Array.from((w.element as HTMLElement).querySelectorAll('button')).filter((b) => SYNTAX_SWITCH.test(b.getAttribute('aria-label') ?? ''))).toHaveLength(0)
  })

  it('a Python file offers one that changes its colours', async () => {
    const { w } = await chip(python)
    await openDialog(w, python)
    expect(dialog()!.querySelector('code')!.className).toContain('language-python')
    await press(verb(SYNTAX_SWITCH))
    expect(dialog()!.querySelector('code')!.className).toContain('language-text')
  })

  it('every language the switch is offered for is one the package\'s highlighter has', () => {
    const dist = join(realpathSync(join(import.meta.dirname, '..', 'node_modules/@allurereport/web-components')), 'dist')
    const prism = readFileSync(join(dist, readdirSync(dist).find((f) => /^prism-global-.*\.js$/.test(f))!), 'utf8')
    for (const lang of COLOURED_LANGUAGES) {
      expect(prism, lang).toMatch(new RegExp(`\\.languages\\.${lang}=`))
    }
    // the markdown grammar names it for front matter; nothing defines it
    expect(prism, 'no YAML in the package').not.toMatch(/\.languages\.(yaml|yml)=/)
    expect(COLOURED_LANGUAGES.has('csv'), 'CSV tokens draw in the text\'s colour').toBe(false)
  })
})

describe('a link to a file with nothing to preview (P16)', () => {
  const noLoading = () => expect(dialog()!.textContent!.toLowerCase()).not.toContain('loading')

  it('a ZIP says there is no preview and offers the download', async () => {
    const f: File = { name: 'trace.zip', type: 'application/zip', body: 'zip' }
    await chip(f, { query: '?fs=att:hash9' })
    expect(dialog()!.textContent).toContain('No preview for this kind of file')
    noLoading()
    expect(verb('Download trace.zip')).toBeDefined()
    expect(verb('Open trace.zip in a new tab')).toBeDefined()
    expect(apiBlobMock).not.toHaveBeenCalled()
  })

  it('a removed file says so and offers neither download nor new tab', async () => {
    const f: File = { name: 'gone.png', type: 'image/png', body: 'png', missed: true }
    await chip(f, { query: '?fs=att:hash9' })
    expect(dialog()!.textContent).toContain('This file was removed from storage.')
    noLoading()
    expect(header().querySelectorAll('.att-fs-verb, a')).toHaveLength(0)
    expect(verb(/^Download/)).toBeUndefined()
    expect(verb(/new tab/)).toBeUndefined()
    expect(apiBlobMock).not.toHaveBeenCalled()
  })
})

describe('the raw file in the browser (P5)', () => {
  it('the header\'s link is the row\'s own: the bare page, in a new tab', async () => {
    const { w, router } = await chip(md)
    await openDialog(w, md)
    const a = verb('Open notes.md in a new tab') as HTMLAnchorElement
    expect(a.getAttribute('href')).toBe('/testruns/t1/attachments/hash9')
    expect(a.getAttribute('href')).toBe(w.find('[data-testid="att-open-tab"]').attributes('href'))
    expect(a.getAttribute('target')).toBe('_blank')
    expect(a.getAttribute('rel')).toBe('noopener')
    // the order of the header's controls is the row's
    const names = Array.from(header().querySelectorAll('button, a')).map((el) => el.getAttribute('aria-label')!)
    expect(names.slice(0, 4)).toEqual(['Source code', 'Open notes.md in a new tab', 'Download notes.md', 'Maximize'])
    expect(names.at(-1)).toBe('Close notes.md')
    expect(router.currentRoute.value.query.fs).toBe('att:hash9')
  })

  it('a file of the test run has no page, so its dialog has no link', async () => {
    const { w } = await chip(md, { href: '/globals/hash9' })
    await openDialog(w, md)
    expect(verb(/new tab/)).toBeUndefined()
    expect(verb('Download notes.md')).toBeDefined()
  })
})

describe('a rendered HTML preview builds no source', () => {
  it('the view takes no code while it draws the frame', async () => {
    const make = URL.createObjectURL
    const drop = URL.revokeObjectURL
    URL.createObjectURL = vi.fn(() => 'blob:x')
    URL.revokeObjectURL = vi.fn()
    const { w } = await chip({ name: 'p.html', type: 'text/html', body: '<p>hello</p>' })
    await openRow(w)
    expect(rowView(w)?.querySelector('iframe')).not.toBeNull()
    // read, not timed: building the source re-indents the markup, which takes
    // seconds on a file of unclosed comments
    expect(w.findComponent(AttachmentPreview).props('code')).toEqual({})
    URL.createObjectURL = make
    URL.revokeObjectURL = drop
  })
})

describe('the row keeps its info column', () => {
  it('names the MIME type and the size beside the file', async () => {
    const { w } = await chip(python)
    expect(w.find('[data-testid="att-mime"]').text()).toBe(python.type)
    expect(w.find('[data-testid="att-size"]').text()).not.toBe('')
  })
})

describe('a read under way says so in the house words', () => {
  it('"Loading…", with its capital', async () => {
    const { w } = await chip(python)
    apiBlobMock.mockReturnValue(new Promise(() => {}))
    await openRow(w)
    expect(rowView(w)!.textContent!.trim()).toBe('Loading…')
  })
})

// a viewBox-less glyph handed to the package's button draws in raw units:
// the JSON switch's page lost its right and bottom edges
describe('the view switch is drawn whole', () => {
  it('its svg has a viewBox, in the row and in the header', async () => {
    const { w } = await chip(json)
    await openDialog(w, json)
    const row = w.element.querySelector('.att-actions [aria-label="Source code"] svg')
    expect(row?.getAttribute('viewBox'), 'the row').toBe('0 0 24 24')
    expect(verb('Source code')!.querySelector('svg')?.getAttribute('viewBox'), 'the header').toBe('0 0 24 24')
  })
})

describe('the two switches of a formatted JSON are two glyphs', () => {
  it('in the dialog, formatted and source alike', async () => {
    const { w } = await chip(json)
    await openDialog(w, json)
    const glyphs = () => [verb(VIEW_SWITCH)!.innerHTML, verb(SYNTAX_SWITCH)!.innerHTML]
    const formatted = glyphs()
    expect(formatted[0]).toContain('<svg')
    expect(formatted[0]).not.toBe(formatted[1])
    await press(verb('Source code'))
    const source = glyphs()
    expect(source[0]).not.toBe(source[1])
  })
})

/**
 * TorMarkdownEditor specs (openspec fix-case-view task 1/3c): the
 * write/preview toggle, the paste/drop file rules (client-side holds,
 * ![name](attachment:name) inserted, the 5x4MiB cap), and the toolbar's
 * selection wraps; the muted-on-fill law at the drag-over
 * (fix-markdown-editor-drag-fill-words, the source law and its state).
 */
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { beforeEach, describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import TorMarkdownEditor from '@/components/markdown/TorMarkdownEditor.vue'

beforeEach(() => setActivePinia(createPinia()))

function file(name: string, size = 8): File {
  return new File([new Uint8Array(size)], name, { type: 'image/png' })
}

async function editor(props: Record<string, unknown> = {}) {
  const w = mount(TorMarkdownEditor, { props: { project: 'demo', ...props } })
  return w
}

describe('write/preview', () => {
  it('toggles the panes', async () => {
    const w = await editor()
    const ta = () => w.find('[data-testid="md-editor-input"]').element as HTMLElement
    expect(ta().style.display).toBe('')
    await w.find('[data-testid="md-editor-preview"]').trigger('click')
    expect(ta().style.display).toBe('none')
    expect(w.find('[data-testid="md-editor-preview-pane"]').exists()).toBe(true)
  })

  it('the preview renders the draft markdown', async () => {
    const w = await editor()
    await w.find('[data-testid="md-editor-input"]').setValue('# title\n\nbody **bold**')
    await w.find('[data-testid="md-editor-preview"]').trigger('click')
    expect(w.element.querySelector('.tor-md h1')?.textContent).toBe('title')
    expect(w.element.querySelector('.tor-md strong')?.textContent).toBe('bold')
  })
})

describe('the image rules (client-side holds)', () => {
  it('paste inserts the attachment ref and holds the file', async () => {
    const w = await editor()
    await w.find('[data-testid="md-editor-input"]').trigger('paste', {
      clipboardData: { files: [file('shot.png')] },
    })
    const bodyEmitted = w.emitted('update:modelValue')
    expect(bodyEmitted).toBeTruthy()
    const emitted = w.emitted('update:files')
    expect(emitted).toBeTruthy()
    expect(emitted![0][0]).toHaveLength(1)
    expect((emitted![0][0] as File[])[0].name).toBe('shot.png')
    const last = (w.emitted('update:modelValue')!.at(-1) as string[])[0]
    expect(last).toContain('![shot.png](attachment:shot.png)')
  })

  it('drop works the same', async () => {
    const w = await editor()
    await w.find('[data-testid="md-editor"]').trigger('drop', {
      dataTransfer: { files: [file('drop.png')] },
    })
    const emitted = w.emitted('update:files')
    expect(emitted![0][0]).toHaveLength(1)
  })

  it('caps at 5 files', async () => {
    const w = await editor()
    await w.find('[data-testid="md-editor-input"]').trigger('paste', {
      clipboardData: { files: [file('a'), file('b'), file('c'), file('d'), file('e'), file('f')] },
    })
    expect(w.emitted('update:files')![0][0]).toHaveLength(5)
  })

  it('rejects files over 4 MiB', async () => {
    const w = await editor()
    await w.find('[data-testid="md-editor-input"]').trigger('paste', {
      clipboardData: { files: [file('big.png', 5 << 20)] },
    })
    expect(w.emitted('update:files')).toBeUndefined()
  })

  it('uniquifies duplicate names', async () => {
    const w = await editor()
    await w.find('[data-testid="md-editor-input"]').trigger('paste', {
      clipboardData: { files: [file('shot.png')] },
    })
    await w.find('[data-testid="md-editor-input"]').trigger('paste', {
      clipboardData: { files: [file('shot.png')] },
    })
    const files = w.emitted('update:files')![1][0] as File[]
    expect(files.map((f) => f.name)).toEqual(['shot.png', 'shot-2.png'])
  })

  it('the preview shows held files as images', async () => {
    const w = await editor()
    await w.find('[data-testid="md-editor-input"]').trigger('paste', {
      clipboardData: { files: [file('shot.png')] },
    })
    await w.find('[data-testid="md-editor-preview"]').trigger('click')
    const img = w.element.querySelector('img[data-att="shot.png"]') as HTMLImageElement
    expect(img?.src).toMatch(/^blob:/)
  })
})

describe('the toolbar', () => {
  it('wraps the selection in bold', async () => {
    const w = await editor()
    const ta = w.find('[data-testid="md-editor-input"]').element as HTMLTextAreaElement
    await w.find('[data-testid="md-editor-input"]').setValue('make this bold')
    ta.setSelectionRange(10, 14)
    await w.find('[data-testid="md-editor-tool-bold"]').trigger('click')
    expect((w.emitted('update:modelValue')!.at(-1) as string[])[0]).toBe('make this **bold**')
  })

  it('prefixes the current line for lists', async () => {
    const w = await editor()
    await w.find('[data-testid="md-editor-input"]').setValue('item')
    await w.find('[data-testid="md-editor-tool-list"]').trigger('click')
    expect((w.emitted('update:modelValue')!.at(-1) as string[])[0]).toBe('- item')
  })
})

describe('submit', () => {
  it('Ctrl+Enter emits submit', async () => {
    const w = await editor()
    await w.find('[data-testid="md-editor-input"]').trigger('keydown', {
      ctrlKey: true,
      key: 'Enter',
    })
    expect(w.emitted('submit')).toHaveLength(1)
  })
})

// ── fix-markdown-editor-drag-fill-words: the muted-on-fill law (design-system's
// L21) at the drag-over, hover's sibling. The root's `dragging` class (set on
// dragover, cleared on dragleave and drop) fills the root with the accent
// background, and the four muted words on it step to the secondary tier. THE
// SOURCE LAW, the file's own style read as the contrast gate reads it: each
// step-up names the secondary token, each plain rule keeps the muted one. The
// reader takes a selector in ANY position of its rule's comma list (split on
// the commas outside every bracket and quote; the last rule wins), so the
// pins never hinge on a selector leading its own line ──────────────────────────

const FILE = 'src/components/markdown/TorMarkdownEditor.vue'

/** the file's style text: every <style> block, comments blanked (a token
 *  quoted in a comment is never read as a declaration) */
function styleText(rel: string): string {
  return [...readFileSync(join(import.meta.dirname, '..', rel), 'utf8').matchAll(/<style\b[^>]*>([\s\S]*?)<\/style>/g)]
    .map((m) => m[1]!.replace(/\/\*[\s\S]*?\*\//g, ''))
    .join('\n')
}

/** a selector list's comma parts, split on the commas outside every bracket
 *  and quote (`:is(.a, .b)` and `[data-x='a,b']` stay whole) */
function partsOf(selector: string): string[] {
  const out: string[] = []
  let depth = 0
  let quote = ''
  let cur = ''
  for (const ch of selector) {
    if (quote) {
      cur += ch
      if (ch === quote) quote = ''
      continue
    }
    if (ch === '"' || ch === "'") {
      quote = ch
      cur += ch
      continue
    }
    if (ch === '(' || ch === '[') depth++
    if (ch === ')' || ch === ']') depth--
    if (ch === ',' && depth === 0) {
      out.push(cur.trim())
      cur = ''
      continue
    }
    cur += ch
  }
  if (cur.trim()) out.push(cur.trim())
  return out
}

/** the file's plain rules (a selector and its body; a media block's prelude
 *  is never a rule: its inner rules are) */
function rulesOf(style: string): { selector: string; body: string }[] {
  return [...style.matchAll(/([^{}]+)\{([^{}]*)\}/g)].map((m) => ({ selector: m[1]!, body: m[2]! }))
}

/** the LAST `prop` of the rules whose selector list holds `selector` (a part
 *  matching whole); null when no such rule declares it */
function ruleDecl(style: string, selector: string, prop: string): string | null {
  let value: string | null = null
  const decl = new RegExp(`(?:^|[;\\n])\\s*${prop}\\s*:\\s*([^;\\n]+)`, 'g')
  for (const { selector: list, body } of rulesOf(style)) {
    if (!partsOf(list).includes(selector)) continue
    for (const d of body.matchAll(decl)) value = d[1]!.trim()
  }
  return value
}

/** every selector part of the file's rules that paint their text the muted
 *  colour: the word rules and the icon-only controls (outside the text law) */
function mutedRules(style: string): string[] {
  const out: string[] = []
  for (const { selector, body } of rulesOf(style)) {
    if (/(?:^|[;\n])\s*color\s*:\s*var\(--color-text-muted\)\s*(?:;|$)/m.test(body)) out.push(...partsOf(selector))
  }
  return out
}

describe('the drag-over steps the four muted words (fix-markdown-editor-drag-fill-words, the muted-on-fill law L21)', () => {
  const css = styleText(FILE)
  const FILL = '.tme.dragging'
  const WORDS = ['.tme-preview-empty', '.tme-bytes', '.tme-hint', '.tme-note']
  /** the muted rules that draw no word: an icon alone, outside the text law */
  const ICON_ONLY = ['.tme-tool', '.tme-file-x']

  it('the fill: the bound dragging class paints the accent fill on the root', () => {
    expect(ruleDecl(css, FILL, 'background'), 'the fill rule the step-up answers').toBe('var(--color-accent-bg-subtle)')
  })

  it('the source law: each step-up names --color-text-secondary and each plain rule keeps --color-text-muted', () => {
    for (const word of WORDS) {
      expect(ruleDecl(css, `${FILL} ${word}`, 'color'), `the step-up of ${word}`).toBe('var(--color-text-secondary)')
      expect(ruleDecl(css, word, 'color'), `the plain rule of ${word}`).toBe('var(--color-text-muted)')
    }
  })

  it('the four are every muted word the file holds: a fifth is stepped here first', () => {
    const muted = [...new Set(mutedRules(css))].sort()
    expect(muted, 'the muted rules (each a stepped word or an icon-only control)').toEqual([...WORDS, ...ICON_ONLY].sort())
    for (const word of muted.filter((r) => !ICON_ONLY.includes(r))) {
      expect(ruleDecl(css, `${FILL} ${word}`, 'color'), `the step-up of ${word}`).toBe('var(--color-text-secondary)')
    }
  })

  it('the state the step-up rides: dragging is set by dragover and cleared by dragleave and by drop', async () => {
    const w = await editor()
    const root = w.find('[data-testid="md-editor"]')
    const dragging = () => root.classes().includes('dragging')
    expect(dragging()).toBe(false)
    await root.trigger('dragover')
    expect(dragging()).toBe(true)
    await root.trigger('dragleave')
    expect(dragging()).toBe(false)
    await root.trigger('dragover')
    expect(dragging()).toBe(true)
    await root.trigger('drop', { dataTransfer: { files: [] } })
    expect(dragging()).toBe(false)
  })
})

/**
 * TorMarkdownEditor specs (openspec fix-case-view task 1/3c): the
 * write/preview toggle, the paste/drop file rules (client-side holds,
 * ![name](attachment:name) inserted, the 5x4MiB cap), and the toolbar's
 * selection wraps.
 */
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

/**
 * The mobile comments laws (openspec fix-mobile-defects-comments,
 * tasks 2+3 — the vitest leg):
 *
 *  - THE THREAD LAW: a reply rendered as a SIDE-BY-SIDE column beside
 *    its parent (clipped at the viewport edge, controls missing) —
 *    the thread is a COLUMN, the replies nest BELOW the root at full
 *    width, one indent level, GitLab-style.
 *  - THE COMPOSER LAWS (the §4 advisor ruling: keep the textarea, fix
 *    its chrome): footer clusters that never break mid-label, the
 *    Ctrl+Enter hint only where a keyboard exists, 16px input on
 *    touch (iOS zoom), 44px tool targets under (hover:none), the
 *    toolbar's own scrolling row at compact, pointerdown.prevent (the
 *    keyboard stays up), undo-safe insertions, list continuation,
 *    real over-cap feedback.
 */
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { readFileSync } from 'node:fs'

const apiMock = vi.fn()
vi.mock('@/api/client', () => ({
  api: (...a: unknown[]) => apiMock(...a),
  apiBlob: vi.fn(),
  storedKey: () => '',
}))

import CaseCommentsPanel from '@/components/cases/CaseCommentsPanel.vue'
import TorMarkdownEditor from '@/components/markdown/TorMarkdownEditor.vue'
import type { CommentItem } from '@/api/types'

const src = (rel: string) => readFileSync(`src/${rel}`, 'utf8')

const now = Date.now()

function comment(id: string, body: string, over: Partial<CommentItem> = {}): CommentItem {
  return {
    id,
    caseId: 'c1',
    author: 'user:u-1',
    authorName: 'Alice Dev',
    body,
    createdAt: now - 10_000,
    edited: false,
    deleted: false,
    attachments: [],
    ...over,
  }
}

function envelope(data: CommentItem[], roots: number) {
  return { data, page: { total: data.length, roots } }
}

beforeEach(() => {
  setActivePinia(createPinia())
  apiMock.mockReset()
})

// ── THE THREAD LAW ────────────────────────────────────────────────────

describe('a reply nests under its parent (one level, full width)', () => {
  function mountThread() {
    const root = comment('k1', 'the parent note')
    const reply = comment('k2', 'the reply', { parentId: 'k1', createdAt: now - 1000 })
    apiMock.mockResolvedValue(envelope([reply, root], 1))
    const w = mount(CaseCommentsPanel, {
      props: { project: 'p1', caseId: 'c1', canWrite: true, canModerate: false, myActor: 'user:u-1' },
    })
    return { w, root, reply }
  }

  it('the replies list renders BELOW the root, as its sibling in a column — never a side-by-side pane', async () => {
    const { w } = mountThread()
    await flushPromises()
    const thread = w.find('.thread')
    expect(thread.exists()).toBe(true)
    // DOM order: the root article FIRST, the replies list SECOND —
    // the column stack; the landed flex-row put them side by side
    const kids = [...thread.element.children].filter((el) => !el.tagName.startsWith('P'))
    expect(kids[0]!.classList.contains('crow')).toBe(true)
    expect(kids[0]!.classList.contains('root')).toBe(true)
    expect(kids[1]!.classList.contains('replies')).toBe(true)
    // the reply card lives INSIDE the replies list, not beside the root
    const replyCard = w.find('[data-comment="k2"]')
    expect(replyCard.element.closest('.replies')).not.toBeNull()
    w.unmount()
  })

  it('the column + nesting are the CSS law (the source contract)', () => {
    const css = src('components/cases/CaseCommentsPanel.vue')
    const t = css.indexOf('.thread {')
    expect(css.slice(t, css.indexOf('}', t))).toContain('flex-direction: column')
    // the rail: one indent level under the root's chevron column
    const r = css.indexOf('.replies {')
    const rblock = css.slice(r, css.indexOf('}', r))
    expect(rblock).toContain('margin-left: 28px')
    expect(rblock).toContain('border-left')
    // the root row: the chevron rides BESIDE the content
    const root = css.indexOf('.crow.root {')
    expect(css.slice(root, css.indexOf('}', root))).toContain('flex-direction: row')
  })

  it('the thread controls present: the collapse chevron and the reply button on the root', async () => {
    const { w, root } = mountThread()
    await flushPromises()
    expect(w.find(`[data-testid="thread-collapse-${root.id}"]`).exists()).toBe(true)
    expect(w.find(`[data-testid="thread-reply-${root.id}"]`).exists()).toBe(true)
    w.unmount()
  })

  it("the timestamp is one phrase (nowrap) and a long author yields first", () => {
    const css = src('components/cases/CaseCommentsPanel.vue')
    const when = css.indexOf('.cwhen {')
    expect(css.slice(when, css.indexOf('}', when))).toContain('white-space: nowrap')
    const author = css.indexOf('.cauthor {')
    const ablock = css.slice(author, css.indexOf('}', author))
    expect(ablock).toContain('white-space: nowrap')
    expect(ablock).toContain('text-overflow: ellipsis')
  })
})

// ── THE COMPOSER LAWS ─────────────────────────────────────────────────

describe('the composer chrome at mobile width (the §4 ruling)', () => {
  it('the footer is two clusters whose labels never break mid-word', async () => {
    const w = mount(TorMarkdownEditor, { props: { project: 'p1', testid: 'ce' } })
    const row = w.find('.tme-row')
    expect(row.exists()).toBe(true)
    const clusters = w.findAll('.tme-cluster')
    expect(clusters.length).toBe(2)
    // attach lives in the LEFT cluster, the hint + actions in the RIGHT
    expect(clusters[0]!.find('[data-testid="ce-attach"]').exists()).toBe(true)
    expect(clusters[1]!.find('.tme-hint').exists()).toBe(true)
    const css = src('components/markdown/TorMarkdownEditor.vue')
    const attach = css.indexOf('.tme-attach {')
    expect(css.slice(attach, css.indexOf('}', attach))).toContain('white-space: nowrap')
    const hint = css.indexOf('.tme-hint {')
    expect(css.slice(hint, css.indexOf('}', hint))).toContain('white-space: nowrap')
    w.unmount()
  })

  it('the Ctrl+Enter half of the hint only renders where a keyboard exists', () => {
    const w = mount(TorMarkdownEditor, { props: { project: 'p1' } })
    expect(w.find('.tme-hint .kbd').exists()).toBe(true)
    expect(w.find('.tme-hint').text()).toContain('markdown')
    const css = src('components/markdown/TorMarkdownEditor.vue')
    expect(css).toContain('.tme-hint .kbd {\n  display: none;\n}')
    expect(css).toContain('@media (hover: hover) and (pointer: fine) {')
    w.unmount()
  })

  it('the touch chrome: 16px input (no iOS zoom), 44px tools, the toolbar scrolls its own compact row', () => {
    const css = src('components/markdown/TorMarkdownEditor.vue')
    expect(css).toContain('@media (hover: none) and (pointer: coarse)')
    expect(css).toContain('font-size: max(var(--tor-text-md), 16px)')
    const compact = css.slice(css.indexOf('@media (max-width: 640px)'))
    expect(compact).toContain('order: 3')
    expect(compact).toContain('overflow-x: auto')
    // the EDGE LAW: 'start' fades the RIGHT edge (to left)
    expect(compact).toContain(".tme-tools[data-scroll='start']")
    const start = compact.indexOf(".tme-tools[data-scroll='start']")
    expect(compact.slice(start, start + 140)).toContain('to left')
    // 44px targets live under the hover:none gate
    const touch = css.slice(css.indexOf('@media (hover: none) and (pointer: coarse)'))
    expect(touch).toContain('width: 44px')
  })

  it('the tool taps never blur the textarea (pointerdown.prevent) and the input grows (field-sizing)', () => {
    const vue = src('components/markdown/TorMarkdownEditor.vue')
    expect(vue).toContain('@pointerdown.prevent')
    expect(vue).toContain('field-sizing: content')
    // must-fix 2: a MULTILINE composer with list-continue keys 'enter' —
    // iOS 'done' reads as dismiss and misleads
    expect(vue).toContain('enterkeyhint="enter"')
    expect(vue).not.toContain('enterkeyhint="done"')
  })
})

describe('the editor engine (undo-safe edits, list continuation, caps feedback)', () => {
  function mountEditor(over: Record<string, unknown> = {}) {
    const w = mount(TorMarkdownEditor, {
      props: { project: 'p1', testid: 'ce', rows: 4, ...over },
    })
    return w
  }

  function ta(w: ReturnType<typeof mountEditor>) {
    return w.find('textarea[data-testid="ce-input"]')
  }

  it('bold wraps the selection and SELECTS the middle (the undo-safe path)', async () => {
    const w = mountEditor({ modelValue: 'hello world' })
    await ta(w).setValue('hello world')
    const el = ta(w).element as HTMLTextAreaElement
    el.setSelectionRange(0, 5)
    await w.find('[data-testid="ce-tool-bold"]').trigger('click')
    const emitted = w.emitted('update:modelValue')
    expect(emitted?.at(-1)?.[0]).toBe('**hello** world')
    // the review's must-fix 1: the wrap path re-SELECTS the inner text
    // (a bare Bold tap leaves 'hello' ready to type over — the caret
    // must not collapse to the middle's end)
    expect(el.selectionStart).toBe(2)
    expect(el.selectionEnd).toBe(7)
    w.unmount()
  })

  it('bold with NO selection selects the placeholder middle (ready to type over)', async () => {
    const w = mountEditor({ modelValue: '' })
    await ta(w).setValue('hello world')
    const el = ta(w).element as HTMLTextAreaElement
    el.setSelectionRange(0, 0)
    await w.find('[data-testid="ce-tool-bold"]').trigger('click')
    expect(w.emitted('update:modelValue')?.at(-1)?.[0]).toBe('**bold**hello world')
    expect(el.selectionStart).toBe(2)
    expect(el.selectionEnd).toBe(6)
    w.unmount()
  })

  it('a paste-position insertion keeps the held text (no whole-value wipe drift)', async () => {
    const w = mountEditor({ modelValue: '' })
    await ta(w).setValue('line one')
    const el = ta(w).element as HTMLTextAreaElement
    el.setSelectionRange(4, 4)
    await w.find('[data-testid="ce-tool-list"]').trigger('click')
    expect(w.emitted('update:modelValue')?.at(-1)?.[0]).toBe('- line one')
    w.unmount()
  })

  it('Enter continues a list item and increments numbered markers', async () => {
    const w = mountEditor({ modelValue: '- one' })
    await ta(w).setValue('- one')
    const el = ta(w).element as HTMLTextAreaElement
    el.setSelectionRange(5, 5)
    await ta(w).trigger('keydown', { key: 'Enter' })
    expect(w.emitted('update:modelValue')?.at(-1)?.[0]).toBe('- one\n- ')

    await ta(w).setValue('1. first')
    const el2 = ta(w).element as HTMLTextAreaElement
    el2.setSelectionRange(8, 8)
    await ta(w).trigger('keydown', { key: 'Enter' })
    expect(w.emitted('update:modelValue')?.at(-1)?.[0]).toBe('1. first\n2. ')
    w.unmount()
  })

  it('Enter on the EMPTY list item exits the list (the marker is removed)', async () => {
    const w = mountEditor({ modelValue: '- ' })
    await ta(w).setValue('- ')
    const el = ta(w).element as HTMLTextAreaElement
    el.setSelectionRange(2, 2)
    await ta(w).trigger('keydown', { key: 'Enter' })
    expect(w.emitted('update:modelValue')?.at(-1)?.[0]).toBe('')
    w.unmount()
  })

  it('Ctrl+Enter submits; plain prose Enter is left to the browser (no list law)', async () => {
    const w = mountEditor({ modelValue: 'just text' })
    await ta(w).setValue('just text')
    await ta(w).trigger('keydown', { key: 'Enter', ctrlKey: true })
    expect(w.emitted('submit')).toHaveLength(1)
    // a plain Enter over non-list text does not rewrite the body
    await ta(w).trigger('keydown', { key: 'Enter' })
    expect(w.emitted('update:modelValue')).toBeUndefined()
    w.unmount()
  })

  it('an over-cap file drop gets REAL feedback (the discarded voids became words)', async () => {
    const w = mountEditor({ canAttach: true })
    const big = new File([new Uint8Array(5 << 20)], 'huge.png', { type: 'image/png' })
    // jsdom has no DataTransfer: the drop event carries a plain
    // stand-in with the files array (the handler only reads .files)
    await w.find('.tme').trigger('drop', { dataTransfer: { files: [big] } })
    expect(w.find('[data-testid="md-editor-note"]').exists()).toBe(true)
    expect(w.find('[data-testid="md-editor-note"]').text()).toContain('4 MiB cap')
    w.unmount()
  })
})

/**
 * The one clipboard helper's contract (add-design-system S1, task 1.6
 * — DESIGN.md §2.3, review M3d): the secure-context API when present,
 * else the execCommand fallback whose textarea mounts INSIDE the
 * active layer — the caller's ANCHOR's `[data-tor-layer]` first, then
 * the active element's (Safari/Firefox never focus a clicked button,
 * so `document.activeElement` stays `body` while the button sits in
 * the open dialog — the anchor, not the focus, knows the layer), else
 * `body`. A textarea on `body` while a dialog is open sits in an
 * inert subtree and `select()` fails there (the MyTokens scenario:
 * copy a freshly minted token inside its dialog over plain http).
 * Focus and selection are restored after the copy; the promise
 * resolves a boolean.
 *
 * jsdom facts this builds on (probed): `window.isSecureContext` is
 * undefined, `navigator.clipboard` and `document.execCommand` are
 * absent — every test controls them explicitly, and jsdom's natural
 * state (no secure context, no API) IS the fallback path.
 */
import { afterEach, describe, expect, it } from 'vitest'
import { copyText } from '@/lib/clipboard'

/** control the secure-context contract surface */
function setSecureContext(on: boolean): void {
  Object.defineProperty(window, 'isSecureContext', {
    value: on,
    configurable: true,
    writable: true,
  })
}

function setClipboard(writeText?: (text: string) => Promise<void>): void {
  Object.defineProperty(navigator, 'clipboard', {
    value: writeText ? { writeText } : undefined,
    configurable: true,
  })
}

interface ExecProbe {
  command: string
  /** the textarea the fallback mounted, captured DURING the copy */
  textarea: HTMLTextAreaElement | null
  returns: boolean
}

/** stub document.execCommand (absent in jsdom), capturing the textarea
 *  that is mounted when the command runs */
function stubExecCommand(behavior: (probe: ExecProbe) => boolean): { probes: ExecProbe[] } {
  const probes: ExecProbe[] = []
  Object.defineProperty(document, 'execCommand', {
    value: (command: string): boolean => {
      const active = document.activeElement
      const textarea =
        active instanceof HTMLTextAreaElement && active.style.opacity === '0' ? active : null
      const probe: ExecProbe = { command, textarea, returns: true }
      probes.push(probe)
      return behavior(probe)
    },
    configurable: true,
    writable: true,
  })
  return { probes }
}

/** jsdom has no execCommand and no clipboard: restore the natural state */
afterEach(() => {
  delete (document as { execCommand?: unknown }).execCommand
  delete (navigator as { clipboard?: unknown }).clipboard
  Object.defineProperty(window, 'isSecureContext', {
    value: undefined,
    configurable: true,
    writable: true,
  })
  document.body.innerHTML = ''
})

describe('copyText: the secure-context API path', () => {
  it('uses navigator.clipboard.writeText when the context is secure — resolves true, no fallback', async () => {
    const copied: string[] = []
    setSecureContext(true)
    setClipboard((t) => {
      copied.push(t)
      return Promise.resolve()
    })
    const { probes } = stubExecCommand(() => true)

    await expect(copyText('run_01M6VZA2NM02VB4BP69STV7QT7')).resolves.toBe(true)
    expect(copied).toEqual(['run_01M6VZA2NM02VB4BP69STV7QT7'])
    expect(probes).toEqual([]) // the fallback never ran
  })

  it('a denied write falls through to the fallback (the copy may still land)', async () => {
    setSecureContext(true)
    setClipboard(() => Promise.reject(new Error('denied')))
    const { probes } = stubExecCommand(() => true)

    await expect(copyText('token')).resolves.toBe(true)
    expect(probes.map((p) => p.command)).toEqual(['copy'])
  })

  it('empty text is a failed copy — no API call, no DOM churn', async () => {
    const copied: string[] = []
    setSecureContext(true)
    setClipboard((t) => {
      copied.push(t)
      return Promise.resolve()
    })
    const { probes } = stubExecCommand(() => true)
    const before = document.body.innerHTML

    await expect(copyText('')).resolves.toBe(false)
    expect(copied).toEqual([])
    expect(probes).toEqual([])
    expect(document.body.innerHTML).toBe(before)
  })
})

describe('copyText: the execCommand fallback', () => {
  it('mounts a hidden textarea with the text selected and copies it', async () => {
    const { probes } = stubExecCommand((p) => {
      // DURING the copy: a textarea exists, carries the text, fully selected
      expect(p.textarea?.value).toBe('dfc_01M7TM3S6ABC2DEF4GHI5JKLM')
      expect(p.textarea?.selectionStart).toBe(0)
      expect(p.textarea?.selectionEnd).toBe('dfc_01M7TM3S6ABC2DEF4GHI5JKLM'.length)
      return true
    })

    await expect(copyText('dfc_01M7TM3S6ABC2DEF4GHI5JKLM')).resolves.toBe(true)
    expect(probes).toHaveLength(1)
    // after: nothing left mounted
    expect(document.querySelectorAll('textarea')).toHaveLength(0)
  })

  it('resolves false when execCommand reports failure, and cleans up', async () => {
    const { probes } = stubExecCommand(() => false)
    await expect(copyText('text')).resolves.toBe(false)
    expect(probes).toHaveLength(1)
    expect(document.querySelectorAll('textarea')).toHaveLength(0)
  })

  it('resolves false when execCommand throws', async () => {
    stubExecCommand(() => {
      throw new Error('not supported')
    })
    await expect(copyText('text')).resolves.toBe(false)
    expect(document.querySelectorAll('textarea')).toHaveLength(0)
  })
})

describe('the layer rule: the fallback textarea mounts in the ACTIVE LAYER (M3d)', () => {
  it('a focused element inside [data-tor-layer] → the textarea mounts in that layer, not on body', async () => {
    // the MyTokens shape: a dialog layer is open, the app root OUTSIDE it
    // is inert — a body-mounted textarea would sit in the inert subtree
    // and select() would fail there
    const appRoot = document.createElement('div')
    appRoot.inert = true
    appRoot.innerHTML = '<p>the inerted app behind the dialog</p>'
    document.body.appendChild(appRoot)

    const layer = document.createElement('div')
    layer.setAttribute('data-tor-layer', 'dialog')
    const button = document.createElement('button')
    button.textContent = 'Copy token'
    layer.appendChild(button)
    document.body.appendChild(layer)
    button.focus()
    expect(document.activeElement).toBe(button)

    const { probes } = stubExecCommand((p) => {
      expect(p.textarea?.parentElement).toBe(layer) // INSIDE the layer
      expect(p.textarea?.closest('[data-tor-layer]')).toBe(layer)
      expect(appRoot.contains(p.textarea ?? document.body)).toBe(false)
      return true
    })

    await expect(copyText('tor-secret-token')).resolves.toBe(true)
    expect(probes).toHaveLength(1)
    expect(layer.querySelector('textarea')).toBeNull() // removed after
  })

  it('an UNFOCUSED anchor inside a layer still wins (the Safari/Firefox fix: a clicked <button> is never focused there)', async () => {
    // NO focus() call: in Safari and Firefox clicking a <button> does
    // NOT move focus, so document.activeElement stays <body> while the
    // clicked button sits inside the open dialog layer. The anchor
    // parameter — not the focus — must pick the mount layer, or the
    // textarea lands on body (inert behind the dialog) and select()
    // fails: exactly the MyTokens-over-http copy.
    const appRoot = document.createElement('div')
    appRoot.inert = true
    document.body.appendChild(appRoot)

    const layer = document.createElement('div')
    layer.setAttribute('data-tor-layer', 'dialog')
    const button = document.createElement('button')
    button.textContent = 'Copy token'
    layer.appendChild(button)
    document.body.appendChild(layer)
    // deliberately unfocused — the shape the anchor param exists for
    expect(document.activeElement).toBe(document.body)

    const { probes } = stubExecCommand((p) => {
      expect(p.textarea?.parentElement, 'the UNFOCUSED anchor picks the layer').toBe(layer)
      expect(appRoot.contains(p.textarea ?? document.body)).toBe(false)
      return true
    })

    await expect(copyText('tor-secret-token', button)).resolves.toBe(true)
    expect(probes).toHaveLength(1)
    expect(layer.querySelector('textarea')).toBeNull()
  })

  it('the anchor\'s layer outranks the FOCUSED element\'s layer (anchor first, then activeElement, then body)', async () => {
    const anchorLayer = document.createElement('div')
    anchorLayer.setAttribute('data-tor-layer', 'dialog')
    const anchorButton = document.createElement('button')
    anchorLayer.appendChild(anchorButton)
    const focusLayer = document.createElement('div')
    focusLayer.setAttribute('data-tor-layer', 'sheet')
    const focusButton = document.createElement('button')
    focusLayer.appendChild(focusButton)
    document.body.append(anchorLayer, focusLayer)
    focusButton.focus() // a different layer holds the focus

    const { probes } = stubExecCommand((p) => {
      expect(p.textarea?.parentElement, 'the anchor wins over the focus').toBe(anchorLayer)
      return true
    })

    await expect(copyText('text', anchorButton)).resolves.toBe(true)
    expect(probes).toHaveLength(1)
  })

  it('an anchor outside any layer falls through to the active element\'s layer', async () => {
    const stray = document.createElement('button') // on body, no layer
    document.body.appendChild(stray)
    const layer = document.createElement('div')
    layer.setAttribute('data-tor-layer', 'menu')
    const item = document.createElement('button')
    layer.appendChild(item)
    document.body.appendChild(layer)
    item.focus()

    const { probes } = stubExecCommand((p) => {
      expect(p.textarea?.parentElement, 'no anchor layer → the focus layer').toBe(layer)
      return true
    })

    await expect(copyText('text', stray)).resolves.toBe(true)
    expect(probes).toHaveLength(1)
  })

  it('no active layer → the textarea mounts on document.body', async () => {
    const button = document.createElement('button')
    document.body.appendChild(button)
    button.focus()

    const { probes } = stubExecCommand((p) => {
      expect(p.textarea?.parentElement).toBe(document.body)
      return true
    })

    await expect(copyText('text')).resolves.toBe(true)
    expect(probes).toHaveLength(1)
  })

  it('a DEEPER nested layer wins: closest, not any layer', async () => {
    const outer = document.createElement('div')
    outer.setAttribute('data-tor-layer', 'sheet')
    const inner = document.createElement('div')
    inner.setAttribute('data-tor-layer', 'menu')
    const item = document.createElement('button')
    inner.appendChild(item)
    outer.appendChild(inner)
    document.body.appendChild(outer)
    item.focus()

    const { probes } = stubExecCommand((p) => {
      expect(p.textarea?.parentElement).toBe(inner)
      return true
    })

    await expect(copyText('text')).resolves.toBe(true)
    expect(probes).toHaveLength(1)
  })
})

describe('focus and selection are restored after the copy', () => {
  it('a focused text input regains focus AND its caret/selection', async () => {
    const input = document.createElement('input')
    input.value = 'already-typing-here'
    document.body.appendChild(input)
    input.focus()
    input.setSelectionRange(2, 9)
    expect(document.activeElement).toBe(input)

    stubExecCommand(() => true)
    await expect(copyText('elsewhere')).resolves.toBe(true)

    expect(document.activeElement).toBe(input)
    expect(input.selectionStart).toBe(2)
    expect(input.selectionEnd).toBe(9)
  })

  it('a focused button (the dialog case) regains focus', async () => {
    const button = document.createElement('button')
    document.body.appendChild(button)
    button.focus()
    expect(document.activeElement).toBe(button)

    stubExecCommand(() => true)
    await expect(copyText('text')).resolves.toBe(true)
    expect(document.activeElement).toBe(button)
  })

  it('nothing focused → the body stays the active element, no crash', async () => {
    stubExecCommand(() => true)
    await expect(copyText('text')).resolves.toBe(true)
    expect(document.activeElement).toBe(document.body)
  })
})

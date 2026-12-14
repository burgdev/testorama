/**
 * THE one copy helper (add-design-system S1, DESIGN.md §2.3, review
 * M3d): `navigator.clipboard.writeText` when `window.isSecureContext`
 * is true — otherwise a hidden `<textarea>` + `document.execCommand
 * ('copy')` fallback. Copy silently failing over plain http on a LAN
 * (a real self-hosted deployment shape) is the bug this exists for.
 *
 * LAW L3 (fix round, sonnet review): every `navigator.clipboard` /
 * `execCommand('copy'` call BELONGS here — the law's gate lands in S2
 * (`designSystemLaw.spec.ts`) with a KNOWN ratchet seeded by today's
 * stragglers (TagLabelPopup's private fallback, five direct
 * `writeText` views); their slices migrate them onto this helper and
 * the ratchet entries die. The claim is the destination, not the
 * present tree.
 *
 * THE LAYER RULE (fix round): the fallback textarea mounts INSIDE the
 * active layer — the caller's `anchor` element's
 * `closest('[data-tor-layer]')` FIRST, then
 * `document.activeElement?.closest('[data-tor-layer]')`, else
 * `document.body`. The anchor comes first because Safari and Firefox
 * do NOT focus a `<button>` on click — `document.activeElement` stays
 * `body` while the clicked button sits inside the open dialog, so an
 * activeElement-only lookup mounts the textarea on `body` (inert
 * behind the dialog) and `select()` fails there: exactly the
 * MyTokens copy-a-fresh-token-inside-its-dialog case over plain http.
 * A DOM convention, not an import, so `lib/` stays below `ui/`.
 *
 * After the copy the textarea is removed and focus + selection are
 * restored to where they were. Resolves `true` / `false`; the caller
 * (TorCopyButton) announces the result.
 */

/** the container the fallback textarea mounts in: the anchor's layer
 *  if the anchor sits in one (Safari/Firefox never focused it), else
 *  the active element's layer, else the body */
function layerRoot(anchor?: Element | null): HTMLElement {
  const fromAnchor = anchor?.closest('[data-tor-layer]')
  if (fromAnchor instanceof HTMLElement) return fromAnchor
  const active = document.activeElement
  const layer = active instanceof Element ? active.closest('[data-tor-layer]') : null
  return layer instanceof HTMLElement ? layer : document.body
}

interface SavedSelection {
  focus: HTMLElement | null
  /** a text control's caret/range to restore via setSelectionRange */
  start: number | null
  end: number | null
}

function saveSelection(): SavedSelection {
  const focus = document.activeElement instanceof HTMLElement ? document.activeElement : null
  if (
    focus instanceof HTMLTextAreaElement ||
    focus instanceof HTMLInputElement
  ) {
    return { focus, start: focus.selectionStart, end: focus.selectionEnd }
  }
  return { focus, start: null, end: null }
}

function restoreSelection(saved: SavedSelection): void {
  const { focus, start, end } = saved
  if (focus && focus.isConnected) focus.focus()
  if (
    start !== null &&
    end !== null &&
    (focus instanceof HTMLTextAreaElement || focus instanceof HTMLInputElement)
  ) {
    try {
      focus.setSelectionRange(start, end)
    } catch {
      // a non-text input rejects setSelectionRange; focus alone restores
    }
  }
}

/** the execCommand fallback: hidden textarea in the anchor's (or the
 *  active element's) layer, select, copy, remove, restore focus +
 *  selection. */
function copyViaFallback(text: string, anchor?: Element | null): boolean {
  const root = layerRoot(anchor)
  const saved = saveSelection()

  const ta = document.createElement('textarea')
  ta.value = text
  ta.setAttribute('readonly', '') // keep soft keyboards / IMEs out of it
  // out of layout but selectable: fixed at the viewport origin, 1px,
  // transparent — never display:none (select() would no-op in engines)
  ta.style.position = 'fixed'
  ta.style.top = '0'
  ta.style.left = '0'
  ta.style.width = '1px'
  ta.style.height = '1px'
  ta.style.opacity = '0'
  root.appendChild(ta)

  let ok: boolean
  try {
    ta.focus()
    ta.select()
    ta.setSelectionRange(0, text.length)
    ok = typeof document.execCommand === 'function' && document.execCommand('copy')
  } catch {
    ok = false
  } finally {
    ta.remove()
    restoreSelection(saved)
  }
  return ok
}

/** Copy `text` to the clipboard. Tries the async clipboard API when the
 *  context is secure (falling through to the legacy fallback if the
 *  write is denied); resolves whether the copy landed. Empty text is a
 *  failed copy — nothing to copy, no DOM churn.
 *
 * `anchor` is the element the copy was triggered FROM (the clicked
 *  button): the fallback mounts its textarea inside the anchor's
 *  `[data-tor-layer]` — Safari/Firefox never focus a clicked button,
 *  so the anchor, not `document.activeElement`, knows the open layer. */
export async function copyText(text: string, anchor?: Element | null): Promise<boolean> {
  if (!text) return false
  if (window.isSecureContext && navigator.clipboard?.writeText) {
    try {
      await navigator.clipboard.writeText(text)
      return true
    } catch {
      // a denied write is not fatal — the fallback may still land
    }
  }
  return copyViaFallback(text, anchor)
}

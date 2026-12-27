/**
 * The shared popover-key law: ArrowDown and ArrowUp rove over a menu's
 * items and wrap; Esc and the outside press belong to TorPopover's layer
 * (the stack consumes Esc at capture phase and returns focus to the
 * trigger). The handler stands on the menu's own element.
 */
export function popoverKey(items: () => HTMLElement[]) {
  return (e: KeyboardEvent): void => {
    if (e.key !== 'ArrowDown' && e.key !== 'ArrowUp') return
    const list = items()
    if (!list.length) return
    e.preventDefault()
    e.stopPropagation() // the pane's own arrows stay free
    const i = list.findIndex((b) => b === document.activeElement)
    const step = e.key === 'ArrowDown' ? 1 : -1
    list[i < 0 ? 0 : (i + step + list.length) % list.length]?.focus()
  }
}

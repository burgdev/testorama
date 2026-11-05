/**
 * rovingRadio (add-settings-inheritance-ux, review round): the keyboard
 * half of the WAI-ARIA radio pattern for the settings plane's segmented
 * groups (the scope switcher, the InheritableSetting source selector).
 * Roving tabindex lives in the templates (the checked option is the
 * tab stop, the rest -1); this helper answers a keydown with the next
 * active value — arrows cycle, Home/End jump, selection follows focus.
 * Disabled options are skipped (never focused, never selected).
 */
export interface RovingOption<T extends string> {
  value: T
  disabled?: boolean
}

/** the next value a keydown selects, or undefined when unhandled */
export function radioKeyNav<T extends string>(
  key: string,
  options: RovingOption<T>[],
  current: T,
): T | undefined {
  const active = options.filter((o) => !o.disabled)
  if (!active.length) return undefined
  const i = active.findIndex((o) => o.value === current)
  switch (key) {
    case 'ArrowRight':
    case 'ArrowDown':
      return active[(i + 1 + active.length) % active.length]!.value
    case 'ArrowLeft':
    case 'ArrowUp':
      return active[(i - 1 + active.length) % active.length]!.value
    case 'Home':
      return active[0]!.value
    case 'End':
      return active[active.length - 1]!.value
    default:
      return undefined
  }
}

/**
 * THE WALK of a list that is ONE TAB STOP (openspec refine-shell-and-tables,
 * UX34, R10 to R13).
 *
 * A list names each of its stops with a KEY, in the order the arrows meet
 * them: a row, a group's head, the control of a group's note. ONE key is the
 * tab stop (`tabindex` 0 on its control, -1 on every other): the row last
 * focused while the list shows it, else its group's head, else the first.
 * Up and down go to the neighbour, Home and End to the ends.
 *
 * This module answers WHICH key; mounting and focusing stay the host's (a
 * windowed host keeps the stop's row mounted outside its window). The row
 * last focused is kept here, per list, for the visit: a reload starts at the
 * first row. The model is the keyboard walk of `RunsSurface`.
 */
import { computed, shallowReactive } from 'vue'

import type { VirtualSlot } from '@/lib/virtualList'

export type WalkMove = 'prev' | 'next' | 'first' | 'last'

type Press = Pick<KeyboardEvent, 'key' | 'ctrlKey' | 'metaKey' | 'altKey' | 'shiftKey'>

const MOVES: Record<string, WalkMove> = { ArrowUp: 'prev', ArrowDown: 'next', Home: 'first', End: 'last' }

const modified = (e: Press) => e.ctrlKey || e.metaKey || e.altKey || e.shiftKey

/** the move a press asks for; null for another key, or one with a modifier
 *  (the browser's own shortcuts) */
export function walkMove(e: Press): WalkMove | null {
  return modified(e) ? null : (MOVES[e.key] ?? null)
}

/** does the press open the row? Enter or Space; with Ctrl, Meta or Shift it
 *  is left to the browser (a link opens in a new tab or window) */
export function isOpenPress(e: Press): boolean {
  return (e.key === 'Enter' || e.key === ' ') && !e.ctrlKey && !e.metaKey && !e.shiftKey
}

/** on a group's head right opens and left closes: 'toggle' to flip it, 'stay'
 *  for the arrow that asks for what it already is, null for another press */
export function headArrow(e: Press, open: boolean): 'toggle' | 'stay' | null {
  if (modified(e) || (e.key !== 'ArrowRight' && e.key !== 'ArrowLeft')) return null
  return (e.key === 'ArrowRight') === open ? 'stay' : 'toggle'
}

/** where a move goes from `from`; null at an end, and in an empty list. From
 *  a key the list no longer holds, the move lands on an end of the list */
export function walkTarget(keys: readonly string[], from: string, move: WalkMove): string | null {
  const at = keys.indexOf(from)
  if (at < 0) return (move === 'last' ? keys[keys.length - 1] : keys[0]) ?? null
  const to = move === 'first' ? 0 : move === 'last' ? keys.length - 1 : at + (move === 'next' ? 1 : -1)
  return to === at ? null : (keys[to] ?? null)
}

/** one group as the walk reads it: its head, the rows it shows, the key of
 *  its note's control where the note has one */
export interface WalkGroup {
  head: string
  rows: readonly string[]
  note: string | null
}

/** a grouped list's keys in reading order */
export function orderedKeys(groups: readonly WalkGroup[]): string[] {
  return groups.flatMap((g) => (g.note === null ? [g.head, ...g.rows] : [g.head, ...g.rows, g.note]))
}

/** a row last focused: its key, and the heads of its groups, nearest first */
export interface WalkPlace {
  key: string
  heads: readonly string[]
}

/** the list's one tab stop: the row last focused while the list shows it,
 *  else the nearest of its group heads that shows, else the first key */
export function walkStop(keys: readonly string[], place: WalkPlace | undefined): string | null {
  if (place) {
    if (keys.includes(place.key)) return place.key
    const head = place.heads.find((h) => keys.includes(h))
    if (head !== undefined) return head
  }
  return keys[0] ?? null
}

/** the row last focused, per list, for the visit */
const places = shallowReactive(new Map<string, WalkPlace>())

export function useListWalk(list: () => string, keys: () => readonly string[]) {
  const stop = computed(() => walkStop(keys(), places.get(list())))
  function remember(key: string, heads: readonly string[] = []) {
    places.set(list(), { key, heads })
  }
  return { stop, remember }
}

/** focus the control of a key inside `root`: the element carrying
 *  `data-walk`, or the button or link inside it. False where the key is not
 *  mounted. The browser brings a focused control into view */
export function focusWalkKey(root: ParentNode | null, key: string): boolean {
  const held = [...(root?.querySelectorAll<HTMLElement>('[data-walk]') ?? [])].find((el) => el.dataset.walk === key)
  const control = held?.matches('a, button') ? held : held?.querySelector<HTMLElement>('a, button')
  control?.focus()
  return !!control
}

/** a windowed list's slots as its template takes them: the room before the
 *  first row and after the last (the list's two spacers), and between them
 *  the rows, with a gap where the tab stop's row stands outside the window */
export function windowParts(slots: readonly VirtualSlot[]): { lead: number; body: VirtualSlot[]; tail: number } {
  const body = [...slots]
  const lead = body[0]?.pad !== undefined ? body.shift()!.height! : 0
  const tail = body[body.length - 1]?.pad === 'tail' ? body.pop()!.height! : 0
  return { lead, body, tail }
}

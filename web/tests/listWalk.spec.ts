/**
 * U6 (openspec refine-shell-and-tables, UX34, R10 to R13): the walk of a list
 * that is one tab stop. The ordered keys, the stop, where a press goes, a
 * group's note control among the keys, the row last focused per list.
 */
import { describe, expect, it } from 'vitest'

import {
  focusWalkKey,
  headArrow,
  isOpenPress,
  orderedKeys,
  useListWalk,
  walkMove,
  walkStop,
  walkTarget,
  windowParts,
} from '@/lib/listWalk'

const KEYS = ['a', 'b', 'c', 'd']

const press = (key: string, mods: Partial<Record<'ctrlKey' | 'metaKey' | 'altKey' | 'shiftKey', boolean>> = {}) => ({
  key,
  ctrlKey: false,
  metaKey: false,
  altKey: false,
  shiftKey: false,
  ...mods,
})

describe('where a press goes', () => {
  it('next and previous reach the neighbour', () => {
    expect(walkTarget(KEYS, 'b', 'next')).toBe('c')
    expect(walkTarget(KEYS, 'b', 'prev')).toBe('a')
    expect(walkTarget(KEYS, 'c', 'next')).toBe('d')
  })

  it('Home and End reach the ends', () => {
    expect(walkTarget(KEYS, 'c', 'first')).toBe('a')
    expect(walkTarget(KEYS, 'b', 'last')).toBe('d')
  })

  it('at an end the press goes nowhere, at each end', () => {
    expect(walkTarget(KEYS, 'a', 'prev')).toBeNull()
    expect(walkTarget(KEYS, 'a', 'first')).toBeNull()
    expect(walkTarget(KEYS, 'd', 'next')).toBeNull()
    expect(walkTarget(KEYS, 'd', 'last')).toBeNull()
  })

  it('from a key that left the list the press lands on an end of it', () => {
    expect(walkTarget(KEYS, 'gone', 'next')).toBe('a')
    expect(walkTarget(KEYS, 'gone', 'prev')).toBe('a')
    expect(walkTarget(KEYS, 'gone', 'first')).toBe('a')
    expect(walkTarget(KEYS, 'gone', 'last')).toBe('d')
  })

  it('an empty list goes nowhere', () => {
    for (const move of ['prev', 'next', 'first', 'last'] as const) expect(walkTarget([], 'a', move)).toBeNull()
  })

  it('the four walk keys, and none with a modifier the browser owns', () => {
    expect(walkMove(press('ArrowUp'))).toBe('prev')
    expect(walkMove(press('ArrowDown'))).toBe('next')
    expect(walkMove(press('Home'))).toBe('first')
    expect(walkMove(press('End'))).toBe('last')
    for (const key of ['ArrowLeft', 'ArrowRight', 'Enter', ' ', 'Tab', 'j']) expect(walkMove(press(key))).toBeNull()
    for (const mod of ['ctrlKey', 'metaKey', 'altKey', 'shiftKey'] as const) {
      expect(walkMove(press('ArrowDown', { [mod]: true }))).toBeNull()
    }
  })

  it('Enter and Space open; a press with Ctrl, Meta or Shift is the browser\'s', () => {
    expect(isOpenPress(press('Enter'))).toBe(true)
    expect(isOpenPress(press(' '))).toBe(true)
    expect(isOpenPress(press('ArrowDown'))).toBe(false)
    for (const mod of ['ctrlKey', 'metaKey', 'shiftKey'] as const) {
      expect(isOpenPress(press('Enter', { [mod]: true }))).toBe(false)
    }
  })

  it('on a group\'s head right opens and left closes, and the other arrow stays', () => {
    expect(headArrow(press('ArrowRight'), false)).toBe('toggle')
    expect(headArrow(press('ArrowLeft'), true)).toBe('toggle')
    expect(headArrow(press('ArrowRight'), true)).toBe('stay')
    expect(headArrow(press('ArrowLeft'), false)).toBe('stay')
    expect(headArrow(press('ArrowDown'), false)).toBeNull()
    expect(headArrow(press('ArrowLeft', { altKey: true }), true)).toBeNull()
  })
})

describe('the ordered keys', () => {
  it('a group\'s head, its rows, then its note\'s control', () => {
    const keys = orderedKeys([
      { head: 'h1', rows: ['r1', 'r2'], note: 'n1' },
      { head: 'h2', rows: [], note: null },
      { head: 'h3', rows: [], note: 'n3' },
    ])
    expect(keys).toEqual(['h1', 'r1', 'r2', 'n1', 'h2', 'h3', 'n3'])
    expect(walkTarget(keys, 'r2', 'next'), 'the note\'s control is walked').toBe('n1')
    expect(walkTarget(keys, 'n1', 'next')).toBe('h2')
  })
})

describe('the one tab stop', () => {
  it('the row last focused, else the first; none in an empty list', () => {
    expect(walkStop(KEYS, undefined)).toBe('a')
    expect(walkStop(KEYS, { key: 'c', heads: [] })).toBe('c')
    expect(walkStop([], { key: 'c', heads: [] })).toBeNull()
    expect(walkStop([], undefined)).toBeNull()
  })

  it('a row the list no longer shows gives way to its nearest shown head, else the first row', () => {
    const place = { key: 'row', heads: ['leaf-head', 'band-head'] }
    expect(walkStop(['band-head', 'leaf-head', 'x'], place)).toBe('leaf-head')
    expect(walkStop(['x', 'band-head'], place)).toBe('band-head')
    expect(walkStop(['x', 'y'], place)).toBe('x')
  })

  it('is kept per list for the visit', () => {
    let rows = ['a', 'b', 'c']
    const one = useListWalk(() => 'spec:one', () => rows)
    const two = useListWalk(() => 'spec:two', () => rows)
    expect(one.stop.value).toBe('a')
    one.remember('c')
    expect(one.stop.value).toBe('c')
    expect(two.stop.value, 'another list keeps its own').toBe('a')
    // a second mount of the same list (the reader went away and came back)
    expect(useListWalk(() => 'spec:one', () => rows).stop.value).toBe('c')
    rows = ['a', 'b']
    expect(useListWalk(() => 'spec:one', () => rows).stop.value, 'the key left the list').toBe('a')
  })
})

describe('the host\'s helpers', () => {
  it('focuses the control that carries the key, or the one inside the element that does', () => {
    const root = document.createElement('div')
    root.innerHTML = '<a href="#" data-walk="a\u001fb">one</a><div data-walk="note"><button>more</button></div>'
    document.body.appendChild(root)
    expect(focusWalkKey(root, 'a\u001fb')).toBe(true)
    expect(document.activeElement?.textContent).toBe('one')
    expect(focusWalkKey(root, 'note')).toBe(true)
    expect(document.activeElement?.textContent).toBe('more')
    expect(focusWalkKey(root, 'absent')).toBe(false)
    expect(focusWalkKey(null, 'note')).toBe(false)
    root.remove()
  })

  it('splits a window\'s slots into the leading room, the rows and their gaps, and the trailing room', () => {
    expect(windowParts([{ index: 0 }, { index: 1 }])).toEqual({ lead: 0, body: [{ index: 0 }, { index: 1 }], tail: 0 })
    expect(
      windowParts([
        { pad: 'before:0', height: 0 },
        { index: 0 },
        { pad: 'before:5', height: 140 },
        { index: 5 },
        { pad: 'tail', height: 70 },
      ]),
    ).toEqual({ lead: 0, body: [{ index: 0 }, { pad: 'before:5', height: 140 }, { index: 5 }], tail: 70 })
    expect(windowParts([{ pad: 'before:3', height: 105 }, { index: 3 }])).toEqual({ lead: 105, body: [{ index: 3 }], tail: 0 })
  })
})

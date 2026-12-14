/**
 * TorMetaLine's break law and rich items (openspec unify-defects-runs-look,
 * design 7, pin P15): the separator rides INSIDE the fact it follows, the
 * `wbr` comes AFTER that span, the last fact carries no dot, and a wrapped
 * line never starts with a separator. REPLACES anatomy lane F's pin (a wbr
 * before every separator, a wrapped line starting with its dot).
 *
 * The mutants of each pin (run red once, $HOME/.tmp-ci/udl-logs/): put the
 * wbr before the separator; put the separator outside the fact span; drop
 * the nowrap of `.tor-meta-fact`; render the slot outside `.tor-meta-item`.
 */
import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import TorMetaLine from '@/components/ui/TorMetaLine.vue'

const SRC = readFileSync(join(import.meta.dirname, '../../src/components/ui/TorMetaLine.vue'), 'utf8')
const CSS = (/<style scoped>([\s\S]*?)<\/style>/.exec(SRC)?.[1] ?? '').replace(/\/\*[\s\S]*?\*\//g, '')

describe('TorMetaLine: the break law', () => {
  it('each fact holds its item and the dot it follows; the wbr follows the fact', () => {
    const w = mount(TorMetaLine, { props: { items: ['a', 'b', 'c'] } })
    const line = w.get('.tor-meta').element
    const facts = [...line.children].filter((c) => c.classList.contains('tor-meta-fact'))
    expect(facts).toHaveLength(3)
    expect(facts.map((f) => f.querySelector('.tor-meta-item')?.textContent)).toEqual(['a', 'b', 'c'])
    expect(facts.map((f) => f.querySelectorAll('.tor-meta-sep').length)).toEqual([1, 1, 0])
    for (const f of facts.slice(0, 2)) {
      expect(f.lastElementChild?.classList.contains('tor-meta-sep')).toBe(true)
      expect(f.nextElementSibling?.tagName).toBe('WBR')
    }
    expect(facts[2]!.nextElementSibling).toBeNull()
    // the line opens on a fact, never on a break or a dot
    expect(line.firstElementChild).toBe(facts[0])
  })

  it('a wbr never precedes a separator', () => {
    const w = mount(TorMetaLine, { props: { items: ['a', 'b', 'c'] } })
    for (const sep of w.element.querySelectorAll('.tor-meta-sep')) {
      expect(sep.previousElementSibling?.classList.contains('tor-meta-item')).toBe(true)
      expect(sep.previousElementSibling?.tagName).not.toBe('WBR')
    }
  })

  it('dropped items take no separator, a lone item takes none, an all-absent list renders nothing', () => {
    const holes = mount(TorMetaLine, { props: { items: [null, 'a', '', false, 'b', undefined] } })
    expect(holes.findAll('.tor-meta-sep')).toHaveLength(1)
    expect(holes.findAll('.tor-meta-fact')).toHaveLength(2)
    expect(mount(TorMetaLine, { props: { items: ['only'] } }).findAll('.tor-meta-sep')).toHaveLength(0)
    expect(mount(TorMetaLine, { props: { items: [null, false, ''] } }).find('.tor-meta').exists()).toBe(false)
  })

  it('the separator is aria-hidden and the fact is one unbreakable unit', () => {
    const w = mount(TorMetaLine, { props: { items: ['a', 'b'] } })
    expect(w.get('.tor-meta-sep').attributes('aria-hidden')).toBe('true')
    expect(/\.tor-meta-fact\s*\{[^}]*white-space:\s*nowrap/.test(CSS)).toBe(true)
  })
})

describe('TorMetaLine: rich items', () => {
  it('a { key } item renders the item slot inside its fact, between the same separators', () => {
    const w = mount(TorMetaLine, {
      props: { items: ['a', { key: 'pill' }, 'c'] },
      slots: { item: `<template #item="{ item, index }"><b class="rich" :data-k="item.key" :data-i="index">P</b></template>` },
    })
    const facts = w.findAll('.tor-meta-fact')
    expect(facts).toHaveLength(3)
    const rich = facts[1]!.get('.tor-meta-item .rich')
    expect(rich.attributes('data-k')).toBe('pill')
    expect(rich.attributes('data-i')).toBe('1')
    expect(w.findAll('.tor-meta-sep')).toHaveLength(2)
    // a string item never reaches the slot
    expect(facts[0]!.find('.rich').exists()).toBe(false)
  })

  it('a { key } item with no slot is still a fact (empty), so the separators stay between facts', () => {
    const w = mount(TorMetaLine, { props: { items: ['a', { key: 'x' }] } })
    expect(w.findAll('.tor-meta-fact')).toHaveLength(2)
    expect(w.findAll('.tor-meta-sep')).toHaveLength(1)
  })
})

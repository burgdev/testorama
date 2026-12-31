/**
 * A settings table that does not fit becomes rows (openspec
 * fix-settings-small-defects, design R6, "Acceptance" C8): CSS cannot join a
 * window's condition with a container's, so the row layout stands three times
 * in base.css (640 and below, 1023 and below, and from 1024 under the room's
 * line), and what two components add to their own tier stands twice. The
 * copies declare the same. jsdom computes no cascade and no container query:
 * the pixels are the journey's (tests/journey/settings-defects.e2e.ts, C6).
 */
import { describe, expect, it } from 'vitest'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'

const SRC = join(import.meta.dirname, '../src')
const PHONE = '@media (max-width: 640px)'
const EARLY = '@media (max-width: 1023px)'
const ROOM = '@media (min-width: 1024px) @container tbl-room (width < 664px)'

/** every style rule of a sheet, keyed by the at-rules it stands under */
function parse(css: string, at: string[] = [], out = new Map<string, string[]>()): Map<string, string[]> {
  let i = 0
  let head = 0
  while (i < css.length) {
    if (css[i] === ';') head = i + 1
    if (css[i] !== '{') {
      i++
      continue
    }
    const prelude = css.slice(head, i).trim().replace(/\s+/g, ' ')
    let depth = 1
    let j = i + 1
    for (; j < css.length && depth; j++) {
      if (css[j] === '{') depth++
      else if (css[j] === '}') depth--
    }
    const body = css.slice(i + 1, j - 1)
    if (/^@(media|container)/.test(prelude)) parse(body, [...at, prelude], out)
    else if (!prelude.startsWith('@')) {
      const declared = body.split(';').map((d) => d.trim().replace(/\s+/g, ' ')).filter(Boolean)
      const key = at.join(' ')
      out.set(key, [...(out.get(key) ?? []), `${prelude} { ${declared.join('; ')} }`])
    }
    i = j
    head = j
  }
  return out
}

const plain = (css: string): string => css.replace(/\/\*[\s\S]*?\*\//g, '')

const base = parse(plain(readFileSync(join(SRC, 'styles/base.css'), 'utf8')))
/** a block's rows rules, the early tier's marker read as the shared one */
const rows = (at: string, marker: string): string[] => (base.get(at) ?? []).filter((r) => r.includes(marker)).map((r) => r.replaceAll('tor-tbl-rows-early', 'tor-tbl-rows'))

describe('the row layout stands in three places of base.css (C8)', () => {
  const phone = rows(PHONE, '.tor-tbl-rows.')
  const early = rows(EARLY, '.tor-tbl-rows-early.')
  const room = rows(ROOM, '.tor-tbl-rows.')

  it('reads the whole layout in the phone block', () => {
    expect(phone.length).toBeGreaterThanOrEqual(14)
  })

  it('declares the same below 1024 as at 640 and below', () => {
    expect(early).toEqual(phone)
  })

  it('declares the same in a narrow room as at 640 and below', () => {
    expect(room).toEqual(phone)
  })
})

describe('a component repeats its own tier rules under the room (R6)', () => {
  for (const file of ['components/preferences/MyTokens.vue', 'components/settings/LabelKindRegistry.vue']) {
    it(file, () => {
      const style = [...readFileSync(join(SRC, file), 'utf8').matchAll(/<style[^>]*>([\s\S]*?)<\/style>/g)].map((m) => m[1]!).join('\n')
      const rules = parse(plain(style))
      expect(rules.get(EARLY)?.length ?? 0).toBeGreaterThan(0)
      expect(rules.get(ROOM)).toEqual(rules.get(EARLY))
    })
  }
})

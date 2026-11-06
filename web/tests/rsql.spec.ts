import { describe, expect, it } from 'vitest'
import {
  fromRsql,
  fromRsqlChains,
  isChip,
  quoteValue,
  splitTopLevel,
  tailToken,
  toRsql,
  toRsqlChains,
  unquoteValue,
} from '@/lib/rsql'

describe('rsql round-trip', () => {
  it('serializes structured chips', () => {
    expect(
      toRsql([
        { key: 'branch', op: '==', value: 'main' },
        { key: 'verdict', op: '!=', value: 'failed' },
      ]),
    ).toBe('branch==main;verdict!=failed')
  })

  it('keeps raw tokens verbatim', () => {
    expect(toRsql([{ raw: '(platform==a,platform==b)' }, { key: 'env', op: '==', value: 'dev' }])).toBe(
      '(platform==a,platform==b);env==dev',
    )
  })

  it('parses an RSQL string back to chips', () => {
    const tokens = fromRsql('branch==main;total=ge=2;os_build=in=(4.1.0,4.2.0)')
    expect(tokens).toHaveLength(3)
    expect(tokens[0]).toEqual({ key: 'branch', op: '==', value: 'main' })
    expect(tokens[1]).toEqual({ key: 'total', op: '=ge=', value: '2' })
    expect(tokens[2]).toEqual({ key: 'os_build', op: '=in=', value: '4.1.0,4.2.0' })
  })

  it('round-trips chip sets through string → chips → string', () => {
    const src = 'platform==linux;run_env==dev;start=ge=2026-09-01'
    expect(toRsql(fromRsql(src))).toBe(src)
  })

  it('leaves unknown shapes as raw tokens', () => {
    const tokens = fromRsql("(a==x,b==y);weird key==z")
    expect(isChip(tokens[0])).toBe(false)
    expect(isChip(tokens[1])).toBe(false)
    expect((tokens[1] as { raw: string }).raw).toBe('weird key==z')
  })

  it('empty filter yields no tokens', () => {
    expect(fromRsql('')).toEqual([])
    expect(fromRsql('   ')).toEqual([])
  })
})

describe('quoting', () => {
  it('quotes values with specials', () => {
    expect(quoteValue('hello world')).toBe("'hello world'")
    expect(quoteValue("it's")).toBe("'it\\'s'")
    expect(quoteValue('a;b')).toBe("'a;b'")
    expect(quoteValue('')).toBe("''")
  })

  it('leaves plain values bare', () => {
    expect(quoteValue('main')).toBe('main')
    expect(quoteValue('v1.2-rc.3')).toBe('v1.2-rc.3')
    expect(quoteValue('ci#42')).toBe('ci#42')
  })

  it('unquotes symmetrically', () => {
    expect(unquoteValue("'hello world'")).toBe('hello world')
    expect(unquoteValue("'it\\'s'")).toBe("it's")
    expect(unquoteValue('main')).toBe('main')
  })
})

describe('splitTopLevel', () => {
  it('splits on top-level ; only', () => {
    expect(splitTopLevel('a==1;b==2;c==3', ';')).toEqual(['a==1', 'b==2', 'c==3'])
    expect(splitTopLevel("x=='a;b';y==2", ';')).toEqual(["x=='a;b'", 'y==2'])
    expect(splitTopLevel('(a==1;b==2);c==3', ';')).toEqual(['(a==1;b==2)', 'c==3'])
  })

  it('handles grouped OR expressions as one token', () => {
    expect(splitTopLevel('(platform==a,platform==b);env==dev', ';')).toEqual([
      '(platform==a,platform==b)',
      'env==dev',
    ])
  })
})

describe('tailToken', () => {
  it('returns the text after the last boundary', () => {
    expect(tailToken('branch==main;plat')).toBe('plat')
    expect(tailToken('plat')).toBe('plat')
    expect(tailToken('')).toBe('')
  })

  it('does not split inside quotes or parens', () => {
    expect(tailToken("name=='a b';x")).toBe('x')
    expect(tailToken('(a==1,b==2')).toBe('(a==1,b==2')
  })
})

describe('OR-chains (add-query-builder-v2: the chained builder model)', () => {
  it('parses the target query shape: AND of chips within one chain', () => {
    const chains = fromRsqlChains('label.serial=in=(SN0030,SN0045);label.platform==elara900')
    expect(chains).toHaveLength(1)
    expect(chains[0]).toHaveLength(2)
    expect(chains[0]![0]).toEqual({ key: 'label.serial', op: '=in=', value: 'SN0030,SN0045' })
    expect(chains[0]![1]).toEqual({ key: 'label.platform', op: '==', value: 'elara900' })
  })

  it('top-level , splits OR chains (AND binds tighter — the server grammar)', () => {
    const chains = fromRsqlChains('a==1;b==2,c==3')
    expect(chains).toHaveLength(2)
    expect(chains[0]).toHaveLength(2)
    expect(chains[1]).toHaveLength(1)
    expect(isChip(chains[1]![0]!)).toBe(true)
  })

  it('serializes chains back: ; inside, , between', () => {
    expect(
      toRsqlChains([
        [
          { key: 'label.serial', op: '=in=', value: 'SN0030,SN0045' },
          { key: 'label.platform', op: '==', value: 'elara900' },
        ],
        [{ key: 'verdict', op: '==', value: 'broken' }],
      ]),
    ).toBe('label.serial=in=(SN0030,SN0045);label.platform==elara900,verdict==broken')
  })

  it('round-trips chip chains through string → chains → string', () => {
    const src = 'verdict==failed;branch==main,verdict==broken'
    expect(toRsqlChains(fromRsqlChains(src))).toBe(src)
  })

  it('keeps parenthesized raw groups verbatim inside a chain', () => {
    const chains = fromRsqlChains('(verdict==failed,verdict==broken);branch==main')
    expect(chains).toHaveLength(1)
    expect(isChip(chains[0]![0]!)).toBe(false)
    expect((chains[0]![0]! as { raw: string }).raw).toBe('(verdict==failed,verdict==broken)')
    expect(toRsqlChains(chains)).toBe('(verdict==failed,verdict==broken);branch==main')
  })

  it('empty filter yields no chains; empty chains drop out', () => {
    expect(fromRsqlChains('')).toEqual([])
    expect(toRsqlChains([])).toBe('')
    expect(toRsqlChains([[], [{ key: 'a', op: '==', value: '1' }], []])).toBe('a==1')
  })
})


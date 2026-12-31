import { describe, expect, it } from 'vitest'
import {
  OPS,
  cloneChains,
  escapeRegExp,
  fromRsql,
  fromRsqlChains,
  highlightRsql,
  isChip,
  isGroup,
  quoteValue,
  splitTopLevel,
  tailToken,
  toRsql,
  toRsqlChains,
  tokenToRsql,
  unquoteValue,
  walkTerms,
  type GroupChip,
  type RawChip,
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

describe('quoted values read as the server reads them (fix-filter-and-tree-addresses)', () => {
  const rewrite = (filter: string) => toRsqlChains(fromRsqlChains(filter))

  it('a double-quoted value is read and rewritten canonically', () => {
    expect(fromRsqlChains('name=="x"')).toEqual([[{ key: 'name', op: '==', value: 'x' }]])
    expect(rewrite('name=="x"')).toBe('name==x')
    expect(rewrite('name!="a b"')).toBe("name!='a b'")
    // either quote, and a backslash takes the next character (`tokenize`)
    expect(fromRsqlChains(String.raw`name=="say \"hi\""`)).toEqual([[{ key: 'name', op: '==', value: 'say "hi"' }]])
    expect(rewrite(String.raw`name=='a\b'`)).toBe('name==ab')
    // the other quote inside is part of the value, and survives the round trip
    expect(rewrite(`name=="it's"`)).toBe(String.raw`name=='it\'s'`)
    expect(rewrite(`name=='"x"'`)).toBe(`name=='"x"'`)
    expect(rewrite('name==""')).toBe("name==''")
  })

  it('text that is not exactly one quoted string stays the value as typed', () => {
    expect(fromRsqlChains('name=="a"b"')).toEqual([[{ key: 'name', op: '==', value: '"a"b"' }]])
    expect(fromRsqlChains('name=="x')).toEqual([[{ key: 'name', op: '==', value: '"x' }]])
  })

  it('quoted list items are read, not quoted twice', () => {
    expect(rewrite(`status=in=("failed",'broken')`)).toBe('status=in=(failed,broken)')
    expect(rewrite(`label.env=out=('a b',"c")`)).toBe("label.env=out=('a b',c)")
  })

  it('a list the chip cannot hold is kept verbatim', () => {
    // a comma, edge spaces, an empty item — quoted, bare or trailing — and
    // the empty list: the chip's comma-joined value would split or drop
    // them (fix-filter-and-tree-addresses, R3; the bare ones were dropped
    // by the split before the guard saw them)
    for (const filter of [
      'label.tag=in=("a,b",c)',
      "label.tag=in=(' a',c)",
      'label.tag=out=(\'\',c)',
      'status=in=(failed,,broken)',
      'status=in=(failed,)',
      'status=in=()',
    ]) {
      expect(fromRsqlChains(filter), filter).toEqual([[{ raw: filter }]])
      expect(rewrite(filter), filter).toBe(filter)
    }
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

  it('parses a bracketed OR into a GroupChip whose body is OR-chains (fix-filter-blocks)', () => {
    const chains = fromRsqlChains('(verdict==failed,verdict==broken);branch==main')
    expect(chains).toHaveLength(1)
    expect(chains[0]).toHaveLength(2)
    const g = chains[0]![0]!
    expect(isGroup(g)).toBe(true)
    expect(isChip(g)).toBe(false)
    expect((g as GroupChip).group).toEqual([
      [{ key: 'verdict', op: '==', value: 'failed' }],
      [{ key: 'verdict', op: '==', value: 'broken' }],
    ])
    expect(toRsqlChains(chains)).toBe('(verdict==failed,verdict==broken);branch==main')
  })

  it('empty filter yields no chains; empty chains drop out', () => {
    expect(fromRsqlChains('')).toEqual([])
    expect(toRsqlChains([])).toBe('')
    expect(toRsqlChains([[], [{ key: 'a', op: '==', value: '1' }], []])).toBe('a==1')
  })
})


describe('bracket groups (fix-filter-blocks: FilterToken[][] bodies, identity round-trips)', () => {
  it('round-trips parse → emit identity including nesting', () => {
    const sources = [
      '(os==linux,os==mac);env==dev',
      '((a==1,b==2);c==3,(d==4,e==5))',
      '(a==1,(b==2,c==3));d==4',
      '(a==1,b==2),c==3,d==4',
      "name~='two words',(status==failed,status==broken);duration=gt=1000",
    ]
    for (const src of sources) expect(toRsqlChains(fromRsqlChains(src)), src).toBe(src)
  })

  it('a REDUNDANT outer bracket unwraps (semantically identical — the parse no-op law)', () => {
    // ((a,b);c),d ≡ (a,b);c,d: the outer parens wrapped ONE and-chain
    expect(toRsqlChains(fromRsqlChains('((a==1,b==2);c==3),d==4'))).toBe('(a==1,b==2);c==3,d==4')
  })

  it('an AND-only bracket is a no-op: parse unwraps, the serializer splices a 1-chain body', () => {
    // the only useful bracket is an OR inside an AND (the amended
    // design): (a;b) ≡ a;b, so the model never keeps one
    expect(toRsqlChains(fromRsqlChains('(a==1;b==2);c==3'))).toBe('a==1;b==2;c==3')
    expect(toRsqlChains(fromRsqlChains('(a==1)'))).toBe('a==1')
    expect(tokenToRsql({ group: [[{ key: 'a', op: '==', value: '1' }, { key: 'b', op: '==', value: '2' }]] })).toBe('a==1;b==2')
  })

  it('unbalanced or empty parens stay RAW (the server is the parser of record)', () => {
    const chains = fromRsqlChains('(a==1,b==2;c==3')
    expect(isGroup(chains[0]![0]!)).toBe(false)
    expect((chains[0]![0]! as RawChip).raw).toBe('(a==1,b==2;c==3')
    const empty = fromRsqlChains('();a==1')
    expect(empty[0]!.every((t) => !isGroup(t))).toBe(true)
  })

  it('walkTerms visits every depth in render order (the group term, then its body) and carries addresses', () => {
    const seen: Array<[string, string]> = []
    walkTerms(fromRsqlChains('(os==linux,os==mac);env==dev'), (t, addr) => {
      seen.push([isChip(t) ? `${t.key}==${t.value}` : tokenToRsql(t), addr.map((h) => `${h.ci}:${h.ti}`).join('/')])
    })
    expect(seen).toEqual([
      ['(os==linux,os==mac)', '0:0'], // the group is a term of the top chain
      ['os==linux', '0:0/0:0'], // its body's first chain, first term
      ['os==mac', '0:0/1:0'], // the comma is an inner CHAIN boundary (OR), not a term index
      ['env==dev', '0:1'],
    ])
  })

  it('cloneChains deep-clones group bodies (no shared inner arrays)', () => {
    const original = fromRsqlChains('(os==linux,os==mac);env==dev')
    const clone = cloneChains(original)
    ;(clone[0]![0]! as GroupChip).group.splice(0, 1)
    // the ORIGINAL is untouched (a shared inner array would lose the chain)
    expect(toRsqlChains(original)).toBe('(os==linux,os==mac);env==dev')
    // the clone: a 1-chain body left unwraps at serialize time
    expect(toRsqlChains(clone)).toBe('os==mac;env==dev')
  })
})

describe('fix-codeql-spa-sweep M5 — escapeRegExp & highlightRsql operator escaping', () => {
  it('escapeRegExp escapes all RegExp metacharacters so metacharacter operators compile and match', () => {
    expect(escapeRegExp('*=')).toBe('\\*=')
    expect(escapeRegExp('?=')).toBe('\\?=')
    expect(escapeRegExp('.*+?^${}()|[]\\')).toBe('\\.\\*\\+\\?\\^\\$\\{\\}\\(\\)\\|\\[\\]\\\\')
    // metacharacter operator alternation compiles and matches instead of throwing SyntaxError
    expect(() => new RegExp(`(${[...OPS, '*=', '?='].join('|')})`)).toThrow(SyntaxError)
    const re = new RegExp(`(${[...OPS, '*=', '?='].map(escapeRegExp).join('|')})`)
    expect('a*=b'.match(re)?.[1]).toBe('*=')
    expect('a?=b'.match(re)?.[1]).toBe('?=')
    // byte-identical operator branch on today's nine OPS
    expect(OPS.map(escapeRegExp).join('|')).toBe(OPS.join('|'))
  })

  it('highlightRsql emits kind=op and verbatim round-trip for every operator in OPS', () => {
    for (const op of OPS) {
      const sample = op === '=in=' || op === '=out=' ? `branch${op}(main,dev)` : `branch${op}main`
      const spans = highlightRsql(sample)
      expect(spans.filter((s) => s.kind === 'op').map((s) => s.text), op).toEqual([op])
      expect(spans.map((s) => s.text).join(''), op).toBe(sample)
    }
  })
})

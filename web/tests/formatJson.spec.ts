/**
 * formatJson (openspec fix-attachment-viewer-ux, R5; P12, P13): a JSON
 * attachment is formatted by white space alone, or not at all.
 *
 * THE MUTANTS: M14 the formatting through JSON.parse and JSON.stringify;
 * M16 the size bound removed; M21 "formatted already" compared byte for byte.
 */
import { describe, expect, it } from 'vitest'
import { FORMATTED_MAX_BYTES, formatJson } from '@/components/report/formatJson'

describe('a JSON file reads formatted', () => {
  it('one line: each member on its own line, two spaces a level', () => {
    expect(formatJson('{"a":1,"b":{"c":[true,null,"x"]},"d":[],"e":{}}')).toBe(
      '{\n  "a": 1,\n  "b": {\n    "c": [\n      true,\n      null,\n      "x"\n    ]\n  },\n  "d": [],\n  "e": {}\n}',
    )
  })

  it('values stand as the file writes them: a long number, 1.0, a key twice, in the file\'s order', () => {
    expect(formatJson('{"id":12345678901234567890,"rate":1.0,"e":1E+2,"k":"first","k":"second","2":0,"1":0}')).toBe(
      '{\n  "id": 12345678901234567890,\n  "rate": 1.0,\n  "e": 1E+2,\n  "k": "first",\n  "k": "second",\n  "2": 0,\n  "1": 0\n}',
    )
  })

  it('what stands inside a string is not touched: braces, commas, colons, escapes, spaces', () => {
    expect(formatJson('{"a{,}":"  b : [ ] \\" } ","u":"\\u00e9\\\\","s":" "}')).toBe(
      '{\n  "a{,}": "  b : [ ] \\" } ",\n  "u": "\\u00e9\\\\",\n  "s": " "\n}',
    )
  })

  it('white space the file had outside strings is set anew, empty containers close at once', () => {
    expect(formatJson('[ 1 ,\t[ ] ,\r\n { } ]')).toBe('[\n  1,\n  [],\n  {}\n]')
  })

  it.each([
    ['a file cut off in the middle of an object', '{"a":1,"b":'],
    ['a comment', '{"a":1} // done'],
    ['nothing', ''],
    ['text', 'not json'],
  ])('is not formatted: %s', (_case, text) => {
    expect(formatJson(text)).toBeNull()
  })

  const two = '{\n  "a": 1,\n  "b": [\n    2\n  ]\n}'
  it.each([
    ['as it is', two],
    ['a newline at its end', `${two}\n`],
    ['Windows line ends', two.replace(/\n/g, '\r\n') + '\r\n'],
    ['white space after the last value', `${two}  \n\n\t`],
    ['one value', '"x"\n'],
    ['an empty object', '{}\n'],
  ])('formatted already offers nothing: %s', (_case, text) => {
    expect(formatJson(text)).toBeNull()
  })

  it('a hostile nesting past the bound is not formatted', () => {
    // two thousand levels: 4 KB as written, 8 MB indented
    const deep = '['.repeat(2000) + ']'.repeat(2000)
    expect(formatJson(deep)).toBeNull()
  })

  it('a file under the inline cap nested as deep as it can be stops at the bound', () => {
    const deep = '['.repeat(250_000) + ']'.repeat(250_000)
    expect(formatJson(deep)).toBeNull()
  })

  it('a long gap between two values does not stall the reading', () => {
    // the walk reads this in milliseconds, a `+$` pattern in many seconds: the
    // bound stands far from both, so neither a fast box nor a loaded one moves it
    const t = performance.now()
    expect(formatJson(`[1,${' '.repeat(200_000)}2]`)).toBe('[\n  1,\n  2\n]')
    expect(performance.now() - t).toBeLessThan(1000)
  }, 60_000)

  it('the bound counts bytes of formatted text: just under it is formatted, past it is not', () => {
    expect(FORMATTED_MAX_BYTES).toBe(2 * 1024 * 1024)
    // `[` newline, two spaces, the string with its quotes, newline, `]`
    const fits = 'é'.repeat((FORMATTED_MAX_BYTES - 8) / 2)
    expect(formatJson(`["${fits}"]`)).not.toBeNull()
    expect(formatJson(`["${fits}é"]`)).toBeNull()
  })
})

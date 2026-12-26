/**
 * JSON READS FORMATTED (openspec fix-attachment-viewer-ux, R5): two spaces a
 * level, set by white space alone. A test's evidence reads as it was written,
 * so no value is parsed and printed again (that turns 12345678901234567890
 * into 12345678901234567000, 1.0 into 1, and drops the first of two equal
 * keys): the text is walked and only the space outside strings is set anew.
 * Parsing decides only whether it is JSON.
 */

/** nesting costs indentation, so a small file can grow without end: past this
 *  much formatted text the file's own text stands */
export const FORMATTED_MAX_BYTES = 2 * 1024 * 1024

const SPACE = new Set([' ', '\t', '\n', '\r'])

/** the walk over a text known to be JSON; null past the bound. It does not
 *  recurse, and stops where the bound is passed */
function indented(text: string): string | null {
  let out = ''
  let depth = 0
  let i = 0
  const skipSpace = () => {
    while (SPACE.has(text[i]!)) i++
  }
  const fits = (more: number) => out.length + more <= FORMATTED_MAX_BYTES
  const line = () => (fits(1 + 2 * depth) ? ((out += `\n${'  '.repeat(depth)}`), true) : false)
  while (i < text.length) {
    const c = text[i]!
    if (c === '"') {
      const from = i
      for (i++; text[i] !== '"'; i++) if (text[i] === '\\') i++
      i++
      if (!fits(i - from)) return null
      out += text.slice(from, i)
      continue
    }
    i++
    if (SPACE.has(c)) continue
    if (c === '{' || c === '[') {
      skipSpace()
      const close = c === '{' ? '}' : ']'
      if (text[i] === close) {
        out += c + close
        i++
        continue
      }
      out += c
      depth++
      if (!line()) return null
    } else if (c === '}' || c === ']') {
      depth--
      if (!line()) return null
      out += c
    } else if (c === ',') {
      out += c
      if (!line()) return null
    } else {
      out += c === ':' ? ': ' : c
    }
    if (!fits(0)) return null
  }
  return out
}

/** the formatted text, or null where the file's own text stands: not JSON,
 *  formatted already (line ends and the white space after the last value
 *  aside), or past the bound */
export function formatJson(text: string): string | null {
  try {
    JSON.parse(text)
  } catch {
    return null
  }
  const out = indented(text)
  if (out === null || new TextEncoder().encode(out).length > FORMATTED_MAX_BYTES) return null
  // walked from the end: a `+$` pattern retries at every space of a long gap
  let end = text.length
  while (end > 0 && SPACE.has(text[end - 1]!)) end--
  const own = text.slice(0, end).replace(/\r\n?/g, '\n')
  return out === own ? null : out
}

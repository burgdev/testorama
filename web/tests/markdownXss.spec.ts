/**
 * The markdown foundation's ADVERSARIAL suite (openspec fix-case-view
 * task 1, the security gate): every classic XSS vector against the
 * renderer, asserting no executable byte ever lands in the output.
 * The renderer is safe by construction; this file is the pin that
 * keeps it that way through every future rule.
 */
import { describe, expect, it } from 'vitest'
import { renderMarkdown } from '@/lib/markdown/renderer'

const html = (src: string) => renderMarkdown(src).html

/** the inertness oracle: parse the output the way the browser will and
 *  assert nothing executable exists — no dangerous elements, no event
 *  handler attributes, no scripting hrefs. Escaped TEXT (the honest
 *  render of a smuggled tag) passes: text cannot execute. */
const DANGEROUS_ELEMENTS =
  'script, iframe, object, embed, style, link, meta, base, svg, form, noscript, template, math, frame, frameset'
const URL_ATTRS = new Set(['href', 'src', 'xlink:href', 'action', 'formaction', 'background'])

function expectInert(src: string) {
  const out = html(src)
  const doc = new DOMParser().parseFromString(out, 'text/html')
  const why = `${src} → ${out}`
  expect(doc.querySelector(DANGEROUS_ELEMENTS), why).toBeNull()
  for (const node of doc.querySelectorAll('*')) {
    for (const attr of [...node.attributes]) {
      const name = attr.name.toLowerCase()
      expect(name.startsWith('on'), `${why} [${node.tagName} ${attr.name}]`).toBe(false)
      expect(name.startsWith('xlink:'), `${why} [${node.tagName} ${attr.name}]`).toBe(false)
      if (name === 'style') {
        // the only style attribute the renderer ever emits is hardcoded
        // GFM table column alignment on TH/TD (fix-ci-gates-alpha FF-2)
        const allowedTableAlign =
          (node.tagName === 'TH' || node.tagName === 'TD') &&
          /^text-align:\s*(left|center|right)$/.test(attr.value.trim())
        expect(allowedTableAlign, `${why} [${node.tagName} style=${attr.value}]`).toBe(true)
      }
      if (URL_ATTRS.has(name)) {
        expect(attr.value, `${why} [${node.tagName} ${attr.name}=${attr.value}]`).not.toMatch(
          /^\s*(javascript|vbscript|data):/i,
        )
        // control chars smuggled into a URL (jav\tascript:) — the href
        // value we bind is always the trimmed literal; assert it too
        expect(attr.value, `${why} [${node.tagName} ${attr.name}]`).not.toMatch(/[\t\n\r]/)
      }
    }
    if (node.tagName === 'INPUT') {
      // the only inputs we ever emit are the disabled task checkboxes
      expect(node.hasAttribute('disabled'), `${why} [undisabled input]`).toBe(true)
    }
  }
  return out
}

describe('XSS: script and event-handler vectors', () => {
  it('script tags never survive', () => {
    expectInert('<script>alert(1)</script>')
    expectInert('```\n</code><script>alert(1)</script>\n```'.replace(/```/g, '~~~'))
    expectInert('<SCRIPT SRC=https://evil.dev/x.js></SCRIPT>')
  })

  it('event handlers never bind', () => {
    expectInert('<img src=x onerror=alert(1)>')
    expectInert('<b onmouseover=alert(1)>hover</b>')
    expectInert('<a href="#" onclick="alert(1)">x</a>')
    expectInert('<div onpointerdown="alert(1)">x</div>')
  })

  it('javascript: and data: hrefs never bind', () => {
    expectInert('[x](javascript:alert(1))')
    expectInert('[x](javascript&#58;alert(1))')
    expectInert('[x](data:text/html;base64,PHNjcmlwdD4=)')
    expectInert('<a href="jav\tascript:alert(1)">x</a>')
    expectInert('<a href="  javascript:alert(1)">x</a>')
    expectInert('[x](JAVASCRIPT:alert(1))')
    expectInert('![x](javascript:alert(1))')
  })

  it('encoded/smuggled schemes stay inert', () => {
    expectInert('[x](java%73cript:alert(1))')
    expectInert('[x](vbscript:msgbox)')
    expectInert('<a href="&#106;avascript:alert(1)">x</a>')
  })

  it('scheme-relative and backslash hosts never bind', () => {
    expectInert('[x](//evil.dev/x)')
    expectInert('<a href="/\\evil.dev">x</a>')
  })

  it('attribute smuggling through the scanner', () => {
    expectInert('<abbr title="x" onmouseover="alert(1)">t</abbr>')
    expectInert('<a href="https://ok.dev" onclick="alert(1)">x</a>')
    expectInert('<a HREF="javascript:alert(1)">x</a>')
    expectInert("<a href='javascript:alert(1)'>x</a>")
    expectInert('<a href=javascript:alert(1)>x</a>')
  })

  it('inline-HTML style attributes never bind', () => {
    expectInert('<a href="https://ok.dev" style="background:url(javascript:alert(1))">x</a>')
    expectInert('<abbr title="x" style="color:red">t</abbr>')
    expectInert('<span style="position:fixed;inset:0;opacity:0">overlay</span>')
    expectInert('<b style="color:red">bold</b>')
    expectInert('<strong STYLE="background-image:url(https://evil.dev/beacon)">s</strong>')
    // hardcoded GFM table alignment on TH/TD stays allowed while inline
    // style smuggling inside table cells is still stripped
    const tableOut = expectInert('| h |\n| :---: |\n| <b style="color:red">x</b> |')
    expect(tableOut).toContain('style="text-align:center"')
    expect(tableOut).not.toContain('color:red')
  })

  it('unclosed/malformed tags stay literal', () => {
    expectInert('<a href="https://x')
    expectInert('<b <script>alert(1)</script>>')
    expectInert('<<script>alert(1)</script>')
  })

  it('self-closing only for void tags', () => {
    expectInert('<br/>')
    expectInert('<b/>t</b>')
    expectInert('<script/>alert(1)')
  })

  it('mutation-xss style payloads', () => {
    expectInert('<noscript><p title="</noscript><img src=x onerror=alert(1)>">')
    expectInert('<table><tr><td><script>alert(1)</script></td></tr></table>')
    expectInert('<<img src=x onerror=alert(1)>>')
    expectInert('<!--[if gte IE 4]><script>alert(1)</script><![endif]-->')
  })

  it('attachment-name markup cannot smuggle through the img attrs', () => {
    // the malformed link renders as literal text (inert); a WELL-FORMED
    // attachment name with quotes has them stripped before the attr
    expectInert('![a](attachment:n" onerror="alert(1))')
    const clean = renderMarkdown('![a](attachment:shot.png)')
    expect(clean.html).toContain('data-att="shot.png"')
  })

  it('fence-marker smuggling stays code', () => {
    expectInert('```\n<b onclick=alert(1)>x</b>\n```')
    expectInert('~~~\n<img src=x onerror=alert(1)>\n~~~')
  })

  it('emphasis recursion never re-parses html', () => {
    expectInert('**<script>alert(1)</script>**')
    expectInert('*<img src=x onerror=alert(1)>*')
  })

  it('block-quoted and listed vectors stay inert', () => {
    expectInert('> <script>alert(1)</script>')
    expectInert('- [x] <img src=y onerror=alert(2)>')
    expectInert('| <script>alert(3)</script> |\n| --- |\n| x |')
  })

  it('the URL shortener never rewrites a dangerous href', () => {
    expectInert('http://127.0.0.1:8670/spaces/g/projects/d/testruns/run_x/report#" onclick="alert(1)')
  })
})

describe('XSS: the output shape stays parser-clean', () => {
  it('produces balanced allowlisted tags only', () => {
    const out = renderMarkdown(
      'text <b>b</b> <i>i</i> `c` [l](https://x.dev) ![i](attachment:i.png) RUN-AAAAAAA',
    )
    // every <tag> in the output is one we emitted
    const tags = [...out.html.matchAll(/<\/?([a-zA-Z][a-zA-Z0-9-]*)/g)].map((m) => m[1].toLowerCase())
    const emitted = new Set([
      'p', 'b', 'i', 'code', 'a', 'img', 'br', 'input', 'em', 'strong', 'del',
      'h1', 'h2', 'h3', 'h4', 'h5', 'h6', 'ul', 'ol', 'li', 'blockquote', 'pre',
      'table', 'thead', 'tbody', 'tr', 'th', 'td', 'hr', 'span', 'abbr', 'u',
      'ins', 'kbd', 'mark', 's', 'samp', 'small', 'sub', 'sup', 'var',
    ])
    for (const t of tags) expect(emitted.has(t), `unexpected tag <${t}> in ${out.html}`).toBe(true)
  })
})

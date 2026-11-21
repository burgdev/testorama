/**
 * The markdown foundation's renderer specs (openspec fix-case-view task
 * 1): the GFM subset renders, the custom rules fire, and nothing ever
 * emits an unescaped byte. The XSS adversarial suite lives beside this
 * (markdownXss.spec.ts); here we pin the FEATURES.
 */
import { describe, expect, it } from 'vitest'
import { classifyEntityUrl, refToken, renderMarkdown } from '@/lib/markdown/renderer'

const html = (src: string) => renderMarkdown(src).html

describe('GFM blocks', () => {
  it('renders paragraphs with hard breaks', () => {
    expect(html('one  \ntwo')).toBe('<p>one<br />two</p>')
  })

  it('renders ATX headings h1..h6 with inline content', () => {
    expect(html('## a *b*')).toBe('<h2>a <em>b</em></h2>')
    expect(html('###### deep')).toBe('<h6>deep</h6>')
    // more than six markers is not a heading
    expect(html('####### seven')).toBe('<p>####### seven</p>')
  })

  it('renders fenced code with the info string as a class', () => {
    const out = html('```go\nfmt.Println(1 < 2)\n```')
    expect(out).toBe('<pre><code class="tor-md-code tor-md-lang-go">fmt.Println(1 &lt; 2)</code></pre>')
  })

  it('keeps code content verbatim (no rules, no emphasis)', () => {
    const out = html('```\nRUN-ABC1234 <b>**raw**</b>\n```')
    expect(out).toContain('RUN-ABC1234')
    expect(out).not.toContain('<b>')
    expect(out).toContain('&lt;b&gt;')
  })

  it('renders lists, nesting, ordered starts and task items', () => {
    const out = html('- one\n- two\n  - nested')
    expect(out).toContain('<ul>')
    expect(out).toContain('<li>one</li>')
    expect(out).toContain('<ul><li>nested</li></ul>')
    const task = html('- [x] done\n- [ ] todo')
    expect(task).toContain('type="checkbox" disabled checked')
    expect(task).toContain('type="checkbox" disabled>')
    const ord = html('3. third')
    expect(ord).toContain('<ol start="3">')
  })

  it('renders GFM tables with alignment', () => {
    const out = html('| a | b |\n|---|---:|\n| 1 | 2 |')
    expect(out).toContain('<table><thead><tr><th>a</th><th style="text-align:right">b</th></tr></thead>')
    expect(out).toContain('<td>1</td><td style="text-align:right">2</td>')
  })

  it('renders blockquotes recursively and hr', () => {
    expect(html('> quoted **bold**')).toBe('<blockquote><p>quoted <strong>bold</strong></p></blockquote>')
    expect(html('---')).toBe('<hr>')
  })
})

describe('GFM inline', () => {
  it('emphasis: bold, italic, strikethrough, nested', () => {
    expect(html('**b**')).toBe('<p><strong>b</strong></p>')
    expect(html('*i*')).toBe('<p><em>i</em></p>')
    expect(html('~~s~~')).toBe('<p><del>s</del></p>')
    expect(html('***bi***')).toBe('<p><strong><em>bi</em></strong></p>')
  })

  it('underscore never pairs intra-word (snake_case stays literal)', () => {
    expect(html('snake_case_name')).toBe('<p>snake_case_name</p>')
  })

  it('inline code spans win over emphasis and rules', () => {
    expect(html('`**not bold** RUN-ABC1234`')).toBe(
      '<p><code>**not bold** RUN-ABC1234</code></p>',
    )
  })

  it('links with titles, scheme-checked', () => {
    expect(html('[label](https://x.dev/a "t")')).toBe(
      '<p><a href="https://x.dev/a" title="t" data-tor-link="external">label</a></p>',
    )
    // javascript: renders the label only
    expect(html('[label](javascript:alert(1))')).toBe('<p>label</p>')
  })

  it('backslash escapes render the punctuation', () => {
    expect(html('\\*not em\\*')).toBe('<p>*not em*</p>')
  })
})

describe('basic HTML (the GitLab way)', () => {
  it('allowed inline tags pass through', () => {
    expect(html('<b>bold</b> and <code>x &lt; y</code>')).toBe(
      '<p><b>bold</b> and <code>x &lt; y</code></p>',
    )
  })

  it('allowed tags with allowed attrs keep them', () => {
    const out = html('<a href="https://ok.dev" title="t">x</a>')
    expect(out).toContain('href="https://ok.dev"')
    expect(out).toContain('title="t"')
  })

  it('disallowed tags render as escaped literal text', () => {
    const out = html('<script>x</script>')
    expect(out).toBe('<p>&lt;script&gt;x&lt;/script&gt;</p>')
  })

  it('disallowed attributes are dropped from allowed tags', () => {
    const out = html('<span class="evil" onclick="x">t</span>')
    expect(out).toContain('<span>t</span>')
    expect(out).not.toContain('class')
    expect(out).not.toContain('onclick')
  })

  it('unsafe hrefs on allowed <a> tags are dropped', () => {
    const out = html('<a href="javascript:alert(1)">click</a>')
    expect(out).not.toContain('javascript:')
    expect(out).toContain('<a>click</a>')
  })
})

describe('the ULID autolink rule', () => {
  it('links RUN/DFC/SUG/CASE tokens as resolver chips', () => {
    const out = renderMarkdown('see RUN-STV7QT7 and DFC-hi5jklm and sug-2S4RW67')
    expect(out.html).toContain('data-ref="RUN-STV7QT7"')
    expect(out.html).toContain('data-kind="run"')
    expect(out.html).toContain('data-ref="DFC-HI5JKLM"')
    expect(out.html).toContain('data-kind="defect"')
    expect(out.html).toContain('data-ref="SUG-2S4RW67"')
    // the badge uppercases per the display law; the token set rides out
    expect(out.refs).toEqual(['RUN-STV7QT7', 'DFC-HI5JKLM', 'SUG-2S4RW67'])
  })

  it('CASE- tokens follow the same law', () => {
    const out = renderMarkdown('CASE-B29BC54 is the c-hash24 tail')
    expect(out.refs).toContain('CASE-B29BC54')
    expect(out.html).toContain('data-kind="case"')
  })

  it('edges: word boundaries, tails not 7, unknown prefixes', () => {
    // an 8-char tail is NOT a token (never a half-link)
    expect(html('RUN-ABCDEFGH here')).not.toContain('data-ref')
    // glued to a word char: not a token
    expect(html('xRUN-ABCDEFG')).not.toContain('data-ref')
    // trailing hyphen boundary: not a token
    expect(html('RUN-ABCDEFG-2')).not.toContain('data-ref')
    // LNK is not in the set (no route named yet)
    expect(html('LNK-ABCDEFG')).not.toContain('data-ref')
    // punctuation boundaries work
    expect(html('(RUN-ABCDEFG)')).toContain('data-ref="RUN-ABCDEFG"')
  })

  it('tokens inside code spans, link labels render untouched as code/plain', () => {
    expect(html('`RUN-ABCDEFG`')).not.toContain('data-ref')
    // a bare full run id is not the badge form (7-tail only)
    expect(html('run_01M6VZA2NM02VB4BP69STV7QT7')).not.toContain('data-ref')
  })

  it('refToken builds the display badge (prefix + last-7 upper)', () => {
    expect(refToken('run', 'stv7qt7')).toBe('RUN-STV7QT7')
    expect(refToken('case', 'b29bc54')).toBe('CASE-B29BC54')
  })
})

describe('the URL shortener rule', () => {
  const base = 'http://127.0.0.1:8670'
  const run = 'run_01M7XG2H46V3W4RHHX8RPCXF0G'

  it('shortens the space-scoped testrun report URL, hash preserved', () => {
    const url = `${base}/spaces/general/projects/demo/testruns/${run}/report#res_01M7XG2H52HA6C7BVDYRT0F4T2`
    const out = html(`see ${url} now`)
    expect(out).toContain('RUN-RPCXF0G')
    expect(out).toContain('data-tor-link="internal"')
    expect(out).toContain('title="' + url + '"')
    expect(out).toContain('data-hash="#res_01M7XG2H52HA6C7BVDYRT0F4T2"')
    expect(out).toContain(`data-params-id="${run}"`)
  })

  it('shortens the bare testrun path (routes to the report)', () => {
    const out = html(`${base}/spaces/general/projects/demo/testruns/${run}`)
    expect(out).toContain('RUN-RPCXF0G')
  })

  it('shortens defect and testcase routes', () => {
    const dfc = 'dfc_01M7TM3S6ABC2DEF4GHI5JKLM'
    const c = 'ce00372f83b629e2cdb29bc54'
    expect(html(`${base}/spaces/general/projects/demo/defects/${dfc}`)).toContain('DFC-HI5JKLM')
    expect(html(`${base}/spaces/general/projects/demo/testcases/${c}`)).toContain('CASE-B29BC54')
  })

  it('shortens the legacy flat project paths', () => {
    const out = html(`https://tor.dev/projects/demo/testruns/${run}/report`)
    expect(out).toContain('RUN-RPCXF0G')
  })

  it('foreign origins shorten too: the path is the entity, the ORIGIN NEVER binds (fix 4a)', () => {
    const out = html(`https://other.example.net/spaces/other/projects/demo/testruns/${run}/report`)
    expect(out).toContain('RUN-RPCXF0G')
    // the full URL rides the title; no raw href — TorMarkdown binds the
    // app's own resolved route (never the foreign origin)
    expect(out).toContain('title="https://other.example.net')
    expect(out).not.toContain('href="https://other.example.net')
    // the link's own scope rides along for the router target (fix 4b)
    expect(out).toContain('data-space="other"')
    expect(out).toContain('data-entity-project="demo"')
  })

  it('the legacy flat path carries no space (the component falls back)', () => {
    const out = html(`https://tor.dev/projects/demo/testruns/${run}/report`)
    expect(out).toContain('data-space=""')
    expect(out).toContain('data-entity-project="demo"')
  })

  it('non-entity URLs pass to the ordinary autolink', () => {
    const out = html('read https://example.dev/docs now')
    expect(out).toContain('data-tor-link="external"')
    expect(out).not.toContain('tor-md-ref-url')
    // deeper segments (compare) are not shortener shapes
    const deep = html(`${base}/spaces/general/projects/demo/testruns/${run}/compare`)
    expect(deep).not.toContain('tor-md-ref-url')
  })

  it('explicit md links onto entity routes route internally', () => {
    const out = html(`[the run](${base}/spaces/general/projects/demo/testruns/${run}/report)`)
    expect(out).toContain('data-tor-link="internal"')
    expect(out).toContain('>the run</a>')
  })

  it('classifyEntityUrl answers null for junk', () => {
    expect(classifyEntityUrl('not a url')).toBeNull()
    expect(classifyEntityUrl('javascript://x/spaces/a/projects/b/testruns/run_abcdefgh')).toBeNull()
  })
})

describe('the image rules (spec 3c)', () => {
  it('attachment: refs render as resolver placeholders', () => {
    const out = renderMarkdown('![shot](attachment:shot.png)')
    expect(out.html).toContain('data-att="shot.png"')
    expect(out.html).toContain('<img')
    expect(out.attachments).toEqual(['shot.png'])
  })

  it('external images render as LINKS, never img src', () => {
    const out = html('![pic](https://evil.dev/pic.png)')
    expect(out).not.toContain('<img')
    expect(out).toContain('tor-md-imagelink')
    expect(out).toContain('href="https://evil.dev/pic.png"')
  })

  it('unsafe image schemes render the alt only', () => {
    expect(html('![x](data:image/svg+xml,<svg onload=alert(1)>)')).not.toContain('<img')
    expect(html('![x](javascript:alert(1))')).not.toContain('<img')
  })

  it('plain attachment links render label + name meta', () => {
    const out = html('[the log](attachment:log.txt)')
    expect(out).toContain('the log')
    expect(out).toContain('tor-md-attref')
    expect(out).toContain('log.txt')
  })
})

describe('the review round crash fixes', () => {
  it('out-of-range numeric entities clamp to U+FFFD, never throw (fix 2)', () => {
    const out = renderMarkdown('x &#9999999; y &#0; z &#x110000; ok')
    expect(out.html).toContain('\uFFFD')
    expect(out.html).toContain('x')
    expect(out.html).toContain('ok')
  })

  it('surrogate-range code points do not throw either', () => {
    expect(() => renderMarkdown('&#xD800; &#xDFFF;')).not.toThrow()
  })

  it('16000 blockquote markers render flat, never a stack overflow (fix 3)', () => {
    const deep = '>'.repeat(16000) + 'still here'
    const out = renderMarkdown(deep)
    expect(out.html).toContain('still here')
  })

  it('8000 nested quote blocks render flat too', () => {
    const deep = ('> '.repeat(8000)) + 'still here'
    const out = renderMarkdown(deep)
    expect(out.html).toContain('still here')
  })

  it('deeply nested lists render flat at the cap', () => {
    const deep = '  '.repeat(200) + '- leaf'
    const out = renderMarkdown(deep)
    expect(out.html).toContain('leaf')
  })

  it('honest nesting well under the cap still nests', () => {
    const out = html('> > quoted deep')
    expect(out).toContain('<blockquote><blockquote>')
  })
})

describe('renderMarkdown contract', () => {
  it('returns deduped refs and attachment sets', () => {
    const out = renderMarkdown('RUN-AAAAAAA RUN-AAAAAAA ![a](attachment:a.png)')
    expect(out.refs).toEqual(['RUN-AAAAAAA'])
    expect(out.attachments).toEqual(['a.png'])
  })

  it('CRLF input normalizes (hard breaks keep their meaning)', () => {
    expect(html('a  \r\nb')).toBe('<p>a<br />b</p>')
    expect(html('a\r\nb')).toBe('<p>a\nb</p>')
  })
})

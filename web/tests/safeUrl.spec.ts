// Unit tests for safeHref (openspec add-security-gates §web-hardening
// "Safe URLs in links", task 8.1: schemes, `//`, `/\`, encoded variants
// — shipped by the SG-2 lane). The allowlist is the spec's: http(s),
// mailto:, the SPA's own relative paths, blob:.
import { describe, expect, it } from 'vitest'
import { safeHref } from '../src/lib/safeUrl'

describe('safeHref', () => {
  describe('admits the allowed classes (returned verbatim, normalized)', () => {
    it.each([
      ['https://reports.example.com/42', 'absolute https'],
      ['http://ci.example.com/job/42/allure/', 'absolute http'],
      ['HTTPS://EXAMPLE.COM/X', 'scheme case-insensitive'],
      ['ht\ttps://example.com', 'tab inside scheme — stripped, browser parity'],
      ['  https://example.com  ', 'surrounding whitespace trimmed'],
      ['mailto:triage@example.com', 'mailto composes a mail'],
      ['blob:https://app.example/uuid', 'blob: is origin-scoped by the browser'],
      ['/testruns/run-1/report/awesome/data/attachments/abc123', 'same-origin attachment viewer path'],
      ['/projects/p/runs/run-1/report/#res-2', 'same-origin SPA path'],
      ['/', 'the root'],
    ])('%s (%s)', (u) => {
      expect(safeHref(u)).toBeTruthy()
    })
    it('returns the normalized string, not the raw input', () => {
      expect(safeHref('  ht\ttps://example.com/x  ')).toBe('https://example.com/x')
    })
  })

  describe('rejects hostile schemes (undefined → the call site renders text)', () => {
    it.each([
      ['javascript:alert(1)', 'the classic'],
      ['JaVaScRiPt:alert(1)', 'mixed case'],
      ['data:text/html,<script>alert(1)</script>', 'data: html payload'],
      ['vbscript:msgbox(1)', 'vbscript'],
      ['jAvAsCrIpT&colon;alert(1)', 'entity-encoded variant'],
      ['java%73cript:alert(1)', 'percent-encoded scheme'],
      ['%09javascript:alert(1)', 'percent-encoded leading tab'],
      ['jav\tascript:alert(1)', 'real tab inside scheme'],
      ['\njavascript:alert(1)', 'leading newline'],
      [' javascript:alert(1)', 'leading space'],
      ['\x01javascript:alert(1)', 'leading C0 control the regex anchor refuses'],
      ['feed:https://evil.example/', 'unlisted scheme'],
      ['ftp://files.example.com/', 'non-http absolute scheme'],
    ])('%s (%s)', (u) => {
      expect(safeHref(u)).toBeUndefined()
    })
  })

  describe('rejects scheme-relative and backslash tricks (//, /\\)', () => {
    it.each([
      ['//evil.example.com', 'protocol-relative — foreign host'],
      ['\\/\\/evil.example.com', 'backslash slashes'],
      ['/\\evil.example.com', 'the /\\ trick — browsers fold \\ to /'],
      ['https:\\\\evil.example.com', 'backslash after scheme'],
      ['/testruns/\\evil.com', 'backslash inside a would-be path'],
      // review gap closure: whitespace folding into // — a strip/judge
      // reordering would regress these silently
      ['/\t/evil.com', 'tab folds into // after browser-style stripping'],
      ['/\n/evil.com', 'newline folds into //'],
      ['/\r\n/evil', 'CRLF folds into //'],
      ['\t//evil.com', 'leading tab before protocol-relative'],
    ])('%s (%s)', (u) => {
      expect(safeHref(u)).toBeUndefined()
    })
  })

  describe('rejects non-URLs and non-strings', () => {
    it.each([
      ['', 'empty string'],
      ['   ', 'whitespace only'],
      ['not a url', 'opaque relative string'],
      ['#anchor', 'bare fragment'],
      [undefined, 'undefined (report?.url)'],
      [null, 'null'],
      [42, 'number'],
    ])('%s (%s)', (u: unknown, _label: string) => {
      expect(safeHref(u)).toBeUndefined()
    })
  })
})


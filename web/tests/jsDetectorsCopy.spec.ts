/**
 * The JS detector surface's words and its lint (openspec
 * add-js-detector-runtime, Zone F). PURE: no Vue, no API.
 *
 *   1. THE PRODUCT-WORDS LAW as a test: every sentence the surface can
 *      show is free of an em dash, of "tier-0" and of "generation" (a
 *      tier is where a detector applies; a generation is a VERSION).
 *   2. the small laws: slugs, bytes, lifecycle, the type name, the
 *      default tier (the narrowest), the history's labels.
 *   3. THE THREE ZERO CAUSES (the UX review's fix round): a preview where
 *      nothing got a key reads apart as compile / failed / declined, and
 *      never as the green verdict.
 *   4. the gate on Activate: what holds it back and what it says.
 *   5. the lint source: syntax, the purity law, the contract, and the
 *      server's compile position pinned onto the document (the wire's
 *      structured compileError, and the 400's text).
 *   6. the guide link: the anchor the activation result points at is the
 *      docs page's own heading id.
 */
import { describe, expect, it } from 'vitest'
import { existsSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import type { DetectorPreview } from '@/api/types'
import { DOCS_LINKS } from '@/docs-links'
import {
  ACTIVATION_RECHECK_NOTE,
  MAX_CODE_BYTES,
  MISMATCH_GUIDANCE,
  MISMATCH_HEADLINE,
  POLICY_GUIDE_ANCHOR,
  POLICY_GUIDE_LINK_TEXT,
  POLICY_LINK_TEXT_ADD,
  POLICY_LINK_TEXT_CHECK,
  PREVIEW_IDLE_COPY,
  PREVIEW_IDLE_NOTHING_COPY,
  PREVIEW_NOTHING_TITLE,
  RUNTIME_OFF_REASON,
  VIEW_WHILE_OFF_TITLE,
  activateCopy,
  activateReadyCopy,
  activatedCopy,
  activatedFollowUp,
  activateWaitCopy,
  authorableTiers,
  baselineCopy,
  clientProblemsCopy,
  codeProblem,
  COMPILE_HEADLINE,
  declinedAllCopy,
  defaultTier,
  deleteCopy,
  detectorType,
  failedAllCopy,
  keyedCount,
  lifecycleLabel,
  lifecycleOf,
  locateLineCopy,
  outcomeCopy,
  previewHeadline,
  previewVerbCopy,
  previewVerdictCopy,
  previewWindowCopy,
  policyLinkText,
  rateLimitedCopy,
  sampleFlag,
  shortHash,
  slugFromName,
  slugProblem,
  tierAuthor,
  tierLockedCopy,
  tierReach,
  trailStateLabel,
  viewingVersionCopy,
  zeroCause,
} from '@/components/detectors/detectorCopy'
import { compileDiagnostic, compileErrorDiagnostic, compileMessage, compilePosition, lineColOf, lintDetector, offsetOfLineCol, runErrorText, toLf } from '@/components/detectors/jsDetectorLint'
import { DETECTOR_CONTRACT, DETECTOR_KEYS_HINT, STARTER_CODE } from '@/components/detectors/detectorStarter'

const ROW = { name: 'Checkout shapes', type: 'js:p.checkout-shapes', activeGenerationId: '', draftGenerationId: 'dgn_1' }

const preview = (over: Partial<DetectorPreview>): DetectorPreview => ({
  detectorId: 'det_1',
  displayId: 'DET-1',
  generationId: 'dgn_1',
  projectId: 'p',
  n: 200,
  window: 'last-200-failing',
  baseline: 'none',
  mergeCount: 0,
  splitCount: 0,
  samples: [],
  mismatched: false,
  errorCount: 0,
  declinedCount: 0,
  ...over,
})

describe('the product-words law (the dispatch: never tier-0 or generation jargon; no em dash)', () => {
  const keyed = (n: number, over: Partial<DetectorPreview> = {}): DetectorPreview => preview({ n, mergeCount: n, ...over })
  const sentences: Array<[string, string]> = [
    ['off', RUNTIME_OFF_REASON],
    ['view-while-off', VIEW_WHILE_OFF_TITLE],
    ['recheck', ACTIVATION_RECHECK_NOTE],
    ['mismatch', MISMATCH_HEADLINE],
    ['guidance', MISMATCH_GUIDANCE],
    ['compile', COMPILE_HEADLINE],
    ['contract', DETECTOR_CONTRACT],
    ['contract-keys', DETECTOR_KEYS_HINT],
    ['locate-line', locateLineCopy(3, 17)],
    ['policy-link', POLICY_GUIDE_LINK_TEXT],
    ['policy-link-add', POLICY_LINK_TEXT_ADD],
    ['policy-link-check', POLICY_LINK_TEXT_CHECK],
    ['activate-first', activateCopy(ROW)],
    ['activate-replace', activateCopy({ ...ROW, activeGenerationId: 'dgn_0' })],
    ['activated-0', activatedCopy(ROW, 0)],
    ['activated-1', activatedCopy(ROW, 1)],
    ['activated-n', activatedCopy(ROW, 12)],
    ['follow-up-0', activatedFollowUp(ROW, 0)],
    ['follow-up-n', activatedFollowUp(ROW, 12)],
    ['delete', deleteCopy(ROW)],
    ['window', previewWindowCopy()],
    ['idle', PREVIEW_IDLE_COPY],
    ['idle-nothing', PREVIEW_IDLE_NOTHING_COPY],
    ['baseline-none', baselineCopy(preview({}))],
    ['baseline-active', baselineCopy(preview({ baseline: 'active' }))],
    ['headline-0', previewHeadline(preview({ n: 0 }))],
    ['headline-none', previewHeadline(preview({ mergeCount: 37 }))],
    ['headline-active-both', previewHeadline(preview({ baseline: 'active', mergeCount: 1, splitCount: 3 }))],
    ['headline-active-zero', previewHeadline(preview({ baseline: 'active' }))],
    ['headline-active-split-only', previewHeadline(preview({ baseline: 'active', splitCount: 8 }))],
    ['headline-active-merge-only', previewHeadline(preview({ baseline: 'active', mergeCount: 1 }))],
    ['verdict', previewVerdictCopy(keyed(8))],
    ['verdict-declined-some', previewVerdictCopy(preview({ n: 8, mergeCount: 6, declinedCount: 2 }))],
    ['verdict-declined-most', previewVerdictCopy(preview({ n: 8, mergeCount: 0, declinedCount: 7 }))],
    ['verdict-errors', previewVerdictCopy(preview({ n: 8, mergeCount: 5, errorCount: 3 }))],
    ['failed-all-1', failedAllCopy(preview({ n: 1, errorCount: 1 }))],
    ['failed-all-n', failedAllCopy(preview({ n: 8, errorCount: 8 }))],
    ['failed-mixed', failedAllCopy(preview({ n: 8, errorCount: 3, declinedCount: 5 }))],
    ['declined-all-1', declinedAllCopy(preview({ n: 1, declinedCount: 1 }))],
    ['declined-all-n', declinedAllCopy(preview({ n: 8, declinedCount: 8 }))],
    ['outcome-errors', outcomeCopy(preview({ errorCount: 3 }))],
    ['outcome-error-one', outcomeCopy(preview({ errorCount: 1 }))],
    ['outcome-declined', outcomeCopy(preview({ declinedCount: 2 }))],
    ['outcome-both', outcomeCopy(preview({ errorCount: 3, declinedCount: 2 }))],
    ['client-problems-1', clientProblemsCopy(1)],
    ['client-problems-n', clientProblemsCopy(2)],
    ['rate', rateLimitedCopy(7)],
    ['flag', sampleFlag({ merge: true, split: false })],
    ['code-issue', codeProblem('x'.repeat(MAX_CODE_BYTES + 1))],
    ['wait-saving', activateWaitCopy('saving')],
    ['wait-unsaved', activateWaitCopy('unsaved')],
    ['wait-no-draft', activateWaitCopy('no-draft')],
    ['wait-problems-1', activateWaitCopy('problems', 1)],
    ['wait-problems-n', activateWaitCopy('problems', 2)],
    ['wait-mismatch', activateWaitCopy('mismatch')],
    ['wait-compile', activateWaitCopy('compile')],
    ['wait-failed', activateWaitCopy('failed-all')],
    ['ready-previewed', activateReadyCopy('Checkout shapes', true)],
    ['ready-not-previewed', activateReadyCopy('Checkout shapes', false)],
    ['preview-nothing', PREVIEW_NOTHING_TITLE],
    ['verb-preview', previewVerbCopy(false)],
    ['verb-save-preview', previewVerbCopy(true)],
    ['trail-active', trailStateLabel('active')],
    ['trail-draft', trailStateLabel('draft')],
    ['trail-retired', trailStateLabel('retired')],
    ['viewing-active', viewingVersionCopy({ state: 'active', codeHashPrefix: '3f9a1c2', fact: 'activated 2h ago' })],
    ['viewing-earlier', viewingVersionCopy({ state: 'retired', codeHashPrefix: '4752d45', fact: 'replaced 52m ago' })],
  ]
  for (const t of ['org', 'space', 'project'] as const) {
    sentences.push([`reach-${t}`, tierReach(t)], [`author-${t}`, tierAuthor(t)], [`locked-${t}`, tierLockedCopy(t)])
  }
  for (const s of ['Not even started', 'Still waiting to go live', 'Active']) sentences.push([`life-${s}`, s])
  void lifecycleLabel
  void lifecycleOf

  it.each(sentences)('%s', (_label, text) => {
    expect(text).not.toContain('—')
    expect(text).not.toMatch(/tier-0/i)
    expect(text).not.toMatch(/\bgenerations?\b/i)
    expect(text.length).toBeGreaterThan(0)
  })

  it('sentence case: every sentence starts upper-case, none is all caps', () => {
    for (const [, text] of sentences) {
      expect(text[0]).toBe(text[0]?.toUpperCase())
      expect(text).not.toBe(text.toUpperCase())
    }
  })

  it('THE ZERO CAUSES NEVER READ GREEN: nothing that got no key says "can be activated"', () => {
    const zero = [COMPILE_HEADLINE, failedAllCopy(preview({ n: 8, errorCount: 8 })), declinedAllCopy(preview({ n: 8, declinedCount: 8 }))]
    for (const text of zero) expect(text).not.toMatch(/can be activated|same key/)
    // and the verdict is EMPTY for every one of them (no green block)
    expect(previewVerdictCopy(preview({ n: 8, errorCount: 8 }))).toBe('')
    expect(previewVerdictCopy(preview({ n: 8, declinedCount: 8 }))).toBe('')
    expect(previewVerdictCopy(preview({ n: 8, errorCount: 3, declinedCount: 5 }))).toBe('')
    expect(previewVerdictCopy(preview({ n: 0 }))).toBe('')
  })

  it('the ask states the policy condition first and promises no effect (the UX review, item 7)', () => {
    const ask = activateCopy(ROW)
    expect(ask.startsWith('This version becomes the one every policy that lists js:p.checkout-shapes uses.')).toBe(true)
    expect(ask).not.toContain('From now on')
    expect(ask.endsWith('Projects whose policy lists it key their recent failures again in the background. No policy lists it, no effect.')).toBe(true)
    expect(activateCopy({ ...ROW, activeGenerationId: 'dgn_0' })).toContain('It replaces the version that is active now.')
  })

  it('the contract and the keys are two sentences: a read-only view shows the first alone (the opus re-check, P2 d)', () => {
    expect(DETECTOR_KEYS_HINT).toBe('Ctrl+] indents a line and Ctrl+[ outdents it.')
    expect(DETECTOR_CONTRACT).not.toContain('Ctrl+]')
  })

  it('one sentence each: the window line never repeats the figure, the nothing note is gone', () => {
    expect(previewWindowCopy()).not.toMatch(/\d/)
    expect(previewHeadline(preview({ mergeCount: 8 }))).toBe('8 results join a group.')
  })

  it('"Retired" is not a word the history uses: every non-current version is EARLIER', () => {
    expect(trailStateLabel('retired')).toBe('Earlier')
    expect(trailStateLabel('active')).toBe('Active now')
    expect(trailStateLabel('draft')).toBe('Draft')
    expect(viewingVersionCopy({ state: 'retired', codeHashPrefix: '4752d45', fact: 'replaced 52m ago' })).toBe('Viewing an earlier version (4752d45), replaced 52m ago.')
  })
})

describe('the small laws', () => {
  it('the type name is js:<g|s|p>.<slug>', () => {
    expect(detectorType('org', 'a')).toBe('js:g.a')
    expect(detectorType('space', 'a')).toBe('js:s.a')
    expect(detectorType('project', 'a')).toBe('js:p.a')
  })

  it('the slug grammar: the server jsdetector.slugRe in product words', () => {
    expect(slugProblem('')).toContain('slug')
    expect(slugProblem('checkout-shapes')).toBe('')
    expect(slugProblem('checkout_shapes')).toContain('lowercase letters, digits and hyphens')
    expect(slugProblem('-lead')).toContain('starts with a lowercase letter or a digit')
    expect(slugProblem('9lives')).toBe('')
    expect(slugProblem('a.b')).toContain('no dots')
    expect(slugProblem('Bad')).toContain('starts with a lowercase letter or a digit')
    expect(slugProblem('bad slug')).toContain('Use lowercase letters, digits and hyphens only')
    expect(slugProblem('a'.repeat(65))).toContain('64')
    expect(slugProblem('a'.repeat(64))).toBe('')
  })

  it('a zero against the active version is "no counted move", never "same grouping" (measured on the real wire)', () => {
    const zero = previewHeadline({ n: 8, baseline: 'active', mergeCount: 0, splitCount: 0 })
    expect(zero).not.toContain('same way')
    expect(zero).toContain('not counted')
    expect(zero).toContain('sample groups')
  })

  it('a name proposes a slug; the author may still edit it', () => {
    expect(slugFromName('Checkout failures by shape!')).toBe('checkout-failures-by-shape')
    expect(slugFromName('  ')).toBe('')
    expect(slugFromName('Ünïcödé')).toBe('n-c-d')
  })

  it('the lifecycle reads the two generation handles', () => {
    expect(lifecycleOf({ activeGenerationId: '', draftGenerationId: '' })).toBe('draft')
    expect(lifecycleOf({ activeGenerationId: '', draftGenerationId: 'd' })).toBe('draft')
    expect(lifecycleOf({ activeGenerationId: 'a', draftGenerationId: '' })).toBe('active')
    expect(lifecycleOf({ activeGenerationId: 'a', draftGenerationId: 'd' })).toBe('active-with-draft')
    expect(lifecycleLabel('active-with-draft')).toBe('Active, newer draft waiting')
  })

  it('the code cap counts bytes, not characters', () => {
    expect(codeProblem('')).toContain('key')
    expect(codeProblem('function key(r) { return r }')).toBe('')
    // 21,845 four-byte characters pass 65,535 code units but not 65,536 bytes
    expect(codeProblem('𠮷'.repeat(16_384))).toBe('')
    expect(codeProblem('𠮷'.repeat(16_385))).toContain('65,536')
  })

  it('the capabilities pick the authorable tiers in plane order; a new detector starts on the NARROWEST', () => {
    expect(authorableTiers(null)).toEqual([])
    expect(authorableTiers({ org: true, space: false, project: true })).toEqual(['org', 'project'])
    expect(authorableTiers({ org: false, space: true, project: true })).toEqual(['space', 'project'])
    // item 6: the widest reach is never the default
    expect(defaultTier({ org: true, space: false, project: true })).toBe('project')
    expect(defaultTier({ org: true, space: true, project: true })).toBe('project')
    expect(defaultTier({ org: true, space: false, project: false })).toBe('org')
    expect(defaultTier(null)).toBe('project')
  })

  it('a locked tier says who writes it, beside the picker', () => {
    expect(tierLockedCopy('space')).toBe('Space: only a space admin who sees every project of the space unfiltered writes space detectors.')
    expect(tierLockedCopy('org')).toBe('Org: only the org owner writes org detectors.')
  })

  it('the activation result comes from the structured count, never the raw message', () => {
    expect(activatedCopy(ROW, 1)).toBe('Checkout shapes is active. 1 project under this organization keys recent failures again in the background.')
    expect(activatedCopy(ROW, 3)).toContain('3 projects under this organization key recent failures again')
    expect(activatedCopy(ROW, 0)).toContain('No project lists js:p.checkout-shapes in its policy yet')
    // the follow-up leads into the policy editor either way (add-policy-picker §6)
    expect(activatedFollowUp(ROW, 0)).toBe("To make it key anything, add it to this project's policy:")
    expect(activatedFollowUp(ROW, 3)).toBe('Projects whose policy lists it key recent failures again. For this project:')
    // the link text names the step that is left: add it here, or check this one
    expect(policyLinkText(0)).toBe("Add it to this project's policy")
    expect(policyLinkText(2)).toBe("Check this project's policy")
  })

  it("the row's code hash is the wire's whole sha256, shown short (8 characters: the server's own CodeHashPrefix length)", () => {
    expect(shortHash('3f9a1c2b8d4e6f10aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa')).toBe('3f9a1c2b')
    expect(shortHash(undefined)).toBe('')
  })
})

describe('THE THREE ZERO CAUSES (the wire tells them apart)', () => {
  it('keyed = n - errorCount - declinedCount', () => {
    expect(keyedCount(preview({ n: 200 }))).toBe(200)
    expect(keyedCount(preview({ n: 8, errorCount: 3, declinedCount: 2 }))).toBe(3)
    expect(keyedCount(preview({ n: 8, errorCount: 8 }))).toBe(0)
  })

  it('compile, failed, declined and mixed read apart; a keyed preview has no cause', () => {
    const compile = { message: 'unexpected token }', line: 3, column: 1 }
    expect(zeroCause(preview({ n: 8, errorCount: 8, compileError: compile }))).toBe('compile')
    expect(zeroCause(preview({ n: 8, errorCount: 8 }))).toBe('failed')
    expect(zeroCause(preview({ n: 8, declinedCount: 8 }))).toBe('declined')
    expect(zeroCause(preview({ n: 8, errorCount: 3, declinedCount: 5 }))).toBe('mixed')
    expect(zeroCause(preview({ n: 8, errorCount: 2, declinedCount: 2, mergeCount: 4 }))).toBeNull()
    expect(zeroCause(preview({ n: 0 }))).toBeNull()
  })

  it('the compile sentence carries the server position; the failed sentence carries the count; the declined one is neutral', () => {
    expect(COMPILE_HEADLINE).toContain('nothing ran')
    expect(failedAllCopy(preview({ n: 8, errorCount: 8 }))).toBe('The script failed on all 8 results, so nothing can be grouped yet.')
    expect(failedAllCopy(preview({ n: 1, errorCount: 1 }))).toBe('The script failed on the only result tried, so nothing can be grouped yet.')
    expect(declinedAllCopy(preview({ n: 8, declinedCount: 8 }))).toBe(
      'No result got a key. The script answered nothing for all 8 results, so there is nothing to compare.',
    )
    for (const text of [failedAllCopy(preview({ n: 8, errorCount: 8 })), declinedAllCopy(preview({ n: 8, declinedCount: 8 }))]) {
      expect(text).not.toMatch(/error/i) // a decline is not an error; a failure is not called "error" but "failed"
    }
  })

  it('what happens to the results that got no key while others did: the built-in signature groups them', () => {
    expect(outcomeCopy(preview({ errorCount: 3 }))).toBe('The script failed on 3 results. The built-in signature groups them instead.')
    expect(outcomeCopy(preview({ declinedCount: 2 }))).toBe('The script gave no key for 2 results. The built-in signature groups them instead.')
    expect(outcomeCopy(preview({ errorCount: 3, declinedCount: 2 }))).toBe(
      'The script failed on 3 results and gave no key for 2 more. The built-in signature groups them instead.',
    )
    expect(outcomeCopy(preview({}))).toBe('')
  })

  it('ONE result is "it", never "them" (the opus re-check, P2 b)', () => {
    expect(outcomeCopy(preview({ errorCount: 1 }))).toBe('The script failed on 1 result. The built-in signature groups it instead.')
    expect(outcomeCopy(preview({ declinedCount: 1 }))).toBe('The script gave no key for 1 result. The built-in signature groups it instead.')
    // one of each is two results: still "them"
    expect(outcomeCopy(preview({ errorCount: 1, declinedCount: 1 }))).toBe(
      'The script failed on 1 result and gave no key for 1 more. The built-in signature groups them instead.',
    )
  })

  it('THE KEYED VERDICT BESIDE DECLINED RESULTS (the opus re-check, P2 a): never "every result the same key" when 7 of 8 got none', () => {
    const AGREED = 'The shuffled run agreed with the first run on every result, so the script can be activated.'
    expect(previewVerdictCopy(preview({ n: 8, mergeCount: 0, declinedCount: 7 }))).toBe(AGREED)
    expect(previewVerdictCopy(preview({ n: 8, mergeCount: 5, declinedCount: 3 }))).toBe(AGREED)
    expect(previewVerdictCopy(preview({ n: 8, mergeCount: 5, errorCount: 3 }))).toBe(AGREED)
    // the sentence agrees with the outcome line beside it
    expect(outcomeCopy(preview({ declinedCount: 7 }))).not.toMatch(/every result/)
    // only a preview where EVERY result got a key reads "every result the same key"
    expect(previewVerdictCopy(preview({ n: 8, mergeCount: 8 }))).toMatch(/^The shuffled run gave every result the same key\./)
  })

  it('the failed verdict\'s jump says where, once, in the panel\'s words', () => {
    expect(locateLineCopy(3, 17)).toBe('Go to line 3, column 17')
    expect(locateLineCopy(12, 1)).toBe('Go to line 12, column 1')
  })
})

describe('the lint source (parsed, never evaluated)', () => {
  it('the starter script is clean', () => {
    expect(lintDetector(STARTER_CODE)).toEqual([])
  })

  it('a syntax error is pinned with its line and column', () => {
    const out = lintDetector('function key(input {\n  return 1\n}\n')
    expect(out).toHaveLength(1)
    expect(out[0]?.severity).toBe('error')
    // 1-based, the engine's own shape (the parser's 0-based offset + 1)
    expect(out[0]?.message).toContain('line 1, column 20')
  })

  it('THE PURITY LAW: the refused globals, dynamic code and the with statement', () => {
    const code = [
      'function key(r) {',
      "  const a = JSON.parse(r);",
      '  const t = Date.now();',
      '  const x = Math.random();',
      '  const p = performance.now();',
      '  const i = new Intl.NumberFormat();',
      '  const w = new WeakRef({});',
      "  const e = eval('1');",
      "  const F = new Function('return 1');",
      "  const G = Function('return 1');",
      '  return a.message;',
      '}',
    ].join('\n')
    const out = lintDetector(code)
    const texts = out.map((d) => d.message)
    expect(texts.filter((m) => m.includes('is not available in a detector'))).toHaveLength(6)
    expect(texts.filter((m) => m.startsWith('Dynamic code is refused'))).toHaveLength(2)
    expect(out.every((d) => d.severity === 'error')).toBe(true)
    // every mark sits on its name
    for (const d of out) expect(code.slice(d.from, d.to)).toMatch(/^(Date|Math\.random|performance|Intl|WeakRef|eval|Function)$/)
    expect(lintDetector('function key(r) { with (r) { return 1 } }')[0]?.message).toContain('with statement is refused')
  })

  it('THE STATED LIMIT: no scope analysis, so a local named like a refused global is flagged too', () => {
    const out = lintDetector('const Date = 1; function key(r) { return Date }')
    expect(out).toHaveLength(1)
    expect(out[0]?.message).toContain('Date is not available in a detector')
    // the declaration itself is never marked: only the reference is
    expect('const Date = 1; function key(r) { return Date }'.slice(out[0]!.from, out[0]!.to)).toBe('Date')
    expect(out[0]!.from).toBeGreaterThan('const Date = 1; function key(r) { return '.length - 1)
  })

  it('THE CONTRACT: no global key function, or a key that is not a function', () => {
    // an empty document is quiet (the starter and the placeholder speak);
    // a script that says something without a key is not
    expect(lintDetector('')).toEqual([])
    expect(lintDetector('function other(r) { return r }')[0]?.message).toContain('no global function key')
    expect(lintDetector("const key = 'x';")[0]?.message).toContain('key must be a function')
    expect(lintDetector('function wrap() { function key(r) { return r } }')[0]?.message).toContain('no global function key')
    // a function expression and an arrow are both a key
    expect(lintDetector('const key = function (r) { return r }')).toEqual([])
    expect(lintDetector('const key = (r) => r')).toEqual([])
  })

  it("reading an error's stack is a warning", () => {
    const out = lintDetector('function key(r) { try { JSON.parse(r) } catch (e) { return String(e.stack) } }')
    expect(out).toHaveLength(1)
    expect(out[0]?.severity).toBe('warning')
  })
})

describe("the server's compile position", () => {
  it('parses the engine’s CompileError text', () => {
    expect(compilePosition('detector does not compile: unexpected token (line 3, column 7)')).toEqual({ line: 3, col: 7 })
    expect(compilePosition('the detector code is 70000 bytes; the cap is 65536')).toBeNull()
  })

  it('maps a position onto the document (LF), including a CRLF text', () => {
    const lf = 'a\nbb\nccc'
    expect(lineColOf(lf, 5)).toEqual({ line: 3, col: 1 })
    expect(offsetOfLineCol(lf, 3, 1)).toBe(5)
    expect(toLf('a\r\nbb\r\nccc')).toBe(lf)
    expect(toLf('a\rbb')).toBe('a\nbb')
    const diag = compileDiagnostic('detector does not compile: unexpected token (line 3, column 3)', 'a\r\nbb\r\nccc')
    expect(diag?.from).toBe(7)
    expect(diag?.message).toBe('detector does not compile: unexpected token')
  })

  it("THE WIRE'S compileError (message, line, column) is pinned to its position as an error mark", () => {
    const code = 'function key(result) {\n  return JSON.parse(result).status +\n}\n'
    const diag = compileErrorDiagnostic({ message: 'unexpected token }', line: 3, column: 1 }, code)
    expect(diag?.severity).toBe('error')
    // line 3 starts after the two lines above
    expect(diag?.from).toBe(code.indexOf('}\n', 10))
    expect(code.slice(diag!.from, diag!.to)).toBe('}')
    expect(diag?.message).toBe('unexpected token }')
    // the range runs to the end of the token, one character at least
    const mid = compileErrorDiagnostic({ message: 'expected ;', line: 2, column: 36 }, code)
    expect(code.slice(mid!.from, mid!.to)).toBe('+')
    // a CRLF document reads through the LF lens: the offset is the LF
    // document's (the editor's own), never the CRLF text's
    expect(compileErrorDiagnostic({ message: 'x', line: 3, column: 1 }, code.replace(/\n/g, '\r\n'))?.from).toBe(code.indexOf('}\n', 10))
  })

  it('a position that is not real pins nothing: zero, or a line beyond the document', () => {
    expect(compileErrorDiagnostic({ message: 'x', line: 0, column: 0 }, 'a\nb')).toBeNull()
    expect(compileErrorDiagnostic({ message: 'x', line: 9, column: 1 }, 'a\nb')).toBeNull()
  })

  it("the goja position some compile rejections end with is dropped: the line and column ride the wire beside it", () => {
    expect(compileMessage({ message: "unexpected token 'use strict' at detector:1:17" })).toBe("unexpected token 'use strict'")
    expect(compileMessage({ message: 'unexpected token' })).toBe('unexpected token')
  })
})

describe("the engine's run-time error text (the failed verdict's quote; the opus re-check, P2 c)", () => {
  it('THE REAL WIRE TEXT: the framing and the stack frame leave; the engine\'s sentence and its throw site stay', () => {
    // captured live from the engine (round 2\'s real-failed.json)
    const real = "detector script error (script_error): TypeError: Cannot read property 'deeper' of undefined at key (detector:3:17(11))"
    expect(runErrorText(real)).toEqual({ message: "TypeError: Cannot read property 'deeper' of undefined", position: { line: 3, col: 17 } })
  })

  it('every frame shape goja writes (a named function in parentheses, or the bare position; with or without the pc)', () => {
    // the server's own interrupt reasons end with the same frame (engine.go position())
    expect(runErrorText('detector script error (return_type): key() must return a string at key (detector:2:10(5))')).toEqual({
      message: 'key() must return a string',
      position: { line: 2, col: 10 },
    })
    // the server's comment spells the frame without the pc
    expect(runErrorText('detector script error (script_error): TypeError: x is not a function at key (detector:12:7)')).toEqual({
      message: 'TypeError: x is not a function',
      position: { line: 12, col: 7 },
    })
    // an anonymous frame carries no name
    expect(runErrorText('detector script error (script_error): boom at detector:3:9(15)')).toEqual({ message: 'boom', position: { line: 3, col: 9 } })
  })

  it('an " at " inside the engine\'s own words is not a frame: only the last one can be followed by the frame\'s grammar', () => {
    expect(runErrorText('detector script error (script_error): Error: failed at the checkout at key (detector:4:15(9))')).toEqual({
      message: 'Error: failed at the checkout',
      position: { line: 4, col: 15 },
    })
  })

  it('no throw site: the sentence alone. A position that is not real is none', () => {
    expect(runErrorText('detector script error (no_key_function): the script defines no global function key(result)')).toEqual({
      message: 'the script defines no global function key(result)',
      position: null,
    })
    expect(runErrorText('detector script error (script_error): boom at key (detector:0:0(0))').position).toBeNull()
  })

  it('the budget family loses its framing the same way; a bare breach or the sandbox\'s own words pass through untouched', () => {
    expect(runErrorText('detector budget breach (stack_overflow): the call-stack limit (64 frames) is spent')).toEqual({
      message: 'the call-stack limit (64 frames) is spent',
      position: null,
    })
    // nothing else to say: the kind IS the message
    expect(runErrorText('detector budget breach (worker_crashed)')).toEqual({ message: 'detector budget breach (worker_crashed)', position: null })
    expect(runErrorText('detector run cancelled: context canceled')).toEqual({ message: 'detector run cancelled: context canceled', position: null })
  })

  it('the jump the panel emits is the wire\'s own shape (line, column): the same trip the compile refusal makes', () => {
    const { position } = runErrorText('detector script error (script_error): boom at key (detector:3:9(15))')
    expect(position).toEqual({ line: 3, col: 9 })
    // mapped onto a document the way a compile position is: here, the
    // property the script read of undefined
    const doc = 'function key(r) {\n  const a = r.x\n  return a.deeper.y\n}\n'
    const at = offsetOfLineCol(doc, 3, 12)
    expect(doc.slice(at, at + 6)).toBe('deeper')
  })
})

describe('the guide link (the activation result, item 7)', () => {
  const REPO = join(import.meta.dirname, '..', '..')
  const GUIDE = join(REPO, 'docs-site', 'docs', 'guides', 'js-detectors.md')

  it('the registry names the guide, and the anchor is its own heading id (the Docusaurus slug)', () => {
    expect(DOCS_LINKS.jsDetectors).toBe('/guides/js-detectors/')
    const md = readFileSync(GUIDE, 'utf8')
    const heading = md.split('\n').find((l) => /^##\s+Add the detector to a policy\s*$/.test(l))
    expect(heading, 'the guide lost its "Add the detector to a policy" heading').toBeDefined()
    // github-slugger's rule: lowercase, spaces to hyphens, punctuation dropped
    expect(heading!.replace(/^##\s+/, '').trim().toLowerCase().replace(/\s+/g, '-').replace(/[^\p{L}\p{N}\s_-]/gu, '')).toBe(POLICY_GUIDE_ANCHOR)
    expect(POLICY_GUIDE_LINK_TEXT).toBe('Add the detector to a policy')
  })

  it('the BUILT site carries that id (when a local build exists: the proof the link lands)', () => {
    const html = join(REPO, 'docs-site', 'build', 'guides', 'js-detectors', 'index.html')
    if (!existsSync(html)) return
    expect(readFileSync(html, 'utf8')).toContain(`id="${POLICY_GUIDE_ANCHOR}"`)
  })
})

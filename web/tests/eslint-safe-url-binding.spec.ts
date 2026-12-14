// Spec for the local eslint rule tor/safe-url-binding (openspec
// add-security-gates SG-1, fix round: RuleTester-style coverage for the
// shape matcher — positives, negatives and the three wrapper shapes
// optional chains, ternaries, logical fallbacks).
//
// SG-2 addition: the SG-1 TRANSITIONAL carve-out (warn for
// TestRunReportView.vue + ComposedResultDetail.vue) is DELETED — these
// tests pin the closure: no config entry downgrades the rule anywhere,
// and a raw binding at exactly those two file paths now fires as an
// ERROR (severity 2) through the real flat config.
import { describe, expect, it } from 'vitest'
import { Linter, type Rule } from 'eslint'
import { createRequire } from 'node:module'
import { safeUrlBinding, default as flatConfig } from '../eslint.config.js'

// vue-eslint-parser is a transitive dep (via eslint-plugin-vue) — pnpm's
// strict layout hides it, so resolve it from the plugin's own tree.
const require = createRequire(import.meta.url)
const vueParser = require(
  require.resolve('vue-eslint-parser', {
    paths: [require.resolve('eslint-plugin-vue')],
  }),
)

const linter = new Linter()

function findingsFor(tpl: string): number {
  const code = `<template>\n  <a ${tpl}>x</a>\n</template>\n`
  const messages = linter.verify(
    code,
    {
      files: ['**/*.vue'],
      plugins: { tor: { rules: { 'safe-url-binding': safeUrlBinding as unknown as Rule.RuleModule } } },
      languageOptions: {
        parser: vueParser,
        ecmaVersion: 'latest',
        sourceType: 'module',
      },
      rules: { 'tor/safe-url-binding': 'error' },
    },
    'probe.vue',
  )
  return messages.filter((m) => m.ruleId === 'tor/safe-url-binding').length
}

describe('tor/safe-url-binding', () => {
  describe('flags data-driven bindings', () => {
    it.each([
      [':href="l.url"', 'bare member chain'],
      [':href="url"', 'bare identifier'],
      [':href="l.link"', 'link-shaped field name'],
      [':src="row.href"', 'src argument'],
      ['v-bind:href="l.url"', 'longhand v-bind'],
    ])('%s (%s)', (tpl) => {
      expect(findingsFor(tpl!)).toBe(1)
    })
  })

  describe('flags wrapper expressions with any unsafe branch (fix round)', () => {
    it.each([
      [':href="x?.url"', 'optional chain'],
      [':href="c ? l.url : null"', 'ternary, unsafe consequent'],
      [':href="c ? null : l.url"', 'ternary, unsafe alternate'],
      [':href="l.url || x"', 'logical fallback, unsafe left'],
      [':href="x || l.url"', 'logical fallback, unsafe right'],
      [':href="c ? (x?.url || l.url) : null"', 'nested wrappers'],
    ])('%s (%s)', (tpl) => {
      expect(findingsFor(tpl!)).toBeGreaterThanOrEqual(1)
    })
  })

  describe('passes safe shapes', () => {
    it.each([
      [':href="safeHref(l.url)"', 'safeHref wrap'],
      [':href="c ? safeHref(l.url) : null"', 'safe ternary'],
      [':href="safeHref(l.url) || `#`"', 'safe logical fallback'],
      [':href="objectUrl"', 'computed local'],
      [':href="x?.name"', 'optional chain, non-link field'],
      [':src="baseObj.url.value"', 'deeper member chain'],
      [':href="`/x/${id}`"', 'template literal'],
      [':class="l.url"', 'not an href/src argument'],
    ])('%s (%s)', (tpl) => {
      expect(findingsFor(tpl!)).toBe(0)
    })
  })
})

// The raw source the two SG-1-carved-out files used to carry: a bare
// `:href="l.url"` member chain — the exact shape the TRANSITIONAL
// block downgraded to warn for these two paths.
const RAW_BINDING = '<template>\n  <a :href="l.url">x</a>\n</template>\n'
const SAFE_BINDING = '<template>\n  <a :href="safeHref(l.url)">x</a>\n</template>\n'
const SG1_CARVE_OUT_PATHS = [
  'src/views/TestRunReportView.vue',
  'src/components/report/ComposedResultDetail.vue',
]

type FlatEntry = { files?: unknown; rules?: Record<string, unknown> }

async function lintWithConfig(code: string, filePath: string) {
  const { ESLint } = await import('eslint')
  const eslint = new ESLint({
    // overrideConfigFile:true = skip the on-disk eslint.config.js —
    // otherwise the imported config merges ON TOP of its own filesystem
    // twin and the tor plugin gets defined twice
    overrideConfigFile: true,
    // the imported config object IS the resolver input — plugins/parsers
    // are already-instantiated references, no filesystem lookup needed
    overrideConfig: flatConfig as never,
    ignore: true,
  })
  const [result] = await eslint.lintText(code, { filePath })
  return result ?? { messages: [] as Array<{ ruleId: string | null; severity: number }> }
}

describe('tor/safe-url-binding config closure (SG-2: the TRANSITIONAL carve-out is gone)', () => {
  it('no config entry downgrades the rule below error (zero per-file exceptions)', () => {
    const entries = flatConfig as FlatEntry[]
    const offenders = entries.filter((e) => {
      const level = e.rules?.['tor/safe-url-binding']
      if (level === undefined) return false
      const severity = Array.isArray(level) ? level[0] : level
      return severity !== 'error' && severity !== 2
    })
    expect(offenders).toEqual([])
  })

  it.each(SG1_CARVE_OUT_PATHS)(
    'a raw :href="l.url" in %s now FIRES as an error (severity 2)',
    async (filePath) => {
      const result = await lintWithConfig(RAW_BINDING, filePath)
      const findings = result.messages.filter((m) => m.ruleId === 'tor/safe-url-binding')
      expect(findings).toHaveLength(1)
      expect(findings[0]!.severity).toBe(2)
    },
  )

  it.each(SG1_CARVE_OUT_PATHS)('%s wrapped in safeHref stays clean', async (filePath) => {
    const result = await lintWithConfig(SAFE_BINDING, filePath)
    expect(
      result.messages.filter((m) => m.ruleId === 'tor/safe-url-binding'),
    ).toHaveLength(0)
  })
})

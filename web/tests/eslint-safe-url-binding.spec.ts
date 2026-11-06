// Spec for the local eslint rule tor/safe-url-binding (openspec
// add-security-gates SG-1, fix round: RuleTester-style coverage for the
// shape matcher — positives, negatives and the three wrapper shapes
// optional chains, ternaries, logical fallbacks).
import { describe, expect, it } from 'vitest'
import { Linter, type Rule } from 'eslint'
import { createRequire } from 'node:module'
import { safeUrlBinding } from '../eslint.config.js'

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

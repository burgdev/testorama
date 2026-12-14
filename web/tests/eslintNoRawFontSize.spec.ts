// Spec for the local eslint rule tor/no-raw-font-size (openspec
// add-dashboard-refactoring §6.3): RuleTester-style coverage — the rule
// fires on raw px in <style> blocks, stays quiet on token reads, and
// counts every offending declaration.
import { describe, expect, it } from 'vitest'
import { Linter, type Rule } from 'eslint'
import { createRequire } from 'node:module'
import { noRawFontSize } from '../eslint.config.js'

// vue-eslint-parser is a transitive dep (via eslint-plugin-vue) — pnpm's
// strict layout hides it. Scope a require at the plugin's own module so
// the LITERAL specifier 'vue-eslint-parser' resolves inside its tree
// (same resolution, no computed loader argument).
const require = createRequire(import.meta.url)
const pluginRequire = createRequire(require.resolve('eslint-plugin-vue'))
const vueParser = pluginRequire('vue-eslint-parser')

const linter = new Linter()

function findingsFor(style: string): number {
  const code = `<template>\n  <p>x</p>\n</template>\n\n<script setup lang="ts">\n</script>\n\n<style scoped>\n${style}\n</style>\n`
  const messages = linter.verify(
    code,
    {
      files: ['**/*.vue'],
      plugins: { tor: { rules: { 'no-raw-font-size': noRawFontSize as unknown as Rule.RuleModule } } },
      languageOptions: {
        parser: vueParser,
        parserOptions: { parser: '@typescript-eslint/parser' },
        ecmaVersion: 'latest',
        sourceType: 'module',
      },
      rules: { 'tor/no-raw-font-size': 'error' },
    },
    'probe.vue',
  )
  return messages.filter((m) => m.ruleId === 'tor/no-raw-font-size').length
}

describe('tor/no-raw-font-size', () => {
  it('fires on a raw font-size: Npx declaration', () => {
    expect(findingsFor('.a { font-size: 12px; }')).toBe(1)
  })

  it('counts every offending declaration (multi-rule blocks too)', () => {
    expect(
      findingsFor('.a { font-size: 11px; }\n.b { color: red; font-size: 30px; }'),
    ).toBe(2)
  })

  it('catches fractional sizes', () => {
    expect(findingsFor('.a { font-size: 12.5px; }')).toBe(1)
  })

  it('stays quiet on token reads', () => {
    expect(findingsFor('.a { font-size: var(--tor-text-sm); }')).toBe(0)
  })

  it('stays quiet on keyword and shorthand values', () => {
    expect(findingsFor('.a { font-size: inherit; }\n.b { font: inherit; }')).toBe(0)
  })

  it('does not flag non-font-size px lengths', () => {
    expect(findingsFor('.a { width: 12px; border-radius: 6px; }')).toBe(0)
  })
})

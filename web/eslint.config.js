import js from '@eslint/js'
import pluginVue from 'eslint-plugin-vue'
import tseslint from 'typescript-eslint'
import globals from 'globals'

// tor/safe-url-binding - local rule (openspec: add-security-gates SG-1).
//
// Every URL Testorama renders is INGESTED test data (link templates,
// tracker links, attachment links) and therefore attacker-controllable.
// Dynamic :href/:src bindings must go through the safe-URL helper
// (safeHref in web/src/lib/safeUrl.ts — shipped by add-security-gates
// SG-2) so javascript:/data: payloads render as text instead of
// navigating.
//
// This rule flags the unsafe SHAPE: a binding whose whole expression is a
// bare identifier or member chain ending in a link-shaped field
// (url/href/link), e.g. `:href="l.url"`. Wrapping the same expression in
// any call - `:href="safeHref(l.url)"` - passes; literals, template
// literals (internal paths), computed locals (objectUrl, awesomeHref) and
// deeper chains (`baseObj.url.value`) pass on shape alone.
//
// eslint-plugin-vue has no value-aware v-bind rule and core
// no-restricted-syntax never sees template AST, so this is a local plugin
// rule walking the vue-eslint-parser templateBody.
// exported for the rule spec (web/tests/eslint-safe-url-binding.spec.ts)
export const safeUrlBinding = {
  meta: {
    type: 'problem',
    docs: {
      description:
        'require data-driven :href/:src bindings to go through the safe-URL helper (safeHref)',
    },
    schema: [],
    messages: {
      unsafe:
        'Data-driven :{{arg}}="{{expr}}" may carry an attacker-controlled URL - route it through safeHref (web/src/lib/safeUrl.ts; openspec add-security-gates). It admits http(s), mailto:, blob: and same-origin / paths; anything else renders as text.',
    },
  },
  create(context) {
    // eslint-plugin-vue gives .vue files a templateBody; plain .ts files
    // have none and never hit this rule's matching shapes.
    const template = context.sourceCode?.ast?.templateBody
    if (!template) return {}

    const LINK_ARG = new Set(['href', 'src'])
    const LINK_FIELD = /^(url|href|link)$/

    const isUnsafe = (expr) => {
      if (!expr) return false
      // wrapper expressions: unsafe when ANY branch carries an unsafe
      // binding (fix round: x?.url chains, ternaries, || / && fallbacks)
      if (expr.type === 'ChainExpression') return isUnsafe(expr.expression)
      if (expr.type === 'ConditionalExpression')
        return isUnsafe(expr.consequent) || isUnsafe(expr.alternate)
      if (expr.type === 'LogicalExpression')
        return isUnsafe(expr.left) || isUnsafe(expr.right)
      if (expr.type === 'Identifier') return LINK_FIELD.test(expr.name)
      if (
        expr.type === 'MemberExpression' &&
        expr.property?.type === 'Identifier'
      ) {
        return LINK_FIELD.test(expr.property.name)
      }
      return false // calls (safeHref(...)), literals, template literals pass
    }

    const isBoundLinkArg = (node) => {
      // vue-eslint-parser v10 shape: VAttribute{directive:true} whose
      // VDirectiveKey.argument names the bound attr; older parsers used
      // VDirective{key: VIdentifier} - handle both.
      if (node.type === 'VDirective' && node.key?.type === 'VIdentifier') {
        return LINK_ARG.has(node.key.name)
      }
      if (
        node.type === 'VAttribute' &&
        node.directive &&
        node.key?.type === 'VDirectiveKey' &&
        node.key.argument?.type === 'VIdentifier'
      ) {
        return LINK_ARG.has(node.key.argument.name)
      }
      return false
    }

    const seen = new Set()
    const walk = (node) => {
      if (!node || typeof node !== 'object' || seen.has(node)) return
      if (typeof node.type === 'string') seen.add(node)

      if (isBoundLinkArg(node)) {
        const expr = node.value?.expression
        if (isUnsafe(expr)) {
          context.report({
            node,
            messageId: 'unsafe',
            data: {
              arg: node.key.argument?.name ?? node.key.name,
              expr: context.sourceCode.getText(expr),
            },
          })
        }
      }

      for (const child of Object.values(node)) {
        if (Array.isArray(child)) {
          for (const c of child) walk(c)
        } else if (child && typeof child === 'object') {
          walk(child)
        }
      }
    }
    walk(template)
    return {}
  },
}

// tor/no-raw-radius - local rule (openspec fix-b2-tokens B2-10, the
// font-size rule's template). The radius scale is law (tokens.css):
// control 6 / popover 8 / card 10 / pane 12 / pill 999 — components
// never hard-code radii (tokens.css header). After the fix-b2-tokens
// sweep every declaration reads a token; the allowed literals are the
// geometry-neutral ones only: 0 (square) and 50% (true circles, where
// the box size is the radius). The vitest twin (tests/radiusLint.spec.ts)
// covers plain .css files with this same regex + allowlist.
export const RAW_RADIUS_ALLOWLIST = ['src/styles/tokens.css']

const RAW_RADIUS_RE = /border-radius:\s*([^;]+);/g
// one atom or a whitespace compound (corner-specific geometry — a tab
// top reads "token token 0 0"); every atom must be on-scale
const RADIUS_ATOM_OK = /^(?:0|50%|var\(--tor-radius-[a-z-]+\))$/
const RADIUS_VALUE_OK = (v) => v.split(/\s+/).every((a) => RADIUS_ATOM_OK.test(a))

export const noRawRadius = {
  meta: {
    type: 'problem',
    docs: {
      description: 'require border-radius to come from the --tor-radius-* scale (tokens.css)',
    },
    schema: [],
    messages: {
      raw: 'Raw border-radius: {{value}} — use a --tor-radius-* token (control/popover/card/pane/pill), 0, or 50%; raw values silently bypass the one radius scale (openspec fix-b2-tokens B2-10).',
    },
  },
  create(context) {
    const source = context.sourceCode
    if (!source) return {}
    return {
      Program() {
        for (const m of source.text.matchAll(RAW_RADIUS_RE)) {
          const value = m[1].trim()
          if (!RADIUS_VALUE_OK(value)) {
            context.report({
              loc: source.getLocFromIndex(m.index ?? 0),
              messageId: 'raw',
              data: { value },
            })
          }
        }
      },
    }
  },
}

// tor/no-raw-font-size - local rule (openspec: add-dashboard-refactoring §6.3).
//
// The type scale lives in tokens.css (--tor-text-*) and the sweep moved
// every hard-coded declaration onto it. Raw `font-size: Npx` in a
// component silently bypasses the scale (the drift that left 232
// declarations off-token before). New sizes belong in tokens.css; the
// ALLOWLIST below is the only escape hatch (token definition files).
//
// eslint sees <style> blocks of .vue files here; plain .css files are
// covered by the same allowlist + regex in web/tests/fontSizeLint.spec.ts
// (vitest), which shares this constant.
export const RAW_FONT_SIZE_ALLOWLIST = ['src/styles/tokens.css']

const RAW_FONT_SIZE_RE = /font-size:\s*\d+(?:\.\d+)?px/g

// vue-eslint-parser never parses <style> blocks into the AST (that's
// stylelint's turf), so this rule scans the RAW SOURCE TEXT — which
// also catches raw sizes in inline style attributes. Registered for
// **/*.vue only (a dedicated config block below), so JS/TS strings
// (including this file and the rule's own fixtures) never self-flag.
export const noRawFontSize = {
  meta: {
    type: 'problem',
    docs: {
      description: 'require font sizes to come from the --tor-text-* token scale',
    },
    schema: [],
    messages: {
      raw: 'Raw font-size: {{px}}px — use a --tor-text-* token (tokens.css) or add a token; raw px silently bypasses the type scale (openspec add-dashboard-refactoring §6.3).',
    },
  },
  create(context) {
    const source = context.sourceCode
    if (!source) return {}
    return {
      Program() {
        for (const m of source.text.matchAll(RAW_FONT_SIZE_RE)) {
          context.report({
            loc: source.getLocFromIndex(m.index ?? 0),
            messageId: 'raw',
            data: { px: m[0].match(/\d+(?:\.\d+)?/)?.[0] ?? '?' },
          })
        }
      },
    }
  },
}

export default tseslint.config(
  { ignores: ['dist/**', 'node_modules/**', 'distembed_gen.go'] },
  { languageOptions: { globals: { ...globals.browser, ...globals.node } } },
  js.configs.recommended,
  ...tseslint.configs.recommended,
  ...pluginVue.configs['flat/recommended'],
  {
    files: ['**/*.vue'],
    languageOptions: {
      parserOptions: { parser: tseslint.parser },
    },
    rules: {
      // Every .vue script here is TypeScript (lang="ts", strict), and the
      // compiler already reports an unknown identifier. typescript-eslint's
      // own `eslint-recommended` override turns no-undef off for .ts for
      // that reason, but its `files` names no .vue: so a DOM interface
      // used as a TYPE (ParentNode, TorPopover's tabbablesIn) read as an
      // undefined global - the web lint's one error, red on every run.
      // The same reason, the same off.
      'no-undef': 'off',
    },
  },
  {
    plugins: {
      tor: {
        rules: {
          'safe-url-binding': safeUrlBinding,
          'no-raw-font-size': noRawFontSize,
          'no-raw-radius': noRawRadius,
        },
      },
    },
    rules: {
      '@typescript-eslint/no-unused-vars': [
        'error',
        { argsIgnorePattern: '^_', varsIgnorePattern: '^_' },
      ],
      'vue/multi-word-component-names': 'off',
      // Ingested content renders as TEXT, never as HTML (openspec
      // add-security-gates; zero uses today — keep it that way; an
      // exception needs the sandboxed-frame path, not v-html).
      'vue/no-v-html': 'error',
      // Native <select> is banned in the SPA (openspec add-ui-complete):
      // OS-default popovers ignore the app theme (white panel in dark
      // mode) and can't follow the Naive theme provider. Use NSelect —
      // the popover then themes with everything else.
      'vue/no-restricted-html-elements': [
        'error',
        {
          element: 'select',
          message:
            'Native <select> popovers do not follow the app theme — use NSelect from naive-ui (openspec add-ui-complete).',
        },
        {
          element: 'option',
          message:
            'Native <option> only exists under the banned <select> — use NSelect options instead (openspec add-ui-complete).',
        },
      ],
      'tor/safe-url-binding': 'error',
    },
  },
  // the raw-font-size and raw-radius bans live on .vue files ONLY
  // (config blocks with their own files scope): the rules scan raw
  // text, and the .ts fixtures that assert them
  // (tests/eslintNoRawFontSize.spec.ts, tests/radiusLint.spec.ts)
  // would self-flag if they ran outside .vue
  {
    files: ['**/*.vue'],
    rules: {
      'tor/no-raw-font-size': 'error',
      'tor/no-raw-radius': 'error',
    },
  },
)

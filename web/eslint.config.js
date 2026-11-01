import js from '@eslint/js'
import pluginVue from 'eslint-plugin-vue'
import tseslint from 'typescript-eslint'
import globals from 'globals'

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
  },
  {
    rules: {
      '@typescript-eslint/no-unused-vars': [
        'error',
        { argsIgnorePattern: '^_', varsIgnorePattern: '^_' },
      ],
      'vue/multi-word-component-names': 'off',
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
    },
  },
)
